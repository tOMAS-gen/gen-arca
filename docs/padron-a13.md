# Paquete `padron/a13`

```go
import "github.com/tOMAS-gen/gen-arca/padron/a13"
```

Consulta a **Padrón Alcance 13** (`ws_sr_padron_a13`): datos personales y domicilios, y **búsqueda de CUIT/CUIL a partir de un número de documento**. No trae información impositiva.

| Constante | Valor |
|---|---|
| `Service` | `"ws_sr_padron_a13"` |
| `URLTesting` | `https://awshomo.afip.gov.ar/sr-padron/webservices/personaServiceA13` |
| `URLProduction` | `https://aws.afip.gov.ar/sr-padron/webservices/personaServiceA13` |

## `Config` y `New(auth, cfg) *Client`

Igual que en [padron-a4.md](padron-a4.md#config): `Env`, `CUITRepresentada`, `HTTPClient`. La dirección es fija y sale de `Env`.

## `(*Client) GetIDsByDocument(ctx, documento int64) (*IDListReturn, error)`

Devuelve las claves (CUIT/CUIL) asociadas a un número de documento en `IDPersona []int64`. Un mismo documento puede tener más de una.

```go
r, err := c.GetIDsByDocument(ctx, 11709676)
for _, id := range r.IDPersona { fmt.Println(id) } // 23117096769, 27117096764
```

**Errores:** documento ≤ 0, falla de WSAA o SOAP Fault.

## `(*Client) GetPersona(ctx, idPersona int64) (*PersonaReturn, error)`

Datos de la persona. Si la clave está inactiva ARCA responde con error.

## `(*Client) GetPersonaV2(ctx, idPersona int64) (*PersonaReturn, error)`

Igual que `GetPersona`, pero devuelve también personas con clave inactiva.

## `(*Client) Dummy(ctx) (*DummyResult, error)`

Estado del servicio, sin autenticación.

## Respuesta

`PersonaReturn{Metadata, Persona *Persona}`.

| Grupo | Campos de `Persona` |
|---|---|
| Identidad | `IDPersona`, `TipoPersona`, `TipoClave`, `EstadoClave`, `Nombre`, `Apellido`, `RazonSocial`, `TipoDocumento`, `NumeroDocumento` |
| Fechas | `FechaInscripcion`, `FechaContratoSocial`, `FechaFallecimiento`, `FechaNacimiento` |
| Otros | `MesCierre`, `FormaJuridica`, `IDActividadPrincipal`, `DescripcionActividadPrincipal`, `PeriodoActividadPrincipal`, `ClavesInactivasAsociadas` |
| Listas | `Domicilios` |

`Domicilio`: `TipoDomicilio`, `Direccion`, `Calle`, `Numero`, `Localidad`, `CodPostal`/`CodigoPostal`, `IDProvincia`, `DescripcionProvincia`, `EstadoDomicilio`, `TipoDatoAdicional`, `DatoAdicional`. El manual documenta `codPostal` pero los ejemplos traen `codigoPostal`; `PostalCode()` devuelve el que venga.

## `IsNotFound(err error) bool`

Reconoce el `*arca.Fault` con que el servicio responde una clave o documento inexistente («No existe persona con ese Id», «… es inexistente»). Cualquier otro Fault (ej. «No es posible calcular el id AT») no lo es.
