package scenario

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"os"

	genarca "github.com/tOMAS-gen/gen-arca"
	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/cert"
	"github.com/tOMAS-gen/gen-arca/certificates"
	"github.com/tOMAS-gen/gen-arca/internal/testhook"

	"github.com/tOMAS-gen/gen-arca/homologacion/internal/devkit"
)

// Certificates usa el módulo certificates como un sistema que guarda las credenciales
// por su cuenta: arma un pedido nuevo (no se pega en el portal), valida el certificado
// local en memoria y consulta un cliente con genarca.New sin carpeta.
// Nunca guarda la clave privada en el historial.
func Certificates(k *devkit.Kit) {
	d := k.CertDir()
	key, errKey := os.ReadFile(d.KeyPath())
	crt, errCrt := os.ReadFile(d.CertPath())
	if err := errors.Join(errKey, errCrt); err != nil {
		k.Skip("certificates.*", "", err)
		return
	}
	k.Run("certificates.Request", "genarcaprueba", nil, func(context.Context, *testhook.Hook) (any, error) {
		info, err := cert.Inspect(crt)
		if err != nil {
			return nil, err
		}
		r, err := certificates.Request(info.CUIT, "genarcaprueba")
		if err != nil {
			return nil, err
		}
		return csrSubject(r)
	})
	k.Run("certificates.Renew", "", nil, func(context.Context, *testhook.Hook) (any, error) {
		r, err := certificates.Renew(key, crt)
		if err != nil {
			return nil, err
		}
		return csrSubject(r)
	})
	var c *certificates.Certificate
	k.Run("certificates.Complete", "", nil, func(context.Context, *testhook.Hook) (any, error) {
		var err error
		c, err = certificates.Complete(key, crt, k.Env)
		if err != nil {
			return nil, err
		}
		return c.Info, nil
	})
	if c == nil {
		k.Skip("genarca.New/memoria", "", errors.New("certificates.Complete falló"))
		return
	}
	k.Run("genarca.New/memoria", "20002460123", map[string]int64{"cuit": cuitRIPrueba}, func(ctx context.Context, hook *testhook.Hook) (any, error) {
		g, err := genarca.New(genarca.Config{
			Certificate: c.Certificate, PrivateKey: key, Production: k.Env == arca.Production,
			TicketStore: d.TicketStore(), TestHook: hook,
		})
		if err != nil {
			return nil, err
		}
		cust, err := g.Customers.ByTaxID(ctx, cuitRIPrueba)
		if err != nil {
			return nil, err
		}
		return map[string]any{"name": cust.Name, "category": cust.Tax.Category.String()}, nil
	})
	// CUIT representada sin delegación en el Administrador de Relaciones: ARCA debe
	// rechazar la consulta (documenta qué devuelve).
	k.Expect("genarca.New/representada", "20002460123", map[string]int64{"cuit": cuitRIPrueba}, "rechazo de ARCA por falta de delegación",
		func(_ any, err error) error {
			var f *arca.Fault
			if errors.As(err, &f) {
				return nil
			}
			if err != nil {
				return fmt.Errorf("error que no es *arca.Fault: %w", err)
			}
			return errors.New("ARCA aceptó la CUIT representada sin delegación")
		},
		func(ctx context.Context, hook *testhook.Hook) (any, error) {
			g, err := genarca.New(genarca.Config{
				Certificate: c.Certificate, PrivateKey: key, Production: k.Env == arca.Production,
				TicketStore: d.TicketStore(), TestHook: hook, CUIT: cuitRIPrueba,
			})
			if err != nil {
				return nil, err
			}
			cust, err := g.Customers.ByTaxID(ctx, 20188192514)
			if err != nil {
				return nil, err
			}
			return map[string]any{"name": cust.Name}, nil
		})
}

func csrSubject(r *certificates.CertRequest) (any, error) {
	b, _ := pem.Decode(r.CSR)
	if b == nil {
		return nil, errors.New("CSR sin PEM")
	}
	csr, err := x509.ParseCertificateRequest(b.Bytes)
	if err != nil {
		return nil, err
	}
	return map[string]any{"subject": csr.Subject.String(), "renewal": r.Renewal()}, csr.CheckSignature()
}
