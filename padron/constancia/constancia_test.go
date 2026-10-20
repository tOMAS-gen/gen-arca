package constancia

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/tOMAS-gen/gen-arca/arca"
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
	r, err := New(auth, Config{CUITRepresentada: 20188192514, URL: srv.URL}).GetPersona(context.Background(), 20002307554)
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
	c := New(&fakeAuth{}, Config{CUITRepresentada: 20188192514, URL: srv.URL})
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
	c := New(&fakeAuth{}, Config{CUITRepresentada: 20188192514, URL: "http://127.0.0.1:0"})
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
	c := New(&fakeAuth{}, Config{URL: srv.URL})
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
