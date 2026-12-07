package invoices

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/tOMAS-gen/gen-arca/customers"
)

func TestActivities(t *testing.T) {
	f := &fakeARCA{}
	s := newService(t, f, Config{})
	acts, err := s.Activities(context.Background())
	if err != nil || len(acts) != 2 {
		t.Fatalf("Activities: %+v %v", acts, err)
	}
	if acts[0].Code != 620100 || !acts[0].Main || acts[0].Description == "" || acts[1].Code != 477310 || acts[1].Main {
		t.Errorf("actividades: %+v", acts)
	}
	if _, err := s.Activities(context.Background()); err != nil || f.calls["FEParamGetActividades"] != 2 {
		t.Errorf("no se guarda en memoria: llamadas %d", f.calls["FEParamGetActividades"])
	}

	f.noActivities = true
	acts, err = s.Activities(context.Background())
	if err != nil || acts == nil || len(acts) != 0 {
		t.Errorf("sin actividades (602): %+v %v", acts, err)
	}
}

func TestIssueConActividad(t *testing.T) {
	f := &fakeARCA{last: 7}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	inv := Invoice{
		PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""), PricesIncludeVAT: true, Activity: 477310,
		Items: []Item{{Description: "Mouse", Quantity: 1, UnitPrice: 1000, VAT: 21}},
	}
	if _, err := s.Issue(context.Background(), inv); err != nil {
		t.Fatal(err)
	}
	wantIn(t, f.requests["FECAESolicitar"], `<Actividades><Actividad><Id>477310</Id></Actividad></Actividades>`)

	inv.Activity = 0
	if _, err := s.Issue(context.Background(), inv); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(f.requests["FECAESolicitar"], "<Actividades>") {
		t.Error("sin actividad no se manda el contenedor")
	}

	inv.Activity = 1234567
	var verr *ValidationError
	if _, err := s.Preview(context.Background(), inv); !errors.As(err, &verr) {
		t.Errorf("actividad de más de 6 dígitos: %v", err)
	}
}
