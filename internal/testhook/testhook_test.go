package testhook

import (
	"reflect"
	"testing"
)

// Desde afuera del módulo no se puede importar este paquete, pero sí se puede tener un
// *Hook en la mano (es el tipo de un campo exportado) y llamar a sus métodos. Por eso
// Hook no tiene métodos ni campos exportados: todo pasa por funciones del paquete.
func TestHookSinNadaExportado(t *testing.T) {
	for _, typ := range []reflect.Type{reflect.TypeOf(Hook{}), reflect.TypeOf(&Hook{})} {
		if typ.NumMethod() != 0 {
			t.Errorf("%v tiene %d métodos exportados", typ, typ.NumMethod())
		}
	}
	typ := reflect.TypeOf(Hook{})
	for i := range typ.NumField() {
		if typ.Field(i).IsExported() {
			t.Errorf("campo exportado %s", typ.Field(i).Name)
		}
	}
}

// Un Hook armado por reflexión (valor cero) o nil no cambia ninguna dirección.
func TestValorCeroUsaLaOficial(t *testing.T) {
	zero := reflect.New(reflect.TypeOf(Hook{})).Interface().(*Hook)
	for _, h := range []*Hook{nil, zero, {}} {
		if got := Endpoint(h, WSFE, "https://oficial"); got != "https://oficial" {
			t.Errorf("Endpoint(%v) = %q", h, got)
		}
	}
}

func TestURLNoModificaElOriginal(t *testing.T) {
	a := URL(nil, WSFE, "http://a")
	b := URL(a, A4, "http://b")
	if Endpoint(a, A4, "o") != "o" || Endpoint(b, WSFE, "o") != "http://a" || Endpoint(b, A4, "o") != "http://b" {
		t.Errorf("a=%v b=%v", a, b)
	}
	c := URLs(b, map[Service]string{WSAA: "http://c"})
	if Endpoint(c, WSAA, "o") != "http://c" || Endpoint(b, WSAA, "o") != "o" {
		t.Errorf("URLs: b=%v c=%v", b, c)
	}
}
