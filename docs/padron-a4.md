# Paquete `padron/a4`

```go
import "github.com/tOMAS-gen/gen-arca/padron/a4"
```

Consulta a **Padrón Alcance 4** (`ws_sr_padron_a4`). Es el más completo: datos personales, domicilios, impuestos, categorías, regímenes, relaciones, actividades, teléfonos y emails.

| Constante | Valor |
|---|---|
| `Service` | `"ws_sr_padron_a4"`: ID a autorizar en el portal y a pedir en WSAA |
| `URLTesting` | `https://awshomo.afip.gov.ar/sr-padron/webservices/personaServiceA4` |
| `URLProduction` | `https://aws.afip.gov.ar/sr-padron/webservices/personaServiceA4` |

---

## `Config`

| Campo | Descripción |
|---|---|
| `Env` | Ambiente: elige la dirección del servicio, que es fija |
| `CUITRepresentada` | **Obligatoria.** CUIT en nombre de la que se consulta: la del certificado (`cert.Info.CUIT`) o una representada por delegación. Sin ella (o inválida) las consultas fallan antes de llamar a ARCA. |
| `Timeout` | Plazo de cada llamada; 0 = 30 s. La librería arma su propio cliente HTTP (TLS verificado, proxy del entorno): no acepta uno de afuera |


La dirección del servicio es **fija** y sale de `Env` (`URLTesting` o `URLProduction`): ningún campo, función ni variable de entorno la cambia, así un sistema que importa la librería no puede apuntarla a otro servidor. (`TestHook` es de uso interno de los tests de la librería; desde afuera del módulo solo puede quedar en `nil`.)

Todas las consultas reintentan hasta dos veces ante un `*arca.TransportError` temporario (red, timeout, HTTP 5xx); ver [arca.md](arca.md#errores).

## `New(auth arca.TicketProvider, cfg Config) *Client`

Crea el cliente. `auth` suele ser un `*wsaa.Client`. Puede ser `nil` si solo se usa `Dummy`.

```go
creds, _ := cert.Dir(".arca/testing").Load()
c := a4.New(auth, a4.Config{Env: arca.Testing, CUITRepresentada: creds.Info.CUIT})
```

---

## `(*Client) GetPersona(ctx, idPersona int64) (*PersonaReturn, error)`

Datos de la persona con CUIT/CUIL `idPersona`.

**Errores:**
- CUIT inválida: se detecta antes de llamar;
- error de WSAA al obtener el ticket;
- SOAP Fault de ARCA (ej. `No existe persona con ese Id`): el texto viene en `err.Error()`.

```go
r, err := c.GetPersona(ctx, 20002460123)
if err != nil { return err }
p := r.Persona
fmt.Println(p.Nombre, p.Apellido, p.TipoPersona)
for _, d := range p.Domicilios {
	fmt.Println(d.TipoDomicilio, d.Direccion, d.Localidad)
}
```

## `(*Client) Dummy(ctx) (*DummyResult, error)`

Estado del servicio, sin autenticación. `AppServer`, `AuthServer` y `DBServer` valen `"OK"` si funciona.

```go
r, err := a4.New(nil, a4.Config{}).Dummy(ctx)
```

---

## Respuesta

`PersonaReturn{Metadata, Persona *Persona}`. `Metadata` trae `FechaHora` y `Servidor`.

### `Persona`

| Grupo | Campos |
|---|---|
| Identidad | `IDPersona`, `TipoPersona` (FISICA/JURIDICA), `TipoClave` (CUIT/CUIL/CDI), `EstadoClave` |
| Persona física | `Nombre`, `Apellido`, `TipoDocumento`, `NumeroDocumento`, `Sexo`, `FechaNacimiento`, `FechaFallecimiento`, `FechaJubilado`, `LeyJubilacion`, `TipoResidencia`, `FechaVencimientoMigracion` |
| Persona jurídica | `RazonSocial`, `FormaJuridica`, `FechaContratoSocial`, `MesCierre`, `PorcentajeCapitalNacional`, `NumeroInscripcion`, `OrganismoInscripcion`, `LocalidadInscripcion`, `ProvinciaInscripcion`, `CantidadSociosEmpresaMono`, `TipoOrganismoOriginante`, `OrganismoOriginante` |
| Inscripción | `FechaInscripcion`, `Dependencia` (`IDDependencia`, `DescripcionDependencia`) |
| Listas | `Domicilios`, `Actividades`, `Impuestos`, `Categorias`, `Regimenes`, `Relaciones`, `Telefonos`, `Emails`, `ClavesInactivasAsociadas` |

Las fechas son `*arca.DateTime` y valen `nil` si ARCA no las envía.

| Tipo | Campos |
|---|---|
| `Domicilio` | `TipoDomicilio` (FISCAL, LEGAL/REAL…), `Direccion`, `Localidad`, `CodPostal`, `IDProvincia`, `DescripcionProvincia`, `Orden`, `TipoDatoAdicional`, `DatoAdicional` |
| `Actividad` | `IDActividad`, `DescripcionActividad`, `Nomenclador`, `Orden` (1 = principal), `Periodo` (AAAAMM) |
| `Impuesto` | `IDImpuesto`, `DescripcionImpuesto`, `Estado`, `Periodo`, `DiaPeriodo`, `FFInscripcion` |
| `Categoria` | `IDCategoria`, `DescripcionCategoria`, `IDImpuesto`, `Estado`, `Periodo` |
| `Regimen` | `IDRegimen`, `DescripcionRegimen`, `IDImpuesto`, `Estado`, `Periodo`, `DiaPeriodo`, `TipoRegimen` |
| `Relacion` | `IDPersona`, `IDPersonaAsociada`, `TipoRelacion`, `SubtipoRelacion`, `FFRelacion`, `FFVencimiento` |
| `Telefono` | `Numero`, `TipoLinea`, `TipoTelefono` |
| `Email` | `Direccion`, `TipoEmail`, `Estado` |

Todos los tipos tienen tags JSON, así que se pueden devolver directo en una API.

Los domicilios de tipo `LOCALES Y ESTABLECIMIENTOS` (desde la v1.2 del manual) los expone el adaptador como `customers.Service.Establishments` ([customers.md](customers.md#service-establishmentsctx-cuit-int64-establishment-error)), con su `orden` y su dato adicional.

## `IsNotFound(err error) bool`

Reconoce el `*arca.Fault` con que el servicio responde una clave inexistente («No existe persona con ese Id», «… es inexistente»). Cualquier otro Fault (ej. «No es posible calcular el id AT») no lo es.
