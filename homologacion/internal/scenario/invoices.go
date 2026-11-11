package scenario

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/customers"
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
	"github.com/tOMAS-gen/gen-arca/invoices"

	"github.com/tOMAS-gen/gen-arca/homologacion/internal/devkit"
)

// CUIT de prueba de homologación, responsable inscripto (datos-prueba-padron-a4.txt).
const cuitRIPrueba = 20002460123

// issuerCategory traduce el flag -issuer.
func issuerCategory(k *devkit.Kit) (customers.Category, error) {
	switch strings.ToUpper(k.Issuer) {
	case "C", "MONO", "MONOTRIBUTO":
		return customers.Monotax, nil
	case "RI", "A":
		return customers.RegisteredVAT, nil
	}
	return 0, fmt.Errorf("-issuer desconocido %q (C | RI)", k.Issuer)
}

// invoiceResult es lo que se guarda de un comprobante emitido.
type invoiceResult struct {
	Issued *invoices.Issued `json:"issued,omitempty"`
}

// issuedDate es la fecha del comprobante emitido, o hoy en hora argentina.
func issuedDate(i *invoices.Issued) time.Time {
	if i != nil && !i.Date.IsZero() {
		return i.Date
	}
	return time.Now().In(arca.ART)
}

// invoiceRun envuelve lo emitido. Un rechazo o una validación son errores del caso
// (el banco los marca ✗): los casos que esperan un rechazo usan k.Expect.
func invoiceRun(res *invoices.Issued, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	return invoiceResult{Issued: res}, nil
}

// newInvoices arma el servicio de facturación del banco para una corrida.
func newInvoices(k *devkit.Kit, auth arca.TicketProvider, rep int64, cat customers.Category, hook *testhook.Hook) *invoices.Service {
	return invoices.New(auth, invoices.Config{
		Env: k.Env, CUIT: rep, TestHook: hook, IssuerCategory: cat,
		Customers: customers.New(auth, customers.Config{Env: k.Env, CUIT: rep, TestHook: hook}),
	})
}

// Invoices prueba el módulo de facturación de punta a punta en el punto de venta -pos:
// emisor, próximo número, vista previa y la matriz de casos de invoiceCases (emisión,
// consulta, anulación, notas, y casos que deben fallar). Con -issuer C emite clase C;
// con RI, A y B.
func Invoices(k *devkit.Kit) {
	if !k.RequireEmit("invoices.*") {
		return
	}
	cat, err := issuerCategory(k)
	if err != nil {
		k.Skip("invoices.*", "", err)
		return
	}
	auth, rep, err := k.Auth()
	if err != nil {
		k.Skip("invoices.*", "", err)
		return
	}
	newSvc := func(hook *testhook.Hook) *invoices.Service { return newInvoices(k, auth, rep, cat, hook) }
	key := fmt.Sprintf("%s-%d", k.Issuer, k.Pos)

	var iss *invoices.Issuer
	k.Run("invoices.Issuer", key, map[string]any{"issuer": cat.String()}, func(ctx context.Context, hook *testhook.Hook) (any, error) {
		var err error
		iss, err = newSvc(hook).Issuer(ctx)
		return iss, err
	})
	if iss == nil {
		k.Fail("invoices.*", key, errors.New("sin emisor"))
		return
	}
	class := iss.Classes[len(iss.Classes)-1] // C para monotributista, B para RI
	k.Run("invoices.NextNumber", key, map[string]any{"pos": k.Pos, "class": class}, func(ctx context.Context, hook *testhook.Hook) (any, error) {
		return newSvc(hook).NextNumber(ctx, k.Pos, class, invoices.Regular)
	})
	k.Run("invoices.Preview", key, cfProductos(k.Pos), func(ctx context.Context, hook *testhook.Hook) (any, error) {
		return newSvc(hook).Preview(ctx, *cfProductos(k.Pos))
	})

	prev := map[string]*invoices.Issued{}
	for _, c := range invoiceCases {
		if !c.applies(cat) {
			continue
		}
		ckey := key + "-" + c.Name
		switch {
		case c.Cancel != "":
			orig := prev[c.Cancel]
			if orig == nil {
				k.Skip("invoices.Cancel", ckey, fmt.Errorf("depende de %q, que no emitió", c.Cancel))
				continue
			}
			k.Run("invoices.Cancel", ckey, orig.Ref, func(ctx context.Context, hook *testhook.Hook) (any, error) {
				res, err := newSvc(hook).Cancel(ctx, orig.Ref)
				if err == nil {
					prev[c.Name] = res
				}
				return invoiceRun(res, err)
			})
		case c.Get != "":
			orig := prev[c.Get]
			if orig == nil {
				k.Skip("invoices.Get", ckey, fmt.Errorf("depende de %q, que no emitió", c.Get))
				continue
			}
			k.Run("invoices.Get", ckey, orig.Ref, func(ctx context.Context, hook *testhook.Hook) (any, error) {
				got, err := newSvc(hook).Get(ctx, orig.Ref)
				if err == nil && (got.CAE != orig.CAE || got.Totals.Total != orig.Totals.Total) {
					return invoiceResult{Issued: got}, fmt.Errorf("lo consultado no coincide con lo emitido: CAE %s/%s total %.2f/%.2f", got.CAE, orig.CAE, got.Totals.Total, orig.Totals.Total)
				}
				return invoiceRun(got, err)
			})
		default:
			inv := c.Build(k, prev)
			if inv == nil {
				k.Skip("invoices.Issue", ckey, errors.New("depende de un caso anterior que no emitió"))
				continue
			}
			if c.Want != "" {
				k.Expect("invoices.Issue", ckey, inv, c.Want, c.Check, func(ctx context.Context, hook *testhook.Hook) (any, error) {
					return invoiceRun(newSvc(hook).Issue(ctx, *inv))
				})
				continue
			}
			k.Run("invoices.Issue", ckey, inv, func(ctx context.Context, hook *testhook.Hook) (any, error) {
				res, err := newSvc(hook).Issue(ctx, *inv)
				if err != nil {
					return nil, err
				}
				if c.Verify != nil {
					if err := c.Verify(res); err != nil {
						return invoiceResult{Issued: res}, err
					}
				}
				prev[c.Name] = res
				return invoiceResult{Issued: res}, nil
			})
		}
	}
	// QR (RG 4892) de lo emitido, armado sin red con lo que devolvió Issue: queda en el
	// historial el texto a codificar y sus datos. Ver que ARCA lo reconoce abriendo esa
	// dirección (pendiente de certificado).
	for _, name := range []string{"cf-productos", "cf-cuit", "a-ri", "b-ri-como-cf"} {
		issued := prev[name]
		if issued == nil {
			continue
		}
		k.Run("invoices.QR", key+"-"+name, issued.Ref, func(context.Context, *testhook.Hook) (any, error) {
			return issued.QR()
		})
	}
}
