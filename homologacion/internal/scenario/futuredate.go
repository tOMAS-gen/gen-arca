package scenario

import (
	"context"
	"fmt"

	"github.com/tOMAS-gen/gen-arca/homologacion/internal/devkit"
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
)

// FutureDate emite con fecha adelantada (hoy + 3, sin cambiar de mes). ARCA lo acepta,
// pero desde entonces rechaza (10016) todo comprobante de ese punto de venta y tipo con
// fecha anterior, hasta que el calendario alcance esa fecha. Por eso corre al final, y
// por eso en producción no conviene adelantar fechas.
func FutureDate(k *devkit.Kit) {
	if !k.Future {
		k.Skip("invoices.Issue", fmt.Sprintf("%s-%d-fecha-adelante", k.Issuer, k.Pos), fmt.Errorf("solo con -future: deja el tipo sin poder emitir con fecha anterior hasta ese día"))
		return
	}
	if !k.RequireEmit("invoices.Issue/fecha-adelante") {
		return
	}
	cat, err := issuerCategory(k)
	if err != nil {
		k.Skip("invoices.Issue", "fecha-adelante", err)
		return
	}
	auth, rep, err := k.Auth()
	if err != nil {
		k.Skip("invoices.Issue", "fecha-adelante", err)
		return
	}
	inv := simple(k.Pos, recCF)
	d := today().AddDate(0, 0, 3)
	if d.Month() != today().Month() {
		k.Skip("invoices.Issue", fmt.Sprintf("%s-%d-fecha-adelante", k.Issuer, k.Pos), fmt.Errorf("hoy + 3 cae en el mes siguiente y ARCA no lo admite"))
		return
	}
	inv.Date = d
	k.Run("invoices.Issue", fmt.Sprintf("%s-%d-fecha-adelante", k.Issuer, k.Pos), inv, func(ctx context.Context, hook *testhook.Hook) (any, error) {
		return invoiceRun(newInvoices(k, auth, rep, cat, hook).Issue(ctx, *inv))
	})
}
