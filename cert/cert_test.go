package cert

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"math/big"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/wsaa"
)

var subj = Subject{CUIT: 20188192514, Organization: "Mi Empresa SA", CommonName: "genarca"}

// fakeCA emite certificados a partir de un CSR, como hace el portal de ARCA.
type fakeCA struct {
	cert *x509.Certificate
	key  *rsa.PrivateKey
}

func newCA(t *testing.T) *fakeCA {
	t.Helper()
	return newNamedCA(t, "Computadores Test")
}

func newNamedCA(t *testing.T, cn string) *fakeCA {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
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

// issue devuelve el certificado en DER.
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

func pemCert(der []byte) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

func TestCreateCSRFormatoARCA(t *testing.T) {
	key, err := GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(key, []byte("-----BEGIN RSA PRIVATE KEY-----")) {
		t.Errorf("clave no es PKCS#1: %.40s", key)
	}
	csrPEM, err := CreateCSR(key, subj)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := pem.Decode(csrPEM)
	if b == nil || b.Type != "CERTIFICATE REQUEST" {
		t.Fatalf("CSR PEM: %s", csrPEM)
	}
	csr, err := x509.ParseCertificateRequest(b.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if err := csr.CheckSignature(); err != nil {
		t.Error(err)
	}
	if csr.Subject.SerialNumber != "CUIT 20188192514" || csr.Subject.CommonName != "genarca" || csr.Subject.Organization[0] != "Mi Empresa SA" || csr.Subject.Country[0] != "AR" {
		t.Errorf("subject: %+v", csr.Subject)
	}
	if k := csr.PublicKey.(*rsa.PublicKey); k.N.BitLen() != KeyBits {
		t.Errorf("bits: %d", k.N.BitLen())
	}
	// Mismo orden que el openssl del manual: /C=AR/O=.../CN=.../serialNumber=CUIT ...
	var rdn pkix.RDNSequence
	if _, err := asn1.Unmarshal(csr.RawSubject, &rdn); err != nil {
		t.Fatal(err)
	}
	want := []asn1.ObjectIdentifier{{2, 5, 4, 6}, {2, 5, 4, 10}, {2, 5, 4, 3}, {2, 5, 4, 5}}
	if len(rdn) != len(want) {
		t.Fatalf("RDN: %v", rdn)
	}
	// Tipos de string iguales a openssl: C y serialNumber PrintableString, O y CN UTF8String.
	var seq []asn1.RawValue
	if _, err := asn1.Unmarshal(csr.RawSubject, &seq); err != nil {
		t.Fatal(err)
	}
	tags := []int{asn1.TagPrintableString, asn1.TagUTF8String, asn1.TagUTF8String, asn1.TagPrintableString}
	for i, oid := range want {
		if !rdn[i][0].Type.Equal(oid) {
			t.Errorf("RDN[%d] = %v, quiero %v", i, rdn[i][0].Type, oid)
		}
		var set []struct {
			Type  asn1.ObjectIdentifier
			Value asn1.RawValue
		}
		if _, err := asn1.UnmarshalWithParams(seq[i].FullBytes, &set, "set"); err != nil {
			t.Fatal(err)
		}
		if set[0].Value.Tag != tags[i] {
			t.Errorf("RDN[%d] tag %d, quiero %d", i, set[0].Value.Tag, tags[i])
		}
	}
}

func TestSubjectInvalido(t *testing.T) {
	key, _ := GenerateKey()
	if _, err := CreateCSR(key, Subject{CUIT: 20188192515, Organization: "x", CommonName: "y"}); err == nil {
		t.Error("esperaba error por CUIT inválida")
	}
	if _, err := CreateCSR(key, Subject{CUIT: 20188192514}); err == nil {
		t.Error("esperaba error por O/CN vacíos")
	}
	// WSASS: "El Nombre simbólico del DN sólo puede contener números y/o letras."
	for _, cn := range []string{"gen-arca", "gen arca", "gen_arca", "genárca"} {
		if _, err := CreateCSR(key, Subject{CUIT: 20188192514, Organization: "x", CommonName: cn}); err == nil {
			t.Errorf("esperaba error por alias %q", cn)
		}
	}
}

func TestDirFlujoCompleto(t *testing.T) {
	ca := newCA(t)
	d := Dir(t.TempDir() + "/testing")

	if st, _, err := d.Status(time.Now()); err != nil || st != Empty {
		t.Fatalf("status inicial: %v %v", st, err)
	}

	csr, newKey, err := d.Init(subj)
	if err != nil || !newKey {
		t.Fatalf("init: %v newKey=%v", err, newKey)
	}
	fi, err := os.Stat(d.KeyPath())
	if err != nil {
		t.Fatalf("key.pem: %v", err)
	}
	// Windows no informa los permisos Unix: ahí se saltea solo esta aserción.
	if runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
		t.Errorf("key.pem permisos: %v, quiero 0600", fi.Mode().Perm())
	}
	if st, _, _ := d.Status(time.Now()); st != Pending {
		t.Errorf("status tras init: %v", st)
	}
	if _, err := d.Load(); err == nil || !strings.Contains(err.Error(), "importar") {
		t.Errorf("load sin cert: %v", err)
	}

	// Certificado de otra clave → rechazo.
	otherKey, _ := GenerateKey()
	otherCSR, _ := CreateCSR(otherKey, subj)
	if _, err := d.Import(pemCert(ca.issue(t, otherCSR, time.Now().Add(time.Hour)))); err == nil || !strings.Contains(err.Error(), "no corresponde") {
		t.Errorf("esperaba rechazo por clave distinta: %v", err)
	}
	// Vencido → rechazo.
	if _, err := d.Import(pemCert(ca.issue(t, csr, time.Now().Add(-time.Hour)))); err == nil || !strings.Contains(err.Error(), "venció") {
		t.Errorf("esperaba rechazo por vencido: %v", err)
	}

	// Válido, en DER (como el .crt del portal de producción).
	notAfter := time.Now().Add(2 * 365 * 24 * time.Hour).Truncate(time.Second)
	info, err := d.Import(ca.issue(t, csr, notAfter))
	if err != nil {
		t.Fatal(err)
	}
	if info.CUIT != 20188192514 || info.CommonName != "genarca" || info.Organization != "Mi Empresa SA" || !info.NotAfter.Equal(notAfter) || !strings.Contains(info.Issuer, "Computadores Test") {
		t.Errorf("info: %+v", info)
	}
	if b, _ := os.ReadFile(d.CertPath()); !bytes.HasPrefix(b, []byte("-----BEGIN CERTIFICATE-----")) {
		t.Error("cert.pem no quedó en PEM")
	}
	if st, i, _ := d.Status(time.Now()); st != Ready || i.CUIT != 20188192514 {
		t.Errorf("status: %v %+v", st, i)
	}
	if st, _, _ := d.Status(notAfter.Add(time.Second)); st != Expired {
		t.Errorf("status futuro: %v", st)
	}
	if !info.ExpiresWithin(time.Now(), 3*365*24*time.Hour) || info.ExpiresWithin(time.Now(), 24*time.Hour) {
		t.Error("ExpiresWithin")
	}

	cfg, err := d.WSAAConfig(arca.Production)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Env != arca.Production || cfg.Store != d.TicketStore() {
		t.Errorf("config: %+v", cfg)
	}
	// El certificado es de homologación: wsaa.New rechaza usarlo contra producción.
	if _, err := wsaa.New(cfg); err == nil || !strings.Contains(err.Error(), "es de testing") {
		t.Errorf("wsaa.New con cert de testing y Env producción: %v", err)
	}
	if cfgT, _ := d.WSAAConfig(arca.Testing); cfgT.Env != arca.Testing {
		t.Errorf("config testing: %+v", cfgT)
	} else if _, err := wsaa.New(cfgT); err != nil {
		t.Errorf("wsaa.New con credenciales del Dir: %v", err)
	}

	// Renovación: reutiliza la clave y guarda el certificado anterior.
	keyBefore, _ := os.ReadFile(d.KeyPath())
	csr2, newKey, err := d.Init(subj)
	if err != nil || newKey {
		t.Fatalf("renovar: %v newKey=%v", err, newKey)
	}
	if keyAfter, _ := os.ReadFile(d.KeyPath()); !bytes.Equal(keyBefore, keyAfter) {
		t.Error("Init pisó la clave privada")
	}
	if _, err := d.Import(pemCert(ca.issue(t, csr2, notAfter.Add(time.Hour)))); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(d.path("cert.prev.pem")); err != nil {
		t.Errorf("cert.prev.pem: %v", err)
	}
}

func TestImportSinClave(t *testing.T) {
	if _, err := Dir(t.TempDir()).Import([]byte("x")); err == nil || !strings.Contains(err.Error(), "Init") {
		t.Errorf("esperaba error por falta de clave: %v", err)
	}
}

func TestPortalSteps(t *testing.T) {
	svcs := []string{"ws_sr_padron_a4", "ws_sr_constancia_inscripcion"}
	for _, env := range []arca.Environment{arca.Testing, arca.Production} {
		steps := strings.Join(PortalSteps(env, subj, svcs, false), "\n")
		cuit := "20188192514" // homologación: el campo de WSASS pide los 11 números
		if env == arca.Production {
			cuit = "20-18819251-4"
		}
		wants := append([]string{"genarca", cuit}, svcs...)
		if env == arca.Production {
			// Producción lista los servicios por nombre, no por código.
			wants = []string{"genarca", cuit, "«Servicio Consulta Padron A4»", "«Consulta de constancia de inscripción»"}
		}
		for _, want := range wants {
			if !strings.Contains(steps, want) {
				t.Errorf("env %v: pasos sin %q:\n%s", env, want, steps)
			}
		}
		if strings.Contains(steps, `"`) || !strings.Contains(steps, "«genarca»") {
			t.Errorf("env %v: el alias va entre «» y sin comillas rectas:\n%s", env, steps)
		}
		if env == arca.Testing {
			// Los nombres tal como se leen en WSASS (recorrido real del 05/12/2026).
			for _, want := range []string{"«Nuevo Certificado»", "«Crear DN y obtener certificado»", "«Resultado»", "«Crear autorización a servicio»", "«Crear autorización de acceso»", "«ws_sr_padron_a4 -»"} {
				if !strings.Contains(steps, want) {
					t.Errorf("homologación: pasos sin %q:\n%s", want, steps)
				}
			}
		}
		if env == arca.Production {
			if !strings.Contains(steps, "20-18819251-4") {
				t.Errorf("producción: la CUIT del texto va con guiones:\n%s", steps)
			}
			// Los nombres tal como se leen en el portal de producción (recorrido real del 06/12/2026).
			for _, want := range []string{"«Administración de Certificados Digitales»", "«Agregar alias»", "«Seleccionar archivo»", "«Descargar»", "«Nueva Relación»", "WebServices", "«Computador Fiscal»", "«Confirmar»"} {
				if !strings.Contains(steps, want) {
					t.Errorf("producción: pasos sin %q:\n%s", want, steps)
				}
			}
		}
		if renew := strings.Join(PortalSteps(env, subj, svcs, true), "\n"); strings.Contains(renew, "ws_sr_padron_a4") || strings.Contains(renew, "Padron A4") || !strings.Contains(strings.ToLower(renew), "agregar certificado") {
			t.Errorf("env %v renovación:\n%s", env, renew)
		}
	}
}

func TestProductionServiceName(t *testing.T) {
	for svc, want := range map[string]string{
		"wsfe":                         "Facturación Electrónica",
		"ws_sr_padron_a13":             "Servicio Consulta Padron A13",
		"ws_sr_constancia_inscripcion": "Consulta de constancia de inscripción",
		"ws_otro":                      "ws_otro",
	} {
		if got := productionServiceName(svc); got != want {
			t.Errorf("%s: %q, quería %q", svc, got, want)
		}
	}
}

func TestEnvironmentProduccion(t *testing.T) {
	ca := newNamedCA(t, "Computadores")
	key, _ := GenerateKey()
	csr, _ := CreateCSR(key, subj)
	info, err := Inspect(ca.issue(t, csr, time.Now().Add(time.Hour)))
	if err != nil {
		t.Fatal(err)
	}
	if env, ok := info.Environment(); !ok || env != arca.Production {
		t.Errorf("env: %q", info.Env)
	}
}

func TestImportKey(t *testing.T) {
	d := Dir(t.TempDir() + "/prod")
	key, _ := GenerateKey()
	if err := d.ImportKey(key); err != nil {
		t.Fatal(err)
	}
	if err := d.ImportKey(key); err != nil {
		t.Errorf("reimportar la misma clave: %v", err)
	}
	other, _ := GenerateKey()
	if err := d.ImportKey(other); err == nil {
		t.Error("esperaba error al pisar con otra clave")
	}
	if err := d.ImportKey([]byte("basura")); err == nil {
		t.Error("esperaba error con PEM inválido")
	}
}

func TestExpiration(t *testing.T) {
	ca := newCA(t)
	d := Dir(t.TempDir())
	if _, err := d.Expiration(); err == nil {
		t.Error("esperaba error sin certificado")
	}
	csr, _, err := d.Init(subj)
	if err != nil {
		t.Fatal(err)
	}
	notAfter := time.Now().Add(400 * 24 * time.Hour).Truncate(time.Second)
	der := ca.issue(t, csr, notAfter)
	for name, data := range map[string][]byte{"DER": der, "PEM": pemCert(der)} {
		if got, err := Expiration(data); err != nil || !got.Equal(notAfter) {
			t.Errorf("%s: %v %v", name, got, err)
		}
	}
	if _, err := Expiration([]byte("x")); err == nil {
		t.Error("esperaba error con datos inválidos")
	}
	if _, err := d.Import(der); err != nil {
		t.Fatal(err)
	}
	if got, err := d.Expiration(); err != nil || !got.Equal(notAfter) {
		t.Errorf("Dir.Expiration: %v %v", got, err)
	}
}

// TestParseCertDERConEspacioAlFinal: un DER cuya firma termina en un byte de espacio
// (0x0A, 0x20…) no se puede recortar como si fuera texto. El portal de producción
// entrega DER, así que pasaba con ~2 % de los certificados reales.
func TestParseCertDERConEspacioAlFinal(t *testing.T) {
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "x"}, NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour)}
	var der []byte
	for i := 0; i < 5000; i++ {
		d, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
		if err != nil {
			t.Fatal(err)
		}
		if last := d[len(d)-1]; last == '\n' || last == ' ' || last == '\t' || last == '\r' {
			der = d
			break
		}
	}
	if der == nil {
		t.Skip("no salió un DER terminado en espacio")
	}
	if _, err := ToPEM(der); err != nil {
		t.Fatalf("DER válido rechazado: %v", err)
	}
	// Con PEM, los espacios alrededor sí se toleran.
	p := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	if _, err := ToPEM(append([]byte("\n  "), append(p, '\n', ' ')...)); err != nil {
		t.Fatalf("PEM con espacios rechazado: %v", err)
	}
}
