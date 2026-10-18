package arca

import (
	"fmt"
	"strings"
	"time"
)

// DateTime es un time.Time que acepta los formatos xsd:dateTime que devuelve ARCA
// (con o sin milisegundos, con o sin zona horaria).
type DateTime struct{ time.Time }

var dateTimeLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02T15:04:05.999999999",
	"2006-01-02T15:04:05",
	"2006-01-02",
}

// argentina se usa cuando la fecha viene sin zona horaria.
var argentina = time.FixedZone("ART", -3*60*60)

// UnmarshalText implementa encoding.TextUnmarshaler.
func (d *DateTime) UnmarshalText(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" {
		d.Time = time.Time{}
		return nil
	}
	for _, l := range dateTimeLayouts {
		if t, err := time.ParseInLocation(l, s, argentina); err == nil {
			d.Time = t
			return nil
		}
	}
	return fmt.Errorf("arca: fecha inválida %q", s)
}

// MarshalText implementa encoding.TextMarshaler.
func (d DateTime) MarshalText() ([]byte, error) {
	if d.IsZero() {
		return nil, nil
	}
	return []byte(d.Format(time.RFC3339)), nil
}
