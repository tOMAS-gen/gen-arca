---
source_pdf: ws_sr_padron_a100__manual_ws_sr_padron_a100_v2.1.pdf
pages: 17
---

> **Fuente original:** [ws_sr_padron_a100__manual_ws_sr_padron_a100_v2.1.pdf](../../assets/pdf/ws_sr_padron_a100__manual_ws_sr_padron_a100_v2.1.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.

**AFIP** 

**Consulta a parámetros de padrón** 

**ws_sr_padron_a100** Manual para el desarrollador 

**Versión 2.1** 20/12/23 

|**AFIP- ws_sr_padron_a100**|Versión:<br>2.1|
|---|---|
|**Especificaciones técnicas de Servicios Web**|Fecha:<br>20/12/23|



## **Historial de modificaciones** 

|**Ver**|**Fecha**|**Edición**|**Descripción**|
|---|---|---|---|
|0.1|05/05/17|DINTR|Versión inicial del documento|
|1.1|11/07/17|DINTR|Valores válidos de collectionName|
|2.0|11/08/23|DISIRE - DPNR|Actualización nómina CollectionName|
|2.1|06/12/23|DISIRE - DPNR|Actualización nómina CollectionName|
|2.1|14/12/23|DI SIRE- DPNR|Adecuaciones DPNR referencias CollectionName|



Pág. 1 de 16 

|**AFIP- ws_sr_padron_a100**|Versión:<br>2.1|
|---|---|
|**Especificaciones técnicas de Servicios Web**|Fecha:<br>20/12/23|



## **Contenido** 

# **Indice** 

|**INTRODUCCIÓN.................................................................................................................................3**|
|---|
|ALCANCE...............................................................................................................................................3|
|DEFINICIONES........................................................................................................................................3|
|**WEB SERVICES..................................................................................................................................4**|
|SITIO DE CONSULTA Y CANAL DE ATENCIÓN..............................................................................................4|
|AUTENTICACIÓN.....................................................................................................................................4|
|URLS:...................................................................................................................................................4|
|IDDELSERVICIO....................................................................................................................................5|
|**MÉTODOS...........................................................................................................................................5**|
|DUMMY(VERIFICACIÓN DEL SERVICIO).....................................................................................................5|
|SOLICITUD.............................................................................................................................................5|
|RESPUESTA...........................................................................................................................................5|
|EJEMPLO...............................................................................................................................................6|
|MÉTODO GETPARAMETERCOLLECTIONBYNAME.......................................................................................7|
|SOLICITUD.............................................................................................................................................7|
|RESPUESTA...........................................................................................................................................8|
|EJEMPLO...............................................................................................................................................9|
|**DEFINICIONES DE TIPOS DE DATOS.............................................................................................12**|
|TIPOS DE DATOS SIMPLES.....................................................................................................................12|
|TIPOS DEDATOSCOMPLEJOS...............................................................................................................12|
|**ANEXOS............................................................................................................................................14**|
|VALORES COLLECTIONNAME:................................................................................................................14|



Pág. 2 de 16 

|**AFIP- ws_sr_padron_a100**|Versión:<br>2.1|
|---|---|
|**Especificaciones técnicas de Servicios Web**|Fecha:<br>20/12/23|



# **1 Introducción** 

El servicio de Consulta de parámetros del Sistema Registral, o Padrón, Alcance 100 permite que un organismo externo obtenga todos los registros de una tabla de parámetros de la AFIP específica. 

Este documento está dirigido a quienes tengan la misión de probar y utilizar este webService. 

Para tener acceso a este webService el organismo usuario debe obtener un ticket de acceso. 

El proceso de obtención del ticket de acceso esta fuera del alcance de este documento. 

### **1.1 Alcance** 

Permite que un organismo externo realice consultas a las tablas de parámetros utilizadas por el Sistema Registral de la AFIP. 

### **1.2 Definiciones, Siglas y Abreviaturas** 

|SOAP|Simple Object Acces Protocolo|
|---|---|
|WSDL|Web Services Definition Language|
|WSAA|Web Service de Autenticación y Autorización de AFIP|
|WSPA100|Web Service de Padrón Alcance 100|
|CUIT|Clave Unica de Identificación Tributaria.<br>Campo numérico de 11 dígitos que identificada unívocamente a<br>un contribuyente.|
|CE|Cliente externo usuario de los webServices de AFIP|
|SSO|Ticket para poder acceder a los webServices de AFIP.<br>Son generados por WSAA.|
|SUPA|Sistema único de parámetros|



Pág. 3 de 16 

|**AFIP- ws_sr_padron_a100**|Versión:<br>2.1|
|---|---|
|**Especificaciones técnicas de Servicios Web**|Fecha:<br>20/12/23|



## **2. Web Services** 

### **2.1. Sitio de consulta y canal de atención** 

Para consultas acerca de la arquitectura de Web Services, autenticación y autorización dirigirse a **http://www.afip.gob.ar/ws** /. 

Las consultas sobre aspectos técnicos del WS deberán ser remitidas a la cuenta **sri@afip.gob.ar** . Para su mejor tratamiento, se solicita detallar en el asunto la denominación del WS y ambiente de que se trate (Producción y Homologación), como así también adjuntar request y response. 

Para consultar propias del negocio o normativas, contactarse mediante el sitio **<u>www.afip.gob.ar/consultas</u>** <u>.</u> 

### **2.2.Autenticación** 

Para la utilización de los métodos el webService, a excepción del **dummy** , se debe enviar en cada solicitud, el **token** y el **sign** , información que es obtenida del WSAA (Web Service de Autenticación y Autorización), en respuesta a una solicitud de ticket de acceso. 

### **2.3. URLs:** 

|**Descripción**|**URL**|
|---|---|
|Conexión al servicio en am-<br>biente de Testing|https://awshomo.afip.gov.ar/sr-parametros/webservices/<br>parameterServiceA100|
|WSDLdel servicio en ambiente<br>de Testing|https://awshomo.afip.gov.ar/sr-parametros/webservices/<br>parameterServiceA100?wsdl|
|Conexión al servicio en am-<br>biente de Producción|https://aws.afip.gov.ar/sr-parametros/webservices/<br>parameterServiceA100|
|WSDL del servicio en ambiente<br>de Producción|https://aws.afip.gov.ar/sr-parametros/webservices/<br>parameterServiceA100?wsdl|



### **2.4. ID del Servicio** 

El id del servicio es **_ws_sr_padron_a100_** . El mismo es el nombre de servicio que se deberá usar al solicitar a WSAA el Ticket de Acceso. 

Pág. 4 de 16 

**AFIP- ws_sr_padron_a100** Versión: 2.1 **Especificaciones técnicas de Servicios Web** Fecha: 20/12/23 

## **3. Métodos** 

### **3.1. dummy (Verificación del servicio)** 

#### **Nombre método:** **_dummy_** 

**Descripción:** El método dummy verifica el estado y la disponibilidad de los elementos principales del servicio (aplicación, autenticación y base de datos). 

#### **3.1.1. Solicitud:** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:a100="http://a100.soap.ws.server.pucParam.sr/"> 

<soapenv:Header/> <soapenv:Body> <a100:dummy/> </soapenv:Body> </soapenv:Envelope> 

#### **3.1.2. Respuesta:** 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> 

<soap:Body> <ns2:dummyResponse xmlns:ns2="http://a100.soap.ws.server.pucParam.sr/"> <return> <appserver>?</appserver> <authserver>?</authserver> <dbserver>?</dbserver> </return> </ns2:dummyResponse> </soap:Body> </soap:Envelope> 

Donde **dummyResponse** es del tipo dummyResponse definido en el WSDL y contiene la etiqueta return del tipo **dummyReturn** . 

Pág. 5 de 16 

**AFIP- ws_sr_padron_a100** Versión: 2.1 **Especificaciones técnicas de Servicios Web** Fecha: 20/12/23 

Los valores de los atributos **_appserver, authserver y dbserver_** pueden ser **OK** o, en caso de falla, **ERROR** . 

#### **3.1.3. Ejemplo:** 

Invocación del métddo: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:a100="http://a100.soap.ws.server.pucParam.sr/"> 

<soapenv:Header/> <soapenv:Body> <a100:dummy/> </soapenv:Body> </soapenv:Envelope> 

Respuesta del método: 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <soap:Body> <ns2:dummyResponse xmlns:ns2="http://a100.soap.ws.server.pucParam.sr/"> <return> <appserver>OK</appserver> <authserver>OK</authserver> <dbserver>OK</dbserver> </return> </ns2:dummyResponse> </soap:Body> </soap:Envelope> 

Pág. 6 de 16 

|**AFIP- ws_sr_padron_a100**|Versión:<br>2.1|
|---|---|
|**Especificaciones técnicas de Servicios Web**|Fecha:<br>20/12/23|



### **3.2. Método getParameterCollectionByName** 

#### **Nombre método:** **_getParameterCollectionByName_** 

**Descripción:** Devuelve todos los registros de la tabla de parámetros solicitada. 

### **3.2.1. Solicitud** 

**Esquema:** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:a100="http://a100.soap.ws.server.pucParam.sr/"> 

<soapenv:Header/> 

<soapenv:Body> <a100:getParameterCollectionByName> 

<token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> <collectionName>?</collectionName> </a100:getParameterCollectionByName> </soapenv:Body> </soapenv:Envelope> 

**token y sign:** Los mismos son devueltos por el web service de autenticación WSAA. 

**cuitRepresentada** : Esta CUIT debe ser la que solicitó el token enviado, o estar presente en el atributo 'relations' del mismo. 

**CollectionName** : Es el nombre de la tabla de parámetros solicitada. 

Pág. 7 de 16 

**AFIP- ws_sr_padron_a100** Versión: 2.1 **Especificaciones técnicas de Servicios Web** Fecha: 20/12/23 

### **3.2.2. Respuesta** 

**Esquema:** 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <soap:Body> <ns2:getParameterCollectionByNameResponse xmlns:ns2="http://a100.soap.ws.server.pucParam.sr/"> 

<parameterCollectionReturn> 

<metadata> 

<fechaHora>2017-05-05T10:54:45.034-03:00</fechaHora> 

<servidor>awshomo.afip.gov.ar</servidor> 

</metadata> 

<parameterCollection> 

<name> **_collectionName_** </name> 

**<parameterList>** Una ocurrencia por clave posible 

< **attributeList** > 1 o más ocurrencias de atributos definidos para el parámetro consultado. 

<description> _Descripción del parámetro correspondiente a la clave_ </description> 

<id> _Valor clave parámetro_ </id> 

</parameterList> 

</parameterCollection> 

</parameterCollectionReturn> 

</ns2:getParameterCollectionByNameResponse> 

</soap:Body> </soap:Envelope> 

Donde **_parameterList_** y **_attributeList_** son del tipo **_parameter_** y **_parameterAttribute_** definidos en el WSDL del servicio. 

Pág. 8 de 16 

**AFIP- ws_sr_padron_a100** Versión: 2.1 **Especificaciones técnicas de Servicios Web** Fecha: 20/12/23 

### **3.2.3. Ejemplo Invocación del método:** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:a100="http://a100.soap.ws.server.pucParam.sr/"> 

<soapenv:Header/> 

<soapenv:Body> 

<a100:getParameterCollectionByName> 

<token>PD94bWwgdmVyc2lvbj0iMS4wIiBlbmNvZGluZz0iVVRGLTgiIHN0YW5kYWxvbmU 9InllcyI/ 

Pgo8c3NvIHZlcnNpb249IjIuMCI+CiAgICA8aWQgdW5pcXVlX2lkPSI0NjUzNXRpb24+Cjwv c3NvPgoK</token> 

<sign>hUolb9l7fHp66pEEFsoPDixIMEbWOF1oFnZHXNAy5Kh1w85xrwBIdftpCRSG6RO4 JpvC/F4w2pS11OfJXu36Ft3pfcIK+GE83zkyiTM=</sign> 

<cuitRepresentada>20111111112</cuitRepresentada> 

<collectionName>SUPA.TIPO_TELEFONO</collectionName> 

</a100:getParameterCollectionByName> 

</soapenv:Body> </soapenv:Envelope> 

Pág. 9 de 16 

Versión: 2.1 

#### **AFIP- ws_sr_padron_a100** 

##### **Especificaciones técnicas de Servicios Web** 

Fecha: 20/12/23 

### **Respuesta del ejemplo:** 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> 

<soap:Body> 

<ns2:getParameterCollectionByNameResponse xmlns:ns2="http://a100.soap.ws.server.pucParam.sr/"> 

<parameterCollectionReturn> 

<metadata> 

<fechaHora>2017-05-05T10:54:45.034-03:00</fechaHora> 

<servidor>awshomo.afip.gov.ar</servidor> 

</metadata> 

<parameterCollection> 

<name>SUPA.E_PROVINCIA</name> 

- <parameterList> 

<attributeList> 

<name>NOMBRE_PROVINCIA</name> 

- <value>MISIONES</value> 

</attributeList> 

<attributeList> 

<name>COD_PROVINCIA</name> 

- <value>19</value> 

- </attributeList> 

- <attributeList> 

<name>CODIGO_SIM_PROVINCIA</name> 

- <value>MI</value> 

- </attributeList> <decription>MISIONES</decription> <id>19</id> 

- </parameterList> 

- <parameterList> 

<attributeList> 

<name>NOMBRE_PROVINCIA</name> 

value>RIO NEGRO</value> 

Pág. 10 de 16 

**AFIP- ws_sr_padron_a100** Versión: 2.1 **Especificaciones técnicas de Servicios Web** Fecha: 20/12/23 

- <attributeList> <name>COD_PROVINCIA</name> <value>22</value> 

- </attributeList> <attributeList> <name>CODIGO_SIM_PROVINCIA</name> <value>RN</value> 

- </attributeList> <decription>RIO NEGRO</decription> <id>22</id> 

- </parameterList> <parameterList>.... </parameterList> **_… Similar con todas las provincias_** <parameterList>.... </parameterList> 

- </parameterCollection> 

- </parameterCollectionReturn> 

- </ns2:getParameterCollectionByNameResponse> 

- </soap:Body> 

- </soap:Envelope> 

Pág. 11 de 16 

|**AFIP- ws_sr_padron_a100**|Versión:<br>2.1|
|---|---|
|**Especificaciones técnicas de Servicios Web**|Fecha:<br>20/12/23|



## **4. Definiciones de tipos de datos** 

### **4.1. Tipos de datos simples** 

Los datos simples tienen una longitud determinada. Según el tipo base se pueden dar los siguientes casos: 

- Longitud N: El campo tiene longitud fija de N dígitos o caracteres. 

- Longitud M-N: El campo tiene longitud variable de tamaño M a N, siendo M<N. 

|**Tipo dato**||**Base**|**Longitud**|**Notas**|
|---|---|---|---|---|
|collectionName|String|||Valores: Ver Tabla<br>5.1|



### **4.2. Tipos de Datos Complejos** 

Los campos dentro de un tipo complejo tienen una multiplicidad (M) determinada, esto es, cuantas veces puede o debe aparecer la etiqueta de dicho campo. Las distintas variantes son: 

- 0..1: Campo opcional que se especifica como máximo una sola vez. 

- 0..*: Campo opcional que se especifica cero, una o muchas veces. 

- 1..1: Campo obligatorio que se especifica una vez. 

- 1..*: Campo obligatorio que se especifica una o más veces. 

El tipo de dato simple y la multiplicidad que define a un atributo tiene relevancia dentro de los tipos complejos utilizados en los request o solicitud. El principal objetivo es ordenar y restringir el ingreso de datos por parte del usuario. 

En el response o respuesta, los tipos simple y multiplicidad son ignorados en la documentación, ya que es la respuesta por parte de los servidores de AFIP. Por simplicidad, en los tipos de datos complejos pertenecientes exclusivamente a datos de respuesta, se declaran los atributos con multiplicidad opcional (0..1 o 0..*) y se definen con los tipos base (string, float, int, etc.). 

Pág. 12 de 16 

|**AFIP- ws_sr_padron_a100**|Versión:<br>2.1|
|---|---|
|**Especificaciones técnicas de Servicios Web**|Fecha:<br>20/12/23|



|**Campo**|**Descripción**|**Mult.**|**Tipo**|
|---|---|---|---|
|**Tipo getParameterC**<br>autorización requerid|**ollectionByName :**Información aso<br>a para la utilización del WS, más los|ciada a la<br>parámetro|autenticación y<br>s propios del mismo.|
|token|Token devuelto por el WSAA.|1..1|String|
|sign|Firma devuelta por el WSAA|1..1|String|
|cuitRepresentada|CUIT que solicita la información<br>de la AFIP|1..1|CUIT|
|collectionName|Nombre de la tabla solicitada|1..1|collectionName|
|**Tipo Metadata:**Infor|mación adicional.|||
|fechaHora|Fecha y hora de proceso|1..1|DateTime|
|servidor|Nombre del equipo que procesó el|1..1|String|
|**Tipo****_parameter_**: En|<br>requerimiento<br>globa un registro de la tabla de pará|<br>metros||
|attributeList|Atributos adicionales del registro|1..1|parameterAttribute|
|description|Descripción del parámetro<br>correspondiente a la clave**id**.|1..1|String|
|id|Valor de la clave**id**.|1..1|String|
|**Tipo parameterAttri**|**bute**: Atributo adicional del registro d|e parámetr|o|
|name|Nombre del atributo|1..1|String|
|value|Valor del atributo|1..1|String|



Pág. 13 de 16 

Versión: 2.1 

**AFIP- ws_sr_padron_a100** 

**Especificaciones técnicas de Servicios Web** 

Fecha: 20/12/23 

## 5. **ANEXOS** : 

### **5.1. Valores collectionName:** 

Para la obtención de los valores válidos para los parámetros mencionados en este manual, se debe invocar al WS de nombre **ws_sr_padron_a100** , con los valores definidos en la columna " **CollectionName** " de la siguiente tabla (este valor identifica al tipo de parámetro). En respuesta al llamado a dicho servicio se obtiene en cada caso, una coleccion de elementos cuyo atributo " **id** " los identifica unívocamente dentro de la colección. El conjunto total de ids representa la lista de valores válidos para cada tipo de parámetro. 

|**Descripción**<br>**parámetro**|**CollectionName**|**Comentario**|
|---|---|---|
|Organismos Informantes|SUPA.E_ORGANISMO_INFORMANT<br>E|**id**es igual al atributo<br>CUIT_ORGANISMO|
|Organismo de control|SUPA.E_ORGANISMO_CONTROL|**id**es igual al atributo<br>CUIT_ORGANISMO|
|Relación entre Provincia,<br>Organismo de Control y<br>forma jurídica|SUPA.A_PROVINCIA_SOCIEDAD_O<br>RG|**Id**es igual a los atributos<br>COD_PROVINCIA,<br>COD_TIPO_EMPRESA_JURIDIC<br>A, COD_ORGANISMO|
|Tipos de forma jurídicas|SUPA.TIPO_EMPRESA_JURIDICA|**id**es igual al atributo<br>COD_TIPO_EMPRESA_JURIDIC<br>A|
|Identificación particular<br>de la Forma Jurídica|SUPA.TIPO_EMPRESA_JURI_SUBG<br>RUPO|**id**es igual al atributo<br>COD_SUBGRUPO_TIPO_EMPJU<br>RI|
|Provincia|SUPA.E_PROVINCIA|**id**es igual al atributo<br>COD_PROVINCIA|
|Tipo de dato adicional<br>del domicilio|SUPA.TIPO_DATO_ADICIONAL_DO<br>MICILIO|**id**es igual al atributo<br>COD_TIPO_DATO_ADICIONAL_<br>DOM|
|Dependencia AFIP|||



Pág. 14 de 16 

Versión: 2.1 

#### **AFIP- ws_sr_padron_a100** 

##### **Especificaciones técnicas de Servicios Web** 

Fecha: 20/12/23 

|Tipo de clave (CUIT /<br>CUIL / CDI)|SUPA.TIPO_CLAVE_IDENTIFICACI<br>ON|**id**es igual al atributo<br>COD_CLAVE_IDENTIFICACION|
|---|---|---|
|Tipo de documento<br>identificatorio|SUPA.TIPO_DOCUMENTO|**id**es igual al atributo<br>COD_TIPO_DOCUMENTO|
|Clasificación tipo de sexo<br>(M / F / X)|E_SEXO|Id es igual al atributo<br>COD_TIPO_SEXO|
|Clasificación tipo de<br>residencia|SUPA.TIPO_RESIDENCIA|Id es igual al atributo<br>COD_TIPO_RESIDENCIA|
|Tipo de componente de<br>sociedad|SUPA.TIPO_COMPONENTE_SOCIE<br>DAD|**id**es igual al atributo<br>COD_TIPO_COMPONENTE_SOC<br>IEDAD|
|Particularidades de los<br>componentes de acuerdo<br>al tipo societario|NTE_SOC<br>SUPA.TIPO_RELACION_COMPONE|**Id**es igual al atributo<br>COD_TIPO_COMPONENTE_SOC<br>IEDAD|
|Refleja las distintas<br>relaciones que pueden<br>darse entre las claves|SUPA.TIPO_RELACION|**Id**es igual al atributo<br>COD_RELACION|
|Subtipos de relación que<br>pueden darse entre las<br>claves, se relaciona con<br>el código relación de la<br>tabla Tipo_Relación|SUPA.TIPO_SUBTIPO_RELACION|**Id**es igual al atributo<br>CODIGO_SUBTIPO_RELACION|
|Tipo de email|SUPA.TIPO_EMAIL|**id**es igual al atributo<br>COD_TIPO_EMAIL|
|Tipo de domicilio|SUPA.TIPO_DOMICILIO|**id**es igual al atributo<br>COD_TIPO_DOMICILIO|
|Calle (Sólo CABA)|PUC_PARAM.T_CALLE|**id**es igual al atributo COD_CALLE|
|Localidad|PUC_PARAM.T_LOCALIDAD||



Pág. 15 de 16 

|**AFIP- ws_sr_padron_a100**|Versión:<br>2.1|
|---|---|
|**Especificaciones técnicas de Servicios Web**|Fecha:<br>20/12/23|



|Monotributo según F.184|TO|COD_CATEGORIA_MONOTRIBU<br>TO|
|---|---|---|
|Tipología de Autónomos<br>de Monotributo según<br>F.184|SUPA.E_AUTONOMO_MONOTRIBU<br>TO|**id**es igual al atributo<br>COD_AUTONOMO_MONOTRIBU<br>TO|
|Nómina de Regímenes<br>vigentes y no vigentes|SUPA.E_REGIMEN|**id**es igual al atributo<br>COD_IMPUESTO,<br>COD_REGIMEN|
|clasificaciones de<br>regímenes|SUPA.TIPO_REGIMEN|**id**es igual al atributo<br>COD_TIPO_REGIMEN|
|Atributos y<br>características de los<br>contribuyentes|SUPA.E_CARACTERIZACION|**id**es igual al atributo<br>COD_CARACTERIZACION|
|Tipos de Documento<br>válidos para el sistema.|SUPA.TIPO_ARCHIVO|id es igual al atributo<br>COD_TIPO_ARCHIVO|
|Relaciones entre<br>actividades y rubros de<br>todos los nomencladores|SUPA.A_ACTIVIDAD_RUBRO|id es igual al atributo<br>COD_ACTIVIDAD:COD_RUBRO:<br>COD_NOMENCLADOR|
|Rubros de los<br>nomencladores de<br>actividades económica|SUPA.E_RUBRO_ACTIVIDAD|id es igual al atributo<br>COD_RUBRO:COD_NOMENCLA<br>DOR|
|Actividades<br>ocupacionales no<br>incluidas en nomenclador<br>F.150. Esos códigos se<br>utilizan en el momento<br>de la inscripción del<br>contribuyente|SUPA.E_ACTIVIDAD_OCUPACIONA<br>L|id es igual al atributo<br>COD_ACTIVIDAD_OCUPACIONA<br>L|



Pág. 16 de 16 

