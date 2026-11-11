// Estado de los servicios de padrón (sin certificado).
//
//	go run ./dummy [-prod] [-set muestra|fisicas|cuiles|juridicas|todas] [CUIT ...]
package main

import (
	"github.com/tOMAS-gen/gen-arca/homologacion/internal/devkit"
	"github.com/tOMAS-gen/gen-arca/homologacion/internal/scenario"
)

func main() { devkit.Main(scenario.Dummy) }
