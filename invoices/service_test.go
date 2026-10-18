package invoices

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/customers"
	"github.com/tOMAS-gen/gen-arca/wsfe"
)

type fakeAuth struct{}

func (fakeAuth) Ticket(_ context.Context, s string) (*arca.Ticket, error) {
	return &arca.Ticket{Service: s, Token: "T", Sign: "S"}, nil
}

// fakeARCA imita wsfe: responde según la operación del header SOAPAction.
type fakeARCA struct {
	mu       sync.Mutex
	last     int64             // CbteNro que devuelve FECompUltimoAutorizado
	cae      string            // fixture de FECAESolicitar ("" = aprobada dinámica)
	consulta string            // fixture de FECompConsultar ("602" = no existe)
	ptos     string            // fixture de FEParamGetPtosVenta ("602" = vacío)
	broken   map[string]bool   // operaciones que responden basura (simula caída)
	calls    map[string]int    // llamadas por operación
	requests map[string]string // último request por operación
}

const envelope602 = `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><%[1]sResponse xmlns="http://ar.gov.afip.dif.FEV1/"><%[1]sResult><Errors><Err><Code>602</Code><Msg>No existen datos en nuestros registros.</Msg></Err></Errors></%[1]sResult></%[1]sResponse></soap:Body></soap:Envelope>`

var reTag = regexp.MustCompile(`<(CbteDesde|DocTipo|DocNro|CbteFch|Concepto)>([^<]*)</`)

func (f *fakeARCA) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	op := strings.Trim(strings.TrimPrefix(r.Header.Get("SOAPAction"), `"http://ar.gov.afip.dif.FEV1/`), `"`)
	f.mu.Lock()
	f.calls[op]++
	f.requests[op] = string(body)
	f.mu.Unlock()
	if f.broken[op] {
		w.WriteHeader(500)
		io.WriteString(w, "boom")
		return
	}
	fixture := func(name string) {
		b, err := os.ReadFile("../wsfe/testdata/" + name)
		if err != nil {
			panic(err)
		}
		w.Write(b)
	}
	switch op {
	case "FEParamGetPtosVenta":
		if f.ptos == "602" || f.ptos == "" {
			fmt.Fprintf(w, envelope602, op)
			return
		}
		fixture(f.ptos)
	case "FECompUltimoAutorizado":
		fmt.Fprintf(w, `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><FECompUltimoAutorizadoResponse xmlns="http://ar.gov.afip.dif.FEV1/"><FECompUltimoAutorizadoResult><PtoVta>1</PtoVta><CbteTipo>11</CbteTipo><CbteNro>%d</CbteNro></FECompUltimoAutorizadoResult></FECompUltimoAutorizadoResponse></soap:Body></soap:Envelope>`, f.last)
	case "FECAESolicitar":
		if f.cae != "" {
			fixture(f.cae)
			return
		}
		vals := map[string]string{}
		for _, m := range reTag.FindAllStringSubmatch(string(body), -1) {
			if _, done := vals[m[1]]; !done {
				vals[m[1]] = m[2]
			}
		}
		fmt.Fprintf(w, `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><FECAESolicitarResponse xmlns="http://ar.gov.afip.dif.FEV1/"><FECAESolicitarResult>`+
			`<FeCabResp><Cuit>20436823658</Cuit><PtoVta>1</PtoVta><CbteTipo>11</CbteTipo><FchProceso>20261018120000</FchProceso><CantReg>1</CantReg><Resultado>A</Resultado><Reproceso>N</Reproceso></FeCabResp>`+
			`<FeDetResp><FECAEDetResponse><Concepto>%s</Concepto><DocTipo>%s</DocTipo><DocNro>%s</DocNro><CbteDesde>%s</CbteDesde><CbteHasta>%s</CbteHasta><CbteFch>%s</CbteFch><Resultado>A</Resultado><CAE>75123456789012</CAE><CAEFchVto>20261028</CAEFchVto>`+
			`<Observaciones><Obs><Code>10217</Code><Msg>El crédito fiscal discriminado…</Msg></Obs></Observaciones></FECAEDetResponse></FeDetResp>`+
			`</FECAESolicitarResult></FECAESolicitarResponse></soap:Body></soap:Envelope>`,
			vals["Concepto"], vals["DocTipo"], vals["DocNro"], vals["CbteDesde"], vals["CbteDesde"], vals["CbteFch"])
	case "FECompConsultar":
		if f.consulta == "602" || f.consulta == "" {
			fmt.Fprintf(w, envelope602, op)
			return
		}
		fixture(f.consulta)
	default:
		w.WriteHeader(500)
		fmt.Fprintf(w, "operación no simulada %q", op)
	}
}

func newService(t *testing.T, f *fakeARCA, cfg Config) *Service {
	t.Helper()
	if f.calls == nil {
		f.calls, f.requests = map[string]int{}, map[string]string{}
	}
	srv := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(srv.Close)
	cfg.URL = srv.URL
	if cfg.CUIT == 0 {
		cfg.CUIT = 20436823658
	}
	s := New(fakeAuth{}, cfg)
	s.now = func() time.Time { return time.Date(2026, 10, 18, 15, 0, 0, 0, arca.ART) }
	return s
}

func wantIn(t *testing.T, body string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(body, p) {
			t.Errorf("request sin %q:\n%s", p, body)
		}
	}
}

func TestIssuerConCategoriaFija(t *testing.T) {
	f := &fakeARCA{ptos: "FEParamGetPtosVenta.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	iss, err := s.Issuer(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if iss.CUIT != 20436823658 || iss.Category != customers.Monotax || len(iss.Classes) != 1 || !iss.CanIssue(ClassC) || iss.CanIssue(ClassA) {
		t.Errorf("emisor: %+v", iss)
	}
	if len(iss.PointsOfSale) != 2 || iss.PointsOfSale[0].Number != 1 || iss.PointsOfSale[0].Blocked || !iss.PointsOfSale[1].Blocked || iss.PointsOfSale[1].Kind != "CAEA" {
		t.Errorf("puntos de venta: %+v", iss.PointsOfSale)
	}
	// Cache: la segunda vez no consulta.
	if _, err := s.Issuer(context.Background()); err != nil || f.calls["FEParamGetPtosVenta"] != 1 {
		t.Errorf("cache: %v llamadas %d", err, f.calls["FEParamGetPtosVenta"])
	}
	// Sin puntos de venta en ARCA (602) → lista vacía, no error.
	s2 := newService(t, &fakeARCA{}, Config{IssuerCategory: customers.RegisteredVAT})
	if iss, err := s2.Issuer(context.Background()); err != nil || len(iss.PointsOfSale) != 0 || len(iss.Classes) != 2 {
		t.Errorf("sin puntos de venta: %+v %v", iss, err)
	}
	// Sin categoría ni Customers → error claro.
	s3 := newService(t, &fakeARCA{}, Config{})
	if _, err := s3.Issuer(context.Background()); err == nil || !strings.Contains(err.Error(), "IssuerCategory") {
		t.Errorf("sin emisor: %v", err)
	}
	// Condición que no factura.
	s4 := newService(t, &fakeARCA{}, Config{IssuerCategory: customers.FinalConsumer})
	if _, err := s4.Issuer(context.Background()); err == nil {
		t.Error("consumidor final no emite")
	}
}

func TestIssueFacturaC(t *testing.T) {
	f := &fakeARCA{last: 7}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	inv := Invoice{
		PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""), PricesIncludeVAT: true,
		Items: []Item{{Description: "Mouse", Quantity: 2, UnitPrice: 12100, VAT: 21}, {Description: "Cable", Quantity: 1, UnitPrice: 800, VAT: 10.5}},
	}
	tot, err := s.Preview(context.Background(), inv)
	if err != nil {
		t.Fatal(err)
	}
	if tot.Class != ClassC || tot.Type != 11 || tot.Subtotal != 25000 || tot.VAT != 0 || tot.Total != 25000 || len(tot.Warnings) != 1 {
		t.Errorf("preview: %+v", tot)
	}
	if f.calls["FECAESolicitar"] != 0 || f.calls["FECompUltimoAutorizado"] != 0 {
		t.Error("Preview no debe emitir ni numerar")
	}
	res, err := s.Issue(context.Background(), inv)
	if err != nil {
		t.Fatal(err)
	}
	req := f.requests["FECAESolicitar"]
	wantIn(t, req,
		`<FeCabReq><CantReg>1</CantReg><PtoVta>1</PtoVta><CbteTipo>11</CbteTipo></FeCabReq>`,
		`<Concepto>1</Concepto><DocTipo>99</DocTipo><DocNro>0</DocNro><CbteDesde>8</CbteDesde><CbteHasta>8</CbteHasta><CbteFch>20261018</CbteFch>`,
		`<ImpTotal>25000.00</ImpTotal><ImpTotConc>0.00</ImpTotConc><ImpNeto>25000.00</ImpNeto><ImpOpEx>0.00</ImpOpEx><ImpTrib>0.00</ImpTrib><ImpIVA>0.00</ImpIVA>`,
		`<MonId>PES</MonId><MonCotiz>1</MonCotiz><CondicionIVAReceptorId>5</CondicionIVAReceptorId></FECAEDetRequest>`)
	if strings.Contains(req, "<Iva>") || strings.Contains(req, "<Tributos>") || strings.Contains(req, "<CbtesAsoc>") {
		t.Errorf("factura C con IVA/tributos/asociados:\n%s", req)
	}
	wantIn(t, f.requests["FECompUltimoAutorizado"], `<PtoVta>1</PtoVta><CbteTipo>11</CbteTipo>`)
	want := Ref{Class: ClassC, Kind: Regular, PointOfSale: 1, Number: 8, Date: time.Date(2026, 10, 18, 0, 0, 0, 0, arca.ART)}
	if !res.Ref.Date.Equal(want.Date) || res.Ref.Class != want.Class || res.Ref.Number != 8 || res.CAE != "75123456789012" || res.CAEExpires.Day() != 28 || res.Totals.Total != 25000 || res.Customer.Type != customers.None || res.Recovered {
		t.Errorf("emitido: %+v", res)
	}
	if len(res.Notes) != 1 || res.Notes[0].Code != 10217 {
		t.Errorf("notas: %+v", res.Notes)
	}
	if res.Ref.String() != "Factura C 0001-00000008" {
		t.Errorf("ref: %s", res.Ref)
	}
}

func TestIssueFacturaAConIVA(t *testing.T) {
	f := &fakeARCA{last: 0, ptos: "FEParamGetPtosVenta.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
	ri := customers.Customer{Name: "Cliente SA", Kind: customers.Company, TaxID: customers.TaxID{Type: customers.CUIT, Number: 20002460123}, Tax: customers.TaxProfile{Category: customers.RegisteredVAT, Active: true}}
	inv := Invoice{
		PointOfSale: 1, Customer: ri, Date: time.Date(2026, 10, 17, 0, 0, 0, 0, arca.ART),
		Items:         []Item{{Quantity: 1, UnitPrice: 100, VAT: 21}, {Quantity: 1, UnitPrice: 50, VAT: 10.5}},
		Taxes:         []Tax{{Kind: OtherTax, Description: "Impuesto Municipal Matanza", Base: 150, Rate: 5.2}},
		ExpectedTotal: 184.05,
	}
	res, err := s.Issue(context.Background(), inv)
	if err != nil {
		t.Fatal(err)
	}
	wantIn(t, f.requests["FECAESolicitar"],
		`<CbteTipo>1</CbteTipo>`, `<DocTipo>80</DocTipo><DocNro>20002460123</DocNro><CbteDesde>1</CbteDesde><CbteHasta>1</CbteHasta><CbteFch>20261017</CbteFch>`,
		`<ImpTotal>184.05</ImpTotal><ImpTotConc>0.00</ImpTotConc><ImpNeto>150.00</ImpNeto><ImpOpEx>0.00</ImpOpEx><ImpTrib>7.80</ImpTrib><ImpIVA>26.25</ImpIVA>`,
		`<CondicionIVAReceptorId>1</CondicionIVAReceptorId>`,
		`<Tributos><Tributo><Id>99</Id><Desc>Impuesto Municipal Matanza</Desc><BaseImp>150.00</BaseImp><Alic>5.2</Alic><Importe>7.80</Importe></Tributo></Tributos>`,
		`<Iva><AlicIva><Id>4</Id><BaseImp>50.00</BaseImp><Importe>5.25</Importe></AlicIva><AlicIva><Id>5</Id><BaseImp>100.00</BaseImp><Importe>21.00</Importe></AlicIva></Iva>`)
	if res.Totals.Class != ClassA || res.Totals.Type != 1 || res.Totals.VATContained != 0 || len(res.Totals.Warnings) != 0 || res.Customer.Number != 20002460123 {
		t.Errorf("emitido: %+v", res)
	}
	// Consumidor final → B, con IVA contenido.
	tot, err := s.Preview(context.Background(), Invoice{PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""), PricesIncludeVAT: true, Items: []Item{{Quantity: 1, UnitPrice: 121, VAT: 21}}})
	if err != nil || tot.Class != ClassB || tot.Type != 6 || tot.VATContained != 21 || tot.Total != 121 {
		t.Errorf("B: %+v %v", tot, err)
	}
}

func TestIssueValidacionesNoLlaman(t *testing.T) {
	f := &fakeARCA{last: 7}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	cases := map[string]Invoice{
		"sin ítems":             {PointOfSale: 1, Customer: customers.NewFinalConsumer(0, "")},
		"cliente sin condición": {PointOfSale: 1, Customer: customers.Customer{TaxID: customers.TaxID{Type: customers.CUIT, Number: 20002460123}}, Items: []Item{{Quantity: 1, UnitPrice: 10}}},
		"total esperado":        {PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""), Items: []Item{{Quantity: 1, UnitPrice: 10}}, ExpectedTotal: 11},
		"NC sin Related":        {PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""), Kind: CreditNote, Items: []Item{{Quantity: 1, UnitPrice: 10}}},
	}
	for name, inv := range cases {
		_, err := s.Issue(context.Background(), inv)
		var ve *ValidationError
		if !errors.As(err, &ve) || len(ve.Problems) == 0 {
			t.Errorf("%s: esperaba *ValidationError, got %v", name, err)
		}
	}
	if f.calls["FECAESolicitar"] != 0 || f.calls["FECompUltimoAutorizado"] != 0 {
		t.Error("una factura inválida no debe llegar a ARCA")
	}
}

func TestIssueRechazado(t *testing.T) {
	f := &fakeARCA{last: 3, cae: "FECAESolicitar_rechazada.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	_, err := s.Issue(context.Background(), Invoice{PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""), Items: []Item{{Quantity: 1, UnitPrice: 10}}})
	var rej *RejectedError
	if !errors.As(err, &rej) || !rej.Has(10016) || !rej.Has(10030) || rej.Ref.Number != 4 || len(rej.Errors) != 0 {
		t.Fatalf("esperaba *RejectedError con observaciones, got %v", err)
	}
	if !strings.Contains(err.Error(), "Factura C 0001-00000004") || !strings.Contains(err.Error(), "10016") {
		t.Errorf("mensaje: %v", err)
	}
	// Errores generales (punto de venta no empadronado…).
	f.cae = "FECAESolicitar_errores.xml"
	_, err = s.Issue(context.Background(), Invoice{PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""), Items: []Item{{Quantity: 1, UnitPrice: 10}}})
	if !errors.As(err, &rej) || !rej.Has(1005) || !rej.Has(10002) || len(rej.Observations) != 0 {
		t.Fatalf("esperaba *RejectedError con errores, got %v", err)
	}
}

func TestIssueRecuperaTrasCaida(t *testing.T) {
	// ARCA no responde al emitir, pero el comprobante quedó registrado: se recupera.
	f := &fakeARCA{last: 0, broken: map[string]bool{"FECAESolicitar": true}, consulta: "FECompConsultar.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
	ri := customers.Customer{TaxID: customers.TaxID{Type: customers.CUIT, Number: 20111111112}, Tax: customers.TaxProfile{Category: customers.RegisteredVAT}}
	inv := Invoice{PointOfSale: 12, Customer: ri, Items: []Item{{Quantity: 1, UnitPrice: 100, VAT: 21}, {Quantity: 1, UnitPrice: 50, VAT: 10.5}}, Taxes: []Tax{{Kind: OtherTax, Description: "x", Base: 150, Rate: 5.2}}}
	res, err := s.Issue(context.Background(), inv)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Recovered || res.CAE != "41124578989845" || res.Ref.Number != 1 || res.Totals.Total != 184.05 || f.calls["FECompConsultar"] != 1 {
		t.Errorf("recuperado: %+v", res)
	}
	// Si lo consultado no coincide (otro receptor), es error y pide verificar.
	inv.Customer.TaxID.Number = 20002460123
	_, err = s.Issue(context.Background(), inv)
	if err == nil || !strings.Contains(err.Error(), "verificar con Get") {
		t.Errorf("sin coincidencia: %v", err)
	}
	var rej *RejectedError
	if errors.As(err, &rej) {
		t.Error("una caída no es un rechazo")
	}
}

func TestGetYNextNumber(t *testing.T) {
	f := &fakeARCA{last: 41, consulta: "FECompConsultar.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
	n, err := s.NextNumber(context.Background(), 12, ClassA, Regular)
	if err != nil || n != 42 {
		t.Errorf("próximo: %d %v", n, err)
	}
	wantIn(t, f.requests["FECompUltimoAutorizado"], `<PtoVta>12</PtoVta><CbteTipo>1</CbteTipo>`)
	if _, err := s.NextNumber(context.Background(), 1, "Z", Regular); err == nil {
		t.Error("clase inválida")
	}
	got, err := s.Get(context.Background(), Ref{Class: ClassA, PointOfSale: 12, Number: 1})
	if err != nil {
		t.Fatal(err)
	}
	wantIn(t, f.requests["FECompConsultar"], `<FeCompConsReq><CbteTipo>1</CbteTipo><CbteNro>1</CbteNro><PtoVta>12</PtoVta></FeCompConsReq>`)
	if got.CAE != "41124578989845" || got.Ref.String() != "Factura A 0012-00000001" || got.Date.Format(time.DateOnly) != "2010-09-03" || got.CAEExpires.Format(time.DateOnly) != "2010-09-13" {
		t.Errorf("get: %+v", got)
	}
	tt := got.Totals
	if tt.Class != ClassA || tt.Type != 1 || tt.Subtotal != 150 || tt.VAT != 26.25 || tt.OtherTaxes != 7.8 || tt.Total != 184.05 || len(tt.VATByRate) != 2 || tt.VATByRate[1].Rate != 10.5 || tt.VATByRate[1].Amount != 5.25 {
		t.Errorf("totales: %+v", tt)
	}
	if got.Customer.Type != customers.CUIT || got.Customer.Number != 20111111112 {
		t.Errorf("receptor: %+v", got.Customer)
	}
	f.consulta = "602"
	if _, err := s.Get(context.Background(), Ref{Class: ClassA, PointOfSale: 12, Number: 999}); !errors.Is(err, ErrNotFound) {
		t.Errorf("inexistente: %v", err)
	}
}

func TestIssueNotaDeCreditoConAsociado(t *testing.T) {
	f := &fakeARCA{last: 9, consulta: "FECompConsultar.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
	ri := customers.Customer{TaxID: customers.TaxID{Type: customers.CUIT, Number: 20111111112}, Tax: customers.TaxProfile{Category: customers.RegisteredVAT}}
	// Sin fecha en Related: la busca con Get.
	nc := Invoice{PointOfSale: 12, Customer: ri, Kind: CreditNote, Related: &Ref{Class: ClassA, PointOfSale: 12, Number: 1}, Items: []Item{{Quantity: 1, UnitPrice: 100, VAT: 21}}}
	res, err := s.Issue(context.Background(), nc)
	if err != nil {
		t.Fatal(err)
	}
	wantIn(t, f.requests["FECAESolicitar"], `<CbteTipo>3</CbteTipo>`, `<CbteDesde>10</CbteDesde>`,
		`<CbtesAsoc><CbteAsoc><Tipo>1</Tipo><PtoVta>12</PtoVta><Nro>1</Nro><Cuit>20436823658</Cuit><CbteFch>20100903</CbteFch></CbteAsoc></CbtesAsoc>`)
	if f.calls["FECompConsultar"] != 1 || res.Ref.Kind != CreditNote || res.Ref.String() != "Nota de Crédito A 0012-00000010" {
		t.Errorf("NC: %+v (consultas %d)", res, f.calls["FECompConsultar"])
	}
	// Con fecha en Related no consulta.
	nd := nc
	nd.Kind, nd.Related = DebitNote, &Ref{Class: ClassA, PointOfSale: 12, Number: 1, Date: time.Date(2010, 9, 3, 0, 0, 0, 0, arca.ART)}
	if _, err := s.Issue(context.Background(), nd); err != nil || f.calls["FECompConsultar"] != 1 {
		t.Errorf("ND: %v (consultas %d)", err, f.calls["FECompConsultar"])
	}
	wantIn(t, f.requests["FECAESolicitar"], `<CbteTipo>2</CbteTipo>`, `<CbteFch>20100903</CbteFch></CbteAsoc>`)
}

func TestCancel(t *testing.T) {
	f := &fakeARCA{last: 4, consulta: "FECompConsultar.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
	res, err := s.Cancel(context.Background(), Ref{Class: ClassA, PointOfSale: 12, Number: 1})
	if err != nil {
		t.Fatal(err)
	}
	req := f.requests["FECAESolicitar"]
	wantIn(t, req,
		`<FeCabReq><CantReg>1</CantReg><PtoVta>12</PtoVta><CbteTipo>3</CbteTipo></FeCabReq>`,
		`<Concepto>1</Concepto><DocTipo>80</DocTipo><DocNro>20111111112</DocNro><CbteDesde>5</CbteDesde><CbteHasta>5</CbteHasta><CbteFch>20261018</CbteFch>`,
		`<ImpTotal>184.05</ImpTotal><ImpTotConc>0.00</ImpTotConc><ImpNeto>150.00</ImpNeto><ImpOpEx>0.00</ImpOpEx><ImpTrib>7.80</ImpTrib><ImpIVA>26.25</ImpIVA>`,
		`<CondicionIVAReceptorId>1</CondicionIVAReceptorId>`,
		`<CbtesAsoc><CbteAsoc><Tipo>1</Tipo><PtoVta>12</PtoVta><Nro>1</Nro><Cuit>20436823658</Cuit><CbteFch>20100903</CbteFch></CbteAsoc></CbtesAsoc>`,
		`<Tributos><Tributo><Id>99</Id><Desc>Impuesto Municipal Matanza</Desc>`,
		`<Iva><AlicIva><Id>5</Id><BaseImp>100.00</BaseImp><Importe>21.00</Importe></AlicIva><AlicIva><Id>4</Id><BaseImp>50.00</BaseImp><Importe>5.25</Importe></AlicIva></Iva>`)
	if res.Ref.Kind != CreditNote || res.Ref.Class != ClassA || res.Ref.Number != 5 || res.Totals.Type != 3 || res.Totals.Total != 184.05 || res.Customer.Number != 20111111112 {
		t.Errorf("NC espejo: %+v", res)
	}
	// Una NC no se anula con Cancel.
	var ve *ValidationError
	if _, err := s.Cancel(context.Background(), Ref{Class: ClassA, Kind: CreditNote, PointOfSale: 12, Number: 5}); !errors.As(err, &ve) {
		t.Errorf("cancelar NC: %v", err)
	}
	f.consulta = "602"
	if _, err := s.Cancel(context.Background(), Ref{Class: ClassA, PointOfSale: 12, Number: 77}); !errors.Is(err, ErrNotFound) {
		t.Errorf("inexistente: %v", err)
	}
}

// wsfeComprobante arma un comprobante consultado mínimo.
type wsfeComprobante struct {
	DocTipo int
	DocNro  int64
	Cond    int
}

func (w *wsfeComprobante) c() *wsfe.Comprobante {
	c := &wsfe.Comprobante{}
	c.DocTipo, c.DocNro, c.CondicionIVAReceptorId = w.DocTipo, w.DocNro, w.Cond
	return c
}

func TestReceiverCondition(t *testing.T) {
	s := newService(t, &fakeARCA{}, Config{IssuerCategory: customers.RegisteredVAT})
	ctx := context.Background()
	// Sin dato de ARCA y sin identificar en B → consumidor final.
	c := &wsfeComprobante{DocTipo: 99}
	if cond, err := s.receiverCondition(ctx, c.c(), ClassB); err != nil || cond != 5 {
		t.Errorf("99 en B: %d %v", cond, err)
	}
	// Con DNI no se adivina.
	var ve *ValidationError
	if _, err := s.receiverCondition(ctx, (&wsfeComprobante{DocTipo: 96}).c(), ClassB); !errors.As(err, &ve) {
		t.Errorf("96: %v", err)
	}
	// Con CUIT y sin Customers tampoco.
	if _, err := s.receiverCondition(ctx, (&wsfeComprobante{DocTipo: 80, DocNro: 20002460123}).c(), ClassA); !errors.As(err, &ve) {
		t.Errorf("80 sin padrón: %v", err)
	}
	// Lo que guardó ARCA manda.
	if cond, err := s.receiverCondition(ctx, (&wsfeComprobante{DocTipo: 96, Cond: 4}).c(), ClassB); err != nil || cond != 4 {
		t.Errorf("con dato: %d %v", cond, err)
	}
}
