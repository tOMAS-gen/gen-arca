// Corre todos los escenarios de consulta en orden. No emite comprobantes: para eso
// está ./invoices.
//
//	go run ./all [-prod] [-set muestra|fisicas|cuiles|juridicas|todas] [-pos 1] [CUIT ...]
package main

import (
	"github.com/tOMAS-gen/gen-arca/homologacion/internal/devkit"
	"github.com/tOMAS-gen/gen-arca/homologacion/internal/scenario"
)

func main() {
	devkit.Main(scenario.Dummy, scenario.Cert, scenario.Certificates, scenario.A4, scenario.Constancia, scenario.A13, scenario.Customers, scenario.Wsfe)
}
