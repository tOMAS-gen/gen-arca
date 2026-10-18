# Comando `arca`

```sh
go install github.com/tOMAS-gen/gen-arca/cmd/arca@latest   # o: go install ./cmd/arca
```

Gestiona el certificado y consulta el padrón desde la terminal. Usa la librería y guarda todo en `.arca/<ambiente>/` (ver `cert.Dir` en [cert.md](cert.md#dir)).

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
arca cert init -cuit 20436823658 -org gen -cn genarca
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

Pide (o reutiliza) un ticket WSAA para cada servicio de padrón y muestra ✓/✗. Si algo falla, indica qué hacer.

## `arca padron [-servicio a4|constancia] [-rep CUIT] CUIT[,CUIT...]`

Consulta e imprime el resultado en JSON. `-rep` es la CUIT representada; por defecto, la del certificado. Con `constancia` se pueden pasar varias CUITs separadas por coma.

```sh
arca padron 20002307554
arca padron -servicio constancia 20002307554,20002460123
```

## `arca dummy [-servicio a4|constancia]`

Estado del servicio. No necesita certificado.
