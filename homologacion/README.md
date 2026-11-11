# homologacion — banco de verificación

Sirve para **verificar que la librería funciona contra homologación de ARCA antes de pasar a producción**. Son programas Go que llaman a las funciones públicas de la librería con datos de prueba oficiales y guardan cada resultado en `history/` (ignorado por git): la entrada, la salida o el error, y el XML crudo.

Es parte del módulo de la librería (no un módulo aparte): así puede usar el acceso interno de tests (`internal/testhook`) para grabar el tráfico, descartar respuestas e interceptar pedidos, sin que la librería acepte un cliente HTTP de afuera. Ningún programa que importe la librería ve esos paquetes, y `go test ./...` desde la raíz corre también los tests del banco. Usa las mismas credenciales que el comando `arca` (`../.arca/<ambiente>`) y comparte su caché de tickets WSAA.

Se corre desde esta carpeta (`cd homologacion && go run ./all`) o desde la raíz del repo (`go run ./homologacion/all`); el historial queda siempre en `homologacion/history/`.

```sh
cd homologacion
go run ./all                     # todas las consultas: dummy, cert, certificates, a4, constancia, a13, customers, wsfe (muestra de CUITs). No emite
go run ./dummy                   # estado de los servicios (sin certificado)
go run ./cert                    # certificado local + ticket WSAA por servicio
go run ./certificates            # módulo certificates: pedido, renovación, validación y genarca.New en memoria (no usa el portal)
go run ./a4 20002460123          # padrón A4 para esas CUITs
go run ./constancia -set todas   # constancia: 30 CUITs de prueba + GetPersonaList
go run ./customers -set todas    # módulo Customers: condición frente al IVA de cada CUIT (y por DNI)
go run ./a13                     # padrón A13: GetPersonaV2 y búsqueda por DNI (requiere autorización)
go run ./wsfe [-pos 1]           # factura electrónica: estado, tablas de códigos, puntos de venta, último autorizado (no emite)
go run ./invoices [-issuer C|RI] # módulo Invoices: EMITE comprobantes de prueba: la matriz de casos (ver abajo), los rechazos esperados de ARCA y la recuperación tras perder la respuesta. Es el único que emite

go run ./hist                                  # qué hay guardado
go run ./hist a4.GetPersona/20002460123        # última respuesta + cambios vs la anterior
go run ./hist -raw a4.GetPersona/20002460123   # XML SOAP enviado y recibido
go test ./...                                  # tests del propio banco
```

Cada llamada muestra un estado y una comparación con la corrida anterior:
- `✓` ok · `✗` error · `-` omitido (sin certificado);
- `[nuevo]` · `[sin cambios]` · `[CAMBIÓ]`. La comparación no tiene en cuenta `metadata`.

Hay casos **negativos**: llamadas que deben fallar (un rechazo de ARCA, una validación de la librería). Se corren con `k.Expect` y son `✓` solo si pasó lo esperado; si la llamada sale bien o falla por otro motivo, son `✗`. El historial guarda qué se esperaba (`want`) y, si no se cumplió, por qué (`unmet`).

Si hubo errores, el programa termina con código 1.

`-set` elige los datos de prueba oficiales de homologación:
- `muestra`: 2 de cada tipo (default);
- `fisicas`, `cuiles`, `juridicas`: los 10 de cada tipo;
- `todas`: los 30.

La CUIT de prueba `20002307554` falla en homologación con `No es posible calcular el id AT`. Es un problema de los datos de ARCA (visto el 2026-10-18) y la muestra no la usa. Sigue incluida en `fisicas` y `todas` para detectar si ARCA lo corrige. Si va dentro de un `GetPersonaList`, hace fallar toda la lista.

`-pos` es el punto de venta para facturar (default 1) y `-issuer` la condición del emisor: `C` (monotributista, default: factura C) o `RI` (responsable inscripto: facturas A y B). Hace falta porque el padrón de homologación no tiene la CUIT real del certificado.

### Matriz de emisión (`invoices`)

`internal/scenario/invoices_cases.go` es una tabla: cada caso arma un comprobante (o anula/consulta uno emitido antes) y dice si debe emitir o fallar. Con `-issuer C` emite clase C y con `RI` clases A y B; los casos `Only` corren solo con ese emisor. Cubre: consumidor final sin identificar, con DNI, CUIT y CUIL; productos, servicios y ambos; dos alícuotas con descuentos; todas las alícuotas (0, 2,5, 5, 10,5, 21, 27); ítems exentos y no gravados; tributos de todos los tipos; factura A a responsable inscripto y a monotributista (observación 10217); notas de crédito y débito, parciales, por período (`RelatedPeriod`) y anulaciones con `Cancel` (también de servicios); `Get`; condiciones de receptor poco comunes (exploratorios); y los casos que la librería debe frenar sin llamar a ARCA (consumidor final sobre el monto de la RG 5700, factura A sin CUIT, fecha fuera de ventana o anterior al último comprobante, nota sin asociado, productos con fechas de servicio).

Después corren los **rechazos esperados de ARCA** con el conector `wsfe` directo (10016, 10013, 10071, 10048, 10246/10245, 602) y la **recuperación**: un transporte que descarta la respuesta de `FECAESolicitar` (la librería debe recuperar el CAE con `Recovered`), `Resolve` sobre ese comprobante, y un envío que nunca sale (`UnconfirmedError` con `Checked`).

Cosas de ARCA que condicionan el banco:
- **Fechas no decrecientes.** Por punto de venta y tipo, ARCA rechaza (10016) un comprobante con fecha anterior al último emitido. Por eso `fecha-ayer` es un caso negativo, y la factura con **fecha adelantada** solo corre con `-future`: después de ella, ese tipo no acepta fechas anteriores hasta ese día (usar otro `-pos` o esperar).
- Los CUIT **exentos** de prueba no están en el padrón de wsfe de homologación (10015): el caso `exento` espera ese rechazo.
- Cada corrida emite unos 20 (C) o 35 (RI) comprobantes de prueba en homologación.

`-prod` corre contra producción. En ese caso hay que pasar las CUITs por argumento. **`invoices` emite comprobantes reales**: en producción se omite salvo que se pase `-yes-emit`. `all` nunca emite.

## Historial

```
history/<testing|production>/<función>/<clave>/<fecha>.json
```

Cada archivo guarda: entrada, salida o error, duración y el tráfico SOAP. `token` y `sign` quedan ocultos en el pedido y en la respuesta (en cualquier capitalización, y escapados dentro del `loginCmsReturn`). Los errores también se guardan, así queda registro de caídas y rechazos.

## Agregar un escenario

1. Escribir una función en `internal/scenario` que llame a `k.Run(nombre, clave, entrada, fn)`. `fn` recibe un `*testhook.Hook`; hay que pasarlo en el `TestHook` de la `Config` para que se grabe el XML (no cambia la dirección de ARCA: solo envuelve el transporte de la librería). Para descartar respuestas o interceptar pedidos, `testhook.Wrap(hook, f)` (ver `recovery.go`). Para un caso que debe fallar, `k.Expect(nombre, clave, entrada, "qué se espera", check, fn)`, con `check func(out any, err error) error`. Si el escenario emite comprobantes, empezar con `if !k.RequireEmit(nombre) { return }`.
2. Crear un `main.go` en una carpeta nueva con `devkit.Main(scenario.MiEscenario)`, y agregar el escenario a `all/`.
