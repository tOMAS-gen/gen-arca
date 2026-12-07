package customers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/tOMAS-gen/gen-arca/padron/a13"
	"github.com/tOMAS-gen/gen-arca/padron/a4"
	"github.com/tOMAS-gen/gen-arca/padron/constancia"
)

// ErrNotFound: ARCA no tiene registrada la CUIT/CUIL o el documento consultado.
var ErrNotFound = errors.New("customers: cliente no encontrado en ARCA")

// UndeterminedError: se encontró al cliente pero su condición frente al IVA no se
// puede determinar con certeza (datos contradictorios, clave inactiva, CUIT
// cancelada, persona jurídica sin IVA…). Customer trae los datos que sí se
// obtuvieron (nombre, domicilio) con Tax.Category = Unknown, para que el sistema
// complete la condición a mano.
type UndeterminedError struct {
	Customer Customer
	Reasons  []string
}

func (e *UndeterminedError) Error() string {
	return fmt.Sprintf("customers: no se puede determinar la condición frente al IVA de %s: %s",
		e.Customer.TaxID, strings.Join(e.Reasons, "; "))
}

// MultipleError: el documento corresponde a más de una CUIT/CUIL y no se puede
// elegir una sola. Customers trae las que se resolvieron y Undetermined las dudosas
// (con sus datos y motivos), para que el sistema elija.
type MultipleError struct {
	Customers    []Customer
	Undetermined []*UndeterminedError
}

func (e *MultipleError) Error() string {
	var ids []string
	for _, c := range e.Customers {
		ids = append(ids, c.TaxID.String())
	}
	for _, u := range e.Undetermined {
		ids = append(ids, u.Customer.TaxID.String()+" (condición dudosa)")
	}
	return "customers: el documento corresponde a varias claves: " + strings.Join(ids, ", ")
}

// Impuestos y estados de ARCA que definen la condición frente al IVA.
const (
	taxMonotax   = 20 // MONOTRIBUTO
	taxVAT       = 30 // IVA
	taxVATExempt = 32 // IVA EXENTO
)

// Categorías de monotributo social (manual constancia de inscripción, validaciones DFE).
var socialMonotaxCategories = map[int]bool{61: true, 98: true, 99: true, 100: true, 101: true, 102: true, 103: true, 104: true}

func isSocialMonotax(id int, desc string) bool {
	return socialMonotaxCategories[id] || strings.Contains(strings.ToUpper(desc), "MONOTRIBUTO SOCIAL")
}

// facts es lo que importa para clasificar, venga de la fuente que venga.
type facts struct {
	kind         Kind
	active       bool
	monotax      bool    // impuesto 20 activo
	vat          bool    // impuesto 30 activo
	vatExempt    bool    // impuesto 32 activo, o 30 en estado EXENTO
	category     *catRef // categoría de monotributo activa
	categoryOnly bool    // la fuente informa categorías sin necesitar el impuesto 20 (constancia)
}

type catRef struct {
	id   int
	desc string
}

// classify aplica las reglas. decided=false significa que la fuente no alcanzó para
// decidir (no hay IVA ni monotributo) y conviene consultar otra.
func classify(f facts) (cat Category, reasons []string, decided bool) {
	if !f.active {
		return Unknown, []string{"la clave está inactiva en ARCA"}, true
	}
	if f.category != nil {
		if !f.monotax && !f.categoryOnly {
			return Unknown, []string{fmt.Sprintf("tiene categoría de monotributo activa (%s) sin el impuesto de monotributo activo", f.category.desc)}, true
		}
		if f.vat {
			return Unknown, []string{"tiene IVA y monotributo activos a la vez"}, true
		}
		if isSocialMonotax(f.category.id, f.category.desc) {
			return SocialMonotax, nil, true
		}
		return Monotax, nil, true
	}
	if f.monotax {
		return Unknown, []string{"tiene monotributo activo sin categoría"}, true
	}
	if f.vat {
		return RegisteredVAT, nil, true
	}
	if f.vatExempt {
		return Exempt, nil, true
	}
	return Unknown, nil, false
}

// noTaxFallback decide cuando ninguna fuente muestra IVA ni monotributo.
func noTaxFallback(k Kind) (Category, []string) {
	if k == Person {
		return FinalConsumer, nil
	}
	return Unknown, []string{"persona jurídica sin IVA ni monotributo activo: definir la condición a mano (ej. IVA No Alcanzado)"}
}

// --- constancia de inscripción ---

// constanciaBlocking son los errores de la constancia que impiden facturar (los
// reconoce el conector); el resto no afecta la condición frente al IVA.
func constanciaBlocking(e *constancia.ErrorConstancia) []string { return e.Blocking() }

func customerFromConstancia(g *constancia.DatosGenerales) Customer {
	c := Customer{
		Name:  personName(g.TipoPersona, g.Nombre, g.Apellido, g.RazonSocial),
		Kind:  kindOf(g.TipoPersona),
		TaxID: TaxID{Type: idTypeOf(g.TipoClave), Number: g.IDPersona},
		Tax:   TaxProfile{Active: g.EstadoClave == "ACTIVO"},
	}
	if d := g.DomicilioFiscal; d != nil {
		c.Address = Address{Street: d.Direccion, City: d.Localidad, Province: d.DescripcionProvincia, ProvinceID: d.IDProvincia, PostalCode: d.CodPostal}
	}
	return c
}

func factsFromConstancia(p *constancia.Persona) facts {
	g := p.DatosGenerales
	f := facts{kind: kindOf(g.TipoPersona), active: g.EstadoClave == "ACTIVO", categoryOnly: true}
	if rg := p.DatosRegimenGeneral; rg != nil {
		for _, i := range rg.Impuestos {
			if i.EstadoImpuesto != "AC" {
				continue
			}
			switch i.IDImpuesto {
			case taxVAT:
				f.vat = true
			case taxVATExempt:
				f.vatExempt = true
			}
		}
	}
	if m := p.DatosMonotributo; m != nil {
		for _, i := range m.Impuestos {
			if i.IDImpuesto == taxMonotax && i.EstadoImpuesto == "AC" {
				f.monotax = true
			}
		}
		if c := m.CategoriaMonotributo; c != nil {
			f.category = &catRef{id: c.IDCategoria, desc: c.DescripcionCategoria}
		}
	}
	return f
}

// --- padrón alcance 4 ---

func customerFromA4(p *a4.Persona) Customer {
	c := Customer{
		Name:  personName(p.TipoPersona, p.Nombre, p.Apellido, p.RazonSocial),
		Kind:  kindOf(p.TipoPersona),
		TaxID: TaxID{Type: idTypeOf(p.TipoClave), Number: p.IDPersona},
		Tax:   TaxProfile{Active: p.EstadoClave == "ACTIVO"},
	}
	// Domicilio fiscal; si no tiene (ej. CUIL de consumidor final), el legal/real.
	for _, tipo := range []string{"FISCAL", "LEGAL/REAL"} {
		for _, d := range p.Domicilios {
			if d.TipoDomicilio == tipo {
				c.Address = Address{Street: d.Direccion, City: d.Localidad, Province: d.DescripcionProvincia, ProvinceID: d.IDProvincia, PostalCode: d.CodPostal}
				return c
			}
		}
	}
	return c
}

func factsFromA4(p *a4.Persona) facts {
	f := facts{kind: kindOf(p.TipoPersona), active: p.EstadoClave == "ACTIVO"}
	for _, i := range p.Impuestos {
		switch {
		case i.IDImpuesto == taxMonotax && i.Estado == "ACTIVO":
			f.monotax = true
		case i.IDImpuesto == taxVAT && i.Estado == "ACTIVO":
			f.vat = true
		case i.IDImpuesto == taxVAT && i.Estado == "EXENTO",
			i.IDImpuesto == taxVATExempt && i.Estado == "ACTIVO":
			f.vatExempt = true
		}
	}
	for _, c := range p.Categorias {
		if c.IDImpuesto == taxMonotax && c.Estado == "ACTIVO" {
			f.category = &catRef{id: c.IDCategoria, desc: c.DescripcionCategoria}
		}
	}
	return f
}

// --- padrón alcance 13 ---

// customerFromA13 arma el cliente con los datos del alcance 13. Solo se usa cuando el
// alcance 4 no está autorizado y la constancia no tenía a la persona: no trae impuestos.
func customerFromA13(p *a13.Persona) Customer {
	c := Customer{
		Name:  personName(p.TipoPersona, p.Nombre, p.Apellido, p.RazonSocial),
		Kind:  kindOf(p.TipoPersona),
		TaxID: TaxID{Type: idTypeOf(p.TipoClave), Number: p.IDPersona},
		Tax:   TaxProfile{Active: p.EstadoClave == "ACTIVO"},
	}
	for _, tipo := range []string{"FISCAL", "LEGAL/REAL"} {
		for _, d := range p.Domicilios {
			if d.TipoDomicilio == tipo {
				c.Address = Address{Street: d.Direccion, City: d.Localidad, Province: d.DescripcionProvincia, ProvinceID: d.IDProvincia, PostalCode: d.PostalCode()}
				return c
			}
		}
	}
	return c
}

// --- comunes ---

func kindOf(tipoPersona string) Kind {
	if tipoPersona == "JURIDICA" {
		return Company
	}
	return Person
}

func idTypeOf(tipoClave string) IDType {
	switch tipoClave {
	case "CUIL":
		return CUIL
	case "CDI":
		return CDI
	}
	return CUIT
}

func personName(tipoPersona, nombre, apellido, razonSocial string) string {
	if tipoPersona == "JURIDICA" || (razonSocial != "" && nombre == "" && apellido == "") {
		return strings.TrimSpace(razonSocial)
	}
	return strings.TrimSpace(strings.TrimSpace(apellido) + " " + strings.TrimSpace(nombre))
}
