package invoices

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/tOMAS-gen/gen-arca/customers"
)

// Option es una clase de comprobante que el emisor le puede hacer a un cliente: con qué
// condición frente al IVA se informa al receptor y el Customer ya listo para usar en
// Invoice.Customer con esa clase.
type Option struct {
	Class Class `json:"class"`
	// As es la condición del receptor que se informa a ARCA (CondicionIVAReceptorId). En
	// «B como consumidor final» es FinalConsumer aunque el padrón diga otra cosa.
	As customers.Category `json:"as"`
	// AsFinalConsumer marca «B como consumidor final»: un receptor que por su condición
	// recibiría A (responsable inscripto o monotributista) informado como consumidor
	// final. Al receptor no le sirve como crédito fiscal y la operación queda registrada
	// como venta a consumidor final.
	AsFinalConsumer bool `json:"asFinalConsumer,omitempty"`
	// Customer es el cliente para esta opción: el mismo que se pasó, o su copia
	// Customer.AsFinalConsumer() en «B como consumidor final».
	Customer customers.Customer `json:"customer"`
}

// Options devuelve las clases que el emisor le puede hacer al cliente, en orden: la
// primera es la que marca la norma (la que se usa si Invoice.Class está vacía). Un
// responsable inscripto le puede hacer A a un responsable inscripto o a un monotributista,
// o B «como consumidor final»; a un consumidor final, B. Un monotributista o exento, C.
// Solo llama a ARCA la primera vez, para conocer al emisor.
func (s *Service) Options(ctx context.Context, c customers.Customer) ([]Option, error) {
	iss, err := s.Issuer(ctx)
	if err != nil {
		return nil, err
	}
	return iss.Options(c)
}

// Options es Service.Options con un emisor ya conocido, sin llamar a ARCA.
func (i *Issuer) Options(c customers.Customer) ([]Option, error) {
	cat := c.Tax.Category
	if cat == customers.Unknown {
		return nil, errors.New("invoices: el cliente no tiene condición frente al IVA: completarla antes de facturar")
	}
	var opts []Option
	for _, cl := range i.Classes {
		if cat.AllowedClass(string(cl)) {
			opts = append(opts, Option{Class: cl, As: cat, Customer: c})
		}
	}
	// B como consumidor final: para quien por su condición no puede recibir B (responsable
	// inscripto y monotributistas), el emisor que emite B lo informa como consumidor final.
	if i.CanIssue(ClassB) && !cat.AllowedClass(string(ClassB)) {
		opts = append(opts, Option{Class: ClassB, As: customers.FinalConsumer, AsFinalConsumer: true, Customer: c.AsFinalConsumer()})
	}
	if len(opts) == 0 {
		return nil, fmt.Errorf("invoices: a un cliente %s (%s) no se le puede emitir %v", cat, cat.Description(), i.Classes)
	}
	return opts, nil
}

// classOf decide la clase del comprobante. Con Invoice.Class vacía es la primera opción
// para el cliente; en una nota con Related, la clase del comprobante que ajusta. La clase
// (pedida o tomada de Related) tiene que ser una de las que el emisor emite y el cliente,
// tal como llegó, admite: «B como consumidor final» exige pasar Customer.AsFinalConsumer().
func classOf(iss *Issuer, inv *Invoice) (Class, error) {
	want := inv.Class
	from := "pedida"
	if want == "" && inv.Kind != Regular && inv.Related != nil && inv.Related.Class != "" {
		want, from = inv.Related.Class, "del comprobante asociado"
	}
	if want == "" {
		return classFor(iss, inv.Customer)
	}
	if _, ok := typeCodes[want]; !ok {
		return "", fmt.Errorf("clase %s desconocida %q: las clases son A, B y C", from, want)
	}
	if !iss.CanIssue(want) {
		return "", fmt.Errorf("el emisor (%s) no emite comprobantes %s: emite %v", iss.Category.Description(), want, iss.Classes)
	}
	cat := inv.Customer.Tax.Category
	if cat == customers.Unknown {
		return "", errors.New("el cliente no tiene condición frente al IVA: completarla antes de facturar")
	}
	if cat.AllowedClass(string(want)) {
		return want, nil
	}
	if want == ClassB {
		return "", fmt.Errorf("para emitir B a un cliente %s (%s), usar Customer.AsFinalConsumer(): se informa como consumidor final", cat, cat.Description())
	}
	var ok []string
	for _, cl := range iss.Classes {
		if cat.AllowedClass(string(cl)) {
			ok = append(ok, string(cl))
		}
	}
	return "", fmt.Errorf("a un cliente %s (%s) no se le puede emitir %s (clase %s); se le puede emitir: %s", cat, cat.Description(), want, from, strings.Join(ok, ", "))
}
