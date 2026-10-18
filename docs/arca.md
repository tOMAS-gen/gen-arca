# Paquete `arca`

```go
import "github.com/tOMAS-gen/gen-arca/arca"
```

Tipos comunes que usan todos los servicios: ambiente, ticket de acceso, CUIT y fechas.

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
