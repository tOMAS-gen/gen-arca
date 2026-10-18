package customers

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Category es la condición del cliente frente al IVA. Define qué comprobante
// corresponde (A, B o C) y es dato obligatorio en la factura desde el 01/12/2026
// (RG 5616).
type Category int

// Los valores son los códigos de condición frente al IVA del receptor de ARCA
// (CondicionIVAReceptorId, manual wsfev1).
const (
	Unknown                   Category = 0
	RegisteredVAT             Category = 1  // IVA Responsable Inscripto
	Exempt                    Category = 4  // IVA Sujeto Exento
	FinalConsumer             Category = 5  // Consumidor Final
	Monotax                   Category = 6  // Responsable Monotributo
	NonCategorized            Category = 7  // Sujeto No Categorizado
	ForeignSupplier           Category = 8  // Proveedor del Exterior
	ForeignCustomer           Category = 9  // Cliente del Exterior
	VATReleased               Category = 10 // IVA Liberado – Ley N° 19.640
	SocialMonotax             Category = 13 // Monotributista Social
	NotSubject                Category = 15 // IVA No Alcanzado
	PromotedIndependentWorker Category = 16 // Monotributo Trabajador Independiente Promovido
)

var categoryInfo = map[Category]struct {
	name, desc string
	classes    string // clases de comprobante permitidas (manual wsfev1, FEParamGetCondicionIvaReceptor)
}{
	RegisteredVAT:             {"RegisteredVAT", "IVA Responsable Inscripto", "A C"},
	Exempt:                    {"Exempt", "IVA Sujeto Exento", "B C"},
	FinalConsumer:             {"FinalConsumer", "Consumidor Final", "B C 49"},
	Monotax:                   {"Monotax", "Responsable Monotributo", "A C"},
	NonCategorized:            {"NonCategorized", "Sujeto No Categorizado", "B C"},
	ForeignSupplier:           {"ForeignSupplier", "Proveedor del Exterior", "B C"},
	ForeignCustomer:           {"ForeignCustomer", "Cliente del Exterior", "B C"},
	VATReleased:               {"VATReleased", "IVA Liberado – Ley N° 19.640", "B C"},
	SocialMonotax:             {"SocialMonotax", "Monotributista Social", "A C"},
	NotSubject:                {"NotSubject", "IVA No Alcanzado", "B C"},
	PromotedIndependentWorker: {"PromotedIndependentWorker", "Monotributo Trabajador Independiente Promovido", "A C"},
}

// Code es el código que se informa a ARCA en la factura (CondicionIVAReceptorId).
func (c Category) Code() int { return int(c) }

// Description es el nombre oficial de la condición.
func (c Category) Description() string {
	if i, ok := categoryInfo[c]; ok {
		return i.desc
	}
	return "Desconocida"
}

// String devuelve el nombre de la constante (ej. "RegisteredVAT").
func (c Category) String() string {
	if i, ok := categoryInfo[c]; ok {
		return i.name
	}
	return "Unknown"
}

// AllowedClass indica si a un cliente con esta condición se le puede emitir un
// comprobante de la clase dada: "A", "B", "C" o "49" (bienes usados).
// "A con leyenda" sigue las reglas de "A".
func (c Category) AllowedClass(class string) bool {
	i, ok := categoryInfo[c]
	if !ok {
		return false
	}
	for _, cl := range strings.Fields(i.classes) {
		if cl == class {
			return true
		}
	}
	return false
}

// MarshalJSON escribe la categoría como su nombre ("RegisteredVAT").
func (c Category) MarshalJSON() ([]byte, error) { return json.Marshal(c.String()) }

// UnmarshalJSON acepta el nombre o el código numérico.
func (c *Category) UnmarshalJSON(b []byte) error {
	var n int
	if json.Unmarshal(b, &n) == nil {
		*c = Category(n)
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	for k, i := range categoryInfo {
		if i.name == s {
			*c = k
			return nil
		}
	}
	if s == "Unknown" {
		*c = Unknown
		return nil
	}
	return fmt.Errorf("customers: categoría desconocida %q", s)
}
