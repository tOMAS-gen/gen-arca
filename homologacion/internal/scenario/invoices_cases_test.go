package scenario

import (
	"testing"

	"github.com/tOMAS-gen/gen-arca/customers"
	"github.com/tOMAS-gen/gen-arca/invoices"

	"github.com/tOMAS-gen/gen-arca/homologacion/internal/devkit"
)

func TestInvoiceCasesConsistentes(t *testing.T) {
	seen := map[string]bool{}
	k := &devkit.Kit{Pos: 1}
	prev := map[string]*invoices.Issued{"cf-productos": {}, "cf-cuit": {}, "a-ri": {}, "a-mono": {}, "cf-servicios": {}}
	for _, c := range invoiceCases {
		if c.Name == "" || seen[c.Name] {
			t.Errorf("nombre vacío o repetido: %q", c.Name)
		}
		seen[c.Name] = true
		actions := 0
		for _, on := range []bool{c.Build != nil, c.Cancel != "", c.Get != ""} {
			if on {
				actions++
			}
		}
		if actions != 1 {
			t.Errorf("%s: debe tener exactamente una acción (Build, Cancel o Get)", c.Name)
		}
		if (c.Want == "") != (c.Check == nil) {
			t.Errorf("%s: Want y Check van juntos", c.Name)
		}
		if c.Want != "" && c.Verify != nil {
			t.Errorf("%s: un caso negativo no tiene Verify", c.Name)
		}
		if ref := c.Cancel + c.Get; ref != "" && !seen[ref] {
			t.Errorf("%s: depende de %q, que no está antes en la matriz", c.Name, ref)
		}
		if c.Build != nil {
			if inv := c.Build(k, prev); inv == nil {
				t.Errorf("%s: Build devolvió nil con todas las dependencias presentes", c.Name)
			} else if inv.PointOfSale != 1 || len(inv.Items) == 0 {
				t.Errorf("%s: comprobante incompleto: %+v", c.Name, inv)
			}
		}
	}
	// La matriz cubre los dos emisores.
	for _, cat := range []customers.Category{customers.Monotax, customers.RegisteredVAT} {
		n := 0
		for _, c := range invoiceCases {
			if c.applies(cat) {
				n++
			}
		}
		if n < 15 {
			t.Errorf("%s: solo %d casos", cat, n)
		}
	}
}
