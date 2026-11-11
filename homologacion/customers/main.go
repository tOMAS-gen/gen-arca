// Módulo Customers: identifica cada CUIT (y busca por DNI si A13 está autorizado).
//
//	go run ./customers [-prod] [-set muestra|fisicas|cuiles|juridicas|todas] [CUIT ...]
package main

import (
	"github.com/tOMAS-gen/gen-arca/homologacion/internal/devkit"
	"github.com/tOMAS-gen/gen-arca/homologacion/internal/scenario"
)

func main() { devkit.Main(scenario.Customers) }
