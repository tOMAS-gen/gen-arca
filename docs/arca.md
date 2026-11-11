# Paquete `arca`

```go
import "github.com/tOMAS-gen/gen-arca/arca"
```

Tipos comunes que usan todos los servicios: ambiente, ticket de acceso, CUIT, fechas y los errores de transporte y SOAP.

---

## `Environment`

Ambiente de ARCA contra el que se opera.

| Valor | Significado |
|---|---|
| `arca.Testing` | Homologación (valor cero, el default) |
| `arca.Production` | Producción |

`String()` devuelve `"testing"` o `"production"`.

```go
cfg := a4.Config{Env: arca.Production}
```

### `IssuerEnvironment(issuerCN string) (Environment, bool)`

Ambiente de un certificado según la AC que lo emitió: «Computadores Test» → `Testing`, «Computadores» → `Production`. `false` si el emisor no es de ARCA (certificado autofirmado).

---

## `ValidCUIT(cuit int64) bool`

Valida que la CUIT/CUIL tenga 11 dígitos y dígito verificador correcto.

```go
arca.ValidCUIT(20002307554) // true
arca.ValidCUIT(20002307555) // false
```

---

## `ParseCUIT(s string) (int64, error)`

Convierte texto a CUIT. Acepta guiones, espacios y puntos (`"20-00230755-4"`) y valida el dígito verificador.

**Errores:** texto que no es un número de 11 dígitos, o dígito verificador inválido.

```go
cuit, err := arca.ParseCUIT("20-00230755-4") // 20002307554
```

---

## `Ticket`

Ticket de Acceso (TA) que emite WSAA para un servicio. Vale 12 horas.

| Campo | Descripción |
|---|---|
| `CUIT`, `Env` | CUIT del certificado y ambiente con que se pidió (con `Service` forman la `wsaa.Key`) |
| `Service` | ID del servicio (ej. `ws_sr_padron_a4`) |
| `Token`, `Sign` | Credenciales que se envían en cada consulta. **Son secretas.** |
| `GenerationTime`, `ExpirationTime` | Vigencia |

### `(*Ticket) Valid(now time.Time, margin time.Duration) bool`

`true` si el ticket sigue vigente en `now` con `margin` de anticipación. Funciona con un ticket `nil` (devuelve `false`).

```go
if !t.Valid(time.Now(), 10*time.Minute) { /* pedir otro */ }
```

---

## `TicketProvider`

```go
type TicketProvider interface {
	Ticket(ctx context.Context, service string) (*Ticket, error)
}
```

Lo que necesitan los clientes de servicio (`a4.New`, `constancia.New`) para autenticarse. `*wsaa.Client` lo implementa. En tests se puede pasar una implementación falsa.

---

## `DateTime`

`time.Time` que acepta los formatos de fecha que devuelve ARCA: con o sin milisegundos, con o sin zona horaria, o solo fecha. Si no trae zona, se asume la hora de Argentina (`ART`). Se usa en los tipos de respuesta (`FechaNacimiento`, `Metadata.FechaHora`, …).

```go
if p.FechaNacimiento != nil {
	fmt.Println(p.FechaNacimiento.Year())
}
```

---

## `ART`

`*time.Location` de Argentina (UTC−3), la zona de todas las fechas de ARCA. Sirve para armar la fecha de un comprobante o leer las que devuelve el servicio (`wsfe.ParseDate` la usa).

```go
hoy := time.Now().In(arca.ART)
```

---

## Errores

Todos los conectores devuelven estos dos tipos cuando el problema está por debajo del servicio (antes de que ARCA procese el pedido). Se reconocen con `errors.As`; cada conector agrega los suyos. Todos los errores públicos de la librería:

| Error | Paquete | Cuándo |
|---|---|---|
| `*arca.TransportError` | arca | Sin respuesta SOAP: red, timeout, HTTP 5xx, HTML. `Temporary` |
| `*arca.Fault` | arca | SOAP Fault del servicio |
| `*wsaa.Error` | wsaa | WSAA rechazó el login (`coe.alreadyAuthenticated`, `coe.notAuthorized`, `cms.*`); `RetryAt` |
| `*wsaa.CertExpiredError` | wsaa | Certificado vencido, sin llamar a ARCA |
| `*wsfe.Error` | wsfe | Array `Errors` de wsfev1: `Transient()`, `AuthFailure()`, `NoData()`, `Has(code)` |
| `wsfe.ErrNoData` | wsfe | Respuesta sin datos ni errores |
| `*invoices.ValidationError` | invoices | El comprobante no se puede emitir; no se llamó a ARCA |
| `*invoices.RejectedError` | invoices | ARCA rechazó el comprobante (`Errors`, `Observations`, `Events`) |
| `*invoices.UnconfirmedError` | invoices | Se envió y no se pudo confirmar; `Resolve` |
| `invoices.ErrNotFound`, `invoices.ErrNumberTaken` | invoices | Consulta de un comprobante inexistente; número de otro comprobante |
| `*customers.UndeterminedError` | customers | Condición frente al IVA dudosa, con los datos obtenidos |
| `*customers.MultipleError` | customers | Un DNI con varias claves (`Customers`, `Undetermined`) |
| `customers.ErrNotFound` | customers | No está en el padrón |

Los padrones exponen `a4.IsNotFound`, `constancia.IsNotFound`, `a13.IsNotFound` para el Fault de clave inexistente.

### `Fault`

SOAP Fault: el pedido llegó y el servicio lo rechazó (ticket inválido, `SOAPAction` desconocido, persona inexistente en el padrón…).

| Campo | Qué trae |
|---|---|
| `Code` | `faultcode`, ej. `soap:Server`, `ns1:coe.alreadyAuthenticated` |
| `Message` | `faultstring` |
| `Detail` | Contenido del elemento `detail`, si viene (XML crudo) |

```go
var f *arca.Fault
if errors.As(err, &f) {
	log.Println(f.Code, f.Message)
}
```

### `TransportError`

No hubo respuesta SOAP válida: red caída, timeout, HTTP 5xx, página HTML de mantenimiento de ARCA, o HTTP distinto de 200 sin Fault.

| Campo | Qué trae |
|---|---|
| `URL` | Endpoint llamado |
| `Status` | Código HTTP; 0 si no hubo respuesta |
| `Body` | Fragmento de la respuesta (hasta 300 caracteres) cuando no era SOAP |
| `Temporary` | `true` si vale la pena reintentar: red, timeout del cliente HTTP, 5xx, 408, 425, 429. `false` con un 4xx o cuando el `context` se canceló o venció |
| `Err` | Error de origen; `Unwrap()` lo expone: `errors.Is(err, context.DeadlineExceeded)` funciona |

**Reintentos.** Las operaciones de consulta (padrón, `FEParamGet*`, `FECompConsultar`, `FECompUltimoAutorizado`, `FEDummy`) reintentan solas hasta 2 veces ante un `TransportError` temporario, con espera de 0,5 s y 1 s, siempre que el `context` siga vivo. **Nunca se reintentan** `FECAESolicitar` (podría emitir dos veces) ni `LoginCms` (si la respuesta se perdió, el ticket ya existe y WSAA respondería `alreadyAuthenticated`). Para esas dos, el conector o el adaptador deciden qué hacer con el error (ver [invoices.md](invoices.md#errores)).

```go
var te *arca.TransportError
if errors.As(err, &te) && te.Temporary {
	// esperar y reintentar la consulta
}
```

Todas las llamadas usan un cliente HTTP con timeout de 30 s si no se configura otro (nunca `http.DefaultClient`), mandan `User-Agent: gen-arca/<versión>`, aceptan respuestas en UTF-8, ISO-8859-1, ISO-8859-15 o windows-1252 y descartan respuestas de más de 8 MiB.

---

## `Version` y `UserAgent`

`arca.Version` es la versión de la librería (`"0.2.0"`) y `arca.UserAgent` (`gen-arca/0.2.0`) el `User-Agent` de cada pedido.
