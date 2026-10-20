package wsaa

import (
	"crypto"
	"crypto/x509"
	"encoding/xml"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/digitorus/pkcs7"

	"github.com/tOMAS-gen/gen-arca/arca"
)

// loginTicketRequest es el TRA según la especificación técnica de WSAA.
type loginTicketRequest struct {
	XMLName xml.Name `xml:"loginTicketRequest"`
	Version string   `xml:"version,attr"`
	Header  struct {
		UniqueID       uint32 `xml:"uniqueId"`
		GenerationTime string `xml:"generationTime"`
		ExpirationTime string `xml:"expirationTime"`
	} `xml:"header"`
	Service string `xml:"service"`
}

// buildTRA arma el TRA con una ventana de ±10 minutos alrededor de now (tolera
// diferencias de reloj con los servidores de ARCA), en hora argentina con offset
// explícito, para no depender de la zona del proceso (un servidor en UTC).
func buildTRA(service string, now time.Time) ([]byte, error) {
	if service == "" {
		return nil, errors.New("wsaa: servicio vacío")
	}
	now = now.In(arca.ART)
	var r loginTicketRequest
	r.Version = "1.0"
	r.Header.UniqueID = uint32(now.Unix())
	r.Header.GenerationTime = now.Add(-10 * time.Minute).Format(time.RFC3339)
	r.Header.ExpirationTime = now.Add(10 * time.Minute).Format(time.RFC3339)
	r.Service = service
	out, err := xml.Marshal(r)
	if err != nil {
		return nil, fmt.Errorf("wsaa: armando TRA: %w", err)
	}
	return append([]byte(xml.Header), out...), nil
}

// signCMS firma el TRA como CMS SignedData con el contenido incluido (DER).
func signCMS(content []byte, cert *x509.Certificate, key crypto.PrivateKey) ([]byte, error) {
	sd, err := pkcs7.NewSignedData(content)
	if err != nil {
		return nil, fmt.Errorf("wsaa: CMS: %w", err)
	}
	sd.SetDigestAlgorithm(pkcs7.OIDDigestAlgorithmSHA256)
	if err := sd.AddSigner(cert, key, pkcs7.SignerInfoConfig{}); err != nil {
		return nil, fmt.Errorf("wsaa: firmando CMS: %w", err)
	}
	der, err := sd.Finish()
	if err != nil {
		return nil, fmt.Errorf("wsaa: cerrando CMS: %w", err)
	}
	return der, nil
}

type loginTicketResponse struct {
	Header struct {
		GenerationTime arca.DateTime `xml:"generationTime"`
		ExpirationTime arca.DateTime `xml:"expirationTime"`
	} `xml:"header"`
	Credentials struct {
		Token string `xml:"token"`
		Sign  string `xml:"sign"`
	} `xml:"credentials"`
}

func parseLoginTicketResponse(b []byte) (*arca.Ticket, error) {
	var r loginTicketResponse
	if err := xml.Unmarshal(b, &r); err != nil {
		return nil, fmt.Errorf("wsaa: loginTicketResponse inválido: %w", err)
	}
	if strings.TrimSpace(r.Credentials.Token) == "" || strings.TrimSpace(r.Credentials.Sign) == "" {
		return nil, errors.New("wsaa: loginTicketResponse sin token/sign")
	}
	return &arca.Ticket{
		Token:          strings.TrimSpace(r.Credentials.Token),
		Sign:           strings.TrimSpace(r.Credentials.Sign),
		GenerationTime: r.Header.GenerationTime.Time,
		ExpirationTime: r.Header.ExpirationTime.Time,
	}, nil
}
