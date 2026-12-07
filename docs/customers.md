# Paquete `customers`

```go
import "github.com/tOMAS-gen/gen-arca/customers"
```

Identifica al cliente al que se le va a facturar. Con un DNI, CUIT o CUIL devuelve un `Customer` con nombre, domicilio fiscal, tipo de persona y **condición frente al IVA**, listo para usar en el comprobante.

Por dentro consulta los servicios de padrón de ARCA (constancia de inscripción, alcance 4 y alcance 13), elige cuál usar según el caso y combina los resultados. Quien lo usa no ve esos servicios.

Se obtiene desde la puerta única (`g.Customers`, ver [genarca.md](genarca.md)) o directo con `New`.

---

## `Customer`

| Campo | Tipo | Descripción |
|---|---|---|
| `Name` | `string` | Nombre completo (apellido y nombre) o razón social |
| `Kind` | `Kind` | `Person` (persona humana) o `Company` (jurídica) |
| `TaxID` | `TaxID` | Documento con el que se identifica en el comprobante |
| `Address` | `Address` | Domicilio fiscal: `Street`, `City`, `Province`, `ProvinceID`, `PostalCode` |
| `Tax` | `TaxProfile` | `Category` (condición frente al IVA) y `Active` (clave activa en ARCA) |

Todos los tipos tienen tags JSON.

### `TaxID`

`{Type, Number}`. `Type` (`IDType`) es `CUIT`, `CUIL`, `CDI`, `DNI` o `None` (consumidor final sin identificar).

`DocType() int` devuelve el código de tipo de documento que pide ARCA en la factura:

| `Type` | `DocType()` |
|---|---|
| `CUIT` | 80 |
| `CUIL` | 86 |
| `CDI` | 87 |
| `DNI` | 96 |
| `None` | 99 |

### `Category`: condición frente al IVA

Es **obligatoria en la factura desde el 01/12/2026** (RG 5616). Sus valores son los códigos de ARCA (`CondicionIVAReceptorId`), así que `Code()` devuelve el número a informar.

| Constante | Código | Condición | Clases de comprobante |
|---|---|---|---|
| `RegisteredVAT` | 1 | IVA Responsable Inscripto | A, C |
| `Exempt` | 4 | IVA Sujeto Exento | B, C |
| `FinalConsumer` | 5 | Consumidor Final | B, C, 49 |
| `Monotax` | 6 | Responsable Monotributo | A, C |
| `NonCategorized` | 7 | Sujeto No Categorizado | B, C |
| `ForeignSupplier` | 8 | Proveedor del Exterior | B, C |
| `ForeignCustomer` | 9 | Cliente del Exterior | B, C |
| `VATReleased` | 10 | IVA Liberado – Ley N° 19.640 | B, C |
| `SocialMonotax` | 13 | Monotributista Social | A, C |
| `NotSubject` | 15 | IVA No Alcanzado | B, C |
| `PromotedIndependentWorker` | 16 | Monotributo Trabajador Independiente Promovido | A, C |
| `Unknown` | 0 | Sin determinar | — |

Fuente: tabla `FEParamGetCondicionIvaReceptor` del manual de factura electrónica (wsfev1). Clase 49 = bienes usados.

Métodos:
- `Code() int`: código para ARCA.
- `Description() string`: nombre oficial.
- `AllowedClass(class string) bool`: si a esa condición se le puede emitir un comprobante de clase `"A"`, `"B"`, `"C"` o `"49"`.
- En JSON se escribe como nombre (`"RegisteredVAT"`); al leer acepta nombre o código.

```go
if !c.Tax.Category.AllowedClass("A") {
	// emitir B
}
```

---

## `New(auth arca.TicketProvider, cfg Config) *Service`

`Config`: `Env`, `CUIT` (la del certificado) y `Timeout` opcional (plazo de cada consulta; 0 = 30 s). `TestHook` es de uso interno de los tests de la librería: desde afuera del módulo solo puede quedar en `nil`. Las direcciones de los servicios del padrón son fijas y salen de `Env`: ningún campo las cambia.

## `(*Service) Find(ctx, id string) (*Customer, error)`

Busca detectando el tipo de dato. Acepta guiones, puntos y espacios.
- 11 dígitos con dígito verificador válido → CUIT/CUIL (`ByTaxID`).
- 7 u 8 dígitos → DNI (`ByDNI`). Si el DNI tiene más de una clave devuelve `*MultipleError` con todas.

```go
c, err := g.Customers.Find(ctx, "20-00246012-3")
```

## `(*Service) ByTaxID(ctx, cuit int64) (*Customer, error)`

Busca por CUIT/CUIL. Es la consulta principal; no necesita A13.

## `(*Service) ByDNI(ctx, dni int64) ([]Customer, error)`

Busca todas las claves asociadas al DNI (un DNI puede tener CUIT y CUIL) y devuelve un cliente por cada una. Las que fallan o son dudosas van en `err` (varios errores unidos con `errors.Join`, cada uno puede ser `*UndeterminedError`).

Requiere el servicio `ws_sr_padron_a13` autorizado para el certificado.

## `(*Service) Establishments(ctx, cuit int64) ([]Establishment, error)`

Los **locales y establecimientos** que el contribuyente declaró en ARCA (por ejemplo, para que el emisor elija desde qué local factura). No incluye el domicilio fiscal ni el legal, que siguen en `Customer.Address`. Vienen en el orden de ARCA.

| Campo de `Establishment` | Qué es |
|---|---|
| `Number` | Número de orden de ARCA entre los establecimientos (empieza en 1). El padrón no da otro identificador: quien guarde uno elegido lo compara con este número y con la dirección |
| `Address` | Calle y número, ciudad, provincia, código postal (el mismo `Address` del cliente) |
| `Detail`, `DetailKind` | Dato adicional del domicilio («ESQ. SALGUERO») y su tipo según ARCA (`ESQUINA`, `BARRIO`, `PARAJE`…). Vacíos si no hay |

```go
locales, err := g.Customers.Establishments(ctx, g.CUIT)
for _, l := range locales {
	fmt.Println(l.Number, l.Address.Street, l.Address.City)
}
```

**Devuelve:** lista vacía (sin error) si no declaró ninguno; `ErrNotFound` si la CUIT no está en el padrón; error si la CUIT es inválida. Lo que devuelven `Find`, `ByTaxID` y `ByDNI` no cambia.

Es una consulta aparte, no parte de `invoices.Issuer`: `Issuer` se usa en cada emisión, y atarlo al padrón haría que una caída del padrón frene la facturación (y en homologación la CUIT real no está en el padrón). Por dentro lee el padrón A4 (domicilios de tipo `LOCALES Y ESTABLECIMIENTOS`, texto del manual v1.3); requiere `ws_sr_padron_a4` autorizado. **Pendiente de certificado:** confirmar en producción, con la CUIT real, que el padrón devuelve los locales con ese texto exacto; si viniera distinto, la lista saldría vacía.

## `(Customer) AsFinalConsumer() Customer`

Devuelve una copia del cliente con la condición `FinalConsumer` y **el mismo documento** (CUIT, CUIL o DNI), nombre y domicilio. El original no cambia. Es lo que se pasa en `Invoice.Customer` para emitir «B como consumidor final» (ver [invoices.md](invoices.md#cómo-decide-la-clase)). «B como consumidor final» es una factura B a quien por su condición recibiría A (responsable inscripto o monotributista), con su CUIT y la condición informada como consumidor final (código 5): al receptor no le sirve como crédito fiscal y la operación queda registrada como venta a consumidor final.

```go
opts, _ := g.Invoices.Options(ctx, *c) // RI: [{A, como RI}, {B, como consumidor final}]
inv := invoices.Invoice{Class: invoices.ClassB, Customer: c.AsFinalConsumer(), ...}
```

## `NewFinalConsumer(dni int64, name string) Customer`

Arma un consumidor final sin consultar a ARCA. Con `dni` 0 queda sin identificar (`DocType()` 99), permitido en facturas B por debajo del monto que fija ARCA.

---

## Errores

| Error | Cuándo | Qué trae |
|---|---|---|
| `ErrNotFound` | ARCA no tiene la CUIT/CUIL o el documento | — |
| `*UndeterminedError` | Se encontró al cliente pero su condición frente al IVA no es segura | `Customer` con nombre, domicilio y `Tax.Category = Unknown`, y `Reasons` con los motivos |
| `*MultipleError` | `Find` con un DNI que tiene varias claves | `Customers` con todas |
| otro | Error de ARCA (SOAP Fault), de WSAA o de red | el error original |

```go
c, err := g.Customers.Find(ctx, id)
var und *customers.UndeterminedError
switch {
case errors.As(err, &und):
	// mostrar und.Customer y pedir la condición a mano; und.Reasons explica por qué
case errors.Is(err, customers.ErrNotFound):
	// cargar el cliente a mano
case err != nil:
	return err
}
```

---

## Cómo decide la condición frente al IVA

Por pedido del negocio, **no adivina**: si los datos de ARCA son contradictorios o dudosos, devuelve `*UndeterminedError` con los datos obtenidos para que el sistema complete la condición a mano.

1. **Constancia de inscripción** (es la fuente pensada para facturar):
   - categoría de monotributo → `Monotax`; si la categoría es de monotributo social (ids 61 y 98–104, o descripción «MONOTRIBUTO SOCIAL») → `SocialMonotax`;
   - si no, impuesto IVA (30) activo → `RegisteredVAT`;
   - si no, IVA exento (32) activo → `Exempt`.
2. Si la constancia no alcanza (viene con error, o sin IVA ni monotributo) → **padrón alcance 4**, con las mismas reglas sobre sus impuestos y categorías activas. Solo cuentan los impuestos en estado activo; una baja no cuenta.
   **Sin el alcance 4 autorizado** (en producción ARCA no siempre deja autorizarlo: el Administrador de Relaciones responde «La persona no se encuentra habilitada para operar el servicio»), la consulta sigue sin él: se queda con lo que dijo la constancia y, si la constancia no tenía a la persona (por ejemplo, una CUIL sin inscripción), toma el nombre, la clave y el domicilio del **padrón alcance 13**. Así basta con autorizar constancia y alcance 13. Si la constancia falló por otra cosa que «no existe», ese error se devuelve.
3. **Sin IVA ni monotributo en ninguna fuente:**
   - persona humana → `FinalConsumer`;
   - persona jurídica → dudoso (no hay regla clara; suele ser `NotSubject`).

**Casos dudosos** (`*UndeterminedError`):
- clave inactiva en ARCA (la factura sería rechazada);
- CUIT cancelada o limitada según la constancia;
- IVA y monotributo activos a la vez;
- categoría de monotributo activa sin el impuesto, o el impuesto sin categoría;
- datos de monotributo incompletos según ARCA;
- persona jurídica sin IVA ni monotributo.

El nombre y el domicilio fiscal salen de la constancia cuando responde; si no, del domicilio fiscal de alcance 4 (o de alcance 13, sin el alcance 4 autorizado) y, si tampoco tiene (ej. una CUIL de consumidor final), del legal/real.

Las reglas están verificadas contra las 30 CUIT de prueba de homologación (`customers/testdata/homologacion.json`): 15 determinadas, 14 dudosas y 1 con error de ARCA.

---

## `MultipleError`

`Find` por DNI, cuando el documento tiene más de una clave (CUIT y CUIL): `Customers` son las que se resolvieron y `Undetermined` las dudosas (`*UndeterminedError`, con datos y motivos). Si alguna clave falla por un error de ARCA que no es «no existe», `Find` devuelve ese error y no un resultado parcial.

Los conectores exponen `a4.IsNotFound`, `constancia.IsNotFound` y `a13.IsNotFound` para reconocer el Fault de clave o documento inexistente, y `constancia.ErrorConstancia.Blocking()` para los errores de la constancia que impiden facturar (CUIT cancelada, clave limitada).
