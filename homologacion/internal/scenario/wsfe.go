package scenario

import (
	"context"
	"fmt"
	"time"

	"github.com/tOMAS-gen/gen-arca/internal/testhook"
	"github.com/tOMAS-gen/gen-arca/wsfe"

	"github.com/tOMAS-gen/gen-arca/homologacion/internal/devkit"
)

// Wsfe prueba el conector de factura electrónica sin emitir: estado, todas las tablas de
// códigos, puntos de venta, cantidad máxima por pedido y último número autorizado de
// facturas y notas A, B y C en el punto de venta -pos.
func Wsfe(k *devkit.Kit) {
	k.Run("wsfe.FEDummy", "", nil, func(ctx context.Context, hook *testhook.Hook) (any, error) {
		return wsfe.New(nil, wsfe.Config{Env: k.Env, TestHook: hook}).FEDummy(ctx)
	})
	auth, rep, err := k.Auth()
	if err != nil {
		k.Skip("wsfe.*", "", err)
		return
	}
	if err := ticket(auth, wsfe.Service); err != nil {
		k.Fail("wsfe.*", "", err)
		return
	}
	newClient := func(hook *testhook.Hook) *wsfe.Client {
		return wsfe.New(auth, wsfe.Config{Env: k.Env, CUIT: rep, TestHook: hook})
	}
	tables := []struct {
		name string
		fn   func(context.Context, *wsfe.Client) (any, error)
	}{
		{"FEParamGetTiposCbte", func(ctx context.Context, c *wsfe.Client) (any, error) { return c.FEParamGetTiposCbte(ctx) }},
		{"FEParamGetTiposConcepto", func(ctx context.Context, c *wsfe.Client) (any, error) { return c.FEParamGetTiposConcepto(ctx) }},
		{"FEParamGetTiposDoc", func(ctx context.Context, c *wsfe.Client) (any, error) { return c.FEParamGetTiposDoc(ctx) }},
		{"FEParamGetTiposIva", func(ctx context.Context, c *wsfe.Client) (any, error) { return c.FEParamGetTiposIva(ctx) }},
		{"FEParamGetTiposMonedas", func(ctx context.Context, c *wsfe.Client) (any, error) { return c.FEParamGetTiposMonedas(ctx) }},
		{"FEParamGetTiposTributos", func(ctx context.Context, c *wsfe.Client) (any, error) { return c.FEParamGetTiposTributos(ctx) }},
		{"FEParamGetTiposOpcional", func(ctx context.Context, c *wsfe.Client) (any, error) { return c.FEParamGetTiposOpcional(ctx) }},
		{"FEParamGetTiposPaises", func(ctx context.Context, c *wsfe.Client) (any, error) { return c.FEParamGetTiposPaises(ctx) }},
		{"FEParamGetActividades", func(ctx context.Context, c *wsfe.Client) (any, error) { return c.FEParamGetActividades(ctx) }},
		{"FEParamGetPtosVenta", func(ctx context.Context, c *wsfe.Client) (any, error) { return c.FEParamGetPtosVenta(ctx) }},
		{"FECompTotXRequest", func(ctx context.Context, c *wsfe.Client) (any, error) { return c.FECompTotXRequest(ctx) }},
	}
	for _, t := range tables {
		fn := t.fn
		k.Run("wsfe."+t.name, "", nil, func(ctx context.Context, hook *testhook.Hook) (any, error) { return fn(ctx, newClient(hook)) })
	}
	// Condición frente al IVA del receptor: todas las combinaciones y por clase.
	for _, clase := range []string{"", "A", "B", "C"} {
		key := clase
		if key == "" {
			key = "todas"
		}
		k.Run("wsfe.FEParamGetCondicionIvaReceptor", key, map[string]string{"claseCmp": clase}, func(ctx context.Context, hook *testhook.Hook) (any, error) {
			return newClient(hook).FEParamGetCondicionIvaReceptor(ctx, clase)
		})
	}
	k.Run("wsfe.FEParamGetCotizacion", "DOL", map[string]string{"monId": "DOL"}, func(ctx context.Context, hook *testhook.Hook) (any, error) {
		return newClient(hook).FEParamGetCotizacion(ctx, "DOL", time.Time{})
	})
	// Último autorizado por tipo: facturas 1/6/11, notas de crédito 3/8/13, notas de débito 2/7/12.
	for _, tipo := range []int{1, 6, 11, 3, 8, 13, 2, 7, 12} {
		key := fmt.Sprintf("%d-%d", k.Pos, tipo)
		k.Run("wsfe.FECompUltimoAutorizado", key, map[string]int{"ptoVta": k.Pos, "cbteTipo": tipo}, func(ctx context.Context, hook *testhook.Hook) (any, error) {
			return newClient(hook).FECompUltimoAutorizado(ctx, k.Pos, tipo)
		})
	}
}
