// Padrón A4 GetPersona por CUIT. Sin argumentos usa -set (default muestra).
//
//	go run ./a4 [-prod] [-set muestra|fisicas|cuiles|juridicas|todas] [CUIT ...]
package main

import (
	"gen-arca-homologacion/internal/devkit"
	"gen-arca-homologacion/internal/scenario"
)

func main() { devkit.Main(scenario.A4) }
