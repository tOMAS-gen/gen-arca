// Package constancia implementa la Consulta a Padrón Constancia de Inscripción
// (ws_sr_constancia_inscripcion, ex ws_sr_padron_a5): datos generales,
// régimen general, monotributo, caracterizaciones y errores de la constancia.
package constancia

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
const Service = "ws_sr_constancia_inscripcion"

// URLs del servicio por ambiente.
const (
	URLTesting    = "https://awshomo.afip.gov.ar/sr-padron/webservices/personaServiceA5"
	URLProduction = "https://aws.afip.gov.ar/sr-padron/webservices/personaServiceA5"
)

// MaxPersonaList es el máximo de CUITs por llamada a GetPersonaList.
const MaxPersonaList = 250

const namespace = "http://a5.soap.ws.server.puc.sr/"

// Config configura el cliente.
type Config struct {
	Env              arca.Environment
	CUITRepresentada int64
	// Timeout es el plazo de cada llamada a ARCA; 0 = 30 s. La librería arma su propio
	// cliente HTTP (TLS verificado, proxy del entorno): no acepta uno de afuera.
	Timeout time.Duration
	// TestHook es de uso interno de la librería (sus tests): el tipo es de un paquete
	// interno, así que desde afuera del módulo solo puede quedar en nil. La dirección del
	// servicio es fija y sale de Env.
	TestHook *testhook.Hook
}

// Client consulta la constancia de inscripción.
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
	c := &Client{auth: auth, cuit: cfg.CUITRepresentada, url: testhook.Endpoint(cfg.TestHook, testhook.Constancia, official)}
	c.hc = soap.NewClient(cfg.Timeout, testhook.Wrapper(cfg.TestHook))
	return c
}

// IsNotFound reconoce el Fault con que constancia responde una clave o documento que no existe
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
		return fmt.Errorf("constancia: falta CUITRepresentada válida en Config (la CUIT del certificado o la representada), tiene %d", c.cuit)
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
		XMLName xml.Name `xml:"a5:dummy"`
		NS      string   `xml:"xmlns:a5,attr"`
	}{NS: namespace}
	var resp struct {
		Return DummyResult `xml:"return"`
	}
	if err := soap.Do(ctx, c.hc, c.url, &req, &resp, soap.Options{Retries: 2}); err != nil {
		return nil, fmt.Errorf("constancia: dummy: %w", err)
	}
	return &resp.Return, nil
}

// GetPersona (getPersona_v2) devuelve la constancia de una CUIT. Los errores de
// negocio (ej. no cumple condiciones de monotributo) vienen en ErrorConstancia,
// ErrorMonotributo y ErrorRegimenGeneral, junto con los datos que sí se pudieron obtener.
func (c *Client) GetPersona(ctx context.Context, idPersona int64) (*PersonaReturn, error) {
	if !arca.ValidCUIT(idPersona) {
		return nil, fmt.Errorf("constancia: CUIT inválida %d", idPersona)
	}
	if err := c.requireCUIT(); err != nil {
		return nil, err
	}
	t, err := c.auth.Ticket(ctx, Service)
	if err != nil {
		return nil, err
	}
	req := getPersonaV2{NS: namespace, Token: t.Token, Sign: t.Sign, CUITRepresentada: c.cuit, IDPersona: idPersona}
	var resp struct {
		Return PersonaReturn `xml:"personaReturn"`
	}
	if err := soap.Do(ctx, c.hc, c.url, &req, &resp, soap.Options{Retries: 2}); err != nil {
		return nil, fmt.Errorf("constancia: getPersona_v2 %d: %w", idPersona, err)
	}
	return &resp.Return, nil
}

// GetPersonaList (getPersonaList_v2) devuelve las constancias de hasta 250 CUITs.
func (c *Client) GetPersonaList(ctx context.Context, ids []int64) (*PersonaListReturn, error) {
	if len(ids) == 0 || len(ids) > MaxPersonaList {
		return nil, fmt.Errorf("constancia: se esperan entre 1 y %d CUITs, hay %d", MaxPersonaList, len(ids))
	}
	for _, id := range ids {
		if !arca.ValidCUIT(id) {
			return nil, fmt.Errorf("constancia: CUIT inválida %d", id)
		}
	}
	if err := c.requireCUIT(); err != nil {
		return nil, err
	}
	t, err := c.auth.Ticket(ctx, Service)
	if err != nil {
		return nil, err
	}
	req := getPersonaListV2{NS: namespace, Token: t.Token, Sign: t.Sign, CUITRepresentada: c.cuit, IDPersona: ids}
	var resp struct {
		Return PersonaListReturn `xml:"personaListReturn"`
	}
	if err := soap.Do(ctx, c.hc, c.url, &req, &resp, soap.Options{Retries: 2}); err != nil {
		return nil, fmt.Errorf("constancia: getPersonaList_v2: %w", err)
	}
	return &resp.Return, nil
}

type getPersonaV2 struct {
	XMLName          xml.Name `xml:"a5:getPersona_v2"`
	NS               string   `xml:"xmlns:a5,attr"`
	Token            string   `xml:"token"`
	Sign             string   `xml:"sign"`
	CUITRepresentada int64    `xml:"cuitRepresentada"`
	IDPersona        int64    `xml:"idPersona"`
}

type getPersonaListV2 struct {
	XMLName          xml.Name `xml:"a5:getPersonaList_v2"`
	NS               string   `xml:"xmlns:a5,attr"`
	Token            string   `xml:"token"`
	Sign             string   `xml:"sign"`
	CUITRepresentada int64    `xml:"cuitRepresentada"`
	IDPersona        []int64  `xml:"idPersona"`
}
