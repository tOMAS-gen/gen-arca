# Comando `arca`

```sh
go install github.com/tOMAS-gen/gen-arca/cmd/arca@latest   # o: go install ./cmd/arca
```

Gestiona el certificado, consulta el padrón y factura desde la terminal. Usa la librería y guarda todo en `.arca/<ambiente>/` (ver `cert.Dir` en [cert.md](cert.md#dir)).

## Flags generales (van antes del comando)

| Flag | Default | Descripción |
|---|---|---|
| `-prod` | homologación | Opera contra producción (`.arca/production`) |
| `-dir` | `.arca` | Carpeta base de credenciales |

## `arca cert init`

Genera la clave (si no existe) y el pedido de certificado. Imprime el pedido para pegar y los pasos del portal.

| Flag | Descripción |
|---|---|
| `-cuit` | CUIT dueña del certificado |
| `-org` | Organización |
| `-cn` | Alias: solo letras y números. Default `genarca`. |

Sin flags, y si ya hay un certificado, **renueva**: reutiliza la clave y los datos.

```sh
arca cert init -cuit 20111111112 -org gen -cn genarca
```

## `arca cert import [-key CLAVE] [ARCHIVO]`

Importa el certificado del portal. Sin archivo, se pega en la terminal: lee hasta `-----END CERTIFICATE-----`.

- Rechaza un certificado de otro ambiente (ej. uno de producción sin `-prod`).
- `-key` instala una clave existente: sirve para certificados sacados antes con `openssl`.

```sh
arca cert import
arca -prod cert import -key MiClavePrivada.key MiCertificado.crt
```

## `arca cert status`

Estado (`sin credenciales` / `pendiente de certificado` / `listo` / `vencido`) y vencimiento. Avisa si faltan menos de 30 días.

## `arca cert check`

Pide (o reutiliza) un ticket WSAA para cada servicio que usa la librería (padrón A4, Constancia, A13 y factura electrónica `wsfe`) y muestra ✓/✗. Si algo falla, indica qué hacer.

## `arca customer DNI|CUIT|CUIL`

Identifica al cliente con el módulo `Customers` e imprime el `Customer` en JSON. Si la condición frente al IVA es dudosa, imprime igual los datos obtenidos, lista los motivos y sale con código 1. Con un DNI que tiene varias claves imprime todas.

```sh
arca customer 20-00246012-3
arca customer 11709676      # requiere ws_sr_padron_a13 autorizado
```

## `arca invoice [-issuer C|RI] <subcomando>`

Facturación con el módulo `Invoices` ([invoices.md](invoices.md)). `-issuer` fija la condición del emisor: `C` (monotributista, factura C), `RI` (responsable inscripto, A y B), `exento`, o el nombre de una `customers.Category`. Sin `-issuer` la consulta al padrón con la CUIT del certificado; **en homologación hay que indicarlo** (el padrón de prueba no tiene la CUIT real).

| Subcomando | Qué hace |
|---|---|
| `issuer` | Emisor: condición, clases que puede emitir y puntos de venta (JSON), con el estado de cada uno: `closed`/`closedOn` (dado de baja), `usable` y `reason` (por qué no sirve: bloqueado, dado de baja, de CAEA) |
| `next -pos N -class A\|B\|C [-kind invoice\|credit\|debit]` | Próximo número a emitir |
| `options CLIENTE.json` | Clases que se le pueden emitir al cliente, en orden (la primera es la de la norma), con el `customer` listo para cada una: por ejemplo A y «B como consumidor final» para un responsable inscripto (JSON). `CLIENTE.json` es un `customers.Customer`, el que imprime `arca customer` |
| `preview ARCHIVO.json` | Calcula y valida el comprobante sin emitir: clase, subtotal, IVA por alícuota, total, avisos |
| `[-yes] issue ARCHIVO.json` | **Emite** y devuelve el CAE, vencimiento, número y observaciones. En producción muestra clase y total y pide escribir `si` (o `sí`); `-yes` lo saltea (scripts). Con el comprobante por la entrada estándar (`-`), en producción hace falta `-yes` |
| `get -pos N -class A\|B\|C [-kind …] NUMERO` | Comprobante emitido (CAE, totales, receptor) |
| `[-yes] cancel -pos N -class A\|B\|C [-kind invoice\|debit] NUMERO` | Nota de crédito espejo del comprobante. En producción pide confirmación salvo `-yes` |
| `[-yes] retry ARCHIVO.json COMPROBANTE.json` | Reemite una emisión sin confirmar con el **mismo número**: si el original entró tarde lo devuelve, si no emite. Es la única forma segura de reemitir |
| `qr EMITIDO.json` | Datos y texto del QR (RG 4892) de un comprobante emitido, a partir del JSON que imprimió `issue`, `get`, `cancel`, `resolve` o `retry`. No llama a ARCA ni pide certificado (sirve para reimprimir) |
| `resolve ARCHIVO.json` | Averigua qué pasó con una emisión que `issue` no pudo confirmar: el archivo es el JSON que imprimió (`ref`, `customer`, `total`, `concept`). Devuelve el comprobante si ARCA lo autorizó, el rechazo si lo rechazó, o «no encontrado» (para reemitir, usar `retry`) |

El archivo es un `invoices.Invoice` en JSON (`-` lee la entrada estándar). El cliente es un `customers.Customer`: se puede pegar lo que imprime `arca customer`, o armar un consumidor final:

```json
{
  "pointOfSale": 1,
  "customer": {"name": "Consumidor Final", "kind": "person", "taxId": {"type": "NONE", "number": 0}, "tax": {"category": "FinalConsumer", "active": true}},
  "pricesIncludeVAT": true,
  "items": [
    {"description": "Mouse", "quantity": 2, "unitPrice": 12100, "vat": 21},
    {"description": "Cable", "quantity": 3, "unitPrice": 1050, "vat": 10.5, "discount": 10}
  ],
  "discount": 5,
  "expectedTotal": 25683.25
}
```

Campos opcionales: `class` (`A`, `B`, `C`: vacía elige la de la norma; para «B como consumidor final», `class: "B"` y en `customer.tax.category` `FinalConsumer`, ver `options`), `kind` (`invoice`, `creditNote`, `debitNote`), `concept` (`products`, `services`, `both`), `service` (`from`, `to`, `dueDate`), `taxes`, `date`, `related` (`class`, `kind`, `pointOfSale`, `number`), `relatedPeriod` (`from`, `to`). Los campos desconocidos son error.

```sh
arca invoice -issuer C issuer
arca invoice -issuer RI options cliente.json      # A y B como consumidor final para un RI
arca invoice -issuer C next -pos 1 -class C
arca invoice -issuer C preview factura.json
arca invoice -issuer C issue factura.json          # → CAE
arca invoice -issuer C get -pos 1 -class C 1
arca invoice -issuer C cancel -pos 1 -class C 1    # → nota de crédito C
```

Si el comprobante no pasa las validaciones, imprime los motivos y sale con código 1 sin llamar a ARCA. Si ARCA lo rechaza, imprime el JSON con los errores y observaciones y sale con código 1. Si se envió y no llegó la respuesta (ver [invoices.md](invoices.md#reintentos-y-recuperación)), imprime el JSON de la emisión sin confirmar y sale con código 1: guardarlo, averiguar con `arca invoice resolve ARCHIVO.json` y reemitir solo con `arca invoice retry ARCHIVO.json COMPROBANTE.json`. Volver a usar `issue` puede duplicar.

```sh
arca -prod invoice issue factura.json          # muestra «Vas a emitir Factura B por un total de …» y pide «si»
arca -prod invoice -yes issue factura.json     # sin preguntar (scripts)
arca -prod invoice resolve sin-confirmar.json               # tras un timeout: qué pasó
arca -prod invoice retry sin-confirmar.json factura.json    # reemitir sin duplicar
```

## `arca padron [-servicio a4|constancia] [-rep CUIT] CUIT[,CUIT...]`

Consulta e imprime el resultado en JSON. `-rep` es la CUIT representada; por defecto, la del certificado. Con `constancia` se pueden pasar varias CUITs separadas por coma.

```sh
arca padron 20002460123
arca padron -servicio constancia 20002460123,20188192514
```

## `arca dummy [-servicio a4|constancia|wsfe]`

Estado del servicio. No necesita certificado.
