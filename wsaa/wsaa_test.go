package wsaa

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"encoding/xml"
	"errors"
	"html"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/digitorus/pkcs7"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
)

func testCredentials(t *testing.T) (certPEM, keyPEM []byte) {
	t.Helper()
	return credentialsUntil(t, time.Now().Add(time.Hour))
}

func credentialsUntil(t *testing.T, notAfter time.Time) (certPEM, keyPEM []byte) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test", SerialNumber: "CUIT 20002307554"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     notAfter,
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	return certPEM, keyPEM
}

func TestBuildTRA(t *testing.T) {
	now := time.Date(2026, 10, 17, 12, 0, 0, 0, time.UTC)
	b, err := buildTRA("ws_sr_padron_a4", now)
	if err != nil {
		t.Fatal(err)
	}
	var r loginTicketRequest
	if err := xml.Unmarshal(b, &r); err != nil {
		t.Fatal(err)
	}
	if r.Version != "1.0" || r.Service != "ws_sr_padron_a4" || r.Header.UniqueID == 0 {
		t.Fatalf("TRA inesperado: %+v", r)
	}
	gen, _ := time.Parse(time.RFC3339, r.Header.GenerationTime)
	exp, _ := time.Parse(time.RFC3339, r.Header.ExpirationTime)
	if !gen.Before(now) || !exp.After(now) {
		t.Fatalf("ventana inválida: %s .. %s", gen, exp)
	}
	if _, err := buildTRA("", now); err == nil {
		t.Fatal("esperaba error con servicio vacío")
	}
}

func TestSignCMSVerifies(t *testing.T) {
	certPEM, keyPEM := testCredentials(t)
	cert, key, err := parseCredentials(certPEM, keyPEM)
	if err != nil {
		t.Fatal(err)
	}
	content := []byte("<loginTicketRequest/>")
	der, err := signCMS(content, cert, key)
	if err != nil {
		t.Fatal(err)
	}
	p7, err := pkcs7.Parse(der)
	if err != nil {
		t.Fatal(err)
	}
	if err := p7.Verify(); err != nil {
		t.Fatalf("firma no verifica: %v", err)
	}
	if string(p7.Content) != string(content) {
		t.Fatalf("contenido embebido distinto: %q", p7.Content)
	}
}

func TestParseCredentialsErrors(t *testing.T) {
	certPEM, keyPEM := testCredentials(t)
	if _, _, err := parseCredentials([]byte("x"), keyPEM); err == nil {
		t.Error("esperaba error con certificado inválido")
	}
	if _, _, err := parseCredentials(certPEM, []byte("x")); err == nil {
		t.Error("esperaba error con clave inválida")
	}
}

const ticketXML = `<?xml version="1.0" encoding="UTF-8"?>
<loginTicketResponse version="1.0"><header>
<source>cn=wsaahomo,o=afip,c=ar,serialNumber=CUIT 33693450239</source>
<destination>serialNumber=CUIT 20002307554,cn=test</destination>
<uniqueId>1</uniqueId>
<generationTime>2026-10-17T11:50:00.000-03:00</generationTime>
<expirationTime>2026-10-17T23:50:00.000-03:00</expirationTime>
</header><credentials><token>TOKEN123</token><sign>SIGN456</sign></credentials></loginTicketResponse>`

func loginResponse(inner string) string {
	return `<?xml version="1.0" encoding="utf-8"?><soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body>` +
		`<loginCmsResponse xmlns="http://wsaa.view.sua.dvadac.desein.afip.gov"><loginCmsReturn>` + html.EscapeString(inner) +
		`</loginCmsReturn></loginCmsResponse></soapenv:Body></soapenv:Envelope>`
}

var in0Re = regexp.MustCompile(`<wsaa:in0>([^<]+)</wsaa:in0>`)

func TestTicketLoginAndCache(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), `xmlns:wsaa="`+namespace+`"`) {
			t.Errorf("request sin namespace wsaa: %s", body)
		}
		m := in0Re.FindSubmatch(body)
		if m == nil {
			t.Errorf("request sin in0: %s", body)
			return
		}
		der, err := base64.StdEncoding.DecodeString(string(m[1]))
		if err != nil {
			t.Errorf("in0 no es base64: %v", err)
		}
		p7, err := pkcs7.Parse(der)
		if err != nil || p7.Verify() != nil || !strings.Contains(string(p7.Content), "<service>ws_sr_padron_a4</service>") {
			t.Errorf("CMS inválido: %v", err)
		}
		io.WriteString(w, loginResponse(ticketXML))
	}))
	defer srv.Close()

	certPEM, keyPEM := testCredentials(t)
	now := time.Date(2026, 10, 17, 12, 0, 0, 0, time.FixedZone("ART", -3*3600))
	c, err := New(Config{AllowUnknownIssuer: true, CertPEM: certPEM, KeyPEM: keyPEM, TestHook: testhook.URL(nil, testhook.WSAA, srv.URL), Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	t1, err := c.Ticket(ctx, "ws_sr_padron_a4")
	if err != nil {
		t.Fatal(err)
	}
	if t1.Token != "TOKEN123" || t1.Sign != "SIGN456" || t1.Service != "ws_sr_padron_a4" {
		t.Fatalf("ticket inesperado: %+v", t1)
	}
	if t1.ExpirationTime.Hour() != 23 {
		t.Fatalf("expiración mal parseada: %v", t1.ExpirationTime)
	}
	if _, err := c.Ticket(ctx, "ws_sr_padron_a4"); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 1 {
		t.Fatalf("WSAA llamado %d veces, esperaba 1 (caché)", hits.Load())
	}
	// Cerca del vencimiento se renueva.
	now = time.Date(2026, 10, 17, 23, 45, 0, 0, time.FixedZone("ART", -3*3600))
	if _, err := c.Ticket(ctx, "ws_sr_padron_a4"); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 2 {
		t.Fatalf("esperaba renovación, hits=%d", hits.Load())
	}
}

func TestLoginFault(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		io.WriteString(w, `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><soapenv:Fault>`+
			`<faultcode xmlns:ns1="http://xml.apache.org/axis/">ns1:coe.alreadyAuthenticated</faultcode>`+
			`<faultstring>El CEE ya posee un TA valido para el acceso al WSN solicitado</faultstring></soapenv:Fault></soapenv:Body></soapenv:Envelope>`)
	}))
	defer srv.Close()
	certPEM, keyPEM := testCredentials(t)
	c, err := New(Config{AllowUnknownIssuer: true, CertPEM: certPEM, KeyPEM: keyPEM, TestHook: testhook.URL(nil, testhook.WSAA, srv.URL)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Ticket(context.Background(), "ws_sr_padron_a4")
	if !IsAlreadyAuthenticated(err) || IsNotAuthorized(err) {
		t.Fatalf("esperaba alreadyAuthenticated, got %v", err)
	}
	if e := err.(*Error); e.Hint == "" || !strings.Contains(err.Error(), "→ ") {
		t.Errorf("sin hint: %v", err)
	}
}

func TestCertExpiry(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
		io.WriteString(w, `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><soapenv:Fault>`+
			`<faultcode>ns1:coe.notAuthorized</faultcode><faultstring>no</faultstring></soapenv:Fault></soapenv:Body></soapenv:Envelope>`)
	}))
	defer srv.Close()

	now := time.Now()
	notAfter := now.Add(10 * 24 * time.Hour)
	certPEM, keyPEM := credentialsUntil(t, notAfter)
	var notices []CertExpiry
	c, err := New(Config{AllowUnknownIssuer: true, CertPEM: certPEM, KeyPEM: keyPEM, TestHook: testhook.URL(nil, testhook.WSAA, srv.URL), Now: func() time.Time { return now },
		OnCertExpiring: func(e CertExpiry) { notices = append(notices, e) }})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	c.Ticket(ctx, "x")
	c.Ticket(ctx, "x")
	if len(notices) != 1 || notices[0].DaysLeft != 9 || !notices[0].NotAfter.Equal(notAfter.Truncate(time.Second)) {
		t.Fatalf("aviso: %+v", notices)
	}
	now = now.Add(25 * time.Hour) // pasado un día, vuelve a avisar
	c.Ticket(ctx, "x")
	if len(notices) != 2 || notices[1].DaysLeft != 8 {
		t.Fatalf("segundo aviso: %+v", notices)
	}
	if e := c.CertExpiry(); e.DaysLeft != 8 || !strings.Contains(e.Subject, "CUIT 20002307554") {
		t.Errorf("CertExpiry: %+v", e)
	}

	before := hits.Load()
	now = notAfter.Add(time.Second)
	_, err = c.Ticket(ctx, "x")
	var exp *CertExpiredError
	if !errors.As(err, &exp) || hits.Load() != before {
		t.Fatalf("esperaba CertExpiredError sin llamar a WSAA: %v (hits %d→%d)", err, before, hits.Load())
	}
	if _, err := c.Login(ctx, "x"); !errors.As(err, &exp) {
		t.Errorf("Login con certificado vencido: %v", err)
	}

	// Lejos del vencimiento: sin aviso.
	far, farKey := credentialsUntil(t, time.Now().Add(365*24*time.Hour))
	called := false
	c2, _ := New(Config{AllowUnknownIssuer: true, CertPEM: far, KeyPEM: farKey, TestHook: testhook.URL(nil, testhook.WSAA, srv.URL), OnCertExpiring: func(CertExpiry) { called = true }})
	c2.Ticket(ctx, "x")
	if called {
		t.Error("no debería avisar con un año de validez")
	}
}

func TestBuildTRAZonaFija(t *testing.T) {
	// El TRA lleva la hora argentina con offset explícito, sin depender de la zona del proceso.
	now := time.Date(2026, 10, 17, 15, 0, 0, 0, time.UTC)
	b, err := buildTRA("wsfe", now)
	if err != nil {
		t.Fatal(err)
	}
	var r loginTicketRequest
	xml.Unmarshal(b, &r)
	if r.Header.GenerationTime != "2026-10-17T11:50:00-03:00" || r.Header.ExpirationTime != "2026-10-17T12:10:00-03:00" {
		t.Errorf("ventana: %s .. %s", r.Header.GenerationTime, r.Header.ExpirationTime)
	}
}

// issuedBy arma un certificado emitido por una AC con ese CN (como las de ARCA).
func issuedBy(t *testing.T, issuerCN string) (certPEM, keyPEM []byte) {
	t.Helper()
	return issuedBySubject(t, issuerCN, pkix.Name{CommonName: "genstock2", SerialNumber: "CUIT 20436823658"})
}

func issuedBySubject(t *testing.T, issuerCN string, subject pkix.Name) (certPEM, keyPEM []byte) {
	t.Helper()
	caKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	caTpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: issuerCN, Organization: []string{"AFIP"}},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	caDER, _ := x509.CreateCertificate(rand.Reader, caTpl, caTpl, &caKey.PublicKey, caKey)
	ca, _ := x509.ParseCertificate(caDER)
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	tpl := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: subject,
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour)}
	der, _ := x509.CreateCertificate(rand.Reader, tpl, ca, &key.PublicKey, caKey)
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
}

func TestNewValidaAmbienteDelCertificado(t *testing.T) {
	testing_, testingKey := issuedBy(t, "Computadores Test")
	if _, err := New(Config{Env: arca.Production, CertPEM: testing_, KeyPEM: testingKey}); err == nil || !strings.Contains(err.Error(), "es de testing") {
		t.Errorf("cert de testing con Env producción: %v", err)
	}
	if _, err := New(Config{Env: arca.Testing, CertPEM: testing_, KeyPEM: testingKey}); err != nil {
		t.Errorf("cert de testing con Env testing: %v", err)
	}
	prod, prodKey := issuedBy(t, "Computadores")
	if _, err := New(Config{Env: arca.Testing, CertPEM: prod, KeyPEM: prodKey}); err == nil || !strings.Contains(err.Error(), "es de production") {
		t.Errorf("cert de producción con Env testing: %v", err)
	}
	self, selfKey := testCredentials(t)
	if _, err := New(Config{CertPEM: self, KeyPEM: selfKey}); err == nil || !strings.Contains(err.Error(), "AllowUnknownIssuer") {
		t.Errorf("autofirmado sin permiso: %v", err)
	}
	c, err := New(Config{CertPEM: self, KeyPEM: selfKey, AllowUnknownIssuer: true})
	if err != nil {
		t.Fatal(err)
	}
	if k := c.Key("wsfe"); k.CUIT != 20002307554 || k.Env != arca.Testing || k.Service != "wsfe" || k.String() != "20002307554/testing/wsfe" {
		t.Errorf("Key: %+v %q", k, k.String())
	}
}

// slowWSAA responde el ticket después de leer de release (o enseguida si release es nil).
func slowWSAA(t *testing.T, hits *atomic.Int32, release <-chan struct{}) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		body, _ := io.ReadAll(r.Body)
		if release != nil && strings.Contains(string(body), "wsfe") {
			<-release
		}
		io.WriteString(w, loginResponse(ticketXML))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestTicketLockPorServicio(t *testing.T) {
	var hits atomic.Int32
	release := make(chan struct{})
	srv := slowWSAA(t, &hits, release)
	certPEM, keyPEM := testCredentials(t)
	now := time.Date(2026, 10, 17, 12, 0, 0, 0, time.FixedZone("ART", -3*3600))
	c, _ := New(Config{AllowUnknownIssuer: true, CertPEM: certPEM, KeyPEM: keyPEM, TestHook: testhook.URL(nil, testhook.WSAA, srv.URL), Now: func() time.Time { return now }})
	ctx := context.Background()

	wsfeDone := make(chan error, 1)
	go func() { _, err := c.Ticket(ctx, "wsfe"); wsfeDone <- err }()
	// Mientras el login de wsfe está trabado, otro servicio no debe esperar.
	a4Done := make(chan error, 1)
	go func() { _, err := c.Ticket(ctx, "ws_sr_padron_a4"); a4Done <- err }()
	select {
	case err := <-a4Done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("el ticket de a4 esperó al login de wsfe: el lock debe ser por servicio")
	}
	close(release)
	if err := <-wsfeDone; err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 2 {
		t.Errorf("logins: %d, quiero 2", hits.Load())
	}
}

func TestTicketDoubleCheck(t *testing.T) {
	// Dos goroutines piden el mismo servicio a la vez: un solo LoginCms.
	var hits atomic.Int32
	release := make(chan struct{})
	srv := slowWSAA(t, &hits, release)
	certPEM, keyPEM := testCredentials(t)
	now := time.Date(2026, 10, 17, 12, 0, 0, 0, time.FixedZone("ART", -3*3600))
	c, _ := New(Config{AllowUnknownIssuer: true, CertPEM: certPEM, KeyPEM: keyPEM, TestHook: testhook.URL(nil, testhook.WSAA, srv.URL), Now: func() time.Time { return now }})
	ctx := context.Background()
	done := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() { _, err := c.Ticket(ctx, "wsfe"); done <- err }()
	}
	time.Sleep(50 * time.Millisecond) // que las dos lleguen al lock
	close(release)
	for i := 0; i < 2; i++ {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if hits.Load() != 1 {
		t.Errorf("logins: %d, quiero 1 (double-check)", hits.Load())
	}
}

func alreadyAuthenticatedServer(t *testing.T, hits *atomic.Int32) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
		io.WriteString(w, `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><soapenv:Fault>`+
			`<faultcode xmlns:ns1="http://xml.apache.org/axis/">ns1:coe.alreadyAuthenticated</faultcode>`+
			`<faultstring>El CEE ya posee un TA valido para el acceso al WSN solicitado</faultstring></soapenv:Fault></soapenv:Body></soapenv:Envelope>`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestAlreadyAuthenticatedNoMartilla(t *testing.T) {
	var hits atomic.Int32
	srv := alreadyAuthenticatedServer(t, &hits)
	certPEM, keyPEM := testCredentials(t)
	now := time.Date(2026, 10, 17, 12, 0, 0, 0, time.FixedZone("ART", -3*3600))
	c, _ := New(Config{AllowUnknownIssuer: true, CertPEM: certPEM, KeyPEM: keyPEM, TestHook: testhook.URL(nil, testhook.WSAA, srv.URL), Now: func() time.Time { return now }})
	ctx := context.Background()
	_, err := c.Ticket(ctx, "wsfe")
	var e *Error
	if !errors.As(err, &e) || !IsAlreadyAuthenticated(err) || !e.RetryAt.Equal(now.Add(5*time.Minute)) {
		t.Fatalf("primer intento: %v", err)
	}
	// Dentro de la ventana no se vuelve a llamar a WSAA; el error dice cuándo reintentar.
	now = now.Add(time.Minute)
	_, err = c.Ticket(ctx, "wsfe")
	if !IsAlreadyAuthenticated(err) || hits.Load() != 1 || !strings.Contains(err.Error(), "12:05") {
		t.Fatalf("segundo intento: %v (hits %d)", err, hits.Load())
	}
	// Otro servicio no está bloqueado.
	c.Ticket(ctx, "ws_sr_padron_a4")
	if hits.Load() != 2 {
		t.Errorf("otro servicio debería intentar: hits %d", hits.Load())
	}
	// Pasada la ventana se reintenta.
	now = now.Add(6 * time.Minute)
	c.Ticket(ctx, "wsfe")
	if hits.Load() != 3 {
		t.Errorf("pasados 5 min debería reintentar: hits %d", hits.Load())
	}
}

func TestAlreadyAuthenticatedRecuperaDelStore(t *testing.T) {
	// Otra instancia hizo el login y guardó el ticket en el Store compartido mientras
	// nosotros íbamos a WSAA: se devuelve ese ticket, no el error.
	var hits atomic.Int32
	srv := alreadyAuthenticatedServer(t, &hits)
	certPEM, keyPEM := testCredentials(t)
	now := time.Date(2026, 10, 17, 12, 0, 0, 0, time.FixedZone("ART", -3*3600))
	store := &racingStore{Store: NewMemoryStore()}
	c, _ := New(Config{AllowUnknownIssuer: true, CertPEM: certPEM, KeyPEM: keyPEM, TestHook: testhook.URL(nil, testhook.WSAA, srv.URL), Store: store, Now: func() time.Time { return now }})
	store.onLoad = func(k Key) {
		if store.loads == 2 { // justo después del double-check, antes del login
			store.Store.Save(context.Background(), k, &arca.Ticket{CUIT: k.CUIT, Env: k.Env, Service: k.Service, Token: "de-otra-instancia", ExpirationTime: now.Add(11 * time.Hour)})
		}
	}
	tk, err := c.Ticket(context.Background(), "wsfe")
	if err != nil || tk.Token != "de-otra-instancia" {
		t.Fatalf("ticket = %+v, %v", tk, err)
	}
}

type racingStore struct {
	Store
	loads  int
	onLoad func(Key)
}

func (s *racingStore) Load(ctx context.Context, k Key) (*arca.Ticket, error) {
	s.loads++
	if s.onLoad != nil {
		s.onLoad(k)
	}
	return s.Store.Load(ctx, k)
}

func TestOnCertExpiringFueraDelLock(t *testing.T) {
	var hits atomic.Int32
	srv := slowWSAA(t, &hits, nil)
	notAfter := time.Now().Add(10 * 24 * time.Hour)
	certPEM, keyPEM := credentialsUntil(t, notAfter)
	var c *Client
	called := make(chan error, 1)
	cfg := Config{AllowUnknownIssuer: true, CertPEM: certPEM, KeyPEM: keyPEM, TestHook: testhook.URL(nil, testhook.WSAA, srv.URL),
		OnCertExpiring: func(CertExpiry) {
			// Un callback que pide un ticket (ej. para un health check) no debe trabarse.
			_, err := c.Ticket(context.Background(), "ws_sr_padron_a4")
			called <- err
		}}
	c, _ = New(cfg)
	done := make(chan struct{})
	go func() { c.Ticket(context.Background(), "wsfe"); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("deadlock: OnCertExpiring se llamó con el lock tomado")
	}
	if err := <-called; err != nil {
		t.Fatal(err)
	}
}

func TestTicketGuardaCUITYAmbiente(t *testing.T) {
	var hits atomic.Int32
	srv := slowWSAA(t, &hits, nil)
	certPEM, keyPEM := testCredentials(t)
	store := NewMemoryStore()
	now := time.Date(2026, 10, 17, 12, 0, 0, 0, time.FixedZone("ART", -3*3600))
	c, _ := New(Config{AllowUnknownIssuer: true, CertPEM: certPEM, KeyPEM: keyPEM, TestHook: testhook.URL(nil, testhook.WSAA, srv.URL), Store: store, Now: func() time.Time { return now }})
	tk, err := c.Ticket(context.Background(), "wsfe")
	if err != nil {
		t.Fatal(err)
	}
	if tk.CUIT != 20002307554 || tk.Env != arca.Testing {
		t.Errorf("ticket sin CUIT/ambiente: %+v", tk)
	}
	if got, _ := store.Load(context.Background(), Key{CUIT: 20002307554, Env: arca.Testing, Service: "wsfe"}); got == nil || got.Token != tk.Token {
		t.Errorf("no quedó guardado bajo la clave compuesta: %+v", got)
	}
}

func TestLoginSobreviveCtxCancelado(t *testing.T) {
	// El que pide el ticket corta (deadline de un request web) mientras WSAA responde: el
	// TA ya existe en WSAA, así que no se puede perder. La llamada siguiente lo tiene.
	var hits atomic.Int32
	release := make(chan struct{})
	srv := slowWSAA(t, &hits, release)
	certPEM, keyPEM := testCredentials(t)
	now := time.Date(2026, 10, 17, 12, 0, 0, 0, time.FixedZone("ART", -3*3600))
	c, _ := New(Config{AllowUnknownIssuer: true, CertPEM: certPEM, KeyPEM: keyPEM, TestHook: testhook.URL(nil, testhook.WSAA, srv.URL), Now: func() time.Time { return now }})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { _, err := c.Ticket(ctx, "wsfe"); done <- err }()
	time.Sleep(50 * time.Millisecond)
	cancel()
	close(release)
	<-done
	tk, err := c.Ticket(context.Background(), "wsfe")
	if err != nil || tk.Token != "TOKEN123" || hits.Load() != 1 {
		t.Fatalf("el ticket se perdió: %+v %v (logins %d)", tk, err, hits.Load())
	}
}

type failingStore struct{ Store }

func (failingStore) Save(context.Context, Key, *arca.Ticket) error { return errors.New("disco lleno") }

func TestSaveFallaNoPierdeElTicket(t *testing.T) {
	var hits atomic.Int32
	srv := slowWSAA(t, &hits, nil)
	certPEM, keyPEM := testCredentials(t)
	now := time.Date(2026, 10, 17, 12, 0, 0, 0, time.FixedZone("ART", -3*3600))
	var saveErr error
	c, _ := New(Config{AllowUnknownIssuer: true, CertPEM: certPEM, KeyPEM: keyPEM, TestHook: testhook.URL(nil, testhook.WSAA, srv.URL), Store: failingStore{NewMemoryStore()},
		Now: func() time.Time { return now }, OnStoreError: func(_ Key, err error) { saveErr = err }})
	for i := 0; i < 2; i++ {
		if tk, err := c.Ticket(context.Background(), "wsfe"); err != nil || tk.Token != "TOKEN123" {
			t.Fatalf("intento %d: %+v %v", i, tk, err)
		}
	}
	if hits.Load() != 1 || saveErr == nil {
		t.Errorf("logins %d (quiero 1), aviso de store %v", hits.Load(), saveErr)
	}
}

func TestNewExigeCUITEnElCertificado(t *testing.T) {
	// Sin CUIT en el subject la clave del Store sería 0 para todos: colisiones.
	c, k := issuedBySubject(t, "Computadores Test", pkix.Name{CommonName: "sin-cuit"})
	if _, err := New(Config{CertPEM: c, KeyPEM: k}); err == nil || !strings.Contains(err.Error(), "CUIT") {
		t.Errorf("certificado sin CUIT: %v", err)
	}
	if _, err := New(Config{CertPEM: c, KeyPEM: k, AllowUnknownIssuer: true}); err != nil {
		t.Errorf("con AllowUnknownIssuer (tests) se acepta: %v", err)
	}
}

func TestLoginGuardaEnElStore(t *testing.T) {
	// Login público no deja el ticket fuera del caché: si no, el Ticket siguiente
	// recibiría alreadyAuthenticated.
	var hits atomic.Int32
	srv := slowWSAA(t, &hits, nil)
	certPEM, keyPEM := testCredentials(t)
	now := time.Date(2026, 10, 17, 12, 0, 0, 0, time.FixedZone("ART", -3*3600))
	store := NewMemoryStore()
	c, _ := New(Config{AllowUnknownIssuer: true, CertPEM: certPEM, KeyPEM: keyPEM, TestHook: testhook.URL(nil, testhook.WSAA, srv.URL), Store: store, Now: func() time.Time { return now }})
	if _, err := c.Login(context.Background(), "wsfe"); err != nil {
		t.Fatal(err)
	}
	if tk, err := c.Ticket(context.Background(), "wsfe"); err != nil || tk.Token != "TOKEN123" || hits.Load() != 1 {
		t.Fatalf("Ticket después de Login: %+v %v (logins %d)", tk, err, hits.Load())
	}
}
