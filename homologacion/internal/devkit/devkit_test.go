package devkit

import (
	"context"

	"errors"
	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/internal/soap"
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRunHistorialYCambios(t *testing.T) {
	k := &Kit{Root: t.TempDir()}
	out := map[string]any{"nombre": "JUAN", "metadata": map[string]string{"fechaHora": "1"}}
	run := func() *Result {
		return k.Run("a4.GetPersona", "20002307554", nil, func(context.Context, *testhook.Hook) (any, error) { return out, nil })
	}
	if r := run(); r.Change != changeNew || r.Status != OK {
		t.Fatalf("primera: %+v", r)
	}
	out["metadata"] = map[string]string{"fechaHora": "2"} // metadata no cuenta
	if r := run(); r.Change != changeSame {
		t.Fatalf("segunda: %+v", r)
	}
	out["nombre"] = "PEDRO"
	r := run()
	if r.Change != changeChanged {
		t.Fatalf("tercera: %+v", r)
	}
	files, _ := Entries(k.HistoryDir("a4.GetPersona", "20002307554"))
	if len(files) != 3 {
		t.Fatalf("archivos: %v", files)
	}
	a, _ := Load(files[1])
	b, _ := Load(files[2])
	if d := Diff(a, b); len(d) != 1 || d[0] != `~ output.nombre: "JUAN" → "PEDRO"` {
		t.Errorf("diff: %q", d)
	}
	// Un error también se guarda y cuenta como cambio.
	r = k.Run("a4.GetPersona", "20002307554", nil, func(context.Context, *testhook.Hook) (any, error) { return nil, errors.New("caído") })
	if r.Status != Failed || r.Change != changeChanged {
		t.Errorf("error: %+v", r)
	}
	if k.Done() != 1 {
		t.Error("Done debería devolver 1 con errores")
	}
}

func TestRecorderOcultaCredenciales(t *testing.T) {
	// wsfe usa <Token>/<Sign>; WSAA devuelve el ticket escapado dentro de loginCmsReturn.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "<loginCmsReturn>&lt;token&gt;TOK-RESP&lt;/token&gt;&lt;sign&gt;SIG-RESP&lt;/sign&gt;</loginCmsReturn><Sign>FIRMA-RESP</Sign><ok/>")
	}))
	defer srv.Close()
	k := &Kit{Root: t.TempDir()}
	k.Run("x", "y", nil, func(ctx context.Context, hook *testhook.Hook) (any, error) {
		_, err := soap.NewClient(0, testhook.Wrapper(hook)).Post(srv.URL, "text/xml", strings.NewReader("<token>SECRETO</token><Sign>FIRMA</Sign><SIGN>F2</SIGN><Token>\nT2\n</Token><idPersona>1</idPersona>"))
		return nil, err
	})
	files, _ := Entries(k.HistoryDir("x", "y"))
	e, err := Load(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(e.HTTP) != 1 {
		t.Fatalf("exchange: %+v", e.HTTP)
	}
	for _, secret := range []string{"SECRETO", "FIRMA", "F2", "T2", "TOK-RESP", "SIG-RESP", "FIRMA-RESP"} {
		if strings.Contains(e.HTTP[0].Request, secret) || strings.Contains(e.HTTP[0].Response, secret) {
			t.Errorf("%q quedó a la vista: %+v", secret, e.HTTP[0])
		}
	}
	if !strings.Contains(e.HTTP[0].Request, "<idPersona>1</idPersona>") || !strings.Contains(e.HTTP[0].Response, "<ok/>") ||
		!strings.Contains(e.HTTP[0].Request, "<Sign>OCULTO</Sign>") || !strings.Contains(e.HTTP[0].Response, "&lt;token&gt;OCULTO&lt;/token&gt;") {
		t.Errorf("se perdió contenido o el formato: %+v", e.HTTP[0])
	}
}

func TestExpect(t *testing.T) {
	k := &Kit{Root: t.TempDir()}
	boom := errors.New("rechazo 10016")
	is10016 := func(_ any, err error) error {
		if err == nil || !strings.Contains(err.Error(), "10016") {
			return errors.New("esperaba 10016")
		}
		return nil
	}
	fails := func(context.Context, *testhook.Hook) (any, error) { return nil, boom }
	ok := func(context.Context, *testhook.Hook) (any, error) { return "emitido", nil }

	if r := k.Expect("x", "esperado", nil, "rechazo 10016", is10016, fails); r.Status != OK || r.Err != nil {
		t.Errorf("error esperado debe ser ✓: %+v", r)
	}
	if r := k.Expect("x", "sin-error", nil, "rechazo 10016", is10016, ok); r.Status != Failed || r.Err == nil {
		t.Errorf("sin error debe ser ✗: %+v", r)
	}
	other := func(context.Context, *testhook.Hook) (any, error) { return nil, errors.New("otro") }
	if r := k.Expect("x", "otro", nil, "rechazo 10016", is10016, other); r.Status != Failed {
		t.Errorf("otro error debe ser ✗: %+v", r)
	}
	// Se guarda qué se esperaba, el error real y, si no se cumplió, por qué.
	files, _ := Entries(k.HistoryDir("x", "esperado"))
	e, _ := Load(files[0])
	if e.Want != "rechazo 10016" || e.Error != "rechazo 10016" || e.Unmet != "" {
		t.Errorf("entrada esperada: %+v", e)
	}
	files, _ = Entries(k.HistoryDir("x", "sin-error"))
	e, _ = Load(files[0])
	if e.Want != "rechazo 10016" || e.Unmet == "" || e.Output != "emitido" {
		t.Errorf("entrada sin error: %+v", e)
	}
	if k.Done() != 1 {
		t.Error("Done debería devolver 1 con expectativas no cumplidas")
	}
}

func TestRequireEmit(t *testing.T) {
	k := &Kit{Root: t.TempDir(), Env: arca.Production}
	if k.RequireEmit("invoices.*") {
		t.Error("en producción sin -yes-emit no se emite")
	}
	if len(k.results) != 1 || k.results[0].Status != Skipped {
		t.Errorf("debe registrar la omisión: %+v", k.results)
	}
	k.YesEmit = true
	if !k.RequireEmit("invoices.*") {
		t.Error("con -yes-emit se emite")
	}
	k2 := &Kit{Root: t.TempDir(), Env: arca.Testing}
	if !k2.RequireEmit("invoices.*") || len(k2.results) != 0 {
		t.Error("en homologación siempre se emite, sin registrar nada")
	}
}
