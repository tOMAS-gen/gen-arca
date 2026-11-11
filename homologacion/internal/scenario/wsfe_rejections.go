package scenario

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
	"github.com/tOMAS-gen/gen-arca/invoices"
	"github.com/tOMAS-gen/gen-arca/wsfe"

	"github.com/tOMAS-gen/gen-arca/homologacion/internal/devkit"
)

// rejectedWith acepta que ARCA haya rechazado el pedido (Errors) o el comprobante
// (Resultado R con esa observación) con el código dado.
func rejectedWith(code int) devkit.Check {
	return func(out any, err error) error {
		var we *wsfe.Error
		if errors.As(err, &we) {
			if we.Has(code) {
				return nil
			}
			return fmt.Errorf("ARCA respondió otros errores: %v", err)
		}
		if err != nil {
			return err
		}
		resp, _ := out.(*wsfe.CAEResponse)
		if resp == nil {
			return errors.New("sin respuesta")
		}
		for _, d := range resp.FeDetResp {
			for _, o := range d.Observaciones {
				if o.Code == code {
					return nil
				}
			}
		}
		return fmt.Errorf("resultado %q sin el código %d: %+v", resp.FeCabResp.Resultado, code, resp.FeDetResp)
	}
}

// WsfeRejections manda a ARCA pedidos inválidos con el conector directo y espera cada
// rechazo del manual. Ninguno consume número (ARCA no autoriza), salvo que ARCA apruebe
// con observación, lo que se documenta.
func WsfeRejections(k *devkit.Kit) {
	if !k.RequireEmit("wsfe.FECAESolicitar") {
		return
	}
	auth, rep, err := k.Auth()
	if err != nil {
		k.Skip("wsfe.FECAESolicitar", "", err)
		return
	}
	newClient := func(hook *testhook.Hook) *wsfe.Client {
		return wsfe.New(auth, wsfe.Config{Env: k.Env, CUIT: rep, TestHook: hook})
	}
	// last devuelve el último número y la fecha a usar: hoy, o la del último comprobante
	// si es posterior (ARCA exige fechas no decrecientes por punto de venta y tipo).
	last := func(ctx context.Context, c *wsfe.Client, tipo int) (int64, string, error) {
		u, err := c.FECompUltimoAutorizado(ctx, k.Pos, tipo)
		if err != nil {
			return 0, "", err
		}
		fch := wsfe.Date(time.Now().In(arca.ART))
		if u.CbteNro > 0 {
			if prev, err := c.FECompConsultar(ctx, tipo, k.Pos, u.CbteNro); err == nil && prev.CbteFch > fch {
				fch = prev.CbteFch
			}
		}
		return u.CbteNro, fch, nil
	}
	det := func(n int64, fch string) wsfe.DetRequest {
		return wsfe.DetRequest{
			Concepto: 1, DocTipo: 99, DocNro: 0, CbteDesde: n, CbteHasta: n, CbteFch: fch,
			ImpTotal: 100, ImpNeto: 100, MonId: "PES", MonCotiz: 1, CondicionIVAReceptorId: 5,
		}
	}
	type caso struct {
		key, want string
		code      int
		tipo      int
		build     func(n int64, fch string) wsfe.DetRequest
	}
	for _, c := range []caso{
		{"10016-numero-salteado", "rechazo 10016 (número no es el siguiente)", wsfe.CodeNumberNotNext, 11, func(n int64, fch string) wsfe.DetRequest { return det(n+1, fch) }},
		{"10013-a-sin-cuit", "rechazo 10013 (factura A exige CUIT)", wsfe.CodeClassARequiresCUIT, 1, det},
		{"10071-iva-en-c", "rechazo 10071 (factura C no lleva IVA)", wsfe.CodeIvaNotAllowedInC, 11, func(n int64, fch string) wsfe.DetRequest {
			d := det(n, fch)
			d.ImpIVA, d.ImpTotal = 21, 121
			d.Iva = wsfe.Iva{{Id: 5, BaseImp: 100, Importe: 21}}
			return d
		}},
		// B a una CUIT RI con la condición 1 (responsable inscripto): una B no se le puede
		// hacer a un RI salvo como consumidor final. Es la segunda comprobación del
		// análisis 05 (T0.4).
		{"10243-b-a-ri-con-condicion-1", "rechazo 10243 (condición del receptor no admite B)", wsfe.CodeReceiverConditionMismatch, 6, func(n int64, fch string) wsfe.DetRequest {
			d := det(n, fch)
			d.DocTipo, d.DocNro, d.CondicionIVAReceptorId = 80, cuitRIPrueba, 1
			d.ImpNeto, d.ImpIVA, d.ImpTotal = 100, 21, 121
			d.Iva = wsfe.Iva{{Id: 5, BaseImp: 100, Importe: 21}}
			return d
		}},
		{"10048-total-inconsistente", "rechazo 10048 (total no es la suma)", wsfe.CodeTotalMismatch, 11, func(n int64, fch string) wsfe.DetRequest {
			d := det(n, fch)
			d.ImpTotal = 150
			return d
		}},
	} {
		c := c
		k.Expect("wsfe.FECAESolicitar", fmt.Sprintf("%d-%s", k.Pos, c.key), nil, c.want, rejectedWith(c.code), func(ctx context.Context, hook *testhook.Hook) (any, error) {
			cl := newClient(hook)
			n, fch, err := last(ctx, cl, c.tipo)
			if err != nil {
				return nil, err
			}
			return cl.FECAESolicitar(ctx, wsfe.CAERequest{FeCabReq: wsfe.CabRequest{PtoVta: k.Pos, CbteTipo: c.tipo}, FeDetReq: []wsfe.DetRequest{c.build(n+1, fch)}})
		})
	}
	// Sin condición frente al IVA del receptor: obligatoria desde el 01/12/2026 (10246);
	// antes ARCA puede aprobar con la observación 10245. Se aceptan las dos.
	k.Expect("wsfe.FECAESolicitar", fmt.Sprintf("%d-10246-sin-condicion-iva", k.Pos), nil, "rechazo 10246 o aprobación con observación 10245 (condición frente al IVA del receptor)",
		func(out any, err error) error {
			if rejectedWith(wsfe.CodeReceiverConditionRequired)(out, err) == nil || rejectedWith(10245)(out, err) == nil {
				return nil
			}
			return fmt.Errorf("ni 10246 ni 10245: %v %+v", err, out)
		},
		func(ctx context.Context, hook *testhook.Hook) (any, error) {
			cl := newClient(hook)
			n, fch, err := last(ctx, cl, 11)
			if err != nil {
				return nil, err
			}
			d := det(n+1, fch)
			d.CondicionIVAReceptorId = 0
			return cl.FECAESolicitar(ctx, wsfe.CAERequest{FeCabReq: wsfe.CabRequest{PtoVta: k.Pos, CbteTipo: 11}, FeDetReq: []wsfe.DetRequest{d}})
		})
	// Consultas de comprobantes inexistentes: 602 en el conector, ErrNotFound en el adaptador.
	k.Expect("wsfe.FECompConsultar", fmt.Sprintf("%d-inexistente", k.Pos), map[string]any{"ptoVta": k.Pos, "cbteTipo": 11, "cbteNro": 999999}, "error 602 (sin datos)",
		func(_ any, err error) error {
			var we *wsfe.Error
			if errors.As(err, &we) && we.NoData() {
				return nil
			}
			return fmt.Errorf("esperaba *wsfe.Error 602: %v", err)
		},
		func(ctx context.Context, hook *testhook.Hook) (any, error) {
			return newClient(hook).FECompConsultar(ctx, 11, k.Pos, 999999)
		})
	cat, _ := issuerCategory(k)
	k.Expect("invoices.Get", fmt.Sprintf("%d-inexistente", k.Pos), invoices.Ref{Class: invoices.ClassC, PointOfSale: k.Pos, Number: 999999}, "invoices.ErrNotFound",
		func(_ any, err error) error {
			if errors.Is(err, invoices.ErrNotFound) {
				return nil
			}
			return fmt.Errorf("esperaba ErrNotFound: %v", err)
		},
		func(ctx context.Context, hook *testhook.Hook) (any, error) {
			return newInvoices(k, auth, rep, cat, hook).Get(ctx, invoices.Ref{Class: invoices.ClassC, PointOfSale: k.Pos, Number: 999999})
		})
}
