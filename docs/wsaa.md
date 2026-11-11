# Paquete `wsaa`

```go
import "github.com/tOMAS-gen/gen-arca/wsaa"
```

Autenticación ante ARCA (WSAA, método `LoginCms`). Firma un pedido con el certificado y obtiene un **ticket de acceso** (token + sign) que dura 12 horas y sirve para un servicio.

WSAA **rechaza** pedir un ticket nuevo mientras haya uno vigente (`coe.alreadyAuthenticated`). Por eso el cliente guarda los tickets en caché, por certificado, ambiente y servicio (`Key`), y los reutiliza. En sistemas que se reinician, usar un `Store` persistente (`FileStore`, o el de `cert.Dir`); con varias instancias, uno compartido (base de datos) que además implemente `Locker`. Ver [Store de tickets](#store-de-tickets).

| Constante | Valor |
|---|---|
| `URLTesting` | `https://wsaahomo.afip.gov.ar/ws/services/LoginCms` |
| `URLProduction` | `https://wsaa.afip.gov.ar/ws/services/LoginCms` |

---

## `Config`

| Campo | Default | Descripción |
|---|---|---|
| `Env` | `arca.Testing` | Ambiente: elige la dirección de LoginCms, que es fija |
| `CertPEM`, `KeyPEM` | — (obligatorios) | Certificado y clave privada en PEM (clave PKCS#1 o PKCS#8) |
| `Timeout` | 30 s | Plazo de cada llamada a LoginCms. La librería arma su propio cliente HTTP (TLS verificado, proxy del entorno): no acepta uno de afuera |
| `Store` | en memoria | Dónde se guardan los tickets |
| `OnStoreError` | `nil` | Aviso si no se pudo guardar un ticket. El ticket se usa igual (queda en memoria del cliente) |
| `RenewMargin` | 10 min | Pide ticket nuevo cuando falta menos que esto para que venza |
| `AlreadyAuthenticatedRetry` | 5 min | Tras un `coe.alreadyAuthenticated`, cuánto esperar antes de volver a pedir ese servicio a WSAA |
| `AllowUnknownIssuer` | `false` | Acepta certificados que no emitió ARCA (autofirmados, para tests) |
| `Now` | `time.Now` | Reloj (para tests) |
| `CertWarning` | 30 días | Anticipación del aviso de vencimiento del certificado |
| `OnCertExpiring` | `nil` | Función que se llama cuando el certificado vence dentro de `CertWarning`. Como mucho una vez cada 24 h por cliente. |

La dirección de LoginCms es **fija** y sale de `Env` (`URLTesting` o `URLProduction`): ningún campo, función ni variable de entorno la cambia, así un sistema que importa la librería no puede apuntarla a otro servidor. (`TestHook` es de uso interno de los tests de la librería; desde afuera del módulo solo puede quedar en `nil`.)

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

Crea el cliente y valida el certificado y la clave, y que el certificado sea del ambiente pedido: lo emitió «Computadores Test» (homologación) o «Computadores» (producción). Un certificado de otro emisor se rechaza salvo `AllowUnknownIssuer`.

**Errores:** PEM inválido, clave ilegible, certificado del otro ambiente, de un emisor desconocido o sin CUIT en el subject (los de ARCA siempre la tienen; para certificados de prueba, `AllowUnknownIssuer`).

## `(*Client) Ticket(ctx, service string) (*arca.Ticket, error)`

Devuelve un ticket vigente para `service`:
1. Si el certificado está **vencido**, devuelve `*CertExpiredError` sin llamar a ARCA.
2. Si el certificado vence pronto, llama a `OnCertExpiring` (fuera de todo lock: el callback puede pedir tickets).
3. Si hay un ticket vigente en el `Store`, lo devuelve.
4. Si no, toma el lock de ese servicio (otros servicios no esperan), vuelve a mirar el `Store`, y si el `Store` es `Locker` toma también su lock (otros procesos esperan y después encuentran el ticket).
5. Pide el ticket a WSAA y lo guarda con su `Key`. El login y el guardado tienen plazo propio (1 min) y no dependen del `context` del que llama: si corta mientras WSAA responde, el ticket no se pierde y lo recibe la llamada siguiente. Si el `Store` falla al guardar, el ticket queda en memoria del cliente y se avisa con `OnStoreError`.

Si WSAA responde `coe.alreadyAuthenticated` (alguien ya tiene el ticket y no está en el `Store`), vuelve a mirar el `Store` por si otra instancia lo guardó mientras tanto; si no, devuelve el `*Error` con `RetryAt` y **no vuelve a llamar a WSAA por ese servicio** hasta esa hora (`AlreadyAuthenticatedRetry`): un bucle de reintentos no martilla a ARCA.

Es seguro llamarlo desde varias goroutines: dos pedidos simultáneos del mismo servicio hacen un solo login. **Es el método que hay que usar.**

## `(*Client) Key(service string) Key`

La clave con que se guarda el ticket de `service`: CUIT del certificado, ambiente y servicio.

```go
t, err := auth.Ticket(ctx, a4.Service)
```

## `(*Client) Login(ctx, service string) (*arca.Ticket, error)`

Pide **siempre** un ticket nuevo, sin mirar el caché, y lo guarda en el `Store` (el `Ticket` siguiente lo reutiliza). Si ya hay un ticket vigente, ARCA responde `coe.alreadyAuthenticated`. Solo para casos especiales; preferir `Ticket`.

## `(*Client) CertExpiry() CertExpiry`

Vencimiento del certificado en uso: `Subject`, `NotAfter`, `DaysLeft`. Útil para un health check.

```go
if e := auth.CertExpiry(); e.DaysLeft < 30 { /* avisar */ }
```

---

## Errores

### `*Error`

Error que devolvió WSAA. Campos:
- `Code`: ej. `coe.notAuthorized`;
- `Message`: el texto de ARCA;
- `Hint`: qué hacer, si el código es conocido. `Error()` lo incluye después de `→`;
- `RetryAt`: con `coe.alreadyAuthenticated`, desde cuándo `Ticket` vuelve a intentar.

| Código | Causa / qué hacer |
|---|---|
| `coe.notAuthorized` | El certificado no está autorizado para ese servicio. Autorizarlo en WSASS o en el Administrador de Relaciones. |
| `coe.alreadyAuthenticated` | Ya hay un ticket vigente y no está en el `Store` (se perdió el caché, o lo pidió otro proceso que no comparte el `Store`). No hay forma de recuperarlo de WSAA: esperar a que venza (hasta 12 h). `Ticket` reintenta solo a partir de `RetryAt`. Para que no pase: `Store` persistente y compartido. |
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
type Key struct {
	CUIT    int64            // la del certificado
	Env     arca.Environment
	Service string
}
func (k Key) String() string // "20436823658/testing/wsfe"

type Store interface {
	Load(ctx context.Context, k Key) (*arca.Ticket, error) // nil, nil si no hay
	Save(ctx context.Context, k Key, t *arca.Ticket) error
}

// Opcional: serializa el login entre procesos o instancias que comparten el Store.
type Locker interface {
	Lock(ctx context.Context, k Key) (unlock func(), err error)
}
```

La clave lleva CUIT y ambiente: un mismo `Store` sirve para varios certificados (varias CUIT en un proceso, ver [genarca.md](genarca.md#varias-cuit)) y para homologación y producción a la vez, sin mezclar tickets. El `arca.Ticket` guardado trae `CUIT`, `Env` y `Service`.

| Implementación | Uso |
|---|---|
| `NewMemoryStore()` | Default. Se pierde al reiniciar: **no usar en producción** (`genarca.New` lo rechaza salvo que se pase explícito). |
| `FileStore{Dir: "..."}` | Un JSON por clave (`ta-<cuit>-<ambiente>-<servicio>.json`, permisos 0600), escrito de forma atómica. Implementa `Locker` con un archivo `.lock` con token propio, creado de forma atómica y renovado mientras se tiene (un login lento no parece abandonado); uno sin renovar por más de 2 minutos es de un proceso muerto y lo aparta un solo proceso; liberar no borra un lock ajeno: varios procesos pueden compartir la carpeta, por ejemplo el comando `arca` y un servidor. Con `ReadLegacy: true` lee también el nombre anterior (`ta-<servicio>.json`) si no existe el nuevo, así una actualización no pide un ticket que WSAA rechazaría; ese archivo no dice de qué certificado es, así que solo se activa en carpetas de un único certificado (lo hace `cert.Dir.TicketStore`). Un archivo corrupto se aparta como `.corrupt`. |

**En Windows** los permisos 0600 no protegen el archivo: Windows no los aplica. Quien guarda tickets en Windows tiene que cuidar el acceso a la carpeta por su cuenta (permisos de la carpeta o del usuario del servicio).

### Store propio (base de datos)

Para varias instancias del mismo sistema hace falta un `Store` compartido. Implementar `Store` (y `Locker` si la base lo permite) y verificarlo con el test de contrato `wsaa/storetest`:

```go
func TestSQLStore(t *testing.T) {
	storetest.Run(t, func(t *testing.T) wsaa.Store { return &SQLStore{DB: dbDePrueba(t)} })
}
```

Ejemplo con `database/sql` (tabla `arca_tickets(key TEXT PRIMARY KEY, ticket TEXT)`):

```go
type SQLStore struct{ DB *sql.DB }

func (s *SQLStore) Load(ctx context.Context, k wsaa.Key) (*arca.Ticket, error) {
	var raw []byte
	err := s.DB.QueryRowContext(ctx, `SELECT ticket FROM arca_tickets WHERE key = $1`, k.String()).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var t arca.Ticket
	return &t, json.Unmarshal(raw, &t)
}

func (s *SQLStore) Save(ctx context.Context, k wsaa.Key, t *arca.Ticket) error {
	raw, err := json.Marshal(t)
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, `INSERT INTO arca_tickets (key, ticket) VALUES ($1, $2)
		ON CONFLICT (key) DO UPDATE SET ticket = EXCLUDED.ticket`, k.String(), raw)
	return err
}
```

Para `Locker` sirve un lock de la base que se pueda tomar y soltar en dos llamadas: en PostgreSQL, `pg_advisory_lock(hashtext(key))` y `pg_advisory_unlock` sobre **una misma conexión** reservada con `db.Conn(ctx)` (que `unlock` cierra); en Redis, `SET key token NX PX 120000` y borrar solo si el valor sigue siendo el token. (`pg_advisory_xact_lock` exige mantener una transacción abierta durante el login.) Los tickets son credenciales: proteger la tabla.
