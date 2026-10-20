package cert

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/wsaa"
)

// Dir es una carpeta con las credenciales de un ambiente (usar una por ambiente,
// ej. .arca/testing y .arca/production):
//
//	key.pem        clave privada (0600). Se crea una vez y se reutiliza al renovar.
//	csr.pem        último pedido de certificado generado.
//	cert.pem       certificado vigente emitido por ARCA.
//	cert.prev.pem  certificado anterior, guardado al importar uno nuevo.
//	ta/            tickets de acceso de WSAA (wsaa.FileStore, ta-<cuit>-<ambiente>-<servicio>.json).
//
// Nada de esto debe ir a git.
type Dir string

func (d Dir) path(name string) string { return filepath.Join(string(d), name) }

// KeyPath, CSRPath y CertPath devuelven la ruta de cada archivo.
func (d Dir) KeyPath() string  { return d.path("key.pem") }
func (d Dir) CSRPath() string  { return d.path("csr.pem") }
func (d Dir) CertPath() string { return d.path("cert.pem") }

// TicketStore devuelve el Store de tickets WSAA de este ambiente.
func (d Dir) TicketStore() wsaa.FileStore {
	return wsaa.FileStore{Dir: d.path("ta"), ReadLegacy: true} // un certificado por carpeta
}

// Init prepara un pedido de certificado: genera key.pem si no existe (nunca la pisa)
// y escribe csr.pem. Devuelve el CSR para pegar en el portal y si la clave es nueva.
// Para renovar un certificado alcanza con volver a llamar a Init.
func (d Dir) Init(s Subject) (csr []byte, newKey bool, err error) {
	if err := s.validate(); err != nil {
		return nil, false, err
	}
	if err := os.MkdirAll(string(d), 0o700); err != nil {
		return nil, false, err
	}
	key, err := os.ReadFile(d.KeyPath())
	if errors.Is(err, fs.ErrNotExist) {
		if key, err = GenerateKey(); err != nil {
			return nil, false, err
		}
		if err := writeFile(d.KeyPath(), key, false); err != nil {
			return nil, false, err
		}
		newKey = true
	} else if err != nil {
		return nil, false, err
	}
	if csr, err = CreateCSR(key, s); err != nil {
		return nil, false, err
	}
	if err := writeFile(d.CSRPath(), csr, true); err != nil {
		return nil, false, err
	}
	return csr, newKey, nil
}

// Import valida el certificado emitido por ARCA (PEM o DER) contra key.pem y lo guarda
// como cert.pem. Rechaza certificados vencidos o de otra clave.
func (d Dir) Import(certData []byte) (*Info, error) {
	key, err := os.ReadFile(d.KeyPath())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("cert: no existe %s: generar primero el pedido (Init)", d.KeyPath())
	} else if err != nil {
		return nil, err
	}
	info, err := Verify(certData, key)
	if err != nil {
		return nil, err
	}
	if info.Expired(time.Now()) {
		return nil, fmt.Errorf("cert: el certificado venció el %s", info.NotAfter.Format(time.DateOnly))
	}
	certPEM, err := ToPEM(certData)
	if err != nil {
		return nil, err
	}
	if old, err := os.ReadFile(d.CertPath()); err == nil {
		if err := writeFile(d.path("cert.prev.pem"), old, true); err != nil {
			return nil, err
		}
	}
	if err := writeFile(d.CertPath(), certPEM, true); err != nil {
		return nil, err
	}
	return info, nil
}

// ImportKey instala una clave privada existente (ej. de un certificado sacado antes
// con openssl). Si ya hay una clave distinta, falla en vez de pisarla.
func (d Dir) ImportKey(keyPEM []byte) error {
	if _, err := ParseKey(keyPEM); err != nil {
		return err
	}
	if cur, err := os.ReadFile(d.KeyPath()); err == nil {
		if bytes.Equal(bytes.TrimSpace(cur), bytes.TrimSpace(keyPEM)) {
			return nil
		}
		return fmt.Errorf("cert: ya existe otra clave en %s; moverla antes de importar", d.KeyPath())
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(string(d), 0o700); err != nil {
		return err
	}
	return writeFile(d.KeyPath(), keyPEM, false)
}

// Expiration devuelve la fecha de validez del certificado instalado (cert.pem).
func (d Dir) Expiration() (time.Time, error) {
	b, err := os.ReadFile(d.CertPath())
	if err != nil {
		return time.Time{}, fmt.Errorf("cert: %w", err)
	}
	return Expiration(b)
}

// Credentials es lo necesario para autenticarse en WSAA.
type Credentials struct {
	CertPEM []byte
	KeyPEM  []byte
	Info    *Info
}

// Load lee y valida cert.pem y key.pem.
func (d Dir) Load() (*Credentials, error) {
	key, err := os.ReadFile(d.KeyPath())
	if err != nil {
		return nil, fmt.Errorf("cert: %w", err)
	}
	certPEM, err := os.ReadFile(d.CertPath())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("cert: falta %s: importar el certificado emitido por ARCA", d.CertPath())
	} else if err != nil {
		return nil, err
	}
	info, err := Verify(certPEM, key)
	if err != nil {
		return nil, err
	}
	return &Credentials{CertPEM: certPEM, KeyPEM: key, Info: info}, nil
}

// WSAAConfig arma la configuración de WSAA con las credenciales y el Store de tickets de este Dir.
func (d Dir) WSAAConfig(env arca.Environment) (wsaa.Config, error) {
	c, err := d.Load()
	if err != nil {
		return wsaa.Config{}, err
	}
	return wsaa.Config{Env: env, CertPEM: c.CertPEM, KeyPEM: c.KeyPEM, Store: d.TicketStore()}, nil
}

// State es la etapa en la que están las credenciales de un Dir.
type State int

const (
	// Empty: no hay clave ni pedido. Siguiente paso: Init.
	Empty State = iota
	// Pending: hay clave y CSR pero no certificado. Siguiente paso: portal + Import.
	Pending
	// Ready: certificado vigente.
	Ready
	// Expired: el certificado venció. Siguiente paso: Init (renovar) + portal + Import.
	Expired
)

func (s State) String() string {
	return [...]string{"sin credenciales", "pendiente de certificado", "listo", "vencido"}[s]
}

// Status informa la etapa actual y, si hay certificado, sus datos.
func (d Dir) Status(now time.Time) (State, *Info, error) {
	if _, err := os.Stat(d.KeyPath()); errors.Is(err, fs.ErrNotExist) {
		return Empty, nil, nil
	}
	if _, err := os.Stat(d.CertPath()); errors.Is(err, fs.ErrNotExist) {
		return Pending, nil, nil
	}
	c, err := d.Load()
	if err != nil {
		return Empty, nil, err
	}
	if c.Info.Expired(now) {
		return Expired, c.Info, nil
	}
	return Ready, c.Info, nil
}

// writeFile escribe de forma atómica con permisos 0600. Si overwrite es false y el archivo existe, falla.
func writeFile(name string, data []byte, overwrite bool) error {
	if !overwrite {
		f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return err
		}
		if _, err := f.Write(data); err != nil {
			f.Close()
			return err
		}
		return f.Close()
	}
	tmp := name + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, name)
}
