---
source_pdf: remitoElecCarnico__Manual_Desarrollador_WSREMCARNE v3_2.pdf
pages: 123
---

> **Fuente original:** [remitoElecCarnico__Manual_Desarrollador_WSREMCARNE v3_2.pdf](../../assets/pdf/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE%20v3_2.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0001-00.png)


# **REMITO ELECTRONICO CARNICO** 

**WEB SERVICE RemCarneService** 

**Remito de Carnes y subproductos derivados de la faena de bovinos y porcinos** 

**Manual para el Desarrollador** 

**Versión 3.2** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0002-00.png)


### **Historial de modificaciones** 

|**Ver**|**Fecha**|**Edición**|**Descripción**|
|---|---|---|---|
|2.0|28-11-2018|SDG SIT/DIF|Versión inicial del documento|
|3.0|15-02-2019|SDG SIT/DIF|Se establecen distintos tipos de movimiento de<br>mercadería, y por ello se modifica la estructura de<br>RemitoType. Se agrega el elemento tipoMovimiento y se<br>modifica la obligatoriedad del resto de los datos<br>Se elimina el elemento caracterReceptor y se agrega la<br>categoriaReceptor<br>Se modifican nombres de elementos para aportar<br>claridad en la operatoria:<br>datosAutorizaciondatosEmision codRemRedestinar<br>codRemRedestinado idClienteidReq<br>Se agregan request de ejemplos para generarRemito<br>Se detallan validaciones efectuadas sobre los elementos<br>del remito, de acuerdo al tipo de movimiento que se<br>indique al generarRemito<br>Se agregan métodos de consulta de remitos<br>Se establece un nuevo detalle de ítems para el<br>remito, y por ello se modifica la estructura de<br>MercaderiaType. Se elimina la unidadMedida, y la<br>cantidad se abre en cantidad de kilos y unidades.|




![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0003-00.png)


|3.1<br>30-04-2019|SDG SIT/DIF|Se habilita el domicilio fiscal como domicilio de destino de<br>la mercadería, y como domicilio de origen solamente en<br>caso de enviarse desde un depositario.<br>El domicilio fiscal será identificado con código “0” (cero)<br>Para indicar que se utiliza el domicilio fiscal en la<br>generación de un remito, el elemento que indica el código<br>de domicilio se debe informar con el valor “0” (cero), si se<br>envía otro valor en dicho elemento el mismo debe<br>corresponder a un domicilio comercial.<br>Si se remite desde el domicilio del emisor, es decir sin<br>utilizar un depositario, el domicilio de origen es<br>el asociado al punto de emisión y debe ser un<br>domicilio comercial.<br>Esta modificación afecta las validaciones y valores<br>enviados/devueltos en:<br>Método generarRemito<br>-<br>elemento codDomOrigen (se informa<br>obligatoriamente al indicar cuitDepositario)<br>elemento codDomDestino<br>-<br>Método consultarRemito<br>-<br>-<br>elemento codDomOrigen<br>elemento codDomDestino<br>Método consultarCodigosDomicilio<br>elemento código<br>-|
|---|---|---|



**_ObjetivoObjetiv_** 

### **Contenido** 

|1<br>6|
|---|
|1.1<br>Objetivo..................................................................................................................................6|
|1.1.1<br>Funcionalidad.................................................................................................................6|
|Estructura general del mensaje deRespuesta(response)......................................................7<br><br>1<br><br>.2<br>|
|Tratamientodeerrores.............................................................................................................8<br>1<br>.3|
|1<br>.3.1<br>Tratamiento deerroresexcepcionales.............................................................................8<br>|
|1<br>Tratamiento de errores en elWSpor validacionesdeformato..........................................8<br>.3.2|
|1<br>Tratamiento de errores por validacionesdel negocio...................................................11<br>.3.3|
|1<br>Tratamiento de observaciones validacionesdelnegocio...............................................12<br>.3.4<br>|
|1.4<br>Tratamientodeeventos..........................................................................................................13|
|1.5<br>Operatoria............................................................................................................................14|
|1.6<br>Manejo transaccional...........................................................................................................15|
|2<br>Web Services deNegocio..............................................................................................................16|
|2<br>.1<br>DireccionesURL...................................................................................................................16|
|2<br>Sitio de consulta y canaldeatención.....................................................................................16<br>.2|
|2<br>Validaciones sobre laEntidadinformante..............................................................................16<br>.3|
|2<br>Autenticación........................................................................................................................16<br>.4|
|2<br>Operaciones.........................................................................................................................18<br>.5|
|2<br>.5.1<br>Operaciones a realizar según la RGdeaplicación........................................................18|
|2<br>.5.2<br>GenerarRemito.............................................................................................................19|
|2.5.2.1<br>Mensaje deSolicitud................................................................................................19|
|2.5.2.2<br>Mensaje deRespuesta.............................................................................................22|
|2.5.2.3<br>EjemplosGenerar Remito........................................................................................24|
|2.5.2.4<br>Validaciones............................................................................................................32|
|2.5.3<br>AutorizarRemito...........................................................................................................35|
|2.5.3.1<br>Mensaje deSolicitud................................................................................................35|
|2.5.3.2<br>Mensaje deRespuesta.............................................................................................36|
|2.5.3.3<br>EjemploAutorizarRemito..........................................................................................38|
|2.5.3.4<br>Validaciones............................................................................................................39<br>|
|2<br>.5.4<br>AnularRemito...............................................................................................................39|
|2<br>.5.4.1<br>Mensaje deSolicitud................................................................................................39|
|2<br>.5.4.2<br>Mensaje deRespuesta.............................................................................................40|
|2<br>.5.5<br>EmitirRemitos...............................................................................................................43|
|2<br>.5.5.1<br>Mensaje deSolicitud................................................................................................43<br>|
|2<br>.5.5.2<br>Mensaje deRespuesta.............................................................................................44|
|2<br>.5.6<br>RegistrarRecepción......................................................................................................46|
|2<br>.5.6.1<br>Mensaje deSolicitud................................................................................................46|
|2<br>.5.6.2<br>Mensaje deRespuesta.............................................................................................48|
|2<br><br>.5.7<br>ModificarViaje...............................................................................................................51|
|2<br>.5.7.1<br>Mensaje deSolicitud................................................................................................51|
|2<br>.5.7.2<br>Mensaje deRespuesta.............................................................................................52|
|2<br>.5.8<br>InformarContingencia...................................................................................................55|
|2<br>.5.8.1<br>Mensaje deSolicitud................................................................................................55|
|2<br>.5.8.2<br>Mensaje deRespuesta.............................................................................................56<br>|
|2<br>.5.9<br>Consultar ÚltimoRemitoEmitido...................................................................................59|
|2.5.9.1<br>Mensaje deSolicitud................................................................................................59|



**_ObjetivoObjetiv_** 

|2.5.9.2<br>Mensaje deRespuesta.............................................................................................60<br>2<br>.5.10<br>ConsultarRemito..........................................................................................................61|
|---|
|2<br>5101MdSliid61|
|... ensaje eoctu................................................................................................|
|2<br>.5.10.2 Mensaje deRespuesta.............................................................................................62|
|2<br>.5.11<br>ConsultarRemitos Emisor............................................................................................63|
|2<br><br>.5.11.1 Mensaje deSolicitud................................................................................................63<br>|
|2<br>.5.11.2 Mensaje deRespuesta.............................................................................................65<br><br>|
|2<br>.5.12<br>ConsultarRemitos Autorizador.....................................................................................65|
|2<br>.5.12.1 Mensaje deSolicitud................................................................................................66<br>|
|2<br>.5.12.2 Mensaje deRespuesta.............................................................................................67|
|2<br>.5.13<br>ConsultarRemitos Receptor.........................................................................................68|
|2<br>.5.13.1 Mensaje deSolicitud................................................................................................68|
|2<br>.5.13.2 Mensaje deRespuesta.............................................................................................70<br><br>|
|2<br>.5.14<br>Consultar Estados deunRemito...................................................................................70|
|2<br>.5.14.1 Mensaje deSolicitud................................................................................................71|
|2<br>.5.14.2 Mensaje deRespuesta.............................................................................................72|
|2<br>.5.15<br>ConsultarCódigos Domicilio.........................................................................................73|
|2<br>.5.15.1 Mensaje deSolicitud................................................................................................73|
|2<br>.5.15.2 Mensaje deRespuesta.............................................................................................74|
|2<br>.5.16<br>Consultar PuntosdeEmisión.........................................................................................76|
|2<br>.5.16.1 Mensaje deSolicitud................................................................................................76|
|2<br>.5.16.2 Mensaje deRespuesta.............................................................................................77|
|2<br>.5.17<br>ConsultarTipos Comprobante......................................................................................78|
|2<br>.5.17.1 Mensaje deSolicitud................................................................................................78|
|1<br>.1.1.1<br>Mensaje deRespuesta.............................................................................................79<br>|
|2<br>.5.18<br>ConsultarTipos Contingencia.......................................................................................81<br><br>|
|2<br>.5.18.1 Mensaje deSolicitud................................................................................................81|
|1<br>.1.1.2<br>Mensaje deRespuesta.............................................................................................81|
|2<br>.5.19<br>Consultar TiposCategoríaEmisor.................................................................................84|
|2<br>.5.19.1 Mensaje deSolicitud................................................................................................84|
|1<br>.1.1.3<br>Mensaje deRespuesta.............................................................................................85|
|2<br>.5.20<br>Consultar TiposCategoríaReceptor..............................................................................87|
|2<br>.5.20.1 Mensaje deSolicitud................................................................................................87|
|1<br>.1.1.4<br>Mensaje deRespuesta.............................................................................................87|
|2<br><br>.5.21<br>ConsultarTipos Estado.................................................................................................89|
|2<br>.5.21.1 Mensaje deSolicitud................................................................................................89|
|1<br>.1.1.5<br>Mensaje deRespuesta.............................................................................................90|
|2<br>.5.22<br>ConsultarGrupos Carne...............................................................................................92|
|2<br><br>.5.22.1 Mensaje deSolicitud................................................................................................92<br><br>|
|1<br>.1.1.6<br>Mensaje deRespuesta.............................................................................................92|
|2<br><br>.5.23<br>ConsultarTipos Carne..................................................................................................95|
|2<br>.5.23.1 Mensaje deSolicitud................................................................................................95|
|1<br>.1.1.7<br>Mensaje deRespuesta.............................................................................................96<br><br>|
|2<br>.5.24<br>Dummy.........................................................................................................................98|
|2.5.24.1 Mensaje deSolicitud................................................................................................98|
|2.5.24.2 Mensaje deRespuesta.............................................................................................98|
|2.5.24.3Ejemplopara“Dummy”..............................................................................................99|
|<br>2.5.25<br>Generar RemitonoCategorizado................................................................................100|
|2<br>.5.25.1 Mensaje deSolicitud..............................................................................................100|
|2<br><br>.5.25.2MensajedeRespuesta...........................................................................................103|
|<br>2526<br>ConsultarProvincias105|
|..<br>...................................................................................................<br>2<br>.5.26.1 Mensaje deSolicitud..............................................................................................105|
|2<br><br>.5.26.2 Mensaje deRespuesta...........................................................................................106|
|3<br>Definición de tiposdedatos..........................................................................................................108<br><br><br>|
|3<br>.1<br>SimpleTypes.......................................................................................................................108|
|3<br>ComplexType.....................................................................................................................109<br>.2|
|3<br>AclaracionesyDefiniciones.................................................................................................122<br>.3|
|3<br>Abreviaturas.......................................................................................................................123<br>.4|



**_ObjetivoObjetiv_** 

## **1** 

### **_1.1 Objetivo_** 

Brindar la información necesaria para desarrollar un cliente del Web Service para Remitos de Carne. 

###### **1** 

#### **.1.1 Funcionalidad** 

Comprende desde la definición del WSDL hasta las validaciones de negocio que realizará cada servicio. 

El presente WS permite llevar a cabo las siguientes operaciones: 

- Generar Remitos 

- Autorizar/Rechazar el Remito por el Titular o el Depositario de la Mercaderia 

- Anular Remito no Emitido 

- Emitir Remitos 

- Registrar la Recepción de la Mercaderia (Confirmar/Rechazar) 

- Informar Contingencia 

- Modificar Viaje 

- Consultar: 

   - Último Remito Emitido 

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

   - Grupos de Carne 

   - `o` Tipos de Carne 

- dummy 

Este documento debe complementarse con el documento relativo al SERVICIO DE AUTENTICACION DE CONTRIBUYENTES DE ARCA y Resoluciones Generales que norman los proyectos pertinentes. 

**_Estructura general del mensaje de Respuesta_** 

### **_1.2 Estructura general del mensaje de Respuesta (response)_** 

Los mensajes de respuesta que se transmiten tienen implementado el subelemento opcional <Header>, que se contempla en la estructura SOAP. En este webservice se utiliza para brindar información contextual relacionada con el proceso del mensaje. El procesamiento de dicha información no es obligatoria en los respectivos clientes, pero contribuye con información contextual de procesamiento que es de utilidad ante posibles eventualidades. 

Ejemplo de mensaje de respuesta en el ambiente de Testing 

<?xml version='1.0' encoding='UTF-8'?> <S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> **<S:Header>** 

**<info xmlns="https://ar.gob.arca.** <u>wsremcarne/RemCarneService</u> **<u>/"></u> <ambiente>Testing - vii</ambiente> <fecha>2017-06-22T17:49:06.970-03:00</fecha> </info> </S:Header>** </S:Body> . . . </S:Body> 

Ejemplo de mensaje de respuesta en el ambiente de Producción <?xml version='1.0' encoding='UTF-8'?> <S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> **<S:Header> <info xmlns="https://ar.gob.arca.** <u>wsremcarne/RemCarneService</u> **<u>/"></u> <ambiente>Produccion - bus</ambiente> <fecha>2017-06-22T17:49:06.970-03:00</fecha> </info> </S:Header>** </S:Body> . . . </S:Body> 

**_Tratamiento de errores excepcionalesTratamiento de errores_** 

### **_1.3 Tratamiento de errores_** 

En este WS existen tres tipos de errores que hacen que se genere un rechazo a los requerimientos del cliente, los mismos son: Errores Excepcionales, Errores de Formato y Errores de Negocio. 

###### **1** 

**.3.1 Tratamiento de errores excepcionales** 

Los errores excepcionales serán del tipo descriptivo y tendrán el siguiente tratamiento: 

<S:Envelope xmlns:S= "http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:Fault xmlns:ns2="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ns3="http://www.w3.org/2003/05/soap-envelope"> <faultcode>ns3: Receiver</faultcode> <faultstring>[wscommon_007] La firma no corresponde al token enviado.</faultstring> </ns2:Fault> </S:Body> (ejemplo) 

donde: 

**<faultstring>** es del tipo string 

Describe al error que se generó al procesar la solicitud. 

Los errores excepcionales incluyen también errores de estructura (ej: tags sin cerrar, con nombres incorrectos o en orden incorrecto) y de tipos de datos. 

###### **1** 

**.3.2 Tratamiento de errores en el WS por validaciones de formato** 

El tratamiento de errores originados por validaciones de formato (definido en los diferentes tipos de datos), para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/ " xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService /"> <soapenv:Header/> <soapenv:Body> 

<arrayErroresFormato> <codigoDescripcionString> 

**_Tratamiento de errores en el WS por validaciones de formatoTratamiento de errores excepcionales_** 

<codigo>string</codigo> <descripcion>string</descripcion> </codigoDescripcionString> </arrayErroresFormato> 

###### Donde: 

<arrayErroresFormato> es del tipo <u>ArrayCodigosDescripcionesStringType</u> que es un array de <codigoDescripcionString> 

|**<codigoDescripcionString>**|
|---|
|**Campo**<br>**Descripción**|
|Código<br>Código de error|
|descripción<br>Descripción del error|



Cabe aclarar que, de no superar alguna de las validaciones de formato, el WS devolverá el arrayErroresFormato y no continuará con las validaciones de negocio, por lo cual no existirá el elemento arrayErrores. Son excluyentes. 

<soapenv:Envelope xmlns:soapenv= "http://schemas.xmlsoap.org/soap/envelope/ " xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService /"> <soapenv:Header/> <soapenv:Body> 

<arrayErroresFormato> <codigoDescripcionString> <codigo>cvc-datatype-valid.1.2.1</codigo> <descripcion>'?' no es un valor válido para un tipo de dato entero.</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>cvc-type.3.1.3</codigo> <descripcion>El valor '?' en el elemento ' cuitTitularMercaderia' no es válido.</descripcion> </codigoDescripcionString> ... <arrayErroresFormato> 

… (Ejemplo) 

**_Tratamiento de errores en el WS por validaciones de formatoTratamiento de_** 

**_errores excepcionales_** 

**_Tratamiento de errores por validaciones del negocio.Tratamiento de errores excepcionales_** 

**1** 

**.3.3 Tratamiento de errores por validaciones del negocio.** 

El tratamiento de errores originados por validaciones del negocio, para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelop e/" xmlns:ser=“ http://ar.gob.arca.wsremcarne/RemCarneService/”> <soapenv:Header/> <soapenv:Body> 

… <resultado> **string** </resultado> <errores> <codigoDescripcion> <codigo> **string** <codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </errores> … </soapenv:Body> 

Donde: 

**<errores>** es del tipo ArrayCodigosDescripcionesType que es un array de **<codigoDescripcion>** 

###### **<codigoDescripcion>** 

|**Campo**|**Descripción**|
|---|---|
|codigo|Código de error|
|descripcion|Descripción del error|



**_Tratamiento de observaciones validaciones del negocio.Tratamiento de errores excepcionales_** 

**1** 

#### **.3.4 Tratamiento de observaciones validaciones del negocio.** 

Las observaciones tendrán lugar cuando alguna validación del negocio no sea superada y esta no implique el rechazo de la operación, es decir la misma será aprobada con observaciones. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelop e/" xmlns:ser=“ http://ar.gob.arca.wsremcarne/RemCarneService/”> <soapenv:Header/> <soapenv:Body> … <observaciones> <codigoDescripcion> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </observaciones> … </soapenv:Body> 

donde: 

**<observaciones** > es del tipo ArrayCodigosDescripcionesType que es un array de **<codigoDescripcion>** 

|**<co**|**digoDescripcion>**|
|---|---|
|**Campo**|**Descripción**|
|codigo|Código de observación|
|descripcion|Descripción de la observación|



**_Tratamiento de eventosManejo_** 

### **_1.4 Tratamiento de eventos_** 

Los eventos programados se informarán en respuesta a los diferentes métodos disponibles en el presente WS y tendrán el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“ http://ar.gob.arca.wsremcarne/RemCarneService/”> <soapenv:Header/> <soapenv:Body> … <evento> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </evento> … </soapenv:Body> </soapenv:Envelope> 

donde: 

**<eventos** > es del tipo CodigoDescripcionType 

|**Campo**|**Descripción**|
|---|---|
|codigo|Código de evento. Único para un<br>evento dado.|
|descripcion|Detalle del mensaje que se<br>transmite|



**_OperatoriaManejo_** 

### **_1.5 Operatoria_** 

El Web Service para Remitos Electrónicos de Carne permite administrar los comprobantes para el traslado automotor de carnes y subproductos derivados de la faena de bovinos y porcinos. Para poder generar remitos electrónicos se deberán declarar previamente los puntos de emisión correspondientes, a través del servicio denominado “Administración de Puntos de Venta y Domicilios”, en la opción “ABM Puntos de Venta/Emisión”. Los nuevos puntos de emisión se deberán dar de alta para el sistema “Remito Electrónico Web Services” y elegir un domicilio de entre los domicilios comerciales declarados en el “Sistema Registral”. 

Los depósitos a utilizar en la operatoria serán aquellos domicilios que se encuentren previamente declarados en el Sistema Registral como domicilio de tipo comercial. 

Los perfiles que intervienen en el Remito Electrónico Cárnico son: 

- Emisor: Es quien confecciona y emite un remito. Es propietario (Titular) de la mercadería que se va a remitir (desde un depósito propio o de un tercero); ó bien es quien posee en un depósito propio la mercadería de un tercero quese va a trasladar. 

- Titular: Es el propietario de la mercadería que se va a transportar. Puede ser que el emisor del remito sea también el titular de la mercadería. Solamente cuando el emisor no sea el titular, este último debe acceder al sistema para autorizar el remito que se va a emitir. 

- Depositario: Es quien posee en depósito la mercadería que se va a remitir, pero no confecciona el remito, solamente autoriza el remito que un Emisor Titular confeccionó. Este rol va a existir cuando el Emisor Titular de la mercadería va a remitirla desde el depósito de un tercero (que es el Depositario). 

Receptor: Es el destinatario de la mercadería. 

Una vez emitido el remito, debe Registrar la recepción de la mercadería indicando la Aceptación Total, Parcial o el Rechazo de la mercadería del remito recibido. 

Se establecen distintos tipos de movimiento de mercadería: 

Envío Común : para el traslado de mercadería a un receptor determinado. 

Reparto: para el traslado de mercadería cuando no se posee un Receptor definido previamente. Este movimiento deberá completarse generando los movimientos de Redestino necesarios a fin de especificar el destino de la mercadería incluída en este remito de Reparto. 

Retiro en Planta: para el traslado de mercadería que el Receptor retira en el domicilio del Emisor. 

Redestino: movimiento que permite especificar el destino de la mercadería que haya sido rechazada por el receptor (en caso de que la misma no haya vuelto al emisor), y el destino de la mercadería incluída en un remito de Reparto. Es decir, que los redestinos estarán relacionados a remitos rechazados, aceptados parcialmente o remitos de reparto. 

**_Manejo transaccionalManejo_** 

### **_1.6 Manejo transaccional_** 

Si no se obtiene respuesta luego de la invocación de un método, puede haber ocurrido un error de comunicación (corte de conexión, timeout, etc.) De ser así puede ocurrir que el request no llegue a los servidores de ARCA o que llegue y se emita una respuesta pero la misma no llegue al cliente. 

Si se invoca a un método para solicitar la Generación de un Remito y no se obtiene respuesta, puede volver a enviar el mismo remito con el mismo <idReq> o puede utilizar los métodos de consulta de Remito para verificar si se ha Generado/Emitido. Si se invocan otros métodos que implican cambios de datos en el remito y no se obtiene respuesta, deberá utilizarse los métodos de consultas previstos 

**_Tratamiento de observaciones validaciones del negocio.Tratamiento de observaciones validaciones del negocio._** 

## **2 Web Services de Negocio** 

### **_2.1_ Direcciones URL** 

Este servicio se llama en Testing desde: <u>https://fwshomo.arca.gov.ar/wsremcarne/RemCarneService</u> 

Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web. 

###### Para visualizar el WSDL en Testing: <u>https://fwshomo.arca.gov.ar/wsremcarne/RemCarneService?wsdl</u> 

###### Este servicio se llama en Producción desde: 

###### <u>https://serviciosjava.arca.gob.ar/wsremcarne/RemCarneService</u> 

Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web. 

###### Para visualizar el WSDL en Producción: 

<u>https://serviciosjava.arca.gob.ar/wsremcarne/RemCarneService?wsdl</u> 

### **_2.2_ Sitio de consulta y canal de atención** 

Para consultas acerca de la arquitectura de Web Services, autenticación y autorización dirigirse a <u>http://www.arca.gob.ar/ws/.</u> 

Las consultas sobre aspectos técnicos del WS deberán ser remitidas a la cuenta sri@arca.gob.ar. Para su mejor tratamiento, se solicita detallar en el asunto la denominación del WS y ambiente de que se trate (Producción y Homologación), como así también adjuntar request y response. Para consultas propias del negocio o normativas, contactarse mediante el sitio <u>https://serviciosweb.arca.gob.ar/consultas</u> 

### **_2.3_ Validaciones sobre la Entidad informante** 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
||100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|CUIT|101|Debe encontrarse activa y sin<br>limitaciones<br> <br>en<br> <br>el<br> <br>Sistema<br> <br>Registral|Rechaza|
||02<br>1|No debe registrar inconvenientes con<br>su domicilio fiscal|Rechaza|



### **_2.4_ Autenticación** 

**_Tratamiento de observaciones validaciones del negocio.Tratamiento de observaciones validaciones del negocio._** 

Para utilizar cualquiera de los métodos disponibles en el presente WS se deberá remitir la información obtenida del WS de Autenticación y Autorización (WSAA) resultante del proceso de autenticación, mediante el siguiente esquema: 

`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“ http://ar.gob.arca.wsremcarne/RemCarneService/”> <soapenv:Header/> <soapenv:Body> <...Request> <authRequest> <token>` **string** `</token> <sign>` **string** `</sign> <cuitRepresentada>` **long** `</cuitRepresentada> </authRequest> . . . . </...Request> </soapenv:Body> </soapenv:Envelope>` 

Donde: 

**<authRequest** > es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT de la Contribuyente<br>representada o emisora|S|long|11|



Se validará en todos los casos que la CUIT solicitante se encuentre entre sus representados. El Token y el Sign remitidos deberán ser válidos y no estar vencidos. 

De no superarse algunas de las situaciones descriptas anteriormente retornará un <u>error del tipo excepcional.</u> 

Recordar que para poder consumir el WSAA es necesario obtener un certificado digital desde clave fiscal, y asociarlo al ws “Web Service de Carne”. 

Al momento de solicitar un Ticket de Acceso por medio del WSAA tener en cuenta que debe enviar el tag service con el valor "wsremcarne". 

Para más información deberá redirigirse a los manuales <u>www.arca.gob.ar/ws</u> 

**_Operaciones a realizar según la RG de aplicación.Tratamiento observaciones validaciones del negocio._** 

### **_2.5 Operaciones_** 

###### **2** 

#### **.5.1 Operaciones a realizar según la RG de aplicación.** 

Se aplican los siguientes métodos: 

- 

   - Generar Remitos 

- Autorizar/Rechazar el Remito por el Titular o el Depositario de la Mercaderia 

- 

- 

- 

- 

- 

- 

- 

- 

- 

- 

- 

- 

- 

- 

- 

- 

- 

- Anular Remitos 

- Emitir Remitos 

- Registrar la Recepción de la Mercaderia 

- Informar Contingencia 

- Modificar datos del Viaje 

- Consultar Códigos de domicilio 

- Consultar Puntos de emisión 

- Consultar tipos de comprobante 

- Consultar tipos de contingencia 

- Consultar tipos de categoría del Emisor 

- Consultar tipos de categoría del Receptor 

- Consultar tipos de estado 

- Consultar grupos de carne 

- Consultar tipos de carne 

- Consultar último remito emitido 

- Consultar Remito 

- dummy 

**_Generar RemitoTratamiento de observaciones validaciones del_** 

**2** 

#### **.5.2 Generar Remito** 

Mediante este método se podrán informar los datos necesarios para la generación de un remito nuevo. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se genera el remito según los datos informados. Si el Emisor no es el Titular de la Mercadería el remito quedará Pendiente de Autorizar por el Titular. Si el Emisor es el Titular y la mercadería se remite desde un depósito de un tercero el remito quedará Pendiente de Autorizar por el Depositario. Si el Emisor es Titular de la Mercadería y se remite desde un depósito propio el remito será Emitido. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la generación. 

###### **2** 

**.5.2.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0019-10.png)


**_Generar RemitoTratamiento de observaciones validaciones del_** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0020-01.png)


Donde: 

**<generarRemitoRequest>** es del tipo **<GenerarRemitoRequestType>.** Contiene la información de autenticación y datos para la generación del Remito **.** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|authRequest|Contiene información referida a<br>la autenticación|S|AuthRequestType|--|
|idReq|Número que utiliza el cliente<br>para identificar de manera única<br>el pedido de generación del<br>remito, el mismo debe ser único<br>por Punto de Emisión. Su<br>principal uso es evitar la<br>generación repetida ante un<br>envío por error del mismo<br>comprobante.|S|IdReqSimpleType|--|
|remito|Contiene los datos necesarios<br>para iniciar la generación del<br>Remito|S|RemitoType|--|



**_Generar RemitoTratamiento de observaciones validaciones del_** 

###### **Request Completo** 

|<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>""|
|---|
|xmlns:rem=http://ar.gob.arca.wsremcarne/RemCarneService/><br><<br>soapenv:Header/><br>|
|<<br>soapenv:Body><br>|
|<rem:generarRemitoRequest>|
|<authRequest><br><<br>token>?</token><br>|
|<<br><br>sign>?</sign><br>|
|<<br>cuitRepresentada>?</cuitRepresentada><br>|
|</authRequest><br><idReq>?</idReq><br>|
|<remito><br><br>|
|<<br>!--Optional:-->|
|<<br>codRemito>?</codRemito>|
|<<br><<br><<br>tipoComprobante>?</tipoComprobante><br>tipoMovimiento>?</tipoMovimiento><br>categoriaEmisor>?</categoriaEmisor>|
|<<br><<br><br>puntoEmision>?</puntoEmision><br>cuitTitularMercaderia>?</cuitTitularMercaderia><br>|
|<<br><<br>!--Optional:--><br>cuitDepositario>?</cuitDepositario>|
|<<br>!--Optional:--><br>|
|<<br><br>tipoReceptor>?</tipoReceptor><br>|
|<<br>!--Optional:-->|
|<<br><<br>categoriaReceptor>?</categoriaReceptor><br>!--Optional:--><br>|
|<<br><<br>cuitReceptor>?</cuitReceptor><br>!Otinl>|
|--poa:--|
|<<br><<br><br>codDomOrigen>?</codDomOrigen><br>!--Optional:--><br>|
|<<br>codDomDestino>?</codDomDestino>|
|<<br>viaje>|
|<<br><<br>cuitTransportista>?</cuitTransportista><br>!--Optional:-->|
|<<br><<br><<br><br>cuitConductor>?</cuitConductor><br>fechaInicioViaje>?</fechaInicioViaje><br>distanciaKm>?</distanciaKm><br>|
|<<br>vehiculo>|
|<<br><<br><br>dominioVehiculo>?</dominioVehiculo><br>!--Optional:--><br>|
|<<br>dominioAcoplado>?</dominioAcoplado>|
|</vehiculo><br>|
|</viaje><br>|
|<arrayMercaderias>|
|<<br>!--1 or more repetitions:-->|
|<<br>mercaderia><br>|
|<<br>orden>?</orden>|
|<<br><<br><br>codTipoProd>?</codTipoProd><br>!--Optional:-->|
|<<br><<br><<br>tropa>?</tropa><br>!--Optional:--><br>kilos>?</kilos>|
|<<br>!--Optional:-->|
|<<br><<br>unidades>?</unidades><br>!--Optional:-->|
|<<br>kilosRec>?</kilosRec>|
|<<br><<br>!--Optional:--><br>unidadesRec>?</unidadesRec>|



**_Generar RemitoTratamiento de observaciones validaciones del_** 

</mercaderia> </arrayMercaderias> <!--Optional:--> <estado>?</estado> <!--Optional:--> <datosEmision> <nroRemito>?</nroRemito> <codAutorizacion>?</codAutorizacion> <fechaEmision>?</fechaEmision> <fechaVencimiento>?</fechaVencimiento> </datosEmision> <!--Optional:--> <codRemRedestinado>?</codRemRedestinado> <!--Optional:--> <arrayContingencias> <!--1 or more repetitions:--> <contingencia> <tipoContingencia>?</tipoContingencia> <!--Optional:--> <observacion>?</observacion> </contingencia> </arrayContingencias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

**2** 

**.5.2.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0022-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0022-06.png)


**_Generar RemitoTratamiento de observaciones validaciones del_** 

Donde: 

**<generarRemitoResponse>** es del tipo **<GenerarRemitoResponseType>** que contiene el elemento generarRemitoReturn del tipo **RemitoReturnType** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|generarRemitoReturn|Resultado de la<br>solicitud|S|RemitoReturnType|--|



###### **Response Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoResponse> <generarRemitoReturn> <!--Optional:--> <codRemito>?</codRemito> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <puntoEmision>?</puntoEmision> <!--Optional:--> <datosEmision> <nroRemito>?</nroRemito> <codAutorizacion>?</codAutorizacion> <fechaEmision>?</fechaEmision> <fechaVencimiento>?</fechaVencimiento> </datosEmision> <!--Optional:--> <estado>?</estado> <!--Optional:--> <qr>?</qr> <resultado>?</resultado> <!--Optional:--> <evento> <codigo>?</codigo> <descripcion>?</descripcion> </evento> <!--Optional:--> <arrayObservaciones> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayObservaciones> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> 

**_Generar RemitoTratamiento de observaciones validaciones del_** 

<!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </generarRemitoReturn> </rem:generarRemitoResponse> </soapenv:Body> </soapenv:Envelope> 

##### **2 .5.2.3 Ejemplos Generar Remito** 

- **a. Remito de ENVÍO COMUN, con Emisor que es Titular de la mercadería y realiza el traslado desde el domicilio del punto de emisión (No utilizaun Depositario)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>410</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>ENV</tipoMovimiento> <categoriaEmisor>1</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>11111111111</cuitTitularMercaderia> <tipoReceptor>MI</tipoReceptor> <categoriaReceptor>3</categoriaReceptor> <cuitReceptor>22222222222</cuitReceptor> <codDomDestino>3</codDomDestino> <viaje> <cuitTransportista>33333333333</cuitTransportista> <cuitConductor>44444444444</cuitConductor> <fechaInicioViaje>2019-02-14</fechaInicioViaje> <distanciaKm>670</distanciaKm> <vehiculo> <dominioVehiculo>ARF458</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> 

**_Generar RemitoTratamiento de observaciones validaciones del_** 

<orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> <mercaderia> <orden>2</orden> <codTipoProd>6.9</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>0 </unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

- **b. Remito de ENVÍO COMUN, con Emisor que es Titular de la mercadería y realiza el traslado desde el domicilio de un tercero (utiliza unDepositario)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>410</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>ENV</tipoMovimiento> <categoriaEmisor>1</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>11111111111</cuitTitularMercaderia> <cuitDepositario>55555555555</cuitDepositario> <tipoReceptor>MI</tipoReceptor> <categoriaReceptor>3</categoriaReceptor> <cuitReceptor>22222222222</cuitReceptor> <codDomDestino>3</codDomDestino> <viaje> <cuitTransportista>33333333333</cuitTransportista> <cuitConductor>44444444444</cuitConductor> <fechaInicioViaje>2019-02-14</fechaInicioViaje> <distanciaKm>670</distanciaKm> <vehiculo> <dominioVehiculo>ARF458</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> 

**_Generar RemitoTratamiento de observaciones validaciones del_** 

<codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> <mercaderia> <orden>2</orden> <codTipoProd>6.9</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>0 </unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

###### **c. Remito de ENVÍO COMUN, con Emisor que NO es Titular de la mercadería** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>410</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>ENV</tipoMovimiento> <categoriaEmisor>1</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>55555555555</cuitTitularMercaderia> <tipoReceptor>MI</tipoReceptor> <categoriaReceptor>3</categoriaReceptor> <cuitReceptor>22222222222</cuitReceptor> <codDomDestino>3</codDomDestino> <viaje> <cuitTransportista>33333333333</cuitTransportista> <cuitConductor>44444444444</cuitConductor> <fechaInicioViaje>2019-02-14</fechaInicioViaje> <distanciaKm>670</distanciaKm> <vehiculo> <dominioVehiculo>ARF458</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> 

**_Generar RemitoTratamiento de observaciones validaciones del_** 

<unidades>4</unidades> </mercaderia> <mercaderia> <orden>2</orden> <codTipoProd>6.9</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>0 </unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

###### **d. Remito de REPARTO, con Emisor que es Titular de la mercadería y realizael traslado desde el domicilio del punto de emisión (No utiliza unDepositario)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>413</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>REP</tipoMovimiento> <categoriaEmisor>2</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>11111111111</cuitTitularMercaderia> <viaje> <cuitTransportista>22222222222</cuitTransportista> <cuitConductor>33333333333</cuitConductor> <fechaInicioViaje>2019-02-15</fechaInicioViaje> <distanciaKm>20</distanciaKm> <vehiculo> <dominioVehiculo>DOM333</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> 

**_Generar RemitoTratamiento de observaciones validaciones del_** 

</soapenv:Envelope> 

###### **e. Remito de REPARTO, con Emisor que es Titular de la mercadería y realizael traslado desde el domicilio de un tercero (utiliza un Depositario)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>413</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>REP</tipoMovimiento> <categoriaEmisor>2</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>11111111111</cuitTitularMercaderia> <cuitDepositario>55555555555</cuitDepositario> <viaje> <cuitTransportista>22222222222</cuitTransportista> <cuitConductor>33333333333</cuitConductor> <fechaInicioViaje>2019-02-15</fechaInicioViaje> <distanciaKm>20</distanciaKm> <vehiculo> <dominioVehiculo>DOM333</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

###### **f. Remito de REPARTO, con Emisor que NO es Titular de la mercadería** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> 

**_Generar RemitoTratamiento de observaciones validaciones del_** 

<token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>413</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>REP</tipoMovimiento> <categoriaEmisor>2</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>44444444444</cuitTitularMercaderia> <viaje> <cuitTransportista>22222222222</cuitTransportista> <cuitConductor>33333333333</cuitConductor> <fechaInicioViaje>2019-02-15</fechaInicioViaje> <distanciaKm>20</distanciaKm> <vehiculo> <dominioVehiculo>DOM333</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

- **g. Remito de RETIRO EN PLANTA, con Emisor que es Titular de la mercaderíay se realiza la entrega en el domicilio del punto de emisión (NO utiliza un Depositario)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>414</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>PLA</tipoMovimiento> <categoriaEmisor>2</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>11111111111</cuitTitularMercaderia> <tipoReceptor>MI</tipoReceptor> <categoriaReceptor>3</categoriaReceptor> 

**_Generar RemitoTratamiento de observaciones validaciones del_** 

<cuitReceptor>22222222222</cuitReceptor> <viaje> <cuitTransportista>33333333333</cuitTransportista> <cuitConductor>44444444444</cuitConductor> <fechaInicioViaje>2019-02-15</fechaInicioViaje> <distanciaKm>20</distanciaKm> <vehiculo> <dominioVehiculo>DOM333</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

**h. Remito de RETIRO EN PLANTA, con Emisor que es Titular de la mercaderíay se realiza la entrega en el domicilio de un tercero (utiliza unDepositario)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>414</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>PLA</tipoMovimiento> <categoriaEmisor>2</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>11111111111</cuitTitularMercaderia> <cuitDepositario>55555555555</cuitDepositario> <tipoReceptor>MI</tipoReceptor> <categoriaReceptor>3</categoriaReceptor> <cuitReceptor>22222222222</cuitReceptor> <viaje> <cuitTransportista>33333333333</cuitTransportista> <cuitConductor>44444444444</cuitConductor> <fechaInicioViaje>2019-02-15</fechaInicioViaje> <distanciaKm>20</distanciaKm> <vehiculo> <dominioVehiculo>DOM333</dominioVehiculo> </vehiculo> 

**_Generar RemitoTratamiento de observaciones validaciones del_** 

</viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

- **i. Remito de RETIRO EN PLANTA, con Emisor que NO es Titular dela mercadería** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>414</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>PLA</tipoMovimiento> <categoriaEmisor>2</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>55555555555</cuitTitularMercaderia> <tipoReceptor>MI</tipoReceptor> <categoriaReceptor>3</categoriaReceptor> <cuitReceptor>22222222222</cuitReceptor> <viaje> <cuitTransportista>33333333333</cuitTransportista> <cuitConductor>44444444444</cuitConductor> <fechaInicioViaje>2019-02-15</fechaInicioViaje> <distanciaKm>20</distanciaKm> <vehiculo> <dominioVehiculo>DOM333</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> </arrayMercaderias> 

**_Generar RemitoTratamiento de observaciones validaciones del_** 

</remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

###### **j. Remito de REDESTINO, con Emisor que NO es Titular de la mercadería** 

|<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"|
|---|
|xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"><br><<br>soapenv:Header/><br>|
|<<br>soapenv:Body><br><rem:generarRemitoRequest><br><authRequest><br><<br><<br><<br>token>T</token><br>sign>S</sign><br>cuitRepresentada>11111111111</cuitRepresentada><br></authRequest><br><idReq>414</idReq>|
|<remito><br><tipoComprobante>995</tipoComprobante><br><tipoMovimiento>RED</tipoMovimiento><br><tipoReceptor>MI</tipoReceptor><br><<br><<br><<br>categoriaReceptor>3</categoriaReceptor><br>cuitReceptor>22222222222</cuitReceptor><br>codDomDestino>3</codDomDestino><br><arrayMercaderias><br><mercaderia><br><<br>orden>1</orden>|
|<<br><<br><<br><<br>codTipoProd>6.24</codTipoProd><br>tropa>121</tropa><br>kilos>25</kilos><br>unidades>2</unidades><br></mercaderia><br></arrayMercaderias>|
|<codRemRedestinado>8500</codRemRedestinado><br>/remito><br><|
|/rem:generarRemitoRequest><br>/soapenv:Body><br><<br><|
|</soapenv:Envelope>|



**2** 

**.5.2.4 Validaciones** 

|**Campo / concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|---|---|---|---|



**_Generar RemitoTratamiento de observaciones validaciones del_** 

|**Campo / concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|---|---|---|---|
|fechaInicioViaje|140|La fecha de inicio del viaje no<br>puede ser anterior a la fecha de<br>proceso|Rechaza|
|puntoEmision|1205|En un movimiento que no sea de<br>REDESTINO debe informar el punto<br>de emisión|Rechaza|
|fechaInicioViaje|1206|En un movimiento que no sea de<br>REDESTINO debe informar el la<br>fecha de inicio de viaje|Rechaza|
|distanciaKm|1207|En un movimiento que no sea de<br>REDESTINO debe informar los km de<br>distancia|Rechaza|
|categoriaEmisor|1208|En un movimiento que no sea de<br>REDESTINO debe informar la<br>categoría<br> <br>del<br> <br>emisor|Rechaza|
|cuitRepresentada,<br>cuitTitularMercaderia,<br>cuitDepositario|1212|Si indica que el emisor no es el titular<br>de la mercadería no puede generar un<br>remito desde un<br>depositario|Rechaza|
|cuitRepresentada,<br>cuitDepositario|1213|La cuit del depositario no puede<br>ser<br> <br>igual<br> <br>a<br> <br>la<br> <br>del<br> <br>emisor|Rechaza|
|cuitDepositario,<br>codDomOrigen|214<br>1|Si se remite desde un depositario,<br>tiene que indicar el depósito de<br>origen del mismo|Rechaza|
|cuitDepositario,<br>codDomOrigen|1215|Si no se remite desde un<br>depositario, no tiene que indicar el<br>depósito de origen del traslado, ya<br>que en ese caso corresponde<br>al domicilio del punto de emisión|Rechaza|
|codRemRedestinado|1300|En un movimiento de REDESTINO<br>debe informar el código de remito<br>que está redestinando|Rechaza|
|codDomDestino|1302|En un movimiento de ENVÍO<br>COMUN o REDESTINO debe<br>informar el depósito destino|Rechaza|
|cuitReceptor|1303|En un movimiento de ENVÍO<br>COMUN o REDESTINO debe<br>informar la cuit del Receptor|Rechaza|
|cuitReceptor,<br>tipoReceptor|1305|En un movimiento de ENVÍO<br>COMUN o REDESTINO para<br>mercado interno, debe informar la<br>categoría del Receptor|Rechaza|
|tipoReceptor|1310|tipoReceptor de Receptor debe<br>tener un valor válido|Rechaza|
|tipoReceptor|1311|En un movimiento de REPARTO<br>no se debe indicar el tipo de Receptor|Rechaza|
|cuitReceptor|1312|No se debe informar la CUIT del<br>receptor|Rechaza|
|codDomDestino|1313|No se debe informar el depósito<br>destino|Rechaza|



**_Generar RemitoTratamiento de observaciones validaciones del_** 

|**Campo / concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|---|---|---|---|
|tipoReceptor|1314|En un movimiento de REPARTO<br>no se debe indicar la categoría del<br>Receptor|Rechaza|
|cuitTransportista|1400|En un movimiento que no sea de<br>REDESTINO debe informar la cuit<br>del Transportista|Rechaza|
|dominioVehiculo|1401|En un movimiento que no sea de<br>REDESTINO debe informar el<br>dominio del vehiculo|Rechaza|
|codTipoProd|1502|Formato válido del código de la<br>mercadería|Rechaza|
|tropa|1504|Debe informar el nro. de tropa si la<br>mercadería pertenece a un<br>grupo comprendido entre el 1 y el 6|Rechaza|
|kilos|1506|Debe informar la cantidad de kilos<br>si la mercadería pertenece a un<br>grupo comprendido entre el 1<br>y<br> <br>el<br> <br>6|Rechaza|
|unidades|1507|Debe informar la cantidad de kilos ó<br>de unidades si la mercadería<br>pertenece a un grupo<br>mayor o igual a 7|Rechaza|



**_Autorizar RemitoTratamiento de observaciones validaciones del_** 

###### **2** 

#### **.5.3 Autorizar Remito** 

Mediante este método se puede Autorizar/Denegar la emisión de un remito que haya sido generado y se encuentre en estado “Pendiente de Autorizar por el Titular” (el dueño de la mercadería) o en estado “Pendiente de Autorizar por el Depositario” (quien tiene la mercadería en su depósito y no es quien emite el remito). 

Si el remito es Autorizado, queda Pendiente de Emisión por parte del Emisor del remito. De lo contrario quedará en estado Denegado, y ya no podrá ser modificado. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, Si el estado informado indica autorizar queda pendiente de <u>emitir.</u> Si el estado informado indica denegar, el remito queda en ese estado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la autorización. 

##### **2.5.3.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0035-10.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0035-11.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> <codRemito> **long** </codRemito> <estado> **string** </estado> </rem:autorizarRemitoRequest> 

**_Autorizar RemitoTratamiento de observaciones validaciones del_** 

</soapenv:Body> </soapenv:Envelope> 

Donde: 

**<autorizarRemitoRequest>** es del tipo **AutorizarRemitoRequestType.** Contiene los datos necesarios para la autorización. 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo del remito que se<br>quiere<br> <br>autorizar|S|long|
|estado|Estado de la autorización<br>(Autorizado/Denegado)|S|AutorizacionSimpleType|



##### **2.5.3.2 Mensaje de Respuesta** 

###### **Esquema:** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0036-07.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0036-08.png)


Donde: 

**<autorizarRemitoResponse>** es del tipo **AutorizarRemitoResponseType** que contiene el resultado de la solicitud **<autorizarRemitoReturn>** del tipo **AutorizarRemitoReturnType** 

**_Autorizar RemitoTratamiento de observaciones validaciones del_** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0037-01.png)


|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>ARCA para identificar<br>el remito<br>autorizado/denegado|N|long|
|resultado|Resultado de la<br>autorización.<br>A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|
|evento|Contiene, de existir,<br>un anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si la solicitud fue<br>observada, detalla el o<br>los motivos de la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo de<br>dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescripcionesStringType|



###### **Response Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

<soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoResponse> <autorizarRemitoReturn> <codRemito>?</codRemito> <resultado>?</resultado> 

**_Autorizar RemitoTratamiento de observaciones validaciones del_** 

<!--Optional:--> <evento> <codigo>?</codigo> <descripcion>?</descripcion> </evento> <!--Optional:--> <arrayObservaciones> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayObservaciones> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </autorizarRemitoReturn> </rem:autorizarRemitoResponse> </soapenv:Body> </soapenv:Envelope> 

##### **2.5.3.3 Ejemplo Autorizar Remito** 

a. Se aprueba la emisión del remito pendiente de autorización 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <codRemito>1811</codRemito> <estado>A</estado> </rem:autorizarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

**_Anular RemitoTratamiento de observaciones validaciones del_** 

- b. Se deniega la emisión del remito pendiente de autorización 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <codRemito>1811</codRemito> <estado>D</estado> </rem:autorizarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

##### **2.5.3.4 Validaciones** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|cuitRepresentada,<br>codRemito, estado|170|El remito debe encontrarse<br>pendiente de autorización|Rechaza|
|cuitRepresentada,<br>codRemito|2201|Que la cuit sea un autorizador<br>valido para el remito|Rechaza|



###### **2** 

#### **.5.4 Anular Remito** 

Mediante este método el Emisor puede Anular un remito generado que aún no haya sido emitido. 

Si el remito es Anulado ya no podrá continuar con el circuito. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, el remito queda en estado Anulado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la anulación. 

##### **2.5.4.1 Mensaje de Solicitud** 

###### **Esquema** 

**_Anular RemitoTratamiento de observaciones validaciones del_** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0040-01.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0040-02.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:anularRemitoRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> <codRemito> **long** </codRemito> </rem:anularRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<anularRemitoRequest>** es del tipo **AnularRemitoRequestType.** Contiene los datos necesarios para la anulación. 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo del remito que se<br>quiere autorizar|S|long|



##### **2.5.4.2 Mensaje de Respuesta** 

**Esquema:** 

**_Anular RemitoTratamiento de observaciones validaciones del_** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0041-01.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0041-02.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:anularRemitoResponse> <anularRemitoReturn> <codRemito> **long** </codRemito> <resultado> **string** </resultado> <!--Optional:--> <evento> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </evento> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </anularRemitoReturn> </rem:anularRemitoResponse> </soapenv:Body> </soapenv:Envelope> 

**Donde:** 

**<anularRemitoResponse>** es del tipo **AnularRemitoResponseType** que contiene el resultado de la solicitud **<anularRemitoReturn>** del tipo **AnularRemitoReturnType** 

**_Anular RemitoTratamiento de observaciones validaciones del_** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0042-01.png)


|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo<br>devuelto por<br>ARCA para<br>identificar el<br>remito que se<br>quiere anular|N|long|
|resultado|Resultado de<br>la anulación.<br>A: Aprobada,<br>O:<br>Observada, R:<br>Rechazada|S|ResultadoSimpleType|
|evento|Contiene, de<br>existir, un<br>anuncio<br>informativo<br>del sistema.|N|CodigoDescripcionType|
|arrayErrores|Si la solicitud<br>fue<br>rechazada,<br>detalla el o los<br>motivos que<br>dieron<br>origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request<br>presenta<br>errores de<br>formato (tags<br>inválidos, sin<br>cerrar, datos<br>que no<br>corresponden al<br>tipo de dato del<br>elemento, etc),<br>en este array se<br>detallan dichos<br>errores|N|ArrayCodigosDescripcionesStringType|



**_Emitir RemitosTratamiento de observaciones validaciones del_** 

###### **2** 

- **.5.5 Emitir Remitos** 

Mediante este método se podrán emitir Remitos que se encuentren en estado Pendiente de Emitir. 

Al momento de emitir se pueden actualizar los datos del viaje: Cuit del Transportista, Cuit del Conductor, datos del vehículo, fecha de inicio de viaje y cantidad de km. de distancia. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se emite el Remito solicitado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la emisión. 

##### **2.5.5.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0043-10.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0043-11.png)


Donde: 

**<emitirRemitoRequest>** es del tipo **EmitirRemitoRequestType.** Contiene los datos necesarios para la emisión del remito. 

**_Emitir RemitosTratamiento de observaciones validaciones del_** 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo de remito<br>generado por ARCA, que<br>se<br> <br>quiere<br> <br>emitir|S|long|
|viaje|Contiene la información<br>referente al viaje|N|viajeType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> <codRemito> **long** </codRemito> </rem:emitirRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

##### **2.5.5.2 Mensaje de Respuesta** 

**Esquema:** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0044-06.png)


**_Emitir RemitosTratamiento de observaciones validaciones del_** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0045-01.png)


Donde: 

###### **<emitirRemitoResponse>** es del tipo **EmitirRemitosResponseType** que contiene el elemento emitirRemitoReturn del tipo **RemitoReturnType** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|emitirRemitoReturn|Resultado de la<br>solicitud|S|RemitoReturnType|--|



**_Registrar RecepciónTratamiento de observaciones validaciones del_** 

###### **2** 

#### **.5.6 Registrar Recepción** 

Mediante este método el Receptor debe registrar la recepción del remito, indicando uno de tres posibles estados de recepción: 

- rechazo 

- aceptación de la totalidad de la mercadería del remito 

- aceptación de la mercadería en forma parcial. 

La recepción se podrá realizar para los remitos que se encuentren emitidos. 

Si se aceptan o se rechazan todos los ítems del remito, no es necesario enviar el array con el detalle de los ítems. 

Solamente cuando se realice una aceptación parcial del remito, se debe enviar la totalidad de los ítems con el detalle de las cantidades de mercadería aceptada. (Si de algún ítem no se recibe nada de lo remitido, las cantidad debe informarse en cero para ese ítem) 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se registra la recepción y el remito queda en el estado indicado de Aceptación Total, Parcial o No Aceptado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la actualización, el remito sigue en estado emitido con la recepción pendiente de ser registrada. 

##### **2.5.6.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0046-15.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0046-16.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0046-17.png)


**_Registrar RecepciónTratamiento de observaciones validaciones del_** 

Donde: 

**<registrarRecepcionRequest>** es del tipo **RegistrarRecepcionRequestType.** Contiene los datos necesarios para registrar la recepción del remito. 

|**Campo / Grupo**|**Descripción**|**Obli**<br>**g**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo de remito<br>generado por ARCA, para el<br>que se registra la<br>recepción|S|long|
|estado|Estado de la recepción|S|EstadoRecepcionSimpleType|
|arrayRecepcionMercader<br>ia|Ítems del remito con el<br>detalle de las cantidades<br>de mercadería que se<br>recepcionan. Es<br>obligatorio si se trata de una<br>recepción<br> <br>Parcial.|N|ArrayRecepcionMercaderiaTy<br>pe|
|categoriaReceptor|Codigo de la categoría a la<br>que pertenece el<br>Receptor.<br>ConsultarCategoriaRecept<br>or|S|short|



###### **ArrayRecepcionMercaderiaType** es un array de elementos recepcionMercaderia del tipo **RecepcionMercaderiaType** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0047-05.png)


###### **<RecepcionMercaderiaType>** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|orden|Nro. de orden que<br>identifica el item en el<br>remito|S|OrdenSimpleType|
|kilos|Cantidad total del ítem|S|CantidadSimpleType|
|unidades|Cantidad total del ítem|S|CantidadSimpleType|



**Request Completo** 

**_Registrar RecepciónTratamiento de observaciones validaciones del_** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:registrarRecepcionRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>20241423000</cuitRepresentada> </authRequest> <codRemito>?</codRemito> <estado>?</estado> <!--Optional:--> <!--<arrayRecepcionMercaderia> <!--1 or more repetitions:--> <recepcionMercaderia> <orden>?</orden> <kilos>?</kilos> <unidades>?</unidades> </recepcionMercaderia> </arrayRecepcionMercaderia> <categoriaReceptor>?</categoriaReceptor> </rem:registrarRecepcionRequest> </soapenv:Body> </soapenv:Envelope> 

##### **2.5.6.2 Mensaje de Respuesta** 

###### **Esquema:** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0048-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0048-05.png)


**_Registrar RecepciónTratamiento de observaciones validaciones del_** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0049-01.png)


Donde: 

###### **<registrarRecepcionResponse>** es del tipo **RegistrarRecepcionResponseType** que contiene el elemento registrarRecepcionReturn del tipo **RgistrarRecepcionReturnType** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo del<br>remito para el<br>que se registra<br>la<br>recepción|N|long|
|resultado|A: Aprobado, O:<br>Observado,<br>R: Rechazado|S|ResultadoSimpleType|
|evento|Contiene, de<br>existir, un<br>anuncio<br>informativo<br>del<br> <br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si<br>observaciones<br>la<br>emisión<br>se detallan los<br>motivos.<br>existen<br>a|N|ArrayCodigosDescripcionesType|
||Si la solicitud<br>fue rechazada,|||
|arrayErrores|detalla el o los<br>motivos<br>que<br>dieron origen<br>al rechazo.|N|ArrayCodigosDescripcionesType|



**_Registrar RecepciónTratamiento de observaciones validaciones del_** 

||Si<br>el<br>request<br>presenta errores<br>de<br>formato<br>inválidos,<br>(tags<br>sin|||
|---|---|---|---|
|arrayErroresFormato|cerrar, datos que<br>no|N|ArrayCodigosDescripcionesStringType|
||corresponden al<br>tipo de dato del<br>elemento,<br>etc),|||
||en este array se<br>detallan dichos<br>errores|||



**_Modificar ViajeTratamiento de observaciones validaciones del_** 

###### **2** 

#### **.5.7 Modificar Viaje** 

Este método permite la modificación de los datos relacionados al viaje por cambios imprevistos en el transportista, conductor o vehículo, que pueden presentarse tras la emisión del remito. Esta modificación podrá realizarse dentro de las 24hs desde la emisión del remito siempre que el mismo no haya sido ya recepcionado. 

###### **2** 

**.5.7.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0051-07.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0051-08.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:modificarViajeRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> 

**_Modificar ViajeTratamiento de observaciones validaciones del_** 

<codRemito> **long** </codRemito> <!--Optional:--> <cuitTransportista> **<u>CuitSimpleType</u>** <u></cuitTransportista></u> <!--Optional:--> <cuitConductor> **<u>CuitSimpleType</u>** <u></cuitConductor></u> <!--Optional:--> <vehiculo> <dominioVehiculo> **string** </dominioVehiculo> <!--Optional:--> <dominioAcoplado> **string** </dominioAcoplado> </vehiculo> </rem:modificarViajeRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<modificarViajeRequest>** es del tipo **ModificarViajeRequestType.** Contiene los datos necesarios para la actualización. 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo del remito<br>que se quiere<br>modificar|S|long|
|cuitTransportista|Cuit de la empresa<br>transportista|S|CuitSimpleType|
|cuitConductor|Cuit/Cuil del conductor<br>del transporte|S|CuitSimpleType|
|vehículo|Datos del transporte|S|VehiculoType|



**2** 

**.5.7.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0052-08.png)


**_Modificar ViajeTratamiento de observaciones validaciones del_** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0053-01.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0053-02.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arc.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:modificarViajeResponse> <modificarViajeReturn> <codRemito> **long** </codRemito> <resultado> **string** </resultado> <!--Optional:--> <evento> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </evento> <!--Optional:--> <arrayObservaciones> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayObservaciones> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> 

**_Modificar ViajeTratamiento de observaciones validaciones del_** 

</modificarViajeReturn> </rem:modificarViajeResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<modificarViajeResponse>** es del tipo **ModificarViajeResponseType** que contiene el resultado de la solicitud **<modificarViajeReturn>** del tipo **ModificarViajeReturnType** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>ARCA para identificar<br>el remito<br>autorizado/denegado|N|long|
|resultado|Resultado de la<br>actualización. A:<br>Aprobado, O:<br>Observado,<br>R: Rechazado|S|ResultadoSimpleType|
|evento|Contiene, de existir,<br>un anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si la solicitud fue<br>observada, detalla el o<br>los motivos de la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se<br>detallan dichos errores|N|ArrayCodigosDescripcionesStringType|



**_Informar ContingenciaTratamiento de observaciones validaciones del negocio._** 

**2** 

**.5.8 Informar Contingencia** 

Este método permite reportar un contingencia que impide el envio de la mercadería y realiza la anulación del remito. 

**2** 

**.5.8.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0055-07.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0055-08.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0055-09.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:informarContingenciaRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> </authRequest> <codRemito>25</codRemito> <contingencia> <tipoContingencia> **short** </tipoContingencia> <!--Optional:--> 

- <observacion> **string** </observacion> 

**_Informar ContingenciaTratamiento de observaciones validaciones del negocio._** 

</contingencia> </rem:informarContingenciaRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<informarContingenciaRequest>** es del tipo **InformarContingenciaRequestType.** Contiene los datos necesarios para registrar la contingencia. 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo del remito que se<br>quiere modificar|S|long|
|contingencia|Datos de la<br>contingencia que se<br>informa|S|ContingenciaType|



**2** 

**.5.8.2 Mensaje de Respuesta** 

**Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0056-08.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0056-09.png)


**_Informar ContingenciaTratamiento de observaciones validaciones del_** 

**_negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0057-02.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:informarContingenciaResponse> <informarContingenciaReturn> <codRemito> **long** </codRemito> <resultado> **string** </resultado> <!--Optional:--> <evento> <codigo> **short** </codigo> < </evd **e** nto>scripcion> **string** </descripcion> <!--Optional:--> <arrayObservaciones> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayObservaciones> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </informarContingenciaReturn> </rem:informarContingenciaResponse> </soapenv:Body> </soapenv:Envelope> 

**_Informar ContingenciaTratamiento de observaciones validaciones del negocio._** 

Donde: 

###### **<informarContingenciaResponse>** es del tipo **InformarContingenciaResponseType** que contiene el resultado de lasolicitud **<informarContingenciaReturn>** del tipo **InformarContingenciaReturnType** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo para<br>identificar el<br>remito para el<br>que se quiere<br>informar la<br>contingencia|N|long|
|resultado|Resultado de la<br>actualización. A:<br>Aprobada, O:<br>Observada,<br>R: Rechazada|S|ResultadoSimpleType|
|evento|Contiene, de<br>existir, un<br>anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si la solicitud fue<br>observada, detalla<br>el o los motivos de<br>la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla<br>el o los motivos<br>que dieron origen<br>al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request<br>presenta errores de<br>formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo<br>de dato del<br>elemento, etc), en<br>este array se<br>detallan dichos<br>errores|N|ArrayCodigosDescripcionesStringType|



**_Consultar Último Remito EmitidoTratamiento de observaciones validaciones del negocio._** 

**2** 

#### **.5.9 Consultar Último Remito Emitido** 

Este método permite a un Emisor obtener el último número de remito que se emitió para un determinado tipo de comprobante y punto de emisión 

**2** 

**.5.9.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0059-07.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0059-08.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarUltimoRemitoEmitidoRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> <tipoComprobante> **short** </tipoComprobante> <puntoEmision> **<u>PuntoEmisionSimpleType</u>** <u></puntoEmision></u> </rem:consultarUltimoRemitoEmitidoRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<consultarUltimoRemitoEmitidoRequest>** es del tipo **ConsultarUltimoRemitoEmitidoRequestType.** Contiene los datos necesarios para la consulta. 

**_Consultar Último Remito EmitidoTratamiento de observaciones validaciones_** 

**_del negocio._** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a<br>la autenticación|S|AuthType|
|tipoComprobante|Codigo del tipos de<br>comprobante para remito<br>cárnico<br> <br>995|S|short|
|puntoEmision|Nro. del punto de emisión para el<br>que se consulta el último nro. de<br>remito emitido|S|PuntoEmisionSimpleType|



###### **2** 

**.5.9.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0060-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0060-07.png)


Donde: 

**<consultarUltimoRemitoEmitidoResponse>** es del tipo **ConsultarUltimoRemitoEmitidoResponseType** que contiene un elemento consultarUltimoRemitoReturn del tipo **ConsultarRemitoReturnType** 

**_Consultar RemitoTratamiento de observaciones validaciones del_** 

###### **2** 

#### **.5.10 Consultar Remito** 

Este método permite obtener los datos de un remito generado. La consulta se puede realizar por una de las tres maneras siguientes: 

- Por el código informado por ARCA al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

- Por los datos del comprobante emitido: cuit del emisor, tipo de comprobante, punto de emisión y número de comprobante 

###### **2** 

##### **.5.10.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0061-10.png)


Donde: 

**<consultarRemitoRequest>** es del tipo **<u>ConsultarRemitoRequestType.</u>** Contiene los datos necesarios para la consulta. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitoRequest> <authRequest> <token> **string** </token> < < /authRequest> !--Optional:--> codRemito> **long** </codRemito> !--Optional:--> idReq> **<u>IdReqSimpleType</u>** <u></idReq></u> !--Optional:--> 

**_Consultar RemitoTratamiento de observaciones validaciones del_** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0062-01.png)


<!-- Start of picture text -->
<cuitEmisor> CuitSimpleType </cuitEmisor><br><!--Optional:--><br><tipoComprobante> short </tipoComprobante><br><!--Optional:--><br><puntoEmision> PuntoEmisionSimpleType </puntoEmision><br><!--Optional:--><br><nroComprobante> NumeroRemitoSimpleType </nroComprobante><br></rem:consultarRemitoRequest><br></soapenv:Body><br></soapenv:Envelope><br><!-- End of picture text -->

##### **2 .5.10.2 Mensaje de Respuesta Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0062-03.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0062-04.png)


Donde: 

**<consultarRemitoResponse>** es del tipo **ConsultarRemitoResponseType** que contiene un elemento consultarRemitoReturn del tipo **<u>ConsultarRemitoReturnType</u>** 

**_Consultar Remitos EmisorTratamiento de observaciones validaciones del negocio._** 

###### **2** 

#### **.5.11 Consultar Remitos Emisor** 

Este método permite obtener los remitos generados en el rol de emisor de la CUIT autenticada. La consulta debe realizarse para un Punto de Emisión específico e indicar un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Además la consulta puede especificar opcionalmente los filtros siguientes: 

- Tipo de Comprobante: 995 

- Estado de un remito: devolverá los remitos actualmente en ese estado. 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n-ésima página repitiendo los mismos parámetros debúsqueda. 

De existir datos para los filtros especificados, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. 

La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método consultarRemito. 

###### **2** 

##### **.5.11.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0063-12.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0063-13.png)


Donde: 

**<consultarRemitosEmisorRequest>** es del tipo **ConsultarRemitosEmisorRequestType.** Contiene los datos necesarios para la consulta. 

**_Consultar Remitos EmisorTratamiento de observaciones validaciones del negocio._** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|rangoFechas|Fecha desde y hasta que indica el<br>rango a consultar. El período no<br>puede exceder los 31 días y debe<br>pertenecer a un mismo año<br>calendario.|S|RangoFechasType|
|puntoEmision|Nro. del punto de emisión para el que<br>se<br> <br>consulta|S|PuntoEmisionSimpleType|
|tipoComprobante|Codigo del tipos de comprobante<br>para<br> <br>remito<br> <br>carne<br> <br>(995)|N|short|
|estado|Estado actual por el cual filtrar los<br>remitos|N|EstadoRemitoSimpleType|
|nroPagina|Numero de página para obtener<br>más resultados de una misma<br>búsqueda|N|short|



<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosEmisorRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> <rangoFechas> <fechaDesde> **date** </fechaDesde> <fechaHasta> **date** </fechaHasta> </rangoFechas> <puntoEmision> **<u>PuntoEmisionSimpleType</u>** <u></puntoEmision></u> <!--Optional:--> <tipoComprobante> **short** </tipoComprobante> <!--Optional:--> <estado> **<u>EstadoRemitoSimpleType</u>** </estado> <!--Optional:--> <nroPagina> **short** </nroPagina> </rem:consultarRemitosEmisorRequest> </soapenv:Body> </soapenv:Envelope> 

**_Consultar Remitos AutorizadorTratamiento de observaciones validaciones del negocio._** 

###### **2** 

##### **.5.11.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0065-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0065-05.png)


Donde: 

**<consultarRemitosEmisorResponse>** es del tipo **ConsultarRemitosResponseType** que contiene un elemento consultarRemitosReturn del tipo **<u>ConsultarRemitosReturnType</u>** 

###### **2** 

#### **.5.12 Consultar Remitos Autorizador** 

Este método permite obtener los remitos generados donde la CUIT autenticada figura como Titular o Depositario, que debe autorizar la emisión de los mismos. La consulta debe indicar el rol del autorizador, Titular o Depositario, y el estado de la autorización por el cual se consulta: pendiente, autorizado o rechazado. Además la consulta puede especificar opcionalmente los filtros siguientes: 

- Cuit Emisor: permite filtrar por la CUIT del ciudadano que figure como emisor del remito. 

- Rango de fechas: permite indicar un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Este dato sólo se toma para filtrar aquellos remitos ya procesados (autorizados o rechazados) considerando la fecha del proceso. 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n-ésima página repitiendo los mismos parámetros debúsqueda. 

De existir datos para los filtros especificados, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. 

**_Consultar Remitos AutorizadorTratamiento de observaciones validaciones del negocio._** 

La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método consultarRemito. 

**2** 

##### **.5.12.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0066-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0066-06.png)


Donde: 

**<consultarRemitosAutorizadorRequest>** es del tipo **ConsultarRemitosAutorizadorRequestType.** Contiene los datos necesarios para la consulta. 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|rolAutorizador|Rol por el cual la CUIT autenticada<br>está involucrada como Autorizador<br>de un remito:<br>TIT: Titular<br>DEP:<br>Depositario|S|RolAutorizador<br>SimpleType|
|estadoAutorizacion|Estado o resultado de la autorización<br>por el cual se desea consultar:<br>PE: Pendientes<br>AU: Autorizados<br>RE: Rechazados|S|EstadoAutorizacion<br>SimpleType|



**_Consultar Remitos AutorizadorTratamiento de observaciones validaciones_** 

**_del negocio._** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|rangoFechas|Fecha desde y hasta que indica el<br>rango a consultar. El período no<br>puede exceder los 31 días y debe<br>pertenecer a un mismo año<br>calendario.|N|RangoFechasType|
|cuitEmisor|CUIT del emisor del remito|N|CuitSimpleType|
|nroPagina|Numero de página para obtener más<br>resultados<br> <br>de<br> <br>una<br> <br>misma<br> <br>búsqueda|N|short|



<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

< < 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0067-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0067-07.png)


**_Consultar Remitos ReceptorTratamiento de observaciones validaciones del negocio._** 

Donde: 

**<consultarRemitosAutorizadorResponse>** es del tipo **ConsultarRemitosResponseType** que contiene un elemento consultarRemitosReturn del tipo **<u>ConsultarRemitosReturnType</u>** 

###### **2** 

#### **.5.13 Consultar Remitos Receptor** 

Este método permite obtener los remitos generados donde la CUIT autenticada figura como Receptor del mismo. La consulta debe indicar el estado de la recepción por el cual se consulta: pendiente de registrar la recepción, aceptado totalmente, aceptado parcialmente o no aceptado. Además la consulta puede especificar opcionalmente los filtrossiguientes: 

- Cuit Emisor: permite filtrar por la CUIT del ciudadano que figure como emisor del remito. 

- Rango de fechas: permite indicar un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Este dato sólo se toma para filtrar aquellos remitos ya recibidos (aceptados o rechazados) considerando la fecha de recepción informada. 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n-ésima página repitiendo los mismos parámetros debúsqueda. 

De existir datos para los filtros especificados, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. 

La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método consultarRemito. 

##### **.5.13.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0068-12.png)


**2** 

**_Consultar Remitos ReceptorTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0069-01.png)


Donde: 

**<consultarRemitosReceptorRequest>** es del tipo **ConsultarRemitosReceptorRequestType.** Contiene los datos necesarios para la consulta. 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a<br>la<br> <br>autenticación|S|AuthRequestType|
|estadoRecepcion|Estado o resultado de la recepción<br>por el cual se desea consultar:<br>PEN: Pendientes<br>ACE: Aceptados totalmente<br>ACP: Aceptados Parcialmente<br>REC: Rechazados (totalmente)|S|EstadoRecepcionSimpleType|
|rangoFechas|Fecha desde y hasta que indica el<br>rango a consultar. El período no<br>puede exceder los 31 días y<br>debe pertenecer a un mismo<br>año calendario.|N|RangoFechasType|
|cuitEmisor|CUIT del emisor del remito|N|CuitSimpleType|
|nroPagina|Numero de página para<br>obtener más resultados de una<br>misma búsqueda|N|short|



<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosReceptorRequest> <authRequest> 

<token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> 

**_Consultar Estados de un RemitoTratamiento de observaciones validaciones_** 

**_del negocio._** 

<estadoRecepcion> **<u>EstadoRecepcionSimpleType</u>** <u></estadoRecepcion></u> <!--Optional:--> <cuitEmisor> **<u>CuitSimpleType</u>** <u></cuitEmisor></u> <!--Optional:--> <rangoFechas> <fechaDesde> **date** </fechaDesde> <fechaHasta> **date** </fechaHasta> </rangoFechas> <!--Optional:--> <nroPagina> **short** </nroPagina> </rem:consultarRemitosReceptorRequest> 

- </soapenv:Body> 

- </soapenv:Envelope> 

###### **2** 

##### **.5.13.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0070-07.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0070-08.png)


Donde: 

**<consultarRemitosReceptorResponse>** es del tipo **ConsultarRemitosResponseType** que contiene un elemento consultarRemitosReturn del tipo **<u>ConsultarRemitosReturnType</u>** 

###### **2** 

#### **.5.14 Consultar Estados de un Remito** 

Este método permite obtener los estados por los cuales pasó un remito generado. La consulta se puede realizar por una de las tres maneras siguientes: 

- Por el código informado por ARCA al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

**_Consultar Estados de un RemitoTratamiento de observaciones validaciones_** 

**_del negocio._** 

- Por los datos del comprobante emitido: cuit del emisor, tipo de comprobante, punto de emisión y número de comprobante 

###### **2** 

##### **.5.14.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0071-06.png)


Donde: 

**<consultarEstadosRemitoRequest>** es del tipo **<u>ConsultarRemitoRequestType.</u>** Contiene los datos necesarios para la consulta. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarEstadosRemitoRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> <!--Optional:--> <codRemito> **long** </codRemito> <!--Optional:--> <idReq> **<u>IdReqSimpleType</u>** <u></idReq></u> <!--Optional:--> <cuitEmisor> **<u>CuitSimpleType</u>** <u></cuitEmisor></u> <!--Optional:--> <tipoComprobante> **short** </tipoComprobante> <!--Optional:--> <puntoEmision> **<u>PuntoEmisionSimpleType</u>** <u></puntoEmision></u> <!--Optional:--> < 

</soapenv:Body> 

**_Consultar Estados de un RemitoTratamiento de observaciones validaciones del negocio._** 

</soapenv:Envelope> 

**2** 

##### **.5.14.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0072-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0072-06.png)


###### Donde: 

**<consultarEstadosRemitoResponse>** es del tipo **ConsultarEstadosRemitoResponseType** que contiene un elemento consultarRemitoReturn del tipo **ConsultarEstadosRemitoReturnType** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>ARCA que identifica el<br>remito<br> <br>consultado|N|long|
|arrayEstados|Arreglo con los estados<br>por los cuales<br>pasó el remito<br>consultado|N||
|arrayErrores|Si la solicitud fue<br>rechazada, detalla el o|N||
||detallan<br>dichos errores|||



**_Consultar Códigos DomicilioTratamiento de observaciones validaciones del_** 

**_negocio._** 

###### **2** 

#### **.5.15 Consultar Códigos Domicilio** 

Este método permite obtener los códigos para identificar los domicilios registrados ante esta Administración que posee la CUIT. 

Todos los códigos corresponderán a los domicilios comerciales, excepto el indicado con código 0 (cero) que será el domicilio fiscal. 

**2** 

##### **.5.15.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0073-09.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0073-10.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarCodigosDomicilioRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> < 

Donde: 

**_Consultar Códigos DomicilioTratamiento de observaciones validaciones del negocio._** 

**<consultarCodigosDomicilioRequest>** es del tipo **ConsultarCodigosDomicilioRequestType.** Contiene los datos necesarios para la consulta. 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la autenticación|S|AuthType|
|cuitTitularDomicilio|Cuit del destinatario o<br>depositario|S|CuitSimpleType|



**2** 

##### **.5.15.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0074-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0074-07.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> 

< 

codigo> **short** </codigo> 

**_Consultar Códigos DomicilioTratamiento de observaciones validaciones del_** 

**_negocio._** 

< </codigoDescripcion>descripcion> **string** </descripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarCodigosDomicilioReturn> </rem:consultarCodigosDomicilioResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<consultarCodigosDomicilioResponse>** es del tipo **<ConsultarCodigosDomicilioResponseType>** que contiene el elemento consultarCodigosDomicilioReturn del tipo **ConsultarCodigosDomicilioReturnType** que contiene los siguientes elementos 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayDomicilios|Contiene<br>datos<br>los<br>correspondientes<br>a<br> <br>los<br> <br>domicilios|N|ArrayCodigosDescripcionesType|
|arrayErrores|Detalla el o los<br>motivos por los<br>que no se pudo<br>realizar<br>la<br>del<br>consulta<br>grupo<br> <br>indicado|N|ArrayCodigosDescripcionesType|
||Si<br>presenta errores de<br>formato<br>(tags<br>inválidos, sin cerrar,<br>el<br>request|||
|arrayErroresFormato|datos<br>que<br>corresponden<br>no<br>al<br>tipo de dato del<br>elemento, etc), en<br>este<br>array<br>se<br>detallan dichos<br>errores|N|ArrayCodigosDescripcionStringType|



**_Consultar Puntos de EmisiónTratamiento de observaciones validaciones del negocio._** 

###### **2** 

#### **.5.16 Consultar Puntos de Emisión** 

Este método permite obtener los Puntos de Emision que posee la CUIT representada. 

###### **2** 

##### **.5.16.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0076-07.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0076-08.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPuntosEmisionRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> </rem:consultarPuntosEmisionRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<consultarPuntosEmisionRequest>** es del tipo 

**ConsultarPuntosEmisionRequestType.** Contiene los datos necesarios para la consulta. 

|**Campo /**|**Descripción**|**Oblig.**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthType|



**_Consultar Puntos de EmisiónTratamiento de observaciones validaciones del negocio._** 

###### **2** 

##### **.5.16.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0077-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0077-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0077-06.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPuntosEmisionResponse> <consultarPuntosEmisionReturn> <!--Optional:--> <arrayPuntosEmision> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayPuntosEmision> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarPuntosEmisionReturn> </rem:consultarPuntosEmisionResponse> </soapenv:Body> </soapenv:Envelope> 

**_Consultar Tipos ComprobanteTratamiento de observaciones validaciones del negocio._** 

Donde: 

###### **<consultarPuntosEmisionResponse>** es del tipo **ConsultarPuntosEmisionResponseType** que contiene un elemento consultarPuntosEmisionReturn del tipo **ConsultarPuntosEmisionReturnType** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayPuntosEmision|Codigo y la dirección del los<br>puntos<br>de<br>emisión<br>que<br>representada.<br>posee<br>la<br>CUIT|S|ArrayCodigosDescripcionType|
|arrayErrores|Si la solicitud fue rechazada,<br>detalla el o los motivos que<br>dieron origen al rechazo.|N|ArrayCodigosDescripcionType|
|arrayErroresFormato|Si el request presenta errores<br>de formato (tags inválidos, sin<br>cerrar,<br>datos<br>que<br>no<br>corresponden al tipo de dato<br>del elemento, etc), en este<br>array se detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



###### **2** 

#### **.5.17 Consultar Tipos Comprobante** 

Este método permite obtener los códigos y la descripción para cada tipo de comprobante. 

###### **2** 

##### **.5.17.1 Mensaje de Solicitud Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0078-09.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0078-10.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> 

**_Consultar Tipos ComprobanteTratamiento de observaciones validaciones del negocio._** 

<soapenv:Body> <rem:consultarTiposComprobanteRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> </rem:consultarTiposComprobanteRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<authRequest>** es del tipo **<u>AuthType.</u>** Contiene la información referente a la autenticación 

**1** 

**.1.1.1 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0079-07.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0079-08.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0079-09.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> 

<!--1 or more repetitions:--> 

**_Consultar Tipos ComprobanteTratamiento de observaciones validaciones del_** 

**_negocio._** 

<codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarPuntosEmisionReturn> </rem:consultarPuntosEmisionResponse> </soapenv:Body> /soapenv:Envelope> 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0080-03.png)


|detallan dichos<br>errores|
|---|



**_Consultar Tipos ContingenciaTratamiento de observaciones validaciones del negocio._** 

###### **2** 

#### **.5.18 Consultar Tipos Contingencia** 

Este método permite obtener los códigos y la descripción para cada tipo de contingencia que puede reportar. 

###### **2** 

##### **.5.18.1 Mensaje de Solicitud Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0081-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0081-07.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposContingenciaRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> </rem:consultarTiposContingenciaRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**authRequest>** es del tipo **<u>AuthType.</u>** Contiene la información referente a la autenticación 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0081-12.png)


**_Consultar Tipos ContingenciaTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0082-01.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0082-02.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposContingenciaResponse> <consultarTiposContingenciaReturn> <!--Optional:--> <arrayTiposContingencia> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayTiposContingencia> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> < 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0082-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0082-05.png)


<!-- Start of picture text -->
contingencia<br><!-- End of picture text -->

**_Consultar Tipos ContingenciaTratamiento de observaciones validaciones del_** 

**_negocio._** 

|arrayErrores|Si<br>la<br>solicitud<br>fue<br>rechazada, detalla el o los<br>motivos que dieron<br>origen<br> <br>al<br> <br>rechazo.|N|ArrayCodigosDescripcionType|
|---|---|---|---|
||Si<br>el<br>request<br>presenta<br>errores de formato (tags<br>inválidos, sin cerrar, datos|||
|arrayErroresFormato|que<br>no<br>corresponden al tipo de<br>dato del elemento, etc), en<br>este array se detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



**_Consultar Tipos Categoría EmisorTratamiento de observaciones validaciones del negocio._** 

**2** 

#### **.5.19 Consultar Tipos Categoría Emisor** 

Este método permite obtener los códigos y la descripción de los tipos de categorías de emisor. 

##### **2 .5.19.1 Mensaje de Solicitud Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0084-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0084-06.png)


Donde: 

**<authRequest>** es del tipo **<u>AuthType.</u>** Contiene la información referente a la autenticación 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposCategoriaEmisorRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> </rem:consultarTiposCategoriaEmisorRequest> </soapenv:Body> </soapenv:Envelope> 

**_Consultar Tipos Categoría EmisorTratamiento de observaciones validaciones del negocio._** 

**1** 

**.1.1.3 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0085-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0085-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0085-06.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposCategoriaEmisorResponse> <consultarCategoriasEmisorReturn> <!--Optional:--> <arrayCategoriasEmisor> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayCategoriasEmisor> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarCategoriasEmisorReturn> </rem:consultarTiposCategoriaEmisorResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<consultarTiposCategoriasEmisorResponse>** es del tipo **ConsultarTiposCategoriasEmisorResponseType** que contiene un elemento consultarTiposContingenciaReturn del tipo **ConsultarTiposCategoriaEmisorReturnType** 

**_Consultar Tipos Categoría EmisorTratamiento de observaciones validaciones_** 

**_del negocio._** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayCategoriasEmisor|Codigo y descripción de los<br>tipos de categorías<br>del<br> <br>emisor|S|ArrayCodigosDescripcionType|
|arrayErroresFormato|Si<br>el<br>request<br>presenta<br>errores de formato (tags<br>inválidos, sin cerrar, datos<br>que no corresponden al tipo<br>de dato del elemento, etc),<br>en este array se<br>detallan dichos errores|N|ArrayCodigosDescripcionStringType|



**_Consultar Tipos Categoría ReceptorTratamiento de observaciones validaciones del negocio._** 

###### **2** 

#### **.5.20 Consultar Tipos Categoría Receptor** 

Este método permite obtener los códigos y la descripción de los tipos de categorías de receptor. 

###### **2** 

**.5.20.1 Mensaje de Solicitud Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0087-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0087-07.png)


Donde: 

**<authRequest>** es del tipo **<u>AuthType.</u>** Contiene la información referente a la autenticación 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposCategoriaReceptorRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> </rem:consultarTiposCategoriaReceptorRequest> </soapenv:Body> </soapenv:Envelope> 

**1** 

**.1.1.4 Mensaje de Respuesta** 

**Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0087-14.png)


**_Consultar Tipos Categoría ReceptorTratamiento de observaciones_** 

**_validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0088-02.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0088-03.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposCategoriaReceptorResponse> <consultarCategoriasReceptorReturn> <!--Optional:--> <arrayCategoriasReceptor> 

<!--1 or more repetitions:--> <codigoDescripcionString> 

<codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayCategoriasReceptor> <!--Optional:--> <arrayErroresFormato> 

<!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> 

<descripcion> **string** </descripcion> 

</codigoDescripcionString> 

</arrayErroresFormato> </consultarCategoriasReceptorReturn> </rem:consultarTiposCategoriaReceptorResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<consultarTiposCategoriaReceptorResponse>** es del tipo **ConsultarCategoriasReceptorResponseType** que contiene un elemento consultarTiposContingenciaReturn del tipo **ConsultarCategoriasReceptorReturnType** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayCategoriasReceptor|Codigo y descripción de<br>los tipos de categorías<br>del<br>receptor|S|ArrayCodigosDescripcionType|



**_Consultar Tipos EstadoTratamiento de observaciones validaciones del negocio._** 

||Si<br>el<br>request<br>presenta<br>errores de formato (tags<br>inválidos, sin cerrar, datos|||
|---|---|---|---|
|arrayErroresFormato|que no corresponden al<br>tipo de dato del elemento,|N|ArrayCodigosDescripcionStringType|
||etc), en este array se|||
||detallan<br>dichos errores|||



#### **2.5.21 Consultar Tipos Estado** 

Este método permite obtener los códigos y la descripción de los estados posibles en los que puede estar un remito cárnico. 

###### **2** 

**.5.21.1 Mensaje de Solicitud Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0089-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0089-07.png)


Donde: 

**<authRequest>** es del tipo **<u>AuthType.</u>** Contiene la información referente a la autenticación 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEstadoRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> </rem:consultarTiposEstadoRequest> </soapenv:Body> </soapenv:Envelope> 

**_Consultar Tipos EstadoTratamiento de observaciones validaciones del negocio._** 

**1** 

**.1.1.5 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0090-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0090-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0090-06.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEstadoResponse> <!--Optional:--> <consultarTiposEstadoReturn> <!--Optional:--> <arrayTiposEstado> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo **string** codigo> <descripcion **string** descripcion> </codigoDescripcionString> </arrayTiposEstado> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarTiposEstadoReturn> </rem:consultarTiposEstadoResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<consultarTiposEstadoResponse>** es del tipo **<ConsultarTiposEstadoResponseType>** que contiene el elemento consultarTiposEstadoReturn del tipo **ConsultarTiposEstadoReturnType** que contiene los siguientes elementos 

**_Consultar Tipos EstadoTratamiento de observaciones validaciones del_** 

**_negocio._** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayTiposEstado|Contiene<br>datos<br>los<br>correspondientes<br>a los tipos de<br>estados<br>remito.<br>del|N|ArrayCodigosDescripcionesStringType|--|
|arrayErroresFormato|Si<br>el<br>request<br>presenta errores de<br>formato<br>(tags<br>inválidos, sin cerrar,<br>datos<br>que<br>corresponden<br>no<br>al<br>tipo de dato del<br>elemento, etc), en<br>este<br>array<br>se<br>detallan dichos<br>errores|N|ArrayCodigosDescripcionStringType|--|



**_Consultar Grupos CarneTratamiento de observaciones validaciones del negocio._** 

#### **2.5.22 Consultar Grupos Carne** 

Este método permite obtener los códigos y la descripción de los Grupos en los que se encuentran asociados los distintos tipos de cortes de carne. 

##### **2 .5.22.1 Mensaje de Solicitud Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0092-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0092-05.png)


Donde: 

**<auth>** es del tipo **<u>AuthType.</u>** Contiene la información referente a la autenticación 

###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarGruposCarneRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> </rem:consultarGruposCarneRequest> </soapenv:Body> </soapenv:Envelope> 

###### **1** 

**.1.1.6 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0092-13.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0092-14.png)


**_Consultar Grupos CarneTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0093-01.png)


Donde: 

**<consultarGruposCarneResponse>** es del tipo **<ConsultarGruposCarneType>** que contiene el elemento consultarGruposCarneReturn del tipo **ConsultarGruposCarneReturnType** que contiene los siguientes elementos 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayGruposCarne|Contiene<br>datos<br>los<br>correspondientes<br>a los Grupos de<br>tipos de corte de<br>carne.|N|ArrayCodigosDescripcionesStringType|--|
|arrayErroresFormato|Si<br>presenta errores de<br>formato<br>(tags<br>inválidos, sin cerrar,<br>el<br>request<br>datos<br>que<br>corresponden<br>no<br>al<br>tipo de dato del<br>elemento, etc), en<br>este<br>array<br>se<br>detallan dichos<br>errores|N|ArrayCodigosDescripcionStringType|--|



<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarGruposCarneResponse> <consultarGruposCarneReturn> <!--Optional:--> <arrayGruposCarne> 

<!--1 or more repetitions:--> <codigoDescripcionString> 

<codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayGruposCarne> <!--Optional:--> <arrayErroresFormato> 

<!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> 

**_Consultar Grupos CarneTratamiento de observaciones validaciones del negocio._** 

</consultarGruposCarneReturn> </rem:consultarGruposCarneResponse> </soapenv:Body> </soapenv:Envelope> 

**_Consultar Tipos CarneTratamiento de observaciones validaciones del negocio._** 

###### **2** 

#### **.5.23 Consultar Tipos Carne** 

Este método permite obtener los códigos y la descripción de los Tipos de corte de carne. 

##### **2 .5.23.1 Mensaje de Solicitud Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0095-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0095-06.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposCarneRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> <codGrupoCarne> **string** </codGrupoCarne> </rem:consultarTiposCarneRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<consultarTiposCarneRequest>** es del tipo **ConsultarTiposCarneRequestType.** Contiene los datos necesarios para la consulta. 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la|S|AuthType|



**_Consultar Tipos CarneTratamiento de observaciones validaciones del_** 

**_negocio._** 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
||autenticación|||
|codGrupoCarne|Codigo del grupo de<br>carne para el que se<br>quiere consultar los<br>tipos de corte de carne|S|string|



**1** 

##### **.1.1.7 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0096-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0096-07.png)


Donde: 

**<consultarTiposCarneResponse>** es del tipo **<ConsultarTiposCarneType>** que contiene el elemento consultarTiposCarneReturn del tipo **ConsultarTiposCarneReturnType** que contiene los siguientes elementos 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayTiposCarne|Contiene<br>datos<br>los<br>correspondientes<br>a los Grupos de<br>tipos de corte de<br>carne.|N|ArrayCodigosDescripcionesStringType|
|arrayErrores|Detalla el o los<br>motivos por los<br>que no se pudo<br>realizar<br>la<br>del<br>consulta<br>grupo indicado|N|ArrayCodigosDescripcionesType|



**_Consultar Tipos CarneTratamiento de observaciones validaciones del_** 

**_negocio._** 

|arrayErroresFormato|Si<br>presenta errores de<br>formato<br>(tags<br>inválidos, sin cerrar,<br>el<br>request<br>datos<br>que<br>corresponden<br>no<br>al<br>tipo de dato del<br>elemento, etc), en|N|ArrayCodigosDescripcionStringType|
|---|---|---|---|
||este<br>array<br>se<br>detallan dichos<br>errores|||



<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposCarneResponse> <consultarTiposCarneReturn> <!--Optional:--> <arrayTiposCarne> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayTiposCarne> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarTiposCarneReturn> </rem:consultarTiposCarneResponse> </soapenv:Body> </soapenv:Envelope> 

**_DummyTratamiento de observaciones validaciones del_** 

**2** 

#### **.5.24 Dummy** 

Permite verificar el funcionamiento del presente WS. 

**2** 

##### **.5.24.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
<soapenv:Header/>
<soapenv:Body/>
</soapenv:Envelope>
```

###### **2** 

##### **.5.24.2 Mensaje de Respuesta** 

Retorna el resultado de la verificación de los elementos principales de infraestructura del servicio. 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0098-12.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0098-13.png)


`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <tab:dummyResponse> <return> <appserver>` **string** `</appserver> <authserver>` **string** `</authserver> <dbserver>` **string** `</dbserver> </return> </tab:dummyResponse> </soapenv:Body> </soapenv:Envelope>` 

Donde: 

**<dummyResponse>** detalla el resultado de la validación, contiene los siguientes campos: 

###### **<dummyResponse>** 

**_DummyTratamiento de observaciones validaciones del_** 

|**Campo/Grupo**|**Detalle**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|appserver|Servidor de aplicaciones|S|string|
|authserver|Servidor de base de datos|S|string|
|dbserver|Servidor de autenticacion|S|string|



###### **2** 

##### **.5.24.3 Ejemplo para “Dummy”** 

```
<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
<soapenv:Header/>
<soapenv:Body/>
</soapenv:Envelope>
```

```
<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://ar.gob.arca.wsremcarne/RemCarneService/">
<soapenv:Header/>
<soapenv:Body>
<ser:dummyResponse>
<appserver>OK</appserver>
<authserver>OK</authserver>
<dbserver>OK</dbserver>
</ser:dummyResponse>
</soapenv:Body>
</soapenv:Envelope>
```

**_Generar Remito no CategorizadoTratamiento de observaciones validaciones del negocio._** 

###### **2** 

#### **.5.25 Generar Remito no Categorizado** 

Mediante este método se podrán informar los datos necesarios para la generación de un remito nuevo emitido hacia un receptor que no posee CUIT/CUIL/CDI. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se genera el remito según los datos informados. Si el Emisor no es el Titular de la Mercadería el remito quedará Pendiente de Autorizar por el Titular. Si el Emisor es el Titular y la mercadería se remite desde un depósito de un tercero el remito quedará Pendiente de Autorizar por el Depositario. Si el Emisor es Titular de la Mercadería y se remite desde un depósito propio el remito será Emitido. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la generación. 

- Una vez emitido el remito, y luego del plazo de vigencia del mismo, éstequedará automáticamente aceptado. 

###### **2** 

##### **.5.25.1 Mensaje de Solicitud Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0100-10.png)


**_Generar Remito no CategorizadoTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0101-01.png)


`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRecNoCategRequest> <authRequest> <token>` **String** `</token> <sign>` **String** `</sign> <cuitRepresentada>` **CuitSimpleType** `</cuitRepresentada> </authRequest> <idReq>` **IdReqSimpleType** `</idReq> <remito> tipoMovimiento>` **TipoMovimientoSimpleType** `</tipoMovimiento> !--Optional:-->` 

`<puntoEmision>` **PuntoEmisionSimpleType** `</puntoEmision> <!--Optional:--> <cuitTitularMercaderia>` **CuitSimpleType** `</cuitTitularMercaderia> <!--Optional:--> <` 

`cuitDepositario>` **CuitSimpleType** `</cuitDepositario>` 

**_Generar Remito no CategorizadoTratamiento de observaciones validaciones del negocio._** 

```
!--Optional:-->
```

`<tipoReceptor>` **TipoReceptorSimpleType** `</tipoReceptor> <!--Optional:--> <categoriaReceptor>` **short** `</categoriaReceptor> <documentoReceptor>` **long** `</documentoReceptor> <denomReceptor>` **String** `</denomReceptor> <domDestinoCalle>` **String** `</domDestinoCalle> <domDestinoNumero>` **String** `</domDestinoNumero> <domDestinoCp>` **String** `</domDestinoCp> <domDestinoLoc>` **String** `</domDestinoLoc> <domDestinoIdPcia>` **int** `</domDestinoIdPcia> <!--Optional:--> <viaje> <cuitTransportista>` **CuitSimpleType** `</cuitTransportista> <!--Optional:--> <cuitConductor>` **CuitSimpleType** `</cuitConductor> <fechaInicioViaje>` **date** `</fechaInicioViaje> <distanciaKm>` **decimal** `</distanciaKm> <vehiculo> <dominioVehiculo>` **String** `</dominioVehiculo> <!--Optional:--> <dominioAcoplado>` **String** `</dominioAcoplado> </vehiculo> </viaje> <arrayMercaderias> <!--1 or more repetitions:--> <mercaderia> < <orden>codTipoProd>` **OrdenSimpleTypeString** `</codTipoProd></orden> <!--Optional:--> <tropa>` **tropaSimpleType** `</tropa> <!--Optional:--> <kilos>` **Decimal** `</kilos> <!--Optional:--> <unidades>` **Decimal** `</unidades> <!--Optional:--> <kilosRec>` **Decimal** `</kilosRec> <!--Optional:--> < </mercauni` **`d`** `adesRec>eria>` **Decimal** `</unidadesRec> </arrayMercaderias> <!--Optional:--> < </remito>codRemRedestinado>` **long** `</codRemRedestinado> </rem:generarRemitoRecNoCategRequest> </soapenv:Body> </soapenv:Envelope>` 

**_Generar Remito no CategorizadoTratamiento de observaciones validaciones del negocio._** 

Donde: 

**<generarRemitoRecNoCategRequest>** es del tipo **GenerarRemitoRecNoCategRequestType.** Contiene los datos necesarios para la consulta. 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|authRequest|Contiene información referida a<br>la autenticación|S|AuthRequestType|--|
|idReq|Número que utiliza el cliente<br>para identificar de manera única<br>el pedido de generación del<br>remito, el mismo debe ser único<br>por Punto de Emisión. Su<br>principal uso es evitar la<br>generación repetida ante un<br>envío por error del mismo<br>comprobante.|S|IdReqSimpleType|--|
|remito|Contiene los datos necesarios<br>para iniciar la generación del<br>Remito|S|RemitoType|--|



###### **2** 

##### **.5.25.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0103-07.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0103-08.png)


**_Generar Remito no CategorizadoTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0104-01.png)


Donde: 

###### **<GenerarRemitoRecNoCategResponse>** es del tipo 

**<GenerarRemitoRecNoCategResponseType>** que contiene el elemento generarRemitoReturn del tipo RemitoReturnType que contiene los siguientes elementos 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>ARCA para identificar el<br>remito<br>autorizado/denegado|N|long|
|tipoComprobante||N|short|
|puntoEmision||N|PuntoEmisionSimpleType<br>#|
|datosEmision||N|DatosEmisionType|
|estado||N|String|
|qr||N|base64Binary|
|resultado||S|String|
|evento||N|CodigoDescripcionType|
|arrayObservaciones||N|#ArrayCodigosDescripcionType|
|arrayErrores||N|#ArrayCodigosDescripcionType|
|arrayErroresFormato||N|#ArrayCodigosDescripcionStringType|



**_Consultar ProvinciasTratamiento de observaciones validaciones del_** 

###### **2** 

#### **.5.26 Consultar Provincias** 

Mediante este metodo permite obtener los codigos y descripciones de las provincias. 

###### **2** 

##### **.5.26.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0105-07.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0105-08.png)


```
<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/">
```

`<soapenv:Header/> <soapenv:Body> <rem:consultarProvinciasRequest> <authRequest> <token>` **String** `</token> <sign>` **String** `</sign> <cuitRepresentada>` **<u>CuitSimpleType</u>** <u>`</cuitRepresentada>`</u> `</authRequest> </rem:consultarProvinciasRequest> </soapenv:Body> </soapenv:Envelope>` 

Donde: 

**<consultarProvinciasRequest>** es del tipo **ConsultarProvinciasRequestType.** Contiene los datos necesarios para la consulta. 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la|S|AuthType|



**_Consultar ProvinciasTratamiento de observaciones validaciones del_** 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
||autenticación|||
|codGrupoCarne|Codigo del grupo de<br>carne para el que se<br>quiere consultar los<br>tipos de corte de carne|S|string|



###### **2** 

##### **.5.26.2 Mensaje de Respuesta Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0106-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0106-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0106-06.png)


Donde: 

**<ConsultarProvinciasResponse>** es del tipo **<ConsultarProvinciasResponseType>** que contiene el elemento ConsultarProvinciasReturn del tipo **ConsultarProvinciasReturnType** que contiene los siguientes elementos 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayProvincias|Contiene<br>datos<br>correspondientes<br>a<br> <br>las<br> <br>provincias<br>los|N|ArrayCodigosDescripcionesStringType|
|arrayErrores|Detalla el o los<br>motivos por los<br>que no se pudo<br>realizar<br>la<br>del<br>consulta<br>grupo indicado|N|ArrayCodigosDescripcionesType|



**_Consultar ProvinciasTratamiento de observaciones validaciones del_** 

|arrayErroresFormato|Si<br>presenta errores de<br>formato<br>(tags<br>inválidos, sin cerrar,<br>el<br>request<br>datos<br>que<br>corresponden<br>no<br>al<br>tipo de dato del<br>elemento, etc), en|N|ArrayCodigosDescripcionStringType|
|---|---|---|---|
||este<br>array<br>se<br>detallan dichos<br>errores|||



**_Consultar ProvinciasSimple_** 

## **3 Definición de tipos de datos** 

### **_3.1 Simple Types_** 

|**Type**|**Tipo de dato**<br>**primitivo**|Restricción|
|---|---|---|
|AutorizacionSimpleType|string|**A **= aprueba el remito.<br>**D **= deniega el remito**.**|
|CuitSimpleType|long|Longitud 11.|
|EstadoRecepcionSimpleType|string|**ACE **= remito aceptado totalmente (se acepta<br>toda la mercadería remitida)<br>**ACP **= remito aceptado parcialmente (se acepta<br>parte de la mercadería remitida) **NAC **= remito<br>no aceptado (no se acepta<br>nada<br> <br>de<br> <br>la<br> <br>mercadería<br> <br>remitida)|
|EstadoRemitoSimpleType|string|Puede tomar valores de 3 caracteres. Se<br>obtienen con la consulta de Tipos Estado<br>Remito|
|IdReqSimpleType|long|Valor mínimo permitido 1<br>Valor máx permitido 999999999999999|
|CantidadSimpleType|decimal|Valor mínimo permitido 0<br>Valor máx permitido 999999.99|
|NumeroRemitoSimpleType|long|Puede tomar los valores comprendidos en el<br>intervalo desde 1 hasta 99999999|
|OrdenSimpleType|int|Valor mínimo permitido 1<br>Valor máx permitido 9999|
|PuntoEmisionSimpleType|short|Puede tomar los valores comprendidos en el<br>intervalo desde 1 hasta 99999|
|ResultadoSimpleType|string|**A**: Aprobado, **O**:<br>Observado, **R**:<br>Rechazado|
|RolAutorizadorSimpleType|string|Roles posibles para un autorizador<br>**TIT **= Titular<br>**DEP **= Depositario|
|Texto250SimpleType|string|Texto hasta 250 caracteres.|
|TipoMovimientoSimpleType|string|**ENV**: Envío Normal<br>**REP**: Reparto<br>**PLA**: Retiro en Planta<br>**RED**: Redestino|
|TipoReceptorSimpleType|string|**EM**: DEPOSITO EMISOR<br>**MI**: MERCADO INTERNO|
|TropaSimpleType|long|Puede tomar los valores comprendidos en el<br>intervalo desde 1 hasta 9999999999.|



**_Consultar ProvinciasComplex_** 

### **_3.2 Complex Type_** 

###### **AuthRequestType.** Contiene la información referente a la autenticación 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0109-03.png)


|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el<br>WSAA|S|string|--|
|Sign|Signature devuelta por<br>el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente<br>representado|S|CuitSimpleType|11|



###### **ArrayCodigosDescripcionesType** es un array de elementos codigoDescripcion del tipo **CodigoDescripcionType** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0109-06.png)


###### **CodigoDescripcionType.** 

|Campo / Grupo|Descripción|Obligatorio|Tipo|Longitud|
|---|---|---|---|---|
|Código|Indentificador del tipo que<br>representa|S|short|--|
|Descripción|Descripción del código|S|string|--|



###### **ArrayCodigosDescripcionesStringType** es un array de elementos codigoDescripcionString del tipo **CodigoDescripcionStringType** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0109-10.png)


**_Consultar ProvinciasComplex_** 

|**CodigoDescripcio**|**nStringType.**||||
|---|---|---|---|---|
|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|Código|Indentificador del tipo que<br>representa|S|string|--|
|Descripción|Descripción del código|S|string|--|



###### **<ConsultarRemitoRequestType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0110-03.png)


|**Campo / Grupo**|**Descripción**|**Obl.**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo ARCA del remito que se quiere<br>consultar|N|long|
|idReq|Número del cliente que identifica<br>el remito a consultar|N|IdReqSimpleType|
|cuitEmisor|CUIT del emisor del remito que se<br>quiere<br> <br>consultar|N|CuitSimpleType|
|tipoComprobante|Codigo del tipos de comprobante<br>para<br> <br>remito<br> <br>cárnico<br> <br>995|N|short|
|puntoEmision|Nro. del punto de emisión para el que<br>se consulta|N|PuntoEmisionSimpleType|
|nroComprobante|Nro. del comprobante emitido|N|NumeroRemitoSimpleType|



**<RemitoReturnType>** 

**_Consultar ProvinciasComplex_** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0111-01.png)


|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto<br>por ARCA para<br>identificar el<br>remito<br>generado/emitido|N|long|
|tipoComprobante|Para remito<br>cárnico<br> <br>995|N|short|
|puntoEmision|Numero del punto<br>de emisión|N|PuntoEmisionSimpleType|
|datosEmision|Datos de la<br>aprobación del<br>remito si de la<br>generación<br>resulta emitido|N|DatosEmisionType|
|estado|Estado en que<br>quedó generado<br>el remito|N|EstadoRemitoSimpleType|
|qr|QR para imprimir<br>en el<br>comprobante en<br>caso de quedar<br>emitido el remito|N|Base64Binary|
|resultado|Resultado del<br>requerimiento.<br>A: Aprobado, O:<br>Observado,<br>R: Rechazado|S|ResultadoSimpleType|



**_Consultar ProvinciasComplex_** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|evento|Contiene, de<br>existir, un<br>anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si la solicitud fue<br>observada, detalla<br>el o los motivos de<br>la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla<br>el o los motivos<br>que dieron origen<br>al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request<br>presenta errores de<br>formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo<br>de dato del<br>elemento, etc), en<br>este array se<br>detallan dichos<br>errores|N|ArrayCodigosDescripcionesStringType|



**<ConsultarRemitoReturnType>** 

**_Consultar ProvinciasComplex_** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0113-01.png)


|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|idReq|Codigo del<br>cliente para<br>identificar el<br>remito que<br>envía a<br>generar|N|IdReqSimpleType|
|remito|Datos del<br>remito que se<br>consulta|N|RemitoType|
|qr|Imagen QR<br>para imprimir<br>en el<br>comprobante<br>en caso de<br>que el remito<br>esté emitido|N|Base64Binary|
|evento|Contiene, de<br>existir, un<br>anuncio<br>informativo<br>del sistema.|N|CodigoDescripcionType|



**_Consultar ProvinciasComplex_** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayObservaciones|Si la solicitud<br>fue<br>observada,<br>detalla el o los<br>motivos de la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si la solicitud<br>fue<br>rechazada,<br>detalla el o los<br>motivos que<br>dieron<br>origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request<br>presenta<br>errores de<br>formato (tags<br>inválidos, sin<br>cerrar, datos<br>que no<br>corresponden al<br>tipo de dato del<br>elemento, etc),<br>en este array se<br>detallan dichos<br>errores|N|ArrayCodigosDescripcionesStringType|



**_Consultar ProvinciasComplex_** 

###### **<RemitoType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0115-02.png)


|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por ARCA<br>para identificar el remito<br>generado|N|long|
|tipoComprobante|Para remito cárnico siempre<br>será<br> <br>995|S|Short|
|tipoMovimiento|Indica el movimiento que se<br>desea realizar.|S|TipoMovimientoSimpleType|
|categoríaEmisor|Tipo de categoría a la que<br>pertenece el Emisor|N|Short|
|puntoEmision|Numero del punto de<br>emisión|N|PuntoEmisionSimpleType|
|cuitTitularMercaderia|Cuit del dueño de la<br>mercadería|N|CuitSimpleType|
|cuitDepositario|Cuit del depositario de la<br>mercadería, para el caso de<br>que el envío se realice desde<br>un depósito que no<br>pertenece al emisor del<br>remito.|N|CuitSimpleType|
|tipoReceptor|Indica si el traslado es a|N|TipoReceptorSimpleType|



**_Consultar ProvinciasComplex_** 

||otro domicilio del Emisor, o a<br>un Receptor del mercado<br>interno.|||
|---|---|---|---|
|categoríaReceptor|Tipo de categoría a la que<br>pertenece el Emisor|N|Short|
|cuitReceptor|Cuit del destinatario del<br>remito. Será obligatorio<br>excepto que el<br>tipoMovimiento sea “RP -<br>Reparto”|N|CuitSimpleType|
|codDomOrigen|Indica el código del domicilio<br>desde donde se traslada la<br>mercadería (Nro. de Orden del<br>Sistema Registral). Es<br>obligatorio indicarlo al generar<br>un remito con domicilio de<br>origen de un Depositario. Si se<br>informa en 0 (cero) se tomará<br>el domicilio fiscal del<br>Depositario, de lo contrario<br>será el nro. de orden del<br>domicilio comercial.<br>Si la mercadería se traslada<br>desde el domicilio propio del<br>Emisor no es necesario<br>informarlo ya que se toma el<br>domicilio asociado al Punto de<br>Emisión. Para obtener código<br>domicilio Depositario utilizar<br>consultarCodigosDomicilio<br>con Cuit correspondiente.|N|long|
|codDomDestino|Código del domicilio del<br>receptor (Nro. de Orden del<br>Sistema Registral). Será<br>obligatorio excepto que el<br>tipoMovimiento sea “Reparto”<br>o “Retiro en Planta”. Para otro<br>tipo de movimiento, si se<br>informa en 0 (cero) se tomará<br>el domicilio fiscal del receptor,<br>de lo contrario será el nro. de<br>orden del domicilio comercial.<br>El código se obtiene a través<br>de consultarCodigosDomicilio<br>con Cuit correspondiente.|N|long|
|viaje|Información agrupada de los<br>datos del viaje.|N|ViajeType|
|arrayMercaderias<br>estado|Detalle de los ítems de<br>mercadería que conforman<br>el remito<br>Estado en que se encuentra|S<br>N|ArrayMercaderiasType<br>EstadoRemitoSimpleType|



**_Consultar ProvinciasComplex_** 

||el remito|||
|---|---|---|---|
|datosEmision|Información generada<br>cuando el remito se<br>encuentra emitido|N|DatosEmisionType|
||Código del remito que se|||
|codRemRedestinar|“redestina” con la<br>generación de este remito|N|long|
|arrayContingencias|Contingencias del remito|N|ArrayContingenciasType|



###### **<ConsultarRemitosReturnType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0117-03.png)


|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayRemitos|Arreglo con los remitos<br>que coinciden con los<br>parámetros de la<br>búsqueda|N|ArrayRemitosConsultaType|
|nroPagina|Numero de página<br>devuelta|N|short|
|hayMas|Indica si existen más<br>resultados posteriores<br>a los devueltos en esta<br>página|N|SiNoSimpleType|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar, datos<br>que no corresponden al<br>tipo de dato del elemento,<br>etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



**_Consultar ProvinciasComplex_** 

###### **ArrayRemitosConsultaType** es un array de elementos remitosConsulta del tipo **<u>RemitoConsultaType</u>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0118-02.png)


###### **<RemitoConsultaType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0118-04.png)


|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|cuitEmisor|CUIT del Emisor del remito|S|CuitSimpleType|
|codRemito|Codigo ARCA del remito que se quiere<br>consultar|S|long|
|puntoEmision|Nro. del punto de emisión del remito|S|PuntoEmisionSimpleType|
|tipoComprobante|Codigo del tipos de comprobante<br>para remito cárnico (995)|S|short|
|nroRemito|Numero otorgado por ARCA en la<br>emisión del remito|N|NumeroRemitoSimpleType|
|idReq|Número del cliente que identifica el<br>remito a consultar.|N|IdReqSimpleType|
|estadoActual|Estado actual del remito|S|EstadoRemitoSimpleType|
|fechaOper|Fecha de realización de la<br>operación por la cual se consultó<br>(según el rol del usuario<br>consultante).<br>Puede ser la emisión, la autorización<br>o la recepción|N|date|



**_Consultar ProvinciasComplex_** 

###### **ArrayInfoEstadosRemitoType** es un array de elementos estados del tipo **InfoEstadoRemitoType** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0119-02.png)


###### **InfoEstadoRemitoType.** 

|Campo / Grupo|Descripción|Obligatorio|Tipo|
|---|---|---|---|
|Estado|Estado de un remito|S|EstadoRemitoSimpleType|
|Fecha|Fecha a partir de la cual se<br>encontraba<br> <br>en<br> <br>ese<br> <br>estado|S|date|
|cuitUsuario|CUIT que operó el remito y originó<br>el<br> <br>cambio<br> <br>de<br> <br>estado|S|CuitSimpleType|
|cuitDesc|Descripción corta del usuario que<br>originó el cambio de estado|S|Texto250SimpleType|



###### **<ArrayMercaderiasType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0119-06.png)


###### **<MercaderiaType>** 

|**Campo/Grupo**|**Descripción**|**Oblig.**|**Tipo**|
|---|---|---|---|
|orden|Nro. de orden que identifica el<br>item en el remito|S|OrdenSimpleType|
|codTipoProd|Codigo de la mercadería.|S|string|
|tropa|Nro. de tropa al que pertenece el<br>ítem, si corresponde informar|N|TropaSimpleType|
|kilos|Cantidad total de kilos del ítem|S|CantidadSimpleType|
|unidades|Cantidad total de unidades del<br>ítem|S|CantidadSimpleType|
||Cantidad total de kilos del ítem|||
|kilosRec|aceptada por el receptor. Este<br>elemento va a informarse|N|CantidadSimpleType|



**_Consultar ProvinciasComplex_** 

||como resultado de una consulta<br>de remito, si el mismo ya fue<br>recibido.|||
|---|---|---|---|
|UnidadesRec|Cantidad total de unidades del<br>ítem aceptada por el receptor.<br>Este elemento va a informarse<br>como resultado de una consulta<br>de remito, si el mismo<br>ya fue recibido.|N|CantidadSimpleType|



###### **<ViajeType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0120-03.png)


|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|cuitTransportista|Cuit de la Empresa<br>Transportista|S|CuitSimpleType|
|cuitConductor|Cuit/Cuil del conductor del<br>vehículo|N|CuitSimpleType|
|fechaInicioViaje|Fecha de inicio del viaje|S|date|
|distanciaKm|Distancia del viaje en<br>Kilometros|S|decimal|
|vehículo|Datos del vehiculo de<br>transporte.|S|VehiculoType|



###### **<VehiculoType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0120-06.png)


**_Consultar ProvinciasComplex_** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|domicioVehiculo|Chapa patente del<br>vehiculo|S|string|
|domicioAcoplado|Chapa patente del<br>acoplado del vehiculo,<br>si corresponde|N|string|



|**<DatosEmisionType>**|
|---|




![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0121-03.png)


|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|nroRemito|Número asignado al remito<br>correspondiente para el<br>punto de emisión.|S|NumeroRemitoSimpleType|
|codAutorizacion|Codigo de autorización<br>asignado al remito (CRE)|S|long|
|fechaEmision|Fecha en que se emitió el<br>remito|S|date|
|fechaVencimiento|Fecha de vencimiento del<br>remito|S|date|



|**<ArrayContingenciasType>**|
|---|




![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0121-06.png)


**<contingencia>** es del tipo **<ContingenciaType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0121-08.png)


**_Consultar ProvinciasAclaraciones y_** 

Donde: 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|tipoContingencia|Tipo de contingencia<br>reportada. Para identificarlos<br>ver<br>consultarTiposContingencias<br>.|S|short|
|observacion|Descripcion de la<br>contingencia ocurrida|N|Texto250SimpleType|



###### Anexo 

### **_3.3 Aclaraciones y Definiciones_** 

- (1) No se especifica la longitud del atributo token y del atributo sign porque es variable y depende de la respuesta del WSAA. 

- (2) Formato para el tipo de dato date es: AAAA-MM-DD, sin uso horario. 

- (3) El separador de decimales es el punto “ **.** ” 

- (4) El método de redondeo a utilizar es Round Half Even. 

- (5) Error Absoluto y Error Relativo 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_2.pdf-0122-10.png)


Error Absoluto eabs: Es la diferencia entre el valor medido (calculado) y el valor real Error 

Relativo erel : Es el cociente entre el valor error absoluto y el valor real. 

En ambos casos se tomará el valor absoluto, es decir el signo resultante de la operación no se considerará. 

**_Consultar_** 

### **_3.4 Abreviaturas_** 

- (1) WSDL: Web Services Description Language. 

- (2) WS: Web Services. (3) WSREMCARNE: Web Service para pera remitos de Carne. 

