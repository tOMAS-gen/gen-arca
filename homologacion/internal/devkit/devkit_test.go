package devkit

import (
	"context"
	"errors"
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
		return k.Run("a4.GetPersona", "20002307554", nil, func(context.Context, *http.Client) (any, error) { return out, nil })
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
	r = k.Run("a4.GetPersona", "20002307554", nil, func(context.Context, *http.Client) (any, error) { return nil, errors.New("caído") })
	if r.Status != Failed || r.Change != changeChanged {
		t.Errorf("error: %+v", r)
	}
	if k.Done() != 1 {
		t.Error("Done debería devolver 1 con errores")
	}
}

func TestRecorderOcultaCredenciales(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "<ok/>")
	}))
	defer srv.Close()
	k := &Kit{Root: t.TempDir()}
	k.Run("x", "y", nil, func(ctx context.Context, hc *http.Client) (any, error) {
		_, err := hc.Post(srv.URL, "text/xml", strings.NewReader("<token>SECRETO</token><sign>FIRMA</sign><idPersona>1</idPersona>"))
		return nil, err
	})
	files, _ := Entries(k.HistoryDir("x", "y"))
	e, err := Load(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(e.HTTP) != 1 || strings.Contains(e.HTTP[0].Request, "SECRETO") || strings.Contains(e.HTTP[0].Request, "FIRMA") ||
		!strings.Contains(e.HTTP[0].Request, "<idPersona>1</idPersona>") || e.HTTP[0].Response != "<ok/>" {
		t.Errorf("exchange: %+v", e.HTTP)
	}
}
