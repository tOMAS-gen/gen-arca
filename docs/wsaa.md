# Paquete `wsaa`

```go
import "github.com/tOMAS-gen/gen-arca/wsaa"
```

Autenticación ante ARCA (WSAA, método `LoginCms`). Firma un pedido con el certificado y obtiene un **ticket de acceso** (token + sign) que dura 12 horas y sirve para un servicio.

WSAA **rechaza** pedir un ticket nuevo mientras haya uno vigente (`coe.alreadyAuthenticated`). Por eso el cliente guarda los tickets en caché y los reutiliza. En sistemas que se reinician, usar un `Store` persistente (`FileStore`, o el de `cert.Dir`).

| Constante | Valor |
|---|---|
| `URLTesting` | `https://wsaahomo.afip.gov.ar/ws/services/LoginCms` |
| `URLProduction` | `https://wsaa.afip.gov.ar/ws/services/LoginCms` |

---

## `Config`

| Campo | Default | Descripción |
|---|---|---|
| `Env` | `arca.Testing` | Ambiente; elige la URL |
| `CertPEM`, `KeyPEM` | — (obligatorios) | Certificado y clave privada en PEM (clave PKCS#1 o PKCS#8) |
| `URL` | según `Env` | Reemplaza el endpoint |
| `HTTPClient` | timeout 30 s | Cliente HTTP propio |
| `Store` | en memoria | Dónde se guardan los tickets |
| `RenewMargin` | 10 min | Pide ticket nuevo cuando falta menos que esto para que venza |
| `Now` | `time.Now` | Reloj (para tests) |
| `CertWarning` | 30 días | Anticipación del aviso de vencimiento del certificado |
| `OnCertExpiring` | `nil` | Función que se llama cuando el certificado vence dentro de `CertWarning`. Como mucho una vez cada 24 h por cliente. |

`OnCertExpiring` es el gancho para que **el sistema se entere** antes de que el certificado venza: log, mail, métrica, alerta.

```go
cfg, _ := cert.Dir(".arca/production").WSAAConfig(arca.Production)
cfg.OnCertExpiring = func(e wsaa.CertExpiry) {
	alertar(fmt.Sprintf("Certificado ARCA vence el %s (%d días)", e.NotAfter.Format(time.DateOnly), e.DaysLeft))
}
auth, err := wsaa.New(cfg)
```

---

## `New(cfg Config) (*Client, error)`

Crea el cliente y valida el certificado y la clave.

**Errores:** PEM inválido o clave ilegible.

## `(*Client) Ticket(ctx, service string) (*arca.Ticket, error)`

Devuelve un ticket vigente para `service`:
1. Si el certificado está **vencido**, devuelve `*CertExpiredError` sin llamar a ARCA.
2. Si el certificado vence pronto, llama a `OnCertExpiring`.
3. Si hay un ticket vigente en el `Store`, lo devuelve.
4. Si no, pide uno a WSAA y lo guarda.

Es seguro llamarlo desde varias goroutines. **Es el método que hay que usar.**

```go
t, err := auth.Ticket(ctx, a4.Service)
```

## `(*Client) Login(ctx, service string) (*arca.Ticket, error)`

Pide **siempre** un ticket nuevo, sin caché. Si se llama dos veces en 12 horas, ARCA responde `coe.alreadyAuthenticated`. Solo para casos especiales; preferir `Ticket`.

## `(*Client) CertExpiry() CertExpiry`

Vencimiento del certificado en uso: `Subject`, `NotAfter`, `DaysLeft`. Útil para un health check.

```go
if e := auth.CertExpiry(); e.DaysLeft < 30 { /* avisar */ }
```

---

## Errores

### `*Error`

Error que devolvió WSAA. Tiene tres campos:
- `Code`: ej. `coe.notAuthorized`;
- `Message`: el texto de ARCA;
- `Hint`: qué hacer, si el código es conocido. `Error()` lo incluye después de `→`.

| Código | Causa / qué hacer |
|---|---|
| `coe.notAuthorized` | El certificado no está autorizado para ese servicio. Autorizarlo en WSASS o en el Administrador de Relaciones. |
| `coe.alreadyAuthenticated` | Ya hay un ticket vigente y se perdió el caché. Esperar a que venza (hasta 12 h). |
| `cms.cert.expired` | Certificado vencido |
| `cms.cert.untrusted` | Certificado autofirmado o de otro ambiente |
| `cms.sign.invalid`, `cms.bad` | El certificado y la clave no coinciden, o el ambiente es incorrecto |
| `xml.generationTime.invalid`, `xml.expirationTime.expired` | Reloj del sistema desfasado |

### `IsNotAuthorized(err) bool`, `IsAlreadyAuthenticated(err) bool`

Atajos para esos dos casos.

```go
if wsaa.IsNotAuthorized(err) { /* falta autorizar el servicio en el portal */ }
```

### `*CertExpiredError`

El certificado venció. Trae `NotAfter`. Lo devuelven `Ticket` y `Login` sin llegar a llamar a ARCA.

```go
var exp *wsaa.CertExpiredError
if errors.As(err, &exp) { /* renovar: arca cert init */ }
```

---

## Store de tickets

```go
type Store interface {
	Load(ctx context.Context, service string) (*arca.Ticket, error)
	Save(ctx context.Context, t *arca.Ticket) error
}
```

| Implementación | Uso |
|---|---|
| `NewMemoryStore()` | Default. Se pierde al reiniciar. |
| `FileStore{Dir: "..."}` | Un JSON por servicio (`ta-<servicio>.json`, permisos 0600), escrito de forma atómica |

Para guardar los tickets en una base de datos, implementar `Store`. Los tickets son credenciales: no exponerlos.
