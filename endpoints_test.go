package genarca_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	genarca "github.com/tOMAS-gen/gen-arca"
	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/customers"
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
	"github.com/tOMAS-gen/gen-arca/padron/a13"
	"github.com/tOMAS-gen/gen-arca/padron/a4"
	"github.com/tOMAS-gen/gen-arca/padron/constancia"
	"github.com/tOMAS-gen/gen-arca/wsaa"
	"github.com/tOMAS-gen/gen-arca/wsfe"
)

// Las direcciones de ARCA son fijas y salen del ambiente: ningún servicio armado sin
// testhook.URL puede llamar a otro lado. Este test arma cada servicio como lo haría un
// sistema que importa la librería (sin cambiar direcciones) y mira a qué dirección sale
// cada pedido, sin red: el transporte (testhook.Wrap) graba la dirección y no envía nada.
func TestServiciosLlamanAlHostOficial(t *testing.T) {
	envs := []struct {
		env    arca.Environment
		issuer string
		want   map[string]string
	}{
		{arca.Testing, "Computadores Test", map[string]string{
			"wsaa": wsaa.URLTesting, "wsfe": wsfe.URLTesting, "a4": a4.URLTesting, "constancia": constancia.URLTesting, "a13": a13.URLTesting,
		}},
		{arca.Production, "Computadores", map[string]string{
			"wsaa": wsaa.URLProduction, "wsfe": wsfe.URLProduction, "a4": a4.URLProduction, "constancia": constancia.URLProduction, "a13": a13.URLProduction,
		}},
	}
	for _, e := range envs {
		t.Run(e.env.String(), func(t *testing.T) {
			for name, url := range e.want {
				if !strings.HasPrefix(url, "https://") || !strings.Contains(url, ".afip.gov.ar/") {
					t.Errorf("%s: dirección oficial inesperada %q", name, url)
				}
			}
			var mu sync.Mutex
			seen := map[string]bool{}
			hook := testhook.Wrap(nil, func(http.RoundTripper) http.RoundTripper {
				return roundTripFunc(func(r *http.Request) (*http.Response, error) {
					u := r.URL.String()
					mu.Lock()
					seen[u] = true
					mu.Unlock()
					if strings.Contains(r.URL.Host, "wsaa") {
						return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(loginCmsOK()))}, nil
					}
					// 400 no es temporario: sin reintentos, el test no espera.
					return &http.Response{StatusCode: 400, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("sin red en este test"))}, nil
				})
			})
			ctx := context.Background()
			g, err := genarca.New(genarca.Config{
				Credentials: string(credentials(t, e.issuer)), Production: e.env == arca.Production,
				TestHook: hook, IssuerCategory: customers.Monotax,
			})
			if err != nil {
				t.Fatal(err)
			}
			// Por la puerta: wsaa (ticket), constancia (cliente) y wsfe (puntos de venta).
			g.Customers.ByTaxID(ctx, 20002460123)
			g.Invoices.Issuer(ctx)
			// Los conectores armados directo, con la misma autenticación.
			a4.New(g.Auth, a4.Config{Env: g.Env, CUITRepresentada: g.CUIT, TestHook: hook}).GetPersona(ctx, 20002460123)
			a13.New(g.Auth, a13.Config{Env: g.Env, CUITRepresentada: g.CUIT, TestHook: hook}).GetIDsByDocument(ctx, 11709676)
			constancia.New(g.Auth, constancia.Config{Env: g.Env, CUITRepresentada: g.CUIT, TestHook: hook}).Dummy(ctx)
			wsfe.New(g.Auth, wsfe.Config{Env: g.Env, CUIT: g.CUIT, TestHook: hook}).FEDummy(ctx)

			for name, url := range e.want {
				if !seen[url] {
					t.Errorf("%s no llamó a %s", name, url)
				}
			}
			allowed := map[string]bool{}
			for _, url := range e.want {
				allowed[url] = true
			}
			for u := range seen {
				if !allowed[u] {
					t.Errorf("pedido a una dirección que no es oficial: %s", u)
				}
			}
		})
	}
}
