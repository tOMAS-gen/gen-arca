package wsaa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
)

// Key identifica un ticket: el certificado (por su CUIT), el ambiente y el servicio. Un
// Store compartido entre varios certificados o ambientes no mezcla tickets gracias a ella.
type Key struct {
	// CUIT es la del certificado con que se pidió el ticket (no la representada).
	CUIT    int64
	Env     arca.Environment
	Service string
}

// String es la clave como texto, lista para usar de clave primaria: "20436823658/testing/wsfe".
func (k Key) String() string { return fmt.Sprintf("%d/%s/%s", k.CUIT, k.Env, k.Service) }

// Store persiste tickets por clave. Load devuelve nil, nil si no hay ticket. Los tickets
// son credenciales: guardarlos protegidos. El contrato se verifica con wsaa/storetest.
type Store interface {
	Load(ctx context.Context, k Key) (*arca.Ticket, error)
	Save(ctx context.Context, k Key, t *arca.Ticket) error
}

// Locker lo implementa un Store que puede serializar el login entre procesos o
// instancias que lo comparten: mientras uno pide el ticket a WSAA, los demás esperan y
// después lo encuentran en el Store en vez de recibir coe.alreadyAuthenticated. Es
// opcional; Client lo usa si está.
type Locker interface {
	// Lock toma el lock de k y devuelve la función que lo libera. Espera hasta que se
	// libere o venza ctx.
	Lock(ctx context.Context, k Key) (unlock func(), err error)
}

// MemoryStore guarda tickets en memoria del proceso.
type MemoryStore struct {
	mu sync.RWMutex
	m  map[Key]*arca.Ticket
}

// NewMemoryStore crea un Store en memoria.
func NewMemoryStore() *MemoryStore { return &MemoryStore{m: map[Key]*arca.Ticket{}} }

func (s *MemoryStore) Load(_ context.Context, k Key) (*arca.Ticket, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.m[k], nil
}

func (s *MemoryStore) Save(_ context.Context, k Key, t *arca.Ticket) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[k] = t
	return nil
}

// FileStore guarda un JSON por clave en Dir (ta-<cuit>-<ambiente>-<servicio>.json,
// permisos 0600): el token es una credencial. Implementa Locker con un archivo .lock, así
// varios procesos (el comando arca y un servidor) pueden compartir la carpeta.
//
// Con ReadLegacy lee también el formato anterior (ta-<servicio>.json) si no existe el
// nuevo, para que una actualización no pida un ticket que WSAA rechazaría con
// alreadyAuthenticated. Ese archivo no dice de qué certificado es: activarlo solo si la
// carpeta es de un único certificado (lo hace cert.Dir.TicketStore).
type FileStore struct {
	Dir        string
	ReadLegacy bool
}

// staleLock es cuánto puede durar un lock antes de considerarlo de un proceso muerto
// (un LoginCms tarda segundos).
const staleLock = 2 * time.Minute

func (s FileStore) path(k Key) string {
	return filepath.Join(s.Dir, fmt.Sprintf("ta-%d-%s-%s.json", k.CUIT, k.Env, filepath.Base(k.Service)))
}

func (s FileStore) legacyPath(k Key) string {
	return filepath.Join(s.Dir, "ta-"+filepath.Base(k.Service)+".json")
}

func (s FileStore) Load(_ context.Context, k Key) (*arca.Ticket, error) {
	t, err := s.read(s.path(k))
	if err != nil || t != nil || !s.ReadLegacy {
		return t, err
	}
	if t, err = s.read(s.legacyPath(k)); err != nil || t == nil {
		return t, err
	}
	t.CUIT, t.Env = k.CUIT, k.Env
	return t, nil
}

// read lee un archivo de ticket. Si no existe, nil. Si está corrupto, lo aparta como
// .corrupt y devuelve nil: se pedirá uno nuevo.
func (s FileStore) read(path string) (*arca.Ticket, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var t arca.Ticket
	if err := json.Unmarshal(b, &t); err != nil {
		_ = os.Rename(path, path+".corrupt")
		return nil, nil
	}
	return &t, nil
}

func (s FileStore) Save(_ context.Context, k Key, t *arca.Ticket) error {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(t)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.Dir, "ta-*.tmp") // 0600, nombre único entre procesos
	if err != nil {
		return err
	}
	_, werr := tmp.Write(b)
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		os.Remove(tmp.Name())
		return werr
	}
	return os.Rename(tmp.Name(), s.path(k))
}

// Lock toma el lock de k creando ta-<cuit>-<ambiente>-<servicio>.lock en exclusiva (O_EXCL, portable). Un lock con
// más de staleLock de antigüedad se considera de un proceso muerto y se descarta.
func (s FileStore) Lock(ctx context.Context, k Key) (func(), error) {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return nil, err
	}
	path := strings.TrimSuffix(s.path(k), ".json") + ".lock"
	for {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			f.Close()
			return func() { os.Remove(path) }, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
		if st, serr := os.Stat(path); serr == nil && time.Since(st.ModTime()) > staleLock {
			os.Remove(path)
			continue
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("wsaa: esperando el lock de %s: %w", k, ctx.Err())
		case <-time.After(50 * time.Millisecond):
		}
	}
}
