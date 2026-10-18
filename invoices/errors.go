package invoices

import (
	"errors"
	"fmt"
	"strings"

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
// texto de ARCA) y Observations los motivos del rechazo del comprobante.
type RejectedError struct {
	Ref          Ref
	Errors       []wsfe.Message
	Observations []wsfe.Message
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
