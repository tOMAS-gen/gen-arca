// Constancia GetPersona por CUIT y GetPersonaList con todas.
//
//	go run ./constancia [-prod] [-set muestra|fisicas|cuiles|juridicas|todas] [CUIT ...]
package main

import (
	"gen-arca-homologacion/internal/devkit"
	"gen-arca-homologacion/internal/scenario"
)

func main() { devkit.Main(scenario.Constancia) }
