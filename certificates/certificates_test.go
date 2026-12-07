package certificates_test

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/cert"
	"github.com/tOMAS-gen/gen-arca/certificates"
)

const cuit = 20436823658

// fakeCA emite certificados a partir de un CSR, como el portal de ARCA
// (CN "Computadores Test" = homologación, "Computadores" = producción).
type fakeCA struct {
	cert *x509.Certificate
	key  *rsa.PrivateKey
}

func newCA(t *testing.T, cn string) *fakeCA {
	t.Helper()
	k, _ := rsa.GenerateKey(rand.Reader, 2048)
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: cn, Organization: []string{"AFIP"}, Country: []string{"AR"}},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(10 * 365 * 24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &k.PublicKey, k)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := x509.ParseCertificate(der)
	return &fakeCA{cert: c, key: k}
}

// issue devuelve el certificado en DER, como lo baja el portal de producción.
func (ca *fakeCA) issue(t *testing.T, csrPEM []byte, notAfter time.Time) []byte {
	t.Helper()
	b, _ := pem.Decode(csrPEM)
	csr, err := x509.ParseCertificateRequest(b.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: csr.Subject,
		NotBefore: notAfter.Add(-2 * 365 * 24 * time.Hour), NotAfter: notAfter,
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, ca.cert, csr.PublicKey, ca.key)
	if err != nil {
		t.Fatal(err)
	}
	return der
}

func parseCSR(t *testing.T, csrPEM []byte) *x509.CertificateRequest {
	t.Helper()
	b, _ := pem.Decode(csrPEM)
	if b == nil || b.Type != "CERTIFICATE REQUEST" {
		t.Fatalf("CSR PEM inválido: %s", csrPEM)
	}
	csr, err := x509.ParseCertificateRequest(b.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if err := csr.CheckSignature(); err != nil {
		t.Fatal(err)
	}
	return csr
}

func TestRequest(t *testing.T) {
	r, err := certificates.Request(cuit, "genstock2")
	if err != nil {
		t.Fatal(err)
	}
	csr := parseCSR(t, r.CSR)
	if got := csr.Subject.String(); got != "SERIALNUMBER=CUIT 20436823658,CN=genstock2,O=genstock2,C=AR" {
		t.Errorf("DN: %s", got)
	}
	key, err := cert.ParseKey(r.PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	rk := key.(*rsa.PrivateKey)
	if rk.N.BitLen() != cert.KeyBits || !rk.PublicKey.Equal(csr.PublicKey) {
		t.Errorf("clave: %d bits, coincide con CSR: %v", rk.N.BitLen(), rk.PublicKey.Equal(csr.PublicKey))
	}
	if r.CUIT != cuit || r.Alias != "genstock2" || r.Renewal() {
		t.Errorf("pedido: %+v", r)
	}
	steps := strings.Join(r.Steps(arca.Testing, []string{"wsfe"}), "\n")
	if !strings.Contains(steps, "Nuevo Certificado") || !strings.Contains(steps, "wsfe") {
		t.Errorf("pasos:\n%s", steps)
	}
}

func TestRequestOrganizacion(t *testing.T) {
	r, err := certificates.Request(cuit, "genstock2", certificates.WithOrganization("Mi Empresa SA"))
	if err != nil {
		t.Fatal(err)
	}
	if o := parseCSR(t, r.CSR).Subject.Organization; len(o) != 1 || o[0] != "Mi Empresa SA" {
		t.Errorf("O: %v", o)
	}
}

func TestRequestClavesDistintas(t *testing.T) {
	a, _ := certificates.Request(cuit, "genstock2")
	b, _ := certificates.Request(cuit, "genstock2")
	if bytes.Equal(a.PrivateKey, b.PrivateKey) {
		t.Error("dos pedidos con la misma clave")
	}
}

func TestRequestInvalido(t *testing.T) {
	for name, tc := range map[string]struct {
		cuit  int64
		alias string
		want  string
	}{
		"cuit":        {20436823659, "genstock2", "CUIT inválida"},
		"alias guion": {cuit, "gen-stock", "solo admite letras y números"},
		"alias vacío": {cuit, "", "obligatorios"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := certificates.Request(tc.cuit, tc.alias)
			if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.HasPrefix(err.Error(), "certificates: ") || strings.Contains(err.Error(), "cert:") {
				t.Fatalf("error: %v", err)
			}
		})
	}
}

func TestComplete(t *testing.T) {
	ca := newCA(t, "Computadores Test")
	r, _ := certificates.Request(cuit, "genstock2")
	der := ca.issue(t, r.CSR, time.Now().Add(365*24*time.Hour))

	c, err := certificates.Complete(r.PrivateKey, der, arca.Testing)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := pem.Decode(c.Certificate); b == nil || b.Type != "CERTIFICATE" || !bytes.Equal(b.Bytes, der) {
		t.Errorf("PEM normalizado: %s", c.Certificate)
	}
	if c.Info.CUIT != cuit || c.Info.CommonName != "genstock2" || c.Info.Env != "testing" {
		t.Errorf("info: %+v", c.Info)
	}
	// También acepta PEM.
	if _, err := certificates.Complete(r.PrivateKey, c.Certificate, arca.Testing); err != nil {
		t.Fatal(err)
	}
}

func TestCompleteRechaza(t *testing.T) {
	ca := newCA(t, "Computadores Test")
	r, _ := certificates.Request(cuit, "genstock2")
	other, _ := certificates.Request(cuit, "otro")
	vigente := ca.issue(t, r.CSR, time.Now().Add(365*24*time.Hour))

	for name, tc := range map[string]struct {
		key, cert []byte
		env       arca.Environment
		want      string
	}{
		"otra clave":    {other.PrivateKey, vigente, arca.Testing, "no corresponde a la clave"},
		"otro ambiente": {r.PrivateKey, vigente, arca.Production, "es de testing y se pidió production"},
		"vencido":       {r.PrivateKey, ca.issue(t, r.CSR, time.Now().Add(-time.Hour)), arca.Testing, "venció"},
		"no es de ARCA": {r.PrivateKey, newCA(t, "Otra AC").issue(t, r.CSR, time.Now().Add(time.Hour)), arca.Testing, "no es de ARCA"},
		"basura":        {r.PrivateKey, []byte("hola"), arca.Testing, "certificado inválido"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := certificates.Complete(tc.key, tc.cert, tc.env)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error: %v", err)
			}
		})
	}
}

func TestRenew(t *testing.T) {
	ca := newCA(t, "Computadores")
	r, _ := certificates.Request(cuit, "genstock2", certificates.WithOrganization("gen"))
	actual := ca.issue(t, r.CSR, time.Now().Add(10*24*time.Hour))

	ren, err := certificates.Renew(r.PrivateKey, actual)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ren.PrivateKey, r.PrivateKey) || !ren.Renewal() {
		t.Errorf("renovación: misma clave %v, Renewal %v", bytes.Equal(ren.PrivateKey, r.PrivateKey), ren.Renewal())
	}
	if got, want := parseCSR(t, ren.CSR).Subject.String(), parseCSR(t, r.CSR).Subject.String(); got != want {
		t.Errorf("DN: %s, want %s", got, want)
	}
	steps := strings.Join(ren.Steps(arca.Production, []string{"wsfe"}), "\n")
	if !strings.Contains(steps, "«Agregar certificado»") || strings.Contains(steps, "Nueva Relación") {
		t.Errorf("pasos de renovación:\n%s", steps)
	}
	nuevo := ca.issue(t, ren.CSR, time.Now().Add(2*365*24*time.Hour))
	if _, err := certificates.Complete(ren.PrivateKey, nuevo, arca.Production); err != nil {
		t.Fatal(err)
	}

	// Vencido también se renueva.
	vencido := ca.issue(t, r.CSR, time.Now().Add(-time.Hour))
	if _, err := certificates.Renew(r.PrivateKey, vencido); err != nil {
		t.Fatalf("renovar vencido: %v", err)
	}
	// Otra clave: no.
	other, _ := certificates.Request(cuit, "otro")
	if _, err := certificates.Renew(other.PrivateKey, actual); err == nil {
		t.Error("esperaba error con otra clave")
	}
}
