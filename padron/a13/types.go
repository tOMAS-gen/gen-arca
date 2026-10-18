package a13

import "github.com/tOMAS-gen/gen-arca/arca"

// Metadata de la respuesta.
type Metadata struct {
	FechaHora arca.DateTime `xml:"fechaHora" json:"fechaHora"`
	Servidor  string        `xml:"servidor" json:"servidor"`
}

// PersonaReturn es la respuesta de getPersona y getPersonaV2.
type PersonaReturn struct {
	Metadata Metadata `xml:"metadata" json:"metadata"`
	Persona  *Persona `xml:"persona" json:"persona,omitempty"`
}

// IDListReturn es la respuesta de getIdPersonaListByDocumento.
type IDListReturn struct {
	Metadata  Metadata `xml:"metadata" json:"metadata"`
	IDPersona []int64  `xml:"idPersona" json:"idPersona"`
}

// Persona son los datos de la persona. A13 no trae impuestos.
type Persona struct {
	IDPersona                     int64          `xml:"idPersona" json:"idPersona"`
	TipoPersona                   string         `xml:"tipoPersona" json:"tipoPersona"` // FISICA | JURIDICA
	TipoClave                     string         `xml:"tipoClave" json:"tipoClave"`     // CUIT | CUIL | CDI
	EstadoClave                   string         `xml:"estadoClave" json:"estadoClave"` // ACTIVO | INACTIVO
	Nombre                        string         `xml:"nombre" json:"nombre,omitempty"`
	Apellido                      string         `xml:"apellido" json:"apellido,omitempty"`
	RazonSocial                   string         `xml:"razonSocial" json:"razonSocial,omitempty"`
	TipoDocumento                 string         `xml:"tipoDocumento" json:"tipoDocumento,omitempty"`
	NumeroDocumento               string         `xml:"numeroDocumento" json:"numeroDocumento,omitempty"`
	MesCierre                     int            `xml:"mesCierre" json:"mesCierre,omitempty"`
	FechaInscripcion              *arca.DateTime `xml:"fechaInscripcion" json:"fechaInscripcion,omitempty"`
	FechaContratoSocial           *arca.DateTime `xml:"fechaContratoSocial" json:"fechaContratoSocial,omitempty"`
	FechaFallecimiento            *arca.DateTime `xml:"fechaFallecimiento" json:"fechaFallecimiento,omitempty"`
	FechaNacimiento               *arca.DateTime `xml:"fechaNacimiento" json:"fechaNacimiento,omitempty"`
	FormaJuridica                 string         `xml:"formaJuridica" json:"formaJuridica,omitempty"`
	IDActividadPrincipal          int64          `xml:"idActividadPrincipal" json:"idActividadPrincipal,omitempty"`
	DescripcionActividadPrincipal string         `xml:"descripcionActividadPrincipal" json:"descripcionActividadPrincipal,omitempty"`
	PeriodoActividadPrincipal     int            `xml:"periodoActividadPrincipal" json:"periodoActividadPrincipal,omitempty"` // AAAAMM
	Domicilios                    []Domicilio    `xml:"domicilio" json:"domicilios,omitempty"`
	ClavesInactivasAsociadas      []int64        `xml:"claveInactivaAsociada" json:"clavesInactivasAsociadas,omitempty"`
}

// Domicilio de la persona. El manual documenta codPostal pero los ejemplos traen
// codigoPostal, calle, numero y estadoDomicilio: se mapean todos.
type Domicilio struct {
	TipoDomicilio        string `xml:"tipoDomicilio" json:"tipoDomicilio"` // FISCAL | LEGAL/REAL
	Direccion            string `xml:"direccion" json:"direccion"`
	Calle                string `xml:"calle" json:"calle,omitempty"`
	Numero               int    `xml:"numero" json:"numero,omitempty"`
	Localidad            string `xml:"localidad" json:"localidad,omitempty"`
	CodPostal            string `xml:"codPostal" json:"codPostal,omitempty"`
	CodigoPostal         string `xml:"codigoPostal" json:"codigoPostal,omitempty"`
	IDProvincia          int    `xml:"idProvincia" json:"idProvincia"`
	DescripcionProvincia string `xml:"descripcionProvincia" json:"descripcionProvincia"`
	EstadoDomicilio      string `xml:"estadoDomicilio" json:"estadoDomicilio,omitempty"` // CONFIRMADO | DECLARADO | NO DENUNCIADO
	TipoDatoAdicional    string `xml:"tipoDatoAdicional" json:"tipoDatoAdicional,omitempty"`
	DatoAdicional        string `xml:"datoAdicional" json:"datoAdicional,omitempty"`
}

// PostalCode devuelve el código postal venga como codPostal o codigoPostal.
func (d Domicilio) PostalCode() string {
	if d.CodigoPostal != "" {
		return d.CodigoPostal
	}
	return d.CodPostal
}
