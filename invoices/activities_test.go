package invoices

import (
	"context"
	"testing"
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
