---
source_pdf: SudContrataciones__manual_sud_contrataciones.pdf
pages: 12
---

> **Fuente original:** [SudContrataciones__manual_sud_contrataciones.pdf](../../assets/pdf/SudContrataciones__manual_sud_contrataciones.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.

**AFIP** 

**Consulta servicio de deuda sud_restricciones** 

Manual para el desarrollador 

**Versión 1.1** 1/10/181 

1 

**AFIP- sud_restricciones** Versión: 1.1 **Especificaciones técnicas de Servicios Web** Fecha: 11/10/18 

#### Historial de Modificaciones 

|**Ver**|**Fecha**|**Edicion**|**Descripcion**|
|---|---|---|---|
|1.0|18/10/2017|DISTRI|Versión Inicial del documento|
|.1<br>1|11/10/2018|DISTRI|Se agrega la información de los campos Impuesto-<br>Período encontrados como deuda.|



|**AFIP- sud_restricciones**|Versión:<br>1.0|
|---|---|
|**Especificaciones técnicas de Servicios Web**|Fecha:<br>18/10/17|



##### **Contenido Indice** 

|**1.**<br>**Introducción**.........................................................................................|...........................................3|
|---|---|
|**Alcance**.........................................................................................<br>**1.1**|..........................................3|
|**.2 Definiciones, Siglasy Abreviaturas **.....................................<br>**1**|...........................................3|
|2.**WebServices**........................................................................................|..........................................4|
|**.1. Sitio de consulta y canal de atención**........................................<br>**2**|..........................................4|
|.2.**Autenticación**.....................................................................................<br>2|.........................................4|
|**2.3. URLs:**...................................................................................................|.........................................4|
|**.4.ID delServicio**.................................................................................<br>**2**|...........................................1|
|.**Métodos**..................................................................................................<br>3|..........................................1|
|**3.1. dummy (Verificación del servicio)**.........................................|..........................................1|
|**.1.1.Solicitud: **...............................................................................<br>**3**|..........................................1|
|.1.2.**Respuesta:**.............................................................................<br>3|.........................................1|
|**Ejemplo: **............................................................................<br>**3.1.3.**|..........................................2|
|**3.2. Método tieneDeuda**.........................................................................|........................................21|
|**3**<br>**.2.1.Solicitud Esquema**.............................................................|........................................21|
|**3.2.2. Respuesta Esquema**...............................................................|.......................................22|
|**3**<br>**.2.3.Ejemplo**.................................**..................................................**<br>4.**Definicionesdetiposdedatos **|**........................................2**2<br>4|
|**4.1.Tipos dedatossimples**...........................................................|........................................24|
|**.2.Tipos de Datos Complejos**.....................................................<br>**4**|........................................25|



|**AFIP- sud_restricciones**|Versión:<br>1.0|
|---|---|
|**Especificaciones técnicas de Servicios Web**|Fecha:<br>18/10/17|



# **1. Introducción** 

El servicio de consulta de deuda por CUIT permite que un organismo externo verificar si el contribuyente tiene o no deuda y en qué impuesto/s-periodo/s la registra. 

La consulta se realiza mediante un webService SOAP que básicamente recibe como parámetro una CUIT y responde con un true o false dependiendo si el contribuyente tiene o no deuda. 

Este documento está dirigido a quienes tengan la misión de probar y utilizar este webService. 

Para tener acceso a este webService el organismo usuario debe obtener un ticket de acceso. 

El proceso de obtención del ticket de acceso esta fuera del alcance de este documento. 

#### **1.1 Alcance** 

Este WS se puede utilizar para conocer si un contribuyente tiene o no deuda alguna con el organismo y en que impuesto/s-período/s la registra. 

#### **1** 

#### **.2 Definiciones , Siglas y Abreviaturas** 

|SOAP|Simple Object Acces Protocolo|
|---|---|
|WSDL|Web Services Definition Language|
|WSAA|Web Service de Autenticación y Autorización de AFIP|
|CE|Cliente externo usuario de los webServices de AFIP|
|CUIT|Clave Unica de Identificación Tributaria.<br>Campo numérico de 11 dígitos que identificada unívocamente a<br>un contribuyente.|
|SSO|Ticket para poder acceder a los webServices de AFIP.<br>Son generados por WSAA.|



|**AFIP- sud_restricciones**|Versión:<br>1.0|
|---|---|
|**Especificaciones técnicas de Servicios Web**|Fecha:<br>18/10/17|



## **2** 

# **. Web Services** 

#### **2.1. Sitio de consulta y canal de atención** 

Para consultas acerca de la arquitectura de Web Services, 

autenticación y autorización dirigirse a **http://www.afip.gob.ar/ws** /. 

Las consultas sobre aspectos técnicos del WebService deberán ser remitidas a la cuenta sri@afip.gob.ar. Para su mejor tratamiento, se solicita detallar en el asunto la denominación del WebService y ambiente de que se trate (Producción y Homologación), como así también adjuntar request y response. 

Para consultar propias del negocio o normativas, contactarse mediante el sitio **www.afip.gob.ar/consultas** . 

#### **2.2. Autenticación** 

Para la utilización de los métodos el WebService, a excepción del **dummy** , se debe enviar en cada solicitud, el **token** y el **sign** , información que es obtenida del WSAA (Web Service de Autenticación y Autorización), en respuesta a una solicitud de ticket de acceso. 

#### **2.3. URLs:** 

|Descripción|URL|
|---|---|
|Conexión al servicio<br>en ambiente<br>de Testing|https://sud-ws.cloudhomo.afip.gob.ar/sud_restricciones|
|WSDL del servicio<br>en ambiente<br>de Testing|https://sud-ws.cloudhomo.afip.gob.ar/sud_restricciones?wsdl|
|Conexión al servicio<br>en ambiente<br>de Producción|https://sud-ws.cloud.afip.gob.ar/sud_restricciones|
|WSDL del servicio<br>en ambiente<br>de Producción|https://sud-ws.cloud.afip.gob.ar/sud_restricciones?wsdl|



|**AFIP- sud_restricciones**|Versión:<br>1.0|
|---|---|
|**Especificaciones técnicas de Servicios Web**|Fecha:<br>18/10/17|



**2** 

### **.4. ID del Servicio** 

El id del servicio es **_sud_restricciones_** . El mismo es el nombre de servicio que se deberá usar al solicitar a WSAA el Ticket de Acceso. 

## **3. Métodos** 

#### **3.1. dummy (Verificación del servicio)** 

**Nombre método:** **_dummy_** 

**Descripción:** El método dummy permite realizar pruebas al servicio. 

##### **3** 

**.1.1. Solicitud:** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:sud="http://afip.gob.ar/ws/sud_restricciones"> <soapenv:Header/> <soapenv:Body> <sud:dummyRequest/> </soapenv:Body> </soapenv:Envelope> 

##### **3.1.2. Respues ta:** 

<SOAP-ENV:Envelope xmlns:SOAP-ENV="http://schemas.xmlsoap.org/soap/envelope/"> <SOAP-ENV:Header/> <SOAP-ENV:Body> <ns2:dummyResponse xmlns:ns2="http://afip.gob.ar/ws/sud_restricciones"> <ns2:return> <ns2:appserver>?</ns2:appserver> <ns2:authserver>?</ns2:authserver> <ns2:dbserver>?</ns2:dbserver> </ns2:return> </ns2:dummyResponse> </SOAP-ENV:Body> </SOAP-ENV:Envelope> 

Donde **dummyRes ponse** es del tipo dummyResponse definido en el WSDL y contiene la etiqueta return del tipo **dummyReturn** . 

Los valores de los atributos **_appserver, authserver y dbserver_** pueden ser **OK** o, en caso de falla, **ERROR** . 

1 

|**AFIP- sud_restricciones**|Versión:<br>1.0|
|---|---|
|**Especificaciones técnicas de Servicios Web**|Fecha:<br>18/10/17|



#### **3.1.3. Ejemplo:** 

#### Invocación al método: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:sud="http://afip.gob.ar/ws/sud_restricciones"> 

<soapenv:Header/> 

<soapenv:Body> <sud:dummyRequest/> </soapenv:Body> </soapenv:Envelope> 

##### Respues ta del método: 

<SOAP-ENV:Envelope xmlns:SOAP-ENV="http://schemas.xmlsoap.org/soap/envelope/"> 

<SOAP-ENV:Header/> <SOAP-ENV:Body> 

<ns2:dummyResponse xmlns:ns2="http://afip.gob.ar/ws/sud_restricciones"> 

<ns2:return> <ns2:appserver>OK</ns2:appserver> <ns2:authserver>OK</ns2:authserver> <ns2:dbserver>OK</ns2:dbserver> </ns2:return> </ns2:dummyResponse> </SOAP-ENV:Body> </SOAP-ENV:Envelope> 

2 

|**AFIP- sud_restricciones**|Versión:<br>1.0|
|---|---|
|**Especificaciones técnicas de Servicios Web**|Fecha:<br>18/10/17|



#### **3.2. Método tieneDeuda** 

##### **Nombre método: tieneDeuda** 

**Descripción:** el servicio devuelve TRUE si la CUIT solicitada registra deuda en el organismo o FALSE si no registra deuda o el faultstring “CUIT sud:cuit INVALIDA” en el caso de ingresar un número de CUIT que no corresponde. Como dato adicional también el servicio informa el Impuesto y el Período que encontró como deuda. 

##### **3** 

#### **.2.1. Solicitud Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:sud="http://afip.gob.ar/ws/sud"> 

<soapenv:Header/> 

<soapenv:Body> <sud:tieneDeudaRequest> <sud:cuit>?</sud:cuit> <sud:cuitRepresentado>?</sud:cuitRepresentado> <sud:token>?</sud:token> <sud:sign>?</sud:sign> </sud:tieneDeudaRequest> </soapenv:Body> </soapenv:Envelope> 

Donde **_sud:tieneDeudaRequest_** engloba los parámetros de entrada: 

**sud:token y sud:sign:** Los mismos son devueltos por el web service de autenticación WSAA. 

**sud:cuitRepresentada** : Debe coincidir con alguna de las CUITS listadas en la sección **_relations_** del token enviado. Debe ser en representación de qué organismo se solicita la operación. 

**AFIP- sud_restricciones** Versión: 1.0 **Especificaciones técnicas de Servicios Web** Fecha: 18/10/17 

##### **3.2.2. Respuesta Esquema** 

<SOAP-ENV:Envelope xmlns:SOAP-ENV="http://schemas.xmlsoap.org/soap/envelope/"> 

- <SOAP-ENV:Header/> <SOAP-ENV:Body> 

<ns2:tieneDeudaResponse xmlns:ns2="http://afip.gob.ar/ws/sud"> 

- <ns2:tieneDeuda>?</ns2:tieneDeuda> <ns2:deudas> <ns2:deuda> <ns2:impuesto>?</ns2:impuesto> <ns2:periodoFiscal>?</ns2:periodoFiscal> 

- </ns2:deuda> 

- <ns2:deudas> 

- <ns2:consultaId>?</ns2:consultaId> ns2:metadata> 

< 

**AFIP- sud_restricciones** Versión: 1.0 **Especificaciones técnicas de Servicios Web** Fecha: 18/10/17 

<sud:tieneDeudaRequest> 

<sud:cuit>20000000004</sud:cuit> 

<sud:cuitRepresentado>20000000006</sud:cuitRepresentado> 

<sud:token>PD94bWwgdmVyc2lvbj0iMS4wIiBlbmNvZGluZz0iVVRGLTgiPz4KPHNzbyB2ZXJzaW9uP SIyLjAiPgogIDxpZCBzcmM9IkNOPXdzYWFob21vLCBPPUFGSVAsIEM9QVIsIFNFUklBTE5VTUJFUj 1DVUlUIDMzNjkzNDUwMjM5IiBkc3Q9IndzX2JhbmNvcyIgdW5pcXVlX2lkPSI0MTYzODg3NjIzIiBnZW5 fdGltZT0iMTUwNjM1MDYwMiIgZXhwX3RpbWU9IjE4MjE4ODU2OTgiLz4KICA8b3BlcmF0aW9uIHR5c GU9ImxvZ2luIiB2YWx1ZT0iZ3JhbnRlZCI</sud:token> 

<sud:sign>BZYCAR/+XLUW0HLsk4T02XwLXnmU4g+HoY+5nKvekw3aZ7LlKWT1PBFduZxGsxKaltUr uFyRpu8FjCfSqOyqIrVqHKae8P1Xl+8H2cyHR4+Q3P7HR9h8pFUw3OfP/siEoyITaUHzJuUJxhdDQfb1 P4pRvaSU5rYUzJgAj61SB9g=</sud:sign> 

</sud:tieneDeudaRequest> 

</soapenv:Body> 

</soapenv:Envelope> 

#### **Respuesta del método:** 

<SOAP-ENV:Envelope xmlns:SOAP-ENV="http://schemas.xmlsoap.org/soap/envelope/"> 

<ns2:periodoFiscal>201203</ns2:periodoFiscal> 


![](images/SudContrataciones__manual_sud_contrataciones.pdf-0011-00.png)


<!-- Start of picture text -->
AFIP- sud_restricciones Versión: 1.0<br>Especificaciones técnicas de Servicios Web Fecha:  18/10/17<br></ns2:deuda><br><ns2:deuda><br><ns2:impuesto>301</ns2:impuesto><br><ns2:periodoFiscal>201204</ns2:periodoFiscal><br></ns2:deuda><br></ns2:deudas><br><ns2:consultaId>214454</ns2:consultaId><br><ns2:metadata><br><ns2:fechaHora>2018-10-10T15:41:08-0300</ns2:fechaHora><br><ns2:servidor>servicios-externos</ns2:servidor><br></ns2:metadata><br><<br>Long<br>Date<br><!-- End of picture text -->

|**AFIP- sud_restricciones**|Versión:<br>1.0|
|---|---|
|**Especificaciones técnicas de Servicios Web**|Fecha:<br>18/10/17|
|Servidor<br>string||



##### **4** 

##### **.2. Tipos de Datos Complejos** 

Los campos dentro de un tipo complejo tienen una multiplicidad (M) determinada, esto es, cuantas veces puede o debe aparecer la etiqueta de dicho campo. Las distintas variantes son: 

- 0..1: Campo opcional que se especifica como máximo una sola vez. 

- 0..*: Campo opcional que se especifica cero, una o muchas veces. 

- 1..1: Campo obligatorio que se especifica una vez. 

- 1..*: Campo obligatorio que se especifica una o más veces. 

El tipo de dato simple y la multiplicidad que define a un atributo tiene relevancia dentro de los tipos complejos utilizados en los request o solicitud. El principal objetivo es ordenar y restringir el ingreso de datos por parte del usuario. 

En el response o respuesta, los tipos simple y multiplicidad son ignorados en la documentación, ya que es la respuesta por parte de los servidores de AFIP. Por simplicidad, en los tipos de datos complejos pertenecientes exclusivamente a datos de respuesta, se declaran los atributos con multiplicidad opcional (0..1 o 0..*) y se definen con los tipos base (string, float, int, etc.). 

|**Campo **<br>**Descripción**<br>datos|**Mult.**|**Tipo**|
|---|---|---|



