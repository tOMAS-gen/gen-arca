// Padrón A13: GetPersonaV2 por CUIT y búsqueda de claves por DNI.
//
//	go run ./a13 [-prod] [-set muestra|fisicas|cuiles|juridicas|todas] [CUIT ...]
package main

import (
	"gen-arca-homologacion/internal/devkit"
	"gen-arca-homologacion/internal/scenario"
)

func main() { devkit.Main(scenario.A13) }
