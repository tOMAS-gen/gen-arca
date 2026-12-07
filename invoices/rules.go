package invoices

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/customers"
)

// issuerClasses son las clases que emite cada condición del emisor. El orden importa:
// classFor elige la primera que admite el cliente (A antes que B).
var issuerClasses = map[customers.Category][]Class{
	customers.RegisteredVAT:             {ClassA, ClassB},
	customers.Monotax:                   {ClassC},
	customers.SocialMonotax:             {ClassC},
	customers.PromotedIndependentWorker: {ClassC},
	customers.Exempt:                    {ClassC},
}

func classesFor(cat customers.Category) ([]Class, error) {
	if c, ok := issuerClasses[cat]; ok {
		return c, nil
	}
	return nil, fmt.Errorf("invoices: un emisor con condición %s (%s) no emite comprobantes con esta librería", cat, cat.Description())
}

// classFor deduce la clase del comprobante: la primera que el emisor emite y el cliente
// admite (tabla FEParamGetCondicionIvaReceptor). Un cliente sin condición es error: no se adivina.
func classFor(iss *Issuer, c customers.Customer) (Class, error) {
	cat := c.Tax.Category
	if cat == customers.Unknown {
		return "", errors.New("el cliente no tiene condición frente al IVA: completarla antes de facturar")
	}
	for _, cl := range iss.Classes {
		if cat.AllowedClass(string(cl)) {
			return cl, nil
		}
	}
	return "", fmt.Errorf("a un cliente %s (%s) no se le puede emitir %v", cat, cat.Description(), iss.Classes)
}

// typeCodes son los códigos de tipo de comprobante de ARCA por clase: factura, nota de
// crédito, nota de débito.
var typeCodes = map[Class][3]int{ClassA: {1, 3, 2}, ClassB: {6, 8, 7}, ClassC: {11, 13, 12}}

// typeCode devuelve el CbteTipo, o 0 si la clase o el tipo no existen.
func typeCode(c Class, k Kind) int {
	codes, ok := typeCodes[c]
	if !ok || k < 0 || int(k) >= len(codes) {
		return 0
	}
	return codes[k]
}

// fromTypeCode es el inverso de typeCode.
func fromTypeCode(code int) (Class, Kind, bool) {
	for c, codes := range typeCodes {
		for k, x := range codes {
			if x == code {
				return c, Kind(k), true
			}
		}
	}
	return "", 0, false
}

// vatCodes son las alícuotas de IVA y su código en ARCA (FEParamGetTiposIva).
var vatCodes = []struct {
	rate float64
	code int
}{{0, 3}, {2.5, 9}, {5, 8}, {10.5, 4}, {21, 5}, {27, 6}}

func vatCode(rate float64) (int, bool) {
	for _, v := range vatCodes {
		if math.Abs(v.rate-rate) < 1e-9 {
			return v.code, true
		}
	}
	return 0, false
}

func vatRate(code int) (float64, bool) {
	for _, v := range vatCodes {
		if v.code == code {
			return v.rate, true
		}
	}
	return 0, false
}

// idTypeOf es el inverso de customers.TaxID.DocType.
func idTypeOf(docTipo int) customers.IDType {
	switch docTipo {
	case 80:
		return customers.CUIT
	case 86:
		return customers.CUIL
	case 87:
		return customers.CDI
	case 96:
		return customers.DNI
	}
	return customers.None
}

var monotaxCategories = map[customers.Category]bool{customers.Monotax: true, customers.SocialMonotax: true, customers.PromotedIndependentWorker: true}

// day es la fecha calendario en hora argentina. Una fecha sin hora (medianoche exacta en
// su propia zona, como la de time.Parse(time.DateOnly) o un JSON "…T00:00:00Z") es ese
// día tal cual; con hora, se toma el día que es en Argentina.
func day(t time.Time) time.Time {
	if h, m, sec := t.Clock(); h != 0 || m != 0 || sec != 0 || t.Nanosecond() != 0 {
		t = t.In(arca.ART)
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, arca.ART)
}

// validate revisa lo que ARCA rechazaría antes de enviar. Devuelve avisos (no bloquean)
// y problemas (bloquean). date es la fecha del comprobante ya resuelta; now, la actual.
func validate(inv *Invoice, iss *Issuer, class Class, a *amounts, date, now time.Time, threshold float64) (warnings, problems []string) {
	c := inv.Customer
	if class == ClassA && c.TaxID.DocType() != 80 {
		problems = append(problems, fmt.Sprintf("la factura A exige la CUIT del cliente (tiene %s)", c.TaxID))
	}
	if c.TaxID.Number != 0 && c.TaxID.Number == iss.CUIT {
		problems = append(problems, "el cliente no puede ser el mismo emisor")
	}
	if c.TaxID.DocType() == 99 && pesos(a.total) >= threshold {
		problems = append(problems, fmt.Sprintf("consumidor final sin identificar: el total %.2f alcanza el monto de la RG 5700 (%.0f); identificar al cliente con DNI o CUIT", pesos(a.total), threshold))
	}

	if inv.Activity < 0 || inv.Activity > 999999 {
		problems = append(problems, fmt.Sprintf("actividad %d inválida: es el código de 6 dígitos de Service.Activities", inv.Activity))
	}

	switch {
	case inv.Concept == Products && inv.Service != nil:
		problems = append(problems, "con concepto productos no van fechas de servicio")
	case inv.Concept != Products && inv.Service == nil:
		problems = append(problems, "concepto servicios exige Service: período (desde, hasta) y vencimiento de pago")
	case inv.Concept != Products:
		s := inv.Service
		switch {
		case s.From.IsZero() || s.To.IsZero() || s.DueDate.IsZero():
			problems = append(problems, "Service incompleto: hacen falta desde, hasta y vencimiento de pago")
		case day(s.From).After(day(s.To)):
			problems = append(problems, "el período del servicio empieza después de terminar")
		case day(s.DueDate).Before(day(date)):
			problems = append(problems, "el vencimiento de pago no puede ser anterior a la fecha del comprobante")
		}
	}

	switch inv.Kind {
	case Regular:
		if inv.Related != nil || inv.RelatedPeriod != nil {
			problems = append(problems, "una factura no lleva comprobante asociado (Related) ni período (RelatedPeriod)")
		}
	case CreditNote, DebitNote:
		switch r, p := inv.Related, inv.RelatedPeriod; {
		case r == nil && p == nil:
			problems = append(problems, fmt.Sprintf("una %s exige Related (el comprobante que ajusta) o RelatedPeriod (el período)", inv.Kind.Label()))
		case r != nil && p != nil:
			problems = append(problems, "Related y RelatedPeriod a la vez: indicar uno solo")
		case r != nil && r.Class != class:
			problems = append(problems, fmt.Sprintf("la nota es clase %s y el comprobante asociado es clase %s: deben coincidir", class, r.Class))
		case r != nil && (r.PointOfSale <= 0 || r.Number <= 0):
			problems = append(problems, "Related incompleto: faltan punto de venta o número")
		case p != nil && (p.From.IsZero() || p.To.IsZero()):
			problems = append(problems, "RelatedPeriod incompleto: hacen falta desde y hasta")
		case p != nil && day(p.From).After(day(p.To)):
			problems = append(problems, "RelatedPeriod empieza después de terminar")
		case p != nil && day(p.To).After(day(date)):
			problems = append(problems, "RelatedPeriod no puede terminar después de la fecha de la nota")
		}
	default:
		problems = append(problems, fmt.Sprintf("tipo de comprobante desconocido %d", inv.Kind))
	}

	days := int(math.Round(day(date).Sub(day(now)).Hours() / 24))
	limit := 5
	if inv.Concept != Products {
		limit = 10
	}
	switch {
	case days < -limit || days > limit:
		problems = append(problems, fmt.Sprintf("la fecha %s está fuera de la ventana de ±%d días que admite ARCA", day(date).Format(time.DateOnly), limit))
	case inv.Concept == Products && days > 0 && (date.Month() != now.Month() || date.Year() != now.Year()):
		problems = append(problems, "la fecha del comprobante no puede pasar al mes siguiente")
	}

	if a.total <= 0 {
		problems = append(problems, "el total debe ser mayor que 0")
	}
	if inv.ExpectedTotal != 0 && math.Abs(inv.ExpectedTotal-pesos(a.total)) > 0.01+1e-9 {
		problems = append(problems, fmt.Sprintf("el total esperado %.2f no coincide con el calculado %.2f", inv.ExpectedTotal, pesos(a.total)))
	}

	switch {
	case inv.PointOfSale <= 0:
		problems = append(problems, "falta el punto de venta")
	case len(iss.PointsOfSale) == 0:
		warnings = append(warnings, fmt.Sprintf("ARCA no informó puntos de venta habilitados: no se pudo verificar el %d", inv.PointOfSale))
	default:
		found := false
		for _, p := range iss.PointsOfSale {
			if p.Number == inv.PointOfSale {
				found = true
				if why := p.Reason(); why != "" {
					problems = append(problems, fmt.Sprintf("el punto de venta %d no sirve para emitir: %s", p.Number, why))
				}
			}
		}
		if !found {
			problems = append(problems, fmt.Sprintf("el punto de venta %d no está habilitado para web services en ARCA", inv.PointOfSale))
		}
	}

	if class == ClassA && monotaxCategories[c.Tax.Category] {
		warnings = append(warnings, "factura A a un monotributista: ARCA agrega la leyenda sobre el crédito fiscal (observación 10217); imprimirla desde Notes")
	}
	return warnings, problems
}
