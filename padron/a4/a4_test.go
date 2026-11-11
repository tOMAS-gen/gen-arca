package a4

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

func TestGetPersona(t *testing.T) {
	fixture, err := os.ReadFile("testdata/getPersona.xml")
	if err != nil {
		t.Fatal(err)
	}
	srv := server(t, 200, string(fixture), func(req string) {
		for _, want := range []string{"<a4:getPersona", `xmlns:a4="http://a4.soap.ws.server.puc.sr/"`,
			"<token>TOKEN</token>", "<sign>SIGN</sign>", "<cuitRepresentada>20188192514</cuitRepresentada>", "<idPersona>20002307554</idPersona>"} {
			if !strings.Contains(req, want) {
				t.Errorf("request sin %q:\n%s", want, req)
			}
		}
	})
	auth := &fakeAuth{}
	c := New(auth, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.A4, srv.URL)})
	r, err := c.GetPersona(context.Background(), 20002307554)
	if err != nil {
		t.Fatal(err)
	}
	if auth.service != Service {
		t.Errorf("ticket pedido para %q", auth.service)
	}
	p := r.Persona
	if p == nil {
		t.Fatal("persona nil")
	}
	if p.IDPersona != 20002307554 || p.Nombre != "JUAN" || p.Apellido != "PEREZ" || p.TipoPersona != "FISICA" || p.Sexo != "MASCULINO" {
		t.Errorf("datos generales: %+v", p)
	}
	if p.FechaNacimiento == nil || p.FechaNacimiento.Year() != 1980 {
		t.Errorf("fechaNacimiento: %v", p.FechaNacimiento)
	}
	if len(p.Domicilios) != 4 || p.Domicilios[0].TipoDomicilio != "FISCAL" || p.Domicilios[1].Localidad != "JUNIN DE LOS ANDES" ||
		p.Domicilios[3].TipoDomicilio != "LOCALES Y ESTABLECIMIENTOS" || p.Domicilios[3].Orden != 1 || p.Domicilios[3].DatoAdicional != "ESQ. SALGUERO" || p.Domicilios[3].TipoDatoAdicional != "ESQUINA" {
		t.Errorf("domicilios: %+v", p.Domicilios)
	}
	if len(p.Impuestos) != 2 || p.Impuestos[1].IDImpuesto != 30 || p.Impuestos[0].FFInscripcion.Year() != 2002 {
		t.Errorf("impuestos: %+v", p.Impuestos)
	}
	if len(p.Actividades) != 1 || p.Actividades[0].IDActividad != 620200 || p.Actividades[0].Periodo != 201311 {
		t.Errorf("actividades: %+v", p.Actividades)
	}
	if len(p.Regimenes) != 1 || p.Regimenes[0].TipoRegimen != "RETENCION" {
		t.Errorf("regimenes: %+v", p.Regimenes)
	}
	if len(p.Categorias) != 1 || len(p.Relaciones) != 1 || p.Relaciones[0].IDPersonaAsociada != 30500010912 {
		t.Errorf("categorias/relaciones: %+v %+v", p.Categorias, p.Relaciones)
	}
	if len(p.Telefonos) != 1 || p.Telefonos[0].Numero != 1145678901 || len(p.Emails) != 1 || p.Emails[0].Direccion != "contacto@example.com" {
		t.Errorf("contacto: %+v %+v", p.Telefonos, p.Emails)
	}
	if p.Dependencia == nil || p.Dependencia.IDDependencia != 10 || r.Metadata.Servidor == "" {
		t.Errorf("dependencia/metadata: %+v %+v", p.Dependencia, r.Metadata)
	}
}

func TestGetPersonaFault(t *testing.T) {
	srv := server(t, 500, `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><soap:Fault>`+
		`<faultcode>soap:Server</faultcode><faultstring>No existe persona con ese Id</faultstring></soap:Fault></soap:Body></soap:Envelope>`, nil)
	c := New(&fakeAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.A4, srv.URL)})
	_, err := c.GetPersona(context.Background(), 20002307554)
	var f *arca.Fault
	if !errors.As(err, &f) || f.Message != "No existe persona con ese Id" {
		t.Fatalf("esperaba arca.Fault, got %v", err)
	}
}

func TestGetPersonaCUITInvalida(t *testing.T) {
	c := New(&fakeAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.A4, "http://127.0.0.1:0")})
	if _, err := c.GetPersona(context.Background(), 20002307555); err == nil {
		t.Fatal("esperaba error por CUIT inválida")
	}
}

func TestDummy(t *testing.T) {
	srv := server(t, 200, `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body>`+
		`<ns2:dummyResponse xmlns:ns2="http://a4.soap.ws.server.puc.sr/"><return><appserver>OK</appserver><authserver>OK</authserver><dbserver>OK</dbserver></return></ns2:dummyResponse>`+
		`</soap:Body></soap:Envelope>`, func(req string) {
		if !strings.Contains(req, "<a4:dummy") {
			t.Errorf("request: %s", req)
		}
	})
	r, err := New(&fakeAuth{}, Config{TestHook: testhook.URL(nil, testhook.A4, srv.URL)}).Dummy(context.Background())
	if err != nil || r.AppServer != "OK" || r.AuthServer != "OK" || r.DBServer != "OK" {
		t.Fatalf("dummy: %+v %v", r, err)
	}
}

func TestDefaultURL(t *testing.T) {
	if New(nil, Config{}).url != URLTesting || New(nil, Config{Env: arca.Production}).url != URLProduction {
		t.Fatal("URLs por ambiente incorrectas")
	}
}

func TestGetPersonaSinCUITRepresentada(t *testing.T) {
	calls := 0
	srv := server(t, 200, "", func(string) { calls++ })
	c := New(&fakeAuth{}, Config{TestHook: testhook.URL(nil, testhook.A4, srv.URL)})
	if _, err := c.GetPersona(context.Background(), 20002307554); err == nil || !strings.Contains(err.Error(), "CUITRepresentada") || calls != 0 {
		t.Fatalf("esperaba error por CUITRepresentada sin llamar a ARCA: %v (llamadas %d)", err, calls)
	}
}

func TestTransporte(t *testing.T) {
	t.Run("HTML en vez de SOAP", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(503)
			io.WriteString(w, "<html>mantenimiento</html>")
		}))
		t.Cleanup(srv.Close)
		_, err := New(&fakeAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.A4, srv.URL)}).GetPersona(context.Background(), 20002307554)
		var te *arca.TransportError
		if !errors.As(err, &te) || !te.Temporary || te.Status != 503 {
			t.Fatalf("esperaba TransportError temporario: %v", err)
		}
	})
	t.Run("el ticket falla", func(t *testing.T) {
		calls := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++ }))
		t.Cleanup(srv.Close)
		_, err := New(failAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.A4, srv.URL)}).GetPersona(context.Background(), 20002307554)
		if err == nil || !strings.Contains(err.Error(), "sin ticket") || calls != 0 {
			t.Fatalf("esperaba el error del ticket sin llamar: %v (%d llamadas)", err, calls)
		}
	})
	t.Run("contexto cancelado", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.Copy(io.Discard, r.Body); <-r.Context().Done() }))
		t.Cleanup(srv.Close)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := New(&fakeAuth{}, Config{CUITRepresentada: 20188192514, TestHook: testhook.URL(nil, testhook.A4, srv.URL)}).GetPersona(ctx, 20002307554)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("esperaba context.Canceled: %v", err)
		}
	})
}

type failAuth struct{}

func (failAuth) Ticket(context.Context, string) (*arca.Ticket, error) {
	return nil, errors.New("wsaa: sin ticket")
}
