# Camino de implementación

> Borrador: se reordena a medida que se define el proyecto. Qué es la librería y para qué: ver [README.md](README.md#de-qué-se-trata).

## Pendiente de definir

- [ ] Cómo se generan hoy las facturas (a explicar)
- [x] API del adaptador: una sola puerta `genarca.New`, en inglés de negocio, sin terminología de ARCA
- [x] Módulo 1 `Customers`: identificar al cliente (DNI/CUIT/CUIL → datos + situación fiscal). **Implementado** (casos dudosos → error con datos). Falta autorizar `ws_sr_padron_a13` en WSASS para la búsqueda por DNI.
- [x] Módulo 2 `Invoices`: datos y reglas que pide ARCA investigados → [docs/invoices.md](docs/invoices.md)
- [x] Módulo 2 `Invoices`: diseño de la API acordado → [docs/invoices.md](docs/invoices.md#diseño-del-uso-acordado-el-2026-10-18)
- [x] Módulo 2 `Invoices`: conector `wsfe` + adaptador `invoices` + comando `arca invoice`. **Implementado y verificado en homologación** (A, B, C, notas, `Cancel`).
- [x] Módulo `certificates`: CUIT + alias → clave privada + pedido (CSR) para el portal, sin disco; `Complete`, `Renew` y `genarca.Config{Certificate, PrivateKey}`. **Implementado y verificado en homologación** (`homologacion/certificates`). El portal sigue manual.
- [ ] Servicio HTTP para otros lenguajes: ¿sí o no?, ¿cuándo?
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

- [ ] Remoto en GitHub (`github.com/tOMAS-gen/gen-arca`) y primera versión `v0.1.0`
- [ ] Error SOAP público (`arca.Fault`): hoy está en `internal/soap` y los sistemas no pueden distinguirlo con `errors.As`
- [ ] Varios certificados/CUIT en un mismo proceso (un `wsaa.Client` por certificado), documentado
- [ ] `Store` de tickets compartible (interfaz ya existe) — ejemplo para base de datos, necesario si hay varias instancias del servicio HTTP

## Etapa 2 — Completar padrón

Mismo patrón que A4/Constancia: reutiliza `wsaa`, `internal/soap`, banco y docs.

- [ ] **A13** `ws_sr_padron_a13`: buscar CUIT por DNI (`getIdPersonaListByDocumento`) y datos de persona
- [ ] **A10** `ws_sr_padron_a10`: datos resumidos
- [ ] **A100** `ws_sr_padron_a100`: tablas de parámetros (provincias, actividades, impuestos…)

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
- [x] 3.8 Comando `arca invoice …` (issuer, next, preview, issue, get, cancel)

`wsfe` autorizado en WSASS para `genstock2` (2026-10-18). Manual: `docs-afip-original/pdf-md/fe__ayuda__documentos__wsfev1-RG-4291/`. Docs: [docs/wsfe.md](docs/wsfe.md)

## Etapa 4 — Servicio HTTP

Sobre la librería, sin lógica de ARCA propia.

- [ ] Definir: mismo repo (`cmd/arca-api`) o repo aparte
- [ ] Endpoints de padrón (A4, Constancia, A13, A10, A100)
- [ ] Endpoints de facturación (último número, emitir, consultar)
- [ ] Autenticación de la API, configuración por variables de entorno/secretos
- [ ] Store de tickets compartido, health check con vencimiento del certificado (`CertExpiry`)
- [ ] Docker
- [ ] Documentación de la API

## Etapa 5 — Producción (sin fecha)

- [ ] Certificado de producción autorizado a cada servicio (Administrador de Relaciones)
- [ ] Verificación en producción con `homologacion/ -prod` (consultas, sin emitir)
- [ ] Primera factura real controlada
- [ ] Alertas de vencimiento conectadas (`OnCertExpiring`)
