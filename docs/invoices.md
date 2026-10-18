# Facturación: qué datos hacen falta

> Investigación previa al diseño del módulo `Invoices`. Fuente: manual oficial de factura electrónica wsfev1 v4.8 (`docs-afip-original/pdf-md/fe__ayuda__documentos__wsfev1-RG-4291/`), que es el web service para facturas A, B y C y notas de crédito/débito, con autorización por CAE.

## Resumen

Para emitir un comprobante ARCA necesita **tres grupos de datos**:

| Grupo | Quién lo aporta | Ejemplos |
|---|---|---|
| **Emisor** | Configuración, una vez | CUIT, punto de venta, condición fiscal del emisor |
| **Receptor** | El módulo `Customers` ya lo trae | Tipo y número de documento, condición frente al IVA |
| **Operación** | El sistema, por cada comprobante | Qué se vende (productos/servicios), importes, IVA, fecha, comprobante que se anula si es nota de crédito |

Todo lo demás (códigos de comprobante, numeración, totales, cotización, códigos de IVA) **lo calcula la librería**.

## 1. Datos del emisor (configuración)

| Dato | Para qué | Cómo se obtiene |
|---|---|---|
| CUIT emisora | `Auth.Cuit` en cada pedido | Del certificado (`g.CUIT`) |
| **Condición fiscal del emisor** | Define la clase: Responsable Inscripto emite **A o B**; Monotributista emite **C** siempre | La librería la puede deducir con `Customers.ByTaxID(g.CUIT)` |
| **Punto de venta** | `PtoVta`. Debe estar dado de alta en ARCA como tipo «RECE» (web services) | `FEParamGetPtosVenta` lista los habilitados |
| Certificado autorizado al servicio `wsfe` | Ticket de WSAA | Portal (WSASS / Administrador de Relaciones) |

## 2. Datos del receptor (ya los da `Customers`)

| Campo ARCA | De dónde sale | Regla |
|---|---|---|
| `DocTipo` | `Customer.TaxID.DocType()` (80 CUIT, 86 CUIL, 87 CDI, 96 DNI, 99 sin identificar) | Factura **A exige CUIT** (error 10013) |
| `DocNro` | `Customer.TaxID.Number` | No puede ser la CUIT del emisor (10069). Con 99 va 0. |
| `CondicionIVAReceptorId` | `Customer.Tax.Category.Code()` | **Obligatorio desde el 01/12/2026** (RG 5616, error 10246). Debe ser compatible con la clase (10243): ver tabla en [customers.md](customers.md#category-condición-frente-al-iva) |
| Clase del comprobante | `Customer.Tax.Category.AllowedClass("A")` | RI/Monotributo → A; Exento/Consumidor Final/No alcanzado → B |

**Consumidor final sin identificar** (`DocTipo` 99): solo se permite en facturas B por debajo de un monto que fija la RG 4444 (errores 10014/10015). **El manual no dice la cifra**: cambia por resolución y hay que mantenerla actualizada. Por encima, hay que identificar al cliente (DNI o CUIT).

## 3. Datos de la operación (los pone el sistema por cada comprobante)

| Dato | Campo ARCA | Obligatorio | Detalle |
|---|---|---|---|
| **Qué comprobante** | `CbteTipo` | S | Factura, nota de crédito o nota de débito. La librería elige el código según la clase (ver tabla abajo). |
| **Concepto** | `Concepto` | S | 1 Productos, 2 Servicios, 3 Productos y servicios |
| **Importes por alícuota de IVA** | `Iva[]{Id, BaseImp, Importe}` | S en A y B si hay IVA | Un renglón por alícuota: neto y su IVA. Alícuotas: 3 = 0 %, 4 = 10,5 %, 5 = 21 %, 6 = 27 %, 8 = 5 %, 9 = 2,5 % (confirmar con `FEParamGetTiposIva`). |
| Neto no gravado | `ImpTotConc` | S (puede ser 0) | Conceptos no alcanzados por IVA |
| Exento | `ImpOpEx` | S (puede ser 0) | Operaciones exentas |
| **Otros tributos** | `Tributos[]{Id, Desc, BaseImp, Alic, Importe}` | N | Percepciones, impuestos internos, municipales… Id 99 = otros, con descripción obligatoria |
| Fecha del comprobante | `CbteFch` | N | Si se omite, ARCA usa la fecha del día. Ventana: ±5 días para productos, ±10 para servicios, sin cambiar de mes hacia adelante; nunca anterior al último comprobante emitido. |
| **Fechas de servicio** | `FchServDesde`, `FchServHasta`, `FchVtoPago` | S si Concepto 2 o 3 | Van las tres juntas (10049). Vencimiento de pago ≥ fecha del comprobante. |
| Moneda | `MonId`, `MonCotiz` | S | Pesos: `PES` y cotización 1. Moneda extranjera: cotización del día hábil anterior, con tolerancias (10119/10240). |
| **Comprobante asociado** | `CbtesAsoc[]{Tipo, PtoVta, Nro}` o `PeriodoAsoc{FchDesde, FchHasta}` | S en notas de crédito y débito (10197) | La nota tiene que apuntar a la factura que ajusta, o a un período. Una factura no lleva período (10198). |
| Compradores | `Compradores[]` | N | Solo cuando hay más de un comprador (bienes registrables). Mínimo 2, suma 100 %. |
| Actividades | `Actividades[]` | N | Solo regímenes especiales (cárnicos, harineros, tabaco). |
| Opcionales | `Opcionales[]` | N | Solo FCE MiPyME (CBU, alias, anulación…). Fuera de FCE no se pueden mandar (10169). |

### Totales (los calcula la librería)

- **A y B:** `ImpTotal = ImpTotConc + ImpNeto + ImpOpEx + ImpTrib + ImpIVA` (10048). `ImpNeto` = suma de las bases de IVA (10061); `ImpIVA` = suma de los importes de IVA (10023); `ImpTrib` = suma de tributos (10029).
- **C (monotributo):** `ImpTotConc = ImpOpEx = ImpIVA = 0`; `ImpNeto` es el subtotal; `ImpTotal = ImpNeto + ImpTrib`; **no se envía el array de IVA** (10071).
- Importes con 2 decimales. Redondeo **half-even**. Tolerancia de ARCA: 0,01 % relativo o 0,01 absoluto por alícuota.
- Si `ImpIVA` = 0 en A/B, solo se admite la alícuota 3 (0 %).

### Numeración (la resuelve la librería)

- `CbteDesde` debe ser el último autorizado + 1 para ese punto de venta y tipo (10016). Se consulta con `FECompUltimoAutorizado`.
- En A, C y notas, `CbteDesde = CbteHasta`: un comprobante por pedido (10012).
- Ante un timeout, consultar `FECompConsultar` antes de reintentar, para no saltar números.

## 4. Códigos de comprobante (`CbteTipo`)

| | A | B | C |
|---|---|---|---|
| Factura | 1 | 6 | 11 |
| Nota de débito | 2 | 7 | 12 |
| Nota de crédito | 3 | 8 | 13 |
| Recibo | 4 | 9 | 15 |
| FCE MiPyME factura / ND / NC | 201 / 202 / 203 | 206 / 207 / 208 | 211 / 212 / 213 |

Las notas solo pueden asociar comprobantes de su misma clase (10040): una NC A (3) asocia una factura A (1), etc.

## 5. Qué devuelve ARCA

| Campo | Significado |
|---|---|
| `Resultado` | **A** aprobado, **R** rechazado, **P** parcial |
| **`CAE`** | Código de autorización (14 dígitos). Es lo que hay que guardar e imprimir. |
| `CAEFchVto` | Vencimiento del CAE |
| `CbteDesde`/`CbteHasta`, `CbteFch` | Número y fecha asignados |
| `Observaciones[]{Code, Msg}` | Avisos que no rechazan (ej. 10217: leyenda a imprimir cuando se le factura A a un monotributista) |
| `Errors[]{Code, Msg}` | Si hay errores, no se emite CAE |

## 6. Métodos del servicio

| Método | Para qué |
|---|---|
| `FECAESolicitar` | Emitir y obtener CAE |
| `FECompUltimoAutorizado` | Próximo número |
| `FECompConsultar` | Consultar un comprobante emitido (también para recuperar un CAE tras un timeout) |
| `FEParamGetPtosVenta` | Puntos de venta habilitados |
| `FEParamGetTiposCbte`, `TiposConcepto`, `TiposDoc`, `TiposIva`, `TiposMonedas`, `TiposTributos`, `TiposOpcional`, `CondicionIvaReceptor`, `Actividades` | Tablas de códigos vigentes |
| `FEParamGetCotizacion` | Cotización de una moneda |
| `FEDummy` | Estado del servicio |

Servicio en WSAA: `wsfe`. Homologación: `https://wswhomo.afip.gov.ar/wsfev1/service.asmx`. Producción: `https://servicios1.afip.gov.ar/wsfev1/service.asmx`. Namespace `http://ar.gov.afip.dif.FEV1/`.

## 7. Lo que la librería tiene que resolver sola

Para cumplir el objetivo (el sistema dice *qué*, la librería resuelve el *cómo*), `Invoices` debería:

1. **Deducir la clase** (A, B o C) con la condición del emisor y la del receptor, y validar la compatibilidad antes de llamar a ARCA.
2. **Elegir el código** de comprobante según clase y tipo (factura / NC / ND).
3. **Completar el receptor** desde el `Customer`: `DocTipo`, `DocNro`, `CondicionIVAReceptorId`.
4. **Calcular los totales** a partir de los renglones por alícuota, con el redondeo que pide ARCA, y armar el pedido distinto para C (sin IVA).
5. **Numerar** consultando el último autorizado, y recuperar el CAE con `FECompConsultar` si hubo timeout.
6. **Validar antes de enviar** lo que ARCA rechazaría: consumidor final sin identificar sobre el monto, fechas de servicio faltantes, nota sin comprobante asociado, fecha fuera de ventana.
7. **Devolver** el CAE, su vencimiento, el número asignado y las observaciones (incluida la leyenda del 10217 para imprimir).

## Diseño del uso (acordado el 2026-10-18)

Principio: **el sistema carga ítems como los tiene; la librería resuelve todo lo de ARCA.**

### El emisor manda

La librería arma el emisor sola, con la CUIT del certificado (usa `Customers` sobre la propia CUIT y consulta los puntos de venta a ARCA):

```go
iss, err := g.Invoices.Issuer(ctx)
iss.Category       // RegisteredVAT → emite A y B · Monotax → emite C
iss.Classes        // [A B] o [C]
iss.PointsOfSale   // puntos de venta habilitados para web services
```

Lo que el emisor no puede emitir falla **antes** de llamar a ARCA.

### La factura se arma con ítems

```go
inv := invoices.Invoice{
	PointOfSale:      1,
	Customer:         c,                  // el Customer de Customers
	Concept:          invoices.Products,  // Products | Services | Both
	PricesIncludeVAT: true,               // default de la factura; cada ítem puede pisarlo
	Items: []invoices.Item{
		{Description: "Mouse", Quantity: 2, UnitPrice: 12100, VAT: 21},
		{Description: "Cable", Quantity: 3, UnitPrice: 1050, VAT: 10.5, Discount: 10},
		{Description: "Flete", Quantity: 1, UnitPrice: 500, VAT: 21, PriceIncludesVAT: invoices.No},
	},
	Discount: 5,                          // descuento global en %, prorrateado por alícuota
	Service:  &invoices.ServicePeriod{From: d1, To: d2, DueDate: d3}, // obligatorio si Concept ≠ Products
	Taxes:    []invoices.Tax{{Kind: invoices.GrossIncomePerception, Base: 1000, Rate: 3}}, // otros tributos, opcional
	Date:     time.Time{},                // opcional: hoy
}
```

| Campo del ítem | Regla |
|---|---|
| `Quantity`, `UnitPrice` | ARCA no recibe ítems ni cantidades: la librería multiplica y manda totales por alícuota. |
| `VAT` | Porcentaje: 0, 2.5, 5, 10.5, 21, 27. Se traduce al código de alícuota de ARCA. |
| `PriceIncludesVAT` | Por ítem; si no se indica, vale el de la factura. Con IVA incluido se desglosa neto e IVA; sin incluir, se suma el IVA. |
| `Discount` | Porcentaje sobre el ítem. |
| `Exempt` / `NotTaxed` | Marcan el ítem como exento o no gravado (van a `ImpOpEx` / `ImpTotConc`). |

**Emisor monotributista (clase C):** los precios son finales. El `VAT` de los ítems se ignora y no se discrimina (ARCA rechaza el array de IVA en C, error 10071). Así el sistema carga los ítems igual para cualquier emisor.

**Emisor responsable inscripto, factura B a consumidor final:** la librería calcula además el **IVA contenido** para que el sistema lo imprima (régimen de transparencia fiscal, Ley 27.743 / RG 5614). Es informativo: no viaja a ARCA.

### Comprobar antes de emitir

```go
t, err := g.Invoices.Preview(ctx, inv)   // calcula y valida; no llama a ARCA
t.Class            // A | B | C, deducida del emisor y del cliente
t.Type             // Invoice | CreditNote | DebitNote → código de comprobante
t.Subtotal         // neto gravado
t.VAT              // IVA total, y t.VATByRate por alícuota
t.NotTaxed, t.Exempt, t.OtherTaxes
t.Total
t.VATContained     // solo B a consumidor final, para imprimir
t.Warnings         // avisos (ej. "consumidor final sin identificar supera el monto de RG 4444")

inv.ExpectedTotal = 28215.00             // opcional: si difiere de t.Total, Issue devuelve error
res, err := g.Invoices.Issue(ctx, inv)
res.Ref            // {Class, PointOfSale, Number}: identifica el comprobante
res.CAE, res.CAEExpires
res.Totals         // los mismos de Preview
res.Notes          // leyendas que ARCA pide imprimir (ej. observación 10217 a monotributista)
```

`Preview` sirve para mostrar el comprobante en pantalla y para validar lo que ARCA rechazaría (consumidor final sin identificar sobre el monto, fechas de servicio faltantes, nota sin comprobante asociado, fecha fuera de ventana, clase no permitida para el cliente). `ExpectedTotal` deja que el sistema compruebe su propio total contra el calculado.

### Notas de crédito y débito

```go
nc := invoices.Invoice{Kind: invoices.CreditNote, Related: &res.Ref, Customer: c, Items: ...}
res2, err := g.Invoices.Issue(ctx, nc)

// Anular una factura entera: la librería consulta el original en ARCA y emite la NC espejo.
res3, err := g.Invoices.Cancel(ctx, res.Ref)
```

### Consultas

```go
g.Invoices.Get(ctx, ref)        // comprobante emitido (CAE, totales, fecha), también para recuperar un CAE tras un timeout
g.Invoices.NextNumber(ctx, pos, class, kind)
```

### Lo que queda escondido

Códigos de comprobante y de alícuota, `DocTipo`, `CondicionIVAReceptorId`, `ImpTotConc/ImpNeto/ImpOpEx/ImpTrib/ImpIVA`, el pedido distinto para C, `MonId/MonCotiz`, la numeración y el redondeo half-even. El conector (`wsfe`) los expone para quien necesite el servicio crudo.

## Confirmado en homologación (2026-10-18, conector `wsfe`)

- **Alícuotas de IVA:** 3 = 0 %, 4 = 10,5 %, 5 = 21 %, 6 = 27 %, 8 = 5 %, 9 = 2,5 %.
- **Tributos:** 1 nacionales, 2 provinciales, 3 municipales, 4 internos, 5 IIBB, 6 percepción de IVA, 7 percepción de IIBB, 8 percepciones municipales, 9 otras percepciones, 13 percepción de IVA a no categorizado, 99 otro.
- **Condición frente al IVA:** el método se llama `FEParamGetCondicionIvaReceptor` y su tabla coincide con la de [customers.md](customers.md#category-condición-frente-al-iva). En el listado de todas las clases ARCA trunca `Cmp_Clase` a 5 caracteres (Consumidor Final sale «C/49»); consultando por clase B aparece.
- **Puntos de venta:** `FEParamGetPtosVenta` devuelve vacío en homologación (602 «Sin resultados»), pero `FECompUltimoAutorizado` acepta el punto de venta 1 sin error. Queda por ver si `FECAESolicitar` también lo acepta.
- **Monto para identificar al consumidor final:** hoy lo fija la **RG 5700/2025: $10.000.000**, sin distinción por medio de pago (reemplaza el régimen de la RG 4444/1415). Fuentes: [Blog del Contador](https://blogdelcontador.com.ar/arca-actualiza-montos-para-identificar-consumidores-finales), [CPCE Córdoba](https://web.cpcecba.org.ar/?p=56255), [texto de la RG 5700](https://www.consejosalta.org.ar/wp-content/uploads/ARCA-5700.pdf).
- `wsfe` está autorizado para el certificado de homologación `genstock2`.

Detalle del conector: [wsfe.md](wsfe.md).

## Normativa

- **RG 5003/2021** (Ley 27.618): los responsables inscriptos emiten **factura A** a los monotributistas, con leyenda sobre el crédito fiscal; cuándo se discrimina el IVA; leyendas de condición del receptor; una factura A con inconsistencias del receptor se autoriza igual con observaciones. Texto íntegro y análisis: [docs-afip-original/normativa/RG-5003-2021.md](../docs-afip-original/normativa/RG-5003-2021.md).
- **RG 5616/2024**: condición frente al IVA del receptor obligatoria (`CondicionIVAReceptorId`, error 10246 desde el 01/12/2026).
- **RG 5614/2024** (Ley 27.743): «IVA contenido» en comprobantes B a consumidor final.
- **RG 5700/2025**: $10.000.000 para identificar al consumidor final.
