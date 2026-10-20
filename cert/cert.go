// Package cert gestiona las credenciales (clave privada + certificado X.509) que
// usa WSAA para autenticarse ante ARCA.
//
// ARCA no ofrece API para emitir certificados: el pedido (CSR) se pega en un portal
// web con clave fiscal (WSASS en testing, "Administración de Certificados Digitales"
// en producción). Este paquete hace todo lo demás: genera la clave y el CSR con el
// formato que pide ARCA, valida el certificado emitido contra la clave, lo guarda e
// informa su fecha de validez (Expiration).
//
// Flujo típico con Dir (uso detallado en docs/cert.md):
//
//	d := cert.Dir(".arca/testing")
//	csr, _, _ := d.Init(cert.Subject{CUIT: 20123456789, Organization: "Mi Empresa", CommonName: "genarca"})
//	// → pegar csr en el portal, copiar el certificado
//	info, _ := d.Import(certPEM)
//	vence, _ := d.Expiration()
//	cfg, _ := d.WSAAConfig(arca.Testing)
//	auth, _ := wsaa.New(cfg)
package cert

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
)

// KeyBits es el tamaño de clave RSA que pide ARCA.
const KeyBits = 2048

// WarnBefore es la anticipación con la que se avisa que un certificado vence.
const WarnBefore = 30 * 24 * time.Hour

// Subject son los datos del DN del certificado: /C=AR/O=<Organization>/CN=<CommonName>/serialNumber=CUIT <CUIT>.
type Subject struct {
	// CUIT de la persona o empresa dueña del certificado (la que se loguea con clave fiscal).
	CUIT int64
	// Organization: nombre de la empresa.
	Organization string
	// CommonName: nombre del sistema; se usa también como alias en el portal, por eso
	// solo letras y números (WSASS rechaza guiones, espacios, etc.).
	CommonName string
}

func (s Subject) validate() error {
	if !arca.ValidCUIT(s.CUIT) {
		return fmt.Errorf("cert: CUIT inválida %d", s.CUIT)
	}
	if strings.TrimSpace(s.Organization) == "" || strings.TrimSpace(s.CommonName) == "" {
		return errors.New("cert: Organization y CommonName son obligatorios")
	}
	if !aliasRe.MatchString(s.CommonName) {
		return fmt.Errorf("cert: CommonName %q inválido: es el alias del portal y solo admite letras y números", s.CommonName)
	}
	return nil
}

var aliasRe = regexp.MustCompile(`^[A-Za-z0-9]+$`)

// GenerateKey crea una clave RSA de KeyBits bits en PEM PKCS#1 (igual que `openssl genrsa`).
func GenerateKey() ([]byte, error) {
	k, err := rsa.GenerateKey(rand.Reader, KeyBits)
	if err != nil {
		return nil, fmt.Errorf("cert: generando clave: %w", err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)}), nil
}

// CreateCSR arma el pedido de certificado (PEM) firmado con keyPEM, con el DN que exige ARCA.
func CreateCSR(keyPEM []byte, s Subject) ([]byte, error) {
	if err := s.validate(); err != nil {
		return nil, err
	}
	key, err := ParseKey(keyPEM)
	if err != nil {
		return nil, err
	}
	signer, ok := key.(crypto.Signer)
	if !ok {
		return nil, errors.New("cert: la clave no puede firmar")
	}
	subject, err := subjectDER(s)
	if err != nil {
		return nil, err
	}
	der, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{
		RawSubject:         subject,
		SignatureAlgorithm: x509.SHA256WithRSA,
	}, signer)
	if err != nil {
		return nil, fmt.Errorf("cert: generando CSR: %w", err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: der}), nil
}

// subjectDER codifica el DN igual que `openssl req -subj "/C=AR/O=.../CN=.../serialNumber=CUIT ..."`:
// C y serialNumber como PrintableString, O y CN como UTF8String (pkix.Name usaría
// PrintableString para todo lo que sea ASCII).
func subjectDER(s Subject) ([]byte, error) {
	attr := func(oid asn1.ObjectIdentifier, tag int, v string) []pkix.AttributeTypeAndValue {
		return []pkix.AttributeTypeAndValue{{Type: oid, Value: asn1.RawValue{Tag: tag, Bytes: []byte(v)}}}
	}
	return asn1.Marshal(pkix.RDNSequence{
		attr(asn1.ObjectIdentifier{2, 5, 4, 6}, asn1.TagPrintableString, "AR"),
		attr(asn1.ObjectIdentifier{2, 5, 4, 10}, asn1.TagUTF8String, s.Organization),
		attr(asn1.ObjectIdentifier{2, 5, 4, 3}, asn1.TagUTF8String, s.CommonName),
		attr(asn1.ObjectIdentifier{2, 5, 4, 5}, asn1.TagPrintableString, fmt.Sprintf("CUIT %d", s.CUIT)),
	})
}

// ParseKey lee una clave privada PEM en PKCS#1 o PKCS#8.
func ParseKey(keyPEM []byte) (crypto.PrivateKey, error) {
	b, _ := pem.Decode(keyPEM)
	if b == nil {
		return nil, errors.New("cert: clave privada PEM inválida")
	}
	if k, err := x509.ParsePKCS1PrivateKey(b.Bytes); err == nil {
		return k, nil
	}
	k, err := x509.ParsePKCS8PrivateKey(b.Bytes)
	if err != nil {
		return nil, fmt.Errorf("cert: clave privada: %w", err)
	}
	return k, nil
}

// Info resume un certificado emitido por ARCA.
type Info struct {
	CUIT         int64     `json:"cuit"`
	Organization string    `json:"organization"`
	CommonName   string    `json:"commonName"`
	Subject      string    `json:"subject"`
	Issuer       string    `json:"issuer"`
	SerialNumber string    `json:"serialNumber"`
	NotBefore    time.Time `json:"notBefore"`
	NotAfter     time.Time `json:"notAfter"`
	// Env es "testing" o "production" según la AC emisora ("" si no es de ARCA).
	Env string `json:"env"`
}

// Environment devuelve el ambiente según la AC que emitió el certificado:
// "Computadores Test" (homologación) o "Computadores" (producción).
func (i *Info) Environment() (arca.Environment, bool) {
	switch i.Env {
	case "testing":
		return arca.Testing, true
	case "production":
		return arca.Production, true
	}
	return arca.Testing, false
}

// DaysLeft son los días completos que faltan para el vencimiento (negativo si venció).
func (i *Info) DaysLeft(now time.Time) int { return int(i.NotAfter.Sub(now).Hours() / 24) }

// Expired indica si el certificado ya venció en now.
func (i *Info) Expired(now time.Time) bool { return !now.Before(i.NotAfter) }

// ExpiresWithin indica si vence dentro de d (o ya venció). Sirve para avisar con anticipación.
func (i *Info) ExpiresWithin(now time.Time, d time.Duration) bool {
	return !now.Add(d).Before(i.NotAfter)
}

// Inspect lee un certificado PEM o DER (el .crt que baja el portal) y devuelve sus datos.
func Inspect(certData []byte) (*Info, error) {
	c, err := parseCert(certData)
	if err != nil {
		return nil, err
	}
	return info(c), nil
}

// Expiration devuelve la fecha hasta la que es válido el certificado (PEM o DER).
func Expiration(certData []byte) (time.Time, error) {
	c, err := parseCert(certData)
	if err != nil {
		return time.Time{}, err
	}
	return c.NotAfter, nil
}

// Verify comprueba que el certificado corresponda a la clave privada y devuelve sus datos.
func Verify(certData, keyPEM []byte) (*Info, error) {
	c, err := parseCert(certData)
	if err != nil {
		return nil, err
	}
	key, err := ParseKey(keyPEM)
	if err != nil {
		return nil, err
	}
	pub, ok := key.(interface{ Public() crypto.PublicKey })
	if !ok {
		return nil, errors.New("cert: tipo de clave no soportado")
	}
	if eq, ok := c.PublicKey.(interface{ Equal(crypto.PublicKey) bool }); !ok || !eq.Equal(pub.Public()) {
		return nil, errors.New("cert: el certificado no corresponde a la clave privada (¿CSR de otra clave?)")
	}
	return info(c), nil
}

// ToPEM normaliza un certificado PEM o DER a PEM.
func ToPEM(certData []byte) ([]byte, error) {
	c, err := parseCert(certData)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: c.Raw}), nil
}

func parseCert(data []byte) (*x509.Certificate, error) {
	// PEM tolera espacios alrededor; DER no se recorta nunca: la firma puede terminar
	// en un byte que parezca espacio (0x0A, 0x20) y TrimSpace lo rompería.
	der := data
	if b, _ := pem.Decode(bytes.TrimSpace(data)); b != nil {
		if b.Type != "CERTIFICATE" {
			return nil, fmt.Errorf("cert: se esperaba CERTIFICATE y llegó %s", b.Type)
		}
		der = b.Bytes
	}
	c, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, fmt.Errorf("cert: certificado inválido: %w", err)
	}
	return c, nil
}

func info(c *x509.Certificate) *Info {
	i := &Info{
		CommonName:   c.Subject.CommonName,
		Subject:      c.Subject.String(),
		Issuer:       c.Issuer.String(),
		SerialNumber: c.SerialNumber.String(),
		NotBefore:    c.NotBefore,
		NotAfter:     c.NotAfter,
	}
	if strings.EqualFold(c.Issuer.CommonName, "Computadores Test") {
		i.Env = "testing"
	} else if strings.EqualFold(c.Issuer.CommonName, "Computadores") {
		i.Env = "production"
	}
	if len(c.Subject.Organization) > 0 {
		i.Organization = c.Subject.Organization[0]
	}
	if s, ok := strings.CutPrefix(c.Subject.SerialNumber, "CUIT "); ok {
		i.CUIT, _ = arca.ParseCUIT(s)
	}
	return i
}
