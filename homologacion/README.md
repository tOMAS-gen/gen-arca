# homologacion — banco de verificación

Sirve para **verificar que la librería funciona contra homologación de ARCA antes de pasar a producción**. Son programas Go que llaman a las funciones públicas de la librería con datos de prueba oficiales y guardan cada resultado en `history/` (ignorado por git): la entrada, la salida o el error, y el XML crudo.

Es un módulo Go aparte (`go.mod` con `replace` a `../`), así que no forma parte de la librería ni del `go test ./...` de la raíz. Usa las mismas credenciales que el comando `arca` (`../.arca/<ambiente>`) y comparte su caché de tickets WSAA.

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
go run ./invoices [-issuer C|RI] # módulo Invoices: EMITE comprobantes de prueba (factura, Get, Cancel, servicios; con RI también A y NC parcial). Es el único que emite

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

`-prod` corre contra producción. En ese caso hay que pasar las CUITs por argumento. **`invoices` emite comprobantes reales**: en producción se omite salvo que se pase `-yes-emit`. `all` nunca emite.

## Historial

```
history/<testing|production>/<función>/<clave>/<fecha>.json
```

Cada archivo guarda: entrada, salida o error, duración y el tráfico SOAP. `token` y `sign` quedan ocultos en el pedido y en la respuesta (en cualquier capitalización, y escapados dentro del `loginCmsReturn`). Los errores también se guardan, así queda registro de caídas y rechazos.

## Agregar un escenario

1. Escribir una función en `internal/scenario` que llame a `k.Run(nombre, clave, entrada, fn)`. `fn` recibe un `*http.Client`; hay que pasarlo en `Config.HTTPClient` para que se grabe el XML. Para un caso que debe fallar, `k.Expect(nombre, clave, entrada, "qué se espera", check, fn)`, con `check func(out any, err error) error`. Si el escenario emite comprobantes, empezar con `if !k.RequireEmit(nombre) { return }`.
2. Crear un `main.go` en una carpeta nueva con `devkit.Main(scenario.MiEscenario)`, y agregar el escenario a `all/`.
