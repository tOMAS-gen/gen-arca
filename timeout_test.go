package genarca_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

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

// hangingARCA imita un ARCA que no responde: cada pedido queda colgado hasta que el
// cliente lo corta, y se anota cuánto duró cada intento por dirección. Si answerWSAA,
// el login responde bien (para llegar a los demás servicios con ticket).
type hangingARCA struct {
	answerWSAA bool
	mu         sync.Mutex
	attempts   map[string][]time.Duration
}

func (h *hangingARCA) hook() *testhook.Hook {
	return testhook.Wrap(nil, func(http.RoundTripper) http.RoundTripper {
		return roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if h.answerWSAA && strings.Contains(r.URL.Host, "wsaa") {
				return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(loginCmsOK()))}, nil
			}
			start := time.Now()
			<-r.Context().Done() // solo el plazo del cliente lo corta
			h.mu.Lock()
			h.attempts[r.URL.String()] = append(h.attempts[r.URL.String()], time.Since(start))
			h.mu.Unlock()
			return nil, r.Context().Err()
		})
	})
}

// check exige que la llamada haya fallado con *arca.TransportError y que cada intento
// contra url se haya cortado en el plazo pedido (con o sin reintentos).
func (h *hangingARCA) check(t *testing.T, name, url string, timeout time.Duration, err error) {
	t.Helper()
	var te *arca.TransportError
	if !errors.As(err, &te) {
		t.Errorf("%s: esperaba *arca.TransportError, got %v", name, err)
	}
	h.mu.Lock()
	got := h.attempts[url]
	h.mu.Unlock()
	if len(got) == 0 {
		t.Errorf("%s: ningún intento contra %s", name, url)
	}
	for i, d := range got {
		if d < timeout-50*time.Millisecond || d > timeout+2*time.Second {
			t.Errorf("%s: el intento %d contra %s duró %v; el plazo era %v", name, i+1, url, d, timeout)
		}
	}
}

// Timeout llega a todos los servicios: frente a un ARCA que no responde, cada pedido
// de wsaa, wsfe, padrón A4, A13 y constancia se corta en el plazo de la Config, por
// la puerta (genarca.Config.Timeout) o armando el conector directo.
func TestTimeoutEnTodosLosServicios(t *testing.T) {
	const timeout = 150 * time.Millisecond
	ctx := context.Background()

	t.Run("wsaa", func(t *testing.T) {
		t.Parallel()
		h := &hangingARCA{attempts: map[string][]time.Duration{}}
		g, err := genarca.New(genarca.Config{Credentials: string(credentials(t, "Computadores Test")), Timeout: timeout, TestHook: h.hook(), IssuerCategory: customers.Monotax})
		if err != nil {
			t.Fatal(err)
		}
		_, err = g.Auth.Ticket(ctx, "wsfe")
		h.check(t, "wsaa", wsaa.URLTesting, timeout, err)
	})

	h := &hangingARCA{answerWSAA: true, attempts: map[string][]time.Duration{}}
	hook := h.hook()
	g, err := genarca.New(genarca.Config{Credentials: string(credentials(t, "Computadores Test")), Timeout: timeout, TestHook: hook, IssuerCategory: customers.Monotax})
	if err != nil {
		t.Fatal(err)
	}
	calls := []struct {
		name, url string
		call      func() error
	}{
		{"wsfe (Invoices)", wsfe.URLTesting, func() error { _, err := g.Invoices.Issuer(ctx); return err }},
		{"constancia (Customers)", constancia.URLTesting, func() error { _, err := g.Customers.ByTaxID(ctx, 20002460123); return err }},
		{"a4", a4.URLTesting, func() error {
			_, err := a4.New(g.Auth, a4.Config{Env: g.Env, CUITRepresentada: g.CUIT, Timeout: timeout, TestHook: hook}).GetPersona(ctx, 20002460123)
			return err
		}},
		{"a13", a13.URLTesting, func() error {
			_, err := a13.New(g.Auth, a13.Config{Env: g.Env, CUITRepresentada: g.CUIT, Timeout: timeout, TestHook: hook}).GetIDsByDocument(ctx, 11709676)
			return err
		}},
	}
	for _, c := range calls {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			h.check(t, c.name, c.url, timeout, c.call())
		})
	}
}
