package invoices

import (
	"strings"
	"testing"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/customers"
)

func cust(cat customers.Category, typ customers.IDType, n int64) customers.Customer {
	return customers.Customer{Name: "X", TaxID: customers.TaxID{Type: typ, Number: n}, Tax: customers.TaxProfile{Category: cat, Active: true}}
}

var (
	ri   = &Issuer{CUIT: 20436823658, Category: customers.RegisteredVAT, Classes: []Class{ClassA, ClassB}}
	mono = &Issuer{CUIT: 20436823658, Category: customers.Monotax, Classes: []Class{ClassC}}
)

func TestClassesFor(t *testing.T) {
	if c, err := classesFor(customers.RegisteredVAT); err != nil || len(c) != 2 || c[0] != ClassA || c[1] != ClassB {
		t.Errorf("RI: %v %v", c, err)
	}
	for _, cat := range []customers.Category{customers.Monotax, customers.SocialMonotax, customers.PromotedIndependentWorker, customers.Exempt} {
		if c, err := classesFor(cat); err != nil || len(c) != 1 || c[0] != ClassC {
			t.Errorf("%s: %v %v", cat, c, err)
		}
	}
	for _, cat := range []customers.Category{customers.Unknown, customers.FinalConsumer, customers.NotSubject} {
		if _, err := classesFor(cat); err == nil {
			t.Errorf("%s: esperaba error", cat)
		}
	}
}

func TestClassFor(t *testing.T) {
	cases := []struct {
		iss  *Issuer
		cat  customers.Category
		want Class
	}{
		{ri, customers.RegisteredVAT, ClassA}, {ri, customers.Monotax, ClassA}, {ri, customers.SocialMonotax, ClassA},
		{ri, customers.FinalConsumer, ClassB}, {ri, customers.Exempt, ClassB}, {ri, customers.NotSubject, ClassB}, {ri, customers.ForeignCustomer, ClassB},
		{mono, customers.RegisteredVAT, ClassC}, {mono, customers.FinalConsumer, ClassC}, {mono, customers.Monotax, ClassC},
	}
	for _, c := range cases {
		got, err := classFor(c.iss, cust(c.cat, customers.CUIT, 20002460123))
		if err != nil || got != c.want {
			t.Errorf("%s/%s: %v %v, want %s", c.iss.Category, c.cat, got, err, c.want)
		}
	}
	if _, err := classFor(ri, cust(customers.Unknown, customers.CUIT, 1)); err == nil || !strings.Contains(err.Error(), "condición") {
		t.Errorf("Unknown: %v", err)
	}
}

func TestTypeCodes(t *testing.T) {
	want := map[[2]any]int{{ClassA, Regular}: 1, {ClassA, DebitNote}: 2, {ClassA, CreditNote}: 3, {ClassB, Regular}: 6, {ClassB, DebitNote}: 7, {ClassB, CreditNote}: 8, {ClassC, Regular}: 11, {ClassC, DebitNote}: 12, {ClassC, CreditNote}: 13}
	for k, code := range want {
		cl, kd := k[0].(Class), k[1].(Kind)
		if typeCode(cl, kd) != code {
			t.Errorf("typeCode(%s,%v) = %d", cl, kd, typeCode(cl, kd))
		}
		if c2, k2, ok := fromTypeCode(code); !ok || c2 != cl || k2 != kd {
			t.Errorf("fromTypeCode(%d) = %s %v %v", code, c2, k2, ok)
		}
	}
	if typeCode("X", Regular) != 0 || typeCode(ClassA, 7) != 0 {
		t.Error("códigos inválidos deberían dar 0")
	}
	if _, _, ok := fromTypeCode(49); ok {
		t.Error("49 no es de esta librería")
	}
}

func TestVatCodes(t *testing.T) {
	for rate, code := range map[float64]int{0: 3, 2.5: 9, 5: 8, 10.5: 4, 21: 5, 27: 6, 21.0000000001: 5} {
		if c, ok := vatCode(rate); !ok || c != code {
			t.Errorf("vatCode(%v) = %d %v", rate, c, ok)
		}
	}
	if _, ok := vatCode(19); ok {
		t.Error("19 no es alícuota")
	}
	if r, ok := vatRate(4); !ok || r != 10.5 {
		t.Error("vatRate(4)")
	}
	if idTypeOf(80) != customers.CUIT || idTypeOf(96) != customers.DNI || idTypeOf(99) != customers.None || idTypeOf(86) != customers.CUIL || idTypeOf(87) != customers.CDI {
		t.Error("idTypeOf")
	}
}

var now = time.Date(2026, 10, 18, 15, 0, 0, 0, arca.ART)

// problemsOf valida una factura simple de 1210 con IVA 21 % y devuelve los problemas.
func problemsOf(t *testing.T, iss *Issuer, inv Invoice, class Class, date time.Time) (warnings, problems []string) {
	t.Helper()
	if inv.Items == nil {
		inv.Items = []Item{{Quantity: 1, UnitPrice: 1000, VAT: 21}}
	}
	if inv.PointOfSale == 0 {
		inv.PointOfSale = 1
	}
	if date.IsZero() {
		date = now
	}
	a, p := calc(&inv, class)
	if len(p) > 0 {
		t.Fatalf("calc: %v", p)
	}
	return validate(&inv, iss, class, a, date, now, DefaultFinalConsumerIDThreshold)
}

func hasProblem(problems []string, s string) bool {
	for _, p := range problems {
		if strings.Contains(p, s) {
			return true
		}
	}
	return false
}

func TestValidateReceptor(t *testing.T) {
	riCust := cust(customers.RegisteredVAT, customers.CUIT, 20002460123)
	if w, p := problemsOf(t, ri, Invoice{Customer: riCust}, ClassA, time.Time{}); len(p) != 0 || len(w) != 1 || !strings.Contains(w[0], "puntos de venta") {
		t.Errorf("factura A válida: %v %v", p, w)
	}
	// A exige CUIT.
	if _, p := problemsOf(t, ri, Invoice{Customer: cust(customers.Monotax, customers.DNI, 11709676)}, ClassA, time.Time{}); !hasProblem(p, "exige la CUIT") {
		t.Errorf("A sin CUIT: %v", p)
	}
	// El receptor no puede ser el emisor.
	if _, p := problemsOf(t, ri, Invoice{Customer: cust(customers.RegisteredVAT, customers.CUIT, ri.CUIT)}, ClassA, time.Time{}); !hasProblem(p, "mismo emisor") {
		t.Errorf("receptor = emisor: %v", p)
	}
	// Consumidor final sin identificar sobre el umbral.
	big := Invoice{Customer: customers.NewFinalConsumer(0, ""), Items: []Item{{Quantity: 1, UnitPrice: 10_000_000, VAT: 21}}}
	if _, p := problemsOf(t, ri, big, ClassB, time.Time{}); !hasProblem(p, "RG 5700") {
		t.Errorf("CF sobre umbral: %v", p)
	}
	small := Invoice{Customer: customers.NewFinalConsumer(0, ""), Items: []Item{{Quantity: 1, UnitPrice: 9_999_999, VAT: 0}}}
	if _, p := problemsOf(t, ri, small, ClassB, time.Time{}); len(p) != 0 {
		t.Errorf("CF bajo umbral: %v", p)
	}
	// Con DNI no hay umbral.
	if _, p := problemsOf(t, ri, Invoice{Customer: customers.NewFinalConsumer(11709676, "Juan"), Items: big.Items}, ClassB, time.Time{}); len(p) != 0 {
		t.Errorf("CF con DNI: %v", p)
	}
	// Aviso: A a monotributista.
	if w, _ := problemsOf(t, ri, Invoice{Customer: cust(customers.Monotax, customers.CUIT, 20002460123)}, ClassA, time.Time{}); len(w) != 2 || !strings.Contains(w[1], "10217") {
		t.Errorf("A a monotributista: %v", w)
	}
}

func TestValidateServicios(t *testing.T) {
	c := customers.NewFinalConsumer(0, "")
	per := &ServicePeriod{From: now.AddDate(0, -1, 0), To: now, DueDate: now.AddDate(0, 0, 10)}
	if _, p := problemsOf(t, mono, Invoice{Customer: c, Concept: Services, Service: per}, ClassC, time.Time{}); len(p) != 0 {
		t.Errorf("servicios válido: %v", p)
	}
	if _, p := problemsOf(t, mono, Invoice{Customer: c, Concept: Services}, ClassC, time.Time{}); !hasProblem(p, "exige Service") {
		t.Errorf("servicios sin período: %v", p)
	}
	if _, p := problemsOf(t, mono, Invoice{Customer: c, Concept: Products, Service: per}, ClassC, time.Time{}); !hasProblem(p, "productos no van") {
		t.Errorf("productos con período: %v", p)
	}
	bad := &ServicePeriod{From: now, To: now.AddDate(0, -1, 0), DueDate: now}
	if _, p := problemsOf(t, mono, Invoice{Customer: c, Concept: Both, Service: bad}, ClassC, time.Time{}); !hasProblem(p, "empieza después") {
		t.Errorf("período invertido: %v", p)
	}
	late := &ServicePeriod{From: now, To: now, DueDate: now.AddDate(0, 0, -1)}
	if _, p := problemsOf(t, mono, Invoice{Customer: c, Concept: Services, Service: late}, ClassC, time.Time{}); !hasProblem(p, "vencimiento de pago") {
		t.Errorf("vencimiento anterior: %v", p)
	}
	if _, p := problemsOf(t, mono, Invoice{Customer: c, Concept: Services, Service: &ServicePeriod{From: now}}, ClassC, time.Time{}); !hasProblem(p, "incompleto") {
		t.Errorf("período incompleto: %v", p)
	}
}

func TestValidateNotas(t *testing.T) {
	c := customers.NewFinalConsumer(0, "")
	rel := &Ref{Class: ClassC, PointOfSale: 1, Number: 5}
	if _, p := problemsOf(t, mono, Invoice{Customer: c, Kind: CreditNote, Related: rel}, ClassC, time.Time{}); len(p) != 0 {
		t.Errorf("NC válida: %v", p)
	}
	if _, p := problemsOf(t, mono, Invoice{Customer: c, Kind: CreditNote}, ClassC, time.Time{}); !hasProblem(p, "exige Related") {
		t.Errorf("NC sin Related: %v", p)
	}
	if _, p := problemsOf(t, mono, Invoice{Customer: c, Kind: DebitNote, Related: &Ref{Class: ClassB, PointOfSale: 1, Number: 5}}, ClassC, time.Time{}); !hasProblem(p, "deben coincidir") {
		t.Errorf("ND de otra clase: %v", p)
	}
	if _, p := problemsOf(t, mono, Invoice{Customer: c, Related: rel}, ClassC, time.Time{}); !hasProblem(p, "no lleva comprobante asociado") {
		t.Errorf("factura con Related: %v", p)
	}
	if _, p := problemsOf(t, mono, Invoice{Customer: c, Kind: CreditNote, Related: &Ref{Class: ClassC}}, ClassC, time.Time{}); !hasProblem(p, "incompleto") {
		t.Errorf("Related incompleto: %v", p)
	}
	if _, p := problemsOf(t, mono, Invoice{Customer: c, Kind: 9}, ClassC, time.Time{}); !hasProblem(p, "desconocido") {
		t.Errorf("tipo desconocido: %v", p)
	}
}

func TestValidateFechaYTotales(t *testing.T) {
	c := customers.NewFinalConsumer(0, "")
	if _, p := problemsOf(t, mono, Invoice{Customer: c}, ClassC, now.AddDate(0, 0, -5)); len(p) != 0 {
		t.Errorf("5 días atrás: %v", p)
	}
	if _, p := problemsOf(t, mono, Invoice{Customer: c}, ClassC, now.AddDate(0, 0, -6)); !hasProblem(p, "ventana") {
		t.Errorf("6 días atrás: %v", p)
	}
	// Servicios: ±10.
	per := &ServicePeriod{From: now, To: now, DueDate: now.AddDate(0, 1, 0)}
	if _, p := problemsOf(t, mono, Invoice{Customer: c, Concept: Services, Service: per}, ClassC, now.AddDate(0, 0, -9)); len(p) != 0 {
		t.Errorf("servicios 9 días atrás: %v", p)
	}
	// Productos: hacia adelante no pasa de mes (18/10 + 5 = 23/10 ok; 29/10 + 5 cruza).
	if _, p := problemsOf(t, mono, Invoice{Customer: c}, ClassC, now.AddDate(0, 0, 5)); len(p) != 0 {
		t.Errorf("5 días adelante mismo mes: %v", p)
	}
	a, pr := calc(&Invoice{Items: []Item{{Quantity: 1, UnitPrice: 10}}}, ClassC)
	if len(pr) > 0 {
		t.Fatal(pr)
	}
	fin := time.Date(2026, 10, 29, 12, 0, 0, 0, arca.ART)
	if _, p := validate(&Invoice{Customer: c, PointOfSale: 1, Items: []Item{{Quantity: 1, UnitPrice: 10}}}, mono, ClassC, a, fin.AddDate(0, 0, 3), fin, DefaultFinalConsumerIDThreshold); !hasProblem(p, "mes siguiente") {
		t.Errorf("cruza de mes: %v", p)
	}
	// Total 0 y total esperado.
	if _, p := problemsOf(t, mono, Invoice{Customer: c, Items: []Item{{Quantity: 1, UnitPrice: 0}}}, ClassC, time.Time{}); !hasProblem(p, "mayor que 0") {
		t.Errorf("total 0: %v", p)
	}
	if _, p := problemsOf(t, mono, Invoice{Customer: c, ExpectedTotal: 1000.01}, ClassC, time.Time{}); len(p) != 0 {
		t.Errorf("esperado dentro de tolerancia: %v", p)
	}
	if _, p := problemsOf(t, mono, Invoice{Customer: c, ExpectedTotal: 1210}, ClassC, time.Time{}); !hasProblem(p, "total esperado") {
		t.Errorf("esperado distinto: %v", p)
	}
}

func TestValidatePuntoDeVenta(t *testing.T) {
	c := customers.NewFinalConsumer(0, "")
	conPtos := &Issuer{CUIT: mono.CUIT, Category: mono.Category, Classes: mono.Classes, PointsOfSale: []PointOfSale{{Number: 1, Kind: "CAE"}, {Number: 2, Blocked: true, Kind: "CAE"}}}
	if w, p := problemsOf(t, conPtos, Invoice{Customer: c, PointOfSale: 1}, ClassC, time.Time{}); len(p) != 0 || len(w) != 0 {
		t.Errorf("pos 1 habilitado: %v %v", p, w)
	}
	if _, p := problemsOf(t, conPtos, Invoice{Customer: c, PointOfSale: 2}, ClassC, time.Time{}); !hasProblem(p, "bloqueado") {
		t.Errorf("pos bloqueado: %v", p)
	}
	if _, p := problemsOf(t, conPtos, Invoice{Customer: c, PointOfSale: 3}, ClassC, time.Time{}); !hasProblem(p, "no está habilitado") {
		t.Errorf("pos inexistente: %v", p)
	}
	a, _ := calc(&Invoice{Items: []Item{{Quantity: 1, UnitPrice: 10}}}, ClassC)
	if _, p := validate(&Invoice{Customer: c, Items: []Item{{Quantity: 1, UnitPrice: 10}}}, mono, ClassC, a, now, now, DefaultFinalConsumerIDThreshold); !hasProblem(p, "falta el punto de venta") {
		t.Errorf("sin pos: %v", p)
	}
}

func TestDayMedianocheEnSuZona(t *testing.T) {
	// Una fecha sin hora (medianoche en su zona: time.Parse(time.DateOnly), JSON
	// "2026-10-01T00:00:00Z") es ese día calendario, no el anterior en Argentina.
	for _, tc := range []struct {
		in   time.Time
		want string
	}{
		{time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), "2026-10-01"},
		{time.Date(2026, 10, 31, 0, 0, 0, 0, time.UTC), "2026-10-31"},
		{time.Date(2026, 10, 19, 1, 0, 0, 0, time.UTC), "2026-10-18"}, // con hora: el día argentino
		{time.Date(2026, 10, 1, 0, 0, 0, 0, arca.ART), "2026-10-01"},
	} {
		if got := day(tc.in).Format(time.DateOnly); got != tc.want || day(tc.in).Location() != arca.ART {
			t.Errorf("day(%s) = %s, quiero %s", tc.in, got, tc.want)
		}
	}
}
