---
source_url: https://www.afip.gob.ar/ws/documentacion/catalogo.asp
title: "Catálogo de otros WS de negocio disponibles - Documentación - WEB SERVICES SOAP | ARCA"
fetched: 2026-10-17
---

# Documentación — Manuales y herramientas de uso

Menú de contenidos

---

- [Arquitectura](arquitectura-general.md)
- [Certificados](certificados.md)
- [WSAA](wsaa.md)
- [Autoridades certificantes](autoridades-certificantes.md)
- [WS factura electrónica](ws-factura-electronica.md)
- [Catálogo](catalogo.md)
- [Cronograma TLS](cronograma-TLS.md)
- [Servicios migrados](servicios-migrados.md)

## Catálogo de otros WS de negocio disponibles

A continuación se muestra el catálogo de WSN que ofrece ARCA. Seleccione el que le interese para ver la documentación disponible para el programador.

**IMPORTANTE:** Para usar ciertos servicios se requieren autorizaciones y acuerdos especiales con ARCA.

AGR (Reproweb)

- [Manual para el desarrollador V1.0](../assets/pdf/agrREPROWEB__manual_desarrollador_wsagr.pdf) · [MD](../pdf-md/agrREPROWEB__manual_desarrollador_wsagr/agrREPROWEB__manual_desarrollador_wsagr.md)
- [Resolución General N° 4035](http://biblioteca.afip.gob.ar/dcp/REAG01004035_2017_04_27)

Automatización Res. Revocación A.P.E. (Obras Sociales)

Webservice para envío automático por parte del organismo A.P.E. del Ministerio de Salud, de las Resoluciones de Revocación emitidas para el cobro de deudas que mantienen las Obras Sociales con dicho organismo. Estas RR son procesadas internamente por el sistema S.T.E. (Sistema de Transferencias Externas) que se encarga de retener de la distribución previsional de cada O.S. los fondos adeudados y transferirlos al A.P.E. a través de Notas de Transferencia enviadas al B.N.A. La funcionalidad descripta está reglamentada por el Decreto 213/04.

- [Decreto 213/04](http://biblioteca.afip.gob.ar/dcp/DEC_C_000213_2004_02_19)

Bonos Fiscales Electrónicos (WSBFE)

Permite la autorización de comprobantes electrónicos, a fin de gestionar los Bonos en la Secretaría de Industria según RG 2557.

- [Manual para el desarrollador](../assets/pdf/WSBFE__WSBFE%20-%20Manual%20para%20el%20desarrollador_V1_1.pdf)
- [Guia Adicional para el programador](../assets/pdf/WSBFE__WSBFE-GuiaAdicionalParaElProgramador.pdf) · [MD](../pdf-md/WSBFE__WSBFE-GuiaAdicionalParaElProgramador/WSBFE__WSBFE-GuiaAdicionalParaElProgramador.md)

**Ejemplos:**

[![ejemplo .NET](../assets/img/documentacion__images__NET80.jpg)](../assets/files/WSBFE__ejemplos__wsbfe_cliente_dotnet2-13.04.24.zip)

Carta de Porte Electrónica (WSCPE)

Manual del desarrollador:

- [Versión 2.2.1](../assets/pdf/documentos__manual-wscpe.pdf) · [MD](../pdf-md/documentos__manual-wscpe/documentos__manual-wscpe.md)

Certificados DNRPA (WSCTA)

Permite la consulta por parte de la Dirección Nacional de los Registros de la Propiedad Automotor de los certificados CETA (Certificado de Transferencia de Automotores).

- [Manual para el desarrollador](../assets/pdf/WSCTA__WSCTA-ManualParaElDesarrollador.pdf) · [MD](../pdf-md/WSCTA__WSCTA-ManualParaElDesarrollador/WSCTA__WSCTA-ManualParaElDesarrollador.md)
- [README](../assets/files/WSCTA__README.txt)

**Ejemplos:**

[![PHP icono](../assets/img/documentacion__images__PHP80.jpg)](../assets/files/WSCTA__ejemplos__wscta-client-php.zip "ejemplo Certificados DNRPA (WSCTA) PHP")

Constatación de Comprobantes (WSCDCV1)

Esta funcionalidad le permitirá verificar en forma dinámica si los comprobantes recibidos se encuentran autorizados por ARCA.

- [Manual para el desarrollador - V. 0.4](../assets/pdf/WSCDCV1__WSCDC-manual-desarrollador-v4.pdf) · [MD](../pdf-md/WSCDCV1__WSCDC-manual-desarrollador-v4/WSCDCV1__WSCDC-manual-desarrollador-v4.md)
- [Manual para el desarrollador - V. 0.3](../assets/pdf/WSCDCV1__WSCDC_manual_desarrollador_v.3.pdf) · [MD](../pdf-md/WSCDCV1__WSCDC_manual_desarrollador_v.3/WSCDCV1__WSCDC_manual_desarrollador_v.3.md)
- [Manual para el desarrollador - V. 0.2](../assets/pdf/WSCDCV1__WSCDC_manual_desarrollador_v.2.pdf) · [MD](../pdf-md/WSCDCV1__WSCDC_manual_desarrollador_v.2/WSCDCV1__WSCDC_manual_desarrollador_v.2.md)
- [Manual para el desarrollador - V. 0.1](../assets/pdf/WSCDCV1__ManualDelDesarrolladorWSCDCV1.pdf) · [MD](../pdf-md/WSCDCV1__ManualDelDesarrolladorWSCDCV1/WSCDCV1__ManualDelDesarrolladorWSCDCV1.md)

Consulta a Padrón Constancia de Inscripción (ws\_sr\_constancia\_inscripcion)

Consulta a Padrón Constancia de Inscripción. El servicio de Consulta de la Constancia de Inscripción de Padrón, antes llamado de Alcance 5 (ws\_sr\_padron\_a5), permite que un organismo externo acceda a los datos de la constancia de un contribuyente registrado en el Padrón de ARCA.

La adhesión de un contribuyente al Régimen de Declaración Jurada Simplificada del Impuesto a las Ganancias, se consigna a través la una caracterización (Caracterización 639). La misma se visualiza con los siguientes datos, establecidos por el art 2 del anexo del Dto 93/26:

- idCaracterizacion: 639
- descripción Caracterizacion: GANANCIAS SIMPLIFICADA LEY 27.779
- periodo: el período fiscal desde el cual se ejerció la opción de adhesión
- fecha Solicitud: la fecha de ejercicio de la opción de adhesión

**¡IMPORTANTE!: A partir del 11/2/2026 el método getPersona\_v2 incorpora un nuevo tag opcional denominado fechaSolicitud dentro de caracterización.**

- [Manual para el desarrollador - V.4.1](../assets/pdf/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf) · [MD](../pdf-md/WSCI__manual_ws_sr_ws_constancia_inscripcion/WSCI__manual_ws_sr_ws_constancia_inscripcion.md)

Consulta a Padrón Alcance 4 (ws\_sr\_padron\_a4)

Servicio de Consulta de Padrón Alcance 4. El servicio de Consulta de Padrón Alcance 4 permite acceder a los datos de un contribuyente registrado en el Padrón de ARCA. Este WS se puede utilizar para acceder a datos de un contribuyente relacionados con su situación tributaria. Ejemplo: impuestos y regímenes en los que está inscripto.

- [Manual para el desarrollador - v.1.3](../assets/pdf/ws_sr_padron_a4__manual_ws_sr_padron_a4_v1.3.pdf) · [MD](../pdf-md/ws_sr_padron_a4__manual_ws_sr_padron_a4_v1.3/ws_sr_padron_a4__manual_ws_sr_padron_a4_v1.3.md)
- [Datos para pruebas en el ambiente de testing](../assets/files/ws_sr_padron_a4__datos-prueba-padron-a4.txt)

Consulta a Padrón Alcance 5 (ws\_sr\_padron\_a5)

Servicio de Consulta de Padrón Alcance 5. El servicio de Consulta de Padrón Alcance 5 está deprecado. Es reemplazado por la consulta a Padrón Constancia de Inscripción (ws\_sr\_constancia\_inscripcion).

Consulta a Padrón Alcance 10 (ws\_sr\_padron\_a10)

Servicio de Consulta de Padrón Alcance 10. El servicio de Consulta de Padrón Alcance 10 permite acceder a los datos de un contribuyente registrado en el Padrón de ARCA, en su versión mínima. Este WS se puede utilizar para acceder a datos resumidos de un contribuyente.

- [Manual para el desarrollador - V. 1.2](../assets/pdf/ws_sr_padron_a10__manual_ws_sr_padron_a10_v1.2.pdf) · [MD](../pdf-md/ws_sr_padron_a10__manual_ws_sr_padron_a10_v1.2/ws_sr_padron_a10__manual_ws_sr_padron_a10_v1.2.md)

Consulta a Padrón Alcance 13 (ws\_sr\_padron\_a13)

- [Manual para el desarrollador v 1.4](../assets/pdf/ws-padron-a13__manual-ws-sr-padron-a13-v1.4.pdf) · [MD](../pdf-md/ws-padron-a13__manual-ws-sr-padron-a13-v1.4/ws-padron-a13__manual-ws-sr-padron-a13-v1.4.md)

Consulta a Padrón Alcance 100 (ws\_sr\_padron\_a100)

Servicio de Consulta de Padrón Alcance 100. El servicio de Consulta de parámetros del Sistema Registral o Padrón, Alcance 100, permite obtener todos los registros de una tabla específica de parámetros de ARCA.

- [Manual para el desarrollador - V. 2.1](../assets/pdf/ws_sr_padron_a100__manual_ws_sr_padron_a100_v2.1.pdf) · [MD](../pdf-md/ws_sr_padron_a100__manual_ws_sr_padron_a100_v2.1/ws_sr_padron_a100__manual_ws_sr_padron_a100_v2.1.md)

Consulta a Padrón Nivel 3 y Nivel 10

Los servicios de consulta de Padrón N3 y N10 están deprecados. Se reemplazaron por los Servicios WS A 4 y WS A 10 respectivamente

Consultas de comprobantes sujetos a la Ley de Economía del Conocimiento

Información de facturación electrónica relacionada a sujetos beneficiarios de la Ley de Economía del Conocimiento.

- [Manual del desarrollador](../assets/pdf/wscec__manual-wscec.pdf) · [MD](../pdf-md/wscec__manual-wscec/wscec__manual-wscec.md)

Consulta de contribuyentes apócrifos

Manual del desarrollador:

- [Versión 1.09](../assets/pdf/wsapoc__ManualUsuario-1.0.9.pdf) · [MD](../pdf-md/wsapoc__ManualUsuario-1.0.9/wsapoc__ManualUsuario-1.0.9.md)

Consulta servicio de deuda proveedores del Estado (sud\_contrataciones)

El servicio de consulta de deuda para contrataciones del estado permite que un organismo externo pueda verificar si el contribuyente que actúa como proveedor del estado tiene o no deuda.

- [Manual para el desarrollador V1.0](../assets/pdf/SudContrataciones__manual_sud_contrataciones.pdf) · [MD](../pdf-md/SudContrataciones__manual_sud_contrataciones/SudContrataciones__manual_sud_contrataciones.md)

Consulta servicio de deuda (sud\_restricciones)

El servicio de consulta de deuda por CUIT permite a un organismo externo verificar si el contribuyente tiene o no deuda. El uso de este servicio está reservado a entidades bancarias.

- [Manual para el desarrollador V1.3](../assets/pdf/SudRestricciones__manual_sud_restricciones_1.3.pdf) · [MD](../pdf-md/SudRestricciones__manual_sud_restricciones_1.3/SudRestricciones__manual_sud_restricciones_1.3.md)
- [Manual para el desarrollador V1.2](../assets/pdf/SudRestricciones__manual_sud_restricciones_1.2.pdf) · [MD](../pdf-md/SudRestricciones__manual_sud_restricciones_1.2/SudRestricciones__manual_sud_restricciones_1.2.md)
- [Manual para el desarrollador V1.1](../assets/pdf/SudRestricciones__manual_sud_restricciones_1.1.pdf) · [MD](../pdf-md/SudRestricciones__manual_sud_restricciones_1.1/SudRestricciones__manual_sud_restricciones_1.1.md)
- [Manual para el desarrollador V1.0](../assets/pdf/SudRestricciones__manual_sud_restricciones_1.0.pdf) · [MD](../pdf-md/SudRestricciones__manual_sud_restricciones_1.0/SudRestricciones__manual_sud_restricciones_1.0.md)

Consumir Comunicaciones de Ventanilla Electrónica (WSCCOMU)

Permite consultar las comunicaciones que fueron publicadas en el sistema Ventanilla Electrónica.

- [Manual para el desarrollador](../assets/pdf/WSCComu__vecuwsconcomunicaciones.pdf) · [MD](../pdf-md/WSCComu__vecuwsconcomunicaciones/WSCComu__vecuwsconcomunicaciones.md)

Creación de VEPs para entidades externas (WSCREATEVEP)

DEPRECADO. Reemplazado por setiws-pago-api

- [Manual para el desarrollador](../assets/pdf/WSCREATEVEP__ManualParaElDesarrolladorDelCreateVEPwebService.pdf) · [MD](../pdf-md/WSCREATEVEP__ManualParaElDesarrolladorDelCreateVEPwebService/WSCREATEVEP__ManualParaElDesarrolladorDelCreateVEPwebService.md)

Creación de VEPs para organismos externos (SETIWS-PAGO-API)

API de pagos para que otros organismos puedan crear VEPs, enviarlos a las entidades de pago y consultarlos

- [Manual para el desarrollador](../assets/pdf/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api.pdf) · [MD](../pdf-md/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api.md)
- [Anexo vep F. 3012](../assets/pdf/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf) · [MD](../pdf-md/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.md)

JAZA Service

- [Manual para el desarrollador V. 1.0.5](../assets/pdf/juegosdeazar__documentos__Web_Service_JAZA_20240122_v1.0.5.pdf) · [MD](../pdf-md/juegosdeazar__documentos__Web_Service_JAZA_20240122_v1.0.5/juegosdeazar__documentos__Web_Service_JAZA_20240122_v1.0.5.md)
- [Manual para el desarrollador V. 1.0.4](../assets/pdf/juegosdeazar__documentos__WebServiceJAZA.pdf) · [MD](../pdf-md/juegosdeazar__documentos__WebServiceJAZA/juegosdeazar__documentos__WebServiceJAZA.md)

Lechería - Liquidación Mensual Única (WSLUM)

- [Manual para el desarrollador V1.4](../assets/pdf/wslum__manual_wslum1.4.pdf) · [MD](../pdf-md/wslum__manual_wslum1.4/wslum__manual_wslum1.4.md)
- [Manual para el desarrollador V1.3](../assets/pdf/wslum__manual_wslum1.3.pdf) · [MD](../pdf-md/wslum__manual_wslum1.3/wslum__manual_wslum1.3.md)

Liquidación de Caña de Azúcar (WSLCA)

- [Manual para el desarrollador](../assets/pdf/WSLCA__manual_wslca.pdf) · [MD](../pdf-md/WSLCA__manual_wslca/WSLCA__manual_wslca.md)

Liquidación de Tabaco Verde (WSLTV)

- [Manual para el desarrollador V 1.4](../assets/pdf/tabaco__manual-wsltv-1.4.pdf) · [MD](../pdf-md/tabaco__manual-wsltv-1.4/tabaco__manual-wsltv-1.4.md)
- [Manual para el desarrollador V 1.3](../assets/pdf/tabaco__manual_wsltv_1.3.pdf) · [MD](../pdf-md/tabaco__manual_wsltv_1.3/tabaco__manual_wsltv_1.3.md)
- [Manual para el desarrollador V 1.2](../assets/pdf/tabaco__manual_wsltv_1.2.pdf) · [MD](../pdf-md/tabaco__manual_wsltv_1.2/tabaco__manual_wsltv_1.2.md)
- [Manual para el desarrollador V 1.1](../assets/pdf/tabaco__manual_wsltv_1.1.pdf) · [MD](../pdf-md/tabaco__manual_wsltv_1.1/tabaco__manual_wsltv_1.1.md)
- [Manual para el desarrollador V 1.0](../assets/pdf/tabaco__manual_wsltv_1.0.pdf) · [MD](../pdf-md/tabaco__manual_wsltv_1.0/tabaco__manual_wsltv_1.0.md)

Liquidación Primaria de Granos (WSLPG)

- [Manual para el desarrollador V. 1.25](../assets/pdf/WSLiquiGranos__manual-wslpg.pdf) · [MD](../pdf-md/WSLiquiGranos__manual-wslpg/WSLiquiGranos__manual-wslpg.md)

**Ejemplos:**

[![icono .NET](../assets/img/documentacion__images__NET80.jpg)](../assets/files/WSLiquiGranos__wslpg%20_cliente_dotnet2-13.04.16.zip "ejemplo Liquidación Primaria de Granos (WSLPG) .net")

Liquidación Sector Pecuario (WSLSP)

- [README](../assets/files/WSLSP__README.txt)
- [Manual para el desarrollador V.2.0.6.](../assets/pdf/WSLSP__manual_wslsp_2.0.6.pdf) · [MD](../pdf-md/WSLSP__manual_wslsp_2.0.6/WSLSP__manual_wslsp_2.0.6.md)
- [Manual para el desarrollador V.2.0.5.](../assets/pdf/WSLSP__manual_wslsp_2.0.5.pdf) · [MD](../pdf-md/WSLSP__manual_wslsp_2.0.5/WSLSP__manual_wslsp_2.0.5.md)
- [Manual para el desarrollador V.2.0.4.](../assets/pdf/WSLSP__manual-wslsp-2.0.4.pdf) · [MD](../pdf-md/WSLSP__manual-wslsp-2.0.4/WSLSP__manual-wslsp-2.0.4.md)
- [Manual para el desarrollador V.2.0.3](../assets/pdf/WSLSP__manual_wslsp_2.0.3.pdf) · [MD](../pdf-md/WSLSP__manual_wslsp_2.0.3/WSLSP__manual_wslsp_2.0.3.md)
- [Manual para el desarrollador V 2.0.0](../assets/pdf/WSLSP__manual-wslsp-2.0.0.pdf) · [MD](../pdf-md/WSLSP__manual-wslsp-2.0.0/WSLSP__manual-wslsp-2.0.0.md)
- [Manual para el desarrollador V. 1.7.1](../assets/pdf/WSLSP__manual_wslsp_1.7.1.pdf) · [MD](../pdf-md/WSLSP__manual_wslsp_1.7.1/WSLSP__manual_wslsp_1.7.1.md)
- [Manual para el desarrollador V. 1.7](../assets/pdf/WSLSP__manual_wslsp_1.7.pdf) · [MD](../pdf-md/WSLSP__manual_wslsp_1.7/WSLSP__manual_wslsp_1.7.md)
- [Manual para el desarrollador V. 1.6](../assets/pdf/WSLSP__manual_wslsp_1.6.pdf) · [MD](../pdf-md/WSLSP__manual_wslsp_1.6/WSLSP__manual_wslsp_1.6.md)
- [Manual para el desarrollador V. 1.5](../assets/pdf/WSLSP__manual_wslsp_1.5.pdf) · [MD](../pdf-md/WSLSP__manual_wslsp_1.5/WSLSP__manual_wslsp_1.5.md)
- [Manual para el desarrollador V. 1.4.1](../assets/pdf/WSLSP__manual_wslsp_1.4.1.pdf) · [MD](../pdf-md/WSLSP__manual_wslsp_1.4.1/WSLSP__manual_wslsp_1.4.1.md)
- [Manual para el desarrollador V. 1.4](../assets/pdf/WSLSP__manual_wslsp_1.4.pdf) · [MD](../pdf-md/WSLSP__manual_wslsp_1.4/WSLSP__manual_wslsp_1.4.md)
- [Manual para el desarrollador V. 1.3](../assets/pdf/WSLSP__manual_wslsp_1.3.pdf) · [MD](../pdf-md/WSLSP__manual_wslsp_1.3/WSLSP__manual_wslsp_1.3.md)
- [Manual para el desarrollador V. 1.2](../assets/pdf/WSLSP__manual_wslsp_1.2.pdf) · [MD](../pdf-md/WSLSP__manual_wslsp_1.2/WSLSP__manual_wslsp_1.2.md)
- [Manual para el desarrollador V. 1.1](../assets/pdf/WSLSP__manual_wslsp_1.1.pdf) · [MD](../pdf-md/WSLSP__manual_wslsp_1.1/WSLSP__manual_wslsp_1.1.md)
- [Manual para el desarrollador V. 1.0](../assets/pdf/WSLSP__manual_wslsp_1.0.pdf) · [MD](../pdf-md/WSLSP__manual_wslsp_1.0/WSLSP__manual_wslsp_1.0.md)

Mi Argentina WS

Servicio desarrollado para la aplicación móvil “MiArgentina”, que permite incorporar datos relacionados con la vida laboral del trabajador en esa aplicación.

- [Manual para el desarrollador](../assets/pdf/Mi-argentina__MiArgentina-Webservice-Manual-del-Desarrollador-v2.2.pdf) · [MD](../pdf-md/Mi-argentina__MiArgentina-Webservice-Manual-del-Desarrollador-v2.2/Mi-argentina__MiArgentina-Webservice-Manual-del-Desarrollador-v2.2.md)

Operación de Seguros de Caución (WSSEG)

Permite la autorización de comprobantes (cabecera y montos globales) para Facturación Electrónica para las empresas que emiten Seguros de Caución según RG 2668.

- [Guía Adicional Para El Programador](../assets/pdf/WSSEG__WSSEG-GuiaAdicionalParaElProgramador.pdf) · [MD](../pdf-md/WSSEG__WSSEG-GuiaAdicionalParaElProgramador/WSSEG__WSSEG-GuiaAdicionalParaElProgramador.md)
- [Manual para el desarrollador](../assets/pdf/documentacion__manuales__WSSEG-ManualParaElDesarrollador_ARCA.pdf) · [MD](../pdf-md/documentacion__manuales__WSSEG-ManualParaElDesarrollador_ARCA/documentacion__manuales__WSSEG-ManualParaElDesarrollador_ARCA.md)
- [F 136 - Motivos](../assets/files/WSSEG__F136_MOTIVOS.txt)
- [README](../assets/files/WSSEG__README.txt)

**Ejemplos:**

[![Icono PHP](../assets/img/documentacion__images__PHP80.jpg)](../assets/files/WSSEG__ejemplos__wsseg-client-php.zip "ejemplo Operación de Seguros de Caución (WSSEG)")

Presentación de DDJJ

Permite automatizar la presentación de DDJJ

- [Manual para el desarrollador](../assets/pdf/wsddjj__WSPresentaciondeDDJJManualparaelDesarrollador.pdf) · [MD](../pdf-md/wsddjj__WSPresentaciondeDDJJManualparaelDesarrollador/wsddjj__WSPresentaciondeDDJJManualparaelDesarrollador.md)

Régimen Percepción IVA

Permite la consulta de la situación fiscal de los sujetos pasibles del Régimen especial de ingreso de IVA establecido en la Resolución General N°5.319/2023, por parte de los responsables obligados a actuar como agentes de percepción - titulares y/o administradores de “plataformas digitales” definidos en la citada resolución.

- [Manual para el desarrollador](../assets/pdf/documentacion__manuales__manualdesarrolladorWSRGIVA.pdf) · [MD](../pdf-md/documentacion__manuales__manualdesarrolladorWSRGIVA/documentacion__manuales__manualdesarrolladorWSRGIVA.md)
- [Resolución General N° 5319/23](http://biblioteca.afip.gob.ar/dcp/REAG01005319_2023_01_19)

**Ejemplos:**

![Icono PHP](../assets/img/documentacion__images__PHP80.jpg)

Régimen Tabacalero (WSTABACO)

- [Manual para el desarrollador V 1.0](../assets/pdf/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf) · [MD](../pdf-md/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.md)

Registro de Beneficios Fiscales en el Impuesto sobre los Créditos y Débitos en Cuentas Bancarias y Otras (WSICDB)

- [Manual para el Desarrollador V1.2 (21/12/2016)](../assets/pdf/registroICBD__manual_wsicdb1.2.pdf) · [MD](../pdf-md/registroICBD__manual_wsicdb1.2/registroICBD__manual_wsicdb1.2.md)
- [Manual para el Desarrollador V1.1 (16/06/2016)](../assets/pdf/registroICBD__manual_wsicdb1.1.pdf) · [MD](../pdf-md/registroICBD__manual_wsicdb1.1/registroICBD__manual_wsicdb1.1.md)

Remito de harinas de trigo y los subproductos derivados de la molienda de trigo

- [Manual para el desarrollador v2.9](../assets/pdf/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf) · [MD](../pdf-md/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.md)

Remito Electrónico para Azúcar, Alcohol y Subproductos

- [Manual para el desarrollador 2.0.9](../assets/pdf/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR%20v2_0_9.pdf) · [MD](../pdf-md/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.md)
- [Manual para el desarrollador 2.0.8](../assets/pdf/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_8.pdf) · [MD](../pdf-md/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_8/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_8.md)
- [Manual para el desarrollador 2.0.7](../assets/pdf/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_7.pdf) · [MD](../pdf-md/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_7/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_7.md)
- [Manual para el desarrollador 2.0.6](../assets/pdf/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf) · [MD](../pdf-md/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.md)
- [Manual para el desarrollador 2.0.4](../assets/pdf/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf) · [MD](../pdf-md/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.md)
- [Manual para el desarrollador 2.0.3 (No vigente)](../assets/pdf/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf) · [MD](../pdf-md/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.md)
- [Manual para el desarrollador 2.0.2 (No vigente)](../assets/pdf/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf) · [MD](../pdf-md/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.md)
- [Manual para el desarrollador (No vigente)](../assets/pdf/remitoElecAzucar__Manual_Desarrollador_WSREMAZUCAR.pdf) · [MD](../pdf-md/remitoElecAzucar__Manual_Desarrollador_WSREMAZUCAR/remitoElecAzucar__Manual_Desarrollador_WSREMAZUCAR.md)

Remito Electrónico Cárnico

- [Manual para el Desarrollador v3.6](../assets/pdf/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf) · [MD](../pdf-md/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.md)
- [Manual para el Desarrollador v3.5](../assets/pdf/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf) · [MD](../pdf-md/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.md)
- [Manual para el Desarrollador V3.4](../assets/pdf/remitoElecCarnico__Manual-Desarrollador-WSREMCARNE-v3-4.pdf) · [MD](../pdf-md/remitoElecCarnico__Manual-Desarrollador-WSREMCARNE-v3-4/remitoElecCarnico__Manual-Desarrollador-WSREMCARNE-v3-4.md)
- [Manual para el Desarrollador V3.2](../assets/pdf/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE%20v3_2.pdf) · [MD](../pdf-md/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.md)
- [Manual para el Desarrollador V3.1](../assets/pdf/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_1.pdf) · [MD](../pdf-md/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_1/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_1.md)

Sistema Integral de Retenciones Electrónicas

- [Manual para el Desarrollador](../assets/pdf/sistemaIntegralRetenElect__SOAP-SIRE-IVA-Manualparaeldesarrollador_V1_0_0.pdf) · [MD](../pdf-md/sistemaIntegralRetenElect__SOAP-SIRE-IVA-Manualparaeldesarrollador_V1_0_0/sistemaIntegralRetenElect__SOAP-SIRE-IVA-Manualparaeldesarrollador_V1_0_0.md)

TRABAJO\_F931

Permite consultar información de las declaraciones furadas F931 registradas en la base de datos de Seguridad Social de ARCA. Permite acceder a la siguiente información:

1. Consultas de presentación para una relación Empleador / Empleado / Período Fiscal. El webservice busca la declaración jurada del período (de no encontrar presentación, se busca hasta 3 períodos anteriores) e informa:

   - PERIODO FISCAL de la DJ
   - REMUNERACIÓN TOTAL declarada para el empleado en la DJ
   - REMUNERACIÓN IMPONIBLE DE APORTES DE SEGURIDAD SOCIAL declarada para el empleado en la DJ
   - REMUNERACIÓN IMPONIBLE DE CONTRIBUCIONES DE SEGURIDAD SOCIAL declarada para el empleado en la DJ

   **Nota: el período fiscal solicitado debe estar dentro de los últimos 12 meses.**
2. Consultas de presentación para una relación Empleador / Período. El webservice busca la declaración jurada del período (de no encontrar presentación, se busca hasta 3 períodos anteriores) e informa:

   - REMUNERACIÓN TOTAL declarada en la DJ determinativa
   - REMUNERACIÓN IMPONIBLE DE APORTES DE SEGURIDAD SOCIAL declarada en la DJ determinativa.
   - CANTIDAD DE EMPLEADOS declarados en la DJ  
      Nota: el período fiscal solicitado debe estar dentro de los últimos 12 meses.

---

- [Manual para el desarrollador](../assets/pdf/TRABAJO_F931__TrabajoF931-ManualParaElDesarrollador.pdf) · [MD](../pdf-md/TRABAJO_F931__TrabajoF931-ManualParaElDesarrollador/TRABAJO_F931__TrabajoF931-ManualParaElDesarrollador.md)
- [README](../assets/files/TRABAJO_F931__README.txt)
- [Casos de prueba](../assets/files/TRABAJO_F931__WS_SIPA-Casosdeprueba.xls)

**Ejemplos:**

[![icono PHP](../assets/img/documentacion__images__PHP80.jpg)](../assets/files/TRABAJO_F931__ejemplos__TrabajoF931_Cliente-php.zip "ejemplo Trabajo f931 PHP")

[![icono NET](../assets/img/documentacion__images__NET80.jpg)](../assets/files/TRABAJO_F931__ejemplos__TrabajoF931_ClienteDemoDotNet_v1.0.0.0.zip "ejemplo Trabajo f931 .NET")

---

### Aduana

Actualización / Consulta PEMA

Permite a los prestadores PEMA actualizar los dispositivos DES para traslados, tránsito como así también realizar la consulta de los mismos.

Tipo de agente aduanero habilitado para su uso: OTEN

- [Manual para el desarrollador](../assets/pdf/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf) · [MD](../pdf-md/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.md)
- [README](../assets/files/WDEPMOVIMIENTOS__README.txt)
- [Resolución General N° 2889/10](http://biblioteca.afip.gob.ar/dcp/REAG01002889_2010_08_11)

Aprobar y Denegar Despachos INV - vitivinicultura (WGESINV)

Permite al Instituto Nacional de Vitivinicultura consultar, aprobar o denegar despachos que se encuentren bajo el régimen de vitivinicultura.

Tipo de agente aduanero habilitado para su uso: OTEN

- [Manual para el desarrollador](../assets/pdf/WGESINV__wgesinv-ManualParaElDesarrollador.pdf) · [MD](../pdf-md/WGESINV__wgesinv-ManualParaElDesarrollador/WGESINV__wgesinv-ManualParaElDesarrollador.md)
- [README](../assets/files/WGESINV__README.txt)
    

  [![Icono PHP](../assets/img/documentacion__images__PHP80.jpg)](../assets/files/WGESINV__ejemplos__wgesinv-client-php.zip "ejemplo Aprobar y Denegar Despachos INV - vitivinicultura (WGESINV) PHP")
- [Resolución General Conjunta N°3150/11](http://biblioteca.afip.gob.ar/dcp/REAG01003150_2011_07_08)

Consulta de Tablas de Referencia

Permite visualizar las tablas de referencia MARIA. A ser reemplazado por el wGesTabRef.

Tipo de agente aduanero habilitado para su uso: DEPO - DESP - IEOC - IMEX - OTEN - PSAD - SCIN - SICO - USUD

- [Manual para el desarrollador - V. 1.1](../assets/pdf/documentos__Manual_del_Desarrollador_wgestabref.pdf) · [MD](../pdf-md/documentos__Manual_del_Desarrollador_wgestabref/documentos__Manual_del_Desarrollador_wgestabref.md)
- [README](../assets/files/documentos__README.txt)

Consultas Depositario Fiel

Permite realizar consultas de estados de los legajos y además lista todos los legajos que se encuentran en estado ENDO para un determinado PSAD.

Tipo de agente aduanero habilitado para su uso: PSAD - DESP

- [Manual para el desarrollador - V. 1.7](../assets/pdf/documentos__Manual-Desarrollador-wConsDepFiel.pdf) · [MD](../pdf-md/documentos__Manual-Desarrollador-wConsDepFiel/documentos__Manual-Desarrollador-wConsDepFiel.md)
- [README](../assets/files/documentos__README_ConsDepFiel.txt)
- [Resolución General N° 3069/11](http://biblioteca.afip.gob.ar/dcp/REAG01003069_2011_03_18)

Control de stock en tiendas libres

Es de uso por los permisionarios de depósitos para informar el detalle y las distintas acciones sobre mercadería de origen extranjero o nacional en el depósito.

Tipo de agente aduanero habilitado para su uso: TILI

- [Manual para del desarrollador](../assets/pdf/documentos__ManualDesa-wgestiendaslibres.pdf) · [MD](../pdf-md/documentos__ManualDesa-wgestiendaslibres/documentos__ManualDesa-wgestiendaslibres.md)

Coraza Electrónica de Seguridad (WSCES)

Tipo de agente aduanero habilitado para su uso: ISTA

- [Manual para el desarrollador](../assets/pdf/WSCES__ManualDesa-wgesprecintosdepfis.pdf) · [MD](../pdf-md/WSCES__ManualDesa-wgesprecintosdepfis/WSCES__ManualDesa-wgesprecintosdepfis.md)
- [README](../assets/files/WSCES__README.txt)
- [Resolución General N° 3871/16 – Derogada](http://biblioteca.afip.gob.ar/dcp/REAG01003871_2016_04_29)

Digitalización de Depositario Fiel

Permite digitalizar legajos a los PSAD y Despachantes.

Tipo de agente aduanero habilitado para su uso: PSAD - DESP

- [Manual para el desarrollador](../assets/pdf/documentos__ManualDesaDigDepFiel.pdf) · [MD](../pdf-md/documentos__ManualDesaDigDepFiel/documentos__ManualDesaDigDepFiel.md)
- [README](../assets/files/documentos__READMEDF.txt)
- [Resolución General N° 3069/11](http://biblioteca.afip.gob.ar/dcp/REAG01003069_2011_03_18)

Ejemplo del componente acordeón #2

Lorem ipsum dolor sit amet...

Grandes Operadores

Domiciliarias – Salidas GOP

WebService Funcional WutiGOPDeclaraciones. Nuevo esquema.

- [Manual para el usuario](../assets/pdf/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf) · [MD](../pdf-md/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.md)

Movimientos de Ingreso/Egreso para Terminales/Depositarios

Posibilita realizar salidas de zona primaria de importación general, salida directo a plaza, salida zona primaria de exportación, salida de contenedores.

Tipo de agente aduanero habilitado para su uso: DEPO

- [Manual para el desarrollador](../assets/pdf/WDEPMOVIMIENTOS__wdepmovimientos-ManualParaElDesarrollador.pdf) · [MD](../pdf-md/WDEPMOVIMIENTOS__wdepmovimientos-ManualParaElDesarrollador/WDEPMOVIMIENTOS__wdepmovimientos-ManualParaElDesarrollador.md)
- [README](../assets/files/WDEPMOVIMIENTOS__README.txt)
- [Resolución General N° 630/94](https://biblioteca.afip.gob.ar/search/query/norma.aspx?p=t:REA%7Cn:630%7Co:5%7Ca:1994%7Cf:15/03/1994)

Recepción de Eventos de Entrada y Salida de Vehículos

Posibilita la recepción de información de Chile relativa al Ingreso y egreso de vehículos (argentinos o correspondientes a dicho país) y consulta de los datos de egreso de un vehículo argentino.

Tipo de agente aduanero habilitado para su uso: OTEN

- [Manual para el desarrollador](../assets/pdf/wEnysa__wEnysa-ManualDesarrollador.pdf) · [MD](../pdf-md/wEnysa__wEnysa-ManualDesarrollador/wEnysa__wEnysa-ManualDesarrollador.md)
- [README](../assets/files/wEnysa__README.txt)
- [Resolución General N° 2623/09](http://biblioteca.afip.gob.ar/dcp/REAG01002623_2009_06_08)

Seguimiento Vehicular (WSSV)

Usado por los prestadores OLS para informar las posiciones geográficas y estado de los Precintos Electrónicos de Monitoreo Aduanero instalados en los contenedores en tránsito.

- [Manual para el desarrollador](../assets/pdf/WSSV__WSSV-ManualParaElDesarrollador.pdf) · [MD](../pdf-md/WSSV__WSSV-ManualParaElDesarrollador/WSSV__WSSV-ManualParaElDesarrollador.md)
- [Manual de generación de rutas con Google Earth](../assets/pdf/WSSV__ManualDeGeneracionDeRutasConGoogleEarth.pdf) · [MD](../pdf-md/WSSV__ManualDeGeneracionDeRutasConGoogleEarth/WSSV__ManualDeGeneracionDeRutasConGoogleEarth.md)
- [Ruta de calibración](../assets/pdf/WSSV__RutaDeCalibracion.pdf) · [MD](../pdf-md/WSSV__RutaDeCalibracion/WSSV__RutaDeCalibracion.md)
- [Agregar datos de rutas](../assets/pdf/WSSV__AgregarDatosDeRutas.pdf) · [MD](../pdf-md/WSSV__AgregarDatosDeRutas/WSSV__AgregarDatosDeRutas.md)
- [README](../assets/files/WSSV__README.txt)

**Ejemplos:**

[![icono PHP](../assets/img/documentacion__images__PHP80.jpg)](../assets/files/WSSV__ejemplos__wssv-client-php.zip "ejemplo Seguimiento Vehicular (WSSV) PHP")
