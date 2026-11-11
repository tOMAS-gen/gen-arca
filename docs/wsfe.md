# Paquete `wsfe`

```go
import "github.com/tOMAS-gen/gen-arca/wsfe"
```

Conector del **Web Service de Factura Electrónica** (`wsfev1`): autoriza comprobantes por CAE (facturas, notas de crédito y débito A, B y C), consulta comprobantes emitidos, el último número autorizado y las tablas de códigos. Habla en los términos de ARCA (`FECAESolicitar`, `CbteTipo`, `ImpNeto`…). El adaptador de negocio, que calcula totales y elige códigos, es el paquete `invoices`.

Fuente: manual wsfev1 v4.8, `docs-afip-original/pdf-md/fe__ayuda__documentos__wsfev1-RG-4291/`. Verificado en homologación el 2026-10-20 (`homologacion/wsfe`): todos los métodos de CAE y de parámetros del manual; CAEA queda fuera.

```go
c := wsfe.New(g.Auth, wsfe.Config{Env: g.Env, CUIT: g.CUIT})
last, err := c.FECompUltimoAutorizado(ctx, 1, 11)      // última factura C del punto de venta 1
res, err := c.FECAESolicitar(ctx, wsfe.CAERequest{...}) // emitir
```

---

## Constantes

| Constante | Valor | Para qué |
|---|---|---|
| `Service` | `"wsfe"` | ID del servicio a pedir en WSAA y a autorizar en el portal («Facturación Electrónica») |
| `URLTesting` | `https://wswhomo.afip.gov.ar/wsfev1/service.asmx` | Homologación |
| `URLProduction` | `https://servicios1.afip.gov.ar/wsfev1/service.asmx` | Producción |
| `Namespace` | `http://ar.gov.afip.dif.FEV1/` | Namespace de los mensajes y prefijo del header `SOAPAction` |

El servicio es ASMX (.NET): exige el header `SOAPAction` con `Namespace + operación` y elementos calificados. El cliente lo resuelve solo (`internal/soap.CallAction`).

## `Config` y `New(auth arca.TicketProvider, cfg Config) *Client`

| Campo | Default | Descripción |
|---|---|---|
| `Env` | `arca.Testing` | Ambiente |
| `CUIT` | — | CUIT emisora (la del certificado, o la representada). Va en `Auth.Cuit` de cada pedido |
| `Timeout` | 30 s | Plazo de cada llamada. La librería arma su propio cliente HTTP (TLS verificado, proxy del entorno): no acepta uno de afuera |
| `OnEvents` | `nil` | Recibe los `Events` que ARCA agrega a una respuesta correcta (avisos de mantenimiento, cambios normativos): `func(op string, events []Message)`. Si no se configura se descartan; con una respuesta de error van en `*Error.Events`. También se entregan cuando la consulta no tiene resultados (602). Desde la puerta única: `genarca.Config.OnEvents`. |

La dirección del servicio es **fija** y sale de `Env` (`URLTesting` o `URLProduction`): ningún campo, función ni variable de entorno la cambia, así un sistema que importa la librería no puede apuntarla a otro servidor. (`TestHook` es de uso interno de los tests de la librería; desde afuera del módulo solo puede quedar en `nil`.)

`auth` suele ser el `*wsaa.Client` (`g.Auth`). Pide el ticket del servicio `wsfe` en cada llamada autenticada; WSAA lo cachea.

**Reintentos.** Las consultas (`FEDummy`, `FEParamGet*`, `FECompUltimoAutorizado`, `FECompConsultar`, `FECompTotXRequest`) reintentan hasta dos veces ante un `*arca.TransportError` temporario (red, timeout, HTTP 5xx), con espera de 0,5 s y 1 s. `FECAESolicitar` **nunca** se reintenta: podría emitir dos veces; el adaptador `invoices` resuelve ese caso consultando el comprobante.

---

## Métodos

Todos reciben `context.Context`. Errores comunes a todos: de WSAA (`*wsaa.Error`), de transporte (`*arca.TransportError`: red, timeout, HTML de error), `*arca.Fault`, y `*Error` cuando ARCA responde con su array `Errors` (ver [Errores](#errores)).

### `FEDummy(ctx) (*DummyResult, error)`

Estado del servicio. No requiere autenticación. `DummyResult{AppServer, DbServer, AuthServer}`, `"OK"` si funcionan.

### `FECAESolicitar(ctx, req CAERequest) (*CAEResponse, error)`

Pide la autorización (CAE) de uno o más comprobantes del mismo tipo y punto de venta. Completa `FeCabReq.CantReg` si viene en 0 y falla sin llamar a ARCA si no hay comprobantes o si `CantReg` no coincide con la cantidad. El máximo por pedido lo da `FECompTotXRequest`.

- **Aprobado:** `resp.Approved()` es `true` y cada `FeDetResp[i]` trae `CAE` y `CAEFchVto`. Puede traer `Observaciones` informativas (ej. 10217, leyenda a imprimir cuando se le factura A a un monotributista).
- **Rechazado por comprobante:** `Resultado "R"` (o `"P"` si fue un lote con aprobados y rechazados), `CAE` vacío y los motivos en `FeDetResp[i].Observaciones` (ej. 10016 número no coincide con el próximo, 10030 CUIT no registrada). **No es error de Go**: la respuesta se devuelve para que quien llama decida.
- **Rechazado el pedido entero:** `*Error` con `Errors` (ej. 10002 cantidad de registros, 1005 punto de venta no empadronado, 600/601 token). Visto en homologación: un **número salteado** también viene así (`Errors` 10016), no como observación.

```go
res, err := c.FECAESolicitar(ctx, wsfe.CAERequest{
	FeCabReq: wsfe.CabRequest{PtoVta: 1, CbteTipo: 11}, // Factura C
	FeDetReq: []wsfe.DetRequest{{
		Concepto: 1, DocTipo: 99, DocNro: 0, CbteDesde: 8, CbteHasta: 8, CbteFch: wsfe.Date(time.Now()),
		ImpTotal: 1500, ImpNeto: 1500, MonId: "PES", MonCotiz: 1, CondicionIVAReceptorId: 5,
	}},
})
if err != nil { return err }
if !res.Approved() {
	for _, o := range res.FeDetResp[0].Observaciones { log.Println(o.Code, o.Msg) }
}
cae := res.FeDetResp[0].CAE
```

### `FECompUltimoAutorizado(ctx, ptoVta, cbteTipo int) (*UltimoAutorizado, error)`

Último número autorizado para ese punto de venta y tipo. `CbteNro` 0 si no se emitió ninguno; el próximo a emitir es `CbteNro + 1` (ARCA rechaza otro número, error 10016). Errores 11000–11002: punto de venta o tipo inválidos.

### `FECompConsultar(ctx, cbteTipo, ptoVta int, cbteNro int64) (*Comprobante, error)`

Datos de un comprobante ya emitido: los importes y el receptor con que se pidió, más `CodAutorizacion` (el CAE), `EmisionTipo` (`CAE`/`CAEA`), `FchVto` y `FchProceso`. Sirve para recuperar un CAE tras un timeout antes de reintentar.

- Si no existe: `*Error` con código **602** («No existen datos en nuestros registros»). `err.(*wsfe.Error).Has(602)`.
- `ErrNoData` si ARCA no devuelve ni datos ni error (no debería pasar).

### `FECompTotXRequest(ctx) (int, error)`

Cantidad máxima de comprobantes que admite un `FECAESolicitar` (`RegXReq`, hoy 250).

### `FEParamGetPtosVenta(ctx) ([]PtoVenta, error)`

Puntos de venta habilitados para web services: `Nro`, `EmisionTipo` (`CAE`/`CAEA`), `Bloqueado` (`S`/`N`), `FchBaja`. **Lista vacía sin error** si ARCA responde 602 «Sin resultados». En homologación suele venir vacía y aun así los comprobantes se autorizan con el punto de venta 1.

### Tablas de códigos: `FEParamGetTiposCbte`, `FEParamGetTiposConcepto`, `FEParamGetTiposDoc`, `FEParamGetTiposIva`, `FEParamGetTiposMonedas`, `FEParamGetTiposTributos`, `FEParamGetTiposOpcional`

`(ctx) ([]Param, error)`. Cada fila es `Param{Id, Desc, FchDesde, FchHasta}`; `Id` es texto porque las monedas usan letras (`PES`, `DOL`). `FchHasta` trae `"NULL"` si sigue vigente. Lista vacía si ARCA responde 602. `FEParamGetTiposOpcional` son los datos opcionales de regímenes especiales (`Opcionales` del comprobante: CBU, alias, bienes usados…).

### `FEParamGetTiposPaises(ctx) ([]Pais, error)` y `FEParamGetActividades(ctx) ([]ActividadTipo, error)`

Países (`Pais{Id, Desc}`, para receptores del exterior) y actividades económicas del emisor registradas en ARCA (`ActividadTipo{Id, Orden, Desc}`; `Orden` 1 es la principal), que se informan en `Actividades` cuando el régimen lo exige.

Valores vistos en homologación (2026-10-18):

| Tabla | Códigos |
|---|---|
| Tipos de comprobante | 1 Factura A · 2 ND A · 3 NC A · 6 Factura B · 7 ND B · 8 NC B · 11 Factura C · 12 ND C · 13 NC C (y recibos, FCE, bienes usados…) |
| Conceptos | 1 Productos · 2 Servicios · 3 Productos y Servicios |
| Documentos | 80 CUIT · 86 CUIL · 87 CDI · 96 DNI · 94 Pasaporte · 99 sin identificar (consumidor final) |
| **Alícuotas de IVA** | **3 = 0 % · 4 = 10,5 % · 5 = 21 % · 6 = 27 % · 8 = 5 % · 9 = 2,5 %** |
| Tributos | 1 Nacionales · 2 Provinciales · 3 Municipales · 4 Internos · 5 IIBB · 6 Percepción de IVA · 7 Percepción de IIBB · 8 Percepciones municipales · 9 Otras percepciones · 13 Percepción de IVA a no categorizado · 99 Otro |
| Monedas | `PES` Pesos Argentinos · `DOL` Dólar · … |
| Opcionales | 25 tipos (2 proyecto promovido, 91–99 bienes usados RG 3411, 2101 CBU, 2102 alias, 27 FCE…) |
| Países | 296 (200 Argentina, 203 Brasil, …) |
| Actividades | vacío en homologación para la CUIT de prueba (602); en producción trae las del emisor |
| `FECompTotXRequest` | 250 comprobantes por pedido |

### `FEParamGetCondicionIvaReceptor(ctx, claseCmp string) ([]CondicionIva, error)`

Condiciones frente al IVA del receptor (`CondicionIVAReceptorId`) y la clase de comprobante que admiten. `claseCmp`: `"A"`, `"ALEY"`, `"B"`, `"C"`, `"49"`, o `""` para todas las combinaciones. Cada fila: `CondicionIva{Id, Desc, CmpClase}`.

Confirmado en homologación: la tabla coincide con la de [customers.md](customers.md#category-condición-frente-al-iva) (1 RI → A/C; 4 Exento, 5 Consumidor Final, 7, 8, 9, 10, 15 → B/C; 6, 13, 16 monotributo → A/C). Ojo: en el listado de todas las clases ARCA trunca `Cmp_Clase` a 5 caracteres (Consumidor Final sale «C/49» en vez de «B/C/49»); consultar por clase da el dato completo.

### `FEParamGetCotizacion(ctx, monId string, fecha time.Time) (*Cotizacion, error)`

Cotización de la moneda (`"DOL"`…): `Cotizacion{MonId, MonCotiz, FchCotiz}`. Con `fecha` cero trae la última; si no, la de ese día. Errores 12000–12002: moneda o fecha inválidas.

---

## Tipos

### Importes y fechas

| Tipo / función | Qué hace |
|---|---|
| `Amount` (float64) | Importe. Se envía siempre con **2 decimales** (`1210000.00`): `encoding/xml` escribe los float64 grandes como `1.21e+06` y ARCA los rechaza. |
| `Rate` (float64) | Alícuota, porcentaje o cotización. Hasta 6 decimales, sin ceros de más (`1`, `5.2`, `10.5`). |
| `Date(t time.Time) string` | Fecha en formato ARCA `yyyymmdd`, con el día calendario de `t` tal como viene. Cero → `""`. |
| `ParseDate(s string) (time.Time, error)` | Lee `yyyymmdd` en hora argentina (`arca.ART`). `""` → fecha cero. |

Las fechas viajan como `string` en los structs (`CbteFch`, `CAEFchVto`, `FchServDesde`…); el adaptador las convierte.

### Pedido: `CAERequest`

```go
type CAERequest struct {
	FeCabReq CabRequest   // CantReg, PtoVta, CbteTipo
	FeDetReq []DetRequest // un FECAEDetRequest por comprobante
}
```

`DetRequest` tiene todos los campos del manual, en su orden; los opcionales se omiten si están vacíos:

| Campo | Tipo | Nota |
|---|---|---|
| `Concepto` | int | 1 Productos, 2 Servicios, 3 ambos |
| `DocTipo`, `DocNro` | int, int64 | Receptor. Clase A exige 80 (CUIT). 99 con `DocNro` 0 = consumidor final sin identificar |
| `CbteDesde`, `CbteHasta` | int64 | Iguales salvo lotes de clase B |
| `CbteFch` | string | `yyyymmdd`; vacío = hoy. Ventana ±5 días (productos) o ±10 (servicios) |
| `ImpTotal`, `ImpTotConc`, `ImpNeto`, `ImpOpEx`, `ImpTrib`, `ImpIVA` | `Amount` | `ImpTotal = ImpTotConc + ImpNeto + ImpOpEx + ImpTrib + ImpIVA`. En C: `ImpTotConc = ImpOpEx = ImpIVA = 0` |
| `FchServDesde`, `FchServHasta`, `FchVtoPago` | string | Las tres juntas si `Concepto` ≠ 1 |
| `MonId`, `MonCotiz` | string, `Rate` | `PES` y 1 para pesos |
| `CanMisMonExt` | string | `S` si se cancela en la misma moneda extranjera |
| `CondicionIVAReceptorId` | int | **Obligatorio desde el 01/12/2026** (RG 5616). `customers.Category.Code()` |
| `CbtesAsoc` | `CbtesAsoc` (`[]CbteAsoc{Tipo, PtoVta, Nro, Cuit, CbteFch}`) | Comprobante que ajusta una NC/ND |
| `Tributos` | `Tributos` (`[]Tributo{Id, Desc, BaseImp, Alic, Importe}`) | Solo si `ImpTrib` > 0 |
| `Iva` | `Iva` (`[]AlicIva{Id, BaseImp, Importe}`) | Una fila por alícuota. **No se manda en C** |
| `Opcionales`, `Compradores`, `PeriodoAsoc`, `Actividades` | — | Regímenes especiales |

`CbtesAsoc`, `Tributos`, `Iva`, `Opcionales`, `Compradores` y `Actividades` son tipos de lista propios (`wsfe.Iva{{Id: 5, BaseImp: 100, Importe: 21}}`): vacíos no se escriben, porque ARCA rechaza el contenedor vacío (ej. `<Iva/>` en una factura C, error 10071).

### Respuesta: `CAEResponse`

| Campo | Qué trae |
|---|---|
| `FeCabResp` | `CabResponse{Cuit, PtoVta, CbteTipo, FchProceso, CantReg, Resultado, Reproceso}`. `Resultado`: `A` aprobado, `R` rechazado, `P` parcial |
| `FeDetResp` | `[]DetResponse{Concepto, DocTipo, DocNro, CbteDesde, CbteHasta, CbteFch, Resultado, CAE, CAEFchVto, Observaciones}` |
| `Events` | Avisos de ARCA (`[]Message`) |
| `Approved() bool` | `FeCabResp.Resultado == "A"` |

### Otros

- `UltimoAutorizado{PtoVta, CbteTipo, CbteNro}`.
- `Comprobante`: embebe `DetRequest` (lo que se pidió) más `Resultado`, `CodAutorizacion`, `EmisionTipo`, `FchVto`, `FchProceso`, `Observaciones`, `PtoVta`, `CbteTipo`. `CondicionIVAReceptorId` se mapea si ARCA lo devuelve.
- `Auth{Token, Sign, Cuit}`: credenciales de cada pedido (las arma el cliente).
- `Message{Code, Msg}`: error, observación o evento.
- `Param`, `PtoVenta`, `CondicionIva`, `Cotizacion`, `DummyResult`: ver cada método.

Todos los tipos tienen tags JSON (los usa el banco de homologación para guardar las respuestas).

---

## Errores

| Error | Cuándo | Qué hacer |
|---|---|---|
| `*wsfe.Error{Op, Errors, Events}` | ARCA respondió con el array `Errors`: pedido rechazado entero, consulta sin datos o error de infraestructura | `Has(code)` para distinguir; `Transient()` (500/501/502: infraestructura, reintentar más tarde; con 502 el pedido no se procesó, con 500/501 no se sabe), `AuthFailure()` (600/601: ticket o CUIT representada), `NoData()` (602) |
| `ErrNoData` | La respuesta no trae datos ni errores | Reintentar la consulta |
| `*arca.Fault` | Fault SOAP (ej. XML inválido, `SOAPAction` desconocido) | Error de programación o de ARCA |
| `*arca.TransportError` | Sin respuesta SOAP: red, timeout, HTTP 5xx, página HTML de mantenimiento | `Temporary` dice si reintentar. Ver [arca.md](arca.md#errores) |
| `*wsaa.Error` | Ticket: `coe.notAuthorized` si `wsfe` no está autorizado para el certificado | Autorizar `wsfe` en WSASS / Administrador de Relaciones |

Un comprobante rechazado (`Resultado "R"`) **no** es error de Go: viene en `CAEResponse` con `Observaciones`.

Códigos de validación de `FECAESolicitar` que conviene conocer (manual §FECAESolicitar, validaciones excluyentes). Los más usados tienen constante en `wsfe` (`CodeNumberNotNext`, `CodeClassARequiresCUIT`, `CodeIvaNotAllowedInC`, `CodeTotalMismatch`, `CodeReceiverConditionRequired`, `CodeMonotaxCreditNote`…; infraestructura `CodeInternalError`, `CodeDatabaseError`, `CodeActiveTransaction`; credenciales `CodeInvalidToken`, `CodeCUITNotInToken`, `CodeNoData`):

| Código | Regla |
|---|---|
| 10013 | Clase A exige `DocTipo` 80 |
| 10015 | Clase B: con `DocTipo` 99 el `DocNro` es 0, y sobre el monto de la RG 4444 (hoy RG 5700: $10.000.000) hay que identificar al receptor |
| 10016 | `CbteDesde` debe ser el último autorizado + 1 |
| 10018 | Si `ImpIVA` = 0 en A/B, el array `Iva` solo puede traer la alícuota 3 (0 %) |
| 10022 / 10023 | Una fila por alícuota; `ImpIVA` = Σ importes (tolerancia 0,01 % o 0,01 × alícuotas) |
| 10024 | Sin `Tributos` si `ImpTrib` = 0 |
| 10040 | NC/ND asocia comprobantes de su misma clase |
| 10048 | `ImpTotal` = suma de los importes (en C, `ImpNeto + ImpTrib`) |
| 10069 | El receptor no puede ser el emisor |
| 10071 | En C no se informa el array `Iva` |
| 10197 / 10198 | NC/ND exige `CbtesAsoc` o `PeriodoAsoc`; una factura no lleva período |
| 10243 / 10246 | `CondicionIVAReceptorId` compatible con la clase / obligatorio |
| 10247 | CUIT receptora inactiva (salvo NC) |
