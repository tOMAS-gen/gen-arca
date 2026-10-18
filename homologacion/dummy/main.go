// Estado de los servicios de padrón (sin certificado).
//
//	go run ./dummy [-prod] [-set muestra|fisicas|cuiles|juridicas|todas] [CUIT ...]
package main

import (
	"gen-arca-homologacion/internal/devkit"
	"gen-arca-homologacion/internal/scenario"
)

func main() { devkit.Main(scenario.Dummy) }
