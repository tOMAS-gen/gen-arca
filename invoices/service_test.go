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
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
	"github.com/tOMAS-gen/gen-arca/wsfe"
)

type fakeAuth struct{}

func (fakeAuth) Ticket(_ context.Context, s string) (*arca.Ticket, error) {
	return &arca.Ticket{Service: s, Token: "T", Sign: "S"}, nil
}

// fakeARCA imita wsfe: responde según la operación del header SOAPAction.
type fakeARCA struct {
	mu           sync.Mutex
	last         int64           // CbteNro que devuelve FECompUltimoAutorizado
	cae          string          // fixture de FECAESolicitar ("" = aprobada dinámica)
	script       []string        // fixtures de FECAESolicitar por llamada, en orden ("" = dinámica); vacío usa cae
	strict       bool            // la aprobación dinámica exige CbteDesde == last+1 (si no, rechazo 10016) y avanza last
	consulta     string          // fixture de FECompConsultar ("602" = no existe)
	consultaXML  string          // respuesta de FECompConsultar armada por el test (pisa consulta)
	ptos         string          // fixture de FEParamGetPtosVenta ("602" = vacío)
	noActivities bool            // FEParamGetActividades responde 602 (sin actividades)
	broken       map[string]bool // operaciones que responden basura (simula caída)
	failFirst    map[string]int  // cuántas primeras llamadas de cada operación responden basura
	slow         map[string]time.Duration
	fault        bool // FECAESolicitar responde un SOAP Fault (faultCode, default soap:Server)
	faultCode    string
	onConsult    func()             // gancho antes de responder FECompConsultar
	onIssue      func(n int)        // gancho al recibir el FECAESolicitar número n (1, 2…)
	ptosFor      func(n int) string // si está, elige el fixture del FEParamGetPtosVenta número n (pisa ptos)
	calls        map[string]int     // llamadas por operación
	requests     map[string]string  // último request por operación
}

const envelope602 = `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><%[1]sResponse xmlns="http://ar.gov.afip.dif.FEV1/"><%[1]sResult><Errors><Err><Code>602</Code><Msg>No existen datos en nuestros registros.</Msg></Err></Errors></%[1]sResult></%[1]sResponse></soap:Body></soap:Envelope>`

const envelopeFault = `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><soap:Fault><faultcode>soap:Server</faultcode><faultstring>Server was unable to process request</faultstring></soap:Fault></soap:Body></soap:Envelope>`

var reTag = regexp.MustCompile(`<(CbteDesde|DocTipo|DocNro|CbteFch|Concepto)>([^<]*)</`)

func (f *fakeARCA) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	op := strings.Trim(strings.TrimPrefix(r.Header.Get("SOAPAction"), `"http://ar.gov.afip.dif.FEV1/`), `"`)
	f.mu.Lock()
	f.calls[op]++
	n := f.calls[op]
	f.requests[op] = string(body)
	broken := f.broken[op] || n <= f.failFirst[op]
	slow := f.slow[op]
	f.mu.Unlock()
	if slow > 0 {
		time.Sleep(slow)
	}
	if broken {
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
		f.mu.Lock()
		ptos := f.ptos
		f.mu.Unlock()
		if f.ptosFor != nil {
			ptos = f.ptosFor(n)
		}
		if ptos == "602" || ptos == "" {
			fmt.Fprintf(w, envelope602, op)
			return
		}
		fixture(ptos)
	case "FEParamGetActividades":
		if f.noActivities {
			fmt.Fprintf(w, envelope602, op)
			return
		}
		fixture("FEParamGetActividades.xml")
	case "FECompUltimoAutorizado":
		f.mu.Lock()
		last := f.last
		f.mu.Unlock()
		fmt.Fprintf(w, `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><FECompUltimoAutorizadoResponse xmlns="http://ar.gov.afip.dif.FEV1/"><FECompUltimoAutorizadoResult><PtoVta>1</PtoVta><CbteTipo>11</CbteTipo><CbteNro>%d</CbteNro></FECompUltimoAutorizadoResult></FECompUltimoAutorizadoResponse></soap:Body></soap:Envelope>`, last)
	case "FECAESolicitar":
		if f.onIssue != nil {
			f.onIssue(n)
		}
		if f.fault {
			code := f.faultCode
			if code == "" {
				code = "soap:Server"
			}
			w.WriteHeader(500)
			io.WriteString(w, strings.Replace(envelopeFault, "soap:Server", code, 1))
			return
		}
		fx := f.cae
		if len(f.script) > 0 {
			fx = ""
			if n-1 < len(f.script) {
				fx = f.script[n-1]
			}
		}
		if fx != "" {
			fixture(fx)
			return
		}
		vals := map[string]string{}
		for _, m := range reTag.FindAllStringSubmatch(string(body), -1) {
			if _, done := vals[m[1]]; !done {
				vals[m[1]] = m[2]
			}
		}
		result := "A"
		obs := `<Observaciones><Obs><Code>10217</Code><Msg>El crédito fiscal discriminado…</Msg></Obs></Observaciones>`
		cae := "75123456789012"
		if f.strict {
			f.mu.Lock()
			if fmt.Sprint(f.last+1) != vals["CbteDesde"] {
				result, cae = "R", ""
				obs = `<Observaciones><Obs><Code>10016</Code><Msg>El numero o fecha del comprobante no se corresponde con el proximo a autorizar</Msg></Obs></Observaciones>`
			} else {
				f.last++
			}
			f.mu.Unlock()
		}
		fmt.Fprintf(w, `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><FECAESolicitarResponse xmlns="http://ar.gov.afip.dif.FEV1/"><FECAESolicitarResult>`+
			`<FeCabResp><Cuit>20436823658</Cuit><PtoVta>1</PtoVta><CbteTipo>11</CbteTipo><FchProceso>20261018120000</FchProceso><CantReg>1</CantReg><Resultado>%[7]s</Resultado><Reproceso>N</Reproceso></FeCabResp>`+
			`<FeDetResp><FECAEDetResponse><Concepto>%[1]s</Concepto><DocTipo>%[2]s</DocTipo><DocNro>%[3]s</DocNro><CbteDesde>%[4]s</CbteDesde><CbteHasta>%[5]s</CbteHasta><CbteFch>%[6]s</CbteFch><Resultado>%[7]s</Resultado><CAE>%[8]s</CAE><CAEFchVto>20261028</CAEFchVto>`+
			`%[9]s</FECAEDetResponse></FeDetResp>`+
			`</FECAESolicitarResult></FECAESolicitarResponse></soap:Body></soap:Envelope>`,
			vals["Concepto"], vals["DocTipo"], vals["DocNro"], vals["CbteDesde"], vals["CbteDesde"], vals["CbteFch"], result, cae, obs)
	case "FECompConsultar":
		if f.onConsult != nil {
			f.onConsult()
		}
		if f.consultaXML != "" {
			io.WriteString(w, f.consultaXML)
			return
		}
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
	cfg.TestHook = testhook.URL(cfg.TestHook, testhook.WSFE, srv.URL)
	if cfg.CUIT == 0 {
		cfg.CUIT = 20436823658
	}
	s := New(fakeAuth{}, cfg)
	s.now = func() time.Time { return time.Date(2026, 10, 18, 15, 0, 0, 0, arca.ART) }
	s.sleep = func(context.Context, time.Duration) error { return nil }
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
	s.now = func() time.Time { return time.Date(2010, 9, 3, 15, 0, 0, 0, arca.ART) } // la fecha del comprobante del fixture
	ri := customers.Customer{TaxID: customers.TaxID{Type: customers.CUIT, Number: 20111111112}, Tax: customers.TaxProfile{Category: customers.RegisteredVAT}}
	inv := Invoice{PointOfSale: 12, Customer: ri, Items: []Item{{Quantity: 1, UnitPrice: 100, VAT: 21}, {Quantity: 1, UnitPrice: 50, VAT: 10.5}}, Taxes: []Tax{{Kind: OtherTax, Description: "x", Base: 150, Rate: 5.2}}}
	res, err := s.Issue(context.Background(), inv)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Recovered || res.CAE != "41124578989845" || res.Ref.Number != 1 || res.Totals.Total != 184.05 || f.calls["FECompConsultar"] != 1 {
		t.Errorf("recuperado: %+v", res)
	}
	// Si lo consultado no coincide (otro receptor), el número lo ocupa otro comprobante:
	// el nuestro no entró. Se re-numera y se reenvía una vez; si el número nuevo también
	// es de otro, se sabe que no se emitió: NumberTakenError (no un rechazo).
	inv.Customer.TaxID.Number = 20002460123
	_, err = s.Issue(context.Background(), inv)
	if !errors.Is(err, ErrNumberTaken) || f.calls["FECAESolicitar"] != 3 {
		t.Errorf("sin coincidencia: %v (emisiones %d)", err, f.calls["FECAESolicitar"])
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

func TestIssueConcurrenteNoDuplicaNumero(t *testing.T) {
	f := &fakeARCA{last: 0, strict: true}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	inv := Invoice{PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""), Items: []Item{{Quantity: 1, UnitPrice: 10}}}
	const n = 10
	results := make(chan *Issued, n)
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		go func() {
			res, err := s.Issue(context.Background(), inv)
			if err != nil {
				errs <- err
				return
			}
			results <- res
		}()
	}
	seen := map[int64]bool{}
	for i := 0; i < n; i++ {
		select {
		case err := <-errs:
			t.Fatalf("emisión concurrente falló: %v", err)
		case res := <-results:
			if seen[res.Ref.Number] {
				t.Errorf("número repetido: %d", res.Ref.Number)
			}
			seen[res.Ref.Number] = true
		}
	}
	if len(seen) != n || f.last != n {
		t.Errorf("números %v, último %d", seen, f.last)
	}
}

func TestIssueReintenta10016UnaVez(t *testing.T) {
	// Otro proceso emitió entre nuestro NextNumber y el envío: ARCA rechaza con 10016 y
	// nada se emitió. Se vuelve a numerar y se reenvía una vez.
	f := &fakeARCA{last: 3, script: []string{"FECAESolicitar_rechazada.xml", ""}}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	inv := Invoice{PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""), Items: []Item{{Quantity: 1, UnitPrice: 10}}}
	f.onConsult = nil
	go func() {}()
	res, err := s.Issue(context.Background(), inv)
	if err != nil {
		t.Fatal(err)
	}
	if f.calls["FECAESolicitar"] != 2 || f.calls["FECompUltimoAutorizado"] != 2 || res.Ref.Number != 4 {
		t.Errorf("llamadas emitir %d, numerar %d, número %d", f.calls["FECAESolicitar"], f.calls["FECompUltimoAutorizado"], res.Ref.Number)
	}
	// Dos 10016 seguidos: rechazo.
	f2 := &fakeARCA{last: 3, script: []string{"FECAESolicitar_rechazada.xml", "FECAESolicitar_rechazada.xml"}}
	s2 := newService(t, f2, Config{IssuerCategory: customers.Monotax})
	_, err = s2.Issue(context.Background(), inv)
	var rej *RejectedError
	if !errors.As(err, &rej) || !rej.Has(10016) || f2.calls["FECAESolicitar"] != 2 {
		t.Errorf("segundo 10016: %v (llamadas %d)", err, f2.calls["FECAESolicitar"])
	}
}

func TestIssue502ReintentaUnaVez(t *testing.T) {
	f := &fakeARCA{last: 3, script: []string{"FECAESolicitar_502.xml", ""}}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	inv := Invoice{PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""), Items: []Item{{Quantity: 1, UnitPrice: 10}}}
	res, err := s.Issue(context.Background(), inv)
	// Antes de reenviar mira una vez si el pedido del 502 entró igual (no entró: 602).
	if err != nil || f.calls["FECAESolicitar"] != 2 || res.Ref.Number != 4 || f.calls["FECompConsultar"] != 1 {
		t.Fatalf("502 una vez: %v (emitir %d, consultar %d)", err, f.calls["FECAESolicitar"], f.calls["FECompConsultar"])
	}
	f2 := &fakeARCA{last: 3, script: []string{"FECAESolicitar_502.xml", "FECAESolicitar_502.xml"}}
	s2 := newService(t, f2, Config{IssuerCategory: customers.Monotax})
	_, err = s2.Issue(context.Background(), inv)
	var we *wsfe.Error
	var rej *RejectedError
	if !errors.As(err, &we) || !we.Has(wsfe.CodeActiveTransaction) || errors.As(err, &rej) {
		t.Errorf("502 dos veces: %v", err)
	}
}

func TestIssue500VaARecuperacion(t *testing.T) {
	// 500/501: no se sabe si ARCA procesó el pedido. Se consulta el comprobante.
	f := &fakeARCA{last: 0, script: []string{"FECAESolicitar_500.xml"}, consulta: "FECompConsultar.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
	ri := customers.Customer{TaxID: customers.TaxID{Type: customers.CUIT, Number: 20111111112}, Tax: customers.TaxProfile{Category: customers.RegisteredVAT}}
	inv := Invoice{PointOfSale: 12, Customer: ri, Date: time.Date(2010, 9, 3, 0, 0, 0, 0, arca.ART), Items: []Item{{Quantity: 1, UnitPrice: 100, VAT: 21}, {Quantity: 1, UnitPrice: 50, VAT: 10.5}}, Taxes: []Tax{{Kind: OtherTax, Description: "x", Base: 150, Rate: 5.2}}}
	s.now = func() time.Time { return time.Date(2010, 9, 3, 15, 0, 0, 0, arca.ART) }
	res, err := s.Issue(context.Background(), inv)
	if err != nil || !res.Recovered || res.CAE != "41124578989845" {
		t.Fatalf("500 recuperado: %+v %v", res, err)
	}
}

func TestIssueRecuperaConCtxVencido(t *testing.T) {
	// El ctx del que llama vence mientras ARCA procesa: la recuperación no puede usar ese
	// ctx (fallaría al instante), usa uno propio.
	f := &fakeARCA{last: 0, slow: map[string]time.Duration{"FECAESolicitar": 150 * time.Millisecond}, consulta: "FECompConsultar.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
	s.now = func() time.Time { return time.Date(2010, 9, 3, 15, 0, 0, 0, arca.ART) }
	ri := customers.Customer{TaxID: customers.TaxID{Type: customers.CUIT, Number: 20111111112}, Tax: customers.TaxProfile{Category: customers.RegisteredVAT}}
	inv := Invoice{PointOfSale: 12, Customer: ri, Items: []Item{{Quantity: 1, UnitPrice: 100, VAT: 21}, {Quantity: 1, UnitPrice: 50, VAT: 10.5}}, Taxes: []Tax{{Kind: OtherTax, Description: "x", Base: 150, Rate: 5.2}}}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	res, err := s.Issue(ctx, inv)
	if err != nil || !res.Recovered || f.calls["FECompConsultar"] != 1 {
		t.Fatalf("recuperado con ctx vencido: %+v %v (consultas %d)", res, err, f.calls["FECompConsultar"])
	}
}

func TestIssueRecuperaRechazado(t *testing.T) {
	// La consulta encuentra nuestro comprobante pero rechazado: es un rechazo, con sus observaciones.
	f := &fakeARCA{last: 0, broken: map[string]bool{"FECAESolicitar": true}, consulta: "FECompConsultar_rechazado.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
	s.now = func() time.Time { return time.Date(2010, 9, 3, 15, 0, 0, 0, arca.ART) }
	ri := customers.Customer{TaxID: customers.TaxID{Type: customers.CUIT, Number: 20111111112}, Tax: customers.TaxProfile{Category: customers.RegisteredVAT}}
	inv := Invoice{PointOfSale: 12, Customer: ri, Items: []Item{{Quantity: 1, UnitPrice: 100, VAT: 21}, {Quantity: 1, UnitPrice: 50, VAT: 10.5}}, Taxes: []Tax{{Kind: OtherTax, Description: "x", Base: 150, Rate: 5.2}}}
	_, err := s.Issue(context.Background(), inv)
	var rej *RejectedError
	if !errors.As(err, &rej) || !rej.Has(10030) {
		t.Fatalf("esperaba RejectedError 10030: %v", err)
	}
}

func TestIssueNumeroOcupadoReenvia(t *testing.T) {
	// Caída al enviar; al consultar, el número lo ocupa otro comprobante (otro proceso emitió
	// antes): el nuestro no entró. Se vuelve a numerar y se reenvía.
	f := &fakeARCA{last: 0, failFirst: map[string]int{"FECAESolicitar": 1}, consulta: "FECompConsultar.xml"}
	f.onConsult = func() { f.mu.Lock(); f.last = 1; f.mu.Unlock() }
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	inv := Invoice{PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""), Items: []Item{{Quantity: 1, UnitPrice: 10}}}
	res, err := s.Issue(context.Background(), inv)
	if err != nil || res.Ref.Number != 2 || res.Recovered || f.calls["FECAESolicitar"] != 2 {
		t.Fatalf("reenvío: %+v %v (emitir %d)", res, err, f.calls["FECAESolicitar"])
	}
}

func TestIssueUnconfirmed(t *testing.T) {
	// Caída al enviar y ARCA no tiene el comprobante tras tres consultas: no se sabe si lo
	// está procesando. Error tipado con todo lo necesario para resolverlo después.
	f := &fakeARCA{last: 7, broken: map[string]bool{"FECAESolicitar": true}, consulta: "602"}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	inv := Invoice{PointOfSale: 1, Customer: customers.NewFinalConsumer(11709676, "x"), Concept: Services,
		Service: &ServicePeriod{From: time.Date(2026, 10, 1, 0, 0, 0, 0, arca.ART), To: time.Date(2026, 10, 18, 0, 0, 0, 0, arca.ART), DueDate: time.Date(2026, 10, 28, 0, 0, 0, 0, arca.ART)},
		Items:   []Item{{Quantity: 1, UnitPrice: 10}}}
	_, err := s.Issue(context.Background(), inv)
	var unc *UnconfirmedError
	if !errors.As(err, &unc) {
		t.Fatalf("esperaba *UnconfirmedError: %v", err)
	}
	if unc.Ref.Number != 8 || unc.Ref.Class != ClassC || unc.Customer.Number != 11709676 || unc.Total != 10 || unc.Concept != Services || !unc.Checked {
		t.Errorf("unconfirmed: %+v", unc)
	}
	var te *arca.TransportError
	if !errors.As(err, &te) {
		t.Errorf("debe conservar la causa: %v", err)
	}
	if f.calls["FECompConsultar"] != 3 {
		t.Errorf("consultas: %d, quiero 3", f.calls["FECompConsultar"])
	}
	// Si la verificación misma falla (red), no se sabe nada: Checked false.
	f2 := &fakeARCA{last: 7, broken: map[string]bool{"FECAESolicitar": true, "FECompConsultar": true}}
	s2 := newService(t, f2, Config{IssuerCategory: customers.Monotax})
	_, err = s2.Issue(context.Background(), inv)
	if !errors.As(err, &unc) || unc.Checked {
		t.Errorf("sin verificar: %v", err)
	}
}

func TestResolve(t *testing.T) {
	ri := customers.TaxID{Type: customers.CUIT, Number: 20111111112}
	u := &UnconfirmedError{Ref: Ref{Class: ClassA, PointOfSale: 12, Number: 1, Date: time.Date(2010, 9, 3, 0, 0, 0, 0, arca.ART)}, Customer: ri, Total: 184.05, Concept: Products}
	f := &fakeARCA{consulta: "FECompConsultar.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
	res, err := s.Resolve(context.Background(), u)
	if err != nil || !res.Recovered || res.CAE != "41124578989845" || res.Totals.Total != 184.05 {
		t.Fatalf("resuelto: %+v %v", res, err)
	}
	other := *u
	other.Customer.Number = 20002460123
	if _, err := s.Resolve(context.Background(), &other); !errors.Is(err, ErrNumberTaken) {
		t.Errorf("otro comprobante: %v", err)
	}
	f.consulta = "602"
	if _, err := s.Resolve(context.Background(), u); !errors.Is(err, ErrNotFound) {
		t.Errorf("no existe: %v", err)
	}
}

func TestIssueFaultClienteNoRecupera(t *testing.T) {
	// Un Fault de cliente (pedido mal formado) es definitivo: ARCA no lo procesó.
	f := &fakeARCA{last: 7, fault: true, faultCode: "soap:Client", consulta: "FECompConsultar.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	_, err := s.Issue(context.Background(), Invoice{PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""), Items: []Item{{Quantity: 1, UnitPrice: 10}}})
	var fault *arca.Fault
	if !errors.As(err, &fault) || f.calls["FECompConsultar"] != 0 {
		t.Fatalf("esperaba *arca.Fault sin consultar: %v (consultas %d)", err, f.calls["FECompConsultar"])
	}
}

func TestIssueFaultServidorRecupera(t *testing.T) {
	// Un Fault soap:Server de ASMX puede llegar después de procesar: se consulta.
	f := &fakeARCA{last: 0, fault: true, consulta: "FECompConsultar.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
	at2010(s)
	res, err := s.Issue(context.Background(), riFixture())
	if err != nil || !res.Recovered || res.CAE != "41124578989845" {
		t.Fatalf("Fault de servidor con el comprobante registrado: %+v %v", res, err)
	}
}

func TestFechasUTC(t *testing.T) {
	// 2026-10-19 01:00 UTC es 2026-10-18 22:00 en Argentina: el comprobante es del 18.
	f := &fakeARCA{last: 0}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	utc := time.Date(2026, 10, 19, 1, 0, 0, 0, time.UTC)
	inv := Invoice{PointOfSale: 1, Customer: customers.NewFinalConsumer(11709676, "x"), Concept: Services, Date: utc,
		Service: &ServicePeriod{From: utc.AddDate(0, -1, 0), To: utc, DueDate: utc.AddDate(0, 0, 10)},
		Items:   []Item{{Quantity: 1, UnitPrice: 10}}}
	res, err := s.Issue(context.Background(), inv)
	if err != nil {
		t.Fatal(err)
	}
	wantIn(t, f.requests["FECAESolicitar"], `<CbteFch>20261018</CbteFch>`, `<FchServDesde>20260918</FchServDesde><FchServHasta>20261018</FchServHasta><FchVtoPago>20261028</FchVtoPago>`)
	if res.Date.Day() != 18 || res.Date.Location() != arca.ART {
		t.Errorf("fecha: %v", res.Date)
	}
	// La ventana de ±5 días se evalúa con el mismo día que se envía.
	s.now = func() time.Time { return time.Date(2026, 10, 24, 0, 30, 0, 0, arca.ART) }
	tot, err := s.Preview(context.Background(), Invoice{PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""), Date: time.Date(2026, 10, 19, 2, 59, 0, 0, time.UTC), Items: []Item{{Quantity: 1, UnitPrice: 10}}})
	var ve *ValidationError
	if !errors.As(err, &ve) || tot != nil {
		t.Errorf("el 18 (ART) está a 6 días del 24: debía fallar, %v", err)
	}
}

func TestCancelRecalculaVencimiento(t *testing.T) {
	// El original era de servicios con vencimiento de pago ya pasado: la NC lleva el
	// período original y vencimiento hoy (ARCA exige vencimiento ≥ fecha del comprobante).
	f := &fakeARCA{last: 4, consulta: "FECompConsultar_servicios.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
	res, err := s.Cancel(context.Background(), Ref{Class: ClassA, PointOfSale: 12, Number: 1})
	if err != nil {
		t.Fatal(err)
	}
	wantIn(t, f.requests["FECAESolicitar"], `<Concepto>2</Concepto>`, `<FchServDesde>20100801</FchServDesde><FchServHasta>20100831</FchServHasta><FchVtoPago>20261018</FchVtoPago>`)
	if res.Ref.Kind != CreditNote {
		t.Errorf("NC: %+v", res)
	}
}

func TestCancelValidaPuntoDeVenta(t *testing.T) {
	// ARCA informa los puntos de venta 1 y 2; el original es del 12: no se puede emitir ahí.
	f := &fakeARCA{last: 4, ptos: "FEParamGetPtosVenta.xml", consulta: "FECompConsultar.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
	_, err := s.Cancel(context.Background(), Ref{Class: ClassA, PointOfSale: 12, Number: 1})
	var ve *ValidationError
	if !errors.As(err, &ve) || !strings.Contains(err.Error(), "punto de venta 12") || f.calls["FECAESolicitar"] != 0 {
		t.Fatalf("esperaba validación del punto de venta: %v", err)
	}
}

func TestIssuerNoBloqueaDuranteRed(t *testing.T) {
	f := &fakeARCA{slow: map[string]time.Duration{"FEParamGetPtosVenta": 100 * time.Millisecond}}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	done := make(chan struct{}, 2)
	start := time.Now()
	for i := 0; i < 2; i++ {
		go func() { s.Issuer(context.Background()); done <- struct{}{} }()
	}
	<-done
	<-done
	if d := time.Since(start); d > 180*time.Millisecond {
		t.Errorf("dos Issuer concurrentes se serializaron: %s", d)
	}
}

func TestFechaAnteriorAlUltimo(t *testing.T) {
	// Con fecha en el pasado se consulta el último comprobante: ARCA rechaza una fecha
	// anterior a la del último emitido (10016). Con fecha de hoy no se consulta.
	f := &fakeARCA{last: 5, consulta: "FECompConsultar_hoy.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	ayer := Invoice{PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""), Date: time.Date(2026, 10, 17, 0, 0, 0, 0, arca.ART), Items: []Item{{Quantity: 1, UnitPrice: 10}}}
	_, err := s.Issue(context.Background(), ayer)
	var ve *ValidationError
	if !errors.As(err, &ve) || !strings.Contains(err.Error(), "último") || f.calls["FECAESolicitar"] != 0 {
		t.Fatalf("fecha anterior al último: %v", err)
	}
	wantIn(t, f.requests["FECompConsultar"], `<CbteNro>5</CbteNro>`)
	// El último es más viejo: pasa.
	f.consulta = "FECompConsultar.xml"
	if _, err := s.Issue(context.Background(), ayer); err != nil {
		t.Errorf("fecha posterior al último: %v", err)
	}
	// Hoy: sin consulta extra.
	hoy := ayer
	hoy.Date = time.Time{}
	before := f.calls["FECompConsultar"]
	if _, err := s.Issue(context.Background(), hoy); err != nil || f.calls["FECompConsultar"] != before {
		t.Errorf("hoy: %v (consultas %d→%d)", err, before, f.calls["FECompConsultar"])
	}
}

func TestFechaDeHoyAnteriorAlUltimoFuturo(t *testing.T) {
	// Se emitió un comprobante con fecha adelantada; ARCA rechaza los de hoy con 10016
	// aunque el número sea correcto. La librería lo explica como un problema de fecha.
	f := &fakeARCA{last: 5, cae: "FECAESolicitar_rechazada.xml", consulta: "FECompConsultar_hoy.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	s.now = func() time.Time { return time.Date(2026, 10, 17, 15, 0, 0, 0, arca.ART) } // el último (fixture) es del 18
	_, err := s.Issue(context.Background(), Invoice{PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""), Items: []Item{{Quantity: 1, UnitPrice: 10}}})
	var ve *ValidationError
	if !errors.As(err, &ve) || !strings.Contains(err.Error(), "2026-10-18") || f.calls["FECAESolicitar"] != 2 {
		t.Fatalf("esperaba validación de fecha tras 10016 persistente: %v (emisiones %d)", err, f.calls["FECAESolicitar"])
	}
}

func TestRelatedPeriod(t *testing.T) {
	f := &fakeARCA{last: 9}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	cf := customers.NewFinalConsumer(0, "")
	period := &Period{From: time.Date(2026, 9, 1, 0, 0, 0, 0, arca.ART), To: time.Date(2026, 9, 30, 0, 0, 0, 0, arca.ART)}
	nc := Invoice{PointOfSale: 1, Customer: cf, Kind: CreditNote, RelatedPeriod: period, Items: []Item{{Quantity: 1, UnitPrice: 10}}}
	res, err := s.Issue(context.Background(), nc)
	if err != nil {
		t.Fatal(err)
	}
	req := f.requests["FECAESolicitar"]
	wantIn(t, req, `<CbteTipo>13</CbteTipo>`, `<PeriodoAsoc><FchDesde>20260901</FchDesde><FchHasta>20260930</FchHasta></PeriodoAsoc>`)
	if strings.Contains(req, "<CbtesAsoc>") || res.Ref.Kind != CreditNote {
		t.Errorf("NC por período: %s", req)
	}
	var ve *ValidationError
	for name, inv := range map[string]Invoice{
		"las dos cosas":       {PointOfSale: 1, Customer: cf, Kind: CreditNote, RelatedPeriod: period, Related: &Ref{Class: ClassC, PointOfSale: 1, Number: 1}, Items: []Item{{Quantity: 1, UnitPrice: 10}}},
		"factura con período": {PointOfSale: 1, Customer: cf, RelatedPeriod: period, Items: []Item{{Quantity: 1, UnitPrice: 10}}},
		"período invertido":   {PointOfSale: 1, Customer: cf, Kind: DebitNote, RelatedPeriod: &Period{From: period.To, To: period.From}, Items: []Item{{Quantity: 1, UnitPrice: 10}}},
		"período futuro":      {PointOfSale: 1, Customer: cf, Kind: DebitNote, RelatedPeriod: &Period{From: period.From, To: time.Date(2026, 10, 19, 0, 0, 0, 0, arca.ART)}, Items: []Item{{Quantity: 1, UnitPrice: 10}}},
	} {
		if _, err := s.Preview(context.Background(), inv); !errors.As(err, &ve) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestIssuerViaPadron(t *testing.T) {
	// Sin IssuerCategory, la condición del emisor sale del padrón con la CUIT emisora.
	constancia := func(t *testing.T, body string, status int) string {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
			io.WriteString(w, body)
		}))
		t.Cleanup(srv.Close)
		return srv.URL
	}
	fixture, err := os.ReadFile("../padron/constancia/testdata/getPersona_v2.xml")
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeARCA{}
	cust := customers.New(fakeAuth{}, customers.Config{CUIT: 20436823658, TestHook: testhook.URLs(nil, map[testhook.Service]string{testhook.Constancia: constancia(t, string(fixture), 200), testhook.A4: "http://127.0.0.1:0", testhook.A13: "http://127.0.0.1:0"})})
	s := newService(t, f, Config{Customers: cust})
	iss, err := s.Issuer(context.Background())
	if err != nil || iss.Category != customers.Monotax || !iss.CanIssue(ClassC) || iss.CanIssue(ClassA) {
		t.Fatalf("emisor del padrón (el fixture es monotributista): %+v %v", iss, err)
	}
	// CUIT que no está en el padrón (homologación): mensaje que pide IssuerCategory.
	notFound := `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><soap:Fault><faultcode>ns1:Server</faultcode><faultstring>No existe persona con ese Id</faultstring></soap:Fault></soap:Body></soap:Envelope>`
	cust2 := customers.New(fakeAuth{}, customers.Config{CUIT: 20436823658, TestHook: testhook.URLs(nil, map[testhook.Service]string{testhook.Constancia: constancia(t, notFound, 500), testhook.A4: constancia(t, notFound, 500), testhook.A13: "http://127.0.0.1:0"})})
	s2 := newService(t, &fakeARCA{}, Config{Customers: cust2})
	if _, err := s2.Issuer(context.Background()); err == nil || !strings.Contains(err.Error(), "IssuerCategory") {
		t.Errorf("fuera del padrón: %v", err)
	}
}

func TestIssueReintenta10016EnErrors(t *testing.T) {
	// ARCA (visto en homologación) devuelve el 10016 de número salteado en Errors, no como
	// observación: también ahí hay que volver a numerar y reenviar una vez.
	f := &fakeARCA{last: 3, script: []string{"FECAESolicitar_10016.xml", ""}}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	inv := Invoice{PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""), Items: []Item{{Quantity: 1, UnitPrice: 10}}}
	res, err := s.Issue(context.Background(), inv)
	if err != nil {
		t.Fatal(err)
	}
	if f.calls["FECAESolicitar"] != 2 || res.Ref.Number != 4 {
		t.Errorf("emisiones %d, número %d", f.calls["FECAESolicitar"], res.Ref.Number)
	}
	// Persistente con fecha de hoy y último en el futuro: validación de fecha.
	f2 := &fakeARCA{last: 5, cae: "FECAESolicitar_10016.xml", consulta: "FECompConsultar_hoy.xml"}
	s2 := newService(t, f2, Config{IssuerCategory: customers.Monotax})
	s2.now = func() time.Time { return time.Date(2026, 10, 17, 15, 0, 0, 0, arca.ART) }
	_, err = s2.Issue(context.Background(), inv)
	var ve *ValidationError
	if !errors.As(err, &ve) || !strings.Contains(err.Error(), "2026-10-18") {
		t.Errorf("10016 persistente por fecha: %v", err)
	}
	// Persistente sin problema de fecha: rechazo.
	f3 := &fakeARCA{last: 5, cae: "FECAESolicitar_10016.xml", consulta: "FECompConsultar.xml"}
	s3 := newService(t, f3, Config{IssuerCategory: customers.Monotax})
	_, err = s3.Issue(context.Background(), inv)
	var rej *RejectedError
	if !errors.As(err, &rej) || !rej.Has(10016) || f3.calls["FECAESolicitar"] != 2 {
		t.Errorf("10016 persistente: %v (emisiones %d)", err, f3.calls["FECAESolicitar"])
	}
}

// riFixture es la factura que coincide con wsfe/testdata/FECompConsultar.xml (A, pv 12,
// nro 1, CUIT 20111111112, total 184.05, 2010-09-03).
func riFixture() Invoice {
	ri := customers.Customer{TaxID: customers.TaxID{Type: customers.CUIT, Number: 20111111112}, Tax: customers.TaxProfile{Category: customers.RegisteredVAT}}
	return Invoice{PointOfSale: 12, Customer: ri, Items: []Item{{Quantity: 1, UnitPrice: 100, VAT: 21}, {Quantity: 1, UnitPrice: 50, VAT: 10.5}}, Taxes: []Tax{{Kind: OtherTax, Description: "x", Base: 150, Rate: 5.2}}}
}

func at2010(s *Service) {
	s.now = func() time.Time { return time.Date(2010, 9, 3, 15, 0, 0, 0, arca.ART) }
}

func TestIssue502YaProcesadoNoDuplica(t *testing.T) {
	// ARCA respondió 502 pero el pedido entró: antes de reenviar hay que mirar el número.
	f := &fakeARCA{last: 0, script: []string{"FECAESolicitar_502.xml", ""}, consulta: "FECompConsultar.xml"}
	f.onIssue = func(n int) {
		if n == 1 {
			f.mu.Lock()
			f.last = 1
			f.mu.Unlock()
		}
	}
	s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
	at2010(s)
	res, err := s.Issue(context.Background(), riFixture())
	if err != nil || !res.Recovered || res.Ref.Number != 1 || f.calls["FECAESolicitar"] != 1 {
		t.Fatalf("502 ya procesado: %+v %v (emisiones %d)", res, err, f.calls["FECAESolicitar"])
	}
}

func TestRecuperacionExigeLaFecha(t *testing.T) {
	// Mismo receptor y total pero otra fecha: es otro comprobante, no el nuestro.
	f := &fakeARCA{last: 0, failFirst: map[string]int{"FECAESolicitar": 1}, consulta: "FECompConsultar.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
	res, err := s.Issue(context.Background(), riFixture())
	if err == nil && res.Recovered {
		t.Fatalf("recuperó el CAE de otro comprobante (otra fecha): %+v", res)
	}
}

func TestRetryMismoNumero(t *testing.T) {
	u := &UnconfirmedError{Ref: Ref{Class: ClassA, PointOfSale: 12, Number: 1, Date: time.Date(2010, 9, 3, 0, 0, 0, 0, arca.ART)}, Customer: customers.TaxID{Type: customers.CUIT, Number: 20111111112}, Total: 184.05, Concept: Products, Checked: true}
	t.Run("el original entró tarde: se recupera, no se duplica", func(t *testing.T) {
		f := &fakeARCA{last: 1, cae: "FECAESolicitar_10016.xml", consulta: "FECompConsultar.xml"}
		s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
		at2010(s)
		res, err := s.Retry(context.Background(), u, riFixture())
		if err != nil || !res.Recovered || res.CAE != "41124578989845" {
			t.Fatalf("%+v %v", res, err)
		}
		wantIn(t, f.requests["FECAESolicitar"], "<CbteDesde>1</CbteDesde>")
	})
	t.Run("no había entrado: se emite con ese número", func(t *testing.T) {
		f := &fakeARCA{last: 0, consulta: "602"}
		s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
		at2010(s)
		res, err := s.Retry(context.Background(), u, riFixture())
		if err != nil || res.Recovered || res.Ref.Number != 1 || f.calls["FECompUltimoAutorizado"] != 0 {
			t.Fatalf("%+v %v (numeró %d veces)", res, err, f.calls["FECompUltimoAutorizado"])
		}
	})
	t.Run("otro comprobante ocupa el número", func(t *testing.T) {
		f := &fakeARCA{last: 1, cae: "FECAESolicitar_10016.xml", consulta: "FECompConsultar.xml"}
		s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
		at2010(s)
		other := riFixture()
		other.Items = other.Items[:1]
		_, err := s.Retry(context.Background(), u, other)
		var nt *NumberTakenError
		if !errors.As(err, &nt) || !errors.Is(err, ErrNumberTaken) || nt.Found == nil || nt.Found.CAE != "41124578989845" {
			t.Fatalf("esperaba *NumberTakenError con lo encontrado: %v", err)
		}
	})
}

func TestResolveValidaYMuestraLoEncontrado(t *testing.T) {
	f := &fakeARCA{consulta: "FECompConsultar.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.RegisteredVAT})
	ok := UnconfirmedError{Ref: Ref{Class: ClassA, PointOfSale: 12, Number: 1}, Customer: customers.TaxID{Type: customers.CUIT, Number: 20111111112}, Total: 184.05, Concept: Products}
	for name, mod := range map[string]func(u *UnconfirmedError){
		"sin total":       func(u *UnconfirmedError) { u.Total = 0 },
		"sin receptor":    func(u *UnconfirmedError) { u.Customer = customers.TaxID{} },
		"concepto fuera":  func(u *UnconfirmedError) { u.Concept = 7 },
		"tipo fuera":      func(u *UnconfirmedError) { u.Ref.Kind = 9 },
		"número faltante": func(u *UnconfirmedError) { u.Ref.Number = 0 },
	} {
		u := ok
		mod(&u)
		if _, err := s.Resolve(context.Background(), &u); err == nil || errors.Is(err, ErrNumberTaken) || errors.Is(err, ErrNotFound) || f.calls["FECompConsultar"] != 0 {
			t.Errorf("%s: debía rechazar el dato sin consultar: %v", name, err)
		}
	}
	other := ok
	other.Total = 99
	_, err := s.Resolve(context.Background(), &other)
	var nt *NumberTakenError
	if !errors.As(err, &nt) || nt.Found == nil || nt.Found.Totals.Total != 184.05 {
		t.Errorf("número de otro: %v", err)
	}
}

func TestUnconfirmedNoAconsejaReemitir(t *testing.T) {
	msg := (&UnconfirmedError{Ref: Ref{Class: ClassC, PointOfSale: 1, Number: 8}, Checked: true, Err: errors.New("red")}).Error()
	if strings.Contains(msg, "se puede volver a emitir") || !strings.Contains(msg, "Resolve") || !strings.Contains(msg, "Retry") {
		t.Errorf("mensaje: %s", msg)
	}
}

func TestNumeracionRespetaCtx(t *testing.T) {
	// Mientras otra emisión del mismo punto de venta y tipo está en curso, una llamada con
	// plazo corto no espera más que su plazo.
	f := &fakeARCA{last: 0, slow: map[string]time.Duration{"FECAESolicitar": 400 * time.Millisecond}}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	inv := Invoice{PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""), Items: []Item{{Quantity: 1, UnitPrice: 10}}}
	s.Issuer(context.Background()) // emisor en caché
	go s.Issue(context.Background(), inv)
	time.Sleep(100 * time.Millisecond) // la primera ya tomó el lock
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := s.Issue(ctx, inv)
	if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) > 250*time.Millisecond {
		t.Fatalf("esperaba DeadlineExceeded enseguida: %v (tardó %s)", err, time.Since(start))
	}
}

// flakyAuth falla a partir de la llamada número failFrom.
type flakyAuth struct {
	mu       sync.Mutex
	n        int
	failFrom int
}

func (a *flakyAuth) Ticket(_ context.Context, s string) (*arca.Ticket, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.n++
	if a.n >= a.failFrom {
		return nil, errors.New("wsaa: coe.notAuthorized")
	}
	return &arca.Ticket{Service: s, Token: "T", Sign: "S"}, nil
}

func TestIssueErrorDeCredencialesNoEsSinConfirmar(t *testing.T) {
	// El ticket falla justo antes de enviar: no se envió nada, no es "sin confirmar".
	f := &fakeARCA{last: 0, calls: map[string]int{}, requests: map[string]string{}}
	srv := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(srv.Close)
	s := New(&flakyAuth{failFrom: 3}, Config{CUIT: 20436823658, TestHook: testhook.URL(nil, testhook.WSFE, srv.URL), IssuerCategory: customers.Monotax}) // 1 ptos venta, 2 último, 3 emitir
	s.now = func() time.Time { return time.Date(2026, 10, 18, 15, 0, 0, 0, arca.ART) }
	s.sleep = func(context.Context, time.Duration) error { return nil }
	_, err := s.Issue(context.Background(), Invoice{PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""), Items: []Item{{Quantity: 1, UnitPrice: 10}}})
	var unc *UnconfirmedError
	if errors.As(err, &unc) || !errors.Is(err, wsfe.ErrAuth) || f.calls["FECAESolicitar"] != 0 {
		t.Fatalf("esperaba wsfe.ErrAuth sin enviar: %v (envíos %d)", err, f.calls["FECAESolicitar"])
	}
}

func TestOnEventsLlegaAInvoices(t *testing.T) {
	var events []wsfe.Message
	f := &fakeARCA{ptos: "FEParamGetPtosVenta_602_events.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax, OnEvents: func(_ string, ev []wsfe.Message) { events = ev }})
	if _, err := s.Issuer(context.Background()); err != nil || len(events) != 1 {
		t.Fatalf("eventos: %v %+v", err, events)
	}
}
