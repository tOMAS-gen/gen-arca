// Package soap implementa el mínimo de SOAP 1.1 que usan los servicios de ARCA:
// envío del sobre, decodificación del Body, Fault y errores de transporte tipados
// (arca.Fault, arca.TransportError), con reintentos opcionales para operaciones de
// consulta.
package soap

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
)

const envNS = "http://schemas.xmlsoap.org/soap/envelope/"

// maxBody es el tamaño máximo de una respuesta; las de ARCA no llegan a 1 MiB.
var maxBody int64 = 8 << 20

// Options configura una llamada.
type Options struct {
	// Action es el header SOAPAction. Los servicios ASMX (wsfe) exigen la URI de la
	// operación; los JAX-WS del padrón aceptan vacío.
	Action string
	// Retries es cuántas veces se vuelve a intentar ante un arca.TransportError
	// temporario (red, timeout, 5xx). Solo para operaciones idempotentes: nunca en
	// FECAESolicitar ni LoginCms. 0 no reintenta.
	Retries int
	// Backoff es la espera antes del primer reintento; se duplica en cada uno. Default 500 ms.
	Backoff time.Duration
}

// Call envía req (un struct con XMLName en el namespace del servicio) y decodifica el
// contenido del Body en resp, con SOAPAction vacío y sin reintentos.
func Call(ctx context.Context, hc *http.Client, url string, req, resp any) error {
	return Do(ctx, hc, url, req, resp, Options{})
}

// CallAction es Call con el header SOAPAction indicado.
func CallAction(ctx context.Context, hc *http.Client, url, action string, req, resp any) error {
	return Do(ctx, hc, url, req, resp, Options{Action: action})
}

// Do envía req y decodifica la respuesta en resp. Devuelve *arca.Fault si el servicio
// responde con un Fault, *arca.TransportError si no hubo respuesta SOAP (red, timeout,
// HTTP de error) y otro error si la respuesta SOAP no se pudo decodificar.
func Do(ctx context.Context, hc *http.Client, url string, req, resp any, o Options) error {
	if hc == nil {
		hc = defaultClient()
	}
	if o.Backoff <= 0 {
		o.Backoff = 500 * time.Millisecond
	}
	env := requestEnvelope{SoapNS: envNS}
	env.Body.Content = req
	var buf bytes.Buffer
	buf.WriteString(xml.Header)
	if err := xml.NewEncoder(&buf).Encode(env); err != nil {
		return fmt.Errorf("soap: codificando request: %w", err)
	}
	body := buf.Bytes()
	wait := o.Backoff
	for attempt := 0; ; attempt++ {
		err := once(ctx, hc, url, o.Action, body, resp)
		var te *arca.TransportError
		if err == nil || attempt >= o.Retries || !errors.As(err, &te) || !te.Temporary {
			return err
		}
		select {
		case <-ctx.Done():
			return &arca.TransportError{URL: url, Status: te.Status, Body: te.Body, Err: ctx.Err()}
		case <-time.After(wait):
		}
		wait *= 2
	}
}

// DefaultTimeout es el plazo de cada llamada cuando la Config no fija uno.
const DefaultTimeout = 30 * time.Second

// transport es el único transporte HTTP de la librería, compartido para reusar
// conexiones. Se arma acá y no se toma http.DefaultTransport: esa es una variable que
// cualquier programa puede reemplazar. TLS siempre verificado (sin InsecureSkipVerify,
// con las raíces del sistema). Respeta el proxy del entorno (HTTPS_PROXY, NO_PROXY):
// con TLS verificado, el proxy solo ve un túnel cifrado.
var transport = &http.Transport{
	Proxy: http.ProxyFromEnvironment,
	DialContext: (&net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext,
	ForceAttemptHTTP2:     true,
	MaxIdleConns:          100,
	IdleConnTimeout:       90 * time.Second,
	TLSHandshakeTimeout:   10 * time.Second,
	ExpectContinueTimeout: 1 * time.Second,
	TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
}

// Transport devuelve el transporte de la librería, para quien lo envuelve (el banco de
// homologación graba el tráfico por encima de él).
func Transport() http.RoundTripper { return transport }

// NewClient arma el cliente HTTP de un servicio: el transporte de la librería con el
// plazo pedido (0 = DefaultTimeout). wrap, si no es nil, envuelve el transporte; solo
// lo usan los tests de la librería (internal/testhook).
//
// El cliente no sigue redirecciones: los servicios SOAP de ARCA no redirigen, y seguir
// un 307/308 reenviaría el sobre (con el login firmado) a otro host. La respuesta 3xx
// vuelve tal cual y Call la informa como error de transporte.
func NewClient(timeout time.Duration, wrap func(http.RoundTripper) http.RoundTripper) *http.Client {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	var rt http.RoundTripper = transport
	if wrap != nil {
		rt = wrap(rt)
	}
	return &http.Client{Timeout: timeout, Transport: rt, CheckRedirect: noRedirect}
}

func noRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

var std = NewClient(0, nil)

// defaultClient es el cliente cuando no se pasa uno: el de la librería, nunca
// http.DefaultClient.
func defaultClient() *http.Client { return std }

func once(ctx context.Context, hc *http.Client, url, action string, body []byte, resp any) error {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "text/xml; charset=utf-8")
	httpReq.Header.Set("SOAPAction", `"`+action+`"`)
	httpReq.Header.Set("User-Agent", arca.UserAgent)

	httpResp, err := hc.Do(httpReq)
	if err != nil {
		// Un contexto cancelado o vencido no es temporario: quien llama decidió el plazo.
		return &arca.TransportError{URL: url, Temporary: ctx.Err() == nil, Err: err}
	}
	defer httpResp.Body.Close()
	if httpResp.StatusCode >= 300 && httpResp.StatusCode < 400 {
		return &arca.TransportError{URL: url, Status: httpResp.StatusCode,
			Err: fmt.Errorf("el servidor redirigió a %q y la librería no sigue redirecciones", httpResp.Header.Get("Location"))}
	}
	raw, err := io.ReadAll(io.LimitReader(httpResp.Body, maxBody+1))
	if err != nil {
		return &arca.TransportError{URL: url, Status: httpResp.StatusCode, Temporary: ctx.Err() == nil, Err: err}
	}
	if int64(len(raw)) > maxBody {
		return &arca.TransportError{URL: url, Status: httpResp.StatusCode, Err: fmt.Errorf("respuesta de más de %d bytes", maxBody)}
	}

	var out responseEnvelope
	if err := decode(raw, &out); err != nil || out.XMLName.Local != "Envelope" {
		if err == nil {
			err = errors.New("la respuesta no es un sobre SOAP")
		}
		return &arca.TransportError{URL: url, Status: httpResp.StatusCode, Body: snippet(raw), Temporary: temporaryStatus(httpResp.StatusCode), Err: err}
	}
	var fb faultEnvelope
	if err := decode(wrap(out.Body.Inner), &fb); err == nil && fb.Fault != nil {
		return &arca.Fault{Code: fb.Fault.Code, Message: fb.Fault.String, Detail: strings.TrimSpace(fb.Fault.Detail.Inner)}
	}
	if httpResp.StatusCode != http.StatusOK {
		return &arca.TransportError{URL: url, Status: httpResp.StatusCode, Temporary: temporaryStatus(httpResp.StatusCode), Err: errors.New("respuesta SOAP sin Fault")}
	}
	if err := decode(out.Body.Inner, resp); err != nil {
		return fmt.Errorf("soap: decodificando respuesta: %w", err)
	}
	return nil
}

// temporaryStatus: 5xx, 408 (timeout del servidor), 425 y 429 valen un reintento; los
// demás 4xx y los 2xx sin SOAP, no.
func temporaryStatus(status int) bool {
	switch status {
	case http.StatusRequestTimeout, http.StatusTooEarly, http.StatusTooManyRequests:
		return true
	}
	return status >= 500
}

func decode(b []byte, v any) error {
	d := xml.NewDecoder(bytes.NewReader(b))
	d.CharsetReader = charsetReader
	return d.Decode(v)
}

type requestEnvelope struct {
	XMLName xml.Name `xml:"soapenv:Envelope"`
	SoapNS  string   `xml:"xmlns:soapenv,attr"`
	Header  struct{} `xml:"soapenv:Header"`
	Body    struct {
		Content any
	} `xml:"soapenv:Body"`
}

type responseEnvelope struct {
	XMLName xml.Name
	Body    struct {
		Inner []byte `xml:",innerxml"`
	} `xml:"Body"`
}

type faultEnvelope struct {
	Fault *struct {
		Code   string `xml:"faultcode"`
		String string `xml:"faultstring"`
		Detail struct {
			Inner string `xml:",innerxml"`
		} `xml:"detail"`
	} `xml:"Fault"`
}

// wrap envuelve el contenido del Body para poder buscar el Fault como hijo.
func wrap(inner []byte) []byte {
	return append(append([]byte("<b>"), inner...), "</b>"...)
}

func snippet(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 300 {
		s = s[:300] + "…"
	}
	return s
}
