# gen-arca

Librería Go para consumir los Web Services SOAP de **ARCA** (ex AFIP): certificado, autenticación (WSAA) y consulta de padrón.

```sh
go get github.com/tOMAS-gen/gen-arca
```

| Paquete | Para qué | Documentación |
|---|---|---|
| `arca` | Tipos comunes: ambiente, CUIT, ticket, fechas | [docs/arca.md](docs/arca.md) |
| `cert` | Certificado: clave, pedido (CSR), importación, **fecha de validez** | [docs/cert.md](docs/cert.md) |
| `wsaa` | Ticket de acceso con caché y **aviso de vencimiento** | [docs/wsaa.md](docs/wsaa.md) |
| `padron/a4` | Padrón Alcance 4 (`ws_sr_padron_a4`): datos completos | [docs/padron-a4.md](docs/padron-a4.md) |
| `padron/constancia` | Constancia de Inscripción (`ws_sr_constancia_inscripcion`), hasta 250 CUITs | [docs/padron-constancia.md](docs/padron-constancia.md) |
| `cmd/arca` | Comando de terminal | [docs/cli.md](docs/cli.md) |

## 1. Certificado

ARCA pide un certificado X.509 por ambiente: **homologación** (pruebas) y **producción**. La parte del portal es manual porque requiere clave fiscal. Lo demás lo hace el comando `arca`:

```sh
go install ./cmd/arca
arca cert init -cuit 20436823658 -org gen -cn genarca   # clave + pedido + pasos del portal
#   → en el portal: pegar el pedido, copiar el certificado, autorizar los servicios
arca cert import                                        # pegar el certificado
arca cert check                                         # ✓ por servicio autorizado
arca cert status                                        # vencimiento
```

Con un certificado que ya existe (sacado con openssl): `arca cert import -key clave.key cert.crt`.
Producción: lo mismo con `arca -prod ...`. Todo queda en `.arca/testing` y `.arca/production`, ignorados por git.

## 2. Uso en código

```go
d := cert.Dir(".arca/testing")
creds, err := d.Load()
cfg, err := d.WSAAConfig(arca.Testing) // certificado + clave + caché de tickets
cfg.OnCertExpiring = func(e wsaa.CertExpiry) {
	log.Printf("certificado ARCA vence el %s (%d días)", e.NotAfter.Format(time.DateOnly), e.DaysLeft)
}
auth, err := wsaa.New(cfg)

a := a4.New(auth, a4.Config{Env: arca.Testing, CUITRepresentada: creds.Info.CUIT})
r, err := a.GetPersona(ctx, 20002460123)
fmt.Println(r.Persona.Nombre, r.Persona.Apellido)

c := constancia.New(auth, constancia.Config{Env: arca.Testing, CUITRepresentada: creds.Info.CUIT})
lista, err := c.GetPersonaList(ctx, []int64{20002460123, 20188192514})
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

1. Desarrollar y probar en **homologación**: `Env: arca.Testing` y credenciales en `.arca/testing`.
2. Verificar con el banco [`homologacion/`](homologacion/README.md): `cd homologacion && go run ./all`.
3. Producción: sacar el certificado de producción y usar `Env: arca.Production` con `.arca/production`. El código no cambia.

## Tests

```sh
go test ./...                       # unitarios (sin red)
go test -tags integration .         # contra homologación (usa .arca/testing)
cd homologacion && go run ./all     # banco de verificación con historial
```

## Convención

Cada función nueva de la librería se documenta en `docs/<paquete>.md`: qué hace, parámetros, qué devuelve, errores y un ejemplo. Si cambia el flujo general, también se actualiza este README.

Documentación oficial de ARCA de referencia: `docs-afip-original/` (tag `afip-ws-2026-10-17`).
