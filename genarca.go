// Package genarca es la puerta de entrada a la librería: con las credenciales de un
// ambiente arma la autenticación contra ARCA y expone los módulos de negocio.
//
//	g, err := genarca.New(genarca.Config{Credentials: ".arca/testing"})
//	c, err := g.Customers.Find(ctx, "20-12345678-9")
//
// Los módulos usan términos del negocio (cliente, factura, situación fiscal), no los
// de los web services de ARCA; esos quedan en los paquetes del conector (cert, wsaa,
// padron/...), que también se pueden usar directamente. Uso detallado en docs/genarca.md.
package genarca

import (
	"fmt"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/cert"
	"github.com/tOMAS-gen/gen-arca/customers"
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
	"github.com/tOMAS-gen/gen-arca/invoices"
	"github.com/tOMAS-gen/gen-arca/wsaa"
	"github.com/tOMAS-gen/gen-arca/wsfe"
)

// Config configura la librería.
type Config struct {
	// Credentials es la carpeta con el certificado del ambiente (ver cert.Dir),
	// ej. ".arca/testing" o ".arca/production".
	Credentials string
	// Certificate (PEM o DER) y PrivateKey (PEM) reemplazan a Credentials cuando el sistema guarda
	// las credenciales por su cuenta (ver el paquete certificates).
	Certificate, PrivateKey []byte
	// TicketStore guarda los tickets de WSAA cuando se usan Certificate y PrivateKey.
	// En homologación por defecto es en memoria; en producción es obligatorio pasar uno
	// persistente (wsaa.FileStore o uno propio, ver docs/wsaa.md): un ticket perdido en
	// un reinicio deja el servicio sin acceso hasta 12 h (coe.alreadyAuthenticated).
	// Con Credentials, si no se pasa uno, se usan los de la carpeta.
	TicketStore wsaa.Store
	// Production opera contra el ambiente productivo; por defecto homologación.
	Production bool
	// CUIT en nombre de la cual se consulta y se factura (la «CUIT representada»), cuando
	// el certificado pertenece a otra persona autorizada en el Administrador de Relaciones
	// (delegación). Vacía: la del certificado. El ticket de WSAA sigue siendo del certificado.
	CUIT int64
	// FinalConsumerIDThreshold es el monto desde el cual hay que identificar al consumidor
	// final (invoices.DefaultFinalConsumerIDThreshold si es 0).
	FinalConsumerIDThreshold float64
	// OnCertExpiring recibe el aviso cuando el certificado está por vencer
	// (30 días antes por defecto). Opcional.
	OnCertExpiring func(wsaa.CertExpiry)
	// Timeout es el plazo de cada llamada a ARCA; 0 = 30 s. La librería arma su propio
	// cliente HTTP (TLS verificado, proxy del entorno): no acepta uno de afuera.
	Timeout time.Duration
	// TestHook es de uso interno de la librería (sus tests y el banco de homologación): el
	// tipo es de un paquete interno, así que desde afuera del módulo solo puede quedar en
	// nil. Las direcciones de ARCA son fijas y salen del ambiente.
	TestHook *testhook.Hook
	// OnEvents recibe los avisos que ARCA agrega a las respuestas de factura electrónica
	// (mantenimientos programados, cambios normativos). Opcional.
	OnEvents func(op string, events []wsfe.Message)
	// IssuerCategory fija la condición frente al IVA del emisor para facturar. Si falta,
	// Invoices la busca en el padrón con la CUIT emisora (Config.CUIT o la del certificado). Necesaria en
	// homologación: el padrón de prueba no tiene la CUIT real.
	IssuerCategory customers.Category
}

// Client es la librería lista para usar.
type Client struct {
	// Customers identifica clientes (DNI/CUIT/CUIL → datos + situación fiscal).
	Customers *customers.Service
	// Invoices emite facturas y notas de crédito y débito.
	Invoices *invoices.Service

	// Auth es la autenticación contra ARCA, por si se necesita un conector directo.
	Auth *wsaa.Client
	// Env es el ambiente en uso.
	Env arca.Environment
	// CUIT con la que se consulta y se factura: Config.CUIT (representada) o, si no, la
	// del certificado (Cert.CUIT).
	CUIT int64
	// Cert son los datos del certificado en uso (vencimiento, alias…).
	Cert *cert.Info
}

// New carga las credenciales y arma los módulos. Falla si falta el certificado,
// si no corresponde a la clave, o si es del otro ambiente.
func New(cfg Config) (*Client, error) {
	env := arca.Testing
	if cfg.Production {
		env = arca.Production
	}
	creds, store, err := credentials(cfg)
	if err != nil {
		return nil, fmt.Errorf("genarca: %w", err)
	}
	if certEnv, ok := creds.Info.Environment(); ok && certEnv != env {
		return nil, fmt.Errorf("genarca: el certificado de %s es de %s y se pidió %s", source(cfg), certEnv, env)
	}
	if cfg.Production && cfg.Credentials == "" && store == nil {
		return nil, fmt.Errorf("genarca: en producción hace falta un TicketStore persistente (wsaa.FileStore, base de datos…): sin él, cada reinicio deja el servicio sin acceso hasta 12 h; para usar memoria a propósito pasar wsaa.NewMemoryStore()")
	}
	cuit := creds.Info.CUIT
	if cfg.CUIT != 0 {
		if !arca.ValidCUIT(cfg.CUIT) {
			return nil, fmt.Errorf("genarca: CUIT representada inválida %d", cfg.CUIT)
		}
		cuit = cfg.CUIT
	}
	auth, err := wsaa.New(wsaa.Config{
		Env: env, CertPEM: creds.CertPEM, KeyPEM: creds.KeyPEM,
		Store: store, Timeout: cfg.Timeout, TestHook: cfg.TestHook, OnCertExpiring: cfg.OnCertExpiring,
	})
	if err != nil {
		return nil, fmt.Errorf("genarca: %w", err)
	}
	cust := customers.New(auth, customers.Config{Env: env, CUIT: cuit, Timeout: cfg.Timeout, TestHook: cfg.TestHook})
	return &Client{
		Customers: cust,
		Invoices: invoices.New(auth, invoices.Config{
			Env: env, CUIT: cuit, Timeout: cfg.Timeout, TestHook: cfg.TestHook, Customers: cust, IssuerCategory: cfg.IssuerCategory,
			FinalConsumerIDThreshold: cfg.FinalConsumerIDThreshold, OnEvents: cfg.OnEvents,
		}),
		Auth: auth,
		Env:  env,
		CUIT: cuit,
		Cert: creds.Info,
	}, nil
}

// credentials carga el certificado y la clave de la carpeta o de los PEM de cfg.
func credentials(cfg Config) (*cert.Credentials, wsaa.Store, error) {
	inMemory := len(cfg.Certificate) > 0 || len(cfg.PrivateKey) > 0
	switch {
	case cfg.Credentials != "" && inMemory:
		return nil, nil, fmt.Errorf("usar Credentials o Certificate/PrivateKey, no las dos")
	case cfg.Credentials != "":
		d := cert.Dir(cfg.Credentials)
		creds, err := d.Load()
		if cfg.TicketStore != nil {
			return creds, cfg.TicketStore, err // uno propio (ej. compartido) manda
		}
		return creds, d.TicketStore(), err
	case len(cfg.Certificate) == 0 || len(cfg.PrivateKey) == 0:
		return nil, nil, fmt.Errorf("falta Credentials (carpeta del certificado) o Certificate y PrivateKey")
	}
	info, err := cert.Verify(cfg.Certificate, cfg.PrivateKey)
	if err != nil {
		return nil, nil, err
	}
	certPEM, err := cert.ToPEM(cfg.Certificate)
	if err != nil {
		return nil, nil, err
	}
	return &cert.Credentials{CertPEM: certPEM, KeyPEM: cfg.PrivateKey, Info: info}, cfg.TicketStore, nil
}

func source(cfg Config) string {
	if cfg.Credentials != "" {
		return cfg.Credentials
	}
	return "Certificate"
}
