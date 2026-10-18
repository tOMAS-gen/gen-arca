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
	c, err := New(Config{CertPEM: certPEM, KeyPEM: keyPEM, URL: srv.URL, Now: func() time.Time { return now }})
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
	c, err := New(Config{CertPEM: certPEM, KeyPEM: keyPEM, URL: srv.URL})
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

func TestFileStore(t *testing.T) {
	s := FileStore{Dir: t.TempDir()}
	ctx := context.Background()
	if got, err := s.Load(ctx, "x"); got != nil || err != nil {
		t.Fatalf("store vacío: %v %v", got, err)
	}
	in := &arca.Ticket{Service: "x", Token: "t", Sign: "s", ExpirationTime: time.Now().Add(time.Hour).Round(time.Second)}
	if err := s.Save(ctx, in); err != nil {
		t.Fatal(err)
	}
	out, err := s.Load(ctx, "x")
	if err != nil || out.Token != "t" || !out.ExpirationTime.Equal(in.ExpirationTime) {
		t.Fatalf("roundtrip: %+v %v", out, err)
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
	c, err := New(Config{CertPEM: certPEM, KeyPEM: keyPEM, URL: srv.URL, Now: func() time.Time { return now },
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
	c2, _ := New(Config{CertPEM: far, KeyPEM: farKey, URL: srv.URL, OnCertExpiring: func(CertExpiry) { called = true }})
	c2.Ticket(ctx, "x")
	if called {
		t.Error("no debería avisar con un año de validez")
	}
}
