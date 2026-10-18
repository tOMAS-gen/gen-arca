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
	"net/http"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/cert"
	"github.com/tOMAS-gen/gen-arca/customers"
	"github.com/tOMAS-gen/gen-arca/invoices"
	"github.com/tOMAS-gen/gen-arca/wsaa"
)

// Config configura la librería.
type Config struct {
	// Credentials es la carpeta con el certificado del ambiente (ver cert.Dir),
	// ej. ".arca/testing" o ".arca/production".
	Credentials string
	// Production opera contra el ambiente productivo; por defecto homologación.
	Production bool
	// OnCertExpiring recibe el aviso cuando el certificado está por vencer
	// (30 días antes por defecto). Opcional.
	OnCertExpiring func(wsaa.CertExpiry)
	// HTTPClient opcional para todas las llamadas a ARCA.
	HTTPClient *http.Client
	// IssuerCategory fija la condición frente al IVA del emisor para facturar. Si falta,
	// Invoices la busca en el padrón con la CUIT del certificado. Necesaria en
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
	// CUIT es la del certificado: con ella se hacen las consultas.
	CUIT int64
	// Cert son los datos del certificado en uso (vencimiento, alias…).
	Cert *cert.Info
}

// New carga las credenciales y arma los módulos. Falla si falta el certificado,
// si no corresponde a la clave, o si es del otro ambiente.
func New(cfg Config) (*Client, error) {
	if cfg.Credentials == "" {
		return nil, fmt.Errorf("genarca: falta Credentials (carpeta del certificado)")
	}
	env := arca.Testing
	if cfg.Production {
		env = arca.Production
	}
	d := cert.Dir(cfg.Credentials)
	creds, err := d.Load()
	if err != nil {
		return nil, fmt.Errorf("genarca: %w", err)
	}
	if certEnv, ok := creds.Info.Environment(); ok && certEnv != env {
		return nil, fmt.Errorf("genarca: el certificado de %s es de %s y se pidió %s", cfg.Credentials, certEnv, env)
	}
	auth, err := wsaa.New(wsaa.Config{
		Env: env, CertPEM: creds.CertPEM, KeyPEM: creds.KeyPEM,
		Store: d.TicketStore(), HTTPClient: cfg.HTTPClient, OnCertExpiring: cfg.OnCertExpiring,
	})
	if err != nil {
		return nil, fmt.Errorf("genarca: %w", err)
	}
	cust := customers.New(auth, customers.Config{Env: env, CUIT: creds.Info.CUIT, HTTPClient: cfg.HTTPClient})
	return &Client{
		Customers: cust,
		Invoices: invoices.New(auth, invoices.Config{
			Env: env, CUIT: creds.Info.CUIT, HTTPClient: cfg.HTTPClient, Customers: cust, IssuerCategory: cfg.IssuerCategory,
		}),
		Auth: auth,
		Env:  env,
		CUIT: creds.Info.CUIT,
		Cert: creds.Info,
	}, nil
}
