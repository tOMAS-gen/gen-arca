// Package certificates prepara y valida el certificado de ARCA sin guardar nada en
// disco: para sistemas que guardan las credenciales ellos mismos (base de datos,
// gestor de secretos).
//
//	req, err := certificates.Request(20123456789, "genstock2")
//	// req.PrivateKey: secreta, la guarda el sistema
//	// req.CSR: pública, el usuario la pega en el portal de ARCA (req.Steps)
//	c, err := certificates.Complete(req.PrivateKey, certPEM, arca.Testing)
//	g, err := genarca.New(genarca.Config{Certificate: c.Certificate, PrivateKey: req.PrivateKey})
//
// La parte del portal (clave fiscal, pegar el pedido, autorizar servicios) la hace
// el usuario a mano. Uso detallado en docs/certificates.md.
package certificates

import (
	"fmt"
	"strings"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/cert"
)

// CertRequest es un pedido de certificado listo para pegar en el portal.
type CertRequest struct {
	// CUIT dueña del certificado: la de quien entra al portal con clave fiscal.
	CUIT int64
	// Alias del certificado en el portal (CN del certificado).
	Alias string
	// Organization del DN.
	Organization string
	// PrivateKey es la clave privada en PEM. Secreta: la guarda el sistema y se
	// necesita para usar el certificado y para renovarlo.
	PrivateKey []byte
	// CSR es el pedido de certificado en PEM. Público: es lo que se pega en el portal.
	CSR []byte

	renew bool
}

// Renewal indica si el pedido es para un alias que ya existe (Renew).
func (r *CertRequest) Renewal() bool { return r.renew }

// Steps devuelve los pasos del portal de ARCA para obtener el certificado con este
// pedido y, si es un alias nuevo, autorizarlo a services.
func (r *CertRequest) Steps(env arca.Environment, services []string) []string {
	return cert.PortalSteps(env, r.subject(), services, r.renew)
}

func (r *CertRequest) subject() cert.Subject {
	return cert.Subject{CUIT: r.CUIT, Organization: r.Organization, CommonName: r.Alias}
}

// Option ajusta un pedido.
type Option func(*CertRequest)

// WithOrganization fija la organización del DN; por defecto es el alias.
func WithOrganization(org string) Option { return func(r *CertRequest) { r.Organization = org } }

// Request genera una clave privada nueva y el pedido de certificado para cuit y alias.
// El alias solo admite letras y números (el portal rechaza el resto).
func Request(cuit int64, alias string, opts ...Option) (*CertRequest, error) {
	r := &CertRequest{CUIT: cuit, Alias: alias, Organization: alias}
	for _, o := range opts {
		o(r)
	}
	key, err := cert.GenerateKey()
	if err != nil {
		return nil, wrap(err)
	}
	r.PrivateKey = key
	if r.CSR, err = cert.CreateCSR(key, r.subject()); err != nil {
		return nil, wrap(err)
	}
	return r, nil
}

// Renew arma un pedido nuevo para el alias de currentCert, con la misma clave y los
// mismos datos. Sirve antes y después de que venza el certificado.
func Renew(privateKey, currentCert []byte) (*CertRequest, error) {
	info, err := cert.Verify(currentCert, privateKey)
	if err != nil {
		return nil, wrap(err)
	}
	r := &CertRequest{CUIT: info.CUIT, Alias: info.CommonName, Organization: info.Organization, PrivateKey: privateKey, renew: true}
	if r.Organization == "" {
		r.Organization = r.Alias
	}
	if r.CSR, err = cert.CreateCSR(privateKey, r.subject()); err != nil {
		return nil, wrap(err)
	}
	return r, nil
}

// Certificate es un certificado de ARCA validado contra su clave.
type Certificate struct {
	// Certificate en PEM (normalizado: el portal de producción da DER).
	Certificate []byte
	// Info: CUIT, alias, vencimiento.
	Info *cert.Info
}

// Complete valida el certificado que dio el portal (PEM o DER): que corresponda a
// privateKey, que sea de env y que esté vigente.
func Complete(privateKey, certData []byte, env arca.Environment) (*Certificate, error) {
	info, err := cert.Verify(certData, privateKey)
	if err != nil {
		return nil, wrap(err)
	}
	if got, ok := info.Environment(); !ok {
		return nil, fmt.Errorf("certificates: el certificado no es de ARCA (emisor %s)", info.Issuer)
	} else if got != env {
		return nil, fmt.Errorf("certificates: el certificado es de %s y se pidió %s", got, env)
	}
	if info.Expired(time.Now()) {
		return nil, fmt.Errorf("certificates: el certificado venció el %s", info.NotAfter.Format(time.DateOnly))
	}
	p, err := cert.ToPEM(certData)
	if err != nil {
		return nil, wrap(err)
	}
	return &Certificate{Certificate: p, Info: info}, nil
}

// wrap reutiliza el error del conector con el prefijo de este paquete.
func wrap(err error) error { return &connError{err} }

type connError struct{ err error }

func (e *connError) Error() string {
	return "certificates: " + strings.TrimPrefix(e.err.Error(), "cert: ")
}
func (e *connError) Unwrap() error { return e.err }
