# Paquete `invoices`

```go
import "github.com/tOMAS-gen/gen-arca/invoices"
```

Emite comprobantes electrónicos: **facturas A, B y C** y **notas de crédito y débito**. El sistema carga los ítems como los tiene (cantidad, precio, alícuota, IVA incluido o no, descuentos) y la librería resuelve lo de ARCA: deduce la clase con la condición del emisor y la del cliente, calcula y redondea los totales como pide ARCA, elige los códigos, numera, emite y traduce los rechazos.

Por dentro usa el conector [`wsfe`](wsfe.md). Quien lo usa no ve sus códigos. Verificado en homologación el 2026-10-18 (`homologacion/invoices`): facturas C, B y A con CAE, notas de crédito por `Cancel` y por `Issue`.

Se obtiene desde la puerta única (`g.Invoices`, ver [genarca.md](genarca.md)) o directo con `New`.

```go
g, _ := genarca.New(genarca.Config{Credentials: ".arca/testing", IssuerCategory: customers.Monotax})

c, _ := g.Customers.Find(ctx, "20-00246012-3")        // o customers.NewFinalConsumer(0, "")
inv := invoices.Invoice{
	PointOfSale: 1, Customer: *c, PricesIncludeVAT: true,
	Items: []invoices.Item{
		{Description: "Mouse", Quantity: 2, UnitPrice: 12100, VAT: 21},
		{Description: "Cable", Quantity: 3, UnitPrice: 1050, VAT: 10.5, Discount: 10},
	},
	Discount: 5,
}
t, err := g.Invoices.Preview(ctx, inv)   // clase, subtotal, IVA, total, avisos; no emite
res, err := g.Invoices.Issue(ctx, inv)   // emite: res.Ref, res.CAE, res.CAEExpires, res.Notes
nc, err := g.Invoices.Cancel(ctx, res.Ref) // nota de crédito espejo
```

---

## El emisor manda

```go
iss, err := g.Invoices.Issuer(ctx)
iss.Category      // condición frente al IVA del emisor
iss.Classes       // []Class: [ClassA ClassB] responsable inscripto · [ClassC] monotributista o exento
iss.PointsOfSale  // []PointOfSale{Number, Blocked, Kind CAE|CAEA, Closed, ClosedOn} según ARCA
iss.CanIssue(invoices.ClassA)
iss.PointsOfSale[0].Usable()  // se puede emitir con él
iss.PointsOfSale[0].Reason()  // por qué no: «bloqueado; dado de baja el 31/01/2020; de CAEA (contingencia)…»
```

`Class` es `"A"`, `"B"` o `"C"` (`ClassA`, `ClassB`, `ClassC`).

La condición sale de `Config.IssuerCategory` o, si falta, del padrón con la CUIT del certificado (`Customers.ByTaxID`). **En homologación hay que fijarla** (`IssuerCategory`): el padrón de prueba no tiene la CUIT real. Se recuerda una hora.

| Condición del emisor | Clases |
|---|---|
| `RegisteredVAT` | A (a responsables inscriptos y monotributistas) y B (a consumidores finales, exentos, no alcanzados…) |
| `Monotax`, `SocialMonotax`, `PromotedIndependentWorker`, `Exempt` | C |
| otra | error: no emite comprobantes con esta librería |

`PointsOfSale` trae **todos** los puntos de venta que informa ARCA, también los que no sirven para emitir, marcados: así una pantalla puede decir por qué un punto de venta no se puede usar. Un punto de venta sirve (`Usable()`) si no está bloqueado, no está dado de baja y es de CAE; `Reason()` junta los motivos si no.

| Campo de `PointOfSale` | Qué es |
|---|---|
| `Number` | Número del punto de venta |
| `Blocked` | Bloqueado en ARCA (`Bloqueado = S`) |
| `Kind` | Tipo de emisión: `CAE` (`EmissionCAE`) o `CAEA` (`EmissionCAEA`, contingencia: la librería emite solo con CAE) |
| `Closed`, `ClosedOn` | Dado de baja y su fecha (`FchBaja`). ARCA manda `NULL` para uno activo y `AAAAMMDD` para uno dado de baja; cualquier otro valor se toma como dado de baja con fecha ilegible (`ClosedOn` cero), **nunca** como activo |

`PointsOfSale` suele venir vacío en homologación: la librería lo avisa en `Totals.Warnings` y emite igual (ARCA acepta el punto de venta 1).

**Se recuerda una hora.** Un punto de venta creado, bloqueado, desbloqueado o dado de baja en el portal puede tardar hasta una hora en verse con `Issuer`. `RefreshIssuer(ctx)` lo vuelve a leer en el momento (por ejemplo, un botón «Sincronizar» que muestra «verificado a las 10:32»); las emisiones siguientes ya usan lo nuevo.

---

## `Invoice`: el comprobante en los términos del sistema

| Campo | Tipo | Regla |
|---|---|---|
| `PointOfSale` | int | Punto de venta habilitado para web services |
| `Customer` | `customers.Customer` | El que devuelve `Customers`, o `customers.NewFinalConsumer(dni, nombre)`, o `c.AsFinalConsumer()`. Su `Tax.Category` define las clases posibles; `Unknown` es error |
| `Class` | `Class` | Opcional. Vacía: la primera opción para el cliente (la que marca la norma) o, en una nota con `Related`, la clase de ese comprobante. Tiene que ser una de las de [`Options`](#optionsctx-c-customerscustomer-option-error) para el `Customer` tal como se pasa: «B como consumidor final» se pide con `ClassB` y `Customer.AsFinalConsumer()` |
| `Kind` | `Kind` | `Regular` (factura, default), `CreditNote`, `DebitNote` |
| `Concept` | `Concept` | `Products` (default), `Services`, `Both` |
| `PricesIncludeVAT` | bool | Default de la factura: los precios unitarios incluyen el IVA. Cada ítem puede pisarlo |
| `Items` | `[]Item` | Los renglones. ARCA no los recibe: la librería los totaliza por alícuota |
| `Discount` | float64 | Descuento global en %, prorrateado en todos los ítems |
| `Service` | `*ServicePeriod{From, To, DueDate}` | Obligatorio si `Concept` no es `Products`; no se admite con `Products` |
| `Taxes` | `[]Tax` | Otros tributos: `{Kind, Description, Base, Rate, Amount}`. `Amount` 0 se calcula como `Base × Rate` |
| `Date` | time.Time | Fecha del comprobante. Cero = hoy. Una fecha sin hora (medianoche en su zona: `time.Parse(time.DateOnly, …)`, `"2026-10-01T00:00:00Z"`) es ese día tal cual; con hora, se toma el **día calendario en hora argentina** (`2026-10-19T01:00Z` es el 18). Ventana de ARCA: ±5 días (productos), ±10 (servicios), sin pasar al mes siguiente ni ser anterior al último comprobante emitido |
| `Related` | `*Ref` | Comprobante que ajusta una nota. Si no trae `Date`, la librería la consulta. No se admite en facturas |
| `RelatedPeriod` | `*Period{From, To}` | Período de los comprobantes que ajusta una nota (RG 4540: bonificaciones o descuentos globales), en vez de uno en particular. En notas va `Related` **o** `RelatedPeriod`; `To` no puede ser posterior a la fecha de la nota |
| `Activity` | Código de actividad (rubro, CLAE) de `Activities`, opcional: 0 no se informa |
| `ExpectedTotal` | float64 | Total que calculó el sistema. Si difiere en más de 0,01 del calculado, `Preview` e `Issue` fallan |

### `Item`

| Campo | Regla |
|---|---|
| `Description` | Texto libre (no viaja a ARCA) |
| `Quantity`, `UnitPrice` | Cantidad > 0, precio ≥ 0. Se multiplican con aritmética exacta |
| `VAT` | Alícuota en %: `0`, `2.5`, `5`, `10.5`, `21`, `27`. Otra es error. **En clase C se ignora** |
| `Discount` | Descuento del ítem en % (0–100) |
| `PriceIncludesVAT` | `Inherit` (default: usa el de la factura), `Included`, `Excluded` |
| `Exempt` / `NotTaxed` | Operación exenta / no gravada: van a importes aparte, sin IVA. No admiten `VAT` |

### `Tax` y `TaxKind`

`TaxKind` son los códigos de tributo de ARCA: `NationalTax` (1), `ProvincialTax` (2), `MunicipalTax` (3), `InternalTax` (4), `GrossIncome` (5), `VATPerception` (6), `GrossIncomePerception` (7), `MunicipalPerception` (8), `OtherPerception` (9), `VATPerceptionNonCategorized` (13), `OtherTax` (99, exige `Description`). `Code()` y `Description()` dan el código y el nombre oficial.

### `Ref`

`{Class, Kind, PointOfSale, Number, Date}` identifica un comprobante emitido. `String()` da `"Factura B 0001-00000012"`. `Date` es opcional al referenciar.

### JSON

Todos los tipos tienen tags JSON. `Kind`, `Concept` y `VATInclusion` se escriben como texto (`"creditNote"`, `"services"`, `"included"`) y aceptan texto o número al leer. Sirve para cargar un `Invoice` desde un archivo (lo usa `arca invoice`).

---

## Métodos

Todos reciben `context.Context`.

### `New(auth arca.TicketProvider, cfg Config) *Service`

| Campo de `Config` | Descripción |
|---|---|
| `Env`, `CUIT`, `Timeout` | Ambiente (elige la dirección de wsfe, que es fija), CUIT emisora (la del certificado), plazo de cada llamada (0 = 30 s) |
| `TestHook` | De uso interno de los tests de la librería: desde afuera del módulo solo puede quedar en `nil` (ver [genarca.md](genarca.md#a-dónde-se-conecta)) |
| `Customers` | Para la condición del emisor y la del receptor en `Cancel`. Opcional si se da `IssuerCategory` |
| `IssuerCategory` | Condición del emisor fija (ver arriba) |
| `FinalConsumerIDThreshold` | Monto desde el cual hay que identificar al consumidor final. 0 usa `DefaultFinalConsumerIDThreshold` (10.000.000, RG 5700/2025) |

### `Issuer(ctx) (*Issuer, error)`

El emisor (ver [El emisor manda](#el-emisor-manda)). Errores: condición dudosa o CUIT fuera del padrón (pide fijar `IssuerCategory`), condición que no factura, falla de ARCA al listar puntos de venta.

### `RefreshIssuer(ctx) (*Issuer, error)`

Como `Issuer`, pero sin la hora de memoria: vuelve a consultar la condición del emisor (si sale del padrón) y los puntos de venta, y deja eso recordado.

### `Activities(ctx) ([]Activity, error)`

Las actividades económicas (rubros) con las que el emisor está inscripto en ARCA (`FEParamGetActividades`): `Activity{Code, Order, Description, Main}`, con el código CLAE y la principal primero (`Main`, `Order` 1). Consulta a ARCA en cada llamada (no se guarda). En homologación la CUIT de prueba no tiene actividades: lista vacía. Para informar la actividad en un comprobante, poner su código en `Invoice.Activity` (se manda en `Actividades`; ARCA rechaza con 10220 si no es una actividad vigente del emisor). `Cancel` conserva la actividad de la factura que anula.

### `Options(ctx, c customers.Customer) ([]Option, error)`

Las clases que el emisor le puede hacer al cliente, en orden: la primera es la que marca la norma (la que se usa si `Invoice.Class` está vacía). Solo llama a ARCA la primera vez (el emisor). `(*Issuer).Options(c)` hace lo mismo con un emisor ya conocido, sin red.

| Campo de `Option` | Qué es |
|---|---|
| `Class` | `A`, `B` o `C` |
| `As` | Condición del receptor que se informa a ARCA (`CondicionIVAReceptorId`) |
| `AsFinalConsumer` | `true` en «B como consumidor final» |
| `Customer` | El cliente listo para `Invoice.Customer` con esa clase: el mismo, o su `AsFinalConsumer()` |

```go
opts, err := g.Invoices.Options(ctx, cliente)
// RI → RI: [{Class: A, As: RegisteredVAT}, {Class: B, As: FinalConsumer, AsFinalConsumer: true}]
inv := invoices.Invoice{PointOfSale: 1, Class: opts[1].Class, Customer: opts[1].Customer, Items: items}
```

Error si el cliente no tiene condición (`Unknown`) o no se le puede emitir nada.

### `Preview(ctx, inv Invoice) (*Totals, error)`

Calcula y valida sin emitir. Solo llama a ARCA la primera vez (el emisor). Devuelve `*ValidationError` con todos los problemas si ARCA lo rechazaría.

| Campo de `Totals` | Qué es |
|---|---|
| `Class`, `Type` | Clase deducida y código de tipo de comprobante de ARCA (1, 6, 11; notas 3/8/13 y 2/7/12) |
| `Subtotal` | Neto gravado. En C, la suma de los precios finales |
| `VAT`, `VATByRate` | IVA total y por alícuota (`[]VATLine{Rate, Base, Amount}`). En C son 0 |
| `NotTaxed`, `Exempt` | Importes no gravados y exentos (0 en C) |
| `OtherTaxes` | Suma de `Taxes` |
| `Total` | `NotTaxed + Subtotal + Exempt + OtherTaxes + VAT` (la fórmula de ARCA) |
| `VATContained` | Solo en B: el IVA contenido en el total, para imprimirlo (transparencia fiscal, RG 5614). Informativo |
| `Warnings` | Avisos que no bloquean (punto de venta sin confirmar, leyenda a monotributista…) |

### `Issue(ctx, inv Invoice) (*Issued, error)`

Valida y calcula (como `Preview`), completa la fecha del comprobante asociado si falta, pide el próximo número a ARCA, emite y devuelve. Las emisiones de un mismo punto de venta y tipo se numeran **de a una** dentro del proceso (no chocan entre sí); si otro proceso emitió entre medio, ARCA responde 10016 y la librería vuelve a numerar y reenvía una vez.

| Campo de `Issued` | Qué es |
|---|---|
| `Ref` | Clase, tipo, punto de venta, número y fecha asignados |
| `CAE`, `CAEExpires` | Código de autorización (14 dígitos) y su vencimiento. **Guardar e imprimir** |
| `Date` | Fecha del comprobante |
| `Totals` | Los mismos de `Preview` |
| `Notes` | Observaciones de ARCA sobre el comprobante aprobado, `{Code, Text}`. Ej. 10217: leyenda del crédito fiscal cuando se le factura A a un monotributista. Imprimir el texto tal como viene |
| `Customer` | Documento del receptor con que se emitió |
| `Recovered` | `true` si la respuesta de ARCA se perdió (timeout, error interno) y el CAE se recuperó consultando el comprobante |
| `IssuerCUIT` | CUIT emisora (la del certificado o la representada). La pide el QR |
| `CAEA` | `true` si el código es un CAEA (contingencia). Solo en un comprobante consultado con `Get` que no emitió la librería |

Errores: `*ValidationError` (no se envió), `*RejectedError` (ARCA lo rechazó), `*UnconfirmedError` (se envió y no se pudo saber qué pasó: ver [Reintentos y recuperación](#reintentos-y-recuperación)), o el error de ARCA, WSAA o red.

### `NextNumber(ctx, pos int, class Class, kind Kind) (int64, error)`

El próximo número para ese punto de venta, clase y tipo: el último autorizado por ARCA más uno. `Issue` lo usa solo; sirve para mostrarlo antes de emitir.

### `Get(ctx, ref Ref) (*Issued, error)`

Consulta un comprobante emitido: CAE, fecha, totales (reconstruidos de los importes de ARCA) y receptor. `ErrNotFound` si no existe. Sirve para recuperar un CAE tras un timeout.

### `Resolve(ctx, u *UnconfirmedError) (*Issued, error)`

Averigua qué pasó con una emisión sin confirmar: `Issued` con `Recovered` si ARCA la autorizó, `*RejectedError` si la rechazó, `ErrNotFound` si no la tiene (todavía), `*NumberTakenError` (`errors.Is(err, ErrNumberTaken)`) con lo que ARCA tiene en ese número si los datos no coinciden, u otro error si no se pudo consultar. Valida el `UnconfirmedError` antes de consultar (clase, tipo, número, total, receptor, concepto): con datos de menos, una factura emitida parecería de otro. El `UnconfirmedError` es serializable (JSON), así que se puede guardar y resolver desde otro proceso o más tarde.

### `Retry(ctx, u *UnconfirmedError, inv Invoice) (*Issued, error)`

**La única forma segura de reemitir una emisión sin confirmar.** Vuelve a enviar `inv` con el **mismo número** que `u`: si el pedido original entró en ARCA (aunque sea tarde), ARCA rechaza el reenvío y `Retry` devuelve el original con `Recovered`; si no entró, emite con ese número. `inv` tiene que ser el mismo comprobante (punto de venta y tipo); si no trae fecha, usa la de `u`. Si el número lo ocupa otro comprobante, `*NumberTakenError` con lo encontrado. Volver a llamar a `Issue` en cambio pide un número nuevo y, si el original entró tarde, duplica.

### `(Issued) QR() (*QR, error)`

El **código QR** que exige la RG 4892 en el comprobante impreso: los datos y el texto que se codifica. **No dibuja la imagen** (la arma quien imprime, con cualquier librería de QR) y **no llama a ARCA**: sirve para un comprobante recién emitido (`Issue`, `Cancel`, `Resolve`, `Retry`), para uno consultado con `Get` y para uno guardado como JSON, así una reimpresión no depende de la red.

```go
res, err := g.Invoices.Issue(ctx, inv)
q, err := res.QR()
q.Text // "https://www.arca.gob.ar/fe/qr/?p=eyJ2ZXIiOjEs…": el texto a codificar en el QR
q.Data // QRData: los mismos datos, para mostrarlos o guardarlos
```

Sigue la especificación técnica de ARCA ([QRespecificaciones](../docs-afip-original/pdf-md/fe__qr__documentos__QRespecificaciones/fe__qr__documentos__QRespecificaciones.md), versión 1): `{URL}?p={JSON en Base64}`, con `{URL}` = `QRURL` (`https://www.arca.gob.ar/fe/qr/`, fija como las direcciones de los servicios). El ejemplo de la especificación es un test (`invoices/testdata/qr-especificacion.json`): mismos datos, mismo texto carácter por carácter; ese ejemplo usa todavía la dirección vieja del micrositio (`afip.gob.ar`), la librería usa la que la especificación da como `{URL}`.

| Campo de `QRData` (JSON) | Sale de |
|---|---|
| `ver` | `QRVersion` (1) |
| `fecha` | `Date`, `AAAA-MM-DD` (día en hora argentina) |
| `cuit` | `IssuerCUIT` |
| `ptoVta`, `nroCmp` | `Ref.PointOfSale`, `Ref.Number` |
| `tipoCmp` | `Totals.Type`, el código de ARCA (1 Factura A, 6 Factura B, 11 Factura C, notas 2/3, 7/8, 12/13) |
| `importe` | `Totals.Total` |
| `moneda`, `ctz` | `PES` y 1: lo único que emite la librería |
| `tipoDocRec`, `nroDocRec` | El documento del receptor (`Customer`). «De corresponder» según la especificación: con un consumidor final sin identificar (`DocTipo` 99) **no van** |
| `tipoCodAut`, `codAut` | `E` (CAE; `A` si `CAEA`) y el `CAE` |

**Errores:** si al `Issued` le falta lo que el QR exige: CUIT emisora (un JSON guardado antes de la v0.2.0 no trae `issuerCuit`: completarla), punto de venta, número, fecha, tipo o un CAE de 14 dígitos.

⚠️ **Pendiente de certificado:** abrir la dirección del QR de un comprobante real y ver que ARCA lo reconoce (y si la página valida comprobantes de homologación o solo de producción).

### `Cancel(ctx, ref Ref) (*Issued, error)`

Anula un comprobante emitiendo la **nota de crédito espejo**: mismos importes, IVA por alícuota, tributos, concepto y receptor, asociada al original, con fecha de hoy. Si el original era de servicios, lleva su período y vencimiento de pago **hoy** (ARCA exige que no sea anterior a la fecha de la nota). Pasa por las mismas validaciones que `Issue` (punto de venta habilitado, receptor distinto del emisor…). Solo facturas y notas de débito (una nota de crédito se ajusta con una de débito vía `Issue`). La condición frente al IVA del receptor sale de lo que guardó ARCA (lo devuelve en la consulta), si no del padrón (receptor con CUIT/CUIL) o consumidor final si estaba sin identificar; si no se puede saber, `*ValidationError`: emitir la nota con `Issue{Kind: CreditNote, Related: &ref, Customer: …}`.

Para una nota **parcial** (devolver un ítem), usar `Issue` con `Kind: CreditNote`, `Related` y los ítems a acreditar.

---

## Cómo calcula

Aritmética exacta (`math/big`); se redondea una sola vez por alícuota, a centavos, con **half-even**, el criterio de ARCA.

1. Por ítem: `Quantity × UnitPrice`, menos el descuento del ítem, menos el descuento global.
2. Si el precio incluye IVA, el neto es `importe / (1 + alícuota)`; si no, el IVA se suma.
3. Por alícuota: `Base = round(Σ neto)` y `IVA = round(Σ bruto) − Base`, así el total coincide con lo que suma el sistema. Si eso se aparta de `Base × alícuota` más que la tolerancia de ARCA (0,01), se usa `round(Base × alícuota)`.
4. Exentos y no gravados van a sus importes. Tributos: `Amount`, o `round(Base × Rate)`.
5. `Total = NotTaxed + Subtotal + Exempt + OtherTaxes + VAT`.

**Montos como `float64`.** Los importes (`UnitPrice`, `Quantity`, `Discount`, `Tax.*`, `ExpectedTotal`) son `float64`. La librería no opera con ellos en binario: cada uno se pasa a decimal exacto por su representación más corta (`strconv.FormatFloat(v, 'f', -1, 64)`: `1234.56` es exactamente 1234,56) y desde ahí todo es aritmética exacta. Con importes de hasta centavos y hasta 15 dígitos significativos (billones de pesos con centavos) no se pierde nada. Más dígitos que eso no entran exactos en un `float64`: es el límite de la API.

**Fechas.** Toda fecha (`Date`, `Service.*`, `Related.Date`, `RelatedPeriod.*`) sin hora (medianoche en su zona) es ese día tal cual; con hora, se toma el día calendario en hora argentina. La validación y lo que se envía usan el mismo día.

**Clase C (monotributista o exento):** los precios son finales. El `VAT` de los ítems se ignora, todo va al subtotal y no se envía IVA (ARCA lo rechaza, error 10071). Así el sistema carga los ítems igual para cualquier emisor.

**Clase B:** el IVA viaja a ARCA por alícuota pero no se discrimina en el impreso; `VATContained` lo da para imprimir «IVA contenido».

Para ARCA: una fila por alícuota (`Id` 3 = 0 %, 4 = 10,5 %, 5 = 21 %, 6 = 27 %, 8 = 5 %, 9 = 2,5 %); si el IVA total es 0, solo la alícuota 3; sin `Tributos` si no hay; importes con 2 decimales.

### Si el sistema ya redondea cada línea

Hay sistemas que calculan «línea primero»: redondean a centavos el total (o el neto) de cada renglón y recién después totalizan por alícuota. La librería, en cambio, suma los importes exactos y redondea una sola vez. Con cantidades con decimales eso puede dar centavos distintos: dos renglones de 1,5 × $0,33 son $0,495 cada uno; el sistema cobra 0,50 + 0,50 = $1,00 y la librería calcula $0,99.

**Receta:** pasar cada renglón como **un ítem con `Quantity: 1` y `UnitPrice:` el total del renglón ya redondeado** (o su neto, si los precios son netos: `PricesIncludeVAT: false`), con su alícuota. Así la librería llega a los mismos totales que el sistema:

```go
for _, l := range lineas { // l.Total ya está en centavos, como lo cobró el sistema
	inv.Items = append(inv.Items, invoices.Item{Description: l.Nombre, Quantity: 1, UnitPrice: l.Total, VAT: l.Alicuota})
}
inv.ExpectedTotal = totalDelSistema // control: si no coincide, Preview e Issue fallan
```

ARCA no recibe los ítems, solo los totales por alícuota (neto e IVA), exento, no gravado y total. Pasar cada renglón como 1 × su total no cambia nada de lo que se informa ni de lo que se imprime en el comprobante, que arma el sistema con sus propios renglones.

Lo prueba `invoices/external_totals_test.go`, contra una implementación de referencia del criterio «línea primero» (base con IVA incluido: neto por alícuota redondeado una vez sobre la suma de los totales, IVA = suma − neto; base neta: IVA redondeado una vez sobre la suma de los netos; exento y no gravado aparte; half even en todo). Resultado (11-11-2026), con 10.000 documentos aleatorios de semilla fija (de 1 a 12 renglones, 1 a 3 alícuotas entre 0 y 27 %, cantidades enteras y con decimales, renglones exentos y no gravados, emisor RI con A y B y monotributista con C, las dos bases):

| Forma de pasar los ítems | Documentos con alguna diferencia | Diferencia máxima en el total |
|---|---|---|
| Un ítem por renglón con su cantidad y precio | ≈ la mitad (760 a 1.081 de cada 2.000) | 4 centavos |
| **Receta: 1 × total del renglón redondeado** | **0** | — |

Con la receta no queda ninguna diferencia: el ajuste del punto 3 (usar `Base × alícuota` si el IVA se aparta más de 0,01) no se dispara, porque con renglones en centavos la diferencia máxima es 0,005 × 1,27 ≈ 0,0064. `ExpectedTotal` queda como control de que los dos lados coinciden.

## Cómo decide la clase

Sin `Invoice.Class`, la primera clase que el emisor emite y el cliente admite (tabla `FEParamGetCondicionIvaReceptor`, la misma de [customers.md](customers.md#category-condición-frente-al-iva)). `Options` da todas, en este orden:

| Emisor | Cliente | Opciones, en orden |
|---|---|---|
| Responsable inscripto | `RegisteredVAT` | **A** · **B como consumidor final** |
| Responsable inscripto | `Monotax`, `SocialMonotax`, `PromotedIndependentWorker` | **A** (con leyenda: RG 5003/2021) · **B como consumidor final** |
| Responsable inscripto | `FinalConsumer` | **B** |
| Responsable inscripto | `Exempt`, `NotSubject`, `NonCategorized`, `ForeignCustomer`, `ForeignSupplier`, `VATReleased` | **B** |
| Monotributista o exento | cualquiera con condición | **C** |
| Consumidor final u otra condición | — | no factura: error |
| cualquiera | `Unknown` | error: completar la condición |

«B como consumidor final» es una factura B a quien por su condición recibiría A (responsable inscripto o monotributista), con su CUIT y la condición informada como consumidor final (código 5): al receptor no le sirve como crédito fiscal y la operación queda registrada como venta a consumidor final. Se pide con `Class: ClassB` y `Customer: c.AsFinalConsumer()` (o la `Option` que lo trae listo): sale tipo 6 con `DocTipo` 80, la CUIT y `CondicionIVAReceptorId` 5.

**Con `Class` cargada** la librería no elige: valida que la clase sea una de las opciones para el `Customer` tal como llegó, y si no, devuelve `*ValidationError` con qué hacer, sin llamar a ARCA. `Class: B` con un RI o monotributista sin convertir → «usar `Customer.AsFinalConsumer()`» (ARCA lo rechazaría con 10243). Una clase que el emisor no emite (A o B siendo monotributista) también es error. La factura A sigue exigiendo CUIT.

**Notas con `Related`**: sin `Class`, la clase es la del comprobante que ajustan. Una nota sobre una B «como consumidor final» sale B, con el mismo `Customer` convertido.

**`Cancel`** de una B emitida a quien no recibe B (RI o monotributista): si ARCA no devuelve la condición guardada y el padrón dice RI o monotributista, la nota de crédito va igual como consumidor final (5): esa B solo pudo salir así.

Códigos: factura A 1 / B 6 / C 11, nota de débito 2 / 7 / 12, nota de crédito 3 / 8 / 13.

## Validaciones (antes de llamar a ARCA)

`Preview` e `Issue` devuelven `*ValidationError` con **todos** los problemas juntos:

- sin ítems; cantidad ≤ 0; precio < 0; descuento fuera de rango; alícuota desconocida; exento o no gravado con IVA; tributo desconocido o «otro» sin descripción;
- cliente sin condición frente al IVA; clase A con documento que no es CUIT (10013); receptor igual al emisor (10069);
- consumidor final sin identificar con total ≥ `FinalConsumerIDThreshold` (RG 5700: $10.000.000);
- servicios sin `Service`, productos con `Service`, período invertido, vencimiento de pago anterior a la fecha;
- nota sin `Related` ni `RelatedPeriod`, o con los dos; `Related` de otra clase (10040); `RelatedPeriod` invertido o que termina después de la nota (10207/10208); factura con `Related` o `RelatedPeriod` (10198);
- fecha fuera de la ventana (±5 días productos, ±10 servicios), que pasa al mes siguiente, o anterior a la del último comprobante emitido (solo se consulta si la fecha está en el pasado);
- total ≤ 0; `ExpectedTotal` distinto del calculado (±0,01);
- punto de venta faltante, no habilitado, o que no sirve para emitir (si ARCA informó la lista): bloqueado, dado de baja (con la fecha) o de CAEA. El error trae el motivo de `PointOfSale.Reason()`.

Avisos (`Warnings`, no bloquean): puntos de venta no verificables; factura A a monotributista (ARCA agrega la leyenda, observación 10217).

## Errores

| Error | Cuándo | Qué trae |
|---|---|---|
| `*ValidationError` | El comprobante no se puede emitir tal como está. No se llamó a ARCA | `Problems []string` |
| `*RejectedError` | ARCA lo rechazó | `Ref` (con el número que se intentó), `Errors` (del pedido) y `Observations` (del comprobante), `[]wsfe.Message{Code, Msg}`; `Events` (avisos); `Has(code)` |
| `*UnconfirmedError` | Se envió y no llegó respuesta (red, timeout, 500/501) y la consulta posterior no lo encontró o no se pudo hacer | `Ref`, `Customer`, `Total`, `Concept` (para `Resolve`), `Checked` (`true`: ARCA consultada y no lo tiene), `Err` (causa; `Unwrap`) |
| `ErrNotFound` | `Get`/`Cancel`/`Resolve` de un comprobante que ARCA no tiene | — |
| `*NumberTakenError` (`ErrNumberTaken`) | `Resolve`/`Retry`/`Issue`: el número es de un comprobante con otros datos | `Found`: lo que ARCA tiene, para confirmar que no es el nuestro |
| `*wsfe.Error` | ARCA ocupado (502 dos veces seguidas), ticket o CUIT representada rechazados (600/601) | `Transient()`, `AuthFailure()` |
| otro | `*arca.Fault`, `*wsaa.Error`, `*arca.TransportError` de una consulta | el error original |

```go
res, err := g.Invoices.Issue(ctx, inv)
var val *invoices.ValidationError
var rej *invoices.RejectedError
var unc *invoices.UnconfirmedError
switch {
case errors.As(err, &val):
	// mostrar val.Problems y corregir
case errors.As(err, &rej):
	// rej.Observations: motivos de ARCA
case errors.As(err, &unc):
	// guardar unc; más tarde g.Invoices.Resolve(ctx, unc)
case err != nil:
	// ARCA caído u ocupado, credenciales: reintentar más tarde o revisar
}
```

## Reintentos y recuperación

Emitir no es idempotente: si se reenvía un pedido que ARCA ya procesó, sale una factura duplicada. Por eso `Issue` no reintenta a ciegas; distingue cada caso:

| Qué pasó | Qué hace la librería | Qué hacer |
|---|---|---|
| ARCA rechaza con **10016** (otro proceso emitió entre el número pedido y el envío) | Vuelve a numerar y reenvía **una vez** | Nada |
| **502** «transacción activa» (ARCA ocupado) | Espera 2 s, consulta el número por si el pedido entró igual (→ `Recovered`) y, si no, reenvía una vez; si se repite, `*wsfe.Error` con `Transient()` | Reintentar más tarde |
| **500/501**, red, timeout, respuesta ilegible (no se sabe si ARCA lo recibió) | Consulta el comprobante hasta 3 veces (0 s, +2 s, +5 s), con plazo propio, aunque el `context` del que llamó haya vencido. Si está autorizado con los mismos datos (receptor, concepto, total y fecha) → `Issued{Recovered: true}`. Si está rechazado → `*RejectedError`. Si el número lo ocupa otro comprobante → el nuestro no entró: vuelve a numerar y reenvía una vez (si pasa de nuevo, `*NumberTakenError`) | Nada |
| Lo anterior y ARCA **no lo tiene** | `*UnconfirmedError{Checked: true}` | Guardarlo. Reemitir **solo con `Retry`** (mismo número): no duplica aunque el original entre tarde. **No** volver a llamar a `Issue` |
| Lo anterior y **tampoco se pudo consultar** | `*UnconfirmedError{Checked: false}` | Guardarlo y `Resolve` cuando ARCA responda; reemitir solo con `Retry` |
| **Fault `soap:Server`** (puede llegar después de procesar) | Igual que 500: consulta el comprobante | Nada |
| **600/601** (ticket o CUIT representada), Fault `soap:Client`, ticket de WSAA que no se pudo obtener (`errors.Is(err, wsfe.ErrAuth)`) | El error tal cual: no se emitió nada | Revisar credenciales o delegación |
| Cualquier otro `Errors` u `Observaciones` | `*RejectedError` | Corregir y reemitir |

**Plazos.** La espera por el lock de numeración respeta el `context`: con un plazo corto, `Issue` devuelve `context.DeadlineExceeded` sin enviar nada. La recuperación, en cambio, tiene plazo propio (ya se envió).

**Varias instancias.** La numeración se serializa dentro del proceso. Entre instancias no hay lock (ARCA no lo ofrece): si dos emiten a la vez por el mismo punto de venta y tipo, una recibe 10016 y la librería la reenvía sola. Si eso es frecuente, conviene un punto de venta por instancia.

**Después de un reinicio.** Un `UnconfirmedError` guardado (JSON) se resuelve con `Resolve`, o se reemite con `Retry`, desde cualquier proceso que tenga el mismo certificado.

---

## Verificado en homologación (2026-10-20)

`homologacion/invoices` corre una matriz de casos (`internal/scenario/invoices_cases.go`) con `-issuer C` (monotributista, clase C) y `-issuer RI` (responsable inscripto, A y B), más los rechazos esperados de ARCA y la recuperación tras perder la respuesta. Última corrida completa: 2026-10-20, punto de venta 2, todo ✓ (C: 33 casos; RI: 49).

| Caso | C | RI | Resultado |
|---|---|---|---|
| Consumidor final sin identificar, dos alícuotas, descuentos; `Get`; `Cancel` | C | B | CAE; la NC espejo coincide |
| Servicios a DNI (período y vencimiento); `Cancel` de servicios | C | B | CAE; la NC lleva vencimiento hoy |
| Productos y servicios (`Both`) | C | B | CAE |
| Consumidor final con CUIT y con CUIL | C | B | CAE (`DocTipo` 80 y 86) |
| Tributos (percepción IIBB + tasa municipal) | C | B | CAE; `ImpTrib` correcto |
| Total = monto RG 5700 a DNI | C | B | CAE (identificado se emite) |
| Nota de débito, NC parcial, NC por período (`RelatedPeriod`) | C | B | CAE |
| Factura A a responsable inscripto (2 alícuotas + percepción); NC parcial y ND A | — | A | CAE |
| **Factura A a monotributista**, a monotributista social y a trabajador promovido; `Cancel` | — | A | CAE **con observación 10217** (leyenda del crédito fiscal, RG 5003) en `Notes` |
| A con ítems exentos y no gravados (`ImpOpEx`, `ImpTotConc`) | — | A | CAE |
| A con las seis alícuotas (0, 2,5, 5, 10,5, 21, 27) | — | A | CAE |
| B solo con alícuota 0 (`Iva{3}`) | — | B | CAE |
| B con tributos 1–6 y con 8, 9, 99 | — | B | CAE |
| B a no alcanzado (15); B a no categorizado (7) con percepción 13 | B | B | CAE |
| **Recuperación**: se descarta la respuesta de `FECAESolicitar` | C | B | `Issued{Recovered: true}` con el CAE real; `Resolve` lo encuentra |
| Envío que nunca sale | C | B | `*UnconfirmedError{Checked: true}`, sin saltar el número |
| Exento (20200083394 y 20203032723) | ✗ | ✗ | **Rechazo 10015 de ARCA**: los CUIT exentos de prueba no están en el padrón de wsfe de homologación (dato de ARCA) |
| Fecha de ayer (ya se emitió hoy) | ✗ | ✗ | `*ValidationError` local: fecha anterior a la del último comprobante |
| CF sin identificar ≥ RG 5700; A sin CUIT; fecha fuera de ventana; nota sin asociado; productos con fechas de servicio; asociado de otra clase | ✗ | ✗ | `*ValidationError`, sin llamar a ARCA |

Rechazos de ARCA con el conector directo (`wsfe.FECAESolicitar`), todos como se esperaba: 10016 número salteado (**viene en `Errors`, no como observación**); 10013 factura A con `DocTipo` 99 (más 10015 y 10243); 10071 `Iva` en C (más 10047 y 10048); 10048 total inconsistente; **10246 sin `CondicionIVAReceptorId`: homologación ya lo rechaza** (no solo observa 10245); 602 al consultar un número inexistente (`ErrNotFound`).

Reglas de ARCA confirmadas que la librería aplica:
- **Fechas no decrecientes** por punto de venta y tipo: un comprobante con fecha anterior a la del último emitido se rechaza con 10016, aunque el número sea correcto. Vale también si el último tenía fecha adelantada: ese tipo no acepta fechas anteriores hasta ese día. Por eso en producción no conviene adelantar fechas. La librería lo detecta antes de enviar (fecha en el pasado) o al recibir 10016 con el número correcto, y lo explica en `*ValidationError`.
- `FEParamGetPtosVenta` vacío en homologación aunque se autorice con los puntos de venta 1 y 2.
- ARCA devuelve `CondicionIVAReceptorId` al consultar, así que `Cancel` siempre lo tiene.

## Referencia: qué datos pide ARCA

> Investigación previa al diseño. Fuente: manual oficial de factura electrónica wsfev1 v4.8 (`docs-afip-original/pdf-md/fe__ayuda__documentos__wsfev1-RG-4291/`).

Para emitir un comprobante ARCA necesita **tres grupos de datos**:

| Grupo | Quién lo aporta | Ejemplos |
|---|---|---|
| **Emisor** | Configuración, una vez | CUIT, punto de venta, condición fiscal del emisor |
| **Receptor** | El módulo `Customers` ya lo trae | Tipo y número de documento, condición frente al IVA |
| **Operación** | El sistema, por cada comprobante | Qué se vende (productos/servicios), importes, IVA, fecha, comprobante que se anula si es nota de crédito |

Todo lo demás (códigos de comprobante, numeración, totales, cotización, códigos de IVA) **lo calcula la librería**.

### Receptor

| Campo ARCA | De dónde sale | Regla |
|---|---|---|
| `DocTipo` | `Customer.TaxID.DocType()` (80 CUIT, 86 CUIL, 87 CDI, 96 DNI, 99 sin identificar) | Factura **A exige CUIT** (error 10013) |
| `DocNro` | `Customer.TaxID.Number` | No puede ser la CUIT del emisor (10069). Con 99 va 0 |
| `CondicionIVAReceptorId` | `Customer.Tax.Category.Code()` | **Obligatorio desde el 01/12/2026** (RG 5616, error 10246). Compatible con la clase (10243) |

**Consumidor final sin identificar** (`DocTipo` 99): solo por debajo del monto que fija ARCA (RG 5700/2025: $10.000.000). Por encima hay que identificarlo (DNI o CUIT).

### Operación

| Dato | Campo ARCA | Detalle |
|---|---|---|
| Tipo de comprobante | `CbteTipo` | Factura, NC o ND según la clase |
| Concepto | `Concepto` | 1 Productos, 2 Servicios, 3 ambos |
| Importes por alícuota | `Iva[]{Id, BaseImp, Importe}` | Un renglón por alícuota, obligatorio en A y B si hay IVA |
| Neto no gravado, exento | `ImpTotConc`, `ImpOpEx` | Pueden ser 0 |
| Otros tributos | `Tributos[]{Id, Desc, BaseImp, Alic, Importe}` | Id 99 = otros, con descripción |
| Fecha | `CbteFch` | Vacía = hoy. ±5 días productos, ±10 servicios, sin cambiar de mes hacia adelante, ≥ último emitido |
| Fechas de servicio | `FchServDesde`, `FchServHasta`, `FchVtoPago` | Las tres si Concepto 2 o 3 (10049). Vencimiento ≥ fecha |
| Moneda | `MonId`, `MonCotiz` | `PES` y 1 |
| Comprobante asociado | `CbtesAsoc[]{Tipo, PtoVta, Nro, Cuit, CbteFch}` | Obligatorio en notas (10197); misma clase (10040) |

### Totales

- A y B: `ImpTotal = ImpTotConc + ImpNeto + ImpOpEx + ImpTrib + ImpIVA` (10048); `ImpIVA` = Σ importes de IVA (10023, tolerancia 0,01 % o 0,01 por alícuota); `ImpTrib` = Σ tributos (10029).
- C: `ImpTotConc = ImpOpEx = ImpIVA = 0`, `ImpTotal = ImpNeto + ImpTrib`, sin array de IVA (10071).
- Importes con 2 decimales, redondeo half-even.

### Numeración

- `CbteDesde` = último autorizado + 1 (10016), vía `FECompUltimoAutorizado`. `CbteDesde = CbteHasta` (10012).
- Ante un timeout, consultar `FECompConsultar` antes de reintentar.

### Qué devuelve ARCA

| Campo | Significado |
|---|---|
| `Resultado` | **A** aprobado, **R** rechazado, **P** parcial |
| `CAE`, `CAEFchVto` | Código de autorización y vencimiento |
| `Observaciones[]{Code, Msg}` | Avisos (ej. 10217, leyenda al facturar A a un monotributista) o motivos del rechazo |
| `Errors[]{Code, Msg}` | Errores del pedido: no se emite |

### Códigos de comprobante

| | A | B | C |
|---|---|---|---|
| Factura | 1 | 6 | 11 |
| Nota de débito | 2 | 7 | 12 |
| Nota de crédito | 3 | 8 | 13 |

Fuera de esta librería: recibos (4/9/15), FCE MiPyME (201–213), bienes usados (49), CAEA, moneda extranjera.

## Normativa

- **RG 5003/2021** (Ley 27.618): los responsables inscriptos emiten **factura A** a los monotributistas, con leyenda sobre el crédito fiscal; cuándo se discrimina el IVA; leyendas de condición del receptor; una factura A con inconsistencias del receptor se autoriza igual con observaciones. Texto íntegro y análisis: [docs-afip-original/normativa/RG-5003-2021.md](../docs-afip-original/normativa/RG-5003-2021.md).
- **RG 5616/2024**: condición frente al IVA del receptor obligatoria (`CondicionIVAReceptorId`, error 10246 desde el 01/12/2026).
- **RG 5614/2024** (Ley 27.743): «IVA contenido» en comprobantes B a consumidor final.
- **RG 5700/2025**: $10.000.000 para identificar al consumidor final. Fuentes: [Blog del Contador](https://blogdelcontador.com.ar/arca-actualiza-montos-para-identificar-consumidores-finales), [CPCE Córdoba](https://web.cpcecba.org.ar/?p=56255), [texto de la RG 5700](https://www.consejosalta.org.ar/wp-content/uploads/ARCA-5700.pdf).
