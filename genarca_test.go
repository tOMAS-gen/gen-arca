package genarca_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"

	genarca "github.com/tOMAS-gen/gen-arca"
	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/cert"
	"github.com/tOMAS-gen/gen-arca/wsaa"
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
