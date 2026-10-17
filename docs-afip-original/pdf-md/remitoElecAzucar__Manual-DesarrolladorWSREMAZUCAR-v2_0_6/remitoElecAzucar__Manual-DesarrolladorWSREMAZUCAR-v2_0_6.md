---
source_pdf: remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf
pages: 95
---

> **Fuente original:** [remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf](../../assets/pdf/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0001-00.png)


**REMITO ELECTRÓNICO AZÚCAR Y DERIVADOS** 

WEB SERVICE RemAzucarService Remito electrónico Retiro de Azúcar y Derivados 

Manual para el Desarrollador 

Versión 2.0.6 

1 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0002-00.png)


# Historial de Modificaciones 

|**Versión**|**Fecha**|**Descripción**|
|---|---|---|
|1.0.0|25-04-2019|Versión Inicial del Documento|
|2.0.0|22-07-2019|Se elimina la autorización del receptor para la emisión|
|2.0.1|23-07-2019|Revisión de datos|
|2.0.2|07-08-2019|Versión con numeración de páginas|
|2.0.3|13-08-2019|Revisión del párrafo Operatoria|
|2.0.4|28-08-2019|Revisión de datos generales|
|2.0.5|27-11-2019|Ajustes por nuevas definiciones|
|2.0.6|03-12-2019|Revisión de datos|



# Contenido 

|REMITO ELECTRÓNICO AZÚCARY DERIVADOS.........................................................................................................1|
|---|
|WEBSERVICERemAzucarService.................................................................................................................................1|
|Remito electrónico Retiro de AzúcaryDerivados.....................................................................................................1|
|Manual paraelDesarrollador......................................................................................................................................1<br>|
|HistorialdeModificaciones..........................................................................................................................................2<br>|
|Introducción.................................................................................................................................................................4|
|1<br>. Objetivo....................................................................................................................................................................4|
|2<br>. Funcionalidad..........................................................................................................................................................4|
|3<br>. Estructura general del mensaje deRespuesta(response)..................................................................................4|
|4<br>. Tratamientode errores..........................................................................................................................................5|
|5<br>. Tratamiento deerroresexcepcionales..................................................................................................................5|
|6<br>. Tratamiento de errores por validacionesde formato........................................................................................6|
|7<br>. Tratamiento de errores por validacionesdelnegocio.........................................................................................7|
|8<br>. Tratamiento de validacionesdelnegocio..............................................................................................................7|
|9<br>. Tratamientode eventos..........................................................................................................................................8|
|1<br>0. Operatoria.............................................................................................................................................................8|
|1<br>1. Manejotransaccional............................................................................................................................................9|
|1<br>2. DirecciónURL.........................................................................................................................................................9|
|1<br>3. Sitio de consulta y canaldeatención...................................................................................................................9|
|1<br>4. Errores Generales..............................................................................................................................................10|
|1<br>5. Autenticación......................................................................................................................................................10|
|1<br>6. Operaciones........................................................................................................................................................11|
|1. generarRemito..............................................................................................................................................12|
|2. emitirRemito..................................................................................................................................................20|
|3. autorizarRemitoTitular.................................................................................................................................23|
|4. confirmarRecepcionMercaderia..................................................................................................................25|
|5. modificarConductor......................................................................................................................................28|
|6. informarContingencia..................................................................................................................................31|
|7. consultarRemito............................................................................................................................................34|
|8. consultarTiposComprobante.......................................................................................................................37|
|9. consultarTiposEmbalaje...............................................................................................................................39|



2 

|10.|consultarCodigosDomicilio........................................................................................................................41|
|---|---|
|11.|consultarPaises...........................................................................................................................................43|
|12.|consultarPuntosEmision............................................................................................................................45|
|1<br>3.|consultarTiposEstado.................................................................................................................................47|
|1<br>4.|convalidarEmisor........................................................................................................................................49|
|1<br>5.|consultarUnidadesMedida........................................................................................................................51|
|1<br>6.|consultarTiposMercaderia.........................................................................................................................53|
|1<br>7.|consultarRemitosEmisor...........................................................................................................................54|
|1<br>8.|consultarRemitosTitular............................................................................................................................57|
|1<br>9.|consultarRemitosReceptor........................................................................................................................61|
|2<br>0. <br>|consultarTiposContingencia......................................................................................................................64<br>|
|2<br>1.|consultarTipostitular..................................................................................................................................66|
|2<br>2.|consultarEstadosRemito............................................................................................................................68|
|2<br>3. <br>|corregirConvalidacionEmisor....................................................................................................................70<br>|
|2<br>4.|confirmarExportacionMercaderia............................................................................................................71|
|2<br><br>5.|consultarAduanas.......................................................................................................................................74|
|2<br>6.|consultarRedesOperativasTrenes............................................................................................................76|
|2<br><br>7.|Dummy........................................................................................................................................................79|
|17. Def|inición de tiposdedatos...............................................................................................................................80|
|a.Simpl|eTypes............................................................................................................................................................80|
|a.Comp|lexType..........................................................................................................................................................81|
|i. A|uthRequestType...........................................................................................................................................81|
|ii.|EmitirRemitoType..........................................................................................................................................81|
|iii.|RemitoReturnType.......................................................................................................................................82|
|iv.|RemitoBaseType..........................................................................................................................................83|
|v.|ReceptorComplexType.................................................................................................................................83|
|vi.|ReceptorNacionalComplexType.................................................................................................................84|
|vii.|ReceptorExtranjeroComplexType.............................................................................................................84|
|viii.|ViajeType.....................................................................................................................................................84|
|ix.|TramoComplexType....................................................................................................................................85|
|x.|FerroviarioType.............................................................................................................................................85|
|xi.|AutomotorType............................................................................................................................................85|
|xii.|TransporteNacionalComplexType............................................................................................................86|
|xiii.|TransporteExtranjeroComplexType........................................................................................................86|
|xiv.|AutorizarRemitoTitularType.....................................................................................................................86|
|xv.|AutorizarRemitoType..................................................................................................................................86|
|xvi.|ArrayCodigoDescripcionesType...............................................................................................................87|
|xvii|. ArrayCodigoDescripcionStringType........................................................................................................87|
|xvii|i. ArrayCodigosDescripcionesStringType.................................................................................................87|
|xix.|MercaderiaOrdenCantidadType..............................................................................................................87|
|xx.|ArrayItemsRemitoType...............................................................................................................................87|
|xxi.|ArrayHistorialRemitoType.........................................................................................................................87|
|xxii|. modificarConductorType.........................................................................................................................88|
|xxii|i. ConvalidaRechazoReceptorType...........................................................................................................88|
|xxi|v. informarContingenciaType.....................................................................................................................88|
|18. An|exo...................................................................................................................................................................88|
|a. Aclar|aciones yDefiniciones..................................................................................................................................88|
|b. Abre|viaturas..........................................................................................................................................................88|



3 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0004-00.png)


# **Introducción** 

# 1. Objetivo 

Brindar la información necesaria para desarrollar un cliente del Webservices para Remitos de Azúcar. 

# 2. Funcionalidad 

Comprende desde la definición del WSDL hasta las validaciones de negocio que realizará cada servicio. 

El presente WS permite llevar a cabo las siguientes operaciones: 

- Generar Remitos 

- Autorizar/Rechazar el Remito por el Titular o el Depositario de la mercadería 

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

   - Tipos Mercadería 

   - Redes Operativas Trenes 

   - `o` Aduanas 

####  dummy 

Este documento debe complementarse con el documento relativo al SERVICIO DE AUTENTICACION DE CONTRIBUYENTES DE ARCA y Resoluciones Generales que norman los proyectos pertinentes. 

# 3. Estructura general del mensaje de Respuesta (response) 

Los mensajes de respuesta que se transmiten tienen implementado el sub elemento opcional <Header>, que se contempla en la estructura SOAP. En este webservice se utiliza para brindar información contextual relacionada con el proceso del mensaje. El procesamiento de dicha 

4 

información no es obligatoria en los respectivos clientes, pero contribuye con información contextual de procesamiento que es de utilidad ante posibles eventualidades. 

Ejemplo de mensaje de respuesta en el ambiente de Homologación. 

<?xml version='1.0' encoding='UTF-8'?> <S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.arca.wsremazucar/RemAzucarService/"> <ambiente>Testing - vii</ambiente> <fecha>2017-06-22T17:49:06.970-03:00</fecha> </info> </S:Header> </S:Body> 

. . . 

Ejemplo de mensaje de respuesta en el ambiente de Producción. 

<?xml version='1.0' encoding='UTF-8'?> <S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.arca.wsremazucar/RemAzucarService/"> <ambiente>Produccion - bus</ambiente> <fecha>2017-06-22T17:49:06.970-03:00</fecha> </info> </S:Header> </S:Body> 

. . . 

# 4. Tratamiento de errores 

En este WS existen tres tipos de errores que hacen que se genere un rechazo a los requerimientos del cliente, los mismos son: Errores Excepcionales, Errores de Formato y Errores de negocio. 

# 5. Tratamiento de errores excepcionales 

Los errores excepcionales serán del tipo descriptivo y tendrán el siguiente tratamiento: 

<S:Envelope xmlns:S= "http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:Fault xmlns:ns2="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ns3="http://www.w3.org/2003/05/soap-envelope"> <faultcode>ns3: Receiver</faultcode> <faultstring>[wscommon_007] La firma no corresponde al token enviado.</faultstring> </ns2:Fault> </S:Body> 

5 

donde: 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0006-01.png)


Describe al error que se generó al procesar la solicitud. 

Los errores excepcionales incluyen también errores de estructura (ej: tags sin cerrar, con nombres incorrectos o en orden incorrecto) y de tipos de datos. 

# 6. Tratamiento de errores por validaciones de formato 

El tratamiento de errores originados por validaciones de formato (definido en los diferentes tipos de datos), para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> ….. <arrayErroresFormato> <codigoDescripcionString> <codigo>string</codigo> <descripcion>string</descripcion> </codigoDescripcionString> </arrayErroresFormato> 

#### Donde: 

<arrayErroresFormato> es del tipo ArrayCodigosDescripcionesStringType que es un array de <codigoDescripcionString> 

**<codigoDescripcionString> Campo Descripción** Código Código de error descripción Descripción del error 

Cabe aclarar que, de no superar alguna de las validaciones de formato, el WS devolverá el arrayErroresFormato y no continuará con las validaciones de negocio, por lo cual no existirá el elemento arrayErrores. Son excluyentes. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> … <arrayErroresFormato> <codigoDescripcionString> <codigo>cvc-datatype-valid.1.2.1</codigo> <descripcion>'?' no es un valor válido para un tipo de dato entero.</descripcion> /codigoDescripcionString> codigoDescripcionString> codigo>cvc-type.3.1.3</codigo> descripcion>El valor '?' en el elemento 

</codigoDescripcionString> 

... <arrayErroresFormato> 

6 

# 7. Tratamiento de errores por validaciones del negocio. 

El tratamiento de errores originados por validaciones del negocio, para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“ http://ar.gob.arca.wsremazucar/RemAzucarService/”> <soapenv:Header/> <soapenv:Body> 

… <resultado>string</resultado> <errores> <codigoDescripcion> <codigo>string<codigo> <descripcion>string</descripcion> </codigoDescripcion> </errores> … 

#### Donde: 

<errores> es del tipo ArrayCodigosDescripcionesType que es un array de <codigoDescripcion> 

**Campo Descripción** codigo Código de error descripcion Descripción del error 

# 8. Tratamiento de validaciones del negocio. 

Las observaciones tendrán lugar cuando alguna validación del negocio no sea superada y esta no implique el rechazo de la operación, es decir la misma será aprobada con observaciones. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“ http://ar.gob.arca.wsremazucar/RemAzucarService/”> <soapenv:Header/> <soapenv:Body> 

… <observaciones> <codigoDescripcion> <codigo>string</codigo> <descripcion>string</descripcion> </codigoDescripcion> </observaciones> … 

#### Donde: 

|<observaciones> es del tipo ArrayCodigosDescripcionesType que es un array de <codigoDescripcion>|
|---|
|**Campo**<br>**Descripción**|
|Código de error<br>codigo|
|Descripción del error<br>descripcion|



7 

# 9. Tratamiento de eventos 

Los eventos programados se informarán en respuesta a los diferentes métodos disponibles enel presente WS y tendrán el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“ http://ar.gob.arca.wsremazucar/RemAzucarService/”> <soapenv:Header/> <soapenv:Body> … <evento> <codigo>string</codigo> <descripcion>string</descripcion> </evento> … </soapenv:Body> donde: 

|**Campo**|**Descripción**|
|---|---|
|codigo|Código de error|
|descripcion|Descripción del error|



<eventos> es del tipo CodigoDescripcionType 

# 10. Operatoria 

El Web Service para Remitos Electrónicos de Azúcar permite administrar los comprobantes para el traslado automotor de Azúcar y subproductos derivados de la faena de bovinos y porcinos. Para poder generar remitos electrónicos se deberán declarar previamente los puntos de emisión correspondientes, a través del servicio denominado “Administración de Puntos de Venta y Domicilios”, en la opción “ABM Puntos de Venta/Emisión”. Los nuevos puntos de emisión se deberán dar de alta para el sistema “Remito Electrónico Webservices” y elegir un domicilio de entre los domicilios comerciales declarados en el “Sistema Registral”. 

Los depósitos a utilizar en la operatoria serán aquellos domicilios que se encuentren previamente declarados en el Sistema Registral como domicilio de tipo comercial. Los perfiles que intervienen en el Remito Electrónico de azúcar son: 

Emisor: Es quien confecciona y emite un remito. Es propietario (Titular) de la mercadería que se va a remitir (desde un depósito propio o de un tercero); o bien es quien posee en un depósito propio la mercadería de un tercero que se va atrasladar. Titular: Es el propietario de la mercadería que se va a transportar. Puede ser que el emisor del remito sea también el titular de la mercadería. Solamente cuando el emisor no sea el titular, este último debe acceder al sistema para autorizar el remito que se va a emitir. Receptor: Es el destinatario de la mercadería. Una vez emitido el remito, debe Registrar la recepción de la mercadería indicando la 

8 

Aceptación Total, Parcial o el Rechazo de la mercadería del remito recibido. 

9 

Se establecen distintos tipos de titularidad de la mercadería: 

Propia: para el traslado de mercadería propia a un receptor determinado. 

Producto por contrato de maquila: para el traslado de mercadería cuando se posee un contrato de maquila o de depósito de maquila, cuando el productor agropecuario se obligue a suministrar, al procesador o industrial, materia prima con el derecho de participar sobre él o los productos finales resultantes. Tercero por servicio de fasón: sujeto que adquiere la mercadería, la manda a procesar a una planta de terceros (mediante un sistema de fasón). 

# 11. Manejo transaccional 

Si no se obtiene respuesta luego de la invocación de un método, puede haber ocurrido un error de comunicación (corte de conexión, timeout, etc.) De ser así puede ocurrir que el request no llegue a los servidores de ARCA o que llegue y se emita una respuesta, pero la misma no llegue al cliente. Si se invoca a un método para solicitar la Generación de un Remito y no se obtiene respuesta, puede volver a enviar el mismo remito con el mismo <idReq> o puede utilizar los métodos de consulta de Remito para verificar si se ha Generado/Emitido. Si se invocan otros métodos que implican cambios de datos en el remito y no se obtiene respuesta, deberá utilizarse los métodos de consultas previstos 

# 12. Dirección URL 

Este servicio se llama en entorno de homologación desde: <u>https://fwshomo.arca.gov.ar/wsremazucar/RemAzucarService</u> 

Para visualizar el WSDL en entorno de homologación: <u>https://fwshomo.arca.gov.ar/wsremazucar/RemAzucarService?wsdl</u> 

Este servicio se llama en entorno de producción desde: <u>https://serviciosjava.arca.gob.ar/wsremazucar/RemAzucarService</u> 

Nota: el URL precedente es al cual se conectará la aplicación cliente, no es una URL para ser ingresado en un navegador Web. 

# 13. Sitio de consulta y canal de atención 

Para consultas acerca de la arquitectura de Web Services, autenticación y autorización dirigirse a http://www.arca.gob.ar/ws 

10 

Las consultas sobre aspectos técnicos del WS deberán ser remitidas a la cuenta sri@arca.gob.ar. Para su mejor tratamiento, se solicita detallar en el asunto la denominación del WS y ambiente de que se trate (Producción y Homologación), como así también adjuntar request y response. Para consultas propias del negocio o normativas, contactarse mediante el sitio: https://serviciosweb.arca.gob.ar/consultas 

# 14. Errores Generales 

|Código de Error|Validación<br>i|Aplica a|
|---|---|---|
|3070|Operación no permitida|VIOLACION DE ACCESO A<br>OPERACIÓN|
|500|Error [nro. ticket]: si el<br>problema persiste<br>consulte con el<br>administrador o<br>reintente más tarde|Error general en la<br>aplicación|



# 15. Autenticación 

Para utilizar cualquiera de los métodos disponibles en el presente WS se deberá remitir la información obtenida del WS de Autenticación y Autorización (WSAA) resultante del proceso de autenticación, mediante el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“ http://ar.gob.arca.wsremazucar/RemAzucarService/”> <soapenv:Header/> <soapenv:Body> <...Request> <authRequest> <token>string</token> <sign>string</sign> <cuitRepresentada>long</cuitRepresentada> </authRequest> . . . </...Request> 

|<<br>authRequest><br>es<br>del<br>tip<br>**Campo / Grupo**|o<br>AuthRequestType.<br>Contie<br>**Descripción**|n<br>e la<br>información<br>refere<br>**Obligatorio**|nte<br>a<br> la autenticación<br>**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto<br>por el WSAA||String||
|sign|Signature<br>devuelta por el<br>WSAA||String||



11 

|cuitRepresentada|CUIT de la<br>Contribuyente|Long|11|
|---|---|---|---|
||representada o<br>emisora|||



Se validará en todos los casos que la CUIT solicitante se encuentre entre sus representados. El Token y el Sign remitidos deberán ser válidos y no estar vencidos. 

De no superarse algunas de las situaciones descriptas anteriormente retornará un error del tipo excepcional. 

Recordar que para poder consumir el WSAA es necesario obtener un certificado digital desde clave fiscal, y asociarlo al ws “Web Service de azúcar”. 

Al momento de solicitar un Ticket de Acceso por medio del WSAA tener en cuenta que debe enviar el tag service con el valor "wsremazucar". 

Para más información deberá redirigirse a los manuales www.arca.gob.ar/ws. 

# 16. Operaciones 

Se aplican los siguientes métodos: 

- Generar Remitos (generarRemito) 

- Emitir Remitos (emitirRemito) 

- Autorizar remito titular (autorizarRemitoTitular) 

- Confirmar recepción mercadería(confirmarRecepcionMercaderia) 

- Modificar conductor(modificarConductor) 

- Informar contingencias (informarContingencia) 

- Consultar remitos (consultarRemito) 

- Consultar tipos de comprobante (ConsultarTiposComprobante) 

- Consulta tipos de Embalaje (consultarTiposEmbalaje) 

- Consultar códigos de domicilio (consultarCodigosDomicilio) 

- Consultar Países (consultarPaises) 

- Consultar Puntos de Emisión (consultarPuntosEmision) 

- Consultar Tipos de estados (consultarTiposEstado) 

- Convalidar Emisor (convalidarEmision) 

- Consultar Unidades de medida (consultarUnidadesMedida) 

- Consultar remitos Rol emisor (consultarRemitosEmisor) 

- Consultar remitos Rol titular (consultarRemitosTitular) 

- Consultar Remitos Rol Receptor (consultarRemitosReceptor) 

- Consultar Tipos de Contingencia (consultarTiposContingencia) 

- Consultar Tipos de Titular(consultarTipostitular) 

- Consultar Estados Remito (consultarEstadosRemito) 

- Corregir Convalidación Rol Emisor (corregirConvalidacionEmisor) 

- Confirmar Exportación de Mercadería (confirmarExportacionMercaderia) 

- Consultar Redes Operativas de Trenes (consultarRedesOperativasTrenes) 

- Consultar Tipos de Mercadería (consultarTiposMercaderia) 

- Consultar Aduanas (consultarAduanas) 

12 

- dummy (dummy) 

13 

### 1. generarRemito 

Mediante este método se podrán informar los datos necesarios para la generación de un remito nuevo. Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se genera el remito según los datos informados. Si el Emisor no es el Titular de la Mercadería el remito quedará Pendiente de Autorizar por el Titular. Si el Emisor es el Titular y la mercadería se remite desde un depósito de un tercero el remito quedará Pendiente de Autorizar. Si el Emisor es Titular de laMercadería y se remite desde un depósito propio el remito será Emitido. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la generación. 

Mensaje de Solicitud 

#### **Esquema** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0014-06.png)


#### **Donde:** 

<generarRemitoRequest> es del tipo <GenerarRemitoRequestType> 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0014-09.png)


14 

Contiene la información de autenticación y datos para la generación del Remito **.** 

|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|authRequest|Contiene información referida a la<br>autenticación|**S**|AuthRequestType|**--**|
|idReqCliente|Número que utiliza el cliente para identificar de<br>manera única el pedido de generación del remito,<br>el mismo debe ser único por Punto de Emisión. Su<br>principal uso es evitar la generación repetida ante<br>un envío por error del<br>mismo comprobante.|**S**|IdReqSimpleType|**--**|
|remito|Contiene los datos necesarios para iniciar la<br>generación del Remito|**S**|RemitoBaseType|**--**|



#### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <idReqCliente>?</idReqCliente> <remito> <!--Optional:--> <esEntregaMostrador>?</esEntregaMostrador> <puntoEmision>?</puntoEmision> <!--Optional:--> <cuitTitularMercaderia>?</cuitTitularMercaderia> <tipoTitularMercaderia>?</tipoTitularMercaderia> <!--Optional:--> <numeroMaquila>?</numeroMaquila> <!--Optional:--> <cuitProductorContrato>?</cuitProductorContrato> <!--Optional:--> <cuitAutorizadoRetirar>?</cuitAutorizadoRetirar> <receptor> <cuitPaisReceptor>?</cuitPaisReceptor> <!--You have a CHOICE of the next 2 items at this level--> <receptorNacional> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <codDomReceptor>?</codDomReceptor> </receptorNacional> <receptorExtranjero> <denominacionReceptor>?</denominacionReceptor> <domicilioReceptor>?</domicilioReceptor> <cuitDespachante>?</cuitDespachante> <codigoAduana>?</codigoAduana> <!--Optional:--> <numeroFactura>?</numeroFactura> 

15 

<kmDistancia>?</kmDistancia> <!--1 or more repetitions:--> <tramo> <!--You have a CHOICE of the next 3 items at this level--> <ferroviario> <redOperativa>?</redOperativa> <cuitOperador>?</cuitOperador> <numeroLocomotora>?</numeroLocomotora> </ferroviario> <automotor> <codPaisTransportista>?</codPaisTransportista> <!--You have a CHOICE of the next 2 items at this level--> <transporteNacional> <cuitTransportista>?</cuitTransportista> <cuitConductor>?</cuitConductor> </transporteNacional> <transporteExtranjero> <denomTransportista>?</denomTransportista> <idImpositivo>?</idImpositivo> <cedulaConductor>?</cedulaConductor> <nombreConductor>?</nombreConductor> <apellidoConductor>?</apellidoConductor> </transporteExtranjero> <dominioVehiculo>?</dominioVehiculo> <!--Optional:--> <dominioAcoplado>?</dominioAcoplado> </automotor> <ducto>?</ducto> </tramo> </viaje> <arrayMercaderias> <!--1 or more repetitions:--> <mercaderia> <anioZafra>?</anioZafra> <cantidad>?</cantidad> <tipoProducto>?</tipoProducto> <unidadMedida>?</unidadMedida> <tipoEmbalaje>?</tipoEmbalaje> </mercaderia> </arrayMercaderias> <!--Optional:--> <importeCot>?</importeCot> <!--Optional:--> 

#### Mensaje de Respuesta 

#### **Esquema** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0016-03.png)


<generarRemitoResponse> es del tipo <GenerarRemitoResponseType> que contiene el elemento generarRemitoReturn del tipo RemitoReturnType 

16 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Long**|
|---|---|---|---|---|
|generarRemitoReturn|Resultado de la solicitud|S|RemitoReturnType|**--**|



#### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoResponse> <generarRemitoReturn> <resultado>?</resultado> <!--Optional:--> <remitoDatosAutorizacion> <!--Optional:--> <codigoRemito>?</codigoRemito> <!--Optional:--> <nroComprobante>?</nroComprobante> <idTipoComprobante>?</idTipoComprobante> <!--Optional:--> <codigoAutorizacion>?</codigoAutorizacion> <!--Optional:--> <fechaEmision>?</fechaEmision> <fechaVencimiento>?</fechaVencimiento> <estado>?</estado> </remitoDatosAutorizacion> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> 

17 

#### **Validaciones** 

|Campo / concepto|Código<br>de Error|Request<br>Validación|No es superada|
|---|---|---|---|
|Mercadería|7100|La unidad de medida debe ser Kg.|Rechaza|
|Mercadería|7101|La unidad de medida debe ser Lt.|Rechaza|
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



18 

|CUIT AUTORIZADO<br>(tipo titular =<br>productor)|7013|La CUIT ingresada no posee declarado<br>domicilio fiscal electrónico|Rechaza|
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



19 

|DOMICILIO<br>RECEPTOR|7019|No se han encontrado datos del domicilio<br>del receptor|Rechaza|
|---|---|---|---|
|ID. REQUEST|151|El ID de request [id. Request] ya existe para<br>el punto de emisión [nro. punto emisión]|Rechaza|
|FECHA INICIO DE<br>VIAJE|140|La fecha de inicio del viaje no puede ser<br>anterior a hoy|Rechaza|
|FECHA INICIO DE<br>VIAJE|141|La fecha de inicio del viaje no puede ser<br>posterior a la fecha de entrega|Rechaza|
|EMISIÓN DEL<br>REMITO|120|Se encuentra otra transacción activa<br>operando sobre los datos informados|Rechaza|
|EMISIÓN DEL<br>REMITO|130|La fecha del comprobante no se<br>corresponde con la del próximo a autorizar|Rechaza|
|CÓDIGO DE<br>ADUANA|7015|Valor informado inválido|Rechaza|
|NÚMERO DE<br>MAQUILA|7008|El contrato ingresado no concuerda con un<br>contrato registrado en ARCA|Rechaza|



#### **Ejemplos** 

#### Ejemplo de request y response para un remito genérico 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token……</token> <sign>….</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> <idReqCliente>434343333</idReqCliente> <remito> <esEntregaMostrador>N</esEntregaMostrador> <puntoEmision>1</puntoEmision> <cuitTitularMercaderia>20287531894</cuitTitularMercaderia> <tipoTitularMercaderia>1</tipoTitularMercaderia> <!--Optional:--> <numeroMaquila>23233323232</numeroMaquila> <cuitProductorContrato>20287531894</cuitProductorContrato> <cuitAutorizadoRetirar>20287531894</cuitAutorizadoRetirar> <receptor> <cuitPaisReceptor>55000002002</cuitPaisReceptor> <!--You have a CHOICE of the next 2 items at this level--> <receptorNacional> <cuitReceptor20111111112</cuitReceptor> <!--Optional:--> <codDomReceptor>1</codDomReceptor> 

20 

<viaje> <fechaInicioViaje2019-11-27</fechaInicioViaje> <!--Optional:--> <kmDistancia>100</kmDistancia> <!--1 or more repetitions:--> <tramo> <automotor> <codPaisTransportista>200</codPaisTransportista> <transporteNacional> <cuitTransportista>20222222223</cuitTransportista> <cuitConductor>20333333334</cuitConductor> </transporteNacional> <dominioVehiculo>AAAAAAA</dominioVehiculo> <dominioAcoplado>AAAAAAB</dominioAcoplado> </automotor> </tramo> </viaje> <arrayMercaderias> <!--1 or more repetitions:--> <mercaderia> <anioZafra>2018</anioZafra> <cantidad>10</cantidad> <tipoProducto>1</tipoProducto> <unidadMedida>1</unidadMedida> <tipoEmbalaje>1</tipoEmbalaje> </mercaderia> </arrayMercaderias> <!--Optional:--> <importeCot>115.55</importeCot> <!--Optional:--> <comentarios>?</comentarios> 

#### Response retornado: 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.arca.wsremazucar/RemAzucarService/"> <ambiente>Testing - SS6 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-11-27 17:31:28</fecha> </info> </S:Header> <S:Body> <ns2:generarRemitoResponse xmlns:ns2="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <generarRemitoReturn> <resultado>A</resultado> <remitoDatosAutorizacion> <codigoRemito>8732</codigoRemito> <nroComprobante>69</nroComprobante> <idTipoComprobante>997</idTipoComprobante> <codigoAutorizacion>39484000071322</codigoAutorizacion> <fechaEmision>2019-11-27-03:00</fechaEmision> <fechaVencimiento>2019-12-01-03:00</fechaVencimiento> <estado>EMI</estado> </remitoDatosAutorizacion> </generarRemitoReturn> </ns2:generarRemitoResponse> 

21 

### 2. emitirRemito 

Mediante este método se podrán emitir Remitos que se encuentren en estado Pendiente de Emitir. 

Al momento de emitir se pueden actualizar los datos del viaje: Cuit del Transportista, Cuit del Conductor, datos del vehículo, fecha de inicio de viaje y cantidad de km. de distancia. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se emite el Remito solicitado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la emisión. 

#### **Mensaje de Solicitud** 

#### Esquema 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0022-08.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0022-09.png)


#### Donde: 

<emitirRemitoRequest> es del tipo EmitirRemitoRequestType. Contiene los datos necesarios para la emisión del remito. 

|Campo/Grupo|Descripción|Oblig.|Tipo|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|emitirRemito|Codigo de remito generado por ARCA,<br>que se quiere emitir|S|EmitirRemitoType|



#### Request Completo 

22 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:emitirRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <emitirRemito> <codigoRemito>?</codigoRemito> <conductor> <!--You have a CHOICE of the next 2 items at this level--> <conductorNacional> <cuitConductor>?</cuitConductor> </conductorNacional> <conductorExtranjero> <cedulaConductor>?</cedulaConductor> <nombreConductor>?</nombreConductor> <apellidoConductor>?</apellidoConductor> </conductorExtranjero> </conductor> <dominioVehiculo>?</dominioVehiculo> <!--Optional:--> <dominioAcoplado>?</dominioAcoplado> <fechaInicioViaje>?</fechaInicioViaje> </emitirRemito> 

#### **Mensaje de Respuesta** 

#### Esquema 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0023-03.png)


<emitirRemitoResponse> es del tipo <emitirRemitoResponseType> que contiene el elemento emitirRemitoReturn del tipo RemitoReturnType 

#### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:emitirRemitoResponse> 

23 

- <emitirRemitoReturn> <resultado>?</resultado> <!--Optional:--> <remitoDatosAutorizacion> <!--Optional:--> <codigoRemito>?</codigoRemito> <!--Optional:--> <nroComprobante>?</nroComprobante> <idTipoComprobante>?</idTipoComprobante> <!--Optional:--> <codigoAutorizacion>?</codigoAutorizacion> <!--Optional:--> <fechaEmision>?</fechaEmision> <fechaVencimiento>?</fechaVencimiento> <estado>?</estado> 

- </remitoDatosAutorizacion> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> 

- </codigoDescripcion> 

- </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> 

- </codigoDescripcionString> 

- </arrayErroresFormato> 

#### **Validaciones** 

|||Request||
|---|---|---|---|
|Campo / concepto|Código<br>de Error|Validación|No es superada|
|FECHA INICIO DE<br>VIAJE|140|La fecha de inicio del viaje no puede ser<br>anterior a hoy|Rechaza|
|FECHA INICIO DE<br>VIAJE|141|La fecha de inicio del viaje no puede ser<br>posterior a la fecha de entrega|Rechaza|
|EMISIÓN DEL<br>REMITO|120|Se encuentra otra transacción activa<br>operando sobre los datos informados|Rechaza|
|EMISIÓN DEL<br>REMITO|130|La fecha del comprobante no se<br>corresponde con la del próximo a autorizar|Rechaza|



24 

|CUIT CHOFER<br>(mercado interno)|7000|La CUIT ingresada está limitada|Rechaza|
|---|---|---|---|



<autorizarRemitoTitularRequest> es del tipo AutorizarRemitoTitularRequestType 

### 3. autorizarRemitoTitular 

Mediante este método se puede Autorizar/Denegar la emisión de un remito que haya sido generado y se encuentre en estado “Pendiente de Autorizar por el Titular” (el dueño de la mercadería) o en estado “Pendiente de Autorizar por el Depositario” (quien tiene la mercadería en su depósito y no es quien emite el remito). 

Si el remito es Autorizado, queda Pendiente de Emisión por parte del Emisor del remito. De lo contrario quedará en estado Denegado, y ya no podrá ser modificado. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, Si el estado informado indica autorizar queda pendiente de emitir. Si el estado informado indica denegar, el remito queda en ese estado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la autorización. 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0025-09.png)


#### Donde: 

##### <autorizarRemitoTitularRequest> es del tipo AutorizarRemitoTitularRequestType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0025-12.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0025-13.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>authRequest Contiene información referida a S AuthRequestType --<br>la autenticación<br><!-- End of picture text -->

25 

|autorizarRemitoTitular|Contiene los datos necesarios<br>para iniciar la autorización del<br>Remito|S<br>AutorizarRemitoTitularType<br>**--**|
|---|---|---|



#### **Request Completo** 

- <soapenv:Envelope xmlns:soapenv= "http://schemas.xmlsoap.org/soap/envelope/" 

- xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoTitularRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> 

- </authRequest> <autorizarRemitoTitular> <codigoRemito>?</codigoRemito> <autorizar>?</autorizar> 

- </autorizarRemitoTitular> 

- </rem:autorizarRemitoTitularRequest> 

- </soapenv:Body> 

- </soapenv:Envelope> 

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0026-04.png)


<autorizarRemitoTitularResponse> es del tipo <AutorizarRemitoTitularResponseType> que contiene el elemento autorizarRemitoReturn del tipo AutorizarRemitoReturnType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0026-06.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>ResultadoSimpleType Contiene información S ResultadoSimpleType --<br>resultante de la llamada<br>autorizarRemitoTitular Contiene los datos necesarios S AutorizarRemitoTitularType --<br>para iniciar la autorizacion del<br>Remito<br><!-- End of picture text -->

#### Response Completo 

26 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoTitularResponse> <autorizarRemitoReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </autorizarRemitoReturn> 

#### **Validaciones** 

### 4. confirmarRecepcionMercaderia 

Mediante este método el Receptor debe registrar la recepción del remito, indicando uno de tres posibles estados de recepción: 

<u>Importante:</u> La recepción se podrá realizar para los remitos que se encuentren emitidos. 

- aceptación de la totalidad de la mercadería del remito 

   - aceptación de la mercadería en forma parcial 

- no aceptación (rechazo) 

Si se aceptan o se rechazan todos los ítems del remito, no es necesario enviar el array con el detalle de los ítems. 

Solamente cuando se realice una aceptación parcial del remito, se debe enviar la totalidad de los ítems con el detalle de las cantidades de mercadería aceptada. (Si de algún ítem no se recibe nada de lo remitido, la cantidad debe informarse en cero para ese ítem) 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se registra la recepción y el remito queda en el estado indicado de Aceptación Total, Parcial o No Aceptado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la actualización, el remito sigue en estado emitido con la recepción pendiente de ser registrada. 

**Mensaje de Solicitud** 

27 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0028-00.png)


Donde: 

<Request> es del tipo RequestType 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la autenticación|S|AuthRequestType|
|codigoRemito|Codigo de remito|S|Long|
|arrayMercaderiaRecibida|Mercadería Recibida|N|MercaderiaOrdenCantidadType|
|aceptaRecepcion|Indicador si acepta recepción|S|SiNoSimpleType|
|Observación|Observación|N|Texto250SimpleType|



#### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> <soapenv:Body> <rem:confirmarRecepcionMercaderiaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codigoRemito>?</codigoRemito> <!--Optional:--> <arrayMercaderiaRecibida> <!--1 or more repetitions:--> <mercaderia> <orden>?</orden> 

28 

</arrayMercaderiaRecibida> <aceptaRecepcion>?</aceptaRecepcion> <!--Optional:--> <observacion>?</observacion> </rem:confirmarRecepcionMercaderiaRequest> </soapenv:Body> 

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0029-02.png)


|Campo|Descripción|Obl|Tipo|Long|
|---|---|---|---|---|
|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S|ResultadoSimpleType|--|
|arrayErrores|Contiene los Errores y<br>su descripción|S|ArrayCodigoDescripcionStringType|--|
|arrayErroresFormato|Contiene errores de<br>Formato|S|ArrayCodigosDescripcionesStringType|--|



#### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:confirmarExportacionMercaderiaResponse> <confirmarRecepcionMercaderiaReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </confirmarRecepcionMercaderiaReturn> 

29 

#### Validaciones 

|||**Request**||
|---|---|---|---|
|**Campo / concepto **|**Código**<br>**de Error**|**Validación**|**No es superada**|
|ACEPTACIÓN DE<br>RECEPCIÓN:<br>mercadería no<br>informada|1000|Debe informar este valor|Rechaza|
|ACEPTACIÓN DE<br>RECEPCIÓN: remito<br>sin existencias<br>(contingencia con<br>pérdida de<br>mercadería)|7106|No existe mercadería para recibir|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>INFORMADA|7107|El valor debe ser mayor a 0|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>INFORMADA|7108|El valor no debe superar [cantidad emitida]|Rechaza|
|MERCADERIA -><br>ORDEN|7015|Valor informado inválido|Rechaza|
|MERCADERIA -><br>ORDEN|7022|Valor informado repetido|Rechaza|



### 5. modificarConductor 

Este método permite la modificación de los datos relacionados al viaje por cambios imprevistos en el transportista, conductor o vehículo, que pueden presentarse tras la emisión del remito. Esta modificación podrá realizarse dentro de las 24hs desde la emisión del remito siempre que el mismo no haya sido ya recepcionado. 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0030-05.png)


30 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0031-00.png)


Donde: 

<Request> es del tipo RequestType 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|modificarConductor|Datos a modificar del conductor|S|modificarConductorType|



#### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:modificarConductorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <modificarConductor> <codRemito>?</codRemito> <conductor> <!--You have a CHOICE of the next 2 items at this level--> <conductorNacional> <cuitConductor>?</cuitConductor> </conductorNacional> <conductorExtranjero> <cedulaConductor>?</cedulaConductor> <nombreConductor>?</nombreConductor> <apellidoConductor>?</apellidoConductor> </conductorExtranjero> </conductor> <!--Optional:--> <dominioVehiculo>?</dominioVehiculo> <!--Optional:--> <dominioAcoplado>?</dominioAcoplado> </modificarConductor> 

#### **Mensaje de Respuesta** 

31 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0032-00.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S|ResultadoSimpleType|**--**|
|arrayObservaciones|Observaciones|S|ArrayCodigoDescripcionesType||
|arrayErrores|Contiene los Errores y<br>su descripción|S|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores de<br>Formato|S|ArrayCodigosDescripcionesStringType|**--**|



#### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:modificarConductorResponse> <modificarConductorReturn> <resultado>?</resultado> <!--Optional:--> <arrayObservaciones> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayObservaciones> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> 

32 

|||**1.1.1.1.1**<br>Validaciones||
|---|---|---|---|
|Campo / concepto|Código<br>de Error|Validación|No es superada|
|CUIT CHOFER<br>(mercado interno)|7000|La CUIT ingresada está limitada|Rechaza|
|EL CONTRIBUYENTE|7023|Debe informar algún dato del chofer,|Rechaza|
|NO INGRESA DATOS||vehículo o acoplado||



### 6. informarContingencia 

Este método permite reportar una contingencia que impide el envío de la mercadería y realiza la anulación del remito. 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0033-04.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0033-05.png)


#### Donde: 

<Request> es del tipo RequestType 

|Campo / Grupo|Descripción|Oblig|Tipo|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|informarContigencia|Datos de la contingencia sucedida|S|informarContingenciaType|



#### Request Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> 

<rem:informarContingenciaRequest> 

33 

##### <authRequest> 

- <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> 

- </authRequest> <informarContingencia> <codigoRemito>?</codigoRemito> <tipoContingencia>?</tipoContingencia> <!--Optional:--> <arrayMercaderiaPerdida> <!--1 or more repetitions:--> <mercaderia> 

   - <orden>?</orden> <cantidad>?</cantidad> 

   - </mercaderia> 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0034-03.png)


<!-- Start of picture text -->
</arrayMercaderiaPerdida><br><observaciones>?</observaciones><br></informarContingencia><br></rem:informarContingenciaRequest><br><!-- End of picture text -->

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0034-05.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0034-06.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>Resultado Contiene S ResultadoSimpleType --<br>información<br>resultante de la<br>llamada<br>arrayErrores Contiene los Errores y S ArrayCodigoDescripcionesType --<br>su descripción<br>arrayErroresFormato Contiene errores de S ArrayCodigosDescripcionesStringType --<br>Formato<br><!-- End of picture text -->

34 

#### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:informarContingenciaResponse> <informarContingenciaReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> < < <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </informarContingenciaReturn> 

#### **Validaciones** 

|||Request||
|---|---|---|---|
|Campo / concepto|Código<br>de Error|Validación|No es superada|
|MERCADERIA -><br>CANTIDAD<br>(rectificación de<br>contingencia)|7109|El valor no debe superar los [cantidad<br>perdida de mercadería]|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>(contingencia)|7110|El valor no debe superar los [cantidad<br>remanente de mercadería]|Rechaza|
|MERCADERIA -><br>ORDEN|7015|Valor informado inválido|Rechaza|
|MERCADERÍA NO<br>INFORMADA|7016|Debe informar la mercadería|Rechaza|
|MERCADERIA -><br>ORDEN|7022|Valor informado repetido|Rechaza|



35 

### 7. consultarRemito 

Este método permite obtener los datos de un remito generado. La consulta se puede realizar por una de las tres maneras siguientes: 

- Por el código informado por ARCA al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

- Por los datos del comprobante emitido: CUIT del emisor, tipo decomprobante, punto de emisión y número de comprobante 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0036-06.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0036-07.png)


#### Donde: 

<Request> es del tipo RequestType 

|Campo /|Descripción|Oblig|Tipo|
|---|---|---|---|
|Grupo||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### Request Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> <soapenv:Body> 

<rem:consultarRemitoRequest> 

36 

- <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> 

- </authRequest> <!--Optional:--> <codRemito>?</codRemito> <!--Optional:--> <idReqCliente>?</idReqCliente> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <puntoEmision>?</puntoEmision> <!--Optional:--> <nroComprobante>?</nroComprobante> <!--Optional:--> <cuitEmisor>?</cuitEmisor> 

- </rem:consultarRemitoRequest> 

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0037-02.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>Resultado Contiene S ResultadoSimpleType --<br>información<br>resultante de la<br>llamada<br>Remito Información de N<br>remitos encontrados<br>arrayErrores Contiene los Errores y S ArrayCodigoDescripcionesType --<br>su descripción<br>arrayErroresFormato Contiene errores de S ArrayCodigosDescripcionesStringType --<br>Formato<br><!-- End of picture text -->

#### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitoResponse> <consultarRemitoReturn> <resultado>?</resultado> <!--Optional:--> <remito> 

<codRemito>?</codRemito> 

37 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0038-00.png)


</automotor> 

<ducto>?</ducto> 

38 

</tramo> 

</viaje> <arrayMercaderias> 

<!--1 or more repetitions:--> <mercaderia> 

39 

<!--Optional:--> 

</codigoDescripcionString> </arrayErroresFormato> 

</consultarRemitoReturn> 

</rem:consultarRemitoResponse> 

</soapenv:Body> 

</soapenv:Envelope> 

40 

#### **Validaciones** 

8. consultarTiposComprobante 

Este método permite obtener los códigos y la descripción para cada tipo de comprobante. 

41 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0042-01.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0042-02.png)


#### Donde: 

#### <ConsultarTiposComprobanteRequest> es del tipo ConsultarTiposComprobanteRequest RequestType 

|Campo /<br>Grupo|Descripción|Oblig|Tipo|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### Request Completo 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0042-07.png)


<!-- Start of picture text -->
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"><br><soapenv:Header/><br><soapenv:Body><br><rem:consultarTiposComprobanteRequest><br><authRequest><br><token>?</token><br><sign>?</sign><br><cuitRepresentada>?</cuitRepresentada><br></authRequest><br></rem:consultarTiposComprobanteRequest><br></soapenv:Body><br><!-- End of picture text -->

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0042-09.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0042-10.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>arrayTiposComprobante Contiene S ArrayCodigoDescripcionesType --<br>información<br>resultante de la<br>llamada<br><!-- End of picture text -->

42 

|arrayErrores|Contiene los<br>Errores y su<br>descripción|S|ArrayCodigoDescripcionesType<br>**--**|
|---|---|---|---|
|arrayErroresFormato|Contiene errores<br>de Formato|S|**--**<br>ArrayCodigosDescripcionesStringType|



#### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposComprobanteResponse> <consultarTiposComprobanteReturn> <!--Optional:--> <arrayTiposComprobante> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayTiposComprobante> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> 

### 9. consultarTiposEmbalaje 

Este método permite obtener los códigos y la descripción para cada tipo de embalaje. 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0043-06.png)


43 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0044-00.png)


#### Donde: 

##### <ConsultarCodigoDescripcionRequest> es del tipo ConsultarCodigoDescripcionRequestType 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEmbalajeRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposEmbalajeRequest> </soapenv:Body> 

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0044-07.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0044-08.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0044-09.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>arrayCodigoDescripcion Contiene S ArrayCodigoDescripcionesType --<br>información<br>resultante de la<br>llamada<br>arrayErroresFormato Contiene errores S ArrayCodigoDescripcionesType --<br>de Formato<br><!-- End of picture text -->

44 

|arrayErrores|Contiene los<br>Errores y su<br>descripción|S|ArrayCodigoDescripcionesType<br>**--**|
|---|---|---|---|



#### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEmbalajeResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> < < <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> 

### 10.consultarCodigosDomicilio 

Este método permite obtener los códigos para identificar los domicilios registrados ante esta Administración que posee la CUIT. 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0045-06.png)


45 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0046-00.png)


#### Donde: 

<ConsultarCodigosDomicilioRequest> es del tipo ConsultarCodigosDomicilioRequestType 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|cuitTitularDomicilio|Cuit del titular|S|CuitSimpleType|



#### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarCodigosDomicilioRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <cuitTitularDomicilio>?</cuitTitularDomicilio> </rem:consultarCodigosDomicilioRequest> </soapenv:Body> 

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0046-07.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0046-08.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0046-09.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>arrayDomicilios Contiene S ArrayCodigoDescripcionesType --<br>información<br>resultante de la<br>llamada<br><!-- End of picture text -->

46 

|arrayErrores|Contiene los<br>Errores y su<br>descripción|S|ArrayCodigoDescripcionesType<br>**--**|
|---|---|---|---|



47 

arrayErroresFormato Contiene errores S ArrayCodigoDescripcionesStringType **--** de Formato 

#### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarCodigosDomicilioResponse> <consultarCodigosDomicilioReturn> <!--Optional:--> <arrayDomicilios> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayDomicilios> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> 

#### **Validaciones** 

### 11.consultarPaises 

Este método permite obtener los códigos y la descripción para todos los países indentificados por esta administración. 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0048-07.png)


48 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0049-00.png)


Donde: 

<Request> es del tipo RequestType 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPaisesRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarPaisesRequest> </soapenv:Body> 

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0049-07.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0049-08.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0049-09.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>arrayPaises Contiene N ArrayPaisesType --<br>información<br>resultante de la<br>llamada<br>arrayErrores Contiene los N ArrayCodigoDescripcionesType --<br>Errores y su<br>descripción<br><!-- End of picture text -->

49 

|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesStringType<br>**--**|
|---|---|---|---|



50 

#### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPaisesResponse> <consultarCodigosPaisReturn> <!--Optional:--> <arrayPaises> <!--1 or more repetitions:--> <pais> <codigo>?</codigo> <cuit>?</cuit> <nombre>?</nombre> <tipoSujeto>?</tipoSujeto> </pais> </arrayPaises> <!--Optional:--> <arrayErrores> < < </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> 

#### **Validaciones** 

12.consultarPuntosEmision 

Este método permite obtener los Puntos de Emisión que posee la CUIT representada. 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0051-06.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0051-07.png)


51 

#### Donde: 

##### <consultarPuntosEmisionRequest> es del tipo ConsultarPuntosEmisionRequestType 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> <soapenv:Body> <rem:consultarPuntosEmisionRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarPuntosEmisionRequest> </soapenv:Body> 

#### **Mensaje de Respuesta** 

|Campo|Descripción|Obl|Tipo|Long|
|---|---|---|---|---|
|arrayPuntosEmision|Contiene<br>información<br>resultante de la<br>llamada|N|ArrayCodigoDescripcionesType|--|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|--|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesStringType|--|



#### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> <soapenv:Body> 

52 

- <consultarPuntosEmisionReturn> <!--Optional:--> <arrayPuntosEmision> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> 

- </arrayPuntosEmision> 

- <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> 

- </codigoDescripcion> 

- </arrayErrores> <!--Optional:--> <arrayErroresFormato> 

   - <!--1 or more repetitions:--> <codigoDescripcionString> 

   - <codigo>?</codigo> 

   - <descripcion>?</descripcion> 

   - </codigoDescripcionString> 

- </arrayErroresFormato> 

- </consultarPuntosEmisionReturn> 

### 13.consultarTiposEstado 

Este método permite obtener los códigos y la descripción de los estados posibles en los que puede estar un remito. 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0053-08.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0053-09.png)


#### Donde: 

<consultarTiposEstadoRequest> es del tipo ConsultarTiposEstadoRequestType 

53 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> <soapenv:Body> <rem:consultarTiposEstadoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposEstadoRequest> </soapenv:Body> 

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0054-05.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0054-06.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0054-07.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>arrayTiposEstado Contiene N ArrayCodigoDescripcionesStringType --<br>información<br>resultante de la<br>llamada<br>arrayErrores Contiene los N ArrayCodigoDescripcionesType --<br>Errores y su<br>descripción<br>arrayErroresFormato Contiene errores N ArrayCodigoDescripcionesStringType --<br>de Formato<br><!-- End of picture text -->

#### Response Completo 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0054-09.png)


<!-- Start of picture text -->
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"><br><soapenv:Header/><br><soapenv:Body><br><rem:consultarTiposEstadoResponse><br><!--Optional:--><br><consultarTiposEstadoReturn><br><!--Optional:--><br><arrayTiposEstado><br><!--1 or more repetitions:--><br><codigoDescripcionString><br><!-- End of picture text -->

54 

<descripcion>?</descripcion> </codigoDescripcionString> </arrayTiposEstado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> < < </codigoDescripcionString> </arrayErroresFormato> </consultarTiposEstadoReturn> 

### 14.convalidarEmisor 

Mediante este método el emisor puede convalidar remitos que se encuentren en estado Aceptado Parcialmente (ACP) y No aceptado (NAC). Tanto para el caso de Aceptado Parcialmente (ACP) como para el caso de No Aceptado (NAC), los remitos deberán ser convalidados por el emisor. Para el caso de que un remito sea No Convalidado (NCO), se podrá corregir su convalidación, con lo cual su estado posterior pasará a Convalidado (Ver Método: corregirConvalidacionEmisor). 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0055-04.png)


Donde: <Request> es del tipo RequestType 

55 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthRequestType|
|convalidaRechazoReceptor|Datos para la convalidación<br>del rechazo<br>del receptor|S|ConvalidaRechazoReceptorType|



#### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:convalidarEmisorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <convalidaRechazoReceptor> <codigoRemito>?</codigoRemito> <convalida>?</convalida> <!--Optional:--> <observaciones>?</observaciones> </convalidaRechazoReceptor> </rem:convalidarEmisorRequest> 

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0056-04.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0056-05.png)


|Campo|Descripción|Obl|Tipo|Long|
|---|---|---|---|---|
|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S|ResultadoSimpleType|--|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|--|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesStringType|--|



#### Response Completo 

56 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:convalidarEmisorResponse> <convalidarEmisorReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </convalidarEmisorReturn> 

### 15.consultarUnidadesMedida 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0057-03.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0057-04.png)


Donde: 

<consultartunidadesMedidaRequest> es del tipo ConsultartunidadesMedidaRequestType 

|Campo /|Descripción|Oblig|Tipo|
|---|---|---|---|
|Grupo||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



57 

#### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

- <soapenv:Header/> <soapenv:Body> <rem:consultarUnidadesMedidaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> 

- </authRequest> 

- </rem:consultarUnidadesMedidaRequest> 

- </soapenv:Body> 

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0058-04.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0058-05.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>arrayCodigoDescripcion Contiene N ArrayCodigoDescripcionesType --<br>información<br>resultante de la<br>llamada<br>arrayErrores Contiene los N ArrayCodigoDescripcionesType --<br>Errores y su<br>descripción<br>arrayErroresFormato Contiene errores N ArrayCodigoDescripcionesType --<br>de Formato<br><!-- End of picture text -->

#### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

- <soapenv:Header/> <soapenv:Body> 

- <rem:consultarUnidadesMedidaResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> 

- </codigoDescripcion> 

- </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> 

58 

<codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </codigoDescripcionReturn> </rem:consultarUnidadesMedidaResponse> 

### 16.consultarTiposMercaderia 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0059-03.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0059-04.png)


#### Donde: 

<consultarTiposMercaderiaRequest> es del tipo ConsultarTiposMercaderiaRequestType 

|Campo /|Descripción|Oblig|Tipo|
|---|---|---|---|
|Grupo||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### Request Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposMercaderiaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposMercaderiaRequest> </soapenv:Body> 

59 

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0060-01.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0060-02.png)


|Campo|Descripción|Obl|Tipo|Long|
|---|---|---|---|---|
|arrayCodigoDescripcion|Contiene<br>información<br>resultante de la<br>llamada|N|ArrayCodigoDescripcionesType|--|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|--|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|--|



### 17.consultarRemitosEmisor 

Este método permite obtener los remitos generados en el rol de emisor de la CUIT autenticada. La consulta debe realizarse para un Punto de Emisión específico e indicar un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Además la consulta puede especificar opcionalmente los filtros siguientes: 

- Tipo de Comprobante: 997 y 998 (Exp) 

- Estado de un remito: devolverá los remitos actualmente en ese estado. 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n-ésima página repitiendo los mismos parámetros de búsqueda. 

De existir datos para los filtros especificados, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método consultarRemito. 

#### **Mensaje de Solicitud** 

60 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0061-00.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0061-01.png)


Donde: 

#### **<Request>** es del tipo **RequestType** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Fechadesde|Fecha Desde|S|Date|
|Estado|Estado|S|String|
|cuitTitular|Cuit Del titular|S|CuitSimpleType|
|Cuitreceptor|Cuit del Receptor|S|CuitSimpleType|
|tipoComprobante|Tipo del comprobante|S|Short|
|Numeropagina|Numero de Pagina|S|short|



#### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> 

<soapenv:Body> <rem:consultarRemitosEmisorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <fechaDesde>?</fechaDesde> 

61 

   - <!--Optional:--> <estado>?</estado> <!--Optional:--> <cuitTitular>?</cuitTitular> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <numeroPagina>?</numeroPagina> 

- </rem:consultarRemitosEmisorRequest> 

- </soapenv:Body> 

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0062-03.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0062-04.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0062-05.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>Resultado Resultado S ResultadoSimpleType --<br>arrayCodigoDescripcion Contiene N ArrayCodigoDescripcionesType --<br>información<br>resultante de la<br>llamada<br>arrayErrores Contiene los N ArrayCodigoDescripcionesType --<br>Errores y su<br>descripción<br>arrayErroresFormato Contiene errores N ArrayCodigoDescripcionesType --<br>de Formato<br>arrayRemitos Remitos N ArrayItemsRemitoType --<br>numeroPagina Numero de S Short --<br>Pagina<br>maxpaginas Cantidad maxima S Short --<br>de paginas<br>maxRegistros Cantidad maxima S Long --<br>de registros<br><!-- End of picture text -->

#### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> 

62 

<rem:consultarTiposMercaderiaResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </codigoDescripcionReturn> 

#### **Validaciones** 

|Campo / concepto|Código<br>de Error|Validación|No es superada|
|---|---|---|---|
|Fecha desde|7017|Si informa fecha desde también debe<br>informar fecha hasta|Rechaza|
|Fecha desde|7018|La fecha desde debe ser menor o igual a la<br>fecha hasta|Rechaza|
|Fecha desde/hasta|7019|La fecha desde debe ser, como máximo, 31<br>días menor a la fecha hasta|Rechaza|
|Fecha desde/hasta|7020|La fecha desde y hasta deben pertenecer al<br>mismo año|Rechaza|
|Dependiente del<br>parametro|7021|No se han encontrado remitos que<br>coincidan con los parámetros de búsqueda|Rechaza|



### 18.consultarRemitosTitular 

Este método permite obtener los datos de un remito generado por un titular. La consulta se puede realizar por una de las tres maneras siguientes: 

- Por el código informado por ARCA al generar el remito (codRemito) 

63 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

- Por los datos del comprobante emitido: cuit del emisor, tipo de comprobante, punto de emisión y número de comprobante 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0064-03.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0064-04.png)


#### Donde: 

<consultarRemitosTitularRequest> es del tipo ConsultarRemitosTitularRequestType 

|Campo / Grupo|Descripción|Oblig|Tipo|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Fechadesde|Fecha Desde|S|Date|
|Estado|Estado|S|String|
|cuitEmisor|Cuit Del emisor|S|CuitSimpleType|
|Cuitreceptor|Cuit del Receptor|S|CuitSimpleType|
|tipoComprobante|Tipo del comprobante|S|Short|
|Numeropagina|Numero de Pagina|S|short|



#### Request Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> 

64 

- <soapenv:Body> <rem:consultarRemitosTitularRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> 

- </authRequest> <fechaDesde>?</fechaDesde> <fechaHasta>?</fechaHasta> <!--Optional:--> <estado>?</estado> <!--Optional:--> <cuitEmisor>?</cuitEmisor> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <numeroPagina>?</numeroPagina> 

- </rem:consultarRemitosTitularRequest> 

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0065-02.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>resultado Resultado S ResultadoSimpleType --<br>arrayErrores Contiene los N ArrayCodigoDescripcionesType --<br>Errores y su<br>descripción<br>arrayErroresFormato Contiene errores N ArrayCodigoDescripcionesType --<br>de Formato<br>arrayRemitos Remitos N ArrayItemsRemitoType --<br>numeroPagina Numero de S Short --<br>Pagina<br>maxpaginas Cantidad maxima S Short --<br>de paginas<br>maxRegistros Cantidad maxima S Long --<br>de registros<br><!-- End of picture text -->

65 

Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosTitularResponse> <consultarRemitosTitularReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayRemitos> <!--1 or more repetitions:--> <remito> <codigoRemito>?</codigoRemito> <estadoRemito>?</estadoRemito> <puntoEmision>?</puntoEmision> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <cuitTitularMercaderia>?</cuitTitularMercaderia> <idTipoComprobante>?</idTipoComprobante> </remito> </arrayRemitos> <numeroPagina>?</numeroPagina> <maxPaginas>?</maxPaginas> 

#### **Validaciones** 

|Campo / concepto|Código<br>de Error|Validación|No es superada|
|---|---|---|---|
|Fecha desde|7017|Si informa fecha desde también debe<br>informar fecha hasta|Rechaza|
|Fecha desde|7018|La fecha desde debe ser menor o igual a la<br>fecha hasta|Rechaza|
|Fecha desde/hasta|7019|La fecha desde debe ser, como máximo, 31<br>días menor a la fecha hasta|Rechaza|



66 

|Fecha desde/hasta|7020|La fecha desde y hasta deben pertenecer al<br>mismo año|Rechaza|
|---|---|---|---|
|Dependiente del|7021|No se han encontrado remitos que|Rechaza|
|parámetro||coincidan con los parámetros de búsqueda||



### 19.consultarRemitosReceptor 

Este método permite obtener los remitos generados donde la CUIT autenticada figura como Receptor del mismo. La consulta debe indicar el estado de la recepción por el cual se consulta: pendiente de registrar la recepción, aceptado totalmente, aceptado parcialmente o no aceptado. Además, la consulta puede especificar opcionalmente los filtros siguientes: 

- Cuit Emisor: permite filtrar por la CUIT del ciudadano que figure como emisor del remito. 

- Rango de fechas: permite indicar un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Este dato sólo se toma para filtrar aquellosremitos ya recibidos (aceptados o rechazados) considerando la fecha de recepción informada. 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n-ésima página repitiendo los mismos parámetros de búsqueda. 

De existir datos para los filtros especificados, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método consultarRemito. 

#### a. **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0067-08.png)


67 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0068-00.png)


#### Donde: 

<Request> es del tipo RequestType 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Fechadesde|Fecha Desde|S|Date|
|Fechahasta|Fecha Hasta|S|Date|
|Estado|Estado|S|EstadoRemReceptorSimpleType|
|Cuitemisor|Cuit del emisor|S|CuitSimpleType|
|tipoComprobante|Tipo del comprobante|S|Short|
|Numeropagina|Numero de Pagina|S|short|



#### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosReceptorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <fechaDesde>?</fechaDesde> <fechaHasta>?</fechaHasta> <!--Optional:--> <estado>?</estado> <!--Optional:--> <cuitEmisor>?</cuitEmisor> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <numeroPagina>?</numeroPagina> </rem:consultarRemitosReceptorRequest> 

68 

#### **Mensaje de Respuesta** 

|Campo<br>resultado|Descripción<br>Resultado|Obl<br>S|Tipo<br>ResultadoSimpleType|Long<br>--|
|---|---|---|---|---|
|arrayErrores<br>arrayErroresFormato<br>arrayRemitos<br>numeroPagina<br>maxpaginas|Contiene los<br>Errores y su<br>descripción<br>Contiene errores<br>de Formato<br>Remitos<br>Numero de<br>Pagina<br>Cantidad maxima|N<br>N<br>N<br>S<br>S|ArrayCodigoDescripcionesType<br>ArrayCodigoDescripcionesType<br>ArrayItemsRemitoType<br>Short<br>Short|--<br>--<br>--<br>--<br>--|
||de paginas||||
|maxRegistros|Cantidad maxima<br>de registros|S|Long|--|



#### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosReceptorResponse> <consultarRemitosReceptorReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> < < < <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayRemitos> 

69 

   - <estadoRemito>?</estadoRemito> 

   - <puntoEmision>?</puntoEmision> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <cuitTitularMercaderia>?</cuitTitularMercaderia> <idTipoComprobante>?</idTipoComprobante> 

   - </remito> 

- </arrayRemitos> <numeroPagina>?</numeroPagina> <maxPaginas>?</maxPaginas> <maxRegistros>?</maxRegistros> 

- </consultarRemitosReceptorReturn> 

- </rem:consultarRemitosReceptorResponse> 

#### **Validaciones** 

|Campo / concepto|Código<br>de Error|Validación|No es superada|
|---|---|---|---|
|Fecha desde|7017|Si informa fecha desde también debe<br>informar fecha hasta|Rechaza|
|Fecha desde|7018|La fecha desde debe ser menor o igual a la<br>fecha hasta|Rechaza|
|Fecha desde/hasta|7019|La fecha desde debe ser, como máximo, 31<br>días menor a la fecha hasta|Rechaza|
|Fecha desde/hasta|7020|La fecha desde y hasta deben pertenecer al<br>mismo año|Rechaza|
|Dependiente del<br>parametro|7021|No se han encontrado remitos que<br>coincidan con los parámetros de búsqueda|Rechaza|



### 20.consultarTiposContingencia 

Este método permite obtener los códigos y la descripción para cada tipo de contingencia que puede reportar. 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0070-08.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0070-09.png)


70 

Donde: 

##### <consultarTiposContingenciaRequest> es del tipo ConsultarTiposContingenciaRequestType 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> <soapenv:Body> <rem:consultarTiposContingenciaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposContingenciaRequest> </soapenv:Body> 

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0071-07.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0071-08.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>arrayCodigoDescripcion Resultado N ArrayCodigoDescripcionesType --<br>arrayErrores Contiene los N ArrayCodigoDescripcionesType --<br>Errores y su<br>descripción<br>arrayErroresFormato Contiene errores N ArrayCodigoDescripcionesType --<br>de Formato<br><!-- End of picture text -->

#### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

- <soapenv:Header/> <soapenv:Body> 

<rem:consultarTiposContingenciaResponse> 

71 

<!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> < < < 

- <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> 

- </arrayErroresFormato> 

- <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> 

- </codigoDescripcion> 

- </arrayErrores> 

- </codigoDescripcionReturn> 

### 21.consultarTipostitular 

Este método permite obtener los códigos y la descripción para cada tipo de de titular posible para operar. 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0072-05.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0072-06.png)


#### Donde: 

<Request> es del tipo RequestType 

72 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> <soapenv:Body> <rem:consultarTiposTitularRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </rem:consultarTiposTitularRequest> </soapenv:Body> 

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0073-05.png)


|Campo|Descripción|Obl|Tipo|Long|
|---|---|---|---|---|
|arrayCodigoDescripcion|Resultado|N|ArrayCodigoDescripcionesType|--|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|--|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|--|



#### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposTitularResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--Zero or more repetitions:--> 

73 

- <descripcion>?</descripcion> </codigoDescripcion> 

- </arrayErroresFormato> 

- <!--Optional:--> <arrayErrores> 

- <!--Zero or more repetitions:--> <codigoDescripcion> 

- <codigo>?</codigo> <descripcion>?</descripcion> 

- </codigoDescripcion> 

- </arrayErrores> 

- </codigoDescripcionReturn> 

- </rem:consultarTiposTitularResponse> 

### 22.consultarEstadosRemito 

Este método permite obtener los estados por los cuales pasó un remito generado. La consulta se puede realizar por una de las tres maneras siguientes: 

- Por el código informado por ARCA al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado unPunto de Emisión 

- Por los datos del comprobante emitido: cuit del emisor, tipo de comprobante, punto de emisión y número de comprobante 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0074-15.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0074-16.png)


Donde: 

<Request> es del tipo RequestType 

|Campo /<br>|Descripción|Oblig|Tipo|
|---|---|---|---|
|Grupo||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|codRemito|Codigo de remito a consultar|S|long|



#### Request Completo 

74 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

- <soapenv:Header/> <soapenv:Body> <rem:consultarEstadosRemitoRequest> <authRequest> 

   - <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> 

- </authRequest> <codRemito>?</codRemito> 

- </rem:consultarEstadosRemitoRequest> 

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0075-05.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0075-06.png)


<!-- Start of picture text -->
Campo Descripción Obl Tipo Long<br>arrayEstadosRemito Resultado S ArrayHistorialRemitoType --<br>arrayErrores Contiene los N ArrayCodigoDescripcionesType --<br>Errores y su<br>descripción<br>arrayErroresFormato Contiene errores N ArrayCodigoDescripcionesType --<br>de Formato<br><!-- End of picture text -->

#### Response Completo 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0075-08.png)


<!-- Start of picture text -->
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"><br><soapenv:Header/><br><soapenv:Body><br><rem:consultarEstadosRemitoResponse><br><consultarEstadosRemitoReturn><br><arrayEstadosRemito><br><!--Zero or more repetitions:--><br><historialAcciones><br><fecha>?</fecha><br><estado>?</estado><br><activo>?</activo><br></historialAcciones><br></arrayEstadosRemito><br><!--Optional:--><br><arrayErroresFormato><br><!--1 or more repetitions:--><br><codigoDescripcionString><br><codigo>?</codigo><br><descripcion>?</descripcion><br><!-- End of picture text -->

75 

<arrayErrores> 

<!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </consultarEstadosRemitoReturn> </rem:consultarEstadosRemitoResponse> </soapenv:Body> 

### 23.corregirConvalidacionEmisor 

Mediante este método el emisor puede corregir la convalidación, Por ejemplo: para el caso de un remito que no fue convalidado: No Convalidado (NCO), en este caso, se podrá corregir su convalidación, con lo cual su estado posterior pasará a Convalidado. 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0076-05.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0076-06.png)


#### Donde: 

<Request> es del tipo RequestType 

|Campo /|Descripción|Oblig|Tipo|
|---|---|---|---|
|Grupo||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Códigoremito|Codigo de remito a consultar|S|long|



#### Request Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:CorregirConvalidacionEmisorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> 

76 

<codRemito>?</codRemito> </rem:CorregirConvalidacionEmisorRequest> </soapenv:Body> </soapenv:Envelope> 

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0077-02.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0077-03.png)


|Campo|Descripción|Obl|Tipo|Long|
|---|---|---|---|---|
|Resultado|Resultado|N|ResultadoSimpleType|--|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|--|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|--|



#### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

- <soapenv:Header/> 

<soapenv:Body> <rem:corregirConvalidacionEmisorResponse> <convalidarEmisorReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> 

</convalidarEmisorReturn> 

#### **Validaciones** 

77 

### 24.confirmarExportacionMercaderia 

Método similar a recepción de mercadería que solo puede ser utilizado cuando el receptor no es del país. Dicha confirmación solo puede realizarla el emisor. 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0078-03.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0078-04.png)


#### Donde: 

<confirmarRecepcionMercaderiaRequest> es del tipo ConfirmarRecepcionMercaderiaRequestType 

|Campo / Grupo|Descripción|Oblig|Tipo|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la autenticación|S|AuthRequestType|
|codRemito|Codigo de remito|S|Long|
|arraymercaderiaRecibida|Array de mercadeira recibida|S|mercaderiaOrdenCantidadType|
|AceptaRecepcion|Indicador si acepto|S|SiNoSimpleType|
|Observación|Observación|S|Texto250SimpleType|



#### Request Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:confirmarExportacionMercaderiaRequest> <authRequest> 

78 

<sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> 

<codigoRemito>?</codigoRemito> <!--Optional:--> <arrayMercaderiaRecibida> 

<!--1 or more repetitions:--> <mercaderia> <orden>?</orden> <cantidad>?</cantidad> </mercaderia> 

</arrayMercaderiaRecibida> 

<aceptaRecepcion>?</aceptaRecepcion> <!--Optional:--> <observacion>?</observacion> </rem:confirmarExportacionMercaderiaRequest> 

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0079-06.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0079-07.png)


|Campo|Descripción|Obl|Tipo|Long|
|---|---|---|---|---|
|Resultado|Resultado|N|ResultadoSimpleType|--|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|--|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|--|



#### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:confirmarExportacionMercaderiaResponse> <confirmarRecepcionMercaderiaReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> 

<!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </confirmarRecepcionMercaderiaReturn> </rem:confirmarExportacionMercaderiaResponse> </soapenv:Body> 

#### **Validaciones** 

|||Request||
|---|---|---|---|
|Campo / concepto|Código<br>de Error|Validación|No es superada|
|ACEPTACIÓN DE<br>RECEPCIÓN:<br>mercadería no<br>informada|1000|Debe informar este valor|Rechaza|
|ACEPTACIÓN DE<br>RECEPCIÓN: remito<br>sin existencias<br>(contingencia con<br>pérdida de<br>mercadería)|7106|No existe mercadería para recibir|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>INFORMADA|7107|El valor debe ser mayor a 0|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>INFORMADA|7108|El valor no debe superar [cantidad emitida]|Rechaza|
|MERCADERIA -><br>ORDEN|7015|Valor informado inválido|Rechaza|
|MERCADERIA -><br>ORDEN|7022|Valor informado repetido|Rechaza|



### 25.consultarAduanas 

Permite consultar las aduanas registradas en esta administración federal. 

80 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0081-01.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0081-02.png)


#### Donde: 

#### <Request> es del tipo RequestType 

|Campo /|Descripción|Oblig|Tipo|
|---|---|---|---|
|Grupo||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### Request Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> <soapenv:Body> <rem:consultarAduanasRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </rem:consultarAduanasRequest> </soapenv:Body> 

#### **Mensaje de Respuesta** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0081-10.png)


81 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0082-00.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayCodigoDescripcion|Resultado|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores de<br>Formato|N|ArrayCodigoDescripcionesType|**--**|



#### Response Completo 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0082-03.png)


<!-- Start of picture text -->
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"><br><soapenv:Header/><br><soapenv:Body><br><rem:consultarAduanasResponse><br><codigoDescripcionReturn><br><!--Optional:--><br><arrayCodigoDescripcion><br><!--Zero or more repetitions:--><br><codigoDescripcion><br><codigo>?</codigo><br><descripcion>?</descripcion><br></codigoDescripcion><br></arrayCodigoDescripcion><br><!--Optional:--><br><arrayErroresFormato><br><!--Zero or more repetitions:--><br><codigoDescripcion><br><codigo>?</codigo><br><descripcion>?</descripcion><br></codigoDescripcion><br></arrayErroresFormato><br><<br><<br><codigo>?</codigo><br><descripcion>?</descripcion><br></codigoDescripcion><br></arrayErrores><br><!-- End of picture text -->

#### **Validaciones** 

|||Request||
|---|---|---|---|
|Campo / concepto|Código<br>de Error|Validación|No es superada|



82 

### 26.consultarRedesOperativasTrenes 

Permite consultar las redes operativas de trenes. 

#### **Mensaje de Solicitud** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0083-03.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0083-04.png)


#### Donde: 

<Request> es del tipo RequestType 

|Campo /<br>Grupo|Descripción|Oblig|Tipo|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### Request Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> 

- <soapenv:Header/> <soapenv:Body> <rem:consultarRedesOperativasTrenesRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> 

- </rem:consultarRedesOperativasTrenesRequest> 

- </soapenv:Body> 

#### **Mensaje de Respuesta** 

83 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0084-00.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0084-01.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayCodigoDescripcion|Resultado|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores de<br>Formato|N|ArrayCodigoDescripcionesType|**--**|



#### Response Completo 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRedesOperativasTrenesResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> 

84 

### 27.Dummy 

Permite verificar el funcionamiento del presente WS. 

#### **Mensaje de Solicitud** 

#### Esquema 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"> <soapenv:Header/> <soapenv:Body/> 

</soapenv:Envelope> 

#### **Mensaje de Respuesta** 

#### Retorna el resultado de la verificación de los elementos principales de infraestructura del servicio. 

#### Esquema 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0085-09.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0085-10.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0085-11.png)


<!-- Start of picture text -->
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:tab="http://ar.gob.arca.wsremazucar/RemAzucarService/"><br><soapenv:Header/><br><soapenv:Body><br><tab:dummyResponse><br><return><br><appserver> string </appserver><br><authserver> string </authserver><br><dbserver> string </dbserver><br></return><br></tab:dummyResponse><br></soapenv:Body><br><!-- End of picture text -->

#### Donde: 

#### <dummyResponse> detalla el resultado de la validación, contiene los siguientes campos: 

#### <dummyResponse> 

|Campo/Grupo|Detalle|Obligatorio|Tipo|
|---|---|---|---|
|appserver|Servidor de aplicaciones|S|string|
|authserver|Servidor de base de datos|S|string|
|dbserver|Servidor de autenticacion|S|string|



85 

#### **Ejemplos** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"> <soapenv:Header/> <soapenv:Body/> </soapenv:Envelope> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser="http://ar.gob.arca.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <ser:dummyResponse> <appserver>OK</appserver> <authserver>OK</authserver> <dbserver>OK</dbserver> </ser:dummyResponse> </soapenv:Body> 

# 17. Definición de tipos de datos 

## a. Simple Types 

|**Type**|**Tipo de dato**<br>**primitivo**|Restricción|
|---|---|---|
|AutorizacionSimpleType|string|**A **= aprueba el remito.<br>**D **= deniega el remito**.**|
|CuitSimpleType|long|Longitud 11.|
|EstadoRecepcionSimpleType|string|**ACE **= remito aceptado totalmente (se acepta toda<br>la mercadería remitida)<br>**ACP **= remito aceptado parcialmente (se acepta<br>parte de la mercadería remitida)<br>**NAC **= remito no aceptado (no se acepta nada de la<br>mercadería<br> <br>remitida)|
|EstadoRemitoSimpleType|string|Puede tomar valores de 3 caracteres. Se<br>obtienen con la consulta de Tipos Estado<br>Remito|
|IdReqSimpleType|long|Valor mínimo permitido 1<br>Valor máx. permitido 999999999999999|
|CantidadSimpleType|decimal|Valor mínimo permitido 0<br>Valor<br> <br>máx.<br> <br>permitido<br> <br>999999.99|
|NumeroRemitoSimpleType|long|Puede tomar los valores comprendidos en el<br>intervalo desde 1 hasta 99999999|
|OrdenSimpleType|int|Valor mínimo permitido 1<br>Valor<br> <br>máx.<br> <br>permitido<br> <br>9999|
|PuntoEmisionSimpleType|short|Puede tomar los valores comprendidos en el<br>intervalo desde 1 hasta 99999|
|ResultadoSimpleType|string|**A**: Aprobado, **O**:<br>Observado, **R**:<br>Rechazado|
|RolAutorizadorSimpleType|string|Roles posibles para un autorizador<br>**TIT **= Titular<br>**DEP **= Depositario|
|Texto250SimpleType|string|Texto hasta 250 caracteres.|
|SiNoSimpleType|string|**S**: Si,<br>**N**: No|



86 

# a. Complex Type 

### i. AuthRequestType 

Contiene la información referente a la autenticación 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0087-03.png)


|**Campo / Grupo**|**Descripción**|**Obl**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto<br>por el WSAA|S|string|--|
|Sign|Signature<br>devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT del<br>Contribuyente<br>representado|S|CuitSimpleType|11|



### ii. EmitirRemitoType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0087-06.png)


|**Campo / Grupo**|**Descripción**|**Obl**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|codigoRemito||S|long|15|
|Conductor||N|String7simpleType|--|
|dominioVehiculo||N|String7simpleType|--|
|DominioAcoplado||N|String7simpleType|--|
|fechaInicioViaje||N|Date||



87 

iii. RemitoReturnType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0088-01.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0088-02.png)


<!-- Start of picture text -->
Campo / Grupo Descripción Obl Tipo<br>Resultado S ResultadoSimpleType<br>remitoDatosAutorizacion N RemitoDatosAutorizacionType<br>arrayErrores N ArrayCodigoDescripcionesType<br>arrayerroresFormato N ArraycodigosDescripcionesStringType<br><!-- End of picture text -->

88 

### iv. RemitoBaseType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0089-01.png)


### v. ReceptorComplexType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0089-03.png)


89 

### vi. ReceptorNacionalComplexType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0090-01.png)


### vii. ReceptorExtranjeroComplexType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0090-03.png)


### viii. ViajeType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0090-05.png)


90 

### ix. TramoComplexType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0091-01.png)


### x. FerroviarioType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0091-03.png)


### xi. AutomotorType 

91 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0092-00.png)


xii. TransporteNacionalComplexType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0092-02.png)


xiii. TransporteExtranjeroComplexType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0092-04.png)


xiv. AutorizarRemitoTitularType 

92 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0093-00.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0093-01.png)


<!-- Start of picture text -->
xv. AutorizarRemitoType<br><!-- End of picture text -->


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0093-02.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0093-03.png)


<!-- Start of picture text -->
xvi. ArrayCodigoDescripcionesType<br>xvii. ArrayCodigoDescripcionStringType<br>xviii. ArrayCodigosDescripcionesStringType<br>xix. MercaderiaOrdenCantidadType<br>xx. ArrayItemsRemitoType<br><!-- End of picture text -->


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0093-04.png)


93 

xxi. ArrayHistorialRemitoType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0094-01.png)


### xxii. modificarConductorType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0094-03.png)


### xxiii. ConvalidaRechazoReceptorType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0094-05.png)


### xxiv. informarContingenciaType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR-v2_0_6.pdf-0094-07.png)


# 18. Anexo 

   - a. Aclaraciones y Definiciones 

- (1) No se especifica la longitud del atributo token y del atributo sign porque es variable y depende de la respuesta del WSAA. 

- (2) Formato para el tipo de dato date es: AAAA-MM-DD, sin uso horario. 

- (3) El separador de decimales es el punto “.” 

- (4) El método de redondeo a utilizar es Round Half Even. 

94 

## b. Abreviaturas 

- (1) WSDL: Web Services Description Language. 

- (2) WS: WebServices. 

- (3) WSREMAZUCAR: Webservices para remitos de Azúcar. 

95 

