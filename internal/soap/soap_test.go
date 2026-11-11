package soap

import (
	"context"
	"crypto/tls"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
)

type ping struct {
	XMLName xml.Name `xml:"http://example.test/ns Ping"`
	Value   string   `xml:"Value"`
}

type pong struct {
	Result string `xml:"PingResult"`
}

func server(t *testing.T, status int, body string, check func(r *http.Request, body string)) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if check != nil {
			check(r, string(b))
		}
		if status != 0 {
			w.WriteHeader(status)
		}
		io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

const okBody = `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body>` +
	`<PingResponse xmlns="http://example.test/ns"><PingResult>pong</PingResult></PingResponse></soap:Body></soap:Envelope>`

const faultXMLBody = `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><soap:Fault>` +
	`<faultcode>soap:Server</faultcode><faultstring>Server did not recognize the value of HTTP Header SOAPAction</faultstring>` +
	`<detail><ns1:fault xmlns:ns1="urn:x">motivo</ns1:fault></detail></soap:Fault></soap:Body></soap:Envelope>`

func TestCallActionHeaderYNamespace(t *testing.T) {
	var gotAction, gotBody string
	srv := server(t, 0, okBody, func(r *http.Request, body string) {
		gotAction, gotBody = r.Header.Get("SOAPAction"), body
	})
	var resp pong
	if err := CallAction(context.Background(), nil, srv.URL, "http://example.test/ns/Ping", &ping{Value: "x"}, &resp); err != nil {
		t.Fatal(err)
	}
	if gotAction != `"http://example.test/ns/Ping"` {
		t.Errorf("SOAPAction = %q", gotAction)
	}
	// El elemento raíz lleva el namespace por defecto y los hijos lo heredan sin prefijo.
	if !strings.Contains(gotBody, `<Ping xmlns="http://example.test/ns"><Value>x</Value></Ping>`) {
		t.Errorf("body:\n%s", gotBody)
	}
	if resp.Result != "pong" {
		t.Errorf("resp = %+v", resp)
	}
}

func TestCallMandaSOAPActionVacio(t *testing.T) {
	var gotAction string
	srv := server(t, 0, okBody, func(r *http.Request, _ string) { gotAction = r.Header.Get("SOAPAction") })
	var resp struct{}
	if err := Call(context.Background(), nil, srv.URL, &ping{}, &resp); err != nil {
		t.Fatal(err)
	}
	if gotAction != `""` {
		t.Errorf("SOAPAction = %q", gotAction)
	}
}

func TestFaultEsArcaFault(t *testing.T) {
	srv := server(t, 500, faultXMLBody, nil)
	var resp struct{}
	err := Call(context.Background(), nil, srv.URL, &ping{}, &resp)
	var f *arca.Fault
	if !errors.As(err, &f) {
		t.Fatalf("esperaba *arca.Fault, got %T %v", err, err)
	}
	if f.Code != "soap:Server" || !strings.Contains(f.Message, "SOAPAction") || !strings.Contains(f.Detail, "motivo") {
		t.Errorf("fault: %+v", f)
	}
	var te *arca.TransportError
	if errors.As(err, &te) {
		t.Errorf("un Fault no es TransportError: %v", err)
	}
}

func TestTransportError503HTML(t *testing.T) {
	srv := server(t, 503, "<html><body>Service Unavailable</body></html>", nil)
	var resp struct{}
	err := Call(context.Background(), nil, srv.URL, &ping{}, &resp)
	var te *arca.TransportError
	if !errors.As(err, &te) {
		t.Fatalf("esperaba *arca.TransportError, got %T %v", err, err)
	}
	if te.Status != 503 || !te.Temporary || !strings.Contains(te.Body, "<html>") || te.URL != srv.URL {
		t.Errorf("transport: %+v", te)
	}
	if !strings.Contains(err.Error(), "503") {
		t.Errorf("mensaje: %v", err)
	}
}

func TestTransportError404NoEsTemporario(t *testing.T) {
	srv := server(t, 404, "not found", nil)
	var resp struct{}
	err := Call(context.Background(), nil, srv.URL, &ping{}, &resp)
	var te *arca.TransportError
	if !errors.As(err, &te) || te.Status != 404 || te.Temporary {
		t.Fatalf("esperaba TransportError 404 no temporario, got %+v (%v)", te, err)
	}
}

func TestTransportErrorHTTP500SinFault(t *testing.T) {
	// SOAP válido, HTTP 500, sin Fault: pasa en caídas parciales de ARCA.
	srv := server(t, 500, okBody, nil)
	var resp pong
	err := Call(context.Background(), nil, srv.URL, &ping{}, &resp)
	var te *arca.TransportError
	if !errors.As(err, &te) || te.Status != 500 || !te.Temporary {
		t.Fatalf("esperaba TransportError 500 temporario, got %+v (%v)", te, err)
	}
}

func TestTransportErrorRed(t *testing.T) {
	srv := server(t, 0, okBody, nil)
	url := srv.URL
	srv.Close()
	var resp struct{}
	err := Call(context.Background(), nil, url, &ping{}, &resp)
	var te *arca.TransportError
	if !errors.As(err, &te) || te.Status != 0 || !te.Temporary || te.Unwrap() == nil {
		t.Fatalf("esperaba TransportError de red temporario, got %+v (%v)", te, err)
	}
}

func TestContextVencido(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body) // sin leer el body el server no detecta la desconexión
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	t.Cleanup(srv.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	var resp struct{}
	err := Call(ctx, nil, srv.URL, &ping{}, &resp)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("esperaba DeadlineExceeded a través del error, got %v", err)
	}
	var te *arca.TransportError
	if !errors.As(err, &te) || te.Temporary {
		t.Errorf("un contexto vencido no es temporario: %+v", te)
	}
}

// counting devuelve status[i] en la llamada i (la última se repite).
func counting(t *testing.T, statuses ...int) (*httptest.Server, *int32) {
	t.Helper()
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i := int(atomic.AddInt32(&n, 1)) - 1
		if i >= len(statuses) {
			i = len(statuses) - 1
		}
		if statuses[i] != 200 {
			w.WriteHeader(statuses[i])
			io.WriteString(w, "<html>caído</html>")
			return
		}
		io.WriteString(w, okBody)
	}))
	t.Cleanup(srv.Close)
	return srv, &n
}

func TestRetrySoloTemporarios(t *testing.T) {
	t.Run("503,503,200 con 2 reintentos → éxito en 3 llamadas", func(t *testing.T) {
		srv, n := counting(t, 503, 503, 200)
		var resp pong
		err := Do(context.Background(), nil, srv.URL, &ping{}, &resp, Options{Retries: 2, Backoff: time.Millisecond})
		if err != nil || resp.Result != "pong" || *n != 3 {
			t.Fatalf("err=%v resp=%+v llamadas=%d", err, resp, *n)
		}
	})
	t.Run("404 no se reintenta", func(t *testing.T) {
		srv, n := counting(t, 404)
		var resp pong
		err := Do(context.Background(), nil, srv.URL, &ping{}, &resp, Options{Retries: 2, Backoff: time.Millisecond})
		if err == nil || *n != 1 {
			t.Fatalf("err=%v llamadas=%d", err, *n)
		}
	})
	t.Run("sin Retries no se reintenta", func(t *testing.T) {
		srv, n := counting(t, 503, 200)
		var resp pong
		err := Do(context.Background(), nil, srv.URL, &ping{}, &resp, Options{})
		var te *arca.TransportError
		if !errors.As(err, &te) || *n != 1 {
			t.Fatalf("err=%v llamadas=%d", err, *n)
		}
	})
	t.Run("agotados los reintentos devuelve el último error", func(t *testing.T) {
		srv, n := counting(t, 503)
		var resp pong
		err := Do(context.Background(), nil, srv.URL, &ping{}, &resp, Options{Retries: 2, Backoff: time.Millisecond})
		var te *arca.TransportError
		if !errors.As(err, &te) || te.Status != 503 || *n != 3 {
			t.Fatalf("err=%v llamadas=%d", err, *n)
		}
	})
	t.Run("un Fault no se reintenta", func(t *testing.T) {
		var n int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&n, 1)
			w.WriteHeader(500)
			io.WriteString(w, faultXMLBody)
		}))
		t.Cleanup(srv.Close)
		var resp pong
		err := Do(context.Background(), nil, srv.URL, &ping{}, &resp, Options{Retries: 2, Backoff: time.Millisecond})
		var f *arca.Fault
		if !errors.As(err, &f) || n != 1 {
			t.Fatalf("err=%v llamadas=%d", err, n)
		}
	})
}

func TestRetryRespetaCtx(t *testing.T) {
	srv, n := counting(t, 503)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	var resp pong
	start := time.Now()
	err := Do(ctx, nil, srv.URL, &ping{}, &resp, Options{Retries: 5, Backoff: time.Hour})
	if !errors.Is(err, context.DeadlineExceeded) || *n != 1 || time.Since(start) > time.Second {
		t.Fatalf("err=%v llamadas=%d tardó %s", err, *n, time.Since(start))
	}
}

func TestCharsetLatin1(t *testing.T) {
	body := "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?>" +
		`<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body>` +
		"<PingResponse xmlns=\"http://example.test/ns\"><PingResult>a\xf1o</PingResult></PingResponse></soap:Body></soap:Envelope>"
	srv := server(t, 0, body, nil)
	var resp pong
	if err := Call(context.Background(), nil, srv.URL, &ping{}, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Result != "año" {
		t.Errorf("resp = %q", resp.Result)
	}
}

func TestLimiteDeCuerpo(t *testing.T) {
	old := maxBody
	maxBody = 64
	t.Cleanup(func() { maxBody = old })
	srv := server(t, 0, okBody, nil)
	var resp pong
	err := Call(context.Background(), nil, srv.URL, &ping{}, &resp)
	var te *arca.TransportError
	if !errors.As(err, &te) || !strings.Contains(err.Error(), "64") {
		t.Fatalf("esperaba TransportError por tamaño, got %v", err)
	}
}

func TestSinDefaultClientYUserAgent(t *testing.T) {
	var ua string
	srv := server(t, 0, okBody, func(r *http.Request, _ string) { ua = r.Header.Get("User-Agent") })
	var resp pong
	if err := Call(context.Background(), nil, srv.URL, &ping{}, &resp); err != nil {
		t.Fatal(err)
	}
	if ua != arca.UserAgent || !strings.HasPrefix(ua, "gen-arca/") {
		t.Errorf("User-Agent = %q", ua)
	}
	if defaultClient().Timeout == 0 || defaultClient() == http.DefaultClient {
		t.Error("sin cliente hay que usar uno con timeout, nunca http.DefaultClient")
	}
}

func TestCharsetWindows1252YLatin9(t *testing.T) {
	body := func(enc, text string) string {
		return "<?xml version=\"1.0\" encoding=\"" + enc + "\"?>" +
			`<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body>` +
			"<PingResponse xmlns=\"http://example.test/ns\"><PingResult>" + text + "</PingResult></PingResponse></soap:Body></soap:Envelope>"
	}
	for _, tc := range []struct{ enc, in, want string }{
		{"windows-1252", "\x80 \x93hola\x94 \x96", "€ “hola” –"},
		{"ISO-8859-15", "\xa4 \xbd", "€ œ"},
		{"ISO-8859-1", "\xa4 \xf1", "¤ ñ"},
	} {
		srv := server(t, 0, body(tc.enc, tc.in), nil)
		var resp pong
		if err := Call(context.Background(), nil, srv.URL, &ping{}, &resp); err != nil || resp.Result != tc.want {
			t.Errorf("%s: %q %v, quiero %q", tc.enc, resp.Result, err, tc.want)
		}
	}
}

func TestTemporary408y425(t *testing.T) {
	for _, st := range []int{408, 425} {
		srv := server(t, st, "<html>x</html>", nil)
		var resp pong
		err := Call(context.Background(), nil, srv.URL, &ping{}, &resp)
		var te *arca.TransportError
		if !errors.As(err, &te) || !te.Temporary {
			t.Errorf("HTTP %d debería ser temporario: %v", st, err)
		}
	}
}

// El cliente lo arma la librería: transporte propio (no http.DefaultTransport, que un
// programa puede reemplazar), TLS verificado, proxy del entorno y plazo por defecto.
func TestNewClient(t *testing.T) {
	c := NewClient(0, nil)
	if c.Timeout != DefaultTimeout || c.Transport != Transport() || c.Transport == http.DefaultTransport {
		t.Fatalf("cliente por defecto: timeout %v, transporte %T", c.Timeout, c.Transport)
	}
	tr := Transport().(*http.Transport)
	if tr.Proxy == nil {
		t.Error("el transporte tiene que respetar HTTPS_PROXY (http.ProxyFromEnvironment)")
	}
	if tr.TLSClientConfig == nil || tr.TLSClientConfig.InsecureSkipVerify || tr.TLSClientConfig.MinVersion < tls.VersionTLS12 {
		t.Errorf("TLS: %+v", tr.TLSClientConfig)
	}
	if NewClient(5*time.Second, nil).Timeout != 5*time.Second {
		t.Error("Timeout no se respeta")
	}
	var got http.RoundTripper
	w := NewClient(0, func(base http.RoundTripper) http.RoundTripper { got = base; return base })
	if got != Transport() || w.Transport != Transport() {
		t.Error("wrap tiene que recibir el transporte de la librería")
	}
	if c.CheckRedirect == nil || w.CheckRedirect == nil {
		t.Error("el cliente no puede seguir redirecciones (CheckRedirect)")
	}
}

// Un 307/308 no se sigue: el sobre nunca llega al host de la redirección, y el error
// dice a dónde quería mandarlo, sin reintento.
func TestNoSigueRedirecciones(t *testing.T) {
	var hits int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		io.WriteString(w, okBody)
	}))
	t.Cleanup(other.Close)
	for _, status := range []int{301, 302, 307, 308} {
		redir := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, other.URL+"/robado", status)
		}))
		for name, hc := range map[string]*http.Client{"por defecto": nil, "NewClient": NewClient(time.Second, nil)} {
			var resp pong
			err := Call(context.Background(), hc, redir.URL, &ping{Value: "x"}, &resp)
			var te *arca.TransportError
			if !errors.As(err, &te) || te.Status != status || te.Temporary || !strings.Contains(err.Error(), "/robado") {
				t.Errorf("%d (%s): %+v (%v)", status, name, te, err)
			}
		}
		redir.Close()
	}
	if n := atomic.LoadInt32(&hits); n != 0 {
		t.Errorf("el sobre llegó %d veces al host de la redirección", n)
	}
}
