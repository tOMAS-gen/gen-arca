# gen-arca

Librería Go para **hacer fácil la facturación electrónica y el uso de los servicios de ARCA** (ex AFIP).

## De qué se trata

Hoy, emitir una factura contra ARCA es difícil de usar e integrar. Hay que conocer:
- web services SOAP;
- certificados y tickets de acceso;
- códigos de comprobante, de documento y de IVA;
- numeración, alícuotas, comprobantes asociados…

Todo eso termina en mucho código y mucho conocimiento de ARCA para un pedido simple.

gen-arca resuelve eso en dos capas:

| Capa | Qué hace |
|---|---|
| **Conector** | Habla con ARCA: certificado, autenticación (WSAA), web services de factura electrónica y padrón. |
| **Adaptador** | API simple encima del conector. El sistema dice *qué* quiere («factura B a este cliente por estos ítems») y la librería resuelve el *cómo*: códigos, numeración, cálculo, pedido a ARCA y CAE. |

**Tres funciones:**

| # | Función | Qué resuelve | Paquete |
|---|---|---|---|
| 1 | **Padrón inteligente** | DNI/CUIT/CUIL → datos del cliente y su situación fiscal, eligiendo y combinando los servicios del padrón | `customers` |
| 2 | **Facturación** | Ítems → factura A/B/C o nota de crédito/débito con CAE | `invoices` |
| 3 | **Autenticación para conectar** | CUIT + alias → clave y pedido para el portal; certificado emitido → credenciales listas; tickets de acceso renovados solos | `certificates` (sobre `cert` y `wsaa`) |

Todo lo demás (conector, banco de homologación, comando `arca`) existe para servir a esas tres.

**Principio:** ARCA ofrece muchos web services, cada uno con una parte de la información. La librería los reduce a **una sola puerta inteligente**. Según qué dato se tenga y qué falte, elige qué servicio consultar y combina los resultados. Quien la usa no necesita saber qué servicio existe ni cuál conviene.

**Alcance:**
- Comprobantes: facturas **A, B y C**, y **notas de crédito y de débito**, en pesos.
- Usuarios: sistemas en **Go** que importan la librería.
- El padrón se usa como apoyo para obtener los datos del cliente al facturar.

**Qué es y qué no:**
- **Una librería genérica, nunca un servicio.** Trae las formas de hablar con ARCA; no levanta ningún servidor ni API para otros lenguajes. Cada sistema que la importa arma su propia comunicación con ella. Nada específico de un sistema en particular entra en la librería: si un sistema necesita algo, se agrega como capacidad general.
- **Direcciones de ARCA fijas.** Las direcciones de los servicios viven en la librería y salen del ambiente, que se deduce del certificado. Ningún campo de configuración, función ni variable de entorno las cambia, y la librería no acepta un cliente HTTP de afuera: arma el suyo, con TLS verificado. Así, quien toque el código o la configuración del sistema no puede mandar el ticket firmado ni las facturas a otro servidor. Detalle: [docs/genarca.md](docs/genarca.md#a-dónde-se-conecta).

**Estado (2026-11-11, v0.2.0):** sobre lo de la v0.1.0, direcciones fijas sin cliente HTTP de afuera, elegir la clase («B como consumidor final»), puntos de venta con baja y CAEA, establecimientos y QR. Lo que todavía no se corrió contra ARCA por falta del certificado de homologación está listado en el [ROADMAP](ROADMAP.md#etapa-4--v020-para-el-primer-sistema-que-la-importa--2026-11-11).

**Estado (2026-10-20):**
- Conector: certificado, autenticación (tickets por certificado, ambiente y servicio; store compartible), padrón (A4, Constancia, A13) y factura electrónica (todos los métodos de CAE y parámetros de wsfev1) verificados en homologación. Errores tipados y reintentos en las consultas.
- Adaptador: `Customers` (identificar al cliente con su condición frente al IVA) verificado contra las 30 CUIT de prueba. `Invoices`: facturas A, B y C, notas de crédito y débito (parciales, por período), anulación, emisión sin duplicados y recuperación tras perder la respuesta; verificado con la matriz de `homologacion/invoices` (C y RI, 2026-10-20).
- Listo para producción en código: falta el checklist de [Homologación → producción](#4-homologación--producción) (certificado de producción autorizado, store persistente) y la primera factura real.

## Módulos

La librería tiene **una sola puerta** (`genarca.New`) dividida en secciones por tema. La API usa términos del negocio, en inglés: customer, invoice, tax profile. **No repite la terminología de ARCA**: padrón, alcances, constancia, `idPersona` y los nombres de los web services quedan escondidos dentro del conector.

```go
g, err := genarca.New(genarca.Config{Credentials: ".arca/testing"})
```

### 1. Customers: identificar al cliente

Para emitir cualquier comprobante (factura, nota de crédito o de débito) primero hay que saber **a quién** se le hace y **cuál es su situación fiscal**. De eso depende el tipo de comprobante (A, B o C) y cómo se arma.

`Customers` recibe lo que el sistema tenga del cliente (DNI, CUIT o CUIL) y devuelve todo lo necesario para registrarlo:

```go
c, err := g.Customers.Find(ctx, "20-12345678-9") // DNI, CUIT o CUIL: detecta cuál es

c.Name          // nombre completo o razón social
c.Kind          // Person | Company
c.TaxID         // {Type: CUIT, Number: 20123456789}
c.Address       // calle, ciudad, provincia, código postal
c.Tax.Category  // RegisteredVAT | Monotax | SocialMonotax | Exempt | FinalConsumer | NotSubject | …
c.Tax.Active    // clave activa
```

Si ARCA tiene datos contradictorios o dudosos (clave inactiva, CUIT cancelada, IVA y monotributo a la vez, persona jurídica sin IVA…), **no adivina**: devuelve `*customers.UndeterminedError` con los datos obtenidos y los motivos, para que el sistema complete la condición a mano. Detalle de reglas y errores en [docs/customers.md](docs/customers.md).

| Función | Para qué |
|---|---|
| `Find(ctx, id string)` | Busca por DNI, CUIT o CUIL; detecta el tipo de dato |
| `ByTaxID(ctx, cuit int64)` | Busca por CUIT/CUIL |
| `ByDNI(ctx, dni int64)` | Busca por DNI. Puede devolver más de un resultado (un DNI puede tener CUIT y CUIL) |
| `NewFinalConsumer(dni, name)` | Consumidor final sin consultar a ARCA (con DNI, o sin identificar) |
| `Establishments(ctx, cuit int64)` | Locales y establecimientos que el contribuyente declaró en ARCA (por ejemplo, los del emisor) |
| `c.AsFinalConsumer()` | El mismo cliente informado como consumidor final, para una B «como consumidor final» |

Por dentro elige qué servicio de ARCA consultar según el dato que se tenga y lo que falte, y combina los resultados:
- DNI → CUIT con el servicio de búsqueda por documento (alcance 13);
- situación fiscal con la constancia de inscripción;
- si no alcanza, completa con el de datos completos (alcance 4).

Quien usa la librería no ve esos servicios.

#### Listo para facturar

Buscar al cliente no es solo consultar datos: **el `Customer` ya trae preparados los datos y códigos que pide ARCA para facturarle**. Así, lo que devuelve `Customers` se pasa directo a `Invoices`, sin conversiones, y se puede hacer una factura rápida con una búsqueda y una emisión.

| Dato | Para qué en la factura | Código ARCA |
|---|---|---|
| Tipo de documento | Identificar al receptor | `DocTipo`: 80 CUIT, 86 CUIL, 96 DNI, 99 sin identificar |
| Número de documento | Identificar al receptor | `DocNro` |
| Condición frente al IVA | **Obligatoria desde el 01/12/2026** (RG 5616) | `CondicionIVAReceptorId` |
| Categoría fiscal | Decidir qué comprobante corresponde (A, B o C) | — |
| Nombre y domicilio | Imprimir en el comprobante | — |

`Tax.Category` y su código, según la tabla oficial del manual de factura electrónica:

| `Tax.Category` | Condición frente al IVA | Código | Comprobante |
|---|---|---|---|
| `RegisteredVAT` | IVA Responsable Inscripto | 1 | A, C |
| `Exempt` | IVA Sujeto Exento | 4 | B, C |
| `FinalConsumer` | Consumidor Final | 5 | B, C |
| `Monotax` | Responsable Monotributo | 6 | A, C |
| `SocialMonotax` | Monotributista Social | 13 | A, C |
| `NotSubject` | IVA No Alcanzado | 15 | B, C |

(La tabla completa, con las condiciones menos comunes, está en [docs/customers.md](docs/customers.md).)

Los códigos son detalle interno: el usuario trabaja con `Tax.Category`, y `Code()`, `DocType()` y `AllowedClass("A")` dan el número o la respuesta que pide ARCA.

### 2. Invoices: facturación

Facturas A, B y C, y notas de crédito y de débito. **El emisor manda:** la librería sabe qué puede emitir (responsable inscripto → A y B; monotributista → C). El sistema carga ítems como los tiene (cantidad, precio, IVA incluido o no, descuento) y la librería resuelve el resto:

```go
iss, _ := g.Invoices.Issuer(ctx)            // qué puede emitir y con qué puntos de venta
c, _ := g.Customers.Find(ctx, "20-12345678-9")

inv := invoices.Invoice{
	PointOfSale: 1, Customer: *c, PricesIncludeVAT: true,
	Items: []invoices.Item{
		{Description: "Mouse", Quantity: 2, UnitPrice: 12100, VAT: 21},
		{Description: "Cable", Quantity: 3, UnitPrice: 1050, VAT: 10.5, Discount: 10},
	},
	Discount: 5,
}
t, err := g.Invoices.Preview(ctx, inv)      // clase, subtotal, IVA por alícuota, total, avisos; no llama a ARCA
res, err := g.Invoices.Issue(ctx, inv)      // emite: res.Ref, res.CAE, res.CAEExpires, res.Notes (leyendas)
nc, err := g.Invoices.Cancel(ctx, res.Ref)  // nota de crédito espejo
```

| Función | Para qué |
|---|---|
| `Issuer(ctx)` | Condición del emisor, clases que puede emitir, puntos de venta |
| `Options(ctx, c)` | Clases que se le pueden emitir al cliente, en orden: un RI le hace A o «B como consumidor final» a un RI o monotributista |
| `Preview(ctx, inv)` | Calcula y valida sin emitir: lo que ARCA rechazaría sale como `*ValidationError` |
| `Issue(ctx, inv)` | Numera, emite y devuelve CAE, vencimiento y observaciones. Rechazo → `*RejectedError`; respuesta perdida → recupera el CAE o `*UnconfirmedError` |
| `Resolve(ctx, unc)` | Averigua qué pasó con una emisión sin confirmar (también desde otro proceso) |
| `Retry(ctx, unc, inv)` | Reemite una emisión sin confirmar con el mismo número: no duplica |
| `Cancel(ctx, ref)` | Nota de crédito espejo del comprobante |
| `Get(ctx, ref)` | Comprobante emitido |
| `res.QR()` | Datos y texto del código QR del comprobante (RG 4892), sin llamar a ARCA: la imagen la dibuja quien imprime |
| `NextNumber(ctx, pos, class, kind)` | Próximo número |

ARCA no recibe ítems ni cantidades: solo totales por alícuota. La librería calcula con aritmética exacta, redondea como pide ARCA (half-even), elige el código de comprobante, numera y emite. Monotributista: precios finales, el IVA de los ítems se ignora. Responsable inscripto a consumidor final: `VATContained` para imprimir el IVA contenido. Emitir no es idempotente, así que la librería no reintenta a ciegas: serializa la numeración, reenvía una vez ante 10016 o 502, recupera el CAE consultando el comprobante si se perdió la respuesta, y si no puede saber qué pasó devuelve `*UnconfirmedError`: se averigua con `Resolve` y se reemite **solo con `Retry`** (mismo número). Volver a llamar a `Issue` en ese caso puede duplicar. Detalle: [docs/invoices.md](docs/invoices.md#reintentos-y-recuperación).

**Elegir la clase.** Sin `Invoice.Class` sale la que marca la norma (A para un RI que le factura a otro RI). Para hacerle una B «como consumidor final» a un responsable inscripto o monotributista, `Class: invoices.ClassB` y `Customer: c.AsFinalConsumer()` (mismo CUIT, condición informada como consumidor final: al receptor no le sirve como crédito fiscal y la operación queda como venta a consumidor final). `Options` da las opciones con el `Customer` listo:

```go
opts, _ := g.Invoices.Options(ctx, *c)      // RI → [{A, como RI}, {B, como consumidor final}]
inv.Class, inv.Customer = opts[1].Class, opts[1].Customer
```

En homologación hay que fijar la condición del emisor (`genarca.Config{IssuerCategory: customers.Monotax}`): el padrón de prueba no tiene la CUIT real.

### 3. Certificates: autenticación para conectar

Genera lo que hace falta para que la librería entre a ARCA: clave privada y pedido (CSR) para el portal, validación del certificado emitido y credenciales para `genarca.New`, sin tocar el disco. Los tickets de acceso (WSAA) los pide y renueva la librería sola. Uso en [1. Certificado](#1-certificado); detalle en [docs/certificates.md](docs/certificates.md).

### Conector (por debajo)

Los paquetes `cert`, `wsaa`, `padron/a4`, `padron/constancia`, `padron/a13` y `wsfe` son el **conector**. Hablan con ARCA en sus propios términos y los usa el adaptador. También se pueden usar directamente si se necesita algo puntual.

## Instalación

Requiere **Go 1.25** o posterior.

```sh
go get github.com/tOMAS-gen/gen-arca@v0.2.1
```

| Paquete | Para qué | Documentación |
|---|---|---|
| `genarca` (raíz) | **Puerta única**: `genarca.New` arma todo con las credenciales | [docs/genarca.md](docs/genarca.md) |
| `customers` | **Clientes**: DNI/CUIT/CUIL → datos + condición frente al IVA | [docs/customers.md](docs/customers.md) |
| `invoices` | **Facturación**: ítems → factura A/B/C o nota con CAE | [docs/invoices.md](docs/invoices.md) |
| `arca` | Tipos comunes: ambiente, CUIT, ticket, fechas | [docs/arca.md](docs/arca.md) |
| `certificates` | **Certificado sin carpeta**: CUIT + alias → clave privada + pedido para el portal; valida el certificado emitido | [docs/certificates.md](docs/certificates.md) |
| `cert` | Certificado: clave, pedido (CSR), importación, **fecha de validez** | [docs/cert.md](docs/cert.md) |
| `wsaa` | Ticket de acceso con caché por certificado/ambiente/servicio, **store compartible** (`wsaa/storetest` para el propio) y **aviso de vencimiento** | [docs/wsaa.md](docs/wsaa.md) |
| `padron/a4` | Padrón Alcance 4 (`ws_sr_padron_a4`): datos completos | [docs/padron-a4.md](docs/padron-a4.md) |
| `padron/constancia` | Constancia de Inscripción (`ws_sr_constancia_inscripcion`), hasta 250 CUITs | [docs/padron-constancia.md](docs/padron-constancia.md) |
| `padron/a13` | Padrón Alcance 13 (`ws_sr_padron_a13`): CUIT a partir del DNI | [docs/padron-a13.md](docs/padron-a13.md) |
| `wsfe` | Factura Electrónica (`wsfev1`): CAE, último número, consulta de comprobantes, todas las tablas de parámetros, errores tipados | [docs/wsfe.md](docs/wsfe.md) |
| `cmd/arca` | Comando de terminal | [docs/cli.md](docs/cli.md) |

## 1. Certificado

ARCA pide un certificado X.509 por ambiente: **homologación** (pruebas) y **producción**. La parte del portal es manual porque requiere clave fiscal. Lo demás lo hace el comando `arca`:

```sh
go install ./cmd/arca
arca cert init -cuit 20111111112 -org gen -cn genarca   # clave + pedido + pasos del portal
#   → en el portal: pegar el pedido, copiar el certificado, autorizar los servicios
arca cert import                                        # pegar el certificado
arca cert check                                         # ✓ por servicio autorizado
arca cert status                                        # vencimiento
```

Con un certificado que ya existe (sacado con openssl): `arca cert import -key clave.key cert.crt`.
Producción: lo mismo con `arca -prod ...`. Todo queda en `.arca/testing` y `.arca/production`, ignorados por git.

Si el sistema guarda las credenciales por su cuenta (base de datos, gestor de secretos), el paquete `certificates` hace lo mismo sin tocar el disco:

```go
req, _ := certificates.Request(20111111112, "genstock2") // req.PrivateKey (secreta) + req.CSR (va al portal)
c, _ := certificates.Complete(req.PrivateKey, certPEM, arca.Testing)
g, _ := genarca.New(genarca.Config{Certificate: c.Certificate, PrivateKey: req.PrivateKey})
```

Detalle: [docs/certificates.md](docs/certificates.md).

## 2. Uso en código

```go
g, err := genarca.New(genarca.Config{
	Credentials: ".arca/testing", // Production: true para producción
	Timeout:     30 * time.Second, // opcional: plazo de cada llamada a ARCA
	OnCertExpiring: func(e wsaa.CertExpiry) {
		log.Printf("certificado ARCA vence el %s (%d días)", e.NotAfter.Format(time.DateOnly), e.DaysLeft)
	},
})

c, err := g.Customers.Find(ctx, "20-00246012-3")
var und *customers.UndeterminedError
if errors.As(err, &und) {
	// und.Customer tiene nombre y domicilio; und.Reasons explica por qué falta la condición
}
fmt.Println(c.Name, c.Tax.Category, c.Tax.Category.Code(), c.TaxID.DocType())

opts, err := g.Invoices.Options(ctx, *c) // clases posibles; la primera es la de la norma
res, err := g.Invoices.Issue(ctx, invoices.Invoice{
	PointOfSale: 1, Class: opts[0].Class, Customer: opts[0].Customer, PricesIncludeVAT: true,
	Items: []invoices.Item{{Description: "Mouse", Quantity: 2, UnitPrice: 12100, VAT: 21}},
})
var unc *invoices.UnconfirmedError
if errors.As(err, &unc) {
	// se envió y no llegó la respuesta: guardar unc; Resolve para saber qué pasó,
	// Retry(ctx, unc, inv) para reemitir con el mismo número. No volver a llamar a Issue.
}
fmt.Println(res.Ref, res.CAE, res.Totals.Total) // Factura C 0001-00000003 86421005416589 24200
q, err := res.QR()                              // QR de la RG 4892: q.Text es lo que se dibuja
```

Varias CUIT en un proceso (un certificado por CUIT, o una CUIT representada por delegación): [docs/genarca.md](docs/genarca.md#varias-cuit).

Desde la terminal, lo mismo con `arca customer 20-00246012-3` y `arca invoice -issuer C issue factura.json` ([docs/cli.md](docs/cli.md)).

Los conectores se pueden usar directo con la misma autenticación, por ejemplo para los datos completos del padrón:

```go
r, err := a4.New(g.Auth, a4.Config{Env: g.Env, CUITRepresentada: g.CUIT}).GetPersona(ctx, 20002460123)
```

## 3. Vencimiento del certificado

Los certificados de ARCA vencen (normalmente a los 2 años). La librería lo informa de tres formas:

| Cómo | Para qué |
|---|---|
| `cert.Expiration(certPEM)` / `cert.Dir(...).Expiration()` | Consultar la fecha de validez |
| `wsaa.Config.OnCertExpiring` | Aviso automático desde 30 días antes (configurable con `CertWarning`) |
| `*wsaa.CertExpiredError` | Error claro si el certificado ya venció, sin llegar a llamar a ARCA |

Para renovar: `arca cert init` (reutiliza la clave), el portal y `arca cert import`.

## 4. Homologación → producción

1. Desarrollar y probar en **homologación**: `Credentials: ".arca/testing"`, con `IssuerCategory` fijada.
2. Verificar con el banco [`homologacion/`](homologacion/README.md): `go run ./homologacion/all` (consultas) y `go run ./homologacion/invoices -issuer C|RI` (emite comprobantes de prueba).
3. Producción: sacar el certificado de producción y usar `Credentials: ".arca/production", Production: true`. El código no cambia.

**Antes de la primera factura real:**
- Certificado de producción **autorizado** en el Administrador de Relaciones para `wsfe`, `ws_sr_constancia_inscripcion` y `ws_sr_padron_a13`: `arca -prod cert check`. `ws_sr_padron_a4` es opcional (el padrón inteligente funciona sin él; lo usan los establecimientos): si ARCA no deja autorizarlo, se sigue sin él.
- `TicketStore` **persistente** (y compartido si hay varias instancias): con `Credentials` ya lo es; con credenciales en memoria, `genarca.New` lo exige.
- Sin `IssuerCategory`: la condición del emisor sale del padrón con la CUIT real. Confirmar con `arca -prod invoice issuer`.
- `OnCertExpiring` conectado a un aviso (log, mail, métrica) y `Auth.CertExpiry()` en el health check.
- Una instancia por punto de venta, o manejar `*RejectedError` 10016 y `*UnconfirmedError` con `Resolve`.
- No adelantar fechas: ARCA no acepta después fechas anteriores en ese punto de venta y tipo.
- Consultas en producción sin emitir: `go run ./homologacion/all -prod <CUIT>`; `go run ./homologacion/invoices -prod` no emite salvo `-yes-emit`.
- Puntos de venta: `arca -prod invoice issuer` muestra cuáles sirven (`usable`) y por qué no (bloqueado, dado de baja, CAEA). Si se crea o desbloquea uno en el portal, `RefreshIssuer` lo relee sin esperar la hora.
- Si la red solo sale por un proxy, configurar `HTTPS_PROXY` en el entorno del proceso: la librería lo respeta (con TLS verificado).
- Primera factura real controlada: `arca -prod invoice issue factura.json` (pide confirmación) y su anulación con `arca -prod invoice cancel …`.

## Tests

```sh
go test ./...                       # unitarios, sin red (incluye los tests del banco homologacion/)
go test -race ./...                 # con detector de carreras (en Windows pide un compilador de C: correrlo en Linux o en un contenedor golang:1.25)
go test -tags integration .         # contra homologación (usa .arca/testing), solo consultas
go run ./homologacion/all           # banco de verificación con historial, solo consultas
go run ./homologacion/invoices -issuer C   # emite la matriz de comprobantes de prueba (y -issuer RI)
```

## Camino

Etapas de implementación y estado: [ROADMAP.md](ROADMAP.md).

## Convención

Cada función nueva de la librería se documenta en `docs/<paquete>.md`: qué hace, parámetros, qué devuelve, errores y un ejemplo. Si cambia el flujo general, también se actualiza este README.

Documentación oficial de ARCA de referencia: `docs-afip-original/` (tag `afip-ws-2026-10-17`).
