package invoices

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/customers"
	"github.com/tOMAS-gen/gen-arca/wsfe"
)

// Con el testdata de ARCA: el PV 1 está activo y sirve; el PV 2 está dado de baja el
// 31/01/2020, bloqueado y es de CAEA. Los dos siguen en la lista.
func TestIssuerFechaDeBajaYCAEA(t *testing.T) {
	f := &fakeARCA{ptos: "FEParamGetPtosVenta.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	iss, err := s.Issuer(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(iss.PointsOfSale) != 2 {
		t.Fatalf("puntos de venta: %+v", iss.PointsOfSale)
	}
	p1, p2 := iss.PointsOfSale[0], iss.PointsOfSale[1]
	if p1.Number != 1 || p1.Closed || !p1.ClosedOn.IsZero() || !p1.Usable() || p1.Reason() != "" {
		t.Errorf("PV 1: %+v (%s)", p1, p1.Reason())
	}
	want := time.Date(2020, 1, 31, 0, 0, 0, 0, arca.ART)
	if p2.Number != 2 || !p2.Closed || !p2.ClosedOn.Equal(want) || !p2.Blocked || p2.Kind != EmissionCAEA || p2.Usable() {
		t.Errorf("PV 2: %+v", p2)
	}
	for _, part := range []string{"bloqueado", "dado de baja el 31/01/2020", "CAEA"} {
		if !strings.Contains(p2.Reason(), part) {
			t.Errorf("PV 2: el motivo %q no dice %q", p2.Reason(), part)
		}
	}
}

func TestPointOfSaleFechaDeBaja(t *testing.T) {
	for _, c := range []struct {
		fch            string
		closed, usable bool
	}{
		{"NULL", false, true},
		{"null", false, true},
		{"", false, true},
		{" NULL ", false, true},
		{"20240315", true, false},
		{"2024-03-15", true, false}, // ilegible: nunca «activo» en silencio
		{"basura", true, false},
	} {
		p := pointOfSale(wsfe.PtoVenta{Nro: 3, EmisionTipo: "CAE", Bloqueado: "N", FchBaja: c.fch})
		if p.Closed != c.closed || p.Usable() != c.usable {
			t.Errorf("FchBaja %q: %+v (%s)", c.fch, p, p.Reason())
		}
		if c.closed && !strings.Contains(p.Reason(), "dado de baja") {
			t.Errorf("FchBaja %q: motivo %q", c.fch, p.Reason())
		}
	}
	if p := pointOfSale(wsfe.PtoVenta{Nro: 3, EmisionTipo: "CAE", FchBaja: "basura"}); !strings.Contains(p.Reason(), "ilegible") {
		t.Errorf("fecha ilegible: %q", p.Reason())
	}
	// Tipo de emisión: CAEA y desconocidos no sirven; un sufijo no cambia el tipo.
	for kind, usable := range map[string]bool{"CAE": true, "cae": true, "CAE - Ws": true, "CAEA": false, "CAEA - Ws": false, "": false, "OTRO": false} {
		if p := pointOfSale(wsfe.PtoVenta{Nro: 3, EmisionTipo: kind, Bloqueado: "N", FchBaja: "NULL"}); p.Usable() != usable {
			t.Errorf("EmisionTipo %q: usable %v (%s)", kind, p.Usable(), p.Reason())
		}
	}
}

// Preview e Issue frenan un PV dado de baja o de CAEA con el motivo, sin llamar a ARCA.
func TestValidaPuntoDeVentaDeBajaOCAEA(t *testing.T) {
	c := customers.NewFinalConsumer(0, "")
	iss := &Issuer{CUIT: mono.CUIT, Category: mono.Category, Classes: mono.Classes, PointsOfSale: []PointOfSale{
		{Number: 1, Kind: "CAE"},
		{Number: 4, Kind: "CAE", Closed: true, ClosedOn: time.Date(2025, 6, 30, 0, 0, 0, 0, arca.ART)},
		{Number: 5, Kind: "CAEA"},
		{Number: 6, Kind: "CAE", Closed: true},
	}}
	for pos, want := range map[int]string{4: "dado de baja el 30/06/2025", 5: "CAEA", 6: "ilegible"} {
		if _, p := problemsOf(t, iss, Invoice{Customer: c, PointOfSale: pos}, ClassC, time.Time{}); !hasProblem(p, want) {
			t.Errorf("PV %d: %v; quiero %q", pos, p, want)
		}
	}
	// Por el servicio: el PV 2 del testdata (baja, bloqueado, CAEA).
	f := &fakeARCA{ptos: "FEParamGetPtosVenta.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	inv := Invoice{PointOfSale: 2, Customer: c, Items: []Item{{Description: "x", Quantity: 1, UnitPrice: 10}}}
	var ve *ValidationError
	if _, err := s.Preview(context.Background(), inv); !errors.As(err, &ve) || !strings.Contains(err.Error(), "dado de baja el 31/01/2020") || !strings.Contains(err.Error(), "CAEA") {
		t.Errorf("Preview PV 2: %v", err)
	}
	if _, err := s.Issue(context.Background(), inv); !errors.As(err, &ve) || f.calls["FECAESolicitar"] != 0 {
		t.Errorf("Issue PV 2: %v (enviados %d)", err, f.calls["FECAESolicitar"])
	}
	// El PV 1 sirve.
	inv.PointOfSale = 1
	if _, err := s.Preview(context.Background(), inv); err != nil {
		t.Errorf("Preview PV 1: %v", err)
	}
}

// Con la lista vacía (homologación) sigue el aviso y se puede emitir.
func TestListaDePuntosDeVentaVacia(t *testing.T) {
	s := newService(t, &fakeARCA{}, Config{IssuerCategory: customers.Monotax})
	tot, err := s.Preview(context.Background(), Invoice{PointOfSale: 7, Customer: customers.NewFinalConsumer(0, ""), Items: []Item{{Description: "x", Quantity: 1, UnitPrice: 10}}})
	if err != nil || len(tot.Warnings) == 0 || !strings.Contains(tot.Warnings[0], "no informó puntos de venta") {
		t.Errorf("lista vacía: %+v %v", tot, err)
	}
}

// El JSON conserva los campos de antes y suma los nuevos.
func TestPointOfSaleJSON(t *testing.T) {
	b, _ := json.Marshal(PointOfSale{Number: 1, Kind: "CAE"})
	if string(b) != `{"number":1,"blocked":false,"kind":"CAE"}` {
		t.Errorf("JSON: %s", b)
	}
	b, _ = json.Marshal(PointOfSale{Number: 2, Blocked: true, Kind: "CAEA", Closed: true, ClosedOn: time.Date(2020, 1, 31, 0, 0, 0, 0, arca.ART)})
	for _, part := range []string{`"number":2`, `"blocked":true`, `"kind":"CAEA"`, `"closed":true`, `"closedOn":"2020-01-31T00:00:00-03:00"`} {
		if !strings.Contains(string(b), part) {
			t.Errorf("JSON %s sin %s", b, part)
		}
	}
}

// RefreshIssuer vuelve a consultar sin esperar la hora de Issuer.
func TestRefreshIssuer(t *testing.T) {
	f := &fakeARCA{ptos: "FEParamGetPtosVenta.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	ctx := context.Background()
	s.Issuer(ctx)
	s.Issuer(ctx)
	if f.calls["FEParamGetPtosVenta"] != 1 {
		t.Fatalf("Issuer debería recordar: %d consultas", f.calls["FEParamGetPtosVenta"])
	}
	f.ptos = ""
	iss, err := s.RefreshIssuer(ctx)
	if err != nil || f.calls["FEParamGetPtosVenta"] != 2 || len(iss.PointsOfSale) != 0 {
		t.Fatalf("RefreshIssuer: %+v %v (%d consultas)", iss, err, f.calls["FEParamGetPtosVenta"])
	}
	// Lo nuevo queda recordado.
	if iss2, _ := s.Issuer(ctx); len(iss2.PointsOfSale) != 0 || f.calls["FEParamGetPtosVenta"] != 2 {
		t.Errorf("después de RefreshIssuer: %+v (%d consultas)", iss2, f.calls["FEParamGetPtosVenta"])
	}
}

// Si la relectura falla, RefreshIssuer devuelve el error y la caché sigue con el emisor
// bueno de antes: las emisiones siguientes no quedan sin emisor.
func TestRefreshIssuerFallidoConservaLaCache(t *testing.T) {
	f := &fakeARCA{ptos: "FEParamGetPtosVenta.xml"}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	ctx := context.Background()
	if _, err := s.Issuer(ctx); err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	f.broken = map[string]bool{"FEParamGetPtosVenta": true}
	f.mu.Unlock()
	if iss, err := s.RefreshIssuer(ctx); err == nil {
		t.Fatalf("RefreshIssuer con ARCA caído: %+v sin error", iss)
	}
	f.mu.Lock()
	before := f.calls["FEParamGetPtosVenta"]
	f.mu.Unlock()
	iss, err := s.Issuer(ctx)
	f.mu.Lock()
	after := f.calls["FEParamGetPtosVenta"]
	f.mu.Unlock()
	if err != nil || len(iss.PointsOfSale) != 2 || after != before {
		t.Errorf("después del refresh fallido: %+v %v (consultas %d → %d)", iss, err, before, after)
	}
}

// Una lectura de Issuer que empezó antes de RefreshIssuer y termina después no pisa la
// caché con sus datos viejos.
func TestLecturaViejaNoPisaElRefresh(t *testing.T) {
	release := make(chan struct{})
	started := make(chan struct{})
	f := &fakeARCA{ptosFor: func(n int) string {
		if n == 1 { // la lectura vieja: espera a que termine el refresh
			close(started)
			<-release
			return "FEParamGetPtosVenta.xml" // dos puntos de venta: lo de antes
		}
		return "" // el refresh: lista vacía, lo nuevo
	}}
	s := newService(t, f, Config{IssuerCategory: customers.Monotax})
	ctx := context.Background()
	done := make(chan *Issuer)
	go func() {
		iss, err := s.Issuer(ctx)
		if err != nil {
			t.Error(err)
		}
		done <- iss
	}()
	<-started
	fresh, err := s.RefreshIssuer(ctx)
	if err != nil || len(fresh.PointsOfSale) != 0 {
		t.Fatalf("RefreshIssuer: %+v %v", fresh, err)
	}
	close(release)
	if old := <-done; old == nil || len(old.PointsOfSale) != 2 {
		t.Fatalf("la lectura vieja devuelve lo que leyó: %+v", old)
	}
	iss, err := s.Issuer(ctx)
	f.mu.Lock()
	calls := f.calls["FEParamGetPtosVenta"]
	f.mu.Unlock()
	if err != nil || len(iss.PointsOfSale) != 0 || calls != 2 {
		t.Errorf("la caché quedó con la lectura vieja: %+v %v (%d consultas)", iss, err, calls)
	}
}
