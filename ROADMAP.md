# Camino de implementación

> Borrador: se reordena a medida que se define el proyecto. Qué es la librería y para qué: ver [README.md](README.md#de-qué-se-trata).

## Pendiente de definir

- [ ] Cómo se generan hoy las facturas (a explicar)
- [x] API del adaptador: una sola puerta `genarca.New`, en inglés de negocio, sin terminología de ARCA
- [x] Módulo 1 `Customers`: identificar al cliente (DNI/CUIT/CUIL → datos + situación fiscal). **Implementado** (casos dudosos → error con datos). Falta autorizar `ws_sr_padron_a13` en WSASS para la búsqueda por DNI.
- [x] Módulo 2 `Invoices`: datos y reglas que pide ARCA investigados → [docs/invoices.md](docs/invoices.md)
- [x] Módulo 2 `Invoices`: diseño de la API acordado → [docs/invoices.md](docs/invoices.md)
- [x] Módulo 2 `Invoices`: conector `wsfe` + adaptador `invoices` + comando `arca invoice`. **Implementado y verificado en homologación** (A, B, C, notas, `Cancel`).
- [x] Módulo `certificates`: CUIT + alias → clave privada + pedido (CSR) para el portal, sin disco; `Complete`, `Renew` y `genarca.Config{Certificate, PrivateKey}`. **Implementado y verificado en homologación** (`homologacion/certificates`). El portal sigue manual.
- [x] Servicio HTTP para otros lenguajes: **no**. gen-arca es una librería y nunca un servidor: trae las formas de hablar con ARCA y cada sistema que la importa arma su propia comunicación (decisión del dueño, 11-11-2026). La antigua «Etapa 4 — Servicio HTTP» se descartó.
- [x] Auditoría y «listo para producción» (2026-10-20): errores públicos, WSAA con store compartible, wsfe completo para CAE, emisión sin duplicados con recuperación, matriz de homologación. Ver Etapa 3b.
- [ ] Producción: sin fecha. Todo se desarrolla y valida primero en homologación.

## Regla de cada etapa (definición de terminado)

Cada servicio o función nueva queda terminada cuando tiene:

1. Código en su paquete, siguiendo la fuente oficial en `docs-afip-original/`.
2. Tests unitarios con respuestas de ejemplo del manual (`testdata/`).
3. Escenario en `homologacion/` y corrida real en ✓.
4. Documentación en `docs/<paquete>.md` (+ README si cambia el flujo).
5. Commit.

No se pasa a la etapa siguiente con la anterior a medias.

---

## Etapa 0 — Base ✅

- [x] Documentación oficial de ARCA → `docs-afip-original/` (tag `afip-ws-2026-10-17`)
- [x] `cert`: clave, CSR, importación, fecha de validez
- [x] `wsaa`: ticket con caché, aviso de vencimiento
- [x] `padron/a4` y `padron/constancia`, verificados en homologación (29/30 CUIT de prueba)
- [x] CLI `arca`, banco `homologacion/`, `docs/`

## Etapa 1 — Base lista para varios sistemas

Antes de sumar servicios, dejar la base usable desde otros proyectos.

- [x] Remoto en GitHub (`github.com/tOMAS-gen/gen-arca`) y primera versión `v0.1.0`
- [x] Error SOAP público (`arca.Fault`) y de transporte (`arca.TransportError`), con reintentos en las consultas
- [x] Varios certificados/CUIT en un mismo proceso: `wsaa.Key` por certificado/ambiente/servicio, `genarca.Config.CUIT` (representada); documentado en `docs/genarca.md`
- [x] `Store` de tickets compartible: clave compuesta, `Locker` opcional, `wsaa/storetest` (contrato), ejemplo `database/sql` en `docs/wsaa.md`

## Etapa 2 — Completar padrón

Mismo patrón que A4/Constancia: reutiliza `wsaa`, `internal/soap`, banco y docs.

- [x] **A13** `ws_sr_padron_a13`: buscar CUIT por DNI (`getIdPersonaListByDocumento`) y datos de persona (`padron/a13`, `customers.ByDNI`)
- [x] Padrón cerrado con **A4** y **A13** (más Constancia): alcanzan para el padrón inteligente (decisión del dueño, 03-12-2026). A10 y A100 pasan a [Futuro](#futuro).

Manuales: `docs-afip-original/pdf-md/ws-padron-a13__…`, `ws_sr_padron_a10__…`, `ws_sr_padron_a100__…`

## Etapa 3 — Factura electrónica (wsfe)

La más grande. Se divide en pasos que se pueden commitear por separado.

- [x] 3.1 Cliente base + `FEDummy` + parámetros (`FEParamGetTiposCbte`, `TiposDoc`, `TiposIva`, `PtosVenta`, `Monedas`, `Cotizacion`, `CondicionIvaReceptor`) — verificado en homologación
- [x] 3.2 `FECompUltimoAutorizado` (próximo número de comprobante) — verificado en homologación
- [x] 3.3 `FECAESolicitar` — conector y emisión real desde `invoices` (A, B, C, notas; IVA, tributos, comprobantes asociados)
- [x] 3.4 `FECompConsultar` — conector e `invoices.Get`
- [x] 3.5 Observaciones y errores de ARCA tipados (`*wsfe.Error`, `*invoices.RejectedError`, `Issued.Notes`)
- [x] 3.6 Validaciones locales antes de enviar (`*invoices.ValidationError`: totales, alícuotas, fechas, receptor, notas)
- [x] 3.7 Adaptador `invoices`: cálculo exacto con redondeo half-even, clase por emisor y cliente, `Issuer`, `Preview`, `Issue`, `Cancel`, `Get`, `NextNumber` — verificado en homologación (`homologacion/invoices`)
- [x] 3.8 Comando `arca invoice …` (issuer, next, preview, issue, get, cancel, resolve)
- [x] 3.9 Tablas restantes de parámetros: `FECompTotXRequest`, `FEParamGetTiposOpcional`, `FEParamGetTiposPaises`, `FEParamGetActividades` — verificado en homologación. CAEA queda fuera (contingencia).

`wsfe` autorizado en WSASS para `genstock2` (2026-10-18). Manual: `docs-afip-original/pdf-md/fe__ayuda__documentos__wsfev1-RG-4291/`. Docs: [docs/wsfe.md](docs/wsfe.md)

## Etapa 3b — Listo para producción ✅ (2026-10-20)

Auditoría del conector y del adaptador, y lo que faltaba para operar en producción:

- [x] `wsaa`: tickets por certificado, ambiente y servicio; lock por servicio; `OnCertExpiring` fuera del lock; `coe.alreadyAuthenticated` sin martillar (`RetryAt`); TRA en hora argentina; `New` valida el ambiente del certificado
- [x] `genarca.New` exige `TicketStore` persistente en producción con credenciales en memoria
- [x] `invoices`: numeración serializada, reenvío único ante 10016 (en `Errors` y en observaciones) y 502, recuperación con plazo propio tras perder la respuesta, `*UnconfirmedError` + `Resolve`, fechas en hora argentina, fechas no decrecientes, `Cancel` validado, `RelatedPeriod`
- [x] `customers`/padrón: «no existe» lo reconoce cada conector; `Find` por DNI no descarta resultados parciales; `CUITRepresentada` obligatoria
- [x] Banco de homologación: `all` no emite; casos negativos (`Expect`); `-yes-emit` en producción; token oculto; matriz completa de emisión (C y RI), rechazos esperados y recuperación; `-future`
- [x] CLI: confirmación en producción (`-yes`), `invoice resolve`
- [x] Docs por paquete, tabla única de errores en `docs/arca.md`, checklist «Antes de la primera factura real» en el README
- [x] Revisión final independiente y cierre de todos sus hallazgos (crítico, importantes y menores): ticket de WSAA que no se pierde, `Retry` sin duplicados, lock de `FileStore` seguro, numeración con plazo, Fault de servidor recuperable, `OnEvents` en la puerta, windows-1252/latin9, 408/425

## Etapa 4 — v0.2.0: para el primer sistema que la importa ✅ (2026-11-11)

Lo que pidió ese sistema, agregado como capacidad general:

- [x] Go 1.25.0 en `go.mod` (la que usa ese sistema)
- [x] Tests portables a Windows: la aserción de permisos 0600 se saltea solo donde el sistema no la informa
- [x] **Direcciones de ARCA fijas**: fuera los campos `URL` de todas las `Config`; las direcciones salen del ambiente y ningún programa que importe la librería las puede cambiar (los tests usan `internal/testhook`, que desde afuera no se puede importar)
- [x] **Sin cliente HTTP de afuera**: fuera `HTTPClient`; la librería arma su único cliente (TLS verificado, proxy del entorno) y solo acepta `Timeout`. El banco `homologacion/` pasa a ser parte del módulo
- [x] **Elegir la clase**: `Invoice.Class`, `Customer.AsFinalConsumer()` («B como consumidor final») y `Invoices.Options`; notas con la clase de `Related`; `Cancel` de esa B sin rechazo 10243
- [x] Totales de un sistema que redondea cada línea: probado que pasar cada renglón como 1 × su total redondeado da los mismos totales (receta en [docs/invoices.md](docs/invoices.md#si-el-sistema-ya-redondea-cada-línea)); no hizo falta aceptar totales ya calculados
- [x] Puntos de venta con fecha de baja y CAEA (`Usable`, `Reason`), validados antes de emitir; `RefreshIssuer` para releerlos sin esperar la hora
- [x] `Customers.Establishments`: locales y establecimientos del padrón A4
- [x] QR del comprobante (RG 4892): `Issued.QR()`, sin red; especificación oficial en `docs-afip-original/`

**Pendiente de certificado** (la v0.2.0 se publica igual, por decisión del dueño; si una corrida falla, sale una `v0.2.x`). Comandos desde la raíz del repo:

| Qué falta correr | Comando | Ambiente |
|---|---|---|
| Recuperación con la respuesta descartada, y que el historial se siga grabando por `TestHook` | `go run ./homologacion/invoices -issuer C` y `go run ./homologacion/hist -raw invoices.Issue/C-1-recuperacion` | homologación |
| B a RI y a monotributista «como consumidor final», rechazo 10243 de una B con condición 1, y `Cancel` de esa B | `go run ./homologacion/invoices -issuer RI` (casos `b-ri-como-cf`, `b-mono-como-cf`, `cancel-b-ri-como-cf`, `wsfe.FECAESolicitar …-10243-b-a-ri-con-condicion-1`) | homologación |
| Puntos de venta con fecha de baja y CAEA, en un listado real | `go run ./homologacion/all -prod <CUIT>` (solo consulta) y `arca -prod invoice issuer` | producción, solo consulta |
| Establecimientos de la CUIT real y texto exacto del tipo (`LOCALES Y ESTABLECIMIENTOS`) | `go run ./homologacion/customers -prod <CUIT>` (solo consulta) | producción, solo consulta |
| QR de un comprobante emitido, abierto en la página de ARCA (¿valida comprobantes de homologación?) | `go run ./homologacion/invoices`, `go run ./homologacion/hist invoices.QR/C-1-cf-productos` y abrir la dirección de `text` | homologación (o producción) |
| Conexión real con el cliente propio (TLS verificado): los `Dummy`, que no piden certificado | `go run ./cmd/arca dummy` y `go run ./homologacion/dummy` | homologación |

## Etapa 5 — Producción (sin fecha)

Checklist completo en el README («Antes de la primera factura real»).

- [ ] Certificado de producción autorizado a cada servicio (Administrador de Relaciones): `arca -prod cert check`
- [ ] Verificación en producción con `homologacion/ -prod <CUIT>` (consultas, sin emitir)
- [ ] `TicketStore` persistente y compartido en el sistema que use la librería
- [ ] Primera factura real controlada (`arca -prod invoice issue` + `cancel`)
- [ ] Alertas de vencimiento conectadas (`OnCertExpiring`)

## Futuro

Fuera del alcance actual; se retoma solo si un caso real lo pide. Manuales en `docs-afip-original/pdf-md/`.

- [ ] **A10** `ws_sr_padron_a10`: datos resumidos (alternativa si A4/Constancia no responden)
- [ ] **A100** `ws_sr_padron_a100`: tablas de parámetros (provincias, actividades, impuestos…)
