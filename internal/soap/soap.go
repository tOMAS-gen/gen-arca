// Package soap implementa el mínimo de SOAP 1.1 que usan los servicios de ARCA.
package soap

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const envNS = "http://schemas.xmlsoap.org/soap/envelope/"

// Fault es un SOAP Fault devuelto por el servicio.
type Fault struct {
	Code   string `xml:"faultcode"`
	String string `xml:"faultstring"`
	Detail string `xml:",innerxml"`
}

func (f *Fault) Error() string {
	return fmt.Sprintf("soap fault %s: %s", f.Code, f.String)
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
	Body struct {
		Inner []byte `xml:",innerxml"`
	} `xml:"Body"`
}

type faultBody struct {
	Fault *Fault `xml:"Fault"`
}

// Call envía req (un struct con XMLName en el namespace del servicio) y decodifica
// el contenido del Body en resp. Devuelve *Fault si el servicio responde con un Fault.
// Manda SOAPAction vacío, que es lo que aceptan los servicios JAX-WS del padrón.
func Call(ctx context.Context, hc *http.Client, url string, req, resp any) error {
	return CallAction(ctx, hc, url, "", req, resp)
}

// CallAction es Call con el header SOAPAction indicado. Los servicios ASMX (wsfe)
// exigen la URI de la operación, ej. "http://ar.gov.afip.dif.FEV1/FEDummy".
func CallAction(ctx context.Context, hc *http.Client, url, action string, req, resp any) error {
	if hc == nil {
		hc = http.DefaultClient
	}
	env := requestEnvelope{SoapNS: envNS}
	env.Body.Content = req
	var buf bytes.Buffer
	buf.WriteString(xml.Header)
	if err := xml.NewEncoder(&buf).Encode(env); err != nil {
		return fmt.Errorf("soap: codificando request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, &buf)
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "text/xml; charset=utf-8")
	httpReq.Header.Set("SOAPAction", `"`+action+`"`)

	httpResp, err := hc.Do(httpReq)
	if err != nil {
		return fmt.Errorf("soap: %w", err)
	}
	defer httpResp.Body.Close()
	raw, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return fmt.Errorf("soap: leyendo respuesta: %w", err)
	}

	var out responseEnvelope
	if err := xml.Unmarshal(raw, &out); err != nil {
		return fmt.Errorf("soap: respuesta no es SOAP (HTTP %d): %s", httpResp.StatusCode, snippet(raw))
	}
	var fb faultBody
	if err := xml.Unmarshal(wrap(out.Body.Inner), &fb); err == nil && fb.Fault != nil {
		return fb.Fault
	}
	if httpResp.StatusCode != http.StatusOK {
		return fmt.Errorf("soap: HTTP %d: %s", httpResp.StatusCode, snippet(raw))
	}
	if err := xml.Unmarshal(out.Body.Inner, resp); err != nil {
		return fmt.Errorf("soap: decodificando respuesta: %w", err)
	}
	return nil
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
