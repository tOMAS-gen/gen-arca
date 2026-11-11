// Package devkit es el banco de pruebas manual de la librería: hace llamadas reales
// a ARCA con las funciones públicas y guarda cada resultado (datos + XML crudo) en
// homologacion/history/<ambiente>/<función>/<clave>/<fecha>.json, para ver cómo cambian
// las respuestas en el tiempo y detectar campos que la librería no mapea.
package devkit

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/cert"
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
	"github.com/tOMAS-gen/gen-arca/wsaa"
)

// Kit es el contexto de una corrida.
type Kit struct {
	Env    arca.Environment
	Root   string   // carpeta homologacion
	Set    string   // conjunto de CUITs de prueba (-set)
	Pos    int      // punto de venta para facturación (-pos)
	Issuer string   // condición del emisor para facturar: C (monotributista) o RI (-issuer)
	Args   []string // CUITs pasadas por argumento
	// YesEmit autoriza a emitir comprobantes en producción (-yes-emit). En homologación
	// no hace falta.
	YesEmit bool
	// Future habilita el caso de fecha adelantada (-future): ARCA después rechaza fechas
	// anteriores en ese punto de venta y tipo hasta ese día, así que no se corre por defecto.
	Future bool

	auth    *wsaa.Client
	cuit    int64
	authErr error
	authed  bool
	results []*Result
}

// Setup lee los flags comunes (-prod, -set) y arma el Kit.
func Setup() *Kit {
	prod := flag.Bool("prod", false, "usar producción (default: homologación)")
	set := flag.String("set", "muestra", "CUITs de prueba: muestra | fisicas | cuiles | juridicas | todas")
	pos := flag.Int("pos", 1, "punto de venta para facturación")
	issuer := flag.String("issuer", "C", "condición del emisor para facturar: C (monotributista, factura C) | RI (responsable inscripto, A y B)")
	yesEmit := flag.Bool("yes-emit", false, "en producción: sí, emitir comprobantes reales")
	future := flag.Bool("future", false, "emitir también con fecha adelantada (bloquea fechas anteriores en ese tipo hasta ese día)")
	flag.Parse()
	_, file, _, _ := runtime.Caller(0) // homologacion/internal/devkit/devkit.go
	k := &Kit{Env: arca.Testing, Root: filepath.Join(filepath.Dir(file), "..", ".."), Set: *set, Pos: *pos, Issuer: *issuer, Args: flag.Args(), YesEmit: *yesEmit, Future: *future}
	if *prod {
		k.Env = arca.Production
	}
	return k
}

// EnvName es el nombre de carpeta del ambiente.
func (k *Kit) EnvName() string {
	if k.Env == arca.Production {
		return "production"
	}
	return "testing"
}

// CertDir son las credenciales que usa el comando arca (<repo>/.arca/<ambiente>).
func (k *Kit) CertDir() cert.Dir {
	return cert.Dir(filepath.Join(k.Root, "..", ".arca", k.EnvName()))
}

// Auth devuelve el cliente WSAA y la CUIT del certificado. Se crea una vez por corrida.
func (k *Kit) Auth() (*wsaa.Client, int64, error) {
	if !k.authed {
		k.authed = true
		d := k.CertDir()
		st, _, err := d.Status(time.Now())
		if err == nil && st != cert.Ready {
			err = fmt.Errorf("certificado %s en %s → arca cert init / arca cert import", st, d)
		}
		var cfg wsaa.Config
		if err == nil {
			cfg, err = d.WSAAConfig(k.Env)
		}
		if err == nil {
			k.auth, err = wsaa.New(cfg)
		}
		if err == nil {
			var c *cert.Credentials
			if c, err = k.CertDir().Load(); err == nil {
				k.cuit = c.Info.CUIT
			}
		}
		k.authErr = err
	}
	return k.auth, k.cuit, k.authErr
}

// Status del resultado de una llamada.
type Status string

const (
	OK      Status = "ok"
	Failed  Status = "error"
	Skipped Status = "omitido"
)

// Result es una llamada ejecutada.
type Result struct {
	Name, Key string
	Status    Status
	Change    string // nuevo | sin cambios | CAMBIÓ
	Duration  time.Duration
	Err       error
	File      string
}

// Run ejecuta fn con un testhook.Hook que graba el tráfico SOAP (hay que pasarlo en el
// TestHook de cada Config; la dirección de ARCA no cambia), guarda el resultado
// en history y lo compara con la corrida anterior de la misma función y clave.
func (k *Kit) Run(name, key string, input any, fn func(ctx context.Context, hook *testhook.Hook) (any, error)) *Result {
	return k.exec(name, key, input, fn, nil)
}

// Check decide si un caso negativo se cumplió: recibe lo que devolvió la función y
// devuelve nil si era lo esperado, o el motivo por el que no.
type Check func(out any, err error) error

// Expect ejecuta fn como Run, pero el caso es ✓ solo si want lo acepta: sirve para
// rechazos y validaciones esperadas (un error de ARCA que debe ocurrir). wantDesc
// describe lo esperado y queda en el historial junto con el motivo si no se cumplió.
func (k *Kit) Expect(name, key string, input any, wantDesc string, want Check, fn func(ctx context.Context, hook *testhook.Hook) (any, error)) *Result {
	return k.exec(name, key, input, fn, &expectation{desc: wantDesc, check: want})
}

type expectation struct {
	desc  string
	check Check
}

func (k *Kit) exec(name, key string, input any, fn func(ctx context.Context, hook *testhook.Hook) (any, error), exp *expectation) *Result {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	rec := newRecorder()
	start := time.Now()
	out, err := fn(ctx, testhook.Wrap(nil, rec.wrap))
	r := &Result{Name: name, Key: key, Status: OK, Duration: time.Since(start), Err: err}
	e := &Entry{
		Time: start, Env: k.EnvName(), Name: name, Key: key, Input: input,
		DurationMS: r.Duration.Milliseconds(), HTTP: rec.exchanges,
	}
	if err != nil {
		e.Error = err.Error()
	}
	if out != nil {
		e.Output = out
	}
	switch {
	case exp == nil && err != nil:
		r.Status = Failed
	case exp != nil:
		e.Want = exp.desc
		if unmet := exp.check(out, err); unmet != nil {
			r.Status, r.Err = Failed, fmt.Errorf("esperaba %s: %w", exp.desc, unmet)
			e.Unmet = unmet.Error()
		} else {
			r.Err = nil
		}
	}
	var serr error
	if r.Change, r.File, serr = k.save(e); serr != nil {
		r.Err = errors.Join(r.Err, serr)
	}
	k.report(r)
	return r
}

// RequireEmit dice si se pueden emitir comprobantes: siempre en homologación; en
// producción solo con -yes-emit. Si no, registra la omisión y devuelve false.
func (k *Kit) RequireEmit(name string) bool {
	if k.Env != arca.Production || k.YesEmit {
		return true
	}
	k.Skip(name, "", errors.New("en producción se emiten comprobantes reales: correr con -yes-emit si es lo que se quiere"))
	return false
}

// Skip registra una llamada que no se pudo correr (ej. sin certificado).
func (k *Kit) Skip(name, key string, why error) *Result {
	r := &Result{Name: name, Key: key, Status: Skipped, Err: why}
	k.report(r)
	return r
}

// Fail registra una llamada que no se intentó porque falló un paso previo (ej. ticket WSAA).
func (k *Kit) Fail(name, key string, why error) *Result {
	r := &Result{Name: name, Key: key, Status: Failed, Err: why}
	k.report(r)
	return r
}

func (k *Kit) report(r *Result) {
	k.results = append(k.results, r)
	mark := map[Status]string{OK: "✓", Failed: "✗", Skipped: "-"}[r.Status]
	line := fmt.Sprintf("%s %-26s %-30s %6dms", mark, r.Name, r.Key, r.Duration.Milliseconds())
	if r.Change != "" {
		line += "  [" + r.Change + "]"
	}
	if r.Err != nil {
		line += "\n    " + r.Err.Error()
	}
	fmt.Println(line)
}

// Done imprime el resumen y devuelve el código de salida (1 si hubo errores).
func (k *Kit) Done() int {
	n := map[Status]int{}
	changed := 0
	for _, r := range k.results {
		n[r.Status]++
		if r.Change == changeChanged {
			changed++
		}
	}
	fmt.Printf("\n%s: %d ok, %d error, %d omitidos, %d con cambios · historial en %s\n",
		k.EnvName(), n[OK], n[Failed], n[Skipped], changed, filepath.Join(k.Root, "history", k.EnvName()))
	if n[Failed] > 0 {
		return 1
	}
	return 0
}

// Main es el main de cada escenario: Setup, correr, resumen y salida.
func Main(scenarios ...func(*Kit)) {
	k := Setup()
	for _, s := range scenarios {
		s(k)
	}
	os.Exit(k.Done())
}

// marshal a JSON indentado.
func marshal(v any) ([]byte, error) { return json.MarshalIndent(v, "", "  ") }
