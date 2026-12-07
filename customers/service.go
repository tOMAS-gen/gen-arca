package customers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
	"github.com/tOMAS-gen/gen-arca/padron/a13"
	"github.com/tOMAS-gen/gen-arca/padron/a4"
	"github.com/tOMAS-gen/gen-arca/padron/constancia"
	"github.com/tOMAS-gen/gen-arca/wsaa"
)

// Config configura el servicio.
type Config struct {
	Env arca.Environment
	// CUIT con la que se consulta (la del certificado).
	CUIT int64
	// Timeout es el plazo de cada llamada a ARCA; 0 = 30 s. La librería arma su propio
	// cliente HTTP (TLS verificado, proxy del entorno): no acepta uno de afuera.
	Timeout time.Duration
	// TestHook es de uso interno de la librería (sus tests): el tipo es de un paquete
	// interno, así que desde afuera del módulo solo puede quedar en nil. La dirección de
	// cada servicio es fija y sale de Env.
	TestHook *testhook.Hook
}

// Service busca clientes en ARCA.
type Service struct {
	constancia *constancia.Client
	a4         *a4.Client
	a13        *a13.Client
}

// New crea el servicio; auth suele ser un *wsaa.Client.
func New(auth arca.TicketProvider, cfg Config) *Service {
	return &Service{
		constancia: constancia.New(auth, constancia.Config{Env: cfg.Env, CUITRepresentada: cfg.CUIT, TestHook: cfg.TestHook, Timeout: cfg.Timeout}),
		a4:         a4.New(auth, a4.Config{Env: cfg.Env, CUITRepresentada: cfg.CUIT, TestHook: cfg.TestHook, Timeout: cfg.Timeout}),
		a13:        a13.New(auth, a13.Config{Env: cfg.Env, CUITRepresentada: cfg.CUIT, TestHook: cfg.TestHook, Timeout: cfg.Timeout}),
	}
}

// Find busca por DNI, CUIT o CUIL, detectando cuál es: 11 dígitos con dígito
// verificador válido es CUIT/CUIL; 7 u 8 dígitos es DNI. Acepta guiones, puntos y
// espacios. Si un DNI corresponde a más de una clave devuelve *MultipleError.
func (s *Service) Find(ctx context.Context, id string) (*Customer, error) {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		if r == '-' || r == '.' || r == ' ' {
			return -1
		}
		return 'x'
	}, strings.TrimSpace(id))
	if strings.Contains(digits, "x") || digits == "" {
		return nil, fmt.Errorf("customers: %q no es un DNI, CUIT ni CUIL", id)
	}
	switch len(digits) {
	case 11:
		cuit, err := arca.ParseCUIT(digits)
		if err != nil {
			return nil, err
		}
		return s.ByTaxID(ctx, cuit)
	case 7, 8:
		var dni int64
		fmt.Sscan(digits, &dni)
		list, err := s.ByDNI(ctx, dni)
		if err != nil {
			// Si todo lo que falló es «condición dudosa» y hay al menos una clave resuelta,
			// no se descarta nada: el sistema elige. Un error de ARCA no se tapa.
			und, hard := splitUndetermined(err)
			if hard || len(list) == 0 {
				return nil, err
			}
			return nil, &MultipleError{Customers: list, Undetermined: und}
		}
		if len(list) > 1 {
			return nil, &MultipleError{Customers: list}
		}
		return &list[0], nil
	}
	return nil, fmt.Errorf("customers: %q no es un DNI (7-8 dígitos) ni CUIT/CUIL (11 dígitos)", id)
}

// ByTaxID busca por CUIT/CUIL. Devuelve el cliente con su condición frente al IVA,
// ErrNotFound, o *UndeterminedError (con los datos obtenidos) si la condición no se
// puede determinar con certeza.
func (s *Service) ByTaxID(ctx context.Context, cuit int64) (*Customer, error) {
	if !arca.ValidCUIT(cuit) {
		return nil, fmt.Errorf("customers: CUIT/CUIL inválida %d", cuit)
	}
	return lookup(ctx, cuit,
		func(ctx context.Context) (*constancia.PersonaReturn, error) {
			return s.constancia.GetPersona(ctx, cuit)
		},
		func(ctx context.Context) (*a4.PersonaReturn, error) { return s.a4.GetPersona(ctx, cuit) },
		func(ctx context.Context) (*a13.PersonaReturn, error) { return s.a13.GetPersona(ctx, cuit) })
}

// ByDNI busca todas las claves (CUIT/CUIL) asociadas a un DNI y devuelve un cliente
// por cada una que se pudo determinar. Si alguna falla o es dudosa, err las reúne
// (errors.Join): cada una puede ser un *UndeterminedError.
func (s *Service) ByDNI(ctx context.Context, dni int64) ([]Customer, error) {
	ids, err := s.a13.GetIDsByDocument(ctx, dni)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if len(ids.IDPersona) == 0 {
		return nil, ErrNotFound
	}
	var out []Customer
	var errs []error
	for _, id := range ids.IDPersona {
		c, err := s.ByTaxID(ctx, id)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		out = append(out, *c)
	}
	return out, errors.Join(errs...)
}

type (
	constanciaFetch func(context.Context) (*constancia.PersonaReturn, error)
	a4Fetch         func(context.Context) (*a4.PersonaReturn, error)
	a13Fetch        func(context.Context) (*a13.PersonaReturn, error)
)

// lookup es la estrategia: constancia de inscripción primero (es la fuente pensada
// para facturar); si no alcanza para decidir, padrón alcance 4. Si el certificado no
// tiene autorizado el alcance 4 (en producción ARCA no siempre deja autorizarlo), se
// sigue sin él: lo que dijo la constancia y, si la constancia no tenía a la persona,
// los datos del alcance 13 (getA13 solo se usa en ese caso).
func lookup(ctx context.Context, cuit int64, getConstancia constanciaFetch, getA4 a4Fetch, getA13 a13Fetch) (*Customer, error) {
	var (
		cust    *Customer
		reasons []string
	)
	cons, consErr := getConstancia(ctx)
	if consErr == nil && cons.DatosGenerales != nil && cons.ErrorConstancia == nil {
		c := customerFromConstancia(cons.DatosGenerales)
		cust = &c
		if m := cons.ErrorMonotributo; m != nil {
			reasons = append(reasons, "datos de monotributo inconsistentes en ARCA: "+strings.Join(m.Errores, " "))
			return undetermined(cust, reasons)
		}
		cat, r, decided := classify(factsFromConstancia(&cons.Persona))
		if decided {
			return result(cust, cat, r)
		}
	} else if consErr == nil {
		reasons = append(reasons, constanciaBlocking(cons.ErrorConstancia)...)
	}

	a, a4Err := getA4(ctx)
	if a4Err != nil && wsaa.IsNotAuthorized(a4Err) {
		return withoutA4(ctx, cust, reasons, consErr, getA13)
	}
	switch {
	case a4Err != nil && consErr != nil:
		if isNotFound(a4Err) || isNotFound(consErr) {
			return nil, ErrNotFound
		}
		return nil, a4Err
	case a4Err != nil && cust == nil:
		if isNotFound(a4Err) {
			return nil, ErrNotFound
		}
		return nil, a4Err
	case a4Err != nil: // la constancia sí respondió pero sin IVA ni monotributo
		cat, r := noTaxFallback(cust.Kind)
		return result(cust, cat, append(reasons, r...))
	case a.Persona == nil:
		return nil, ErrNotFound
	}

	c := customerFromA4(a.Persona)
	if cust != nil && cust.Address.Street != "" {
		c.Address = cust.Address // el domicilio fiscal de la constancia es el validado
	}
	cust = &c
	cat, r, decided := classify(factsFromA4(a.Persona))
	if !decided {
		cat, r = noTaxFallback(cust.Kind)
	}
	return result(cust, cat, append(reasons, r...))
}

// withoutA4 termina la consulta cuando el alcance 4 no está autorizado. Con datos de la
// constancia (sin IVA ni monotributo) es la misma regla que sin alcance 4. Si la
// constancia falló por otra cosa que «no existe», ese error manda. Si la constancia no
// tenía a la persona (por ejemplo, una CUIL sin inscripción), los datos salen del
// alcance 13; sin IVA ni monotributo conocidos, una persona humana es consumidor final.
func withoutA4(ctx context.Context, cust *Customer, reasons []string, consErr error, getA13 a13Fetch) (*Customer, error) {
	if cust != nil {
		cat, r := noTaxFallback(cust.Kind)
		return result(cust, cat, append(reasons, r...))
	}
	if consErr != nil && !isNotFound(consErr) {
		return nil, consErr
	}
	p, err := getA13(ctx)
	switch {
	case err != nil && isNotFound(err):
		return nil, ErrNotFound
	case err != nil:
		return nil, err
	case p == nil || p.Persona == nil:
		return nil, ErrNotFound
	}
	c := customerFromA13(p.Persona)
	cat, r := noTaxFallback(c.Kind)
	return result(&c, cat, append(reasons, r...))
}

func result(c *Customer, cat Category, reasons []string) (*Customer, error) {
	if len(reasons) > 0 || cat == Unknown {
		return undetermined(c, reasons)
	}
	c.Tax.Category = cat
	return c, nil
}

func undetermined(c *Customer, reasons []string) (*Customer, error) {
	c.Tax.Category = Unknown
	return nil, &UndeterminedError{Customer: *c, Reasons: reasons}
}

// isNotFound reconoce las respuestas de ARCA para claves o documentos inexistentes;
// cada conector conoce las suyas.
func isNotFound(err error) bool {
	return a4.IsNotFound(err) || constancia.IsNotFound(err) || a13.IsNotFound(err)
}

// splitUndetermined separa, de un error (posiblemente errors.Join), los
// *UndeterminedError; hard dice si quedó algún otro error.
func splitUndetermined(err error) (und []*UndeterminedError, hard bool) {
	var walk func(error)
	walk = func(e error) {
		if j, ok := e.(interface{ Unwrap() []error }); ok {
			for _, x := range j.Unwrap() {
				walk(x)
			}
			return
		}
		var u *UndeterminedError
		if errors.As(e, &u) {
			und = append(und, u)
			return
		}
		hard = true
	}
	walk(err)
	return und, hard
}
