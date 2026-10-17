---
source_pdf: remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf
pages: 95
---

> **Fuente original:** [remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf](../../assets/pdf/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0001-00.png)


**REMITO ELECTRÓNICO AZÚCAR Y DERIVADOS** 

**WEB SERVICE RemAzucarService** 

**Remito electrónico Retiro de Azúcar y Derivados** 

**Manual para el Desarrollador** 

**Versión 2.0.4** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0002-00.png)


# **Historial de Modificaciones** 

|**Versión**|**Fecha**|**Descripción**|
|---|---|---|
|1.0.0|25-04-2019|Versión Inicial del Documento|
|.0.0<br>2|22-07-2019|Se elimina la autorización del receptor para la<br>emisión|
|2.0.1|23-07-2019|Revisión de datos|
|2.0.2|07-08-2019|Versión con numeración de páginas|
|2.0.3|13-08-2019|Revisión del párrafo Operatoria|
|2.0.4|28-08-2019|Revisión de datos generales|



|1<br>Int|roducción...........................................................................................................................3|
|---|---|
|.1<br>1|Objetivo............................................................................................................................3|
|.1<br>1|.1<br>Funcionalidad........................................................................................................3<br>|
|1<br>.2|Estructura general del mensaje de Respuesta (response)........................................ 4<br>|
|1<br>.3|Tratamiento de errores..................................................................................................5<br>|
|1<br>.3.1|Tratamiento de errores excepcionales.....................................................................5|
|1<br>.3.2|Tratamiento de errores por validaciones de formato............................................5|
|1<br>.4|Tratamiento de errores por validaciones del negocio...............................................6|
|1<br>.4.1|Tratamiento de validaciones del negocio.................................................................6|
|1<br>.5|Tratamiento de eventos.................................................................................................7|
|1<br>.6|Operatoria........................................................................................................................7|
|1<br>.7|Manejo transaccional.....................................................................................................8|
|We<br>2|bService de Negocio........................................................................................................9|
|.1<br>2|Dirección URL..................................................................................................................9|
|.2<br>2|Sitio de consulta y canal de atención........................................................................... 9|
|.3<br>2|Errores Generales...........................................................................................................9|
|.4<br>2|Autenticación...................................................................................................................9|
|.5<br>2|Operaciones...................................................................................................................10|
|.5.1<br>2|Operaciones a realizar según la RG de aplicación.................................................10|
|2<br>.5.1|.1<br>generarRemito....................................................................................................11|
|2<br>.5.1|.2<br>emitirRemito........................................................................................................17|
|2<br>.5.1|.3<br>autorizarRemitoTitular.......................................................................................20|
|2<br>.5.1|.4<br>confirmarRecepcionMercaderia.......................................................................22|
|2<br>.5.1|.5<br>modificarConductor...........................................................................................25|
|2<br>.5.1|.6<br>informarContingencia........................................................................................28|
|2<br>.5.1|.7<br>consultarRemito..................................................................................................30|
|2<br>.5.1|.8<br>consultartiposComprobante.............................................................................34<br>2|



|2<br>.5.1.9|consultarTiposEmbalaje...........................................................................................36|
|---|---|
|2<br>.5.1.10|consultarCodigosDomicilio................................................................................38<br>|
|2<br>.5.1.11|consultarPaises...................................................................................................40<br>|
|2<br>.5.1.12|consultarPuntosEmision....................................................................................42<br><br>|
|2<br>.5.1.13|consultarTiposEstado.........................................................................................43<br><br>|
|2<br>.5.1.14|convalidarEmisor................................................................................................45<br>|
|2<br>.5.1.15|consultarUnidadesMedida................................................................................47<br>|
|2<br>.5.1.16|consultarTiposMercaderia.................................................................................49<br>|
|2<br>.5.1.17|consultarRemitosEmisor....................................................................................50<br><br>|
|2<br>.5.1.18|consultarRemitosTitular.....................................................................................54<br>|
|2<br>.5.1.19|consultarRemitosReceptor................................................................................57<br>|
|2<br>.5.1.20|consultarTiposContingencia..............................................................................60<br>|
|2<br>.5.1.21|consultarTiposTitular..........................................................................................62<br>|
|2<br>.5.1.22|consultarEstadosRemito....................................................................................64<br>|
|2<br>.5.1.23|corregirConvalidacionEmisor............................................................................66<br>|
|2<br>.5.1.24|confirmarExportacionMercaderia.................................................................... 68<br>|
|2<br>.5.1.25|consultarAduanas...............................................................................................71<br>|
|2<br>.5.1.26|Dummy.................................................................................................................73<br>|
|3<br>Defin|ición de tipos de datos..............................................................................................75|
|.1<br>Si<br>3|mple Types............................................................................................................................75|
|.2<br>C<br>3|omplex Type................................................................................................................75|
|.2.1<br><br>3|AuthRequestType......................................................................................................75|
|.2.3<br><br>3|RemitoReturnType.....................................................................................................76|
|.2.4<br><br>3|RemitoBaseType........................................................................................................77|
|.2.5<br><br>3|AutorizarRemitoTitularType.....................................................................................77|
|.2.6<br><br>3|AutorizarRemitoType................................................................................................77|
|.2.7<br><br>3|ArrayCodigoDescripcionesType...............................................................................77|
|.2.8<br><br>3|ArrayCodigoDescripcionStringType.........................................................................78|
|.2.9<br><br>3|ArrayCodigosDescripcionesStringType...................................................................78|
|3<br>.2.10|MercaderiaOrdenCantidadType...........................................................................78|
|3<br>.2.11|ArrayItemsRemitoType..........................................................................................78|
|3<br>.2.12|ArrayHistorialRemitoType.....................................................................................78|
|3<br>.2.13|modificarConductorType......................................................................................78|
|3<br>.2.14|ConvalidaRechazoReceptorType..........................................................................79|
|3<br>.2.15|informarContingenciaType...................................................................................79|



3 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0004-00.png)


# **Introducción** 

## **Objetivo** 

Brindar la información necesaria para desarrollar un cliente del Webservice para Remitos de Azúcar. 

### Funcionalidad 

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

   - `o` Tipos Categoría Receptor 

- dummy 

Este documento debe complementarse con el documento relativo al SERVICIO DE AUTENTICACION DE CONTRIBUYENTES DE ARCA y Resoluciones Generales que norman los proyectos pertinentes. 

## **Estructura general del mensaje de Respuesta (response)** 

Los mensajes de respuesta que se transmiten tienen implementado el subelemento opcional <Header>, que se contempla en la estructura SOAP. En este webservice se utiliza para brindar información contextual relacionada con el proceso del mensaje. El procesamiento de dicha información no es obligatoria en los respectivos clientes, pero contribuye con información contextual de procesamiento que es de utilidad ante posibles eventualidades. 

4 

Ejemplo de mensaje de respuesta en el ambiente de Homologación. 

5 

<?xml version='1.0' encoding='UTF-8'?> <S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> **<S:Header> <info xmlns="https://ar.gob.arca.** wsremazucar/RemAzucarService **/"> <ambiente>Testing - vii</ambiente> <fecha>2017-06-22T17:49:06.970-03:00</fecha> </info> </S:Header>** </S:Body> . . . 

Ejemplo de mensaje de respuesta en el ambiente de Producción 

<?xml version='1.0' encoding='UTF-8'?> <S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> 

- <info xmlns="https://ar.gob.arca.wsremazucar/RemAzucarService/"> 

<ambiente>Produccion - bus</ambiente> <fecha>2017-06-22T17:49:06.970-03:00</fecha> </info> </S:Header> </S:Body> . . . 

## **Tratamiento de errores** 

En este WS existen tres tipos de errores que hacen que se genere un rechazo a los requerimientos del cliente, los mismos son: Errores Excepcionales, Errores de Formato y Errores de Negocio. 

## **Tratamiento de errores excepcionales** 

Los errores excepcionales serán del tipo descriptivo y tendrán el siguiente tratamiento: 

- <S:Envelope xmlns:S= "http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:Fault xmlns:ns2="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ns3="http://www.w3.org/2003/05/soap-envelope"> <faultcode>ns3: Receiver</faultcode> 

- <faultstring>[wscommon_007] La firma no corresponde al token enviado.</faultstring> 

- </ns2:Fault> 

- </S:Body> 

donde: 

<faultstring> es del tipo string 

##### Describe al error que se generó al procesar la solicitud. 

6 

Los errores excepcionales incluyen también errores de estructura (ej: tags sin cerrar, con nombres incorrectos o en orden incorrecto) y de tipos de datos. 

## **Tratamiento de errores por validaciones de formato** 

El tratamiento de errores originados por validaciones de formato (definido en los diferentes tipos de datos), para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> <soapenv:Body> ….. <arrayErroresFormato> <codigoDescripcionString> <codigo>string</codigo> <descripcion>string</descripcion> </codigoDescripcionString> </arrayErroresFormato> 

##### Donde: 

<arrayErroresFormato> es del tipo ArrayCodigosDescripcionesStringType que es un array de <codigoDescripcionString> 

<codigoDescripcionString> Campo Descripción Código Código de error descripción Descripción del error 

Cabe aclarar que, de no superar alguna de las validaciones de formato, el WS devolverá el arrayErroresFormato y no continuará con las validaciones de negocio, por lo cual no existirá el elemento arrayErrores. Son excluyentes. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

- <soapenv:Header/> <soapenv:Body> 

de dato entero.</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>cvc-type.3.1.3</codigo> <descripcion>El valor '?' en el elemento 

' cuitTitularMercaderia' no es válido.</descripcion> </codigoDescripcionString> 

- <arrayErroresFormato> 

7 

## **Tratamiento de errores por validaciones del negocio.** 

El tratamiento de errores originados por validaciones del negocio, para todos los métodos, tendrá el siguiente esquema: 

- <soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“http://ar.gob.arca.wsremazucar/RemAzucarService/”> <soapenv:Header/> <soapenv:Body> 

- … <resultado>string</resultado> <errores> <codigoDescripcion> <codigo>string<codigo> <descripcion>string</descripcion> </codigoDescripcion> </errores> … 

##### Donde: 

<errores> es del tipo ArrayCodigosDescripcionesType que es un array de <codigoDescripcion> 

|Campo|Descripción|
|---|---|
|codigo|Código de error|
|descripcion|Descripción del error|



## **Tratamiento de validaciones del negocio.** 

Las observaciones tendrán lugar cuando alguna validación del negocio no sea superada y esta no implique el rechazo de la operación, es decir la misma será aprobada con observaciones. 

- <soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“http://ar.gob.arca.wsremazucar/RemAzucarService/”> <soapenv:Header/> <soapenv:Body> 

- … </soapenv:Body> 

##### Donde: 

<observaciones> es del tipo ArrayCodigosDescripcionesType que es un array de <codigoDescripcion> 

|Campo|Descripción|
|---|---|
|codigo|Código de error|
|descripcion|Descripción del error|



8 

## **Tratamiento de eventos** 

##### Los eventos programados se informarán en respuesta a los diferentes métodos disponibles en el presente WS y tendrán el siguiente esquema: 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0009-02.png)


<!-- Start of picture text -->
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:ser=“http://ar.gob.arca.wsremazucar/RemAzucarService/”><br><soapenv:Header/><br><soapenv:Body><br>…<br><evento><br><codigo>string</codigo><br><descripcion>string</descripcion><br></evento><br>…<br></soapenv:Body><br>donde:<br>Campo Descripción<br>codigo Código de error<br>descripcion Descripción del error<br><!-- End of picture text -->

<eventos> es del tipo CodigoDescripcionType 

## **Operatoria** 

El Web Service para Remitos Electrónicos de Azucar permite administrar los comprobantes para el traslado automotor de Azúcar y subproductos derivados de la faena de bovinos y porcinos. Para poder generar remitos electrónicos se deberán declarar previamente los puntos de emisión correspondientes, a través del servicio denominado “Administración de Puntos de Venta y Domicilios”, en la opción “ABM Puntos de Venta/Emisión”. Los nuevos puntos de emisión se deberán dar de alta para el sistema “Remito Electrónico Webservices” y elegir un domicilio de entre los domicilios comerciales declarados en el “Sistema Registral”. 

Los depósitos a utilizar en la operatoria serán aquellos domicilios que se encuentren previamente declarados en el Sistema Registral como domicilio de tipo comercial. Los perfiles que intervienen en el Remito Electrónico de Azucar son: 

Emisor: Es quien confecciona y emite un remito. Es propietario (Titular) de la mercadería que se va a remitir (desde un depósito propio o de un tercero); ó bien es quien posee en un depósito propio la mercadería de un tercero que se va atrasladar. Titular: Es el propietario de la mercadería que se va a transportar. Puede ser que elemisor del remito sea también el titular de la mercadería. Solamente cuando el emisor no sea el titular, este último debe acceder al sistema para autorizar el remito que se va a emitir. Receptor: Es el destinatario de la mercadería. Una vez emitido el remito, debe Registrar la recepción de la mercadería indicando la Aceptación Total, Parcial o el Rechazo de la mercadería del remito recibido. 

9 

Se establecen distintos tipos de titularidad de la mercadería: 

Propia: para el traslado de mercadería propia a un receptor determinado. 

Producto por contrato de maquila: para el traslado de mercadería cuando se posee un contrato de maquila o de depósito de maquila, cuando el productor agropecuario se obligue a suministrar, al procesador o industrial, materia prima con el derecho de participar sobre él o los productos finales resultantes. Tercero por servicio de fasón: sujeto que adquiere la mercadería, la manda a procesar a una planta de terceros (mediante un sistema de fasón). 

## **Manejo transaccional** 

Si no se obtiene respuesta luego de la invocación de un método, puede haber ocurrido un error de comunicación (corte de conexión, timeout, etc.) De ser así puede ocurrir que el request no llegue a los servidores de ARCA o que llegue y se emita una respuesta pero la misma no llegue al cliente. Si se invoca a 

un método para solicitar la Generación de un Remito y no se obtiene respuesta, puede volver a enviar el mismo remito con el mismo <idReq> o puede utilizar los métodos de consulta de Remito para verificar si se ha Generado/Emitido. Si se invocan otros métodos que implican cambios de datos en el remito y no se obtiene respuesta, deberá utilizarse los métodos de consultas previstos 

# WebService de Negocio 

## **Dirección URL** 

Este servicio se llama en entorno de homologación desde: <u>https://fwshomo.arca.gov.ar/wsremazucar/RemAzucarService</u> 

Para visualizar el WSDL en entorno de homologación: <u>https://fwshomo.arca.gov.ar/wsremazucar/RemAzucarService?wsdl</u> 

Este servicio se llama en entorno de producción desde: <u>https://serviciosjava.arca.gob.ar/wsremazucar/RemAzucarService</u> 

Nota: el URL precedente es al cual se conectará la aplicación cliente, no es una URL para ser ingresado en un navegador Web. 

## **Sitio de consulta y canal de atención** 

10 

Para consultas acerca de la arquitectura de Web Services, autenticación y autorización dirigirse a <u>http://www.arca.gob.ar/ws</u> 

11 

Las consultas sobre aspectos técnicos del WS deberán ser remitidas a la cuenta <u>sri@arca.gob.ar.</u> Para su mejor tratamiento, se solicita detallar en el asunto la denominación del WS y ambiente de que se trate (Producción y Homologación), como así también adjuntar request y response. Para consultas propias del negocio o normativas, contactarse mediante el sitio: <u>https://serviciosweb.arca.gob.ar/consultas</u> 

## **Errores Generales** 

|Código de Error|Validación<br>i|Aplica a|
|---|---|---|
|3070|Operación no permitida|VIOLACION DE ACCESO A<br>OPERACIÓN|
|500|Error [nro. ticket]: si el<br>problema persiste<br>consulte con el<br>administrador o<br>reintente más tarde|Error general en la<br>aplicación|



## **Autenticación** 

Para utilizar cualquiera de los métodos disponibles en el presente WS se deberá remitir la información obtenida del WS de Autenticación y Autorización (WSAA) resultante del proceso de autenticación, mediante el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“http://ar.gob.arca.wsremazucar/RemAzucarService/”> <soapenv:Header/> <soapenv:Body> <...Request> <authRequest> <token>string</token> <sign>string</sign> <cuitRepresentada>long</cuitRepresentada> </authRequest> . . . </...Request> 

<authRequest> es del tipo AuthRequestType. Contiene la información referente a la autenticación 

|Campo / Grupo|Descripción|Obligatorio|Tipo|Longitud|
|---|---|---|---|---|
|token|Token devuelto||String||
||por el WSAA||||



12 

|Sign|Signature|String|
|---|---|---|
||devuelta por el||
||WSAA||



13 

|cuitRepresentada|CUIT de la|Long|11|
|---|---|---|---|
||Contribuyente<br>representada o<br>emisora|||



Se validará en todos los casos que la CUIT solicitante se encuentre entre sus representados. El Token y el Sign remitidos deberán ser válidos y no estar vencidos. 

De no superarse algunas de las situaciones descriptas anteriormente retornará un error del tipo excepcional. 

Recordar que para poder consumir el WSAA es necesario obtener un certificado digital desde clave fiscal, y asociarlo al ws “Web Service de Azucar”. 

Al momento de solicitar un Ticket de Acceso por medio del WSAA tener en cuenta que debe enviar el tag service con el valor "wsremazucar". 

Para más información deberá redirigirse a los manuales <u>www.arca.gob.ar/ws.</u> 

## **Operaciones** 

## **Operaciones a realizar según la RG de aplicación.** 

##### Se aplican los siguientes métodos: 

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

- Consultar Tipos de estados <mark>(consultarTiposEstado)</mark> 

- Convalidar Emisiór (convalidarEmision) 

- Consultar Unidades de medida (consultarUnidadesMedida) 

- Consultar remitos Rol emisor (consultarRemitosEmisor) 

- Consultar remitos Rol titular (consultarRemitosTitular) 

- Consultar Remitos Rol Receptor (consultarRemitosReceptor) 

- Consultar Tipos de Contingencia <mark>(consultarTiposContingencia)</mark> 

- Consultar Tipos de Titular(consultarTipostitular) 

- Consultar Estados Remito (consultarEstadosRemito) 

- Corregir Convalidacion Rol Emisor (corregirConvalidacionEmisor) 

- dummy (dummy) 

14 

## **generarRemito** 

Mediante este método se podrán informar los datos necesarios para la generación de un remito nuevo. Pueden producirse las siguientes situaciones: 

   - Supera todas las validaciones, se genera el remito según los datos informados. Si el Emisor no es el Titular de la Mercadería el remito quedará Pendiente de Autorizar por el Titular. Si el Emisor es el Titular y la mercadería se remite desde un depósito de un tercero el remito quedará Pendiente de Autorizar. Si el Emisor es Titular de laMercadería y se remite desde un depósito propio el remito será Emitido. 

   - No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la generación. 

- **_1.1.1.1.1_** Mensaje de Solicitud 

##### **Esquema** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0015-06.png)


##### **Donde:** 

<generarRemitoRequest> es del tipo <GenerarRemitoRequestType> 

15 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0016-00.png)


Contiene la información de autenticación y datos para la generación del Remito **.** 

|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|authRequest|Contiene información referida a la<br>autenticación|**S**|AuthRequestType|**--**|
|idReqCliente|Número que utiliza el cliente para identificar de<br>manera única el pedido de generación del remito,<br>el mismo debe ser único por Punto de Emisión. Su<br>principal uso es evitar la<br>generación repetida ante un envío por error del<br>mismo comprobante.|**S**|IdReqSimpleType|**--**|
|remito|Contiene los datos necesarios para iniciar la<br>generación del Remito|**S**|RemitoBaseType|**--**|



##### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> 

<soapenv:Body> 

16 

<!--Optional:--> <numeroMaquila>?</numeroMaquila> <!--Optional:--> <cuitProductorContrato>?</cuitProductorContrato> <!--Optional:--> <cuitAutorizadoRetirar>?</cuitAutorizadoRetirar> <receptor> <cuitPaisReceptor>?</cuitPaisReceptor> <!--You have a CHOICE of the next 2 items at this level--> <receptorNacional> <cuitReceptor>?</cuitReceptor> <codDomReceptor>?</codDomReceptor> </receptorNacional> <receptorExtranjero> <denominacionReceptor>?</denominacionReceptor> <domicilioReceptor>?</domicilioReceptor> <cuitDespachante>?</cuitDespachante> <codigoAduana>?</codigoAduana> </receptorExtranjero> </receptor> <fechaInicioViaje>?</fechaInicioViaje> <kmDistancia>?</kmDistancia> <transporte> <codPaisTransportista>?</codPaisTransportista> <!--You have a CHOICE of the next 2 items at this level--> <transporteNacional> <!--Optional:--> <cuitTransportista>?</cuitTransportista> <!--Optional:--> <cuitConductor>?</cuitConductor> </transporteNacional> <transporteExtranjero> <!--Optional:--> <denomTransportista>?</denomTransportista> <!--Optional:--> <idImpositivo>?</idImpositivo> <!--Optional:--> <cedulaConductor>?</cedulaConductor> <!--Optional:--> <nombreConductor>?</nombreConductor> <!--Optional:--> <apellidoConductor>?</apellidoConductor> </transporteExtranjero> <dominioVehiculo>?</dominioVehiculo> <!--Optional:--> <dominioAcoplado>?</dominioAcoplado> </transporte> <arrayMercaderias> <!--1 or more repetitions:--> <mercaderia> <!--Optional:--> <orden>?</orden> <anioZafra>?</anioZafra> <cantidad>?</cantidad> <tipoProducto>?</tipoProducto> <unidadMedida>?</unidadMedida> <tipoEmbalaje>?</tipoEmbalaje> </mercaderia> </arrayMercaderias> </remito> 

</rem:generarRemitoRequest> 

</soapenv:Body> </soapenv:Envelope> 

17 

**_1.1.1.1.2_** 

##### Mensaje de Respuesta 

18 

##### **Esquema** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0019-01.png)


<generarRemitoResponse> es del tipo <GenerarRemitoResponseType> que contiene el elemento generarRemitoReturn del tipo RemitoReturnType 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|generarRemitoReturn|Resultado de la solicitud|S|RemitoReturnType|**--**|



##### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoResponse> <generarRemitoReturn> <resultado>?</resultado> <!--Optional:--> <remitoDatosAutorizacion> <!--Optional:--> <codigoRemito>?</codigoRemito> <!--Optional:--> <nroComprobante>?</nroComprobante> <idTipoComprobante>?</idTipoComprobante> <!--Optional:--> <codigoAutorizacion>?</codigoAutorizacion> <!--Optional:--> <fechaEmision>?</fechaEmision> <fechaVencimiento>?</fechaVencimiento> <estado>?</estado> </remitoDatosAutorizacion> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> 

19 

##### **_1.1.1.1.3_ Validaciones** 

|||Request||
|---|---|---|---|
|Campo / concepto|Código<br>de Error|Validación|No es superada|
|Mercadería|7100|La unidad de medida debe ser Kg|Rechaza|
|Mercadería|7101|La unidad de medida debe ser Lt|Rechaza|
|Mercadería|7102|El año no puede ser posterior al actual, ni<br>anterior a 10 años|Rechaza|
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
|CUIT AUTORIZADO<br>(tipo titular =<br>productor)|7001|Registra problemas con el domicilio fiscal|Rechaza|
|CUIT AUTORIZADO|7013|La CUIT ingresada no posee declarado|Rechaza|



20 

|(tipo titular =<br>productor)||domicilio fiscal electrónico||
|---|---|---|---|
|CUIT PAIS DESTINO|7015|Valor informado inválido|Rechaza|
|CUIT RECEPTOR|7000|La CUIT ingresada está limitada|Rechaza|
|CUIT RECEPTOR|7001|Registra problemas con el domicilio fiscal|Rechaza|
|CUIT RECEPTOR|7005|El receptor tiene remitos electrónicos<br>emitidos con su CUIT, pendientes de<br>aceptación|Rechaza|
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



21 

|ID. REQUEST|151|El ID de request [id. Request] ya existe para<br>el punto de emisión [nro. punto emisión]|Rechaza|
|---|---|---|---|
|FECHA INICIO DE<br>VIAJE|140|La fecha de inicio del viaje no puede ser<br>anterior a hoy|Rechaza|
|FECHA INICIO DE<br>VIAJE|141|La fecha de inicio del viaje no puede ser<br>posterior a la fecha de entrega|Rechaza|
|EMISIÓN DEL<br>REMITO|120|Se encuentra otra transacción activa<br>operando sobre los datos informados|Rechaza|
|EMISIÓN DEL<br>REMITO|130|La fecha del comprobante no se<br>corresponde con la del próximo a autorizar|Rechaza|
|CÓDIGO DE<br>ADUANA|7015|Valor informado inválido|Rechaza|



## **emitirRemito** 

### Mediante este método se podrán emitir Remitos que se encuentren en estado Pendiente de Emitir. 

### Al momento de emitir se pueden actualizar los datos del viaje: Cuit del Transportista, Cuit del Conductor, datos del vehículo, fecha de inicio de viaje y cantidad de km. de distancia. 

### Pueden producirse las siguientes situaciones: 

   - Supera todas las validaciones, se emite el Remito solicitado. 

   - No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la emisión. 

- **_1.1.1.1.4_ Mensaje de Solicitud** 

### Esquema 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0022-09.png)


22 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0023-00.png)


### Donde: 

**<emitirRemitoRequest>** es del tipo **EmitirRemitoRequestType.** Contiene los datos necesarios para la emisión del remito. 

|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|emitirRemito|Codigo de remito generado por ARCA,<br>que se quiere emitir|S|EmitirRemitoType|



##### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:emitirRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <emitirRemito> <codigoRemito>?</codigoRemito> <!--Optional:--> <conductor> <!--You have a CHOICE of the next 2 items at this level--> <conductorNacional> <!--Optional:--> <cuitConductor>?</cuitConductor> </conductorNacional> <conductorExtranjero> <!--Optional:--> <cedulaConductor>?</cedulaConductor> <!--Optional:--> <nombreConductor>?</nombreConductor> <!--Optional:--> <apellidoConductor>?</apellidoConductor> </conductorExtranjero> 

23 

<!--Optional:--> <dominioAcoplado>?</dominioAcoplado> <!--Optional:--> <fechaInicioViaje>?</fechaInicioViaje> </emitirRemito> </rem:emitirRemitoRequest> </soapenv:Body> 

##### **_1.1.1.1.5_ Mensaje de Respuesta** 

## Esquema 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0024-03.png)


<emitirRemitoResponse> es del tipo <emitirRemitoResponseType> que contiene el elemento emitirRemitoReturn del tipo RemitoReturnType 

##### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:emitirRemitoResponse> <emitirRemitoReturn> <resultado>?</resultado> <!--Optional:--> <remitoDatosAutorizacion> <!--Optional:--> <codigoRemito>?</codigoRemito> <!--Optional:--> <nroComprobante>?</nroComprobante> <idTipoComprobante>?</idTipoComprobante> <!--Optional:--> <codigoAutorizacion>?</codigoAutorizacion> <!--Optional:--> <fechaEmision>?</fechaEmision> <fechaVencimiento>?</fechaVencimiento> <estado>?</estado> </remitoDatosAutorizacion> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> 

24 

</codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </emitirRemitoReturn> </rem:emitirRemitoResponse> 

##### **_1.1.1.1.6_ Validaciones** 

|||Request||
|---|---|---|---|
|Campo / concepto|Código<br>de Error|Validación|No es superada|
|FECHA INICIO DE<br>VIAJE|140|La fecha de inicio del viaje no puede ser<br>anterior a hoy|Rechaza|
|FECHA INICIO DE<br>VIAJE|141|La fecha de inicio del viaje no puede ser<br>posterior a la fecha de entrega|Rechaza|
|EMISIÓN DEL<br>REMITO|120|Se encuentra otra transacción activa<br>operando sobre los datos informados|Rechaza|
|EMISIÓN DEL<br>REMITO|130|La fecha del comprobante no se<br>corresponde con la del próximo a autorizar|Rechaza|
|CUIT CHOFER<br>(mercado interno)|7000|La CUIT ingresada está limitada|Rechaza|



## **autorizarRemitoTitular** 

Mediante este método se puede Autorizar/Denegar la emisión de un remito que haya sido generado y se encuentre en estado “Pendiente de Autorizar por el Titular” (el dueño de la mercadería) o en estado “Pendiente de Autorizar por el Depositario” (quien tiene la mercadería en su depósito y no es quien emite el remito). 

25 

Si el remito es Autorizado, queda Pendiente de Emisión por parte del Emisor del remito. De lo contrario quedará en estado Denegado, y ya no podrá ser modificado. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, Si el estado informado indica autorizar queda pendiente de <u>emitir.</u> Si el estado informado indica denegar, el remito queda en ese estado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la autorización. 

##### **_1.1.1.1.7_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0026-05.png)


Donde: 

##### <autorizarRemitoTitularRequest> es del tipo AutorizarRemitoTitularRequestType 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0026-08.png)


Campo Descripción Obl Tipo Long authRequest Contiene información referida a S <u>AuthRequestType</u> -- la autenticación autorizarRemitoTitula r Contiene los datos necesarios S <u>AutorizarRemitoTitularType</u> -- para iniciar la autorizacion del Remito 

##### Request Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoTitularRequest> <authRequest> <token>?</token> 

26 

<cuitRepresentada>?</cuitRepresentada> 

</authRequest> <autorizarRemitoTitular> <codigoRemito>?</codigoRemito> <autorizar>?</autorizar> </autorizarRemitoTitular> </rem:autorizarRemitoTitularRequest> </soapenv:Body> 

##### **_1.1.1.1.8_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0027-03.png)


<autorizarRemitoTitularResponse> es del tipo <AutorizarRemitoTitularResponseType> que contiene el elemento autorizarRemitoReturn del tipo AutorizarRemitoReturnType 

Campo Descripción Obl Tipo Long ResultadoSimpleType Contiene información S <u>ResultadoSimpleType</u> -- resultante de la llamada autorizarRemitoTitula r Contiene los datos necesarios S <u>AutorizarRemitoTitularType</u> -- para iniciar la autorizacion del Remito 

##### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoTitularResponse> <autorizarRemitoReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> 

27 

</arrayErroresFormato> </autorizarRemitoReturn> </rem:autorizarRemitoTitularResponse> </soapenv:Body> 

##### **_1.1.1.1.9_ Validaciones** 

## **confirmarRecepcionMercaderia** 

Mediante este método el Receptor debe registrar la recepción del remito, indicando uno de tres posibles estados de recepción: 

<u>Importante:</u> La recepción se podrá realizar para los remitos que se encuentren emitidos. 

- aceptación de la totalidad de la mercadería del remito 

- aceptación de la mercadería en forma parcial 

- no aceptación (rechazo) 

Si se aceptan o se rechazan todos los ítems del remito, no es necesario enviar el array con 

el detalle de los ítems. 

Solamente cuando se realice una aceptación parcial del remito, se debe enviar la totalidad de los ítems con el detalle de las cantidades de mercadería aceptada. (Si de algún ítem no se recibe nada de lo remitido, las cantidad debe informarse en cero para ese ítem) 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se registra la recepción y el remito queda en el estado indicado de Aceptación Total, Parcial o No Aceptado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la actualización, el remito sigue en estado emitido con la recepción pendiente de ser registrada. 

##### **_1.1.1.1.10_ Mensaje de Solicitud** 

28 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0029-00.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0029-01.png)


Donde: 

##### **<Request>** es del tipo **RequestType** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la autenticación|S|AuthRequestType|
|codigoRemito|Codigo de remito|S|Long|
|arrayMercaderiaRecibida|Mercaderia Recibida|N|MercaderiaOrdenCantidadTyp<br>e|
|aceptaRecepcion|Indicador si acepta recepción|S|SiNoSimpleType|
|Observación|Observación|N|Texto250SimpleType|



##### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> <soapenv:Body> <rem:confirmarRecepcionMercaderiaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codigoRemito>?</codigoRemito> <!--Zero or more repetitions:--> <arrayMercaderiaRecibida> 

29 

- </arrayMercaderiaRecibida> <aceptaRecepcion>?</aceptaRecepcion> <!--Optional:--> <observacion>?</observacion> 

- </rem:confirmarRecepcionMercaderiaRequest> 

- </soapenv:Body> 

##### **_1.1.1.1.11_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0030-02.png)


|Campo|Descripción|Obl|Tipo|Long|
|---|---|---|---|---|
|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S|ResultadoSimpleType|--|
|arrayErrores|Contiene los Errores y<br>su descripción|S|ArrayCodigoDescripcionStringType|--|
|arrayErroresFormat<br>o|Contiene errores de<br>Formato|S|ArrayCodigosDescripcionesStringType|--|



##### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:confirmarExportacionMercaderiaResponse> <confirmarRecepcionMercaderiaReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </confirmarRecepcionMercaderiaReturn> 

30 

### **_1.1.1.1.12_** Validaciones 

|||**Request**||
|---|---|---|---|
|**Campo / concepto **|**Código**<br>**de Error**|**Validación**|**No es superada**|
|ACEPTACIÓN DE<br>RECEPCIÓN:<br>mercadería no<br>informada|1000|Debe informar este valor|Rechaza|
|ACEPTACIÓN DE<br>RECEPCIÓN: remito<br>sin existencias<br>(contingencia con<br>pérdida de<br>mercadería)|7106|No existe mercadería para recibir|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>INFORMADA|7107|El valor debe ser mayor a 0|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>INFORMADA|7108|El valor no debe superar [cantidad emitida]|Rechaza|
|MERCADERIA -><br>ORDEN|7015|Valor informado inválido|Rechaza|
|MERCADERIA -><br>ORDEN|7022|Valor informado repetido|Rechaza|



## **modificarConductor** 

Este método permite la modificación de los datos relacionados al viaje por cambios imprevistos en el transportista, conductor o vehículo, que pueden presentarse tras la emisión del remito. Esta modificación podrá realizarse dentro de las 24hs desde la emisión del remito siempre que el mismo no haya sido ya recepcionado. 

##### **_1.1.1.1.13_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0031-05.png)


31 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0032-00.png)


Donde: 

**<Request>** es del tipo **RequestType** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|modificarConducto<br>r|Datos a modificar del conductor|S|modificarConductorType|



##### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:modificarConductorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <modificarConductor> <codRemito>?</codRemito> <conductor> <!--You have a CHOICE of the next 2 items at this level--> <conductorNacional> <!--Optional:--> <cuitConductor>?</cuitConductor> </conductorNacional> <conductorExtranjero> <!--Optional:--> <cedulaConductor>?</cedulaConductor> <!--Optional:--> <nombreConductor>?</nombreConductor> <!--Optional:--> <apellidoConductor>?</apellidoConductor> </conductorExtranjero> </conductor> <!--Optional:--> <dominioVehiculo>?</dominioVehiculo> 

32 

</soapenv:Body> 

</soapenv:Envelope> 

##### **_1.1.1.1.14_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0033-03.png)


|Campo|Descripción|Obl|Tipo|Long|
|---|---|---|---|---|
|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S|ResultadoSimpleType|--|
|arrayObservaciones|Observaciones|S|ArrayCodigoDescripcionesType||
|arrayErrores|Contiene los Errores y<br>su descripción|S|ArrayCodigoDescripcionesType|--|
|arrayErroresFormat<br>o|Contiene errores de<br>Formato|S|ArrayCodigosDescripcionesStringType|--|



##### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:modificarConductorResponse> <modificarConductorReturn> <resultado>?</resultado> <!--Optional:--> <arrayObservaciones> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayObservaciones> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> 

33 

</modificarConductorReturn> </rem:modificarConductorResponse> </soapenv:Body> 

</soapenv:Envelope> 

|**_1.1.1.1.15_**<br>Valid|aciones|||
|---|---|---|---|
|**Campo / concepto **|**Código**<br>**de Error**|**Validación**|**No es superada**|
|CUIT CHOFER<br>(mercado interno)|7000|La CUIT ingresada está limitada|Rechaza|
|EL CONTRIBUYENTE|7023|Debe informar algún dato del chofer,|Rechaza|
|NO INGRESA DATOS||vehículo o acoplado||



## **informarContingencia** 

Este método permite reportar un contingencia que impide el envio de la mercadería y realiza la anulación del remito. 

**_1.1.1.1.16_ Mensaje de Solicitud** Donde: 

<Request> es del tipo RequestType 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0034-07.png)


<!-- Start of picture text -->
Campo / Descripción Oblig Tipo<br>Grupo<br><!-- End of picture text -->

34 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|informarContigencia|Datos de la contingencia sucedida|S|informarContingenciaType|



##### **Request Completo** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0035-02.png)


<!-- Start of picture text -->
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"><br><soapenv:Header/><br><soapenv:Body><br><rem:informarContingenciaRequest><br><authRequest><br><token>?</token><br><sign>?</sign><br><cuitRepresentada>?</cuitRepresentada><br></authRequest><br><informarContingencia><br><codigoRemito>?</codigoRemito><br><tipoContingencia>?</tipoContingencia><br><!--Zero or more repetitions:--><br><arrayMercaderiaPerdida><br><orden>?</orden><br><cantidad>?</cantidad><br></arrayMercaderiaPerdida><br><observaciones>?</observaciones><br></informarContingencia><br><!-- End of picture text -->

##### **_1.1.1.1.17_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0035-04.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0035-05.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>Resultado Contiene S ResultadoSimpleType --<br>información<br>resultante de la<br>llamada<br>arrayErrores Contiene los Errores y S ArrayCodigoDescripcionesType --<br>su descripción<br>arrayErroresFormat Contiene errores de S ArrayCodigosDescripcionesStringType --<br>o Formato<br><!-- End of picture text -->

35 

##### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:informarContingenciaResponse> <informarContingenciaReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> < < <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </informarContingenciaReturn> 

##### **_1.1.1.1.18_ Validaciones** 

|Request|
|---|
|Validación|



36 

## **consultarRemito** 

Este método permite obtener los datos de un remito generado. La consultase p por una de las tres maneras siguientes: 

##### ede realizar 

- Por el código informado por ARCA al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

- Por los datos del comprobante emitido: cuit del emisor, tipo de comprobante, punto de emisión y número de comprobante 

##### **_1.1.1.1.19_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0037-07.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0037-08.png)


### Donde: 

<Request> es del tipo RequestType 

|Campo /<br>Grupo|Descripción|Oblig|Tipo|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



##### Request Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

37 

- <soapenv:Header/> <soapenv:Body> <rem:consultarRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> 

- </authRequest> <!--Optional:--> <codRemito>?</codRemito> <!--Optional:--> <idReqCliente>?</idReqCliente> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <puntoEmision>?</puntoEmision> <!--Optional:--> <nroComprobante>?</nroComprobante> <!--Optional:--> <cuitEmisor>?</cuitEmisor> 

##### **_1.1.1.1.20_ Mensaje de Respuesta** 

|Campo|Descripción|Obl|Tipo|Long|
|---|---|---|---|---|
|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S|ResultadoSimpleType|--|
|Remito|Información de<br>remitos encontrados|N|||
|arrayErrores|Contiene los Errores y<br>su descripción|S|ArrayCodigoDescripcionesType|--|
|arrayErroresFormat<br>o|Contiene errores de<br>Formato|S|ArrayCodigosDescripcionesStringType|--|



##### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> <soapenv:Body> <rem:consultarRemitoResponse> <consultarRemitoReturn> <resultado>?</resultado> 

38 

<remito> <codRemito>?</codRemito> <!--Optional:--> <idRequest>?</idRequest> <estado>?</estado> <cuitEmisor>?</cuitEmisor> <puntoEmision>?</puntoEmision> <!--Optional:--> <cuitTitularMercaderia>?</cuitTitularMercaderia> <tipoTitularMercaderia>?</tipoTitularMercaderia> <!--Optional:--> <cuitProductorContrato>?</cuitProductorContrato> <!--Optional:--> <cuitAutorizadoRetirar>?</cuitAutorizadoRetirar> <!--Optional:--> <numeroMaquila>?</numeroMaquila> <receptor> <cuitPaisReceptor>?</cuitPaisReceptor> <!--You have a CHOICE of the next 2 items at this level--> <receptorNacional> <cuitReceptor>?</cuitReceptor> <codDomReceptor>?</codDomReceptor> </receptorNacional> <receptorExtranjero> <denominacionReceptor>?</denominacionReceptor> <domicilioReceptor>?</domicilioReceptor> <cuitDespachante>?</cuitDespachante> <codigoAduana>?</codigoAduana> </receptorExtranjero> </receptor> <fechaInicioViaje>?</fechaInicioViaje> <kmDistancia>?</kmDistancia> <transporte> <codPaisTransportista>?</codPaisTransportista> <!--You have a CHOICE of the next 2 items at this level--> <transporteNacional> <!--Optional:--> <cuitTransportista>?</cuitTransportista> <!--Optional:--> <cuitConductor>?</cuitConductor> </transporteNacional> <transporteExtranjero> <!--Optional:--> <denomTransportista>?</denomTransportista> <!--Optional:--> <idImpositivo>?</idImpositivo> <!--Optional:--> <cedulaConductor>?</cedulaConductor> <!--Optional:--> <nombreConductor>?</nombreConductor> <!--Optional:--> <apellidoConductor>?</apellidoConductor> </transporteExtranjero> <dominioVehiculo>?</dominioVehiculo> <!--Optional:--> <dominioAcoplado>?</dominioAcoplado> </transporte> <arrayMercaderias> <!--1 or more repetitions:--> <mercaderia> <!--Optional:--> <orden>?</orden> <anioZafra>?</anioZafra> 

39 

<cantidadEnviada>?</cantidadEnviada> <!--Optional:--> <cantidadRecibida>?</cantidadRecibida> <!--Optional:--> <cantidadPerdida>?</cantidadPerdida> 

40 

<tipoProducto>?</tipoProducto> <unidadMedida>?</unidadMedida> <tipoEmbalaje>?</tipoEmbalaje> </mercaderia> </arrayMercaderias> <!--Optional:--> <arrayContingencias> <!--1 or more repetitions:--> <contingencia> <tipoContingencia>?</tipoContingencia> <!--Zero or more repetitions:--> <arrayMercaderiaPerdida> <orden>?</orden> <cantidad>?</cantidad> </arrayMercaderiaPerdida> <observaciones>?</observaciones> </contingencia> </arrayContingencias> <!--Optional:--> <datosAutorizacion> <!--Optional:--> <nroComprobante>?</nroComprobante> <idTipoComprobante>?</idTipoComprobante> <!--Optional:--> <codigoAutorizacion>?</codigoAutorizacion> <!--Optional:--> <fechaEmision>?</fechaEmision> <fechaVencimiento>?</fechaVencimiento> </datosAutorizacion> </remito> <!--Optional:--> <arrayErrores> < < </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> 

##### **_1.1.1.1.21_ Validaciones** 

## **consultartiposComprobante** 

Este método permite obtener los códigos y la descripción para cada tipo de comprobante. 

**_1.1.1.1.22_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0041-05.png)


41 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0042-00.png)


### Donde: 

##### <ConsultarTiposComprobanteRequest> es del tipo ConsultarTiposComprobanteRequest RequestType 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



##### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposComprobanteRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposComprobanteRequest> </soapenv:Body> 

##### **_1.1.1.1.23_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0042-07.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0042-08.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>arrayTiposComprobante Contiene S ArrayCodigoDescripcionesType --<br>información<br>resultante de la<br>llamada<br><!-- End of picture text -->

42 

Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposComprobanteResponse> <consultarTiposComprobanteReturn> <!--Optional:--> <arrayTiposComprobante> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayTiposComprobante> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> < < 

</codigoDescripcionString> </arrayErroresFormato> 

##### **_1.1.1.1.24_ Validaciones** 

## **consultarTiposEmbalaj** **_e_** 

Este método permite obtener los códigos y la descripción para cada tipo de embalaje. 

##### **_1.1.1.1.25_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0043-07.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0043-08.png)


43 

### Donde: 

##### <ConsultarCodigoDescripcionRequest> es del tipo ConsultarCodigoDescripcionRequestType 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



##### **Request Completo** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0044-04.png)


<!-- Start of picture text -->
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"><br><soapenv:Header/><br><soapenv:Body><br><rem:consultarTiposEmbalajeRequest><br><authRequest><br><token>?</token><br><sign>?</sign><br><cuitRepresentada>?</cuitRepresentada><br></authRequest><br></rem:consultarTiposEmbalajeRequest><br></soapenv:Body><br><!-- End of picture text -->

##### **_1.1.1.1.26_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0044-06.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0044-07.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0044-08.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>arrayCodigoDescripcion Contiene S ArrayCodigoDescripcionesType --<br>información<br>resultante de la<br>llamada<br>arrayErroresFormato Contiene errores S ArrayCodigoDescripcionesType --<br>de Formato<br>arrayErrores Contiene los S ArrayCodigoDescripcionesType --<br>Errores y su<br>descripción<br><!-- End of picture text -->

##### Response Completo 

44 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEmbalajeResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> < < <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> 

##### **_1.1.1.1.27_ Validaciones** 

## **consultarCodigosDomicilio** 

Este método permite obtener los códigos para identificar los domicilios registrados ante esta Administración que posee la CUIT. 

##### **_1.1.1.1.28_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0045-05.png)


45 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0046-00.png)


Donde: 

##### <ConsultarCodigosDomicilioRequest> es del tipo ConsultarCodigosDomicilioRequestType 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|cuitTitularDomicili<br>o|Cuit del titular|S|CuitSimpleType|



##### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> <soapenv:Body> <rem:consultarCodigosDomicilioRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <cuitTitularDomicilio>?</cuitTitularDomicilio> </rem:consultarCodigosDomicilioRequest> 

##### **_1.1.1.1.29_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0046-08.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0046-09.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0046-10.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br><!-- End of picture text -->

46 

|arrayDomicilios|Contiene|S|ArrayCodigoDescripcionesType<br>**--**|
|---|---|---|---|
||información<br>resultante de la|||



47 

||llamada||
|---|---|---|
|arrayErrores|Contiene los|S<br>ArrayCodigoDescripcionesType<br>**--**|
||Errores y su<br>descripción||
|arrayErroresFormato|Contiene errores<br>de Formato|S<br>**--**<br>ArrayCodigoDescripcionesStringType|



##### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarCodigosDomicilioResponse> <consultarCodigosDomicilioReturn> <!--Optional:--> <arrayDomicilios> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayDomicilios> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> 

##### **_1.1.1.1.30_ Validaciones** 

48 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0049-00.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0049-01.png)


Donde: 

##### <Request> es del tipo RequestType 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



##### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPaisesRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarPaisesRequest> </soapenv:Body> 

##### **_1.1.1.1.32_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0049-08.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0049-09.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0049-10.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br><!-- End of picture text -->

49 

|arrayPaises|Contiene<br>información|N|ArrayPaisesType<br>**--**|
|---|---|---|---|
||resultante de la|||



50 

||llamada|||
|---|---|---|---|
|arrayErrores|Contiene los|N|ArrayCodigoDescripcionesType<br>**--**|
||Errores y su<br>descripción|||
|arrayErroresFormato|Contiene errores<br>de Formato|N|**--**<br>ArrayCodigoDescripcionesStringType|



##### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPaisesResponse> <consultarCodigosPaisReturn> <!--Optional:--> <arrayPaises> < < 

51 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0052-00.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0052-01.png)


### Donde: 

##### <consultarPuntosEmisionRequest> es del tipo ConsultarPuntosEmisionRequestType 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



##### **Request Completo** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0052-06.png)


<!-- Start of picture text -->
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"><br><soapenv:Header/><br><soapenv:Body><br><rem:consultarPuntosEmisionRequest><br><<br><!-- End of picture text -->


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0052-07.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0052-08.png)


52 

Contiene los 

N <u>ArrayCodigoDescripcionesType</u> 

arrayErrores 

53 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0054-00.png)


<!-- Start of picture text -->
Errores y su<br>descripción<br>arrayErroresFormato Contiene errores N ArrayCodigoDescripcionesStringType --<br>de Formato<br><!-- End of picture text -->

##### Response Completo 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0054-02.png)


<!-- Start of picture text -->
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"><br><soapenv:Header/><br><soapenv:Body><br><rem:consultarPuntosEmisionResponse><br><consultarPuntosEmisionReturn><br><!--Optional:--><br><arrayPuntosEmision><br><!--Zero or more repetitions:--><br><codigoDescripcion><br><codigo>?</codigo><br><descripcion>?</descripcion><br><<br><!-- End of picture text -->


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0054-03.png)


54 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0055-00.png)


### Donde: 

##### <consultarTiposEstadoRequest> es del tipo ConsultarTiposEstadoRequestType 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



##### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

- <soapenv:Header/> <soapenv:Body> 

<rem:consultarTiposEstadoRequest> 

< 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0055-09.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0055-10.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0055-11.png)


55 

##### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEstadoResponse> <!--Optional:--> <consultarTiposEstadoReturn> <!--Optional:--> <arrayTiposEstado> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayTiposEstado> <!--Optional:--> <arrayErrores> < < </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> 

##### **_1.1.1.1.39_ Validaciones** 

## **convalidarEmisor** 

Mediante este método el emisor puede convalidar remitos que se encuentren en estado Aceptado Parcialmente (ACP) y No aceptado (NAC). Tanto para el caso de Aceptado Parcialmente (ACP) como para el caso de No Aceptado (NAC), los remitos deberán ser convalidados por el emisor. Para el caso de que un remito sea No Convalidado (NCO), se podrá corregir su convalidación, con lo cual su estado posterior pasará a Convalidado (Ver Método: corregirConvalidacionEmisor). 

##### **_1.1.1.1.40_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0056-06.png)


56 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0057-00.png)


Donde: 

##### <Request> es del tipo RequestType 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthRequestType|
|convalidaRechazoRecepto<br>r|Datos para la<br>convalidación del rechazo<br>del receptor|S|ConvalidaRechazoReceptorType|



##### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> <soapenv:Body> <rem:convalidarEmisorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <convalidaRechazoReceptor> <codigoRemito>?</codigoRemito> <convalida>?</convalida> <!--Optional:--> <observaciones>?</observaciones> </convalidaRechazoReceptor> </rem:convalidarEmisorRequest> 

##### **_1.1.1.1.41_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0057-08.png)


57 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0058-00.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S|ResultadoSimpleType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesStringType|**--**|



##### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

- <soapenv:Header/> <soapenv:Body> <rem:convalidarEmisorResponse> <convalidarEmisorReturn> 

58 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0059-00.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0059-01.png)


### Donde: 

##### <consultartunidadesMedidaRequest> es del tipo ConsultartunidadesMedidaRequestType 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



##### **Request Completo** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0059-06.png)


<!-- Start of picture text -->
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"><br><soapenv:Header/><br><soapenv:Body><br><rem:consultarUnidadesMedidaRequest><br><authRequest><br><<br><<br><<br><!-- End of picture text -->


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0059-07.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0059-08.png)


59 

Contiene los 

<u>ArrayCodigoDescripcionesType</u> 

arrayErrores 

N <u>ArrayCodigoDescripcionesType</u> **--** 

60 

||Errores y su<br>descripción|||
|---|---|---|---|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType<br>**--**|



##### Response Completo 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0061-02.png)


<!-- Start of picture text -->
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"><br><soapenv:Header/><br><soapenv:Body><br><rem:consultarUnidadesMedidaResponse><br><codigoDescripcionReturn><br><!--Optional:--><br><arrayCodigoDescripcion><br><!--Zero or more repetitions:--><br><codigoDescripcion><br><codigo>?</codigo><br><descripcion>?</descripcion><br><<br><!-- End of picture text -->


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0061-03.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0061-04.png)


61 

### Donde: 

##### <consultarTiposMercaderiaRequest> es del tipo ConsultarTiposMercaderiaRequestType 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



##### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposMercaderiaRequest> 

< 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0062-06.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0062-07.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0062-08.png)


62 

## **consultarRemitosEmisor** 

Este método permite obtener los remitos generados en el rol de emisor de la CUIT autenticada. La consulta debe realizarse para un Punto de Emisión específico e indicar un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Además la consulta puede especificar opcionalmente los filtros siguientes: 

- Tipo de Comprobante: 997 y 998 (Exp) 

- Estado de un remito: devolverá los remitos actualmente en ese estado. 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n- ésima página repitiendo los mismos parámetros de búsqueda. 

De existir datos para los filtros especificados, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método consultarRemito. 

##### **_1.1.1.1.49_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0063-07.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0063-08.png)


Donde: 

<Request> es del tipo RequestType 

63 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Fechadesde|Fecha Desde|S|Date|
|Estado|Estado|S|String|
|cuitTitular|Cuit Del titular|S|CuitSimpleType|
|Cuitreceptor|Cuit del Receptor|S|CuitSimpleType|
|tipoComprobante|Tipo del comprobante|S|Short|
|Numeropagina|Numero de Pagina|S|short|



##### **Request Completo** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0064-02.png)


<!-- Start of picture text -->
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"><br><soapenv:Header/><br><soapenv:Body><br><rem:consultarRemitosEmisorRequest><br><authRequest><br><token>?</token><br><sign>?</sign><br><cuitRepresentada>?</cuitRepresentada><br></authRequest><br><fechaDesde>?</fechaDesde><br><fechaHasta>?</fechaHasta><br><!--Optional:--><br><estado>?</estado><br><!--Optional:--><br><cuitTitular>?</cuitTitular><br><!--Optional:--><br><cuitReceptor>?</cuitReceptor><br><!--Optional:--><br><tipoComprobante>?</tipoComprobante><br><!--Optional:--><br><numeroPagina>?</numeroPagina><br><!-- End of picture text -->


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0064-03.png)


<!-- Start of picture text -->
1.1.1.1.50 Mensaje de Respuesta<br>Campo Descripción<br><!-- End of picture text -->

64 

|Resultado|Resultado|S|ResultadoSimpleType|**--**|
|---|---|---|---|---|
|arrayCodigoDescripcion|Contiene<br>información<br>resultante de la<br>llamada|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|
|arrayRemitos|Remitos|N|ArrayItemsRemitoType|**--**|
|numeroPagina|Numero de<br>Pagina|S|Short|**--**|
|maxpaginas|Cantidad maxima<br>de paginas|S|Short|**--**|
|maxRegistros|Cantidad maxima<br>de registros|S|Long|**--**|



##### Response Completo 

- <soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" 

- xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposMercaderiaResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> 

   - <!--Zero or more repetitions:--> <codigoDescripcion> 

   - <codigo>?</codigo> <descripcion>?</descripcion> 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0065-05.png)


65 

|**concepto**|**de Error**|||
|---|---|---|---|
|Fecha desde|7017|Si informa fecha desde también debe<br>informar fecha hasta|Rechaza|
|Fecha desde|7018|La fecha desde debe ser menor o igual a la<br>fecha hasta|Rechaza|
|Fecha desde/hasta|7019|La fecha desde debe ser, como máximo, 31<br>días menor a la fecha hasta|Rechaza|
|Fecha desde/hasta|7020|La fecha desde y hasta deben pertenecer al<br>mismo año|Rechaza|
|Dependiente del<br>parametro|7021|No se han encontrado remitos que<br>coincidan con los parámetros de búsqueda|Rechaza|



## **consultarRemitosTitular** 

### E ste método permite obtener los datos de un remito generado por un titular. La consulta se puede realizar por una de las tres maneras siguientes: 

- Por el código informado por ARCA al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

- Por los datos del comprobante emitido: cuit del emisor, tipo de comprobante, punto de emisión y número de comprobante 

##### **_1_** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0066-07.png)


66 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0067-00.png)


Donde: 

|**<consultarRemito**|**sTitularRequest> **es del tipo **ConsultarRe**|**mitosTitularRequ**|**estType**|
|---|---|---|---|
|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Fechadesde|Fecha Desde|S|Date|
|Estado|Estado|S|String|
|cuitEmisor|Cuit Del emisor|S|CuitSimpleType|
|Cuitreceptor|Cuit del Receptor|S|CuitSimpleType|
|tipoComprobante|Tipo del comprobante|S|Short|
|Numeropagina|Numero de Pagina|S|short|



##### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosTitularRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <fechaDesde>?</fechaDesde> <fechaHasta>?</fechaHasta> <!--Optional:--> <estado>?</estado> <!--Optional:--> <cuitEmisor>?</cuitEmisor> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <numeroPagina>?</numeroPagina> 

67 

##### **_1.1.1.1.53_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0068-01.png)


|Campo|Descripción|Obl|Tipo|Long|
|---|---|---|---|---|
|resultado|Resultado|S|ResultadoSimpleType|--|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|--|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|--|
|arrayRemitos|Remitos|N|ArrayItemsRemitoType|--|
|numeroPagina|Numero de<br>Pagina|S|Short|--|
|maxpaginas|Cantidad maxima<br>de paginas|S|Short|--|
|maxRegistros|Cantidad maxima<br>de registros|S|Long|--|



##### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

- <soapenv:Header/> 

<soapenv:Body> <rem:consultarRemitosTitularResponse> <consultarRemitosTitularReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> 

68 

</codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayRemitos> <!--1 or more repetitions:--> <remito> <codigoRemito>?</codigoRemito> <estadoRemito>?</estadoRemito> <puntoEmision>?</puntoEmision> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <cuitTitularMercaderia>?</cuitTitularMercaderia> <idTipoComprobante>?</idTipoComprobante> </remito> </arrayRemitos> <numeroPagina>?</numeroPagina> <maxPaginas>?</maxPaginas> <maxRegistros>?</maxRegistros> </consultarRemitosTitularReturn> 

##### **_1.1.1.1.54_ Validaciones** 

|Campo / concepto|Código<br>de Error|Validación|No es superada|
|---|---|---|---|
|Fecha desde|7017|Si informa fecha desde también debe<br>informar fecha hasta|Rechaza|
|Fecha desde|7018|La fecha desde debe ser menor o igual a la<br>fecha hasta|Rechaza|
|Fecha desde/hasta|7019|La fecha desde debe ser, como máximo, 31<br>días menor a la fecha hasta|Rechaza|
|Fecha desde/hasta|7020|La fecha desde y hasta deben pertenecer al<br>mismo año|Rechaza|
|Dependiente del<br>parámetro|7021|No se han encontrado remitos que<br>coincidan con los parámetros de búsqueda|Rechaza|



## **consultarRemitosReceptor** 

Este método permite obtener los remitos generados donde la CUIT autenticada figura como Receptor del mismo. La consulta debe indicar el estado de la recepción por el cual se consulta: pendiente de registrar la recepción, aceptado totalmente, aceptado parcialmente o no aceptado. Además la consulta puede especificar opcionalmente los filtros siguientes: 

- Cuit Emisor: permite filtrar por la CUIT del ciudadano que figure como emisor delremito. 

- Rango de fechas: permite indicar un rango de fechas dentro de un mismo año calendario y como 

69 

máximo de 31 días de diferencia. Este dato sólo se toma para filtrar aquellos 

70 

   - remitos ya recibidos (aceptados o rechazados) considerando la fecha de recepción informada. 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n- ésima página repitiendo los mismos parámetros de búsqueda. 

De existir datos para los filtros especificados, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método consultarRemito. 

##### **_1.1.1.1.55_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0071-04.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0071-05.png)


### Donde: 

##### <Request> es del tipo RequestType 

|Campo /<br>Grupo|Descripción|Oblig|Tipo|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Fechadesde|Fecha Desde|S|Date|
|Fechahasta|Fecha Hasta|S|Date|
|Estado|Estado|S|EstadoRemReceptorSimpleTyp e|
|Cuitemisor|Cuit del emisor|S|CuitSimpleType|



71 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|tipoComprobante|Tipo del comprobante|S|Short|
|Numeropagina|Numero de Pagina|S|short|



##### **Request Completo** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0072-02.png)


<!-- Start of picture text -->
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"><br><soapenv:Header/><br><soapenv:Body><br><rem:consultarRemitosReceptorRequest><br><authRequest><br><token>?</token><br><sign>?</sign><br><cuitRepresentada>?</cuitRepresentada><br></authRequest><br><fechaDesde>?</fechaDesde><br><fechaHasta>?</fechaHasta><br><!--Optional:--><br><estado>?</estado><br><!--Optional:--><br><cuitEmisor>?</cuitEmisor><br><!--Optional:--><br><tipoComprobante>?</tipoComprobante><br><!--Optional:--><br><numeroPagina>?</numeroPagina><br></rem:consultarRemitosReceptorRequest><br><!-- End of picture text -->

##### **_1.1.1.1.56_ Mensaje de Respuesta** 

|Campo|Descripción|Obl|Tipo|Long|
|---|---|---|---|---|
|resultado|Resultado|S|ResultadoSimpleType|--|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|--|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|--|
|arrayRemitos|Remitos|N|ArrayItemsRemitoType|--|
|numeroPagina|Numero de|S|Short|--|



72 

||Pagina||||
|---|---|---|---|---|
|maxpaginas|Cantidad maxima<br>de paginas|S|Short|**--**|
|maxRegistros|Cantidad maxima<br>de registros|S|Long|**--**|



Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosReceptorResponse> <consultarRemitosReceptorReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayRemitos> <!--1 or more repetitions:--> <remito> <codigoRemito>?</codigoRemito> <estadoRemito>?</estadoRemito> <puntoEmision>?</puntoEmision> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <cuitTitularMercaderia>?</cuitTitularMercaderia> <idTipoComprobante>?</idTipoComprobante> </remito> </arrayRemitos> <numeroPagina>?</numeroPagina> <maxPaginas>?</maxPaginas> 

##### **_1.1.1.1.57_ Validaciones** 

|Campo / concepto|Código<br>de Error|Validación|No es superada|
|---|---|---|---|
|Fecha desde|7017|Si informa fecha desde también debe<br>informar fecha hasta|Rechaza|



73 

|Fecha desde|7018|La fecha desde debe ser menor o igual a la<br>fecha hasta|Rechaza|
|---|---|---|---|
|Fecha desde/hasta|7019|La fecha desde debe ser, como máximo, 31<br>días menor a la fecha hasta|Rechaza|
|Fecha desde/hasta|7020|La fecha desde y hasta deben pertenecer al<br>mismo año|Rechaza|
|Dependiente del<br>parametro|7021|No se han encontrado remitos que<br>coincidan con los parámetros de búsqueda|Rechaza|



## **consultarTiposContingencia** 

Este método permite obtener los códigos y la descripción para cada tipo de contingencia que puede reportar. 

##### **_1.1.1.1.58_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0074-04.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0074-05.png)


### Donde: 

##### <consultarTiposContingenciaRequest> es del tipo ConsultarTiposContingenciaRequestType 

|Campo /<br>Grupo|Descripción|Oblig|Tipo|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



##### Request Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> <soapenv:Body> <rem:consultarTiposContingenciaRequest> <authRequest> 

74 

<sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposContingenciaRequest> </soapenv:Body> 

##### **_1.1.1.1.59_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0075-02.png)


|Campo|Descripción|Obl|Tipo|Long|
|---|---|---|---|---|
|arrayCodigoDescripcion|Resultado|N|ArrayCodigoDescripcionesType|--|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|--|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|--|



##### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposContingenciaResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> 

75 

</codigoDescripcionReturn> </rem:consultarTiposContingenciaResponse> </soapenv:Body> </soapenv:Envelope> 

##### **_1.1.1.1.60_ Validaciones** 

## **consultarTiposTitular** 

Este método permite obtener los códigos y la descripción para cada tipo de de titular posible para operar. 

##### **_1.1.1.1.61_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0076-05.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0076-06.png)


### Donde: 

##### <Request> es del tipo RequestType 

|Campo /<br>Grupo|Descripción|Oblig|Tipo|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



##### Request Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposTitularRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </rem:consultarTiposTitularRequest> </soapenv:Body> 

76 

##### **_1.1.1.1.62_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0077-01.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0077-02.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>arrayCodigoDescripcion Resultado N ArrayCodigoDescripcionesType --<br>arrayErrores Contiene los N ArrayCodigoDescripcionesType --<br>Errores y su<br>descripción<br>arrayErroresFormato Contiene errores N ArrayCodigoDescripcionesType --<br>de Formato<br><!-- End of picture text -->

##### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposTitularResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> < < 

</arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> 

**_1.1.1.1.63_ Validaciones** 

77 

## **consultarEstadosRemito** 

Este método permite obtener los estados por los cuales pasó un remito generado. La consulta se puede realizar por una de las tres maneras siguientes: 

- Por el código informado por ARCA al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

- Por los datos del comprobante emitido: cuit del emisor, tipo de comprobante, punto de emisión y número de comprobante 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0078-05.png)


<!-- Start of picture text -->
1.1.1.1.64 Mensaje de Solicitud<br><!-- End of picture text -->


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0078-06.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0078-07.png)


Donde: 

##### <Request> es del tipo RequestType 

|Campo /|Descripción|Oblig|Tipo|
|---|---|---|---|
|Grupo||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|codRemito|Codigo de remito a consultar|S|long|



##### Request Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarEstadosRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codRemito>?</codRemito> </rem:consultarEstadosRemitoRequest> 

78 

##### **_1.1.1.1.65_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0079-01.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0079-02.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>arrayEstadosRemito Resultado S ArrayHistorialRemitoType --<br>arrayErrores Contiene los N ArrayCodigoDescripcionesType --<br>Errores y su<br>descripción<br>arrayErroresFormato Contiene errores N ArrayCodigoDescripcionesType --<br>de Formato<br><!-- End of picture text -->

##### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarEstadosRemitoResponse> <consultarEstadosRemitoReturn> <arrayEstadosRemito> <!--Zero or more repetitions:--> <historialAcciones> <fecha>?</fecha> <estado>?</estado> <activo>?</activo> </historialAcciones> </arrayEstadosRemito> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> < < < <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> 

**_1.1.1.1.66_ Validaciones** 

79 

## **corregirConvalidacionEmisor** 

##### **_1.1.1.1.67_ Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0080-02.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0080-03.png)


### Donde: 

##### <Request> es del tipo RequestType 

|Campo /|Descripción|Oblig|Tipo|
|---|---|---|---|
|Grupo||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Códigoremito|Codigo de remito a consultar|S|long|



##### Request Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:CorregirConvalidacionEmisorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codRemito>?</codRemito> </rem:CorregirConvalidacionEmisorRequest> 

##### **_1.1.1.1.68_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0080-10.png)


80 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0081-00.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Resultado|N|ResultadoSimpleType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|



Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:corregirConvalidacionEmisorResponse> <convalidarEmisorReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </convalidarEmisorReturn> 

##### **_1.1.1.1.69_ Validaciones** 

## **confirmarExportacionMercaderia** 

Método similar a recepción de mercadería que solo puede ser utilizado cuando el receptor no es del país. Dicha confirmación solo puede realizarla el emisor. 

##### **_1.1.1.1.70_ Mensaje de Solicitud** 

81 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0082-00.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0082-01.png)


Donde: 

##### **<confirmarRecepcionMercaderiaRequest>** es del tipo **ConfirmarRecepcionMercaderiaRequestType** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la autenticación|S|AuthRequestType|
|codRemito|Codigo de remito|S|Long|
|arraymercaderiaRecibid a|Array de mercadeira recibida|S|mercaderiaOrdenCantidadTyp<br>e|
|AceptaRecepcion|Indicador si acepto|S|SiNoSimpleType|
|Observación|Observación|S|Texto250SimpleType|



##### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> <soapenv:Body> <rem:confirmarExportacionMercaderiaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codigoRemito>?</codigoRemito> <!--Zero or more repetitions:--> 

82 

<orden>?</orden> 

<cantidad>?</cantidad> 

</arrayMercaderiaRecibida> <aceptaRecepcion>?</aceptaRecepcion> <!--Optional:--> <observacion>?</observacion> </rem:confirmarExportacionMercaderiaRequest> </soapenv:Body> 

##### **_1.1.1.1.71_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0083-04.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0083-05.png)


|Campo|Descripción|Obl|Tipo|Long|
|---|---|---|---|---|
|Resultado|Resultado|N|ResultadoSimpleType|--|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|--|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|--|



##### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:confirmarExportacionMercaderiaResponse> <confirmarRecepcionMercaderiaReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> 

83 

</rem:confirmarExportacionMercaderiaResponse> </soapenv:Body> 

</soapenv:Envelope> 

##### **_1.1.1.1.72_ Validaciones** 

|||Request||
|---|---|---|---|
|Campo / concepto|Código<br>de Error|Validación|No es superada|
|ACEPTACIÓN DE<br>RECEPCIÓN:<br>mercadería no<br>informada|1000|Debe informar este valor|Rechaza|
|ACEPTACIÓN DE<br>RECEPCIÓN: remito<br>sin existencias<br>(contingencia con<br>pérdida de<br>mercadería)|7106|No existe mercadería para recibir|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>INFORMADA|7107|El valor debe ser mayor a 0|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>INFORMADA|7108|El valor no debe superar [cantidad emitida]|Rechaza|
|MERCADERIA -><br>ORDEN|7015|Valor informado inválido|Rechaza|
|MERCADERIA -><br>ORDEN|7022|Valor informado repetido|Rechaza|



## **consultarAduanas** 

#### Permite consultar las aduanas registradas en esta administración federal. 

##### **_1.1.1.1.73_ Mensaje de Solicitud** 

84 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0085-00.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0085-01.png)


### Donde: 

##### **<Request>** es del tipo **RequestType** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



##### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarAduanasResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> < < < <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> 

85 

</codigoDescripcionReturn> </rem:consultarAduanasResponse> 

</soapenv:Body> </soapenv:Envelope> 

##### **_1.1.1.1.74_ Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0086-03.png)


|Campo|Descripción|Obl|Tipo|Long|
|---|---|---|---|---|
|arrayCodigoDescripcion|Resultado|N|ArrayCodigoDescripcionesType|--|
|arrayErrores|Contiene los Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|--|
|arrayErroresFormato|Contiene errores de<br>Formato|N|ArrayCodigoDescripcionesType|--|



##### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarAduanasResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> < < < <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> 

86 

</arrayErrores> </codigoDescripcionReturn> </rem:consultarAduanasResponse> </soapenv:Body> 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0087-01.png)


<!-- Start of picture text -->
1.1.1.1.75 Validaciones<br>Request<br>Campo / concepto Código Validación No es superada<br>de Error<br><!-- End of picture text -->

## **Dummy** 

Permite verificar el funcionamiento del presente WS. 

##### **_1.1.1.1.76_ Mensaje de Solicitud** 

### Esquema 

<soapenv:Envelope xmlns:soapenv= "http://schemas.xmlsoap.org/soap/envelope/"> 

- <soapenv:Header/> <soapenv:Body/> 

- </soapenv:Envelope> 

**_1.1.1.1.77_ Mensaje de Respuesta** 

### Retorna el resultado de la verificación de los elementos principales de infraestructura del servicio. 

### Esquema 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0087-11.png)



![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0087-12.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> 

87 

<tab:dummyResponse> 

<return> 

<appserver> **string** </appserver> <authserver> **string** </authserver> <dbserver> **string** </dbserver> </return> </tab:dummyResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

<dummyResponse> detalla el resultado de la validación, contiene los siguientes campos: 

### **<dummyResponse>** 

|**Campo/Grupo**|**Detalle**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|appserver|Servidor de<br>aplicaciones|S|string|
|authserver|Servidor de base de<br>datos|S|string|
|dbserver|Servidor de<br>autenticacion|S|string|



##### **_1.1.1.1.78_ Ejemplos** 

- <soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"> <soapenv:Header/> <soapenv:Body/> 

- </soapenv:Envelope> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

- <soapenv:Header/> <soapenv:Body> 

<ser:dummyResponse> 

- <appserver>OK</appserver> <authserver>OK</authserver> <dbserver>OK</dbserver> 

</ser:dummyResponse> 

</soapenv:Body> 

</soapenv:Envelope> 

88 

## **Definición de tipos de datos** 

## **_Simple Types_** 

|Type|Tipo de dato<br>primitivo|Restricción|
|---|---|---|
|AutorizacionSimpleType|string|A = aprueba el remito.<br>D = deniega el remito.|
|CuitSimpleType|long|Longitud 11.|
|EstadoRecepcionSimpleType|string|ACE = remito aceptado totalmente (se acepta toda<br>la mercadería remitida)<br>ACP = remito aceptado parcialmente (se acepta<br>parte de la mercadería remitida)<br>NAC = remito no aceptado (no se acepta nada de la<br>mercadería remitida)|
|EstadoRemitoSimpleType|string|Puede tomar valores de 3 caracteres. Se obtienen<br>con la consulta de Tipos Estado<br>Remito|
|IdReqSimpleType|long|Valor mínimo permitido 1<br>Valor máx permitido 999999999999999|
|CantidadSimpleType|decimal|Valor mínimo permitido 0<br>Valor máx permitido 999999.99<br>l|
|NumeroRemitoSimpleType|long|Puede tomar los valores comprendidos en e<br>intervalo desde 1 hasta 99999999|
|OrdenSimpleType|int|Valor mínimo permitido 1<br>Valor máx permitido 9999|
|PuntoEmisionSimpleType|short|Puede tomar los valores comprendidos en el<br>intervalo desde 1 hasta 99999|
|ResultadoSimpleType|string|A: Aprobado, O:<br>Observado, R:<br>Rechazado|
|RolAutorizadorSimpleType|string|Roles posibles para un autorizador<br>TIT = Titular<br>DEP = Depositario|
|Texto250SimpleType|string|Texto hasta 250 caracteres.|
|SiNoSimpleType|string|S: Si,|



## **Complex Type** 

## **AuthRequestType** 

##### Contiene la información referente a la autenticación 

|Campo / Grupo|Descripción|Obl|Tipo|Longitud|
|---|---|---|---|---|
|token|Token devuelto<br>por el WSAA|S|string|--|
|Sign|Signature<br>devuelta por el<br>WSAA|S|string|--|
|||||89|



cuitRepresentada 

CUIT del 

CuitSimpleType 

S 

11 

90 

|Contribuyente<br>representado|
|---|



## **_1_** 

## **_.1.2_ EmitirRemitoType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0091-03.png)


|Campo / Grupo|Descripción|Obl|Tipo|Longitud|
|---|---|---|---|---|
|codigoRemito||S|long|15|
|Conductor||N|String7simpleType|--|
|dominioVehiculo||N|String7simpleType|--|
|DominioAcoplado||N|String7simpleType|--|
|fechaInicioViaje||N|Date||



## **RemitoReturnType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0091-06.png)


|Campo / Grupo|Descripción|Obl|Tipo|
|---|---|---|---|
|Resultado||S|ResultadoSimpleType|
|remitoDatosAutorizacion||N|RemitoDatosAutorizacionType|
|arrayErrores||N|ArrayCodigoDescripcionesType|
|arrayerroresFormato||N|ArraycodigosDescripcionesStringType|



91 

## **RemitoBaseType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0092-01.png)


## **AutorizarRemitoTitularType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0092-03.png)


## **AutorizarRemitoType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0092-05.png)


## **ArrayCodigoDescripcionesType** 

92 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0093-00.png)


## **ArrayCodigoDescripcionStringType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0093-02.png)


## **<u>ArrayCodigosDescripcionesStringType</u>** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0093-04.png)


## **MercaderiaOrdenCantidadType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0093-06.png)


## **ArrayItemsRemitoType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0093-08.png)


## **ArrayHistorialRemitoType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0093-10.png)


93 

## **modificarConductorType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0094-01.png)


## **ConvalidaRechazoReceptorType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0094-03.png)


## **informarContingenciaType** 


![](images/remitoElecAzucar__Manual-Desarrollador-WSREMAZUCAR-v2.0.4.pdf-0094-05.png)


ModificarConductorType 

Anexo 

## **_1_** 

## **_.2_ Aclaraciones y Definiciones** 

- (1) No se especifica la longitud del atributo token y del atributo sign porque es variable y depende de la respuesta del WSAA. 

- (2) Formato para el tipo de dato date es: AAAA-MM-DD, sin uso horario. 

- (3) El separador de decimales es el punto “.” 

- (4) El método de redondeo a utilizar es Round Half Even. 

- (5) Error Absoluto y Error Relativo 

Error Absoluto eabs: Es la diferencia entre el valor medido (calculado) y el valor real Error Relativo erel : Es el cociente entre el valor error absoluto y el valor real. 

En ambos casos se tomará el valor absoluto, es decir el signo resultante de la operación no se considerará. 

## **_1.3_ Abreviaturas** 

- (1) WSDL: Web Services Description Language. 

- (2) WS: WebServices. 

94 

- (3) WSREMAZUCAR: Webservice para pera remitos de Azúcar 

95 

