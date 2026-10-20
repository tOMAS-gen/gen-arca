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
| `TicketStore` | memoria (solo homologación) | Caché de tickets WSAA cuando se usan `Certificate`/`PrivateKey` (`wsaa.Store`). **En producción es obligatorio** pasar uno persistente (`wsaa.FileStore` o uno propio, ver [wsaa.md](wsaa.md#store-de-tickets)): `New` falla sin él, porque un reinicio dejaría el servicio sin acceso hasta 12 h. Con `Credentials`, si no se pasa uno, se usa el de la carpeta. |
| `Production` | `false` | Opera contra producción. Por defecto, homologación. |
| `CUIT` | la del certificado | CUIT **representada**: en nombre de quién se consulta y se factura, cuando el certificado es de otra persona autorizada por delegación en el Administrador de Relaciones. Ver [Varias CUIT](#varias-cuit). |
| `FinalConsumerIDThreshold` | `invoices.DefaultFinalConsumerIDThreshold` (RG 5700: $10.000.000) | Monto desde el cual hay que identificar al consumidor final. |
| `OnCertExpiring` | `nil` | Aviso cuando el certificado está por vencer, 30 días antes. Ver [wsaa.md](wsaa.md#config). |
| `HTTPClient` | timeout 30 s | Cliente HTTP para todas las llamadas. |
| `OnEvents` | `nil` | Avisos que ARCA agrega a las respuestas de factura electrónica (mantenimientos, cambios normativos): `func(op string, events []wsfe.Message)`. |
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
| `CUIT` | CUIT con la que se consulta y se factura: `Config.CUIT` o, si no, la del certificado |
| `Cert` | Datos del certificado: alias, vencimiento, `Cert.CUIT` (`cert.Info`) |

```go
// health check
if e := g.Auth.CertExpiry(); e.DaysLeft < 30 {
	log.Printf("renovar certificado ARCA: vence %s", e.NotAfter.Format(time.DateOnly))
}

// conector directo con la misma autenticación
p, err := a4.New(g.Auth, a4.Config{Env: g.Env, CUITRepresentada: g.CUIT}).GetPersona(ctx, cuit)
```

---

## Varias CUIT

Un proceso puede facturar por varias CUIT. Hay dos casos:

**Un certificado por CUIT** (lo habitual): un `genarca.New` por certificado. Pueden compartir el `TicketStore`, porque los tickets se guardan por certificado, ambiente y servicio (`wsaa.Key`); conviene que sea persistente y, si hay varias instancias, compartido (ver [wsaa.md](wsaa.md#store-de-tickets)).

```go
store := &SQLStore{DB: db} // o wsaa.FileStore{Dir: "/var/lib/arca/ta"}
clients := map[int64]*genarca.Client{}
for _, e := range empresas {
	g, err := genarca.New(genarca.Config{Certificate: e.Cert, PrivateKey: e.Key, Production: true, TicketStore: store})
	if err != nil {
		return err
	}
	clients[g.CUIT] = g
}
```

**Delegación** (una CUIT representada): el titular de la CUIT autoriza al titular del certificado en el Administrador de Relaciones de ARCA («Nueva Relación» → delegar el servicio a otra CUIT). Entonces un solo certificado consulta y factura en nombre de la otra con `Config.CUIT`:

```go
g, err := genarca.New(genarca.Config{Credentials: ".arca/production", Production: true, CUIT: 30712345678})
g.CUIT      // 30712345678: va en cada consulta al padrón y como emisora en wsfe
g.Cert.CUIT // la del certificado, que firma los tickets
```

Sin la delegación hecha, ARCA rechaza las consultas con la CUIT representada: el padrón responde `*arca.Fault` «Este token no le permite actuar en representacion de la CUIT …» (verificado en homologación el 2026-10-20, `homologacion/certificates`) y wsfe el error 601 («CUIT representada no incluida en token»).
