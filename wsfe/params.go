package wsfe

import (
	"context"
	"encoding/xml"
	"fmt"
	"time"
)

// paramResult es la forma común de las respuestas FEParamGet*: un ResultGet con filas
// (cuyo nombre de elemento cambia por método), Errors y Events.
type paramResult struct {
	Result struct {
		ResultGet struct {
			Inner []byte `xml:",innerxml"`
		} `xml:"ResultGet"`
		Errors []Message `xml:"Errors>Err"`
		Events []Message `xml:"Events>Evt"`
	} `xml:",any"`
}

// list hace una operación FEParamGet* y devuelve las filas de ResultGet como T. Si ARCA
// responde solo con 602 «Sin resultados», la lista está vacía y no es error.
func list[T any](ctx context.Context, c *Client, op string, req any) ([]T, error) {
	var resp paramResult
	if err := c.call(ctx, op, req, &resp); err != nil {
		return nil, err
	}
	if len(resp.Result.Errors) == 1 && resp.Result.Errors[0].Code == CodeNoData {
		if len(resp.Result.Events) > 0 && c.onEvents != nil {
			c.onEvents(op, resp.Result.Events)
		}
		return nil, nil
	}
	if err := c.checkErrors(op, resp.Result.Errors, resp.Result.Events); err != nil {
		return nil, err
	}
	var rows struct {
		Items []T `xml:",any"`
	}
	inner := resp.Result.ResultGet.Inner
	if len(inner) > 0 {
		if err := xml.Unmarshal(append(append([]byte("<r>"), inner...), "</r>"...), &rows); err != nil {
			return nil, fmt.Errorf("wsfe: %s: decodificando ResultGet: %w", op, err)
		}
	}
	return rows.Items, nil
}

type authReq struct {
	XMLName xml.Name
	Auth    Auth `xml:"Auth"`
}

func (c *Client) authReq(ctx context.Context, op string) (*authReq, error) {
	a, err := c.credentials(ctx)
	if err != nil {
		return nil, err
	}
	return &authReq{name(op), a}, nil
}

func (c *Client) table(ctx context.Context, op string) ([]Param, error) {
	req, err := c.authReq(ctx, op)
	if err != nil {
		return nil, err
	}
	return list[Param](ctx, c, op, req)
}

// FEParamGetPtosVenta lista los puntos de venta habilitados para web services (CAE y
// CAEA). Si no hay ninguno (ARCA responde 602 «Sin resultados»), la lista está vacía.
// En homologación suele estar vacía aunque los comprobantes se autoricen igual.
func (c *Client) FEParamGetPtosVenta(ctx context.Context) ([]PtoVenta, error) {
	req, err := c.authReq(ctx, "FEParamGetPtosVenta")
	if err != nil {
		return nil, err
	}
	return list[PtoVenta](ctx, c, "FEParamGetPtosVenta", req)
}

// FEParamGetTiposCbte lista los tipos de comprobante (1 Factura A, 6 Factura B, 11 Factura C…).
func (c *Client) FEParamGetTiposCbte(ctx context.Context) ([]Param, error) {
	return c.table(ctx, "FEParamGetTiposCbte")
}

// FEParamGetTiposConcepto lista los conceptos (1 Productos, 2 Servicios, 3 Productos y Servicios).
func (c *Client) FEParamGetTiposConcepto(ctx context.Context) ([]Param, error) {
	return c.table(ctx, "FEParamGetTiposConcepto")
}

// FEParamGetTiposDoc lista los tipos de documento del receptor (80 CUIT, 86 CUIL, 96 DNI, 99 sin identificar…).
func (c *Client) FEParamGetTiposDoc(ctx context.Context) ([]Param, error) {
	return c.table(ctx, "FEParamGetTiposDoc")
}

// FEParamGetTiposIva lista las alícuotas de IVA (Id → descripción, ej. 5 → "21%").
func (c *Client) FEParamGetTiposIva(ctx context.Context) ([]Param, error) {
	return c.table(ctx, "FEParamGetTiposIva")
}

// FEParamGetTiposMonedas lista las monedas (PES Pesos Argentinos, DOL Dólar…).
func (c *Client) FEParamGetTiposMonedas(ctx context.Context) ([]Param, error) {
	return c.table(ctx, "FEParamGetTiposMonedas")
}

// FEParamGetTiposTributos lista los tipos de tributo (percepciones, internos, 99 otros…).
func (c *Client) FEParamGetTiposTributos(ctx context.Context) ([]Param, error) {
	return c.table(ctx, "FEParamGetTiposTributos")
}

// FEParamGetTiposOpcional lista los tipos de datos opcionales (Opcionales del comprobante:
// CBU, alias, régimen de bienes usados…).
func (c *Client) FEParamGetTiposOpcional(ctx context.Context) ([]Param, error) {
	return c.table(ctx, "FEParamGetTiposOpcional")
}

// FEParamGetTiposPaises lista los países (para receptores del exterior).
func (c *Client) FEParamGetTiposPaises(ctx context.Context) ([]Pais, error) {
	req, err := c.authReq(ctx, "FEParamGetTiposPaises")
	if err != nil {
		return nil, err
	}
	return list[Pais](ctx, c, "FEParamGetTiposPaises", req)
}

// FEParamGetActividades lista las actividades económicas del emisor registradas en ARCA
// (Orden 1 es la principal). Se informan en Actividades cuando el régimen lo exige.
func (c *Client) FEParamGetActividades(ctx context.Context) ([]ActividadTipo, error) {
	req, err := c.authReq(ctx, "FEParamGetActividades")
	if err != nil {
		return nil, err
	}
	return list[ActividadTipo](ctx, c, "FEParamGetActividades", req)
}

// FECompTotXRequest devuelve cuántos comprobantes admite ARCA por pedido en
// FECAESolicitar (RegXReq, hoy 250).
func (c *Client) FECompTotXRequest(ctx context.Context) (int, error) {
	const op = "FECompTotXRequest"
	req, err := c.authReq(ctx, op)
	if err != nil {
		return 0, err
	}
	var resp struct {
		Result struct {
			RegXReq int       `xml:"RegXReq"`
			Errors  []Message `xml:"Errors>Err"`
			Events  []Message `xml:"Events>Evt"`
		} `xml:"FECompTotXRequestResult"`
	}
	if err := c.call(ctx, op, req, &resp); err != nil {
		return 0, err
	}
	if err := c.checkErrors(op, resp.Result.Errors, resp.Result.Events); err != nil {
		return 0, err
	}
	return resp.Result.RegXReq, nil
}

// FEParamGetCondicionIvaReceptor lista las condiciones frente al IVA del receptor y la
// clase de comprobante en que se admiten. claseCmp filtra por clase ("A", "ALEY", "B",
// "C" o "49"); vacío lista todas las combinaciones.
func (c *Client) FEParamGetCondicionIvaReceptor(ctx context.Context, claseCmp string) ([]CondicionIva, error) {
	a, err := c.credentials(ctx)
	if err != nil {
		return nil, err
	}
	const op = "FEParamGetCondicionIvaReceptor"
	req := struct {
		XMLName  xml.Name
		Auth     Auth   `xml:"Auth"`
		ClaseCmp string `xml:"ClaseCmp,omitempty"`
	}{name(op), a, claseCmp}
	return list[CondicionIva](ctx, c, op, &req)
}

// FEParamGetCotizacion devuelve la cotización de una moneda (ej. "DOL"). Con fecha cero
// trae la última; si no, la de esa fecha.
func (c *Client) FEParamGetCotizacion(ctx context.Context, monId string, fecha time.Time) (*Cotizacion, error) {
	a, err := c.credentials(ctx)
	if err != nil {
		return nil, err
	}
	const op = "FEParamGetCotizacion"
	req := struct {
		XMLName  xml.Name
		Auth     Auth   `xml:"Auth"`
		MonId    string `xml:"MonId"`
		FchCotiz string `xml:"FchCotiz,omitempty"`
	}{name(op), a, monId, Date(fecha)}
	var resp struct {
		Result struct {
			ResultGet *Cotizacion `xml:"ResultGet"`
			Errors    []Message   `xml:"Errors>Err"`
			Events    []Message   `xml:"Events>Evt"`
		} `xml:"FEParamGetCotizacionResult"`
	}
	if err := c.call(ctx, op, &req, &resp); err != nil {
		return nil, err
	}
	if err := c.checkErrors(op, resp.Result.Errors, resp.Result.Events); err != nil {
		return nil, err
	}
	if resp.Result.ResultGet == nil {
		return nil, ErrNoData
	}
	return resp.Result.ResultGet, nil
}
