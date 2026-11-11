package invoices

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/tOMAS-gen/gen-arca/customers"
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
)

// La regla del dueño (11-11-2026): un responsable inscripto le hace A o «B como consumidor
// final» a un responsable inscripto o a un monotributista, y B a un consumidor final; un
// monotributista o exento hace C a cualquiera. Exento, no alcanzado, no categorizado,
// exterior e IVA liberado reciben B de un RI y C de un monotributista (tabla de ARCA).
func TestOptionsTodasLasCombinaciones(t *testing.T) {
	type opt struct {
		class Class
		as    customers.Category
		fc    bool
	}
	aOrB := func(c customers.Category) []opt {
		return []opt{{ClassA, c, false}, {ClassB, customers.FinalConsumer, true}}
	}
	onlyB := func(c customers.Category) []opt { return []opt{{ClassB, c, false}} }
	onlyC := func(c customers.Category) []opt { return []opt{{ClassC, c, false}} }
	receptors := []customers.Category{
		customers.RegisteredVAT, customers.Monotax, customers.SocialMonotax, customers.PromotedIndependentWorker,
		customers.FinalConsumer, customers.Exempt, customers.NotSubject, customers.NonCategorized,
		customers.ForeignCustomer, customers.ForeignSupplier, customers.VATReleased,
	}
	issuers := []struct {
		cat  customers.Category
		want func(customers.Category) []opt
	}{
		{customers.RegisteredVAT, func(c customers.Category) []opt {
			if monotaxCategories[c] || c == customers.RegisteredVAT {
				return aOrB(c)
			}
			return onlyB(c)
		}},
		{customers.Monotax, onlyC},
		{customers.SocialMonotax, onlyC},
		{customers.PromotedIndependentWorker, onlyC},
		{customers.Exempt, onlyC},
	}
	for _, is := range issuers {
		classes, _ := classesFor(is.cat)
		iss := &Issuer{CUIT: 20436823658, Category: is.cat, Classes: classes}
		for _, rc := range receptors {
			c := cust(rc, customers.CUIT, 20002460123)
			got, err := iss.Options(c)
			if err != nil {
				t.Errorf("%s → %s: %v", is.cat, rc, err)
				continue
			}
			want := is.want(rc)
			if len(got) != len(want) {
				t.Errorf("%s → %s: %d opciones %+v, quiero %+v", is.cat, rc, len(got), got, want)
				continue
			}
			for i, w := range want {
				g := got[i]
				if g.Class != w.class || g.As != w.as || g.AsFinalConsumer != w.fc || g.Customer.Tax.Category != w.as ||
					g.Customer.TaxID != c.TaxID || g.Customer.Name != c.Name {
					t.Errorf("%s → %s opción %d: %+v, quiero %+v", is.cat, rc, i, g, w)
				}
			}
			// La primera opción es la de siempre (la que se usa sin Class).
			if first, err := classFor(iss, c); err != nil || first != got[0].Class {
				t.Errorf("%s → %s: la primera opción %s no es la de classFor %s %v", is.cat, rc, got[0].Class, first, err)
			}
		}
	}
	// Un consumidor final (u otra condición que no factura) no emite: error, como antes.
	for _, cat := range []customers.Category{customers.FinalConsumer, customers.NotSubject, customers.Unknown} {
		if _, err := classesFor(cat); err == nil {
			t.Errorf("un emisor %s no factura", cat)
		}
	}
	// Cliente sin condición: error, no se adivina.
	if _, err := ri.Options(cust(customers.Unknown, customers.CUIT, 20002460123)); err == nil {
		t.Error("cliente sin condición: esperaba error")
	}
}

func TestAsFinalConsumerConservaElDocumento(t *testing.T) {
	c := cust(customers.RegisteredVAT, customers.CUIT, 20002460123)
	c.Address.Street = "Calle 1"
	fc := c.AsFinalConsumer()
	if fc.Tax.Category != customers.FinalConsumer || fc.TaxID != c.TaxID || fc.Name != c.Name || fc.Address != c.Address || !fc.Tax.Active {
		t.Errorf("AsFinalConsumer: %+v", fc)
	}
	if c.Tax.Category != customers.RegisteredVAT {
		t.Error("AsFinalConsumer no puede cambiar el original")
	}
}

func TestIssueBComoConsumidorFinal(t *testing.T) {
	f := &fakeARCA{}
	s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
	c := cust(customers.RegisteredVAT, customers.CUIT, 20002460123)
	opts, err := s.Options(context.Background(), c)
	if err != nil || len(opts) != 2 || !opts[1].AsFinalConsumer {
		t.Fatalf("opciones: %+v %v", opts, err)
	}
	inv := Invoice{PointOfSale: 1, Class: opts[1].Class, Customer: opts[1].Customer, PricesIncludeVAT: true, Items: []Item{{Description: "x", Quantity: 1, UnitPrice: 121, VAT: 21}}}
	res, err := s.Issue(context.Background(), inv)
	if err != nil {
		t.Fatal(err)
	}
	wantIn(t, f.requests["FECAESolicitar"], "<CbteTipo>6</CbteTipo>", "<DocTipo>80</DocTipo><DocNro>20002460123</DocNro>", "<CondicionIVAReceptorId>5</CondicionIVAReceptorId>")
	if res.Ref.Class != ClassB || res.Totals.Type != 6 || res.Totals.VATContained != 21 {
		t.Errorf("emitido: %+v", res)
	}
}

func TestClassPedidaInvalida(t *testing.T) {
	ctx := context.Background()
	items := []Item{{Description: "x", Quantity: 1, UnitPrice: 121, VAT: 21}}
	riCust := cust(customers.RegisteredVAT, customers.CUIT, 20002460123)
	cases := []struct {
		name   string
		issuer customers.Category
		inv    Invoice
		want   string
	}{
		{"B a un RI sin convertir", customers.RegisteredVAT, Invoice{Class: ClassB, Customer: riCust}, "AsFinalConsumer()"},
		{"B a un monotributista sin convertir", customers.RegisteredVAT, Invoice{Class: ClassB, Customer: cust(customers.Monotax, customers.CUIT, 20002460123)}, "AsFinalConsumer()"},
		{"A a un consumidor final", customers.RegisteredVAT, Invoice{Class: ClassA, Customer: customers.NewFinalConsumer(30111222, "")}, "no se le puede emitir A"},
		{"C de un RI", customers.RegisteredVAT, Invoice{Class: ClassC, Customer: riCust}, "no emite comprobantes C"},
		{"A de un monotributista", customers.Monotax, Invoice{Class: ClassA, Customer: riCust}, "no emite comprobantes A"},
		{"B de un monotributista", customers.Monotax, Invoice{Class: ClassB, Customer: riCust.AsFinalConsumer()}, "no emite comprobantes B"},
		{"clase inventada", customers.RegisteredVAT, Invoice{Class: "Z", Customer: riCust}, "desconocida"},
		{"A sin CUIT", customers.RegisteredVAT, Invoice{Class: ClassA, Customer: cust(customers.RegisteredVAT, customers.DNI, 30111222)}, "exige la CUIT"},
	}
	for _, c := range cases {
		f := &fakeARCA{}
		s := newService(t, f, Config{IssuerCategory: c.issuer})
		c.inv.PointOfSale, c.inv.PricesIncludeVAT, c.inv.Items = 1, true, items
		_, err := s.Issue(ctx, c.inv)
		var ve *ValidationError
		if !errors.As(err, &ve) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v; quiero *ValidationError con %q", c.name, err, c.want)
		}
		if f.calls["FECAESolicitar"] != 0 {
			t.Errorf("%s: llegó a ARCA", c.name)
		}
	}
}

// En una nota con Related y sin Class, la clase sale del comprobante que ajusta: una nota
// sobre una B «como consumidor final» sale B (antes se elegía A para un RI y la
// validación decía que no coincidía con Related).
func TestNotaSobreBComoConsumidorFinal(t *testing.T) {
	f := &fakeARCA{last: 3}
	s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
	riCust := cust(customers.RegisteredVAT, customers.CUIT, 20002460123)
	inv := Invoice{
		PointOfSale: 1, Kind: CreditNote, Customer: riCust.AsFinalConsumer(), PricesIncludeVAT: true,
		Related: &Ref{Class: ClassB, Kind: Regular, PointOfSale: 1, Number: 2, Date: s.now()},
		Items:   []Item{{Description: "x", Quantity: 1, UnitPrice: 121, VAT: 21}},
	}
	res, err := s.Issue(context.Background(), inv)
	if err != nil {
		t.Fatal(err)
	}
	if res.Ref.Class != ClassB || res.Totals.Type != 8 {
		t.Errorf("nota: %+v", res.Ref)
	}
	wantIn(t, f.requests["FECAESolicitar"], "<CbteTipo>8</CbteTipo>", "<CondicionIVAReceptorId>5</CondicionIVAReceptorId>")
	// Con el RI sin convertir: error que dice qué hacer.
	inv.Customer = riCust
	var ve *ValidationError
	if _, err := s.Preview(context.Background(), inv); !errors.As(err, &ve) || !strings.Contains(err.Error(), "AsFinalConsumer()") {
		t.Errorf("nota con RI sin convertir: %v", err)
	}
	// Una nota sobre una A sigue saliendo A.
	inv.Related.Class = ClassA
	if tot, err := s.Preview(context.Background(), inv); err != nil || tot.Class != ClassA {
		t.Errorf("nota sobre A: %+v %v", tot, err)
	}
}

// Cancel de una B emitida a una CUIT como consumidor final, cuando ARCA no devuelve la
// condición guardada: el padrón dice que el receptor no recibe B (acá monotributista;
// pasa igual con un RI), así que esa B solo pudo salir como consumidor final, y la nota
// de crédito va con condición 5. Con la condición del padrón ARCA la rechazaría (10243).
func TestCancelBComoConsumidorFinal(t *testing.T) {
	fixture, err := os.ReadFile("../wsfe/testdata/FECompConsultar.xml")
	if err != nil {
		t.Fatal(err)
	}
	consulta := strings.Replace(string(fixture), "<CondicionIVAReceptorId>1</CondicionIVAReceptorId>", "", 1)
	consulta = strings.Replace(consulta, "<DocNro>20111111112</DocNro>", "<DocNro>20002460123</DocNro>", 1)
	padron, err := os.ReadFile("../padron/constancia/testdata/getPersona_v2.xml")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, string(padron)) }))
	t.Cleanup(srv.Close)
	cs := customers.New(fakeAuth{}, customers.Config{CUIT: 20436823658, TestHook: testhook.URLs(nil, map[testhook.Service]string{
		testhook.Constancia: srv.URL, testhook.A4: "http://127.0.0.1:0", testhook.A13: "http://127.0.0.1:0",
	})})
	f := &fakeARCA{last: 4, consultaXML: consulta}
	s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT, Customers: cs})
	res, err := s.Cancel(context.Background(), Ref{Class: ClassB, PointOfSale: 12, Number: 1})
	if err != nil {
		t.Fatal(err)
	}
	wantIn(t, f.requests["FECAESolicitar"], "<CbteTipo>8</CbteTipo>", "<DocTipo>80</DocTipo><DocNro>20002460123</DocNro>", "<CondicionIVAReceptorId>5</CondicionIVAReceptorId>")
	if res.Ref.Class != ClassB || res.Ref.Kind != CreditNote {
		t.Errorf("nota: %+v", res.Ref)
	}
	// Una A al mismo receptor conserva la condición del padrón (monotributista, 6).
	f2 := &fakeARCA{last: 4, consultaXML: consulta}
	s2 := newService(t, f2, Config{IssuerCategory: customers.RegisteredVAT, Customers: cs})
	if _, err := s2.Cancel(context.Background(), Ref{Class: ClassA, PointOfSale: 12, Number: 1}); err != nil {
		t.Fatal(err)
	}
	wantIn(t, f2.requests["FECAESolicitar"], "<CbteTipo>3</CbteTipo>", "<CondicionIVAReceptorId>6</CondicionIVAReceptorId>")
}
