package wsaa

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	arca "github.com/tOMAS-gen/gen-arca"
)

// MemoryStore guarda tickets en memoria del proceso.
type MemoryStore struct {
	mu sync.RWMutex
	m  map[string]*arca.Ticket
}

// NewMemoryStore crea un Store en memoria.
func NewMemoryStore() *MemoryStore { return &MemoryStore{m: map[string]*arca.Ticket{}} }

func (s *MemoryStore) Load(_ context.Context, service string) (*arca.Ticket, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.m[service], nil
}

func (s *MemoryStore) Save(_ context.Context, t *arca.Ticket) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[t.Service] = t
	return nil
}

// FileStore guarda un JSON por servicio en Dir (permisos 0600): el token es una credencial.
type FileStore struct{ Dir string }

func (s FileStore) path(service string) string {
	return filepath.Join(s.Dir, "ta-"+filepath.Base(service)+".json")
}

func (s FileStore) Load(_ context.Context, service string) (*arca.Ticket, error) {
	b, err := os.ReadFile(s.path(service))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var t arca.Ticket
	if err := json.Unmarshal(b, &t); err != nil {
		return nil, nil // archivo corrupto: se pide uno nuevo
	}
	return &t, nil
}

func (s FileStore) Save(_ context.Context, t *arca.Ticket) error {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(t)
	if err != nil {
		return err
	}
	tmp := s.path(t.Service) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path(t.Service))
}
