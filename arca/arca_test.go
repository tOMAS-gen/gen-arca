package arca

import (
	"encoding/xml"
	"testing"
	"time"
)

func TestValidCUIT(t *testing.T) {
	// CUITs de prueba publicadas por ARCA para homologación (datos-prueba-padron-a4.txt).
	for _, c := range []int64{20002307554, 20002460123, 20188192514, 20203032723, 20000000516} {
		if !ValidCUIT(c) {
			t.Errorf("ValidCUIT(%d) = false, want true", c)
		}
	}
	for _, c := range []int64{20002307555, 123, 0, 200023075540} {
		if ValidCUIT(c) {
			t.Errorf("ValidCUIT(%d) = true, want false", c)
		}
	}
}

func TestParseCUIT(t *testing.T) {
	got, err := ParseCUIT("20-00230755-4")
	if err != nil || got != 20002307554 {
		t.Fatalf("ParseCUIT = %d, %v", got, err)
	}
	if _, err := ParseCUIT("20-00230755-5"); err == nil {
		t.Fatal("esperaba error por dígito verificador")
	}
	if _, err := ParseCUIT("abc"); err == nil {
		t.Fatal("esperaba error por formato")
	}
}

func TestDateTimeFormats(t *testing.T) {
	cases := map[string]time.Time{
		"2016-12-02T11:12:37.087-03:00": time.Date(2016, 12, 2, 11, 12, 37, 87e6, argentina),
		"2010-10-30T12:00:00-03:00":     time.Date(2010, 10, 30, 12, 0, 0, 0, argentina),
		"2010-10-30T12:00:00":           time.Date(2010, 10, 30, 12, 0, 0, 0, argentina),
		"2010-10-30":                    time.Date(2010, 10, 30, 0, 0, 0, 0, argentina),
	}
	for in, want := range cases {
		var v struct {
			D DateTime `xml:"d"`
		}
		if err := xml.Unmarshal([]byte("<x><d>"+in+"</d></x>"), &v); err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if !v.D.Equal(want) {
			t.Errorf("%s: got %v want %v", in, v.D.Time, want)
		}
	}
	var bad DateTime
	if err := bad.UnmarshalText([]byte("30/10/2010")); err == nil {
		t.Error("esperaba error con formato inválido")
	}
}

func TestTicketValid(t *testing.T) {
	now := time.Now()
	tk := &Ticket{Token: "t", ExpirationTime: now.Add(time.Hour)}
	if !tk.Valid(now, 10*time.Minute) {
		t.Error("ticket vigente marcado como inválido")
	}
	if tk.Valid(now, 2*time.Hour) {
		t.Error("ticket dentro del margen marcado como válido")
	}
	var nilTk *Ticket
	if nilTk.Valid(now, 0) {
		t.Error("ticket nil marcado como válido")
	}
}

func TestIssuerEnvironment(t *testing.T) {
	for cn, want := range map[string]struct {
		env Environment
		ok  bool
	}{
		"Computadores Test": {Testing, true},
		"computadores test": {Testing, true},
		"Computadores":      {Production, true},
		"Otra AC":           {Testing, false},
		"":                  {Testing, false},
	} {
		if env, ok := IssuerEnvironment(cn); env != want.env || ok != want.ok {
			t.Errorf("IssuerEnvironment(%q) = %v, %v; quiero %v, %v", cn, env, ok, want.env, want.ok)
		}
	}
}
