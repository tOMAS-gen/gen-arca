// Visor del historial de homologacion/history.
//
//	go run ./hist                                    # lista función/clave, corridas y último estado
//	go run ./hist a4.GetPersona/20002460123          # última respuesta + cambios vs la anterior
//	go run ./hist -raw a4.GetPersona/20002460123     # XML SOAP crudo de la última corrida
//	go run ./hist -prod ...
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tOMAS-gen/gen-arca/homologacion/internal/devkit"
)

func main() {
	raw := flag.Bool("raw", false, "mostrar el XML SOAP crudo")
	k := devkit.Setup()
	var err error
	if len(k.Args) == 0 {
		err = list(k)
	} else {
		err = show(k, k.Args[0], *raw)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func list(k *devkit.Kit) error {
	base := filepath.Join(k.Root, "history", k.EnvName())
	dirs, _ := filepath.Glob(filepath.Join(base, "*", "*"))
	if len(dirs) == 0 {
		fmt.Println("historial vacío:", base)
		return nil
	}
	for _, d := range dirs {
		files, _ := devkit.Entries(d)
		if len(files) == 0 {
			continue
		}
		last, err := devkit.Load(files[len(files)-1])
		if err != nil {
			return err
		}
		state := "ok"
		if last.Error != "" {
			state = "error"
		}
		rel, _ := filepath.Rel(base, d)
		fmt.Printf("%-50s %3d corridas  última %s  %s\n", rel, len(files), last.Time.Local().Format("2006-01-02 15:04"), state)
	}
	return nil
}

func show(k *devkit.Kit, ref string, raw bool) error {
	name, key, _ := strings.Cut(ref, "/")
	files, _ := devkit.Entries(k.HistoryDir(name, key))
	if len(files) == 0 {
		return fmt.Errorf("sin historial para %s", ref)
	}
	last, err := devkit.Load(files[len(files)-1])
	if err != nil {
		return err
	}
	fmt.Printf("%s · %s · %dms · %s\n", ref, last.Time.Local().Format("2006-01-02 15:04:05"), last.DurationMS, files[len(files)-1])
	if raw {
		for _, ex := range last.HTTP {
			fmt.Printf("\n→ POST %s\n%s\n\n← %d\n%s\n", ex.URL, ex.Request, ex.Status, ex.Response)
		}
		return nil
	}
	if last.Error != "" {
		fmt.Println("error:", last.Error)
	} else {
		b, _ := json.MarshalIndent(last.Output, "", "  ")
		fmt.Println(string(b))
	}
	if len(files) < 2 {
		fmt.Println("\n(primera corrida, nada para comparar)")
		return nil
	}
	prev, err := devkit.Load(files[len(files)-2])
	if err != nil {
		return err
	}
	diff := devkit.Diff(prev, last)
	fmt.Printf("\nvs %s: ", prev.Time.Local().Format("2006-01-02 15:04:05"))
	if len(diff) == 0 {
		fmt.Println("sin cambios")
		return nil
	}
	fmt.Printf("%d cambios\n", len(diff))
	for _, l := range diff {
		fmt.Println("  " + l)
	}
	return nil
}
