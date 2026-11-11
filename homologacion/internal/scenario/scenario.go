// Package scenario son las llamadas a la librería que corre el banco de pruebas.
// Cada función es un escenario reutilizable: los main de homologacion/<escenario> y homologacion/all
// las combinan.
package scenario

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/tOMAS-gen/gen-arca/arca"
	"github.com/tOMAS-gen/gen-arca/customers"
	"github.com/tOMAS-gen/gen-arca/internal/testhook"
	"github.com/tOMAS-gen/gen-arca/padron/a13"
	"github.com/tOMAS-gen/gen-arca/padron/a4"
	"github.com/tOMAS-gen/gen-arca/padron/constancia"
	"github.com/tOMAS-gen/gen-arca/wsaa"
	"github.com/tOMAS-gen/gen-arca/wsfe"

	"github.com/tOMAS-gen/gen-arca/homologacion/internal/devkit"
)

// Dummy verifica el estado de los servicios (no requiere certificado).
func Dummy(k *devkit.Kit) {
	k.Run("a4.Dummy", "", nil, func(ctx context.Context, hook *testhook.Hook) (any, error) {
		return a4.New(nil, a4.Config{Env: k.Env, TestHook: hook}).Dummy(ctx)
	})
	k.Run("constancia.Dummy", "", nil, func(ctx context.Context, hook *testhook.Hook) (any, error) {
		return constancia.New(nil, constancia.Config{Env: k.Env, TestHook: hook}).Dummy(ctx)
	})
	k.Run("a13.Dummy", "", nil, func(ctx context.Context, hook *testhook.Hook) (any, error) {
		return a13.New(nil, a13.Config{Env: k.Env, TestHook: hook}).Dummy(ctx)
	})
}

// Cert revisa el certificado local y pide (o reutiliza) un ticket WSAA por servicio.
// Guarda solo vencimientos, nunca token/sign.
func Cert(k *devkit.Kit) {
	k.Run("cert.Status", "", nil, func(context.Context, *testhook.Hook) (any, error) {
		st, info, err := k.CertDir().Status(time.Now())
		return map[string]any{"state": st.String(), "info": info}, err
	})
	auth, _, err := k.Auth()
	if err != nil {
		k.Skip("wsaa.Ticket", "*", err)
		return
	}
	for _, svc := range []string{a4.Service, constancia.Service, a13.Service, wsfe.Service} {
		k.Run("wsaa.Ticket", svc, map[string]string{"service": svc}, func(ctx context.Context, _ *testhook.Hook) (any, error) {
			t, err := auth.Ticket(ctx, svc)
			if err != nil {
				return nil, err
			}
			return map[string]any{"key": auth.Key(svc).String(), "service": t.Service, "generationTime": t.GenerationTime, "expirationTime": t.ExpirationTime}, nil
		})
	}
	// Otro cliente WSAA con el mismo certificado y la misma carpeta de tickets (otro
	// proceso, otra instancia): encuentra el ticket en el Store y no llama a WSAA.
	k.Expect("wsaa.Ticket", "compartido", map[string]string{"service": wsfe.Service}, "ticket del Store sin llamar a WSAA",
		func(out any, err error) error {
			if err != nil {
				return err
			}
			if m, _ := out.(map[string]any); m == nil || m["http"] != 0 {
				return fmt.Errorf("hubo llamadas a WSAA: %v", out)
			}
			return nil
		},
		func(ctx context.Context, hook *testhook.Hook) (any, error) {
			cfg, err := k.CertDir().WSAAConfig(k.Env)
			if err != nil {
				return nil, err
			}
			calls := 0
			cfg.TestHook = testhook.Wrap(hook, func(base http.RoundTripper) http.RoundTripper {
				return roundTripFunc(func(r *http.Request) (*http.Response, error) {
					calls++
					return base.RoundTrip(r)
				})
			})
			other, err := wsaa.New(cfg)
			if err != nil {
				return nil, err
			}
			t, err := other.Ticket(ctx, wsfe.Service)
			if err != nil {
				return nil, err
			}
			return map[string]any{"key": other.Key(wsfe.Service).String(), "expirationTime": t.ExpirationTime, "http": calls}, nil
		})
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// A4 consulta cada CUIT con padron/a4 GetPersona.
func A4(k *devkit.Kit) {
	ids, err := cuits(k)
	if err != nil {
		k.Skip("a4.GetPersona", "", err)
		return
	}
	auth, rep, err := k.Auth()
	if err != nil {
		k.Skip("a4.GetPersona", fmt.Sprintf("%d CUITs", len(ids)), err)
		return
	}
	if err := ticket(auth, a4.Service); err != nil {
		k.Fail("a4.GetPersona", fmt.Sprintf("%d CUITs", len(ids)), err)
		return
	}
	for _, id := range ids {
		k.Run("a4.GetPersona", strconv.FormatInt(id, 10), map[string]int64{"idPersona": id, "cuitRepresentada": rep}, func(ctx context.Context, hook *testhook.Hook) (any, error) {
			return a4.New(auth, a4.Config{Env: k.Env, CUITRepresentada: rep, TestHook: hook}).GetPersona(ctx, id)
		})
	}
}

// Constancia consulta cada CUIT con GetPersona y todas juntas con GetPersonaList.
func Constancia(k *devkit.Kit) {
	ids, err := cuits(k)
	if err != nil {
		k.Skip("constancia.GetPersona", "", err)
		return
	}
	auth, rep, err := k.Auth()
	if err != nil {
		k.Skip("constancia.*", fmt.Sprintf("%d CUITs", len(ids)), err)
		return
	}
	if err := ticket(auth, constancia.Service); err != nil {
		k.Fail("constancia.*", fmt.Sprintf("%d CUITs", len(ids)), err)
		return
	}
	newClient := func(hook *testhook.Hook) *constancia.Client {
		return constancia.New(auth, constancia.Config{Env: k.Env, CUITRepresentada: rep, TestHook: hook})
	}
	for _, id := range ids {
		k.Run("constancia.GetPersona", strconv.FormatInt(id, 10), map[string]int64{"idPersona": id, "cuitRepresentada": rep}, func(ctx context.Context, hook *testhook.Hook) (any, error) {
			return newClient(hook).GetPersona(ctx, id)
		})
	}
	if len(ids) > 1 {
		k.Run("constancia.GetPersonaList", fmt.Sprintf("%s-%d", k.Set, len(ids)), map[string]any{"idPersona": ids, "cuitRepresentada": rep}, func(ctx context.Context, hook *testhook.Hook) (any, error) {
			return newClient(hook).GetPersonaList(ctx, ids)
		})
	}
}

// ticket verifica una vez que WSAA da acceso al servicio (queda en caché), para no
// repetir el mismo rechazo de WSAA, que tarda varios segundos, en cada consulta.
func ticket(auth arca.TicketProvider, service string) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	_, err := auth.Ticket(ctx, service)
	return err
}

// cuits devuelve las CUITs de los argumentos o, si no hay, las del conjunto -set.
func cuits(k *devkit.Kit) ([]int64, error) {
	if len(k.Args) > 0 {
		var ids []int64
		for _, a := range k.Args {
			id, err := arca.ParseCUIT(a)
			if err != nil {
				return nil, err
			}
			ids = append(ids, id)
		}
		return ids, nil
	}
	if k.Env == arca.Production {
		return nil, fmt.Errorf("en producción indicar las CUITs por argumento (los datos de prueba son de homologación)")
	}
	ids, ok := TestCUITs(k.Set)
	if !ok {
		return nil, fmt.Errorf("-set desconocido %q", k.Set)
	}
	return ids, nil
}

// dniPrueba es el DNI del ejemplo del manual de A13 (devuelve dos claves).
const dniPrueba = 11709676

// A13 consulta GetPersonaV2 por CUIT y la búsqueda de claves por documento.
func A13(k *devkit.Kit) {
	ids, err := cuits(k)
	if err != nil {
		k.Skip("a13.GetPersonaV2", "", err)
		return
	}
	auth, rep, err := k.Auth()
	if err != nil {
		k.Skip("a13.*", fmt.Sprintf("%d CUITs", len(ids)), err)
		return
	}
	if err := ticket(auth, a13.Service); err != nil {
		k.Fail("a13.*", fmt.Sprintf("%d CUITs", len(ids)), err)
		return
	}
	newClient := func(hook *testhook.Hook) *a13.Client {
		return a13.New(auth, a13.Config{Env: k.Env, CUITRepresentada: rep, TestHook: hook})
	}
	for _, id := range ids {
		k.Run("a13.GetPersonaV2", strconv.FormatInt(id, 10), map[string]int64{"idPersona": id, "cuitRepresentada": rep}, func(ctx context.Context, hook *testhook.Hook) (any, error) {
			return newClient(hook).GetPersonaV2(ctx, id)
		})
	}
	k.Run("a13.GetIDsByDocument", strconv.Itoa(dniPrueba), map[string]int{"documento": dniPrueba}, func(ctx context.Context, hook *testhook.Hook) (any, error) {
		return newClient(hook).GetIDsByDocument(ctx, dniPrueba)
	})
}

// customerResult es lo que se guarda por cliente: el dato listo para facturar o,
// si la condición es dudosa, los datos obtenidos y los motivos (no cuenta como error).
type customerResult struct {
	Customer     customers.Customer `json:"customer"`
	Undetermined []string           `json:"undetermined,omitempty"`
}

func customerRun(c *customers.Customer, err error) (any, error) {
	var und *customers.UndeterminedError
	if errors.As(err, &und) {
		return customerResult{Customer: und.Customer, Undetermined: und.Reasons}, nil
	}
	if err != nil {
		return nil, err
	}
	return customerResult{Customer: *c}, nil
}

// Customers identifica cada CUIT con el adaptador y, si A13 está autorizado, busca por DNI.
func Customers(k *devkit.Kit) {
	ids, err := cuits(k)
	if err != nil {
		k.Skip("customers.ByTaxID", "", err)
		return
	}
	auth, rep, err := k.Auth()
	if err != nil {
		k.Skip("customers.*", fmt.Sprintf("%d CUITs", len(ids)), err)
		return
	}
	newSvc := func(hook *testhook.Hook) *customers.Service {
		return customers.New(auth, customers.Config{Env: k.Env, CUIT: rep, TestHook: hook})
	}
	for _, id := range ids {
		k.Run("customers.ByTaxID", strconv.FormatInt(id, 10), map[string]int64{"cuit": id}, func(ctx context.Context, hook *testhook.Hook) (any, error) {
			return customerRun(newSvc(hook).ByTaxID(ctx, id))
		})
	}
	// Locales y establecimientos (padrón A4). Puede que ninguna CUIT de prueba tenga: la
	// lista vacía también es ✓. Lo que importa es el texto exacto del tipo en producción
	// (-prod con la CUIT real).
	for _, id := range ids {
		k.Run("customers.Establishments", strconv.FormatInt(id, 10), map[string]int64{"cuit": id}, func(ctx context.Context, hook *testhook.Hook) (any, error) {
			return newSvc(hook).Establishments(ctx, id)
		})
	}
	if err := ticket(auth, a13.Service); err != nil {
		k.Skip("customers.ByDNI", strconv.Itoa(dniPrueba), err)
		return
	}
	// Find detecta qué dato es: CUIT con guiones, CUIL, y DNI. El manual de A13 muestra el
	// DNI de prueba con dos claves (MultipleError); en homologación resuelve a una sola.
	// Se aceptan las dos cosas.
	for _, id := range []string{"20-00246012-3", "20187908303"} {
		k.Run("customers.Find", id, map[string]string{"id": id}, func(ctx context.Context, hook *testhook.Hook) (any, error) {
			return customerRun(newSvc(hook).Find(ctx, id))
		})
	}
	k.Expect("customers.Find", strconv.Itoa(dniPrueba), map[string]int{"dni": dniPrueba}, "un cliente, o *customers.MultipleError si el DNI tiene varias claves",
		func(out any, err error) error {
			var me *customers.MultipleError
			if err == nil || errors.As(err, &me) {
				return nil
			}
			return err
		},
		func(ctx context.Context, hook *testhook.Hook) (any, error) {
			c, err := newSvc(hook).Find(ctx, strconv.Itoa(dniPrueba))
			var me *customers.MultipleError
			if errors.As(err, &me) {
				return map[string]any{"multiple": me.Customers, "undetermined": me.Undetermined}, err
			}
			return customerRun(c, err)
		})
	k.Run("customers.ByDNI", strconv.Itoa(dniPrueba), map[string]int{"dni": dniPrueba}, func(ctx context.Context, hook *testhook.Hook) (any, error) {
		list, err := newSvc(hook).ByDNI(ctx, dniPrueba)
		var out []customerResult
		for _, c := range list {
			out = append(out, customerResult{Customer: c})
		}
		var und *customers.UndeterminedError
		if errors.As(err, &und) {
			out = append(out, customerResult{Customer: und.Customer, Undetermined: und.Reasons})
			err = nil
		}
		return out, err
	})
}
