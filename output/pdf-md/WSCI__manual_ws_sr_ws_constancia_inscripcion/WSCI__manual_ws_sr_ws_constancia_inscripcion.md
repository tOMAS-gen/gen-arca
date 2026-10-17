---
source_pdf: WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf
pages: 33
---

> **Fuente original:** [WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf](../../assets/pdf/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0001-00.png)


## **Consulta a Padrón** 

# **Constancia de Inscripción ws_sr_constancia_inscripcion** 

Versión 4.1 – Marzo 2026 

**TÍTULO** TEXTO 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0002-00.png)


#### **Historial de modificaciones** 

|**Ver**|**Fecha**|**Edición**|**Descripción**|
|---|---|---|---|
|1.0|13/01/17|DINTR|Versión inicial del documento|
|2.0|27/11/17|DINTR|Cambio de nombre del WS de ws_sr_padron_a5 a<br>**ws_sr_constancia_inscripcion**|
|3.0|27/11/18|DINTR|Nuevo método getPersonaList|
|3.1|08/02/19|DINTR|Se documenta, por ejemplo, error en getPersonaList cuando<br>no existe el CUIT|
|3.2|08/03/19|DINTR|Se agrega la descripción del campo impuesto en<br>datosMonotributo|
|3.3|17/10/19|DINTR|Se agregan los metodos getPersona_v2 y getPersonaList_v2|
|3.4|02/05/23|DI SIRE|Agregado de anexo con listado de errores por validaciones y<br>se incorpora el dato de persona fallecida en Datos Generales|
|3.5|13/12/2023|DI SIRE|Se elimina la referencia a "TIPO COMPONENTE -<br>Componentes de la persona jurídica monotributista por no<br>estar vigente.|
|3.6|31/01/2025|DI SIRE|Se agrega al impuesto: la descripción del motivo (<`motivo>`) y<br>el id del estado (`<estadoImpuesto>`)|
|3.7|04/07/2025|DI SIRE|Se incorpora mensaje de error al punto 5.3|
|3.8|06/02/2026|DI SIRE|Se incorpora fecha de solicitud|
|3.9|25/02/2026|DI SIRE|Corrección links en apartados 2 y 2.3|
|4.0|26/02/2026|DI SIRE|Agregado de aclaraciones por Régimen de DJ simplificada de<br>ganancias|
|4.1|27/02/2026|DI SIRE|Modificación links WSDL de afip a arca. Correcciones en<br>apartado de Tipos de datos complejos y agregado de ejemplo<br>metodo getPersona_v2 con caracterización incluida.|



_Pág. 1 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0003-00.png)


#### **Contenido** 

### **Indice** 

|**INTRODUCCIÓN....................................................................................................................................3**|
|---|
|ALCANCE....................................................................................................................................................3|
|DEFINICIONES..............................................................................................................................................3|
|**WEB SERVICES....................................................................................................................................4**|
|ARQUITECTURA DEWEBSERVICES DEARCA...................................................................................................4<br>|
|SOPORTETÉCNICO.......................................................................................................................................4|
|ACCESO ALWEBSERVICE.............................................................................................................................4|
|IDDELWEBSERVICE...................................................................................................................................4|
|URLS DELWEBSERVICE.............................................................................................................................4|
|**MÉTODOS..............................................................................................................................................5**|
|DUMMY(VERIFICACIÓN DEL SERVICIO)................................................................................................................5|
|SOLICITUD..................................................................................................................................................5|
|RESPUESTA.................................................................................................................................................5|
|EJEMPLO....................................................................................................................................................5|
|MÉTODO GETPERSONA_V2............................................................................................................................7<br>|
|SOLICITUD..................................................................................................................................................7<br>|
|RESPUESTA.................................................................................................................................................8<br>|
|EJEMPLO....................................................................................................................................................9|
|MÉTODO GETPERSONALIST_V2.....................................................................................................................13|
|SOLICITUD................................................................................................................................................13|
|RESPUESTA...............................................................................................................................................14|
|EJEMPLO..................................................................................................................................................15|
|**DEFINICIONES DE TIPOS DE DATOS...............................................................................................21**|
|TIPOS DE DATOS SIMPLES.............................................................................................................................21|
|TIPOS DEDATOSCOMPLEJOS.......................................................................................................................21|
|**ANEXOS...............................................................................................................................................27**|
|VALORESTIPOREGIMEN:..............................................................................................................................27|
|VALORESTIPODATOADICIONAL:.....................................................................................................................28|
|VALIDACIONES Y MENSAJES DE ERROR:............................................................................................................29<br>..............................................................................................................................................................29|



_Pág. 2 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0004-00.png)


### **1 Introducción** 

El servicio de Consulta de la Constancia de Inscripción de Padrón, antes llamado de Alcance 5 (ws_sr_padron_a5), permite que un organismo externo acceda a los datos de la constancia de un contribuyente registrado en el Padrón de ARCA. 

La consulta se realiza mediante un webService SOAP que básicamente recibe como parámetro una CUIT y responde, con los datos que constituyen la constancia de inscripción del contribuyente identificado con la misma. 

Este documento está dirigido a quienes tengan la misión de probar y utilizar este webService. 

Para tener acceso a este webService el organismo usuario debe obtener un ticket de 

acceso. 

El proceso de obtención del ticket de acceso esta fuera del alcance de este documento. 

##### **1.1 Alcance** 

Este WS se puede utilizar para acceder a datos de un contribuyente relacionados con su constancia de inscripción. 

##### **1.2 Definiciones, Siglas y Abreviaturas** 

|WSAA|Web Service de Autenticación y Autorización de ARCA|
|---|---|
|SUPA|Sistema único de parámetros. Tablas disponibles en el webservice Consulta de|
||Padrón Alcance 100 (w_sr_padron_a100).|



_Pág. 3 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0005-00.png)


#### **2. Web Services** 

##### **2.1.Arquitectura de Web Services de ARCA** 

Documentación disponible en https://www.arca.gob.ar/ws/ . 

##### **2.2.Soporte Técnico** 

Envía un correo a sri@arca.gob.ar cumpliendo los siguientes requisitos: 

- Asunto: Indicar ID del Web Service y Ambiente (Homologación o Producción). 

- Adjuntos: Incluir los archivos de request y response. 

##### **2.3.Acceso al Web Service** 

Exceptuando el método dummy, todas las invocaciones requieren credenciales válidas (token y sign). 

Estas se obtienen a través del servicio WSAA y son específicas para cada ambiente (Homologación o Producción). 

##### **2.4.ID del Web Service** 

El id es ws_sr_constancia_inscripcion. 

##### **2.5.URLs del Web Service** 

|Ambiente|URL|
|---|---|
|Testing|https://awshomo.arca.gob.ar/sr-padron/webservices/personaServiceA5?WSDL|
|Producción|https://aws.arca.gob.ar/sr-padron/webservices/personaServiceA5?WSDL|



_Pág. 4 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0006-00.png)


#### **3. Métodos** 

##### **3.1.dummy (Verificación del servicio)** 

**Nombre método:** **_dummy_** 

**Descripción:** El método dummy verifica el estado y la disponibilidad de los elementos principales del servicio (aplicación, autenticación y base de datos). 

###### **3.1.1. Solicitud:** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:a5="http://a5.soap.ws.server.puc.sr/"> 

<soapenv:Header/> <soapenv:Body> <a5:dummy/> </soapenv:Body> </soapenv:Envelope> 

###### **3.1.2. Respuesta:** 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> 

<soap:Body> 

<ns2:dummyResponse xmlns:ns2="http://a5.soap.ws.server.puc.sr/"> 

<return> <appserver>?</appserver> <authserver>?</authserver> <dbserver>?</dbserver> </return> </ns2:dummyResponse> 

</soap:Body> </soap:Envelope> 

Donde **dummyResponse** es del tipo dummyResponse definido en el WSDL y contiene la etiqueta return del tipo **dummyReturn** . 

Los valores de los atributos **_appserver, authserver y dbserver_** pueden ser **OK** o, en caso de falla, **ERROR** . 

###### **3.1.3. Ejemplo:** 

Invocación del métddo: 

_Pág. 5 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0007-00.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:a5="http://a5.soap.ws.server.puc.sr/"> 

<soapenv:Header/> <soapenv:Body> <a5:dummy/> </soapenv:Body> </soapenv:Envelope> 

Respuesta del método: 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <soap:Body> <ns2:dummyResponse xmlns:ns2="http://a5.soap.ws.server.puc.sr/"> 

<return> <appserver>OK</appserver> <authserver>OK</authserver> <dbserver>OK</dbserver> </return> </ns2:dummyResponse> </soap:Body> </soap:Envelope> 

_Pág. 6 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0008-00.png)


##### **3.2. Método getPersona_v2** 

**Nombre método:** **_getPersona_v2_** 

**Descripción:** Devuelve el detalle de todos los datos, correspondientes a la constancia de inscripción, del contribuyente solicitado. 

##### **3.2.1. Solicitud** 

##### **Esquema:** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:a5="http://a5.soap.ws.server.puc.sr/"> 

<soapenv:Header/> <soapenv:Body> <a5:getPersona_v2> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> <idPersona>?</idPersona> </a5:getPersona_v2> </soapenv:Body> </soapenv:Envelope> 

Donde **_a5:getPersona_v2_** es del tipo **_getPersona_v2_** y engloba los parámetros de entrada: 

**token y sign:** Los mismos son devueltos por el web service de autenticación WSAA. 

**cuitRepresentada** : Debe coincidir con alguna de las CUITS listadas en la sección **_relations_** del token enviado. Debe ser en representación de que organismo se solicita la operación. 

**idPersona:** Es la clave de la que se solicitan los datos. 

_Pág. 7 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0009-00.png)


##### **3.2.2. Respuesta** 

##### **Esquema:** 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <soap:Body> <ns2:getPersona_v2Response xmlns:ns2="http://a5.soap.ws.server.puc.sr/"> <personaReturn> <metadata> <fechaHora>?</fechaHora> <servidor>?</servidor> </metadata> <datosGenerales> <apellido>...</apellido> <domicilioFiscal> … </domicilioFiscal> <esSucesion>- -SI - -</esSucesion> <estadoClave>...</estadoClave> <idPersona>...</idPersona> <mesCierre>..</mesCierre> <nombre>...</nombre> <tipoClave>...</tipoClave> <tipoPersona>...</tipoPersona> </datosGenerales> <datosRegimenGeneral> <actividad>... </actividad> <impuesto>… </impuesto> </datosRegimenGeneral> <datosMonotributo>…</datosMonotributo> <errorConstancia>....</ errorConstancia> <errorRegimenGeneral>....</ errorRegimenGeneral> <errorMonotributo>....</errorMonotributo> </personaReturn> </ns2:getPersona_v2Response> </soap:Body> </soap:Envelope> 

Donde **_getPersona_v2Response, personaReturn, metadata, datosGenerales, datosRegimenGeneral, datosMonotributo, errorConstancia, errorRegimenGeneral y errorMonotributo_** son del tipo del mismo nombre, definidos en el WSDL del servicio. 

_Pág. 8 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0010-00.png)


##### **3.2.3. Ejemplo** 

##### **Invocación del método:** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:a5="http://a5.soap.ws.server.puc.sr/"> 

<soapenv:Header/> 

<soapenv:Body> <a5:getPersona_v2> <token>${tokensign#token}</token> <sign>${tokensign#sign}</sign> <cuitRepresentada>${parametros#cuit_representada}</cuitRepresentada> <idPersona>20164755100</idPersona> </a5:getPersona_v2> </soapenv:Body> </soapenv:Envelope> 

##### **<u>Respuesta del ejemplo:</u>** 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> 

<soap:Body> <ns2:getPersona_v2Response xmlns:ns2="http://a5.soap.ws.server.puc.sr/"> 

<personaReturn> <datosGenerales> <apellido>SKIOGEK OGIUPE</apellido> <caracterizacion> 

<descripcionCaracterizacion>IVA ANUAL 

AGROPECUARIO</descripcionCaracterizacion> <fechaSolicitud>20030316</fechaSolicitud> <idCaracterizacion>17</idCaracterizacion> <periodo>19010101</periodo> </caracterizacion> <caracterizacion> <descripcionCaracterizacion>CUENTA CORRIENTE</descripcionCaracterizacion> <fechaSolicitud>20070901</fechaSolicitud> 

_Pág. 9 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0011-00.png)


<idCaracterizacion>82</idCaracterizacion> <periodo>20070901</periodo> </caracterizacion> <caracterizacion> <descripcionCaracterizacion>CATEGORÍA A: MUY BAJO RIESGO</descripcionCaracterizacion> <fechaSolicitud>20161025</fechaSolicitud> <idCaracterizacion>354</idCaracterizacion> <periodo>20161025</periodo> </caracterizacion> <caracterizacion> <descripcionCaracterizacion>GANANCIAS SIMPLIFICADA LEY 27.779</descripcionCaracterizacion> <fechaSolicitud>20260220</fechaSolicitud> <idCaracterizacion>639</idCaracterizacion> <periodo>20250101</periodo> </caracterizacion> <domicilioFiscal> <codPostal>7007</codPostal> <datoAdicional>BARRIO ANTONIO CARLOS</datoAdicional> <descripcionProvincia>BUENOS AIRES</descripcionProvincia> <direccion>SAN MANUEL 9</direccion> <idProvincia>1</idProvincia> <localidad>SAN MANUEL</localidad> <tipoDatoAdicional>BARRIO</tipoDatoAdicional> <tipoDomicilio>FISCAL</tipoDomicilio> </domicilioFiscal> <esSucesion>NO</esSucesion> <estadoClave>ACTIVO</estadoClave> <idPersona>20164755100</idPersona> <mesCierre>12</mesCierre> 

_Pág. 10 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0012-00.png)


<nombre>OGIEK KPSGR</nombre> <tipoClave>CUIT</tipoClave> <tipoPersona>FISICA</tipoPersona> </datosGenerales> <datosRegimenGeneral> <actividad> <descripcionActividad>CULTIVO DE CEREALES N.C.P., EXCEPTO LOS DE USO FORRAJERO</descripcionActividad> <idActividad>11119</idActividad> <nomenclador>883</nomenclador> <orden>1</orden> <periodo>201311</periodo> </actividad> <categoriaAutonomo> <descripcionCategoria>T3 CAT II INGRESOS DESDE $25.001</descripcionCategoria> <idCategoria>302</idCategoria> <idImpuesto>308</idImpuesto> <periodo>200703</periodo> </categoriaAutonomo> <impuesto> <descripcionImpuesto>GANANCIAS PERSONAS FISICAS</descripcionImpuesto> <estadoImpuesto>AC</estadoImpuesto> <idImpuesto>11</idImpuesto> <motivo>INSCRIPCIÓN TRAMITADA EN AGENCIA</motivo> <periodo>199203</periodo> </impuesto> <impuesto> <descripcionImpuesto>IVA</descripcionImpuesto> <estadoImpuesto>AC</estadoImpuesto> 

_Pág. 11 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0013-00.png)


<idImpuesto>30</idImpuesto> <motivo>INSCRIPCIÓN TRAMITADA EN AGENCIA</motivo> <periodo>199911</periodo> </impuesto> <impuesto> <descripcionImpuesto>APORTES SEG.SOCIAL AUTONOMOS</descripcionImpuesto> <estadoImpuesto>AC</estadoImpuesto> <idImpuesto>308</idImpuesto> <motivo>INSCRIPCIÓN NO TRAMITADA EN AGENCIA</motivo> <periodo>200703</periodo> </impuesto> </datosRegimenGeneral> <metadata> <fechaHora>2026-02-26T15:52:37.653-03:00</fechaHora> <servidor>qa-sr-padron-ws.cloudhomo.afip.gob.ar</servidor> </metadata> </personaReturn> </ns2:getPersona_v2Response> 

</soap:Body> </soap:Envelope> 

¿Y el método **getPersona** ? Este sigue estando para conservar la compatibilidad con soluciones ya desarrolladas pero alentamos a la adopción de este nuevo método que incluye todas las actividades del monotributista y las caracterizaciones vigentes. 

_Pág. 12 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0014-00.png)


##### **3.3. Método getPersonaList_v2** 

**Nombre método:** **_getPersonaList_v2_** 

**Descripción:** Devuelve idénticos datos que el método getPersona_v2, pero para una lista de hasta 250 claves tributarias. 

##### **3.3.1. Solicitud** 

**Esquema:** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:a5="http://a5.soap.ws.server.puc.sr/"> <soapenv:Header/> <soapenv:Body> <a5:getPersonaList_v2> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> <idPersona>?</idPersona> ……... <idPersona>?</idPersona> </a5:getPersonaList_v2> </soapenv:Body> </soapenv:Envelope> 

Donde **_a5:getPersonaList_v2_** es del tipo **_getPersonaList_v2_** y engloba los parámetros de entrada: 

**token y sign:** Los mismos son devueltos por el web service de autenticación WSAA. 

**cuitRepresentada** : Debe coincidir con alguna de las CUITS listadas en la sección **_relations_** del token enviado. Debe ser en representación de que organismo se solicita la operación. 

**idPersona:** Es la clave de la que se solicitan los datos. 

_Pág. 13 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0015-00.png)


##### **3.3.2. Respuesta** 

##### **Esquema:** 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <soap:Body> <ns2:getPersonaList_v2Response xmlns:ns2="http://a5.soap.ws.server.puc.sr/"> <personaListReturn> <metadata> <fechaHora>?</fechaHora> <servidor>?</servidor> </metadata> <persona> <datosGenerales>…..</datosGenerales> <datosRegimenGeneral>....</datosRegimenGeneral> <datosMonotributo>…</datosMonotributo> <errorConstancia>....</ errorConstancia> <errorRegimenGeneral>....</ errorRegimenGeneral> <errorMonotributo>....</errorMonotributo> </persona> <persona>...<persona> ……. <persona>...<persona> </personaListReturn> </ns2:getPersonaList_v2Response> </soap:Body> </soap:Envelope> 

Donde **_getPersonaList_v2Response, personaListReturn, metadata, persona, datosGenerales, datosRegimenGeneral, datosMonotributo, errorConstancia, errorRegimenGeneral y errorMonotributo_** son del tipo del mismo nombre, definidos en el WSDL del servicio. 

_Pág. 14 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0016-00.png)


##### **3.3.3. Ejemplo** 

##### **Invocación del método:** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:a5="http://a5.soap.ws.server.puc.sr/"> <soapenv:Header/> <soapenv:Body> <a5:getPersonaList_v2> 

<token>PD94bWwgdmVylcnNpb249IjIuMCI+CiAgICA8aWQgc3JjPSJDTj13c2FhaG9 tbywgTz1BRklQLCBNvPgo=</token> 

<sign>Dtjsx5ddKZPm86zJO1mtpGEXFAMfF4p9xQQq9wjc3S04=</sign> <cuitRepresentada>20140363605</cuitRepresentada> <idPersona>20224107030</idPersona> <idPersona>27015942210</idPersona> <idPersona>12345678901</idPersona>  <!--CUIT inexistente--> </a5:getPersonaList_v2> </soapenv:Body> </soapenv:Envelope> 

##### **Respuesta del ejemplo:** 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <soap:Body> <ns2:getPersonaList_v2Response xmlns:ns2="http://a5.soap.ws.server.puc.sr/"> <personaListReturn> <metadata> <fechaHora>2018-11-27T12:03:48.839-03:00</fechaHora> <servidor>localhost</servidor> </metadata> <persona> <datosGenerales> <apellido>FRANCO AGUSTIN</apellido> <domicilioFiscal> <codPostal>1828</codPostal> <descripcionProvincia>BUENOS AIRES</descripcionProvincia> <direccion>ALEM 5982</direccion> 

_Pág. 15 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0017-00.png)


<idProvincia>1</idProvincia> <localidad>BANFIELD</localidad> <tipoDomicilio>FISCAL</tipoDomicilio> </domicilioFiscal> <esSucesion>NO</esSucesion> <estadoClave>ACTIVO</estadoClave> <idPersona>20224107030</idPersona> <mesCierre>12</mesCierre> <nombre>SEVERINO</nombre> <tipoClave>CUIT</tipoClave> <tipoPersona>FISICA</tipoPersona> </datosGenerales> <datosRegimenGeneral> <actividad> <descripcionActividad>CULTIVO DE TRIGO</descripcionActividad> <idActividad>11112</idActividad> <nomenclador>883</nomenclador> <orden>9</orden> <periodo>201311</periodo> </actividad> <actividad> <descripcionActividad>CULTIVO DE MAÍZ</descripcionActividad> <idActividad>11121</idActividad> <nomenclador>883</nomenclador> <orden>5</orden> <periodo>201311</periodo> </actividad> <actividad> <descripcionActividad>CULTIVO DE CEREALES DE USO FORRAJERO N.C.P.</descripcionActividad> <idActividad>11129</idActividad> <nomenclador>883</nomenclador> <orden>8</orden> <periodo>201311</periodo> </actividad> <actividad> <descripcionActividad>CULTIVO DE PASTOS DE USO 

_Pág. 16 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0018-00.png)


FORRAJERO</descripcionActividad> <idActividad>11130</idActividad> <nomenclador>883</nomenclador> <orden>6</orden> <periodo>201311</periodo> </actividad> <actividad> <descripcionActividad>CULTIVO DE SOJA</descripcionActividad> <idActividad>11211</idActividad> <nomenclador>883</nomenclador> <orden>7</orden> <periodo>201311</periodo> </actividad> <actividad> <descripcionActividad>CULTIVO DE GIRASOL</descripcionActividad> <idActividad>11291</idActividad> <nomenclador>883</nomenclador> <orden>3</orden> <periodo>201311</periodo> </actividad> <actividad> <descripcionActividad>CULTIVO DE OLEAGINOSAS N.C.P. EXCEPTO SOJA Y GIRASOL</descripcionActividad> <idActividad>11299</idActividad> <nomenclador>883</nomenclador> <orden>2</orden> <periodo>201311</periodo> </actividad> <actividad> <descripcionActividad>CULTIVO DE LEGUMBRES FRESCAS</descripcionActividad> <idActividad>11341</idActividad> <nomenclador>883</nomenclador> <orden>4</orden> <periodo>201311</periodo> </actividad> <actividad> <descripcionActividad>SERVICIOS DE ASESORAMIENTO, DIRECCIÓN Y 

_Pág. 17 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0019-00.png)


GESTIÓN EMPRESARIAL REALIZADOS POR INTEGRANTES DE CUERPOS DE DIRECCIÓN EN SOCIEDADES EXCEPTO LAS ANÓNIMAS</descripcionActividad> <idActividad>702092</idActividad> <nomenclador>883</nomenclador> <orden>1</orden> <periodo>201311</periodo> </actividad> <impuesto> <descripcionImpuesto>GANANCIAS PERSONAS FISICAS</descripcionImpuesto> <estadoImpuesto>AC</estadoImpuesto> <idImpuesto>11</idImpuesto> <motivo>INSCRIPCIÓN TRAMITADA EN AGENCIA</motivo> <periodo>200512</periodo> </impuesto> <impuesto> <descripcionImpuesto>IVA</descripcionImpuesto> <estadoImpuesto>AC</estadoImpuesto> <idImpuesto>30</idImpuesto> <motivo>INSCRIPCIÓN TRAMITADA EN AGENCIA</motivo> <periodo>200705</periodo> </impuesto> <impuesto> <descripcionImpuesto>APORTES SEG.SOCIAL AUTONOMOS</descripcionImpuesto> <estadoImpuesto>AC</estadoImpuesto> <idImpuesto>308</idImpuesto> <motivo>INSCRIPCIÓN TRAMITADA EN AGENCIA</motivo> <periodo>200512</periodo> </impuesto> </datosRegimenGeneral> </persona> <persona> <datosGenerales> <apellido>INTENTAR</apellido> <domicilioFiscal> <codPostal>5881</codPostal> 

_Pág. 18 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0020-00.png)


<descripcionProvincia>SAN LUIS</descripcionProvincia> <direccion>AV LOS INCAS 4137</direccion> <idProvincia>11</idProvincia> <localidad>MERLO</localidad> <tipoDomicilio>FISCAL</tipoDomicilio> </domicilioFiscal> <esSucesion>NO</esSucesion> <estadoClave>ACTIVO</estadoClave> <idPersona>27015942210</idPersona> <mesCierre>12</mesCierre> <nombre>JAZMIN</nombre> <tipoClave>CUIT</tipoClave> <tipoPersona>FISICA</tipoPersona> </datosGenerales> <datosMonotributo> <actividadMonotributista> <descripcionActividad>PREST. DE SERVICIO O LOCACIÓN</descripcionActividad> <idActividad>8</idActividad> <nomenclador>1</nomenclador> <orden>0</orden> <periodo>201803</periodo> </actividadMonotributista> <categoriaMonotributo> <descripcionCategoria>B LOCACIONES DE SERVICIO</descripcionCategoria> <idCategoria>36</idCategoria> <idImpuesto>20</idImpuesto> <periodo>201804</periodo> </categoriaMonotributo> <impuesto> <descripcionImpuesto>MONOTRIBUTO</descripcionImpuesto> <estadoImpuesto>AC</estadoImpuesto> <idImpuesto>20</idImpuesto> <motivo>Recategorización</motivo> <periodo>201803</periodo> </impuesto> </datosMonotributo> 

_Pág. 19 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0021-00.png)


<datosRegimenGeneral> <actividad> <descripcionActividad>SERVICIOS DE ALOJAMIENTO EN HOTELES, HOSTERÍAS Y RESIDENCIALES SIMILARES, EXCEPTO POR HORA, QUE NO INCLUYEN SERVICIO DE RESTAURANTE AL PÚBLICO</descripcionActividad> <idActividad>551023</idActividad> <nomenclador>883</nomenclador> <orden>1</orden> <periodo>201311</periodo> </actividad> <impuesto> <descripcionImpuesto>EMPLEADOR-APORTES SEG. SOCIAL</descripcionImpuesto> <estadoImpuesto>AC</estadoImpuesto> <idImpuesto>301</idImpuesto> <motivo>Inscripción tramitada en agencia</motivo> <periodo>200004</periodo> </impuesto> </datosRegimenGeneral> </persona> <persona> <errorConstancia> <error>No existe persona con ese Id</error> <idPersona>12345678901</idPersona> </errorConstancia> </persona> </personaListReturn> </ns2:getPersonaList_v2Response> </soap:Body> </soap:Envelope> 

¿Y el método **getPersona_v2** ? Como en el otro caso, este también sigue estando para conservar la compatibilidad con soluciones ya desarrolladas pero alentamos a la adopción de este nuevo método que incluye todas las actividades del monotributista y las caracterizaciones vigentes. 

_Pág. 20 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0022-00.png)


#### **4. Definiciones de tipos de datos** 

##### **4.1.Tipos de datos simples** 

Los datos simples tienen una longitud determinada. Según el tipo base se pueden dar los siguientes casos: 

- Longitud N: El campo tiene longitud fija de N dígitos o caracteres. 

- Longitud M-N: El campo tiene longitud variable de tamaño M a N, siendo M<N. 

|**Tipo dato**|**Base**|**Longitud**|**Notas**|
|---|---|---|---|
|CUIT|long|11||
|TipoPersona|String||Valores: FISICA o JURIDICA|
|TipoClave|String||Valores: CUIT,CUIL o CDI|
|EstadoClave|String||Valores: ACTIVO, INACTIVO|
|TipoRegimen|String||Valores: VerTabla 5.1|
|TipoDomicilio|String||Valores: FISCAL, LEGAL/REAL|
|TipoDatoAdicional|String||Valores: VerTabla 5.2|



##### **4.2.Tipos de Datos Complejos** 

Los campos dentro de un tipo complejo tienen una multiplicidad (M) determinada, esto es, cuantas veces puede o debe aparecer la etiqueta de dicho campo. Las distintas variantes son: 

- 0..1: Campo opcional que se especifica como máximo una sola vez. 

- 0..*: Campo opcional que se especifica cero, una o muchas veces. 

- 1..1: Campo obligatorio que se especifica una vez. 

- 1..*: Campo obligatorio que se especifica una o más veces. 

El tipo de dato simple y la multiplicidad que define a un atributo tiene relevancia dentro de los tipos complejos utilizados en los request o solicitud. El principal objetivo es ordenar y restringir el ingreso de datos por parte del usuario. 

En el response o respuesta, los tipos simple y multiplicidad son ignorados en la documentación, ya que es la respuesta por parte de los servidores de ARCA. Por simplicidad, en los tipos de datos complejos pertenecientes exclusivamente a datos de respuesta, se declaran los atributos con multiplicidad opcional (0..1 o 0..*) y se definen con los tipos base (string, float, int, etc.). 

_Pág. 21 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0023-00.png)


|**Campo**|**Descripción**|
|---|---|
|**Tipo getPersona_v2 :** <br>para la utilización del W|Información asociada a la autenticación y autorización requerida<br>S, más los parámetros propios del mismo.|
|token|Token devuelto por el WSAA.|
|sign|Firma devuelta por el WSAA|
|cuitRepresentada|CUIT del contribuyente emisor o representado.|
|idPersona|CUIT del cual se solicitan los datos|
|**Tipo getPersonaList_**<br>requerida para la utiliza|**v2 :**Información asociada a la autenticación y autorización<br>ción del WS, más los parámetros propios del mismo.|
|token|Token devuelto por el WSAA.|
|sign|Firma devuelta por el WSAA|
|cuitRepresentada|CUIT del contribuyente emisor o representado.|
|idPersona|CUIT del cual se solicitan los datos|
|**Tipo metadata:**Inform<br>|ación adicional.<br>|
|fechaHora|Fecha y hora de proceso|
|servidor|Nombre del equipo que procesó el requerimiento|
|**Tipo datosGenerales**:<br>|<br>Datos propios del contribuyente<br>|
|idPersona|CUIT del cual se solicitaron los datos.|
|tipoPersona|Tipo de la persona (Fisica o Juridica)|
|tipoClave|Tipo de la clave solicitada|
|estadoClave|Estado de la clave solicitada|
|nombre|Nombre del contribuyente|
|apellido|Apellido del contribuyente|
|razonSocial|Razón social del contribuyente|
|esSucesion|Corresponde a persona física fallecida|
|mesCierre|Mes de cierre de balance del contribuyente|
|fechaContratoSocial|Fecha del contrato social del contribuyente|
|dependencia<br>domicilioFiscal|Dependencia del contribuyente<br>Domicilio fiscal del contribuyente (tipoDomicilio=”FISCAL”)|



_Pág. 22 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0024-00.png)


|**Campo**|**Descripción**|
|---|---|
|caracterizacion|Caracterizaciones|
|**Tipo datosRegimenGen**|**eral:**Datos de régimen general de impuestos|
|impuesto|Impuestos inscriptos del contribuyente|
|categoriaAutonomo|Categoria del contribuyente en autónomos|
|regimen|Regimenes inscriptos del contribuyente|
|actividad|Actviidades del contribuyente|
|**Tipo datosMonotributo:**|Datos del régimen de monotributo del contribuyente|
|impuesto|Impuestos inscriptos del contribuyente|
|actividadMonotributista|Actividad en monotributo del contribuyente|
|categoriaMonotributo|Categoria en monotributo del contribuyente|
|componenteDeSociedad|Componentes de la sociedad monotributista|
|actividad|Actviidades del contribuyente|
|**Tipo errorConstancia:**E|rrores comunes de la constancia|
|idPersona|CUIT del cual se solicitaron los datos|
|nombre|Nombre de la persona física|
|apellido|Apellido de la persona física|
|error|Error encontrado en los datos comunes de las constancias|
|**Tipo errorRegimenGene**|**ral:**Errores de la constancia del régimen general|
|error|Error encontrado para la emisión de la constancia del régimen<br>general|
|mensaje|Mensaje: “No cumple con las condiciones para enviar datos del<br>regimen general”|
|**Tipo errorMonotributo:**|Errores de la constancia del régimen de monotributo|
|error|Error encontrado para la emisión de la constancia de<br>monotributo|
|mensaje|Mensaje fijo “No cumple con las condiciones para enviar datos<br>monotributo”|
|**Tipo Dependencia**: Depe|ndencia del contribuyente|
|idDependencia|Código de la dependencia del contribuyente|



_Pág. 23 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0025-00.png)


|**Campo**|**Descripción**|
|---|---|
|descripcionDependenci|a Descripción de a dependencia del contribuyente|
|codPostal|Código postal de la dependencia|
|direccion|Dirección de la dependencia|
|idProvincia|Identificador de la provincia según SUPA|
|descripcionProvincia|Nombre de la provincia según SUPA|
|Localidad|Localidad|
|**Tipo Actividad**: Activida|d económica|
|descripcionActividad|Descripción de la actividad según SUPA.|
|idActividad|Identificador de la actividad según SUPA.|
|nomenclador|Nomenclador al que pertenece la actividad|
|orden|Orden de la actividad del contribuyente (1:Principal,<br>2:Secundaria, etc).|
|periodo|Período de alta de la actividad|
|**Tipo Categoría**: Catego|ría del impuesto en el que está inscripto el contribuyente|
|descripcionCategoria|Descripción de la categoría según SUPA.|
|idCategoria|Identificador de la categoría según SUPA.|
|IdImpuesto|Impuesto al que pertenece la categoria.|
|periodo|Período inicial del estado de la categoría|
|**Tipo Impuesto**: Impues<br>|to inscripto del contribuyente<br>|
|descripcionImpuesto|Descripción del impuesto según SUPA.|
|IdImpuesto|Identificador del impuesto en SUPA..|
|estadoImpuesto|Identificador del estado del impuesto en SUPA<br>(tipo_estado_impuesto)|
|motivo|Descripción del motivo del impuesto|
|periodo|Período inicial del estado del impuesto|
|**Tipo Regimen**: Régime|<br>n del impuesto en el que está inscripto el contribuyente|
|descripcionRegimen|Descripción del régimen según SUPA.|



_Pág. 24 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0026-00.png)


|**Campo**|**Descripción**|
|---|---|
|idRegimen|Identificador del regimen según SUPA.|
|IdImpuesto|Impuesto al que pertenece el régimen.|
|periodo|Período inicial del estado del reǵimen|
|tipoRegimen|Tipo del régimen inscripto.|
|**Tipo Domicilio**: Domicilio|declarado por el contribuyente|
|tipoDomicilio|Tipo de domicilio según SUPA|
|direccion|Dirección: Calle, numero, depto, etc.|
|Localidad|Localidad|
|codPostal|Código postal|
|idProvincia|Identificador de la provincia según SUPA|
|descripcionProvincia|Nombre de la provincia según SUPA|
|tipoDatoAdicional|Tipo de dato adicional del domicilio según SUPA|
|datoAdicional|Dato adicional del domicilio.|
|**Caracterización:**||
|idCaracterizacion|Identificador de la caracterización según<br>SUPA.E_CARACTERIZACION|
|descripcionCaracterizaci<br>on|Descripción de la caracterización según<br>SUPA.E_CARACTERIZACION|
|periodo|Período de validez para la caracterización.|
|fechaSolicitud|Fecha de trámite|



##### **Régimen de Declaración Jurada Simplificada del Impuesto a las Ganancias** 

La adhesión de un contribuyente al Régimen de Declaración Jurada Simplificada del Impuesto a las Ganancias, se consigna a través de una caracterización. La misma se visualiza con los siguientes datos, establecidos por el art 2 del anexo del Dto 93/26: 

· idCaracterizacion: 639 

· descripcionCaracterizacion: GANANCIAS SIMPLIFICADA LEY 27.779 

· periodo: el período fiscal desde el cual se ejerció la opción de adhesión 

_Pág. 25 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0027-00.png)


- fechaSolicitud: la fecha de ejercicio de la opción de adhesión 

_Pág. 26 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0028-00.png)


#### 5. **ANEXOS** : 

##### **5.1.Valores TipoRegimen:** 

|**tipoRegimen**|**descripcionRegimen**|
|---|---|
|1|RETENCION|
|2|PERCEPCION|
|3|REGIMEN EXCEPCIONAL DE INGRESO|
|4|NO RETENCIÓN|
|5|PAGO A CUENTA|
|6|CONVENIO CORRESPONSAB.GREMIAL|
|7|PAGO UNICO Y DEFINITIVO|
|8|PERCEP. NO COMP. DET. DE ANT.|
|9|PERCEP.COMP.COMO CRED.FISCAL|



_Pág. 27 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0029-00.png)


##### **5.2.Valores TipoDatoAdicional:** 

|BARRIO<br>PARAJE|
|---|
|NO DETERMINADO|
|ESTAFETA|
|ENTRE LAS CALLES:|
|ESQUINA|
|SITIO WEB|



_Pág. 28 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0030-00.png)


##### **5.3.Validaciones y mensajes de error:** 

|**Validación**|**Mensaje de error**|
|---|---|
|El tipo de la clave es distinto de C|La clave ingresada no es una CUIT|
|Si no tiene baja de oficio y la clave se encuentra<br>inactiva por caracterizaciones de bloqueo<br>(_328 - Falta Inscripción en Impuestos o Regimenes,_<br>_329 - Falta de Presentación DDJJ,_<br>_330 - Falta Movimiento y Empleados en DDJJ_).|La CUIT del contribuyente fue limitada en<br>los términos de la RG AFIP 3832/16.|
|Si no tiene baja de oficio y la Clave inactiva por<br>caracterización de bloqueo (_195 - Incluido en Base_<br>_Contribuyentes NO Confiable_)|La CUIT del contribuyente fue limitada en<br>los términos de la RG AFIP 3832/16.<br>Motivo: - d_escripción de la caracterización_<br>-|
|Con cada una de las caracterizaciones por<br>_108 – CUIT Inactiva,_<br>_195 - Incluido en Base Contribuyentes NO Confiable,_<br>_196 - Baja proyecto productivo solicitada por Min. Desarrollo Soc.,_<br>_263 - Cancelación CUIT p/Excl. pleno der.R.G. AFIP Nº 3640 - Art.9,_<br>_339 – Partido Político - Reg. Caducidad S/Info Min. Del Interior,_<br>_340 – Clave inactivada Renaper/Oficio Judicial,_<br>_342 - COOP.EFECTORAS INACTIVADAS POR REQ.DEL_<br>_MIN.DESARROLLO SOCIAL,_<br>_343 - SOCIEDAD EN FORMACION - INACTIVADA POR_<br>_INCUMPLIMIENTO,_<br>_344 - COOPERATIVA INACTIVA INAES_<br>_350 - CLAVES INVALIDAS_|La CUIT fue cancelada de acuerdo a: -<br>_descripción de la caracterización_-|
|Si tiene caracterización 160 - Cancelación de CUIT RG<br>3358|La CUIT fue cancelada de acuerdo a lo<br>establecido en la RG 3358|
|Si la clave está inactiva pero no bloqueada|La CUIT que ingresaste se encuentra<br>inactiva, ingresá tu CUIT activa|
|Si dependencia es nula o región de dependencia es 0|No tiene dependencia informada|
|Si tipo_bloqueo es distinto de nulo|PASIVO DECRETO 1299/98|
|Si tiene fecha_fallecimiento pero no es sucesión.|El contribuyente registra fecha de<br>fallecimiento y no es sucesión indivisa|
|Si número de documento es cero cuando tipo_persona<br>es Física|Documento erróneo|
|Si nombre es nulo cuando tipo_persona es Física|Nombre erróneo|
|Si razón social es nula cuando tipo_persona es Jurídica|Razón social errónea|
|Si clave es CUIT y no posee domicilio fiscal|Domicilio Incompleto|
|Si posee domicilio fiscal, pero el código postal es nulo o<br>es cero.|Código postal erróneo|
|Si posee domicilio fiscal, pero el código de provincia es<br>nulo|Provincia errónea|



_Pág. 29 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0031-00.png)


|**Validación**|**Mensaje de error**|
|---|---|
|Si posee domicilio fiscal, pero el código calle es nulo y<br>dato adicional también es nulo|Si no tiene calle, debe tener Dato<br>adicional|
|Si posee domicilio fiscal, pero el código de localidad es<br>nulo y el código de provincia es cero|No tiene localidad|
|Si posee domicilio fiscal, pero el estado de domicilio<br>inexistente o no denunciado o no notificado o Sin<br>correspondencia con tipo domicilio.|Estado erróneo del domicilio|
|Si posee caracterización (61)_NO RESPONDIO AL_<br>_REQUERIMIENTO_|No responde al requerimiento|
|Si posee caracterización (463)_NO RESPONDIO AL_<br>_REQUERIMIENTO – VERIFICA_|Debe responder requerimientos<br>pendientes en verificaciones|
|Si posee caracterización (483)_NO RESPONDIO AL_<br>_REQUERIMIENTO - VERIFICACIÓN ELECTRÓNICA_|Debe responder fiscalizaciones<br>electrónicas pendientes|
|Si posee caracterización (321)_RELEVAMIENTO DE_<br>_TRABAJADORES CON IRREGULARIDADES DETECTADAS_|No es posible mostrar la Constancia de<br>Inscripción Opción de Monotributo, atento<br>que el contribuyente consultado registra<br>irregularidades en los relevamientos de<br>personal efectuados por esta<br>Administración Federal. El contribuyente<br>o su representante podrán consultar las<br>irregularidades detectadas en el<br>relevamiento de personal accediendo con<br>clave fiscal al servicio IDR|
|No se encuentra adherido al domicilio fiscal electrónico,<br>ES monotributista fuera de las categorias:||
|_61 - B MONOTRIBUTO SOCIAL AGROP._<br>_98 - B ASOCIADO COOPERATIVA_<br>_99 - B MONOTRIBUTO SOCIAL LOCACION_<br>_100 - B MONOTRIBUTO SOCIAL VENTAS_<br>_101 - D 2 SOCIOS PROY. SERVICIOS_<br>_102 - D 2 SOCIOS PROY. PRODUCTIVO_<br>_103 - E 3 SOCIOS PROY. SERVICIOS_<br>_104 - E 3 SOCIOS PROY. PRODUCTIVO_|No consta en nuestros registros que Ud.<br>ha cumplido con la adhesión al domicilio<br>fiscal electrónico, según lo normado por<br>la R.G. 3990-E, hasta tanto no normalice<br>su situación no podrá visualizar su<br>constancia.|
|y no posee caracterización (418)_EXCEPTUADO DE_<br>_CONSTITUIR DFE_||
|No se encuentra adherido al domicilio fiscal electrónico<br>y NO ES monotributista|Tu Constancia se encuentra bloqueada.<br>El 30-nov-2018 venció el plazo para<br>constituir el domicilio fiscal electrónico.<br>Constituilo para desbloquearla.|
|Si no cumplió con la obligación de reempadronamiento<br>de actividades económicas|Sr. Contribuyente de acuerdo a lo<br>establecido en el Art. Nº 7 de la R.G.<br>AFIP Nº 3537/13 para obtener la<br>constancia de inscripción/opción, deberá<br>realizar previamente la actualización de<br>todas sus actividades económicas.<br>A tales efectos ingrese al servicio<br>Sistema Registral, opción Registro<br>Tributario/ F. 420/D Declaración de|



_Pág. 30 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0032-00.png)


|**Validación**|**Mensaje de error**|
|---|---|
||actividades, y declare las actividades del<br>nomenclador f. 883 que correspondan.|
|Registra impuesto 20 - Monotributo pero no categoría|Datos de monotributo incompletos- no<br>posee categoría.|
|Las personas activas asociadas a personas jurídicas<br>como integrantes de la sociedad no cumplen el mínimo<br>de 2 y máximo de 3.|La sociedad no posee la cantidad de<br>integrantes requerida|
|Si el contribuyente es un trabajador independiente<br>promovido no podrá tener de alta un local<br>/establecimiento. T_DOMICILIO id_tipo_domicilio = 3.|Ud se encuentra bajo la modalidad de<br>trabajador independiente promovido, no<br>puede tener Locales/establecimientos..|
|Si el contribuyente es un trabajador independiente<br>promovido y posee impuestos activos y vigentes como<br>308 – autónomo/180 – Bs Ps/301 – empleador.|No puede estar inscripto en el/los<br>impuestos 308/180/301 y<br>simultáneamente como Trabajador<br>Independiente Promovido del régimen de<br>Monotributo|
|Si el contribuyente es un trabajador independiente<br>promovido y presenta más de una actividad con código<br>> 100|No puede tener más de una actividad<br>pues Ud es Trabajador Independiente<br>Promovido.|
|Si la Actividad Económica Principal no corresponde a<br>nomenclador vigente|Para obtener la constancia de<br>inscripción/opción, deberá realizar<br>previamente la actualización de todas sus<br>actividades económicas.|
|Cuando el código de actividad es nulo.|Actividad económica principal inexistente|
|Cuando el mes de cierre es menor que 1 o mayor a 12|Mes de cierre declarado es invalido|
|Si el tipo de persona es jurídica y la forma jurídica es<br>nula|La sociedad no registra forma jurídica|
|Si no es monotributista y la forma jurídica no es:||
|_95 - COOPERATIVA EFECTORA_<br>_108 - ECONOMIA MIXTA_<br>_116 - EMPRESA DEL ESTADO_<br>_124 - CON PARTICIPACION ESTATAL MAYORITARIA 125 - ORGAN._<br>_PUBLICO_<br>_126 - ORGAN. PUBLICO INTERNACIONAL_<br>_175 - DIRECCION ADMINISTRATIVA ESTATAL_<br>_245 - SOCIEDAD BINACIONAL FUERA DE JURISDICCION_<br>_246 - ENTIDADES DE DERECHO PUBLICO NO ESTATAL_<br>Y tiene Baja de oficio decreto 1299/98 en alguno de sus<br>impuestos|El contribuyente cuenta con impuestos<br>con baja de oficio por Decreto<br>1299/98','14 - Baja motivo 163|
|Si no es monotributista y la forma jurídica no es:||
|_95 - COOPERATIVA EFECTORA_<br>_108 - ECONOMIA MIXTA_<br>_116 - EMPRESA DEL ESTADO_<br>_124 - CON PARTICIPACION ESTATAL MAYORITARIA 125 - ORGAN._<br>_PUBLICO_<br>_126 - ORGAN. PUBLICO INTERNACIONAL_<br>_175 - DIRECCION ADMINISTRATIVA ESTATAL_<br>_245 - SOCIEDAD BINACIONAL FUERA DE JURISDICCION_|El contribuyente no cuenta con impuestos<br>activos y posee impuestos con baja de<br>oficio por Decreto 1299/98|



_Pág. 31 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 


![](images/WSCI__manual_ws_sr_ws_constancia_inscripcion.pdf-0033-00.png)


|**Validación**|**Mensaje de error**|
|---|---|
|_246 - ENTIDADES DE DERECHO PUBLICO NO ESTATAL_||
|Y no tiene impuestos activos y además tiene Baja de<br>oficio decreto 1299/98 en alguno de sus impuestos||
|Aplica a personas con fecha inscripción posterior o<br>igual a 26/05/2010, no inscriptas mediante CUIT-<br>DIGITAL<br>A monotributistas fuera de las categorías:<br>_61 - B MONOTRIBUTO SOCIAL AGROP._<br>_99 - B MONOTRIBUTO SOCIAL LOCACION_<br>_100 - B MONOTRIBUTO SOCIAL VENTAS_<br>_101 - D 2 SOCIOS PROY. SERVICIOS_<br>_102 - D 2 SOCIOS PROY. PRODUCTIVO_<br>_103 - E 3 SOCIOS PROY. SERVICIOS_<br>_104 - E 3 SOCIOS PROY. PRODUCTIVO_|La constancia de inscripción se<br>encuentra bloqueada porque el<br>contribuyente, o su Administrador de<br>Relaciones, no registró los datos<br>biométricos. Puede hacerlo desde la<br>aplicación ARCA, o en una dependencia<br>de ARCA con un turno previo.|
|Y si no poseen baja de oficio por RG 3402.<br>Se verifica que hayan cargado los datos biométricos.||
|Si tiene alguna de las caracterizaciones:<br>_412 - Limitado por solicitud de CUIT digital observada. DNI_<br>_413 - Limitado por solicitud de CUIT digital observada. Foto y DNI_<br>_414 - Limitado por solicitud de CUIT digital observada. Domicilio_<br>El texto del mensaje se completa con la descripción de<br>la/s caracterización/es que posea|La CUIT del contribuyente fue limitada en<br>los terminos de la RG AFIP 4320/18.<br>Motivo:<br>El motivo se completa con la descripción<br>de las caracterizaciones 412, 413 ó 414<br>que posea.|



_Pág. 32 de 32_ 

_Especificaciones técnicas de Servicios Web – WS_SR_constancia_inscripcion - V.4.1_ 

