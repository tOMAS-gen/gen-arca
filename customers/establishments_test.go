package customers

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/tOMAS-gen/gen-arca/internal/testhook"
)

func a4Service(t *testing.T, a4URL string) *Service {
	t.Helper()
	return New(fakeAuth{}, Config{CUIT: 20436823658, TestHook: testhook.URLs(nil, map[testhook.Service]string{
		testhook.A4: a4URL, testhook.Constancia: "http://127.0.0.1:0", testhook.A13: "http://127.0.0.1:0",
	})})
}

// El testdata de A4 tiene un domicilio fiscal, uno legal y dos establecimientos (en el
// XML, el de orden 2 primero): vuelven solo los dos establecimientos, por orden de ARCA,
// con el dato adicional.
func TestEstablishments(t *testing.T) {
	s := a4Service(t, fileServer(t, "../padron/a4/testdata/getPersona.xml", nil))
	got, err := s.Establishments(context.Background(), 20002460123)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("establecimientos: %+v", got)
	}
	e1, e2 := got[0], got[1]
	if e1.Number != 1 || e1.Address.Street != "CHARCAS 4321" || e1.Address.City != "PALERMO" || e1.Address.PostalCode != "1425" ||
		e1.Address.Province != "CIUDAD AUTONOMA BUENOS AIRES" || e1.Detail != "ESQ. SALGUERO" || e1.DetailKind != "ESQUINA" {
		t.Errorf("establecimiento 1: %+v", e1)
	}
	if e2.Number != 2 || e2.Address.Street != "MANSILLA 3037" || e2.Detail != "" {
		t.Errorf("establecimiento 2: %+v", e2)
	}
}

func TestEstablishmentsSinNinguno(t *testing.T) {
	sin := withoutEstablishments(mustRead(t, "../padron/a4/testdata/getPersona.xml"))
	if strings.Contains(sin, "LOCALES") || !strings.Contains(sin, "FISCAL") {
		t.Fatalf("no se pudo armar el fixture sin establecimientos: %s", sin)
	}
	s := a4Service(t, routeServer(t, map[string]string{"20002460123": sin}, nil))
	got, err := s.Establishments(context.Background(), 20002460123)
	if err != nil || got == nil || len(got) != 0 {
		t.Errorf("sin establecimientos: %+v %v; quiero lista vacía sin error", got, err)
	}
}

func TestEstablishmentsNoExiste(t *testing.T) {
	// routeServer responde «No existe persona con ese Id» a cualquier otra CUIT.
	s := a4Service(t, routeServer(t, map[string]string{}, nil))
	if _, err := s.Establishments(context.Background(), 20002460123); !errors.Is(err, ErrNotFound) {
		t.Errorf("CUIT inexistente: %v", err)
	}
	if _, err := s.Establishments(context.Background(), 123); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("CUIT inválida: %v", err)
	}
}

// El Customer de siempre no cambia: Find y ByTaxID toman el domicilio fiscal aunque haya
// establecimientos.
func TestCustomerNoCambiaConEstablecimientos(t *testing.T) {
	s := a4Service(t, fileServer(t, "../padron/a4/testdata/getPersona.xml", nil))
	r, err := s.a4.GetPersona(context.Background(), 20002460123)
	if err != nil {
		t.Fatal(err)
	}
	if c := customerFromA4(r.Persona); c.Address.Street != "CALLE FALSA 123" || c.Address.PostalCode != "1425" {
		t.Errorf("domicilio del cliente: %+v", c.Address)
	}
}

// withoutEstablishments saca del XML de A4 los domicilios de locales y establecimientos.
func withoutEstablishments(xml string) string {
	parts := strings.Split(xml, "<domicilio>")
	out := parts[0]
	for _, p := range parts[1:] {
		if end := strings.Index(p, "</domicilio>"); end >= 0 && strings.Contains(p[:end], "LOCALES Y ESTABLECIMIENTOS") {
			out += p[end+len("</domicilio>"):]
			continue
		}
		out += "<domicilio>" + p
	}
	return out
}
