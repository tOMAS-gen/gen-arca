// Comando arca: gestiona el certificado y consulta el padrón de ARCA.
//
// Lo único manual son los pasos en el portal (requieren clave fiscal); el comando
// los imprime. Las credenciales quedan en <dir>/testing o <dir>/production.
//
//	arca cert init -cuit 20123456789 -org "Mi Empresa"   # clave + CSR + pasos del portal
//	arca cert import                                     # pegar el certificado emitido
//	arca cert check                                      # verifica autorización por servicio
//	arca cert status
//	arca padron 20002460123
//	arca padron -servicio constancia 20002460123,20188192514
//	arca invoice -issuer C issue factura.json             # emite y devuelve el CAE
//	arca -prod ...                                       # lo mismo contra producción
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/cert"
	"github.com/tOMAS-gen/gen-arca/customers"
	"github.com/tOMAS-gen/gen-arca/invoices"
	"github.com/tOMAS-gen/gen-arca/padron/a13"
	"github.com/tOMAS-gen/gen-arca/padron/a4"
	"github.com/tOMAS-gen/gen-arca/padron/constancia"
	"github.com/tOMAS-gen/gen-arca/wsaa"
	"github.com/tOMAS-gen/gen-arca/wsfe"
)

// services son los web services que usa este comando y hay que autorizar en el portal.
var services = []string{a4.Service, constancia.Service, a13.Service, wsfe.Service}

const usage = `uso: arca [-prod] [-dir .arca] <comando>

comandos:
  cert init -cuit CUIT -org EMPRESA [-cn ALIAS]   genera clave y CSR, muestra pasos del portal
  cert init                                       renovar: reutiliza datos del certificado actual
  cert import [-key CLAVE] [ARCHIVO]              importa el certificado (sin archivo: pegarlo);
                                                  -key para usar una clave sacada fuera de arca
  cert status                                     estado y vencimiento
  cert check                                      prueba WSAA para cada servicio
  customer DNI|CUIT|CUIL                          identifica al cliente (nombre, domicilio, condición IVA)
  invoice [-issuer C|RI] issuer                   emisor: condición, clases que emite, puntos de venta
  invoice qr EMITIDO.json                         datos y texto del QR (RG 4892) de un comprobante emitido; sin red
  invoice [-issuer C|RI] options CLIENTE.json     clases que se le pueden emitir al cliente (A, B como consumidor final, C…)
  invoice [-issuer C|RI] next -pos N -class A|B|C [-kind invoice|credit|debit]
  invoice [-issuer C|RI] preview ARCHIVO.json     calcula y valida sin emitir
  invoice [-issuer C|RI] [-yes] issue ARCHIVO.json   emite y devuelve el CAE (en producción pide confirmación salvo -yes)
  invoice [-issuer C|RI] get -pos N -class A|B|C [-kind invoice|credit|debit] NUMERO
  invoice [-issuer C|RI] [-yes] cancel -pos N -class A|B|C [-kind invoice|debit] NUMERO
  invoice [-issuer C|RI] resolve ARCHIVO.json     averigua qué pasó con una emisión sin confirmar (el JSON que imprimió issue)
  invoice [-issuer C|RI] [-yes] retry ARCHIVO.json COMPROBANTE.json   reemite una emisión sin confirmar con el MISMO número (no duplica)
                                                  -issuer: condición del emisor (obligatoria en homologación)
  padron [-servicio a4|constancia] [-rep CUIT] CUIT[,CUIT...]
  dummy [-servicio a4|constancia|wsfe]            estado del servicio (sin certificado)
`

type app struct {
	env arca.Environment
	dir cert.Dir
	out io.Writer
	in  io.Reader

	// authFn y newInvoices se inyectan en tests para no tocar la red.
	authFn      func() (arca.TicketProvider, *cert.Info, error)
	newInvoices func(auth arca.TicketProvider, cfg invoices.Config) *invoices.Service
}

func main() {
	fs := flag.NewFlagSet("arca", flag.ExitOnError)
	fs.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	prod := fs.Bool("prod", false, "usar producción (default: homologación)")
	base := fs.String("dir", ".arca", "carpeta de credenciales")
	fs.Parse(os.Args[1:])

	a := &app{env: arca.Testing, dir: cert.Dir(filepath.Join(*base, "testing")), out: os.Stdout, in: os.Stdin}
	if *prod {
		a.env, a.dir = arca.Production, cert.Dir(filepath.Join(*base, "production"))
	}
	if err := a.run(fs.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func (a *app) run(args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	switch cmd, rest := args[0], args[1:]; cmd {
	case "cert":
		if len(rest) == 0 {
			return errors.New(usage)
		}
		switch rest[0] {
		case "init":
			return a.certInit(rest[1:])
		case "import":
			return a.certImport(rest[1:])
		case "status":
			return a.certStatus()
		case "check":
			return a.certCheck()
		}
	case "customer":
		return a.customer(rest)
	case "invoice":
		return a.invoice(rest)
	case "padron":
		return a.padron(rest)
	case "dummy":
		return a.dummy(rest)
	}
	return errors.New(usage)
}

func (a *app) envName() string { return envName(a.env) }

func envName(e arca.Environment) string {
	if e == arca.Production {
		return "producción"
	}
	return "homologación"
}

func (a *app) certInit(args []string) error {
	fs := flag.NewFlagSet("cert init", flag.ExitOnError)
	cuit := fs.String("cuit", "", "CUIT dueña del certificado")
	org := fs.String("org", "", "nombre de la empresa (O)")
	cn := fs.String("cn", "", "alias / nombre del sistema (CN), solo letras y números, default genarca")
	fs.Parse(args)

	// Renovación: completar con los datos del certificado actual.
	var s cert.Subject
	renew := false
	if st, info, err := a.dir.Status(time.Now()); err == nil && (st == cert.Ready || st == cert.Expired) {
		s, renew = cert.Subject{CUIT: info.CUIT, Organization: info.Organization, CommonName: info.CommonName}, true
	}
	if *cuit != "" {
		id, err := arca.ParseCUIT(*cuit)
		if err != nil {
			return err
		}
		s.CUIT = id
	}
	if *org != "" {
		s.Organization = *org
	}
	if *cn != "" {
		s.CommonName = *cn
	}
	if s.CommonName == "" {
		s.CommonName = "genarca"
	}
	if s.CUIT == 0 || s.Organization == "" {
		return errors.New("faltan -cuit y -org")
	}

	csr, newKey, err := a.dir.Init(s)
	if err != nil {
		return err
	}
	if newKey {
		fmt.Fprintf(a.out, "Clave privada nueva: %s (no compartir, hacer backup)\n", a.dir.KeyPath())
	} else {
		fmt.Fprintf(a.out, "Clave privada existente reutilizada: %s\n", a.dir.KeyPath())
	}
	fmt.Fprintf(a.out, "Pedido de certificado: %s\n\n%s\n", a.dir.CSRPath(), csr)
	fmt.Fprintf(a.out, "Pasos en el portal (%s):\n", a.envName())
	for i, step := range cert.PortalSteps(a.env, s, services, renew) {
		fmt.Fprintf(a.out, "  %d. %s\n", i+1, step)
	}
	fmt.Fprintf(a.out, "\nDespués: %s cert import\n", a.cmdPrefix())
	return nil
}

func (a *app) cmdPrefix() string {
	if a.env == arca.Production {
		return "arca -prod"
	}
	return "arca"
}

func (a *app) certImport(args []string) error {
	fs := flag.NewFlagSet("cert import", flag.ExitOnError)
	keyFile := fs.String("key", "", "clave privada existente (si el certificado se sacó fuera de arca)")
	fs.Parse(args)
	args = fs.Args()
	var data []byte
	var err error
	if len(args) > 0 && args[0] != "-" {
		data, err = os.ReadFile(args[0])
	} else {
		fmt.Fprintln(os.Stderr, "Pegá el certificado (termina en -----END CERTIFICATE-----):")
		data, err = readPEM(a.in)
	}
	if err != nil {
		return err
	}
	// Evitar cargar un certificado de producción en homologación o viceversa.
	pre, err := cert.Inspect(data)
	if err != nil {
		return err
	}
	if env, ok := pre.Environment(); ok && env != a.env {
		return fmt.Errorf("el certificado es de %s (emisor %s) y el ambiente elegido es %s", envName(env), pre.Issuer, a.envName())
	}
	if *keyFile != "" {
		key, err := os.ReadFile(*keyFile)
		if err != nil {
			return err
		}
		if _, err := cert.Verify(data, key); err != nil {
			return err
		}
		if err := a.dir.ImportKey(key); err != nil {
			return err
		}
	}
	info, err := a.dir.Import(data)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "Certificado guardado en %s\n", a.dir.CertPath())
	a.printInfo(info)
	fmt.Fprintf(a.out, "\nSi todavía no autorizaste los servicios (%s), hacelo en el portal y luego: %s cert check\n",
		strings.Join(services, ", "), a.cmdPrefix())
	return nil
}

// readPEM lee hasta la línea END, así no hace falta Ctrl-D al pegar.
func readPEM(r io.Reader) ([]byte, error) {
	var b strings.Builder
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		b.WriteString(line + "\n")
		if strings.HasPrefix(line, "-----END ") {
			return []byte(b.String()), nil
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return []byte(b.String()), nil
}

func (a *app) printInfo(i *cert.Info) {
	days := int(time.Until(i.NotAfter).Hours() / 24)
	fmt.Fprintf(a.out, "  CUIT:   %d\n  Alias:  %s\n  Emisor: %s\n  Vence:  %s (%d días)\n",
		i.CUIT, i.CommonName, i.Issuer, i.NotAfter.Local().Format(time.DateOnly), days)
	if i.ExpiresWithin(time.Now(), cert.WarnBefore) {
		fmt.Fprintf(a.out, "  ¡Vence pronto! Renovar: %s cert init\n", a.cmdPrefix())
	}
}

func (a *app) certStatus() error {
	st, info, err := a.dir.Status(time.Now())
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "%s (%s): %s\n", a.dir, a.envName(), st)
	switch st {
	case cert.Empty:
		fmt.Fprintf(a.out, "Siguiente: %s cert init -cuit CUIT -org EMPRESA\n", a.cmdPrefix())
	case cert.Pending:
		fmt.Fprintf(a.out, "Siguiente: pegar %s en el portal y %s cert import\n", a.dir.CSRPath(), a.cmdPrefix())
	default:
		a.printInfo(info)
	}
	return nil
}

func (a *app) auth() (arca.TicketProvider, *cert.Info, error) {
	if a.authFn != nil {
		return a.authFn()
	}
	creds, err := a.dir.Load()
	if err != nil {
		return nil, nil, err
	}
	c, err := wsaa.New(wsaa.Config{Env: a.env, CertPEM: creds.CertPEM, KeyPEM: creds.KeyPEM, Store: a.dir.TicketStore(),
		OnCertExpiring: func(e wsaa.CertExpiry) {
			fmt.Fprintf(os.Stderr, "AVISO: el certificado de %s vence el %s (%d días). Renovar: %s cert init\n",
				a.envName(), e.NotAfter.Local().Format(time.DateOnly), e.DaysLeft, a.cmdPrefix())
		}})
	if err != nil {
		return nil, nil, err
	}
	return c, creds.Info, nil
}

func (a *app) certCheck() error {
	c, info, err := a.auth()
	if err != nil {
		return err
	}
	a.printInfo(info)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	failed := 0
	for _, svc := range services {
		t, err := c.Ticket(ctx, svc)
		if err != nil {
			failed++
			fmt.Fprintf(a.out, "  ✗ %s: %v\n", svc, err)
			continue
		}
		fmt.Fprintf(a.out, "  ✓ %s (ticket hasta %s)\n", svc, t.ExpirationTime.Local().Format("02/01 15:04"))
	}
	if failed > 0 {
		return fmt.Errorf("%d servicio(s) sin acceso", failed)
	}
	return nil
}

func (a *app) padron(args []string) error {
	fs := flag.NewFlagSet("padron", flag.ExitOnError)
	servicio := fs.String("servicio", "a4", "a4 | constancia")
	rep := fs.String("rep", "", "CUIT representada (default: la del certificado)")
	fs.Parse(args)
	if fs.NArg() != 1 {
		return errors.New("indicar CUIT a consultar")
	}
	var ids []int64
	for _, s := range strings.Split(fs.Arg(0), ",") {
		id, err := arca.ParseCUIT(s)
		if err != nil {
			return err
		}
		ids = append(ids, id)
	}

	auth, info, err := a.auth()
	if err != nil {
		return err
	}
	repCUIT := info.CUIT
	if *rep != "" {
		if repCUIT, err = arca.ParseCUIT(*rep); err != nil {
			return err
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var out any
	switch *servicio {
	case "a4":
		if len(ids) != 1 {
			return errors.New("a4 consulta una CUIT por vez")
		}
		out, err = a4.New(auth, a4.Config{Env: a.env, CUITRepresentada: repCUIT}).GetPersona(ctx, ids[0])
	case "constancia":
		c := constancia.New(auth, constancia.Config{Env: a.env, CUITRepresentada: repCUIT})
		if len(ids) == 1 {
			out, err = c.GetPersona(ctx, ids[0])
		} else {
			out, err = c.GetPersonaList(ctx, ids)
		}
	default:
		return fmt.Errorf("servicio desconocido %q", *servicio)
	}
	if err != nil {
		return err
	}
	return a.printJSON(out)
}

// customer identifica al cliente con el módulo Customers. Si la condición frente al
// IVA es dudosa imprime los datos obtenidos y los motivos, y sale con error.
func (a *app) customer(args []string) error {
	if len(args) != 1 {
		return errors.New("indicar DNI, CUIT o CUIL")
	}
	auth, info, err := a.auth()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	svc := customers.New(auth, customers.Config{Env: a.env, CUIT: info.CUIT})
	c, err := svc.Find(ctx, args[0])
	var und *customers.UndeterminedError
	var multi *customers.MultipleError
	switch {
	case errors.As(err, &und):
		if err := a.printJSON(und.Customer); err != nil {
			return err
		}
		return fmt.Errorf("condición frente al IVA sin determinar:\n  - %s", strings.Join(und.Reasons, "\n  - "))
	case errors.As(err, &multi):
		return a.printJSON(multi.Customers)
	case err != nil:
		return err
	}
	return a.printJSON(c)
}

func (a *app) dummy(args []string) error {
	fs := flag.NewFlagSet("dummy", flag.ExitOnError)
	servicio := fs.String("servicio", "a4", "a4 | constancia | wsfe")
	fs.Parse(args)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var out any
	var err error
	switch *servicio {
	case "a4":
		out, err = a4.New(nil, a4.Config{Env: a.env}).Dummy(ctx)
	case "constancia":
		out, err = constancia.New(nil, constancia.Config{Env: a.env}).Dummy(ctx)
	case "wsfe":
		out, err = wsfe.New(nil, wsfe.Config{Env: a.env}).FEDummy(ctx)
	default:
		return fmt.Errorf("servicio desconocido %q", *servicio)
	}
	if err != nil {
		return err
	}
	return a.printJSON(out)
}

func (a *app) printJSON(v any) error {
	enc := json.NewEncoder(a.out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
