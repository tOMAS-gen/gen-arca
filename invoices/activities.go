package invoices

import (
	"context"
	"fmt"
	"sort"
)

// Activity es una actividad económica (rubro) con la que el emisor está inscripto en
// ARCA. Main es la principal (Orden 1 en ARCA).
type Activity struct {
	Code        int64  `json:"code"` // código CLAE (NAES), ej. 477310
	Order       int    `json:"order"`
	Description string `json:"description"`
	Main        bool   `json:"main"`
}

// Activities lista las actividades del emisor según ARCA (FEParamGetActividades),
// ordenadas por Orden: la principal primero. No se guarda en memoria: cada llamada
// consulta a ARCA. En homologación la CUIT de prueba no tiene actividades (lista vacía).
//
// Es solo de lectura: Issue no informa la actividad (el campo Actividades de wsfe es
// para regímenes que lo exigen).
func (s *Service) Activities(ctx context.Context) ([]Activity, error) {
	list, err := s.fe.FEParamGetActividades(ctx)
	if err != nil {
		return nil, fmt.Errorf("invoices: actividades: %w", err)
	}
	out := make([]Activity, 0, len(list))
	for _, a := range list {
		out = append(out, Activity{Code: a.Id, Order: a.Orden, Description: a.Desc, Main: a.Orden == 1})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Order < out[j].Order })
	return out, nil
}
