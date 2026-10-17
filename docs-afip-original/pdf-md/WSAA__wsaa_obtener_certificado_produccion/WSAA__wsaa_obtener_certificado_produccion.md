---
source_pdf: WSAA__wsaa_obtener_certificado_produccion.pdf
pages: 5
---

> **Fuente original:** [WSAA__wsaa_obtener_certificado_produccion.pdf](../../assets/pdf/WSAA__wsaa_obtener_certificado_produccion.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/WSAA__wsaa_obtener_certificado_produccion.pdf-0001-00.png)


# **Web Services SOAP - Documentación** 

# **¿Cómo obtener el Certificado Digital para entorno de producción?** 

El siguiente documento tiene como objetivo mostrar los distintos pasos para la obtención de un certificado digital válido solamente para el entorno de producción. 

Se presupone que ya se posee clave fiscal de nivel acorde a los servicios que se utilizan (3), tramitada en una dependencia de ARCA. 

## **PASO 1** 

Ingresar al portal de ARCA (www.arca.gob.ar) y presionar el botón “Iniciar sesión”. 


![](images/WSAA__wsaa_obtener_certificado_produccion.pdf-0001-07.png)


Se abre una nueva ventana con la página de acceso. Ingresar su “CUIT / CUIL / CDI” y “clave” y cliquear en “INGRESAR”: 


![](images/WSAA__wsaa_obtener_certificado_produccion.pdf-0001-09.png)



![](images/WSAA__wsaa_obtener_certificado_produccion.pdf-0002-00.png)


## **PASO 2** 

Luego, en la siguiente lista de servicios, seleccionar: 

a) Si está habilitado, el servicio “Administración de Certificados Digitales”. 

b) Si el servicio “Administración de Certificados Digitales” no está habilitado, el servicio “Administrador de Relaciones de Clave Fiscal” (para poder habilitarlo). 


![](images/WSAA__wsaa_obtener_certificado_produccion.pdf-0002-05.png)


Si la opción es b), para poder habilitar el servicio “Administración de Certificados Digitales”, debe realizar lo siguiente: 

- i. Cliquear en “Nueva Relación”: 


![](images/WSAA__wsaa_obtener_certificado_produccion.pdf-0002-08.png)



![](images/WSAA__wsaa_obtener_certificado_produccion.pdf-0003-00.png)


- ii. Cliquear en “BUSCAR” para seleccionar el servicio: 


![](images/WSAA__wsaa_obtener_certificado_produccion.pdf-0003-02.png)


iii. Seleccionar el servicio “Administración de Certificados Digitales”: 


![](images/WSAA__wsaa_obtener_certificado_produccion.pdf-0003-04.png)


- iv. iv. Cliquear en “BUSCAR” para seleccionar el Representante: 


![](images/WSAA__wsaa_obtener_certificado_produccion.pdf-0003-06.png)



![](images/WSAA__wsaa_obtener_certificado_produccion.pdf-0004-00.png)


- v. Ingresar CUIT/CUIL/CDI del Representante y cliquear en “BUSCAR”, luego, presionar el botón “Confirmar” 


![](images/WSAA__wsaa_obtener_certificado_produccion.pdf-0004-02.png)


- vi. Salir del sistema y volver a ingresar para poder visualizar y seleccionar el servicio “Administración de Certificados Digitales” en la lista de servicios. vii. En caso de no visualizar el servicio en la lista, debe aceptar la relación utilizando el servicio “Aceptación de Designación”. 

## **PASO 3** 

Seleccionar el contribuyente para el que va a operar el servicio (si representa a más de un contribuyente): 


![](images/WSAA__wsaa_obtener_certificado_produccion.pdf-0004-06.png)


## **PASO 4** 

Cliquear en “Agregar alias”: 


![](images/WSAA__wsaa_obtener_certificado_produccion.pdf-0004-09.png)



![](images/WSAA__wsaa_obtener_certificado_produccion.pdf-0005-00.png)


## **PASO 5** 

Elegir un nombre para el alias y subir un CSR. En el link http://wswhomo.arca.gov.ar/fiscaldocs/ WSAA/cert-req-howto.txt puede encontrar la información necesaria para generar el CSR. Luego cliquear en “Agregar alias”: 


![](images/WSAA__wsaa_obtener_certificado_produccion.pdf-0005-03.png)


## **PASO 6** 

Cliquear en “Ver” (link ubicado a la derecha del alias generado) para poder visualizar y descargar a su PC el certificado. 

