package wsfe

import (
	"context"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
)

type fakeAuth struct{ service string }

func (f *fakeAuth) Ticket(_ context.Context, service string) (*arca.Ticket, error) {
	f.service = service
	return &arca.Ticket{Service: service, Token: "TOKEN", Sign: "SIGN"}, nil
}

type captured struct {
	action, body string
}

func server(t *testing.T, fixture string, got *captured) *httptest.Server {
	t.Helper()
	body := fixture
	if strings.HasSuffix(fixture, ".xml") {
		b, err := os.ReadFile("testdata/" + fixture)
		if err != nil {
			t.Fatal(err)
		}
		body = string(b)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if got != nil {
			got.action, got.body = r.Header.Get("SOAPAction"), string(b)
		}
		io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func client(t *testing.T, fixture string, got *captured) (*Client, *fakeAuth) {
	t.Helper()
	auth := &fakeAuth{}
	return New(auth, Config{CUIT: 20436823658, TestHook: testhook.URL(nil, testhook.WSFE, server(t, fixture, got).URL)}), auth
}

func wantContains(t *testing.T, body string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(body, p) {
			t.Errorf("request sin %q:\n%s", p, body)
		}
	}
}

func TestFEDummy(t *testing.T) {
	var got captured
	c, auth := client(t, "FEDummy.xml", &got)
	r, err := c.FEDummy(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if r.AppServer != "OK" || r.DbServer != "OK" || r.AuthServer != "OK" {
		t.Errorf("dummy: %+v", r)
	}
	if got.action != `"http://ar.gov.afip.dif.FEV1/FEDummy"` {
		t.Errorf("SOAPAction = %q", got.action)
	}
	wantContains(t, got.body, `<FEDummy xmlns="http://ar.gov.afip.dif.FEV1/"></FEDummy>`)
	if auth.service != "" {
		t.Errorf("FEDummy pidió ticket para %q", auth.service)
	}
}

// facturaA es el ejemplo 1 del manual: factura A con dos alícuotas y un tributo.
func facturaA() CAERequest {
	return CAERequest{
		FeCabReq: CabRequest{PtoVta: 12, CbteTipo: 1},
		FeDetReq: []DetRequest{{
			Concepto: 1, DocTipo: 80, DocNro: 20111111112, CbteDesde: 1, CbteHasta: 1, CbteFch: "20100903",
			ImpTotal: 184.05, ImpTotConc: 0, ImpNeto: 150, ImpOpEx: 0, ImpTrib: 7.8, ImpIVA: 26.25,
			MonId: "PES", MonCotiz: 1, CondicionIVAReceptorId: 1,
			Tributos: Tributos{{Id: 99, Desc: "Impuesto Municipal Matanza", BaseImp: 150, Alic: 5.2, Importe: 7.8}},
			Iva:      Iva{{Id: 5, BaseImp: 100, Importe: 21}, {Id: 4, BaseImp: 50, Importe: 5.25}},
		}},
	}
}

func TestFECAESolicitarAprobada(t *testing.T) {
	var got captured
	c, auth := client(t, "FECAESolicitar_aprobada.xml", &got)
	r, err := c.FECAESolicitar(context.Background(), facturaA())
	if err != nil {
		t.Fatal(err)
	}
	if auth.service != Service {
		t.Errorf("ticket pedido para %q", auth.service)
	}
	if got.action != `"http://ar.gov.afip.dif.FEV1/FECAESolicitar"` {
		t.Errorf("SOAPAction = %q", got.action)
	}
	wantContains(t, got.body,
		`<FECAESolicitar xmlns="http://ar.gov.afip.dif.FEV1/"><Auth><Token>TOKEN</Token><Sign>SIGN</Sign><Cuit>20436823658</Cuit></Auth>`,
		`<FeCAEReq><FeCabReq><CantReg>1</CantReg><PtoVta>12</PtoVta><CbteTipo>1</CbteTipo></FeCabReq>`,
		`<FeDetReq><FECAEDetRequest><Concepto>1</Concepto><DocTipo>80</DocTipo><DocNro>20111111112</DocNro><CbteDesde>1</CbteDesde><CbteHasta>1</CbteHasta><CbteFch>20100903</CbteFch>`,
		`<ImpTotal>184.05</ImpTotal><ImpTotConc>0.00</ImpTotConc><ImpNeto>150.00</ImpNeto><ImpOpEx>0.00</ImpOpEx><ImpTrib>7.80</ImpTrib><ImpIVA>26.25</ImpIVA>`,
		`<MonId>PES</MonId><MonCotiz>1</MonCotiz><CondicionIVAReceptorId>1</CondicionIVAReceptorId>`,
		`<Tributos><Tributo><Id>99</Id><Desc>Impuesto Municipal Matanza</Desc><BaseImp>150.00</BaseImp><Alic>5.2</Alic><Importe>7.80</Importe></Tributo></Tributos>`,
		`<Iva><AlicIva><Id>5</Id><BaseImp>100.00</BaseImp><Importe>21.00</Importe></AlicIva><AlicIva><Id>4</Id><BaseImp>50.00</BaseImp><Importe>5.25</Importe></AlicIva></Iva>`,
		`</FECAEDetRequest></FeDetReq></FeCAEReq></FECAESolicitar>`)
	for _, absent := range []string{"<FchServDesde>", "<CbtesAsoc>", "<Opcionales>", "<Compradores>", "<PeriodoAsoc>", "<Actividades>", "<CanMisMonExt>"} {
		if strings.Contains(got.body, absent) {
			t.Errorf("request con %s vacío:\n%s", absent, got.body)
		}
	}
	if !r.Approved() || r.FeCabResp.Cuit != 33693450239 || r.FeCabResp.CantReg != 1 {
		t.Errorf("cabecera: %+v", r.FeCabResp)
	}
	if len(r.FeDetResp) != 1 {
		t.Fatalf("detalle: %+v", r.FeDetResp)
	}
	d := r.FeDetResp[0]
	if d.Resultado != "A" || d.CAE != "41124578989845" || d.CAEFchVto != "20100913" || d.CbteDesde != 1 || d.DocNro != 20111111112 || len(d.Observaciones) != 0 {
		t.Errorf("detalle: %+v", d)
	}
}

func TestFECAESolicitarSinIvaNiTributos(t *testing.T) {
	var got captured
	c, _ := client(t, "FECAESolicitar_aprobada.xml", &got)
	req := CAERequest{FeCabReq: CabRequest{PtoVta: 1, CbteTipo: 11}, FeDetReq: []DetRequest{{
		Concepto: 1, DocTipo: 99, CbteDesde: 1, CbteHasta: 1, ImpTotal: 1210000, ImpNeto: 1210000, MonId: "PES", MonCotiz: 1, CondicionIVAReceptorId: 5,
	}}}
	if _, err := c.FECAESolicitar(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	// Factura C: sin array Iva ni Tributos; importes grandes sin notación científica; DocNro 0 presente.
	wantContains(t, got.body, `<DocTipo>99</DocTipo><DocNro>0</DocNro>`, `<ImpTotal>1210000.00</ImpTotal>`, `<ImpIVA>0.00</ImpIVA>`)
	for _, absent := range []string{"<Iva>", "<Tributos>", "e+06", "<CbteFch>"} {
		if strings.Contains(got.body, absent) {
			t.Errorf("request con %s:\n%s", absent, got.body)
		}
	}
}

func TestFECAESolicitarRechazada(t *testing.T) {
	c, _ := client(t, "FECAESolicitar_rechazada.xml", nil)
	r, err := c.FECAESolicitar(context.Background(), facturaA())
	if err != nil {
		t.Fatal(err)
	}
	if r.Approved() || r.FeCabResp.Resultado != "R" {
		t.Errorf("cabecera: %+v", r.FeCabResp)
	}
	d := r.FeDetResp[0]
	if d.Resultado != "R" || d.CAE != "" || len(d.Observaciones) != 2 || d.Observaciones[0].Code != 10030 || d.Observaciones[1].Code != 10016 {
		t.Errorf("detalle: %+v", d)
	}
	if !strings.Contains(d.Observaciones[1].Msg, "próximo a autorizar") {
		t.Errorf("observación: %+v", d.Observaciones[1])
	}
}

func TestFECAESolicitarErrores(t *testing.T) {
	c, _ := client(t, "FECAESolicitar_errores.xml", nil)
	_, err := c.FECAESolicitar(context.Background(), facturaA())
	var e *Error
	if !errors.As(err, &e) || e.Op != "FECAESolicitar" || !e.Has(10002) || !e.Has(1005) || e.Has(602) {
		t.Fatalf("esperaba *Error con 10002 y 1005, got %v", err)
	}
	if !strings.Contains(err.Error(), "1005: El punto de venta no se encuentra empadronado") {
		t.Errorf("mensaje: %s", err)
	}
}

func TestFECAESolicitarSinComprobantes(t *testing.T) {
	c, auth := client(t, "FECAESolicitar_aprobada.xml", nil)
	if _, err := c.FECAESolicitar(context.Background(), CAERequest{}); err == nil || auth.service != "" {
		t.Fatalf("esperaba error sin llamar a ARCA, got %v (ticket %q)", err, auth.service)
	}
}

func TestFECompUltimoAutorizado(t *testing.T) {
	var got captured
	c, _ := client(t, "FECompUltimoAutorizado.xml", &got)
	r, err := c.FECompUltimoAutorizado(context.Background(), 12, 1)
	if err != nil {
		t.Fatal(err)
	}
	wantContains(t, got.body, `<FECompUltimoAutorizado xmlns="http://ar.gov.afip.dif.FEV1/"><Auth>`, `</Auth><PtoVta>12</PtoVta><CbteTipo>1</CbteTipo></FECompUltimoAutorizado>`)
	if r.CbteNro != 7 || r.PtoVta != 12 || r.CbteTipo != 1 {
		t.Errorf("último: %+v", r)
	}
}

func TestFECompConsultar(t *testing.T) {
	var got captured
	c, _ := client(t, "FECompConsultar.xml", &got)
	r, err := c.FECompConsultar(context.Background(), 1, 12, 1)
	if err != nil {
		t.Fatal(err)
	}
	wantContains(t, got.body, `<FeCompConsReq><CbteTipo>1</CbteTipo><CbteNro>1</CbteNro><PtoVta>12</PtoVta></FeCompConsReq>`)
	if r.CodAutorizacion != "41124578989845" || r.EmisionTipo != "CAE" || r.FchVto != "20100913" || r.Resultado != "A" || r.PtoVta != 12 || r.CbteTipo != 1 {
		t.Errorf("autorización: %+v", r)
	}
	if r.ImpTotal != 184.05 || r.ImpNeto != 150 || r.ImpIVA != 26.25 || r.ImpTrib != 7.8 || r.DocNro != 20111111112 || r.CbteFch != "20100903" || r.CondicionIVAReceptorId != 1 {
		t.Errorf("importes: %+v", r.DetRequest)
	}
	if len(r.Iva) != 2 || r.Iva[1].Id != 4 || r.Iva[1].Importe != 5.25 || len(r.Tributos) != 1 || r.Tributos[0].Alic != 5.2 {
		t.Errorf("iva/tributos: %+v %+v", r.Iva, r.Tributos)
	}
}

const errores602 = `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body>` +
	`<FECompConsultarResponse xmlns="http://ar.gov.afip.dif.FEV1/"><FECompConsultarResult>` +
	`<Errors><Err><Code>602</Code><Msg>No existen datos en nuestros registros.</Msg></Err></Errors>` +
	`</FECompConsultarResult></FECompConsultarResponse></soap:Body></soap:Envelope>`

func TestFECompConsultarSinDatos(t *testing.T) {
	c, _ := client(t, errores602, nil)
	_, err := c.FECompConsultar(context.Background(), 1, 12, 999)
	var e *Error
	if !errors.As(err, &e) || !e.Has(602) {
		t.Fatalf("esperaba *Error 602, got %v", err)
	}
}

func TestFEParamGetPtosVenta(t *testing.T) {
	var got captured
	c, _ := client(t, "FEParamGetPtosVenta.xml", &got)
	r, err := c.FEParamGetPtosVenta(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	wantContains(t, got.body, `<FEParamGetPtosVenta xmlns="http://ar.gov.afip.dif.FEV1/"><Auth>`)
	if len(r) != 2 || r[0].Nro != 1 || r[0].EmisionTipo != "CAE" || r[0].Bloqueado != "N" || r[1].Nro != 2 || r[1].Bloqueado != "S" || r[1].FchBaja != "20200131" {
		t.Errorf("puntos de venta: %+v", r)
	}
}

func TestFEParamGetPtosVentaSinResultados(t *testing.T) {
	c, _ := client(t, strings.ReplaceAll(errores602, "FECompConsultar", "FEParamGetPtosVenta"), nil)
	r, err := c.FEParamGetPtosVenta(context.Background())
	if err != nil || len(r) != 0 {
		t.Fatalf("esperaba lista vacía sin error, got %v %v", r, err)
	}
	// Otro error sí es error.
	c, _ = client(t, strings.ReplaceAll(strings.ReplaceAll(errores602, "FECompConsultar", "FEParamGetPtosVenta"), "602", "600"), nil)
	_, err = c.FEParamGetPtosVenta(context.Background())
	var e *Error
	if !errors.As(err, &e) || !e.Has(600) || e.Op != "FEParamGetPtosVenta" {
		t.Fatalf("esperaba *Error 600, got %v", err)
	}
}

func TestFEParamGetTiposIva(t *testing.T) {
	var got captured
	c, _ := client(t, "FEParamGetTiposIva.xml", &got)
	r, err := c.FEParamGetTiposIva(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.action != `"http://ar.gov.afip.dif.FEV1/FEParamGetTiposIva"` {
		t.Errorf("SOAPAction = %q", got.action)
	}
	if len(r) != 6 || r[2].Id != "5" || r[2].Desc != "21%" || r[5].Id != "9" || r[0].FchHasta != "NULL" {
		t.Errorf("alícuotas: %+v", r)
	}
}

func TestFEParamGetCondicionIvaReceptor(t *testing.T) {
	var got captured
	c, _ := client(t, "FEParamGetCondicionIvaReceptor.xml", &got)
	r, err := c.FEParamGetCondicionIvaReceptor(context.Background(), "A")
	if err != nil {
		t.Fatal(err)
	}
	wantContains(t, got.body, `<FEParamGetCondicionIvaReceptor xmlns="http://ar.gov.afip.dif.FEV1/"><Auth>`, `</Auth><ClaseCmp>A</ClaseCmp></FEParamGetCondicionIvaReceptor>`)
	if len(r) != 4 || r[0].Id != 1 || r[0].CmpClase != "A" || r[1].Desc != "Responsable Monotributo" {
		t.Errorf("condiciones: %+v", r)
	}
	if _, err := c.FEParamGetCondicionIvaReceptor(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got.body, "<ClaseCmp>") {
		t.Errorf("ClaseCmp vacío enviado:\n%s", got.body)
	}
}

func TestFEParamGetCotizacion(t *testing.T) {
	var got captured
	c, _ := client(t, "FEParamGetCotizacion.xml", &got)
	r, err := c.FEParamGetCotizacion(context.Background(), "DOL", time.Date(2026, 10, 17, 0, 0, 0, 0, arca.ART))
	if err != nil {
		t.Fatal(err)
	}
	wantContains(t, got.body, `<MonId>DOL</MonId><FchCotiz>20261017</FchCotiz></FEParamGetCotizacion>`)
	if r.MonId != "DOL" || r.MonCotiz != 1234.5 || r.FchCotiz != "20261017" {
		t.Errorf("cotización: %+v", r)
	}
	if _, err := c.FEParamGetCotizacion(context.Background(), "DOL", time.Time{}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got.body, "<FchCotiz>") {
		t.Errorf("FchCotiz vacío enviado:\n%s", got.body)
	}
}

func TestFault(t *testing.T) {
	c, _ := client(t, `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><soap:Fault>`+
		`<faultcode>soap:Client</faultcode><faultstring>Server did not recognize the value of HTTP Header SOAPAction</faultstring></soap:Fault></soap:Body></soap:Envelope>`, nil)
	_, err := c.FEDummy(context.Background())
	var f *arca.Fault
	if !errors.As(err, &f) || !strings.Contains(err.Error(), "wsfe: FEDummy") {
		t.Fatalf("esperaba arca.Fault envuelto, got %v", err)
	}
}

func TestSinAuth(t *testing.T) {
	c := New(nil, Config{TestHook: testhook.URL(nil, testhook.WSFE, "http://127.0.0.1:0")})
	if _, err := c.FECompUltimoAutorizado(context.Background(), 1, 11); err == nil {
		t.Fatal("esperaba error sin TicketProvider")
	}
}

func TestDefaultURL(t *testing.T) {
	if New(nil, Config{}).url != URLTesting || New(nil, Config{Env: arca.Production}).url != URLProduction {
		t.Fatal("URLs por ambiente incorrectas")
	}
}

func TestAmountYRate(t *testing.T) {
	type doc struct {
		A Amount `xml:"A"`
		R Rate   `xml:"R"`
	}
	cases := []struct {
		a    Amount
		r    Rate
		want string
	}{
		{1210000, 1, "<doc><A>1210000.00</A><R>1</R></doc>"},
		{184.05, 5.2, "<doc><A>184.05</A><R>5.2</R></doc>"},
		{0, 0, "<doc><A>0.00</A><R>0</R></doc>"},
		{0.005, 10.5, "<doc><A>0.01</A><R>10.5</R></doc>"},
		{99999999.99, 1234.5678, "<doc><A>99999999.99</A><R>1234.5678</R></doc>"},
	}
	for _, c := range cases {
		b, err := xml.Marshal(doc{c.a, c.r})
		if err != nil || string(b) != c.want {
			t.Errorf("Amount %v Rate %v: %s %v", c.a, c.r, b, err)
		}
		var back doc
		if err := xml.Unmarshal(b, &back); err != nil || float64(back.R) != float64(c.r) {
			t.Errorf("round trip %s: %+v %v", b, back, err)
		}
	}
}

func TestDate(t *testing.T) {
	d := time.Date(2026, 10, 18, 23, 30, 0, 0, time.UTC)
	if Date(d) != "20261018" || Date(time.Time{}) != "" {
		t.Errorf("Date: %q %q", Date(d), Date(time.Time{}))
	}
	p, err := ParseDate(" 20261018 ")
	if err != nil || p.Year() != 2026 || p.Month() != 10 || p.Day() != 18 || p.Location() != arca.ART {
		t.Errorf("ParseDate: %v %v", p, err)
	}
	if z, err := ParseDate(""); err != nil || !z.IsZero() {
		t.Errorf("ParseDate vacío: %v %v", z, err)
	}
	if _, err := ParseDate("2026-10-18"); err == nil {
		t.Error("ParseDate aceptó formato inválido")
	}
}

func TestFEParamGetTablas(t *testing.T) {
	for _, tc := range []struct {
		op     string
		call   func(*Client, context.Context) ([]Param, error)
		wantID string
		want   string
	}{
		{"FEParamGetTiposCbte", (*Client).FEParamGetTiposCbte, "11", "Factura C"},
		{"FEParamGetTiposConcepto", (*Client).FEParamGetTiposConcepto, "2", "Servicios"},
		{"FEParamGetTiposDoc", (*Client).FEParamGetTiposDoc, "96", "DNI"},
		{"FEParamGetTiposMonedas", (*Client).FEParamGetTiposMonedas, "DOL", "Dólar"},
		{"FEParamGetTiposTributos", (*Client).FEParamGetTiposTributos, "6", "Percepción de IVA"},
		{"FEParamGetTiposOpcional", (*Client).FEParamGetTiposOpcional, "2101", "CBU"},
	} {
		t.Run(tc.op, func(t *testing.T) {
			var got captured
			c, auth := client(t, tc.op+".xml", &got)
			rows, err := tc.call(c, context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if got.action != `"http://ar.gov.afip.dif.FEV1/`+tc.op+`"` || auth.service != Service {
				t.Errorf("SOAPAction %q, ticket para %q", got.action, auth.service)
			}
			wantContains(t, got.body, "<"+tc.op+` xmlns="http://ar.gov.afip.dif.FEV1/">`, "<Auth><Token>TOKEN</Token><Sign>SIGN</Sign><Cuit>20436823658</Cuit></Auth>")
			found := false
			for _, r := range rows {
				if r.Id == tc.wantID {
					found = strings.Contains(r.Desc, tc.want) && r.FchDesde != ""
				}
			}
			if !found || len(rows) < 2 {
				t.Errorf("%s: %d filas, no encontré %s/%s: %+v", tc.op, len(rows), tc.wantID, tc.want, rows)
			}
		})
	}
}

func TestFEParamGetTiposPaises(t *testing.T) {
	var got captured
	c, _ := client(t, "FEParamGetTiposPaises.xml", &got)
	rows, err := c.FEParamGetTiposPaises(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].Id != 200 || rows[0].Desc != "ARGENTINA" || rows[1].Id != 203 {
		t.Errorf("países: %+v", rows)
	}
	if got.action != `"http://ar.gov.afip.dif.FEV1/FEParamGetTiposPaises"` {
		t.Errorf("SOAPAction = %q", got.action)
	}
}

func TestFEParamGetActividades(t *testing.T) {
	var got captured
	c, _ := client(t, "FEParamGetActividades.xml", &got)
	rows, err := c.FEParamGetActividades(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].Id != 620100 || rows[0].Orden != 1 || !strings.Contains(rows[0].Desc, "CONSULTORES") || rows[1].Orden != 2 {
		t.Errorf("actividades: %+v", rows)
	}
	if got.action != `"http://ar.gov.afip.dif.FEV1/FEParamGetActividades"` {
		t.Errorf("SOAPAction = %q", got.action)
	}
}

func TestFECompTotXRequest(t *testing.T) {
	var got captured
	c, _ := client(t, "FECompTotXRequest.xml", &got)
	n, err := c.FECompTotXRequest(context.Background())
	if err != nil || n != 250 {
		t.Fatalf("RegXReq = %d, %v", n, err)
	}
	if got.action != `"http://ar.gov.afip.dif.FEV1/FECompTotXRequest"` {
		t.Errorf("SOAPAction = %q", got.action)
	}
	wantContains(t, got.body, `<FECompTotXRequest xmlns="http://ar.gov.afip.dif.FEV1/"><Auth>`)
}

func TestOnEvents(t *testing.T) {
	var events []Message
	var op string
	auth := &fakeAuth{}
	c := New(auth, Config{CUIT: 20436823658, TestHook: testhook.URL(nil, testhook.WSFE, server(t, "FECompUltimoAutorizado_events.xml", nil).URL),
		OnEvents: func(o string, ev []Message) { op, events = o, ev }})
	u, err := c.FECompUltimoAutorizado(context.Background(), 1, 11)
	if err != nil || u.CbteNro != 7 {
		t.Fatalf("último: %+v %v", u, err)
	}
	if op != "FECompUltimoAutorizado" || len(events) != 1 || events[0].Code != 1 || !strings.Contains(events[0].Msg, "mantenimiento") {
		t.Errorf("eventos: %q %+v", op, events)
	}
}

func TestErrorTransientYAuth(t *testing.T) {
	c, _ := client(t, "FECAESolicitar_502.xml", nil)
	_, err := c.FECAESolicitar(context.Background(), CAERequest{FeCabReq: CabRequest{PtoVta: 1, CbteTipo: 11}, FeDetReq: []DetRequest{{}}})
	var we *Error
	if !errors.As(err, &we) || !we.Transient() || we.AuthFailure() || !we.Has(CodeActiveTransaction) {
		t.Fatalf("esperaba Error transitorio 502: %v", err)
	}
	for _, tc := range []struct {
		codes     []int
		transient bool
		auth      bool
	}{
		{[]int{500}, true, false}, {[]int{501}, true, false}, {[]int{600}, false, true}, {[]int{601}, false, true},
		{[]int{602}, false, false}, {[]int{10016}, false, false}, {[]int{1005, 500}, true, false},
	} {
		e := &Error{Op: "x"}
		for _, code := range tc.codes {
			e.Errors = append(e.Errors, Message{Code: code})
		}
		if e.Transient() != tc.transient || e.AuthFailure() != tc.auth {
			t.Errorf("%v: Transient %v, AuthFailure %v", tc.codes, e.Transient(), e.AuthFailure())
		}
	}
}

func TestFECAESolicitarCantRegInconsistente(t *testing.T) {
	c, _ := client(t, "FECAESolicitar_aprobada.xml", nil)
	_, err := c.FECAESolicitar(context.Background(), CAERequest{FeCabReq: CabRequest{CantReg: 2, PtoVta: 1, CbteTipo: 11}, FeDetReq: []DetRequest{{}}})
	if err == nil || !strings.Contains(err.Error(), "CantReg") {
		t.Fatalf("esperaba error local por CantReg: %v", err)
	}
}

// flaky responde HTTP 503 las primeras n veces y después el fixture.
func flaky(t *testing.T, n int, fixture string) (*httptest.Server, *int) {
	t.Helper()
	b, err := os.ReadFile("testdata/" + fixture)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls <= n {
			w.WriteHeader(http.StatusServiceUnavailable)
			io.WriteString(w, "<html>caído</html>")
			return
		}
		w.Write(b)
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

func TestCallReintentaSoloConsultas(t *testing.T) {
	t.Run("FECompConsultar reintenta", func(t *testing.T) {
		srv, calls := flaky(t, 1, "FECompConsultar.xml")
		c := New(&fakeAuth{}, Config{CUIT: 20436823658, TestHook: testhook.URL(nil, testhook.WSFE, srv.URL)})
		if _, err := c.FECompConsultar(context.Background(), 11, 1, 1); err != nil || *calls != 2 {
			t.Fatalf("err=%v llamadas=%d", err, *calls)
		}
	})
	t.Run("FEParamGetTiposIva reintenta", func(t *testing.T) {
		srv, calls := flaky(t, 2, "FEParamGetTiposIva.xml")
		c := New(&fakeAuth{}, Config{CUIT: 20436823658, TestHook: testhook.URL(nil, testhook.WSFE, srv.URL)})
		if _, err := c.FEParamGetTiposIva(context.Background()); err != nil || *calls != 3 {
			t.Fatalf("err=%v llamadas=%d", err, *calls)
		}
	})
	t.Run("FECAESolicitar nunca reintenta", func(t *testing.T) {
		srv, calls := flaky(t, 1, "FECAESolicitar_aprobada.xml")
		c := New(&fakeAuth{}, Config{CUIT: 20436823658, TestHook: testhook.URL(nil, testhook.WSFE, srv.URL)})
		_, err := c.FECAESolicitar(context.Background(), CAERequest{FeCabReq: CabRequest{PtoVta: 1, CbteTipo: 11}, FeDetReq: []DetRequest{{}}})
		var te *arca.TransportError
		if !errors.As(err, &te) || !te.Temporary || *calls != 1 {
			t.Fatalf("err=%v llamadas=%d", err, *calls)
		}
	})
}

func TestOnEventsConSinResultados(t *testing.T) {
	var events []Message
	c := New(&fakeAuth{}, Config{CUIT: 20436823658, TestHook: testhook.URL(nil, testhook.WSFE, server(t, "FEParamGetPtosVenta_602_events.xml", nil).URL),
		OnEvents: func(_ string, ev []Message) { events = ev }})
	rows, err := c.FEParamGetPtosVenta(context.Background())
	if err != nil || len(rows) != 0 || len(events) != 1 || events[0].Code != 2 {
		t.Fatalf("602 con eventos: %v %v %+v", rows, err, events)
	}
}

// Timeout corta una llamada a un servidor que no responde en el plazo pedido y devuelve
// *arca.TransportError. FECAESolicitar no se reintenta, así que el plazo es uno solo.
func TestTimeout(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(func() { close(release); srv.Close() })
	c := New(&fakeAuth{}, Config{CUIT: 20436823658, Timeout: 200 * time.Millisecond, TestHook: testhook.URL(nil, testhook.WSFE, srv.URL)})
	start := time.Now()
	_, err := c.FECAESolicitar(context.Background(), facturaA())
	elapsed := time.Since(start)
	var te *arca.TransportError
	if !errors.As(err, &te) {
		t.Fatalf("esperaba *arca.TransportError: %v", err)
	}
	if elapsed < 200*time.Millisecond || elapsed > 3*time.Second {
		t.Errorf("cortó a los %v; el plazo era 200 ms", elapsed)
	}
}
