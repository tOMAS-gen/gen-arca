// Conector wsfe: estado, tablas de códigos, puntos de venta y último autorizado (no emite).
//
//	go run ./wsfe [-prod] [-pos 1]
package main

import (
	"github.com/tOMAS-gen/gen-arca/homologacion/internal/devkit"
	"github.com/tOMAS-gen/gen-arca/homologacion/internal/scenario"
)

func main() { devkit.Main(scenario.Wsfe) }
