package constancia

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

func server(t *testing.T, body string, check func(req string)) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if check != nil {
			check(string(b))
		}
		io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestGetPersona(t *testing.T) {
	fixture, err := os.ReadFile("testdata/getPersona_v2.xml")
	if err != nil {
		t.Fatal(err)
	}
	srv := server(t, string(fixture), func(req string) {
		for _, want := range []string{"<a5:getPersona_v2", `xmlns:a5="http://a5.soap.ws.server.puc.sr/"`,
			"<token>TOKEN</token>", "<cuitRepresentada>20188192514</cuitRepresentada>", "<idPersona>20002307554</idPersona>"} {
			if !strings.Contains(req, want) {
				t.Errorf("request sin %q:\n%s", want, req)
			}
		}
	})
	auth := &fakeAuth{}
	r, err := New(auth, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.Constancia, srv.URL)}).GetPersona(context.Background(), 20002307554)
	if err != nil {
		t.Fatal(err)
	}
	if auth.service != Service {
		t.Errorf("ticket pedido para %q", auth.service)
	}
	g := r.DatosGenerales
	if g == nil || g.IDPersona != 20002307554 || g.Nombre != "JUAN" || g.EsSucesion != "NO" {
		t.Fatalf("datosGenerales: %+v", g)
	}
	if g.DomicilioFiscal == nil || g.DomicilioFiscal.Direccion != "CALLE FALSA 123" || g.Dependencia.Direccion != "AV SIEMPRE VIVA 1000" {
		t.Errorf("domicilio/dependencia: %+v %+v", g.DomicilioFiscal, g.Dependencia)
	}
	if len(g.Caracterizaciones) != 1 || g.Caracterizaciones[0].IDCaracterizacion != 639 || g.Caracterizaciones[0].FechaSolicitud != 20260211 {
		t.Errorf("caracterizaciones: %+v", g.Caracterizaciones)
	}
	m := r.DatosMonotributo
	if m == nil || m.CategoriaMonotributo.IDCategoria != 13 || m.ActividadMonotributista.IDActividad != 620200 || len(m.Impuestos) != 1 || m.Impuestos[0].Motivo != "DJ REVALIDACION" {
		t.Errorf("monotributo: %+v", m)
	}
	if r.DatosRegimenGeneral != nil {
		t.Errorf("no esperaba régimen general: %+v", r.DatosRegimenGeneral)
	}
	if r.ErrorRegimenGeneral == nil || len(r.ErrorRegimenGeneral.Errores) != 1 || !strings.HasPrefix(r.ErrorRegimenGeneral.Mensaje, "No cumple") {
		t.Errorf("errorRegimenGeneral: %+v", r.ErrorRegimenGeneral)
	}
	if r.Metadata.FechaHora.Year() != 2026 {
		t.Errorf("metadata: %+v", r.Metadata)
	}
}

func TestGetPersonaList(t *testing.T) {
	body := `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body>` +
		`<ns2:getPersonaList_v2Response xmlns:ns2="http://a5.soap.ws.server.puc.sr/"><personaListReturn>` +
		`<metadata><servidor>x</servidor></metadata>` +
		`<persona><datosGenerales><idPersona>20002307554</idPersona><tipoPersona>FISICA</tipoPersona></datosGenerales></persona>` +
		`<persona><errorConstancia><idPersona>20002460123</idPersona><error>La clave se encuentra inactiva</error></errorConstancia></persona>` +
		`</personaListReturn></ns2:getPersonaList_v2Response></soap:Body></soap:Envelope>`
	srv := server(t, body, func(req string) {
		if !strings.Contains(req, "<a5:getPersonaList_v2") || strings.Count(req, "<idPersona>") != 2 {
			t.Errorf("request: %s", req)
		}
	})
	c := New(&fakeAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.Constancia, srv.URL)})
	r, err := c.GetPersonaList(context.Background(), []int64{20002307554, 20002460123})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Personas) != 2 || r.Personas[0].DatosGenerales.IDPersona != 20002307554 ||
		r.Personas[1].ErrorConstancia == nil || r.Personas[1].ErrorConstancia.Errores[0] != "La clave se encuentra inactiva" {
		t.Fatalf("personas: %+v", r.Personas)
	}
}

func TestGetPersonaListLimites(t *testing.T) {
	c := New(&fakeAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.Constancia, "http://127.0.0.1:0")})
	if _, err := c.GetPersonaList(context.Background(), nil); err == nil {
		t.Error("esperaba error con lista vacía")
	}
	if _, err := c.GetPersonaList(context.Background(), make([]int64, MaxPersonaList+1)); err == nil {
		t.Error("esperaba error con más de 250")
	}
	if _, err := c.GetPersonaList(context.Background(), []int64{20002307555}); err == nil {
		t.Error("esperaba error por CUIT inválida")
	}
}

func TestSinCUITRepresentada(t *testing.T) {
	calls := 0
	srv := server(t, "", func(string) { calls++ })
	c := New(&fakeAuth{}, Config{TestHook: testhook.URL(nil, testhook.Constancia, srv.URL)})
	if _, err := c.GetPersona(context.Background(), 20002307554); err == nil || !strings.Contains(err.Error(), "CUITRepresentada") {
		t.Errorf("GetPersona: %v", err)
	}
	if _, err := c.GetPersonaList(context.Background(), []int64{20002307554}); err == nil || !strings.Contains(err.Error(), "CUITRepresentada") {
		t.Errorf("GetPersonaList: %v", err)
	}
	if calls != 0 {
		t.Errorf("no debía llamar a ARCA: %d llamadas", calls)
	}
}

const faultNoExiste = `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><soap:Fault>` +
	`<faultcode>soap:Server</faultcode><faultstring>No existe persona con ese Id</faultstring></soap:Fault></soap:Body></soap:Envelope>`

func TestDummyYURLs(t *testing.T) {
	srv := server(t, `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><ns2:dummyResponse xmlns:ns2="http://a5.soap.ws.server.puc.sr/"><return><appserver>OK</appserver><authserver>OK</authserver><dbserver>OK</dbserver></return></ns2:dummyResponse></soap:Body></soap:Envelope>`, nil)
	if r, err := New(nil, Config{TestHook: testhook.URL(nil, testhook.Constancia, srv.URL)}).Dummy(context.Background()); err != nil || r.AppServer != "OK" || r.DBServer != "OK" {
		t.Errorf("dummy: %+v %v", r, err)
	}
	if New(nil, Config{}).url != URLTesting || New(nil, Config{Env: arca.Production}).url != URLProduction {
		t.Error("URL por defecto")
	}
}

func TestFaultYNoExiste(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		io.WriteString(w, faultNoExiste)
	}))
	t.Cleanup(srv.Close)
	_, err := New(&fakeAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.Constancia, srv.URL)}).GetPersona(context.Background(), 20002307554)
	var f *arca.Fault
	if !errors.As(err, &f) || !IsNotFound(err) {
		t.Fatalf("esperaba *arca.Fault de no existe: %v", err)
	}
	if IsNotFound(&arca.Fault{Message: "No es posible calcular el id AT"}) || IsNotFound(errors.New("x")) {
		t.Error("falso positivo")
	}
	if _, err := New(&fakeAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.Constancia, srv.URL)}).GetPersona(context.Background(), 123); err == nil || !strings.Contains(err.Error(), "inválida") {
		t.Errorf("CUIT inválida: %v", err)
	}
}

func TestErrorConstanciaBlocking(t *testing.T) {
	e := &ErrorConstancia{Errores: []string{"La CUIT se encuentra cancelada", "Falta registrar datos biométricos", "Clave limitada por falta de presentación"}}
	if b := e.Blocking(); len(b) != 2 || !strings.Contains(b[0], "cancelada") || !strings.Contains(b[1], "limitada") {
		t.Errorf("Blocking: %v", b)
	}
	var nilErr *ErrorConstancia
	if nilErr.Blocking() != nil {
		t.Error("nil")
	}
}

func TestTransporte(t *testing.T) {
	t.Run("HTML en vez de SOAP", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(503)
			io.WriteString(w, "<html>mantenimiento</html>")
		}))
		t.Cleanup(srv.Close)
		_, err := New(&fakeAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.Constancia, srv.URL)}).GetPersona(context.Background(), 20002307554)
		var te *arca.TransportError
		if !errors.As(err, &te) || !te.Temporary || te.Status != 503 {
			t.Fatalf("esperaba TransportError temporario: %v", err)
		}
	})
	t.Run("el ticket falla", func(t *testing.T) {
		calls := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++ }))
		t.Cleanup(srv.Close)
		_, err := New(failAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.Constancia, srv.URL)}).GetPersona(context.Background(), 20002307554)
		if err == nil || !strings.Contains(err.Error(), "sin ticket") || calls != 0 {
			t.Fatalf("esperaba el error del ticket sin llamar: %v (%d llamadas)", err, calls)
		}
	})
	t.Run("contexto cancelado", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.Copy(io.Discard, r.Body); <-r.Context().Done() }))
		t.Cleanup(srv.Close)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := New(&fakeAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.Constancia, srv.URL)}).GetPersona(ctx, 20002307554)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("esperaba context.Canceled: %v", err)
		}
	})
}

type failAuth struct{}

func (failAuth) Ticket(context.Context, string) (*arca.Ticket, error) {
	return nil, errors.New("wsaa: sin ticket")
}
