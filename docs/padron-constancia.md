# Paquete `padron/constancia`

```go
import "github.com/tOMAS-gen/gen-arca/padron/constancia"
```

Consulta a **Constancia de Inscripción** (`ws_sr_constancia_inscripcion`, ex `ws_sr_padron_a5`). Trae los datos de la constancia:
- datos generales y domicilio fiscal;
- régimen general (impuestos, regímenes, actividades);
- monotributo (categoría, actividad);
- caracterizaciones;
- errores de negocio.

Permite consultar **hasta 250 CUITs en una llamada**.

| Constante | Valor |
|---|---|
| `Service` | `"ws_sr_constancia_inscripcion"` |
| `MaxPersonaList` | `250` |
| `URLTesting` | `https://awshomo.afip.gov.ar/sr-padron/webservices/personaServiceA5` |
| `URLProduction` | `https://aws.afip.gov.ar/sr-padron/webservices/personaServiceA5` |

---

## `Config` y `New(auth, cfg) *Client`

Igual que en [padron-a4.md](padron-a4.md#config): `Env`, `CUITRepresentada`, `HTTPClient`. La dirección es fija y sale de `Env`.

```go
c := constancia.New(auth, constancia.Config{Env: arca.Testing, CUITRepresentada: creds.Info.CUIT})
```

---

## `(*Client) GetPersona(ctx, idPersona int64) (*PersonaReturn, error)`

Constancia de una CUIT (`getPersona_v2`).

Los **errores de negocio** no vuelven como `error`. Ejemplos: no está inscripto en Ganancias, no cumple las condiciones de monotributo. Vienen en `ErrorConstancia`, `ErrorRegimenGeneral` y `ErrorMonotributo`, junto con los datos que sí se obtuvieron.

**Errores (`error`):** CUIT inválida, falla de WSAA o SOAP Fault.

```go
r, err := c.GetPersona(ctx, 20002460123)
if err != nil { return err }
if g := r.DatosGenerales; g != nil {
	fmt.Println(g.Nombre, g.Apellido)
	if g.DomicilioFiscal != nil {
		fmt.Println(g.DomicilioFiscal.Direccion)
	}
}
if m := r.DatosMonotributo; m != nil && m.CategoriaMonotributo != nil {
	fmt.Println("monotributo", m.CategoriaMonotributo.DescripcionCategoria)
}
if e := r.ErrorRegimenGeneral; e != nil {
	fmt.Println("régimen general:", e.Mensaje, e.Errores)
}
```

## `(*Client) GetPersonaList(ctx, ids []int64) (*PersonaListReturn, error)`

Constancias de varias CUITs (`getPersonaList_v2`). `Personas` viene en el mismo formato que `GetPersona`.

**Errores:** lista vacía, más de `MaxPersonaList`, alguna CUIT inválida, falla de WSAA o SOAP Fault.

Si ARCA no puede procesar **una** de las CUIT (error de servidor, no de negocio), falla **toda** la lista. En ese caso, consultar de a una con `GetPersona` para identificar cuál es.

```go
r, err := c.GetPersonaList(ctx, []int64{20002460123, 20188192514})
for _, p := range r.Personas {
	if p.ErrorConstancia != nil {
		fmt.Println(p.ErrorConstancia.IDPersona, p.ErrorConstancia.Errores)
		continue
	}
	fmt.Println(p.DatosGenerales.IDPersona, p.DatosGenerales.TipoPersona)
}
```

## `(*Client) Dummy(ctx) (*DummyResult, error)`

Estado del servicio, sin autenticación (`AppServer`, `AuthServer` y `DBServer` = `"OK"`).

---

## Respuesta

- `PersonaReturn{Metadata, Persona}`: `Persona` va embebida, así que se accede directo a `r.DatosGenerales`.
- `PersonaListReturn{Metadata, Personas []Persona}`.

### `Persona`

Cada bloque puede faltar (`nil`).

| Bloque | Contenido |
|---|---|
| `DatosGenerales` | `IDPersona`, `TipoPersona`, `TipoClave`, `EstadoClave`, `Nombre`, `Apellido`, `RazonSocial`, `EsSucesion` (SI/NO), `MesCierre`, `FechaContratoSocial`, `FechaFallecimiento`, `Dependencia`, `DomicilioFiscal`, `Caracterizaciones` |
| `DatosRegimenGeneral` | `Impuestos`, `Regimenes`, `Actividades`, `CategoriaAutonomo` |
| `DatosMonotributo` | `Impuestos`, `Actividades`, `ActividadMonotributista`, `CategoriaMonotributo`, `ComponentesDeSociedad` |
| `ErrorConstancia` | `IDPersona`, `Nombre`, `Apellido`, `Errores []string` |
| `ErrorRegimenGeneral`, `ErrorMonotributo` | `ErrorRegimen{Errores []string, Mensaje}` |

| Tipo | Campos |
|---|---|
| `Domicilio` | `TipoDomicilio`, `Direccion`, `Localidad`, `CodPostal`, `IDProvincia`, `DescripcionProvincia`, `TipoDatoAdicional`, `DatoAdicional` |
| `Dependencia` | `IDDependencia`, `DescripcionDependencia`, `Direccion`, `Localidad`, `CodPostal`, `IDProvincia`, `DescripcionProvincia` |
| `Caracterizacion` | `IDCaracterizacion`, `DescripcionCaracterizacion`, `Periodo`, `FechaSolicitud` (AAAAMMDD, opcional). Ej.: 639 «GANANCIAS SIMPLIFICADA LEY 27.779». |
| `Impuesto` | `IDImpuesto`, `DescripcionImpuesto`, `EstadoImpuesto`, `Motivo`, `Periodo` |
| `Regimen` | `IDRegimen`, `DescripcionRegimen`, `IDImpuesto`, `Periodo`, `TipoRegimen` |
| `Actividad` | `IDActividad`, `DescripcionActividad`, `Nomenclador`, `Orden`, `Periodo` |
| `Categoria` | `IDCategoria`, `DescripcionCategoria`, `IDImpuesto`, `Periodo` |
| `Relacion` | `IDPersonaAsociada`, `NombrePersonaAsociada`, `ApellidoPersonaAsociada`, `RazonSocialPersonaAsociada`, `TipoComponente`, `FFRelacion`, `FFVencimiento` |

## `IsNotFound(err error) bool`

Reconoce el `*arca.Fault` con que el servicio responde una clave inexistente («No existe persona con ese Id», «… es inexistente»). Cualquier otro Fault (ej. «No es posible calcular el id AT») no lo es.

## `(*ErrorConstancia) Blocking() []string`

Los errores de la constancia que impiden facturarle a la persona: CUIT cancelada o clave limitada. Los demás (datos biométricos, dependencia sin registrar…) no afectan la condición frente al IVA.
