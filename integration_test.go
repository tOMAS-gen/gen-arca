//go:build integration

package arca_test

// Tests contra el ambiente de homologación real de ARCA.
//
//	go test -tags integration .                         # solo dummy (sin credenciales)
//	arca cert init ... && arca cert import              # credenciales en .arca/testing
//	go test -tags integration .                         # + consultas autenticadas
//	ARCA_DIR=/otra/carpeta go test -tags integration .

import (
	"context"
	"os"
	"testing"
	"time"

	arca "github.com/tOMAS-gen/gen-arca"
	"github.com/tOMAS-gen/gen-arca/cert"
	"github.com/tOMAS-gen/gen-arca/padron/a4"
	"github.com/tOMAS-gen/gen-arca/padron/constancia"
	"github.com/tOMAS-gen/gen-arca/wsaa"
)

// CUIT de prueba publicada por ARCA (datos-prueba-padron-a4.txt).
const cuitPrueba = 20002307554

func ctx(t *testing.T) context.Context {
	c, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)
	return c
}

func TestIntegrationDummy(t *testing.T) {
	if r, err := a4.New(nil, a4.Config{}).Dummy(ctx(t)); err != nil || r.AppServer != "OK" {
		t.Errorf("a4 dummy: %+v %v", r, err)
	}
	if r, err := constancia.New(nil, constancia.Config{}).Dummy(ctx(t)); err != nil || r.AppServer != "OK" {
		t.Errorf("constancia dummy: %+v %v", r, err)
	}
}

// auth usa las credenciales de ARCA_DIR (default .arca/testing, las mismas del comando
// arca), compartiendo el caché de tickets para no chocar con coe.alreadyAuthenticated.
func auth(t *testing.T) (*wsaa.Client, int64) {
	dir := os.Getenv("ARCA_DIR")
	if dir == "" {
		dir = ".arca/testing"
	}
	d := cert.Dir(dir)
	if st, _, err := d.Status(time.Now()); err != nil || st != cert.Ready {
		t.Skipf("sin certificado listo en %s (%v %v): arca cert init / import", dir, st, err)
	}
	cfg, err := d.WSAAConfig(arca.Testing)
	if err != nil {
		t.Fatal(err)
	}
	c, err := wsaa.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	creds, err := d.Load()
	if err != nil {
		t.Fatal(err)
	}
	return c, creds.Info.CUIT
}

func TestIntegrationA4(t *testing.T) {
	w, rep := auth(t)
	r, err := a4.New(w, a4.Config{CUITRepresentada: rep}).GetPersona(ctx(t), cuitPrueba)
	if err != nil {
		t.Fatal(err)
	}
	if r.Persona == nil || r.Persona.IDPersona != cuitPrueba {
		t.Fatalf("respuesta: %+v", r)
	}
}

func TestIntegrationConstancia(t *testing.T) {
	w, rep := auth(t)
	r, err := constancia.New(w, constancia.Config{CUITRepresentada: rep}).GetPersona(ctx(t), cuitPrueba)
	if err != nil {
		t.Fatal(err)
	}
	if r.DatosGenerales == nil && r.ErrorConstancia == nil {
		t.Fatalf("respuesta vacía: %+v", r)
	}
}
