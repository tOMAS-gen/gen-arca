package genarca_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"html"
	"io"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	genarca "github.com/tOMAS-gen/gen-arca"
	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/cert"
	"github.com/tOMAS-gen/gen-arca/customers"
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
	"github.com/tOMAS-gen/gen-arca/invoices"
	"github.com/tOMAS-gen/gen-arca/wsaa"
	"github.com/tOMAS-gen/gen-arca/wsfe"
)

// credentials arma un cert.Dir con un certificado emitido por una AC falsa que
// imita a la de ARCA (CN "Computadores Test" = homologación, "Computadores" = producción).
func credentials(t *testing.T, issuer string) cert.Dir {
	t.Helper()
	caKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	caTpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: issuer, Organization: []string{"AFIP"}},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	caDER, _ := x509.CreateCertificate(rand.Reader, caTpl, caTpl, &caKey.PublicKey, caKey)
	ca, _ := x509.ParseCertificate(caDER)

	d := cert.Dir(t.TempDir())
	csrPEM, _, err := d.Init(cert.Subject{CUIT: 20436823658, Organization: "gen", CommonName: "genstock2"})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := pem.Decode(csrPEM)
	csr, _ := x509.ParseCertificateRequest(b.Bytes)
	tpl := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: csr.Subject, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tpl, ca, csr.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Import(der); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestNew(t *testing.T) {
	d := credentials(t, "Computadores Test")
	g, err := genarca.New(genarca.Config{Credentials: string(d)})
	if err != nil {
		t.Fatal(err)
	}
	if g.Customers == nil || g.Invoices == nil || g.Auth == nil || g.Env != arca.Testing || g.CUIT != 20436823658 || g.Cert.CommonName != "genstock2" {
		t.Errorf("client: %+v", g)
	}
	if e := g.Auth.CertExpiry(); e.DaysLeft != 0 || e.NotAfter.IsZero() {
		t.Errorf("expiry: %+v", e)
	}
}

func TestNewAmbienteEquivocado(t *testing.T) {
	d := credentials(t, "Computadores Test")
	_, err := genarca.New(genarca.Config{Credentials: string(d), Production: true})
	if err == nil || !strings.Contains(err.Error(), "es de testing") {
		t.Fatalf("esperaba error de ambiente: %v", err)
	}
	prod := credentials(t, "Computadores")
	if g, err := genarca.New(genarca.Config{Credentials: string(prod), Production: true}); err != nil || g.Env != arca.Production {
		t.Fatalf("producción: %v", err)
	}
}

func TestNewSinCredenciales(t *testing.T) {
	if _, err := genarca.New(genarca.Config{}); err == nil {
		t.Error("esperaba error sin Credentials")
	}
	if _, err := genarca.New(genarca.Config{Credentials: t.TempDir()}); err == nil {
		t.Error("esperaba error con carpeta vacía")
	}
}

func TestNewEnMemoria(t *testing.T) {
	d := credentials(t, "Computadores Test")
	creds, err := d.Load()
	if err != nil {
		t.Fatal(err)
	}
	// DER, como lo baja el portal de producción: también se acepta.
	b, _ := pem.Decode(creds.CertPEM)
	g, err := genarca.New(genarca.Config{Certificate: b.Bytes, PrivateKey: creds.KeyPEM})
	if err != nil {
		t.Fatal(err)
	}
	if g.CUIT != 20436823658 || g.Cert.CommonName != "genstock2" || g.Env != arca.Testing {
		t.Errorf("client: %+v", g)
	}
	if _, err := genarca.New(genarca.Config{Certificate: creds.CertPEM, PrivateKey: creds.KeyPEM, Production: true}); err == nil || !strings.Contains(err.Error(), "es de testing") {
		t.Errorf("esperaba error de ambiente: %v", err)
	}
}

func TestNewMemoriaProduccionExigeStore(t *testing.T) {
	// Con credenciales en memoria y producción, un Store en memoria dejaría el servicio
	// sin acceso hasta 12 h en cada reinicio (alreadyAuthenticated): hay que pasar uno.
	creds, _ := credentials(t, "Computadores").Load()
	_, err := genarca.New(genarca.Config{Certificate: creds.CertPEM, PrivateKey: creds.KeyPEM, Production: true})
	if err == nil || !strings.Contains(err.Error(), "TicketStore") {
		t.Fatalf("esperaba error pidiendo TicketStore: %v", err)
	}
	if _, err := genarca.New(genarca.Config{Certificate: creds.CertPEM, PrivateKey: creds.KeyPEM, Production: true, TicketStore: wsaa.NewMemoryStore()}); err != nil {
		t.Errorf("con TicketStore explícito: %v", err)
	}
	// En homologación no hace falta.
	test, _ := credentials(t, "Computadores Test").Load()
	if _, err := genarca.New(genarca.Config{Certificate: test.CertPEM, PrivateKey: test.KeyPEM}); err != nil {
		t.Errorf("homologación sin TicketStore: %v", err)
	}
}

func TestNewEnMemoriaInvalido(t *testing.T) {
	d := credentials(t, "Computadores Test")
	creds, _ := d.Load()
	other, _ := credentials(t, "Computadores Test").Load()
	for name, cfg := range map[string]genarca.Config{
		"falta clave":   {Certificate: creds.CertPEM},
		"falta cert":    {PrivateKey: creds.KeyPEM},
		"otra clave":    {Certificate: creds.CertPEM, PrivateKey: other.KeyPEM},
		"las dos cosas": {Credentials: string(d), Certificate: creds.CertPEM, PrivateKey: creds.KeyPEM},
	} {
		if _, err := genarca.New(cfg); err == nil {
			t.Errorf("%s: esperaba error", name)
		}
	}
}

// loginCmsOK es una respuesta de WSAA con un ticket vigente por 12 h.
func loginCmsOK() string {
	exp := time.Now().Add(12 * time.Hour).Format(time.RFC3339)
	ticket := `<loginTicketResponse version="1.0"><header><uniqueId>1</uniqueId><generationTime>` + time.Now().Format(time.RFC3339) +
		`</generationTime><expirationTime>` + exp + `</expirationTime></header><credentials><token>TOK</token><sign>SIG</sign></credentials></loginTicketResponse>`
	return `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body>` +
		`<loginCmsResponse xmlns="http://wsaa.view.sua.dvadac.desein.afip.gov"><loginCmsReturn>` + html.EscapeString(ticket) +
		`</loginCmsReturn></loginCmsResponse></soapenv:Body></soapenv:Envelope>`
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// wsfeFixture es lo que responde arcaFalsa a cualquier pedido a wsfe.
var wsfeFixture = "FEParamGetPtosVenta.xml"

// arcaFalsa responde a WSAA, al padrón y a wsfe con fixtures según el host, y guarda
// los pedidos. Así se prueba el cableado de genarca.New sin red.
func arcaFalsa(t *testing.T) (*testhook.Hook, *[]string) {
	t.Helper()
	fixture := func(path string) string {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	var bodies []string
	fake := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		b, _ := io.ReadAll(r.Body)
		bodies = append(bodies, r.URL.Host+" "+string(b))
		var body string
		switch {
		case strings.Contains(r.URL.Host, "wsaa"):
			body = loginCmsOK()
		case strings.Contains(r.URL.Path, "constancia"):
			body = fixture("padron/constancia/testdata/getPersona_v2.xml")
		case strings.Contains(r.URL.Path, "wsfev1"):
			body = fixture("wsfe/testdata/" + wsfeFixture)
		default:
			return nil, fmt.Errorf("host inesperado %s", r.URL)
		}
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	return testhook.Wrap(nil, func(http.RoundTripper) http.RoundTripper { return fake }), &bodies
}

func TestNewCUITRepresentada(t *testing.T) {
	d := credentials(t, "Computadores Test")
	hook, bodies := arcaFalsa(t)
	g, err := genarca.New(genarca.Config{Credentials: string(d), CUIT: 20002460123, TestHook: hook})
	if err != nil {
		t.Fatal(err)
	}
	if g.CUIT != 20002460123 || g.Cert.CUIT != 20436823658 {
		t.Fatalf("CUIT representada %d, del certificado %d", g.CUIT, g.Cert.CUIT)
	}
	g.Customers.ByTaxID(context.Background(), 20188192514)
	var padron string
	for _, b := range *bodies {
		if strings.Contains(b, "getPersona_v2") {
			padron = b
		}
	}
	if !strings.Contains(padron, "<cuitRepresentada>20002460123</cuitRepresentada>") {
		t.Errorf("el padrón debe consultarse con la CUIT representada:\n%s", padron)
	}
	// El ticket se guarda bajo la CUIT del certificado, que es quien firma.
	if _, err := os.Stat(filepath.Join(string(d), "ta", "ta-20436823658-testing-ws_sr_constancia_inscripcion.json")); err != nil {
		t.Errorf("ticket: %v", err)
	}
}

func TestNewCUITInvalida(t *testing.T) {
	d := credentials(t, "Computadores Test")
	if _, err := genarca.New(genarca.Config{Credentials: string(d), CUIT: 123}); err == nil || !strings.Contains(err.Error(), "CUIT") {
		t.Fatalf("esperaba error de CUIT inválida: %v", err)
	}
}

func TestNewUmbral(t *testing.T) {
	d := credentials(t, "Computadores Test")
	hook, _ := arcaFalsa(t)
	g, err := genarca.New(genarca.Config{Credentials: string(d), TestHook: hook, IssuerCategory: customers.Monotax, FinalConsumerIDThreshold: 1000})
	if err != nil {
		t.Fatal(err)
	}
	_, err = g.Invoices.Preview(context.Background(), invoices.Invoice{
		PointOfSale: 1, Customer: customers.NewFinalConsumer(0, ""),
		Items: []invoices.Item{{Description: "x", Quantity: 1, UnitPrice: 1500}},
	})
	var val *invoices.ValidationError
	if !errors.As(err, &val) || !strings.Contains(err.Error(), "1000") {
		t.Fatalf("esperaba validación por el umbral de 1000: %v", err)
	}
}

type recordingStore struct {
	*wsaa.MemoryStore
	saved []wsaa.Key
}

func (r *recordingStore) Save(ctx context.Context, k wsaa.Key, t *arca.Ticket) error {
	r.saved = append(r.saved, k)
	return r.MemoryStore.Save(ctx, k, t)
}

func TestNewCredentialsRespetaTicketStore(t *testing.T) {
	// Con carpeta de credenciales y un TicketStore propio (ej. compartido en una base),
	// manda el propio: no se ignora en silencio.
	d := credentials(t, "Computadores Test")
	hook, _ := arcaFalsa(t)
	store := &recordingStore{MemoryStore: wsaa.NewMemoryStore()}
	g, err := genarca.New(genarca.Config{Credentials: string(d), TestHook: hook, TicketStore: store})
	if err != nil {
		t.Fatal(err)
	}
	g.Customers.ByTaxID(context.Background(), 20188192514)
	if len(store.saved) == 0 {
		t.Fatal("el TicketStore pasado no se usó")
	}
	if files, _ := filepath.Glob(filepath.Join(string(d), "ta", "*.json")); len(files) != 0 {
		t.Errorf("no debía escribir en la carpeta: %v", files)
	}
}

func TestNewOnEvents(t *testing.T) {
	wsfeFixture = "FEParamGetPtosVenta_602_events.xml"
	defer func() { wsfeFixture = "FEParamGetPtosVenta.xml" }()
	d := credentials(t, "Computadores Test")
	hook, _ := arcaFalsa(t)
	var got []string
	g, err := genarca.New(genarca.Config{Credentials: string(d), TestHook: hook, IssuerCategory: customers.Monotax,
		OnEvents: func(op string, ev []wsfe.Message) { got = append(got, op) }})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.Invoices.Issuer(context.Background()); err != nil || len(got) != 1 || got[0] != "FEParamGetPtosVenta" {
		t.Fatalf("OnEvents desde genarca: %v %v", got, err)
	}
}
