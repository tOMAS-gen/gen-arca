# Paquete `certificates`

```go
import "github.com/tOMAS-gen/gen-arca/certificates"
```

Prepara y valida el certificado de ARCA **sin guardar nada en disco**. Es para sistemas que guardan las credenciales ellos mismos (base de datos, gestor de secretos). Si alcanza con una carpeta, usar `cert.Dir` o el comando `arca cert` ([cert.md](cert.md)).

El sistema da la **CUIT y el alias**. La librería devuelve dos cosas:

| Qué | Para qué | Quién la guarda |
|---|---|---|
| `PrivateKey` | Clave privada (PEM). **Secreta.** Se usa para operar y para renovar. | El sistema |
| `CSR` | Pedido de certificado (PEM). **Público.** Es lo que el usuario pega en el portal de ARCA. | Nadie: se muestra al usuario |

La parte del portal la hace **el usuario a mano**, con su clave fiscal: pegar el pedido, copiar el certificado y autorizar los servicios. En homologación es **WSASS**; en producción, **Administración de Certificados Digitales**. `Steps` devuelve esos pasos.

```go
req, err := certificates.Request(20436823658, "genstock2")
db.SaveKey(req.PrivateKey)                // secreta
show(req.CSR, req.Steps(arca.Testing, []string{"wsfe", "ws_sr_constancia_inscripcion"}))

// el usuario pega en el sistema el certificado que le dio el portal
c, err := certificates.Complete(req.PrivateKey, certPEM, arca.Testing)
db.SaveCert(c.Certificate)                // público

g, err := genarca.New(genarca.Config{Certificate: c.Certificate, PrivateKey: req.PrivateKey})
```

---

## `Request(cuit int64, alias string, opts ...Option) (*CertRequest, error)`

Genera una clave privada nueva (RSA 2048) y el pedido de certificado, con el formato que pide ARCA: `/C=AR/O=<organización>/CN=<alias>/serialNumber=CUIT <cuit>`.

| Parámetro | Regla |
|---|---|
| `cuit` | CUIT válida (dígito verificador) de quien entra al portal con clave fiscal |
| `alias` | Nombre del certificado en el portal. **Solo letras y números**: WSASS rechaza guiones y espacios |
| `WithOrganization(org)` | Opcional. Organización del DN. Por defecto, el alias |

Cada llamada crea una clave **nueva**. Para renovar un certificado que ya existe, usar `Renew`.

**Errores:** CUIT inválida, alias vacío o con caracteres no permitidos.

```go
req, err := certificates.Request(20436823658, "genstock2", certificates.WithOrganization("Mi Empresa SA"))
```

## `Renew(privateKey, currentCert []byte) (*CertRequest, error)`

Arma un pedido nuevo para el mismo alias, con **la misma clave** y los datos del certificado actual. Sirve antes o después del vencimiento. En el portal se usa «Agregar certificado a alias» (no se crea un alias nuevo ni hacen falta nuevas autorizaciones).

**Errores:** el certificado no corresponde a la clave, o los datos no son un certificado.

```go
ren, err := certificates.Renew(key, crt)
show(ren.CSR, ren.Steps(arca.Testing, nil))
```

## `CertRequest`

| Campo / método | Qué es |
|---|---|
| `CUIT`, `Alias`, `Organization` | Datos del pedido |
| `PrivateKey` | Clave privada en PEM. Secreta |
| `CSR` | Pedido de certificado en PEM. Público: va al portal |
| `Renewal() bool` | `true` si salió de `Renew` |
| `Steps(env, services) []string` | Pasos del portal para este pedido. Con alias nuevo, incluye autorizar cada servicio de `services`; al renovar, se ignoran |

## `Complete(privateKey, certData []byte, env arca.Environment) (*Certificate, error)`

Valida el certificado que dio el portal (PEM, o el `.crt` DER de producción):
- corresponde a la clave privada;
- lo emitió ARCA para el ambiente `env` (homologación o producción);
- está vigente.

Devuelve `Certificate{Certificate, Info}`: el certificado normalizado a PEM y sus datos (`cert.Info`: CUIT, alias, vencimiento, ver [cert.md](cert.md#info)).

**Errores:** el certificado no corresponde a la clave (¿pedido de otra clave?), no es de ARCA, es del otro ambiente, ya venció, o los datos no son un certificado.

```go
c, err := certificates.Complete(key, pegado, arca.Testing)
fmt.Println(c.Info.CommonName, "vence", c.Info.NotAfter.Format(time.DateOnly))
```

## Después

- Usar la librería con las credenciales en memoria: `genarca.Config{Certificate, PrivateKey}` ([genarca.md](genarca.md#config)).
- Vencimiento: `cert.Expiration(c.Certificate)` y `Config.OnCertExpiring`. Para renovar: `Renew` → portal → `Complete`.
