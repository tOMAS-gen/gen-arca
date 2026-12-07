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
		steps = append(steps, fmt.Sprintf("Menú «Agregar certificado a alias»: elegir el alias «%s», pegar el pedido completo en el cuadro de la solicitud y crear el certificado.", s.CommonName))
	} else {
		steps = append(steps, fmt.Sprintf("Menú «Nuevo Certificado»: en «Nombre simbólico del DN» escribir «%s», pegar el pedido completo en «Solicitud de certificado en formato PKCS#10» → «Crear DN y obtener certificado».", s.CommonName))
	}
	steps = append(steps, "Copiar todo el texto del cuadro «Resultado» (desde -----BEGIN CERTIFICATE----- hasta -----END CERTIFICATE-----) y pegarlo en el programa.")
	if !renew {
		for _, svc := range services {
			steps = append(steps, fmt.Sprintf("Menú «Crear autorización a servicio»: en «Nombre simbólico del DN» elegir el que termina en CN=%s, «CUIT representado» %d (los 11 números, sin guiones), en «Servicio al que desea acceder» elegir el que empieza con «%s -» → «Crear autorización de acceso».", s.CommonName, s.CUIT, svc))
		}
	}
	return steps
}

func productionSteps(s Subject, services []string, renew bool) []string {
	steps := []string{
		fmt.Sprintf("Ingresar a arca.gob.ar con clave fiscal (nivel 3) de quien administra la CUIT %s.", hyphenCUIT(s.CUIT)),
		"En Mis Servicios abrir «Administración de Certificados Digitales» (si no aparece: Administrador de Relaciones de Clave Fiscal → «Adherir servicio» → ARCA → Servicios interactivos → Administración de Certificados Digitales → Confirmar; cerrar sesión y volver a entrar).",
		fmt.Sprintf("Si pide elegir a quién representa, elegir CUIT %s.", hyphenCUIT(s.CUIT)),
	}
	if renew {
		steps = append(steps, fmt.Sprintf("En la lista de certificados, «Ver» en el alias «%s» → «Agregar certificado» → «Seleccionar archivo», elegir el archivo del pedido → «Agregar certificado».", s.CommonName))
	} else {
		steps = append(steps, fmt.Sprintf("«Agregar alias»: en «Alias» escribir «%s», «Seleccionar archivo» y elegir el archivo del pedido → «Agregar alias».", s.CommonName))
	}
	steps = append(steps, fmt.Sprintf("En el detalle del alias «%s», en la fila del certificado nuevo (estado VALIDO), el ícono de «Descargar» baja el certificado: cargarlo en el programa.", s.CommonName))
	if !renew {
		for _, svc := range services {
			steps = append(steps, fmt.Sprintf("Administrador de Relaciones de Clave Fiscal → «Nueva Relación»: en «Servicio» → «Buscar» → ARCA → WebServices → «%s»; en «Representante» → «Buscar» → en «Computador Fiscal» elegir «%s» → «Confirmar», y «Confirmar» de nuevo en la pantalla que sigue.", productionServiceName(svc), s.CommonName))
		}
	}
	return steps
}

// productionServiceName es el nombre con que el Administrador de Relaciones
// de producción lista cada web service (ARCA → WebServices); el código
// técnico si no se conoce.
func productionServiceName(svc string) string {
	switch svc {
	case "wsfe":
		return "Facturación Electrónica"
	case "wsfex":
		return "Factura electronica de exportacion"
	case "ws_sr_padron_a4":
		return "Servicio Consulta Padron A4"
	case "ws_sr_padron_a10":
		return "Servicio de consulta Padrón A10"
	case "ws_sr_padron_a13":
		return "Servicio Consulta Padron A13"
	case "ws_sr_constancia_inscripcion":
		return "Consulta de constancia de inscripción"
	}
	return svc
}

// hyphenCUIT escribe la CUIT como se lee: 20-18819251-4.
func hyphenCUIT(c int64) string {
	d := fmt.Sprintf("%011d", c)
	return d[:2] + "-" + d[2:10] + "-" + d[10:]
}
