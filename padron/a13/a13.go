// Package a13 implementa la Consulta a Padrón Alcance 13 (ws_sr_padron_a13):
// datos personales y domicilios de un contribuyente, y búsqueda de CUIT/CUIL a
// partir de un número de documento. No trae información impositiva.
package a13

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/internal/soap"
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
)

// Service es el ID del servicio a pedir en WSAA.
const Service = "ws_sr_padron_a13"

// URLs del servicio por ambiente.
const (
	URLTesting    = "https://awshomo.afip.gov.ar/sr-padron/webservices/personaServiceA13"
	URLProduction = "https://aws.afip.gov.ar/sr-padron/webservices/personaServiceA13"
)

const namespace = "http://a13.soap.ws.server.puc.sr/"

// Config configura el cliente.
type Config struct {
	Env arca.Environment
	// CUITRepresentada es la CUIT del certificado (o la representada) que hace la consulta.
	CUITRepresentada int64
	// Timeout es el plazo de cada llamada a ARCA; 0 = 30 s. La librería arma su propio
	// cliente HTTP (TLS verificado, proxy del entorno): no acepta uno de afuera.
	Timeout time.Duration
	// TestHook es de uso interno de la librería (sus tests): el tipo es de un paquete
	// interno, así que desde afuera del módulo solo puede quedar en nil. La dirección del
	// servicio es fija y sale de Env.
	TestHook *testhook.Hook
}

// Client consulta el padrón A13.
type Client struct {
	auth arca.TicketProvider
	cuit int64
	url  string
	hc   *http.Client
}

// New crea un cliente; auth suele ser un *wsaa.Client.
func New(auth arca.TicketProvider, cfg Config) *Client {
	official := URLTesting
	if cfg.Env == arca.Production {
		official = URLProduction
	}
	c := &Client{auth: auth, cuit: cfg.CUITRepresentada, url: testhook.Endpoint(cfg.TestHook, testhook.A13, official)}
	c.hc = soap.NewClient(cfg.Timeout, testhook.Wrapper(cfg.TestHook))
	return c
}

// IsNotFound reconoce el Fault con que a13 responde una clave o documento que no existe
// en el padrón («No existe persona con ese Id», «… es inexistente»).
func IsNotFound(err error) bool {
	var f *arca.Fault
	if !errors.As(err, &f) {
		return false
	}
	m := strings.ToLower(f.Message)
	return strings.Contains(m, "no existe persona") || strings.Contains(m, "inexistente")
}

// requireCUIT rechaza consultar sin CUITRepresentada: ARCA respondería con un error
// menos claro, y 0 nunca es una consulta válida.
func (c *Client) requireCUIT() error {
	if !arca.ValidCUIT(c.cuit) {
		return fmt.Errorf("a13: falta CUITRepresentada válida en Config (la CUIT del certificado o la representada), tiene %d", c.cuit)
	}
	return nil
}

// DummyResult es el estado de los servidores del servicio ("OK" si funcionan).
type DummyResult struct {
	AppServer  string `xml:"appserver" json:"appServer"`
	AuthServer string `xml:"authserver" json:"authServer"`
	DBServer   string `xml:"dbserver" json:"dbServer"`
}

// Dummy verifica el estado del servicio. No requiere autenticación.
func (c *Client) Dummy(ctx context.Context) (*DummyResult, error) {
	req := struct {
		XMLName xml.Name `xml:"a13:dummy"`
		NS      string   `xml:"xmlns:a13,attr"`
	}{NS: namespace}
	var resp struct {
		Return DummyResult `xml:"return"`
	}
	if err := soap.Do(ctx, c.hc, c.url, &req, &resp, soap.Options{Retries: 2}); err != nil {
		return nil, fmt.Errorf("a13: dummy: %w", err)
	}
	return &resp.Return, nil
}

// GetPersona devuelve los datos de la persona con CUIT/CUIL idPersona.
// Si la clave está inactiva ARCA responde con error; usar GetPersonaV2 para obtenerla igual.
func (c *Client) GetPersona(ctx context.Context, idPersona int64) (*PersonaReturn, error) {
	return c.getPersona(ctx, "a13:getPersona", idPersona)
}

// GetPersonaV2 es como GetPersona pero también devuelve personas con clave inactiva.
func (c *Client) GetPersonaV2(ctx context.Context, idPersona int64) (*PersonaReturn, error) {
	return c.getPersona(ctx, "a13:getPersonaV2", idPersona)
}

func (c *Client) getPersona(ctx context.Context, method string, idPersona int64) (*PersonaReturn, error) {
	if !arca.ValidCUIT(idPersona) {
		return nil, fmt.Errorf("a13: CUIT inválida %d", idPersona)
	}
	if err := c.requireCUIT(); err != nil {
		return nil, err
	}
	t, err := c.auth.Ticket(ctx, Service)
	if err != nil {
		return nil, err
	}
	req := getPersona{
		XMLName: xml.Name{Local: method}, NS: namespace,
		Token: t.Token, Sign: t.Sign, CUITRepresentada: c.cuit, IDPersona: idPersona,
	}
	var resp struct {
		Return PersonaReturn `xml:"personaReturn"`
	}
	if err := soap.Do(ctx, c.hc, c.url, &req, &resp, soap.Options{Retries: 2}); err != nil {
		return nil, fmt.Errorf("a13: %s %d: %w", method[len("a13:"):], idPersona, err)
	}
	return &resp.Return, nil
}

// GetIDsByDocument devuelve las CUIT/CUIL asociadas a un número de documento
// (getIdPersonaListByDocumento). Un mismo documento puede tener más de una clave.
func (c *Client) GetIDsByDocument(ctx context.Context, documento int64) (*IDListReturn, error) {
	if documento <= 0 {
		return nil, fmt.Errorf("a13: documento inválido %d", documento)
	}
	if err := c.requireCUIT(); err != nil {
		return nil, err
	}
	t, err := c.auth.Ticket(ctx, Service)
	if err != nil {
		return nil, err
	}
	req := getIDList{NS: namespace, Token: t.Token, Sign: t.Sign, CUITRepresentada: c.cuit, Documento: documento}
	var resp struct {
		Return IDListReturn `xml:"idPersonaListReturn"`
	}
	if err := soap.Do(ctx, c.hc, c.url, &req, &resp, soap.Options{Retries: 2}); err != nil {
		return nil, fmt.Errorf("a13: getIdPersonaListByDocumento %d: %w", documento, err)
	}
	return &resp.Return, nil
}

type getPersona struct {
	XMLName          xml.Name
	NS               string `xml:"xmlns:a13,attr"`
	Token            string `xml:"token"`
	Sign             string `xml:"sign"`
	CUITRepresentada int64  `xml:"cuitRepresentada"`
	IDPersona        int64  `xml:"idPersona"`
}

type getIDList struct {
	XMLName          xml.Name `xml:"a13:getIdPersonaListByDocumento"`
	NS               string   `xml:"xmlns:a13,attr"`
	Token            string   `xml:"token"`
	Sign             string   `xml:"sign"`
	CUITRepresentada int64    `xml:"cuitRepresentada"`
	Documento        int64    `xml:"documento"`
}
