package arca

import (
	"fmt"
	"strconv"
	"strings"
)

var cuitWeights = [10]int64{5, 4, 3, 2, 7, 6, 5, 4, 3, 2}

// ValidCUIT valida longitud (11 dígitos) y dígito verificador de una CUIT/CUIL.
func ValidCUIT(cuit int64) bool {
	if cuit < 10_000_000_000 || cuit > 99_999_999_999 {
		return false
	}
	verifier := cuit % 10
	body := cuit / 10
	var sum int64
	for i := 9; i >= 0; i-- {
		sum += (body % 10) * cuitWeights[i]
		body /= 10
	}
	dv := 11 - sum%11
	switch dv {
	case 11:
		dv = 0
	case 10:
		dv = 9
	}
	return dv == verifier
}

// ParseCUIT acepta "20-12345678-9" o "20123456789" y valida el dígito verificador.
func ParseCUIT(s string) (int64, error) {
	clean := strings.NewReplacer("-", "", " ", "", ".", "").Replace(s)
	n, err := strconv.ParseInt(clean, 10, 64)
	if err != nil || len(clean) != 11 {
		return 0, fmt.Errorf("arca: CUIT inválida %q", s)
	}
	if !ValidCUIT(n) {
		return 0, fmt.Errorf("arca: CUIT %q con dígito verificador incorrecto", s)
	}
	return n, nil
}
