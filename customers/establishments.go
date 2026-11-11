package customers

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/padron/a4"
)

// establishmentType es el tipo de domicilio del padrón para locales y establecimientos
// (manual ws_sr_padron_a4 v1.3, TipoDomicilio).
const establishmentType = "LOCALES Y ESTABLECIMIENTOS"

// Establishment es un local o establecimiento que el contribuyente declaró en ARCA.
type Establishment struct {
	// Number es el número de orden que le da ARCA entre los establecimientos (empieza en
	// 1). El padrón no da otro identificador: quien guarde uno elegido lo compara con
	// este número y con la dirección.
	Number  int     `json:"number"`
	Address Address `json:"address"`
	// Detail es el dato adicional del domicilio (por ejemplo «ESQ. SALGUERO») y
	// DetailKind su tipo según ARCA (ESQUINA, BARRIO, PARAJE…). Vacíos si no hay.
	Detail     string `json:"detail,omitempty"`
	DetailKind string `json:"detailKind,omitempty"`
}

// Establishments devuelve los locales y establecimientos que el contribuyente declaró en
// ARCA, en el orden de ARCA. No incluye el domicilio fiscal ni el legal. Lista vacía si
// no declaró ninguno; ErrNotFound si la CUIT no existe en el padrón.
//
// Es una consulta aparte de Find y de invoices.Issuer: emitir no depende de que el
// padrón responda.
func (s *Service) Establishments(ctx context.Context, cuit int64) ([]Establishment, error) {
	if !arca.ValidCUIT(cuit) {
		return nil, fmt.Errorf("customers: CUIT/CUIL inválida %d", cuit)
	}
	r, err := s.a4.GetPersona(ctx, cuit)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if r == nil || r.Persona == nil {
		return nil, ErrNotFound
	}
	return establishmentsFromA4(r.Persona), nil
}

func establishmentsFromA4(p *a4.Persona) []Establishment {
	out := []Establishment{}
	for _, d := range p.Domicilios {
		if !strings.EqualFold(strings.TrimSpace(d.TipoDomicilio), establishmentType) {
			continue
		}
		out = append(out, Establishment{
			Number:     d.Orden,
			Address:    Address{Street: d.Direccion, City: d.Localidad, Province: d.DescripcionProvincia, ProvinceID: d.IDProvincia, PostalCode: d.CodPostal},
			Detail:     d.DatoAdicional,
			DetailKind: d.TipoDatoAdicional,
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out
}
