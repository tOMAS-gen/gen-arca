package a4

import "github.com/tOMAS-gen/gen-arca/arca"

// Tipos según el WSDL de personaServiceA4 (manual ws_sr_padron_a4 v1.3, §4.2).

// PersonaReturn es la respuesta de getPersona.
type PersonaReturn struct {
	Metadata Metadata `xml:"metadata" json:"metadata"`
	Persona  *Persona `xml:"persona" json:"persona,omitempty"`
}

type Metadata struct {
	FechaHora arca.DateTime `xml:"fechaHora" json:"fechaHora"`
	Servidor  string        `xml:"servidor" json:"servidor"`
}

// Persona son los datos del contribuyente.
type Persona struct {
	IDPersona                 int64          `xml:"idPersona" json:"idPersona"`
	TipoPersona               string         `xml:"tipoPersona" json:"tipoPersona"` // FISICA | JURIDICA
	TipoClave                 string         `xml:"tipoClave" json:"tipoClave"`     // CUIT | CUIL | CDI
	EstadoClave               string         `xml:"estadoClave" json:"estadoClave"`
	Nombre                    string         `xml:"nombre" json:"nombre,omitempty"`
	Apellido                  string         `xml:"apellido" json:"apellido,omitempty"`
	RazonSocial               string         `xml:"razonSocial" json:"razonSocial,omitempty"`
	TipoDocumento             string         `xml:"tipoDocumento" json:"tipoDocumento,omitempty"`
	NumeroDocumento           string         `xml:"numeroDocumento" json:"numeroDocumento,omitempty"`
	MesCierre                 int            `xml:"mesCierre" json:"mesCierre,omitempty"`
	FechaInscripcion          *arca.DateTime `xml:"fechaInscripcion" json:"fechaInscripcion,omitempty"`
	FechaContratoSocial       *arca.DateTime `xml:"fechaContratoSocial" json:"fechaContratoSocial,omitempty"`
	FechaFallecimiento        *arca.DateTime `xml:"fechaFallecimiento" json:"fechaFallecimiento,omitempty"`
	FechaNacimiento           *arca.DateTime `xml:"fechaNacimiento" json:"fechaNacimiento,omitempty"`
	FechaJubilado             *arca.DateTime `xml:"fechaJubilado" json:"fechaJubilado,omitempty"`
	Sexo                      string         `xml:"sexo" json:"sexo,omitempty"`
	FormaJuridica             string         `xml:"formaJuridica" json:"formaJuridica,omitempty"`
	PorcentajeCapitalNacional float64        `xml:"porcentajeCapitalNacional" json:"porcentajeCapitalNacional,omitempty"`
	LeyJubilacion             int            `xml:"leyJubilacion" json:"leyJubilacion,omitempty"`
	NumeroInscripcion         string         `xml:"numeroInscripcion" json:"numeroInscripcion,omitempty"`
	OrganismoInscripcion      string         `xml:"organismoInscripcion" json:"organismoInscripcion,omitempty"`
	LocalidadInscripcion      string         `xml:"localidadInscripcion" json:"localidadInscripcion,omitempty"`
	ProvinciaInscripcion      string         `xml:"provinciaInscripcion" json:"provinciaInscripcion,omitempty"`
	TipoResidencia            string         `xml:"tipoResidencia" json:"tipoResidencia,omitempty"`
	FechaVencimientoMigracion *arca.DateTime `xml:"fechaVencimientoMigracion" json:"fechaVencimientoMigracion,omitempty"`
	CantidadSociosEmpresaMono int            `xml:"cantidadSociosEmpresaMono" json:"cantidadSociosEmpresaMono,omitempty"`
	TipoOrganismoOriginante   string         `xml:"tipoOrganismoOriginante" json:"tipoOrganismoOriginante,omitempty"`
	OrganismoOriginante       string         `xml:"organismoOriginante" json:"organismoOriginante,omitempty"`
	Dependencia               *Dependencia   `xml:"dependencia" json:"dependencia,omitempty"`
	Actividades               []Actividad    `xml:"actividad" json:"actividades,omitempty"`
	Domicilios                []Domicilio    `xml:"domicilio" json:"domicilios,omitempty"`
	Impuestos                 []Impuesto     `xml:"impuesto" json:"impuestos,omitempty"`
	Categorias                []Categoria    `xml:"categoria" json:"categorias,omitempty"`
	Regimenes                 []Regimen      `xml:"regimen" json:"regimenes,omitempty"`
	Relaciones                []Relacion     `xml:"relacion" json:"relaciones,omitempty"`
	ClavesInactivasAsociadas  []int64        `xml:"claveInactivaAsociada" json:"clavesInactivasAsociadas,omitempty"`
	Telefonos                 []Telefono     `xml:"telefono" json:"telefonos,omitempty"`
	Emails                    []Email        `xml:"email" json:"emails,omitempty"`
}

type Dependencia struct {
	IDDependencia          int    `xml:"idDependencia" json:"idDependencia"`
	DescripcionDependencia string `xml:"descripcionDependencia" json:"descripcionDependencia"`
}

type Actividad struct {
	IDActividad          int64  `xml:"idActividad" json:"idActividad"`
	DescripcionActividad string `xml:"descripcionActividad" json:"descripcionActividad"`
	Nomenclador          int    `xml:"nomenclador" json:"nomenclador"`
	Orden                int    `xml:"orden" json:"orden"`     // 1 = principal
	Periodo              int    `xml:"periodo" json:"periodo"` // AAAAMM
}

type Domicilio struct {
	TipoDomicilio        string `xml:"tipoDomicilio" json:"tipoDomicilio"` // FISCAL, LEGAL/REAL, ...
	Direccion            string `xml:"direccion" json:"direccion"`
	Localidad            string `xml:"localidad" json:"localidad,omitempty"`
	CodPostal            string `xml:"codPostal" json:"codPostal"`
	IDProvincia          int    `xml:"idProvincia" json:"idProvincia"`
	DescripcionProvincia string `xml:"descripcionProvincia" json:"descripcionProvincia"`
	Orden                int    `xml:"orden" json:"orden"`
	TipoDatoAdicional    string `xml:"tipoDatoAdicional" json:"tipoDatoAdicional,omitempty"`
	DatoAdicional        string `xml:"datoAdicional" json:"datoAdicional,omitempty"`
}

type Impuesto struct {
	IDImpuesto          int            `xml:"idImpuesto" json:"idImpuesto"`
	DescripcionImpuesto string         `xml:"descripcionImpuesto" json:"descripcionImpuesto"`
	Estado              string         `xml:"estado" json:"estado"`
	Periodo             int            `xml:"periodo" json:"periodo"`
	DiaPeriodo          int            `xml:"diaPeriodo" json:"diaPeriodo"`
	FFInscripcion       *arca.DateTime `xml:"ffInscripcion" json:"ffInscripcion,omitempty"`
}

type Categoria struct {
	IDCategoria          int    `xml:"idCategoria" json:"idCategoria"`
	DescripcionCategoria string `xml:"descripcionCategoria" json:"descripcionCategoria"`
	IDImpuesto           int    `xml:"idImpuesto" json:"idImpuesto"`
	Estado               string `xml:"estado" json:"estado"`
	Periodo              int    `xml:"periodo" json:"periodo"`
}

type Regimen struct {
	IDRegimen          int    `xml:"idRegimen" json:"idRegimen"`
	DescripcionRegimen string `xml:"descripcionRegimen" json:"descripcionRegimen"`
	IDImpuesto         int    `xml:"idImpuesto" json:"idImpuesto"`
	Estado             string `xml:"estado" json:"estado"`
	Periodo            int    `xml:"periodo" json:"periodo"`
	DiaPeriodo         int    `xml:"diaPeriodo" json:"diaPeriodo,omitempty"`
	TipoRegimen        string `xml:"tipoRegimen" json:"tipoRegimen"`
}

type Relacion struct {
	IDPersona         int64          `xml:"idPersona" json:"idPersona"`
	IDPersonaAsociada int64          `xml:"idPersonaAsociada" json:"idPersonaAsociada"`
	TipoRelacion      string         `xml:"tipoRelacion" json:"tipoRelacion"`
	SubtipoRelacion   string         `xml:"subtipoRelacion" json:"subtipoRelacion"`
	FFRelacion        *arca.DateTime `xml:"ffRelacion" json:"ffRelacion,omitempty"`
	FFVencimiento     *arca.DateTime `xml:"ffVencimiento" json:"ffVencimiento,omitempty"`
}

type Telefono struct {
	Numero       int64  `xml:"numero" json:"numero"`
	TipoLinea    string `xml:"tipoLinea" json:"tipoLinea"`
	TipoTelefono string `xml:"tipoTelefono" json:"tipoTelefono"`
}

type Email struct {
	Direccion string `xml:"direccion" json:"direccion"`
	TipoEmail string `xml:"tipoEmail" json:"tipoEmail"`
	Estado    string `xml:"estado" json:"estado"`
}
