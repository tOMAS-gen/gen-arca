package cert

import (
	"fmt"

	"github.com/tOMAS-gen/gen-arca/arca"
)

// PortalSteps devuelve los pasos manuales en el portal de ARCA para obtener el
// certificado del CSR generado por Init y autorizarlo a los servicios dados.
// Es lo único que no se puede automatizar: requiere clave fiscal.
// renew indica que ya existe el alias y solo se pide un certificado nuevo.
func PortalSteps(env arca.Environment, s Subject, services []string, renew bool) []string {
	if env == arca.Production {
		return productionSteps(s, services, renew)
	}
	return testingSteps(s, services, renew)
}

func testingSteps(s Subject, services []string, renew bool) []string {
	steps := []string{
		"Ingresar a arca.gob.ar con clave fiscal de persona física (nivel 2 o más).",
		"Si WSASS no aparece en Mis Servicios: Administrador de Relaciones de Clave Fiscal → Adherir servicio → Servicios interactivos → WSASS → Confirmar; cerrar sesión y volver a entrar.",
		"Abrir WSASS - Autogestión Certificados Homologación.",
	}
	if renew {
		steps = append(steps, fmt.Sprintf("Menú «Agregar Certificado a Alias»: elegir el alias «%s» y pegar el CSR completo.", s.CommonName))
	} else {
		steps = append(steps, fmt.Sprintf("Menú «Nuevo Certificado»: nombre simbólico (alias) «%s», pegar el CSR completo → «Crear DN y obtener certificado».", s.CommonName))
	}
	steps = append(steps, "Copiar el certificado que muestra (desde -----BEGIN CERTIFICATE----- hasta -----END CERTIFICATE-----) e importarlo.")
	if !renew {
		for _, svc := range services {
			steps = append(steps, fmt.Sprintf("Menú «Crear Autorización a Servicio»: alias «%s», CUIT representada %d (son los 11 números, sin guiones), servicio %s → Crear.", s.CommonName, s.CUIT, svc))
		}
	}
	return steps
}

func productionSteps(s Subject, services []string, renew bool) []string {
	steps := []string{
		fmt.Sprintf("Ingresar a arca.gob.ar con clave fiscal (nivel 3) de quien administra la CUIT %s.", hyphenCUIT(s.CUIT)),
		"Abrir «Administración de Certificados Digitales» (si no aparece: Administrador de Relaciones → Adherir servicio → ARCA → Administración de Certificados Digitales).",
		fmt.Sprintf("Elegir el representado CUIT %s.", hyphenCUIT(s.CUIT)),
	}
	if renew {
		steps = append(steps, fmt.Sprintf("En el alias «%s»: «Agregar Certificado» y subir el archivo csr.pem.", s.CommonName))
	} else {
		steps = append(steps, fmt.Sprintf("«Agregar alias»: alias «%s» y subir el archivo csr.pem.", s.CommonName))
	}
	steps = append(steps, "Ver el detalle del alias → «Descargar» el certificado (.crt) e importarlo.")
	if !renew {
		for _, svc := range services {
			steps = append(steps, fmt.Sprintf("Administrador de Relaciones de Clave Fiscal → «Nueva Relación»: representado %s → Buscar → ARCA → WebServices → %s; representante: computador fiscal «%s» → Confirmar.", hyphenCUIT(s.CUIT), svc, s.CommonName))
		}
	}
	return steps
}

// hyphenCUIT escribe la CUIT como se lee: 20-18819251-4.
func hyphenCUIT(c int64) string {
	d := fmt.Sprintf("%011d", c)
	return d[:2] + "-" + d[2:10] + "-" + d[10:]
}
