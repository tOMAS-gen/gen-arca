// Package testhook es el único camino para que los tests de la librería apunten los
// servicios a un servidor falso.
//
// Las direcciones de ARCA son fijas: salen del ambiente y viven en cada paquete
// (URLTesting, URLProduction). Ningún programa que importe la librería puede cambiarlas.
// Las Config de los servicios tienen un campo TestHook *testhook.Hook, pero el paquete
// es interno: desde afuera del módulo no se puede importar, así que no se puede armar
// un Hook ni llamar a sus funciones. Hook no tiene campos ni métodos exportados, y su
// valor cero (o nil) no cambia nada: aunque alguien obtenga uno por reflexión, la
// librería sigue llamando a las direcciones oficiales.
//
// Alcance: protege frente a programas que importan la librería, que es el caso a
// cubrir. Go decide qué puede importar un paquete internal por la ruta, no por el
// módulo: un módulo cuya ruta empiece con github.com/tOMAS-gen/gen-arca/ sí podría
// importarlo, y quien forkea la librería o la compila con replace o go.work ya controla
// su código (podría cambiar las direcciones directamente). Un sistema que importa la
// librería no debe usar ese prefijo para su propio módulo.
//
// Es por instancia, no global: cada Config lleva el suyo y los tests corren en paralelo.
// Una build tag no alcanzaría: la puede prender quien compila el sistema que importa la
// librería.
package testhook

import "net/http"

// Service identifica a qué servicio de ARCA se le cambia la dirección.
type Service string

// Servicios con dirección propia.
const (
	WSAA       Service = "wsaa"
	WSFE       Service = "wsfe"
	A4         Service = "a4"
	Constancia Service = "constancia"
	A13        Service = "a13"
)

// Hook lleva lo que un test cambia. Sin campos exportados: se arma solo con las
// funciones de este paquete.
type Hook struct {
	urls map[Service]string
	wrap func(http.RoundTripper) http.RoundTripper
}

// URL devuelve un Hook que manda svc a url (además de lo que ya tuviera h, que no se
// modifica). h puede ser nil.
func URL(h *Hook, svc Service, url string) *Hook {
	out := clone(h)
	out.urls[svc] = url
	return out
}

// URLs es URL para varios servicios a la vez.
func URLs(h *Hook, urls map[Service]string) *Hook {
	out := clone(h)
	for svc, url := range urls {
		out.urls[svc] = url
	}
	return out
}

// Wrap devuelve un Hook cuyo transporte HTTP pasa por f: f recibe el transporte de la
// librería (TLS verificado) y devuelve el que se usa. Sirve para grabar el tráfico,
// descartar una respuesta o interceptar un pedido. Si h ya envolvía el transporte, f
// envuelve a ese. h no se modifica y puede ser nil.
func Wrap(h *Hook, f func(http.RoundTripper) http.RoundTripper) *Hook {
	out := clone(h)
	if prev := out.wrap; prev != nil {
		out.wrap = func(base http.RoundTripper) http.RoundTripper { return f(prev(base)) }
	} else {
		out.wrap = f
	}
	return out
}

// Wrapper devuelve la función que envuelve el transporte, o nil si h no la tiene.
func Wrapper(h *Hook) func(http.RoundTripper) http.RoundTripper {
	if h == nil {
		return nil
	}
	return h.wrap
}

// Endpoint devuelve la dirección que tiene que usar svc: la del Hook si un test la
// fijó, o la oficial. Con h nil devuelve siempre la oficial.
func Endpoint(h *Hook, svc Service, official string) string {
	if h != nil {
		if u, ok := h.urls[svc]; ok && u != "" {
			return u
		}
	}
	return official
}

func clone(h *Hook) *Hook {
	out := &Hook{urls: map[Service]string{}}
	if h != nil {
		out.wrap = h.wrap
		for k, v := range h.urls {
			out.urls[k] = v
		}
	}
	return out
}
