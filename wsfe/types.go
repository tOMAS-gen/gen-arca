package wsfe

import (
	"encoding/xml"
	"strconv"
	"strings"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
)

// Amount es un importe en pesos. Se envía siempre con 2 decimales: encoding/xml
// escribe los float64 grandes en notación científica (1e+06) y ARCA los rechaza.
type Amount float64

// MarshalXML escribe el importe con 2 decimales.
func (a Amount) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	return e.EncodeElement(strconv.FormatFloat(float64(a), 'f', 2, 64), start)
}

// Rate es una alícuota, porcentaje o cotización. Se envía con hasta 6 decimales,
// sin ceros de más (1, 5.2, 10.5, 1234.5678).
type Rate float64

// MarshalXML escribe la tasa sin ceros sobrantes.
func (r Rate) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	s := strconv.FormatFloat(float64(r), 'f', 6, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "" || s == "-" {
		s = "0"
	}
	return e.EncodeElement(s, start)
}

const dateLayout = "20060102"

// Date formatea una fecha como la pide ARCA (yyyymmdd). Usa el día calendario de t tal
// como viene, sin cambiar de zona. Una fecha cero da "".
func Date(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(dateLayout)
}

// ParseDate lee una fecha yyyymmdd de ARCA, en hora argentina. "" da una fecha cero.
func ParseDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, nil
	}
	return time.ParseInLocation(dateLayout, s, arca.ART)
}

// Auth son las credenciales que lleva cada pedido: el ticket de WSAA y la CUIT emisora.
type Auth struct {
	Token string `xml:"Token"`
	Sign  string `xml:"Sign"`
	Cuit  int64  `xml:"Cuit"`
}

// Message es un error, una observación o un evento de ARCA: código y texto.
type Message struct {
	Code int    `xml:"Code" json:"code"`
	Msg  string `xml:"Msg" json:"msg"`
}

// --- FECAESolicitar ---

// CAERequest es el pedido de autorización: cabecera (cantidad, punto de venta, tipo de
// comprobante) y los comprobantes, todos del mismo tipo y punto de venta.
type CAERequest struct {
	FeCabReq CabRequest   `xml:"FeCabReq" json:"feCabReq"`
	FeDetReq []DetRequest `xml:"FeDetReq>FECAEDetRequest" json:"feDetReq"`
}

// CabRequest es la cabecera del pedido. CantReg debe coincidir con la cantidad de
// comprobantes; FECAESolicitar lo completa si viene en 0.
type CabRequest struct {
	CantReg  int `xml:"CantReg" json:"cantReg"`
	PtoVta   int `xml:"PtoVta" json:"ptoVta"`
	CbteTipo int `xml:"CbteTipo" json:"cbteTipo"`
}

// DetRequest es un comprobante a autorizar (FECAEDetRequest), con los campos y el orden
// del manual. Los opcionales se omiten si están vacíos. Fechas en formato yyyymmdd.
type DetRequest struct {
	Concepto               int          `xml:"Concepto" json:"concepto"`
	DocTipo                int          `xml:"DocTipo" json:"docTipo"`
	DocNro                 int64        `xml:"DocNro" json:"docNro"`
	CbteDesde              int64        `xml:"CbteDesde" json:"cbteDesde"`
	CbteHasta              int64        `xml:"CbteHasta" json:"cbteHasta"`
	CbteFch                string       `xml:"CbteFch,omitempty" json:"cbteFch,omitempty"`
	ImpTotal               Amount       `xml:"ImpTotal" json:"impTotal"`
	ImpTotConc             Amount       `xml:"ImpTotConc" json:"impTotConc"`
	ImpNeto                Amount       `xml:"ImpNeto" json:"impNeto"`
	ImpOpEx                Amount       `xml:"ImpOpEx" json:"impOpEx"`
	ImpTrib                Amount       `xml:"ImpTrib" json:"impTrib"`
	ImpIVA                 Amount       `xml:"ImpIVA" json:"impIVA"`
	FchServDesde           string       `xml:"FchServDesde,omitempty" json:"fchServDesde,omitempty"`
	FchServHasta           string       `xml:"FchServHasta,omitempty" json:"fchServHasta,omitempty"`
	FchVtoPago             string       `xml:"FchVtoPago,omitempty" json:"fchVtoPago,omitempty"`
	MonId                  string       `xml:"MonId" json:"monId"`
	MonCotiz               Rate         `xml:"MonCotiz" json:"monCotiz"`
	CanMisMonExt           string       `xml:"CanMisMonExt,omitempty" json:"canMisMonExt,omitempty"`
	CondicionIVAReceptorId int          `xml:"CondicionIVAReceptorId,omitempty" json:"condicionIVAReceptorId,omitempty"`
	CbtesAsoc              CbtesAsoc    `xml:"CbtesAsoc,omitempty" json:"cbtesAsoc,omitempty"`
	Tributos               Tributos     `xml:"Tributos,omitempty" json:"tributos,omitempty"`
	Iva                    Iva          `xml:"Iva,omitempty" json:"iva,omitempty"`
	Opcionales             Opcionales   `xml:"Opcionales,omitempty" json:"opcionales,omitempty"`
	Compradores            Compradores  `xml:"Compradores,omitempty" json:"compradores,omitempty"`
	PeriodoAsoc            *PeriodoAsoc `xml:"PeriodoAsoc,omitempty" json:"periodoAsoc,omitempty"`
	Actividades            Actividades  `xml:"Actividades,omitempty" json:"actividades,omitempty"`
}

// Las listas del comprobante son tipos propios porque ARCA exige omitir el contenedor
// cuando está vacío (<Iva></Iva> es inválido en una factura C) y encoding/xml con
// `a>b,omitempty` lo emite igual. Vacías no se escriben; con elementos se escriben como
// <Contenedor><Hijo>…</Hijo>…</Contenedor>.
type (
	// CbtesAsoc son los comprobantes asociados de una nota de crédito o débito.
	CbtesAsoc []CbteAsoc
	// Tributos son los impuestos distintos del IVA.
	Tributos []Tributo
	// Iva son los netos e importes por alícuota.
	Iva []AlicIva
	// Opcionales son los datos adicionales de regímenes especiales.
	Opcionales []Opcional
	// Compradores son los compradores de bienes registrables.
	Compradores []Comprador
	// Actividades son las actividades de regímenes que lo exigen.
	Actividades []Actividad
)

func marshalList[T any](e *xml.Encoder, start xml.StartElement, child string, items []T) error {
	if len(items) == 0 {
		return nil
	}
	if err := e.EncodeToken(start); err != nil {
		return err
	}
	for _, it := range items {
		if err := e.EncodeElement(it, xml.StartElement{Name: xml.Name{Local: child}}); err != nil {
			return err
		}
	}
	return e.EncodeToken(start.End())
}

func unmarshalList[T any](d *xml.Decoder, start xml.StartElement) ([]T, error) {
	var v struct {
		Items []T `xml:",any"`
	}
	err := d.DecodeElement(&v, &start)
	return v.Items, err
}

// MarshalXML escribe <CbtesAsoc><CbteAsoc>…</CbteAsoc></CbtesAsoc>, o nada si está vacía.
func (l CbtesAsoc) MarshalXML(e *xml.Encoder, s xml.StartElement) error {
	return marshalList(e, s, "CbteAsoc", []CbteAsoc(l))
}

// UnmarshalXML lee los CbteAsoc del contenedor.
func (l *CbtesAsoc) UnmarshalXML(d *xml.Decoder, s xml.StartElement) (err error) {
	*l, err = unmarshalList[CbteAsoc](d, s)
	return
}

// MarshalXML escribe <Tributos><Tributo>…</Tributo></Tributos>, o nada si está vacía.
func (l Tributos) MarshalXML(e *xml.Encoder, s xml.StartElement) error {
	return marshalList(e, s, "Tributo", []Tributo(l))
}

// UnmarshalXML lee los Tributo del contenedor.
func (l *Tributos) UnmarshalXML(d *xml.Decoder, s xml.StartElement) (err error) {
	*l, err = unmarshalList[Tributo](d, s)
	return
}

// MarshalXML escribe <Iva><AlicIva>…</AlicIva></Iva>, o nada si está vacía.
func (l Iva) MarshalXML(e *xml.Encoder, s xml.StartElement) error {
	return marshalList(e, s, "AlicIva", []AlicIva(l))
}

// UnmarshalXML lee los AlicIva del contenedor.
func (l *Iva) UnmarshalXML(d *xml.Decoder, s xml.StartElement) (err error) {
	*l, err = unmarshalList[AlicIva](d, s)
	return
}

// MarshalXML escribe <Opcionales><Opcional>…</Opcional></Opcionales>, o nada si está vacía.
func (l Opcionales) MarshalXML(e *xml.Encoder, s xml.StartElement) error {
	return marshalList(e, s, "Opcional", []Opcional(l))
}

// UnmarshalXML lee los Opcional del contenedor.
func (l *Opcionales) UnmarshalXML(d *xml.Decoder, s xml.StartElement) (err error) {
	*l, err = unmarshalList[Opcional](d, s)
	return
}

// MarshalXML escribe <Compradores><Comprador>…</Comprador></Compradores>, o nada si está vacía.
func (l Compradores) MarshalXML(e *xml.Encoder, s xml.StartElement) error {
	return marshalList(e, s, "Comprador", []Comprador(l))
}

// UnmarshalXML lee los Comprador del contenedor.
func (l *Compradores) UnmarshalXML(d *xml.Decoder, s xml.StartElement) (err error) {
	*l, err = unmarshalList[Comprador](d, s)
	return
}

// MarshalXML escribe <Actividades><Actividad>…</Actividad></Actividades>, o nada si está vacía.
func (l Actividades) MarshalXML(e *xml.Encoder, s xml.StartElement) error {
	return marshalList(e, s, "Actividad", []Actividad(l))
}

// UnmarshalXML lee los Actividad del contenedor.
func (l *Actividades) UnmarshalXML(d *xml.Decoder, s xml.StartElement) (err error) {
	*l, err = unmarshalList[Actividad](d, s)
	return
}

// CbteAsoc es un comprobante asociado (el que ajusta una nota de crédito o débito).
type CbteAsoc struct {
	Tipo    int    `xml:"Tipo" json:"tipo"`
	PtoVta  int    `xml:"PtoVta" json:"ptoVta"`
	Nro     int64  `xml:"Nro" json:"nro"`
	Cuit    int64  `xml:"Cuit,omitempty" json:"cuit,omitempty"`
	CbteFch string `xml:"CbteFch,omitempty" json:"cbteFch,omitempty"`
}

// Tributo es un impuesto distinto del IVA (percepciones, internos, municipales…).
// Id según FEParamGetTiposTributos; con Id 99 (otros) la descripción es obligatoria.
type Tributo struct {
	Id      int    `xml:"Id" json:"id"`
	Desc    string `xml:"Desc,omitempty" json:"desc,omitempty"`
	BaseImp Amount `xml:"BaseImp" json:"baseImp"`
	Alic    Rate   `xml:"Alic" json:"alic"`
	Importe Amount `xml:"Importe" json:"importe"`
}

// AlicIva es el neto y el IVA de una alícuota. Id según FEParamGetTiposIva
// (3 = 0 %, 4 = 10,5 %, 5 = 21 %, 6 = 27 %, 8 = 5 %, 9 = 2,5 %).
type AlicIva struct {
	Id      int    `xml:"Id" json:"id"`
	BaseImp Amount `xml:"BaseImp" json:"baseImp"`
	Importe Amount `xml:"Importe" json:"importe"`
}

// Opcional es un dato adicional (solo regímenes especiales, ej. FCE MiPyME, bienes usados).
type Opcional struct {
	Id    string `xml:"Id" json:"id"`
	Valor string `xml:"Valor" json:"valor"`
}

// Comprador es uno de varios compradores (bienes registrables).
type Comprador struct {
	DocTipo    int   `xml:"DocTipo" json:"docTipo"`
	DocNro     int64 `xml:"DocNro" json:"docNro"`
	Porcentaje Rate  `xml:"Porcentaje" json:"porcentaje"`
}

// PeriodoAsoc es el período que ajusta una nota, en lugar de comprobantes asociados.
type PeriodoAsoc struct {
	FchDesde string `xml:"FchDesde" json:"fchDesde"`
	FchHasta string `xml:"FchHasta" json:"fchHasta"`
}

// Actividad es una actividad económica (solo regímenes que lo exigen).
type Actividad struct {
	Id int64 `xml:"Id" json:"id"`
}

// CAEResponse es la respuesta de FECAESolicitar: cabecera con el resultado general y un
// detalle por comprobante con su CAE o sus observaciones.
type CAEResponse struct {
	FeCabResp CabResponse   `xml:"FeCabResp" json:"feCabResp"`
	FeDetResp []DetResponse `xml:"FeDetResp>FECAEDetResponse" json:"feDetResp"`
	Events    []Message     `xml:"Events>Evt" json:"events,omitempty"`
}

// Approved indica que el pedido completo fue aprobado (Resultado "A"). "R" es rechazado
// y "P" parcial (algunos comprobantes del lote aprobados y otros no).
func (r *CAEResponse) Approved() bool { return r.FeCabResp.Resultado == "A" }

// CabResponse es la cabecera de la respuesta.
type CabResponse struct {
	Cuit       int64  `xml:"Cuit" json:"cuit"`
	PtoVta     int    `xml:"PtoVta" json:"ptoVta"`
	CbteTipo   int    `xml:"CbteTipo" json:"cbteTipo"`
	FchProceso string `xml:"FchProceso" json:"fchProceso"` // yyyymmddhhmiss
	CantReg    int    `xml:"CantReg" json:"cantReg"`
	Resultado  string `xml:"Resultado" json:"resultado"` // A, R o P
	Reproceso  string `xml:"Reproceso" json:"reproceso"`
}

// DetResponse es el resultado de un comprobante: con CAE si fue aprobado, con
// observaciones (código y motivo) si fue rechazado.
type DetResponse struct {
	Concepto      int       `xml:"Concepto" json:"concepto"`
	DocTipo       int       `xml:"DocTipo" json:"docTipo"`
	DocNro        int64     `xml:"DocNro" json:"docNro"`
	CbteDesde     int64     `xml:"CbteDesde" json:"cbteDesde"`
	CbteHasta     int64     `xml:"CbteHasta" json:"cbteHasta"`
	CbteFch       string    `xml:"CbteFch" json:"cbteFch"`
	Resultado     string    `xml:"Resultado" json:"resultado"`
	CAE           string    `xml:"CAE" json:"cae"`
	CAEFchVto     string    `xml:"CAEFchVto" json:"caeFchVto"`
	Observaciones []Message `xml:"Observaciones>Obs" json:"observaciones,omitempty"`
}

// --- FECompUltimoAutorizado / FECompConsultar ---

// UltimoAutorizado es el último número autorizado para un punto de venta y tipo de
// comprobante. CbteNro 0 significa que todavía no se emitió ninguno.
type UltimoAutorizado struct {
	PtoVta   int   `xml:"PtoVta" json:"ptoVta"`
	CbteTipo int   `xml:"CbteTipo" json:"cbteTipo"`
	CbteNro  int64 `xml:"CbteNro" json:"cbteNro"`
}

// Comprobante es un comprobante ya emitido (FECompConsultar): los datos con que se
// pidió más el código de autorización, su tipo (CAE o CAEA) y vencimiento.
type Comprobante struct {
	DetRequest
	Resultado       string    `xml:"Resultado" json:"resultado"`
	CodAutorizacion string    `xml:"CodAutorizacion" json:"codAutorizacion"`
	EmisionTipo     string    `xml:"EmisionTipo" json:"emisionTipo"` // CAE o CAEA
	FchVto          string    `xml:"FchVto" json:"fchVto"`
	FchProceso      string    `xml:"FchProceso" json:"fchProceso"`
	Observaciones   []Message `xml:"Observaciones>Obs" json:"observaciones,omitempty"`
	PtoVta          int       `xml:"PtoVta" json:"ptoVta"`
	CbteTipo        int       `xml:"CbteTipo" json:"cbteTipo"`
}

// --- FEParamGet* ---

// Param es una fila de una tabla de códigos de ARCA (tipos de comprobante, documento,
// concepto, alícuota, moneda, tributo): código, descripción y vigencia (yyyymmdd;
// FchHasta trae "NULL" si sigue vigente).
type Param struct {
	Id       string `xml:"Id" json:"id"`
	Desc     string `xml:"Desc" json:"desc"`
	FchDesde string `xml:"FchDesde" json:"fchDesde"`
	FchHasta string `xml:"FchHasta" json:"fchHasta"`
}

// Pais es una fila de FEParamGetTiposPaises.
type Pais struct {
	Id   int    `xml:"Id" json:"id"`
	Desc string `xml:"Desc" json:"desc"`
}

// ActividadTipo es una actividad económica del emisor (FEParamGetActividades); Orden 1
// es la principal.
type ActividadTipo struct {
	Id    int64  `xml:"Id" json:"id"`
	Orden int    `xml:"Orden" json:"orden"`
	Desc  string `xml:"Desc" json:"desc"`
}

// PtoVenta es un punto de venta habilitado para web services.
type PtoVenta struct {
	Nro         int    `xml:"Nro" json:"nro"`
	EmisionTipo string `xml:"EmisionTipo" json:"emisionTipo"` // CAE o CAEA
	Bloqueado   string `xml:"Bloqueado" json:"bloqueado"`     // S o N
	FchBaja     string `xml:"FchBaja" json:"fchBaja"`
}

// CondicionIva es una condición frente al IVA del receptor y la clase de comprobante
// con la que se puede usar.
type CondicionIva struct {
	Id       int    `xml:"Id" json:"id"`
	Desc     string `xml:"Desc" json:"desc"`
	CmpClase string `xml:"Cmp_Clase" json:"cmpClase"` // A, ALEY, B, C o 49
}

// Cotizacion es la cotización de una moneda en una fecha.
type Cotizacion struct {
	MonId    string `xml:"MonId" json:"monId"`
	MonCotiz Rate   `xml:"MonCotiz" json:"monCotiz"`
	FchCotiz string `xml:"FchCotiz" json:"fchCotiz"`
}

// DummyResult es el estado de los servidores del servicio ("OK" si funcionan).
type DummyResult struct {
	AppServer  string `xml:"AppServer" json:"appServer"`
	DbServer   string `xml:"DbServer" json:"dbServer"`
	AuthServer string `xml:"AuthServer" json:"authServer"`
}
