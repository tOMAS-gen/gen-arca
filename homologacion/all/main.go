// Corre todos los escenarios en orden.
//
//	go run ./all [-prod] [-set muestra|fisicas|cuiles|juridicas|todas] [-pos 1] [-issuer C|RI] [CUIT ...]
package main

import (
	"gen-arca-homologacion/internal/devkit"
	"gen-arca-homologacion/internal/scenario"
)

func main() {
	devkit.Main(scenario.Dummy, scenario.Cert, scenario.Certificates, scenario.A4, scenario.Constancia, scenario.A13, scenario.Customers, scenario.Wsfe, scenario.Invoices)
}
