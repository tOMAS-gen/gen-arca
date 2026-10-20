package wsaa

import "time"

// SetStaleLock cambia la antigüedad de un lock viejo en los tests y devuelve cómo restaurarla.
func SetStaleLock(d time.Duration) func() {
	old := staleLock
	staleLock = d
	return func() { staleLock = old }
}
