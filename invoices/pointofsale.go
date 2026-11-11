package invoices

import (
	"context"
	"strings"

	"github.com/tOMAS-gen/gen-arca/wsfe"
)

// Tipos de emisión de un punto de venta (PointOfSale.Kind).
const (
	EmissionCAE  = "CAE"  // emite con CAE pedido en el momento: el único que usa la librería
	EmissionCAEA = "CAEA" // contingencia con CAE anticipado: la librería no emite con él
)

// Usable indica si se puede emitir con el punto de venta: no está bloqueado, no está dado
// de baja y es de CAE. Reason dice por qué no.
func (p PointOfSale) Usable() bool { return p.Reason() == "" }

// Reason es el motivo por el que el punto de venta no sirve para emitir, o "" si sirve.
// Puede juntar varios: «bloqueado; dado de baja el 31/01/2020; de CAEA».
func (p PointOfSale) Reason() string {
	var why []string
	if p.Blocked {
		why = append(why, "bloqueado")
	}
	switch {
	case p.Closed && p.ClosedOn.IsZero():
		why = append(why, "dado de baja (ARCA informó una fecha de baja ilegible)")
	case p.Closed:
		why = append(why, "dado de baja el "+p.ClosedOn.Format("02/01/2006"))
	}
	switch kind := emissionKind(p.Kind); kind {
	case EmissionCAE:
	case EmissionCAEA:
		why = append(why, "de CAEA (contingencia): la librería emite solo con CAE")
	default:
		why = append(why, "de un tipo de emisión desconocido «"+p.Kind+"»")
	}
	return strings.Join(why, "; ")
}

// emissionKind normaliza EmisionTipo: ARCA puede agregarle un sufijo («CAE - Ws»).
func emissionKind(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	switch {
	case strings.HasPrefix(s, EmissionCAEA):
		return EmissionCAEA
	case strings.HasPrefix(s, EmissionCAE):
		return EmissionCAE
	}
	return s
}

// pointOfSale traduce el punto de venta de ARCA. FchBaja es "NULL" (o vacío) en uno
// activo y AAAAMMDD en uno dado de baja; cualquier otra cosa se toma como dado de baja
// con fecha ilegible, nunca como activo.
func pointOfSale(p wsfe.PtoVenta) PointOfSale {
	out := PointOfSale{Number: p.Nro, Blocked: p.Bloqueado == "S", Kind: p.EmisionTipo}
	switch raw := strings.TrimSpace(p.FchBaja); strings.ToUpper(raw) {
	case "", "NULL":
	default:
		out.Closed = true
		if d, err := wsfe.ParseDate(raw); err == nil {
			out.ClosedOn = d
		}
	}
	return out
}

// RefreshIssuer vuelve a leer el emisor y sus puntos de venta en ARCA, sin esperar la
// hora que Issuer los recuerda: para un punto de venta recién creado, bloqueado,
// desbloqueado o dado de baja en el portal. Las emisiones siguientes usan lo nuevo.
//
// La caché se reemplaza solo si la relectura sale bien: si ARCA falla, se devuelve el
// error y sigue valiendo el emisor que había. Una lectura de Issuer que empezó antes
// del refresh y termina después no pisa el resultado nuevo.
func (s *Service) RefreshIssuer(ctx context.Context) (*Issuer, error) {
	s.mu.Lock()
	s.issuerGen++
	gen := s.issuerGen
	s.mu.Unlock()
	iss, err := s.loadIssuer(ctx)
	if err != nil {
		return nil, err
	}
	s.store(iss, gen)
	return iss, nil
}
