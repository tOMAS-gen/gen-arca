package invoices

import (
	"fmt"
	"math/big"
	"sort"
	"strconv"

	"github.com/tOMAS-gen/gen-arca/wsfe"
)

// Los importes internos van en centavos (int64) y la aritmética es exacta (big.Rat).
// Se redondea una sola vez, al cerrar cada línea por alícuota, con half-even, que es el
// criterio de ARCA.

type vatLine struct {
	code   int
	rate   float64
	base   int64 // centavos
	amount int64
}

type taxLine struct {
	kind   TaxKind
	desc   string
	base   int64
	rate   float64
	amount int64
}

// amounts es el comprobante calculado, en centavos.
type amounts struct {
	class    Class
	net      int64 // neto gravado (en C, la suma de precios finales)
	vat      int64
	notTaxed int64
	exempt   int64
	taxes    int64
	total    int64
	vatLines []vatLine
	taxLines []taxLine
}

var (
	hundred = big.NewRat(100, 1)
	oneRat  = big.NewRat(1, 1)
	oneInt  = big.NewInt(1)
	cent    = big.NewRat(1, 100)
)

// rat convierte un float64 a racional por su representación decimal más corta: así
// 1234.56 es exactamente 1234.56 y no su aproximación binaria.
func rat(v float64) *big.Rat {
	r, ok := new(big.Rat).SetString(strconv.FormatFloat(v, 'f', -1, 64))
	if !ok {
		return new(big.Rat)
	}
	return r
}

// pct devuelve v/100.
func pct(v float64) *big.Rat { return new(big.Rat).Quo(rat(v), hundred) }

// discountFactor devuelve 1 − pct/100.
func discountFactor(p float64) *big.Rat { return new(big.Rat).Sub(oneRat, pct(p)) }

// roundCents redondea a centavos con half-even.
func roundCents(r *big.Rat) int64 {
	x := new(big.Rat).Mul(r, hundred)
	den := x.Denom()
	q, m := new(big.Int).DivMod(x.Num(), den, new(big.Int)) // den > 0 → q es el piso
	switch new(big.Int).Lsh(m, 1).Cmp(den) {
	case 1:
		q.Add(q, oneInt)
	case 0: // justo en la mitad: al par
		if q.Bit(0) == 1 {
			q.Add(q, oneInt)
		}
	}
	return q.Int64()
}

func pesos(c int64) float64 { return float64(c) / 100 }

func amount(c int64) wsfe.Amount { return wsfe.Amount(pesos(c)) }

// calc totaliza ítems y tributos para la clase dada. Si problems no está vacío, los
// importes no valen.
func calc(inv *Invoice, class Class) (*amounts, []string) {
	a := &amounts{class: class}
	var problems []string
	if len(inv.Items) == 0 {
		problems = append(problems, "sin ítems")
	}
	if inv.Discount < 0 || inv.Discount >= 100 {
		problems = append(problems, fmt.Sprintf("descuento global inválido: %v %%", inv.Discount))
	}
	global := discountFactor(inv.Discount)

	type acc struct{ net, gross *big.Rat }
	byRate := map[float64]*acc{}
	final, exempt, notTaxed := new(big.Rat), new(big.Rat), new(big.Rat)
	for i, it := range inv.Items {
		n := i + 1
		if it.Quantity <= 0 {
			problems = append(problems, fmt.Sprintf("ítem %d: cantidad inválida %v", n, it.Quantity))
		}
		if it.UnitPrice < 0 {
			problems = append(problems, fmt.Sprintf("ítem %d: precio inválido %v", n, it.UnitPrice))
		}
		if it.Discount < 0 || it.Discount > 100 {
			problems = append(problems, fmt.Sprintf("ítem %d: descuento inválido %v %%", n, it.Discount))
		}
		if it.Exempt && it.NotTaxed {
			problems = append(problems, fmt.Sprintf("ítem %d: no puede ser exento y no gravado a la vez", n))
		}
		amt := new(big.Rat).Mul(rat(it.Quantity), rat(it.UnitPrice))
		amt.Mul(amt, discountFactor(it.Discount))
		amt.Mul(amt, global)
		switch {
		case class == ClassC: // precio final: el IVA no se discrimina ni se calcula
			final.Add(final, amt)
		case it.Exempt || it.NotTaxed:
			if it.VAT != 0 {
				problems = append(problems, fmt.Sprintf("ítem %d: exento o no gravado con IVA %v %%", n, it.VAT))
			}
			if it.Exempt {
				exempt.Add(exempt, amt)
			} else {
				notTaxed.Add(notTaxed, amt)
			}
		default:
			if _, ok := vatCode(it.VAT); !ok {
				problems = append(problems, fmt.Sprintf("ítem %d: alícuota de IVA desconocida %v %% (válidas: 0, 2.5, 5, 10.5, 21, 27)", n, it.VAT))
				continue
			}
			mult := new(big.Rat).Add(oneRat, pct(it.VAT))
			l := byRate[it.VAT]
			if l == nil {
				l = &acc{new(big.Rat), new(big.Rat)}
				byRate[it.VAT] = l
			}
			if includesVAT(inv, it) {
				l.gross.Add(l.gross, amt)
				l.net.Add(l.net, new(big.Rat).Quo(amt, mult))
			} else {
				l.net.Add(l.net, amt)
				l.gross.Add(l.gross, new(big.Rat).Mul(amt, mult))
			}
		}
	}

	rates := make([]float64, 0, len(byRate))
	for r := range byRate {
		rates = append(rates, r)
	}
	sort.Float64s(rates)
	for _, r := range rates {
		l := byRate[r]
		code, _ := vatCode(r)
		base := roundCents(l.net)
		// El IVA sale de la diferencia entre bruto y neto redondeados, así el total coincide
		// con lo que suma el sistema. Si eso se aparta de base × alícuota más que la
		// tolerancia de ARCA (0,01), se usa base × alícuota.
		vat := roundCents(l.gross) - base
		exact := new(big.Rat).Mul(big.NewRat(base, 100), pct(r))
		diff := new(big.Rat).Sub(big.NewRat(vat, 100), exact)
		if diff.Abs(diff).Cmp(cent) > 0 {
			vat = roundCents(exact)
		}
		a.vatLines = append(a.vatLines, vatLine{code: code, rate: r, base: base, amount: vat})
		a.net += base
		a.vat += vat
	}
	if class == ClassC {
		a.net = roundCents(final)
	}
	a.exempt, a.notTaxed = roundCents(exempt), roundCents(notTaxed)

	for i, t := range inv.Taxes {
		n := i + 1
		if _, ok := taxKinds[t.Kind]; !ok {
			problems = append(problems, fmt.Sprintf("tributo %d: tipo desconocido %d", n, t.Kind))
		}
		if t.Kind == OtherTax && t.Description == "" {
			problems = append(problems, fmt.Sprintf("tributo %d: el tipo «otro» exige descripción", n))
		}
		if t.Base < 0 || t.Rate < 0 || t.Amount < 0 {
			problems = append(problems, fmt.Sprintf("tributo %d: importes negativos", n))
		}
		amt := roundCents(rat(t.Amount))
		if t.Amount == 0 {
			amt = roundCents(new(big.Rat).Mul(rat(t.Base), pct(t.Rate)))
		}
		a.taxLines = append(a.taxLines, taxLine{kind: t.Kind, desc: t.Description, base: roundCents(rat(t.Base)), rate: t.Rate, amount: amt})
		a.taxes += amt
	}
	a.total = a.notTaxed + a.net + a.exempt + a.taxes + a.vat
	return a, problems
}

func includesVAT(inv *Invoice, it Item) bool {
	switch it.PriceIncludesVAT {
	case Included:
		return true
	case Excluded:
		return false
	}
	return inv.PricesIncludeVAT
}

// totals arma los Totals públicos.
func (a *amounts) totals(code int, warnings []string) Totals {
	t := Totals{
		Class: a.class, Type: code, Subtotal: pesos(a.net), VAT: pesos(a.vat), NotTaxed: pesos(a.notTaxed),
		Exempt: pesos(a.exempt), OtherTaxes: pesos(a.taxes), Total: pesos(a.total), Warnings: warnings,
	}
	for _, l := range a.vatLines {
		t.VATByRate = append(t.VATByRate, VATLine{Rate: l.rate, Base: pesos(l.base), Amount: pesos(l.amount)})
	}
	if a.class == ClassB {
		t.VATContained = t.VAT
	}
	return t
}

// iva arma el array de alícuotas para ARCA. En C no va (10071). Si el IVA total es 0,
// solo puede ir la alícuota 3 (10018), con toda la base junta.
func (a *amounts) iva() wsfe.Iva {
	if a.class == ClassC || len(a.vatLines) == 0 {
		return nil
	}
	if a.vat == 0 {
		var base int64
		for _, l := range a.vatLines {
			base += l.base
		}
		if base == 0 {
			return nil
		}
		return wsfe.Iva{{Id: 3, BaseImp: amount(base), Importe: 0}}
	}
	var out wsfe.Iva
	for _, l := range a.vatLines {
		if l.base == 0 && l.amount == 0 {
			continue
		}
		out = append(out, wsfe.AlicIva{Id: l.code, BaseImp: amount(l.base), Importe: amount(l.amount)})
	}
	return out
}

// tributos arma el array de tributos para ARCA; vacío si no hay (10024).
func (a *amounts) tributos() wsfe.Tributos {
	var out wsfe.Tributos
	for _, t := range a.taxLines {
		out = append(out, wsfe.Tributo{Id: t.kind.Code(), Desc: t.desc, BaseImp: amount(t.base), Alic: wsfe.Rate(t.rate), Importe: amount(t.amount)})
	}
	return out
}
