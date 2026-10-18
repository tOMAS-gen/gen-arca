// Módulo Customers: identifica cada CUIT (y busca por DNI si A13 está autorizado).
//
//	go run ./customers [-prod] [-set muestra|fisicas|cuiles|juridicas|todas] [CUIT ...]
package main

import (
	"gen-arca-homologacion/internal/devkit"
	"gen-arca-homologacion/internal/scenario"
)

func main() { devkit.Main(scenario.Customers) }
