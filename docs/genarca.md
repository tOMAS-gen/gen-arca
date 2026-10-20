# Paquete `genarca`

```go
import "github.com/tOMAS-gen/gen-arca"
```

El paquete se llama `genarca` (el guion del repo no se admite en nombres de paquete Go), así que no hace falta alias.

Puerta de entrada a la librería. Con la carpeta de credenciales de un ambiente arma la autenticación contra ARCA y expone los módulos de negocio.

```go
g, err := genarca.New(genarca.Config{Credentials: ".arca/testing"})
if err != nil { return err }

// o, con las credenciales guardadas por el sistema (ver certificates.md):
g, err = genarca.New(genarca.Config{Certificate: crt, PrivateKey: key})

c, err := g.Customers.Find(ctx, "20-12345678-9")
res, err := g.Invoices.Issue(ctx, invoices.Invoice{PointOfSale: 1, Customer: *c, Items: ...})
```

---

## `Config`

| Campo | Default | Descripción |
|---|---|---|
| `Credentials` | — | Carpeta con el certificado del ambiente, la que arma `arca cert init/import` (ver [cert.md](cert.md#dir)). Ej. `.arca/testing`, `.arca/production`. |
| `Certificate`, `PrivateKey` | — | Certificado (PEM o DER) y clave privada (PEM) en memoria, en lugar de `Credentials`: para sistemas que guardan las credenciales por su cuenta (ver [certificates.md](certificates.md)). Usar `Credentials` **o** estos dos. |
| `TicketStore` | memoria (solo homologación) | Caché de tickets WSAA cuando se usan `Certificate`/`PrivateKey` (`wsaa.Store`). **En producción es obligatorio** pasar uno persistente (`wsaa.FileStore` o uno propio, ver [wsaa.md](wsaa.md#store-de-tickets)): `New` falla sin él, porque un reinicio dejaría el servicio sin acceso hasta 12 h. Con `Credentials` se usa el de la carpeta. |
| `Production` | `false` | Opera contra producción. Por defecto, homologación. |
| `OnCertExpiring` | `nil` | Aviso cuando el certificado está por vencer, 30 días antes. Ver [wsaa.md](wsaa.md#config). |
| `HTTPClient` | timeout 30 s | Cliente HTTP para todas las llamadas. |
| `IssuerCategory` | se consulta al padrón | Condición frente al IVA del emisor para facturar (`customers.Monotax`, `customers.RegisteredVAT`…). **Obligatoria en homologación**: el padrón de prueba no tiene la CUIT real. Ver [invoices.md](invoices.md#el-emisor-manda). |

## `New(cfg Config) (*Client, error)`

Carga el certificado y la clave, verifica que se correspondan y que el certificado sea del ambiente pedido (un certificado de homologación no sirve en producción ni al revés), y arma los módulos.

**Errores:** falta `Credentials` (o `Certificate` y `PrivateKey`), se pasaron las dos formas, falta el certificado o la clave, no se corresponden, son del otro ambiente o de un emisor que no es ARCA, o es producción con credenciales en memoria y sin `TicketStore`.

## `Client`

| Campo | Qué es |
|---|---|
| `Customers` | Módulo de clientes: [customers.md](customers.md) |
| `Invoices` | Módulo de facturación: [invoices.md](invoices.md) |
| `Auth` | Autenticación WSAA, por si se necesita usar un conector directo (`padron/a4`, …) |
| `Env` | Ambiente en uso |
| `CUIT` | CUIT del certificado; con ella se hacen las consultas |
| `Cert` | Datos del certificado: alias, vencimiento (`cert.Info`) |

```go
// health check
if e := g.Auth.CertExpiry(); e.DaysLeft < 30 {
	log.Printf("renovar certificado ARCA: vence %s", e.NotAfter.Format(time.DateOnly))
}

// conector directo con la misma autenticación
p, err := a4.New(g.Auth, a4.Config{Env: g.Env, CUITRepresentada: g.CUIT}).GetPersona(ctx, cuit)
```
