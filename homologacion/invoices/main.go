// Módulo Invoices: emisor, próximo número, vista previa, emisión, consulta y anulación
// de comprobantes reales en homologación.
//
//	go run ./invoices [-prod] [-pos 1] [-issuer C|RI]
package main

import (
	"gen-arca-homologacion/internal/devkit"
	"gen-arca-homologacion/internal/scenario"
)

func main() { devkit.Main(scenario.Invoices) }
