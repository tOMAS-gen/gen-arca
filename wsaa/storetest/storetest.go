// Package storetest es el test de contrato de wsaa.Store: lo corren MemoryStore y
// FileStore, y sirve para verificar una implementación propia (base de datos, Redis…).
//
//	func TestMiStore(t *testing.T) {
//		storetest.Run(t, func(t *testing.T) wsaa.Store { return NewMiStore(dbDePrueba(t)) })
//	}
package storetest

import (
	"context"
	"testing"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/wsaa"
)

// Run verifica el contrato de un Store: vacío devuelve nil, guarda y recupera un ticket
// con sus fechas, no mezcla claves (CUIT, ambiente, servicio), sobrescribe y, si el
// Store implementa wsaa.Locker, que el lock sea exclusivo.
func Run(t *testing.T, newStore func(t *testing.T) wsaa.Store) {
	t.Helper()
	ctx := context.Background()
	k := wsaa.Key{CUIT: 20000000516, Env: arca.Testing, Service: "wsfe"}
	ticket := func(k wsaa.Key, token string) *arca.Ticket {
		return &arca.Ticket{
			CUIT: k.CUIT, Env: k.Env, Service: k.Service, Token: token, Sign: "s-" + token,
			GenerationTime: time.Now().Round(time.Second), ExpirationTime: time.Now().Add(12 * time.Hour).Round(time.Second),
		}
	}

	t.Run("vacío devuelve nil sin error", func(t *testing.T) {
		s := newStore(t)
		if got, err := s.Load(ctx, k); got != nil || err != nil {
			t.Fatalf("Load en store vacío = %+v, %v; quiero nil, nil", got, err)
		}
	})
	t.Run("guarda y recupera", func(t *testing.T) {
		s := newStore(t)
		in := ticket(k, "t1")
		if err := s.Save(ctx, k, in); err != nil {
			t.Fatal(err)
		}
		out, err := s.Load(ctx, k)
		if err != nil || out == nil {
			t.Fatalf("Load = %+v, %v", out, err)
		}
		if out.Token != in.Token || out.Sign != in.Sign || out.Service != in.Service || out.CUIT != in.CUIT || out.Env != in.Env ||
			!out.ExpirationTime.Equal(in.ExpirationTime) || !out.GenerationTime.Equal(in.GenerationTime) {
			t.Fatalf("roundtrip: %+v, quiero %+v", out, in)
		}
	})
	t.Run("no mezcla claves", func(t *testing.T) {
		s := newStore(t)
		others := []wsaa.Key{
			{CUIT: 20000000516, Env: arca.Testing, Service: "ws_sr_padron_a4"},
			{CUIT: 20000000516, Env: arca.Production, Service: "wsfe"},
			{CUIT: 27000000016, Env: arca.Testing, Service: "wsfe"},
		}
		if err := s.Save(ctx, k, ticket(k, "mio")); err != nil {
			t.Fatal(err)
		}
		for _, o := range others {
			if got, err := s.Load(ctx, o); got != nil || err != nil {
				t.Errorf("Load(%s) = %+v, %v; quiero nil (clave distinta)", o, got, err)
			}
			if err := s.Save(ctx, o, ticket(o, "otro-"+o.Service)); err != nil {
				t.Fatal(err)
			}
		}
		if got, _ := s.Load(ctx, k); got == nil || got.Token != "mio" {
			t.Errorf("la clave original se pisó: %+v", got)
		}
	})
	t.Run("sobrescribe", func(t *testing.T) {
		s := newStore(t)
		for _, tok := range []string{"viejo", "nuevo"} {
			if err := s.Save(ctx, k, ticket(k, tok)); err != nil {
				t.Fatal(err)
			}
		}
		if got, _ := s.Load(ctx, k); got == nil || got.Token != "nuevo" {
			t.Errorf("Load = %+v, quiero el nuevo", got)
		}
	})
	t.Run("lock exclusivo", func(t *testing.T) {
		s := newStore(t)
		l, ok := s.(wsaa.Locker)
		if !ok {
			t.Skip("el Store no implementa wsaa.Locker")
		}
		unlock, err := l.Lock(ctx, k)
		if err != nil {
			t.Fatal(err)
		}
		short, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
		defer cancel()
		if _, err := l.Lock(short, k); err == nil {
			t.Fatal("el segundo Lock de la misma clave debería esperar hasta que venza el contexto")
		}
		other := wsaa.Key{CUIT: k.CUIT, Env: k.Env, Service: "otro"}
		if unlockOther, err := l.Lock(ctx, other); err != nil {
			t.Fatalf("otra clave no debería bloquearse: %v", err)
		} else {
			unlockOther()
		}
		unlock()
		if unlock2, err := l.Lock(ctx, k); err != nil {
			t.Fatalf("después de unlock debería poder tomarse: %v", err)
		} else {
			unlock2()
		}
	})
}
