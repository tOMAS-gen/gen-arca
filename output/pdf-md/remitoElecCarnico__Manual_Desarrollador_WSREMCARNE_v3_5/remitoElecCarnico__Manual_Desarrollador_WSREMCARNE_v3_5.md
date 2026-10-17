---
source_pdf: remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf
pages: 156
---

> **Fuente original:** [remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf](../../assets/pdf/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0001-00.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0001-01.png)


**REMITO ELECTRONICO CARNICO WEB SERVICE RemCarneService** 

**Remito de Carnes y subproductos derivados de la faena de bovinos y porcinos** 

**Manual para el Desarrollador** 

**Versión 3.5** 

## **Historial de modificaciones** 

|**Ver**|**Fecha**|**Edición**|**Descripción**|
|---|---|---|---|
|2.0|28-11-2018|SDG SIT/DIF|Versión inicial del documento|
|3.0|15-02-2019|SDG SIT/DIF|Se establecen distintos tipos de movimiento de<br>mercadería, y por ello se modifica la estructura de<br>RemitoType. Se agrega el elemento tipoMovimiento y se<br>modifica la obligatoriedad del resto de los datos<br>Se elimina el elemento caracterReceptor y se agrega la<br>categoriaReceptor<br>Se modifican nombres de elementos para aportar<br>claridad en la operatoria:<br>datosAutorizaciondatosEmision codRemRedestinar<br>codRemRedestinado idClienteidReq<br>Se agregan request de ejemplos para generarRemito<br>Se detallan validaciones efectuadas sobre los elementos<br>del remito, de acuerdo al tipo de movimiento que se<br>indique al generarRemito<br>Se agregan métodos de consulta de remitos<br>Se establece un nuevo detalle de ítems para el<br>remito, y por ello se modifica la estructura de<br>MercaderiaType. Se elimina la unidadMedida, y la<br>cantidad se abre en cantidad de kilos y unidades.|



|3.1|30-04-2019|SDG SIT/DIF|Se habilita el domicilio fiscal como domicilio de destino de<br>la mercadería, y como domicilio de origen solamente en<br>caso de enviarse desde un depositario.<br>El domicilio fiscal será identificado con código “0”<br>(cero)<br>Para indicar que se utiliza el domicilio fiscal en la<br>generación de un remito, el elemento que indica el código<br>de domicilio se debe informar con el valor “0” (cero), si se<br>envía otro valor en dicho elemento el mismo debe<br>corresponder a un domicilio comercial.<br>Si se remite desde el domicilio del emisor, es decir sin<br>utilizar un depositario, el domicilio de origen es<br>el asociado al punto de emisión y debe ser un<br>domicilio comercial.<br>Esta modificación afecta las validaciones y valores<br>enviados/devueltos en:<br>Método generarRemito<br>-<br>elemento codDomOrigen (se informa<br>obligatoriamente al indicar cuitDepositario)<br>elemento codDomDestino<br>-<br>Método consultarRemito<br>-<br>-<br>elemento codDomOrigen<br>elemento codDomDestino<br>Método consultarCodigosDomicilio<br>elemento<br>código<br>-|
|---|---|---|---|
|3.3|18-07-2019|SDG SIT/DIF|-Se agregaron las tablas definitorias de número de tropa,<br>kilos y unidades para generación de remito<br>-Se modifica la tabla 13 de porcinos|
|3<br>.4||||
|3<br>.5|||-Se agrega el método consultarReceptoresValidos|



**_ObjetivoObjetivoObjetiv_** 

## **Contenido** 

# **Y** 

|1.1 Objetivo.............................................................................................................................................6|
|---|
|1.1.1 Funcionalidad...........................................................................................................................6|
|1<br>.2 Estructura general del mensaje deRespuesta(response).................................................................8|
|1<br>.3 Tratamientodeerrores........................................................................................................................9|
|1.3.1 Tratamiento deerroresexcepcionales.......................................................................................9|
|1.3.2 Tratamiento de errores en elWSpor validacionesdeformato....................................................9|
|1.3.3 Tratamiento de errores por validacionesdelnegocio..............................................................12|
|1.3.4 Tratamiento de observaciones validacionesdelnegocio.........................................................13|
|1.4 Tratamientodeeventos....................................................................................................................14|
|1.5 Operatoria.......................................................................................................................................15|
|1.6 Manejo transaccional......................................................................................................................17|
|2 WebServicesdeNegocio.........................................................................................................................18|
|2.1 DireccionesURL..............................................................................................................................18|
|2.2 Sitio de consulta y canaldeatención................................................................................................18|
|2.3 Validaciones sobre laEntidadinformante.........................................................................................18|
|2.4 Autenticación...................................................................................................................................18|
|2.5 Operaciones....................................................................................................................................19|
|2<br>.5.1 Operaciones a realizar según la RGdeaplicación..................................................................20|
|2<br>.5.2 GenerarRemito.......................................................................................................................21|
|2.5.2.1 Mensaje deSolicitud.......................................................................................................21|
|2.5.2.2 Mensaje deRespuesta...................................................................................................24|
|2.5.2.3 EjemplosGenerarRemito................................................................................................26|
|2.5.2.4 Validaciones...................................................................................................................34|
|2.5.3 GenerarRemitoImporte...........................................................................................................45|
|2.5.3.1 Mensaje deSolicitud.......................................................................................................45|
|2.5.3.2 Mensaje deRespuesta...................................................................................................48|
|2.5.3.3 Validaciones...................................................................................................................50|
|2.5.4 AutorizarRemito......................................................................................................................51|
|2.5.4.1 Mensaje deSolicitud.......................................................................................................52|
|2.5.4.2 Mensaje deRespuesta...................................................................................................53|
|2.5.4.3 EjemploAutorizarRemito................................................................................................55|
|2.5.4.4 Validaciones...................................................................................................................56|
|2.5.5 AnularRemito..........................................................................................................................56|
|2<br>.5.5.1 Mensaje deSolicitud.......................................................................................................56|
|2<br>.5.5.2 Mensaje deRespuesta...................................................................................................57|
|2.5.6 EmitirRemitos.........................................................................................................................60|



**_ObjetivoObjetivoObjetiv_** 

|2<br><br>.5.6.1 Mensaje deSolicitud.......................................................................................................60<br>|
|---|
|2<br>.5.6.2 Mensaje deRespuesta...................................................................................................61<br>2<br>.5.7 RegistrarRecepción................................................................................................................63|
|.5.7.1MensajedeSolicitud.......................................................................................................63<br>2|
|<br>.5.7.2 Mensaje deRespuesta...................................................................................................65<br><br>2|
|2<br>.5.8 ModificarViaje.........................................................................................................................68|
|2<br><br>.5.8.1 Mensaje deSolicitud.......................................................................................................68<br>|
|2<br>.5.8.2 Mensaje deRespuesta...................................................................................................69|
|2<br><br>.5.9 InformarContingencia.............................................................................................................72|
|2<br>.5.9.1 Mensaje deSolicitud.......................................................................................................72|
|2<br>.5.9.2 Mensaje deRespuesta...................................................................................................73|
|2<br>.5.10 Consultar ÚltimoRemitoEmitido...........................................................................................76|
|2<br>.5.10.1 MensajedeSolicitud......................................................................................................76|
|2<br>.5.10.2 MensajedeRespuesta..................................................................................................77|
|2<br>.5.11 ConsultarRemito...................................................................................................................78|
|2<br>.5.11.1 MensajedeSolicitud......................................................................................................78|
|2<br><br>.5.11.2 MensajedeRespuesta..................................................................................................79|
|2<br>.5.12 ConsultarRemitos Emisor.....................................................................................................80|
|2<br>.5.12.1 MensajedeSolicitud......................................................................................................80|
|2<br><br>.5.12.2 MensajedeRespuesta..................................................................................................81|
|2<br><br>.5.13 ConsultarRemitos Autorizador.............................................................................................82|
|2<br>.5.13.1 MensajedeSolicitud......................................................................................................82|
|2<br>.5.13.2 MensajedeRespuesta..................................................................................................84|
|2<br>.5.14 ConsultarRemitos Receptor.................................................................................................85|
|2<br>.5.14.1 MensajedeSolicitud......................................................................................................85|
|2<br>.5.14.2 MensajedeRespuesta..................................................................................................87|
|2<br><br>.5.15 Consultar Estados deunRemito............................................................................................87|
|2<br>.5.15.1 MensajedeSolicitud......................................................................................................87|
|2<br><br>.5.15.2 MensajedeRespuesta..................................................................................................88|
|2<br>.5.16 ConsultarCódigosDomicilio..................................................................................................90|
|2<br>.5.16.1 MensajedeSolicitud......................................................................................................90|
|2<br>.5.16.2 MensajedeRespuesta..................................................................................................91|
|2<br>.5.17 Consultar Puntos deEmisión................................................................................................93|
|2<br>.5.17.1 MensajedeSolicitud......................................................................................................93|
|2<br><br>.5.17.2 MensajedeRespuesta..................................................................................................94|
|2<br>.5.18 ConsultarTipos Comprobante..............................................................................................95|
|2<br>.5.18.1 MensajedeSolicitud......................................................................................................95|
|1<br>.1.1.1 MensajedeRespuesta....................................................................................................96|
|2<br>.5.19 ConsultarTipos Contingencia...............................................................................................98|
|2<br>.5.19.1 MensajedeSolicitud......................................................................................................98|
|1<br>.1.1.2 MensajedeRespuesta....................................................................................................98|
|2<br>520ConsultarTiposCategoríaEmisor101|
|..  .......................................................................................<br>2<br>.5.20.1 MensajedeSolicitud....................................................................................................101|
|1<br><br>.1.1.3 MensajedeRespuesta..................................................................................................102|
|2<br><br>.5.21 Consultar TiposCategoríaReceptor....................................................................................104|
|2<br>.5.21.1 MensajedeSolicitud....................................................................................................104|
|1<br>.1.1.4 MensajedeRespuesta..................................................................................................104|
|2<br>.5.22 ConsultarTipos Estado.......................................................................................................106|
|2<br>.5.22.1 MensajedeSolicitud....................................................................................................106|
|2<br>1<br><br>.1.1.5 MensajedeRespuesta..................................................................................................106<br>523ConsultarGruosCarne109|
|.. p .....................................................................................................<br>2<br>.5.23.1 MensajedeSolicitud....................................................................................................109|
|1<br><br>.1.1.6 MensajedeRespuesta..................................................................................................109|
|2<br><br>.5.24 ConsultarTipos Carne........................................................................................................112|
|2<br>.5.24.1 MensajedeSolicitud....................................................................................................112|
|1<br><br>.1.1.7 MensajedeRespuesta..................................................................................................113|
|2<br>.5.25 Dummy...............................................................................................................................115|
|.5.25.1 MensajedeSolicitud....................................................................................................115<br>2|
|.5.25.2 MensajedeRespuesta................................................................................................115<br>2|



**_ObjetivoObjetivoObjetiv_** 

|2.5.25.3 Ejemplopara“Dummy”................................................................................................116|
|---|
|2<br>.5.26 Generar RemitonoCategorizado........................................................................................117|
|2<br>.5.26.1 MensajedeSolicitud....................................................................................................117<br>|
|2<br>.5.26.2 MensajedeRespuesta................................................................................................120<br>|
|2<br>.5.27 Generar Remito noCategorizadoImporte...........................................................................122|
|2<br>.5.27.1 MensajedeSolicitud....................................................................................................122|
|2<br>.5.27.2 MensajedeRespuesta................................................................................................125<br>|
|2<br>.5.28 ConsultarRemitoImporte....................................................................................................126|
|2<br>.5.28.1 MensajedeSolicitud....................................................................................................126|
|2<br>.5.28.2 MensajedeRespuesta................................................................................................127|
|2<br>.5.29 ConsultarProvincias...........................................................................................................129|
|.5.29.1 MensajedeSolicitud....................................................................................................129<br><br>2|
|Esquema..................................................................................................................................129|
|.5.29.2 MensajedeRespuesta................................................................................................130<br>2|
|Esquema..................................................................................................................................130<br>|
|2.5.30 ConsultarReceptores Válidos.............................................................................................131|
|2<br>.5.30.1 MensajedeSolicitud....................................................................................................131|
|2<br>.5.30.2 MensajedeRespuesta................................................................................................132<br>|
|3 Definición de tiposdedatos...................................................................................................................133|
|3.1 SimpleTypes.................................................................................................................................133|
|3.2 ComplexType................................................................................................................................134|
|3.3 AclaracionesyDefiniciones............................................................................................................154|
|3.4 Abreviaturas..................................................................................................................................155|



## **_1.1 Objetivo_** 

Brindar la información necesaria para desarrollar un cliente del Web Service para Remitos de Carne. 

##### **1** 

**.1.1 Funcionalidad** 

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

**_ObjetivoObjetivoObjetiv_** 

- Tipos de estado 

`o` Tipos de contingencia `o` Tipos Categoría Emisor `o` Tipos Categoría Receptor `o` Grupos de Carne 

   - Tipos de Carne 

- dummy 

Este documento debe complementarse con el documento relativo al SERVICIO DE AUTENTICACION DE CONTRIBUYENTES DE ARCA y Resoluciones Generales que norman los proyectos pertinentes. 

**_Estructura general del mensaje de Respuesta_** 

## **_1.2 Estructura general del mensaje de Respuesta (response)_** 

Los mensajes de respuesta que se transmiten tienen implementado el subelemento opcional <Header>, que se contempla en la estructura SOAP. En este webservice se utiliza para brindar información contextual relacionada con el proceso del mensaje. El procesamiento de dicha información no es obligatoria en los respectivos clientes, pero contribuye con información contextual de procesamiento que es de utilidad ante posibleseventualidades. 

Ejemplo de mensaje de respuesta en el ambiente de Testing 

<?xml version='1.0' encoding='UTF-8'?> 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> 

**<S:Header>** 

**<info xmlns="https://ar.gob.arca.** <u>wsremcarne/RemCarneService</u> **<u>/"></u> <ambiente>Testing - vii</ambiente> <fecha>2017-06-22T17:49:06.970-03:00</fecha> </info>** 

**</S:Header>** 

</S:Body> 

</S:Body> 

Ejemplo de mensaje de respuesta en el ambiente de Producción 

<?xml version='1.0' encoding='UTF-8'?> 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> 

**<S:Header>** 

**<info xmlns="https://ar.gob.arca.** <u>wsremcarne/RemCarneService</u> **<u>/"></u> <ambiente>Produccion - bus</ambiente> <fecha>2017-06-22T17:49:06.970-03:00</fecha>** 

**</info>** 

**</S:Header>** 

</S:Body> 

</S:Body> 

**_Tratamiento de errores excepcionalesTratamiento de observaciones validaciones del negocio.Tratamiento de errores excepcionales_** 

## **_1.3 Tratamiento de errores_** 

En este WS existen tres tipos de errores que hacen que se genere un rechazo a los requerimientos del cliente, los mismos son: Errores Excepcionales, Errores de Formato y Errores de Negocio. 

##### **1** 

### **.3.1 Tratamiento de errores excepcionales** 

Los errores excepcionales serán del tipo descriptivo y tendrán el siguiente tratamiento: 

<S:Envelope xmlns:S= "http://schemas.xmlsoap.org/soap/envelope/"> 

<S:Body> 

<ns2:Fault xmlns:ns2="http://schemas.xmlsoap.org/soap/envelope/" 

xmlns:ns3="http://www.w3.org/2003/05/soap-envelope"> <faultcode>ns3: Receiver</faultcode> 

<faultstring>[wscommon_007] La firma no corresponde al token 

enviado.</faultstring> 

</ns2:Fault> </S:Body> (ejemplo) 

**donde:** 

**<faultstring>** es del tipo string 

**Describe al error que se generó al procesar la solicitud.** 

**Los errores excepcionales incluyen también errores de estructura (ej: tags sin cerrar, con nombres incorrectos o en orden incorrecto) y de tipos de datos.** 

##### **1** 

### **.3.2 Tratamiento de errores en el WS por validaciones de formato** 

El tratamiento de errores originados por validaciones de formato (definido en los diferentes tipos de datos), para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope 

xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelop e/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneServi ce/"> 

<soapenv:Header/> <soapenv:Body> 

<arrayErroresFormato> 

**_errores_** 

**_Tratamiento de errores en el WS por validaciones de formatoTratamiento de observaciones validaciones del negocio.Tratamiento de_** 

<codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> 

Donde: 

##### **<arrayErroresFormato>** es del tipo <u>ArrayCodigosDescripcionesStringType</u> que es un array de **<codigoDescripcionString>** 

|**<codigoDescripcionString>**|
|---|
|**Campo**<br>**Descripción**|
|Código de error<br>Código|
|descripción<br>Descripción del error|



Cabe aclarar que, de no superar alguna de las validaciones de formato, el WS devolverá el arrayErroresFormato y no continuará con las validaciones de negocio, por lo cual no existirá el elemento arrayErrores. Son excluyentes. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelop e/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneServi ce/"> <soapenv:Header/> <soapenv:Body> … <arrayErroresFormato> <codigoDescripcionString> <codigo> **cvc-datatype-valid.1.2.1** </codigo> <descripcion> **'?' no es un valor válido para un tipo de dato entero.** </descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo> **cvc-type.3.1.3** </codigo> <descripcion> **El valor '?' en el elemento ' cuitTitularMercaderia' no es válido.** </descripcion> </codigoDescripcionString> ... <arrayErroresFormato> … 

</soapenv:Envelope> 

**_Tratamiento de errores en el WS por validaciones de formatoTratamiento de observaciones validaciones del negocio.Tratamiento de_** 

**_errores_** 

(Ejemplo) 

**_Tratamiento de errores por validaciones del negocio.Tratamiento de observaciones validaciones del negocio.Tratamiento de_** 

**_errores_** 

##### **1** 

### **.3.3 Tratamiento de errores por validaciones del negocio.** 

El tratamiento de errores originados por validaciones del negocio, para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelop e/" xmlns:ser=“ http://ar.gob.arca.wsremcarne/RemCarneService/”> <soapenv:Header/> <soapenv:Body> … <resultado> **string** </resultado> <errores> <codigoDescripcion> <codigo> **string** <codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </errores> … </soapenv:Body> 

Donde: 

**<errores>** es del tipo ArrayCodigosDescripcionesType que es un array de **<codigoDescripcion>** 

|**<codigoDescripcion>**|
|---|
|**Campo**<br>**Descripción**|
|codigo<br>Código de error|
|descripcion<br>Descripción del error|



**_Tratamiento de observaciones validaciones del negocio.Tratamiento de observaciones validaciones del negocio.Tratamiento de_** 

**_errores_** 

**1** 

**.3.4 Tratamiento de observaciones validaciones del negocio.** 

Las observaciones tendrán lugar cuando alguna validación del negocio no sea superada y esta no implique el rechazo de la operación, es decir la misma será aprobada con observaciones. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelop e/" xmlns:ser=“ http://ar.gob.arca.wsremcarne/RemCarneService/”> 

<soapenv:Header/> <soapenv:Body> 

<observaciones> 

<codigoDescripcion> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </observaciones> 

… </soapenv:Body> 

donde: 

**<observaciones** > es del tipo ArrayCodigosDescripcionesType que es un array de **<codigoDescripcion>** 

|**<cod**|**igoDescripcion>**|
|---|---|
|**Campo**|**Descripción**|
|codigo|Código de observación|
|descripcion|Descripción de la observación|



**_Tratamiento de eventosManejo transaccionalManejo_** 

## **_1.4 Tratamiento de eventos_** 

Los eventos programados se informarán en respuesta a los diferentes métodos disponibles en el presente WS y tendrán el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“ http://ar.gob.arca.wsremcarne/RemCarneService/”> <soapenv:Header/> <soapenv:Body> … <evento> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </evento> … </soapenv:Body> </soapenv:Envelope> 

donde: 

**<eventos** > es del tipo CodigoDescripcionType 

|**Campo**|**Descripción**|
|---|---|
|codigo|Código de evento. Único para un<br>evento dado.|
|descripcion|Detalle del mensaje que se<br>transmite|



**_OperatoriaManejo transaccionalManejo_** 

## **_1.5 Operatoria_** 

El Web Service para Remitos Electrónicos de Carne permite administrar los comprobantes para el traslado automotor de carnes y subproductos derivados de la faena de bovinos y porcinos. Para poder generar remitos electrónicos se deberán declarar previamente los puntos de emisión correspondientes, a través del servicio denominado “Administración de Puntos de Venta y Domicilios”, en la opción “ABM Puntos de Venta/Emisión”. Los nuevos puntos de emisión se deberán dar de alta para el sistema “Remito Electrónico Web Services” y elegir un domicilio de entre los domicilios comerciales declarados en el “Sistema Registral”. 

Los depósitos a utilizar en la operatoria serán aquellos domicilios que se encuentren previamente declarados en el Sistema Registral como domicilio de tipo comercial. 

Los perfiles que intervienen en el Remito Electrónico Cárnico son: 

- Emisor: Es quien confecciona y emite un remito. Es propietario (Titular) de la mercadería que se va a remitir (desde un depósito propio o de un tercero); ó bien es quien posee en un depósito propio la mercadería de un tercero que se va a trasladar. 

Titular: Es el propietario de la mercadería que se va a transportar. Puede ser que el emisor del remito sea también el titular de la mercadería. Solamente cuando el emisor no sea el titular, este último debe acceder al sistema para autorizar el remito que se va a emitir. 

- Depositario: Es quien posee en depósito la mercadería que se va a remitir, pero no confecciona el remito, solamente autoriza el remito que un Emisor Titular confeccionó. Este rol va a existir cuando el Emisor Titular de la mercadería va a remitirla desde el depósito de un tercero (que es el Depositario). 

Receptor: Es el destinatario de la mercadería. 

Una vez emitido el remito, debe Registrar la recepción de la mercadería indicando la Aceptación Total, Parcial o el Rechazo de la mercadería del remito recibido. 

Se establecen distintos tipos de movimiento de mercadería: 

Envío Común : para el traslado de mercadería a un receptor determinado. 

Reparto: para el traslado de mercadería cuando no se posee un Receptor definido previamente. Este movimiento deberá completarse generando los movimientos de Redestino necesarios a fin de especificar el destino de la mercadería incluída en este remito de Reparto. 

Retiro en Planta: para el traslado de mercadería que el Receptor retira en el domicilio del Emisor. 

Redestino: movimiento que permite especificar el destino de la mercadería que haya sido rechazada por el receptor (en caso de que la misma no haya vuelto al emisor), y el destino de la mercadería incluída en un remito de Reparto. Es decir, que los redestinos estarán relacionados a remitos rechazados, aceptados parcialmente o remitos de reparto. 

**_Manejo transaccionalManejo transaccionalManejo_** 

## **_1.6 Manejo transaccional_** 

Si no se obtiene respuesta luego de la invocación de un método, puede haber ocurrido un error de comunicación (corte de conexión, timeout, etc.) De ser así puede ocurrir que el request no llegue a los servidores de ARCA o que llegue y se emita una respuesta pero la misma no llegue al cliente. 

Si se invoca a un método para solicitar la Generación de un Remito y no se obtiene respuesta, puede volver a enviar el mismo remito con el mismo <idReq> o puede utilizar los métodos de consulta de Remito para verificar si se ha Generado/Emitido. Si se invocan otros métodos que implican cambios de datos en el remito y no se obtiene respuesta, deberá utilizarse los métodos de consultas previstos 

**_Tratamiento de observaciones validaciones del negocio.Consultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

# **2 Web Services de Negocio** 

## **_2.1_ Direcciones URL** 

Este servicio se llama en Testing desde: <u>https://fwshomo.arca.gov.ar/wsremcarne/RemCarneService</u> 

Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web. 

##### **Para visualizar el WSDL en Testing:** **<u>https://fwshomo.arca.gov.ar/wsremcarne/RemCarneService?wsdl</u>** 

**Este servicio se llama en Producción desde:** **<u>https://serviciosjava.arca.gob.ar/wsremcarne/RemCarneService</u>** 

Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web. 

**Para visualizar el WSDL en Producción:** **<u>https://serviciosjava.arca.gob.ar/wsremcarne/RemCarneService?wsdl</u>** 

## **_2.2_ Sitio de consulta y canal de atención** 

Para consultas acerca de la arquitectura de Web Services, autenticación y autorización dirigirse a <u>http://www.arca.gob.ar/ws/.</u> 

Las consultas sobre aspectos técnicos del WS deberán ser remitidas a la cuenta sri@arca.gob.ar. Para su mejor tratamiento, se solicita detallar en el asunto la denominación del WS y ambiente de que se trate (Producción y Homologación), como así también adjuntar request **y** response **. Para consultas propias del negocio o normativas, contactarse mediante el sitio** **<u>https://serviciosweb.arca.gob.ar/consultas</u>** 

## **_2.3_ Validaciones sobre la Entidad informante** 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
||100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|CUIT|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
||02<br>1|No debe registrar inconvenientes<br>con su domicilio fiscal|Rechaza|



## **_2.4_ Autenticación** 

**_Tratamiento de observaciones validaciones del negocio.Consultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

Para utilizar cualquiera de los métodos disponibles en el presente WS se deberá remitir la información obtenida del WS de Autenticación y Autorización (WSAA) resultante del proceso de autenticación, mediante el siguiente esquema: 

`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“ http://ar.gob.arca.wsremcarne/RemCarneService/”> <soapenv:Header/> <soapenv:Body> <...Request> <authRequest> <token>` **string** `</token> <sign>` **string** `</sign> <cuitRepresentada>` **long** `</cuitRepresentada> </authRequest>` 

```
.
.
.
.
</...Request>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<authRequest** > es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT de la Contribuyente<br>representada o emisora|S|long|11|



Se validará en todos los casos que la CUIT solicitante se encuentre entre sus representados. El Token y el Sign remitidos deberán ser válidos y no estar vencidos. 

De no superarse algunas de las situaciones descriptas anteriormente retornará un <u>error del tipo excepcional.</u> 

Recordar que para poder consumir el WSAA es necesario obtener un certificado digital desde clave fiscal, y asociarlo al ws “Web Service de Carne”. Al momento de solicitar un Ticket de Acceso por medio del WSAA tener en cuenta que debe enviar el tag service con el valor "wsremcarne". 

Para más información deberá redirigirse a los manuales <u>www.arca.gob.ar/ws.</u> 

**_Operaciones a realizar según la RG de aplicación.Consultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

## **_2.5 Operaciones_** 

### **2.5.1 Operaciones a realizar según la RG de aplicación.** 

Se aplican los siguientes métodos: 

- Generar Remitos 

- Autorizar/Rechazar el Remito por el Titular o el Depositario de la Mercaderia 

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

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.2 Generar Remito** 

Mediante este método se podrán informar los datos necesarios para la generación de un remito nuevo. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se genera el remito según los datos informados. Si el Emisor no es el Titular de la Mercadería el remito quedará Pendiente de Autorizar por el Titular. Si el Emisor es el Titular y la mercadería se remite desde un depósito de un tercero el remito quedará Pendiente de Autorizar por el Depositario. Si el Emisor es Titular de la Mercadería y se remite desde un depósito propio el remito seráEmitido. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la generación. 

#### **2.5.2.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0020-08.png)


**_Generar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0021-01.png)


Donde: 

**<generarRemitoRequest>** es del tipo **<GenerarRemitoRequestType>.** Contiene la información de autenticación y datos para la generación del Remito **.** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|authRequest|Contiene información referida a<br>la autenticación|S|AuthRequestType|--|
|idReq|Número que utiliza el cliente<br>para identificar de manera única<br>el pedido de generación del<br>remito, el mismo debe ser único<br>por Punto de Emisión. Su<br>principal uso es evitar la<br>generación repetida ante un<br>envío por error del mismo<br>comprobante.|S|IdReqSimpleType|--|
|remito|Contiene los datos necesarios<br>para iniciar la generación del<br>Remito|S|RemitoType|--|



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

##### **Request Completo** 

|<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>|
|---|
|xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/">|
|<<br>soapenv:Header/>|
|<<br>soapenv:Body>|
|<rem:generarRemitoRequest><br>|
|<authRequest><br><br>|
|<<br>token>?</token>|
|<<br>sign>?</sign>|
|<<br>cuitRepresentada>?</cuitRepresentada><br>|
|</authRequest><br>|
|<idReq>?</idReq><br>|
|<remito>|
|<<br>!--Optional:-->|
|<<br>codRemito>?</codRemito>|
|<<br><<br><<br><<br>tipoComprobante>?</tipoComprobante><br>tipoMovimiento>?</tipoMovimiento><br>categoriaEmisor>?</categoriaEmisor><br>puntoEmision>?</puntoEmision><br>|
|<<br><<br>cuitTitularMercaderia>?</cuitTitularMercaderia><br>!--Optional:-->|
|<<br><<br>cuitDepositario>?</cuitDepositario><br>!--Optional:-->|
|<<br><<br>tipoReceptor>?</tipoReceptor><br>!--Optional:-->|
|<<br><<br><br>categoriaReceptor>?</categoriaReceptor><br>!--Optional:-->|
|<<br><<br>cuitReceptor>?</cuitReceptor><br>!--Optional:-->|
|<<br><<br>codDomOrigen>?</codDomOrigen><br>!--Optional:-->|
|<<br>codDomDestino>?</codDomDestino>|
|<<br>viaje>|
|<<br><<br>cuitTransportista>?</cuitTransportista><br>!--Optional:-->|
|<<br><<br><<br>cuitConductor>?</cuitConductor><br>fechaInicioViaje>?</fechaInicioViaje><br>distanciaKm>?</distanciaKm><br>|
|<<br>vehiculo>|
|<<br><<br>dominioVehiculo>?</dominioVehiculo><br>!--Optional:-->|
|<<br>dominioAcoplado>?</dominioAcoplado><br>|
|</vehiculo><br>|
|</viaje><br>|
|<arrayMercaderias><br><<br>!--1rmrrtitin-->|
|o oe epeos:|
|<<br>mercaderia><br>|
|<<br>orden>?</orden>|
|<<br>codTipoProd>?</codTipoProd>|
|<<br><<br><<br><<br>!--Optional:--><br>tropa>?</tropa><br>!--Optional:--><br>kilos>?</kilos>|
|<<br>!--Optional:-->|
|<<br>unidades>?</unidades>|
|<<br><<br>!--Optional:--><br>kilosRec>?</kilosRec>|



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|<<br><<br>!--Optional:--><br>unidadesRec>?</unidadesRec>|
|---|
|</mercaderia><br>|
|<<br>/arrayMercaderias>|
|<<br>!--Optional:-->|
|<<br>estado>?</estado>|
|<<br>!--Optional:-->|
|<<br>datosEmision>|
|<<br>nroRemito>?</nroRemito>|
|<<br><<br>codAutorizacion>?</codAutorizacion><br>fechaEmision>?</fechaEmision>|
|<<br>fechaVencimiento>?</fechaVencimiento><br><<br>/datosEmision>|
|<<br>!--Optional:-->|
|<<br><<br><<br>codRemRedestinado>?</codRemRedestinado><br>!--Optional:--><br>arrayContingencias>|
|<<br><<br>!--1 or more repetitions:--><br>contingencia>|
|<<br><<br>tipoContingencia>?</tipoContingencia><br>!--Optional:-->|
|<<br>observacion>?</observacion><br></contingencia>|
|</arrayContingencias>|
|</remito>|
|/rem:generarRemitoRequest><br><|
|/soapenv:Body><br><|
|/soapenv:Envelope><br><|



#### **2.5.2.2 Mensaje de Respuesta** 

**Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0023-05.png)


**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0024-02.png)


Donde: 

**<generarRemitoResponse>** es del tipo **<GenerarRemitoResponseType>** que contiene el elemento generarRemitoReturn del tipo **RemitoReturnType** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|generarRemitoReturn|Resultado de la<br>solicitud|S|RemitoReturnType|--|



##### **Response Completo** 

|<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"|
|---|
|xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"><br><<br>soapenv:Header/><br>|
|<<br><<br><<br><<br><<br><<br><<br><<br>/datosEmision><br>!--Optional:--><br>estado>?</estado><br>!--Optional:--><br>qr>?</qr><br>resultado>?</resultado><br>!--Optional:--><br>evento><br><codigo>?</codigo><br><descripcion>?</descripcion><br><<br>/evento><br><<br>soapenv:Body><br><rem:generarRemitoResponse><br><generarRemitoReturn><br><<br><<br><<br><<br><<br><<br><<br><<br>!--Optional:--><br>codRemito>?</codRemito><br>!--Optional:--><br>tipoComprobante>?</tipoComprobante><br>!--Optional:--><br>puntoEmision>?</puntoEmision><br>!--Optional:--><br>datosEmision><br><<br><<br><<br><<br>nroRemito>?</nroRemito><br>codAutorizacion>?</codAutorizacion><br>fechaEmision>?</fechaEmision><br>fechaVencimiento>?</fechaVencimiento>|
|<<br>!--Optional:-->|
|<<br>arrayObservaciones>|



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

<!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayObservaciones> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </generarRemitoReturn> </rem:generarRemitoResponse> </soapenv:Body> 

</soapenv:Envelope> 

#### **2.5.2.3 Ejemplos Generar Remito** 

- **a. Remito de ENVÍO COMUN, con Emisor que es Titular de la mercadería y realiza el traslado desde el domicilio del punto de emisión (No utilizaun Depositario)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>410</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>ENV</tipoMovimiento> <categoriaEmisor>1</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>11111111111</cuitTitularMercaderia> 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

<tipoReceptor>MI</tipoReceptor> <categoriaReceptor>3</categoriaReceptor> <cuitReceptor>22222222222</cuitReceptor> <codDomDestino>3</codDomDestino> <viaje> <cuitTransportista>33333333333</cuitTransportista> <cuitConductor>44444444444</cuitConductor> <fechaInicioViaje>2019-02-14</fechaInicioViaje> <distanciaKm>670</distanciaKm> <vehiculo> <dominioVehiculo>ARF458</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> <mercaderia> <orden>2</orden> <codTipoProd>6.9</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>0 </unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

- **b. Remito de ENVÍO COMUN, con Emisor que es Titular de la mercadería y realiza el traslado desde el domicilio de un tercero (utiliza unDepositario)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>410</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>ENV</tipoMovimiento> <categoriaEmisor>1</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>11111111111</cuitTitularMercaderia> <cuitDepositario>55555555555</cuitDepositario> 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

<tipoReceptor>MI</tipoReceptor> <categoriaReceptor>3</categoriaReceptor> <cuitReceptor>22222222222</cuitReceptor> <codDomDestino>3</codDomDestino> <viaje> <cuitTransportista>33333333333</cuitTransportista> <cuitConductor>44444444444</cuitConductor> <fechaInicioViaje>2019-02-14</fechaInicioViaje> <distanciaKm>670</distanciaKm> <vehiculo> <dominioVehiculo>ARF458</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> <mercaderia> <orden>2</orden> <codTipoProd>6.9</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>0 </unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

**c. Remito de ENVÍO COMUN, con Emisor que NO es Titular de la mercadería** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>410</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>ENV</tipoMovimiento> <categoriaEmisor>1</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>55555555555</cuitTitularMercaderia> <tipoReceptor>MI</tipoReceptor> <categoriaReceptor>3</categoriaReceptor> 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

<cuitReceptor>22222222222</cuitReceptor> <codDomDestino>3</codDomDestino> <viaje> <cuitTransportista>33333333333</cuitTransportista> <cuitConductor>44444444444</cuitConductor> <fechaInicioViaje>2019-02-14</fechaInicioViaje> <distanciaKm>670</distanciaKm> <vehiculo> <dominioVehiculo>ARF458</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> <mercaderia> <orden>2</orden> <codTipoProd>6.9</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>0 </unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

- **d. Remito de REPARTO, con Emisor que es Titular de la mercadería y realizael traslado desde el domicilio del punto de emisión (No utiliza unDepositario)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>413</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>REP</tipoMovimiento> <categoriaEmisor>2</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>11111111111</cuitTitularMercaderia> <viaje> <cuitTransportista>22222222222</cuitTransportista> <cuitConductor>33333333333</cuitConductor> 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

<fechaInicioViaje>2019-02-15</fechaInicioViaje> <distanciaKm>20</distanciaKm> <vehiculo> <dominioVehiculo>DOM333</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

- **e. Remito de REPARTO, con Emisor que es Titular de la mercadería y realiza el traslado desde el domicilio de un tercero (utiliza un Depositario)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>413</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>REP</tipoMovimiento> <categoriaEmisor>2</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>11111111111</cuitTitularMercaderia> <cuitDepositario>55555555555</cuitDepositario> <viaje> <cuitTransportista>22222222222</cuitTransportista> <cuitConductor>33333333333</cuitConductor> <fechaInicioViaje>2019-02-15</fechaInicioViaje> <distanciaKm>20</distanciaKm> <vehiculo> <dominioVehiculo>DOM333</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

<unidades>4</unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

- **f. Remito de REPARTO, con Emisor que NO es Titular de la mercadería** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>413</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>REP</tipoMovimiento> <categoriaEmisor>2</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>44444444444</cuitTitularMercaderia> <viaje> <cuitTransportista>22222222222</cuitTransportista> <cuitConductor>33333333333</cuitConductor> <fechaInicioViaje>2019-02-15</fechaInicioViaje> <distanciaKm>20</distanciaKm> <vehiculo> <dominioVehiculo>DOM333</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

- **g. Remito de RETIRO EN PLANTA, con Emisor que es Titular de la mercaderíay se realiza la entrega en el domicilio del punto de emisión (NO utiliza un Depositario)** 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"|
|---|
|xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"><br>|
|<<br>soapenv:Header/><br>|
|<<br>soapenv:Body>|
|<rem:generarRemitoRequest><br>|
|<authRequest><br>|
|<<br>token>T</token><br>|
|<<br>sign>S</sign>|
|<<br>cuitRepresentada>11111111111</cuitRepresentada>|
|</authRequest>|
|<idReq>414</idReq>|
|<remito>|
|<<br><<br>tipoComprobante>995</tipoComprobante><br>tipoMovimiento>PLA</tipoMovimiento>|
|<<br>categoriaEmisor>2</categoriaEmisor>|
|<<br>puntoEmision>9000</puntoEmision>|
|<<br>cuitTitularMercaderia>11111111111</cuitTitularMercaderia><br><tipoReceptor>MI</tipoReceptor>|
|<categoriaReceptor>3</categoriaReceptor>|
|<cuitReceptor>22222222222</cuitReceptor>|
|<viaje>|
|<<br>cuitTransportista>33333333333</cuitTransportista>|
|<<br>cuitConductor>44444444444</cuitConductor>|
|<<br>fechaInicioViaje>2019-02-15</fechaInicioViaje><br>|
|<<br>distanciaKm>20</distanciaKm>|
|<<br>vehiculo>|
|<dominioVehiculo>DOM333</dominioVehiculo><br></vehiculo>|
|</viaje>|
|<arrayMercaderias>|
|<mercaderia>|
|<<br>orden>1</orden>|
|<<br>codTipoProd>6.24</codTipoProd>|
|<<br>tropa>121</tropa>|
|<<br>kilos>50</kilos><br>|
|<<br>unidades>4</unidades>|
|</mercaderia>|
|</arrayMercaderias>|
|</remito>|
|/rem:generarRemitoRequest><br><|
|/soapenv:Body><br><|
|</soapenv:Envelope>|



- **h. Remito de RETIRO EN PLANTA, con Emisor que es Titular de la mercaderíay se realiza la entrega en el domicilio de un tercero (utiliza unDepositario)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

- <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> 

   - <token>T</token> <sign>S</sign> 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|<cuitRepresentada>11111111111</cuitRepresentada><br></authRequest>|
|---|
|<idReq>414</idReq><br>|
|<remito>|
|<<br><<br><<br>tipoComprobante>995</tipoComprobante><br>tipoMovimiento>PLA</tipoMovimiento><br>categoriaEmisor>2</categoriaEmisor>|
|<<br><<br><<br>puntoEmision>9000</puntoEmision><br>cuitTitularMercaderia>11111111111</cuitTitularMercaderia><br>cuitDepositario>55555555555</cuitDepositario><br><tipoReceptor>MI</tipoReceptor>|
|<categoriaReceptor>3</categoriaReceptor><br><cuitReceptor>22222222222</cuitReceptor>|
|<viaje><br><<br><<br><<br><<br><<br>cuitTransportista>33333333333</cuitTransportista><br>cuitConductor>44444444444</cuitConductor><br>fechaInicioViaje>2019-02-15</fechaInicioViaje><br>distanciaKm>20</distanciaKm><br>vehiculo><br><dominioVehiculo>DOM333</dominioVehiculo><br></vehiculo>|
|</viaje>|
|<arrayMercaderias>|
|<mercaderia>|
|<<br>orden>1</orden>|
|<<br><<br><<br>codTipoProd>6.24</codTipoProd><br>tropa>121</tropa><br>kilos>50</kilos>|
|<<br>unidades>4</unidades>|
|</mercaderia>|
|</arrayMercaderias>|
|</remito>|
|</rem:generarRemitoRequest>|
|</soapenv:Body>|
|</soapenv:Envelope>|



##### **i. Remito de RETIRO EN PLANTA, con Emisor que NO es Titular dela mercadería** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

<soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>414</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>PLA</tipoMovimiento> <categoriaEmisor>2</categoriaEmisor> <puntoEmision>9000</puntoEmision> 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

<cuitTitularMercaderia>55555555555</cuitTitularMercaderia> <tipoReceptor>MI</tipoReceptor> <categoriaReceptor>3</categoriaReceptor> <cuitReceptor>22222222222</cuitReceptor> <viaje> <cuitTransportista>33333333333</cuitTransportista> <cuitConductor>44444444444</cuitConductor> <fechaInicioViaje>2019-02-15</fechaInicioViaje> <distanciaKm>20</distanciaKm> <vehiculo> <dominioVehiculo>DOM333</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

##### **j. Remito de REDESTINO, con Emisor que NO es Titular de la mercadería** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>414</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>RED</tipoMovimiento> <tipoReceptor>MI</tipoReceptor> <categoriaReceptor>3</categoriaReceptor> <cuitReceptor>22222222222</cuitReceptor> <codDomDestino>3</codDomDestino> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>25</kilos> <unidades>2</unidades> </mercaderia> 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

</arrayMercaderias> <codRemRedestinado>8500</codRemRedestinado> </remito> 

</rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

#### **2.5.2.4 Validaciones** 

|**Campo / concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|---|---|---|---|
|fechaInicioViaje|140|La fecha de inicio del viaje no<br>puede ser anterior a la fecha de<br>proceso|Rechaza|
|puntoEmision|1205|En un movimiento que no sea de<br>REDESTINO debe informar el punto<br>de emisión|Rechaza|
|fechaInicioViaje|1206|En un movimiento que no sea de<br>REDESTINO debe informar la fecha<br>de inicio de viaje|Rechaza|
|distanciaKm|1207|En un movimiento que no sea de<br>REDESTINO debe informar los km de<br>distancia|Rechaza|
|categoriaEmisor|1208|En un movimiento que no sea de<br>REDESTINO debe informar la<br>categoría<br>del<br>emisor|Rechaza|
|cuitRepresentada,<br>cuitTitularMercaderia,<br>cuitDepositario|1212|Si indica que el emisor no es el titular<br>de la mercadería no puede generar un<br>remito desde un<br>depositario|Rechaza|
|cuitRepresentada,<br>cuitDepositario|1213|La cuit del depositario no puede<br>ser igual a la del emisor|Rechaza|
|cuitDepositario,<br>codDomOrigen|214<br>1|Si se remite desde un<br>depositario, tiene que indicar el<br>depósito de origen del mismo|Rechaza|
|cuitDepositario,<br>codDomOrigen|215<br>1|Si no se remite desde un<br>depositario, no tiene que indicar el<br>depósito de origen del traslado, ya<br>que en ese caso corresponde al<br>domicilio del<br>punto<br>de<br>emisión|Rechaza|
|codRemRedestinado|1300|En un movimiento de REDESTINO<br>debe informar el código de remito<br>que está redestinando|Rechaza|



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|**Campo / concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|---|---|---|---|
|codDomDestino|1302|En un movimiento de ENVÍO<br>COMUN o REDESTINO debe<br>informar el depósito destino|Rechaza|
|cuitReceptor|1303|En un movimiento de ENVÍO<br>COMUN o REDESTINO debe<br>informar la cuit del Receptor|Rechaza|
|cuitReceptor,<br>tipoReceptor|1305|En un movimiento de ENVÍO<br>COMUN o REDESTINO para<br>mercado interno, debe informar la<br>categoría del Receptor|Rechaza|
|tipoReceptor|1310|tipoReceptor de Receptor debe<br>tener un valor válido|Rechaza|
|tipoReceptor|1311|En un movimiento de REPARTO<br>no se debe indicar el tipo de<br>Receptor|Rechaza|
|cuitReceptor|1312|No se debe informar la CUIT del<br>receptor|Rechaza|
|codDomDestino|1313|No se debe informar el depósito<br>destino|Rechaza|
|tipoReceptor|1314|En un movimiento de REPARTO<br>no se debe indicar la categoría<br>del Receptor|Rechaza|
|cuitTransportista|1400|En un movimiento que no sea de<br>REDESTINO debe informar la cuit<br>del Transportista|Rechaza|
|dominioVehiculo|1401|En un movimiento que no sea de<br>REDESTINO debe informar el<br>dominio del vehiculo|Rechaza|
|codTipoProd|1502|Formato válido del código de la<br>mercadería|Rechaza|
|tropa|1504|Debe informar el nro. de tropa si la<br>mercadería corresponde a algun<br>dato<br>de<br>la<br>tabla<br>**TROPA**|Rechaza|
|kilos|1506|Debe informar la cantidad de kilos<br>si la mercadería corresponde a las<br>tablas<br>1<br>a<br>6|Rechaza|
|unidades|1507|Debe informar la cantidad de kilos ó<br>de unidades si la mercadería<br>pertenece a una tabla<br>mayor o igual a 7|Rechaza|



#### <u>CÓDIGO DE PRODUCTO CON NÚMERO DE TROPA OBLIGATORIO</u> 

|1.1|
|---|




![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0036-00.png)


<!-- Start of picture text -->
Generar RemitoConsultar ProvinciasTratamiento de observaciones<br>validaciones del negocio.<br>2.10 2.11 2.12 2.13 2.14 2.15 2.16 2.17 2.18 2.19 2.20 2.21 2.22 2.23 2.25 2.26<br>3.8 3.10 3.11 3.12 3.13 3.14 3.15 3.16 3.17 3.18 3.19 3.20 3.21 3.22 3.23 3.24 3.25<br>4.1<br>5.21 5.22 5.23 5.30 5.31 5.32 5.33 5.34 5.35 5.36 5.37<br>6.25 6.43 6.44 6.45 6.46<br>13.18 13.30<br><!-- End of picture text -->

||TABLA 1<br>BOVINA - MEDIA RES CON HUESO|
|---|---|
|1.1|Media res con hueso|
||TABLA 2<br>BOVINA - CORTES DEL CUARTO DELANTERO CON HUESO<br>i|
|.1<br>2|Asado a 10 costillas "plancha" (con hueso)<br>i|
|2<br>.2|Asado a 10 costillas con vacío y matambre (con hueso)<br>i|
|2<br>.3|Asado a 13 costillas "plancha" (con hueso)|
|2<br>.4|Asado con vacío (con hueso)|
|2<br>.5|Asado exportación (con hueso)<br>i|
|2<br>.6|Bife 10 costillas (con hueso)<br>i|
|2<br>.7|Bife 10 costillas con lomo (con hueso)<br>i|
|2<br>.8|Bife 4 costillas con lomo (con hueso)<br>i|
|2<br>.9<br>|Bife ancho 4 costillas (con hueso)<br>i|
|2<br>.10|Corte "chuck and blade": cogote, aguja, carnaza, paleta y asado 5 ó 6 costillas.(con hueso)|
|2<br>.11|Corte "crops": cogote, aguja, bife ancho, carnaza de paleta y parte del asado (con hueso)|
|2<br>.12|Corte "pony": aguja, carnaza, de paleta y parte del asado (con hueso)|
|2<br>.13|Corte "ribs and ponies": bife ancho, aguja, carnaza de paleta y parte del asado (con hueso)|
|2<br>.14 <br>|Cuarto delantero (con hueso)<br>i|
|2<br>.15 <br>|Cuarto delantero 10 costillas (con hueso)<br>i|
|2<br>.16 <br>|Cuarto delantero 3 costillas (con hueso)<br>i|
|2<br>.17|Cuarto delantero 3 costillas con falda (con hueso)|
|2<br>.18 <br>|Cuarto delantero 4 costillas (con hueso)<br>i|
|2<br>.19 <br>|Cuarto delantero 5 costillas (con hueso)<br>i|
|2<br>.20 <br>|Cuarto delantero 8 costillas (con hueso)<br>i|
|2<br>.21|Cuarto delantero 9 costillas (con hueso)|



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

||TABLA 2<br>BOVINA - CORTES DEL CUARTO DELANTERO CON HUESO|
|---|---|
|2<br>.22|Cuarto delantero con vacío (con hueso)|
|2<br>.23|Cuarto delantero sin asado (con hueso)|
|2<br>.24 <br>|Garrón/brazuelo (osobuco)<br>i|
|2<br>.25|Pecho 3 costillas (con hueso)|
|2<br>.26|Pecho de exportación (con hueso)|
|2<br>.27|Otros cortes delanteros con hueso|



||TABLA 3<br>BOVINA - CORTES DEL CUARTO TRASERO CON HUESO|
|---|---|
|.1<br>3|Asado con vacío (con hueso)<br>i|
|3<br>.2|Bife ancho 4 costillas (con hueso)<br>i|
|3<br>.3|Bife angosto con lomo a 4 costillas (con hueso)<br>i|
|3<br>.4|Bife angosto y ancho a 8 costillas con lomo (con hueso)|
|3<br>.5|Bifes angostos con lomo (con hueso)|
|3<br>.6|Bifes angostos con lomo y cuadril (con hueso)|
|3<br>.7|Bifes angostos y anchos (con hueso)<br>i|
|3<br>.8|Cuarto trasero 3 costillas (con hueso)|
|3<br>.9|Nalga de afuera, nalga de adentro y tortuguita (con hueso)|
|3<br>.10|Pierna (con hueso)|
|3<br>.11|Pierna mocha (con hueso)|
|3<br>.12 <br>|Pierna mocha / mocho (con hueso)<br>i|
|3<br>.13 <br>|Pistola 3 costillas (con hueso)<br>i|
|3<br>.14 <br>|Pistola 3 costillas sin garrón (con hueso)<br>i|
|3<br>.15 <br>|Pistola 4 costillas (con hueso)<br>i|
|3<br>.16 <br>|Pistola 5 costillas (con hueso)<br>i|
|3<br>.17 <br>|Pistola 5 costillas sin garrón (con hueso)<br>i|
|3<br>.18 <br>|Pistola 7 costillas (con hueso)<br>i|
|3<br>.19|Pistola 7 costillas sin garrón (con hueso)|
|3<br><br>.20|i<br>Pistola 8 costillas (con hueso)|
|3<br><br>.21|i<br>Pistola 10 costillas (con hueso)|
|3<br>.22|Rueda (con hueso)|
|3<br>.23|Rueda con cuadril / pierna mocha (con hueso)|
|3<br>.24|Rueda con cuadril sin garrón / pierna mocha sin garrón (con hueso)|
|3<br>.25|Rueda sin garrón (con hueso)|
|3<br>.26|Otros cortes traseros con hueso|
||TABLA 4<br>BOVINA - MEDIA RES SIN HUESO|
|4.1|Media res sin hueso (manta)|



||TABLA 5<br>BOVINA - CORTES DEL CUARTO DELANTERO SIN HUESO|
|---|---|
|5<br>.1|Aguja|
|5<br>.2|Aguja con cogote|
|5<br>.3|Aguja con paleta|
|5<br>.4|Asado con vacío (sin hueso)<br>i|
|5<br>.5|Bife ancho con tapa 7 costillas (sin hueso)5|



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

||TABLA 5<br>BOVINA - CORTES DEL CUARTO DELANTERO SIN HUESO|
|---|---|
|5<br>.6|Bife ancho sin tapa 4 costillas (sin hueso)<br>i|
|5<br>.7|Bife ancho sin tapa 5 costillas (sin hueso)<br>i|
|5<br>.8|Bife ancho sin tapa 6 costillas (sin hueso)|
|5<br>.9|i<br>Bife ancho sin tapa 7 costillas (sin hueso)|
|5<br>.10|Brazuelo|
|5<br>.11|Brazuelo al rojo|
|5<br>.12|Carnaza de paleta|
|5<br>.13|Carnaza de paleta con marucha|
|5<br>.14|Centro de asado|
|5<br>.15|Centro de carnaza de paleta|
|5<br>.16|Chingolo|
|5<br>.17|Chingolo al rojo|
|5<br>.18|Cogote|
|5<br>.19|Cogote, aguja y paleta|
|5<br>.20|Corte pony: aguja, carnaza, de paleta y parte asado (sin hueso)|
|5<br>.21|Cuarto delantero a 3 costillas (sin hueso)|
|5<br>.22|Cuarto delantero en manta|
|5<br>.23|Cuarto delantero sin asado (sin hueso)|
|5<br>.24|Falda|
|5<br>.25|Falda de exportación|
|5<br>.26|Falda sin tapa|
|5<br>.27|Marucha|
|5<br>.28|Marucha al rojo|
|5<br>.29|Matambre<br>i|
|5<br>.30|Pecho a 10 costillas (sin hueso)|
|5<br>.31|i<br>Pecho a 10 costillas sin tapa (sin hueso)|
|5<br>.32|i<br>Pecho a 10 costillas sin tapa al rojo (sin hueso)|
|5<br>.33|i<br>Pecho a 3 costillas sin hueso o en manta (sin hueso)<br>i|
|5<br>.34|Pecho a 6 costillas (sin hueso)|
|5<br>.35|i<br>Pecho a 6 costillas sin tapa (sin hueso)|
|5<br>.36|i<br>Pecho de exportación (sin hueso)|
|5<br>.37|Pecho sin tapa (sin hueso)|
|5<br>.38|Tapa de aguja - asado de carnicero|
|5<br>.39|Tapa de asado|
|5<br>.40|Tapa de bife ancho|
|5<br>.41|Tapa de falda|
|5<br>.42|Tapa de paleta|
|5<br>.43|Tapa de pecho|
|5.44|Otros cortes delanteros sin hueso|
||TABLA 6<br>BOVINA - CORTES DEL CUARTO TRASERO SIN HUESO|
|6.1|Asado con vacío (sin hueso)|
|6.2|Bananita|
|6.3|Bife angosto 1 costilla con cordón (sin hueso)<br>i|
|6.4|Bife angosto 1 costilla sin cordón (sin hueso)<br>i|
|6.5|Bife angosto 3-4 costillas al rojo (sin hueso)|



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

||TABLA 6<br>BOVINA - CORTES DEL CUARTO TRASERO SIN HUESO<br>i|
|---|---|
|6<br>.6|Bife angosto 3-4 costillas con cordón (sin hueso)<br>i|
|6<br>.7|Bife angosto 3-4 costillas sin cordón (sin hueso)|
|6<br>.8|Bife de bola de lomo|
|6<br>.9|Bife de vacío|
|6<br>.10|Bifes angostos y anchos (sin hueso)|
|6<br>.11|Bola de lomo<br>|
|6<br>.12|Bola de lomo sin tapa|
|6<br>.13|Carnaza de cola o cuadrada|
|6<br>.14|Carnaza de cola o cuadrada al rojo|
|6<br>.15|Centro de corazón de cuadril|
|6<br>.16|Centro de entraña|
|6<br>.17|Centro de nalga de adentro|
|6<br>.18|Colita de cuadril|
|6<br>.19|Corazón de cuadril|
|6<br>.20|Corcho de cuadril (picaña)|
|6<br>.21|Cuadril|
|6<br>.22|Cuadril con colita de cuadril|
|6<br>.23|Cuadril con tapa y con colita|
|6<br>.24|Cuadril sin tapa|
|6<br>.25|Cuarto trasero en manta<br>i|
|6<br>.26|Entraña fina<br>i|
|6<br>.27|Entraña fina sin membrana|
|6<br>.28|Garrón|
|6<br>.29|Garrón al rojo|
|6<br>.30|Lomo|
|6<br>.31|Lomo de cuadril|
|6<br>.32|Lomo sin cordón|
|6<br>.33|Lomo sin membrana|
|6<br>.34|Medallón de bola de lomo|
|6<br>.35|Media luna de vacío al rojo|
|6<br>.36|Medialuna de vacío (falda)|
|6<br>.37|Nalga de adentro (sin hueso)|
|6<br>.38|Nalga de adentro sin tapa (sin hueso)|
|6<br>.39|Nalga de afuera (sin hueso)|
|6<br>.40|Nalga de afuera, nalga de adentro y tortuguita (sin hueso)|
|6<br>.41|Peceto|
|6<br>.42|Peceto al rojo|
|6<br>.43|Pierna (sin hueso)|
|6<br>.44|Pierna mocha (sin hueso)|
|6<br>.45|Rueda (sin hueso)|
|6<br>.46|Rueda sin garrón (sin hueso)|
|6<br>.47|Tapa de bola de lomo|
|6<br>.48|Tapa de cuadril (picaña)|
|6<br>.49|Tapa de nalga|
|6<br>.50|Tortuguita|
|6<br>.51|Tortuguita sin bananita|
|6<br>.52|Vacío|



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

TABLA 6 

BOVINA - CORTES DEL CUARTO TRASERO SIN HUESO 

6.53 Vacío sin bife 6.54 Otros cortes traseros sin hueso 

||TABLA 7<br>BOVINA - MENUDENCIAS|
|---|---|
|7<br>.1|Aorta|
|7<br>.2|Carnes chicas|
|7<br>.3|Carnes chicas-carne de cabeza-labio|
|7<br>.4|Carnes chicas-carne de tragapasto|
|7<br>.5|Carnes chicas-carne de traquea|
|7<br>.6|Carnes chicas-nuez de quijada|
|7<br>.7|Corazón|
|7<br>.8|Entraña gruesa|
|7<br>.9|Hígado|
|7<br>.10|Lengua c/s epitelio|
|7<br>.11|Membrana del diafragama|
|7<br>.12|Molleja de cogote|
|7<br>.13|Molleja de corazón|
|7<br>.14|Nuez de quijada|
|7<br>.15|Pulmones|
|7<br>.16|Rabo|
|7<br>.17|Riñón|
|7<br>.18|Sesos|
|7<br>.19|Tendones|
|7<br>.20|Otras menudencias|



||TABLA 8<br>BOVINA - VISCERAS|
|---|---|
|8<br>.1|Bazo|
|8<br>.2|Bonete / redecilla|
|8<br>.3|Chinchulines|
|8<br>.4|Cuajo|
|8<br>.5|Librillo|
|8<br>.6|Mondongo|
|8<br>.7|Tripa gorda|
|8<br>.8|Tripa orilla primera|
|8<br>.9|Tripa orilla segunda|
|8<br>.10|Tripa salame|
|8<br>.11|Tripón|
|8<br>.12|Vejiga|
|8<br>.13|Vísceras y Menudencias a granel|
|8<br>.14|Otras vísceras|



9.1 Bolsa de hiel (grasa) 

TABLA 9 BOVINA - GRASAS 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

||TABLA 9<br>BOVINA - GRASAS|
|---|---|
|9<br>.2|Canal pelviano (grasa)<br>|
|9<br>.3|Capadura (grasa)|
|9<br>.4|Cola sin pelo (grasa)|
|9<br>.5|Descarne de cueros (grasa)<br>|
|9<br>.6|Desperdicios de cabezas (grasa)|
|9<br>.7|Desperdicios de pulmón (grasa)|
|9<br>.8|Desperdicios de suprarrenales (grasa)|
|9<br>.9<br>|Desperdicios de tripa (grasa)<br>|
|9<br>.10|Gañote, pulmón, tráquea (grasa)|
|9<br>.11|Grasa de cabeza|
|9<br>.12|Grasa de centro de entraña|
|9<br>.13|Grasa de tapa|
|9<br>.14|Grasa de hígado|
|9<br>.15|Grasa de molleja cogote|
|9<br>.16|Grasa de molleja corazón|
|9<br>.17|Grasa de páncreas|
|9<br>.18 <br>|Grasa de pulmón<br>|
|9<br>.19|Grasa de roseta|
|9<br>.20|Grasa de suprarrenales|
|9<br>.21|Grasa de tripa salame|
|9<br>.22|Grasa de corazón|
|9<br>.23|Grasa riñonada|
|9<br>.24|Grasa de cogote|
|9<br>.25|Oreja sin pelo (grasa)|
|9<br>.26|Pellejo de medula (grasa)|
|9<br>.27|Pellejo de tragapasto (grasa)|
|9<br>.28|Pichico (grasa)|
|9<br>.29|Recortes de cuero (grasa)|
|9<br>.30|Recortes de librillo (grasa)|
|9<br>.31|Recortes de mondongo (grasa)|
|9<br>.32|Tela vacuna (grasa)|
|9<br>.33|Tripa ciega (grasa)|
|9<br>.34|Trompa (grasa)|
|9<br>.35|Otros grasas|



|||TABLA 10<br>BOVINA - HUESOS|
|---|---|---|
|1<br>0.1|Astas||
|1<br>0.2|Huesos de cabeza||
|1<br>0.3|Huesos de manos||
|1<br>0.4|Huesos de maxilar||
|1<br>0.5|Huesos de patas||
|1<br>0.6|Machos de astas||
|1<br>0.7|Pezuñas||
|1<br>0.8|Otros huesos||



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|||TABLA 11<br>BOVINA - OPOTERAPICOS|
|---|---|---|
|1<br>1.1|Epitelio||
|1<br>1.2|Hiel<br>i||
|1<br>1.3|Hipófisis||
|1<br>1.4|Hipotálamo||
|1<br>1.5|Páncreas<br>i||
|1<br>1.6|Paratiroides||
|1<br>1.7|Pineal||
|1<br>1.8|Próstata||
|1<br>1.9|Sangre nonato||
|1<br>1.10|Sarro||
|1<br>1.11|Suprarrenales||
|1<br>1.12|Tiroides||
|1<br>1.13|Otros opoterápicos||



||TABLA 12<br>BOVINA - OTROS|
|---|---|
|1<br>2.1|Caldo de carne|
|1<br>2.2|Caldo de hueso y/o concentrados|
|1<br>2.3|Caldo de pata|
|1<br>2.4|Carne cocida y congelada en tubos<br>i|
|1<br>2.5|Chorizos - embutidos cocidos (salchichón)<br>i|
|1<br>2.6|Chorizos - embutidos frescos (chorizo)<br>i|
|1<br>2.7|Chorizos - embutidos secos (salame)|
|1<br>2.8|Cueros|
|1<br>2.9|Enlatado - pate de foie y de hígado|
|1<br>2.10|Enlatados - picadillo cárnico|
|1<br>2.11|Enlatados (corned beef)<br>i|
|1<br>2.12|Estiércol|
|1<br>2.13|Extracto<br>i|
|1<br>2.14|Gelatina|
|1<br>2.15|Hamburguesas|
|1<br>2.16|Mondongo semicocido y congelado|
|1<br>2.17|Sangre|
|1<br>2.18|Otros subproductos|



|||TABLA 13<br>PORCINA|
|---|---|---|
|1<br>3.1|Anqueta||
|1<br>3.2|Bondiola sin hueso||
|1<br>3.3|Carne Chica Porcina||
|1<br>3.4|Corazón||
|1<br>3.5|Corteza<br>i||
|1<br>3.6|Costillar con hueso y lomo<br>i||
|1<br>3.7|Costillar con hueso, lomo y bondiola<br>i||
|1<br>3.8|Costillar sin hueso||
|1<br>3.9|Cuadril||
|1<br>3.10|Estómago||



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

||TABLA 13<br>PORCINA|
|---|---|
|1<br>3.11|Hígado|
|1<br>3.12|Jamón con hueso, corte corto|
|1<br>3.13|Jamón con hueso, corte largo|
|1<br>3.14|Jamón con hueso, corte parma|
|1<br>3.15|Jamón sin hueso desgrasado|
|1<br>3.16|Lengua|
|1<br>3.17|Lomo|
|1<br>3.18|Media Res Porcina|
|1<br>3.19|Nalga|
|1<br>3.20|Otros Cortes frescos|
|1<br>3.21|Paleta con hueso con cuero|
|1<br>3.22|Paleta sin hueso, sin cuero|
|1<br>3.23|Panceta con hueso, con cuero|
|1<br>3.24|Panceta sin hueso con o sin cuero|
|1<br>3.25|Pata|
|1<br>3.26|Peceto|
|1<br>3.27|Pechito con hueso|
|1<br>3.28|Productos preparados|
|1<br>3.29|Rabo|
|1<br>3.30|Res Porcina|
|1<br>3.31|Riñón|
|1<br>3.32|Tocino con o sin hueso|
|1<br>3.33|Tortuga|
|1<br>3.34|Sangre|
|1<br>3.35|Otros resultantes de la faena porcina|
|1<br>3.36|Bronza|
|1<br>3.37|Cabezas|
|1<br>3.38|Carre con Solomillo|
|1<br>3.39|Churrasco|
|1<br>3.40|Cinta de Lomo|
|1<br>3.41|Cuero|
|1<br>3.42|Cuero con grasa|
|1<br>3.43|Cuero lonja|
|1<br>3.44|Desperdicio|
|1<br>3.45|Falda|
|1<br>3.46|Garrón|
|1<br>3.47|Grasa|
|1<br>3.48|Hueso de Bondiola|
|1<br>3.49|Huesos|
|1<br>3.50|Jamón Tubo|
|1<br>3.51|Matambre|
|1<br>3.52|Paleta Tubo|
|1<br>3.53|Paleta tubo con cuero|
|1<br>3.54|Panceta|
|1<br>3.55|Panceta no piano|
|1<br>3.56|Papada|
|1<br>3.57|Pecho Pelado|



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|||TABLA 13<br>PORCINA|
|---|---|---|
|1<br>3.58|Pulpa Jamón||
|1<br>3.59|Pulpa Paleta||
|1<br>3.60|Punta de Pecho||
|1<br>3.61|Ribbs||
|1<br>3.62|Solomillo||
|1<br>3.63|Tapa con Cuero||
|1<br>3.64|Tapa Jamón||
|1<br>3.65|Tapa Paleta||
|1<br>3.66|Unto||



**_Generar Remito ImporteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

##### **2** 

### **.5.3 Generar Remito Importe** 

Mediante este método se podrán informar los datos necesarios para la generación de un remito nuevo, al igual que el anterior, pero con la posibilidad de informar el importe cot para arba 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se genera el remito según los datos informados. Si el Emisor no es el Titular de la Mercadería el remito quedará Pendiente de Autorizar por el Titular. Si el Emisor es el Titular y la mercadería se remite desde un depósito de un tercero el remito quedará Pendiente de Autorizar por el Depositario. Si el Emisor es Titular de la Mercadería y se remite desde un depósito propio el remito seráEmitido. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la generación. 

#### **2.5.3.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0045-09.png)


##### **_Generar Remito ImporteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0046-01.png)


Donde: 

**<generarRemitoImporteRequest>** es del tipo **<GenerarRemitoImporteRequestType>.** Contiene la información de autenticación y datos para la generación del Remito **.** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|authRequest|Contiene información referida a<br>la autenticación|S|AuthRequestType|--|
|idReq|Número que utiliza el cliente<br>para identificar de manera única<br>el pedido de generación del<br>remito, el mismo debe ser único<br>por Punto de Emisión. Su<br>principal uso es evitar la<br>generación repetida ante un<br>envío por error del mismo<br>comprobante.|S|IdReqSimpleType|--|



**_Generar Remito ImporteConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
||Contiene los datos necesarios||||
|remito|para iniciar la generación del<br>Remito|S|RemitoImporteType|--|



##### **Request Completo** 

|<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"><br>|
|---|
|<<br>soapenv:Header/><br>|
|<<br>soapenv:Body>|
|<rem:generarRemitoImporteRequest><br>|
|<authRequest><br>|
|<<br><<br>token>?</token><br>sign>?</sign>|
|<<br>cuitRepresentada>?</cuitRepresentada>|
|</authRequest>|
|<idReq>?</idReq><br><remito>|
|<<br>!--Optional:-->|
|<<br>codRemito>?</codRemito>|
|<<br><<br><<br><<br><<br><<br><<br><<br>tipoComprobante>?</tipoComprobante><br>tipoMovimiento>?</tipoMovimiento><br>!--Optional:--><br>categoriaEmisor>?</categoriaEmisor><br>!--Optional:--><br>puntoEmision>?</puntoEmision><br>!--Optional:--><br>cuitTitularMercaderia>?</cuitTitularMercaderia>|
|<<br><<br><<br><<br>!--Optional:--><br>cuitDepositario>?</cuitDepositario><br>!--Optional:--><br>tipoReceptor>?</tipoReceptor>|
|<<br>!--Optional:-->|
|<<br><<br><<br>categoriaReceptor>?</categoriaReceptor><br>!--Optional:--><br>cuitReceptor>?</cuitReceptor>|
|<<br>!--Optional:-->|
|<<br><<br>codDomOrigen>?</codDomOrigen><br>!--Optional:-->|
|<<br>codDomDestino>?</codDomDestino>|
|<<br><<br>!--Optional:-->|



<orden>?</orden> 

**_Generar Remito ImporteConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|<<br>codTipoProd>?</codTipoProd>|
|---|
|<<br>!--Optional:-->|
|<<br>tropa>?</tropa><br>|
|<<br>!--Optional:-->|
|<<br>kilos>?</kilos><br>|
|<<br>!--Optional:-->|
|<<br>unidades>?</unidades>|
|<<br>!--Optional:-->|
|<<br>kilosRec>?</kilosRec>|
|<<br>!--Optional:-->|
|<<br>unidadesRec>?</unidadesRec>|
|</mercaderia>|
|<<br>/arrayMercaderias>|
|<<br>!--Optional:-->|
|<<br>estado>?</estado>|
|<<br>!--Optional:-->|
|<<br>datosEmision>|
|<<br>nroRemito>?</nroRemito>|
|<<br>codAutorizacion>?</codAutorizacion>|
|<<br>fechaEmision>?</fechaEmision>|
|<<br>fechaVencimiento>?</fechaVencimiento>|
|<<br>/datosEmision>|
|<<br>!--Optional:-->|
|<<br>codRemRedestinado>?</codRemRedestinado>|
|<<br>!--Optional:-->|
|<<br>arrayContingencias>|
|<<br>!--1 or more repetitions:-->|
|<<br>contingencia>|
|<<br>tipoContingencia>?</tipoContingencia>|
|<<br>!--Optional:-->|
|<<br>observacion>?</observacion>|
|</contingencia>|
|<<br>/arrayContingencias>|
|<<br>!--Optional:-->|
|<<br>importeCot>?</importeCot>|
|</remito>|
|/rem:generarRemitoImporteRequest><br><|
|/soapenv:Body><br><|
|/soapenv:Envelope><br><|



**2** 

**.5.3.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0048-06.png)


**_Generar Remito ImporteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0049-01.png)


Donde: 

**<generarRemitoImporteResponse>** es del tipo **<GenerarRemitoImporteResponseType>** que contiene el elemento generarRemitoReturn del tipo **RemitoReturnType** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|generarRemitoReturn|Resultado de la<br>solicitud|S|RemitoReturnType|--|



**Response Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoResponse> <generarRemitoReturn> <!--Optional:--> <codRemito>?</codRemito> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <puntoEmision>?</puntoEmision> <!--Optional:--> <datosEmision> <nroRemito>?</nroRemito> <codAutorizacion>?</codAutorizacion> <fechaEmision>?</fechaEmision> <fechaVencimiento>?</fechaVencimiento> </datosEmision> <!--Optional:--> <estado>?</estado> <!--Optional:--> <qr>?</qr> <resultado>?</resultado> <!--Optional:--> <evento> <codigo>?</codigo> 

**_Generar Remito ImporteConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

<descripcion>?</descripcion> 

</evento> <!--Optional:--> <arrayObservaciones> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayObservaciones> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> 

<descripcion>?</descripcion> 

</codigoDescripcionString> 

</arrayErroresFormato> 

</generarRemitoReturn> 

</rem:generarRemitoResponse> </soapenv:Body> </soapenv:Envelope> 

#### **2.5.3.3 Validaciones** 

|**Campo / concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|---|---|---|---|
|fechaInicioViaje|140|La fecha de inicio del viaje no<br>puede ser anterior a la fecha de<br>proceso|Rechaza|
|puntoEmision|1205|En un movimiento que no sea de<br>REDESTINO debe informar el punto<br>de emisión|Rechaza|
|fechaInicioViaje|1206|En un movimiento que no sea de<br>REDESTINO debe informar la fecha<br>de inicio de viaje|Rechaza|
|distanciaKm|1207|En un movimiento que no sea de<br>REDESTINO debe informar los km de<br>distancia|Rechaza|
|categoriaEmisor|1208|En un movimiento que no sea de<br>REDESTINO debe informar la<br>categoría del emisor|Rechaza|



**_Generar Remito ImporteConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|**Campo / concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|---|---|---|---|
|cuitRepresentada,<br>cuitTitularMercaderia,<br>cuitDepositario|1212|Si indica que el emisor no es el titular<br>de la mercadería no puede generar un<br>remito desde un<br>depositario|Rechaza|
|cuitRepresentada,<br>cuitDepositario|1213|La cuit del depositario no puede<br>ser<br>igual<br>a<br>la<br>del<br>emisor|Rechaza|
|cuitDepositario,<br>codDomOrigen|214<br>1|Si se remite desde un depositario,<br>tiene que indicar el depósito de<br>origen del mismo|Rechaza|
|cuitDepositario,<br>codDomOrigen|1215|Si no se remite desde un<br>depositario, no tiene que indicar el<br>depósito de origen del traslado, ya<br>que en ese caso corresponde al<br>domicilio del<br>unto<br>de<br>emisión|Rechaza|
|codRemRedestinado|1300|p<br><br><br>En un movimiento de REDESTINO<br>debe informar el código de remito<br>que está redestinando|Rechaza|
|codDomDestino|1302|En un movimiento de ENVÍO<br>COMUN o REDESTINO debe<br>informar el depósito destino|Rechaza|
|cuitReceptor|1303|En un movimiento de ENVÍO<br>COMUN o REDESTINO debe<br>informar la cuit del Receptor|Rechaza|
|cuitReceptor,<br>tipoReceptor|1305|En un movimiento de ENVÍO<br>COMUN o REDESTINO para<br>mercado interno, debe informar la<br>categoría del Receptor|Rechaza|
|||tipoReceptor de Receptor debe<br>tener un valor válido||
|||En un movimiento de REPARTO<br>no se debe indicar el tipo de<br>Receptor|Rechaza<br>Rechaza|



**_Autorizar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo / concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|---|---|---|---|
|kilos|1506|Debe informar la cantidad de kilos<br>si la mercadería corresponde a las<br>tablas<br>1<br>a<br>6|Rechaza|
|unidades|1507|Debe informar la cantidad de kilos ó<br>de unidades si la mercadería<br>pertenece a una tabla<br>mayor<br>o<br>igual<br>a<br>7|Rechaza|
|importeCot|1033|El campo debe tener como máximo 13<br>dígitos enteros|Rechaza|
|importeCot|1034|El campo debe tener como máximo 2<br>dígitos decimales|Rechaza|



##### **2** 

### **.5.4 Autorizar Remito** 

Mediante este método se puede Autorizar/Denegar la emisión de un remito que haya sido generado y se encuentre en estado “Pendiente de Autorizar por el Titular” (el dueño de la mercadería) o en estado “Pendiente de Autorizar por el Depositario” (quien tiene la mercadería en su depósito y no es quien emite el remito). 

Si el remito es Autorizado, queda Pendiente de Emisión por parte del Emisor del remito. De lo contrario quedará en estado Denegado, y ya no podrá ser modificado. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, Si el estado informado indica autorizar queda pendiente de <u>emitir.</u> Si el estado informado indica denegar, el remito queda en ese estado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la autorización. 

#### **2.5.4.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0052-11.png)


**_Autorizar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0053-01.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

- <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoRequest> <authRequest> 

- <token> **string** </token> 

- <sign> **string** </sign> 

- <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> 

- </authRequest> <codRemito> **long** </codRemito> <estado> **string** </estado> 

- </rem:autorizarRemitoRequest> 

</soapenv:Body> 

</soapenv:Envelope> 

Donde: 

**<autorizarRemitoRequest>** es del tipo **AutorizarRemitoRequestType.** Contiene los datos necesarios para la autorización. 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo del remito que<br>se quiere autorizar|S|long|
|estado|Estado de la<br>autorización<br>(Autorizado/Denegado)|S|AutorizacionSimpleType|



#### **2.5.4.2 Mensaje de Respuesta** 

**Esquema:** 

**_Autorizar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0054-01.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0054-02.png)


Donde: 

**<autorizarRemitoResponse>** es del tipo **AutorizarRemitoResponseType** que contiene el resultado de la solicitud **<autorizarRemitoReturn>** del tipo **AutorizarRemitoReturnType** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0054-05.png)


|**Campo**|**Descripción**|**Obli**<br>**g**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>ARCA para identificar<br>el remito<br>autorizado/denegad<br>o|N|long|
|resultado|Resultado de la<br>autorización.<br>A: Aprobado, O:<br>Observado, R:<br>Rechazado|S|ResultadoSimpleType|
|evento|informativo del<br>sistema.<br>Contiene, de existir,<br>un anuncio|N|CodigoDescripcionType|
|arrayObservaciones|Si la solicitud fue<br>observada, detalla el o<br>los motivos de la<br>observación.|N|ArrayCodigosDescripcionesType|



##### **_Autorizar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|**Campo**|**Descripción**|**Obli**<br>**g**|**Tipo**|
|---|---|---|---|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormat<br>o|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se<br>detallan dichos errores|N|ArrayCodigosDescripcionesStringTyp<br> e|



##### **Response Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

<soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoResponse> <autorizarRemitoReturn> <codRemito>?</codRemito> <resultado>?</resultado> <!--Optional:--> <evento> <codigo>?</codigo> <descripcion>?</descripcion> </evento> <!--Optional:--> <arrayObservaciones> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayObservaciones> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> 

</rem:autorizarRemitoResponse> 

**_Autorizar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

</soapenv:Body> </soapenv:Envelope> 

#### **2.5.4.3 Ejemplo Autorizar Remito** 

a. Se aprueba la emisión del remito pendiente de autorización 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <codRemito>1811</codRemito> <estado>A</estado> </rem:autorizarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

b. Se deniega la emisión del remito pendiente de autorización 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <codRemito>1811</codRemito> <estado>D</estado> </rem:autorizarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

#### **2.5.4.4 Validaciones** 

**_Anular RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|cuitRepresentada,<br>codRemito,<br>estado|170|El remito debe encontrarse<br>pendiente de autorización|Rechaza|
|cuitRepresentada,<br>codRemito|2201|Que la cuit sea un autorizador<br>valido para el remito|Rechaza|



##### **2** 

### **.5.5 Anular Remito** 

Mediante este método el Emisor puede Anular un remito generado que aún no haya sido emitido. 

Si el remito es Anulado ya no podrá continuar con el circuito. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, el remito queda en estado Anulado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la anulación. 

#### **2.5.5.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0057-12.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0057-13.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

- <soapenv:Header/> <soapenv:Body> 

<rem:anularRemitoRequest> 

- <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> 

- </authRequest> 

< 

</rem:anularRemitoRequest>codRemito> **long** </codRemito> 

**_Anular RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

</soapenv:Body> 

</soapenv:Envelope> 

Donde: 

**<anularRemitoRequest>** es del tipo **AnularRemitoRequestType.** Contiene los datos necesarios para la anulación. 

|**Campo /**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo del remito que<br>se quiere autorizar|S|long|



#### **2.5.5.2 Mensaje de Respuesta** 

**Esquema:** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0058-08.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0058-09.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

<soapenv:Header/> <soapenv:Body> <rem:anularRemitoResponse> 

<anularRemitoReturn> < 

<codRemito> **long** </codRemito> resultado> **string** </resultado> 

**_Anular RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

<!--Optional:--> <evento> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </evento> <!--Optional:--> <arrayErrores> 

- <!--1 or more repetitions:--> <codigoDescripcion> 

<codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> 

- </arrayErrores> <!--Optional:--> <arrayErroresFormato> 

- <!--1 or more repetitions:--> <codigoDescripcionString> 

<codigo> **string** </codigo> <descripcion> **string** </descripcion> 

</codigoDescripcionString> </arrayErroresFormato> 

</anularRemitoReturn> 

</rem:anularRemitoResponse> </soapenv:Body> </soapenv:Envelope> 

##### **Donde:** 

**<anularRemitoResponse>** es del tipo **AnularRemitoResponseType** que contiene el resultado de la solicitud **<anularRemitoReturn>** del tipo **AnularRemitoReturnType** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0059-13.png)


|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
||devuelto por<br>Codigo|||
|codRemito|arca para<br>identificar el<br>remito que se<br>quiere anular|N|long|



**_Anular RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|resultado|Resultado de<br>la anulación.<br>A: Aprobada,<br>O:<br>Observada, R:<br>Rechazada|S|ResultadoSimpleType|
|evento|Contiene, de<br>existir, un<br>anuncio<br>informativo<br>del sistema.|N|CodigoDescripcionType|
|arrayErrores|Si la solicitud<br>fue<br>rechazada,<br>detalla el o los<br>motivos que<br>dieron origen<br>al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request<br>presenta<br>errores de<br>formato (tags<br>inválidos, sin<br>cerrar, datos<br>que no<br>corresponden<br>al tipo de dato<br>del elemento,<br>etc), en este<br>array se<br>detallan dichos<br>errores|N|ArrayCodigosDescripcionesStringType|



**_Emitir RemitosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

##### **2** 

### **.5.6 Emitir Remitos** 

Mediante este método se podrán emitir Remitos que se encuentren en estado Pendiente de Emitir. 

Al momento de emitir se pueden actualizar los datos del viaje: Cuit del Transportista, Cuit del Conductor, datos del vehículo, fecha de inicio de viaje y cantidad de km. de distancia. 

Pueden producirse las siguientes situaciones: 

- 

   - Supera todas las validaciones, se emite el Remito solicitado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la emisión. 

#### **2.5.6.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0061-11.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0061-12.png)


Donde: 

**<emitirRemitoRequest>** es del tipo **EmitirRemitoRequestType.** Contiene los datos necesarios para la emisión del remito. 

**_Emitir RemitosConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo de remito<br>generado por ARCA, que<br>se<br>quiere<br>emitir|S|long|
|viaje|Contiene la información<br>referente al viaje|N|viajeType|



##### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

- <soapenv:Header/> <soapenv:Body> <authRequest> 

   - <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> 

</authRequest> <codRemito> **long** </codRemito> 

</rem:emitirRemitoRequest> 

</soapenv:Body> 

</soapenv:Envelope> 

#### **2.5.6.2 Mensaje de Respuesta** 

##### **Esquema:** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0062-13.png)


##### **_Emitir RemitosConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0063-02.png)


Donde: 

**<emitirRemitoResponse>** es del tipo **EmitirRemitosResponseType** que contiene el elemento emitirRemitoReturn del tipo **RemitoReturnType** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|emitirRemitoReturn|Resultado de la<br>solicitud|S|RemitoReturnType|--|



**_Registrar RecepciónConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

##### **2** 

### **.5.7 Registrar Recepción** 

Mediante este método el Receptor debe registrar la recepción del remito, indicando uno de tres posibles estados de recepción: 

- rechazo 

- aceptación de la totalidad de la mercadería del remito 

   - aceptación de la mercadería en forma parcial. 

La recepción se podrá realizar para los remitos que se encuentren emitidos. 

Si se aceptan o se rechazan todos los ítems del remito, no es necesario enviar el array con el detalle de los ítems. 

Solamente cuando se realice una aceptación parcial del remito, se debe enviar la totalidad de los ítems con el detalle de las cantidades de mercadería aceptada. (Si de algún ítemno se recibe nada de lo remitido, las cantidad debe informarse en cero para eseítem) 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se registra la recepción y el remito queda en el estado indicado de Aceptación Total, Parcial o No Aceptado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la actualización, el remito sigue en estado emitido con la recepción pendiente de ser registrada. 

#### **2.5.7.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0064-15.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0064-16.png)


**_Registrar RecepciónConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0065-01.png)


Donde: 

**<registrarRecepcionRequest>** es del tipo **RegistrarRecepcionRequestType.** Contiene los datos necesarios para registrar la recepción del remito. 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente<br>a<br>la<br>autenticación|S|AuthType|
|codRemito|por ARCA, para el que se<br>registra la recepción<br>Codigo de remito generado|S|long|
|estado|Estado de la recepción|S|EstadoRecepcionSimpleType|
|arrayRecepcionMercaderia|Ítems del remito con el<br>detalle de las cantidades de<br>mercadería que se<br>recepcionan. Es obligatorio si<br>se trata de una recepción<br>Parcial.|N|ArrayRecepcionMercaderiaType|
|categoriaReceptor|Codigo de la categoría a la<br>que pertenece el Receptor.<br>ConsultarCategoriaReceptor|S|short|



**ArrayRecepcionMercaderiaType** es un array de elementos recepcionMercaderia del tipo **RecepcionMercaderiaType** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0065-06.png)


###### **<RecepcionMercaderiaType>** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
||Nro. de orden que|||
|orden|identifica el item en el<br>remito|S|OrdenSimpleType|
|kilos|Cantidad total del ítem|S|CantidadSimpleType|
|unidades|Cantidad total del ítem|S|CantidadSimpleType|



**_Registrar RecepciónConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

##### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:registrarRecepcionRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>20241423000</cuitRepresentada> </authRequest> <codRemito>?</codRemito> <estado>?</estado> <!--Optional:--> <!--<arrayRecepcionMercaderia> <!--1 or more repetitions:--> <recepcionMercaderia> <orden>?</orden> <kilos>?</kilos> <unidades>?</unidades> </recepcionMercaderia> </arrayRecepcionMercaderia> <categoriaReceptor>?</categoriaReceptor> </rem:registrarRecepcionRequest> 

##### **Esquema:** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0066-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0066-05.png)


##### **_Registrar RecepciónConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0067-01.png)


Donde: 

##### **<registrarRecepcionResponse>** es del tipo **RegistrarRecepcionResponseType** que contiene el elemento registrarRecepcionReturn del tipo **RgistrarRecepcionReturnType** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|que se<br>Codigo del<br>remito para el<br>registra la<br>recepción|N|long|
|resultado|A: Aprobado, O:<br>Observado,<br>R: Rechazado|S|ResultadoSimpleType|
|evento|Contiene, de<br>existir, un<br>anuncio<br>informativo<br>del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|detallan<br>los<br>motivos.<br>Si<br>existen<br>observaciones<br>a la emisión se|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si la solicitud<br>fue rechazada,<br>detalla el o los<br>motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|



**_Registrar RecepciónConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|arrayErroresFormato|Si<br>el<br>request<br>presenta errores<br>de formato (tags<br>inválidos,<br>sin<br>cerrar, datos que<br>no<br>corresponden al<br>tipo de dato del<br>elemento,<br>etc),|N|ArrayCodigosDescripcionesStringType|
|---|---|---|---|
||en este array se<br>detallan<br>dichos<br>errores|||



**_Modificar ViajeConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

**2** 

### **.5.8 Modificar Viaje** 

Este método permite la modificación de los datos relacionados al viaje por cambios imprevistos en el transportista, conductor o vehículo, que pueden presentarse tras la emisión del remito. Esta modificación podrá realizarse dentro de las 24hs desde la emisión del remito siempre que el mismo no haya sido ya recepcionado. 

**2** 

**.5.8.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0069-07.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0069-08.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

- <soapenv:Header/> <soapenv:Body> 

<rem:modificarViajeRequest> 

<authRequest> 

- <token> **string** </token> 

- <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> 

**_Modificar ViajeConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|<<br><<br><<br><<br><<br><<br><<br><<br>/authRequest><br>codRemito> **long **</codRemito><br>!--Optional:--><br>cuitTransportista>**CuitSimpleType**<br></cuitTransportista><br>!--Optional:--><br>cuitConductor>**CuitSimpleType**<br></cuitConductor><br>!--Optional:--><br>vehiculo>|
|---|
|<<br><<br><<br>dominioVehiculo> **string **</dominioVehiculo><br>!--Optional:--><br>dominioAcoplado> **string **</dominioAcoplado><br></vehiculo><br></rem:modificarViajeRequest><br>/soapenv:Body><br><|
|/soapenv:Envelope><br><|



Donde: 

**<modificarViajeRequest>** es del tipo **ModificarViajeRequestType.** Contiene los datos necesarios para la actualización. 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo del remito<br>que se quiere<br>modificar|S|long|
|cuitTransportista|Cuit de la empresa<br>transportista|S|CuitSimpleType|
|cuitConductor|conductor del<br>transporte<br>Cuit/Cuil del|S|CuitSimpleType|
|vehículo|Datos del transporte|S|VehiculoType|



**.5.8.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0070-08.png)


**2** 

**_Modificar ViajeConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0071-01.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0071-02.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

<soapenv:Header/> <soapenv:Body> <rem:modificarViajeResponse> <modificarViajeReturn> <codRemito> **long** </codRemito> <resultado> **string** </resultado> <!--Optional:--> <evento> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </evento> <!--Optional:--> <arrayObservaciones> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> descripcion> **string** </descripcion> </codigoDescripcion> /arrayObservaciones> !--Optional:--> arrayErrores> !--1 or more repetitions:--> codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> < /arrayErrores> < !--Optional:--> < arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <descripcion> **string** </descripcion> codigo> **string** </codigo> </codigoDescripcionString> 

**_Modificar ViajeConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

</arrayErroresFormato> 

</modificarViajeReturn> </rem:modificarViajeResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<modificarViajeResponse>** es del tipo **ModificarViajeResponseType** que contiene el resultado de la solicitud **<modificarViajeReturn>** del tipo **ModificarViajeReturnType** 

|**Campo**|**Descripción**|**Obli**<br>**g**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>ARCA para identificar<br>el remito<br>autorizado/denegad<br>o|N|long|
|resultado|Resultado de la<br>actualización. A:<br>Aprobado, O:<br>Observado,<br>R: Rechazado|S|ResultadoSimpleType|
|evento|Contiene, de existir,<br>un anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si la solicitud fue<br>observada, detalla el o<br>los motivos de la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormat<br>o|en este array se<br>detallan dichos errores<br>Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo de<br>dato del elemento, etc),|N|ArrayCodigosDescripcionesStringTyp<br> e|



**_Informar ContingenciaConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.9 Informar Contingencia** 

Este método permite reportar un contingencia que impide el envio de la mercadería y realiza la anulación del remito. 

#### **2.5.9.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0073-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0073-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0073-07.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

- <soapenv:Header/> <soapenv:Body> <rem:informarContingenciaRequest> <authRequest> 

   - <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> 

   - </authRequest> <codRemito>25</codRemito> <contingencia> 

   - <tipoContingencia> **short** </tipoContingencia> 

   - <!--Optional:--> 

**_Informar ContingenciaConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

<observacion> **string** </observacion> 

< /contingencia> 

< /rem:informarContingenciaRequest> < /soapenv:Body> 

< /soapenv:Envelope> 

Donde: 

**<informarContingenciaRequest>** es del tipo **InformarContingenciaRequestType.** Contiene los datos necesarios para registrar la contingencia. 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo del remito que<br>se quiere modificar|S|long|
|contingencia|Datos de la<br>contingencia que se<br>informa|S|ContingenciaType|



#### **2.5.9.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0074-10.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0074-11.png)


**_Informar ContingenciaConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0075-01.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> 

<rem:informarContingenciaResponse> <informarContingenciaReturn> <codRemito> **long** </codRemito> <resultado> **string** </resultado> <!--Optional:--> <evento> 

<codigo> **short** </codigo> 

<descripcion> **string** </descripcion> </evento> <!--Optional:--> <arrayObservaciones> 

- <!--1 or more repetitions:--> <codigoDescripcion> 

<codigo> **short** </codigo> <descripcion> **string** </descripcion> 

</codigoDescripcion> </arrayObservaciones> <!--Optional:--> <arrayErrores> !--1 or more repetitions:--> codigoDescripcion> 

<codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> 

< </rem:informarContingenciaResponse> </soapenv:Body> </soapenv:Envelope> 

**_Informar ContingenciaConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

Donde: 

**<informarContingenciaResponse>** es del tipo **InformarContingenciaResponseType** que contiene el resultado de lasolicitud **<informarContingenciaReturn>** del tipo **InformarContingenciaReturnType** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo para<br>identificar el<br>remito para el<br>que se quiere<br>informar la<br>contingencia|N|long|
|resultado|Resultado de la<br>actualización. A:<br>Aprobada, O:<br>Observada,<br>R: Rechazada|S|ResultadoSimpleType|
|evento|Contiene, de<br>existir, un<br>anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si la solicitud fue<br>observada, detalla<br>el o los motivos de<br>la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla<br>el o los motivos<br>que dieron origen<br>al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|presenta errores de<br>formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo<br>de dato del<br>elemento, etc), en<br>este array se<br>detallan dichos<br>errores<br>Si el request|N|ArrayCodigosDescripcionesStringType|



**_Consultar Último Remito EmitidoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.10 Consultar Último Remito Emitido** 

Este método permite a un Emisor obtener el último número de remito que se emitió para un determinado tipo de comprobante y punto de emisión 

#### **2.5.10.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0077-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0077-06.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

- <soapenv:Header/> <soapenv:Body> <rem:consultarUltimoRemitoEmitidoRequest> <authRequest> 

   - <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> 

</authRequest> <tipoComprobante> **short** </tipoComprobante> <puntoEmision> **<u>PuntoEmisionSimpleType</u>** <u></puntoEmision></u> </rem:consultarUltimoRemitoEmitidoRequest> 

</soapenv:Envelope> 

Donde: 

**<consultarUltimoRemitoEmitidoRequest>** es del tipo **ConsultarUltimoRemitoEmitidoRequestType.** Contiene los datos necesarios para la consulta. 

**_Consultar Último Remito EmitidoConsultar ProvinciasTratamiento de_** 

##### **_observaciones validaciones del negocio._** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a<br>la autenticación|S|AuthType|
|tipoComprobante|Codigo del tipos de<br>comprobante para remito<br>cárnico<br>995|S|short|
|puntoEmision|Nro. del punto de emisión para el<br>que se consulta el último nro. de<br>remito emitido|S|PuntoEmisionSimpleType|



##### **2** 

#### **.5.10.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0078-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0078-07.png)


Donde: 

**<consultarUltimoRemitoEmitidoResponse>** es del tipo **ConsultarUltimoRemitoEmitidoResponseType** que contiene un elemento consultarUltimoRemitoReturn del tipo **ConsultarRemitoReturnType** 

**_Consultar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

##### **2** 

### **.5.11 Consultar Remito** 

Este método permite obtener los datos de un remito generado. La consulta se puede realizar por una de las tres maneras siguientes: 

- Por el código informado por ARCA al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

- Por los datos del comprobante emitido: cuit del emisor, tipo de comprobante, punto de emisión y número de comprobante 

##### **2** 

#### **.5.11.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0079-11.png)


Donde: 

**<consultarRemitoRequest>** es del tipo **<u>ConsultarRemitoRequestType.</u>** Contiene los datos necesarios para la consulta. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

- <soapenv:Header/> <soapenv:Body> 

<rem:consultarRemitoRequest> 

<authRequest> 

- <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> 

- </authRequest> <!--Optional:--> <codRemito> **long** </codRemito> <!--Optional:--> <idReq> **IdReqSimpleType** </idReq> 

**_Consultar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

- <!--Optional:--> <cuitEmisor> **<u>CuitSimpleType</u>** </cuitEmisor> <!--Optional:--> <tipoComprobante> **short** </tipoComprobante> <!--Optional:--> <puntoEmision> **<u>PuntoEmisionSimpleType</u>** <u></puntoEmision></u> <!--Optional:--> <nroComprobante> **<u>NumeroRemitoSimpleType</u>** </nroComprobante> 

- </rem:consultarRemitoRequest> 

- </soapenv:Body> 

- </soapenv:Envelope> 

**2** 

**.5.11.2 Mensaje de Respuesta Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0080-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0080-06.png)


Donde: 

**<consultarRemitoResponse>** es del tipo **ConsultarRemitoResponseType** que contiene un elemento consultarRemitoReturn del tipo **<u>ConsultarRemitoReturnType</u>** 

**_Consultar Remitos EmisorConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

##### **2** 

### **.5.12 Consultar Remitos Emisor** 

Este método permite obtener los remitos generados en el rol de emisor de la CUIT autenticada. La consulta debe realizarse para un Punto de Emisión específico e indicar un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Además la consulta puede especificar opcionalmente los filtros siguientes: 

- Tipo de Comprobante: 995 

- Estado de un remito: devolverá los remitos actualmente en ese estado. 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n-ésima página repitiendo los mismos parámetros de búsqueda. 

De existir datos para los filtros especificados, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. 

La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método consultarRemito **.** 

##### **2** 

#### **.5.12.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0081-13.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0081-14.png)


Donde: 

**_Consultar Remitos EmisorConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

##### **<consultarRemitosEmisorRequest>** es del tipo 

**ConsultarRemitosEmisorRequestType.** Contiene los datos necesarios para la consulta. 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|rangoFechas|Fecha desde y hasta que indica el<br>rango a consultar. El período no<br>puede exceder los 31 días y debe<br>pertenecer a un mismo año<br>calendario.|S|RangoFechasType|
|puntoEmision|Nro. del punto de emisión para el que<br>se<br>consulta|S|PuntoEmisionSimpleType|
|tipoComprobante|Codigo del tipos de comprobante<br>para<br>remito<br>carne<br>(995)|N|short|
|estado|Estado actual por el cual filtrar los<br>remitos|N|EstadoRemitoSimpleType|
|nroPagina|Numero de página para obtener<br>más resultados de una misma<br>búsqueda|N|short|



<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosEmisorRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> </authRequest> <rangoFechas> <fechaDesde> **date** </fechaDesde> <fechaHasta> **date** </fechaHasta> </rangoFechas> <puntoEmision> **<u>PuntoEmisionSimpleType</u>** <u></puntoEmision></u> <!--Optional:--> <tipoComprobante> **short** </tipoComprobante> <!--Optional:--> <estado> **<u>EstadoRemitoSimpleType</u>** </estado> <!--Optional:--> <nroPagina> **short** </nroPagina> </rem:consultarRemitosEmisorRequest> </soapenv:Body> </soapenv:Envelope> 

**_Consultar Remitos AutorizadorConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

#### **2.5.12.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0083-03.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0083-04.png)


Donde: 

**<consultarRemitosEmisorResponse>** es del tipo **ConsultarRemitosResponseType** que contiene un elemento consultarRemitosReturn del tipo **<u>ConsultarRemitosReturnType</u>** 

### **2.5.13 Consultar Remitos Autorizador** 

Este método permite obtener los remitos generados donde la CUIT autenticada figura como Titular o Depositario, que debe autorizar la emisión de los mismos. La consulta debe indicar el rol del autorizador, Titular o Depositario, y el estado de la autorización por el cual se consulta: pendiente, autorizado o rechazado. Además la consulta puede especificar opcionalmente los filtros siguientes: 

- Cuit Emisor: permite filtrar por la CUIT del ciudadano que figure como emisor del remito. 

- Rango de fechas: permite indicar un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Este dato sólo se toma para filtrar aquellos remitos ya procesados (autorizados o rechazados) considerando la fecha del proceso. 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n-ésima página repitiendo los mismos parámetros de búsqueda. 

De existir datos para los filtros especificados, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, 

**_Consultar Remitos AutorizadorConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. 

La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método consultarRemito **.** 

#### **2.5.13.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0084-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0084-06.png)


Donde: 

**<consultarRemitosAutorizadorRequest>** es del tipo 

**ConsultarRemitosAutorizadorRequestType.** Contiene los datos necesarios para la consulta. 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|rolAutorizador|Rol por el cual la CUIT autenticada<br>está involucrada como Autorizador<br>de un remito:<br>TIT: Titular<br>DEP:<br>Depositario|S|RolAutorizador<br>SimpleType|
|estadoAutorizacion|Estado o resultado de la autorización<br>por el cual se desea consultar:<br>PE: Pendientes<br>AU: Autorizados<br>RE: Rechazados|S|EstadoAutorizacion<br>SimpleType|



**_Consultar Remitos AutorizadorConsultar ProvinciasTratamiento de_** 

**_observaciones validaciones del negocio._** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|rangoFechas|Fecha desde y hasta que indica el<br>rango a consultar. El período no<br>puede exceder los 31 días y debe<br>pertenecer a un mismo año<br>calendario.|N|RangoFechasType|
|cuitEmisor|CUIT del emisor del remito|N|CuitSimpleType|
|nroPagina|Numero de página para obtener más<br>resultados<br>de<br>una<br>misma<br>búsqueda|N|short|



<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosEmisorRequest> <authRequest> 

<token> **string** </token> <sign> **string** </sign> 

<cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> </authRequest> <rangoFechas> 

<fechaDesde> **date** </fechaDesde> <fechaHasta> **date** </fechaHasta> 

</rangoFechas> <puntoEmision> **<u>PuntoEmisionSimpleType</u>** <u></puntoEmision></u> <!--Optional:--> <tipoComprobante> **short** </tipoComprobante> <!--Optional:--> <estado> **<u>EstadoRemitoSimpleType</u>** </estado> <!--Optional:--> <nroPagina> **short** </nroPagina> </rem:consultarRemitosEmisorRequest> </soapenv:Body> 

</soapenv:Envelope> 

#### **2.5.13.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0085-11.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0085-12.png)


**_Consultar Remitos ReceptorConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

Donde: 

**<consultarRemitosAutorizadorResponse>** es del tipo **ConsultarRemitosResponseType** que contiene un elemento consultarRemitosReturn del tipo **<u>ConsultarRemitosReturnType</u>** 

### **2.5.14 Consultar Remitos Receptor** 

Este método permite obtener los remitos generados donde la CUIT autenticada figura como Receptor del mismo. La consulta debe indicar el estado de la recepción por el cual se consulta: pendiente de registrar la recepción, aceptado totalmente, aceptado parcialmente o no aceptado. Además la consulta puede especificar opcionalmente los filtrossiguientes: 

- Cuit Emisor: permite filtrar por la CUIT del ciudadano que figure como emisor del remito. 

- Rango de fechas: permite indicar un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Este dato sólo se toma para filtrar aquellos remitos ya recibidos (aceptados o rechazados) considerando la fecha de recepción informada. 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n-ésima página repitiendo los mismos parámetros de búsqueda. 

De existir datos para los filtros especificados, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. 

La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método consultarRemito **.** 

#### **2.5.14.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0086-12.png)


**_Consultar Remitos ReceptorConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0087-01.png)


Donde: 

##### **<consultarRemitosReceptorRequest>** es del tipo 

**ConsultarRemitosReceptorRequestType.** Contiene los datos necesarios para la consulta. 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a<br>la<br>autenticación|S|AuthRequestType|
|estadoRecepcion|Estado o resultado de la recepción<br>por el cual se desea consultar:<br>PEN: Pendientes<br>ACE: Aceptados totalmente<br>ACP: Aceptados Parcialmente REC:<br>Rechazados (totalmente)|S|EstadoRecepcionSimpleType|
|rangoFechas|Fecha desde y hasta que indica el<br>rango a consultar. El período no<br>puede exceder los 31 días y<br>debe pertenecer a un mismo<br>año calendario.|N|RangoFechasType|
|cuitEmisor|CUIT del emisor del remito|N|CuitSimpleType|
|nroPagina|Numero de página para<br>obtener más resultados de una<br>misma búsqueda|N|short|



<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

- <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosReceptorRequest> <authRequest> 

   - <token> **string** </token> 

   - <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> 

</authRequest> 

**_Consultar Estados de un RemitoConsultar ProvinciasTratamiento de_** 

**_observaciones validaciones del negocio._** 

<estadoRecepcion> **<u>EstadoRecepcionSimpleType</u>** <u></estadoRecepcion></u> <!--Optional:--> <cuitEmisor> **<u>CuitSimpleType</u>** </cuitEmisor> <!--Optional:--> <rangoFechas> <fechaDesde> **date** </fechaDesde> <fechaHasta> **date** </fechaHasta> </rangoFechas> <!--Optional:--> <nroPagina> **short** </nroPagina> </rem:consultarRemitosReceptorRequest> </soapenv:Body> </soapenv:Envelope> 

#### **2.5.14.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0088-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0088-06.png)


Donde: 

**<consultarRemitosReceptorResponse>** es del tipo **ConsultarRemitosResponseType** que contiene un elemento consultarRemitosReturn del tipo **<u>ConsultarRemitosReturnType</u>** 

### **2.5.15 Consultar Estados de un Remito** 

Este método permite obtener los estados por los cuales pasó un remito generado. La consulta se puede realizar por una de las tres maneras siguientes: 

- Por el código informado por ARCA al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

**_Consultar Estados de un RemitoConsultar ProvinciasTratamiento de_** 

**_observaciones validaciones del negocio._** 

- Por los datos del comprobante emitido: cuit del emisor, tipo de comprobante, punto de emisión y número de comprobante 

#### **2.5.15.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0089-05.png)


Donde: 

**<consultarEstadosRemitoRequest>** es del tipo **<u>ConsultarRemitoRequestType.</u>** Contiene los datos necesarios para la consulta. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarEstadosRemitoRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> </authRequest> <!--Optional:--> <codRemito> **long** </codRemito> <!--Optional:--> <idReq> **<u>IdReqSimpleType</u>** </idReq> <!--Optional:--> <cuitEmisor> **<u>CuitSimpleType</u>** </cuitEmisor> <!--Optional:--> <tipoComprobante> **short** </tipoComprobante> <!--Optional:--> <puntoEmision> **<u>PuntoEmisionSimpleType</u>** <u></puntoEmision></u> <!--Optional:--> <nroComprobante> **<u>NumeroRemitoSimpleType</u>** </nroComprobante> </rem:consultarEstadosRemitoRequest> 

**_Consultar Estados de un RemitoConsultar ProvinciasTratamiento de_** 

**_observaciones validaciones del negocio._** 

</soapenv:Body> </soapenv:Envelope> 

#### **2.5.15.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0090-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0090-06.png)


Donde: 

**<consultarEstadosRemitoResponse>** es del tipo **ConsultarEstadosRemitoResponseType** que contiene un elemento consultarRemitoReturn del tipo **ConsultarEstadosRemitoReturnType** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>ARCA que identifica el<br>remito<br>consultado|N|long|
|arrayEstados|Arreglo con los estados<br>por los cuales<br>pasó el remito<br>consultado|N|ArrayInfoEstadosRemitoType|
|arrayErrores|origen al<br>rechazo.<br>Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que dieron|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar, datos<br>que no corresponden al<br>tipo de dato del elemento,<br>etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



**_Consultar Códigos DomicilioConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.16 Consultar Códigos Domicilio** 

Este método permite obtener los códigos para identificar los domicilios registrados ante esta Administración que posee la CUIT. 

Todos los códigos corresponderán a los domicilios comerciales, excepto el indicado con código 0 (cero) que será el domicilio fiscal. 

**2** 

#### **.5.16.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0091-07.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0091-08.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

- <soapenv:Header/> <soapenv:Body> 

<rem:consultarCodigosDomicilioRequest> 

<authRequest> 

<token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> 

</authRequest> <cuitTitularDomicilio> **<u>CuitSimpleType</u>** </cuitTitularDomicilio> 

</rem:consultarCodigosDomicilioRequest> 

</soapenv:Body> 

</soapenv:Envelope> 

Donde: 

**_Consultar Códigos DomicilioConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

**<consultarCodigosDomicilioRequest>** es del tipo 

**ConsultarCodigosDomicilioRequestType.** Contiene los datos necesarios para la consulta. 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la autenticación|S|AuthType|
|cuitTitularDomicilio|Cuit del destinatario o<br>depositario|S|CuitSimpleType|



#### **2.5.16.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0092-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0092-07.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarCodigosDomicilioResponse> <consultarCodigosDomicilioReturn> <!--Optional:--> <arrayDomicilios> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayDomicilios> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> < 

codigo> **short** </codigo> 

**_Consultar Códigos DomicilioConsultar ProvinciasTratamiento de_** 

**_observaciones validaciones del negocio._** 

<descripcion> **string** </descripcion> </codigoDescripcion> 

</arrayErrores> <!--Optional:--> <arrayErroresFormato> 

<!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> 

</arrayErroresFormato> 

</consultarCodigosDomicilioReturn> 

</rem:consultarCodigosDomicilioResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<consultarCodigosDomicilioResponse>** es del tipo **<ConsultarCodigosDomicilioResponseType>** que contiene el elemento consultarCodigosDomicilioReturn del tipo **ConsultarCodigosDomicilioReturnType** que contiene los siguientes elementos 

|**Campo**|**Descripción**|||**Oblig**|**Tipo**|
|---|---|---|---|---|---|
|arrayDomicilios|Contiene<br>datos<br>correspondient<br>a<br>los<br>domicilio|es<br>s|los|N|ArrayCodigosDescripcionesType|
|arrayErrores|Detalla el o <br>motivos por <br>que no se p<br>realizar<br>consulta<br>grupo<br>indicado|<br>l<br>ud<br>|los<br>os<br>o<br>la<br>del|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|tipo de dato <br>elemento, etc), <br>este<br>array<br>detallan dichos<br>errores<br>Si<br>presenta errores <br>formato<br>inválidos, sin ce<br>el<br>re<br>datos<br>que<br>corresponden|d<br> <br> d<br>(t<br>rr<br>qu|el<br>en<br>se<br>e<br>ags<br>ar,<br>est<br>no<br>al|N|ArrayCodigosDescripcionStringType|



**_Consultar Puntos de EmisiónConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.17 Consultar Puntos de Emisión** 

Este método permite obtener los Puntos de Emision que posee la CUIT representada. 

**2** 

#### **.5.17.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0094-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0094-07.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

- <soapenv:Header/> <soapenv:Body> 

<rem:consultarPuntosEmisionRequest> 

<authRequest> 

- <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> 

</authRequest> 

- </rem:consultarPuntosEmisionRequest> 

- </soapenv:Body> 

</soapenv:Envelope> 

Donde: 

**<consultarPuntosEmisionRequest>** es del tipo 

**ConsultarPuntosEmisionRequestType.** Contiene los datos necesarios para la consulta. 

|**Campo /**|**Descripción**|**Oblig.**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthType|



**_Consultar Puntos de EmisiónConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

#### **2.5.17.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0095-03.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0095-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0095-05.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> 

<rem:consultarPuntosEmisionResponse> 

<consultarPuntosEmisionReturn> 

<!--Optional:--> 

<arrayPuntosEmision> 

<!--1 or more repetitions:--> <codigoDescripcion> 

<codigo> **short** </codigo> <descripcion> **string** </descripcion> 

</codigoDescripcion> 

- </arrayPuntosEmision> <!--Optional:--> <arrayErrores> 

- <!--1 or more repetitions:--> <codigoDescripcion> 

- <codigo> **short** </codigo> <descripcion> **string** </descripcion> 

</codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> 

- <!--1 or more repetitions:--> <codigoDescripcionString> 

<codigo> **string** </codigo> 

<descripcion> **string** </descripcion> 

</codigoDescripcionString> 

</arrayErroresFormato> </consultarPuntosEmisionReturn> </rem:consultarPuntosEmisionResponse> </soapenv:Body> </soapenv:Envelope> 

**_Consultar Tipos ComprobanteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

Donde: 

**<consultarPuntosEmisionResponse>** es del tipo **ConsultarPuntosEmisionResponseType** que contiene un elemento consultarPuntosEmisionReturn del tipo 

##### **ConsultarPuntosEmisionReturnType** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayPuntosEmision|CUIT<br>Codigo y la dirección del los<br>puntos de emisión que<br>posee<br>representada.<br>la|S|ArrayCodigosDescripcionType|
|arrayErrores|Si la solicitud fue rechazada,<br>detalla el o los motivos que<br>dieronorigen al rechazo.|N|ArrayCodigosDescripcionType|
|arrayErroresFormato|Si el request presenta errores<br>de formato (tags inválidos, sin<br>cerrar,<br>datos<br>que<br>no<br>corresponden al tipo de dato<br>del elemento, etc), en este<br>array se detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



### **2.5.18 Consultar Tipos Comprobante** 

Este método permite obtener los códigos y la descripción para cada tipo de comprobante. 

#### **2 .5.18.1 Mensaje de Solicitud Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0096-08.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0096-09.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> 

**_Consultar Tipos ComprobanteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

<soapenv:Body> 

<rem:consultarTiposComprobanteRequest> 

<authRequest> 

<token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> 

</authRequest> 

- </rem:consultarTiposComprobanteRequest> 

- </soapenv:Body> 

</soapenv:Envelope> 

Donde: 

**<authRequest>** es del tipo **<u>AuthType.</u>** Contiene la información referente a la autenticación 

#### **1.1.1.1 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0097-13.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0097-14.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0097-15.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

<soapenv:Header/> <soapenv:Body> <rem:consultarPuntosEmisionResponse> 

<consultarPuntosEmisionReturn> 

<!--Optional:--> <arrayPuntosEmision> 

<!--1 or more repetitions:--> 

<codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> 

</arrayPuntosEmision> <!--Optional:--> <arrayErrores> 

<!--1 or more repetitions:--> 

**_Consultar Tipos ComprobanteConsultar ProvinciasTratamiento de_** 

##### **_observaciones validaciones del negocio._** 

<codigoDescripcion> 

<codigo> **short** </codigo> <descripcion> **string** </descripcion> 

</codigoDescripcion> 

</arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> 

<codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> 

</arrayErroresFormato> 

</consultarPuntosEmisionReturn> 

</rem:consultarPuntosEmisionResponse> </soapenv:Body> </soapenv:Envelope> 

##### Donde: 

**<consultarTiposComprobanteResponse>** es del tipo **<ConsultarTiposComprobanteResponseType>** que contiene el elemento consultarTiposComprobanteReturn del tipo **ConsultarTiposComprobanteReturnType** que contiene los siguientes elementos 

|**Campo**|**Descripción**||**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|---|
|arrayTiposComprobante|Contiene<br>datos<br>correspondiente<br>a los tipos de<br>comprobante.|los<br>s|N|ArrayCodigosDescripcionesStringType|--|
|arrayErroresFormato|tipo de dato <br>elemento, etc), <br>Si<br>presenta errores d<br>formato<br>(<br>inválidos, sin cer<br>el<br>req<br>datos<br>corresponden<br>que|del<br>en<br>e<br>tags<br>rar,<br>uest<br>no<br>al|N|ArrayCodigosDescripcionStringType|--|
||este<br>array<br>detallan dichos<br>errores|se||||



**_Consultar Tipos ContingenciaConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.19 Consultar Tipos Contingencia** 

Este método permite obtener los códigos y la descripción para cada tipo de contingencia que puede reportar. 

#### **2 .5.19.1 Mensaje de Solicitud Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0099-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0099-05.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

- <soapenv:Header/> <soapenv:Body> 

<rem:consultarTiposContingenciaRequest> 

<authRequest> 

- <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> 

</authRequest> 

- </rem:consultarTiposContingenciaRequest> 

- </soapenv:Body> 

</soapenv:Envelope> 

Donde: 

**<authRequest>** es del tipo **<u>AuthType.</u>** Contiene la información referente a la autenticación 

#### **1.1.1.2 Mensaje de Respuesta** 

**Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0099-19.png)


**_Consultar Tipos ContingenciaConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0100-01.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0100-02.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposContingenciaResponse> <consultarTiposContingenciaReturn> <!--Optional:--> <arrayTiposContingencia> 

<!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayTiposContingencia> <!--Optional:--> <arrayErroresFormato> 

<!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> 

<descripcion> **string** </descripcion> 

</codigoDescripcionString> 

</arrayErroresFormato> 

</consultarTiposContingenciaReturn> </rem:consultarTiposContingenciaResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<consultarTiposContingenciaResponse>** es del tipo **ConsultarTiposContingenciaResponseType** que contiene un elemento consultarTiposContingenciaReturn del tipo **ConsultarTiposContingenciaReturnType** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
||Codigo y descripción de|||
|arrayTiposContingencia|los<br>tipos<br>de<br>contingencia|S|ArrayCodigosDescripcionType|



**_Consultar Tipos ContingenciaConsultar ProvinciasTratamiento de_** 

##### **_observaciones validaciones del negocio._** 

|arrayErrores|Si<br>la<br>solicitud<br>fue<br>rechazada, detalla el o los<br>motivos que dieron<br>origen<br>al<br>rechazo.|N|ArrayCodigosDescripcionType|
|---|---|---|---|
|arrayErroresFormato|Si<br>el<br>request<br>presenta<br>errores de formato (tags<br>inválidos, sin cerrar, datos<br>que no corresponden al tipo<br>de dato del elemento, etc),<br>en este array se<br>detallan dichos errores|N|ArrayCodigosDescripcionStringType|



**_Consultar Tipos Categoría EmisorConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.20 Consultar Tipos Categoría Emisor** 

Este método permite obtener los códigos y la descripción de los tipos de categorías de emisor. 

**2** 

**.5.20.1 Mensaje de Solicitud Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0102-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0102-06.png)


Donde: 

**<authRequest>** es del tipo **<u>AuthType.</u>** Contiene la información referente a la autenticación 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

- <soapenv:Header/> <soapenv:Body> <rem:consultarTiposCategoriaEmisorRequest> 

<authRequest> 

- <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> 

- </authRequest> 

</rem:consultarTiposCategoriaEmisorRequest> 

- </soapenv:Body> 

</soapenv:Envelope> 

**_Consultar Tipos Categoría EmisorConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

#### **1.1.1.3 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0103-03.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0103-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0103-05.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposCategoriaEmisorResponse> <consultarCategoriasEmisorReturn> <!--Optional:--> <arrayCategoriasEmisor> 

<!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayCategoriasEmisor> <!--Optional:--> <arrayErroresFormato> 

<!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> 

<descripcion> **string** </descripcion> 

</codigoDescripcionString> 

</arrayErroresFormato> 

</consultarCategoriasEmisorReturn> </rem:consultarTiposCategoriaEmisorResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<consultarTiposCategoriasEmisorResponse>** es del tipo **ConsultarTiposCategoriasEmisorResponseType** que contiene un elemento consultarTiposContingenciaReturn del tipo **ConsultarTiposCategoriaEmisorReturnType** 

**_Consultar Tipos Categoría EmisorConsultar ProvinciasTratamiento de_** 

##### **_observaciones validaciones del negocio._** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayCategoriasEmisor|Codigo y descripción de los<br>tipos de categorías<br>del<br>emisor|S|ArrayCodigosDescripcionType|
|arrayErroresFormato|Si<br>el<br>request<br>presenta<br>errores de formato (tags<br>inválidos, sin cerrar, datos<br>que no corresponden al tipo<br>de dato del elemento, etc),<br>en este array se<br>detallan dichos errores|N|ArrayCodigosDescripcionStringType|



**_Consultar Tipos Categoría ReceptorConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.21 Consultar Tipos Categoría Receptor** 

Este método permite obtener los códigos y la descripción de los tipos de categorías de receptor. 

#### **2.5.21.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0105-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0105-06.png)


Donde: 

**<authRequest>** es del tipo **<u>AuthType.</u>** Contiene la información referente a la autenticación 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

<soapenv:Header/> <soapenv:Body> <rem:consultarTiposCategoriaReceptorRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> </authRequest> 

</rem:consultarTiposCategoriaReceptorRequest> 

</soapenv:Body> 

</soapenv:Envelope> 

#### **1.1.1.4 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0105-16.png)


**_Consultar Tipos Categoría ReceptorConsultar ProvinciasTratamiento de_** 

**_observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0106-02.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0106-03.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

- <soapenv:Header/> <soapenv:Body> <rem:consultarTiposCategoriaReceptorResponse> 

<consultarCategoriasReceptorReturn> 

<!--Optional:--> 

<arrayCategoriasReceptor> 

- <!--1 or more repetitions:--> <codigoDescripcionString> 

- <codigo> **string** </codigo> <descripcion> **string** </descripcion> 

- </codigoDescripcionString> 

- </arrayCategoriasReceptor> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> 

- <codigoDescripcionString> <codigo> **string** </codigo> 

- <descripcion> **string** </descripcion> 

- </codigoDescripcionString> 

</arrayErroresFormato> 

   - </consultarCategoriasReceptorReturn> 

   - </rem:consultarTiposCategoriaReceptorResponse> 

- </soapenv:Body> 

- </soapenv:Envelope> 

Donde: 

**<consultarTiposCategoriaReceptorResponse>** es del tipo **ConsultarCategoriasReceptorResponseType** que contiene un elemento consultarTiposContingenciaReturn del tipo **ConsultarCategoriasReceptorReturnType** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayCategoriasReceptor|Codigo y descripción de<br>los tipos de categorías<br>del<br>receptor|S|ArrayCodigosDescripcionType|



##### **_Consultar Tipos EstadoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|arrayErroresFormato|Si<br>el<br>request<br>presenta<br>errores de formato (tags<br>inválidos, sin cerrar, datos<br>que no corresponden al<br>tipo de dato del elemento,|N|ArrayCodigosDescripcionStringType|
|---|---|---|---|
||etc), en este array se<br>detallan<br>dichos errores|||



### **2.5.22 Consultar Tipos Estado** 

Este método permite obtener los códigos y la descripción de los estados posibles en los que puede estar un remito cárnico. 

#### **2.5.22.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0107-07.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0107-08.png)


Donde: 

**<authRequest>** es del tipo **<u>AuthType.</u>** Contiene la información referente a la autenticación 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

- <soapenv:Header/> <soapenv:Body> 

- <rem:consultarTiposEstadoRequest> 

- <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> 

- </authRequest> 

- </rem:consultarTiposEstadoRequest> 

- </soapenv:Body> 

- </soapenv:Envelope> 

**_Consultar Tipos EstadoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

#### **1.1.1.5 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0108-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0108-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0108-06.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEstadoResponse> <!--Optional:--> <consultarTiposEstadoReturn> <!--Optional:--> <arrayTiposEstado> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo **string** codigo> <descripcion **string** descripcion> </codigoDescripcionString> </arrayTiposEstado> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> 

<codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> 

</arrayErroresFormato> 

</consultarTiposEstadoReturn> 

</rem:consultarTiposEstadoResponse> 

</soapenv:Body> 

</soapenv:Envelope> 

Donde: 

**<consultarTiposEstadoResponse>** es del tipo **<ConsultarTiposEstadoResponseType>** que contiene el elemento consultarTiposEstadoReturn del tipo **ConsultarTiposEstadoReturnType** que contiene los siguientes elementos 

**_Consultar Tipos EstadoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|**Campo**|**Descripción**||**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|---|
|arrayTiposEstado|Contiene<br>datos<br>correspondiente<br>a los tipos de<br>estados<br>remito.|los<br>s<br>del|N|ArrayCodigosDescripcionesStringType|--|
|arrayErroresFormato|Si<br>el<br>req<br>presenta errores d<br>formato<br>(<br>inválidos, sin cer<br>datos<br>que<br>corresponden<br>tipo de dato <br>elemento, etc), <br>este<br>array<br>detallan dichos<br>errores|uest<br>e<br>tags<br>rar,<br>no<br>al<br>del<br>en<br>se|N|ArrayCodigosDescripcionStringType|--|



**_Consultar Grupos CarneConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.23 Consultar Grupos Carne** 

Este método permite obtener los códigos y la descripción de los Grupos en los que se encuentran asociados los distintos tipos de cortes de carne. 

#### **2.5.23.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0110-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0110-06.png)


Donde: 

**<auth>** es del tipo **<u>AuthType.</u>** Contiene la información referente a la autenticación 

**Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

<soapenv:Header/> <soapenv:Body> <rem:consultarGruposCarneRequest> <authRequest> <token> **string** </token> 

<sign> **string** </sign> 

<cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> 

</authRequest> 

</rem:consultarGruposCarneRequest> 

</soapenv:Body> 

</soapenv:Envelope> 

#### **1.1.1.6 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0110-20.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0110-21.png)


**_Consultar Grupos CarneConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0111-01.png)


Donde: 

**<consultarGruposCarneResponse>** es del tipo **<ConsultarGruposCarneType>** que contiene el elemento consultarGruposCarneReturn del tipo **ConsultarGruposCarneReturnType** que contiene los siguientes elementos 

|**Campo**|**Descripción**||**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|---|
|arrayGruposCarne|Contiene<br>datos<br>correspondiente<br>a los Grupos de<br>tipos de corte de<br>carne.|los<br>s<br>|N|ArrayCodigosDescripcionesStringType|--|
|arrayErroresFormato|Si<br>presenta errores d<br>formato<br>(<br>inválidos, sin cer<br>el<br>req<br>datos<br>que<br>corresponden<br>tipo de dato <br>elemento, etc), <br>este<br>array<br>detallan dichos<br>errores|e<br>tags<br>rar,<br>uest<br>no<br>al<br>del<br>en<br>se|N|ArrayCodigosDescripcionStringType|--|



<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" 

xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

- <soapenv:Header/> <soapenv:Body> 

<rem:consultarGruposCarneResponse> 

<consultarGruposCarneReturn> <!--Optional:--> <arrayGruposCarne> 

<!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayGruposCarne> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> 

<descripcion> **string** </descripcion> 

- </codigoDescripcionString> 

**_Consultar Grupos CarneConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

</arrayErroresFormato> </consultarGruposCarneReturn> </rem:consultarGruposCarneResponse> </soapenv:Body> </soapenv:Envelope> 

**_Consultar Tipos CarneConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.24 Consultar Tipos Carne** 

Este método permite obtener los códigos y la descripción de los Tipos de corte de carne. 

#### **2.5.24.1 Mensaje de Solicitud** 

**Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0113-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0113-06.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

<soapenv:Header/> <soapenv:Body> <rem:consultarTiposCarneRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> </authRequest> <codGrupoCarne> **string** </codGrupoCarne> </rem:consultarTiposCarneRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<consultarTiposCarneRequest>** es del tipo **ConsultarTiposCarneRequestType.** Contiene los datos necesarios para la consulta. 

**_Consultar Tipos CarneConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthType|
|codGrupoCarne|Codigo del grupo de carne<br>para el que se<br>quiere consultar los<br>tipos de corte de carne|S|string|



##### **1** 

#### **.1.1.7 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0114-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0114-06.png)


Donde: 

**<consultarTiposCarneResponse>** es del tipo **<ConsultarTiposCarneType>** que contiene el elemento consultarTiposCarneReturn del tipo **ConsultarTiposCarneReturnType** que contiene los siguientes elementos 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayTiposCarne|los<br>correspondientes<br>a los Grupos de<br>tipos de corte de<br>carne.<br>Contiene<br>datos|N|ArrayCodigosDescripcionesStringType|



**_Consultar Tipos CarneConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|arrayErrores|Detalla el o <br>motivos por <br>que no se pu<br>realizar<br>consulta<br>grupo<br>indicado|los<br>los<br>do<br>la<br>del|N|ArrayCodigosDescripcionesType|
|---|---|---|---|---|
|arrayErroresFormato|el<br>Si<br>presenta errores <br>formato<br><br>inválidos, sin ce<br>re<br>datos<br>que<br>corresponden<br>tipo de dato <br>elemento, etc), <br>este<br>array<br>detallan dichos<br>errores|de<br>(tags<br>rrar,<br>quest<br>no<br>al<br>del<br>en<br>se|N|ArrayCodigosDescripcionStringType|



<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> 

<soapenv:Header/> <soapenv:Body> <rem:consultarTiposCarneResponse> <consultarTiposCarneReturn> <!--Optional:--> <arrayTiposCarne> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayTiposCarne> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarTiposCarneReturn> </rem:consultarTiposCarneResponse> </soapenv:Body> </soapenv:Envelope> 

**_DummyConsultar ProvinciasTratamiento de observaciones validaciones del_** 

**_negocio._** 

**2** 

### **.5.25 Dummy** 

Permite verificar el funcionamiento del presente WS. 

**2** 

#### **.5.25.1 Mensaje de Solicitud** 

##### **Esquema** 

```
<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
<soapenv:Header/>
<soapenv:Body/>
```

```
</soapenv:Envelope>
```

##### **2** 

#### **.5.25.2 Mensaje de Respuesta** 

Retorna el resultado de la verificación de los elementos principales de infraestructura del servicio. 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0116-14.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0116-15.png)


`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <tab:dummyResponse> <return> <appserver>` **string** `</appserver> <authserver>` **string** `</authserver> <dbserver>` **string** `</dbserver> </return> </tab:dummyResponse> </soapenv:Body> </soapenv:Envelope>` 

Donde: 

**<dummyResponse>** detalla el resultado de la validación, contiene los siguientes campos: 

**<dummyResponse>** 

**_DummyConsultar ProvinciasTratamiento de observaciones validaciones del_** 

##### **_negocio._** 

|**Campo/Grupo**|**Detalle**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|appserver|Servidor de aplicaciones|S|string|
|authserver|Servidor de base de datos|S|string|
|dbserver|Servidor de autenticacion|S|string|



**2** 

#### **.5.25.3 Ejemplo para “Dummy”** 

```
<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
<soapenv:Header/>
<soapenv:Body/>
```

```
</soapenv:Envelope>
```

```
<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://ar.gob.arca.wsremcarne/RemCarneService/">
```

```
<soapenv:Header/>
<soapenv:Body>
```

```
<ser:dummyResponse>
```

```
<appserver>OK</appserver>
<authserver>OK</authserver>
```

```
<dbserver>OK</dbserver>
```

```
</ser:dummyResponse>
```

```
</soapenv:Body>
```

```
</soapenv:Envelope>
```

**_Generar Remito no CategorizadoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

##### **2** 

### **.5.26 Generar Remito no Categorizado** 

Mediante este método se podrán informar los datos necesarios para la generación de un remito nuevo emitido hacia un receptor que no posee CUIT/CUIL/CDI. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se genera el remito según los datos informados. Si el Emisor no es el Titular de la Mercadería el remito quedará Pendiente de Autorizar por el Titular. Si el Emisor es el Titular y la mercadería se remite desde un depósito de un tercero el remito quedará Pendiente de Autorizar por el Depositario. Si el Emisor es Titular de la Mercadería y se remite desde un depósito propio el remito seráEmitido. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la generación. 

- Una vez emitido el remito, y luego del plazo de vigencia del mismo, éstequedará automáticamente aceptado. 

##### **2** 

#### **.5.26.1 Mensaje de Solicitud Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0118-10.png)


**_Generar Remito no CategorizadoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0119-01.png)


`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRecNoCategRequest> <authRequest> <token>` **String** `</token> <sign>` **String** `</sign> <cuitRepresentada>` **CuitSimpleType** `</cuitRepresentada> </authRequest> <idReq>` **IdReqSimpleType** `</idReq> <remito> tipoMovimiento>` **TipoMovimientoSimpleType** `</tipoMovimiento> !--Optional:-->` 

`<puntoEmision>` **PuntoEmisionSimpleType** `</puntoEmision> <!--Optional:--> <cuitTitularMercaderia>` **CuitSimpleType** `</cuitTitularMercaderia> <!--Optional:-->` 

`<cuitDepositario>` **CuitSimpleType** `</cuitDepositario>` 

**_Generar Remito no CategorizadoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

```
!--Optional:-->
```

`<tipoReceptor>` **TipoReceptorSimpleType** `</tipoReceptor> <!--Optional:--> <categoriaReceptor>` **short** `</categoriaReceptor> <documentoReceptor>` **long** `</documentoReceptor> <denomReceptor>` **String** `</denomReceptor> <domDestinoCalle>` **String** `</domDestinoCalle> <domDestinoNumero>` **String** `</domDestinoNumero> <domDestinoCp>` **String** `</domDestinoCp> <domDestinoLoc>` **String** `</domDestinoLoc> <domDestinoIdPcia>` **int** `</domDestinoIdPcia> <!--Optional:--> <viaje> <cuitTransportista>` **CuitSimpleType** `</cuitTransportista> <!--Optional:--> <cuitConductor>` **CuitSimpleType** `</cuitConductor> <fechaInicioViaje>` **date** `</fechaInicioViaje> <distanciaKm>` **decimal** `</distanciaKm> <vehiculo> <dominioVehiculo>` **String** `</dominioVehiculo> <!--Optional:--> <dominioAcoplado>` **String** `</dominioAcoplado> </vehiculo> </viaje> <arrayMercaderias> <!--1 or more repetitions:--> <mercaderia> <orden>` **OrdenSimpleType** `</orden> <codTipoProd>` **String** `</codTipoProd> <!--Optional:--> <tropa>` **tropaSimpleType** `</tropa> <!--Optional:--> <kilos>` **Decimal** `</kilos> <!--Optional:--> <unidades>` **Decimal** `</unidades> <!--Optional:--> <kilosRec>` **Decimal** `</kilosRec> <!--Optional:--> <unidadesRec>` **Decimal** `</unidadesRec> </mercaderia> </arrayMercaderias> <!--Optional:--> <codRemRedestinado>` **long** `</codRemRedestinado> </remito> </rem:generarRemitoRecNoCategRequest> </soapenv:Body> </soapenv:Envelope>` 

**_Generar Remito no CategorizadoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

Donde: 

**<generarRemitoRecNoCategRequest>** es del tipo **GenerarRemitoRecNoCategRequestType.** Contiene los datos necesarios para la consulta. 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|authRequest|Contiene información referida a<br>la autenticación|S|AuthRequestType|--|
||Número que utiliza el cliente<br>para identificar de manera única<br>el pedido de generación del<br>remito, el mismo debe ser único||||
|idReq|por Punto de Emisión. Su<br>principal uso es evitar la<br>generación repetida ante un<br>envío por error del mismo<br>comprobante.|S|IdReqSimpleType|--|
|remito|Contiene los datos necesarios<br>para iniciar la generación del<br>Remito|S|RemitoType|--|



#### **2.5.26.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0121-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0121-07.png)


**_Generar Remito no CategorizadoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0122-01.png)


Donde: 

- **<GenerarRemitoRecNoCategResponse>** es del tipo 

- **<GenerarRemitoRecNoCategResponseType>** que contiene el elemento generarRemitoReturn del tipo RemitoReturnType que contiene los siguientes elementos 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>ARCA para identificar el<br>remito<br>autorizado/denegado|N|long|
|tipoComprobante||N|short|
|puntoEmision||N|#PuntoEmisionSimpleType|
|datosEmision||N|DatosEmisionType|
|estado||N|String|
|qr||N|base64Binary|
|resultado||S|String|
|evento||N|CodigoDescripcionType|
|arrayObservaciones||N|#ArrayCodigosDescripcionType|
|arrayErrores||N|#ArrayCodigosDescripcionType|
|arrayErroresFormato||N|#ArrayCodigosDescripcionStringType|



**_Generar Remito no Categorizado ImporteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.27 Generar Remito no Categorizado Importe** 

Mediante este método se podrán informar los datos necesarios para la generación de un remito nuevo emitido hacia un receptor que no posee CUIT/CUIL/CDI y se quiera informar el importe cot para arba 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se genera el remito según los datos informados. Si el Emisor no es el Titular de la Mercadería el remito quedará Pendiente de Autorizar por el Titular. Si el Emisor es el Titular y la mercadería se remite desde un depósito de un tercero el remito quedará Pendiente de Autorizar por el Depositario. Si el Emisor es Titular de la Mercadería y se remite desde un depósito propio el remito seráEmitido. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la generación. 

- Una vez emitido el remito, y luego del plazo de vigencia del mismo, éstequedará automáticamente aceptado. 

#### **2.5.27.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0123-09.png)


**_Generar Remito no Categorizado ImporteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0124-01.png)


Donde: 

##### **<generarRemitoRecNoCategImporteRequest>** es del tipo 

**GenerarRemitoRecNoCategImporteRequestType.** Contiene los datos necesarios para la consulta. 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|authRequest|Contiene información<br>referida<br>a<br>la<br>autenticación|S|AuthRequestType|--|
|idReq|Número que utiliza el cliente<br>para identificar de manera<br>única el pedido de<br>generación del remito, el<br>mismo debe ser único por<br>Punto de Emisión. Su<br>principal uso es evitar la<br>generación repetida ante<br>un envío por error del<br>mismo comprobante.|S|IdReqSimpleType|--|
|remito|Contiene los datos<br>necesarios para iniciar la<br>generación del Remito|S|RemitoNoCategImporteType|--|



**_Generar Remito no Categorizado ImporteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

**Request Completo** 

```
<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/">
<soapenv:Header/>
<soapenv:Body>
<rem:generarRemitoRecNoCategImporteRequest>
<authRequest>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</authRequest>
<idReq>?</idReq>
<remito>
<tipoMovimiento>?</tipoMovimiento>
<!--Optional:-->
<categoriaEmisor>?</categoriaEmisor>
<!--Optional:-->
<puntoEmision>?</puntoEmision>
<!--Optional:-->
<cuitTitularMercaderia>?</cuitTitularMercaderia>
<!--Optional:-->
<cuitDepositario>?</cuitDepositario>
<!--Optional:-->
<codDomOrigen>?</codDomOrigen>
<!--Optional:-->
<tipoReceptor>?</tipoReceptor>
<!--Optional:-->
<categoriaReceptor>?</categoriaReceptor>
<documentoReceptor>?</documentoReceptor>
<denomReceptor>?</denomReceptor>
<domDestinoCalle>?</domDestinoCalle>
<domDestinoNumero>?</domDestinoNumero>
<domDestinoCp>?</domDestinoCp>
<domDestinoLoc>?</domDestinoLoc>
<domDestinoIdPcia>?</domDestinoIdPcia>
<!--Optional:-->
<viaje>
<cuitTransportista>?</cuitTransportista>
<!--Optional:-->
<cuitConductor>?</cuitConductor>
<fechaInicioViaje>?</fechaInicioViaje>
<distanciaKm>?</distanciaKm>
<vehiculo>
<dominioVehiculo>?</dominioVehiculo>
<!--Optional:-->
<dominioAcoplado>?</dominioAcoplado>
</vehiculo>
</viaje>
<arrayMercaderias>
<!--1ormorerepetitions:-->
<mercaderia>
<orden>?</orden>
<codTipoProd>?</codTipoProd>
<!--Optional:-->
<tropa>?</tropa>
```

**_Generar Remito no Categorizado ImporteConsultar ProvinciasTratamiento de_** 

**_observaciones validaciones del negocio._** 

|`<`<br>`<`<br>`!--Optional:-->`<br>`kilos>?</kilos>`|
|---|
|`<`<br>`!--Optional:-->`|
|`<`<br>`<`<br>`unidades>?</unidades>`<br>`!--Optional:-->`|
|`<`<br>`kilosRec>?</kilosRec>`|
|`<`<br>`!--Optional:-->`|
|`<`<br>`unidadesRec>?</unidadesRec>`<br>`</mercaderia>`|
|`<`<br>`/arrayMercaderias>`|
|`<`<br>`!--Optional:-->`|
|`<`<br>`codRemRedestinado>?</codRemRedestinado>`|
|`<`<br>`!--Optional:-->`|
|`<`<br>`importeCot>?</importeCot>`<br>`</remito>`|
|`/rem:generarRemitoRecNoCategImporteRequest>`<br>`/soapenv:Body>`<br>`<`<br>`<`|
|`/soapenv:Envelope>`<br>`<`|



#### **2.5.27.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0126-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0126-06.png)


Donde: 

**_Consultar Remito ImporteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

##### **<GenerarRemitoRecNoCategImporteResponse>** es del tipo 

**<GenerarRemitoRecNoCategImporteResponseType>** que contiene el elemento 

generarRemitoReturn del tipo RemitoReturnType que contiene los siguientes elementos 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>ARCA para identificar el<br>remito<br>autorizado/denegado|N|long|
|tipoComprobante||N|short|
|puntoEmision||N|#PuntoEmisionSimpleType|
|datosEmision||N|DatosEmisionType|
|estado||N|String|
|qr||N|base64Binary|
|resultado||S|String|
|evento||N|CodigoDescripcionType|
|arrayObservaciones||N|#ArrayCodigosDescripcionType|
|arrayErrores||N|#ArrayCodigosDescripcionType|
|arrayErroresFormato||N|#ArrayCodigosDescripcionStringType|



### **2.5.28 Consultar Remito Importe** 

Este método permite obtener los datos de un remito generado con importe cot. La consulta se puede realizar por una de las tres maneras siguientes: 

- Por el código informado por ARCA al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

- Por los datos del comprobante emitido: cuit del emisor, tipo de comprobante, punto de emisión y número de comprobante 

#### **2.5.28.1 Mensaje de Solicitud** 

**Esquema** 

**_Consultar Remito ImporteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0128-01.png)


Donde: 

**<consultarRemitoImporteRequest>** es del tipo **<u>consultarRemitoImporteRequestType.</u>** Contiene los datos necesarios para la consulta. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitoImporteRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** </cuitRepresentada> </authRequest> <!--Optional:--> <codRemito> **long** </codRemito> <!--Optional:--> <idReq> **<u>IdReqSimpleType</u>** </idReq> <!--Optional:--> <cuitEmisor> **<u>CuitSimpleType</u>** </cuitEmisor> <!--Optional:--> <tipoComprobante> **short** </tipoComprobante> <!--Optional:--> <puntoEmision> **<u>PuntoEmisionSimpleType</u>** <u></puntoEmision></u> <!--Optional:--> <nroComprobante> **<u>NumeroRemitoSimpleType</u>** </nroComprobante> </rem:consultarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

#### **2.5.28.2 Mensaje de Respuesta** 

**Esquema** 

**_Consultar Remito ImporteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0129-01.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0129-02.png)


Donde: 

**<consultarRemitoImporteResponse>** es del tipo **ConsultarRemitoImporteResponseType** que contiene un elemento consultarRemitoReturn del tipo **ConsultarRemitoReturnType** 

**_Consultar ProvinciasConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.29 Consultar Provincias** 

Mediante este metodo permite obtener los codigos y descripciones de las provincias. 

#### **2.5.29.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0130-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0130-06.png)


```
<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/">
```

```
<soapenv:Header/>
```

```
<soapenv:Body>
<rem:consultarProvinciasRequest>
```

`<authRequest> <token>` **String** `</token> <sign>` **String** `</sign> <cuitRepresentada>` **<u>CuitSimpleType</u>** `</cuitRepresentada>` 

```
</authRequest>
```

```
</rem:consultarProvinciasRequest>
```

```
</soapenv:Body>
```

```
</soapenv:Envelope>
```

Donde: 

**<consultarProvinciasRequest>** es del tipo **ConsultarProvinciasRequestType.** Contiene los datos necesarios para la consulta. 

**_Consultar ProvinciasConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthRequestType|
|codGrupoCarne|Codigo del grupo de carne<br>para el que se<br>quiere consultar los tipos<br>de corte de carne|S|string|



#### **2.5.29.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0131-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0131-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0131-06.png)


Donde: 

**<ConsultarProvinciasResponse>** es del tipo **<ConsultarProvinciasResponseType>** que contiene el elemento ConsultarProvinciasReturn del tipo **ConsultarProvinciasReturnType** que contiene los siguientes elementos 

**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.30 Consultar Receptores Válidos** 

Mediante este método permite obtener una lista de receptores que estan impedidos de recibir nuevos remitos 

##### **2** 

**.5.30.1 Mensaje de Solicitud Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0132-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0132-06.png)


```
<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:rem="http://ar.gob.arca.wsremcarne/RemCarneService/">
```

```
<soapenv:Header/>
```

```
<soapenv:Body>
```

```
<rem:consultarReceptoresValidosRequest>
```

```
<authRequest>
```

`<token>` **String** `</token> <sign>` **String** `</sign> <cuitRepresentada>` **<u>CuitSimpleType</u>** `</cuitRepresentada>` 

```
</authRequest>
```

```
<arrayReceptores>
```

```
<!--1ormorerepetitions:-->
```

```
<receptores>
```

`<cuitReceptor>` **<u>CuitSimpleType</u>** `</cuitReceptor>` 

```
</receptores>
```

```
</arrayReceptores>
```

**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de_** 

**_observaciones validaciones del negocio._** 

```
</rem:consultarReceptoresValidosRequest>
```

```
</soapenv:Body>
```

```
</soapenv:Envelope>
```

Donde: 

##### **<consultarReceptoresValidosRequest>** es del tipo 

**consultarReceptoresValidosRequestType.** Contiene los datos necesarios para la consulta. 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthRequestType|
|cuitReceptor|Cuit/Cuil del receptor<br>a validar|S|CuitSimpleType|



#### **2.5.30.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0133-11.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0133-12.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0133-13.png)


**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|resultado|Resultado de<br>la<br>actualización.<br>A: Aprobado,<br>O:<br>Observado, R:<br>Rechazado|S|ResultadoSimpleType|
|arrayObservaciones|Si la solicitud<br>fue<br>observada,<br>detalla el o los<br>motivos<br>de la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si la solicitud<br>fue<br>rechazada,<br>detalla el o los<br>motivos que<br>dieron<br>origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request<br>presenta<br>errores de<br>formato (tags<br>inválidos, sin<br>cerrar, datos<br>que no<br>corresponden al<br>tipo de dato del<br>elemento, etc),<br>en este array se<br>detallan dichos<br>errores|N|ArrayCodigosDescripcionesStringType|



# **3 Definición de tipos de datos** 

## **_3.1 Simple Types_** 

|**Type**|**Tipo de dato**<br>**primitivo**|Restricción|
|---|---|---|
|AutorizacionSimpleType|string|**A **= aprueba el remito.<br>**D **= deniega el remito**.**|
|CuitSimpleType|long|Longitud 11.|
|DocumentoReceptorType|long|Longitud 8.|
|EstadoRecepcionSimpleType|string|**ACE **= remito aceptado totalmente (se acepta<br>toda la mercadería remitida)<br>**ACP **= remito aceptado parcialmente (se acepta<br>parte de la mercadería remitida) **NAC **= remito<br>no aceptado (no se acepta nada de la<br>mercadería remitida)|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Type**|**Tipo de dato**<br>**primitivo**|Restricción|
|---|---|---|
|EstadoRemitoSimpleType|string|Puede tomar valores de 3 caracteres. Se<br>obtienen con la consulta de Tipos Estado<br>Remito|
|IdReqSimpleType|long|Valor mínimo permitido 1<br>Valor máx permitido 999999999999999|
|CantidadSimpleType|decimal|Valor mínimo permitido 0<br>Valor máx permitido 999999.99|
|NumeroRemitoSimpleType|long|Puede tomar los valores comprendidos en el<br>intervalo desde 1 hasta 99999999|
|OrdenSimpleType|int|Valor mínimo permitido 1<br>Valor máx permitido 9999|
|PuntoEmisionSimpleType|short|Puede tomar los valores comprendidos en el<br>intervalo desde 1 hasta 99999|
|ResultadoSimpleType|string|**A**: Aprobado,<br>**O**: Observado,<br>**R**: Rechazado|
|RolAutorizadorSimpleType|string|Roles posibles para un autorizador<br>**TIT **= Titular<br>**DEP **= Depositario|
|Texto250SimpleType|string|Texto hasta 250 caracteres.|
|TipoMovimientoSimpleType|string|**ENV**: Envío Normal<br>**REP**: Reparto<br>**PLA**: Retiro en Planta<br>**RED**: Redestino|
|TipoReceptorSimpleType|string|**EM**: DEPOSITO EMISOR<br>**MI**: MERCADO INTERNO|
|TropaSimpleType|long|Puede tomar los valores comprendidos en el<br>intervalo desde 1 hasta 9999999999.|
|ImporteCotType|string|un punto (.)<br>Puede tomar valores numéricos decimales de<br>13 enteros y 2 decimales max separados por|



## **_3.2 Complex Type_** 

**AuthRequestType.** Contiene la información referente a la autenticación 

**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0136-01.png)


|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el<br>WSAA|S|string|--|
|Sign|Signature devuelta por<br>el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente<br>representado|S|CuitSimpleType|11|



##### **ArrayCodigosDescripcionesType** es un array de elementos codigoDescripcion del tipo **CodigoDescripcionType** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0136-04.png)


##### **CodigoDescripcionType.** 

|Campo / Grupo|Descripción|Obligatorio|Tipo|Longitud|
|---|---|---|---|---|
|Código|Indentificador del tipo que<br>representa|S|short|--|
|Descripción|Descripción del código|S|string|--|



**ArrayCodigosDescripcionesStringType** es un array de elementos codigoDescripcionString del tipo **CodigoDescripcionStringType** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0136-08.png)


##### **CodigoDescripcionStringType.** 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|Código|representa<br>Indentificador del tipo que|S|string|--|
|Descripción|Descripción del código|S|string|--|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

##### **<ConsultarRemitoRequestType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0137-02.png)


|**Campo / Grupo**|**Descripción**|**Obl.**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo ARCA del remito que se<br>quiere<br>consultar|N|long|
|idReq|Número del cliente que identifica el<br>remito<br>a<br>consultar|N|IdReqSimpleType|
|cuitEmisor|CUIT del emisor del remito que se<br>quiere consultar|N|CuitSimpleType|
|tipoComprobante|Codigo del tipos de comprobante<br>para<br>remito<br>cárnico<br>995|N|short|
|puntoEmision|Nro. del punto de emisión para el que<br>se consulta|N|PuntoEmisionSimpleType|
|nroComprobante|Nro. del comprobante emitido|N|NumeroRemitoSimpleType|



##### **<ConsultarRemitoImporteRequestType>** 

**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0138-01.png)


|**Campo / Grupo**|**Descripción**|**Obl.**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo ARCA del remito que se<br>quiere<br>consultar|N|long|
|idReq|Número del cliente que identifica el<br>remito<br>a<br>consultar|N|IdReqSimpleType|
|cuitEmisor|CUIT del emisor del remito que se<br>quiere consultar|N|CuitSimpleType|
|tipoComprobante|Codigo del tipos de comprobante<br>para<br>remito<br>cárnico<br>995|N|short|
|puntoEmision|Nro. del punto de emisión para el que<br>se consulta|N|PuntoEmisionSimpleType|
|nroComprobante|Nro. del comprobante emitido|N|NumeroRemitoSimpleType|



##### **<RemitoReturnType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0138-04.png)


**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto<br>por ARCA para<br>identificar el<br>remito<br>generado/emitido|N|long|
|tipoComprobante|Para remito<br>cárnico<br>995|N|short|
|puntoEmision|Numero del punto<br>de emisión|N|PuntoEmisionSimpleType|
|datosEmision|Datos de la<br>aprobación del<br>remito si de la<br>generación<br>resulta emitido|N|DatosEmisionType|
|estado|Estado en que<br>quedó generado<br>el remito|N|EstadoRemitoSimpleType|
|qr|QR para imprimir<br>en el<br>comprobante en<br>caso de quedar<br>emitido el remito|N|Base64Binary|
|resultado|Resultado del<br>requerimiento.<br>A: Aprobado, O:<br>Observado,<br>R: Rechazado|S|ResultadoSimpleType|
|evento|Contiene, de<br>existir, un<br>anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si la solicitud fue<br>observada, detalla<br>el o los<br>motivos de la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|dieron origen al<br>rechazo.<br>Si la solicitud fue<br>rechazada, detalla<br>el o los motivos<br>que|N|ArrayCodigosDescripcionesType|



##### **_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayErroresFormato|Si el request<br>presenta errores de<br>formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo<br>de dato del<br>elemento, etc), en<br>este array se<br>detallan dichos<br>errores|N|ArrayCodigosDescripcionesStringType|



##### **<ConsultarRemitoReturnType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0140-03.png)


|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|idReq|Codigo del<br>cliente para<br>identificar el<br>remito que<br>envía a<br>generar|N|IdReqSimpleType|
|remito|Datos del<br>remito que se<br>consulta|N|RemitoType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|qr|Imagen QR<br>para imprimir<br>en el<br>comprobante<br>en caso de<br>que el remito<br>esté emitido|N|Base64Binary|
|evento|anuncio<br>Contiene, de<br>existir, un<br>informativo<br>del sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si la solicitud<br>fue<br>observada,<br>detalla el o los<br>motivos de la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si la solicitud<br>fue<br>rechazada,<br>detalla el o los<br>motivos que<br>dieron origen<br>al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|corresponden<br>al tipo de dato<br>del elemento,<br>etc), en este<br>array se<br>detallan dichos<br>errores<br>Si el request<br>presenta<br>errores de<br>formato (tags<br>inválidos, sin<br>cerrar, datos<br>que no|N|ArrayCodigosDescripcionesStringType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

##### **<RemitoType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0142-02.png)


|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por ARCA<br>para identificar el remito<br>generado|N|long|
|tipoComprobante|Para remito cárnico siempre<br>será<br>995|S|Short|
|tipoMovimiento|Indica el movimiento que se<br>desea realizar.|S|TipoMovimientoSimpleType|
|categoríaEmisor|Tipo de categoría a la que<br>pertenece el Emisor|N|Short|
|puntoEmision|Numero del punto de<br>emisión|N|PuntoEmisionSimpleType|
|cuitTitularMercaderia|Cuit del dueño de la<br>mercadería|N|CuitSimpleType|
|cuitDepositario|Cuit del depositario de la<br>mercadería, para el caso de<br>que el envío se realice desde<br>un depósito que no<br>pertenece al emisor del<br>remito.|N|CuitSimpleType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|tipoReceptor|Indica si el traslado es a otro<br>domicilio del Emisor, o a un<br>Receptor del mercado<br>interno.|N|TipoReceptorSimpleType|
|---|---|---|---|
|categoríaReceptor|Tipo de categoría a la que<br>pertenece el Emisor|N|Short|
|cuitReceptor|Cuit del destinatario del<br>remito. Será obligatorio<br>excepto que el<br>tipoMovimiento sea “RP -<br>Reparto”|N|CuitSimpleType|
|codDomOrigen|Indica el código del domicilio<br>desde donde se traslada la<br>mercadería (Nro. de Orden del<br>Sistema Registral). Es<br>obligatorio indicarlo al generar<br>un remito con domicilio de<br>origen de un Depositario. Si se<br>informa en 0 (cero) se tomará<br>el domicilio fiscal del<br>Depositario, de lo contrario<br>será el nro. de orden del<br>domicilio comercial.<br>Si la mercadería se traslada<br>desde el domicilio propio del<br>Emisor no es necesario<br>informarlo ya que se toma el<br>domicilio asociado al Punto de<br>Emisión. Para obtener código<br>domicilio Depositario utilizar<br>consultarCodigosDomicilio<br>con Cuit correspondiente.|N|long|
|codDomDestino|Código del domicilio del<br>receptor (Nro. de Orden del<br>Sistema Registral). Será<br>obligatorio excepto que el<br>tipoMovimiento sea “Reparto”<br>o “Retiro en Planta”. Para otro<br>tipo de movimiento, si se<br>informa en 0 (cero) se tomará<br>el domicilio fiscal del receptor,<br>de lo contrario será el nro. de<br>orden del domicilio comercial.<br>El código se obtiene a través<br>de consultarCodigosDomicilio<br>con Cuit correspondiente.|N|long|
|viaje|Información agrupada de los<br>datos del viaje.|N|ViajeType|
|arrayMercaderias|Detalle de los ítems de<br>mercadería que conforman<br>el remito|S|ArrayMercaderiasType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de_** 

**_observaciones validaciones del negocio._** 

|estado|Estado en que se encuentra el<br>remito|N|EstadoRemitoSimpleType|
|---|---|---|---|
|datosEmision|Información generada<br>cuando el remito se<br>encuentra emitido|N|DatosEmisionType|
|codRemRedestinar|Código del remito que se<br>“redestina” con la<br>generación de este remito|N|long|
|arrayContingencias|Contingencias del remito|N|ArrayContingenciasType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

##### **<RemitoNoCategImporteType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0145-02.png)


|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|tipoMovimiento|Indica el movimiento que se<br>desea realizar.|S|TipoMovimientoSimpleType|
|categoríaEmisor|Tipo de categoría a la que<br>pertenece el Emisor|N|Short|
|puntoEmision|Numero del punto de<br>emisión|N|PuntoEmisionSimpleType|
|cuitTitularMercaderia|Cuit del dueño de la<br>mercadería|N|CuitSimpleType|
|cuitDepositario|Cuit del depositario de la<br>mercadería, para el caso de<br>que el envío se realice<br>desde un depósito que no|N|CuitSimpleType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de_** 

**_observaciones validaciones del negocio._** 

||pertenece al emisor del<br>remito|||
|---|---|---|---|
|codDomOrigen|.<br>Indica el código del domicilio<br>desde donde se traslada la<br>mercadería (Nro. de Orden del<br>Sistema Registral). Es<br>obligatorio indicarlo al generar<br>un remito con domicilio de<br>origen de un Depositario. Si se<br>informa en 0 (cero) se tomará<br>el domicilio fiscal del<br>Depositario, de lo contrario<br>será el nro. de orden del<br>domicilio comercial.<br>Si la mercadería se traslada<br>desde el domicilio propio del<br>Emisor no es necesario<br>informarlo ya que se toma el<br>domicilio asociado al Punto de<br>Emisión. Para obtener código<br>domicilio Depositario utilizar<br>consultarCodigosDomicilio<br>con<br>Cuit<br>correspondiente.|N|long|
||Indica si el traslado es a otro|||
|tipoReceptor|domicilio del Emisor, o a un<br>Receptor del mercado<br>interno.|N|TipoReceptorSimpleType|
|categoríaReceptor|Tipo de categoría a la que<br>pertenece<br>el<br>Emisor|N|Short|
|documentoReceptor|Documento del destinatario<br>del remito. Será obligatorio<br>excepto que el<br>tipoMovimiento sea “RP -<br>Reparto”|N|DocumentoReceptorType|
|denomReceptor|???????????|N|long|
|domDestinoCalle|Indica la calle del destino|S|String|
|domDestinoNumero|Indica el numero de la calle del<br>destino|S|String|
|domDestinoCp|Indica el Cp del destino|S|String|
|domDestinoLoc|Indica la localidad del destino<br>|S|String|
|domDestinoIdPcia|Debe indicar un id de provincia<br>de la TablaProvincias|S|int|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|viaje|Información agrupada de los<br>datos del viaje.|N|ViajeType|
|---|---|---|---|
|arrayMercaderias|Detalle de los ítems de<br>mercadería que conforman<br>el remito|S|ArrayMercaderiasType|
|codRemRedestinar|Código del remito que se<br>“redestina” con la<br>generación de este remito|N|long|
|importeCot|Informa el importe cot para<br>ARBA|N|ImporteCotType|



##### **TablaProvincias** 

|**Id**|**Provincia**|
|---|---|
|0|Ciudad Autónoma de Buenos Aires|
|1|Buenos Aires|
|2|Catamarca|
|3|Córdoba|
|4|Corrientes|
|5|Entre Ríos|
|6|Jujuy|
|7|Mendoza|
|8|La Rioja|
|9|Salta|
|10|San Juan|
|11|San Luis|
|12|Santa Fe|
|13|Santiago del Estero|
|14|Tucumán|
|15|-|
|16|Chaco|
|17|Chubut|
|18|Formosa|
|19|Misiones|
|20|Neuquén|
|21|La Pampa|
|22|Río Negro|
|23|Santa Cruz|
|24|Tierra del Fuego|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

##### **<RemitoImporteType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0148-02.png)


|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por ARCA<br>para identificar el remito<br>generado|N|long|
|tipoComprobante|Para remito cárnico siempre<br>será 995|S|Short|
|tipoMovimiento|Indica el movimiento que se<br>desea realizar.|S|TipoMovimientoSimpleType|
|categoríaEmisor|Tipo de categoría a la que<br>pertenece el Emisor|N|Short|
|puntoEmision|Numero del punto de<br>emisión|N|PuntoEmisionSimpleType|
|cuitTitularMercaderia|Cuit del dueño de la<br>mercadería|N|CuitSimpleType|
|cuitDepositario|Cuit del depositario de la<br>mercadería, para el caso de<br>que el envío se realice desde<br>un depósito que no<br>pertenece al emisor del<br>remito.|N|CuitSimpleType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|tipoReceptor|Indica si el traslado es a otro<br>domicilio del Emisor, o a un<br>Receptor del mercado<br>interno.|N|TipoReceptorSimpleType|
|---|---|---|---|
|categoríaReceptor|Tipo de categoría a la que<br>pertenece el Emisor|N|Short|
|cuitReceptor|Cuit del destinatario del<br>remito. Será obligatorio<br>excepto que el<br>tipoMovimiento sea “RP -<br>Reparto”|N|CuitSimpleType|
|codDomOrigen|Indica el código del domicilio<br>desde donde se traslada la<br>mercadería (Nro. de Orden del<br>Sistema Registral). Es<br>obligatorio indicarlo al generar<br>un remito con domicilio de<br>origen de un Depositario. Si se<br>informa en 0 (cero) se tomará<br>el domicilio fiscal del<br>Depositario, de lo contrario<br>será el nro. de orden del<br>domicilio comercial.<br>Si la mercadería se traslada<br>desde el domicilio propio del<br>Emisor no es necesario<br>informarlo ya que se toma el<br>domicilio asociado al Punto de<br>Emisión. Para obtener código<br>domicilio Depositario utilizar<br>consultarCodigosDomicilio<br>con Cuit correspondiente.|N|long|
|codDomDestino|Código del domicilio del<br>receptor (Nro. de Orden del<br>Sistema Registral). Será<br>obligatorio excepto que el<br>tipoMovimiento sea “Reparto”<br>o “Retiro en Planta”. Para otro<br>tipo de movimiento, si se<br>informa en 0 (cero) se tomará<br>el domicilio fiscal del receptor,<br>de lo contrario será el nro. de<br>orden del domicilio comercial.<br>El código se obtiene a través<br>de consultarCodigosDomicilio<br>con Cuit correspondiente.|N|long|
|viaje|Información agrupada de los<br>datos del viaje.|N|ViajeType|
|arrayMercaderias|Detalle de los ítems de<br>mercadería que conforman<br>el remito|S|ArrayMercaderiasType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|estado|Estado en que se encuentra el<br>remito|N|EstadoRemitoSimpleType|
|---|---|---|---|
|datosEmision|Información generada<br>cuando el remito se<br>encuentra emitido|N|DatosEmisionType|
|codRemRedestinar|Código del remito que se<br>“redestina” con la<br>generación de este remito|N|long|
|arrayContingencias|Contingencias del remito|N|ArrayContingenciasType|
|importeCot|Informa el importe cot para<br>ARBA|N|ImporteCotType|



##### **<ConsultarRemitosReturnType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0150-03.png)


|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayRemitos|Arreglo con los remitos<br>que coinciden con los<br>parámetros de la<br>búsqueda|N|ArrayRemitosConsultaType|
|nroPagina|Numero de página<br>devuelta|N|short|
|hayMas|Indica si existen más<br>resultados posteriores<br>a los devueltos en esta<br>página|N|SiNoSimpleType|
|arrayErrores|dieron origen al<br>rechazo.<br>Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar, datos<br>que no corresponden al<br>tipo de dato del elemento,<br>etc), en este array se<br>detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

##### **ArrayRemitosConsultaType** es un array de elementos remitosConsulta del tipo **<u>RemitoConsultaType</u>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0151-02.png)


##### **<RemitoConsultaType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0151-04.png)


|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|cuitEmisor|CUIT del Emisor del remito|S|CuitSimpleType|
|codRemito|Codigo ARCA del remito que se<br>quiere<br>consultar|S|long|
|puntoEmision|Nro. del punto de emisión del remito|S|PuntoEmisionSimpleType|
|tipoComprobante|Codigo del tipos de comprobante<br>para<br>remito<br>cárnico<br>(995)|S|short|
|nroRemito|Numero otorgado por ARCA en la<br>emisión del remito|N|NumeroRemitoSimpleType|
|idReq|Número del cliente que identifica el<br>remito a consultar.|N|IdReqSimpleType|
|estadoActual|Estado actual del remito|S|EstadoRemitoSimpleType|
|fechaOper|Fecha de realización de la<br>operación por la cual se consultó<br>(según el rol del usuario<br>consultante).<br>Puede ser la emisión, la<br>autorización o la recepción|N|date|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

##### **ArrayInfoEstadosRemitoType** es un array de elementos estados del tipo **InfoEstadoRemitoType** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0152-02.png)


##### **InfoEstadoRemitoType.** 

|Campo / Grupo|Descripción|Obligatorio|Tipo|
|---|---|---|---|
|Estado|Estado de un remito|S|EstadoRemitoSimpleType|
|Fecha|Fecha a partir de la cual se<br>encontraba en ese estado|S|date|
|cuitUsuario|CUIT que operó el remito y<br>originó el cambio de estado|S|CuitSimpleType|
|cuitDesc|Descripción corta del usuario que<br>originó el cambio de estado|S|Texto250SimpleType|



##### **<ArrayMercaderiasType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0152-06.png)


###### **<MercaderiaType>** 

|**Campo/Grupo**|**Descripción**|**Oblig.**|**Tipo**|
|---|---|---|---|
|orden|Nro. de orden que identifica el<br>item en el remito|S|OrdenSimpleType|
|codTipoProd|Codigo de la mercadería.|S|string|
|tropa|informar<br>Nro. de tropa al que pertenece el<br>ítem, si corresponde|N|TropaSimpleType|
|kilos|Cantidad total de kilos del ítem|S|CantidadSimpleType|
|unidades|Cantidad total de unidades del<br>ítem|S|CantidadSimpleType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|kilosRec|Cantidad total de kilos del ítem<br>aceptada por el receptor. Este<br>elemento va a informarse como<br>resultado de una<br>consulta de remito, si el mismo ya<br>fue<br>recibido.|N|CantidadSimpleType|
|---|---|---|---|
|UnidadesRec|Cantidad total de unidades del<br>ítem aceptada por el receptor.<br>Este elemento va a informarse<br>como resultado de una consulta<br>de remito, si el mismo<br>ya fue recibido.|N|CantidadSimpleType|



##### **<ViajeType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0153-03.png)


|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|cuitTransportista|Cuit de la Empresa<br>Transportista|S|CuitSimpleType|
|cuitConductor|Cuit/Cuil del conductor<br>del vehículo|N|CuitSimpleType|
|fechaInicioViaje|Fecha de inicio del viaje|S|date|
|distanciaKm|Distancia del viaje en<br>Kilometros|S|decimal|
|vehículo|Datos del vehiculo de<br>transporte.|S|VehiculoType|



##### **<VehiculoType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0153-06.png)


**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|domicioVehiculo|Chapa patente del<br>vehiculo|S|string|
|domicioAcoplado|Chapa patente del<br>acoplado del vehiculo,<br>si corresponde|N|string|



##### **<DatosEmisionType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0154-03.png)


|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|nroRemito|Número asignado al remito<br>correspondiente para el<br>punto de emisión.|S|NumeroRemitoSimpleType|
|codAutorizacion|Codigo de autorización<br>asignado al remito (CRE)|S|long|
|fechaEmision|Fecha en que se emitió el<br>remito|S|date|
|fechaVencimiento|Fecha de vencimiento del<br>remito|S|date|



##### **<ArrayContingenciasType>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0154-06.png)


**<contingencia>** es del tipo **<ContingenciaType>** 

**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0155-01.png)


Donde: 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|tipoContingencia|Tipo de contingencia reportada.<br>Para identificarlos ver<br>consultarTiposContingencias<br>.|S|short|
|observacion|Descripcion de la<br>contingencia ocurrida|N|Texto250SimpleType|



##### **<ImporteCotType>** 

Anexo 

## **_3.3 Aclaraciones y Definiciones_** 

- (1) No se especifica la longitud del atributo token y del atributo sign porque es variable y depende de la respuesta del WSAA. 

- (2) Formato para el tipo de dato date **es: AAAA-MM-DD, sin uso horario.** 

- (3) El separador de decimales es el punto “ **.** ” 

- (4) El método de redondeo a utilizar es Round Half Even. 

- (5) Error Absoluto y Error Relativo 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_5.pdf-0155-12.png)


Error Absoluto eabs: Es la diferencia entre el valor medido (calculado) y el valor real Error 

Relativo erel : Es el cociente entre el valor error absoluto y el valor real. 

En ambos casos se tomará el valor absoluto, es decir el signo resultante de la operación no se considerará. 

**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

## **_3.4 Abreviaturas_** 

- (1) WSDL: Web Services Description Language. 

- (2) WS: Web Services. 

- (3) WSREMCARNE: Web Service para pera remitos de Carne. 

