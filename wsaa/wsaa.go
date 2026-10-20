// Package wsaa implementa el Web Service de Autenticación y Autorización de ARCA.
//
// Flujo: se arma un TRA (loginTicketRequest), se firma como CMS con el certificado
// X.509 y la clave privada del contribuyente, se envía a LoginCms y se obtiene un
// Ticket de Acceso (token + sign) válido por 12 horas para un servicio.
//
// Client cachea los tickets por servicio: WSAA rechaza pedir un TA nuevo mientras
// haya uno vigente (coe.alreadyAuthenticated), así que hay que reutilizarlo. Para
// sobrevivir reinicios del proceso, configurar un Store persistente.
package wsaa

import (
	"context"
	"crypto"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/internal/soap"
)

// URLs de LoginCms por ambiente.
const (
	URLTesting    = "https://wsaahomo.afip.gov.ar/ws/services/LoginCms"
	URLProduction = "https://wsaa.afip.gov.ar/ws/services/LoginCms"
)

const namespace = "http://wsaa.view.sua.dvadac.desein.afip.gov"

// Config configura el cliente WSAA.
type Config struct {
	Env arca.Environment
	// CertPEM y KeyPEM son el certificado X.509 y la clave privada (PKCS#1 o PKCS#8) en PEM.
	CertPEM []byte
	KeyPEM  []byte
	// URL reemplaza el endpoint por defecto del ambiente.
	URL string
	// HTTPClient opcional; por defecto uno con timeout de 30s.
	HTTPClient *http.Client
	// Store opcional para persistir tickets entre ejecuciones; por defecto en memoria.
	Store Store
	// RenewMargin: se pide un ticket nuevo cuando faltan menos que esto para que venza. Default 10m.
	RenewMargin time.Duration
	// Now permite fijar el reloj en tests.
	Now func() time.Time

	// CertWarning: con cuánta anticipación avisar que el certificado vence. Default 30 días.
	CertWarning time.Duration
	// OnCertExpiring se llama (como mucho una vez cada 24 h por Client) cuando el
	// certificado vence dentro de CertWarning, para que el sistema avise (log, mail,
	// métrica). Con el certificado ya vencido, Ticket devuelve *CertExpiredError.
	OnCertExpiring func(CertExpiry)
}

// CertExpiry describe el vencimiento del certificado en uso.
type CertExpiry struct {
	Subject  string
	NotAfter time.Time
	DaysLeft int
}

// CertExpiredError: el certificado venció; WSAA lo rechazaría (cms.cert.expired).
type CertExpiredError struct{ NotAfter time.Time }

func (e *CertExpiredError) Error() string {
	return "wsaa: el certificado venció el " + e.NotAfter.Format(time.DateOnly) + ": generar uno nuevo (arca cert init)"
}

// Store persiste tickets por servicio.
type Store interface {
	Load(ctx context.Context, service string) (*arca.Ticket, error)
	Save(ctx context.Context, t *arca.Ticket) error
}

// Client obtiene y cachea tickets de acceso. Es seguro para uso concurrente.
type Client struct {
	url    string
	hc     *http.Client
	cert   *x509.Certificate
	key    crypto.PrivateKey
	store  Store
	margin time.Duration
	now    func() time.Time

	warn       time.Duration
	onExpiring func(CertExpiry)

	mu         sync.Mutex
	lastNotice time.Time
}

var _ arca.TicketProvider = (*Client)(nil)

// New crea un cliente WSAA validando certificado y clave.
func New(cfg Config) (*Client, error) {
	cert, key, err := parseCredentials(cfg.CertPEM, cfg.KeyPEM)
	if err != nil {
		return nil, err
	}
	c := &Client{
		url:    cfg.URL,
		hc:     cfg.HTTPClient,
		cert:   cert,
		key:    key,
		store:  cfg.Store,
		margin: cfg.RenewMargin,
		now:    cfg.Now,

		warn:       cfg.CertWarning,
		onExpiring: cfg.OnCertExpiring,
	}
	if c.url == "" {
		c.url = URLTesting
		if cfg.Env == arca.Production {
			c.url = URLProduction
		}
	}
	if c.hc == nil {
		c.hc = &http.Client{Timeout: 30 * time.Second}
	}
	if c.store == nil {
		c.store = NewMemoryStore()
	}
	if c.margin == 0 {
		c.margin = 10 * time.Minute
	}
	if c.now == nil {
		c.now = time.Now
	}
	if c.warn == 0 {
		c.warn = 30 * 24 * time.Hour
	}
	return c, nil
}

// Ticket devuelve un ticket vigente para service, pidiéndolo a WSAA solo si no hay uno en el Store.
func (c *Client) Ticket(ctx context.Context, service string) (*arca.Ticket, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := c.now()
	if err := c.checkCert(now); err != nil {
		return nil, err
	}
	if c.onExpiring != nil && !now.Add(c.warn).Before(c.cert.NotAfter) && now.Sub(c.lastNotice) >= 24*time.Hour {
		c.lastNotice = now
		c.onExpiring(c.CertExpiry())
	}
	if t, err := c.store.Load(ctx, service); err != nil {
		return nil, fmt.Errorf("wsaa: leyendo store: %w", err)
	} else if t.Valid(c.now(), c.margin) {
		return t, nil
	}
	t, err := c.Login(ctx, service)
	if err != nil {
		return nil, err
	}
	if err := c.store.Save(ctx, t); err != nil {
		return nil, fmt.Errorf("wsaa: guardando ticket: %w", err)
	}
	return t, nil
}

// Login pide siempre un ticket nuevo a WSAA (sin caché). Preferir Ticket.
func (c *Client) Login(ctx context.Context, service string) (*arca.Ticket, error) {
	if err := c.checkCert(c.now()); err != nil {
		return nil, err
	}
	tra, err := buildTRA(service, c.now())
	if err != nil {
		return nil, err
	}
	cms, err := signCMS(tra, c.cert, c.key)
	if err != nil {
		return nil, err
	}
	req := loginCms{NS: namespace, In0: base64.StdEncoding.EncodeToString(cms)}
	var resp loginCmsResponse
	if err := soap.Call(ctx, c.hc, c.url, &req, &resp); err != nil {
		var f *arca.Fault
		if errors.As(err, &f) {
			code := faultCode(f.Code)
			return nil, &Error{Code: code, Message: f.Message, Hint: hints[code]}
		}
		return nil, fmt.Errorf("wsaa: %w", err)
	}
	t, err := parseLoginTicketResponse([]byte(resp.Return))
	if err != nil {
		return nil, err
	}
	t.Service = service
	return t, nil
}

// CertExpiry informa el vencimiento del certificado (útil para health checks).
func (c *Client) CertExpiry() CertExpiry {
	return CertExpiry{
		Subject:  c.cert.Subject.String(),
		NotAfter: c.cert.NotAfter,
		DaysLeft: int(c.cert.NotAfter.Sub(c.now()).Hours() / 24),
	}
}

func (c *Client) checkCert(now time.Time) error {
	if !now.Before(c.cert.NotAfter) {
		return &CertExpiredError{NotAfter: c.cert.NotAfter}
	}
	return nil
}

// Error es un error devuelto por WSAA (ej. coe.alreadyAuthenticated, cms.cert.expired).
type Error struct {
	Code    string
	Message string
	// Hint sugiere cómo resolverlo, si el código es conocido.
	Hint string
}

func (e *Error) Error() string {
	s := "wsaa: " + e.Code + ": " + e.Message
	if e.Hint != "" {
		s += " → " + e.Hint
	}
	return s
}

// hints traduce los códigos de error de WSAA (especificación técnica §10) a qué hacer.
var hints = map[string]string{
	"coe.notAuthorized":          "el certificado no está autorizado para este servicio: en testing WSASS «Crear Autorización a Servicio»; en producción Administrador de Relaciones «Nueva Relación»",
	"coe.alreadyAuthenticated":   "ya hay un ticket vigente para este servicio y se perdió el caché: esperar a que venza (hasta 12 h) o recuperar el Store",
	"cms.cert.expired":           "certificado vencido: generar un CSR nuevo y pedir otro certificado en el portal",
	"cms.cert.untrusted":         "certificado no emitido por ARCA para este ambiente (¿autofirmado, o de testing contra producción o viceversa?)",
	"cms.cert.invalid":           "el certificado todavía no es válido: revisar la hora del sistema",
	"cms.sign.invalid":           "firma rechazada: certificado y clave no coinciden, certificado vencido o ambiente equivocado",
	"cms.bad":                    "CMS rechazado: certificado y clave no coinciden o ambiente equivocado",
	"xml.generationTime.invalid": "reloj del sistema desfasado: sincronizar la hora",
	"xml.expirationTime.expired": "reloj del sistema desfasado: sincronizar la hora",
	"xml.source.invalid":         "el certificado no corresponde al DN registrado",
}

// IsAlreadyAuthenticated indica que ya existe un TA vigente para ese servicio y certificado.
func IsAlreadyAuthenticated(err error) bool {
	var e *Error
	return errors.As(err, &e) && strings.HasSuffix(e.Code, "alreadyAuthenticated")
}

// IsNotAuthorized indica que el certificado no tiene autorización para ese servicio.
func IsNotAuthorized(err error) bool {
	var e *Error
	return errors.As(err, &e) && strings.HasSuffix(e.Code, "notAuthorized")
}

func faultCode(code string) string {
	if i := strings.LastIndexByte(code, ':'); i >= 0 {
		return code[i+1:]
	}
	return code
}

type loginCms struct {
	XMLName xml.Name `xml:"wsaa:loginCms"`
	NS      string   `xml:"xmlns:wsaa,attr"`
	In0     string   `xml:"wsaa:in0"`
}

type loginCmsResponse struct {
	Return string `xml:"loginCmsReturn"`
}

func parseCredentials(certPEM, keyPEM []byte) (*x509.Certificate, crypto.PrivateKey, error) {
	cb, _ := pem.Decode(certPEM)
	if cb == nil {
		return nil, nil, errors.New("wsaa: certificado PEM inválido")
	}
	cert, err := x509.ParseCertificate(cb.Bytes)
	if err != nil {
		return nil, nil, fmt.Errorf("wsaa: certificado: %w", err)
	}
	kb, _ := pem.Decode(keyPEM)
	if kb == nil {
		return nil, nil, errors.New("wsaa: clave privada PEM inválida")
	}
	var key crypto.PrivateKey
	if key, err = x509.ParsePKCS1PrivateKey(kb.Bytes); err != nil {
		if key, err = x509.ParsePKCS8PrivateKey(kb.Bytes); err != nil {
			return nil, nil, fmt.Errorf("wsaa: clave privada: %w", err)
		}
	}
	return cert, key, nil
}
