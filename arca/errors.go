package arca

import (
	"fmt"
	"strconv"
)

// Version es la versión de la librería; viaja en el User-Agent de cada pedido a ARCA.
const Version = "0.1.0"

// UserAgent es el User-Agent de los pedidos HTTP a ARCA.
const UserAgent = "gen-arca/" + Version

// Fault es un SOAP Fault devuelto por un servicio de ARCA: el pedido llegó y el
// servicio lo rechazó (ticket inválido, SOAPAction desconocido, persona inexistente en el
// padrón…). Cada conector documenta los faults que conoce. Se reconoce con errors.As.
type Fault struct {
	// Code es el faultcode, ej. "soap:Server" o "ns1:coe.alreadyAuthenticated".
	Code string
	// Message es el faultstring.
	Message string
	// Detail es el contenido del elemento detail, si el servicio lo envía (XML crudo).
	Detail string
}

func (f *Fault) Error() string { return "soap fault " + f.Code + ": " + f.Message }

// TransportError: no se obtuvo una respuesta SOAP válida. Cubre errores de red y
// timeouts (Status 0), respuestas HTTP sin SOAP (página HTML de error o mantenimiento) y
// HTTP distinto de 200 sin Fault. Temporary dice si vale la pena reintentar.
type TransportError struct {
	URL string
	// Status es el código HTTP; 0 si no hubo respuesta.
	Status int
	// Body es un fragmento de la respuesta cuando no era SOAP (hasta 300 caracteres).
	Body string
	// Temporary: red caída, timeout del cliente HTTP, HTTP 5xx o 429. No lo es un
	// contexto cancelado ni un 4xx.
	Temporary bool
	// Err es el error de origen (red, lectura, XML); se expone con Unwrap, así
	// errors.Is(err, context.DeadlineExceeded) sigue funcionando.
	Err error
}

func (e *TransportError) Error() string {
	switch {
	case e.Status == 0 && e.Err != nil:
		return "soap: " + e.Err.Error()
	case e.Body != "":
		return "soap: HTTP " + strconv.Itoa(e.Status) + " sin respuesta SOAP: " + e.Body
	case e.Err != nil:
		return fmt.Sprintf("soap: HTTP %d: %v", e.Status, e.Err)
	}
	return "soap: HTTP " + strconv.Itoa(e.Status)
}

func (e *TransportError) Unwrap() error { return e.Err }
