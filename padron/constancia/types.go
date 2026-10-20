package constancia

import (
	"github.com/tOMAS-gen/gen-arca/arca"
	"strings"
)

// Tipos según el WSDL de personaServiceA5 (manual ws_sr_constancia_inscripcion v4.1, §4.2).

// PersonaReturn es la respuesta de getPersona_v2.
type PersonaReturn struct {
	Metadata Metadata `xml:"metadata" json:"metadata"`
	Persona
}

// PersonaListReturn es la respuesta de getPersonaList_v2.
type PersonaListReturn struct {
	Metadata Metadata  `xml:"metadata" json:"metadata"`
	Personas []Persona `xml:"persona" json:"personas"`
}

type Metadata struct {
	FechaHora arca.DateTime `xml:"fechaHora" json:"fechaHora"`
	Servidor  string        `xml:"servidor" json:"servidor"`
}

// Persona agrupa los bloques de la constancia. Cualquiera puede faltar.
type Persona struct {
	DatosGenerales      *DatosGenerales      `xml:"datosGenerales" json:"datosGenerales,omitempty"`
	DatosRegimenGeneral *DatosRegimenGeneral `xml:"datosRegimenGeneral" json:"datosRegimenGeneral,omitempty"`
	DatosMonotributo    *DatosMonotributo    `xml:"datosMonotributo" json:"datosMonotributo,omitempty"`
	ErrorConstancia     *ErrorConstancia     `xml:"errorConstancia" json:"errorConstancia,omitempty"`
	ErrorRegimenGeneral *ErrorRegimen        `xml:"errorRegimenGeneral" json:"errorRegimenGeneral,omitempty"`
	ErrorMonotributo    *ErrorRegimen        `xml:"errorMonotributo" json:"errorMonotributo,omitempty"`
}

type DatosGenerales struct {
	IDPersona           int64             `xml:"idPersona" json:"idPersona"`
	TipoPersona         string            `xml:"tipoPersona" json:"tipoPersona"`
	TipoClave           string            `xml:"tipoClave" json:"tipoClave"`
	EstadoClave         string            `xml:"estadoClave" json:"estadoClave"`
	Nombre              string            `xml:"nombre" json:"nombre,omitempty"`
	Apellido            string            `xml:"apellido" json:"apellido,omitempty"`
	RazonSocial         string            `xml:"razonSocial" json:"razonSocial,omitempty"`
	EsSucesion          string            `xml:"esSucesion" json:"esSucesion,omitempty"` // SI | NO
	MesCierre           int               `xml:"mesCierre" json:"mesCierre,omitempty"`
	FechaContratoSocial *arca.DateTime    `xml:"fechaContratoSocial" json:"fechaContratoSocial,omitempty"`
	FechaFallecimiento  *arca.DateTime    `xml:"fechaFallecimiento" json:"fechaFallecimiento,omitempty"`
	Dependencia         *Dependencia      `xml:"dependencia" json:"dependencia,omitempty"`
	DomicilioFiscal     *Domicilio        `xml:"domicilioFiscal" json:"domicilioFiscal,omitempty"`
	Caracterizaciones   []Caracterizacion `xml:"caracterizacion" json:"caracterizaciones,omitempty"`
}

type Dependencia struct {
	IDDependencia          int    `xml:"idDependencia" json:"idDependencia"`
	DescripcionDependencia string `xml:"descripcionDependencia" json:"descripcionDependencia"`
	Direccion              string `xml:"direccion" json:"direccion,omitempty"`
	Localidad              string `xml:"localidad" json:"localidad,omitempty"`
	CodPostal              string `xml:"codPostal" json:"codPostal,omitempty"`
	IDProvincia            int    `xml:"idProvincia" json:"idProvincia,omitempty"`
	DescripcionProvincia   string `xml:"descripcionProvincia" json:"descripcionProvincia,omitempty"`
}

type Domicilio struct {
	TipoDomicilio        string `xml:"tipoDomicilio" json:"tipoDomicilio"`
	Direccion            string `xml:"direccion" json:"direccion"`
	Localidad            string `xml:"localidad" json:"localidad,omitempty"`
	CodPostal            string `xml:"codPostal" json:"codPostal"`
	IDProvincia          int    `xml:"idProvincia" json:"idProvincia"`
	DescripcionProvincia string `xml:"descripcionProvincia" json:"descripcionProvincia"`
	TipoDatoAdicional    string `xml:"tipoDatoAdicional" json:"tipoDatoAdicional,omitempty"`
	DatoAdicional        string `xml:"datoAdicional" json:"datoAdicional,omitempty"`
}

// Caracterizacion, ej. 639 "GANANCIAS SIMPLIFICADA LEY 27.779".
type Caracterizacion struct {
	IDCaracterizacion          int    `xml:"idCaracterizacion" json:"idCaracterizacion"`
	DescripcionCaracterizacion string `xml:"descripcionCaracterizacion" json:"descripcionCaracterizacion"`
	Periodo                    int    `xml:"periodo" json:"periodo"`
	FechaSolicitud             int    `xml:"fechaSolicitud" json:"fechaSolicitud,omitempty"` // opcional desde 11/2/2026
}

type DatosRegimenGeneral struct {
	Impuestos         []Impuesto  `xml:"impuesto" json:"impuestos,omitempty"`
	Regimenes         []Regimen   `xml:"regimen" json:"regimenes,omitempty"`
	Actividades       []Actividad `xml:"actividad" json:"actividades,omitempty"`
	CategoriaAutonomo *Categoria  `xml:"categoriaAutonomo" json:"categoriaAutonomo,omitempty"`
}

type DatosMonotributo struct {
	Impuestos               []Impuesto  `xml:"impuesto" json:"impuestos,omitempty"`
	Actividades             []Actividad `xml:"actividad" json:"actividades,omitempty"`
	ActividadMonotributista *Actividad  `xml:"actividadMonotributista" json:"actividadMonotributista,omitempty"`
	CategoriaMonotributo    *Categoria  `xml:"categoriaMonotributo" json:"categoriaMonotributo,omitempty"`
	ComponentesDeSociedad   []Relacion  `xml:"componenteDeSociedad" json:"componentesDeSociedad,omitempty"`
}

type Impuesto struct {
	IDImpuesto          int    `xml:"idImpuesto" json:"idImpuesto"`
	DescripcionImpuesto string `xml:"descripcionImpuesto" json:"descripcionImpuesto"`
	EstadoImpuesto      string `xml:"estadoImpuesto" json:"estadoImpuesto,omitempty"`
	Motivo              string `xml:"motivo" json:"motivo,omitempty"`
	Periodo             int    `xml:"periodo" json:"periodo"`
}

type Regimen struct {
	IDRegimen          int    `xml:"idRegimen" json:"idRegimen"`
	DescripcionRegimen string `xml:"descripcionRegimen" json:"descripcionRegimen"`
	IDImpuesto         int    `xml:"idImpuesto" json:"idImpuesto"`
	Periodo            int    `xml:"periodo" json:"periodo"`
	TipoRegimen        string `xml:"tipoRegimen" json:"tipoRegimen"`
}

type Actividad struct {
	IDActividad          int64  `xml:"idActividad" json:"idActividad"`
	DescripcionActividad string `xml:"descripcionActividad" json:"descripcionActividad"`
	Nomenclador          int    `xml:"nomenclador" json:"nomenclador"`
	Orden                int    `xml:"orden" json:"orden"`
	Periodo              int    `xml:"periodo" json:"periodo"`
}

type Categoria struct {
	IDCategoria          int    `xml:"idCategoria" json:"idCategoria"`
	DescripcionCategoria string `xml:"descripcionCategoria" json:"descripcionCategoria"`
	IDImpuesto           int    `xml:"idImpuesto" json:"idImpuesto"`
	Periodo              int    `xml:"periodo" json:"periodo"`
}

type Relacion struct {
	IDPersonaAsociada          int64          `xml:"idPersonaAsociada" json:"idPersonaAsociada"`
	NombrePersonaAsociada      string         `xml:"nombrePersonaAsociada" json:"nombrePersonaAsociada,omitempty"`
	ApellidoPersonaAsociada    string         `xml:"apellidoPersonaAsociada" json:"apellidoPersonaAsociada,omitempty"`
	RazonSocialPersonaAsociada string         `xml:"razonSocialPersonaAsociada" json:"razonSocialPersonaAsociada,omitempty"`
	TipoComponente             string         `xml:"tipoComponente" json:"tipoComponente,omitempty"`
	FFRelacion                 *arca.DateTime `xml:"ffRelacion" json:"ffRelacion,omitempty"`
	FFVencimiento              *arca.DateTime `xml:"ffVencimiento" json:"ffVencimiento,omitempty"`
}

type ErrorConstancia struct {
	IDPersona int64    `xml:"idPersona" json:"idPersona"`
	Nombre    string   `xml:"nombre" json:"nombre,omitempty"`
	Apellido  string   `xml:"apellido" json:"apellido,omitempty"`
	Errores   []string `xml:"error" json:"errores"`
}

// Blocking devuelve los errores de la constancia que impiden facturarle a la persona
// (CUIT cancelada, clave limitada). Los demás (datos biométricos, dependencia sin
// registrar…) no afectan la condición frente al IVA.
func (e *ErrorConstancia) Blocking() []string {
	if e == nil {
		return nil
	}
	var out []string
	for _, msg := range e.Errores {
		low := strings.ToLower(msg)
		if strings.Contains(low, "cancelada") || strings.Contains(low, "limitada") {
			out = append(out, strings.TrimSpace(msg))
		}
	}
	return out
}

// ErrorRegimen corresponde a errorRegimenGeneral y errorMonotributo.
type ErrorRegimen struct {
	Errores []string `xml:"error" json:"errores"`
	Mensaje string   `xml:"mensaje" json:"mensaje"`
}
