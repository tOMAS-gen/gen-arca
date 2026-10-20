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
// (distinto receptor, total, concepto o fecha). Se recibe como *NumberTakenError.
var ErrNumberTaken = errors.New("invoices: el número lo ocupa otro comprobante")

// NumberTakenError: el número lo ocupa un comprobante con otros datos. Found es lo que
// ARCA tiene en ese número, para que una persona confirme que no es el nuestro (un dato
// mal guardado del lado del sistema también da esta diferencia) antes de reemitir.
type NumberTakenError struct {
	Ref   Ref
	Found *Issued
}

func (e *NumberTakenError) Error() string {
	if e.Found == nil {
		return fmt.Sprintf("invoices: %s lo ocupa otro comprobante", e.Ref)
	}
	return fmt.Sprintf("invoices: %s lo ocupa otro comprobante (receptor %s, total %.2f, CAE %s): confirmar que no es el emitido antes de reemitir",
		e.Ref, e.Found.Customer, e.Found.Totals.Total, e.Found.CAE)
}

// Is hace que errors.Is(err, ErrNumberTaken) sea verdadero.
func (e *NumberTakenError) Is(target error) bool { return target == ErrNumberTaken }

// UnconfirmedError: se envió el pedido a ARCA pero no llegó la respuesta (red, timeout,
// error interno de ARCA) y no se pudo saber qué pasó con él. Guarda lo necesario para
// averiguarlo después con Resolve, incluso desde otro proceso (es serializable).
//
// Checked true: se consultó ARCA (varias veces) y no tiene el comprobante todavía.
// Checked false: tampoco se pudo consultar. En los dos casos, NO volver a llamar a Issue
// (podría duplicar si el pedido entra tarde): averiguar con Resolve, y para reemitir usar
// Retry, que usa el mismo número.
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
		return fmt.Sprintf("invoices: no se pudo confirmar la emisión de %s y ARCA no la tiene todavía: averiguar con Resolve, y reemitir solo con Retry (mismo número) (causa: %v)", e.Ref, e.Err)
	}
	return fmt.Sprintf("invoices: no se pudo confirmar la emisión de %s ni consultarla: averiguar con Resolve, y reemitir solo con Retry (mismo número) (causa: %v)", e.Ref, e.Err)
}

// validate rechaza un UnconfirmedError incompleto (por ejemplo un JSON guardado a mano):
// con datos de menos, una factura que sí se emitió parecería de otro.
func (e *UnconfirmedError) validate() error {
	var problems []string
	if typeCode(e.Ref.Class, e.Ref.Kind) == 0 {
		problems = append(problems, fmt.Sprintf("clase %q o tipo %d inválidos", e.Ref.Class, e.Ref.Kind))
	}
	if e.Ref.PointOfSale <= 0 || e.Ref.Number <= 0 {
		problems = append(problems, "faltan punto de venta o número")
	}
	if e.Total <= 0 {
		problems = append(problems, "falta el total")
	}
	if e.Customer.Type == "" {
		problems = append(problems, "falta el receptor (customer)")
	}
	if _, ok := conceptNames[e.Concept]; !ok {
		problems = append(problems, fmt.Sprintf("concepto inválido %d", e.Concept))
	}
	if len(problems) > 0 {
		return &ValidationError{Problems: append([]string{"emisión sin confirmar incompleta"}, problems...)}
	}
	return nil
}

func (e *UnconfirmedError) Unwrap() error { return e.Err }
