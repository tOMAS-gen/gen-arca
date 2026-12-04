# Paquete `cert`

```go
import "github.com/tOMAS-gen/gen-arca/cert"
```

Gestiona el certificado que usa WSAA: genera la clave y el pedido (CSR) con el formato de ARCA, valida e instala el certificado emitido e informa su **fecha de validez**.

ARCA no tiene API para emitir certificados. El pedido se pega a mano en el portal con clave fiscal:
- **WSASS** en homologación;
- **Administración de Certificados Digitales** en producción.

`PortalSteps` devuelve esos pasos.

Hay dos formas de usarlo:
- **`Dir`** (recomendada): una carpeta por ambiente que guarda clave, pedido, certificado y tickets.
- **Funciones sueltas** (`GenerateKey`, `CreateCSR`, `Verify`, …), si el sistema guarda las credenciales en otro lado (base de datos, gestor de secretos).

---

## Fecha de validez

### `Expiration(certData []byte) (time.Time, error)`

Devuelve la fecha **hasta la que es válido** el certificado. Acepta PEM o DER (el `.crt` del portal).

**Errores:** los datos no son un certificado.

```go
vence, err := cert.Expiration(certPEM)
fmt.Println("vence:", vence.Format("2006-01-02"))
```

### `(Dir) Expiration() (time.Time, error)`

Lo mismo para el certificado instalado en el `Dir` (`cert.pem`).

**Errores:** no hay certificado instalado.

```go
vence, err := cert.Dir(".arca/production").Expiration()
if time.Until(vence) < cert.WarnBefore {
	log.Printf("renovar certificado ARCA: vence %s", vence.Format(time.DateOnly))
}
```

Para avisar automáticamente mientras el sistema corre, ver `OnCertExpiring` en [wsaa.md](wsaa.md#config).

### `WarnBefore`

Constante: `30 * 24 * time.Hour`. Es la anticipación sugerida para avisar que un certificado vence; la usa el CLI.

---

## `Dir`

```go
type Dir string // ej. cert.Dir(".arca/testing")
```

Carpeta con las credenciales de **un** ambiente. Usar una por ambiente (`.arca/testing`, `.arca/production`).

| Archivo | Contenido |
|---|---|
| `key.pem` | Clave privada (0600). Se crea una vez y se reutiliza al renovar. **Secreta.** |
| `csr.pem` | Último pedido de certificado |
| `cert.pem` | Certificado vigente |
| `cert.prev.pem` | Certificado anterior (se guarda al importar uno nuevo) |
| `ta/` | Tickets de WSAA (`wsaa.FileStore`: `ta-<cuit>-<ambiente>-<servicio>.json`) |

Nada de esto va a git (`.arca/` está en `.gitignore`).

**En Windows** los permisos 0600 no protegen `key.pem`: Windows no los aplica. Quien guarda credenciales en Windows tiene que cuidar el acceso a la carpeta por su cuenta.

### `(Dir) Init(s Subject) (csr []byte, newKey bool, err error)`

Prepara el pedido de certificado:
1. Crea `key.pem` si no existe. **Nunca pisa** una clave existente.
2. Escribe `csr.pem` y lo devuelve para pegarlo en el portal.

`newKey` indica si la clave se creó en esta llamada. Para **renovar** alcanza con volver a llamar a `Init`: reutiliza la clave.

**Errores:** `Subject` inválido (ver más abajo), o no se puede escribir en la carpeta.

```go
d := cert.Dir(".arca/testing")
csr, _, err := d.Init(cert.Subject{CUIT: 20111111112, Organization: "gen", CommonName: "genarca"})
fmt.Printf("%s", csr) // pegar en WSASS
```

### `(Dir) Import(certData []byte) (*Info, error)`

Valida el certificado que dio el portal (PEM o DER) y lo guarda como `cert.pem`. Si había uno, lo mueve a `cert.prev.pem`.

**Errores:**
- falta `key.pem`;
- el certificado no corresponde a la clave;
- el certificado ya está vencido.

```go
info, err := d.Import(certPEM)
fmt.Println(info.CommonName, info.NotAfter)
```

### `(Dir) ImportKey(keyPEM []byte) error`

Instala una clave privada que se generó fuera de la librería (ej. con `openssl`). Se usa antes de `Import` cuando el certificado ya existía.

Si ya hay una clave **idéntica**, no hace nada.

**Errores:** PEM inválido, o ya hay **otra** clave en el `Dir` (no la pisa).

```go
d := cert.Dir(".arca/production")
_ = d.ImportKey(keyPEM)
_, err := d.Import(certPEM)
```

### `(Dir) Load() (*Credentials, error)`

Lee `cert.pem` y `key.pem` y verifica que se correspondan. Devuelve `Credentials{CertPEM, KeyPEM, Info}`.

**Errores:** falta alguno de los archivos, o no se corresponden.

### `(Dir) WSAAConfig(env arca.Environment) (wsaa.Config, error)`

Arma la `wsaa.Config` con el certificado, la clave y el caché de tickets en disco del `Dir`. Es la forma corta de conectar `cert` con `wsaa`.

```go
cfg, err := cert.Dir(".arca/testing").WSAAConfig(arca.Testing)
cfg.OnCertExpiring = func(e wsaa.CertExpiry) { log.Printf("certificado vence en %d días", e.DaysLeft) }
auth, err := wsaa.New(cfg)
```

### `(Dir) Status(now time.Time) (State, *Info, error)`

Informa en qué etapa está el `Dir`. `Info` viene solo si hay certificado.

| `State` | Significa | Siguiente paso |
|---|---|---|
| `Empty` | Sin clave | `Init` |
| `Pending` | Clave y pedido, sin certificado | Portal + `Import` |
| `Ready` | Certificado vigente | — |
| `Expired` | Certificado vencido | `Init` + portal + `Import` |

### `(Dir) TicketStore() wsaa.FileStore`

Caché de tickets WSAA del `Dir` (`ta/`). Ya viene incluido en `WSAAConfig`.

### `KeyPath()`, `CSRPath()`, `CertPath()`

Rutas de cada archivo del `Dir`.

---

## `Subject`

Datos del pedido de certificado. Generan `/C=AR/O=<Organization>/CN=<CommonName>/serialNumber=CUIT <CUIT>`, idéntico al comando `openssl` del manual de ARCA.

| Campo | Regla |
|---|---|
| `CUIT` | CUIT válida (dígito verificador) de quien entra al portal |
| `Organization` | Nombre de la empresa. Obligatorio. |
| `CommonName` | Nombre del sistema. Se usa también como **alias** en el portal: **solo letras y números** (WSASS rechaza guiones y espacios). |

---

## `Info`

Datos de un certificado.

| Campo | Descripción |
|---|---|
| `CUIT` | CUIT del certificado |
| `CommonName` | Alias |
| `Organization` | Organización |
| `Subject` | DN completo |
| `Issuer` | Emisor |
| `SerialNumber` | Número de serie |
| `NotBefore` | Válido desde |
| `NotAfter` | Válido hasta |
| `Env` | `"testing"` (emisor «Computadores Test»), `"production"` («Computadores») o `""` |

Métodos:
- `Environment() (arca.Environment, bool)`: ambiente según el emisor. `false` si no es de ARCA.
- `DaysLeft(now) int`: días que faltan (negativo si venció).
- `Expired(now) bool`: ya venció.
- `ExpiresWithin(now, d) bool`: vence dentro de `d` (o ya venció).

### `Inspect(certData []byte) (*Info, error)`

Lee un certificado (PEM o DER) sin validar la clave.

```go
info, _ := cert.Inspect(crt)
if env, ok := info.Environment(); ok && env != arca.Production {
	return errors.New("este certificado es de homologación")
}
```

### `Verify(certData, keyPEM []byte) (*Info, error)`

Como `Inspect`, pero además verifica que el certificado corresponda a la clave.

---

## Funciones sueltas

| Función | Qué hace |
|---|---|
| `GenerateKey() ([]byte, error)` | Clave RSA de 2048 bits (`KeyBits`) en PEM, igual que `openssl genrsa` |
| `CreateCSR(keyPEM []byte, s Subject) ([]byte, error)` | Pedido de certificado en PEM, firmado SHA-256, idéntico al de `openssl req` |
| `ParseKey(keyPEM []byte) (crypto.PrivateKey, error)` | Lee una clave PKCS#1 (`RSA PRIVATE KEY`) o PKCS#8 (`PRIVATE KEY`) |
| `ToPEM(certData []byte) ([]byte, error)` | Convierte un certificado DER a PEM (si ya es PEM, lo normaliza) |

```go
key, _ := cert.GenerateKey()
csr, _ := cert.CreateCSR(key, cert.Subject{CUIT: 20111111112, Organization: "gen", CommonName: "genarca"})
// guardar key en el gestor de secretos; pegar csr en el portal
```

---

## `PortalSteps(env, s Subject, services []string, renew bool) []string`

Pasos manuales en el portal de ARCA:
- en homologación, los de WSASS;
- en producción, los de Certificados Digitales y el Administrador de Relaciones.

`renew = true` da los pasos para agregar un certificado a un alias que ya existe. `services` lista los servicios a autorizar; se ignora al renovar.

```go
for i, p := range cert.PortalSteps(arca.Testing, s, []string{a4.Service, constancia.Service}, false) {
	fmt.Printf("%d. %s\n", i+1, p)
}
```
