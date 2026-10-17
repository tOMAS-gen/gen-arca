---
source_url: https://www.afip.gob.ar/ws/documentacion/wsaa.asp
title: "WSAA - Documentación - WEB SERVICES SOAP | ARCA"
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

## WSAA (Webservice de Autenticación y Autorización)

Para poder autenticarse ante el WSAA se requiere obtener un certificado digital X.509 emitido por la Autoridad Certificante de ARCA. La obtención de un certificado digital para usar en el entorno de testing se debe gestionar mediante la aplicación web WSASS (Autoservicio de Acceso a APIs de Homologación), que está disponible  [accediendo con clave fiscal](https://auth.afip.gob.ar/contribuyente_/login.xhtml%20). Asimismo, para obtener un certificado digital para el entorno de producción se debe usar la aplicación web “Administrador de Certificados Digitales”.

Una vez obtenido el certificado digital, hay que asociarlo al Web Service de negocio al que se va a acceder. Esta asociación se realiza en la aplicación WSASS -para el caso del entorno de testing- o en la aplicación “Administrador de Relaciones de Clave Fiscal”, para el caso del entorno de producción.

- **Documentación**

  - [¿Cómo obtener el Certificado Digital para entorno de producción?](../assets/pdf/WSAA__wsaa_obtener_certificado_produccion.pdf) · [MD](../pdf-md/WSAA__wsaa_obtener_certificado_produccion/WSAA__wsaa_obtener_certificado_produccion.md)
  - [¿Cómo asociar el Certificado Digital a un WSN (Web Service de Negocio)?](../assets/pdf/WSAA__wsaa_asociar_certificado_a_wsn_produccion.pdf) · [MD](../pdf-md/WSAA__wsaa_asociar_certificado_a_wsn_produccion/WSAA__wsaa_asociar_certificado_a_wsn_produccion.md)
  - [Especificación Técnica del WebService de Autenticación y Autorización](../assets/pdf/WSAA__Especificacion_Tecnica_WSAA_1.2.2.pdf) · [MD](../pdf-md/WSAA__Especificacion_Tecnica_WSAA_1.2.2/WSAA__Especificacion_Tecnica_WSAA_1.2.2.md)
  - [Manual del Desarrollador del WSAA](../assets/pdf/WSAA__WSAAmanualDev.pdf) · [MD](../pdf-md/WSAA__WSAAmanualDev/WSAA__WSAAmanualDev.md)
- **Ejemplos de aplicaciones clientes del WSAA**

  [![Descripcion de la imagen](../assets/img/documentacion__images__Java70.jpg)](../assets/files/WSAA__ejemplos__wsaa_client_java.tgz)

  #### [Código fuente Java](../assets/files/WSAA__ejemplos__wsaa_client_java.tgz)

  [![Descripcion de la imagen](../assets/img/documentacion__images__PHP80.jpg)](../assets/files/WSAA__ejemplos__wsaa-client-php.zip)

  #### [Código fuente PHP](../assets/files/WSAA__ejemplos__wsaa-client-php.zip)

  [![Descripcion de la imagen](../assets/img/documentacion__images__NET80.jpg)](../assets/files/WSAA__ejemplos__dev-wsaa-cliente-dotnet-cs.zip)

  #### [Código fuente C#](../assets/files/WSAA__ejemplos__dev-wsaa-cliente-dotnet-cs.zip)

  [![Descripcion de la imagen](../assets/img/documentacion__images__NET80.jpg)](#)

  #### [Código fuente VB](../assets/files/WSAA__ejemplos__dev-wsaa-cliente-dotnet-vb.zip)

  [![Descripcion de la imagen](../assets/img/documentacion__images__PowerShell80.png)](#)

  #### [Código fuente PowerShell](../assets/files/WSAA__ejemplos__dev-wsaa-cliente-powershell.zip)
- **URLs**

  - Entorno de Testing del WSAA: <https://wsaahomo.afip.gov.ar/ws/services/LoginCms>
  - Entorno de Producción del WSAA: <https://wsaa.afip.gov.ar/ws/services/LoginCms>
