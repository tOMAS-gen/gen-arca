// Package customers identifica al cliente al que se le va a facturar: a partir de
// un DNI, CUIT o CUIL devuelve su nombre, domicilio y situación fiscal, listos para
// usar en un comprobante.
//
// Por dentro elige qué servicio de padrón de ARCA consultar (constancia de
// inscripción, alcance 4, alcance 13) y combina los resultados. Quien lo usa no
// necesita conocer esos servicios. Uso detallado en docs/customers.md.
package customers

import "fmt"

// Customer es un cliente listo para facturar.
type Customer struct {
	Name    string     `json:"name"` // nombre completo o razón social
	Kind    Kind       `json:"kind"`
	TaxID   TaxID      `json:"taxId"`
	Address Address    `json:"address"`
	Tax     TaxProfile `json:"tax"`
}

// Kind es el tipo de persona.
type Kind string

const (
	Person  Kind = "person"  // persona humana
	Company Kind = "company" // persona jurídica
)

// TaxID identifica al cliente en el comprobante.
type TaxID struct {
	Type   IDType `json:"type"`
	Number int64  `json:"number"` // 0 si Type es None
}

// IDType es el tipo de documento del cliente.
type IDType string

const (
	CUIT IDType = "CUIT"
	CUIL IDType = "CUIL"
	CDI  IDType = "CDI"
	DNI  IDType = "DNI"
	None IDType = "NONE" // consumidor final sin identificar
)

// DocType es el código de tipo de documento que pide ARCA en el comprobante (DocTipo).
func (t TaxID) DocType() int {
	switch t.Type {
	case CUIT:
		return 80
	case CUIL:
		return 86
	case CDI:
		return 87
	case DNI:
		return 96
	}
	return 99
}

func (t TaxID) String() string {
	if t.Type == None {
		return "sin identificar"
	}
	return fmt.Sprintf("%s %d", t.Type, t.Number)
}

// Address es el domicilio fiscal.
type Address struct {
	Street     string `json:"street"` // calle y número
	City       string `json:"city,omitempty"`
	Province   string `json:"province,omitempty"`
	ProvinceID int    `json:"provinceId"`
	PostalCode string `json:"postalCode,omitempty"`
}

// TaxProfile es la situación fiscal del cliente.
type TaxProfile struct {
	Category Category `json:"category"`
	// Active indica que la clave (CUIT/CUIL) está activa en ARCA.
	Active bool `json:"active"`
}

// AsFinalConsumer devuelve una copia del cliente con la condición Consumidor Final y el
// mismo documento (CUIT, CUIL o DNI), nombre y domicilio. Sirve para emitirle una factura
// B «como consumidor final» a quien por su condición recibiría A (responsable inscripto
// o monotributista): al receptor no le sirve como crédito fiscal y la operación queda
// registrada como venta a consumidor final.
func (c Customer) AsFinalConsumer() Customer {
	c.Tax.Category = FinalConsumer
	return c
}

// NewFinalConsumer arma un cliente consumidor final sin consultar a ARCA. Con dni 0
// queda sin identificar (permitido en facturas B por debajo del monto que fija ARCA).
func NewFinalConsumer(dni int64, name string) Customer {
	c := Customer{Name: name, Kind: Person, TaxID: TaxID{Type: None}, Tax: TaxProfile{Category: FinalConsumer, Active: true}}
	if dni > 0 {
		c.TaxID = TaxID{Type: DNI, Number: dni}
	}
	return c
}
