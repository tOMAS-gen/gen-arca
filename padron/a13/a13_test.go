package a13

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
)

type fakeAuth struct{ service string }

func (f *fakeAuth) Ticket(_ context.Context, service string) (*arca.Ticket, error) {
	f.service = service
	return &arca.Ticket{Service: service, Token: "TOKEN", Sign: "SIGN"}, nil
}

func server(t *testing.T, status int, body string, check func(req string)) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if check != nil {
			check(string(b))
		}
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func wants(t *testing.T, req string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(req, w) {
			t.Errorf("request sin %q:\n%s", w, req)
		}
	}
}

func TestGetPersona(t *testing.T) {
	srv := server(t, 200, fixture(t, "getPersona.xml"), func(req string) {
		wants(t, req, "<a13:getPersona ", `xmlns:a13="http://a13.soap.ws.server.puc.sr/"`,
			"<token>TOKEN</token>", "<sign>SIGN</sign>", "<cuitRepresentada>20188192514</cuitRepresentada>", "<idPersona>27015942210</idPersona>")
	})
	auth := &fakeAuth{}
	r, err := New(auth, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.A13, srv.URL)}).GetPersona(context.Background(), 27015942210)
	if err != nil {
		t.Fatal(err)
	}
	if auth.service != Service {
		t.Errorf("ticket pedido para %q", auth.service)
	}
	p := r.Persona
	if p == nil || p.IDPersona != 27015942210 || p.Nombre != "JAZMIN" || p.Apellido != "INTENTAR" || p.TipoDocumento != "LC" || p.EstadoClave != "ACTIVO" {
		t.Fatalf("persona: %+v", p)
	}
	if p.IDActividadPrincipal != 551023 || p.PeriodoActividadPrincipal != 201311 || p.FechaNacimiento.Year() != 1936 {
		t.Errorf("actividad/nacimiento: %+v", p)
	}
	if len(p.Domicilios) != 2 {
		t.Fatalf("domicilios: %+v", p.Domicilios)
	}
	d := p.Domicilios[0]
	if d.TipoDomicilio != "FISCAL" || d.Calle != "AV LOS INCAS" || d.Numero != 4137 || d.PostalCode() != "5881" || d.Localidad != "MERLO" || d.IDProvincia != 11 || d.EstadoDomicilio != "CONFIRMADO" {
		t.Errorf("domicilio fiscal: %+v", d)
	}
	if r.Metadata.FechaHora.Year() != 2018 {
		t.Errorf("metadata: %+v", r.Metadata)
	}
}

func TestGetPersonaV2(t *testing.T) {
	srv := server(t, 200, fixture(t, "getPersonaV2.xml"), func(req string) {
		wants(t, req, "<a13:getPersonaV2 ", "<idPersona>20002444233</idPersona>")
	})
	r, err := New(&fakeAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.A13, srv.URL)}).GetPersonaV2(context.Background(), 20002444233)
	if err != nil {
		t.Fatal(err)
	}
	if p := r.Persona; p == nil || p.EstadoClave != "INACTIVO" || p.FormaJuridica != "FIDEICOMISO TESTAMENTARIO" || p.FechaNacimiento.Year() != 1916 {
		t.Fatalf("persona: %+v", p)
	}
}

func TestGetIDsByDocument(t *testing.T) {
	srv := server(t, 200, fixture(t, "getIdPersonaListByDocumento.xml"), func(req string) {
		wants(t, req, "<a13:getIdPersonaListByDocumento ", "<cuitRepresentada>20188192514</cuitRepresentada>", "<documento>11709676</documento>")
	})
	r, err := New(&fakeAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.A13, srv.URL)}).GetIDsByDocument(context.Background(), 11709676)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.IDPersona) != 2 || r.IDPersona[0] != 23117096769 || r.IDPersona[1] != 27117096764 || r.Metadata.Servidor == "" {
		t.Fatalf("lista: %+v", r)
	}
	if _, err := New(&fakeAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.A13, srv.URL)}).GetIDsByDocument(context.Background(), 0); err == nil {
		t.Error("esperaba error con documento 0")
	}
}

func TestFaultYValidaciones(t *testing.T) {
	srv := server(t, 500, `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><soap:Fault>`+
		`<faultcode>soap:Server</faultcode><faultstring>La Clave (CUIT/CUIL) consultada es inexistente</faultstring></soap:Fault></soap:Body></soap:Envelope>`, nil)
	_, err := New(&fakeAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.A13, srv.URL)}).GetPersona(context.Background(), 20002460123)
	var f *arca.Fault
	if !errors.As(err, &f) || !strings.Contains(f.Message, "inexistente") {
		t.Fatalf("esperaba arca.Fault, got %v", err)
	}
	if _, err := New(&fakeAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.A13, srv.URL)}).GetPersona(context.Background(), 20002460124); err == nil {
		t.Error("esperaba error por CUIT inválida")
	}
}

func TestDummyYURLs(t *testing.T) {
	srv := server(t, 200, `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><ns2:dummyResponse xmlns:ns2="http://a13.soap.ws.server.puc.sr/"><return><appserver>OK</appserver><authserver>OK</authserver><dbserver>OK</dbserver></return></ns2:dummyResponse></soap:Body></soap:Envelope>`,
		func(req string) { wants(t, req, "<a13:dummy") })
	if r, err := New(nil, Config{TestHook: testhook.URL(nil, testhook.A13, srv.URL)}).Dummy(context.Background()); err != nil || r.AppServer != "OK" {
		t.Fatalf("dummy: %+v %v", r, err)
	}
	if New(nil, Config{}).url != URLTesting || New(nil, Config{Env: arca.Production}).url != URLProduction {
		t.Error("URLs por ambiente")
	}
}

func TestSinCUITRepresentada(t *testing.T) {
	calls := 0
	srv := server(t, 200, "", func(string) { calls++ })
	c := New(&fakeAuth{}, Config{TestHook: testhook.URL(nil, testhook.A13, srv.URL)})
	if _, err := c.GetPersonaV2(context.Background(), 20002307554); err == nil || !strings.Contains(err.Error(), "CUITRepresentada") {
		t.Errorf("GetPersonaV2: %v", err)
	}
	if _, err := c.GetIDsByDocument(context.Background(), 11709676); err == nil || !strings.Contains(err.Error(), "CUITRepresentada") {
		t.Errorf("GetIDsByDocument: %v", err)
	}
	if calls != 0 {
		t.Errorf("no debía llamar a ARCA: %d llamadas", calls)
	}
}

func TestTransporte(t *testing.T) {
	t.Run("HTML en vez de SOAP", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(503)
			io.WriteString(w, "<html>mantenimiento</html>")
		}))
		t.Cleanup(srv.Close)
		_, err := New(&fakeAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.A13, srv.URL)}).GetPersonaV2(context.Background(), 20002307554)
		var te *arca.TransportError
		if !errors.As(err, &te) || !te.Temporary || te.Status != 503 {
			t.Fatalf("esperaba TransportError temporario: %v", err)
		}
	})
	t.Run("el ticket falla", func(t *testing.T) {
		calls := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++ }))
		t.Cleanup(srv.Close)
		_, err := New(failAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.A13, srv.URL)}).GetPersonaV2(context.Background(), 20002307554)
		if err == nil || !strings.Contains(err.Error(), "sin ticket") || calls != 0 {
			t.Fatalf("esperaba el error del ticket sin llamar: %v (%d llamadas)", err, calls)
		}
	})
	t.Run("contexto cancelado", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.Copy(io.Discard, r.Body); <-r.Context().Done() }))
		t.Cleanup(srv.Close)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := New(&fakeAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.A13, srv.URL)}).GetPersonaV2(ctx, 20002307554)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("esperaba context.Canceled: %v", err)
		}
	})
}

type failAuth struct{}

func (failAuth) Ticket(context.Context, string) (*arca.Ticket, error) {
	return nil, errors.New("wsaa: sin ticket")
}
