package invoices

import (
	"context"
	"fmt"
	"math/big"
	"math/rand/v2"
	"testing"

	"github.com/tOMAS-gen/gen-arca/customers"
)

// Este archivo compara los totales de Preview contra los de un sistema que redondea
// cada línea antes de totalizar («línea primero»), como el que describe
// docs/invoices.md («Si el sistema ya redondea cada línea»). La implementación de
// referencia vive acá, en el test: la librería no conoce a ningún sistema en particular.
//
// Dos formas de pasarle los ítems a la librería:
//   - M1, cruda: un ítem por línea, con su cantidad y su precio unitario.
//   - M2, línea ya redondeada: un ítem por línea con Quantity 1 y UnitPrice igual al
//     total (base con IVA incluido) o al neto (base neta) de la línea, ya en centavos.
//
// Resultado medido (11-11-2026), el que fija este test como regresión:
//   - M2 coincide en todos los casos: neto e IVA por alícuota, exento, no gravado y total.
//   - M1 difiere cuando una línea con cantidad decimal no da centavos exactos (por
//     ejemplo 1,5 × $0,33 = $0,495: el sistema cobra $0,50 por línea, la librería suma
//     los importes exactos y redondea al final).

// extLine es una línea del sistema externo: cantidad × precio, con su tratamiento.
type extLine struct {
	qty, price float64
	vat        float64 // alícuota en %; se ignora si exempt o notTaxed
	exempt     bool
	notTaxed   bool
}

// extTotals son los totales en centavos del sistema externo.
type extTotals struct {
	net, vat         map[float64]int64 // por alícuota
	exempt, notTaxed int64
	total            int64
}

// lineAmount es cantidad × precio redondeado a centavos (half even).
func lineAmount(l extLine) int64 {
	return roundCents(new(big.Rat).Mul(rat(l.qty), rat(l.price)))
}

// lineFirst es la referencia «línea primero». Con netBasis el precio es neto y el IVA
// se redondea una vez por alícuota sobre la suma de los netos; sin él, el precio es
// final y lo que se redondea una vez por alícuota es el neto. Exento y no gravado se
// suman aparte. Con classC (emisor monotributista) todo es precio final, sin IVA.
func lineFirst(lines []extLine, netBasis, classC bool) extTotals {
	t := extTotals{net: map[float64]int64{}, vat: map[float64]int64{}}
	sums := map[float64]int64{}
	for _, l := range lines {
		amt := lineAmount(l)
		switch {
		case classC:
			t.total += amt
		case l.exempt:
			t.exempt += amt
		case l.notTaxed:
			t.notTaxed += amt
		default:
			sums[l.vat] += amt
		}
	}
	if classC {
		return t
	}
	for rate, sum := range sums {
		r := new(big.Rat).Quo(rat(rate), hundred)
		var net, vat int64
		if netBasis {
			net = sum
			vat = roundCents(new(big.Rat).Mul(big.NewRat(sum, 100), r))
		} else {
			net = roundCents(new(big.Rat).Quo(big.NewRat(sum, 100), new(big.Rat).Add(oneRat, r)))
			vat = sum - net
		}
		t.net[rate], t.vat[rate] = net, vat
		t.total += net + vat
	}
	t.total += t.exempt + t.notTaxed
	return t
}

// asItems arma los ítems para la librería. rounded = M2.
func asItems(lines []extLine, rounded bool) []Item {
	items := make([]Item, len(lines))
	for i, l := range lines {
		it := Item{Description: fmt.Sprintf("línea %d", i+1), Quantity: l.qty, UnitPrice: l.price, VAT: l.vat, Exempt: l.exempt, NotTaxed: l.notTaxed}
		if l.exempt || l.notTaxed {
			it.VAT = 0
		}
		if rounded {
			it.Quantity, it.UnitPrice = 1, pesos(lineAmount(l))
		}
		items[i] = it
	}
	return items
}

// cents pasa pesos con 2 decimales a centavos sin arrastrar el error binario.
func cents(v float64) int64 { return roundCents(rat(v)) }

// diffTotals compara lo que devolvió Preview contra la referencia. Vacío = iguales.
func diffTotals(got *Totals, want extTotals, classC bool) []string {
	var d []string
	if classC {
		if g := cents(got.Total); g != want.total {
			d = append(d, fmt.Sprintf("total %d ≠ %d", g, want.total))
		}
		return d
	}
	seen := map[float64]bool{}
	for _, l := range got.VATByRate {
		seen[l.Rate] = true
		if g, w := cents(l.Base), want.net[l.Rate]; g != w {
			d = append(d, fmt.Sprintf("neto %v%% %d ≠ %d", l.Rate, g, w))
		}
		if g, w := cents(l.Amount), want.vat[l.Rate]; g != w {
			d = append(d, fmt.Sprintf("IVA %v%% %d ≠ %d", l.Rate, g, w))
		}
	}
	for rate := range want.net {
		if !seen[rate] {
			d = append(d, fmt.Sprintf("falta la alícuota %v%%", rate))
		}
	}
	if g := cents(got.Exempt); g != want.exempt {
		d = append(d, fmt.Sprintf("exento %d ≠ %d", g, want.exempt))
	}
	if g := cents(got.NotTaxed); g != want.notTaxed {
		d = append(d, fmt.Sprintf("no gravado %d ≠ %d", g, want.notTaxed))
	}
	if g := cents(got.Total); g != want.total {
		d = append(d, fmt.Sprintf("total %d ≠ %d", g, want.total))
	}
	return d
}

// extScenario es un emisor y un receptor: RI → RI (A), RI → consumidor final (B) y
// monotributista → consumidor final (C).
type extScenario struct {
	name     string
	issuer   customers.Category
	customer customers.Customer
	classC   bool
}

var extScenarios = []extScenario{
	{"A", customers.RegisteredVAT, cust(customers.RegisteredVAT, customers.CUIT, 20002460123), false},
	{"B", customers.RegisteredVAT, cust(customers.FinalConsumer, customers.DNI, 30111222), false},
	{"C", customers.Monotax, cust(customers.FinalConsumer, customers.DNI, 30111222), true},
}

func previewExt(t *testing.T, s *Service, sc extScenario, lines []extLine, netBasis, rounded bool) *Totals {
	t.Helper()
	inv := Invoice{PointOfSale: 1, Customer: sc.customer, PricesIncludeVAT: !netBasis, Items: asItems(lines, rounded)}
	got, err := s.Preview(context.Background(), inv)
	if err != nil {
		t.Fatalf("%s Preview: %v\nlíneas: %+v", sc.name, err, lines)
	}
	return got
}

func TestTotalesLineaPrimeroEjemplos(t *testing.T) {
	half := extLine{qty: 1.5, price: 0.33, vat: 21} // 0,495 por línea
	cases := []struct {
		name     string
		lines    []extLine
		netBasis bool
		m1Equal  bool // si M1 coincide con la referencia
	}{
		{"enteras, una alícuota", []extLine{{2, 100, 21, false, false}, {3, 50.5, 21, false, false}}, false, true},
		{"tres de $100 al 21 %", []extLine{{1, 100, 21, false, false}, {1, 100, 21, false, false}, {1, 100, 21, false, false}}, false, true},
		{"dos de 1,5 × $0,33", []extLine{half, half}, false, false},
		{"dos de 1,5 × $0,33, base neta", []extLine{half, half}, true, false},
		{"varias alícuotas, exento y no gravado", []extLine{
			{1.25, 99.99, 21, false, false}, {0.333, 1200, 10.5, false, false}, {2, 10.01, 27, false, false},
			{1, 500, 0, true, false}, {0.5, 33.33, 0, false, true}, {3, 0.07, 2.5, false, false}, {7, 1.13, 5, false, false}, half, half,
		}, false, false},
	}
	for _, sc := range extScenarios {
		s := newService(t, &fakeARCA{}, Config{IssuerCategory: sc.issuer})
		for _, c := range cases {
			want := lineFirst(c.lines, c.netBasis, sc.classC)
			if d := diffTotals(previewExt(t, s, sc, c.lines, c.netBasis, true), want, sc.classC); len(d) > 0 {
				t.Errorf("%s / %s: M2 difiere: %v", sc.name, c.name, d)
			}
			d := diffTotals(previewExt(t, s, sc, c.lines, c.netBasis, false), want, sc.classC)
			if c.m1Equal && len(d) > 0 {
				t.Errorf("%s / %s: M1 difiere y no debería: %v", sc.name, c.name, d)
			}
			if !c.m1Equal && len(d) == 0 {
				t.Errorf("%s / %s: M1 coincide; el ejemplo ya no muestra la diferencia", sc.name, c.name)
			}
		}
	}
}

func TestTotalesLineaPrimeroAleatorio(t *testing.T) {
	const docs = 2000 // por emisor y por base
	rates := []float64{0, 2.5, 5, 10.5, 21, 27}
	qtys := []float64{1, 2, 3, 10, 0.5, 1.5, 0.25, 0.333, 1.255, 2.75, 0.125, 12.5}
	rng := rand.New(rand.NewPCG(4892, 5616))
	randomDoc := func() []extLine {
		n := 1 + rng.IntN(12)
		nRates := 1 + rng.IntN(3)
		docRates := make([]float64, nRates)
		for i := range docRates {
			docRates[i] = rates[rng.IntN(len(rates))]
		}
		lines := make([]extLine, n)
		for i := range lines {
			l := extLine{qty: qtys[rng.IntN(len(qtys))], price: float64(1+rng.IntN(5_000_000)) / 100, vat: docRates[rng.IntN(nRates)]}
			switch rng.IntN(10) {
			case 0:
				l.exempt = true
			case 1:
				l.notTaxed = true
			}
			lines[i] = l
		}
		return lines
	}

	for _, sc := range extScenarios {
		s := newService(t, &fakeARCA{}, Config{IssuerCategory: sc.issuer})
		for _, netBasis := range []bool{false, true} {
			if sc.classC && netBasis {
				continue // un monotributista factura precios finales: no hay base neta
			}
			var m1Diff, m2Diff int
			var m1Max int64
			var m1Example string
			for range docs {
				lines := randomDoc()
				want := lineFirst(lines, netBasis, sc.classC)
				if d := diffTotals(previewExt(t, s, sc, lines, netBasis, true), want, sc.classC); len(d) > 0 {
					m2Diff++
					t.Errorf("%s base neta=%v: M2 difiere: %v\nlíneas: %+v", sc.name, netBasis, d, lines)
				}
				got := previewExt(t, s, sc, lines, netBasis, false)
				if d := diffTotals(got, want, sc.classC); len(d) > 0 {
					m1Diff++
					delta := cents(got.Total) - want.total
					if delta < 0 {
						delta = -delta
					}
					if delta > m1Max {
						m1Max = delta
					}
					if m1Example == "" || len(lines) < 3 {
						m1Example = fmt.Sprintf("%+v → %v", lines, d)
					}
				}
			}
			t.Logf("%s base neta=%v: %d documentos; M2 difiere en %d, M1 en %d (máx. %d centavos en el total). Ejemplo M1: %s",
				sc.name, netBasis, docs, m2Diff, m1Diff, m1Max, m1Example)
		}
	}
}
