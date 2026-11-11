package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/customers"
	"github.com/tOMAS-gen/gen-arca/invoices"
)

// invoice es el comando de facturación: arca invoice [-issuer C|RI] <subcomando> ...
func (a *app) invoice(args []string) error {
	fs := flag.NewFlagSet("invoice", flag.ExitOnError)
	issuer := fs.String("issuer", "", "condición del emisor: C (monotributista) | RI (responsable inscripto) | exento | nombre de customers.Category; vacío: consulta el padrón")
	yes := fs.Bool("yes", false, "en producción: emitir o anular sin pedir confirmación")
	fs.Parse(args)
	if fs.NArg() == 0 {
		return errors.New(usage)
	}
	cat, err := parseIssuer(*issuer)
	if err != nil {
		return err
	}
	if fs.Arg(0) == "qr" { // sin red ni certificado: sale del comprobante guardado
		return a.invoiceQR(fs.Args()[1:])
	}
	auth, info, err := a.auth()
	if err != nil {
		return err
	}
	newSvc := a.newInvoices
	if newSvc == nil {
		newSvc = invoices.New
	}
	svc := newSvc(auth, invoices.Config{
		Env: a.env, CUIT: info.CUIT, IssuerCategory: cat,
		Customers: customers.New(auth, customers.Config{Env: a.env, CUIT: info.CUIT}),
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	sub, rest := fs.Arg(0), fs.Args()[1:]
	switch sub {
	case "issuer":
		iss, err := svc.Issuer(ctx)
		if err != nil {
			return err
		}
		return a.printJSON(issuerView(iss))
	case "options":
		if len(rest) != 1 {
			return errors.New("invoice options: indicar el archivo JSON con el cliente (lo que imprime arca customer)")
		}
		c, err := readCustomer(rest[0], a.in)
		if err != nil {
			return err
		}
		opts, err := svc.Options(ctx, *c)
		if err != nil {
			return err
		}
		return a.printJSON(opts)
	case "next":
		ref, err := parseRef(sub, rest, false)
		if err != nil {
			return err
		}
		n, err := svc.NextNumber(ctx, ref.PointOfSale, ref.Class, ref.Kind)
		if err != nil {
			return err
		}
		fmt.Fprintln(a.out, n)
		return nil
	case "get":
		ref, err := parseRef(sub, rest, true)
		if err != nil {
			return err
		}
		res, err := svc.Get(ctx, ref)
		if err != nil {
			return err
		}
		return a.printJSON(res)
	case "cancel":
		ref, err := parseRef(sub, rest, true)
		if err != nil {
			return err
		}
		if err := a.confirm(*yes, "anular "+ref.String()+" con una nota de crédito"); err != nil {
			return err
		}
		return a.printIssued(svc.Cancel(ctx, ref))
	case "resolve":
		if len(rest) != 1 {
			return errors.New("invoice resolve: indicar el archivo JSON con la emisión sin confirmar (lo que imprimió issue)")
		}
		u, err := readUnconfirmed(rest[0])
		if err != nil {
			return err
		}
		return a.printIssued(svc.Resolve(ctx, u))
	case "retry":
		if len(rest) != 2 {
			return errors.New("invoice retry: indicar el JSON de la emisión sin confirmar y el del comprobante")
		}
		u, err := readUnconfirmed(rest[0])
		if err != nil {
			return err
		}
		inv, err := readInvoice(rest[1], a.in)
		if err != nil {
			return err
		}
		if err := a.confirm(*yes, "reemitir "+u.Ref.String()+" con el mismo número"); err != nil {
			return err
		}
		return a.printIssued(svc.Retry(ctx, u, *inv))
	case "preview", "issue":
		if len(rest) != 1 {
			return fmt.Errorf("invoice %s: indicar el archivo JSON con el comprobante", sub)
		}
		if sub == "issue" && rest[0] == "-" && a.env == arca.Production && !*yes {
			return errors.New("con el comprobante por la entrada estándar no se puede pedir confirmación: en producción usar -yes")
		}
		inv, err := readInvoice(rest[0], a.in)
		if err != nil {
			return err
		}
		t, err := svc.Preview(ctx, *inv)
		if err != nil {
			return a.invoiceError(err)
		}
		if sub == "preview" {
			return a.printJSON(t)
		}
		if err := a.confirm(*yes, fmt.Sprintf("emitir %s %s por un total de %.2f", inv.Kind.Label(), t.Class, t.Total)); err != nil {
			return err
		}
		return a.printIssued(svc.Issue(ctx, *inv))
	}
	return fmt.Errorf("invoice: subcomando desconocido %q\n%s", sub, usage)
}

// posView es un punto de venta con su estado: si sirve para emitir y, si no, por qué.
type posView struct {
	invoices.PointOfSale
	Usable bool   `json:"usable"`
	Reason string `json:"reason,omitempty"`
}

// issuerView es el emisor tal cual, con el estado de cada punto de venta.
func issuerView(iss *invoices.Issuer) any {
	pos := make([]posView, len(iss.PointsOfSale))
	for i, p := range iss.PointsOfSale {
		pos[i] = posView{PointOfSale: p, Usable: p.Usable(), Reason: p.Reason()}
	}
	return struct {
		CUIT         int64              `json:"cuit"`
		Category     customers.Category `json:"category"`
		Classes      []invoices.Class   `json:"classes"`
		PointsOfSale []posView          `json:"pointsOfSale"`
	}{iss.CUIT, iss.Category, iss.Classes, pos}
}

// confirm pide confirmación antes de emitir o anular en producción, salvo -yes.
func (a *app) confirm(yes bool, what string) error {
	if a.env != arca.Production || yes {
		return nil
	}
	fmt.Fprintf(a.out, "Vas a %s en PRODUCCIÓN. Escribí 'si' para confirmar: ", what)
	line, _ := bufio.NewReader(a.in).ReadString('\n')
	if ans := strings.ToLower(strings.TrimSpace(line)); ans != "si" && ans != "sí" {
		return errors.New("cancelado: no se emitió nada")
	}
	return nil
}

// readUnconfirmed carga el JSON de un *invoices.UnconfirmedError (lo que imprime issue
// cuando no pudo confirmar la emisión).
func readUnconfirmed(path string) (*invoices.UnconfirmedError, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var u invoices.UnconfirmedError
	if err := json.Unmarshal(data, &u); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if u.Ref.Number == 0 {
		return nil, fmt.Errorf("%s: no parece una emisión sin confirmar (falta ref.number)", path)
	}
	return &u, nil
}

// printIssued imprime el comprobante emitido, o el motivo del rechazo con código de salida 1.
func (a *app) printIssued(res *invoices.Issued, err error) error {
	if err != nil {
		return a.invoiceError(err)
	}
	return a.printJSON(res)
}

// invoiceError muestra las validaciones, los rechazos de ARCA y las emisiones sin
// confirmar de forma legible.
func (a *app) invoiceError(err error) error {
	var val *invoices.ValidationError
	var rej *invoices.RejectedError
	var unc *invoices.UnconfirmedError
	switch {
	case errors.As(err, &val):
		return fmt.Errorf("el comprobante no se puede emitir:\n  - %s", strings.Join(val.Problems, "\n  - "))
	case errors.As(err, &rej):
		if err := a.printJSON(map[string]any{"ref": rej.Ref, "errors": rej.Errors, "observations": rej.Observations}); err != nil {
			return fmt.Errorf("escribiendo la salida: %w", err)
		}
		return fmt.Errorf("ARCA rechazó %s", rej.Ref)
	case errors.As(err, &unc):
		if err := a.printJSON(unc); err != nil {
			return fmt.Errorf("escribiendo la salida: %w", err)
		}
		return fmt.Errorf("no se pudo confirmar la emisión de %s (causa: %v). Guardar el JSON anterior; averiguar qué pasó con %s invoice resolve ARCHIVO.json y, para reemitir sin duplicar, %s invoice retry ARCHIVO.json COMPROBANTE.json (mismo número). No volver a usar issue", unc.Ref, unc.Err, a.cmdPrefix(), a.cmdPrefix())
	}
	var nt *invoices.NumberTakenError
	if errors.As(err, &nt) {
		if err := a.printJSON(nt.Found); err != nil {
			return fmt.Errorf("escribiendo la salida: %w", err)
		}
		return err
	}
	return err
}

// parseIssuer traduce -issuer a una condición frente al IVA.
func parseIssuer(s string) (customers.Category, error) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "":
		return customers.Unknown, nil
	case "C", "MONO", "MONOTRIBUTO", "MONOTAX":
		return customers.Monotax, nil
	case "RI", "A", "REGISTEREDVAT":
		return customers.RegisteredVAT, nil
	case "EXENTO", "EXEMPT":
		return customers.Exempt, nil
	}
	var cat customers.Category
	if err := json.Unmarshal([]byte(strconv.Quote(s)), &cat); err != nil || cat == customers.Unknown {
		return 0, fmt.Errorf("-issuer %q desconocido: C | RI | exento | nombre de customers.Category", s)
	}
	return cat, nil
}

// parseRef lee -pos, -class, -kind y, si withNumber, el número del comprobante.
func parseRef(sub string, args []string, withNumber bool) (invoices.Ref, error) {
	fs := flag.NewFlagSet("invoice "+sub, flag.ExitOnError)
	pos := fs.Int("pos", 1, "punto de venta")
	class := fs.String("class", "", "clase: A | B | C")
	kind := fs.String("kind", "invoice", "tipo: invoice | credit | debit")
	fs.Parse(args)
	ref := invoices.Ref{PointOfSale: *pos}
	switch strings.ToUpper(*class) {
	case "A", "B", "C":
		ref.Class = invoices.Class(strings.ToUpper(*class))
	default:
		return ref, fmt.Errorf("invoice %s: -class debe ser A, B o C", sub)
	}
	switch strings.ToLower(*kind) {
	case "invoice", "factura", "":
		ref.Kind = invoices.Regular
	case "credit", "nc", "creditnote":
		ref.Kind = invoices.CreditNote
	case "debit", "nd", "debitnote":
		ref.Kind = invoices.DebitNote
	default:
		return ref, fmt.Errorf("invoice %s: -kind debe ser invoice, credit o debit", sub)
	}
	if withNumber {
		if fs.NArg() != 1 {
			return ref, fmt.Errorf("invoice %s: indicar el número de comprobante", sub)
		}
		n, err := strconv.ParseInt(fs.Arg(0), 10, 64)
		if err != nil || n <= 0 {
			return ref, fmt.Errorf("invoice %s: número inválido %q", sub, fs.Arg(0))
		}
		ref.Number = n
	}
	return ref, nil
}

// readInvoice carga un invoices.Invoice desde un archivo JSON ("-" lee stdin).
// invoiceQR imprime el QR (RG 4892) de un comprobante emitido, a partir del JSON que
// imprimieron issue, get, cancel, resolve o retry. No llama a ARCA.
func (a *app) invoiceQR(args []string) error {
	if len(args) != 1 {
		return errors.New("invoice qr: indicar el archivo JSON con el comprobante emitido (lo que imprimió issue o get)")
	}
	data, err := readInput(args[0], a.in)
	if err != nil {
		return err
	}
	var iss invoices.Issued
	if err := json.Unmarshal(data, &iss); err != nil {
		return fmt.Errorf("%s: %w", args[0], err)
	}
	q, err := iss.QR()
	if err != nil {
		return err
	}
	return a.printJSON(q)
}

// readCustomer lee un customers.Customer en JSON (path "-" = entrada estándar).
func readCustomer(path string, stdin io.Reader) (*customers.Customer, error) {
	data, err := readInput(path, stdin)
	if err != nil {
		return nil, err
	}
	var c customers.Customer
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &c, nil
}

func readInput(path string, stdin io.Reader) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(stdin)
	}
	return os.ReadFile(path)
}

func readInvoice(path string, stdin io.Reader) (*invoices.Invoice, error) {
	var data []byte
	var err error
	if path == "-" {
		data, err = io.ReadAll(stdin)
	} else {
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, err
	}
	var inv invoices.Invoice
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&inv); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &inv, nil
}
