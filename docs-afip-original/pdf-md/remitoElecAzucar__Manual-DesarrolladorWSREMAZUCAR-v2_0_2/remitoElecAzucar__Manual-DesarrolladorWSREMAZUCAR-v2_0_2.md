---
source_pdf: remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf
pages: 93
---

> **Fuente original:** [remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf](../../assets/pdf/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0001-00.png)


# **REMITO ELECTRÓNICO AZÚCAR Y DERIVADOS** 

**WEB SERVICE RemAzucarService Remito electrónico Retiro de Azúcar y Derivados** 

**Manual para el Desarrollador** 

**Versión 2.0.2** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0002-00.png)


## **Historial de Modificaciones** 

|**Versión**|**Fecha**|**Descripción**|
|---|---|---|
|1.0.0|25-04-2019|Versión Inicial del Documento|
|2.0.0|22-07-2019|Se elimina la autorización del receptor para la<br>emisión|
|2.0.1|23-07-2019|Revisión de datos|
|2.0.2|07-08-2019|Versión con numeración depáginas|



|1<br>Int|roducción...........................................................................................................................3|
|---|---|
|1.1|Objetivo............................................................................................................................3|
|1.1|.1<br>Funcionalidad........................................................................................................3|
|1.2|Estructura general del mensaje de Respuesta (response)........................................4|
|1.3|Tratamiento de errores..................................................................................................5|
|1.3.1|Tratamiento de errores excepcionales.....................................................................5|
|1.3.2|Tratamiento de errores por validaciones de formato............................................5|
|1.4|Tratamiento de errores por validaciones del negocio...............................................6|
|1.4.1|Tratamiento de validaciones del negocio.................................................................6|
|1.5|Tratamiento de eventos.................................................................................................7|
|1.6|Operatoria........................................................................................................................7<br>|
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




![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0002-04.png)


**2** 

|2.5.1.8<br>consultartiposComprobante.............................................................................34|
|---|
|2.5.1.9<br>consultarTiposEmbalaje.........................................36consultarCodigosDomicilio<br>38|
|2.5.1.10<br>consultarPaises...................................................................................................40|
|2.5.1.11<br>consultarPuntosEmision....................................................................................42<br><br>|
|2.5.1.12<br>consultarTiposEstado.........................................................................................43|
|2.5.1.13<br>convalidarEmisor................................................................................................45|
|2.5.1.14<br>consultarUnidadesMedida................................................................................47|
|2.5.1.15<br>consultarTiposMercaderia.................................................................................49|
|2.5.1.16<br>consultarRemitosEmisor....................................................................................50|
|2.5.1.17<br>consultarRemitosTitular.....................................................................................54|
|2.5.1.18<br>consultarRemitosReceptor................................................................................57<br>|
|2.5.1.19<br>consultarTiposContingencia..............................................................................60|
|2.5.1.20<br>consultarTiposTitular..........................................................................................62|
|2.5.1.21<br>consultarEstadosRemito....................................................................................64|
|2.5.1.22<br>corregirConvalidacionEmisor............................................................................66|
|2.5.1.23<br>confirmarExportacionMercaderia....................................................................68|
|2.5.1.24<br>consultarAduanas...............................................................................................71|
|2.5.1.25<br>Dummy.................................................................................................................73|
|3<br>Definición de tipos de datos..............................................................................................75|
|3.1<br>Simple Types............................................................................................................................75|
|3.2<br>Complex Type................................................................................................................75|
|3.2.1<br>AuthRequestType......................................................................................................75|
|3.2.3<br>RemitoReturnType.....................................................................................................76|
|3.2.4<br>RemitoBaseType........................................................................................................77|
|3.2.5<br>AutorizarRemitoTitularType.....................................................................................77|
|3.2.6<br>AutorizarRemitoType................................................................................................77|
|3.2.7<br>ArrayCodigoDescripcionesType...............................................................................77|
|3.2.8<br>ArrayCodigoDescripcionStringType.........................................................................78|
|3.2.9<br>ArrayCodigosDescripcionesStringType...................................................................78|
|3.2.10<br>MercaderiaOrdenCantidadType...........................................................................78|
|3.2.11<br>ArrayItemsRemitoType..........................................................................................78|
|3.2.12<br>ArrayHistorialRemitoType.....................................................................................78|
|3.2.13<br>modificarConductorType......................................................................................78|
|3.2.14<br>ConvalidaRechazoReceptorType..........................................................................79|
|3.2.15<br>informarContingenciaType...................................................................................79|



**3** 

## **Introducción** 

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

**4** 

<?xml version='1.0' encoding='UTF-8'?> <S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> **<S:Header> <info xmlns="https://ar.gob.afip.** wsremazucar/RemAzucarService **/"> <ambiente>Testing - vii</ambiente> <fecha>2017-06-22T17:49:06.970-03:00</fecha> </info> </S:Header>** </S:Body> . . . </S:Body> 

Ejemplo de mensaje de respuesta en el ambiente de Producción 

<?xml version='1.0' encoding='UTF-8'?> <S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> **<S:Header> <info xmlns="https://ar.gob.afip.** wsremazucar/RemAzucarService **/"> <ambiente>Produccion - bus</ambiente> <fecha>2017-06-22T17:49:06.970-03:00</fecha> </info> </S:Header>** </S:Body> . . . </S:Body> 

### **Tratamiento de errores** 

En este WS existen tres tipos de errores que hacen que se genere un rechazo a los requerimientos del cliente, los mismos son: Errores Excepcionales, Errores de Formato y Errores de Negocio. 

### **Tratamiento de errores excepcionales** 

Los errores excepcionales serán del tipo descriptivo y tendrán el siguiente tratamiento: 

<S:Envelope xmlns:S= "http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:Fault xmlns:ns2="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ns3="http://www.w3.org/2003/05/soap-envelope"> <faultcode>ns3: Receiver</faultcode> <faultstring>[wscommon_007] La firma no corresponde al token enviado.</faultstring> </ns2:Fault> </S:Body> donde: <mark><faultstring> es del tipo string</mark> 

###### Describe al error que se generó al procesar la solicitud. 

**5** 

Los errores excepcionales incluyen también errores de estructura (ej: tags sin cerrar, con nombres incorrectos o en orden incorrecto) y de tipos de datos. 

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

**6** 

### **Tratamiento de errores por validaciones del negocio.** 

El tratamiento de errores originados por validaciones del negocio, para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“http://ar.gob.afip.wsremazucar/RemAzucarService/”> <soapenv:Header/> <soapenv:Body> … <resultado> **string** </resultado> <errores> <codigoDescripcion> <codigo> **string** <codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </errores> … </soapenv:Body> 

###### Donde: 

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



**7** 

### **Tratamiento de eventos** 

Los eventos programados se informarán en respuesta a los diferentes métodos disponibles en el presente WS y tendrán el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“http://ar.gob.afip.wsremazucar/RemAzucarService/”> <soapenv:Header/> <soapenv:Body> … <evento> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </evento> … </soapenv:Body> donde: **Campo Descripción** codigo Código de error descripcion Descripción del error 

<eventos> es del tipo CodigoDescripcionType 

### **Operatoria** 

El Web Service para Remitos Electrónicos de Azucar permite administrar los comprobantes para el traslado automotor de Azúcar y subproductos derivados de la faena de bovinos y porcinos. Para poder generar remitos electrónicos se deberán declarar previamente los puntos de emisión correspondientes, a través del servicio denominado “Administración de Puntos de Venta y Domicilios”, en la opción “ABM Puntos de Venta/Emisión”. Los nuevos puntos de emisión se deberán dar de alta para el sistema “Remito Electrónico Webservices”y elegir un domicilio de entre los domicilios comerciales declarados en el “Sistema Registral”. 

Los depósitos a utilizar en la operatoria serán aquellos domicilios que se encuentren previamente declarados en el Sistema Registral como domicilio de tipo comercial. Los perfiles que intervienen en el Remito Electrónico Cárnico son: 

Emisor: Es quien confecciona y emite un remito. Es propietario (Titular) de la mercadería que se va a remitir (desde un depósito propio o de un tercero); ó bien es quien posee en un depósito propio la mercadería de un tercero que se va atrasladar. Titular: Es el propietario de la mercadería que se va a transportar. Puede ser que elemisor del remito sea también el titular de la mercadería. Solamente cuando el emisor no sea el titular, este último debe acceder al sistema para autorizar el remito que se va a emitir. Depositario: Es quien posee en depósito la mercadería que se va a remitir, pero no confecciona el remito, solamente autoriza el remito que un Emisor Titular confeccionó. Este rol va a existir cuando el Emisor Titular de la mercadería va a remitirla desde el depósito de un 

**8** 

tercero (que es el Depositario). Receptor: Es el destinatario de la mercadería. 

**9** 

Una vez emitido el remito, debe Registrar la recepción de la mercadería indicando la Aceptación Total, Parcial o el Rechazo de la mercadería del remito recibido. 

Se establecen distintos tipos de movimiento de mercadería: 

Envío Común: para el traslado de mercadería a un receptor determinado. Reparto: para el traslado de mercadería cuando no se posee un Receptor definido previamente. Este movimiento deberá completarse generando los movimientos de Redestino necesarios a fin de especificar el destino de la mercadería incluída en este remito de Reparto. 

Retiro en Planta: para el traslado de mercadería que el Receptor retira en el domicilio del Emisor. Redestino: movimiento que permite especificar el destino de la mercadería que haya sido rechazada por el receptor (en caso de que la misma no haya vuelto al emisor), y el destino de la mercadería incluída en un remito de Reparto. Es decir, que los redestinos estarán relacionados a remitos rechazados, aceptados parcialmente o remitos de reparto. 

### **Manejo transaccional** 

Si no se obtiene respuesta luego de la invocación de un método, puede haber ocurrido un error de comunicación (corte de conexión, timeout, etc.) De ser así puede ocurrir que el request no llegue a los servidores de AFIP o que llegue y se emita una respuesta pero la misma no llegue al cliente. Si se invoca a un método para solicitar la Generación de un Remito y no se obtiene respuesta, puede volver a enviar el mismo remito con el mismo <idReq> o puede utilizar los métodos de consulta de Remito para verificar si se ha Generado/Emitido. Si se invocan otros métodos que implican cambios de datos en el remito y no se obtiene respuesta, deberá utilizarse los métodos de consultas previstos 

## **WebService de Negocio** 

### **Dirección URL** 

Este servicio se llama en entorno de homologación desde: <u>https://fwshomo.afip.gov.ar/wsremazucar/RemAzucarService</u> 

Para visualizar el WSDL en entorno de homologación: <u>https://fwshomo.afip.gov.ar/wsremazucar/RemAzucarService?wsdl</u> 

Este servicio se llama en entorno de producción desde: <u>https://serviciosjava.afip.gob.ar/wsremazucar/RemAzucarService</u> 

**10** 

Nota: el URL precedente es al cual se conectará la aplicación cliente, no es una URL para ser ingresado en un navegador Web. 

**11** 

### **Sitio de consulta y canal de atención** 

Para consultas acerca de la arquitectura de Web Services, autenticación y autorización dirigirse a <u>http://www.afip.gob.ar/ws</u> 

Las consultas sobre aspectos técnicos del WS deberán ser remitidas a la cuenta <u>sri@afip.gob.ar. Para su</u> mejor tratamiento, se solicita detallar en el asunto la denominación del WS y ambiente de que se trate (Producción y Homologación), como así también adjuntar request y response. Para consultas propias del negocio o normativas, contactarse mediante el sitio: <u>https://serviciosweb.afip.gob.ar/consultas</u> 

### **Errores Generales** 

|Código de Error|Validación|Aplica a|
|---|---|---|
|3070|Operación no permitida|VIOLACION DE ACCESO A<br>OPERACIÓN|
|500|Error [nro. ticket]: si el<br>problema persiste<br>consulte con el<br>administrador o<br>reintente más tarde|Error general en la<br>aplicación|



### **Autenticación** 

Para utilizar cualquiera de los métodos disponibles en el presente WS se deberá remitir la información obtenida del WS de Autenticación y Autorización (WSAA) resultante del proceso de autenticación, mediante el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“http://ar.gob.afip.wsremazucar/RemAzucarService/”> <soapenv:Header/> <soapenv:Body> <...Request> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **long** </cuitRepresentada> </authRequest> . . . </...Request> </soapenv:Body> 

<authRequest> es del tipo AuthRequestType. Contiene la información referente a la autenticación 

**12** 

**Campo / Grupo Descripción Obligatorio Tipo Longitud** 

**13** 

|token|Token devuelto<br>por el WSAA|String||
|---|---|---|---|
|Sign|Signature<br>devuelta por el<br>WSAA|String||
|cuitRepresentada|CUIT de la<br>Contribuyente<br>representada o<br>emisora|Long|11|



Se validará en todos los casos que la CUIT solicitante se encuentre entre sus representados. El Token y el Sign remitidos deberán ser válidos y no estar vencidos. 

De no superarse algunas de las situaciones descriptas anteriormente retornará un error del tipo excepcional. 

Recordar que para poder consumir el WSAA es necesario obtener un certificado digital desde clave fiscal, y asociarlo al ws “Web Service de Azucar”. 

Al momento de solicitar un Ticket de Acceso por medio del WSAA tener en cuenta que debe enviar el tag service con el valor "wsremazucar". 

Para más información deberá redirigirse a los manuales <u>www.afip.gob.ar/ws.</u> 

### **Operaciones** 

### **Operaciones a realizar según la RG de aplicación.** 

Se aplican los siguientes métodos: 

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

**14** 

- dummy (dummy) 

**15** 

### **generarRemito** 

###### Mediante este método se podrán informar los datos necesarios para la generación de un remito nuevo. Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se genera el remito según los datos informados. Si el Emisor no es el Titular de la Mercadería el remito quedará Pendiente de Autorizar por el Titular. Si el Emisor es el Titular y la mercadería se remite desde un depósito de un tercero el remito quedará Pendiente de Autorizar por el Depositario. Si el Emisor esTitular de la Mercadería y se remite desde un depósito propio el remito será Emitido. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la generación. 

###### **1.1.1.1.1** Mensaje de Solicitud 

###### **Esquema** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0016-06.png)


###### **Donde:** 

<generarRemitoRequest> es del tipo <GenerarRemitoRequestType> 

**16** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0017-00.png)


Contiene la información de autenticación y datos para la generación del Remito **.** 

|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|authRequest|Contiene información referida a la<br>autenticación|**S**|AuthRequestType|**--**|
|idReqCliente|Número que utiliza el cliente para identificar de<br>manera única el pedido de generación del remito,<br>el mismo debe ser único por Punto de Emisión. Su<br>principal uso es evitar la generación repetida ante<br>un envío por error del<br>mismo comprobante.|**S**|IdReqSimpleType|**--**|
|remito|Contiene los datos necesarios para iniciar la<br>generación del Remito|**S**|RemitoBaseType|**--**|



###### **Request Completo** 

|<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"||
|---|---|
|xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"><br><soapenv:Header/><br><soapenv:Body>||
|<rem:generarRemitoRequest><br><authRequest>||
|<token>?</token>||
|<sign>?</sign>||
|<cuitRepresentada>?</cuitRepresentada><br></authRequest>||
|<idReqCliente>?</idReqCliente><br><remito>||
|<puntoEmision>?</puntoEmision><br><!--Optional:-->||
|<cuitTitularMercaderia>?</cuitTitularMercaderia>|**17**|



<!--Optional:--> <numeroMaquila>?</numeroMaquila> <!--Optional:--> <cuitProductorContrato>?</cuitProductorContrato> <!--Optional:--> <cuitAutorizadoRetirar>?</cuitAutorizadoRetirar> <receptor> <cuitPaisReceptor>?</cuitPaisReceptor> <!--You have a CHOICE of the next 2 items at this level--> <receptorNacional> <cuitReceptor>?</cuitReceptor> <codDomReceptor>?</codDomReceptor> </receptorNacional> <receptorExtranjero> <denominacionReceptor>?</denominacionReceptor> <domicilioReceptor>?</domicilioReceptor> <cuitDespachante>?</cuitDespachante> <codigoAduana>?</codigoAduana> </receptorExtranjero> </receptor> <fechaInicioViaje>?</fechaInicioViaje> <kmDistancia>?</kmDistancia> <transporte> <codPaisTransportista>?</codPaisTransportista> <!--You have a CHOICE of the next 2 items at this level--> <transporteNacional> <!--Optional:--> <cuitTransportista>?</cuitTransportista> <!--Optional:--> <cuitConductor>?</cuitConductor> </transporteNacional> <transporteExtranjero> <!--Optional:--> <denomTransportista>?</denomTransportista> <!--Optional:--> <idImpositivo>?</idImpositivo> <!--Optional:--> <cedulaConductor>?</cedulaConductor> <!--Optional:--> <nombreConductor>?</nombreConductor> <!--Optional:--> <apellidoConductor>?</apellidoConductor> </transporteExtranjero> <dominioVehiculo>?</dominioVehiculo> <!--Optional:--> <dominioAcoplado>?</dominioAcoplado> </transporte> <arrayMercaderias> <!--1 or more repetitions:--> <mercaderia> <!--Optional:--> <orden>?</orden> <anioZafra>?</anioZafra> <codPlantaIndustrial>?</codPlantaIndustrial> <cantidad>?</cantidad> <tipoProducto>?</tipoProducto> <unidadMedida>?</unidadMedida> ~~<tipoEmbalaje>?</tipoEmbalaje>~~ </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> 

**18** 

</soapenv:Envelope> 

**19** 

###### **1.1.1.1.2** Mensaje de Respuesta 

###### **Esquema** 

<generarRemitoResponse> es del tipo <GenerarRemitoResponseType> que contiene el elemento generarRemitoReturn del tipo RemitoReturnType 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|generarRemitoReturn|Resultado de la solicitud|S|RemitoReturnType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoResponse> <generarRemitoReturn> <resultado>?</resultado> <!--Optional:--> <remitoDatosAutorizacion> <!--Optional:--> <codigoRemito>?</codigoRemito> <!--Optional:--> <nroComprobante>?</nroComprobante> <idTipoComprobante>?</idTipoComprobante> <!--Optional:--> <codigoAutorizacion>?</codigoAutorizacion> <!--Optional:--> <fechaEmision>?</fechaEmision> <fechaVencimiento>?</fechaVencimiento> <estado>?</estado> </remitoDatosAutorizacion> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> 

**20** 

###### **1.1.1.1.3 Validaciones** 

|**Campo / concepto **|**Código**<br>**de Error**|**Request**<br>**Validación**|**No es superada**|
|---|---|---|---|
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
|CUIT AUTORIZADO<br>(tipo titular =<br>productor)|7001|Registra problemas con el domicilio fiscal|Rechaza|



**21** 

|CUIT AUTORIZADO<br>(tipo titular =<br>productor)|7013|La CUIT ingresada no posee declarado<br>domicilio fiscal electrónico|Rechaza|
|---|---|---|---|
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



**22** 

|ID. REQUEST|151|El ID de request [id. Request] ya existe para<br>el punto de emisión [nro. punto emisión]|Rechaza|
|---|---|---|---|
|FECHA INICIO DE<br>VIAJE|140|La fecha de inicio del viaje no puede ser<br>anterior a hoy|Rechaza|
|FECHA INICIO DE<br>VIAJE|141|La fecha de inicio del viaje no puede ser<br>posterior a la fecha de entrega|Rechaza|
|EMISIÓN DEL<br>REMITO|120|Se encuentra otra transacción activa<br>operando sobre los datos informados|Rechaza|
|EMISIÓN DEL<br>REMITO|130|La fecha del comprobante no se<br>corresponde con la del próximo a autorizar|Rechaza|
|CÓDIGO DE<br>ADUANA|7015|Valor informado inválido|Rechaza|



### **emitirRemito** 

#### Mediante este método se podrán emitir Remitos que se encuentren en estado Pendiente de Emitir. 

#### Al momento de emitir se pueden actualizar los datos del viaje: Cuit del Transportista, Cuit del Conductor, datos del vehículo, fecha de inicio de viaje y cantidad de km. de distancia. 

#### Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se emite el Remito solicitado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la emisión. 

###### **1.1.1.1.4 Mensaje de Solicitud** 

#### **Esquema** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0023-09.png)


**23** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0024-00.png)


#### Donde: 

**<emitirRemitoRequest>** es del tipo **EmitirRemitoRequestType.** Contiene los datos necesarios para la emisión del remito. 

|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|emitirRemito|Codigo de remito generado por AFIP,<br>que sequiere emitir|S|EmitirRemitoType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:emitirRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <emitirRemito> <codigoRemito>?</codigoRemito> <!--Optional:--> <conductor> <!--You have a CHOICE of the next 2 items at this level--> <conductorNacional> <!--Optional:--> <cuitConductor>?</cuitConductor> </conductorNacional> <conductorExtranjero> <!--Optional:--> <cedulaConductor>?</cedulaConductor> <!--Optional:--> <nombreConductor>?</nombreConductor> <!--Optional:--> <apellidoConductor>?</apellidoConductor> </conductorExtranjero> 

**24** 

<!--Optional:--> <dominioAcoplado>?</dominioAcoplado> <!--Optional:--> <fechaInicioViaje>?</fechaInicioViaje> </emitirRemito> </rem:emitirRemitoRequest> </soapenv:Body> l 

###### **1.1.1.1.5 Mensaje de Respuesta** 

Esquema 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0025-03.png)


<emitirRemitoResponse> es del tipo <emitirRemitoResponseType> que contiene el elemento emitirRemitoReturn del tipo RemitoReturnType 

Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:emitirRemitoResponse> <emitirRemitoReturn> <resultado>?</resultado> <!--Optional:--> <remitoDatosAutorizacion> <!--Optional:--> <codigoRemito>?</codigoRemito> <!--Optional:--> <nroComprobante>?</nroComprobante> <idTipoComprobante>?</idTipoComprobante> <!--Optional:--> <codigoAutorizacion>?</codigoAutorizacion> <!--Optional:--> <fechaEmision>?</fechaEmision> <fechaVencimiento>?</fechaVencimiento> <estado>?</estado> </remitoDatosAutorizacion> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> 

**25** 

<!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </emitirRemitoReturn> </rem:emitirRemitoResponse> </soapenv:Body> 

###### **1.1.1.1.6 Validaciones** 

|||**Request**||
|---|---|---|---|
|**Campo / concepto **|**Código**<br>**de Error**|**Validación**|**No es superada**|
|FECHA INICIO DE<br>VIAJE|140|La fecha de inicio del viaje no puede ser<br>anterior a hoy|Rechaza|
|FECHA INICIO DE<br>VIAJE|141|La fecha de inicio del viaje no puede ser<br>posterior a la fecha de entrega|Rechaza|
|EMISIÓN DEL<br>REMITO|120|Se encuentra otra transacción activa<br>operando sobre los datos informados|Rechaza|
|EMISIÓN DEL<br>REMITO|130|La fecha del comprobante no se<br>corresponde con la del próximo a autorizar|Rechaza|
|CUIT CHOFER<br>(mercado interno)|7000|La CUIT ingresada está limitada|Rechaza|



### **autorizarRemitoTitular** 

Mediante este método se puede Autorizar/Denegar la emisión de un remito que haya sido generado y se encuentre en estado “Pendiente de Autorizar por el Titular”(el dueño de la mercadería) o en estado “Pendiente de Autorizar por el Depositario”(quien tiene la mercadería en su depósito y no es quien emite el remito). 

Si el remito es Autorizado, queda Pendiente de Emisión por parte del Emisor del remito. De lo contrario quedará en estado Denegado, y ya no podrá ser modificado. 

**26** 

#### Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, Si el estado informado indica autorizar queda pendiente de <u>emitir.</u> Si el estado informado indica denegar, el remito queda en ese estado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la autorización. 

###### **1.1.1.1.7 Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0027-04.png)


#### Donde: 

###### **<mark><autorizarRemitoTitularRequest></mark>** <mark>es del tipo</mark> **<mark>AutorizarRemitoTitularRequestType</mark>** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0027-07.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|authRequest|Contiene información referida a<br>la autenticación|S|AuthRequestType|**--**|
|autorizarRemitoTitular|Contiene los datosnecesarios<br>para iniciar la autorizacion del<br>Remito|S|AutorizarRemitoTitularType|**--**|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoTitularRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <autorizarRemitoTitular> <codigoRemito>?</codigoRemito> <autorizar>?</autorizar> </autorizarRemitoTitular> 

**27** 

</soapenv:Body> 

</soapenv:Envelope> 

###### **1.1.1.1.8 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0028-03.png)


<autorizarRemitoTitularResponse> es del tipo <AutorizarRemitoTitularResponseType> que contiene el elemento autorizarRemitoReturn del tipo AutorizarRemitoReturnType 

|**Campo**<br>**Descripción**<br>**Obl**<br>**Tipo**|**Long**|
|---|---|
|ResultadoSimpleType<br>Contiene información<br>S<br>Resultado|SimpleType<br>**--**|
|resultante de la llamada<br>||
|autorizarRemitoTitular<br>Contiene los datosnecesarios<br>S<br>AutorizarR|emitoTitularType<br>**--**|
|<br>para iniciar la autorizacion del<br>Remito<br><br>||



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoTitularResponse> <autorizarRemitoReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </autorizarRemitoReturn> 

**28** 

###### **1.1.1.1.9 Validaciones** 

### **confirmarRecepcionMercaderia** 

Mediante este método el Receptor debe registrar la recepción del remito, indicando uno de tres posibles estados de recepción: 

- rechazo 

- aceptación de la totalidad de la mercadería del remito 

- aceptación de la mercadería en forma parcial. 

#### La recepción se podrá realizar para los remitos que se encuentren emitidos. 

Si se aceptan o se rechazan todos los ítems del remito, no es necesario enviar el array con el detalle de los ítems. 

Solamente cuando se realice una aceptación parcial del remito, se debe enviar la totalidad de los ítems con el detalle de las cantidades de mercadería aceptada. (Si de algún ítem no se recibe nada de lo remitido, las cantidad debe informarse en cero para ese ítem) 

###### Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se registra la recepción y el remito queda en el estado indicado de Aceptación Total, Parcial o No Aceptado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la actualización, el remito sigue en estado emitido con la recepción pendiente de ser registrada. 

###### **1.1.1.1.10 Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0029-13.png)


**29** 

#### Donde: 

###### **<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|codigoRemito|Codigo de remito|S|Long|
|arrayMercade<br>riaRecibida|Mercaderia Recibida|N|MercaderiaOrdenCantidad<br>Type|
|aceptaRecepci<br>on|Indicador si acepta recepción|S|SiNoSimpleType|
|Observación|Observación|N|Texto250SimpleType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:confirmarRecepcionMercaderiaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codigoRemito>?</codigoRemito> <!--Zero or more repetitions:--> <arrayMercaderiaRecibida> <orden>?</orden> <cantidad>?</cantidad> </arrayMercaderiaRecibida> <aceptaRecepcion>?</aceptaRecepcion> <!--Optional:--> <observacion>?</observacion> </rem:confirmarRecepcionMercaderiaRequest> 

###### **1.1.1.1.11 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0030-06.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0030-07.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br><!-- End of picture text -->

**30** 

|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S<br>ResultadoSimpleType<br>**--**|
|---|---|---|
|arrayErrores|Contiene los Errores y<br>su descripción|S<br>ArrayCodigoDescripcionStringType<br>**--**|
|arrayErroresFormato|Contiene errores de<br>Formato|S<br>ArrayCodigosDescripcionesStringType<br>**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:confirmarExportacionMercaderiaResponse> <confirmarRecepcionMercaderiaReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </confirmarRecepcionMercaderiaReturn> / fi E i M d i R 

#### **1.1.1.1.12** <u>Validaciones</u> 

|||**Request**||
|---|---|---|---|
|**Campo / concepto **|**Código**<br>**de Error**|**Validación**|**No es superada**|
|ACEPTACIÓN DE<br>RECEPCIÓN:<br>mercadería no<br>informada|1000|Debe informar este valor|Rechaza|
|ACEPTACIÓN DE<br>RECEPCIÓN: remito<br>sin existencias<br>(contingencia con<br>pérdida de<br>mercadería)|7106|No existe mercadería para recibir|Rechaza|



**31** 

|MERCADERIA -><br>CANTIDAD<br>INFORMADA|7107|El valor debe ser mayor a 0|Rechaza|
|---|---|---|---|
|MERCADERIA -><br>CANTIDAD<br>INFORMADA|7108|El valor no debe superar [cantidad emitida]|Rechaza|
|MERCADERIA -><br>ORDEN|7015|Valor informado inválido|Rechaza|
|MERCADERIA -><br>ORDEN|7022|Valor informado repetido|Rechaza|



### **modificarConductor** 

Este método permite la modificación de los datos relacionados al viaje por cambios imprevistos en el transportista, conductor o vehículo, que pueden presentarse tras la emisión del remito. 

Esta modificación podrá realizarse dentro de las 24hs desde la emisión del remito siempre que el mismo no haya sido ya recepcionado. 

###### **1.1.1.1.13 Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0032-05.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0032-06.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0032-07.png)


<!-- Start of picture text -->
Donde:<br><!-- End of picture text -->

**<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

**32** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|modificarCond<br>uctor|Datos a modificar del conductor|S|modificarConductorType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:modificarConductorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <modificarConductor> <codRemito>?</codRemito> <conductor> <!--You have a CHOICE of the next 2 items at this level--> <conductorNacional> <!--Optional:--> <cuitConductor>?</cuitConductor> </conductorNacional> <conductorExtranjero> <!--Optional:--> <cedulaConductor>?</cedulaConductor> <!--Optional:--> <nombreConductor>?</nombreConductor> <!--Optional:--> <apellidoConductor>?</apellidoConductor> </conductorExtranjero> </conductor> <!--Optional:--> <dominioVehiculo>?</dominioVehiculo> <!--Optional:--> <dominioAcoplado>?</dominioAcoplado> </modificarConductor> 

###### **1.1.1.1.14 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0033-04.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Contiene|S|ResultadoSimpleType|**--**|
||información||||



**33** 

||resultante de la<br>llamada||
|---|---|---|
|arrayObservaciones|Observaciones|S<br>ArrayCodigoDescripcionesType|
|arrayErrores|Contiene los Errores y<br>su descripción|S<br>ArrayCodigoDescripcionesType<br>**--**|
|arrayErroresFormato|Contiene errores de<br>Formato|S<br>ArrayCodigosDescripcionesStringType<br>**--**|



Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:modificarConductorResponse> <modificarConductorReturn> <resultado>?</resultado> <!--Optional:--> <arrayObservaciones> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayObservaciones> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </modificarConductorReturn> 

#### **1.1.1.1.15** <u>Validaciones</u> 

|**Campo / concepto **|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|CUIT CHOFER|7000|La CUIT ingresada está limitada|Rechaza|
|(mercado interno)||||
|EL CONTRIBUYENTE|7023|Debe informar algún dato del chofer,|Rechaza|
|NO INGRESA DATOS||vehículo o acoplado||



**34** 

### **informarContingencia** 

Este método permite reportar un contingencia que impide el envio de la mercadería y realiza la anulación del remito. 

###### **1.1.1.1.16 Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0035-03.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0035-04.png)


#### Donde: 

**<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|informarConti<br>gencia|Datos de la contingencia sucedida|S|informarContingenciaType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:informarContingenciaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <informarContingencia> <codigoRemito>?</codigoRemito> <tipoContingencia>?</tipoContingencia> 

**35** 

<arrayMercaderiaPerdida> <orden>?</orden> <cantidad>?</cantidad> </arrayMercaderiaPerdida> <observaciones>?</observaciones> </informarContingencia> </rem:informarContingenciaRequest> </soapenv:Body> 

###### **1.1.1.1.17 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0036-02.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S|ResultadoSimpleType|**--**|
|arrayErrores|Contiene los Errores y<br>su descripción|S|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores de<br>Formato|S|ArrayCodigosDescripcionesStringType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:informarContingenciaResponse> <informarContingenciaReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> 

**36** 

</rem:informarContingenciaResponse> </soapenv:Body> </soapenv:Envelope> 

###### **1.1.1.1.18 Validaciones** 

|||**Request**||
|---|---|---|---|
|**Campo / concepto **|**Código**<br>**de Error**|**Validación**|**No es superada**|
|MERCADERIA -><br>CANTIDAD<br>(rectificación de<br>contingencia)|7109|El valor no debe superar los [cantidad<br>perdida de mercadería]|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>(contingencia)|7110|El valor no debe superar los [cantidad<br>remanente de mercadería]|Rechaza|
|MERCADERIA -><br>ORDEN|7015|Valor informado inválido|Rechaza|
|MERCADERÍA NO<br>INFORMADA|7016|Debe informar la mercadería|Rechaza|
|MERCADERIA -><br>ORDEN|7022|Valor informado repetido|Rechaza|



### **consultarRemito** 

Este método permite obtener los datos de un remito generado. La consultase p por una de las tres maneras siguientes: 

ede realizar 

- Por el código informado por AFIP al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

- Por los datos del comprobante emitido: cuit del emisor, tipo de comprobante, puntode emisión y número de comprobante 

###### **1.1.1.1.19 Mensaje de Solicitud** 

**37** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0038-00.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0038-01.png)


#### Donde: 

###### **<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <!--Optional:--> <codRemito>?</codRemito> <!--Optional:--> <idReqCliente>?</idReqCliente> <!--Optional:--> <tipoComprobante>?</tipoComprobante> 

**38** 

<!--Optional:--> <nroComprobante>?</nroComprobante> <!--Optional:--> <cuitEmisor>?</cuitEmisor> </rem:consultarRemitoRequest> </soapenv:Body> / E l 

###### **1.1.1.1.20 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0039-02.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S|ResultadoSimpleType|**--**|
|Remito|Información de<br>remitos encontrados|N|||
|arrayErrores|Contiene los Errores y<br>su descripción|S|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores de<br>Formato|S|ArrayCodigosDescripcionesStringType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitoResponse> <consultarRemitoReturn> <resultado>?</resultado> <!--Optional:--> <remito> <codRemito>?</codRemito> <!--Optional:--> <idRequest>?</idRequest> <estado>?</estado> <cuitEmisor>?</cuitEmisor> <puntoEmision>?</puntoEmision> <!--Optional:--> <cuitTitularMercaderia>?</cuitTitularMercaderia> <tipoTitularMercaderia>?</tipoTitularMercaderia> <!--Optional:--> <cuitProductorContrato>?</cuitProductorContrato> <!--Optional:--> <cuitAutorizadoRetirar>?</cuitAutorizadoRetirar> 

**39** 

<receptor> <cuitPaisReceptor>?</cuitPaisReceptor> <!--You have a CHOICE of the next 2 items at this level--> <receptorNacional> <cuitReceptor>?</cuitReceptor> <codDomReceptor>?</codDomReceptor> </receptorNacional> <receptorExtranjero> <denominacionReceptor>?</denominacionReceptor> <domicilioReceptor>?</domicilioReceptor> <cuitDespachante>?</cuitDespachante> <codigoAduana>?</codigoAduana> </receptorExtranjero> </receptor> <fechaInicioViaje>?</fechaInicioViaje> <kmDistancia>?</kmDistancia> <transporte> <codPaisTransportista>?</codPaisTransportista> <!--You have a CHOICE of the next 2 items at this level--> <transporteNacional> <!--Optional:--> <cuitTransportista>?</cuitTransportista> <!--Optional:--> <cuitConductor>?</cuitConductor> </transporteNacional> <transporteExtranjero> <!--Optional:--> <denomTransportista>?</denomTransportista> <!--Optional:--> <idImpositivo>?</idImpositivo> <!--Optional:--> <cedulaConductor>?</cedulaConductor> <!--Optional:--> <nombreConductor>?</nombreConductor> <!--Optional:--> <apellidoConductor>?</apellidoConductor> </transporteExtranjero> <dominioVehiculo>?</dominioVehiculo> <!--Optional:--> <dominioAcoplado>?</dominioAcoplado> </transporte> <arrayMercaderias> <!--1 or more repetitions:--> <mercaderia> <!--Optional:--> <orden>?</orden> <anioZafra>?</anioZafra> <codPlantaIndustrial>?</codPlantaIndustrial> <cantidadEnviada>?</cantidadEnviada> <!--Optional:--> <cantidadRecibida>?</cantidadRecibida> <!--Optional:--> <cantidadPerdida>?</cantidadPerdida> <tipoProducto>?</tipoProducto> <unidadMedida>?</unidadMedida> <tipoEmbalaje>?</tipoEmbalaje> </mercaderia> </arrayMercaderias> <!--Optional:--> <arrayContingencias> <u><!--1 or more repetitions:--></u> <contingencia> <tipoContingencia>?</tipoContingencia> 

**40** 

<!--Zero or more repetitions:--> <arrayMercaderiaPerdida> <orden>?</orden> <cantidad>?</cantidad> </arrayMercaderiaPerdida> 

**41** 

<observaciones>?</observaciones> </contingencia> </arrayContingencias> <!--Optional:--> <datosAutorizacion> <!--Optional:--> <nroComprobante>?</nroComprobante> <idTipoComprobante>?</idTipoComprobante> <!--Optional:--> <codigoAutorizacion>?</codigoAutorizacion> <!--Optional:--> <fechaEmision>?</fechaEmision> <fechaVencimiento>?</fechaVencimiento> </datosAutorizacion> </remito> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> 

/ lt R it R t 

###### **1.1.1.1.21 Validaciones** 

### **consultartiposComprobante** 

Este método permite obtener los códigos y la descripción para cada tipo de comprobante. 

###### **1.1.1.1.22 Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0042-06.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0042-07.png)


#### Donde: 

###### **<ConsultarTiposComprobanteRequest>** es del tipo **ConsultarTiposComprobanteRequest RequestType** 

**42** 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposComprobanteRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposComprobanteRequest> </soapenv:Body> 

###### **1.1.1.1.23 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0043-04.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayTiposComprobante|Contiene<br>información<br>resultante de la<br>llamada|S|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|S|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|S|ArrayCodigosDescripcionesStringType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposComprobanteResponse> <consultarTiposComprobanteReturn> <!--Optional:--> <arrayTiposComprobante> 

**43** 

<codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayTiposComprobante> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarTiposComprobanteReturn> 

</rem:consultarTiposComprobanteResponse> 

###### **1.1.1.1.24 Validaciones** 

### **consultarTiposEmbalaj** **_e_** 

Este método permite obtener los códigos y la descripción para cada tipo de embalaje. 

###### **1.1.1.1.25 Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0044-06.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0044-07.png)


#### Donde: 

###### **<ConsultarCodigoDescripcionRequest>** es del tipo **ConsultarCodigoDescripcionRequestType** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



**44** 

###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEmbalajeRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposEmbalajeRequest> </soapenv:Body> 

###### **1.1.1.1.26 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0045-03.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0045-04.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayCodigoDescripcion|Contiene<br>información<br>resultante de la<br>llamada|S|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|S|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|S|ArrayCodigoDescripcionesType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEmbalajeResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> 

**45** 

<!--Optional:--> <arrayErroresFormato> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </codigoDescripcionReturn> </rem:consultarTiposEmbalajeResponse> 

###### **1.1.1.1.27 Validaciones** 

### **consultarCodigosDomicilio** 

Este método permite obtener los códigos para identificar los domicilios registrados ante esta Administración que posee la CUIT. 

###### **1.1.1.1.28 Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0046-05.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0046-06.png)


Donde: 

**<ConsultarCodigosDomicilioRequest>** es del tipo **ConsultarCodigosDomicilioRequestType** 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||



**46** 

|authRequest|Contiene información referente a la<br>autenticación<br>S<br>AuthRequestType|
|---|---|



**47** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|cuitTitularDo<br>micilio|Cuit del titular|S|CuitSimpleType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarCodigosDomicilioRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <cuitTitularDomicilio>?</cuitTitularDomicilio> </rem:consultarCodigosDomicilioRequest> </soapenv:Body> 

###### **1.1.1.1.29 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0048-04.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0048-05.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayDomicilios|Contiene<br>información<br>resultante de la<br>llamada|S|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|S|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|S|ArrayCodigoDescripcionesStringType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarCodigosDomicilioResponse> <consultarCodigosDomicilioReturn> <!--Optional:--> <arrayDomicilios> **48** 

i i 

<codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayDomicilios> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarCodigosDomicilioReturn> </rem:consultarCodigosDomicilioResponse> 

###### **1.1.1.1.30 Validaciones** 

### **consultarPaises** 

Este método permite obtener los códigos y la descripción para todos los países indentificados por esta administración. 

###### **1.1.1.1.31 Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0049-05.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0049-06.png)


Donde: 

**<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

**49** 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPaisesRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarPaisesRequest> </soapenv:Body> 

###### **1.1.1.1.32 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0050-04.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0050-05.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0050-06.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>arrayPaises Contiene N ArrayPaisesType --<br>información<br>resultante de la<br>llamada<br>arrayErrores Contiene los N ArrayCodigoDescripcionesType --<br>Errores y su<br>descripción<br>arrayErroresFormato Contiene errores N ArrayCodigoDescripcionesStringType --<br>de Formato<br><!-- End of picture text -->

###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPaisesResponse> <consultarCodigosPaisReturn> <! Optional: > 

**50** 

<arrayPaises> <!--1 or more repetitions:--> <pais> <codigo>?</codigo> <cuit>?</cuit> <nombre>?</nombre> <tipoSujeto>?</tipoSujeto> </pais> </arrayPaises> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarCodigosPaisReturn> 

###### **1.1.1.1.33 Validaciones** 

### **consultarPuntosEmision** 

Este método permite obtener los Puntos de Emision que posee la CUIT representada. 

###### **1.1.1.1.34 Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0051-05.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0051-06.png)


Donde: 

**<mark><consultarPuntosEmisionRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarPuntosEmisionRequestType</mark>** 

**51** 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPuntosEmisionRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarPuntosEmisionRequest> </soapenv:Body> 

###### **1.1.1.1.35 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0052-04.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayPuntosEmision|Contiene<br>información<br>resultante de la<br>llamada|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesStringType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPuntosEmisionResponse> <consultarPuntosEmisionReturn> <!--Optional:--> <arrayPuntosEmision> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> 

**52** 

</arrayPuntosEmision> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarPuntosEmisionReturn> </rem:consultarPuntosEmisionResponse> 

###### **1.1.1.1.36 Validaciones** 

### **consultarTiposEstado** 

Este método permite obtener los códigos y la descripción de los estados posibles en los que puede estar un remito. 

###### **1.1.1.1.37 Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0053-05.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0053-06.png)


#### Donde: 

**<mark><consultarTiposEstadoRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarTiposEstadoRequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

**53** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEstadoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposEstadoRequest> </soapenv:Body> 

###### **1.1.1.1.38 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0054-02.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0054-03.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayTiposEstado|Contiene<br>información<br>resultante de la<br>llamada|N|ArrayCodigoDescripcionesStringType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesStringType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEstadoResponse> <!--Optional:--> <consultarTiposEstadoReturn> <!--Optional:--> <arrayTiposEstado> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayTiposEstado> <!--Optional:--> <arrayErrores> 

**54** 

<codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarTiposEstadoReturn> </rem:consultarTiposEstadoResponse> 

</ B d > 

###### **1.1.1.1.39 Validaciones** 

### **convalidarEmisor** 

Mediante este método el emisor puede convalidar remitos que se encuentren en estado 

###### **1.1.1.1.40 Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0055-06.png)


Donde: 

**<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|convalidaRech<br>azoReceptor|Datos para la convalidación del rechazo del<br>receptor|S|ConvalidaRechazoReceptor<br>Type|



###### **Request Completo** 

**55** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:convalidarEmisorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <convalidaRechazoReceptor> <codigoRemito>?</codigoRemito> <convalida>?</convalida> <!--Optional:--> <observaciones>?</observaciones> </convalidaRechazoReceptor> </rem:convalidarEmisorRequest> 

###### **1.1.1.1.41 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0056-02.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0056-03.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S|ResultadoSimpleType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesStringType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:convalidarEmisorResponse> <convalidarEmisorReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> 

**56** 

</codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </convalidarEmisorReturn> </rem:convalidarEmisorResponse> 

</soapenv:Body> 

###### **1.1.1.1.42 Validaciones** 

### **consultarUnidadesMedida** 

###### **1.1.1.1.43 Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0057-05.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0057-06.png)


#### Donde: 

###### **<mark><consultartunidadesMedidaRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultartunidadesMedidaRequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarUnidadesMedidaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> 

**57** 

</rem:consultarUnidadesMedidaRequest> </soapenv:Body> </soapenv:Envelope> 

###### **1.1.1.1.44 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0058-02.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0058-03.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayCodigoDescripcion|Contiene<br>información<br>resultante de la<br>llamada|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarUnidadesMedidaResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> 

**58** 

</soapenv:Body> </soapenv:Envelope> 

###### **1.1.1.1.45 Validaciones** 

### **consultarTiposMercaderia** 

###### **1.1.1.1.46 Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0059-04.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0059-05.png)


#### Donde: 

###### **<mark><consultarTiposMercaderiaRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarTiposMercaderiaRequestType</mark>** 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposMercaderiaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposMercaderiaRequest> </soapenv:Body> 

###### **1.1.1.1.47 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0059-12.png)


**59** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0060-00.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayCodigoDescripcion|Contiene<br>información<br>resultante de la<br>llamada|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|



###### **1.1.1.1.48 Validaciones** 

### **consultarRemitosEmisor** 

Este método permite obtener los remitos generados en el rol de emisor de la CUIT autenticada. La consulta debe realizarse para un Punto de Emisión específico e indicar un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Además la consulta puede especificar opcionalmente los filtros siguientes: 

- Tipo de Comprobante: 997 y 998 (Exp) 

- Estado de un remito: devolverá los remitos actualmente en ese estado. 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n-ésima página repitiendo los mismos parámetros de búsqueda. 

De existir datos para los filtros especificados, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método consultarRemito. 

###### **1.1.1.1.49 Mensaje de Solicitud** 

**60** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0061-00.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0061-01.png)


#### Donde: 

###### **<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Fechadesde|Fecha Desde|S|Date|
|Estado|Estado|S|String|
|cuitTitular|Cuit Del titular|S|CuitSimpleType|
|Cuitreceptor|Cuit del Receptor|S|CuitSimpleType|
|tipoComproba<br>nte|Tipo del comprobante|S|Short|
|Numeropagin<br>a|Numero de Pagina|S|short|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosEmisorRequest> <authRequest> <token>?</token> 

**61** 

i ? / i 

<cuitRepresentada>?</cuitRepresentada> </authRequest> <fechaDesde>?</fechaDesde> <fechaHasta>?</fechaHasta> <!--Optional:--> <estado>?</estado> <!--Optional:--> <cuitTitular>?</cuitTitular> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <numeroPagina>?</numeroPagina> </rem:consultarRemitosEmisorRequest> d 

###### **1.1.1.1.50 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0062-02.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0062-03.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Resultado|S|ResultadoSimpleType|**--**|
|arrayCodigoDescripcion|Contiene<br>información<br>resultante de la<br>llamada|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|
|arrayRemitos|Remitos|N|ArrayItemsRemitoType|**--**|
|numeroPagina|Numero de<br>Pagina|S|Short|**--**|
|maxpaginas|Cantidad maxima<br>de paginas|S|Short|**--**|
|maxRegistros|Cantidad maxima<br>de registros|S|Long|**--**|



###### Response Completo 

**62** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposMercaderiaResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </codigoDescripcionReturn> 

###### **1.1.1.1.51 Validaciones** 

|**Campo / concepto **|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|Fecha desde|7017|Si informa fecha desde también debe<br>informar fecha hasta|Rechaza|
|Fecha desde|7018|La fecha desde debe ser menor o igual a la<br>fecha hasta|Rechaza|
|Fecha desde/hasta|7019|La fecha desde debe ser, como máximo, 31<br>días menor a la fecha hasta|Rechaza|
|Fecha desde/hasta|7020|La fecha desde y hasta deben pertenecer al<br>mismo año|Rechaza|
|Dependiente del<br>parametro|7021|No se han encontrado remitos que<br>coincidan con los parámetros de búsqueda|Rechaza|



**63** 

### **consultarRemitosTitular** 

#### Este método permite obtener los datos de un remito generado por un titular. La consulta se puede realizar por una de las tres maneras siguientes: 

- Por el código informado por AFIP al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

- Por los datos del comprobante emitido: cuit del emisor, tipo de comprobante, punto de emisión y número de comprobante 

###### **1.1.1.1.52 Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0064-06.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0064-07.png)


#### Donde: 

**<mark><consultarRemitosTitularRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarRemitosTitularRequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Fechadesde|Fecha Desde|S|Date|
|Estado|Estado|S|String|
|cuitEmisor|Cuit Del emisor|S|CuitSimpleType|
|Cuitreceptor|Cuit del Receptor|S|CuitSimpleType|
|tipoComproba<br>nte|Tipo del comprobante|S|Short|



**64** 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|Numeropagin<br>a|Numero de Pagina|S|short|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosTitularRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <fechaDesde>?</fechaDesde> <fechaHasta>?</fechaHasta> <!--Optional:--> <estado>?</estado> <!--Optional:--> <cuitEmisor>?</cuitEmisor> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <numeroPagina>?</numeroPagina> </rem:consultarRemitosTitularRequest> 

###### **1.1.1.1.53 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0065-04.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|Resultado|S|ResultadoSimpleType|**--**|



**65** 

|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|---|---|---|---|---|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|
|arrayRemitos|Remitos|N|ArrayItemsRemitoType|**--**|
|numeroPagina|Numero de<br>Pagina|S|Short|**--**|
|maxpaginas|Cantidad maxima<br>de paginas|S|Short|**--**|
|maxRegistros|Cantidad maxima<br>de registros|S|Long|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosTitularResponse> <consultarRemitosTitularReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayRemitos> <!--1 or more repetitions:--> <remito> <codigoRemito>?</codigoRemito> <estadoRemito>?</estadoRemito> <puntoEmision>?</puntoEmision> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <cuitTitularMercaderia>?</cuitTitularMercaderia> <idTipoComprobante>?</idTipoComprobante> </remito> </arrayRemitos> <numeroPagina>?</numeroPagina> <maxPaginas>?</maxPaginas> <maxRegistros>?</maxRegistros> 

**66** 

###### **1.1.1.1.54 Validaciones** 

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

- Rango de fechas: permite indicar un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Este dato sólo se toma para filtrar aquellosremitos ya recibidos (aceptados o rechazados) considerando la fecha de recepción informada. 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n-ésima página repitiendo los mismos parámetros de búsqueda. 

De existir datos para los filtros especificados, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método consultarRemito. 

###### **1.1.1.1.55 Mensaje de Solicitud** 

**67** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0068-00.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0068-01.png)


#### Donde: 

**<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Fechadesde|Fecha Desde|S|Date|
|Fechahasta|Fecha Hasta|S|Date|
|Estado|Estado|S|EstadoRemReceptorSimple<br>Type|
|Cuitemisor|Cuit del emisor|S|CuitSimpleType|
|tipoComproba<br>nte|Tipo del comprobante|S|Short|
|Numeropagin<br>a|Numero de Pagina|S|short|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosReceptorRequest> <authRequest> <token>?</token> <sign>?</sign> 

**68** 

</authRequest> <fechaDesde>?</fechaDesde> <fechaHasta>?</fechaHasta> <!--Optional:--> <estado>?</estado> <!--Optional:--> <cuitEmisor>?</cuitEmisor> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <numeroPagina>?</numeroPagina> </rem:consultarRemitosReceptorRequest> 

</soapenv:Body> 

###### **1.1.1.1.56 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0069-03.png)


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

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosReceptorResponse> <consultarRemitosReceptorReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> 

**69** 

<codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayRemitos> <!--1 or more repetitions:--> <remito> <codigoRemito>?</codigoRemito> <estadoRemito>?</estadoRemito> <puntoEmision>?</puntoEmision> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <cuitTitularMercaderia>?</cuitTitularMercaderia> <idTipoComprobante>?</idTipoComprobante> </remito> </arrayRemitos> <numeroPagina>?</numeroPagina> <maxPaginas>?</maxPaginas> <maxRegistros>?</maxRegistros> </consultarRemitosReceptorReturn> 

###### **1.1.1.1.57 Validaciones** 

|**Campo / concepto **|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|Fecha desde|7017|Si informa fecha desde también debe<br>informar fecha hasta|Rechaza|
|Fecha desde|7018|La fecha desde debe ser menor o igual a la<br>fecha hasta|Rechaza|
|Fecha desde/hasta|7019|La fecha desde debe ser, como máximo, 31<br>días menor a la fecha hasta|Rechaza|
|Fecha desde/hasta|7020|La fecha desde y hasta deben pertenecer al<br>mismo año|Rechaza|
|Dependiente del<br>parametro|7021|No se han encontrado remitos que<br>coincidan con los parámetros de búsqueda|Rechaza|



**70** 

### **consultarTiposContingencia** 

Este método permite obtener los códigos y la descripción para cada tipo de contingencia que puede reportar. 

###### **1.1.1.1.58 Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0071-03.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0071-04.png)


#### Donde: 

###### **<consultarTiposContingenciaRequest>** es del tipo **ConsultarTiposContingenciaRequestType** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposContingenciaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposContingenciaRequest> </soapenv:Body> 

###### **1.1.1.1.59 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0071-11.png)


**71** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0072-00.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayCodigoDescripcion|Resultado|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposContingenciaResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </codigoDescripcionReturn> 

###### **1.1.1.1.60 Validaciones** 

### **consultarTiposTitular** 

Este método permite obtener los códigos y la descripción para cada tipo de de titular posible para operar 

**72** 

###### **1.1.1.1.61 Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0073-01.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0073-02.png)


#### Donde: 

###### **<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposTitularRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </rem:consultarTiposTitularRequest> </soapenv:Body> 

###### **1.1.1.1.62 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0073-09.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0073-10.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br><!-- End of picture text -->

**73** 

arrayCodigoDescripcion 

Resultado 

<u>ArrayCodigoDescripcionesType</u> 

N 

**74** 

|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType<br>**--**|
|---|---|---|---|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType<br>**--**|



Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposTitularResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> 

</codigoDescripcionReturn> 

###### **1.1.1.1.63 Validaciones** 

### **consultarEstadosRemito** 

Este método permite obtener los estados por los cuales pasó un remito generado. La consulta se puede realizar por una de las tres maneras siguientes: 

- Por el código informado por AFIP al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

- Por los datos del comprobante emitido: cuit del emisor, tipo de comprobante, punto de emisión y número de comprobante 

###### **1.1.1.1.64 Mensaje de Solicitud** 

**75** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0076-00.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0076-01.png)


Donde: 

###### **<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|codRemito|Codigo de remito a consultar|S|long|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarEstadosRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codRemito>?</codRemito> </rem:consultarEstadosRemitoRequest> </soapenv:Body> 

###### **1.1.1.1.65 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0076-08.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayEstadosRemito|Resultado|S|ArrayHistorialRemitoType|**--**|



**76** 

|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType<br>**--**|
|---|---|---|---|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType<br>**--**|



Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarEstadosRemitoResponse> <consultarEstadosRemitoReturn> <arrayEstadosRemito> <!--Zero or more repetitions:--> <historialAcciones> <fecha>?</fecha> <estado>?</estado> <activo>?</activo> </historialAcciones> </arrayEstadosRemito> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </consultarEstadosRemitoReturn> 

###### **1.1.1.1.66 Validaciones** 

### **corregirConvalidacionEmisor** 

###### **1.1.1.1.67 Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0077-06.png)


**77** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0078-00.png)


#### Donde: 

###### **<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Códigoremito|Codigo de remito a consultar|S|long|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:CorregirConvalidacionEmisorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codRemito>?</codRemito> </rem:CorregirConvalidacionEmisorRequest> </soapenv:Body> 

###### **1.1.1.1.68 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0078-07.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0078-08.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0078-09.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>Resultado Resultado N ResultadoSimpleType --<br>arrayErrores Contiene los N ArrayCodigoDescripcionesType --<br>Errores y su<br>descripción<br>arrayErroresFormato Contiene errores N ArrayCodigoDescripcionesType --<br>de Formato<br><!-- End of picture text -->

**78** 

###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:corregirConvalidacionEmisorResponse> <convalidarEmisorReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </convalidarEmisorReturn> 

###### **1.1.1.1.69 Validaciones** 

### **confirmarExportacionMercaderia** 

Método similar a recepción de mercadería que solo puede ser utilizado cuando el receptor no es del país 

###### **1.1.1.1.70 Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0079-06.png)


**79** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0080-00.png)


Donde: 

###### **<confirmarRecepcionMercaderiaRequest>** es del tipo **ConfirmarRecepcionMercaderiaRequestType** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|codRemito|Codigo de remito|S|Long|
|arraymercade<br>riaRecibida|Array de mercadeira recibida|S|mercaderiaOrdenCantidad<br>Type|
|AceptaRecepci<br>on|Indicador si acepto|S|SiNoSimpleType|
|Observación|Observación|S|Texto250SimpleType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:confirmarExportacionMercaderiaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codigoRemito>?</codigoRemito> <!--Zero or more repetitions:--> <arrayMercaderiaRecibida> <orden>?</orden> <cantidad>?</cantidad> </arrayMercaderiaRecibida> <aceptaRecepcion>?</aceptaRecepcion> <!--Optional:--> <observacion>?</observacion> 

**80** 

</soapenv:Envelope> 

###### **1.1.1.1.71 Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0081-02.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0081-03.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Resultado|N|ResultadoSimpleType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:confirmarExportacionMercaderiaResponse> <confirmarRecepcionMercaderiaReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </confirmarRecepcionMercaderiaReturn> / fi E i M d i R 

**81** 

###### **1.1.1.1.72 Validaciones** 

**82** 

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

###### **1.1.1.1.73 Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0083-04.png)


**83** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0084-00.png)


#### Donde: 

###### **<mark><Request></mark>** <mark>es del tipo</mark> **<mark>RequestType</mark>** 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarAduanasResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </codigoDescripcionReturn> 

###### **1.1.1.1.74 Mensaje de Respuesta** 

**84** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0085-00.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayCodigoDescripcion|Resultado|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores de<br>Formato|N|ArrayCodigoDescripcionesType|**--**|



###### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarAduanasResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </codigoDescripcionReturn> 

###### **1.1.1.1.75 Validaciones** 

**85** 

###### **Request Campo / concepto Código Validación No es superada de Error** 

### **Dummy** 

##### Permite verificar el funcionamiento del presente WS. 

###### **1.1.1.1.76 Mensaje de Solicitud** 

#### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"> <soapenv:Header/> <soapenv:Body/> </soapenv:Envelope> 

**1.1.1.1.77 Mensaje de Respuesta** 

Retorna el resultado de la verificación de los elementos principales de infraestructura del servicio. 

#### Esquema 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0086-09.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <tab:dummyResponse> <return> <appserver> **string** </appserver> <authserver> **string** </authserver> <dbserver> **string** </dbserver> </return> </tab:dummyResponse> 

**86** 

</soapenv:Body> </soapenv:Envelope> 

Donde: 

**<dummyResponse>** detalla el resultado de la validación, contiene los siguientes campos: 

#### **<dummyResponse>** 

|**Campo/Grupo**|**Detalle**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|appserver|Servidor de<br>aplicaciones|S|string|
|authserver|Servidor de base de<br>datos|S|string|
|dbserver|Servidor de autenticacion|S|string|



###### **1.1.1.1.78 Ejemplos** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"> <soapenv:Header/> <soapenv:Body/> 

</soapenv:Envelope> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser="http://ar.gob.afip.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> <soapenv:Body> 

<ser:dummyResponse> 

<appserver>OK</appserver> 

<authserver>OK</authserver> 

<dbserver>OK</dbserver> 

</ser:dummyResponse> 

</soapenv:Body> 

</soapenv:Envelope> 

### **Definición de tipos de datos** 

### **_Simple Types_** 

|**Type**|**Tipo de dato**<br>**primitivo**|Restricción|
|---|---|---|
|AutorizacionSimpleType|string|**A**= aprueba el remito.|
|||**D**= deniega el remito**.**|



**87** 

|**Type**|**Tipo de dato**<br>**primitivo**|Restricción|
|---|---|---|
|CuitSimpleType|long|Longitud 11.|
|EstadoRecepcionSimpleType|string|**ACE**= remito aceptado totalmente (se acepta toda<br>la mercadería remitida)<br>**ACP**= remito aceptado parcialmente (se acepta<br>parte de la mercadería remitida)<br>**NAC**= remito no aceptado (no se acepta nada de<br>la mercadería remitida)|
|EstadoRemitoSimpleType|string|Puede tomar valores de 3 caracteres. Se<br>obtienen con la consulta de Tipos Estado<br>Remito|
|IdReqSimpleType|long|Valor mínimo permitido 1<br>Valor máxpermitido 999999999999999|
|CantidadSimpleType|decimal|Valor mínimo permitido 0<br>Valor máxpermitido 999999.99|
|NumeroRemitoSimpleType|long|Puede tomar los valores comprendidos en el<br>intervalo desde 1 hasta 99999999|
|OrdenSimpleType|int|Valor mínimo permitido 1<br>Valor máxpermitido 9999|
|PuntoEmisionSimpleType|short|Puede tomar los valores comprendidos en el<br>intervalo desde 1 hasta 99999|
|ResultadoSimpleType|string|**A**: Aprobado,**O**:<br>Observado,**R**:<br>Rechazado|
|RolAutorizadorSimpleType|string|Roles posibles para un autorizador<br>**TIT**= Titular<br>**DEP**= Depositario|
|Texto250SimpleType|string|Texto hasta 250 caracteres.|
|SiNoSimpleType|string|**S**: Si,<br>**N**: No|



### **Complex Type** 

### **AuthRequestType** 

###### Contiene la información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obl**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto<br>por el WSAA|S|string|--|
|Sign|Signature<br>devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT del<br>Contribuyente<br>representado|S|CuitSimpleType|11|



### **1.1.2 EmitirRemitoType** 

**88** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0089-00.png)


|**Campo / Grupo**|**Descripción**|**Obl**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|codigoRemito||S|long|15|
|Conductor||N|String7simpleType|--|
|dominioVehiculo||N|String7simpleType|--|
|DominioAcoplado||N|String7simpleType|--|
|fechaInicioViaje||N|Date||



### **RemitoReturnType** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0089-03.png)


|**Campo / Grupo**|**Descripción**|**Obl**|**Tipo**|
|---|---|---|---|
|Resultado||S|ResultadoSimpleType|
|remitoDatosAutorizacion||N|RemitoDatosAutorizacionType|
|arrayErrores||N|ArrayCodigoDescripcionesType|
|arrayerroresFormato||N|ArraycodigosDescripcionesStringType|



### **RemitoBaseType** 

**89** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0090-00.png)


### **AutorizarRemitoTitularType** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0090-02.png)


### **AutorizarRemitoType** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0090-04.png)


### **ArrayCodigoDescripcionesType** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0090-06.png)


**90** 

### **ArrayCodigoDescripcionStringType** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0091-01.png)


### **<u>ArrayCodigosDescripcionesStringType</u>** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0091-03.png)


### **MercaderiaOrdenCantidadType** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0091-05.png)


### **ArrayItemsRemitoType** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0091-07.png)


### **ArrayHistorialRemitoType** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0091-09.png)


### **modificarConductorType** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0091-11.png)


**91** 

### **ConvalidaRechazoReceptorType** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0092-01.png)


### **informarContingenciaType** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_2.pdf-0092-03.png)


**92** 

ModificarConductorType 

Anexo 

### **1.2 Aclaraciones y Definiciones** 

- (1) No se especifica la longitud del atributo token y del atributo sign porque es variable y depende de la respuesta del WSAA. 

- (2) Formato para el tipo de dato date es: AAAA-MM-DD, sin uso horario. 

- (3) El separador de decimales es el punto “ **.** ” 

- (4) El método de redondeo a utilizar es Round Half Even. 

- (5) Error Absoluto y Error Relativo 

Error Absoluto eabs: Es la diferencia entre el valor medido (calculado) y el valor real Error Relativo erel : Es el cociente entre el valor error absoluto y el valor real. 

En ambos casos se tomará el valor absoluto, es decir el signo resultante de la operación no se considerará. 

### **1.3 Abreviaturas** 

- (1) WSDL: Web Services Description Language. 

- (2) WS: WebServices. 

- (3) WSREMAZUCAR: Webservice para pera remitos de Azúcar 

**93** 

