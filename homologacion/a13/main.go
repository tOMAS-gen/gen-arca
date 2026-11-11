// Padrón A13: GetPersonaV2 por CUIT y búsqueda de claves por DNI.
//
//	go run ./a13 [-prod] [-set muestra|fisicas|cuiles|juridicas|todas] [CUIT ...]
package main

import (
	"github.com/tOMAS-gen/gen-arca/homologacion/internal/devkit"
	"github.com/tOMAS-gen/gen-arca/homologacion/internal/scenario"
)

func main() { devkit.Main(scenario.A13) }
