package scenario

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/homologacion/internal/devkit"
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
	"github.com/tOMAS-gen/gen-arca/wsfe"
)

type fakeAuth struct{}

func (fakeAuth) Ticket(_ context.Context, s string) (*arca.Ticket, error) {
	return &arca.Ticket{Service: s, Token: "T", Sign: "S"}, nil
}

// fakeWsfe cuenta los pedidos por operación y responde un Fault (alcanza para ver si el
// pedido llegó y si la respuesta volvió).
type fakeWsfe struct {
	mu    sync.Mutex
	calls map[string]int
}

func (f *fakeWsfe) server(t *testing.T) string {
	f.calls = map[string]int{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		op := r.Header.Get("SOAPAction")
		f.mu.Lock()
		f.calls[op[strings.LastIndex(op, "/")+1:len(op)-1]]++
		f.mu.Unlock()
		w.WriteHeader(500)
		io.WriteString(w, `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><soap:Fault><faultcode>soap:Client</faultcode><faultstring>falso</faultstring></soap:Fault></soap:Body></soap:Envelope>`)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func (f *fakeWsfe) count(op string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[op]
}

// El banco descarta la respuesta de FECAESolicitar sobre el transporte de la librería
// (por TestHook) y el recorder igual graba lo que respondió el servidor.
func TestDescartaLaRespuestaYGraba(t *testing.T) {
	f := &fakeWsfe{}
	url := f.server(t)
	k := &devkit.Kit{Root: t.TempDir()}
	drop := &dropResponse{op: "FECAESolicitar"}
	r := k.Run("wsfe.FECAESolicitar", "descartada", nil, func(ctx context.Context, hook *testhook.Hook) (any, error) {
		c := wsfe.New(fakeAuth{}, wsfe.Config{CUIT: 20436823658, TestHook: testhook.Wrap(testhook.URL(hook, testhook.WSFE, url), drop.wrap)})
		return c.FECAESolicitar(ctx, wsfe.CAERequest{FeCabReq: wsfe.CabRequest{CantReg: 1, PtoVta: 1, CbteTipo: 11}, FeDetReq: []wsfe.DetRequest{{}}})
	})
	var te *arca.TransportError
	if !errors.As(r.Err, &te) || f.count("FECAESolicitar") != 1 || drop.count() != 1 {
		t.Fatalf("err %v, llegaron %d, descartadas %d", r.Err, f.count("FECAESolicitar"), drop.count())
	}
	files, _ := devkit.Entries(k.HistoryDir("wsfe.FECAESolicitar", "descartada"))
	e, err := devkit.Load(files[0])
	if err != nil || len(e.HTTP) != 1 || e.HTTP[0].Status != 500 || !strings.Contains(e.HTTP[0].Response, "falso") {
		t.Errorf("el historial tiene que tener la respuesta descartada: %+v %v", e, err)
	}
}

// neverSend corta FECAESolicitar antes de enviarlo: el servidor no recibe nada, y las
// demás operaciones pasan.
func TestNuncaEnvia(t *testing.T) {
	f := &fakeWsfe{}
	url := f.server(t)
	c := wsfe.New(fakeAuth{}, wsfe.Config{CUIT: 20436823658, TestHook: testhook.Wrap(testhook.URL(nil, testhook.WSFE, url), neverSend("FECAESolicitar"))})
	_, err := c.FECAESolicitar(context.Background(), wsfe.CAERequest{FeCabReq: wsfe.CabRequest{CantReg: 1, PtoVta: 1, CbteTipo: 11}, FeDetReq: []wsfe.DetRequest{{}}})
	var te *arca.TransportError
	if !errors.As(err, &te) || f.count("FECAESolicitar") != 0 {
		t.Fatalf("err %v, llegaron %d", err, f.count("FECAESolicitar"))
	}
	if _, err := c.FECompUltimoAutorizado(context.Background(), 1, 11); err == nil || f.count("FECompUltimoAutorizado") == 0 {
		t.Errorf("las demás operaciones tienen que llegar: %v, %d", err, f.count("FECompUltimoAutorizado"))
	}
}

// Un gancho que intercepta los pedidos (como el del ticket compartido de WSAA) ve cada
// uno y los deja pasar.
func TestInterceptaPedidos(t *testing.T) {
	f := &fakeWsfe{}
	url := f.server(t)
	calls := 0
	hook := testhook.Wrap(testhook.URL(nil, testhook.WSFE, url), func(base http.RoundTripper) http.RoundTripper {
		return roundTripFunc(func(r *http.Request) (*http.Response, error) {
			calls++
			return base.RoundTrip(r)
		})
	})
	wsfe.New(fakeAuth{}, wsfe.Config{CUIT: 20436823658, TestHook: hook}).FECompUltimoAutorizado(context.Background(), 1, 11)
	if calls == 0 || calls != f.count("FECompUltimoAutorizado") {
		t.Errorf("interceptados %d, llegaron %d", calls, f.count("FECompUltimoAutorizado"))
	}
}
