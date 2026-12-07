// Package invoices emite comprobantes electrónicos (facturas, notas de crédito y de
// débito A, B y C) a partir de ítems como los tiene el sistema: cantidad, precio,
// alícuota, IVA incluido o no, descuentos. Deduce la clase según el emisor y el cliente,
// calcula y redondea los totales como pide ARCA, numera, emite y traduce los rechazos.
//
// Por dentro usa el conector wsfe; quien lo usa no ve sus códigos. Uso detallado en
// docs/invoices.md.
package invoices

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/tOMAS-gen/gen-arca/customers"
)

// Class es la clase del comprobante: A (entre responsables inscriptos y a monotributistas),
// B (a consumidores finales, exentos y no alcanzados) o C (la emiten monotributistas y exentos).
type Class string

// Clases de comprobante.
const (
	ClassA Class = "A"
	ClassB Class = "B"
	ClassC Class = "C"
)

// Kind es el tipo de comprobante.
type Kind int

// Tipos de comprobante. Regular (factura) es el valor por defecto.
const (
	Regular    Kind = iota // factura
	CreditNote             // nota de crédito
	DebitNote              // nota de débito
)

var kindNames = map[Kind]string{Regular: "invoice", CreditNote: "creditNote", DebitNote: "debitNote"}
var kindLabels = map[Kind]string{Regular: "Factura", CreditNote: "Nota de Crédito", DebitNote: "Nota de Débito"}

func (k Kind) String() string {
	if s, ok := kindNames[k]; ok {
		return s
	}
	return fmt.Sprintf("Kind(%d)", int(k))
}

// Label es el nombre del tipo para imprimir: "Factura", "Nota de Crédito", "Nota de Débito".
func (k Kind) Label() string { return kindLabels[k] }

// MarshalJSON escribe el tipo como texto ("invoice", "creditNote", "debitNote").
func (k Kind) MarshalJSON() ([]byte, error) { return json.Marshal(k.String()) }

// UnmarshalJSON acepta el texto o el número.
func (k *Kind) UnmarshalJSON(b []byte) error { return unmarshalEnum(b, kindNames, (*int)(k)) }

// Concept es qué se factura.
type Concept int

// Conceptos. Products es el valor por defecto.
const (
	Products Concept = iota // 1 en ARCA
	Services                // 2
	Both                    // 3, productos y servicios
)

var conceptNames = map[Concept]string{Products: "products", Services: "services", Both: "both"}

func (c Concept) String() string {
	if s, ok := conceptNames[c]; ok {
		return s
	}
	return fmt.Sprintf("Concept(%d)", int(c))
}

// MarshalJSON escribe el concepto como texto ("products", "services", "both").
func (c Concept) MarshalJSON() ([]byte, error) { return json.Marshal(c.String()) }

// UnmarshalJSON acepta el texto o el número.
func (c *Concept) UnmarshalJSON(b []byte) error { return unmarshalEnum(b, conceptNames, (*int)(c)) }

// VATInclusion indica, por ítem, si el precio unitario incluye el IVA.
type VATInclusion int

// Valores de VATInclusion.
const (
	Inherit  VATInclusion = iota // usa Invoice.PricesIncludeVAT (default)
	Included                     // el precio incluye el IVA
	Excluded                     // el precio es neto, el IVA se suma
)

var inclusionNames = map[VATInclusion]string{Inherit: "inherit", Included: "included", Excluded: "excluded"}

func (v VATInclusion) String() string {
	if s, ok := inclusionNames[v]; ok {
		return s
	}
	return fmt.Sprintf("VATInclusion(%d)", int(v))
}

// MarshalJSON escribe el valor como texto ("inherit", "included", "excluded").
func (v VATInclusion) MarshalJSON() ([]byte, error) { return json.Marshal(v.String()) }

// UnmarshalJSON acepta el texto o el número.
func (v *VATInclusion) UnmarshalJSON(b []byte) error {
	return unmarshalEnum(b, inclusionNames, (*int)(v))
}

func unmarshalEnum[T ~int](b []byte, names map[T]string, into *int) error {
	var n int
	if json.Unmarshal(b, &n) == nil {
		if _, ok := names[T(n)]; !ok {
			return fmt.Errorf("invoices: valor fuera de rango %d", n)
		}
		*into = n
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	for k, name := range names {
		if name == s {
			*into = int(k)
			return nil
		}
	}
	return fmt.Errorf("invoices: valor desconocido %q", s)
}

// Invoice es el comprobante a emitir, en los términos del sistema. La librería deduce la
// clase (A, B o C) con la condición del emisor y la del cliente, y calcula los totales.
type Invoice struct {
	// PointOfSale es el punto de venta habilitado para web services.
	PointOfSale int `json:"pointOfSale"`
	// Customer es el cliente, tal como lo devuelve el módulo Customers (o NewFinalConsumer).
	Customer customers.Customer `json:"customer"`
	// Class es la clase del comprobante, opcional. Vacía: la primera opción para el
	// cliente (la que marca la norma) o, en una nota con Related, la del comprobante que
	// ajusta. Tiene que ser una de Service.Options para este Customer; «B como consumidor
	// final» se pide con Class B y Customer.AsFinalConsumer().
	Class Class `json:"class,omitempty"`
	// Kind: factura (default), nota de crédito o nota de débito.
	Kind Kind `json:"kind"`
	// Concept: productos (default), servicios o ambos.
	Concept Concept `json:"concept"`
	// PricesIncludeVAT indica si los precios unitarios incluyen el IVA. Cada ítem puede
	// pisarlo con PriceIncludesVAT.
	PricesIncludeVAT bool `json:"pricesIncludeVAT"`
	// Items son los renglones. ARCA no los recibe: la librería los totaliza por alícuota.
	Items []Item `json:"items"`
	// Discount es un descuento global en porcentaje, prorrateado en todos los ítems.
	Discount float64 `json:"discount,omitempty"`
	// Service es el período del servicio y el vencimiento de pago. Obligatorio si
	// Concept no es Products; no se admite con Products.
	Service *ServicePeriod `json:"service,omitempty"`
	// Taxes son otros tributos (percepciones, internos, municipales…).
	Taxes []Tax `json:"taxes,omitempty"`
	// Date es la fecha del comprobante. Cero = hoy (hora argentina).
	Date time.Time `json:"date,omitempty"`
	// Related es el comprobante que ajusta una nota de crédito o débito. En ellas es
	// obligatorio Related o RelatedPeriod (uno solo); ninguno se admite en una factura.
	Related *Ref `json:"related,omitempty"`
	// RelatedPeriod es el período de los comprobantes que ajusta la nota (RG 4540: notas
	// por bonificaciones o descuentos globales), en vez de un comprobante en particular.
	RelatedPeriod *Period `json:"relatedPeriod,omitempty"`
	// Activity es el código de la actividad económica (rubro, CLAE de 6 dígitos) con la
	// que se emite, una de Service.Activities. 0 = no se informa (ARCA lo pide solo en
	// regímenes especiales). Si no es una actividad vigente del emisor, ARCA rechaza (10220).
	Activity int64 `json:"activity,omitempty"`
	// ExpectedTotal, si no es 0, es el total que calculó el sistema: si difiere del de la
	// librería en más de 0,01, Preview e Issue fallan.
	ExpectedTotal float64 `json:"expectedTotal,omitempty"`
}

// Item es un renglón del comprobante.
type Item struct {
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	UnitPrice   float64 `json:"unitPrice"`
	// VAT es la alícuota en porcentaje: 0, 2.5, 5, 10.5, 21 o 27. En clase C se ignora.
	VAT float64 `json:"vat"`
	// Discount es un descuento del ítem en porcentaje.
	Discount float64 `json:"discount,omitempty"`
	// PriceIncludesVAT pisa el PricesIncludeVAT de la factura para este ítem.
	PriceIncludesVAT VATInclusion `json:"priceIncludesVAT,omitempty"`
	// Exempt marca una operación exenta de IVA; NotTaxed, una no gravada. Van a importes
	// aparte (sin IVA). No pueden tener VAT.
	Exempt   bool `json:"exempt,omitempty"`
	NotTaxed bool `json:"notTaxed,omitempty"`
}

// Period es un rango de fechas: el de los comprobantes que ajusta una nota (RelatedPeriod).
// To no puede ser posterior a la fecha de la nota.
type Period struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

// ServicePeriod es el período facturado de un servicio y la fecha de vencimiento del pago.
type ServicePeriod struct {
	From    time.Time `json:"from"`
	To      time.Time `json:"to"`
	DueDate time.Time `json:"dueDate"`
}

// TaxKind es el tipo de tributo distinto del IVA. Los valores son los códigos de ARCA
// (FEParamGetTiposTributos).
type TaxKind int

// Tipos de tributo.
const (
	NationalTax                 TaxKind = 1  // impuestos nacionales
	ProvincialTax               TaxKind = 2  // impuestos provinciales
	MunicipalTax                TaxKind = 3  // impuestos municipales
	InternalTax                 TaxKind = 4  // impuestos internos
	GrossIncome                 TaxKind = 5  // ingresos brutos
	VATPerception               TaxKind = 6  // percepción de IVA
	GrossIncomePerception       TaxKind = 7  // percepción de ingresos brutos
	MunicipalPerception         TaxKind = 8  // percepciones por impuestos municipales
	OtherPerception             TaxKind = 9  // otras percepciones
	VATPerceptionNonCategorized TaxKind = 13 // percepción de IVA a no categorizado
	OtherTax                    TaxKind = 99 // otro: exige Description
)

var taxKinds = map[TaxKind]string{
	NationalTax: "Impuestos nacionales", ProvincialTax: "Impuestos provinciales", MunicipalTax: "Impuestos municipales",
	InternalTax: "Impuestos Internos", GrossIncome: "IIBB", VATPerception: "Percepción de IVA",
	GrossIncomePerception: "Percepción de IIBB", MunicipalPerception: "Percepciones por Impuestos Municipales",
	OtherPerception: "Otras Percepciones", VATPerceptionNonCategorized: "Percepción de IVA a no Categorizado", OtherTax: "Otro",
}

// Code es el código de tributo para ARCA.
func (k TaxKind) Code() int { return int(k) }

// Description es el nombre oficial del tipo de tributo.
func (k TaxKind) Description() string { return taxKinds[k] }

// Tax es un tributo distinto del IVA.
type Tax struct {
	Kind TaxKind `json:"kind"`
	// Description es obligatoria con OtherTax; en los demás, opcional.
	Description string `json:"description,omitempty"`
	// Base es la base imponible y Rate la alícuota en porcentaje. Amount es el importe;
	// si es 0 se calcula como Base × Rate.
	Base   float64 `json:"base"`
	Rate   float64 `json:"rate"`
	Amount float64 `json:"amount,omitempty"`
}

// Ref identifica un comprobante emitido: clase, tipo, punto de venta y número.
type Ref struct {
	Class       Class `json:"class"`
	Kind        Kind  `json:"kind"`
	PointOfSale int   `json:"pointOfSale"`
	Number      int64 `json:"number"`
	// Date es la fecha del comprobante. Opcional al referenciarlo: si falta y hace falta
	// (comprobante asociado de una nota), la librería la consulta a ARCA.
	Date time.Time `json:"date,omitempty"`
}

// String devuelve "Factura B 0001-00000012".
func (r Ref) String() string {
	return fmt.Sprintf("%s %s %04d-%08d", r.Kind.Label(), r.Class, r.PointOfSale, r.Number)
}

// VATLine es el neto y el IVA de una alícuota.
type VATLine struct {
	Rate   float64 `json:"rate"`
	Base   float64 `json:"base"`
	Amount float64 `json:"amount"`
}

// Totals es el comprobante calculado, listo para mostrar o emitir. Importes en pesos con
// 2 decimales.
type Totals struct {
	Class Class `json:"class"`
	// Type es el código de tipo de comprobante de ARCA (1 Factura A, 6 Factura B, 11 Factura C…).
	Type int `json:"type"`
	// Subtotal es el neto gravado (en clase C, la suma de los precios finales).
	Subtotal float64 `json:"subtotal"`
	// VAT es el IVA total; VATByRate, por alícuota. En clase C son 0.
	VAT       float64   `json:"vat"`
	VATByRate []VATLine `json:"vatByRate,omitempty"`
	// NotTaxed y Exempt son los importes no gravados y exentos (0 en clase C).
	NotTaxed float64 `json:"notTaxed"`
	Exempt   float64 `json:"exempt"`
	// OtherTaxes es la suma de Taxes.
	OtherTaxes float64 `json:"otherTaxes"`
	Total      float64 `json:"total"`
	// VATContained es el IVA contenido en el total para imprimir en comprobantes B
	// (régimen de transparencia fiscal, RG 5614). Informativo; en A y C es 0.
	VATContained float64 `json:"vatContained,omitempty"`
	// Warnings son avisos que no impiden emitir.
	Warnings []string `json:"warnings,omitempty"`
}

// Issued es un comprobante autorizado por ARCA.
type Issued struct {
	Ref Ref `json:"ref"`
	// CAE es el código de autorización electrónico; CAEExpires, su vencimiento.
	CAE        string    `json:"cae"`
	CAEExpires time.Time `json:"caeExpires"`
	Date       time.Time `json:"date"`
	Totals     Totals    `json:"totals"`
	// Notes son las observaciones de ARCA sobre un comprobante aprobado: leyendas a
	// imprimir (ej. la del crédito fiscal cuando se le factura A a un monotributista).
	Notes []Note `json:"notes,omitempty"`
	// Customer es el documento del receptor con que se emitió.
	Customer customers.TaxID `json:"customer"`
	// Recovered indica que la emisión no se pudo confirmar al enviarla (timeout) y el CAE se
	// recuperó consultando el comprobante en ARCA.
	Recovered bool `json:"recovered,omitempty"`
	// IssuerCUIT es la CUIT emisora (la del certificado, o la representada). La pide el
	// QR del comprobante.
	IssuerCUIT int64 `json:"issuerCuit,omitempty"`
	// CAEA indica que el código de autorización es un CAEA (contingencia) y no un CAE. Solo
	// puede pasar con un comprobante consultado con Get que no emitió la librería.
	CAEA bool `json:"caea,omitempty"`
}

// Note es una observación de ARCA sobre un comprobante aprobado: código y texto.
type Note struct {
	Code int    `json:"code"`
	Text string `json:"text"`
}

// PointOfSale es un punto de venta habilitado para web services. Issuer los lista todos,
// también los que no sirven para emitir (bloqueados, dados de baja, de CAEA): Usable y
// Reason dicen si sirve y por qué no.
type PointOfSale struct {
	Number  int    `json:"number"`
	Blocked bool   `json:"blocked"`
	Kind    string `json:"kind"` // CAE o CAEA (EmissionCAE, EmissionCAEA)
	// Closed indica que está dado de baja en ARCA; ClosedOn es la fecha de baja (cero si
	// ARCA la informó ilegible).
	Closed   bool      `json:"closed,omitempty"`
	ClosedOn time.Time `json:"closedOn,omitzero"`
}

// Issuer es el emisor: la CUIT del certificado, su condición frente al IVA, las clases
// que puede emitir y sus puntos de venta.
type Issuer struct {
	CUIT     int64              `json:"cuit"`
	Category customers.Category `json:"category"`
	// Classes: [A B] para un responsable inscripto, [C] para un monotributista o exento.
	Classes []Class `json:"classes"`
	// PointsOfSale según ARCA. En homologación suele venir vacío aunque se pueda emitir.
	PointsOfSale []PointOfSale `json:"pointsOfSale"`
}

// CanIssue indica si el emisor puede emitir la clase.
func (i *Issuer) CanIssue(c Class) bool {
	for _, x := range i.Classes {
		if x == c {
			return true
		}
	}
	return false
}
