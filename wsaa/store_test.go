package wsaa_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/wsaa"
	"github.com/tOMAS-gen/gen-arca/wsaa/storetest"
)

func TestMemoryStoreContrato(t *testing.T) {
	storetest.Run(t, func(t *testing.T) wsaa.Store { return wsaa.NewMemoryStore() })
}

func TestFileStoreContrato(t *testing.T) {
	storetest.Run(t, func(t *testing.T) wsaa.Store { return wsaa.FileStore{Dir: t.TempDir()} })
}

func TestFileStoreLeeLegado(t *testing.T) {
	// Antes de la clave compuesta el archivo era ta-<servicio>.json. Si no hay archivo
	// nuevo, se lee el viejo: así una actualización no pide un ticket que WSAA rechazaría
	// con alreadyAuthenticated.
	dir := t.TempDir()
	old := arca.Ticket{Service: "wsfe", Token: "legado", Sign: "s", ExpirationTime: time.Now().Add(time.Hour).Round(time.Second)}
	b, _ := json.Marshal(old)
	if err := os.WriteFile(filepath.Join(dir, "ta-wsfe.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	s := wsaa.FileStore{Dir: dir, ReadLegacy: true}
	k := wsaa.Key{CUIT: 20000000516, Env: arca.Testing, Service: "wsfe"}
	got, err := s.Load(context.Background(), k)
	if err != nil || got == nil || got.Token != "legado" || got.CUIT != k.CUIT || got.Env != k.Env {
		t.Fatalf("Load legado = %+v, %v", got, err)
	}
	// Al guardar se escribe el nombre nuevo y el nuevo manda.
	if err := s.Save(context.Background(), k, &arca.Ticket{Service: "wsfe", Token: "nuevo", ExpirationTime: old.ExpirationTime}); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Load(context.Background(), k); got == nil || got.Token != "nuevo" {
		t.Fatalf("después de Save: %+v", got)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "ta-*.json"))
	if len(files) != 2 {
		t.Errorf("archivos: %v", files)
	}
	if st, err := os.Stat(filepath.Join(dir, "ta-20000000516-testing-wsfe.json")); err != nil || st.Mode().Perm() != 0o600 {
		t.Errorf("archivo nuevo: %v %v", st, err)
	}
}

func TestFileStoreCorrupto(t *testing.T) {
	dir := t.TempDir()
	k := wsaa.Key{CUIT: 20000000516, Env: arca.Testing, Service: "wsfe"}
	path := filepath.Join(dir, "ta-20000000516-testing-wsfe.json")
	os.WriteFile(path, []byte("{no es json"), 0o600)
	got, err := wsaa.FileStore{Dir: dir}.Load(context.Background(), k)
	if got != nil || err != nil {
		t.Fatalf("Load corrupto = %+v, %v; quiero nil, nil", got, err)
	}
	if _, err := os.Stat(path + ".corrupt"); err != nil {
		t.Errorf("el archivo roto debería quedar aparte como .corrupt: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("el archivo roto no debería seguir en su lugar: %v", err)
	}
}

func TestFileStoreLockViejo(t *testing.T) {
	// Un lock que quedó de un proceso muerto (más de 2 minutos) se descarta.
	dir := t.TempDir()
	k := wsaa.Key{CUIT: 20000000516, Env: arca.Testing, Service: "wsfe"}
	lock := filepath.Join(dir, "ta-20000000516-testing-wsfe.lock")
	os.WriteFile(lock, nil, 0o600)
	old := time.Now().Add(-3 * time.Minute)
	os.Chtimes(lock, old, old)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	unlock, err := wsaa.FileStore{Dir: dir}.Lock(ctx, k)
	if err != nil {
		t.Fatalf("lock viejo debería descartarse: %v", err)
	}
	unlock()
	if _, err := os.Stat(lock); !os.IsNotExist(err) {
		t.Errorf("unlock debería borrar el archivo: %v", err)
	}
}

func TestFileStoreLegadoSoloConReadLegacy(t *testing.T) {
	// El archivo viejo no dice de qué certificado es: en una carpeta compartida por varias
	// CUIT no se puede leer (daría el ticket de otro). Solo cert.Dir (un certificado por
	// carpeta) activa ReadLegacy.
	dir := t.TempDir()
	b, _ := json.Marshal(arca.Ticket{Service: "wsfe", Token: "de-otro", ExpirationTime: time.Now().Add(time.Hour)})
	os.WriteFile(filepath.Join(dir, "ta-wsfe.json"), b, 0o600)
	k := wsaa.Key{CUIT: 27000000016, Env: arca.Testing, Service: "wsfe"}
	if got, err := (wsaa.FileStore{Dir: dir}).Load(context.Background(), k); got != nil || err != nil {
		t.Fatalf("sin ReadLegacy no debe leer el archivo viejo: %+v %v", got, err)
	}
	if got, _ := (wsaa.FileStore{Dir: dir, ReadLegacy: true}).Load(context.Background(), k); got == nil || got.Token != "de-otro" {
		t.Fatalf("con ReadLegacy: %+v", got)
	}
}
