package invoices

import (
	"math"
	"math/big"
	"strings"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 0.0001 }

func TestRoundCentsHalfEven(t *testing.T) {
	cases := map[string]int64{"0.125": 12, "0.135": 14, "0.115": 12, "1.005": 100, "1.015": 102, "2.675": 268, "184.05": 18405, "0.004": 0, "0.006": 1, "99999999.995": 10000000000}
	for in, want := range cases {
		r, _ := new(big.Rat).SetString(in)
		if got := roundCents(r); got != want {
			t.Errorf("roundCents(%s) = %d, want %d", in, got, want)
		}
	}
}

func TestRatExactoDesdeDecimal(t *testing.T) {
	if rat(1234.56).Cmp(big.NewRat(123456, 100)) != 0 || rat(0.1).Cmp(big.NewRat(1, 10)) != 0 {
		t.Error("rat no toma la representación decimal")
	}
}

type want struct {
	net, vat, notTaxed, exempt, taxes, total float64
	lines                                    []VATLine
}

func checkAmounts(t *testing.T, name string, a *amounts, problems []string, w want) {
	t.Helper()
	if len(problems) > 0 {
		t.Fatalf("%s: problemas: %v", name, problems)
	}
	tot := a.totals(0, nil)
	if !near(tot.Subtotal, w.net) || !near(tot.VAT, w.vat) || !near(tot.NotTaxed, w.notTaxed) || !near(tot.Exempt, w.exempt) || !near(tot.OtherTaxes, w.taxes) || !near(tot.Total, w.total) {
		t.Errorf("%s: totales %+v, want %+v", name, tot, w)
	}
	if a.total != a.notTaxed+a.net+a.exempt+a.taxes+a.vat {
		t.Errorf("%s: ImpTotal no cuadra con la fórmula de ARCA", name)
	}
	if w.lines != nil {
		if len(tot.VATByRate) != len(w.lines) {
			t.Fatalf("%s: líneas %+v, want %+v", name, tot.VATByRate, w.lines)
		}
		for i, l := range w.lines {
			g := tot.VATByRate[i]
			if g.Rate != l.Rate || !near(g.Base, l.Base) || !near(g.Amount, l.Amount) {
				t.Errorf("%s: línea %d %+v, want %+v", name, i, g, l)
			}
		}
	}
	// Cada línea respeta la tolerancia de ARCA: |IVA − base × alícuota| ≤ 0,01.
	for _, l := range a.vatLines {
		if d := math.Abs(pesos(l.amount) - pesos(l.base)*l.rate/100); d > 0.01+1e-9 {
			t.Errorf("%s: alícuota %v fuera de tolerancia (%.4f)", name, l.rate, d)
		}
	}
}

func TestCalcNetoEIncluido(t *testing.T) {
	neto := &Invoice{Items: []Item{
		{Description: "Mouse", Quantity: 2, UnitPrice: 10000, VAT: 21},
		{Description: "Cable", Quantity: 3, UnitPrice: 1000, VAT: 10.5},
	}}
	a, p := calc(neto, ClassA)
	checkAmounts(t, "neto", a, p, want{net: 23000, vat: 4515, total: 27515, lines: []VATLine{{10.5, 3000, 315}, {21, 20000, 4200}}})

	incl := &Invoice{PricesIncludeVAT: true, Items: []Item{
		{Description: "Mouse", Quantity: 2, UnitPrice: 12100, VAT: 21},
		{Description: "Cable", Quantity: 3, UnitPrice: 1105, VAT: 10.5},
	}}
	a, p = calc(incl, ClassA)
	checkAmounts(t, "incluido", a, p, want{net: 23000, vat: 4515, total: 27515, lines: []VATLine{{10.5, 3000, 315}, {21, 20000, 4200}}})

	// Override por ítem: la factura dice incluido, el flete es neto.
	mixto := &Invoice{PricesIncludeVAT: true, Items: []Item{
		{Description: "Mouse", Quantity: 1, UnitPrice: 12100, VAT: 21},
		{Description: "Flete", Quantity: 1, UnitPrice: 500, VAT: 21, PriceIncludesVAT: Excluded},
	}}
	a, p = calc(mixto, ClassA)
	checkAmounts(t, "mixto", a, p, want{net: 10500, vat: 2205, total: 12705})
}

func TestCalcIncluidoConCentavos(t *testing.T) {
	// 1050 con IVA 10,5 % incluido: neto 950,2262… El total debe quedar en 1050,00 (lo
	// que suma el sistema) y el IVA dentro de la tolerancia de ARCA.
	inv := &Invoice{PricesIncludeVAT: true, Items: []Item{{Quantity: 1, UnitPrice: 1050, VAT: 10.5}}}
	a, p := calc(inv, ClassA)
	checkAmounts(t, "1050 incl", a, p, want{net: 950.23, vat: 99.77, total: 1050})

	inv = &Invoice{PricesIncludeVAT: true, Items: []Item{{Quantity: 3, UnitPrice: 333.33, VAT: 21}, {Quantity: 7, UnitPrice: 19.99, VAT: 21}}}
	a, p = calc(inv, ClassA)
	// bruto exacto 999.99 + 139.93 = 1139.92
	checkAmounts(t, "varios incl", a, p, want{net: 942.08, vat: 197.84, total: 1139.92})
}

func TestCalcDescuentos(t *testing.T) {
	inv := &Invoice{Discount: 5, Items: []Item{{Quantity: 1, UnitPrice: 1000, VAT: 21, Discount: 10}}}
	a, p := calc(inv, ClassA)
	// 1000 − 10 % = 900; − 5 % = 855 neto; IVA 179,55
	checkAmounts(t, "descuentos", a, p, want{net: 855, vat: 179.55, total: 1034.55})

	inv = &Invoice{PricesIncludeVAT: true, Discount: 50, Items: []Item{{Quantity: 2, UnitPrice: 121, VAT: 21}}}
	a, p = calc(inv, ClassA)
	checkAmounts(t, "global incluido", a, p, want{net: 100, vat: 21, total: 121})
}

func TestCalcHalfEvenEnLinea(t *testing.T) {
	a, p := calc(&Invoice{Items: []Item{{Quantity: 1, UnitPrice: 0.125, VAT: 0}}}, ClassA)
	checkAmounts(t, "0.125", a, p, want{net: 0.12, total: 0.12, lines: []VATLine{{0, 0.12, 0}}})
	a, p = calc(&Invoice{Items: []Item{{Quantity: 1, UnitPrice: 0.135, VAT: 0}}}, ClassA)
	checkAmounts(t, "0.135", a, p, want{net: 0.14, total: 0.14})
	// Se redondea una vez por alícuota, no por ítem: 3 × 0.005 = 0.015 → 0.02 (no 3 × 0.00).
	a, p = calc(&Invoice{Items: []Item{{Quantity: 1, UnitPrice: 0.005, VAT: 0}, {Quantity: 1, UnitPrice: 0.005, VAT: 0}, {Quantity: 1, UnitPrice: 0.005, VAT: 0}}}, ClassA)
	checkAmounts(t, "suma antes de redondear", a, p, want{net: 0.02, total: 0.02})
}

func TestCalcClaseC(t *testing.T) {
	// Monotributista: precios finales, el IVA de los ítems se ignora, todo va al neto.
	inv := &Invoice{PricesIncludeVAT: true, Items: []Item{
		{Quantity: 2, UnitPrice: 12100, VAT: 21},
		{Quantity: 1, UnitPrice: 500, VAT: 10.5, PriceIncludesVAT: Excluded},
		{Quantity: 1, UnitPrice: 300, Exempt: true},
	}}
	a, p := calc(inv, ClassC)
	checkAmounts(t, "C", a, p, want{net: 25000, total: 25000})
	if a.iva() != nil || len(a.vatLines) != 0 {
		t.Errorf("C no lleva IVA: %+v", a.iva())
	}
	// Una alícuota desconocida tampoco molesta en C.
	if _, p := calc(&Invoice{Items: []Item{{Quantity: 1, UnitPrice: 10, VAT: 19}}}, ClassC); len(p) != 0 {
		t.Errorf("C con alícuota rara: %v", p)
	}
}

func TestCalcExentoNoGravadoYTributos(t *testing.T) {
	inv := &Invoice{Items: []Item{
		{Quantity: 1, UnitPrice: 1000, VAT: 21},
		{Quantity: 1, UnitPrice: 500, Exempt: true},
		{Quantity: 1, UnitPrice: 300, NotTaxed: true},
	}, Taxes: []Tax{
		{Kind: GrossIncomePerception, Base: 1000, Rate: 3},
		{Kind: OtherTax, Description: "Impuesto Municipal Matanza", Base: 150, Rate: 5.2},
		{Kind: InternalTax, Base: 1000, Rate: 1, Amount: 12.34},
	}}
	a, p := calc(inv, ClassA)
	checkAmounts(t, "exento+tributos", a, p, want{net: 1000, vat: 210, exempt: 500, notTaxed: 300, taxes: 50.14, total: 2060.14})
	tr := a.tributos()
	if len(tr) != 3 || tr[0].Id != 7 || tr[1].Id != 99 || tr[1].Desc == "" || float64(tr[1].Importe) != 7.8 || float64(tr[2].Importe) != 12.34 {
		t.Errorf("tributos: %+v", tr)
	}
}

func TestCalcVATContainedSoloEnB(t *testing.T) {
	inv := &Invoice{PricesIncludeVAT: true, Items: []Item{{Quantity: 1, UnitPrice: 121, VAT: 21}}}
	a, _ := calc(inv, ClassB)
	if tot := a.totals(6, nil); tot.VATContained != 21 || tot.Type != 6 {
		t.Errorf("B: %+v", tot)
	}
	a, _ = calc(inv, ClassA)
	if tot := a.totals(1, nil); tot.VATContained != 0 {
		t.Errorf("A: %+v", tot)
	}
}

func TestCalcIvaParaARCA(t *testing.T) {
	// Solo alícuota 0: una línea Id 3 con importe 0 (10018).
	a, _ := calc(&Invoice{Items: []Item{{Quantity: 1, UnitPrice: 100, VAT: 0}, {Quantity: 1, UnitPrice: 50, VAT: 0}}}, ClassA)
	if iva := a.iva(); len(iva) != 1 || iva[0].Id != 3 || float64(iva[0].BaseImp) != 150 || iva[0].Importe != 0 {
		t.Errorf("solo 0 %%: %+v", iva)
	}
	// Solo exento: sin array.
	a, _ = calc(&Invoice{Items: []Item{{Quantity: 1, UnitPrice: 100, Exempt: true}}}, ClassA)
	if a.iva() != nil {
		t.Errorf("exento: %+v", a.iva())
	}
	// Dos alícuotas: una fila cada una, ordenadas por alícuota, con 2 decimales.
	a, _ = calc(&Invoice{Items: []Item{{Quantity: 1, UnitPrice: 100, VAT: 21}, {Quantity: 1, UnitPrice: 50, VAT: 10.5}}}, ClassA)
	if iva := a.iva(); len(iva) != 2 || iva[0].Id != 4 || float64(iva[0].Importe) != 5.25 || iva[1].Id != 5 || float64(iva[1].Importe) != 21 {
		t.Errorf("dos alícuotas: %+v", iva)
	}
}

func TestCalcProblemas(t *testing.T) {
	cases := map[string]*Invoice{
		"sin ítems":            {},
		"alícuota desconocida": {Items: []Item{{Quantity: 1, UnitPrice: 10, VAT: 19}}},
		"cantidad inválida":    {Items: []Item{{Quantity: 0, UnitPrice: 10, VAT: 21}}},
		"precio inválido":      {Items: []Item{{Quantity: 1, UnitPrice: -1, VAT: 21}}},
		"descuento inválido":   {Items: []Item{{Quantity: 1, UnitPrice: 10, VAT: 21, Discount: 120}}},
		"descuento global":     {Discount: 100, Items: []Item{{Quantity: 1, UnitPrice: 10, VAT: 21}}},
		"exento con IVA":       {Items: []Item{{Quantity: 1, UnitPrice: 10, VAT: 21, Exempt: true}}},
		"exento y no gravado":  {Items: []Item{{Quantity: 1, UnitPrice: 10, Exempt: true, NotTaxed: true}}},
		"otro sin descripción": {Items: []Item{{Quantity: 1, UnitPrice: 10, VAT: 21}}, Taxes: []Tax{{Kind: OtherTax, Base: 10, Rate: 1}}},
		"tributo desconocido":  {Items: []Item{{Quantity: 1, UnitPrice: 10, VAT: 21}}, Taxes: []Tax{{Kind: 42, Base: 10, Rate: 1}}},
		"tributo negativo":     {Items: []Item{{Quantity: 1, UnitPrice: 10, VAT: 21}}, Taxes: []Tax{{Kind: InternalTax, Base: -10, Rate: 1}}},
	}
	for name, inv := range cases {
		if _, p := calc(inv, ClassA); len(p) == 0 {
			t.Errorf("%s: esperaba problema", name)
		} else if !strings.Contains(strings.Join(p, " "), strings.Fields(name)[0]) && name != "otro sin descripción" {
			t.Logf("%s: %v", name, p)
		}
	}
}
