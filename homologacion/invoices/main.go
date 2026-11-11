// Emite comprobantes de prueba con el módulo Invoices: la matriz de casos (facturas,
// notas, anulaciones y casos que deben fallar), los rechazos esperados de ARCA con el
// conector directo, la recuperación cuando se pierde la respuesta y, al final, una
// factura con fecha adelantada (que bloquea fechas anteriores en ese tipo hasta ese día).
//
//	go run ./invoices [-prod -yes-emit] [-pos 1] [-issuer C|RI]
package main

import (
	"github.com/tOMAS-gen/gen-arca/homologacion/internal/devkit"
	"github.com/tOMAS-gen/gen-arca/homologacion/internal/scenario"
)

func main() {
	devkit.Main(scenario.Invoices, scenario.WsfeRejections, scenario.Recovery, scenario.FutureDate)
}
