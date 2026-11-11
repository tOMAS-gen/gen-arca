package wsaa_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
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
	st, err := os.Stat(filepath.Join(dir, "ta-20000000516-testing-wsfe.json"))
	if err != nil {
		t.Fatalf("archivo nuevo: %v", err)
	}
	// Windows no informa los permisos Unix: ahí se saltea solo esta aserción.
	if runtime.GOOS != "windows" && st.Mode().Perm() != 0o600 {
		t.Errorf("archivo nuevo: permisos %v, quiero 0600", st.Mode().Perm())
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

func lockKey() (wsaa.Key, string) {
	return wsaa.Key{CUIT: 20000000516, Env: arca.Testing, Service: "wsfe"}, "ta-20000000516-testing-wsfe.lock"
}

func TestFileStoreLockViejoUnSoloGanador(t *testing.T) {
	// Dos procesos ven el mismo lock viejo: solo uno puede quedarse con él.
	dir := t.TempDir()
	k, name := lockKey()
	lock := filepath.Join(dir, name)
	os.WriteFile(lock, []byte("proceso-muerto"), 0o600)
	old := time.Now().Add(-3 * time.Minute)
	os.Chtimes(lock, old, old)
	got := make(chan func(), 2)
	for i := 0; i < 2; i++ {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
			defer cancel()
			if unlock, err := (wsaa.FileStore{Dir: dir}).Lock(ctx, k); err == nil {
				got <- unlock
			} else {
				got <- nil
			}
		}()
	}
	wins := 0
	var unlocks []func()
	for i := 0; i < 2; i++ {
		if u := <-got; u != nil {
			wins++
			unlocks = append(unlocks, u)
		}
	}
	for _, u := range unlocks {
		u()
	}
	if wins != 1 {
		t.Fatalf("lo tomaron %d procesos, quiero 1", wins)
	}
}

func TestFileStoreUnlockNoBorraAjeno(t *testing.T) {
	dir := t.TempDir()
	k, name := lockKey()
	unlock, err := wsaa.FileStore{Dir: dir}.Lock(context.Background(), k)
	if err != nil {
		t.Fatal(err)
	}
	// Mientras tanto otro proceso lo dio por viejo y lo tomó.
	os.WriteFile(filepath.Join(dir, name), []byte("de-otro"), 0o600)
	unlock()
	if b, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(b) != "de-otro" {
		t.Fatalf("unlock borró o tocó un lock ajeno: %q %v", b, err)
	}
}

func TestFileStoreLockSeRenueva(t *testing.T) {
	// Un login lento no hace que el lock parezca viejo: se renueva mientras se tiene.
	defer wsaa.SetStaleLock(200 * time.Millisecond)()
	dir := t.TempDir()
	k, _ := lockKey()
	unlock, err := wsaa.FileStore{Dir: dir}.Lock(context.Background(), k)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	time.Sleep(500 * time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if u, err := (wsaa.FileStore{Dir: dir}).Lock(ctx, k); err == nil {
		u()
		t.Fatal("el lock en uso se tomó como viejo")
	}
}
