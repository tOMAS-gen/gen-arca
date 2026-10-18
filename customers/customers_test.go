package customers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/internal/soap"
	"github.com/tOMAS-gen/gen-arca/padron/a4"
	"github.com/tOMAS-gen/gen-arca/padron/constancia"
)

// homologacion.json son las respuestas reales de constancia y A4 para las 30 CUIT de
// prueba de ARCA (homologación, 2026-10-18), grabadas por el banco homologacion/.
type recorded struct {
	Constancia      *constancia.PersonaReturn `json:"constancia"`
	ConstanciaError string                    `json:"constanciaError"`
	A4              *a4.PersonaReturn         `json:"a4"`
	A4Error         string                    `json:"a4Error"`
}

func loadRecorded(t *testing.T) map[string]recorded {
	t.Helper()
	b, err := os.ReadFile("testdata/homologacion.json")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]recorded
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestLookupHomologacion(t *testing.T) {
	const undetermined Category = -1
	want := map[string]Category{
		"20002460123": RegisteredVAT, "20187387443": RegisteredVAT, "20187850143": RegisteredVAT,
		"20187986843": RegisteredVAT, "20188153853": RegisteredVAT, "20188192514": RegisteredVAT,
		"20220707513": RegisteredVAT, "30202020204": RegisteredVAT, "30558529535": RegisteredVAT,
		"20200083394": Exempt, "20203032723": Exempt,
		"20221124643": Monotax,
		"20002400783": FinalConsumer, "20187908303": FinalConsumer, "20201731594": FinalConsumer,
		// Dudosos: clave inactiva, CUIT cancelada, datos contradictorios, jurídica sin IVA.
		"20002195624": undetermined, "20168598204": undetermined, "20188027963": undetermined,
		"20201797064": undetermined, "20221062583": undetermined, "20221064233": undetermined,
		"30558515305": undetermined, "30558521135": undetermined, "30558525025": undetermined,
		"30558525645": undetermined, "30558535365": undetermined, "30558535985": undetermined,
		"30558539565": undetermined, "30558564675": undetermined,
		// 20002307554: ARCA responde error en ambos servicios ("No es posible calcular el id AT").
	}
	rec := loadRecorded(t)
	if len(rec) != 30 {
		t.Fatalf("fixture con %d casos", len(rec))
	}
	for cuitStr, r := range rec {
		t.Run(cuitStr, func(t *testing.T) {
			cuit, _ := strconv.ParseInt(cuitStr, 10, 64)
			a4Calls := 0
			c, err := lookup(context.Background(), cuit,
				func(context.Context) (*constancia.PersonaReturn, error) {
					if r.ConstanciaError != "" {
						return nil, errors.New(r.ConstanciaError)
					}
					return r.Constancia, nil
				},
				func(context.Context) (*a4.PersonaReturn, error) {
					a4Calls++
					if r.A4Error != "" {
						return nil, errors.New(r.A4Error)
					}
					return r.A4, nil
				})
			exp, ok := want[cuitStr]
			var und *UndeterminedError
			switch {
			case !ok:
				if err == nil || errors.As(err, &und) {
					t.Fatalf("esperaba error de ARCA, got %+v %v", c, err)
				}
			case exp == undetermined:
				if !errors.As(err, &und) || len(und.Reasons) == 0 || und.Customer.Tax.Category != Unknown || und.Customer.Name == "" && und.Customer.TaxID.Number == 0 {
					t.Fatalf("esperaba UndeterminedError con datos y motivos, got %+v %v", c, err)
				}
			default:
				if err != nil {
					t.Fatalf("esperaba %v, got error %v", exp, err)
				}
				if c.Tax.Category != exp || c.TaxID.Number != cuit || c.Name == "" || !c.Tax.Active {
					t.Fatalf("esperaba %v, got %+v", exp, c)
				}
			}
		})
	}
}

func TestLookupDomicilioYNombre(t *testing.T) {
	r := loadRecorded(t)["30202020204"]
	c, err := lookup(context.Background(), 30202020204,
		func(context.Context) (*constancia.PersonaReturn, error) { return r.Constancia, nil },
		func(context.Context) (*a4.PersonaReturn, error) { t.Fatal("no debería consultar A4"); return nil, nil })
	if err != nil {
		t.Fatal(err)
	}
	if c.Kind != Company || c.TaxID != (TaxID{Type: CUIT, Number: 30202020204}) || c.Name != r.Constancia.DatosGenerales.RazonSocial || c.Address.Street == "" {
		t.Errorf("cliente: %+v", c)
	}
	if c.TaxID.DocType() != 80 || c.Tax.Category.Code() != 1 {
		t.Errorf("códigos: doc %d cond %d", c.TaxID.DocType(), c.Tax.Category.Code())
	}
}

func TestDomicilioLegalRealSiNoHayFiscal(t *testing.T) {
	p := &a4.Persona{IDPersona: 27117096764, TipoPersona: "FISICA", TipoClave: "CUIL", EstadoClave: "ACTIVO", Nombre: "MARIA", Apellido: "FOULD",
		Domicilios: []a4.Domicilio{{TipoDomicilio: "LOCALES Y ESTABLECIMIENTOS", Direccion: "LOCAL 1"}, {TipoDomicilio: "LEGAL/REAL", Direccion: "ANDACOLLO 8", Localidad: "NEUQUEN"}}}
	c := customerFromA4(p)
	if c.Address.Street != "ANDACOLLO 8" || c.Address.City != "NEUQUEN" || c.TaxID.Type != CUIL || c.Name != "FOULD MARIA" {
		t.Errorf("cliente: %+v", c)
	}
	p.Domicilios = append(p.Domicilios, a4.Domicilio{TipoDomicilio: "FISCAL", Direccion: "FISCAL 1"})
	if c := customerFromA4(p); c.Address.Street != "FISCAL 1" {
		t.Errorf("debe preferir el fiscal: %+v", c.Address)
	}
}

func TestClassifyReglas(t *testing.T) {
	cat := &catRef{id: 9, desc: "A VENTAS"}
	social := &catRef{id: 100, desc: "A MONOTRIBUTO SOCIAL VENTAS"}
	cases := []struct {
		name    string
		f       facts
		want    Category
		decided bool
	}{
		{"inactiva", facts{kind: Person, vat: true}, Unknown, true},
		{"RI", facts{kind: Person, active: true, vat: true}, RegisteredVAT, true},
		{"exento", facts{kind: Person, active: true, vatExempt: true}, Exempt, true},
		{"monotributo", facts{kind: Person, active: true, monotax: true, category: cat}, Monotax, true},
		{"monotributo social", facts{kind: Person, active: true, monotax: true, category: social}, SocialMonotax, true},
		{"social por id", facts{kind: Person, active: true, monotax: true, category: &catRef{id: 61}}, SocialMonotax, true},
		{"constancia sin impuesto 20", facts{kind: Person, active: true, categoryOnly: true, category: cat}, Monotax, true},
		{"categoría sin impuesto 20", facts{kind: Person, active: true, category: cat}, Unknown, true},
		{"IVA y monotributo", facts{kind: Person, active: true, monotax: true, vat: true, category: cat}, Unknown, true},
		{"monotributo sin categoría", facts{kind: Person, active: true, monotax: true}, Unknown, true},
		{"nada", facts{kind: Person, active: true}, Unknown, false},
	}
	for _, c := range cases {
		got, reasons, decided := classify(c.f)
		if got != c.want || decided != c.decided || (got == Unknown && decided && len(reasons) == 0) {
			t.Errorf("%s: got %v %v %v", c.name, got, reasons, decided)
		}
	}
	if c, r := noTaxFallback(Person); c != FinalConsumer || r != nil {
		t.Error("persona sin impuestos → consumidor final")
	}
	if c, r := noTaxFallback(Company); c != Unknown || len(r) == 0 {
		t.Error("jurídica sin impuestos → dudoso")
	}
}

func TestCategoryCodigosYClases(t *testing.T) {
	// Tabla FEParamGetCondicionIvaReceptor del manual wsfev1.
	cases := []struct {
		cat     Category
		code    int
		classes string
	}{
		{RegisteredVAT, 1, "A C"}, {Exempt, 4, "B C"}, {FinalConsumer, 5, "B C 49"}, {Monotax, 6, "A C"},
		{SocialMonotax, 13, "A C"}, {NotSubject, 15, "B C"}, {PromotedIndependentWorker, 16, "A C"},
	}
	for _, c := range cases {
		if c.cat.Code() != c.code {
			t.Errorf("%v code %d", c.cat, c.cat.Code())
		}
		for _, cl := range []string{"A", "B", "C", "49"} {
			if got, want := c.cat.AllowedClass(cl), strings.Contains(" "+c.classes+" ", " "+cl+" "); got != want {
				t.Errorf("%v clase %s: %v", c.cat, cl, got)
			}
		}
	}
	if Unknown.AllowedClass("C") || Unknown.Description() != "Desconocida" {
		t.Error("Unknown")
	}
	b, _ := json.Marshal(TaxProfile{Category: SocialMonotax, Active: true})
	if string(b) != `{"category":"SocialMonotax","active":true}` {
		t.Errorf("json: %s", b)
	}
	var p TaxProfile
	if json.Unmarshal(b, &p); p.Category != SocialMonotax {
		t.Errorf("unmarshal: %+v", p)
	}
}

func TestNewFinalConsumerYDocType(t *testing.T) {
	c := NewFinalConsumer(0, "")
	if c.TaxID.DocType() != 99 || c.Tax.Category != FinalConsumer || c.TaxID.String() != "sin identificar" {
		t.Errorf("anónimo: %+v", c)
	}
	if c := NewFinalConsumer(12345678, "JUAN"); c.TaxID.DocType() != 96 || c.TaxID.Number != 12345678 {
		t.Errorf("con DNI: %+v", c)
	}
	if (TaxID{Type: CUIL}).DocType() != 86 || (TaxID{Type: CDI}).DocType() != 87 {
		t.Error("DocType CUIL/CDI")
	}
}

// --- servicio completo con servidores falsos ---

type fakeAuth struct{}

func (fakeAuth) Ticket(_ context.Context, s string) (*arca.Ticket, error) {
	return &arca.Ticket{Service: s, Token: "T", Sign: "S"}, nil
}

func fileServer(t *testing.T, path string, check func(string)) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if check != nil {
			check(string(b))
		}
		w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestServiceFindPorDNI(t *testing.T) {
	var asked []string
	svc := New(fakeAuth{}, Config{
		CUIT:          20436823658,
		A13URL:        fileServer(t, "../padron/a13/testdata/getIdPersonaListByDocumento.xml", nil),
		ConstanciaURL: fileServer(t, "../padron/constancia/testdata/getPersona_v2.xml", func(req string) { asked = append(asked, req) }),
		A4URL:         fileServer(t, "../padron/a4/testdata/getPersona.xml", nil),
	})
	list, err := svc.ByDNI(context.Background(), 11709676)
	if err != nil || len(list) != 2 || len(asked) != 2 {
		t.Fatalf("ByDNI: %+v %v (consultas %d)", list, err, len(asked))
	}
	if !strings.Contains(asked[0], "<idPersona>23117096769</idPersona>") || !strings.Contains(asked[1], "<idPersona>27117096764</idPersona>") {
		t.Errorf("CUITs consultadas: %v", asked)
	}
	if list[0].Tax.Category != Monotax || list[0].Address.Street == "" {
		t.Errorf("cliente: %+v", list[0])
	}
	var multi *MultipleError
	if _, err := svc.Find(context.Background(), "11.709.676"); !errors.As(err, &multi) || len(multi.Customers) != 2 {
		t.Errorf("Find DNI con 2 claves: %v", err)
	}
	if c, err := svc.Find(context.Background(), "20-00246012-3"); err != nil || c.Tax.Category != Monotax {
		t.Errorf("Find CUIT: %+v %v", c, err)
	}
}

func TestFindValidaciones(t *testing.T) {
	svc := New(fakeAuth{}, Config{ConstanciaURL: "http://127.0.0.1:0", A4URL: "http://127.0.0.1:0", A13URL: "http://127.0.0.1:0"})
	for _, in := range []string{"", "abc", "123", "20-00246012-4", "1234567890"} {
		if _, err := svc.Find(context.Background(), in); err == nil {
			t.Errorf("Find(%q) debería fallar", in)
		}
	}
}

func TestIsNotFound(t *testing.T) {
	if !isNotFound(&soap.Fault{String: "No existe persona con ese Id"}) || !isNotFound(&soap.Fault{String: "La Clave (CUIT/CUIL) consultada es inexistente"}) {
		t.Error("no reconoce no encontrado")
	}
	if isNotFound(&soap.Fault{String: "No es posible calcular el id AT"}) || isNotFound(errors.New("x")) {
		t.Error("falso positivo")
	}
	// ambos servicios dicen que no existe → ErrNotFound
	nf := &soap.Fault{String: "No existe persona con ese Id"}
	_, err := lookup(context.Background(), 20002460123,
		func(context.Context) (*constancia.PersonaReturn, error) { return nil, nf },
		func(context.Context) (*a4.PersonaReturn, error) { return nil, nf })
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("esperaba ErrNotFound: %v", err)
	}
}
