---
source_pdf: ws_sr_padron_a10__manual_ws_sr_padron_a10_v1.2.pdf
pages: 14
---

> **Fuente original:** [ws_sr_padron_a10__manual_ws_sr_padron_a10_v1.2.pdf](../../assets/pdf/ws_sr_padron_a10__manual_ws_sr_padron_a10_v1.2.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/ws_sr_padron_a10__manual_ws_sr_padron_a10_v1.2.pdf-0001-00.png)



![](images/ws_sr_padron_a10__manual_ws_sr_padron_a10_v1.2.pdf-0001-01.png)


# **Consulta a Padrón Alcance 10** 

ws_sr_padron_a10 

## **Manual para el desarrollador** 

Versión 1.2 21/08/2024 

Consulta a Padrón Alcance 10 

#### **Historial de modificaciones** 

|**Ver**|**Fecha**|**Edición**|**Descripción**|
|---|---|---|---|
|1.0|0 06/12/2016|DINTR|Versión inicial del documento|
|1.1|12/12/2016|DINTR|Versión corregida de acuerdo a revisión de WS|
|1.2|21/08/2024|DISIRE|Corrección sobre tipo de dato actividad|



Pág. 0 

Consulta a Padrón Alcance 10 

#### **Contenido** 

### **Indice** 

### **Indice** 

|**1 INTRODUCCIÓN.................................................................................................................................... 4**|
|---|
|**1.1 ALCANCE........................................................................................................................................... 4**|
|**1.2 DEFINICIONES, SIGLAS Y ABREVIATURAS...........................................................................................4**|
|**2 WEB SERVICES...................................................................................................................................... 5**|
|**2.1 SITIO DE CONSULTA Y CANAL DE ATENCIÓN......................................................................................5**|
|**2.2 AUTENTICACIÓN............................................................................................................................... 5**|
|**2.3 URLS:................................................................................................................................................ 5**|
|**2.4 ID DEL SERVICIO................................................................................................................................6**|
|**3 MÉTODOS............................................................................................................................................ 6**|
|**3.1 DUMMY (VERIFICACIÓN DEL SERVICIO).............................................................................................6**|
|**3.1.1 SOLICITUD:..................................................................................................................................... 6**|
|**3.1.2 RESPUESTA:.................................................................................................................................... 6**|
|**3.1.3 EJEMPLO:....................................................................................................................................... 7**|
|**3.2 MÉTODO GETPERSONA.....................................................................................................................7**|
|**3.2.1 SOLICITUD:..................................................................................................................................... 7**|
|**3.2.2 RESPUESTA:.................................................................................................................................... 8**|
|**3.2.3 EJEMPLO:....................................................................................................................................... 9**|
|**4 DEFINICIONES DE TIPOS DE DATOS.....................................................................................................11**|
|**4.1 TIPOS DE DATOS SIMPLES................................................................................................................11**|
|**4.2 TIPOS DE DATOS COMPLEJOS..........................................................................................................11**|
|**5 ANEXOS:............................................................................................................................................ 14**|
|**5.1 VALORES DE TIPO DOCUMENTO:.....................................................................................................14**|
|**5.2 VALORES TIPO DATO ADICIONAL:....................................................................................................14**|



Pág. 1 

Consulta a Padrón Alcance 10 

##### **1 Introducción** 

El servicio de Consulta de Padrón Alcance 10 permite que un organismo externo acceda a los datos de un contribuyente registrado en el Padrón de AFIP, en su versión mínima. 

La consulta se realiza mediante un webService SOAP que básicamente recibe como parámetro una CUIT y responde con los datos públicos del contribuyente identificado con la misma. 

Este documento está dirigido a quienes tengan la misión de probar y utilizar este webService. 

Para tener acceso a este webService el organismo usuario debe obtener un ticket de acceso. 

El proceso de obtención del ticket de acceso esta fuera del alcance de este documento. 

##### **1.1 Alcance** 

Este WS se puede utilizar para acceder a datos resumidos de un 

contribuyente. 

##### **1.2 Definiciones, Siglas y Abreviaturas** 

|SOAP|Simple Object Acces Protocolo<br>ii|
|---|---|
|WSDL|Web Services Definition Language<br>i|
|WSAA|Web Service de AutenticaciónyAutorización de AFIP|
|WSPN3|Web Service de Padrón Nivel3|
|CE|Cliente externo usuario de los webServices de AFIP<br>ii|
|CUIT|Clave Unica de Identificación Tributaria. Campo numérico de 11<br>dígitosque identificada unívocamente a un contribuyente.|
|SSO|Ticket para poder acceder a los webServices de AFIP. Son<br>generados por WSAA.|
|SUPA|Sistema único deparámetros|



Pág. 2 

Consulta a Padrón Alcance 10 

##### **2 Web Services** 

##### **2.1 Si t o de consulta y canal de atención** 

Para consultas acerca de la arquitectura de Web Services, autenticación y 

###### autorización dirigirse a **http://www.afip.gob.ar/ws** /. 

Las consultas sobre aspectos técnicos del WS deberán ser remitidas a la cuenta sri@afip.gob.ar. Para su mejor tratamiento, se solicita detallar en el asunto la denominación del WS y ambiente de que se trate (Producción y Homologación), como así también adjuntar request y response. 

Para consultar propias del negocio o normativas, contactarse mediante el sitio **www.afip.gob.ar/consultas** . 

##### **2.2 Auten t cación** 

Para la utilización de los métodos el webService, a excepción del **dummy** , se debe enviar en cada solicitud, el **token** y el **sign** , información que es obtenida del WSAA (Web Service de Autenticación y Autorización), en respuesta a una solicitud de ticket de acceso. 

##### **2.3 URLs:** 

|Descripción|URL|
|---|---|
|Conexión al servicio en<br>ambiente de Testing|https://awshomo.afip.gov.ar/sr-padron/webservices/personaServiceA10|
|WSDLdel servicio en<br>ambiente de Testing|https://awshomo.afip.gov.ar/sr-padron/webservices/personaServiceA10?WSDL|
|Conexión al servicio en<br>ambiente de Producción|https://aws.afip.gov.ar/sr-padron/webservices/personaServiceA10|
|WSDL del servicio en<br>ambiente de Producción|https://aws.afip.gov.ar/sr-padron/webservices/personaServiceA10?WSDL|



Pág. 3 

Consulta a Padrón Alcance 10 

##### **2.4 ID del Servicio** 

El id del servicio es **ws_sr_padron_a10** . El mismo es el nombre de servicio que se deberá usar al solicitar a WSAA el Ticket de Acceso. 

##### **3 Métodos** 

##### **3.1 dummy (Verificación del servicio)** 

**Nombre método:** **_dummy_** 

**Descripción** : El método dummy verifica el estado y la disponibilidad de los elementos principales del servicio (aplicación, autenticación y base de datos). 

##### **3.1.1 Solicitud:** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:a10="http://a10.soap.ws.server.puc.sr/"> 

- <soapenv:Header/> <soapenv:Body> 

<a10:dummy/> 

</soapenv:Body> 

</soapenv:Envelope> 

##### **3.1.2 Respuesta:** 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> 

- <soap:Body> 

- <ns2:dummyResponse xmlns:ns2="http://a10.soap.ws.server.puc.sr/"> 

- <return> 

- <appserver>?</appserver> <authserver>?</authserver> <dbserver>?</dbserver> 

Donde **dummyResponse** es del tipo dummyResponse definido en el WSDL y contiene la etiqueta return del tipo **dummyReturn** . 

Pág. 4 

Consulta a Padrón Alcance 10 

Los valores de los atributos **_appserver_** , **_authserver_** y **_dbserver_** pueden ser **OK** o, en caso de falla, **ERROR** . 

##### **3.1.3 Ejemplo:** 

Invocación del método: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:a10="http://a10.soap.ws.server.puc.sr/"> 

- <soapenv:Header/> 

- <soapenv:Body> 

<a10:dummy/> 

</soapenv:Body> 

</soapenv:Envelope> 

###### Respuesta del método: 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> 

<soap:Body> 

<ns2:dummyResponse xmlns:ns2="http://a10.soap.ws.server.puc.sr/"> 

<return> 

- <appserver>OK</appserver> 

- <authserver>OK</authserver> 

- <dbserver>OK</dbserver> 

</return> 

</ns2:dummyResponse> 

- </soap:Body> 

</soap:Envelope> 

##### **3.2 Método getPersona** 

###### **Nombre método** : **_getPersona_** 

**Descripción** : Devuelve el detalle de todos los datos, existentes en el padrón único de contribuyentes, del contribuyente solicitado. 

##### **3.2.1 Solicitud:** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" 

Pág. 5 

Consulta a Padrón Alcance 10 

xmlns:a10="http://a10.soap.ws.server.puc.sr/"> 

- <soapenv:Header/> <soapenv:Body> 

- <a10:getPersona> 

- <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> <idPersona>?</idPersona> 

</a10:getPersona> 

- </soapenv:Body> 

- </soapenv:Envelope> 

Donde **a10:getPersona** es del tipo getPersona y engloba los 

parámetros de entrada: 

**token y sign:** Los mismos son devueltos por el web service de 

autenticación WSAA. 

**cuitRepresentada:** Debe coincidir con alguna de las CUITS listadas en la sección relations del token enviado. Debe ser en representación de que organismo se solicita la operación. 

**idPersona:** Es la clave de la que se solicitan los datos. 

##### **3.2.2 Respuesta:** 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> 

- <soap:Body> 

<ns2:getPersonaResponse xmlns:ns2="http://a10.soap.ws.server.puc.sr/"> 

<personaReturn> 

<metadata> 

<fechaHora>?</fechaHora> <servidor>?</servidor> 

- </metadata> <persona> 

</persona> 

</personaReturn> 

</ns2:getPersonaResponse> 

Pág. 6 

Consulta a Padrón Alcance 10 

</soap:Body> 

</soap:Envelope> 

Donde **_getPersonaResponse_** , **_personaReturn_** , **_metadata_** y **_persona_** son del tipo del mismo nombre, definidos en el WSDL del servicio. 

##### **3.2.3 Ejemplo:** 

###### Invocación del método: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:a10="http://a10.soap.ws.server.puc.sr/"> 

- <soapenv:Header/> <soapenv:Body> 

- <a10:getPersona> 

<token>ICAgIDwvcmVsYXRpb25zPgogICAgICAgIDwvbG9naW4+CiAgICA8L29wZXJhd Glvbj4KPC9zc28+Cgo=</token> 

<sign>+7rFJNrEcIKRQ+A2xx0m9B9hlVXzU/XHvZEEY7XsvRMIDPRiSlsLR8+MBYHTcfs O4=</sign> 

<cuitRepresentada>20135464605</cuitRepresentada> <idPersona>20000000516</idPersona> 

</a10:getPersona> 

</soapenv:Body> 

</soapenv:Envelope> 

###### Respuesta del método: 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> 

- <soap:Body> 

- <ns2:getPersonaResponse xmlns:ns2="http://a10.soap.ws.server.puc.sr/"> 

- <personaReturn> 

<metadata> 

- <fechaHora>2016-12-07T11:21:59.978-03:00</fechaHora> <servidor>setiwsh2</servidor> 

- </metadata> <persona> 

- <apellido>ERNESTO DANIEL</apellido> <dependencia> 

Pág. 7 

Consulta a Padrón Alcance 10 

<descripcionDependencia>DISTRITO ZAPALA</descripcionDependencia> <idDependencia>702</idDependencia> 

</dependencia> 

<descripcionActividadPrincipal>CONSTRUCCIÓN, REFORMA Y REPARACIÓN DE EDIFICIOS RESIDENCIALES</descripcionActividadPrincipal> 

<domicilio> 

<codPostal>8371</codPostal> <datoAdicional>N/A PATRICIA ANDREA</datoAdicional> <descripcionProvincia>NEUQUEN</descripcionProvincia> <direccion>LAGUNA LOS SAUCES 2</direccion> <idProvincia>20</idProvincia> <localidad>JUNIN DE LOS ANDES</localidad> <tipoDatoAdicional>NO DETERMINADO</tipoDatoAdicional> <tipoDomicilio>FISCAL</tipoDomicilio> 

</domicilio> <domicilio> 

<codPostal>1425</codPostal> 

<descripcionProvincia>CIUDAD AUTONOMA BUENOS AIRES</descripcionProvincia> 

<direccion>ARAOZ 1901</direccion> <idProvincia>0</idProvincia> <tipoDomicilio>LEGAL/REAL</tipoDomicilio> 

</domicilio> <estadoClave>ACTIVO</estadoClave> <idActividadPrincipal>410011</idActividadPrincipal> <idPersona>20000000516</idPersona> <nombre>MARCELO NICOLAS</nombre> <numeroDocumento>51</numeroDocumento> <tipoClave>CUIT</tipoClave> <tipoPersona>FISICA</tipoPersona> 

</persona> 

</personaReturn> 

</ns2:getPersonaResponse> </soap:Body> </soap:Envelope> 

Pág. 8 

Consulta a Padrón Alcance 10 

##### **4 Definiciones de tipos de datos** 

##### **4.1 Tipos de datos simples** 

Los datos simples tienen una longitud determinada. Según el tipo base se pueden dar los siguientes casos: 

Longitud N: El campo tiene longitud fija de N dígitos o caracteres. Longitud M-N: El campo tiene longitud variable de tamaño M a N, siendo 

M<N. 

|**Tipo dato**<br>|**Base**|**Longitud**|**Notas**|
|---|---|---|---|
|CUIT<br>|long|11||
|TipoPersona<br>|String||Valores: FÍSICAo JURÍDICA|
|TipoClave<br>|String||Valores:CUIT,CUILo CDI|
|EstadoClave<br>|String||Valores: ACTIVO,INACTIVO|
|TipoDocumento<br>|String||Valores: Ver Tabla 5.1|
|TipoDomicilio<br>|String||Valores: FISCAL, LEGAL/REAL|
|TipoDatoAdicional|String||Valores: Ver Tabla 5.2|



##### **4.2 Tipos de datos complejos** 

Los campos dentro de un tipo complejo tienen una multiplicidad (M) determinada, esto es, cuantas veces puede o debe aparecer la etiqueta de dicho campo. Las distintas variantes son: 

- 0..1: Campo opcional que se especifica como máximo una sola vez. 

- • 0..*: Campo opcional que se especifica cero, una o muchas veces. 

- 1..1: Campo obligatorio que se especifica una vez. 

- 1..*: Campo obligatorio que se especifica una o más veces. 

El tipo de dato simple y la multiplicidad que define a un atributo tiene relevancia dentro de los tipos complejos utilizados en los request o solicitud. El principal objetivo es ordenar y restringir el ingreso de datos por parte del usuario. En el response o respuesta, los tipos simple y multiplicidad son ignorados en la documentación, ya que es la respuesta por parte de los servidores de AFIP. Por simplicidad, en los tipos de datos complejos pertenecientes exclusivamente a datos de respuesta, se declaran los atributos con multiplicidad opcional (0..1 o 0..*) y se definen con los tipos base (string, float, int, etc.). 

Pág. 9 

Consulta a Padrón Alcance 10 

|Campo|Descripción|Mult.|Tipo|
|---|---|---|---|
|Tipo getPersona : Información a<br>utilización del WS, más los pará|<br>sociada a la autenticación y autor<br>metros propios del mismo.|<br>ización r|<br>equerida para la|
|Token|Token devueltopor el WSAA.|1..1|String|
|sign|Firma devueltapor el WSAA|1..1|String|
|cuitRepresentada|CUIT del contribuyente emisor<br>o representado|1..1|CUIT|
|idPersona|CUIT del cual se solicitan los<br>datos|1..1|CUIT|
|Tipo Metadata:Información adici|onal.|||
|FechaHora|Fecha yhora de proceso|0..1|DateTime|
|servidor|Nombre del equipo que<br>procesó el|0..1|String|
|Tipo Persona: Datospropios del|contribuyente|||
|idPersona|CUIT del cual se solicitaron los<br>datos.|0..1|CUIT|
|tipoPersona|Tipo de la persona (Fisica o<br>Juridica)|0..1|TipoPersona|
|tipoClave|Tipo dela clave solicitada|0..1|TipoClave|
|estadoClave|Estado dela clave solicitada|0..1|EstadoClave|
|nombre|Nombre delcontribuyente|0..1|String|
|apellido|Apellido delcontribuyente|0..1|String|
|razonSocial|Razónsocialdelcontribuyente|0..1|String|
|tipoDocumento|Tipo del documento del<br>contribuyente|0..1|TipoDocumento|
|numeroDocumento|Número del documento del<br>contribuyente|0..1|String|
|dependencia|Dependencia del contribuyente|0..1|Dependencia|
|actividad|Actividad principal declarada<br>porelcontribuyente|0..1|Actividad|
|domicilio|Domicilios delcontribuyente|0..*|Domicilio|
|descripcionActividad Principal|Descripción de la actividad<br>según SUPA.|1..1|String|
|idActividadPrincipal|Identificador de la actividad<br>principal según SUPA.|1..1|Long|
|claveInactivaAsociada|Clave inactiva asociada al<br>contribuyente|0..*|CUIT|



Pág. 10 

###### Consulta a Padrón Alcance 10 

|**Campo**|**Descripción**|**Mult.**|<br>**Tipo**|
|---|---|---|---|
|Tipo Dependencia: Dependencia|del contribuyente|||
|idDependencia|Código de la dependencia del<br>contribuyente|1..1|Integer|
|descripcionDependencia|Descripción de a dependencia<br>del contribuyente|1..1|String|
|TipoActividad: Actividad económ|ica|||
|descripcionActividad|Descripción de la actividad<br>según SUPA.|1..1|String|
|idActividad|Identificador de la actividad<br>según SUPA.|1..1|Long|
|nomenclador|Nomenclador al que pertenece<br>la actividad|1..1|Long|
|orden|Orden de la actividad del<br>contribuyente: 1-Principal|1..1|Long|
|periodo|Período de alta de la actividad|1..1|AAAAMM|
|Tipo Domicilio: Domicilio declara|dopor el contribuyente|||
|tipoDomicilio|Tipo de domicilio según SUPA|1..1|TipoDomicilio|
|direccion|Dirección: Calle, numero,<br>depto,etc.|1..1|String|
|Localidad|Localidad|1..1|String|
|codPostal|Código postal|1..1|String|
|idProvincia|Identificador de la provincia<br>según SUPA|1..1|Int|
|descripcionProvincia|Nombre de la provincia según<br>SUPA|1..1|String|
|datoAdicional|Dato adicional del domicilio.|0..1|String|
|tipoDatoAdicional|Tipo de dato adicional del<br>domicilio según SUPA|0..1|TipoDatoAdicional|



Pág. 11 

Consulta a Padrón Alcance 10 

##### **5 ANEXOS:** 

##### **5.1 Valores de Tipo Documento:** 

|**tipoDocumento**|**Descripción**|
|---|---|
|LC|LIBRETA CIVICA|
|LE|LIBRETA DE ENROLAMIENTO|
|CI|CEDULA DE IDENTIDAD|
|TRAM|EN TRAMITE|
|ACTA|ACTA DE NACIMIENTO|
|PAS|PASAPORTE|
|DNI|DOC.NACIONAL DE IDENTIDAD|
|INDET|INDETERMINADO<br>|
|CERT|CERTIFICADO DE MIGRACIÓN|
|DIEXT|DOCUMENTO IDENTIDAD EXTRANJERO<br>|
|DNI M|D.N.I.(N° MÚLTIPLE)|
|INDOC|ANSESINDOCUMENTADO|



##### **5.2 Valores Tipo Dato Adicional:** 

BARRIO 

PARAJE 

NO DETERMINADO 

ESTAFETA 

ENTRE LAS CALLES: 

ESQUINA 

SITIO WEB 

Pág. 12 

