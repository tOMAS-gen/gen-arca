package invoices

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/customers"
)

// El ejemplo de la especificación oficial de ARCA es el test: mismos datos → mismo texto,
// carácter por carácter. El ejemplo usa la dirección vieja del micrositio
// (afip.gob.ar); la librería usa la que la especificación da como {URL} (QRURL).
func TestQREjemploDeLaEspecificacion(t *testing.T) {
	raw, err := os.ReadFile("testdata/qr-especificacion.json")
	if err != nil {
		t.Fatal(err)
	}
	var ex struct{ JSON, Base, Text string }
	if err := json.Unmarshal(raw, &ex); err != nil {
		t.Fatal(err)
	}
	d := QRData{
		Version: 1, Date: "2020-10-13", CUIT: 30000000007, PointOfSale: 10, Type: 1, Number: 94,
		Total: 12100, Currency: "DOL", Rate: 65, ReceiverDocType: 80, ReceiverDoc: 20000000001,
		AuthType: "E", AuthCode: 70417054367476,
	}
	if b, _ := json.Marshal(d); string(b) != ex.JSON {
		t.Errorf("JSON:\n%s\nquiero\n%s", b, ex.JSON)
	}
	got, err := qrText(ex.Base, d)
	if err != nil || got != ex.Text {
		t.Errorf("texto del QR:\n%s\nquiero\n%s (%v)", got, ex.Text, err)
	}
	if QRURL != "https://www.arca.gob.ar/fe/qr/" {
		t.Errorf("QRURL = %q", QRURL)
	}
}

func issuedFor(class Class, kind Kind, doc customers.TaxID, total float64) Issued {
	return Issued{
		Ref: Ref{Class: class, Kind: kind, PointOfSale: 3, Number: 1234}, CAE: "75123456789012",
		Date:   time.Date(2026, 11, 11, 0, 0, 0, 0, arca.ART),
		Totals: Totals{Class: class, Type: typeCode(class, kind), Total: total}, Customer: doc, IssuerCUIT: 20436823658,
	}
}

func decodeQR(t *testing.T, q *QR) map[string]any {
	t.Helper()
	p, ok := strings.CutPrefix(q.Text, QRURL+"?p=")
	if !ok {
		t.Fatalf("dirección: %s", q.Text)
	}
	b, err := base64.StdEncoding.DecodeString(p)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// Factura, nota de crédito y nota de débito, clases A, B y C: el tipo del QR es el código
// de ARCA (Totals.Type). Moneda PES, cotización 1, CAE ("E").
func TestQRTiposDeComprobante(t *testing.T) {
	cuit := customers.TaxID{Type: customers.CUIT, Number: 20002460123}
	for _, class := range []Class{ClassA, ClassB, ClassC} {
		for _, kind := range []Kind{Regular, CreditNote, DebitNote} {
			q, err := issuedFor(class, kind, cuit, 184.05).QR()
			if err != nil {
				t.Fatalf("%s %s: %v", class, kind, err)
			}
			m := decodeQR(t, q)
			want := map[string]any{
				"ver": 1.0, "fecha": "2026-11-11", "cuit": 20436823658.0, "ptoVta": 3.0, "tipoCmp": float64(typeCode(class, kind)),
				"nroCmp": 1234.0, "importe": 184.05, "moneda": "PES", "ctz": 1.0, "tipoDocRec": 80.0, "nroDocRec": 20002460123.0,
				"tipoCodAut": "E", "codAut": 75123456789012.0,
			}
			for k, v := range want {
				if m[k] != v {
					t.Errorf("%s %s: %s = %v, quiero %v", class, kind, k, m[k], v)
				}
			}
			if len(m) != len(want) || q.Data.Type != typeCode(class, kind) {
				t.Errorf("%s %s: campos de más: %v", class, kind, m)
			}
		}
	}
}

// Consumidor final sin identificar: el documento del receptor va «de corresponder»
// (especificación), así que no va. Con DNI, sí.
func TestQRReceptor(t *testing.T) {
	q, err := issuedFor(ClassB, Regular, customers.TaxID{Type: customers.None}, 1000).QR()
	if err != nil {
		t.Fatal(err)
	}
	if m := decodeQR(t, q); m["tipoDocRec"] != nil || m["nroDocRec"] != nil {
		t.Errorf("sin identificar: %v", m)
	}
	q, _ = issuedFor(ClassB, Regular, customers.TaxID{Type: customers.DNI, Number: 30111222}, 1000).QR()
	if m := decodeQR(t, q); m["tipoDocRec"] != 96.0 || m["nroDocRec"] != 30111222.0 {
		t.Errorf("con DNI: %v", m)
	}
	// Importe entero sin decimales, como en el ejemplo de la especificación.
	if !strings.Contains(q.Data.Currency, "PES") || decodeQR(t, q)["importe"] != 1000.0 {
		t.Errorf("importe: %+v", q.Data)
	}
}

// Sin conexión, con un Issued guardado como JSON: una reimpresión no llama a ARCA. Un
// JSON guardado sin la CUIT del emisor no alcanza.
func TestQRDesdeJSONGuardado(t *testing.T) {
	orig := issuedFor(ClassC, Regular, customers.TaxID{Type: customers.None}, 50)
	b, _ := json.Marshal(orig)
	var back Issued
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	q1, err1 := orig.QR()
	q2, err2 := back.QR()
	if err1 != nil || err2 != nil || q1.Text != q2.Text {
		t.Errorf("QR desde JSON: %v %v\n%v\n%v", err1, err2, q1, q2)
	}
	back.IssuerCUIT = 0
	if _, err := back.QR(); err == nil || !strings.Contains(err.Error(), "CUIT del emisor") {
		t.Errorf("sin CUIT: %v", err)
	}
	back = orig
	back.CAE = ""
	if _, err := back.QR(); err == nil {
		t.Error("sin CAE: esperaba error")
	}
	back = orig
	back.CAEA = true
	if q, _ := back.QR(); q.Data.AuthType != "A" {
		t.Errorf("CAEA: %+v", q.Data)
	}
}

// Issue y Get dejan en Issued lo que el QR necesita.
func TestQRDeIssueYGet(t *testing.T) {
	f := &fakeARCA{consulta: "FECompConsultar.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	res, err := s.Issue(context.Background(), Invoice{PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""), Items: []Item{{Description: "x", Quantity: 1, UnitPrice: 10}}})
	if err != nil {
		t.Fatal(err)
	}
	q, err := res.QR()
	if err != nil || q.Data.CUIT != 20436823658 || q.Data.Type != 11 || q.Data.AuthCode != 75123456789012 || q.Data.Total != 10 || q.Data.Date != "2026-10-18" {
		t.Errorf("QR de Issue: %+v %v", q, err)
	}
	got, err := s.Get(context.Background(), Ref{Class: ClassA, PointOfSale: 12, Number: 1})
	if err != nil {
		t.Fatal(err)
	}
	q, err = got.QR()
	if err != nil || q.Data.Type != 1 || q.Data.ReceiverDocType != 80 || q.Data.ReceiverDoc != 20111111112 || q.Data.Total != 184.05 || q.Data.AuthType != "E" || q.Data.Date != "2010-09-03" {
		t.Errorf("QR de Get: %+v %v", q, err)
	}
}
