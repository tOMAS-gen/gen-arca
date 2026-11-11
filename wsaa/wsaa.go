// Package wsaa implementa el Web Service de Autenticación y Autorización de ARCA.
//
// Flujo: se arma un TRA (loginTicketRequest), se firma como CMS con el certificado
// X.509 y la clave privada del contribuyente, se envía a LoginCms y se obtiene un
// Ticket de Acceso (token + sign) válido por 12 horas para un servicio.
//
// Client cachea los tickets por certificado, ambiente y servicio (Key): WSAA rechaza
// pedir un TA nuevo mientras haya uno vigente (coe.alreadyAuthenticated), así que hay que
// reutilizarlo. Para sobrevivir reinicios del proceso, configurar un Store persistente;
// para compartirlo entre instancias, uno que además implemente Locker.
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
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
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
	// Timeout es el plazo de cada llamada a ARCA; 0 = 30 s. La librería arma su propio
	// cliente HTTP (TLS verificado, proxy del entorno): no acepta uno de afuera.
	Timeout time.Duration
	// Store opcional para persistir tickets entre ejecuciones; por defecto en memoria.
	Store Store
	// RenewMargin: se pide un ticket nuevo cuando faltan menos que esto para que venza. Default 10m.
	RenewMargin time.Duration
	// AlreadyAuthenticatedRetry: después de un coe.alreadyAuthenticated no se vuelve a
	// pedir ese servicio a WSAA hasta que pase este tiempo (Error.RetryAt). Default 5 min.
	AlreadyAuthenticatedRetry time.Duration
	// OnStoreError recibe el error si no se pudo guardar un ticket en el Store. El ticket
	// igual se usa (queda en memoria del Client): perderlo dejaría el servicio sin acceso
	// hasta 12 h. Opcional.
	OnStoreError func(Key, error)
	// AllowUnknownIssuer acepta certificados que no emitió una AC de ARCA (autofirmados,
	// para tests). Por defecto New exige que el emisor corresponda a Env.
	AllowUnknownIssuer bool
	// Now permite fijar el reloj en tests.
	Now func() time.Time
	// TestHook es de uso interno de la librería (sus tests): el tipo es de un paquete
	// interno, así que desde afuera del módulo solo puede quedar en nil. La dirección del
	// servicio es fija y sale de Env.
	TestHook *testhook.Hook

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

// Client obtiene y cachea tickets de acceso. Es seguro para uso concurrente: el login
// de un servicio no bloquea a los demás.
type Client struct {
	url    string
	hc     *http.Client
	cert   *x509.Certificate
	key    crypto.PrivateKey
	cuit   int64
	env    arca.Environment
	store  Store
	margin time.Duration
	retry  time.Duration
	now    func() time.Time

	warn       time.Duration
	onExpiring func(CertExpiry)

	onStoreErr func(Key, error)

	mu         sync.Mutex           // protege lastNotice, locks, blocked y mem; nunca se mantiene durante la red
	mem        map[Key]*arca.Ticket // tickets que no se pudieron guardar en el Store
	lastNotice time.Time
	locks      map[string]*sync.Mutex // un lock por servicio
	blocked    map[string]time.Time   // servicio → hasta cuándo no reintentar (alreadyAuthenticated)
}

var _ arca.TicketProvider = (*Client)(nil)

// New crea un cliente WSAA validando certificado y clave, y que el certificado sea del
// ambiente pedido (lo emitió "Computadores Test" para homologación o "Computadores" para
// producción). Un certificado de otro emisor se rechaza salvo AllowUnknownIssuer.
func New(cfg Config) (*Client, error) {
	cert, key, err := parseCredentials(cfg.CertPEM, cfg.KeyPEM)
	if err != nil {
		return nil, err
	}
	if certEnv, ok := arca.IssuerEnvironment(cert.Issuer.CommonName); ok {
		if certEnv != cfg.Env {
			return nil, fmt.Errorf("wsaa: el certificado es de %s y se pidió %s", certEnv, cfg.Env)
		}
	} else if !cfg.AllowUnknownIssuer {
		return nil, fmt.Errorf("wsaa: el certificado no fue emitido por ARCA (emisor %q); para certificados de prueba usar AllowUnknownIssuer", cert.Issuer.CommonName)
	}
	if certCUIT(cert) == 0 && !cfg.AllowUnknownIssuer {
		return nil, fmt.Errorf("wsaa: el certificado no tiene la CUIT en el subject (serialNumber «CUIT …»): los de ARCA siempre la tienen")
	}
	c := &Client{
		cert:   cert,
		key:    key,
		cuit:   certCUIT(cert),
		env:    cfg.Env,
		store:  cfg.Store,
		margin: cfg.RenewMargin,
		retry:  cfg.AlreadyAuthenticatedRetry,
		now:    cfg.Now,

		warn:       cfg.CertWarning,
		onExpiring: cfg.OnCertExpiring,
		onStoreErr: cfg.OnStoreError,
		mem:        map[Key]*arca.Ticket{},
		locks:      map[string]*sync.Mutex{},
		blocked:    map[string]time.Time{},
	}
	c.url = URLTesting
	if cfg.Env == arca.Production {
		c.url = URLProduction
	}
	c.url = testhook.Endpoint(cfg.TestHook, testhook.WSAA, c.url)
	c.hc = soap.NewClient(cfg.Timeout, testhook.Wrapper(cfg.TestHook))
	if c.store == nil {
		c.store = NewMemoryStore()
	}
	if c.margin == 0 {
		c.margin = 10 * time.Minute
	}
	if c.retry == 0 {
		c.retry = 5 * time.Minute
	}
	if c.now == nil {
		c.now = time.Now
	}
	if c.warn == 0 {
		c.warn = 30 * 24 * time.Hour
	}
	return c, nil
}

// Key es la clave con que se guarda el ticket de service: la CUIT del certificado, el
// ambiente y el servicio.
func (c *Client) Key(service string) Key { return Key{CUIT: c.cuit, Env: c.env, Service: service} }

// Ticket devuelve un ticket vigente para service, pidiéndolo a WSAA solo si no hay uno
// en el Store. Si el certificado vence pronto, avisa con OnCertExpiring (fuera de todo
// lock). Dos llamadas concurrentes del mismo servicio hacen un solo login; servicios
// distintos no se esperan. Tras un coe.alreadyAuthenticated no vuelve a WSAA por ese
// servicio hasta Error.RetryAt (AlreadyAuthenticatedRetry).
func (c *Client) Ticket(ctx context.Context, service string) (*arca.Ticket, error) {
	now := c.now()
	if err := c.checkCert(now); err != nil {
		return nil, err
	}
	if notice := c.noticeDue(now); notice != nil {
		c.onExpiring(*notice)
	}
	k := c.Key(service)
	if t, err := c.load(ctx, k); err != nil || t != nil {
		return t, err
	}

	l := c.lock(service)
	l.Lock()
	defer l.Unlock()
	if t, err := c.load(ctx, k); err != nil || t != nil { // otra goroutine lo pidió mientras esperábamos
		return t, err
	}
	if until, ok := c.blockedUntil(service); ok {
		return nil, alreadyAuthenticated(until)
	}
	if lk, ok := c.store.(Locker); ok {
		unlock, err := lk.Lock(ctx, k)
		if err != nil {
			return nil, err
		}
		defer unlock()
		if t, err := c.load(ctx, k); err != nil || t != nil { // otro proceso lo pidió mientras esperábamos
			return t, err
		}
	}
	// El login y el guardado no dependen del ctx del que llama: si corta mientras WSAA
	// responde, el ticket ya existe en WSAA y perderlo dejaría el servicio sin acceso
	// hasta 12 h (coe.alreadyAuthenticated). Tienen su propio plazo.
	lctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), loginTimeout)
	defer cancel()
	t, err := c.login(lctx, service)
	if err != nil {
		var we *Error
		if errors.As(err, &we) && IsAlreadyAuthenticated(err) {
			// Otra instancia (sin Locker) pudo guardarlo mientras íbamos a WSAA.
			if t, lerr := c.load(ctx, k); lerr == nil && t != nil {
				return t, nil
			}
			until := c.now().Add(c.retry)
			c.block(service, until)
			we.RetryAt = until
		}
		return nil, err
	}
	c.save(lctx, k, t) // si el Store falla, queda en memoria del Client
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return t, nil
}

// loginTimeout es el plazo propio del login y el guardado del ticket.
const loginTimeout = time.Minute

// load lee el ticket (primero el que quedó en memoria por no poder guardarse, después
// el Store) y lo devuelve solo si sigue vigente.
func (c *Client) load(ctx context.Context, k Key) (*arca.Ticket, error) {
	c.mu.Lock()
	m := c.mem[k]
	c.mu.Unlock()
	if m.Valid(c.now(), c.margin) {
		return m, nil
	}
	t, err := c.store.Load(ctx, k)
	if err != nil {
		return nil, fmt.Errorf("wsaa: leyendo store: %w", err)
	}
	if t.Valid(c.now(), c.margin) {
		return t, nil
	}
	return nil, nil
}

func (c *Client) lock(service string) *sync.Mutex {
	c.mu.Lock()
	defer c.mu.Unlock()
	l, ok := c.locks[service]
	if !ok {
		l = &sync.Mutex{}
		c.locks[service] = l
	}
	return l
}

func (c *Client) blockedUntil(service string) (time.Time, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	until, ok := c.blocked[service]
	if !ok || !c.now().Before(until) {
		delete(c.blocked, service)
		return time.Time{}, false
	}
	return until, true
}

func (c *Client) block(service string, until time.Time) {
	c.mu.Lock()
	c.blocked[service] = until
	c.mu.Unlock()
}

// noticeDue decide, bajo lock, si corresponde avisar el vencimiento del certificado
// (como mucho una vez cada 24 h) y devuelve el aviso para llamarlo fuera del lock.
func (c *Client) noticeDue(now time.Time) *CertExpiry {
	if c.onExpiring == nil || now.Add(c.warn).Before(c.cert.NotAfter) {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if now.Sub(c.lastNotice) < 24*time.Hour {
		return nil
	}
	c.lastNotice = now
	e := c.CertExpiry()
	return &e
}

// Login pide siempre un ticket nuevo a WSAA (sin mirar el caché) y lo guarda en el
// Store, así el Ticket siguiente lo reutiliza. Preferir Ticket: si ya hay un ticket
// vigente, WSAA responde coe.alreadyAuthenticated.
func (c *Client) Login(ctx context.Context, service string) (*arca.Ticket, error) {
	t, err := c.login(ctx, service)
	if err != nil {
		return nil, err
	}
	c.save(ctx, c.Key(service), t)
	return t, nil
}

// save guarda el ticket en el Store; si falla, lo deja en memoria del Client y avisa.
func (c *Client) save(ctx context.Context, k Key, t *arca.Ticket) {
	if err := c.store.Save(ctx, k, t); err != nil {
		c.mu.Lock()
		c.mem[k] = t
		c.mu.Unlock()
		if c.onStoreErr != nil {
			c.onStoreErr(k, err)
		}
	}
}

// login pide el ticket a WSAA, sin caché ni Store.
func (c *Client) login(ctx context.Context, service string) (*arca.Ticket, error) {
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
	t.CUIT, t.Env, t.Service = c.cuit, c.env, service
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
	// RetryAt, con coe.alreadyAuthenticated, es desde cuándo Ticket volverá a intentar
	// ese servicio (antes devuelve este mismo error sin llamar a WSAA).
	RetryAt time.Time
}

func (e *Error) Error() string {
	s := "wsaa: " + e.Code + ": " + e.Message
	if e.Hint != "" {
		s += " → " + e.Hint
	}
	if !e.RetryAt.IsZero() {
		s += " (se reintenta a partir de las " + e.RetryAt.Format("15:04") + ")"
	}
	return s
}

func alreadyAuthenticated(until time.Time) *Error {
	const code = "coe.alreadyAuthenticated"
	return &Error{Code: code, Message: "ya hay un ticket vigente para este servicio", Hint: hints[code], RetryAt: until}
}

// certCUIT lee la CUIT del serialNumber del subject ("CUIT 20123456789"); 0 si no está.
func certCUIT(cert *x509.Certificate) int64 {
	if s, ok := strings.CutPrefix(cert.Subject.SerialNumber, "CUIT "); ok {
		cuit, _ := arca.ParseCUIT(s)
		return cuit
	}
	return 0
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
