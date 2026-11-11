package devkit

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Entry es un archivo del historial.
type Entry struct {
	Time   time.Time `json:"time"`
	Env    string    `json:"env"`
	Name   string    `json:"name"`
	Key    string    `json:"key"`
	Input  any       `json:"input,omitempty"`
	Output any       `json:"output,omitempty"`
	Error  string    `json:"error,omitempty"`
	// Want describe el resultado esperado en un caso negativo (Kit.Expect); Unmet, por qué
	// no se cumplió.
	Want       string     `json:"want,omitempty"`
	Unmet      string     `json:"unmet,omitempty"`
	DurationMS int64      `json:"durationMs"`
	HTTP       []Exchange `json:"http,omitempty"`
}

// Exchange es un request/response SOAP grabado (token y sign ocultos en los dos sentidos).
type Exchange struct {
	URL      string `json:"url"`
	Status   int    `json:"status"`
	Request  string `json:"request"`
	Response string `json:"response"`
}

const (
	changeNew     = "nuevo"
	changeSame    = "sin cambios"
	changeChanged = "CAMBIÓ"
)

// timeLayout ordena bien como texto.
const timeLayout = "20060102T150405.000000"

// HistoryDir es la carpeta de una función+clave.
func (k *Kit) HistoryDir(name, key string) string {
	return filepath.Join(k.Root, "history", k.EnvName(), name, safe(key))
}

func safe(s string) string {
	if s == "" {
		return "_"
	}
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>| `, r) {
			return '_'
		}
		return r
	}, s)
}

func (k *Kit) save(e *Entry) (change, file string, err error) {
	dir := k.HistoryDir(e.Name, e.Key)
	prev, _ := Entries(dir)
	b, err := marshal(e)
	if err != nil {
		return "", "", fmt.Errorf("historial: %w", err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", "", err
	}
	// Nunca pisar una corrida anterior: si el nombre existe, correr 1µs.
	for t := e.Time; ; t = t.Add(time.Microsecond) {
		file = filepath.Join(dir, t.Format(timeLayout)+".json")
		f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", "", err
		}
		_, err = f.Write(b)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return "", "", err
		}
		break
	}
	change = changeNew
	if len(prev) > 0 {
		last, err := Load(prev[len(prev)-1])
		if err == nil {
			change = changeSame
			if len(Diff(last, e)) > 0 {
				change = changeChanged
			}
		}
	}
	return change, file, nil
}

// Entries lista los archivos de una carpeta del historial, del más viejo al más nuevo.
func Entries(dir string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	sort.Strings(files)
	return files, err
}

// Load lee una entrada. Output queda como JSON genérico (map/slice).
func Load(file string) (*Entry, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var e Entry
	return &e, json.Unmarshal(b, &e)
}

// Diff compara la salida (o el error) de dos entradas, ignorando metadata
// (fecha y servidor cambian en cada respuesta). Devuelve líneas "- viejo" / "+ nuevo".
func Diff(old, cur *Entry) []string {
	a, b := flatten(old), flatten(cur)
	keys := map[string]bool{}
	for k := range a {
		keys[k] = true
	}
	for k := range b {
		keys[k] = true
	}
	var out []string
	for _, k := range sortedKeys(keys) {
		va, oka := a[k]
		vb, okb := b[k]
		switch {
		case oka && !okb:
			out = append(out, fmt.Sprintf("- %s = %s", k, va))
		case !oka && okb:
			out = append(out, fmt.Sprintf("+ %s = %s", k, vb))
		case va != vb:
			out = append(out, fmt.Sprintf("~ %s: %s → %s", k, va, vb))
		}
	}
	return out
}

func flatten(e *Entry) map[string]string {
	m := map[string]string{}
	if e.Error != "" {
		m["error"] = e.Error
	}
	// normalizar a JSON genérico: la entrada nueva trae structs, la cargada maps.
	var v any
	if b, err := json.Marshal(e.Output); err == nil {
		json.Unmarshal(b, &v)
	}
	walk("output", v, m)
	return m
}

func walk(path string, v any, m map[string]string) {
	switch t := v.(type) {
	case map[string]any:
		for k, x := range t {
			if k == "metadata" {
				continue
			}
			walk(path+"."+k, x, m)
		}
	case []any:
		for i, x := range t {
			walk(fmt.Sprintf("%s[%d]", path, i), x, m)
		}
	case nil:
	default:
		b, _ := json.Marshal(t)
		m[path] = string(b)
	}
}

func sortedKeys(m map[string]bool) []string {
	s := make([]string, 0, len(m))
	for k := range m {
		s = append(s, k)
	}
	sort.Strings(s)
	return s
}

// recorder guarda cada request/response de una llamada. Se engancha con wrap sobre el
// transporte de la librería (TLS verificado): cada cliente que arma la llamada graba en
// el mismo recorder.
type recorder struct {
	mu        sync.Mutex
	exchanges []Exchange
}

func newRecorder() *recorder { return &recorder{} }

// wrap es la función de testhook.Wrap: devuelve un transporte que graba en r y envía
// por base.
func (r *recorder) wrap(base http.RoundTripper) http.RoundTripper {
	return &recording{rec: r, base: base}
}

// recording es el RoundTripper que graba en rec.
type recording struct {
	rec  *recorder
	base http.RoundTripper
}

// secretRe reconoce <token>/<sign> en cualquier capitalización (el padrón usa minúsculas,
// wsfe <Token>/<Sign>) y también escapados (&lt;token&gt;), como vienen dentro del
// loginCmsReturn de WSAA.
var secretRe = regexp.MustCompile(`(?is)(<|&lt;)(token|sign)(>|&gt;).*?(<|&lt;)/(token|sign)(>|&gt;)`)

func redact(s string) string { return secretRe.ReplaceAllString(s, "${1}${2}${3}OCULTO${4}/${5}${6}") }

func (rt *recording) RoundTrip(req *http.Request) (*http.Response, error) {
	var reqBody []byte
	if req.Body != nil {
		reqBody, _ = io.ReadAll(req.Body)
		req.Body = io.NopCloser(bytes.NewReader(reqBody))
	}
	resp, err := rt.base.RoundTrip(req)
	ex := Exchange{URL: req.URL.String(), Request: redact(string(reqBody))}
	if err == nil {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		resp.Body = io.NopCloser(bytes.NewReader(body))
		ex.Status, ex.Response = resp.StatusCode, redact(string(body))
	}
	rt.rec.mu.Lock()
	rt.rec.exchanges = append(rt.rec.exchanges, ex)
	rt.rec.mu.Unlock()
	return resp, err
}
