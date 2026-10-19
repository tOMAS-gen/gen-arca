// Módulo certificates: pedido, renovación y validación en memoria, y genarca.New sin carpeta.
//
//	go run ./certificates [-prod]
package main

import (
	"gen-arca-homologacion/internal/devkit"
	"gen-arca-homologacion/internal/scenario"
)

func main() { devkit.Main(scenario.Certificates) }
