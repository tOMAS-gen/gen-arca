package soap

import (
	"context"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type ping struct {
	XMLName xml.Name `xml:"http://example.test/ns Ping"`
	Value   string   `xml:"Value"`
}

func server(t *testing.T, status, body string, check func(r *http.Request, body string)) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if check != nil {
			check(r, string(b))
		}
		if status != "" {
			w.WriteHeader(http.StatusInternalServerError)
		}
		io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

const okBody = `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body>` +
	`<PingResponse xmlns="http://example.test/ns"><PingResult>pong</PingResult></PingResponse></soap:Body></soap:Envelope>`

func TestCallActionHeaderYNamespace(t *testing.T) {
	var gotAction, gotBody string
	srv := server(t, "", okBody, func(r *http.Request, body string) {
		gotAction, gotBody = r.Header.Get("SOAPAction"), body
	})
	var resp struct {
		Result string `xml:"PingResult"`
	}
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
	srv := server(t, "", okBody, func(r *http.Request, _ string) { gotAction = r.Header.Get("SOAPAction") })
	var resp struct{}
	if err := Call(context.Background(), nil, srv.URL, &ping{}, &resp); err != nil {
		t.Fatal(err)
	}
	if gotAction != `""` {
		t.Errorf("SOAPAction = %q", gotAction)
	}
}

func TestCallFault(t *testing.T) {
	srv := server(t, "500", `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><soap:Fault>`+
		`<faultcode>soap:Server</faultcode><faultstring>Server did not recognize the value of HTTP Header SOAPAction</faultstring></soap:Fault></soap:Body></soap:Envelope>`, nil)
	var resp struct{}
	err := Call(context.Background(), nil, srv.URL, &ping{}, &resp)
	var f *Fault
	if !errors.As(err, &f) || !strings.Contains(f.String, "SOAPAction") {
		t.Fatalf("esperaba *Fault, got %v", err)
	}
}
