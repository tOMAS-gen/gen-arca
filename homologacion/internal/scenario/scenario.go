// Package scenario son las llamadas a la librería que corre el banco de pruebas.
// Cada función es un escenario reutilizable: los main de homologacion/<escenario> y homologacion/all
// las combinan.
package scenario

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	arca "github.com/tOMAS-gen/gen-arca"
	"github.com/tOMAS-gen/gen-arca/padron/a4"
	"github.com/tOMAS-gen/gen-arca/padron/constancia"

	"gen-arca-homologacion/internal/devkit"
)

// Dummy verifica el estado de los servicios (no requiere certificado).
func Dummy(k *devkit.Kit) {
	k.Run("a4.Dummy", "", nil, func(ctx context.Context, hc *http.Client) (any, error) {
		return a4.New(nil, a4.Config{Env: k.Env, HTTPClient: hc}).Dummy(ctx)
	})
	k.Run("constancia.Dummy", "", nil, func(ctx context.Context, hc *http.Client) (any, error) {
		return constancia.New(nil, constancia.Config{Env: k.Env, HTTPClient: hc}).Dummy(ctx)
	})
}

// Cert revisa el certificado local y pide (o reutiliza) un ticket WSAA por servicio.
// Guarda solo vencimientos, nunca token/sign.
func Cert(k *devkit.Kit) {
	k.Run("cert.Status", "", nil, func(context.Context, *http.Client) (any, error) {
		st, info, err := k.CertDir().Status(time.Now())
		return map[string]any{"state": st.String(), "info": info}, err
	})
	auth, _, err := k.Auth()
	if err != nil {
		k.Skip("wsaa.Ticket", "*", err)
		return
	}
	for _, svc := range []string{a4.Service, constancia.Service} {
		k.Run("wsaa.Ticket", svc, map[string]string{"service": svc}, func(ctx context.Context, _ *http.Client) (any, error) {
			t, err := auth.Ticket(ctx, svc)
			if err != nil {
				return nil, err
			}
			return map[string]any{"service": t.Service, "generationTime": t.GenerationTime, "expirationTime": t.ExpirationTime}, nil
		})
	}
}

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
		k.Run("a4.GetPersona", strconv.FormatInt(id, 10), map[string]int64{"idPersona": id, "cuitRepresentada": rep}, func(ctx context.Context, hc *http.Client) (any, error) {
			return a4.New(auth, a4.Config{Env: k.Env, CUITRepresentada: rep, HTTPClient: hc}).GetPersona(ctx, id)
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
	newClient := func(hc *http.Client) *constancia.Client {
		return constancia.New(auth, constancia.Config{Env: k.Env, CUITRepresentada: rep, HTTPClient: hc})
	}
	for _, id := range ids {
		k.Run("constancia.GetPersona", strconv.FormatInt(id, 10), map[string]int64{"idPersona": id, "cuitRepresentada": rep}, func(ctx context.Context, hc *http.Client) (any, error) {
			return newClient(hc).GetPersona(ctx, id)
		})
	}
	if len(ids) > 1 {
		k.Run("constancia.GetPersonaList", fmt.Sprintf("%s-%d", k.Set, len(ids)), map[string]any{"idPersona": ids, "cuitRepresentada": rep}, func(ctx context.Context, hc *http.Client) (any, error) {
			return newClient(hc).GetPersonaList(ctx, ids)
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
