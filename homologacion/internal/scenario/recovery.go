package scenario

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/tOMAS-gen/gen-arca/internal/testhook"
	"github.com/tOMAS-gen/gen-arca/invoices"

	"github.com/tOMAS-gen/gen-arca/homologacion/internal/devkit"
)

// dropResponse deja pasar la llamada real a ARCA pero descarta la respuesta de la
// operación op y devuelve un error de red: simula un timeout después de que ARCA
// procesó el pedido. El recorder de base sigue grabando lo que ARCA respondió. Se
// engancha con testhook.Wrap(hook, d.wrap); dropped cuenta las respuestas descartadas
// de todos los clientes que lo usan.
type dropResponse struct {
	op      string
	mu      sync.Mutex
	dropped int
}

func (d *dropResponse) wrap(base http.RoundTripper) http.RoundTripper {
	return roundTripFunc(func(r *http.Request) (*http.Response, error) { return d.roundTrip(base, r) })
}

func (d *dropResponse) count() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.dropped
}

func (d *dropResponse) roundTrip(base http.RoundTripper, r *http.Request) (*http.Response, error) {
	resp, err := base.RoundTrip(r)
	if err != nil || !strings.HasSuffix(strings.Trim(r.Header.Get("SOAPAction"), `"`), "/"+d.op) {
		return resp, err
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	d.mu.Lock()
	d.dropped++
	d.mu.Unlock()
	return nil, errors.New("simulado: se perdió la respuesta de " + d.op)
}

// neverSend corta la conexión antes de enviar op: ARCA no recibe nada. Es la función
// de testhook.Wrap.
func neverSend(op string) func(http.RoundTripper) http.RoundTripper {
	return func(base http.RoundTripper) http.RoundTripper {
		return roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if strings.HasSuffix(strings.Trim(r.Header.Get("SOAPAction"), `"`), "/"+op) {
				return nil, errors.New("simulado: conexión rechazada antes de enviar " + op)
			}
			return base.RoundTrip(r)
		})
	}
}

// Recovery prueba la emisión cuando se pierde la respuesta de ARCA: la librería tiene
// que recuperar el CAE consultando el comprobante (Recovered), Resolve tiene que
// encontrarlo después, y si el pedido nunca salió tiene que informar UnconfirmedError
// con Checked (ARCA consultada, no lo tiene) sin saltar el número.
func Recovery(k *devkit.Kit) {
	if !k.RequireEmit("invoices.Issue/recuperacion") {
		return
	}
	cat, err := issuerCategory(k)
	if err != nil {
		k.Skip("invoices.Issue", "recuperacion", err)
		return
	}
	auth, rep, err := k.Auth()
	if err != nil {
		k.Skip("invoices.Issue", "recuperacion", err)
		return
	}
	key := fmt.Sprintf("%s-%d", k.Issuer, k.Pos)
	inv := simple(k.Pos, recCF)

	var recovered *invoices.Issued
	k.Run("invoices.Issue", key+"-recuperacion", inv, func(ctx context.Context, hook *testhook.Hook) (any, error) {
		drop := &dropResponse{op: "FECAESolicitar"}
		svc := newInvoices(k, auth, rep, cat, testhook.Wrap(hook, drop.wrap))
		res, err := svc.Issue(ctx, *inv)
		if err != nil {
			return nil, err
		}
		if !res.Recovered || drop.count() != 1 {
			return invoiceResult{Issued: res}, fmt.Errorf("esperaba Recovered con una respuesta descartada: recovered %v, descartadas %d", res.Recovered, drop.count())
		}
		recovered = res
		return invoiceResult{Issued: res}, nil
	})
	if recovered != nil {
		u := &invoices.UnconfirmedError{Ref: recovered.Ref, Customer: recovered.Customer, Total: recovered.Totals.Total, Concept: invoices.Products}
		k.Run("invoices.Resolve", key+"-recuperacion", u, func(ctx context.Context, hook *testhook.Hook) (any, error) {
			res, err := newInvoices(k, auth, rep, cat, hook).Resolve(ctx, u)
			if err != nil {
				return nil, err
			}
			if res.CAE != recovered.CAE || !res.Recovered {
				return invoiceResult{Issued: res}, fmt.Errorf("Resolve devolvió otro comprobante: %s vs %s", res.CAE, recovered.CAE)
			}
			return invoiceResult{Issued: res}, nil
		})
		// Reemitir con Retry (mismo número) algo que ya entró: ARCA rechaza el reenvío y la
		// librería devuelve el original. No se emite un segundo comprobante.
		k.Run("invoices.Retry", key+"-recuperacion", u, func(ctx context.Context, hook *testhook.Hook) (any, error) {
			svc := newInvoices(k, auth, rep, cat, hook)
			before, err := svc.NextNumber(ctx, k.Pos, recovered.Ref.Class, invoices.Regular)
			if err != nil {
				return nil, err
			}
			res, err := svc.Retry(ctx, u, *inv)
			if err != nil {
				return nil, err
			}
			after, err := svc.NextNumber(ctx, k.Pos, recovered.Ref.Class, invoices.Regular)
			if err != nil {
				return nil, err
			}
			if res.CAE != recovered.CAE || !res.Recovered || after != before {
				return invoiceResult{Issued: res}, fmt.Errorf("Retry emitió de nuevo o devolvió otro: CAE %s/%s, próximo número %d→%d", res.CAE, recovered.CAE, before, after)
			}
			return invoiceResult{Issued: res}, nil
		})
	}
	k.Expect("invoices.Issue", key+"-sin-enviar", inv, "*invoices.UnconfirmedError con Checked (ARCA consultada, no lo tiene)",
		func(_ any, err error) error {
			var unc *invoices.UnconfirmedError
			if !errors.As(err, &unc) {
				return fmt.Errorf("esperaba *invoices.UnconfirmedError: %v", err)
			}
			if !unc.Checked {
				return fmt.Errorf("Checked debería ser true: %v", err)
			}
			return nil
		},
		func(ctx context.Context, hook *testhook.Hook) (any, error) {
			svc := newInvoices(k, auth, rep, cat, testhook.Wrap(hook, neverSend("FECAESolicitar")))
			return invoiceRun(svc.Issue(ctx, *inv))
		})
}
