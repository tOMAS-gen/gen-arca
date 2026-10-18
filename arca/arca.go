// Package arca contiene los tipos comunes para consumir los Web Services SOAP de
// ARCA (ex AFIP): ambientes, ticket de acceso, CUIT y fechas.
//
// Los clientes de cada servicio viven en subpaquetes:
//   - wsaa: autenticación (ticket de acceso firmado con certificado X.509).
//   - padron/a4: Consulta a Padrón Alcance 4 (ws_sr_padron_a4).
//   - padron/constancia: Constancia de Inscripción (ws_sr_constancia_inscripcion).
//   - padron/a13: Consulta a Padrón Alcance 13 (ws_sr_padron_a13), CUIT por documento.
//   - wsfe: Factura Electrónica (wsfev1), autorización de comprobantes por CAE.
//
// El paquete raíz genarca, customers e invoices son el adaptador de negocio sobre estos conectores.
package arca

import (
	"context"
	"time"
)

// Environment es el ambiente de ARCA contra el que se opera.
type Environment int

const (
	// Testing es el ambiente de homologación.
	Testing Environment = iota
	// Production es el ambiente productivo.
	Production
)

func (e Environment) String() string {
	if e == Production {
		return "production"
	}
	return "testing"
}

// Ticket es el Ticket de Acceso (TA) emitido por WSAA para un servicio.
// Vale 12 horas y debe reutilizarse mientras esté vigente.
type Ticket struct {
	Service        string
	Token          string
	Sign           string
	GenerationTime time.Time
	ExpirationTime time.Time
}

// Valid indica si el ticket sigue vigente en el instante t, con un margen de seguridad.
func (t *Ticket) Valid(now time.Time, margin time.Duration) bool {
	return t != nil && t.Token != "" && now.Add(margin).Before(t.ExpirationTime)
}

// TicketProvider entrega un ticket vigente para el servicio pedido (ej. "ws_sr_padron_a4").
// wsaa.Client lo implementa.
type TicketProvider interface {
	Ticket(ctx context.Context, service string) (*Ticket, error)
}
