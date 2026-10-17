---
source_pdf: remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf
pages: 91
---

> **Fuente original:** [remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf](../../assets/pdf/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0001-00.png)


# **REMITO ELECTRÓNICO AZÚCAR Y DERIVADOS** 

**WEB SERVICE RemAzucarService Remito electrónico Retiro de Azúcar y Derivados** 

**Manual para el Desarrollador** 

**Versión 2.0.3** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0002-00.png)


## **Historial de Modificaciones** 

|**Versión**|**Fecha**|**Descripción**|
|---|---|---|
|1.0.0|25-04-2019|Versión Inicial del Documento|
|2.0.0|22-07-2019|Se elimina la autorización del receptor para la<br>emisión|
|2.0.1|23-07-2019|Revisión de datos|
|2.0.2|07-08-2019|Versión con numeración depáginas|
|2.0.3|13-08-2019|Revisión delpárrafo Operatoria|



|1<br>Int|roducción...........................................................................................................................3|
|---|---|
|1.1|Objetivo............................................................................................................................3|
|1.1|.1<br>Funcionalidad........................................................................................................3<br>|
|1.2|Estructura general del mensaje de Respuesta (response)........................................4|
|1.3|Tratamiento de errores..................................................................................................5|
|1.3.1|Tratamiento de errores excepcionales.....................................................................5|
|1.3.2|Tratamiento de errores por validaciones de formato............................................5|
|1.4|Tratamiento de errores por validaciones del negocio...............................................6|
|1.4.1|Tratamiento de validaciones del negocio.................................................................6|
|1.5|Tratamiento de eventos.................................................................................................7|
|1.6|Operatoria........................................................................................................................7|
|1.7|Manejo transaccional.....................................................................................................8|
|2<br>We|bService de Negocio........................................................................................................9|
|2.1|Dirección URL..................................................................................................................9|
|2.2|Sitio de consulta y canal de atención...........................................................................9|
|2.3|Errores Generales...........................................................................................................9|
|2.4|Autenticación...................................................................................................................9|
|2.5|Operaciones...................................................................................................................10|
|2.5.1|Operaciones a realizar según la RG de aplicación.................................................10|
|2.5.1|.1<br>generarRemito....................................................................................................11|
|2.5.1|.2<br>emitirRemito........................................................................................................17|
|2.5.1|.3<br>autorizarRemitoTitular.......................................................................................20|
|2.5.1|.4<br>confirmarRecepcionMercaderia.......................................................................22|
|2.5.1|.5<br>modificarConductor...........................................................................................25|
|2.5.1|.6<br>informarContingencia........................................................................................28|
|2.5.1|.7<br>consultarRemito..................................................................................................30|
|2.5.1|.8<br>consultartiposComprobante.............................................................................34|




![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0002-04.png)


**2** 

2.5.1.9 consultarTiposEmbalaj e...........................................................................................36 

**3** 

|2.5.1.10|consultarCodigosDomicilio................................................................................38|
|---|---|
|2.5.1.11|consultarPaises...................................................................................................40|
|2.5.1.12|consultarPuntosEmision....................................................................................42|
|2.5.1.13|consultarTiposEstado.........................................................................................43|
|2.5.1.14|convalidarEmisor................................................................................................45|
|2.5.1.15|consultarUnidadesMedida................................................................................47<br>|
|2.5.1.16|consultarTiposMercaderia.................................................................................49<br>|
|2.5.1.17|consultarRemitosEmisor....................................................................................50|
|2.5.1.18|consultarRemitosTitular.....................................................................................54|
|2.5.1.19|consultarRemitosReceptor................................................................................57|
|2.5.1.20|consultarTiposContingencia..............................................................................60|
|2.5.1.21|consultarTiposTitular..........................................................................................62|
|2.5.1.22|consultarEstadosRemito....................................................................................64|
|2.5.1.23|corregirConvalidacionEmisor............................................................................66|
|2.5.1.24|confirmarExportacionMercaderia....................................................................68|
|2.5.1.25|consultarAduanas...............................................................................................71|
|2.5.1.26|Dummy.................................................................................................................73|
|3<br>Defin|ición de tipos de datos..............................................................................................75|
|3.1<br>Si|mple Types............................................................................................................................75|
|3.2<br>C|omplex Type................................................................................................................75|
|3.2.1|AuthRequestType......................................................................................................75|
|3.2.3|RemitoReturnType.....................................................................................................76|
|3.2.4|RemitoBaseType........................................................................................................77|
|3.2.5|AutorizarRemitoTitularType.....................................................................................77|
|3.2.6|AutorizarRemitoType................................................................................................77|
|3.2.7|ArrayCodigoDescripcionesType...............................................................................77|
|3.2.8|ArrayCodigoDescripcionStringType.........................................................................78|
|3.2.9|ArrayCodigosDescripcionesStringType...................................................................78|
|3.2.10|MercaderiaOrdenCantidadType...........................................................................78|
|3.2.11|ArrayItemsRemitoType..........................................................................................78|
|3.2.12|ArrayHistorialRemitoType.....................................................................................78|
|3.2.13|modificarConductorType......................................................................................78|
|3.2.14|ConvalidaRechazoReceptorType..........................................................................79|
|3.2.15|informarContingenciaType...................................................................................79|



## **Introducción** 

**4** 

### **Objetivo** 

Brindar la información necesaria para desarrollar un cliente del Webservice para Remitos de Azúcar. 

#### **Funcionalidad** 

Comprende desde la definición del WSDL hasta las validaciones de negocio que realizará cada servicio. 

El presente WS permite llevar a cabo las siguientes operaciones: 

- Generar Remitos 

- Autorizar/Rechazar el Remito por el Titular o el Depositario de la Mercadería 

- Anular Remito no Emitido 

- Emitir Remitos 

- Registrar la Recepción de la Mercadería (Confirmar/Rechazar) 

- Informar Contingencia 

- Modificar Viaje 

- Consultar: 

   - Remito 

   - Remitos Emisor 

   - Remitos Autorizador 

   - Remitos Receptor 

   - Estados de un Remito 

   - Códigos de domicilio 

   - Puntos de emisión 

   - Tipos de comprobante 

   - Tipos de estado 

   - Tipos de contingencia 

   - Tipos Categoría Emisor 

   - Tipos Categoría Receptor 

- dummy 

Este documento debe complementarse con el documento relativo al SERVICIO DE AUTENTICACION DE CONTRIBUYENTES DE AFIP y Resoluciones Generales que norman los proyectos pertinentes. 

### **Estructura general del mensaje de Respuesta (response)** 

Los mensajes de respuesta que se transmiten tienen implementado el subelemento opcional <Header>, que se contempla en la estructura SOAP. En este webservice se utiliza para brindar información contextual relacionada con el proceso del mensaje. El procesamiento de dicha información no es obligatoria en los respectivos clientes, pero contribuye con información contextual de procesamiento que es de utilidad ante posibles eventualidades. 

Ejemplo de mensaje de respuesta en el ambiente de Homologación. 

<?xml version='1.0' encoding='UTF-8'?> 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> **<S:Header> <info xmlns="https://ar.gob.afip.** wsremazucar/RemAzucarService **/"> <ambiente>Testing vii</ambiente>** 

**5** 

**<fecha>2017-06-22T17:49:06.970-03:00</fecha> </info> </S:Header>** </S:Body> . . . </S:Body> 

Ejemplo de mensaje de respuesta en el ambiente de Producción 

<?xml version='1.0' encoding='UTF-8'?> <S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> **<S:Header> <info xmlns="https://ar.gob.afip.** wsremazucar/RemAzucarService **/"> <ambiente>Produccion - bus</ambiente> <fecha>2017-06-22T17:49:06.970-03:00</fecha> </info> </S:Header>** </S:Body> . . . </S:Body> 

### **Tratamiento de errores** 

En este WS existen tres tipos de errores que hacen que se genere un rechazo a los requerimientos del cliente, los mismos son: Errores Excepcionales, Errores de Formato y Errores de Negocio. 

### **Tratamiento de errores excepcionales** 

Los errores excepcionales serán del tipo descriptivo y tendrán el siguiente tratamiento: 

<S:Envelope xmlns:S= "http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:Fault xmlns:ns2="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ns3="http://www.w3.org/2003/05/soap-envelope"> <faultcode>ns3: Receiver</faultcode> <faultstring>[wscommon_007] La firma no corresponde al token enviado.</faultstring> </ns2:Fault> </S:Body> donde: 

<mark><faultstring> es del tipo string</mark> 

Describe al error que se generó al procesar la solicitud. 

Los errores excepcionales incluyen también errores de estructura (ej: tags sin cerrar, con nombres incorrectos o en orden incorrecto) y de tipos de datos. 

**6** 

### **Tratamiento de errores por validaciones de formato** 

El tratamiento de errores originados por validaciones de formato (definido en los diferentes tipos de datos), para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> ….. <arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> 

###### Donde: 

<arrayErroresFormato> es del tipo ArrayCodigosDescripcionesStringType que es un array de <codigoDescripcionString> 

|**<codigoDescripcionString> Campo**|**Descripción**|
|---|---|
|Código|Código de error|
|descripción|Descripción del error|



Cabe aclarar que, de no superar alguna de las validaciones de formato, el WS devolverá el arrayErroresFormato y no continuará con las validaciones de negocio, por lo cual no existirá el elemento arrayErrores. Son excluyentes. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> … <arrayErroresFormato> <codigoDescripcionString> <codigo> **cvc-datatype-valid.1.2.1** </codigo> <descripcion> **'?' no es un valor válido para un tipo de dato entero.** </descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo> **cvc-type.3.1.3** </codigo> <descripcion> **El valor '?' en el elemento ' cuitTitularMercaderia' no es válido.** </descripcion> </codigoDescripcionString> ... <arrayErroresFormato> 

### **Tratamiento de errores por validaciones del negocio.** 

El tratamiento de errores originados por validaciones del negocio, para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“http://ar.gob.afip.wsremazucar/RemAzucarService/”> <soapenv:Header/> 

**7** 

<soapenv:Body> … <resultado> **string** </resultado> <errores> <codigoDescripcion> <codigo> **string** <codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </errores> … </soapenv:Body> 

Donde: 

<errores> es del tipo ArrayCodigosDescripcionesType que es un array de <codigoDescripcion> 

|**Campo**|**Descripción**|
|---|---|
|codigo|Código de error|
|descripcion|Descripción del error|



### **Tratamiento de validaciones del negocio.** 

Las observaciones tendrán lugar cuando alguna validación del negocio no sea superada y esta no implique el rechazo de la operación, es decir la misma será aprobada con observaciones. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“http://ar.gob.afip.wsremazucar/RemAzucarService/”> <soapenv:Header/> <soapenv:Body> … <observaciones> <codigoDescripcion> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </observaciones> … </soapenv:Body> 

###### Donde: 

<observaciones> es del tipo ArrayCodigosDescripcionesType que es un array de <codigoDescripcion> 

|**Campo**|**Descripción**|
|---|---|
|codigo|Código de error|
|descripcion|Descripción del error|



### **Tratamiento de eventos** 

Los eventos programados se informarán en respuesta a los diferentes métodos disponibles en el presente WS y tendrán el siguiente esquema: 

**8** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“ http://ar.gob.afip.wsremazucar/RemAzucarService/”> <soapenv:Header/> <soapenv:Body> … <evento> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </evento> … </soapenv:Body> donde: **Campo Descripción** codigo Código de error descripcion Descripción del error 

<eventos> es del tipo CodigoDescripcionType 

### **Operatoria** 

El Web Service para Remitos Electrónicos de Azucar permite administrar los comprobantes para el traslado automotor de Azúcar y subproductos derivados de la faena de bovinos y porcinos. Para poder generar remitos electrónicos se deberán declarar previamente los puntos de emisión correspondientes, a través del servicio denominado “Administración de Puntos de Venta y Domicilios”, en la opción “ABM Puntos de Venta/Emisión”. Los nuevos puntos de emisión se deberán dar de alta para el sistema “Remito Electrónico Webservices”y elegir un domicilio de entre los domicilios comerciales declarados en el “Sistema Registral”. 

Los depósitos a utilizar en la operatoria serán aquellos domicilios que se encuentren previamente declarados en el Sistema Registral como domicilio de tipo comercial. Los perfiles que intervienen en el Remito Electrónico de Azucar son: 

Emisor: Es quien confecciona y emite un remito. Es propietario (Titular) de la mercadería que se va a remitir (desde un depósito propio o de un tercero); ó bien es quien posee en un depósito propio la mercadería de un tercero que se va atrasladar. Titular: Es el propietario de la mercadería que se va a transportar. Puede ser que elemisor del remito sea también el titular de la mercadería. Solamente cuando el emisor no sea el titular, este último debe acceder al sistema para autorizar el remito que se va a emitir. Receptor: Es el destinatario de la mercadería. Una vez emitido el remito, debe Registrar la recepción de la mercadería indicando la Aceptación Total, Parcial o el Rechazo de la mercadería del remito recibido. 

Se establecen distintos tipos de titularidad de la mercadería: 

Propia: para el traslado de mercadería propia a un receptordeterminado. 

**9** 

###### Producto por 

contrato de maquila: para el traslado de mercadería cuando se posee un contrato de maquila o de depósito de maquila, cuando el productor agropecuario se obligue a suministrar, al procesador o industrial, materia prima con el derecho de participar sobre él o los productos finales resultantes. 

Tercero por servicio de fasón: sujeto que adquiere la mercadería, la manda a procesar a una planta de terceros (mediante un sistema de fasón). 

### **Manejo transaccional** 

Si no se obtiene respuesta luego de la invocación de un método, puede haber ocurrido un error de comunicación (corte de conexión, timeout, etc.) De ser así puede ocurrir que el request no llegue a los servidores de AFIP o que llegue y se emita una respuesta pero la misma no llegue al cliente. Si se invoca a un método para solicitar la Generación de un Remito y no se obtiene respuesta, puede volver a enviar el mismo remito con el mismo <idReq> o puede utilizar los métodos de consulta de Remito para verificar si se ha Generado/Emitido. Si se invocan otros métodos que implican cambios de datos en el remito y no se obtiene respuesta, deberá utilizarse los métodos de consultas previstos 

## **WebService de Negocio** 

### **Dirección URL** 

Este servicio se llama en entorno de homologación desde: <u>https://fwshomo.afip.gov.ar/wsremazucar/RemAzucarService</u> 

Para visualizar el WSDL en entorno de homologación: <u>https://fwshomo.afip.gov.ar/wsremazucar/RemAzucarService?wsdl</u> 

Este servicio se llama en entorno de producción desde: <u>https://serviciosjava.afip.gob.ar/wsremazucar/RemAzucarService</u> 

Nota: el URL precedente es al cual se conectará la aplicación cliente, no es una URL para ser ingresado en un navegador Web. 

### **Sitio de consulta y canal de atención** 

Para consultas acerca de la arquitectura de Web Services, autenticación y autorización dirigirse a <u>http://www.afip.gob.ar/ws</u> 

Las consultas sobre aspectos técnicos del WS deberán ser remitidas a la cuenta <u>sri@afip.gob.ar. Para su</u> mejor tratamiento, se solicita detallar en el asunto la denominación del WS y ambiente de que se trate (Producción y Homologación), como así también adjuntar request y response. 

**10** 

Para consultas propias del negocio o normativas, contactarse mediante el sitio: <u>https://serviciosweb.afip.gob.ar/consultas</u> 

**11** 

### **Errores Generales** 

|Código de Error|Validación|Aplica a|
|---|---|---|
|3070|Operación no permitida|VIOLACION DE ACCESO A<br>OPERACIÓN|
|500|Error [nro. ticket]: si el<br>problema persiste<br>consulte con el<br>administrador o<br>reintente más tarde|Error general en la<br>aplicación|



### **Autenticación** 

Para utilizar cualquiera de los métodos disponibles en el presente WS se deberá remitir la información obtenida del WS de Autenticación y Autorización (WSAA) resultante del proceso de autenticación, mediante el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“http://ar.gob.afip.wsremazucar/RemAzucarService/”> <soapenv:Header/> <soapenv:Body> <...Request> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **long** </cuitRepresentada> </authRequest> . . . </...Request> </soapenv:Body> 

<authRequest> es del tipo AuthRequestType. Contiene la información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto<br>por el WSAA||String||
|Sign|Signature<br>devuelta por el<br>WSAA||String||
|cuitRepresentada|CUIT de la<br>Contribuyente<br>representada o<br>emisora||Long|11|



**12** 

Se validará en todos los casos que la CUIT solicitante se encuentre entre sus representados. El Token y el Sign remitidos deberán ser válidos y no estar vencidos. 

De no superarse algunas de las situaciones descriptas anteriormente retornará un error del tipo excepcional. 

Recordar que para poder consumir el WSAA es necesario obtener un certificado digital desde clave fiscal, y asociarlo al ws “Web Service de Azucar”. 

Al momento de solicitar un Ticket de Acceso por medio del WSAA tener en cuenta que debe enviar el tag service con el valor "wsremazucar". 

Para más información deberá redirigirse a los manuales <u>www.afip.gob.ar/ws.</u> 

### **Operaciones** 

### **Operaciones a realizar según la RG de aplicación.** 

###### Se aplican los siguientes métodos: 

- Generar Remitos (generarRemito) 

- Emitir Remitos (emitirRemito) 

- Autorizar remito titular (autorizarRemitoTitular) 

- Confirmar recepción mercadería(confirmarRecepcionMercaderia) 

- Modificar conductor(modificarConductor) 

- Informar contingencias (informarContingencia) 

- Consultar remitos (consultarRemito) 

- Consultar tipos de comprobante (ConsultarTiposComprobante) 

- Consulta tipos de Embalaje (consutlarTiposEmbalaje) 

- Consultar códigos de domicilio (consultarCodigosDomicilio) 

- Consultar Paises (consultarPaises) 

- Consultar Puntos de Emisión (consultarPuntosEmision) 

- Consultar Tipos de estados (consultarTiposEstado) 

- Convalidar Emisiór (convalidarEmision) 

- Consultar Unidades de medida (consultarUnidadesMedida) 

- Consultar remitos Rol emisor (consultarRemitosEmisor) 

- Consultar remitos Rol titular (consultarRemitosTitular) 

- Consultar Remitos Rol Receptor (consultarRemitosReceptor) 

- Consultar Tipos de Contingencia (consultarTiposContingencia) 

- Consultar Tipos de Titular(consultarTipostitular) 

- Consultar Estados Remito (consultarEstadosRemito) 

- Corregir Convalidacion Rol Emisor (corregirConvalidacionEmisor) 

- dummy (dummy) 

**13** 

### **generarRemito** 

###### Mediante este método se podrán informar los datos necesarios para la generación de un remito nuevo. Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se genera el remito según los datos informados. Si el Emisor no es el Titular de la Mercadería el remito quedará Pendiente de Autorizar por el Titular. Si el Emisor es el Titular y la mercadería se remite desde un depósito de un tercero el remito quedará Pendiente de Autorizar. Si el Emisor es Titular de laMercadería y se remite desde un depósito propio el remito será Emitido. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la generación. 

###### **_1.1.1.1.1_** Mensaje de Solicitud 

###### **Esquema** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0014-06.png)


###### **Donde:** 

<generarRemitoRequest> es del tipo <GenerarRemitoRequestType> 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0014-09.png)


**14** 

Contiene la información de autenticación y datos para la generación del Remito **.** 

|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|authRequest|Contiene información referida a la<br>autenticación|**S**|AuthRequestType|**--**|
|idReqCliente|Número que utiliza el cliente para identificar de<br>manera única el pedido de generación del remito,<br>el mismo debe ser único por Punto de Emisión. Su<br>principal uso es evitar la generación repetida ante<br>un envío por error del<br>mismo comprobante.|**S**|IdReqSimpleType|**--**|
|remito|Contiene los datos necesarios para iniciar la<br>generación del Remito|**S**|RemitoBaseType|**--**|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <idReqCliente>?</idReqCliente> <remito> <puntoEmision>?</puntoEmision> <!--Optional:--> <cuitTitularMercaderia>?</cuitTitularMercaderia> <tipoTitularMercaderia>?</tipoTitularMercaderia> <!--Optional:--> <numeroMaquila>?</numeroMaquila> <!--Optional:--> <cuitProductorContrato>?</cuitProductorContrato> <!--Optional:--> <cuitAutorizadoRetirar>?</cuitAutorizadoRetirar> <receptor> <cuitPaisReceptor>?</cuitPaisReceptor> <!--You have a CHOICE of the next 2 items at this level--> <receptorNacional> <cuitReceptor>?</cuitReceptor> <codDomReceptor>?</codDomReceptor> </receptorNacional> <receptorExtranjero> <denominacionReceptor>?</denominacionReceptor> <domicilioReceptor>?</domicilioReceptor> <cuitDespachante>?</cuitDespachante> <codigoAduana>?</codigoAduana> </receptorExtranjero> </receptor> <fechaInicioViaje>?</fechaInicioViaje> <kmDistancia>?</kmDistancia> <transporte> 

**15** 

<cuitTransportista>?</cuitTransportista> <!--Optional:--> <cuitConductor>?</cuitConductor> </transporteNacional> <transporteExtranjero> <!--Optional:--> <denomTransportista>?</denomTransportista> <!--Optional:--> <idImpositivo>?</idImpositivo> <!--Optional:--> <cedulaConductor>?</cedulaConductor> <!--Optional:--> <nombreConductor>?</nombreConductor> <!--Optional:--> <apellidoConductor>?</apellidoConductor> </transporteExtranjero> <dominioVehiculo>?</dominioVehiculo> <!--Optional:--> <dominioAcoplado>?</dominioAcoplado> </transporte> <arrayMercaderias> <!--1 or more repetitions:--> <mercaderia> <!--Optional:--> <orden>?</orden> <anioZafra>?</anioZafra> <codPlantaIndustrial>?</codPlantaIndustrial> <cantidad>?</cantidad> <tipoProducto>?</tipoProducto> <unidadMedida>?</unidadMedida> <tipoEmbalaje>?</tipoEmbalaje> </mercaderia> </arrayMercaderias> 

###### **_1.1.1.1.2_** Mensaje de Respuesta 

###### **Esquema** 

<generarRemitoResponse> es del tipo <GenerarRemitoResponseType> que contiene el elemento generarRemitoReturn del tipo RemitoReturnType 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|generarRemitoReturn|Resultado de la solicitud|S|RemitoReturnType|**--**|



Response Completo 

**16** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoResponse> <generarRemitoReturn> <resultado>?</resultado> <!--Optional:--> <remitoDatosAutorizacion> <!--Optional:--> <codigoRemito>?</codigoRemito> <!--Optional:--> <nroComprobante>?</nroComprobante> <idTipoComprobante>?</idTipoComprobante> <!--Optional:--> <codigoAutorizacion>?</codigoAutorizacion> <!--Optional:--> <fechaEmision>?</fechaEmision> <fechaVencimiento>?</fechaVencimiento> <estado>?</estado> </remitoDatosAutorizacion> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> 

**17** 

###### **_1.1.1.1.3_ Validaciones** 

|||**Request**||
|---|---|---|---|
|**Campo / concepto **|**Código**<br>**de Error**|**Validación**|**No es superada**|
|Mercadería|7100|La unidad de medida debe ser Kg|Rechaza|
|Mercadería|7101|La unidad de medida debe ser Lt|Rechaza|
|Mercadería|7102|El año no puede ser posterior al actual, ni<br>anterior a 10 años|Rechaza|
|Mercadería|7103|El código de planta debe ser el mismo para<br>toda la mercadería del remito|Rechaza|
|Mercadería|7104|Solo se permite una sola combinación 'Año<br>zafra' - 'Tipo producto' - 'Tipo embalaje' por<br>mercadería de remito|Rechaza|
|CUIT EMISOR|7000|La CUIT ingresada está limitada|Rechaza|
|CUIT EMISOR|7001|Registra problemas con el domicilio fiscal|Rechaza|
|CUIT EMISOR|7002|No posee declarada actividad de<br>Elaboración de Azúcar|Rechaza|
|CUIT EMISOR|7006|No se encuentra Activo en Ganancias/IVA o<br>Monotributo|Rechaza|
|CUIT EMISOR|7013|La CUIT ingresada no posee declarado<br>domicilio fiscal electrónico|Rechaza|
|CATEGORIA DEL<br>TITULAR|7015|Valor informado inválido|Rechaza|
|CUIT TITULAR|7000|La CUIT ingresada está limitada|Rechaza|
|CUIT TITULAR|7001|Registra problemas con el domicilio fiscal|Rechaza|
|CUIT TITULAR|7006|No se encuentra Activo en Ganancias/IVA o<br>Monotributo|Rechaza|
|CUIT TITULAR|7013|La CUIT ingresada no posee declarado<br>domicilio fiscal electrónico|Rechaza|
|CUIT AUTORIZADO<br>(tipo titular =<br>productor)|7000|La CUIT ingresada está limitada|Rechaza|
|CUIT AUTORIZADO<br>(tipo titular =|7001|Registra problemas con el domicilio fiscal|Rechaza|



**18** 

|productor)||||
|---|---|---|---|
|CUIT AUTORIZADO<br>(tipo titular =<br>productor)|7013|La CUIT ingresada no posee declarado<br>domicilio fiscal electrónico|Rechaza|
|CUIT PAIS DESTINO|7015|Valor informado inválido|Rechaza|
|CUIT RECEPTOR|7000|La CUIT ingresada está limitada|Rechaza|
|CUIT RECEPTOR|7001|Registra problemas con el domicilio fiscal|Rechaza|
|CUIT RECEPTOR|7006|No se encuentra Activo en Ganancias/IVA o<br>Monotributo|Rechaza|
|CUIT RECEPTOR|7013|La CUIT ingresada no posee declarado<br>domicilio fiscal electrónico|Rechaza|
|CUIT RECEPTOR|7014|Usted posee remitos electrónicos<br>pendientes de convalidación o "No<br>convalidados" con el receptor de la<br>mercadería|Rechaza|
|CUIT DESPACHANTE|7000|La CUIT ingresada está limitada|Rechaza|
|CUIT<br>TRANSPORTISTA<br>(mercado interno)|7000|La CUIT ingresada está limitada|Rechaza|
|CUIT<br>TRANSPORTISTA<br>(mercado interno)|7001|Registra problemas con el domicilio fiscal|Rechaza|
|CUIT<br>TRANSPORTISTA<br>(mercado interno)|7004|No posee declaradas actividades válidas<br>para ser empresa transportista|Rechaza|
|CUIT<br>TRANSPORTISTA<br>(mercado interno)|7013|La CUIT ingresada no posee declarado<br>domicilio fiscal electrónico|Rechaza|
|CUIT CHOFER<br>(mercado interno)|7000|La CUIT ingresada está limitada|Rechaza|
|PUNTO EMISION|7016|Punto de emisión inexistente o inválido|Rechaza|
|DOMICILIO<br>RECEPTOR|7019|No se han encontrado datos del domicilio<br>del receptor|Rechaza|



**19** 

|ID. REQUEST|151|El ID de request [id. Request] ya existe para<br>el punto de emisión [nro. punto emisión]|Rechaza|
|---|---|---|---|
|FECHA INICIO DE<br>VIAJE|140|La fecha de inicio del viaje no puede ser<br>anterior a hoy|Rechaza|
|FECHA INICIO DE<br>VIAJE|141|La fecha de inicio del viaje no puede ser<br>posterior a la fecha de entrega|Rechaza|
|EMISIÓN DEL<br>REMITO|120|Se encuentra otra transacción activa<br>operando sobre los datos informados|Rechaza|
|EMISIÓN DEL<br>REMITO|130|La fecha del comprobante no se<br>corresponde con la del próximo a autorizar|Rechaza|
|CÓDIGO DE<br>ADUANA|7015|Valor informado inválido|Rechaza|



### **emitirRemito** 

#### Mediante este método se podrán emitir Remitos que se encuentren en estado Pendiente de Emitir. 

Al momento de emitir se pueden actualizar los datos del viaje: Cuit del Transportista, Cuit del Conductor, datos del vehículo, fecha de inicio de viaje y cantidad de km. de distancia. 

#### Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se emite el Remito solicitado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la emisión. 

###### **_1.1.1.1.4_ Mensaje de Solicitud** 

#### **Esquema** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0020-09.png)


**20** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0021-00.png)


#### Donde: 

**<emitirRemitoRequest>** es del tipo **EmitirRemitoRequestType.** Contiene los datos necesarios para la emisión del remito. 

|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|emitirRemito|Codigo de remito generado por AFIP,<br>que sequiere emitir|S|EmitirRemitoType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:emitirRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <emitirRemito> <codigoRemito>?</codigoRemito> <!--Optional:--> <conductor> <!--You have a CHOICE of the next 2 items at this level--> <conductorNacional> <!--Optional:--> <cuitConductor>?</cuitConductor> </conductorNacional> <conductorExtranjero> <!--Optional:--> <cedulaConductor>?</cedulaConductor> <!--Optional:--> <nombreConductor>?</nombreConductor> <!--Optional:--> <apellidoConductor>?</apellidoConductor> </conductorExtranjero> 

**21** 

<!--Optional:--> <dominioAcoplado>?</dominioAcoplado> <!--Optional:--> <fechaInicioViaje>?</fechaInicioViaje> </emitirRemito> </rem:emitirRemitoRequest> </soapenv:Body> l 

###### **_1.1.1.1.5_ Mensaje de Respuesta** 

### Esquema 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0022-03.png)


<emitirRemitoResponse> es del tipo <emitirRemitoResponseType> que contiene el elemento emitirRemitoReturn del tipo RemitoReturnType 

###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:emitirRemitoResponse> <emitirRemitoReturn> <resultado>?</resultado> <!--Optional:--> <remitoDatosAutorizacion> <!--Optional:--> <codigoRemito>?</codigoRemito> <!--Optional:--> <nroComprobante>?</nroComprobante> <idTipoComprobante>?</idTipoComprobante> <!--Optional:--> <codigoAutorizacion>?</codigoAutorizacion> <!--Optional:--> <fechaEmision>?</fechaEmision> <fechaVencimiento>?</fechaVencimiento> <estado>?</estado> </remitoDatosAutorizacion> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> 

**22** 

</arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </emitirRemitoReturn> </rem:emitirRemitoResponse> </soapenv:Body> 

###### **_1.1.1.1.6_ Validaciones** 

**Request** 

|**Campo / concepto **|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|FECHA INICIO DE<br>VIAJE|140|La fecha de inicio del viaje no puede ser<br>anterior a hoy|Rechaza|
|FECHA INICIO DE<br>VIAJE|141|La fecha de inicio del viaje no puede ser<br>posterior a la fecha de entrega|Rechaza|
|EMISIÓN DEL<br>REMITO|120|Se encuentra otra transacción activa<br>operando sobre los datos informados|Rechaza|
|EMISIÓN DEL<br>REMITO|130|La fecha del comprobante no se<br>corresponde con la del próximo a autorizar|Rechaza|
|CUIT CHOFER<br>(mercado interno)|7000|La CUIT ingresada está limitada|Rechaza|



### **autorizarRemitoTitular** 

Mediante este método se puede Autorizar/Denegar la emisión de un remito que haya sido generado y se encuentre en estado “Pendiente de Autorizar por el Titular”(el dueño de la mercadería) o en estado “Pendiente de Autorizar por el Depositario”(quien tiene la mercadería en su depósito y no es quien emite el remito). 

**23** 

Si el remito es Autorizado, queda Pendiente de Emisión por parte del Emisor del remito. De lo contrario quedará en estado Denegado, y ya no podrá ser modificado. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, Si el estado informado indica autorizar queda pendiente de <u>emitir.</u> Si el estado informado indica denegar, el remito queda en ese estado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la autorización. 

###### **_1.1.1.1.7_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0024-05.png)


#### Donde: 

###### **<mark><autorizarRemitoTitularRequest></mark>** <mark>es del tipo</mark> **<mark>AutorizarRemitoTitularRequestType</mark>** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0024-08.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|authRequest|Contiene información referida a<br>la autenticación|S|AuthRequestType|**--**|
|autorizarRemitoTitular|Contiene los datos necesarios<br>para iniciar la autorizacion<br>del Remito|S|AutorizarRemitoTitularType|**--**|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoTitularRequest> <authRequest> <token>?</token> <sign>?</sign> i d i d 

**24** 

</authRequest> <autorizarRemitoTitular> <codigoRemito>?</codigoRemito> <autorizar>?</autorizar> </autorizarRemitoTitular> </rem:autorizarRemitoTitularRequest> </soapenv:Body> l 

###### **_1.1.1.1.8_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0025-02.png)


<autorizarRemitoTitularResponse> es del tipo <AutorizarRemitoTitularResponseType> que contiene el elemento autorizarRemitoReturn del tipo AutorizarRemitoReturnType 

**Campo Descripción Obl Tipo Long** ResultadoSimpleType Contiene información S <u>ResultadoSimpleType</u> **--** resultante de la llamada autorizarRemitoTitular Contiene los datos necesarios S <u>AutorizarRemitoTitularType</u> **--** para iniciar la autorizacion <u>del Remito</u> 

###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoTitularResponse> <autorizarRemitoReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> 

**25** 

</autorizarRemitoReturn> </rem:autorizarRemitoTitularResponse> </soapenv:Body> </soapenv:Envelope> 

**_1.1.1.1.9_ Validaciones** 

### **confirmarRecepcionMercaderia** 

Mediante este método el Receptor debe registrar la recepción del remito, indicando uno de tres posibles estados de recepción: 

- rechazo 

- aceptación de la totalidad de la mercadería del remito 

- aceptación de la mercadería en forma parcial. 

La recepción se podrá realizar para los remitos que se encuentren emitidos. 

Si se aceptan o se rechazan todos los ítems del remito, no es necesario enviar el array con el detalle de los ítems. 

Solamente cuando se realice una aceptación parcial del remito, se debe enviar la totalidad de los ítems con el detalle de las cantidades de mercadería aceptada. (Si de algún ítem no se recibe nada de lo remitido, las cantidad debe informarse en cero para ese ítem) 

###### Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se registra la recepción y el remito queda en el estado indicado de Aceptación Total, Parcial o No Aceptado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la actualización, el remito sigue en estado emitido con la recepción pendiente de ser registrada. 

###### **_1.1.1.1.10_ Mensaje de Solicitud** 

**26** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0027-00.png)


Donde: 

###### **<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la autenticación|S|AuthRequestType|
|codigoRemito|Codigo de remito|S|Long|
|arrayMercaderiaRecibida|Mercaderia Recibida|N|MercaderiaOrdenCantidadType|
|aceptaRecepcion|Indicador si acepta recepción|S|SiNoSimpleType|
|Observación|Observación|N|Texto250SimpleType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:confirmarRecepcionMercaderiaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codigoRemito>?</codigoRemito> <!--Zero or more repetitions:--> <arrayMercaderiaRecibida> <orden>?</orden> <cantidad>?</cantidad> </arrayMercaderiaRecibida> 

**27** 

<observacion>?</observacion> </rem:confirmarRecepcionMercaderiaRequest> </soapenv:Body> </soapenv:Envelope> 

###### **_1.1.1.1.11_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0028-02.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S|ResultadoSimpleType|**--**|
|arrayErrores|Contiene los Errores y<br>su descripción|S|ArrayCodigoDescripcionStringType|**--**|
|arrayErroresFormato|Contiene errores de<br>Formato|S|ArrayCodigosDescripcionesStringType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:confirmarExportacionMercaderiaResponse> <confirmarRecepcionMercaderiaReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </confirmarRecepcionMercaderiaReturn> / fi E i M d i R 

**28** 

#### **_1.1.1.1.12_** <u>Validaciones</u> 

|||**Request**||
|---|---|---|---|
|**Campo / concepto **|**Código**<br>**de Error**|**Validación**|**No es superada**|
|ACEPTACIÓN DE<br>RECEPCIÓN:<br>mercadería no<br>informada|1000|Debe informar este valor|Rechaza|
|ACEPTACIÓN DE<br>RECEPCIÓN: remito<br>sin existencias<br>(contingencia con<br>pérdida de<br>mercadería)|7106|No existe mercadería para recibir|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>INFORMADA|7107|El valor debe ser mayor a 0|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>INFORMADA|7108|El valor no debe superar [cantidad emitida]|Rechaza|
|MERCADERIA -><br>ORDEN|7015|Valor informado inválido|Rechaza|
|MERCADERIA -><br>ORDEN|7022|Valor informado repetido|Rechaza|



### **modificarConductor** 

Este método permite la modificación de los datos relacionados al viaje por cambios imprevistos en el transportista, conductor o vehículo, que pueden presentarse tras la emisión delremito. Esta modificación podrá realizarse dentro de las 24hs desde la emisión del remito siempre que el mismo no haya sido ya recepcionado. 

###### **_1.1.1.1.13_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0029-05.png)


**29** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0030-00.png)


Donde: 

**<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|modificarConductor|Datos a modificar del conductor|S|modificarConductorType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:modificarConductorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <modificarConductor> <codRemito>?</codRemito> <conductor> <!--You have a CHOICE of the next 2 items at this level--> <conductorNacional> <!--Optional:--> <cuitConductor>?</cuitConductor> </conductorNacional> <conductorExtranjero> <!--Optional:--> <cedulaConductor>?</cedulaConductor> <!--Optional:--> <nombreConductor>?</nombreConductor> <!--Optional:--> <apellidoConductor>?</apellidoConductor> </conductorExtranjero> </conductor> <!--Optional:--> <dominioVehiculo>?</dominioVehiculo> <!--Optional:--> <dominioAcoplado>?</dominioAcoplado> 

**30** 

</soapenv:Envelope> 

###### **_1.1.1.1.14_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0031-02.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S|ResultadoSimpleType|**--**|
|arrayObservaciones|Observaciones|S|ArrayCodigoDescripcionesType||
|arrayErrores|Contiene los Errores y<br>su descripción|S|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores de<br>Formato|S|ArrayCodigosDescripcionesStringType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:modificarConductorResponse> <modificarConductorReturn> <resultado>?</resultado> <!--Optional:--> <arrayObservaciones> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayObservaciones> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> 

**31** 

</rem:modificarConductorResponse> </soapenv:Body> </soapenv:Envelope> 

|**_1.1.1.1.15_**<br>Valid|aciones|||
|---|---|---|---|
|**Campo / concepto **|**Código**<br>**de Error**|**Validación**|**No es superada**|
|CUIT CHOFER<br>(mercado interno)|7000|La CUIT ingresada está limitada|Rechaza|
|EL CONTRIBUYENTE<br>NO INGRESA DATOS|7023|Debe informar algún dato del chofer,<br>vehículo o acoplado|Rechaza|



### **informarContingencia** 

Este método permite reportar un contingencia que impide el envio de la mercadería y realiza la anulación del remito. 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0032-04.png)


<!-- Start of picture text -->
1.1.1.1.16 Mensaje de Solicitud<br><!-- End of picture text -->


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0032-05.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0032-06.png)


#### Donde: 

|**<Request>**es del tip|o**RequestType**|||
|---|---|---|---|
|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|authRequest|Contiene información referente a|S|AuthRequestType|



**32** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
||la autenticación|||
|informarContigencia|Datos de la contingencia sucedida|S|informarContingenciaType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:informarContingenciaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <informarContingencia> <codigoRemito>?</codigoRemito> <tipoContingencia>?</tipoContingencia> <!--Zero or more repetitions:--> <arrayMercaderiaPerdida> <orden>?</orden> <cantidad>?</cantidad> </arrayMercaderiaPerdida> <observaciones>?</observaciones> </informarContingencia> </rem:informarContingenciaRequest> 

###### **_1.1.1.1.17_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0033-04.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S|ResultadoSimpleType|**--**|
|arrayErrores|Contiene los Errores<br>ysu descripción|S|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores de<br>Formato|S|ArrayCodigosDescripcionesStringType|**--**|



**33** 

###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:informarContingenciaResponse> <informarContingenciaReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </informarContingenciaReturn> / i f C i i R 

###### **_1.1.1.1.18_ Validaciones** 

|||**Request**||
|---|---|---|---|
|**Campo / concepto **|**Código**<br>**de Error**|**Validación**|**No es superada**|
|MERCADERIA -><br>CANTIDAD<br>(rectificación de<br>contingencia)|7109|El valor no debe superar los [cantidad<br>perdida de mercadería]|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>(contingencia)|7110|El valor no debe superar los [cantidad<br>remanente de mercadería]|Rechaza|
|MERCADERIA -><br>ORDEN|7015|Valor informado inválido|Rechaza|
|MERCADERÍA NO<br>INFORMADA|7016|Debe informar la mercadería|Rechaza|
|MERCADERIA -><br>ORDEN|7022|Valor informado repetido|Rechaza|



**34** 

ede realizar 

### **consultarRemito** 

Este método permite obtener los datos de un remito generado. La consultase p por una de las tres maneras siguientes: 

- Por el código informado por AFIP al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

- Por los datos del comprobante emitido: cuit del emisor, tipo de comprobante, punto de emisión y número de comprobante 

###### **_1.1.1.1.19_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0035-07.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0035-08.png)


#### Donde: 

**<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> 

**35** 

<soapenv:Header/> <soapenv:Body> <rem:consultarRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <!--Optional:--> <codRemito>?</codRemito> <!--Optional:--> <idReqCliente>?</idReqCliente> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <puntoEmision>?</puntoEmision> <!--Optional:--> <nroComprobante>?</nroComprobante> <!--Optional:--> <cuitEmisor>?</cuitEmisor> </rem:consultarRemitoRequest> 

###### **_1.1.1.1.20_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0036-02.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S|ResultadoSimpleType|**--**|
|Remito|Información de<br>remitos encontrados|N|||
|arrayErrores|Contiene los Errores y<br>su descripción|S|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores de<br>Formato|S|ArrayCodigosDescripcionesStringType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitoResponse> <consultarRemitoReturn> <resultado>?</resultado> <! O ti l > 

**36** 

<remito> <codRemito>?</codRemito> <!--Optional:--> <idRequest>?</idRequest> <estado>?</estado> <cuitEmisor>?</cuitEmisor> <puntoEmision>?</puntoEmision> <!--Optional:--> <cuitTitularMercaderia>?</cuitTitularMercaderia> <tipoTitularMercaderia>?</tipoTitularMercaderia> <!--Optional:--> <cuitProductorContrato>?</cuitProductorContrato> <!--Optional:--> <cuitAutorizadoRetirar>?</cuitAutorizadoRetirar> <!--Optional:--> <numeroMaquila>?</numeroMaquila> <receptor> <cuitPaisReceptor>?</cuitPaisReceptor> <!--You have a CHOICE of the next 2 items at this level--> <receptorNacional> <cuitReceptor>?</cuitReceptor> <codDomReceptor>?</codDomReceptor> </receptorNacional> <receptorExtranjero> <denominacionReceptor>?</denominacionReceptor> <domicilioReceptor>?</domicilioReceptor> <cuitDespachante>?</cuitDespachante> <codigoAduana>?</codigoAduana> </receptorExtranjero> </receptor> <fechaInicioViaje>?</fechaInicioViaje> <kmDistancia>?</kmDistancia> <transporte> <codPaisTransportista>?</codPaisTransportista> <!--You have a CHOICE of the next 2 items at this level--> <transporteNacional> <!--Optional:--> <cuitTransportista>?</cuitTransportista> <!--Optional:--> <cuitConductor>?</cuitConductor> </transporteNacional> <transporteExtranjero> <!--Optional:--> <denomTransportista>?</denomTransportista> <!--Optional:--> <idImpositivo>?</idImpositivo> <!--Optional:--> <cedulaConductor>?</cedulaConductor> <!--Optional:--> <nombreConductor>?</nombreConductor> <!--Optional:--> <apellidoConductor>?</apellidoConductor> </transporteExtranjero> <dominioVehiculo>?</dominioVehiculo> <!--Optional:--> <dominioAcoplado>?</dominioAcoplado> </transporte> <arrayMercaderias> <!--1 or more repetitions:--> <mercaderia> <u><!--Optional:--></u> <orden>?</orden> <anioZafra>?</anioZafra> 

**37** 

<codPlantaIndustrial>?</codPlantaIndustrial> <cantidadEnviada>?</cantidadEnviada> <!--Optional:--> <cantidadRecibida>?</cantidadRecibida> <!--Optional:--> 

**38** 

<cantidadPerdida>?</cantidadPerdida> <tipoProducto>?</tipoProducto> <unidadMedida>?</unidadMedida> <tipoEmbalaje>?</tipoEmbalaje> </mercaderia> </arrayMercaderias> <!--Optional:--> <arrayContingencias> <!--1 or more repetitions:--> <contingencia> <tipoContingencia>?</tipoContingencia> <!--Zero or more repetitions:--> <arrayMercaderiaPerdida> <orden>?</orden> <cantidad>?</cantidad> </arrayMercaderiaPerdida> <observaciones>?</observaciones> </contingencia> </arrayContingencias> <!--Optional:--> <datosAutorizacion> <!--Optional:--> <nroComprobante>?</nroComprobante> <idTipoComprobante>?</idTipoComprobante> <!--Optional:--> <codigoAutorizacion>?</codigoAutorizacion> <!--Optional:--> <fechaEmision>?</fechaEmision> <fechaVencimiento>?</fechaVencimiento> </datosAutorizacion> </remito> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> 

###### **_1.1.1.1.21_ Validaciones** 

### **consultartiposComprobante** 

Este método permite obtener los códigos y la descripción para cada tipo de comprobante. 

###### **_1.1.1.1.22_ Mensaje de Solicitud** 

**39** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0040-00.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0040-01.png)


#### Donde: 

###### **<ConsultarTiposComprobanteRequest>** es del tipo **ConsultarTiposComprobanteRequest RequestType** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposComprobanteRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposComprobanteRequest> </soapenv:Body> 

###### **_1.1.1.1.23_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0040-08.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayTiposComprobante|Contiene<br>información<br>resultante de la<br>llamada|S|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los<br>Erroresysu|S|ArrayCodigoDescripcionesType|**--**|



**40** 

||descripción||
|---|---|---|
|arrayErroresFormato|Contiene errores|S<br>ArrayCodigosDescripcionesStringType<br>**--**|
||de Formato||



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposComprobanteResponse> <consultarTiposComprobanteReturn> <!--Optional:--> <arrayTiposComprobante> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayTiposComprobante> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarTiposComprobanteReturn> 

###### **_1.1.1.1.24_ Validaciones** 

### **consultarTiposEmbalaj** **_e_** 

Este método permite obtener los códigos y la descripción para cada tipo de embalaje. 

###### **_1.1.1.1.25_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0041-07.png)


**41** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0042-00.png)


#### Donde: 

###### **<ConsultarCodigoDescripcionRequest>** es del tipo **ConsultarCodigoDescripcionRequestType** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEmbalajeRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposEmbalajeRequest> </soapenv:Body> 

###### **_1.1.1.1.26_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0042-07.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0042-08.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0042-09.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>arrayCodigoDescripcion Contiene S ArrayCodigoDescripcionesType --<br>información<br>resultante de la<br>llamada<br>arrayErroresFormato Contiene errores S ArrayCodigoDescripcionesType --<br><!-- End of picture text -->

**42** 

||de Formato||
|---|---|---|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|S<br>ArrayCodigoDescripcionesType<br>**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEmbalajeResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> 

</codigoDescripcionReturn> 

###### **_1.1.1.1.27_ Validaciones** 

### **consultarCodigosDomicilio** 

Este método permite obtener los códigos para identificar los domicilios registrados ante esta Administración que posee la CUIT. 

###### **_1.1.1.1.28_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0043-08.png)


**43** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0044-00.png)


#### Donde: 

###### **<ConsultarCodigosDomicilioRequest>** es del tipo **ConsultarCodigosDomicilioRequestType** 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|cuitTitularDomicilio|Cuit del titular|S|CuitSimpleType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarCodigosDomicilioRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <cuitTitularDomicilio>?</cuitTitularDomicilio> </rem:consultarCodigosDomicilioRequest> </soapenv:Body> 

###### **_1.1.1.1.29_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0044-07.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0044-08.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0044-09.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br><!-- End of picture text -->

**44** 

|arrayDomicilios|Contiene|S|ArrayCodigoDescripcionesType<br>**--**|
|---|---|---|---|
||información<br>resultante de la|||



**45** 

||llamada|||
|---|---|---|---|
|arrayErrores|Contiene los|S|ArrayCodigoDescripcionesType<br>**--**|
||Errores y su<br>descripción|||
|arrayErroresFormato|Contiene errores<br>de Formato|S|ArrayCodigoDescripcionesStringType<br>**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarCodigosDomicilioResponse> <consultarCodigosDomicilioReturn> <!--Optional:--> <arrayDomicilios> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayDomicilios> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarCodigosDomicilioReturn> 

###### **_1.1.1.1.30_ Validaciones** 

### **consultarPaises** 

Este método permite obtener los códigos y la descripción para todos los países indentificados por esta administración. 

###### **_1.1.1.1.31_ Mensaje de Solicitud** 

**46** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0047-00.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0047-01.png)


Donde: 

**<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPaisesRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarPaisesRequest> </soapenv:Body> 

###### **_1.1.1.1.32_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0047-08.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0047-09.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0047-10.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br><!-- End of picture text -->

**47** 

|arrayPaises|Contiene|N|ArrayPaisesType<br>**--**|
|---|---|---|---|
||información|||
||resultante de la|||



**48** 

||llamada|||
|---|---|---|---|
|arrayErrores|Contiene los|N|ArrayCodigoDescripcionesType<br>**--**|
||Errores y su<br>descripción|||
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesStringType<br>**--**|



Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPaisesResponse> <consultarCodigosPaisReturn> <!--Optional:--> <arrayPaises> <!--1 or more repetitions:--> <pais> <codigo>?</codigo> <cuit>?</cuit> <nombre>?</nombre> <tipoSujeto>?</tipoSujeto> </pais> </arrayPaises> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> i i 

###### **_1.1.1.1.33_ Validaciones** 

### **consultarPuntosEmision** 

Este método permite obtener los Puntos de Emision que posee la CUIT representada. 

###### **_1.1.1.1.34_ Mensaje de Solicitud** 

**49** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0050-00.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0050-01.png)


Donde: 

###### **<mark><consultarPuntosEmisionRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarPuntosEmisionRequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPuntosEmisionRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarPuntosEmisionRequest> </soapenv:Body> 

###### **_1.1.1.1.35_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0050-08.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayPuntosEmision|Contiene<br>información<br>resultante de la<br>llamada|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los|N|ArrayCodigoDescripcionesType|**--**|



**50** 

||Errores y su<br>descripción|||
|---|---|---|---|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesStringType<br>**--**|



Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPuntosEmisionResponse> <consultarPuntosEmisionReturn> <!--Optional:--> <arrayPuntosEmision> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayPuntosEmision> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarPuntosEmisionReturn> 

###### **_1.1.1.1.36_ Validaciones** 

### **consultarTiposEstado** 

Este método permite obtener los códigos y la descripción de los estados posibles en los que puede estar un remito. 

**_1.1.1.1.37_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0051-07.png)


**51** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0052-00.png)


#### Donde: 

###### **<mark><consultarTiposEstadoRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarTiposEstadoRequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEstadoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposEstadoRequest> </soapenv:Body> 

###### **_1.1.1.1.38_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0052-07.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0052-08.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayTiposEstado|Contiene<br>información<br>resultante de la<br>llamada|N|ArrayCodigoDescripcionesStringType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesStringType|**--**|



**52** 

###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEstadoResponse> <!--Optional:--> <consultarTiposEstadoReturn> <!--Optional:--> <arrayTiposEstado> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayTiposEstado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> / lt Ti E t d R t 

###### **_1.1.1.1.39_ Validaciones** 

### **convalidarEmisor** 

##### Mediante este método el emisor puede convalidar remitos que se encuentren en estado 

###### **_1.1.1.1.40_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0053-06.png)


**53** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0054-00.png)


#### Donde: 

###### **<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthRequestType|
|convalidaRechazoReceptor|Datos para la convalidación<br>del rechazo<br>del receptor|S|ConvalidaRechazoReceptorType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:convalidarEmisorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <convalidaRechazoReceptor> <codigoRemito>?</codigoRemito> <convalida>?</convalida> <!--Optional:--> <observaciones>?</observaciones> </convalidaRechazoReceptor> </rem:convalidarEmisorRequest> 

###### **_1.1.1.1.41_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0054-07.png)


**54** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0055-00.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S|ResultadoSimpleType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesStringType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:convalidarEmisorResponse> <convalidarEmisorReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </convalidarEmisorReturn> 

###### **_1.1.1.1.42_ Validaciones** 

### **consultarUnidadesMedida** 

**_1.1.1.1.43_ Mensaje de Solicitud** 

**55** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0056-00.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0056-01.png)


Donde: 

**<mark><consultartunidadesMedidaRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultartunidadesMedidaRequestType</mark>** 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarUnidadesMedidaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarUnidadesMedidaRequest> </soapenv:Body> 

|**_1.1.1.1.44_**<br>**Mensaje**|**de Respuesta**|||
|---|---|---|---|
|**Campo**|**Descripción**<br>**Obl**|**Tipo**|**Long**|
|arrayCodigoDescripcion|Contiene<br>información<br>resultante de la<br>llamada<br>N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los<br>N|ArrayCodigoDescripcionesType|**--**|



**56** 

||Errores y su<br>descripción|||
|---|---|---|---|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType<br>**--**|



Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarUnidadesMedidaResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> 

</codigoDescripcionReturn> 

###### **_1.1.1.1.45_ Validaciones** 

### **consultarTiposMercaderia** 

###### **_1.1.1.1.46_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0057-07.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0057-08.png)


**57** 

#### Donde: 

###### **<mark><consultarTiposMercaderiaRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarTiposMercaderiaRequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposMercaderiaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposMercaderiaRequest> </soapenv:Body> 

###### **_1.1.1.1.47_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0058-06.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0058-07.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayCodigoDescripcion|Contiene<br>información<br>resultante de la<br>llamada|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|



###### **_1.1.1.1.48_ Validaciones** 

**58** 

### **consultarRemitosEmisor** 

Este método permite obtener los remitos generados en el rol de emisor de la CUIT autenticada. La consulta debe realizarse para un Punto de Emisión específico e indicar un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Además la consulta puede especificar opcionalmente los filtros siguientes: 

- Tipo de Comprobante: 997 y 998 (Exp) 

- Estado de un remito: devolverá los remitos actualmente en ese estado. 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n- ésima página repitiendo los mismos parámetros de búsqueda. 

De existir datos para los filtros especificados, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método consultarRemito. 

###### **_1.1.1.1.49_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0059-07.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0059-08.png)


#### Donde: 

**<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

**59** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Fechadesde|Fecha Desde|S|Date|
|Estado|Estado|S|String|
|cuitTitular|Cuit Del titular|S|CuitSimpleType|
|Cuitreceptor|Cuit del Receptor|S|CuitSimpleType|
|tipoComprobante|Tipo del comprobante|S|Short|
|Numeropagina|Numero de Pagina|S|short|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosEmisorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <fechaDesde>?</fechaDesde> <fechaHasta>?</fechaHasta> <!--Optional:--> <estado>?</estado> <!--Optional:--> <cuitTitular>?</cuitTitular> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <numeroPagina>?</numeroPagina> </rem:consultarRemitosEmisorRequest> 

###### **_1.1.1.1.50_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0060-04.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0060-05.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0060-06.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br><!-- End of picture text -->

**60** 

|Resultado|Resultado|S|ResultadoSimpleType|**--**|
|---|---|---|---|---|
|arrayCodigoDescripcion|Contiene<br>información<br>resultante de la<br>llamada|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|
|arrayRemitos|Remitos|N|ArrayItemsRemitoType|**--**|
|numeroPagina|Numero de<br>Pagina|S|Short|**--**|
|maxpaginas|Cantidad maxima<br>de paginas|S|Short|**--**|
|maxRegistros|Cantidad maxima<br>de registros|S|Long|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposMercaderiaResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </codigoDescripcionReturn> 

###### **_1.1.1.1.51_ Validaciones** 

|**Campo /**|**Código**|**Validación**|**No es superada**|
|---|---|---|---|



**61** 

|**concepto**|**de Error**|||
|---|---|---|---|
|Fecha desde|7017|Si informa fecha desde también debe<br>informar fecha hasta|Rechaza|
|Fecha desde|7018|La fecha desde debe ser menor o igual a la<br>fecha hasta|Rechaza|
|Fecha desde/hasta|7019|La fecha desde debe ser, como máximo, 31<br>días menor a la fecha hasta|Rechaza|
|Fecha desde/hasta|7020|La fecha desde y hasta deben pertenecer al<br>mismo año|Rechaza|
|Dependiente del<br>parametro|7021|No se han encontrado remitos que<br>coincidan con los parámetros de búsqueda|Rechaza|



### **consultarRemitosTitular** 

#### Este método permite obtener los datos de un remito generado por un titular. La consulta se puede realizar por una de las tres maneras siguientes: 

- Por el código informado por AFIP al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

- Por los datos del comprobante emitido: cuit del emisor, tipo de comprobante, punto de emisión y número de comprobante 

###### **_1.1.1.1.52_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0062-07.png)


**62** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0063-00.png)


Donde: 

**<mark><consultarRemitosTitularRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarRemitosTitularRequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Fechadesde|Fecha Desde|S|Date|
|Estado|Estado|S|String|
|cuitEmisor|Cuit Del emisor|S|CuitSimpleType|
|Cuitreceptor|Cuit del Receptor|S|CuitSimpleType|
|tipoComprobante|Tipo del comprobante|S|Short|
|Numeropagina|Numero de Pagina|S|short|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosTitularRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <fechaDesde>?</fechaDesde> <fechaHasta>?</fechaHasta> <!--Optional:--> <estado>?</estado> <!--Optional:--> <cuitEmisor>?</cuitEmisor> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <numeroPagina>?</numeroPagina> </rem:consultarRemitosTitularRequest> 

**63** 

###### **_1.1.1.1.53_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0064-01.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|Resultado|S|ResultadoSimpleType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|
|arrayRemitos|Remitos|N|ArrayItemsRemitoType|**--**|
|numeroPagina|Numero de<br>Pagina|S|Short|**--**|
|maxpaginas|Cantidad maxima<br>de paginas|S|Short|**--**|
|maxRegistros|Cantidad maxima<br>de registros|S|Long|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosTitularResponse> <consultarRemitosTitularReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> 

**64** 

</codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayRemitos> <!--1 or more repetitions:--> <remito> <codigoRemito>?</codigoRemito> <estadoRemito>?</estadoRemito> <puntoEmision>?</puntoEmision> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <cuitTitularMercaderia>?</cuitTitularMercaderia> <idTipoComprobante>?</idTipoComprobante> </remito> </arrayRemitos> <numeroPagina>?</numeroPagina> <maxPaginas>?</maxPaginas> <maxRegistros>?</maxRegistros> </consultarRemitosTitularReturn> </rem:consultarRemitosTitularResponse> 

###### **_1.1.1.1.54_ Validaciones** 

|**Campo / concepto **|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|Fecha desde|7017|Si informa fecha desde también debe<br>informar fecha hasta|Rechaza|
|Fecha desde|7018|La fecha desde debe ser menor o igual a la<br>fecha hasta|Rechaza|
|Fecha desde/hasta|7019|La fecha desde debe ser, como máximo, 31<br>días menor a la fecha hasta|Rechaza|
|Fecha desde/hasta|7020|La fecha desde y hasta deben pertenecer al<br>mismo año|Rechaza|
|Dependiente del<br>parametro|7021|No se han encontrado remitos que<br>coincidan con los parámetros de búsqueda|Rechaza|



### **consultarRemitosReceptor** 

Este método permite obtener los remitos generados donde la CUIT autenticada figura como Receptor del mismo. La consulta debe indicar el estado de la recepción por el cual se consulta: pendiente de registrar la recepción, aceptado totalmente, aceptado parcialmente o no aceptado. Además la consulta puede especificar opcionalmente los filtros siguientes: 

- Cuit Emisor: permite filtrar por la CUIT del ciudadano que figure como emisor delremito. 

- Rango de fechas: permite indicar un rango de fechas dentro de un mismo año calendario y como 

**65** 

máximo de 31 días de diferencia. Este dato sólo se toma para filtrar aquellos 

**66** 

   - remitos ya recibidos (aceptados o rechazados) considerando la fecha de recepción informada. 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n- ésima página repitiendo los mismos parámetros de búsqueda. 

De existir datos para los filtros especificados, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método consultarRemito. 

###### **_1.1.1.1.55_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0067-04.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0067-05.png)


#### Donde: 

###### **<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Fechadesde|Fecha Desde|S|Date|
|Fechahasta|Fecha Hasta|S|Date|
|Estado|Estado|S|EstadoRemReceptorSimpleType|
|Cuitemisor|Cuit del emisor|S|CuitSimpleType|
|tipoComprobante|Tipo del comprobante|S|Short|



**67** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|Numeropagina|Numero de Pagina|S|short|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosReceptorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <fechaDesde>?</fechaDesde> <fechaHasta>?</fechaHasta> <!--Optional:--> <estado>?</estado> <!--Optional:--> <cuitEmisor>?</cuitEmisor> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <numeroPagina>?</numeroPagina> </rem:consultarRemitosReceptorRequest> 

###### **_1.1.1.1.56_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0068-04.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br><!-- End of picture text -->

|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|Resultado|S|ResultadoSimpleType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|
|arrayRemitos|Remitos|N|ArrayItemsRemitoType|**--**|
|numeroPagina|Numero de<br>Pagina|S|Short|**--**|



**68** 

|maxpaginas|Cantidad maxima<br>de paginas|S|Short<br>**--**|
|---|---|---|---|
|maxRegistros|Cantidad maxima<br>de registros|S|Long<br>**--**|



Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosReceptorResponse> <consultarRemitosReceptorReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayRemitos> <!--1 or more repetitions:--> <remito> <codigoRemito>?</codigoRemito> <estadoRemito>?</estadoRemito> <puntoEmision>?</puntoEmision> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <cuitTitularMercaderia>?</cuitTitularMercaderia> <idTipoComprobante>?</idTipoComprobante> </remito> </arrayRemitos> <numeroPagina>?</numeroPagina> <maxPaginas>?</maxPaginas> <maxRegistros>?</maxRegistros> 

###### **_1.1.1.1.57_ Validaciones** 

|**Campo / concepto **|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|Fecha desde|7017|Si informa fecha desde también debe<br>informar fecha hasta|Rechaza|
|Fecha desde|7018|La fecha desde debe ser menor o igual a la|Rechaza|



**69** 

|||fecha hasta||
|---|---|---|---|
|Fecha desde/hasta|7019|La fecha desde debe ser, como máximo, 31<br>días menor a la fecha hasta|Rechaza|
|Fecha desde/hasta|7020|La fecha desde y hasta deben pertenecer al<br>mismo año|Rechaza|
|Dependiente del|7021|No se han encontrado remitos que|Rechaza|
|parametro||coincidan con los parámetros de búsqueda||



### **consultarTiposContingencia** 

Este método permite obtener los códigos y la descripción para cada tipo de contingencia que puede reportar. 

**_1.1.1.1.58_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0070-04.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0070-05.png)


#### Donde: 

**<consultarTiposContingenciaRequest>** es del tipo **ConsultarTiposContingenciaRequestType** 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposContingenciaRequest> <authRequest> <token>?</token> <sign>?</sign> i i 

**70** 

</authRequest> </rem:consultarTiposContingenciaRequest> </soapenv:Body> </soapenv:Envelope> 

###### **_1.1.1.1.59_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0071-02.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayCodigoDescripcion|Resultado|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposContingenciaResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> 

**71** 

</soapenv:Body> </soapenv:Envelope> 

###### **_1.1.1.1.60_ Validaciones** 

### **consultarTiposTitular** 

Este método permite obtener los códigos y la descripción para cada tipo de de titular posible para operar 

###### **_1.1.1.1.61_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0072-05.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0072-06.png)


#### Donde: 

**<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposTitularRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </rem:consultarTiposTitularRequest> </soapenv:Body> 

**72** 

###### **_1.1.1.1.62_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0073-01.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayCodigoDescripcion|Resultado|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposTitularResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </codigoDescripcionReturn> 

**_1.1.1.1.63_ Validaciones** 

**73** 

### **consultarEstadosRemito** 

Este método permite obtener los estados por los cuales pasó un remito generado. La consulta se puede realizar por una de las tres maneras siguientes: 

- Por el código informado por AFIP al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

- Por los datos del comprobante emitido: cuit del emisor, tipo de comprobante, punto de emisión y número de comprobante 

###### **_1.1.1.1.64_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0074-06.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0074-07.png)


#### Donde: 

**<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|codRemito|Codigo de remito a consultar|S|long|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarEstadosRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codRemito>?</codRemito> </rem:consultarEstadosRemitoRequest> </soapenv:Body> 

**74** 

###### **_1.1.1.1.65_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0075-01.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayEstadosRemito|Resultado|S|ArrayHistorialRemitoType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarEstadosRemitoResponse> <consultarEstadosRemitoReturn> <arrayEstadosRemito> <!--Zero or more repetitions:--> <historialAcciones> <fecha>?</fecha> <estado>?</estado> <activo>?</activo> </historialAcciones> </arrayEstadosRemito> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </consultarEstadosRemitoReturn> 

**_1.1.1.1.66_ Validaciones** 

**75** 

### **corregirConvalidacionEmisor** 

**_1.1.1.1.67_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0076-02.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0076-03.png)


#### Donde: 

**<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Códigoremito|Codigo de remito a consultar|S|long|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:CorregirConvalidacionEmisorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codRemito>?</codRemito> </rem:CorregirConvalidacionEmisorRequest> </soapenv:Body> 

###### **_1.1.1.1.68_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0076-10.png)


**76** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0077-00.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Resultado|N|ResultadoSimpleType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:corregirConvalidacionEmisorResponse> <convalidarEmisorReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </convalidarEmisorReturn> 

###### **_1.1.1.1.69_ Validaciones** 

### **confirmarExportacionMercaderia** 

Método similar a recepción de mercadería que solo puede ser utilizado cuando el receptor no es del país 

###### **_1.1.1.1.70_ Mensaje de Solicitud** 

**77** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0078-00.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0078-01.png)


#### Donde: 

###### **<confirmarRecepcionMercaderiaRequest>** es del tipo **ConfirmarRecepcionMercaderiaRequestType** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la autenticación|S|AuthRequestType|
|codRemito|Codigo de remito|S|Long|
|arraymercaderiaRecibida|Arrayde mercadeira recibida|S|mercaderiaOrdenCantidadType|
|AceptaRecepcion|Indicador si acepto|S|SiNoSimpleType|
|Observación|Observación|S|Texto250SimpleType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:confirmarExportacionMercaderiaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codigoRemito>?</codigoRemito> <!--Zero or more repetitions:--> <arrayMercaderiaRecibida> 

**78** 

<cantidad>?</cantidad> </arrayMercaderiaRecibida> <aceptaRecepcion>?</aceptaRecepcion> <!--Optional:--> <observacion>?</observacion> </rem:confirmarExportacionMercaderiaRequest> </soapenv:Body> l 

###### **_1.1.1.1.71_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0079-02.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0079-03.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Resultado|N|ResultadoSimpleType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:confirmarExportacionMercaderiaResponse> <confirmarRecepcionMercaderiaReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> 

**79** 

</soapenv:Body> 

</soapenv:Envelope> 

###### **_1.1.1.1.72_ Validaciones** 

|||**Request**||
|---|---|---|---|
|**Campo / concepto **|**Código**<br>**de Error**|**Validación**|**No es superada**|
|ACEPTACIÓN DE<br>RECEPCIÓN:<br>mercadería no<br>informada|1000|Debe informar este valor|Rechaza|
|ACEPTACIÓN DE<br>RECEPCIÓN: remito<br>sin existencias<br>(contingencia con<br>pérdida de<br>mercadería)|7106|No existe mercadería para recibir|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>INFORMADA|7107|El valor debe ser mayor a 0|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>INFORMADA|7108|El valor no debe superar [cantidad emitida]|Rechaza|
|MERCADERIA -><br>ORDEN|7015|Valor informado inválido|Rechaza|
|MERCADERIA -><br>ORDEN|7022|Valor informado repetido|Rechaza|



### **consultarAduanas** 

##### Permite consultar las aduanas registradas en esta administración federal 

###### **_1.1.1.1.73_ Mensaje de Solicitud** 

**80** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0081-00.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0081-01.png)


Donde: 

**<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarAduanasResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> 

**81** 

</codigoDescripcionReturn> </rem:consultarAduanasResponse> </soapenv:Body> </soapenv:Envelope> 

###### **_1.1.1.1.74_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0082-02.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayCodigoDescripcion|Resultado|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores de<br>Formato|N|ArrayCodigoDescripcionesType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarAduanasResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> 

**82** 

</arrayErrores> 

</codigoDescripcionReturn> 

- </rem:consultarAduanasResponse> 

</soapenv:Body> 

</soapenv:Envelope> 

###### **_1.1.1.1.75_ Validaciones** 

|||**Request**||
|---|---|---|---|
|**Campo / concepto **|**Código**<br>**de Error**|**Validación**|**No es superada**|



### **Dummy** 

Permite verificar el funcionamiento del presente WS. 

###### **_1.1.1.1.76_ Mensaje de Solicitud** 

#### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"> <soapenv:Header/> <soapenv:Body/> 

</soapenv:Envelope> 

**_1.1.1.1.77_ Mensaje de Respuesta** 

#### Retorna el resultado de la verificación de los elementos principales de infraestructura del servicio. 

#### Esquema 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0083-16.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> 

**83** 

   - <tab:dummyResponse> <return> 

      - <appserver> **string** </appserver> 

      - <authserver> **string** </authserver> 

- <dbserver> **string** </dbserver> 

- </return> 

- </tab:dummyResponse> 

- </soapenv:Body> 

- </soapenv:Envelope> 

Donde: 

**<dummyResponse>** detalla el resultado de la validación, contiene los siguientes campos: 

#### **<dummyResponse>** 

|**Campo/Grupo**|**Detalle**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|appserver|Servidor de<br>aplicaciones|S|string|
|authserver|Servidor de base de<br>datos|S|string|
|dbserver|Servidor de<br>autenticacion|S|string|



###### **_1.1.1.1.78_ Ejemplos** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"> <soapenv:Header/> <soapenv:Body/> </soapenv:Envelope> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> 

   - <ser:dummyResponse> 

      - <appserver>OK</appserver> 

      - <authserver>OK</authserver> 

      - <dbserver>OK</dbserver> 

   - </ser:dummyResponse> 

   - </soapenv:Body> 

- </soapenv:Envelope> 

**84** 

### **Definición de tipos de datos** 

### **_Simple Types_** 

|**Type**|**Tipo de dato**<br>**primitivo**|Restricción|
|---|---|---|
|AutorizacionSimpleType|string|**A**= aprueba el remito.<br>**D**= deniega el remito**.**|
|CuitSimpleType|long|Longitud 11.|
|EstadoRecepcionSimpleType|string|**ACE**= remito aceptado totalmente (se acepta toda<br>la mercadería remitida)<br>**ACP**= remito aceptado parcialmente (se acepta<br>parte de la mercadería remitida)<br>**NAC**= remito no aceptado (no se acepta nada de la<br>mercadería remitida)|
|EstadoRemitoSimpleType|string|Puede tomar valores de 3 caracteres. Se obtienen<br>con la consulta de Tipos Estado<br>Remito|
|IdReqSimpleType|long|Valor mínimo permitido 1<br>Valor máxpermitido 999999999999999|
|CantidadSimpleType|decimal|l<br>Valor mínimo permitido 0<br>Valor máxpermitido 999999.99|
|NumeroRemitoSimpleType|long|Puede tomar los valores comprendidos en e<br>intervalo desde 1 hasta 99999999|
|OrdenSimpleType|int|Valor mínimo permitido 1<br>Valor máxpermitido 9999|
|PuntoEmisionSimpleType|short|Puede tomar los valores comprendidos en el<br>intervalo desde 1 hasta 99999|
|ResultadoSimpleType|string|**A**: Aprobado,**O**:<br>Observado,**R**:<br>Rechazado|
|RolAutorizadorSimpleType|string|Roles posibles para un autorizador<br>**TIT**= Titular<br>**DEP**= Depositario|
|Texto250SimpleType|string|Texto hasta 250 caracteres.|
|SiNoSimpleType|string|**S**: Si,<br>**N**N|



### **Complex Type** 

### **AuthRequestType** 

###### Contiene la información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obl**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto<br>por el WSAA|S|string|--|
|Sign|Signature<br>devuelta por el<br>WSAA|S|string|--|



**85** 

cuitRepresentada CUIT del S 

CuitSimpleType 

11 

**86** 

Contribuyente representado 

### **_1.1.2_ EmitirRemitoType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0087-02.png)


|**Campo / Grupo**|**Descripción**|**Obl**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|codigoRemito||S|long|15|
|Conductor||N|String7simpleType|--|
|dominioVehiculo||N|String7simpleType|--|
|DominioAcoplado||N|String7simpleType|--|
|fechaInicioViaje||N|Date||



### **RemitoReturnType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0087-05.png)


|**Campo / Grupo**|**Descripción**|**Obl**|**Tipo**|
|---|---|---|---|
|Resultado||S|ResultadoSimpleType|
|remitoDatosAutorizacion||N|RemitoDatosAutorizacionType|
|arrayErrores||N|ArrayCodigoDescripcionesType|
|arrayerroresFormato||N|ArraycodigosDescripcionesStringType|



**87** 

### **RemitoBaseType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0088-01.png)


### **AutorizarRemitoTitularType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0088-03.png)


### **AutorizarRemitoType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0088-05.png)


### **ArrayCodigoDescripcionesType** 

**88** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0089-00.png)


### **ArrayCodigoDescripcionStringType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0089-02.png)


### **<u>ArrayCodigosDescripcionesStringType</u>** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0089-04.png)


### **MercaderiaOrdenCantidadType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0089-06.png)


### **ArrayItemsRemitoType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0089-08.png)


### **ArrayHistorialRemitoType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0089-10.png)


**89** 

### **modificarConductorType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0090-01.png)


### **ConvalidaRechazoReceptorType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0090-03.png)


### **informarContingenciaType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-2.0.3.pdf-0090-05.png)


**90** 

ModificarConductorType 

Anexo 

- **_1.2_ Aclaraciones y Definiciones** 

(1) No se especifica la longitud del atributo token y del atributo sign porque es variable y depende de la respuesta del WSAA. 

- (2) Formato para el tipo de dato date es: AAAA-MM-DD, sin uso horario. 

- (3) El separador de decimales es el punto “ **.** ” 

- (4) El método de redondeo a utilizar es Round Half Even. 

- (5) Error Absoluto y Error Relativo 

Error Absoluto eabs: Es la diferencia entre el valor medido (calculado) y el valor real Error Relativo erel : Es el cociente entre el valor error absoluto y el valor real. 

En ambos casos se tomará el valor absoluto, es decir el signo resultante de la operación no se considerará. 

### **_1.3_ Abreviaturas** 

- (1) WSDL: Web Services Description Language. 

- (2) WS: WebServices. 

- (3) WSREMAZUCAR: Webservice para pera remitos de Azúcar 

**91** 

