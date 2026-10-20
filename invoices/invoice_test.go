package invoices

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/tOMAS-gen/gen-arca/wsfe"
)

func TestEnumsJSON(t *testing.T) {
	type doc struct {
		Kind Kind         `json:"kind"`
		Con  Concept      `json:"concept"`
		Inc  VATInclusion `json:"inc"`
	}
	in := doc{Kind: CreditNote, Con: Services, Inc: Excluded}
	b, err := json.Marshal(in)
	if err != nil || string(b) != `{"kind":"creditNote","concept":"services","inc":"excluded"}` {
		t.Fatalf("marshal: %s %v", b, err)
	}
	var out doc
	if err := json.Unmarshal(b, &out); err != nil || out != in {
		t.Errorf("unmarshal texto: %+v %v", out, err)
	}
	if err := json.Unmarshal([]byte(`{"kind":2,"concept":2,"inc":1}`), &out); err != nil || out != (doc{Kind: DebitNote, Con: Both, Inc: Included}) {
		t.Errorf("unmarshal número: %+v %v", out, err)
	}
	if err := json.Unmarshal([]byte(`{"kind":"recibo"}`), &out); err == nil || !strings.Contains(err.Error(), "recibo") {
		t.Errorf("valor desconocido: %v", err)
	}
	if err := json.Unmarshal([]byte(`{"concept":7}`), &out); err == nil {
		t.Error("número fuera de rango debía fallar")
	}
	if Kind(9).String() != "Kind(9)" || Concept(9).String() != "Concept(9)" || VATInclusion(9).String() != "VATInclusion(9)" || DebitNote.Label() != "Nota de Débito" {
		t.Error("String/Label")
	}
}

func TestTaxKind(t *testing.T) {
	if OtherTax.Code() != 99 || OtherTax.Description() != "Otro" || GrossIncomePerception.Code() != 7 || !strings.Contains(GrossIncomePerception.Description(), "IIBB") || TaxKind(42).Description() != "" {
		t.Error("TaxKind")
	}
}

func TestErrores(t *testing.T) {
	ve := &ValidationError{Problems: []string{"a", "b"}}
	if ve.Error() != "invoices: a; b" {
		t.Errorf("ValidationError: %q", ve.Error())
	}
	rej := &RejectedError{Ref: Ref{Class: ClassB, PointOfSale: 1, Number: 12}, Errors: []wsfe.Message{{Code: 1005, Msg: "pv"}}, Observations: []wsfe.Message{{Code: 10016, Msg: "nro"}}, Events: []wsfe.Message{{Code: 1, Msg: "aviso"}}}
	if !rej.Has(1005) || !rej.Has(10016) || rej.Has(1) || rej.Error() != "invoices: ARCA rechazó Factura B 0001-00000012: 1005: pv; 10016: nro" {
		t.Errorf("RejectedError: %q", rej.Error())
	}
	cause := errors.New("red")
	unc := &UnconfirmedError{Ref: Ref{Class: ClassC, PointOfSale: 1, Number: 8}, Checked: true, Err: cause}
	if !errors.Is(unc, cause) || !strings.Contains(unc.Error(), "Factura C 0001-00000008") || !strings.Contains(unc.Error(), "red") {
		t.Errorf("UnconfirmedError: %q", unc.Error())
	}
	if (&UnconfirmedError{Ref: Ref{Class: ClassC, PointOfSale: 1, Number: 8}, Err: cause}).Error() == unc.Error() {
		t.Error("el mensaje debe distinguir si se verificó o no")
	}
	if (Ref{Class: ClassA, Kind: DebitNote, PointOfSale: 3, Number: 7}).String() != "Nota de Débito A 0003-00000007" {
		t.Error("Ref.String")
	}
}
