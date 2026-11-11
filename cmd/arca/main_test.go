package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/cert"
	"github.com/tOMAS-gen/gen-arca/customers"
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
	"github.com/tOMAS-gen/gen-arca/invoices"
)

type fakeAuth struct{}

func (fakeAuth) Ticket(_ context.Context, s string) (*arca.Ticket, error) {
	return &arca.Ticket{Service: s, Token: "T", Sign: "S"}, nil
}

// fakeWsfe responde lo mínimo para emitir, consultar y resolver.
type fakeWsfe struct {
	t      *testing.T
	issued int
	ptos   bool // FEParamGetPtosVenta responde el testdata (PV 1 activo, PV 2 de baja); si no, vacío
}

func (f *fakeWsfe) serve(w http.ResponseWriter, r *http.Request) {
	op := strings.Trim(strings.TrimPrefix(r.Header.Get("SOAPAction"), `"http://ar.gov.afip.dif.FEV1/`), `"`)
	fixture := func(name string) {
		b, err := os.ReadFile("../../wsfe/testdata/" + name)
		if err != nil {
			f.t.Fatal(err)
		}
		w.Write(b)
	}
	switch op {
	case "FEParamGetPtosVenta":
		if f.ptos {
			fixture("FEParamGetPtosVenta.xml")
			return
		}
		fmt.Fprintf(w, `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><FEParamGetPtosVentaResponse xmlns="http://ar.gov.afip.dif.FEV1/"><FEParamGetPtosVentaResult><Errors><Err><Code>602</Code><Msg>Sin resultados</Msg></Err></Errors></FEParamGetPtosVentaResult></FEParamGetPtosVentaResponse></soap:Body></soap:Envelope>`)
	case "FECompUltimoAutorizado":
		fmt.Fprintf(w, `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><FECompUltimoAutorizadoResponse xmlns="http://ar.gov.afip.dif.FEV1/"><FECompUltimoAutorizadoResult><PtoVta>1</PtoVta><CbteTipo>11</CbteTipo><CbteNro>7</CbteNro></FECompUltimoAutorizadoResult></FECompUltimoAutorizadoResponse></soap:Body></soap:Envelope>`)
	case "FECAESolicitar":
		f.issued++
		fixture("FECAESolicitar_aprobada.xml")
	case "FECompConsultar":
		fixture("FECompConsultar.xml")
	default:
		w.WriteHeader(500)
	}
}

// testApp arma una app sin red: auth falsa y servicio de facturación contra un wsfe falso.
func testApp(t *testing.T, env arca.Environment, in string) (*app, *bytes.Buffer, *fakeWsfe) {
	t.Helper()
	fw := &fakeWsfe{t: t}
	srv := httptest.NewServer(http.HandlerFunc(fw.serve))
	t.Cleanup(srv.Close)
	out := &bytes.Buffer{}
	a := &app{env: env, dir: cert.Dir(t.TempDir()), out: out, in: strings.NewReader(in)}
	a.authFn = func() (arca.TicketProvider, *cert.Info, error) {
		return fakeAuth{}, &cert.Info{CUIT: 20436823658, CommonName: "test"}, nil
	}
	a.newInvoices = func(auth arca.TicketProvider, cfg invoices.Config) *invoices.Service {
		cfg.TestHook = testhook.URL(cfg.TestHook, testhook.WSFE, srv.URL)
		return invoices.New(auth, cfg)
	}
	return a, out, fw
}

func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

const facturaC = `{"pointOfSale": 1, "customer": {"name": "CF", "kind": "person", "taxId": {"type": "NONE", "number": 0}, "tax": {"category": "FinalConsumer", "active": true}}, "items": [{"description": "x", "quantity": 1, "unitPrice": 121, "vat": 21}]}`

func TestParseIssuer(t *testing.T) {
	for in, want := range map[string]customers.Category{"": customers.Unknown, "C": customers.Monotax, "mono": customers.Monotax, "RI": customers.RegisteredVAT, "exento": customers.Exempt, "SocialMonotax": customers.SocialMonotax} {
		if got, err := parseIssuer(in); err != nil || got != want {
			t.Errorf("parseIssuer(%q) = %v, %v; quiero %v", in, got, err, want)
		}
	}
	if _, err := parseIssuer("zzz"); err == nil {
		t.Error("desconocido debería fallar")
	}
}

func TestParseRef(t *testing.T) {
	ref, err := parseRef("get", []string{"-pos", "3", "-class", "b", "-kind", "nc", "12"}, true)
	if err != nil || ref != (invoices.Ref{Class: invoices.ClassB, Kind: invoices.CreditNote, PointOfSale: 3, Number: 12}) {
		t.Errorf("parseRef: %+v %v", ref, err)
	}
	for name, args := range map[string][]string{"sin clase": {"-pos", "1", "1"}, "clase mala": {"-class", "Z", "1"}, "kind malo": {"-class", "A", "-kind", "x", "1"}, "sin número": {"-class", "A"}, "número malo": {"-class", "A", "0"}} {
		if _, err := parseRef("get", args, true); err == nil {
			t.Errorf("%s: debería fallar", name)
		}
	}
	if ref, err := parseRef("next", []string{"-class", "C"}, false); err != nil || ref.Number != 0 || ref.PointOfSale != 1 {
		t.Errorf("next sin número: %+v %v", ref, err)
	}
}

func TestReadInvoice(t *testing.T) {
	if inv, err := readInvoice(writeFile(t, "ok.json", facturaC), nil); err != nil || inv.PointOfSale != 1 || len(inv.Items) != 1 {
		t.Errorf("ok: %+v %v", inv, err)
	}
	if _, err := readInvoice(writeFile(t, "mal.json", `{"pointOfSale": 1, "itemz": []}`), nil); err == nil || !strings.Contains(err.Error(), "itemz") {
		t.Errorf("campo desconocido: %v", err)
	}
}

func TestCertStatusVacio(t *testing.T) {
	a, out, _ := testApp(t, arca.Testing, "")
	if err := a.run([]string{"cert", "status"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "cert init") {
		t.Errorf("salida: %s", out.String())
	}
}

func TestInvoiceIssueProduccionPideConfirmacion(t *testing.T) {
	file := writeFile(t, "f.json", facturaC)
	t.Run("sin confirmar no emite", func(t *testing.T) {
		a, out, fw := testApp(t, arca.Production, "no\n")
		err := a.run([]string{"invoice", "-issuer", "C", "issue", file})
		if err == nil || !strings.Contains(err.Error(), "cancelad") || fw.issued != 0 {
			t.Fatalf("err=%v emitidos=%d", err, fw.issued)
		}
		if !strings.Contains(out.String(), "PRODUCCIÓN") || !strings.Contains(out.String(), "121") {
			t.Errorf("debe mostrar el total y pedir confirmación: %s", out.String())
		}
	})
	t.Run("confirmando emite", func(t *testing.T) {
		a, out, fw := testApp(t, arca.Production, "si\n")
		if err := a.run([]string{"invoice", "-issuer", "C", "issue", file}); err != nil || fw.issued != 1 || !strings.Contains(out.String(), `"cae"`) {
			t.Fatalf("err=%v emitidos=%d salida=%s", err, fw.issued, out.String())
		}
	})
	t.Run("-yes no pregunta", func(t *testing.T) {
		a, _, fw := testApp(t, arca.Production, "")
		if err := a.run([]string{"invoice", "-issuer", "C", "-yes", "issue", file}); err != nil || fw.issued != 1 {
			t.Fatalf("err=%v emitidos=%d", err, fw.issued)
		}
	})
	t.Run("en homologación no pregunta", func(t *testing.T) {
		a, _, fw := testApp(t, arca.Testing, "")
		if err := a.run([]string{"invoice", "-issuer", "C", "issue", file}); err != nil || fw.issued != 1 {
			t.Fatalf("err=%v emitidos=%d", err, fw.issued)
		}
	})
}

func TestInvoiceResolve(t *testing.T) {
	u := invoices.UnconfirmedError{Ref: invoices.Ref{Class: invoices.ClassA, PointOfSale: 12, Number: 1}, Customer: customers.TaxID{Type: customers.CUIT, Number: 20111111112}, Total: 184.05}
	b, _ := json.Marshal(u)
	a, out, _ := testApp(t, arca.Testing, "")
	if err := a.run([]string{"invoice", "-issuer", "RI", "resolve", writeFile(t, "u.json", string(b))}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "41124578989845") || !strings.Contains(out.String(), `"recovered": true`) {
		t.Errorf("salida: %s", out.String())
	}
}

func TestInvoiceErrorUnconfirmed(t *testing.T) {
	a, out, _ := testApp(t, arca.Testing, "")
	err := a.invoiceError(&invoices.UnconfirmedError{Ref: invoices.Ref{Class: invoices.ClassC, PointOfSale: 1, Number: 8}, Checked: true, Err: errors.New("red")})
	if err == nil || !strings.Contains(err.Error(), "resolve") || !strings.Contains(out.String(), `"number": 8`) {
		t.Errorf("err=%v salida=%s", err, out.String())
	}
}

func TestPrintJSONPropagaError(t *testing.T) {
	a := &app{out: failWriter{}, in: strings.NewReader("")}
	if err := a.printJSON(map[string]int{"a": 1}); err == nil {
		t.Error("printJSON debe devolver el error de escritura")
	}
	a2, _, _ := testApp(t, arca.Testing, "")
	a2.out = failWriter{}
	if err := a2.invoiceError(&invoices.RejectedError{Ref: invoices.Ref{Class: invoices.ClassC, PointOfSale: 1, Number: 1}}); err == nil || !strings.Contains(err.Error(), "escrib") {
		t.Errorf("invoiceError debe propagar el error de escritura: %v", err)
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestInvoiceRetry(t *testing.T) {
	// El original entró tarde: retry con el mismo número no emite otra vez.
	u := invoices.UnconfirmedError{Ref: invoices.Ref{Class: invoices.ClassC, PointOfSale: 1, Number: 8}, Customer: customers.TaxID{Type: customers.None}, Total: 121, Checked: true}
	b, _ := json.Marshal(u)
	a, out, fw := testApp(t, arca.Testing, "")
	err := a.run([]string{"invoice", "-issuer", "C", "retry", writeFile(t, "u.json", string(b)), writeFile(t, "f.json", facturaC)})
	if fw.issued != 1 {
		t.Fatalf("retry debe enviar una vez con el mismo número: %d envíos, %v", fw.issued, err)
	}
	if !strings.Contains(out.String(), `"number": 8`) && err == nil {
		t.Errorf("salida: %s", out.String())
	}
	if _, err := readUnconfirmed(writeFile(t, "x.json", `{"ref":{"class":"C","pointOfSale":1}}`)); err == nil {
		t.Error("JSON sin número debía fallar")
	}
}

func TestConfirmacionStdinYTilde(t *testing.T) {
	file := writeFile(t, "f.json", facturaC)
	a, out, fw := testApp(t, arca.Production, "sí\n")
	if err := a.run([]string{"invoice", "-issuer", "C", "issue", file}); err != nil || fw.issued != 1 {
		t.Fatalf("«sí» con tilde debía confirmar: %v (emitidos %d) %s", err, fw.issued, out.String())
	}
	// El comprobante por stdin no deja leer la confirmación: en producción exige -yes.
	a2, _, fw2 := testApp(t, arca.Production, facturaC)
	err := a2.run([]string{"invoice", "-issuer", "C", "issue", "-"})
	if err == nil || !strings.Contains(err.Error(), "-yes") || fw2.issued != 0 {
		t.Fatalf("stdin en producción sin -yes: %v (emitidos %d)", err, fw2.issued)
	}
}

func TestReadInvoiceStdin(t *testing.T) {
	if inv, err := readInvoice("-", strings.NewReader(facturaC)); err != nil || inv.PointOfSale != 1 {
		t.Errorf("stdin: %+v %v", inv, err)
	}
}

func TestInvoiceOptions(t *testing.T) {
	a, out, _ := testApp(t, arca.Testing, "")
	ri := `{"name": "RI", "kind": "company", "taxId": {"type": "CUIT", "number": 20002460123}, "tax": {"category": "RegisteredVAT", "active": true}}`
	if err := a.run([]string{"invoice", "-issuer", "RI", "options", writeFile(t, "c.json", ri)}); err != nil {
		t.Fatal(err)
	}
	var opts []invoices.Option
	if err := json.Unmarshal(out.Bytes(), &opts); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if len(opts) != 2 || opts[0].Class != invoices.ClassA || opts[1].Class != invoices.ClassB || !opts[1].AsFinalConsumer || opts[1].Customer.Tax.Category != customers.FinalConsumer {
		t.Errorf("opciones: %s", out.String())
	}
}

func TestInvoiceIssuerMuestraElEstadoDeCadaPV(t *testing.T) {
	a, out, fw := testApp(t, arca.Testing, "")
	fw.ptos = true
	if err := a.run([]string{"invoice", "-issuer", "C", "issuer"}); err != nil {
		t.Fatal(err)
	}
	var got struct {
		PointsOfSale []struct {
			Number   int    `json:"number"`
			Blocked  bool   `json:"blocked"`
			Kind     string `json:"kind"`
			Closed   bool   `json:"closed"`
			ClosedOn string `json:"closedOn"`
			Usable   bool   `json:"usable"`
			Reason   string `json:"reason"`
		} `json:"pointsOfSale"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || len(got.PointsOfSale) != 2 {
		t.Fatalf("%v: %s", err, out.String())
	}
	p1, p2 := got.PointsOfSale[0], got.PointsOfSale[1]
	if !p1.Usable || p1.Reason != "" || p1.Closed {
		t.Errorf("PV 1: %+v", p1)
	}
	if p2.Usable || !p2.Closed || !p2.Blocked || p2.Kind != "CAEA" || !strings.HasPrefix(p2.ClosedOn, "2020-01-31") || !strings.Contains(p2.Reason, "31/01/2020") {
		t.Errorf("PV 2: %+v", p2)
	}
}

func TestInvoiceQRSinRed(t *testing.T) {
	a, out, _ := testApp(t, arca.Testing, "")
	a.authFn = func() (arca.TicketProvider, *cert.Info, error) {
		t.Fatal("qr no necesita credenciales")
		return nil, nil, nil
	}
	issued := `{"ref": {"class": "C", "kind": "invoice", "pointOfSale": 1, "number": 7}, "cae": "75123456789012", "date": "2026-11-11T00:00:00-03:00", "totals": {"class": "C", "type": 11, "total": 121}, "customer": {"type": "NONE", "number": 0}, "issuerCuit": 20436823658}`
	if err := a.run([]string{"invoice", "qr", writeFile(t, "e.json", issued)}); err != nil {
		t.Fatal(err)
	}
	var q invoices.QR
	if err := json.Unmarshal(out.Bytes(), &q); err != nil {
		t.Fatalf("%v: %s", err, out.String())
	}
	if !strings.HasPrefix(q.Text, invoices.QRURL+"?p=") || q.Data.Number != 7 || q.Data.Type != 11 || q.Data.Total != 121 {
		t.Errorf("QR: %+v", q)
	}
}
