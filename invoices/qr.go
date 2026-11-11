package invoices

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/tOMAS-gen/gen-arca/arca"
)

// QRURL es la dirección base del código QR de los comprobantes electrónicos (RG 4892,
// especificación técnica de ARCA: «{URL}=https://www.arca.gob.ar/fe/qr/»). Es fija,
// como las direcciones de los servicios.
const QRURL = "https://www.arca.gob.ar/fe/qr/"

// QRVersion es la versión del formato de datos del QR (especificación, «versión 1»).
const QRVersion = 1

// QR es el código QR del comprobante (RG 4892): los datos y el texto que se codifica.
// La librería no dibuja la imagen: la arma quien imprime, con Text.
type QR struct {
	// Text es lo que se codifica en el QR: QRURL + "?p=" + los datos en JSON y Base64
	// (la especificación lo llama «texto codificado en el QR»).
	Text string `json:"text"`
	Data QRData `json:"data"`
}

// QRData son los datos del comprobante que lleva el QR, con los nombres y el orden de la
// especificación de ARCA (versión 1).
type QRData struct {
	Version     int     `json:"ver"`
	Date        string  `json:"fecha"`  // fecha de emisión, AAAA-MM-DD
	CUIT        int64   `json:"cuit"`   // CUIT del emisor
	PointOfSale int     `json:"ptoVta"` // punto de venta
	Type        int     `json:"tipoCmp"`
	Number      int64   `json:"nroCmp"`
	Total       float64 `json:"importe"` // importe total, en la moneda del comprobante
	Currency    string  `json:"moneda"`  // PES
	Rate        float64 `json:"ctz"`     // cotización: 1 en pesos
	// ReceiverDocType y ReceiverDoc son el documento del receptor «de corresponder»: no
	// van con un consumidor final sin identificar (DocTipo 99).
	ReceiverDocType int    `json:"tipoDocRec,omitempty"`
	ReceiverDoc     int64  `json:"nroDocRec,omitempty"`
	AuthType        string `json:"tipoCodAut"` // "E" CAE, "A" CAEA
	AuthCode        int64  `json:"codAut"`     // el CAE (14 dígitos)
}

// QR arma el código QR del comprobante emitido. No llama a ARCA: sirve para uno recién
// emitido (Issue, Cancel, Resolve, Retry) y para uno consultado con Get o guardado como
// JSON, así una reimpresión no depende de la red. Moneda PES y cotización 1: lo único que
// emite la librería. Error si al Issued le falta algo que el QR exige (por ejemplo, un
// JSON guardado sin issuerCuit).
func (i Issued) QR() (*QR, error) {
	var missing []string
	if !arca.ValidCUIT(i.IssuerCUIT) {
		missing = append(missing, fmt.Sprintf("CUIT del emisor válida (issuerCuit %d)", i.IssuerCUIT))
	}
	if i.Ref.PointOfSale <= 0 || i.Ref.Number <= 0 {
		missing = append(missing, "punto de venta y número")
	}
	if i.Date.IsZero() {
		missing = append(missing, "fecha")
	}
	typ := i.Totals.Type
	if typ == 0 {
		typ = typeCode(i.Ref.Class, i.Ref.Kind)
	}
	if typ == 0 {
		missing = append(missing, "tipo de comprobante")
	}
	code, err := strconv.ParseInt(i.CAE, 10, 64)
	if err != nil || len(i.CAE) != 14 {
		missing = append(missing, fmt.Sprintf("código de autorización de 14 dígitos (tiene %q)", i.CAE))
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("invoices: no se puede armar el QR de %s: falta %v", i.Ref, missing)
	}
	d := QRData{
		Version: QRVersion, Date: day(i.Date).Format("2006-01-02"), CUIT: i.IssuerCUIT,
		PointOfSale: i.Ref.PointOfSale, Type: typ, Number: i.Ref.Number,
		Total: pesos(roundCents(rat(i.Totals.Total))), Currency: "PES", Rate: 1,
		AuthType: "E", AuthCode: code,
	}
	if i.CAEA {
		d.AuthType = "A"
	}
	if doc := i.Customer.DocType(); doc != 99 && i.Customer.Number != 0 {
		d.ReceiverDocType, d.ReceiverDoc = doc, i.Customer.Number
	}
	u, err := qrText(QRURL, d)
	if err != nil {
		return nil, err
	}
	return &QR{Text: u, Data: d}, nil
}

// qrText arma el texto del QR: base + "?p=" + JSON en Base64 estándar (con relleno).
func qrText(base string, d QRData) (string, error) {
	b, err := json.Marshal(d)
	if err != nil {
		return "", fmt.Errorf("invoices: QR: %w", err)
	}
	return base + "?p=" + base64.StdEncoding.EncodeToString(b), nil
}
