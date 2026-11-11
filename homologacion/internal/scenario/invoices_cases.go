package scenario

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/customers"
	"github.com/tOMAS-gen/gen-arca/invoices"

	"github.com/tOMAS-gen/gen-arca/homologacion/internal/devkit"
)

// invoiceCase es un caso de la matriz de emisión. Build arma el comprobante (nil si
// depende de un caso anterior que no emitió); Cancel o Get, en cambio, actúan sobre lo
// emitido por otro caso. Want y Check describen un caso que debe fallar; Verify revisa
// uno emitido. Only restringe el caso a esas condiciones del emisor.
type invoiceCase struct {
	Name   string
	Only   []customers.Category
	Build  func(k *devkit.Kit, prev map[string]*invoices.Issued) *invoices.Invoice
	Cancel string
	Get    string
	Want   string
	Check  devkit.Check
	Verify func(*invoices.Issued) error
}

func (c invoiceCase) applies(cat customers.Category) bool {
	if len(c.Only) == 0 {
		return true
	}
	for _, o := range c.Only {
		if o == cat {
			return true
		}
	}
	return false
}

// Receptores de prueba: CUITs oficiales de homologación con la condición que confirmó el
// módulo Customers (customers_test.go), y consumidores finales.
func receptor(t customers.IDType, number int64, cat customers.Category, name string) customers.Customer {
	return customers.Customer{Name: name, Kind: customers.Person, TaxID: customers.TaxID{Type: t, Number: number}, Tax: customers.TaxProfile{Category: cat, Active: true}}
}

var (
	recRI = receptor(customers.CUIT, cuitRIPrueba, customers.RegisteredVAT, "Responsable inscripto de prueba")
	// 20200083394 (también exento) no está en el padrón de wsfe de homologación (10015).
	recExento = receptor(customers.CUIT, 20203032723, customers.Exempt, "Exento de prueba")
	recMono   = receptor(customers.CUIT, 20221124643, customers.Monotax, "Monotributista de prueba")
	recCFCUIT = receptor(customers.CUIT, 20002400783, customers.FinalConsumer, "Consumidor final con CUIT")
	recCFCUIL = receptor(customers.CUIL, 20187908303, customers.FinalConsumer, "Consumidor final con CUIL")
	recCFDNI  = customers.NewFinalConsumer(11709676, "FOULD MARIA JOSE")
	recCF     = customers.NewFinalConsumer(0, "")
	// Exploratorios: condiciones poco comunes sobre la CUIT de prueba RI.
	recSocial    = receptor(customers.CUIT, cuitRIPrueba, customers.SocialMonotax, "Monotributista social (exploratorio)")
	recNoAlc     = receptor(customers.CUIT, cuitRIPrueba, customers.NotSubject, "No alcanzado (exploratorio)")
	recPromovido = receptor(customers.CUIT, cuitRIPrueba, customers.PromotedIndependentWorker, "Trabajador promovido (exploratorio)")
	recNoCat     = receptor(customers.CUIT, cuitRIPrueba, customers.NonCategorized, "No categorizado (exploratorio)")
)

var (
	onlyRI = []customers.Category{customers.RegisteredVAT}
	onlyC  = []customers.Category{customers.Monotax}
)

func today() time.Time { return time.Now().In(arca.ART) }

func items(it ...invoices.Item) []invoices.Item { return it }

// cfProductos es la factura base: consumidor final sin identificar, precios con IVA
// incluido, dos alícuotas y descuentos.
func cfProductos(pos int) *invoices.Invoice {
	return &invoices.Invoice{
		PointOfSale: pos, Customer: recCF, Concept: invoices.Products, PricesIncludeVAT: true,
		Items: items(
			invoices.Item{Description: "Mouse", Quantity: 2, UnitPrice: 12100, VAT: 21},
			invoices.Item{Description: "Cable", Quantity: 3, UnitPrice: 1050, VAT: 10.5, Discount: 10},
		),
		Discount: 5,
	}
}

func simple(pos int, c customers.Customer) *invoices.Invoice {
	return &invoices.Invoice{PointOfSale: pos, Customer: c, Items: items(invoices.Item{Description: "Servidor", Quantity: 1, UnitPrice: 100000, VAT: 21}, invoices.Item{Description: "Libro", Quantity: 2, UnitPrice: 5000, VAT: 10.5})}
}

func servicios(pos int, c customers.Customer, now time.Time) *invoices.Invoice {
	return &invoices.Invoice{
		PointOfSale: pos, Customer: c, Concept: invoices.Services,
		Items:   items(invoices.Item{Description: "Soporte mensual", Quantity: 1, UnitPrice: 50000, VAT: 21}),
		Service: &invoices.ServicePeriod{From: now.AddDate(0, -1, 0), To: now, DueDate: now.AddDate(0, 0, 10)},
	}
}

// isValidation acepta un *invoices.ValidationError que mencione substr.
func isValidation(substr string) devkit.Check {
	return func(_ any, err error) error {
		var ve *invoices.ValidationError
		if !errors.As(err, &ve) {
			return fmt.Errorf("esperaba *invoices.ValidationError, hubo %v", err)
		}
		if substr != "" && !strings.Contains(err.Error(), substr) {
			return fmt.Errorf("la validación no menciona %q: %v", substr, err)
		}
		return nil
	}
}

// isRejected acepta un *invoices.RejectedError con ese código.
func isRejected(code int) devkit.Check {
	return func(_ any, err error) error {
		var rej *invoices.RejectedError
		if errors.As(err, &rej) && rej.Has(code) {
			return nil
		}
		return fmt.Errorf("esperaba *invoices.RejectedError con %d, hubo %v", code, err)
	}
}

func hasNote(code int) func(*invoices.Issued) error {
	return func(i *invoices.Issued) error {
		for _, n := range i.Notes {
			if n.Code == code {
				return nil
			}
		}
		return fmt.Errorf("esperaba la observación %d en Notes: %+v", code, i.Notes)
	}
}

// isClass verifica la clase y el tipo de comprobante emitido.
func isClass(class invoices.Class, typ int) func(*invoices.Issued) error {
	return func(i *invoices.Issued) error {
		if i.Ref.Class != class || i.Totals.Type != typ {
			return fmt.Errorf("esperaba clase %s tipo %d, salió %s tipo %d", class, typ, i.Ref.Class, i.Totals.Type)
		}
		return nil
	}
}

// invoiceCases es la matriz. El orden importa: las notas y anulaciones usan lo emitido antes.
var invoiceCases = []invoiceCase{
	// --- Facturas a consumidor final (C para monotributista, B para RI).
	{Name: "cf-productos", Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice { return cfProductos(k.Pos) }},
	{Name: "get", Get: "cf-productos"},
	{Name: "cancel", Cancel: "cf-productos"},
	{Name: "cf-servicios", Build: func(k *devkit.Kit, prev map[string]*invoices.Issued) *invoices.Invoice {
		return servicios(k.Pos, recCFDNI, issuedDate(prev["cf-productos"]))
	}},
	{Name: "cancel-servicios", Cancel: "cf-servicios"},
	{Name: "ambos", Build: func(k *devkit.Kit, prev map[string]*invoices.Issued) *invoices.Invoice {
		inv := servicios(k.Pos, recCFDNI, issuedDate(prev["cf-productos"]))
		inv.Concept = invoices.Both
		inv.Items = append(inv.Items, invoices.Item{Description: "Repuesto", Quantity: 2, UnitPrice: 1500, VAT: 21})
		return inv
	}},
	{Name: "cf-cuit", Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice { return simple(k.Pos, recCFCUIT) }},
	{Name: "cf-cuil", Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice { return simple(k.Pos, recCFCUIL) }},
	// Los dos CUIT exentos de prueba (20200083394 y 20203032723) existen en el padrón de
	// consulta pero no en el de wsfe de homologación: ARCA rechaza con 10015 («no se
	// encuentra registrado en los padrones»). Dato de ARCA, visto el 2026-10-20.
	{Name: "exento", Want: "rechazo 10015 de ARCA: el CUIT exento de prueba no está en el padrón de wsfe de homologación", Check: isRejected(10015),
		Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice { return simple(k.Pos, recExento) }},
	{Name: "tributo", Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
		inv := simple(k.Pos, recCF)
		inv.Taxes = []invoices.Tax{
			{Kind: invoices.GrossIncomePerception, Description: "Percepción IIBB", Base: 110000, Rate: 3},
			{Kind: invoices.MunicipalTax, Description: "Tasa municipal", Base: 110000, Rate: 1},
		}
		return inv
	}},
	// Ya se emitió hoy en este punto de venta y tipo: ARCA exige fechas no decrecientes,
	// así que una fecha de ayer la frena la librería antes de enviar.
	{Name: "fecha-ayer", Want: "validación: fecha anterior a la del último comprobante emitido (hoy)", Check: isValidation("anterior a la del último"),
		Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
			inv := simple(k.Pos, recCF)
			inv.Date = today().AddDate(0, 0, -1)
			return inv
		}},
	{Name: "umbral-dni", Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
		// Total igual al monto de la RG 5700: identificado con DNI se emite.
		return &invoices.Invoice{PointOfSale: k.Pos, Customer: recCFDNI, Items: items(invoices.Item{Description: "Equipo", Quantity: 1, UnitPrice: invoices.DefaultFinalConsumerIDThreshold, VAT: 21})}
	}},
	// --- Notas sobre lo anterior.
	{Name: "nd", Build: func(k *devkit.Kit, prev map[string]*invoices.Issued) *invoices.Invoice {
		o := prev["cf-cuit"]
		if o == nil {
			return nil
		}
		return &invoices.Invoice{PointOfSale: k.Pos, Customer: recCFCUIT, Kind: invoices.DebitNote, Related: &o.Ref, Items: items(invoices.Item{Description: "Intereses", Quantity: 1, UnitPrice: 2500, VAT: 21})}
	}},
	{Name: "nc-parcial", Build: func(k *devkit.Kit, prev map[string]*invoices.Issued) *invoices.Invoice {
		o := prev["cf-cuit"]
		if o == nil {
			return nil
		}
		return &invoices.Invoice{PointOfSale: k.Pos, Customer: recCFCUIT, Kind: invoices.CreditNote, Related: &o.Ref, Items: items(invoices.Item{Description: "Devolución libro", Quantity: 1, UnitPrice: 5000, VAT: 10.5})}
	}},
	{Name: "nc-periodo", Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
		t := today()
		first := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, arca.ART)
		return &invoices.Invoice{PointOfSale: k.Pos, Customer: recCF, Kind: invoices.CreditNote,
			RelatedPeriod: &invoices.Period{From: first.AddDate(0, -1, 0), To: first.AddDate(0, 0, -1)},
			Items:         items(invoices.Item{Description: "Bonificación del mes", Quantity: 1, UnitPrice: 1000, VAT: 21})}
	}},
	// --- Solo responsable inscripto: facturas A y variantes de IVA.
	{Name: "a-ri", Only: onlyRI, Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
		inv := simple(k.Pos, recRI)
		inv.Taxes = []invoices.Tax{{Kind: invoices.GrossIncomePerception, Description: "Percepción IIBB", Base: 110000, Rate: 3}}
		return inv
	}},
	{Name: "nc-a-parcial", Only: onlyRI, Build: func(k *devkit.Kit, prev map[string]*invoices.Issued) *invoices.Invoice {
		o := prev["a-ri"]
		if o == nil {
			return nil
		}
		return &invoices.Invoice{PointOfSale: k.Pos, Customer: recRI, Kind: invoices.CreditNote, Related: &o.Ref, Items: items(invoices.Item{Description: "Devolución libro", Quantity: 1, UnitPrice: 5000, VAT: 10.5})}
	}},
	{Name: "nd-a", Only: onlyRI, Build: func(k *devkit.Kit, prev map[string]*invoices.Issued) *invoices.Invoice {
		o := prev["a-ri"]
		if o == nil {
			return nil
		}
		return &invoices.Invoice{PointOfSale: k.Pos, Customer: recRI, Kind: invoices.DebitNote, Related: &o.Ref, Items: items(invoices.Item{Description: "Intereses", Quantity: 1, UnitPrice: 2500, VAT: 21})}
	}},
	{Name: "a-mono", Only: onlyRI, Verify: hasNote(10217), Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice { return simple(k.Pos, recMono) }},
	{Name: "cancel-a", Only: onlyRI, Cancel: "a-mono"},
	// «B como consumidor final» (T0.4): a un RI y a un monotributista, B con su CUIT y la
	// condición informada como consumidor final (5). ARCA no la cruza contra el padrón
	// (análisis 05: a confirmar con estas corridas). Y su anulación con Cancel: si ARCA no
	// devuelve la condición guardada, la nota también va con 5.
	{Name: "b-ri-como-cf", Only: onlyRI, Verify: isClass(invoices.ClassB, 6), Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
		inv := simple(k.Pos, recRI.AsFinalConsumer())
		inv.Class = invoices.ClassB
		return inv
	}},
	{Name: "cancel-b-ri-como-cf", Only: onlyRI, Cancel: "b-ri-como-cf"},
	{Name: "b-mono-como-cf", Only: onlyRI, Verify: isClass(invoices.ClassB, 6), Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
		inv := simple(k.Pos, recMono.AsFinalConsumer())
		inv.Class = invoices.ClassB
		return inv
	}},
	// B a un RI sin convertir: la librería la frena antes de enviar (ARCA daría 10243).
	{Name: "b-ri-sin-convertir", Only: onlyRI, Want: "validación: usar AsFinalConsumer()", Check: isValidation("AsFinalConsumer()"),
		Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
			inv := simple(k.Pos, recRI)
			inv.Class = invoices.ClassB
			return inv
		}},
	{Name: "a-exento-nogravado", Only: onlyRI, Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
		return &invoices.Invoice{PointOfSale: k.Pos, Customer: recRI, Items: items(
			invoices.Item{Description: "Gravado", Quantity: 1, UnitPrice: 1000, VAT: 21},
			invoices.Item{Description: "Exento", Quantity: 1, UnitPrice: 500, Exempt: true},
			invoices.Item{Description: "No gravado", Quantity: 1, UnitPrice: 300, NotTaxed: true},
		)}
	}},
	{Name: "alicuotas", Only: onlyRI, Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
		return &invoices.Invoice{PointOfSale: k.Pos, Customer: recRI, Items: items(
			invoices.Item{Description: "0%", Quantity: 1, UnitPrice: 100, VAT: 0},
			invoices.Item{Description: "2,5%", Quantity: 1, UnitPrice: 100, VAT: 2.5},
			invoices.Item{Description: "5%", Quantity: 1, UnitPrice: 100, VAT: 5},
			invoices.Item{Description: "10,5%", Quantity: 1, UnitPrice: 100, VAT: 10.5},
			invoices.Item{Description: "21%", Quantity: 1, UnitPrice: 100, VAT: 21},
			invoices.Item{Description: "27%", Quantity: 1, UnitPrice: 100, VAT: 27},
		)}
	}},
	{Name: "b-solo-cero", Only: onlyRI, Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
		return &invoices.Invoice{PointOfSale: k.Pos, Customer: recCF, Items: items(invoices.Item{Description: "Libro", Quantity: 1, UnitPrice: 1000, VAT: 0})}
	}},
	{Name: "b-tributos-1-6", Only: onlyRI, Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
		inv := simple(k.Pos, recCF)
		inv.Taxes = []invoices.Tax{
			{Kind: invoices.NationalTax, Base: 110000, Rate: 1}, {Kind: invoices.ProvincialTax, Base: 110000, Rate: 1}, {Kind: invoices.MunicipalTax, Base: 110000, Rate: 1},
			{Kind: invoices.InternalTax, Base: 110000, Rate: 1}, {Kind: invoices.GrossIncome, Base: 110000, Rate: 1}, {Kind: invoices.VATPerception, Base: 110000, Rate: 1},
		}
		return inv
	}},
	{Name: "b-tributos-8-9-99", Only: onlyRI, Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
		inv := simple(k.Pos, recCF)
		inv.Taxes = []invoices.Tax{
			{Kind: invoices.MunicipalPerception, Base: 110000, Rate: 1}, {Kind: invoices.OtherPerception, Base: 110000, Rate: 1},
			{Kind: invoices.OtherTax, Description: "Tasa de seguridad e higiene", Base: 110000, Rate: 0.5},
		}
		return inv
	}},
	// --- Exploratorios: condiciones poco comunes del receptor y percepción 13.
	{Name: "social", Only: onlyRI, Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice { return simple(k.Pos, recSocial) }},
	{Name: "no-alcanzado", Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice { return simple(k.Pos, recNoAlc) }},
	{Name: "promovido", Only: onlyRI, Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
		return simple(k.Pos, recPromovido)
	}},
	{Name: "nocat-tributo-13", Only: onlyRI, Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
		inv := simple(k.Pos, recNoCat)
		inv.Taxes = []invoices.Tax{{Kind: invoices.VATPerceptionNonCategorized, Base: 110000, Rate: 10.5}}
		return inv
	}},
	// --- Deben fallar en la librería, sin llamar a ARCA.
	{Name: "cf-umbral", Want: "validación: consumidor final sin identificar sobre el monto de la RG 5700", Check: isValidation("RG 5700"),
		Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
			return &invoices.Invoice{PointOfSale: k.Pos, Customer: recCF, Items: items(invoices.Item{Description: "Equipo", Quantity: 1, UnitPrice: invoices.DefaultFinalConsumerIDThreshold, VAT: 21})}
		}},
	{Name: "a-sin-cuit", Only: onlyRI, Want: "validación: factura A exige CUIT", Check: isValidation("CUIT"),
		Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
			return simple(k.Pos, receptor(customers.DNI, 11709676, customers.Monotax, "Monotributista con DNI"))
		}},
	{Name: "fecha-fuera", Want: "validación: fecha fuera de la ventana", Check: isValidation("ventana"),
		Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
			inv := simple(k.Pos, recCF)
			inv.Date = today().AddDate(0, 0, -20)
			return inv
		}},
	{Name: "nota-sin-related", Want: "validación: nota sin comprobante ni período", Check: isValidation("Related"),
		Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
			inv := simple(k.Pos, recCF)
			inv.Kind = invoices.CreditNote
			return inv
		}},
	{Name: "productos-con-service", Want: "validación: productos con fechas de servicio", Check: isValidation("servicio"),
		Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
			inv := simple(k.Pos, recCF)
			inv.Service = &invoices.ServicePeriod{From: today(), To: today(), DueDate: today()}
			return inv
		}},
	{Name: "related-otra-clase", Only: onlyRI, Want: "validación: comprobante asociado de otra clase", Check: isValidation("clase"),
		Build: func(k *devkit.Kit, _ map[string]*invoices.Issued) *invoices.Invoice {
			return &invoices.Invoice{PointOfSale: k.Pos, Customer: recRI, Kind: invoices.CreditNote, Related: &invoices.Ref{Class: invoices.ClassC, PointOfSale: k.Pos, Number: 1}, Items: items(invoices.Item{Quantity: 1, UnitPrice: 10, VAT: 21})}
		}},
}
