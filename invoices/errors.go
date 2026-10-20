package invoices

import (
	"errors"
	"fmt"
	"strings"

	"github.com/tOMAS-gen/gen-arca/customers"
	"github.com/tOMAS-gen/gen-arca/wsfe"
)

// ErrNotFound: ARCA no tiene el comprobante consultado.
var ErrNotFound = errors.New("invoices: comprobante no encontrado en ARCA")

// ValidationError: el comprobante no se puede emitir tal como está. Problems lista los
// motivos (lo que ARCA rechazaría o lo que falta). No se llamó a ARCA.
type ValidationError struct {
	Problems []string
}

func (e *ValidationError) Error() string {
	return "invoices: " + strings.Join(e.Problems, "; ")
}

// RejectedError: ARCA rechazó el comprobante. Errors son los errores del pedido (código y
// texto de ARCA) y Observations los motivos del rechazo del comprobante. Events son los
// avisos que ARCA adjuntó a la respuesta.
type RejectedError struct {
	Ref          Ref
	Errors       []wsfe.Message
	Observations []wsfe.Message
	Events       []wsfe.Message
}

func (e *RejectedError) Error() string {
	var parts []string
	for _, m := range append(append([]wsfe.Message{}, e.Errors...), e.Observations...) {
		parts = append(parts, fmt.Sprintf("%d: %s", m.Code, m.Msg))
	}
	return fmt.Sprintf("invoices: ARCA rechazó %s: %s", e.Ref, strings.Join(parts, "; "))
}

// Has indica si el rechazo incluye el código dado.
func (e *RejectedError) Has(code int) bool {
	for _, m := range e.Errors {
		if m.Code == code {
			return true
		}
	}
	for _, m := range e.Observations {
		if m.Code == code {
			return true
		}
	}
	return false
}

// ErrNumberTaken: el número del comprobante sin confirmar lo ocupa otro comprobante
// (distinto receptor, total o concepto): el pedido no entró y se puede volver a emitir.
var ErrNumberTaken = errors.New("invoices: el número lo ocupa otro comprobante")

// UnconfirmedError: se envió el pedido a ARCA pero no llegó la respuesta (red, timeout,
// error interno de ARCA) y no se pudo saber qué pasó con él. Guarda lo necesario para
// averiguarlo después con Resolve, incluso desde otro proceso (es serializable).
//
// Checked true: se consultó ARCA (varias veces) y no tiene el comprobante: casi seguro no
// se procesó y se puede volver a emitir; antes conviene un último Resolve. Checked
// false: tampoco se pudo consultar; no reintentar Issue hasta resolverlo.
type UnconfirmedError struct {
	Ref      Ref             `json:"ref"`
	Customer customers.TaxID `json:"customer"`
	Total    float64         `json:"total"`
	Concept  Concept         `json:"concept"`
	Checked  bool            `json:"checked"`
	Err      error           `json:"-"`
}

func (e *UnconfirmedError) Error() string {
	if e.Checked {
		return fmt.Sprintf("invoices: no se pudo confirmar la emisión de %s y ARCA no la tiene: se puede volver a emitir (causa: %v)", e.Ref, e.Err)
	}
	return fmt.Sprintf("invoices: no se pudo confirmar la emisión de %s ni consultarla: resolver con Resolve antes de reintentar (causa: %v)", e.Ref, e.Err)
}

func (e *UnconfirmedError) Unwrap() error { return e.Err }
