// Módulo certificates: pedido, renovación y validación en memoria, y genarca.New sin carpeta.
//
//	go run ./certificates [-prod]
package main

import (
	"github.com/tOMAS-gen/gen-arca/homologacion/internal/devkit"
	"github.com/tOMAS-gen/gen-arca/homologacion/internal/scenario"
)

func main() { devkit.Main(scenario.Certificates) }
