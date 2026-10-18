package scenario

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/customers"
	"github.com/tOMAS-gen/gen-arca/invoices"

	"gen-arca-homologacion/internal/devkit"
)

// CUIT de prueba de homologación, responsable inscripto (datos-prueba-padron-a4.txt).
const cuitRIPrueba = 20002460123

// issuerCategory traduce el flag -issuer.
func issuerCategory(k *devkit.Kit) (customers.Category, error) {
	switch strings.ToUpper(k.Issuer) {
	case "C", "MONO", "MONOTRIBUTO":
		return customers.Monotax, nil
	case "RI", "A":
		return customers.RegisteredVAT, nil
	}
	return 0, fmt.Errorf("-issuer desconocido %q (C | RI)", k.Issuer)
}

// invoiceResult es lo que se guarda de un comprobante: el emitido, o el rechazo o la
// validación con sus motivos (no cuentan como error del banco: son respuestas esperables).
type invoiceResult struct {
	Issued     *invoices.Issued `json:"issued,omitempty"`
	Rejected   *rejected        `json:"rejected,omitempty"`
	Validation []string         `json:"validation,omitempty"`
}

type rejected struct {
	Ref          invoices.Ref `json:"ref"`
	Errors       any          `json:"errors,omitempty"`
	Observations any          `json:"observations,omitempty"`
}

// issuedDate es la fecha del comprobante emitido, o hoy en hora argentina.
func issuedDate(i *invoices.Issued) time.Time {
	if i != nil && !i.Date.IsZero() {
		return i.Date
	}
	return time.Now().In(arca.ART)
}

func invoiceRun(res *invoices.Issued, err error) (any, error) {
	var rej *invoices.RejectedError
	var val *invoices.ValidationError
	switch {
	case errors.As(err, &rej):
		return invoiceResult{Rejected: &rejected{Ref: rej.Ref, Errors: rej.Errors, Observations: rej.Observations}}, nil
	case errors.As(err, &val):
		return invoiceResult{Validation: val.Problems}, nil
	case err != nil:
		return nil, err
	}
	return invoiceResult{Issued: res}, nil
}

// Invoices prueba el módulo de facturación de punta a punta en el punto de venta -pos:
// emisor, próximo número, vista previa, emisión, consulta y anulación. Con -issuer RI
// emite además factura A a la CUIT de prueba y B a consumidor final.
func Invoices(k *devkit.Kit) {
	cat, err := issuerCategory(k)
	if err != nil {
		k.Skip("invoices.*", "", err)
		return
	}
	auth, rep, err := k.Auth()
	if err != nil {
		k.Skip("invoices.*", "", err)
		return
	}
	newSvc := func(hc *http.Client) *invoices.Service {
		return invoices.New(auth, invoices.Config{
			Env: k.Env, CUIT: rep, HTTPClient: hc, IssuerCategory: cat,
			Customers: customers.New(auth, customers.Config{Env: k.Env, CUIT: rep, HTTPClient: hc}),
		})
	}
	key := fmt.Sprintf("%s-%d", k.Issuer, k.Pos)

	var iss *invoices.Issuer
	k.Run("invoices.Issuer", key, map[string]any{"issuer": cat.String()}, func(ctx context.Context, hc *http.Client) (any, error) {
		var err error
		iss, err = newSvc(hc).Issuer(ctx)
		return iss, err
	})
	if iss == nil {
		k.Fail("invoices.*", key, errors.New("sin emisor"))
		return
	}
	class := iss.Classes[len(iss.Classes)-1] // C para monotributista, B para RI
	k.Run("invoices.NextNumber", key, map[string]any{"pos": k.Pos, "class": class}, func(ctx context.Context, hc *http.Client) (any, error) {
		return newSvc(hc).NextNumber(ctx, k.Pos, class, invoices.Regular)
	})

	// Factura a consumidor final sin identificar, precios con IVA incluido.
	cf := invoices.Invoice{
		PointOfSale: k.Pos, Customer: customers.NewFinalConsumer(0, ""), Concept: invoices.Products, PricesIncludeVAT: true,
		Items: []invoices.Item{
			{Description: "Mouse", Quantity: 2, UnitPrice: 12100, VAT: 21},
			{Description: "Cable", Quantity: 3, UnitPrice: 1050, VAT: 10.5, Discount: 10},
		},
		Discount: 5,
	}
	k.Run("invoices.Preview", key, cf, func(ctx context.Context, hc *http.Client) (any, error) {
		return newSvc(hc).Preview(ctx, cf)
	})
	var issued *invoices.Issued
	k.Run("invoices.Issue", key, cf, func(ctx context.Context, hc *http.Client) (any, error) {
		res, err := newSvc(hc).Issue(ctx, cf)
		if err == nil {
			issued = res
		}
		return invoiceRun(res, err)
	})
	if issued == nil {
		k.Skip("invoices.Get", key, errors.New("no se emitió la factura"))
		k.Skip("invoices.Cancel", key, errors.New("no se emitió la factura"))
	} else {
		k.Run("invoices.Get", issued.Ref.String(), issued.Ref, func(ctx context.Context, hc *http.Client) (any, error) {
			return newSvc(hc).Get(ctx, issued.Ref)
		})
		k.Run("invoices.Cancel", issued.Ref.String(), issued.Ref, func(ctx context.Context, hc *http.Client) (any, error) {
			return invoiceRun(newSvc(hc).Cancel(ctx, issued.Ref))
		})
	}

	// Servicios: fechas de servicio y vencimiento de pago.
	now := issuedDate(issued)
	srv := invoices.Invoice{
		PointOfSale: k.Pos, Customer: customers.NewFinalConsumer(11709676, "FOULD MARIA JOSE"), Concept: invoices.Services,
		Items:   []invoices.Item{{Description: "Soporte mensual", Quantity: 1, UnitPrice: 50000, VAT: 21}},
		Service: &invoices.ServicePeriod{From: now.AddDate(0, -1, 0), To: now, DueDate: now.AddDate(0, 0, 10)},
	}
	k.Run("invoices.Issue", key+"-servicios", srv, func(ctx context.Context, hc *http.Client) (any, error) {
		return invoiceRun(newSvc(hc).Issue(ctx, srv))
	})

	if !iss.CanIssue(invoices.ClassA) {
		return
	}
	// Responsable inscripto: factura A a la CUIT de prueba (RI), con dos alícuotas y un tributo.
	ri := customers.Customer{
		Name: "CUIT de prueba", Kind: customers.Person,
		TaxID: customers.TaxID{Type: customers.CUIT, Number: cuitRIPrueba},
		Tax:   customers.TaxProfile{Category: customers.RegisteredVAT, Active: true},
	}
	a := invoices.Invoice{
		PointOfSale: k.Pos, Customer: ri, Concept: invoices.Products,
		Items: []invoices.Item{{Description: "Servidor", Quantity: 1, UnitPrice: 100000, VAT: 21}, {Description: "Libro", Quantity: 2, UnitPrice: 5000, VAT: 10.5}},
		Taxes: []invoices.Tax{{Kind: invoices.GrossIncomePerception, Description: "Percepción IIBB", Base: 110000, Rate: 3}},
	}
	var issuedA *invoices.Issued
	k.Run("invoices.Issue", key+"-A", a, func(ctx context.Context, hc *http.Client) (any, error) {
		res, err := newSvc(hc).Issue(ctx, a)
		if err == nil {
			issuedA = res
		}
		return invoiceRun(res, err)
	})
	if issuedA != nil {
		// Nota de crédito parcial con Issue (no Cancel): devuelve un libro.
		nc := invoices.Invoice{
			PointOfSale: k.Pos, Customer: ri, Kind: invoices.CreditNote, Related: &issuedA.Ref,
			Items: []invoices.Item{{Description: "Devolución libro", Quantity: 1, UnitPrice: 5000, VAT: 10.5}},
		}
		k.Run("invoices.Issue", key+"-NC-A", nc, func(ctx context.Context, hc *http.Client) (any, error) {
			return invoiceRun(newSvc(hc).Issue(ctx, nc))
		})
	}
}
