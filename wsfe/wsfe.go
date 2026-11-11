// Package wsfe implementa el Web Service de Factura Electrónica (wsfev1): autorización
// de comprobantes por CAE (facturas, notas de crédito y débito A, B y C), consulta de
// comprobantes emitidos, último número autorizado y tablas de códigos.
//
// Habla en los términos de ARCA (FECAESolicitar, CbteTipo, ImpNeto…); el adaptador de
// negocio es el paquete invoices. Manual: docs-afip-original/pdf-md/fe__ayuda__documentos__wsfev1-RG-4291/.
// Uso detallado en docs/wsfe.md.
package wsfe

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
const Service = "wsfe"

// URLs del servicio por ambiente.
const (
	URLTesting    = "https://wswhomo.afip.gov.ar/wsfev1/service.asmx"
	URLProduction = "https://servicios1.afip.gov.ar/wsfev1/service.asmx"
)

// Namespace del servicio. También es el prefijo del header SOAPAction de cada operación.
const Namespace = "http://ar.gov.afip.dif.FEV1/"

// Config configura el cliente.
type Config struct {
	Env arca.Environment
	// CUIT emisora: la del certificado (o la representada).
	CUIT int64
	// Timeout es el plazo de cada llamada a ARCA; 0 = 30 s. La librería arma su propio
	// cliente HTTP (TLS verificado, proxy del entorno): no acepta uno de afuera.
	Timeout time.Duration
	// TestHook es de uso interno de la librería (sus tests): el tipo es de un paquete
	// interno, así que desde afuera del módulo solo puede quedar en nil. La dirección del
	// servicio es fija y sale de Env.
	TestHook *testhook.Hook
	// OnEvents recibe los Events que ARCA agrega a una respuesta correcta (avisos de
	// mantenimiento, cambios normativos); si no se configura, se descartan. Con una
	// respuesta de error los Events van en *Error.
	OnEvents func(op string, events []Message)
}

// Client consume wsfev1.
type Client struct {
	auth     arca.TicketProvider
	cuit     int64
	url      string
	hc       *http.Client
	onEvents func(op string, events []Message)
}

// retriable son las operaciones de consulta, que se pueden repetir sin efecto ante un
// error de transporte temporario. FECAESolicitar nunca: podría emitir dos veces.
var retriable = map[string]bool{
	"FEDummy": true, "FECompConsultar": true, "FECompUltimoAutorizado": true, "FECompTotXRequest": true,
	"FEParamGetPtosVenta": true, "FEParamGetTiposCbte": true, "FEParamGetTiposConcepto": true, "FEParamGetTiposDoc": true,
	"FEParamGetTiposIva": true, "FEParamGetTiposMonedas": true, "FEParamGetTiposTributos": true, "FEParamGetTiposOpcional": true,
	"FEParamGetTiposPaises": true, "FEParamGetActividades": true, "FEParamGetCondicionIvaReceptor": true, "FEParamGetCotizacion": true,
}

// New crea un cliente; auth suele ser un *wsaa.Client.
func New(auth arca.TicketProvider, cfg Config) *Client {
	official := URLTesting
	if cfg.Env == arca.Production {
		official = URLProduction
	}
	c := &Client{auth: auth, cuit: cfg.CUIT, url: testhook.Endpoint(cfg.TestHook, testhook.WSFE, official), onEvents: cfg.OnEvents}
	c.hc = soap.NewClient(cfg.Timeout, testhook.Wrapper(cfg.TestHook))
	return c
}

// Error es la respuesta de ARCA con el array Errors: el pedido fue rechazado sin
// procesar los comprobantes (credenciales, punto de venta, cantidad de registros…) o la
// consulta no tiene datos (código 602). Un rechazo de un comprobante en particular no
// es Error: viene en CAEResponse como Resultado "R" con observaciones.
type Error struct {
	Op     string // operación (FECAESolicitar, FECompConsultar…)
	Errors []Message
	Events []Message
}

func (e *Error) Error() string {
	msgs := make([]string, len(e.Errors))
	for i, m := range e.Errors {
		msgs[i] = fmt.Sprintf("%d: %s", m.Code, m.Msg)
	}
	return "wsfe: " + e.Op + ": " + strings.Join(msgs, "; ")
}

// Has indica si la respuesta trae el código de error dado.
func (e *Error) Has(code int) bool {
	for _, m := range e.Errors {
		if m.Code == code {
			return true
		}
	}
	return false
}

// ErrAuth envuelve el error de la autenticación (WSAA) al armar un pedido: no se envió
// nada a wsfe. errors.Is(err, wsfe.ErrAuth).
var ErrAuth = errors.New("wsfe: sin credenciales de WSAA")

// ErrNoData: la respuesta no trae errores pero tampoco datos.
var ErrNoData = errors.New("wsfe: la respuesta no trae datos")

func name(op string) xml.Name { return xml.Name{Space: Namespace, Local: op} }

func (c *Client) credentials(ctx context.Context) (Auth, error) {
	if c.auth == nil {
		return Auth{}, errors.New("wsfe: falta la autenticación (TicketProvider)")
	}
	t, err := c.auth.Ticket(ctx, Service)
	if err != nil {
		return Auth{}, fmt.Errorf("%w: %w", ErrAuth, err)
	}
	return Auth{Token: t.Token, Sign: t.Sign, Cuit: c.cuit}, nil
}

// call hace la operación op con el header SOAPAction que exige ASMX. Las consultas
// (retriable) reintentan hasta dos veces ante un arca.TransportError temporario.
func (c *Client) call(ctx context.Context, op string, req, resp any) error {
	o := soap.Options{Action: Namespace + op}
	if retriable[op] {
		o.Retries = 2
	}
	if err := soap.Do(ctx, c.hc, c.url, req, resp, o); err != nil {
		return fmt.Errorf("wsfe: %s: %w", op, err)
	}
	return nil
}

// checkErrors convierte el array Errors en *Error; sin errores, entrega los Events a OnEvents.
func (c *Client) checkErrors(op string, errs, events []Message) error {
	if len(errs) > 0 {
		return &Error{Op: op, Errors: errs, Events: events}
	}
	if len(events) > 0 && c.onEvents != nil {
		c.onEvents(op, events)
	}
	return nil
}

// FEDummy verifica el estado del servicio. No requiere autenticación.
func (c *Client) FEDummy(ctx context.Context) (*DummyResult, error) {
	req := struct{ XMLName xml.Name }{name("FEDummy")}
	var resp struct {
		Result DummyResult `xml:"FEDummyResult"`
	}
	if err := c.call(ctx, "FEDummy", &req, &resp); err != nil {
		return nil, err
	}
	return &resp.Result, nil
}

// FECAESolicitar pide la autorización (CAE) de uno o más comprobantes. Completa
// CantReg si viene en 0. Devuelve *Error si ARCA rechaza el pedido entero; si rechaza un
// comprobante, la respuesta trae Resultado "R" y las observaciones en el detalle.
func (c *Client) FECAESolicitar(ctx context.Context, r CAERequest) (*CAEResponse, error) {
	if len(r.FeDetReq) == 0 {
		return nil, errors.New("wsfe: FECAESolicitar: sin comprobantes")
	}
	if r.FeCabReq.CantReg == 0 {
		r.FeCabReq.CantReg = len(r.FeDetReq)
	} else if r.FeCabReq.CantReg != len(r.FeDetReq) {
		return nil, fmt.Errorf("wsfe: FECAESolicitar: CantReg %d no coincide con los %d comprobantes", r.FeCabReq.CantReg, len(r.FeDetReq))
	}
	a, err := c.credentials(ctx)
	if err != nil {
		return nil, err
	}
	req := struct {
		XMLName  xml.Name
		Auth     Auth       `xml:"Auth"`
		FeCAEReq CAERequest `xml:"FeCAEReq"`
	}{name("FECAESolicitar"), a, r}
	var resp struct {
		Result struct {
			CAEResponse
			Errors []Message `xml:"Errors>Err"`
		} `xml:"FECAESolicitarResult"`
	}
	if err := c.call(ctx, "FECAESolicitar", &req, &resp); err != nil {
		return nil, err
	}
	if err := c.checkErrors("FECAESolicitar", resp.Result.Errors, resp.Result.Events); err != nil {
		return nil, err
	}
	return &resp.Result.CAEResponse, nil
}

// FECompUltimoAutorizado devuelve el último comprobante autorizado para el punto de
// venta y tipo de comprobante. El próximo a emitir es CbteNro + 1.
func (c *Client) FECompUltimoAutorizado(ctx context.Context, ptoVta, cbteTipo int) (*UltimoAutorizado, error) {
	a, err := c.credentials(ctx)
	if err != nil {
		return nil, err
	}
	req := struct {
		XMLName  xml.Name
		Auth     Auth `xml:"Auth"`
		PtoVta   int  `xml:"PtoVta"`
		CbteTipo int  `xml:"CbteTipo"`
	}{name("FECompUltimoAutorizado"), a, ptoVta, cbteTipo}
	var resp struct {
		Result struct {
			UltimoAutorizado
			Errors []Message `xml:"Errors>Err"`
			Events []Message `xml:"Events>Evt"`
		} `xml:"FECompUltimoAutorizadoResult"`
	}
	if err := c.call(ctx, "FECompUltimoAutorizado", &req, &resp); err != nil {
		return nil, err
	}
	if err := c.checkErrors("FECompUltimoAutorizado", resp.Result.Errors, resp.Result.Events); err != nil {
		return nil, err
	}
	return &resp.Result.UltimoAutorizado, nil
}

// FECompConsultar devuelve un comprobante ya emitido, por tipo, punto de venta y número.
// Si no existe, ARCA responde con *Error (código 602 «No existen datos en nuestros registros»).
func (c *Client) FECompConsultar(ctx context.Context, cbteTipo, ptoVta int, cbteNro int64) (*Comprobante, error) {
	a, err := c.credentials(ctx)
	if err != nil {
		return nil, err
	}
	type consReq struct {
		CbteTipo int   `xml:"CbteTipo"`
		CbteNro  int64 `xml:"CbteNro"`
		PtoVta   int   `xml:"PtoVta"`
	}
	req := struct {
		XMLName       xml.Name
		Auth          Auth    `xml:"Auth"`
		FeCompConsReq consReq `xml:"FeCompConsReq"`
	}{name("FECompConsultar"), a, consReq{cbteTipo, cbteNro, ptoVta}}
	var resp struct {
		Result struct {
			ResultGet *Comprobante `xml:"ResultGet"`
			Errors    []Message    `xml:"Errors>Err"`
			Events    []Message    `xml:"Events>Evt"`
		} `xml:"FECompConsultarResult"`
	}
	if err := c.call(ctx, "FECompConsultar", &req, &resp); err != nil {
		return nil, err
	}
	if err := c.checkErrors("FECompConsultar", resp.Result.Errors, resp.Result.Events); err != nil {
		return nil, err
	}
	if resp.Result.ResultGet == nil {
		return nil, ErrNoData
	}
	return resp.Result.ResultGet, nil
}
