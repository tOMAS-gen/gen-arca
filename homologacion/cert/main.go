// Certificado local + ticket WSAA por servicio.
//
//	go run ./cert [-prod] [-set muestra|fisicas|cuiles|juridicas|todas] [CUIT ...]
package main

import (
	"github.com/tOMAS-gen/gen-arca/homologacion/internal/devkit"
	"github.com/tOMAS-gen/gen-arca/homologacion/internal/scenario"
)

func main() { devkit.Main(scenario.Cert) }
