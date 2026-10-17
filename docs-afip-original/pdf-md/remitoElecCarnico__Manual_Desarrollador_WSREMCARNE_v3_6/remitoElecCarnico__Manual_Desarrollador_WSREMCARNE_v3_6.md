---
source_pdf: remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf
pages: 156
---

> **Fuente original:** [remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf](../../assets/pdf/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.

**_ObjetivoObjetivoObjetivo_** 

**REMITO ELECTRONICO CARNICO** 

**WEB SERVICE RemCarneService** 

**Remito de Carnes y subproductos derivados de la faena de bovinos y porcinos** 

**Manual para el Desarrollador** 

**Versión 3.6** 

**_ObjetivoObjetivoObjetivo_** 

## **Historial de modificaciones** 

|**Ver**|**Fecha**|**Edición**|**Descripción**|
|---|---|---|---|
|2.0|28-11-2018|SDG SIT/DIF|Versión inicial del documento|
|3.0|15-02-2019|SDG SIT/DIF|Se establecen distintos tipos de movimiento de<br>mercadería, y por ello se modifica la estructura de<br>RemitoType. Se agrega el elemento tipoMovimiento y<br>se modifica la obligatoriedad del resto de los datos<br>Se elimina el elemento caracterReceptor y se agrega<br>la categoriaReceptor<br>Se modifican nombres de elementos para aportar<br>claridad en la operatoria:<br>datosAutorizaciondatosEmision<br>codRemRedestinarcodRemRedestinado<br>idClienteidReq<br>Se agregan request de ejemplos para generarRemito<br>Se detallan validaciones efectuadas sobre los<br>elementos del remito, de acuerdo al tipo de<br>movimiento que se indique al generarRemito<br>Se agregan métodos de consulta de remitos<br>Se establece un nuevo detalle de ítems para el<br>remito, y por ello se modifica la estructura de<br>MercaderiaType. Se elimina la unidadMedida, y la<br>cantidad se abre en cantidad de kilos y unidades.|



**_ObjetivoObjetivoObjetivo_** 

|3.1|30-04-2019|SDG SIT/DIF|Se habilita el domicilio fiscal como domicilio de<br>destino de la mercadería, y como domicilio de origen<br>solamente en caso de enviarse desde un depositario.<br>El domicilio fiscal será identificado con código “0”<br>(cero)<br>Para indicar que se utiliza el domicilio fiscal en la<br>generación de un remito, el elemento que indica el<br>código de domicilio se debe informar con el valor “0”<br>(cero), si se envía otro valor en dicho elemento el<br>mismo debe corresponder a un domicilio comercial.<br>Si se remite desde el domicilio del emisor, es decir<br>sin utilizar un depositario, el domicilio de<br>origen es el asociado al punto de emisión y<br>debe ser un domicilio comercial.<br>Esta modificación afecta las validaciones y valores<br>enviados/devueltos en:<br>Método generarRemito<br>-<br>elemento codDomOrigen (se informa<br>obligatoriamente al  indicar cuitDepositario)<br>-<br>elemento codDomDestino<br>Método consultarRemito<br>-<br>elemento codDomOrigen<br>-<br>elemento codDomDestino<br>Método consultarCodigosDomicilio<br>-<br>elemento código|
|---|---|---|---|
|3.3|18-07-2019|SDG SIT/DIF|-Se agregaron las tablas definitorias de número de tropa,<br>kilos y unidades para generación de remito<br>-Semodificala tabla13 de porcinos|
|3.4|24-09-2019|SDG SIT/DIF|-Se agregan los metodos de generarRemitoImporte,<br>generarRemitoNoCategImporte y consultarRemitoImporte|
|3.5|29-04-2022|SDG SIT/DIF|-Se agrega el método consultarReceptoresValidos|
|3.6|15-03-2022|SDG SIT/DIF|-Se agrega validación al método de emitir cuando no<br>completa los datos del vehículo indicando modificaciones en<br>el viaje|



**_ObjetivoObjetivoObjetivo_** 

## **Contenido** 

# **Y** 

|1.1 Objetivo ............................................................................................................................................. 6|
|---|
|1.1.1 Funcionalidad ........................................................................................................................... 6|
|1.2 Estructura general del mensaje de Respuesta (response) .............................................................. 8|
|1.3 Tratamiento de errores ..................................................................................................................... 9<br>|
|1.3.1 Tratamiento de errores excepcionales ..................................................................................... 9|
|1.3.2 Tratamiento de errores en el WS por validaciones de formato ............................................... 9|
|1.3.3 Tratamiento de errores por validaciones del negocio. ........................................................... 12|
|1.3.4 Tratamiento de observaciones validaciones del negocio. ..................................................... 13|
|1.4 Tratamiento de eventos .................................................................................................................. 14|
|1.5 Operatoria ....................................................................................................................................... 15|
|1.6 Manejo transaccional ...................................................................................................................... 17|
|2 Web Services de Negocio ...................................................................................................................... 18|
|2.1 Direcciones URL ............................................................................................................................. 18|
|2.2 Sitio de consulta y canal de atención ............................................................................................. 18|
|2.3 Validaciones sobre la Entidad informante ...................................................................................... 18|
|2.4 Autenticación ................................................................................................................................... 18|
|2.5 Operaciones .................................................................................................................................... 19|
|2.5.1 Operaciones a realizar según la RG de aplicación. ............................................................... 20|
|2.5.2 Generar Remito ...................................................................................................................... 21|
|2.5.2.1 Mensaje de Solicitud ...................................................................................................... 21|
|2.5.2.2 Mensaje de Respuesta .................................................................................................. 24|
|2.5.2.3 Ejemplos Generar Remito ............................................................................................. 26|
|2.5.2.4 Validaciones ................................................................................................................... 34|
|2.5.3 Generar Remito Importe ........................................................................................................ 45|
|2.5.3.1 Mensaje de Solicitud ...................................................................................................... 45|
|2.5.3.2 Mensaje de Respuesta .................................................................................................. 48|
|2.5.3.3 Validaciones ................................................................................................................... 50|
|2.5.4 Autorizar Remito .................................................................................................................... 51|
|2.5.4.1 Mensaje de Solicitud ...................................................................................................... 52|
|2.5.4.2 Mensaje de Respuesta .................................................................................................. 53|
|2.5.4.3 Ejemplo Autorizar Remito .............................................................................................. 55|
|2.5.4.4 Validaciones ................................................................................................................... 56|
|2.5.5 Anular Remito ........................................................................................................................ 56|



**_ObjetivoObjetivoObjetivo_** 

|2.5.5.1 Mensaje de Solicitud ...................................................................................................... 56<br>|
|---|
|2.5.5.2 Mensaje de Respuesta .................................................................................................. 57<br>2.5.6 Emitir Remitos ........................................................................................................................ 60|
|2.5.6.1 Mensaje de Solicitud ...................................................................................................... 60<br>|
|2.5.6.2 Mensaje de Respuesta .................................................................................................. 61|
|2.5.6.3 Validaciones ................................................................................................................... 62|
|2.5.7 Registrar Recepción............................................................................................................... 63|
|2.5.7.1 Mensaje de Solicitud ...................................................................................................... 63<br>|
|2.5.7.2 Mensaje de Respuesta .................................................................................................. 65<br>|
|2.5.8 Modificar Viaje ........................................................................................................................ 68|
|2.5.8.1 Mensaje de Solicitud ...................................................................................................... 68|
|2.5.8.2 Mensaje de Respuesta .................................................................................................. 69<br>|
|2.5.9 Informar Contingencia ............................................................................................................ 72|
|2.5.9.1 Mensaje de Solicitud ...................................................................................................... 72|
|<br>2.5.9.2 Mensaje de Respuesta .................................................................................................. 73<br>|
|2.5.10 Consultar Último Remito Emitido ......................................................................................... 76|
|2.5.10.1 Mensaje de Solicitud .................................................................................................... 76|
|2.5.10.2 Mensaje de Respuesta ................................................................................................ 77|
|2.5.11 Consultar Remito ................................................................................................................. 78|
|2.5.11.1 Mensaje de Solicitud .................................................................................................... 78<br>|
|2.5.11.2 Mensaje de Respuesta ................................................................................................ 79|
|2.5.12 Consultar Remitos Emisor ................................................................................................... 80|
|2.5.12.1 Mensaje de Solicitud .................................................................................................... 80<br>|
|2.5.12.2 Mensaje de Respuesta ................................................................................................ 81|
|<br>2.5.13 Consultar Remitos Autorizador ............................................................................................ 82|
|2.5.13.1 Mensaje de Solicitud .................................................................................................... 82|
|2.5.13.2 Mensaje de Respuesta ................................................................................................ 84|
|2.5.14 Consultar Remitos Receptor ................................................................................................ 85|
|2.5.14.1 Mensaje de Solicitud .................................................................................................... 85|
|2.5.14.2 Mensaje de Respuesta ................................................................................................ 87|
|2.5.15 Consultar Estados de un Remito ......................................................................................... 87|
|2.5.15.1 Mensaje de Solicitud .................................................................................................... 87|
|2.5.15.2 Mensaje de Respuesta ................................................................................................ 88|
|2.5.16 Consultar Códigos Domicilio ................................................................................................ 90|
|2.5.16.1 Mensaje de Solicitud .................................................................................................... 90<br>|
|2.5.16.2 Mensaje de Respuesta ................................................................................................ 91|
|<br>2.5.17 Consultar Puntos de Emisión ............................................................................................... 93|
|2.5.17.1 Mensaje de Solicitud .................................................................................................... 93<br>|
|2.5.17.2 Mensaje de Respuesta ................................................................................................ 94|
|<br>2.5.18 Consultar Tipos Comprobante ............................................................................................. 95|
|2.5.18.1 Mensaje de Solicitud .................................................................................................... 95<br>|
|1.1.1.1 Mensaje de Respuesta .................................................................................................. 96|
|<br>2.5.19 Consultar Tipos Contingencia .............................................................................................. 98|
|2.5.19.1 Mensaje de Solicitud .................................................................................................... 98|
|1.1.1.2 Mensaje de Respuesta .................................................................................................. 98|
|2.5.20 Consultar Tipos Categoría Emisor ..................................................................................... 101|
|2.5.20.1 Mensaje de Solicitud .................................................................................................. 101|
|1113 Mensaje de Respuesta  102|
|...    ................................................................................................<br>2.5.21 Consultar Tipos Categoría Receptor ................................................................................. 104|
|<br>2.5.21.1 Mensaje de Solicitud .................................................................................................. 104|
|1114 Mensaje de Respuesta  104|
|...    ................................................................................................<br>2.5.22 Consultar Tipos Estado ...................................................................................................... 106|
|<br>2.5.22.1 Mensaje de Solicitud .................................................................................................. 106|
|1115 Mensaje de Respuesta  106|
|...    ................................................................................................<br>2.5.23 Consultar Grupos Carne .................................................................................................... 109|
|<br>2.5.23.1 Mensaje de Solicitud .................................................................................................. 109|
|1.1.1.6 Mensaje de Respuesta ................................................................................................ 109<br>|
|2.5.24 Consultar Tipos Carne ....................................................................................................... 112|
|<br>2.5.24.1 Mensaje de Solicitud .................................................................................................. 112|



**_ObjetivoObjetivoObjetivo_** 

|1.1.1.7 Mensaje de Respuesta ................................................................................................ 113|
|---|
|2.5.25 Dummy ............................................................................................................................... 115<br>|
|2.5.25.1 Mensaje de Solicitud .................................................................................................. 115<br>|
|2.5.25.2 Mensaje de Respuesta .............................................................................................. 115|
|2.5.25.3 Ejemplo para “Dummy” .............................................................................................. 116|
|2.5.26 Generar Remito no Categorizado ...................................................................................... 117<br>|
|2.5.26.1 Mensaje de Solicitud .................................................................................................. 117|
|2.5.26.2 Mensaje de Respuesta .............................................................................................. 120|
|2.5.27 Generar Remito no Categorizado Importe ......................................................................... 122<br>|
|2.5.27.1 Mensaje de Solicitud .................................................................................................. 122|
|2.5.27.2 Mensaje de Respuesta .............................................................................................. 125|
|2.5.28 Consultar Remito Importe .................................................................................................. 126<br>|
|2.5.28.1 Mensaje de Solicitud .................................................................................................. 126<br>|
|2.5.28.2 Mensaje de Respuesta .............................................................................................. 127|
|2.5.29 Consultar Provincias .......................................................................................................... 129|
|2.5.29.1 Mensaje de Solicitud .................................................................................................. 129|
|Esquema .................................................................................................................................. 129|
|2.5.29.2 Mensaje de Respuesta .............................................................................................. 130|
|Esquema .................................................................................................................................. 130<br>|
|2.5.30 Consultar Receptores Válidos ........................................................................................... 131|
|2.5.30.1 Mensaje de Solicitud .................................................................................................. 131|
|2.5.30.2 Mensaje de Respuesta .............................................................................................. 132<br>|
|3 Definición de tipos de datos ................................................................................................................. 133|
|3.1 Simple Types ................................................................................................................................ 133|
|3.2 Complex Type ............................................................................................................................... 134|
|3.3 Aclaraciones y Definiciones .......................................................................................................... 154<br>|
|3.4 Abreviaturas .................................................................................................................................. 155|



## **_1.1 Objetivo_** 

Brindar la información necesaria para desarrollar un cliente del Web Service para Remitos de Carne. 

### **1.1.1 Funcionalidad** 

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

   - `o` Remito 

   - Remitos Emisor 

   - Remitos Autorizador 

   - Remitos Receptor 

   - Estados de un Remito 

**_ObjetivoObjetivoObjetivo_** 

   - Códigos de domicilio 

   - Puntos de emisión 

   - Tipos de comprobante 

   - `o` Tipos de estado 

   - Tipos de contingencia 

   - Tipos Categoría Emisor 

   - `o` Tipos Categoría Receptor `o` Grupos de Carne 

   - Tipos de Carne 

- dummy 

Este documento debe complementarse con el documento relativo al SERVICIO DE AUTENTICACION DE CONTRIBUYENTES DE AFIP y Resoluciones Generales que norman los proyectos pertinentes. 

**_Estructura general del mensaje de Respuesta (response)ObjetivoObjetivo_** 

## **_1.2 Estructura general del mensaje de Respuesta (response)_** 

Los mensajes de respuesta que se transmiten tienen implementado el subelemento opcional <Header>, que se contempla en la estructura SOAP. En este webservice se utiliza para brindar información contextual relacionada con el proceso del mensaje. El procesamiento de dicha información no es obligatoria en los respectivos clientes, pero contribuye con información contextual de procesamiento que es de utilidad ante posibles eventualidades. 

###### <u>Ejemplo de mensaje de respuesta en el ambiente de Testing</u> 

<?xml version='1.0' encoding='UTF-8'?> <S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> 

**<S:Header> <info xmlns="https://ar.gob.afip.** <u>wsremcarne/RemCarneService</u> **<u>/"></u> <ambiente>Testing - vii</ambiente> <fecha>2017-06-22T17:49:06.970-03:00</fecha> </info> </S:Header>** </S:Body> . . . </S:Body> </S:Envelope> 

<u>Ejemplo de mensaje de respuesta en el ambiente de Producción</u> 

<?xml version='1.0' encoding='UTF-8'?> <S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> **<S:Header> <info xmlns="https://ar.gob.afip.** <u>wsremcarne/RemCarneService</u> **<u>/"></u> <ambiente>Produccion - bus</ambiente> <fecha>2017-06-22T17:49:06.970-03:00</fecha> </info> </S:Header>** </S:Body> . . . </S:Body> </S:Envelope> 

**_Tratamiento de errores excepcionalesTratamiento de observaciones validaciones del negocio.Tratamiento de errores excepcionales_** 

## **_1.3 Tratamiento de errores_** 

En este WS existen tres tipos de errores que hacen que se genere un rechazo a los requerimientos del cliente, los mismos son: Errores Excepcionales, Errores de Formato y Errores de Negocio. 

### **1.3.1 Tratamiento de errores excepcionales** 

Los errores excepcionales serán del tipo descriptivo y tendrán el siguiente tratamiento: 

<S:Envelope xmlns:S= "http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:Fault xmlns:ns2="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ns3="http://www.w3.org/2003/05/soap-envelope"> <faultcode>ns3: Receiver</faultcode> <faultstring>[wscommon_007] La firma no corresponde al token enviado.</faultstring> </ns2:Fault> </S:Body> </S:Envelope> _(ejemplo)_ 

donde: 

**<mark><faultstring></mark>** <mark>es del tipo string</mark> 

Describe al error que se generó al procesar la solicitud. 

Los errores excepcionales incluyen también errores de estructura (ej: tags sin cerrar, con nombres incorrectos o en orden incorrecto) y de tipos de datos. 

### **1.3.2 Tratamiento de errores en el WS por validaciones de formato** 

El tratamiento de errores originados por validaciones de formato (definido en los diferentes tipos de datos), para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/ " xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService /"> <soapenv:Header/> <soapenv:Body> ….. <arrayErroresFormato> 

**_Tratamiento de errores en el WS por validaciones de formatoTratamiento de observaciones validaciones del negocio.Tratamiento de errores excepcionales_** 

<codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> ….. </soapenv:Envelope> 

Donde: 

**<mark><arrayErroresFormato></mark>** <mark>es del tipo ArrayCodigosDescripcionesStringType que es un array de</mark> **<mark><codigoDescripcionString></mark>** 

|**<codigoDescripcionString> **|
|---|
|**Campo**<br>**Descripción**|
|Código<br>Código de error|
|descripción<br>Descripción del error|



Cabe aclarar que, de no superar alguna de las validaciones de formato, el WS devolverá el arrayErroresFormato y no continuará con las validaciones de negocio, por lo cual no existirá el elemento arrayErrores.  Son excluyentes. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/ " xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService /"> <soapenv:Header/> <soapenv:Body> … <arrayErroresFormato> <codigoDescripcionString> <codigo> **cvc-datatype-valid.1.2.1** </codigo> <descripcion> **'?' no es un valor válido para un tipo de dato entero.** </descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo> **cvc-type.3.1.3** </codigo> <descripcion> **El valor '?' en el elemento ' cuitTitularMercaderia' no es válido.** </descripcion> </codigoDescripcionString> ... <arrayErroresFormato> … </soapenv:Envelope> 

**_Tratamiento de errores en el WS por validaciones de formatoTratamiento de observaciones validaciones del negocio.Tratamiento de errores excepcionales_** 

_(Ejemplo)_ 

**_Tratamiento de errores por validaciones del negocio.Tratamiento de observaciones validaciones del negocio.Tratamiento de errores excepcionales_** 

### **1.3.3 Tratamiento de errores por validaciones del negocio.** 

El tratamiento de errores originados por validaciones del negocio, para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelop e/" xmlns:ser=“ http://ar.gob.afip.wsremcarne/RemCarneService/”> <soapenv:Header/> <soapenv:Body> … <resultado> **string** </resultado> <errores> <codigoDescripcion> <codigo> **string** <codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </errores> … </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><errores></mark>** <mark>es del tipo ArrayCodigosDescripcionesType  que es un array de</mark> **<mark><codigoDescripcion></mark>** 

**<codigoDescripcion>** 

|**Campo**|**Descripción**|
|---|---|
|codigo|Código de error|
|descripcion|Descripción del error|



**_Tratamiento de observaciones validaciones del negocio.Tratamiento de observaciones validaciones del negocio.Tratamiento de errores excepcionales_** 

### **1.3.4 Tratamiento de observaciones validaciones del negocio.** 

Las observaciones tendrán lugar cuando alguna validación del negocio no sea superada y esta no implique el rechazo de la operación, es decir la misma será aprobada con observaciones. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelop e/" xmlns:ser=“ http://ar.gob.afip.wsremcarne/RemCarneService/”> <soapenv:Header/> <soapenv:Body> … <observaciones> <codigoDescripcion> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </observaciones> … </soapenv:Body> </soapenv:Envelope> 

donde: 

**<mark><observaciones</mark>** <mark>> es del tipo ArrayCodigosDescripcionesType  que es un array de</mark> **<mark><codigoDescripcion></mark>** 

|**<c**|**odigoDescripcion>**|
|---|---|
|**Campo**|**Descripción**|
|codigo|Código de observación|
|descripcion|Descripción de la observación|



**_Tratamiento de eventosManejo transaccionalManejo transaccional_** 

## **_1.4 Tratamiento de eventos_** 

Los eventos programados se informarán en respuesta a los diferentes métodos disponibles en el presente WS y tendrán el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“ http://ar.gob.afip.wsremcarne/RemCarneService/”> <soapenv:Header/> <soapenv:Body> … <evento> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </evento> … </soapenv:Body> </soapenv:Envelope> 

donde: 

**<mark><eventos</mark>** <mark>> es del tipo CodigoDescripcionType</mark> 

|**Campo**|**Descripción**|
|---|---|
|codigo|Código de evento. Único para<br>un evento dado.|
|descripcion|Detalle del mensaje que se<br>transmite|



**_OperatoriaManejo transaccionalManejo transaccional_** 

## **_1.5 Operatoria_** 

El Web Service para Remitos Electrónicos de Carne permite administrar los comprobantes para el traslado automotor de carnes y subproductos derivados de la faena de bovinos y porcinos. 

Para poder generar remitos electrónicos se deberán declarar previamente los puntos de emisión correspondientes, a través del servicio denominado “Administración de Puntos de Venta y Domicilios”, en la opción “ABM Puntos de Venta/Emisión”. Los nuevos puntos de emisión se deberán dar de alta para el sistema “Remito Electrónico Web Services” y elegir un domicilio de entre los domicilios comerciales declarados en el “Sistema Registral”. 

Los depósitos a utilizar en la operatoria serán aquellos domicilios que se encuentren previamente declarados en el Sistema Registral como domicilio de tipo comercial. 

Los perfiles que intervienen en el Remito Electrónico Cárnico son: 

- Emisor: Es quien confecciona y emite un remito. Es propietario (Titular) de la mercadería que se va a remitir (desde un depósito propio o de un tercero); ó bien es quien posee en un depósito propio la mercadería de un tercero que se va a trasladar. 

- Titular: Es el propietario de la mercadería que se va a transportar. Puede ser que el emisor del remito sea también el titular de la mercadería. Solamente cuando el emisor no sea el titular, este último debe acceder al sistema para autorizar el remito que se va a emitir. 

- Depositario: Es quien posee en depósito la mercadería que se va a remitir, pero no confecciona el remito, solamente autoriza el remito que un Emisor Titular confeccionó. Este rol va a existir cuando el Emisor Titular de la mercadería va a remitirla desde el depósito de un tercero (que es el Depositario). 

- Receptor: Es el destinatario de la mercadería. Una vez emitido el remito, debe Registrar la recepción de la mercadería indicando la Aceptación Total, Parcial o el Rechazo de la mercadería del remito recibido. 

Se establecen distintos tipos de movimiento de mercadería: 

|Envío Común :|para el traslado de mercadería a un receptor determinado.|
|---|---|
|Reparto:|para el traslado de mercadería cuando no se posee un Receptor<br>definido previamente. Este movimiento deberá completarse generando<br>los movimientos de Redestino necesarios a fin de especificar el destino<br>de la mercadería incluída en este remito de Reparto.|
|Retiro en Planta:|para el traslado de mercadería que el Receptor retira en el domicilio<br>del Emisor.|
|Redestino:|movimiento que permite especificar el destino de la mercadería que<br>haya sido rechazada por el receptor (en caso de que la misma no haya<br>vuelto al emisor), y el destino de la mercadería incluída en un remito<br>de Reparto. Es decir, que los redestinos estarán relacionados a<br>remitos rechazados, aceptados parcialmente o remitos de reparto.|



**_Manejo transaccionalManejo transaccionalManejo transaccional_** 

## **_1.6 Manejo transaccional_** 

Si no se obtiene respuesta luego de la invocación de un método, puede haber ocurrido un error de comunicación (corte de conexión, timeout, etc.) De ser así puede ocurrir que el request no llegue a los servidores de AFIP o que llegue y se emita una respuesta pero la misma no llegue al cliente. 

Si se invoca a un método para solicitar la Generación de un Remito y no se obtiene respuesta, puede volver a enviar el mismo remito con el mismo <idReq> o puede utilizar los métodos de consulta de Remito para verificar si se ha Generado/Emitido. Si se invocan otros métodos que implican cambios de datos en el remito y no se obtiene respuesta, deberá utilizarse los métodos de consultas previstos 

**_Tratamiento de observaciones validaciones del negocio.Consultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

# **2 Web Services de Negocio** 

## **2.1 Direcciones URL** 

Este servicio se llama en Testing desde: <u>https://fwshomo.afip.gov.ar/wsremcarne/RemCarneService</u> 

_Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web._ 

Para visualizar el WSDL en Testing: <u>https://fwshomo.afip.gov.ar/wsremcarne/RemCarneService?wsdl</u> 

Este servicio se llama en Producción desde: <u>https://serviciosjava.afip.gob.ar/wsremcarne/RemCarneService</u> 

_Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web._ 

Para visualizar el WSDL en Producción: <u>https://serviciosjava.afip.gob.ar/wsremcarne/RemCarneService?wsdl</u> 

## **2.2 Sitio de consulta y canal de atención** 

Para consultas acerca de la arquitectura de Web Services, autenticación y autorización dirigirse a <u>http://www.afip.gob.ar/ws/.</u> 

Las consultas sobre aspectos técnicos del WS deberán ser remitidas a la cuenta sri@afip.gob.ar. Para su mejor tratamiento, se solicita detallar en el asunto la denominación del WS y ambiente de que se trate (Producción y Homologación), como así también adjuntar _request_ y _response_ . Para consultas propias del negocio o normativas, contactarse mediante el sitio <u>https://serviciosweb.afip.gob.ar/consultas</u> 

## **_2.3_ Validaciones sobre la Entidad informante** 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
||100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|CUIT|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
||102|No debe registrar inconvenientes<br>con su domicilio fiscal|Rechaza|



## **2.4 Autenticación** 

**_Tratamiento de observaciones validaciones del negocio.Consultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

Para utilizar cualquiera de los métodos disponibles en el presente WS se deberá remitir la información obtenida del WS de Autenticación y Autorización (WSAA) resultante del proceso de autenticación, mediante el siguiente esquema: 

`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“ http://ar.gob.afip.wsremcarne/RemCarneService/”> <soapenv:Header/> <soapenv:Body> <...Request> <authRequest> <token>` **string** `</token> <sign>` **string** `</sign> <cuitRepresentada>` **long** `</cuitRepresentada> </authRequest> . . . . </...Request> </soapenv:Body> </soapenv:Envelope>` 

Donde: 

**<mark><authRequest</mark>** <mark>> es del tipo</mark> **<mark>AuthRequestType.</mark>** <mark>Contiene la información referente a la autenticación</mark> 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT de la Contribuyente<br>representada o emisora|S|long|11|



Se validará en todos los casos que la CUIT solicitante se encuentre entre sus representados. El Token y el Sign remitidos deberán ser válidos y no estar vencidos. 

De no superarse algunas de las situaciones descriptas anteriormente retornará un error del <u>tipo excepcional.</u> 

Recordar que para poder consumir el WSAA es necesario obtener un certificado digital desde clave fiscal, y asociarlo al ws “Web Service de Carne”. 

Al momento de solicitar un Ticket de Acceso por medio del WSAA tener en cuenta que debe enviar el tag service con el valor "wsremcarne". 

Para más información deberá redirigirse a los manuales www.afip.gob.ar/ws. 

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

- Supera todas las validaciones, se genera el remito según los datos informados. Si el Emisor no es el Titular de la Mercadería el remito quedará Pendiente de Autorizar por el Titular. Si el Emisor es el Titular y la mercadería se remite desde un depósito de un tercero el remito quedará Pendiente de Autorizar por el Depositario. Si el Emisor es Titular de la Mercadería y se remite desde un depósito propio el remito será Emitido. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la generación. 

#### **2.5.2.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0020-08.png)


**_Generar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0021-01.png)


Donde: 

**<mark><generarRemitoRequest></mark>** <mark>es del tipo</mark> **<mark><GenerarRemitoRequestType>.</mark>** <mark>Contiene la información de autenticación y datos para la generación del Remito</mark> **<mark>.</mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|authRequest|Contiene información referida<br>a la autenticación|S|AuthRequestType|--|
|idReq|Número que utiliza el cliente<br>para identificar de manera<br>única el pedido de generación<br>del remito, el mismo debe ser<br>único por Punto de Emisión.<br>Su principal uso es evitar la<br>generación repetida ante un<br>envío por error del mismo<br>comprobante.|S|IdReqSimpleType|--|
|remito|Contiene los datos necesarios<br>para iniciar la generación del<br>Remito|S|RemitoType|--|



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

###### **Request Completo** 

|<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>""|
|---|
|xmlns:rem=http://ar.gob.afip.wsremcarne/RemCarneService/><br><soapenv:Header/>|
|<soapenv:Body>|
|<rem:generarRemitoRequest><br><authRequest><br><token>?</token><br><sign>?</sign><br><cuitRepresentada>?</cuitRepresentada><br></authRequest><br><idReq>?</idReq><br>|
|<remito>|
|<!--Optional:--><br><codRemito>?</codRemito><br><tipoComprobante>?</tipoComprobante><br><tipoMovimiento>?</tipoMovimiento><br><categoriaEmisor>?</categoriaEmisor><br><puntoEmision>?</puntoEmision><br><cuitTitularMercaderia>?</cuitTitularMercaderia><br><!--Optional:-->|
|<cuitDepositario>?</cuitDepositario><br><!--Optional:-->|
|<tipoReceptor>?</tipoReceptor><br><!--Optional:-->|
|<br><categoriaReceptor>?</categoriaReceptor><br><!--Optional:-->|
|<cuitReceptor>?</cuitReceptor><br><!--Optional:--><br>|
|<codDomOrigen>?</codDomOrigen><br><!--Optional:-->|
|<codDomDestino>?</codDomDestino>|
|<viaje><br>|
|<cuitTransportista>?</cuitTransportista><br><!--Optional:-->|
|<cuitConductor>?</cuitConductor><br><fechaInicioViaje>?</fechaInicioViaje><br><distanciaKm>?</distanciaKm><br>|
|<vehiculo>|
|<dominioVehiculo>?</dominioVehiculo><br><!--Optional:--><br><dominioAcoplado>?</dominioAcoplado><br>|
|</vehiculo><br>|
|</viaje>|
|<br><arrayMercaderias>|
|<!--1 or more repetitions:-->|
|<mercaderia><br>|
|<orden>?</orden><br><codTipoProd>?</codTipoProd><br><!--Optional:--><br><tropa>?</tropa><br><!--Optional:--><br><kilos>?</kilos>|
|<!--Optional:-->|
|<unidades>?</unidades>|
|<!--Optional:--><br><kilosRec>?</kilosRec>|



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|<!--Optional:--><br><unidadesRec>?</unidadesRec><br></mercaderia><br></arrayMercaderias><br><!--Optional:--><br><estado>?</estado><br><!--Optional:--><br><datosEmision>|
|---|
|<nroRemito>?</nroRemito><br><codAutorizacion>?</codAutorizacion><br><fechaEmision>?</fechaEmision><br><fechaVencimiento>?</fechaVencimiento><br></datosEmision><br><!--Optional:--><br><codRemRedestinado>?</codRemRedestinado><br><!--Optional:--><br>|
|<arrayContingencias><br><!--1 or more repetitions:--><br><contingencia><br><tipoContingencia>?</tipoContingencia><br><!--Optional:--><br><observacion>?</observacion><br></contingencia><br></arrayContingencias><br></remito><br></rem:generarRemitoRequest><br></soapenv:Body>|
|</soapenv:Envelope>|



#### **2.5.2.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0023-04.png)


**_Generar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0024-01.png)


Donde: 

**<mark><generarRemitoResponse></mark>** <mark>es del tipo</mark> **<mark><GenerarRemitoResponseType></mark>** <mark>que contiene el elemento generarRemitoReturn del tipo</mark> **<mark>RemitoReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|generarRemitoReturn|Resultado de la<br>solicitud|S|RemitoReturnType|--|



###### **Response Completo** 

|<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"><br><soapenv:Header/><br><soapenv:Body><br><rem:generarRemitoResponse><br><generarRemitoReturn><br><!--Optional:--><br><codRemito>?</codRemito><br><!--Optional:--><br><tipoComprobante>?</tipoComprobante><br><!--Optional:--><br><puntoEmision>?</puntoEmision><br><!--Optional:--><br><datosEmision><br><nroRemito>?</nroRemito><br><codAutorizacion>?</codAutorizacion><br><fechaEmision>?</fechaEmision><br><fechaVencimiento>?</fechaVencimiento><br></datosEmision><br><!--Optional:--><br><estado>?</estado><br><!--Optional:--><br><qr>?</qr><br><resultado>?</resultado><br><!--Optional:--><br><evento><br><codigo>?</codigo><br><descripcion>?</descripcion><br></evento><br><!--Optional:-->|
|---|
|<arrayObservaciones>|



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

<!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayObservaciones> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </generarRemitoReturn> </rem:generarRemitoResponse> </soapenv:Body> </soapenv:Envelope> 

#### **2.5.2.3 Ejemplos Generar Remito** 

- **a. Remito de ENVÍO COMUN, con Emisor que es Titular de la mercadería y realiza el traslado desde el domicilio del punto de emisión (No utiliza un Depositario)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>410</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>ENV</tipoMovimiento> <categoriaEmisor>1</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>11111111111</cuitTitularMercaderia> 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

###### **_validaciones del negocio._** 

<tipoReceptor>MI</tipoReceptor> <categoriaReceptor>3</categoriaReceptor> <cuitReceptor>22222222222</cuitReceptor> <codDomDestino>3</codDomDestino> <viaje> <cuitTransportista>33333333333</cuitTransportista> <cuitConductor>44444444444</cuitConductor> <fechaInicioViaje>2019-02-14</fechaInicioViaje> <distanciaKm>670</distanciaKm> <vehiculo> <dominioVehiculo>ARF458</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> <mercaderia> <orden>2</orden> <codTipoProd>6.9</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>0 </unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

###### **b. Remito de ENVÍO COMUN, con Emisor que es Titular de la mercadería y realiza el traslado desde el domicilio de un tercero (utiliza un Depositario)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>410</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>ENV</tipoMovimiento> <categoriaEmisor>1</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>11111111111</cuitTitularMercaderia> <cuitDepositario>55555555555</cuitDepositario> 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

###### **_validaciones del negocio._** 

<tipoReceptor>MI</tipoReceptor> <categoriaReceptor>3</categoriaReceptor> <cuitReceptor>22222222222</cuitReceptor> <codDomDestino>3</codDomDestino> <viaje> <cuitTransportista>33333333333</cuitTransportista> <cuitConductor>44444444444</cuitConductor> <fechaInicioViaje>2019-02-14</fechaInicioViaje> <distanciaKm>670</distanciaKm> <vehiculo> <dominioVehiculo>ARF458</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> <mercaderia> <orden>2</orden> <codTipoProd>6.9</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>0 </unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

###### **c. Remito de ENVÍO COMUN, con Emisor que NO es Titular de la mercadería** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>410</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>ENV</tipoMovimiento> <categoriaEmisor>1</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>55555555555</cuitTitularMercaderia> <tipoReceptor>MI</tipoReceptor> <categoriaReceptor>3</categoriaReceptor> 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

###### **_validaciones del negocio._** 

<cuitReceptor>22222222222</cuitReceptor> <codDomDestino>3</codDomDestino> <viaje> <cuitTransportista>33333333333</cuitTransportista> <cuitConductor>44444444444</cuitConductor> <fechaInicioViaje>2019-02-14</fechaInicioViaje> <distanciaKm>670</distanciaKm> <vehiculo> <dominioVehiculo>ARF458</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> <mercaderia> <orden>2</orden> <codTipoProd>6.9</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>0 </unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

###### **d. Remito de REPARTO, con Emisor que es Titular de la mercadería y realiza el traslado desde el domicilio del punto de emisión (No utiliza un Depositario)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>413</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>REP</tipoMovimiento> <categoriaEmisor>2</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>11111111111</cuitTitularMercaderia> <viaje> <cuitTransportista>22222222222</cuitTransportista> <cuitConductor>33333333333</cuitConductor> 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

###### **_validaciones del negocio._** 

<fechaInicioViaje>2019-02-15</fechaInicioViaje> <distanciaKm>20</distanciaKm> <vehiculo> <dominioVehiculo>DOM333</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

###### **e. Remito de REPARTO, con Emisor que es Titular de la mercadería y realiza el traslado desde el domicilio de un tercero (utiliza un Depositario)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>413</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>REP</tipoMovimiento> <categoriaEmisor>2</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>11111111111</cuitTitularMercaderia> <cuitDepositario>55555555555</cuitDepositario> <viaje> <cuitTransportista>22222222222</cuitTransportista> <cuitConductor>33333333333</cuitConductor> <fechaInicioViaje>2019-02-15</fechaInicioViaje> <distanciaKm>20</distanciaKm> <vehiculo> <dominioVehiculo>DOM333</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

<unidades>4</unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

###### **f. Remito de REPARTO, con Emisor que NO es Titular de la mercadería** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>413</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>REP</tipoMovimiento> <categoriaEmisor>2</categoriaEmisor> <puntoEmision>9000</puntoEmision> <cuitTitularMercaderia>44444444444</cuitTitularMercaderia> <viaje> <cuitTransportista>22222222222</cuitTransportista> <cuitConductor>33333333333</cuitConductor> <fechaInicioViaje>2019-02-15</fechaInicioViaje> <distanciaKm>20</distanciaKm> <vehiculo> <dominioVehiculo>DOM333</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

- **g. Remito de RETIRO EN PLANTA, con Emisor que es Titular de la mercadería y se realiza la entrega en el domicilio del punto de emisión (NO utiliza un Depositario)** 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"><br>|
|---|
|<soapenv:Header/><br>|
|<soapenv:Body>|
|<rem:generarRemitoRequest><br>|
|<authRequest><br><token>T</token><br><sign>S</sign><br>|
|<cuitRepresentada>11111111111</cuitRepresentada>|
|</authRequest><br><idReq>414</idReq>|
|<remito>|
|<tipoComprobante>995</tipoComprobante><br><tipoMovimiento>PLA</tipoMovimiento><br><categoriaEmisor>2</categoriaEmisor><br><puntoEmision>9000</puntoEmision>|
|<cuitTitularMercaderia>11111111111</cuitTitularMercaderia><br><tipoReceptor>MI</tipoReceptor><br><categoriaReceptor>3</categoriaReceptor><br><cuitReceptor>22222222222</cuitReceptor>|
|<viaje>|
|<br><cuitTransportista>33333333333</cuitTransportista><br><cuitConductor>44444444444</cuitConductor><br><fechaInicioViaje>2019-02-15</fechaInicioViaje><br><distanciaKm>20</distanciaKm>|
|<vehiculo>|
|<dominioVehiculo>DOM333</dominioVehiculo><br></vehiculo>|
|</viaje>|
|<arrayMercaderias>|
|<mercaderia>|
|<orden>1</orden>|
|<codTipoProd>6.24</codTipoProd><br><tropa>121</tropa>|
|<kilos>50</kilos>|
|<unidades>4</unidades>|
|</mercaderia>|
|</arrayMercaderias>|
|</remito>|
|</rem:generarRemitoRequest><br>|
|</soapenv:Body>|
|</soapenv:Envelope>|



###### **h. Remito de RETIRO EN PLANTA, con Emisor que es Titular de la mercadería y se realiza la entrega en el domicilio de un tercero (utiliza un Depositario)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|<cuitRepresentada>11111111111</cuitRepresentada><br></authRequest><br><idReq>414</idReq><br><remito><br><tipoComprobante>995</tipoComprobante><br><tipoMovimiento>PLA</tipoMovimiento><br><categoriaEmisor>2</categoriaEmisor><br><puntoEmision>9000</puntoEmision><br><cuitTitularMercaderia>11111111111</cuitTitularMercaderia><br><cuitDepositario>55555555555</cuitDepositario><br><tipoReceptor>MI</tipoReceptor><br><categoriaReceptor>3</categoriaReceptor><br><cuitReceptor>22222222222</cuitReceptor><br><viaje><br><cuitTransportista>33333333333</cuitTransportista><br><cuitConductor>44444444444</cuitConductor><br><fechaInicioViaje>2019-02-15</fechaInicioViaje><br><distanciaKm>20</distanciaKm><br><vehiculo><br><dominioVehiculo>DOM333</dominioVehiculo><br></vehiculo><br></viaje>|
|---|
|<arrayMercaderias><br><mercaderia>|
|<orden>1</orden><br><codTipoProd>6.24</codTipoProd><br><tropa>121</tropa><br><kilos>50</kilos><br><unidades>4</unidades><br></mercaderia><br></arrayMercaderias><br></remito><br></rem:generarRemitoRequest><br></soapenv:Body>|
|</soapenv:Envelope>|



###### **i. Remito de RETIRO EN PLANTA, con Emisor que NO es Titular de la mercadería** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>414</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>PLA</tipoMovimiento> <categoriaEmisor>2</categoriaEmisor> <puntoEmision>9000</puntoEmision> 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

###### **_validaciones del negocio._** 

<cuitTitularMercaderia>55555555555</cuitTitularMercaderia> <tipoReceptor>MI</tipoReceptor> <categoriaReceptor>3</categoriaReceptor> <cuitReceptor>22222222222</cuitReceptor> <viaje> <cuitTransportista>33333333333</cuitTransportista> <cuitConductor>44444444444</cuitConductor> <fechaInicioViaje>2019-02-15</fechaInicioViaje> <distanciaKm>20</distanciaKm> <vehiculo> <dominioVehiculo>DOM333</dominioVehiculo> </vehiculo> </viaje> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>50</kilos> <unidades>4</unidades> </mercaderia> </arrayMercaderias> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

**j. Remito de REDESTINO, con Emisor que NO es Titular de la mercadería** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <idReq>414</idReq> <remito> <tipoComprobante>995</tipoComprobante> <tipoMovimiento>RED</tipoMovimiento> <tipoReceptor>MI</tipoReceptor> <categoriaReceptor>3</categoriaReceptor> <cuitReceptor>22222222222</cuitReceptor> <codDomDestino>3</codDomDestino> <arrayMercaderias> <mercaderia> <orden>1</orden> <codTipoProd>6.24</codTipoProd> <tropa>121</tropa> <kilos>25</kilos> <unidades>2</unidades> </mercaderia> 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

</arrayMercaderias> <codRemRedestinado>8500</codRemRedestinado> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

#### **2.5.2.4 Validaciones** 

|**Campo / concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|---|---|---|---|
|fechaInicioViaje|140|La fecha de inicio del viaje no<br>puede ser anterior a la fecha de<br>proceso|Rechaza|
|puntoEmision|1205|En un movimiento que no sea de<br>REDESTINO debe informar el<br>punto de emisión|Rechaza|
|fechaInicioViaje|1206|En un movimiento que no sea de<br>REDESTINO debe informar la<br>fecha de inicio de viaje|Rechaza|
|distanciaKm|1207|En un movimiento que no sea de<br>REDESTINO debe informar los km<br>de distancia|Rechaza|
|categoriaEmisor|1208|En un movimiento que no sea de<br>REDESTINO debe informar la<br>categoría del emisor|Rechaza|
|cuitRepresentada,<br>cuitTitularMercaderia,<br>cuitDepositario|1212|Si indica que el emisor no es el<br>titular de la mercadería no puede<br>generar un remito desde un<br>depositario|Rechaza|
|cuitRepresentada,<br>cuitDepositario|1213|La cuit del depositario no puede<br>ser igual a la del emisor|Rechaza|
|cuitDepositario,<br>codDomOrigen|1214|Si se remite desde un<br>depositario, tiene que indicar el<br>depósito de origen del mismo|Rechaza|
|cuitDepositario,<br>codDomOrigen|1215|Si no se remite desde un<br>depositario, no tiene que indicar<br>el depósito de origen del<br>traslado, ya que en ese caso<br>corresponde al domicilio del<br>punto de emisión|Rechaza|
|codRemRedestinado|1300|En un movimiento de REDESTINO<br>debe informar el código de remito<br>que está redestinando|Rechaza|



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|**Campo / concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|---|---|---|---|
|codDomDestino|1302|En un movimiento de ENVÍO<br>COMUN o REDESTINO debe<br>informar el depósito destino<br>|Rechaza|
|cuitReceptor|1303|En un movimiento de ENVÍO<br>COMUN o REDESTINO debe<br>informar la cuit del Receptor<br>|Rechaza|
|cuitReceptor,<br>tipoReceptor|1305|En un movimiento de ENVÍO<br>COMUN o REDESTINO para<br>mercado interno, debe informar<br>la categoría del Receptor|Rechaza|
|tipoReceptor|1310|tipoReceptor de Receptor debe<br>tener un valor válido|Rechaza|
|tipoReceptor|1311|En un movimiento de REPARTO<br>no se debe indicar el tipo de<br>Receptor|Rechaza|
|cuitReceptor|1312|No se debe informar la CUIT del<br>receptor|Rechaza|
|codDomDestino|1313|<br>No se debe informar el depósito<br>destino|Rechaza|
|tipoReceptor|1314|En un movimiento de REPARTO<br>no se debe indicar la categoría<br>del Receptor|Rechaza|
|cuitTransportista|1400|En un movimiento que no sea de<br>REDESTINO debe informar la cuit<br>del Transportista|Rechaza|
|dominioVehiculo|1401|En un movimiento que no sea de<br>REDESTINO debe informar el<br>dominio del vehiculo|Rechaza|
|codTipoProd|1502|Formato válido del código de la<br>mercadería|Rechaza|
|tropa|1504|Debe informar el nro. de tropa si<br>la mercadería corresponde a<br>algun dato de la tabla**TROPA**|Rechaza|
|kilos|1506|<br>Debe informar la cantidad de<br>kilos si la mercadería<br>corresponde a las tablas 1 a 6|Rechaza|
|unidades|1507|<br>Debe informar la cantidad de<br>kilos ó de unidades si la<br>mercadería pertenece a una tabla<br>mayor o igual a 7|Rechaza|



#### <u>CÓDIGO DE PRODUCTO CON NÚMERO DE TROPA OBLIGATORIO</u> 

1.1 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0036-01.png)


<!-- Start of picture text -->
2.10 2.11 2.12 2.13 2.14 2.15 2.16 2.17 2.18 2.19 2.20 2.21 2.22 2.23 2.25 2.26<br>3.8 3.10 3.11 3.12 3.13 3.14 3.15 3.16 3.17 3.18 3.19 3.20 3.21 3.22 3.23 3.24 3.25<br>4.1<br>5.21 5.22 5.23 5.30 5.31 5.32 5.33 5.34 5.35 5.36 5.37<br>6.25 6.43 6.44 6.45 6.46<br>13.18 13.30<br>Tabla 2<br>Tabla 3<br>Tabla 4<br>Tabla 5<br>Tabla 6<br>  Tabla  13<br><!-- End of picture text -->

##### TABLA 1 

BOVINA - MEDIA RES CON HUESO 

1.1 Media res con hueso 

||TABLA 2<br>BOVINA - CORTES DEL CUARTO DELANTERO CON HUESO|
|---|---|
|2.1|Asado a 10 costillas "plancha"(con hueso)|
|2.2|Asado a 10 costillas con vacíoymatambre(con hueso)|
|2.3|Asado a 13 costillas "plancha"(con hueso)|
|2.4|Asado con vacío(con hueso)|
|2.5|Asado exportación(con hueso)|
|2.6|Bife 10 costillas(con hueso)|
|2.7|Bife 10 costillas con lomo(con hueso)|
|2.8|Bife 4 costillas con lomo(con hueso)|
|2.9|Bife ancho 4 costillas(con hueso)|
|2.10|Corte "chuck and blade": cogote,aguja,carnaza, paletayasado 5 ó 6 costillas.(con hueso)|
|2.11|Corte "crops": cogote,aguja,bife ancho,carnaza depaletay parte del asado(con hueso)|
|2.12|Corte "pony": aguja,carnaza,depaletay parte del asado(con hueso)|
|2.13|Corte "ribs andponies": bife ancho,aguja,carnaza depaletay parte del asado(con hueso)|
|2.14|Cuarto delantero(con hueso)|
|2.15|Cuarto delantero 10 costillas(con hueso)|
|2.16|Cuarto delantero 3 costillas(con hueso)|
|2.17|Cuarto delantero 3 costillas con falda(con hueso)|
|2.18|Cuarto delantero 4 costillas(con hueso)|
|2.19|Cuarto delantero 5 costillas(con hueso)|
|2.20|Cuarto delantero 8 costillas(con hueso)|
|2.21|Cuarto delantero 9 costillas(con hueso)|



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

||TABLA 2<br>BOVINA - CORTES DEL CUARTO DELANTERO CON HUESO|
|---|---|
|2.22|Cuarto delantero con vacío(con hueso)|
|2.23|Cuarto delantero sin asado(con hueso)|
|2.24|Garrón/brazuelo(osobuco)|
|2.25|Pecho 3 costillas(con hueso)|
|2.26|Pecho de exportación(con hueso)|
|2.27|Otros cortes delanteros con hueso|



||TABLA 3<br>BOVINA - CORTES DEL CUARTO TRASERO CON HUESO|
|---|---|
|3.1|Asado con vacío(con hueso)|
|3.2|Bife ancho 4 costillas(con hueso)|
|3.3|Bife angosto con lomo a 4 costillas(con hueso)|
|3.4|Bife angostoyancho a 8 costillas con lomo(con hueso)|
|3.5|Bifes angostos con lomo(con hueso)|
|3.6|Bifes angostos con lomoycuadril(con hueso)|
|3.7|Bifes angostosyanchos(con hueso)|
|3.8|Cuarto trasero 3 costillas(con hueso)|
|3.9|Nalga de afuera,nalga de adentroytortuguita(con hueso)|
|3.10|Pierna(con hueso)|
|3.11|Pierna mocha(con hueso)|
|3.12|Pierna mocha/mocho(con hueso)|
|3.13|Pistola 3 costillas(con hueso)|
|3.14|Pistola 3 costillas singarrón(con hueso)|
|3.15|Pistola 4 costillas(con hueso)|
|3.16|Pistola 5 costillas(con hueso)|
|3.17|Pistola 5 costillas singarrón(con hueso)|
|3.18|Pistola 7 costillas(con hueso)|
|3.19|Pistola 7 costillas singarrón(con hueso)|
|3.20|Pistola 8 costillas(con hueso)|
|3.21|Pistola 10 costillas(con hueso)|
|3.22|Rueda(con hueso)|
|3.23|Rueda con cuadril/ pierna mocha(con hueso)|
|3.24|Rueda con cuadril singarrón/ pierna mocha singarrón(con hueso)|
|3.25 <br>3.26|Rueda singarrón(con hueso) <br>Otros cortes traseros con hueso|



##### TABLA 4 BOVINA - MEDIA RES SIN HUESO 

4.1 Media res sin hueso (manta) 

||TABLA 5<br>BOVINA - CORTES DEL CUARTO DELANTERO SIN HUESO|
|---|---|
|5.1|Aguja|
|5.2|Aguja con cogote|
|5.3|Aguja conpaleta|
|5.4|Asado con vacío(sin hueso)|
|5.5|Bife ancho con tapa 7 costillas(sin hueso)5|



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

||TABLA 5<br>BOVINA - CORTES DEL CUARTO DELANTERO SIN HUESO|
|---|---|
|5.6|Bife ancho sin tapa 4 costillas(sin hueso)|
|5.7|Bife ancho sin tapa 5 costillas(sin hueso)|
|5.8|Bife ancho sin tapa 6 costillas(sin hueso)|
|5.9|Bife ancho sin tapa 7 costillas(sin hueso)|
|5.10|Brazuelo|
|5.11<br>|Brazuelo al rojo<br>|
|5.12|Carnaza depaleta|
|5.13|Carnaza depaleta con marucha|
|5.14|Centro de asado|
|5.15|Centro de carnaza depaleta|
|5.16|Chingolo|
|5.17|Chingolo al rojo|
|5.18|Cogote<br>|
|5.19|Cogote,agujay paleta|
|5.20|Cortepony: aguja,carnaza,depaletay parte asado(sin hueso)|
|5.21|Cuarto delantero a 3 costillas(sin hueso)|
|5.22|Cuarto delantero en manta|
|5.23|Cuarto delantero sin asado(sin hueso)|
|5.24|Falda|
|5.25|Falda de exportación|
|5.26|Falda sin tapa|
|5.27|Marucha|
|5.28|Marucha al rojo|
|5.29|Matambre|
|5.30|Pecho a 10 costillas(sin hueso)|
|5.31|Pecho a 10 costillas sin tapa(sin hueso)|
|5.32|Pecho a 10 costillas sin tapa al rojo(sin hueso)|
|5.33|Pecho a 3 costillas sin hueso o en manta(sin hueso)|
|5.34|Pecho a 6 costillas(sin hueso)<br>|
|5.35|Pecho a 6 costillas sin tapa(sin hueso)|
|5.36|Pecho de exportación(sin hueso)|
|5.37|Pecho sin tapa(sin hueso)|
|5.38|Tapa de aguja - asado de carnicero|
|5.39|Tapa de asado|
|5.40|Tapa de bife ancho|
|5.41|Tapa de falda|
|5.42|Tapa depaleta|
|5.43|Tapa depecho|
|5.44|Otros cortes delanteros sin hueso|



||TABLA 6<br>BOVINA - CORTES DEL CUARTO TRASERO SIN HUESO|
|---|---|
|6.1|Asado con vacío(sin hueso)|
|6.2|Bananita|
|6.3|Bife angosto 1 costilla con cordón(sin hueso)|
|6.4|Bife angosto 1 costilla sin cordón(sin hueso)|
|6.5|Bife angosto 3-4 costillas al rojo(sin hueso)|



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

||TABLA 6<br>BOVINA - CORTES DEL CUARTO TRASERO SIN HUESO|
|---|---|
|6.6|Bife angosto 3-4 costillas con cordón(sin hueso)|
|6.7|Bife angosto 3-4 costillas sin cordón(sin hueso)|
|6.8|Bife de bola de lomo|
|6.9|Bife de vacío|
|6.10|Bifes angostosyanchos(sin hueso)|
|6.11|Bola de lomo<br>|
|6.12|Bola de lomo sin tapa|
|6.13|Carnaza de cola o cuadrada|
|6.14|Carnaza de cola o cuadrada al rojo|
|6.15|Centro de corazón de cuadril|
|6.16|Centro de entraña|
|6.17|Centro de nalga de adentro|
|6.18|Colita de cuadril|
|6.19|Corazón de cuadril|
|6.20|Corcho de cuadril(picaña)|
|6.21|Cuadril|
|6.22|Cuadril con colita de cuadril|
|6.23|Cuadril con tapaycon colita|
|6.24|Cuadril sin tapa|
|6.25|Cuarto trasero en manta|
|6.26|Entraña fina|
|6.27|Entraña fina sin membrana|
|6.28|Garrón|
|6.29|Garrón al rojo|
|6.30|Lomo|
|6.31|Lomo de cuadril|
|6.32|Lomo sin cordón|
|6.33|Lomo sin membrana|
|6.34|Medallón de bola de lomo|
|6.35|Media luna de vacío al rojo|
|6.36|Medialuna de vacío(falda)|
|6.37|Nalga de adentro(sin hueso)|
|6.38|Nalga de adentro sin tapa(sin hueso)|
|6.39|Nalga de afuera(sin hueso)|
|6.40|Nalga de afuera,nalga de adentroytortuguita(sin hueso)|
|6.41|Peceto|
|6.42|Peceto al rojo|
|6.43|Pierna(sin hueso)|
|6.44|Pierna mocha(sin hueso)|
|6.45|Rueda(sin hueso)|
|6.46|Rueda singarrón(sin hueso)|
|6.47|Tapa de bola de lomo|
|6.48|Tapa de cuadril(picaña)|
|6.49|Tapa de nalga|
|6.50|Tortuguita|
|6.51|Tortuguita sin bananita|
|6.52|Vacío|



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

TABLA 6 

BOVINA - CORTES DEL CUARTO TRASERO SIN HUESO 

|6.53|Vacío sin bife|
|---|---|
|6.54|Otros cortes traseros sin hueso|



||TABLA 7<br>BOVINA - MENUDENCIAS|
|---|---|
|7.1|Aorta|
|7.2|Carnes chicas|
|7.3|Carnes chicas-carne de cabeza-labio|
|7.4|Carnes chicas-carne de tragapasto|
|7.5|Carnes chicas-carne de traquea|
|7.6|Carnes chicas-nuez dequijada|
|7.7|Corazón|
|7.8|Entrañagruesa|
|7.9|Hígado|
|7.10|Lengua c/s epitelio|
|7.11|Membrana del diafragama|
|7.12|Molleja de cogote|
|7.13|Molleja de corazón|
|7.14|Nuez dequijada|
|7.15|Pulmones|
|7.16|Rabo|
|7.17|Riñón|
|7.18|Sesos|
|7.19|Tendones|
|7.20|Otras menudencias|



|||TABLA 8<br>BOVINA - VISCERAS|
|---|---|---|
|8.1|Bazo||
|8.2|Bonete/redecilla||
|8.3|Chinchulines||
|8.4|Cuajo||
|8.5|Librillo||
|8.6|Mondongo||
|8.7|Tripagorda||
|8.8|Tripa orillaprimera||
|8.9|Tripa orilla segunda||
|8.10|Tripa salame||
|8.11|Tripón||
|8.12|Vejiga||
|8.13|VíscerasyMenudencias agranel||
|8.14|Otras vísceras||



TABLA 9 BOVINA - GRASAS 9.1 Bolsa de hiel (grasa) 

**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

||TABLA 9<br>BOVINA - GRASAS|
|---|---|
|9.2|Canalpelviano(grasa)|
|9.3|Capadura(grasa)|
|9.4|Cola sinpelo(grasa)|
|9.5|Descarne de cueros(grasa)|
|9.6|Desperdicios de cabezas(grasa)|
|9.7|Desperdicios depulmón(grasa)|
|9.8|Desperdicios de suprarrenales(grasa)|
|9.9|Desperdicios de tripa(grasa)|
|9.10|Gañote, pulmón,tráquea(grasa)|
|9.11|Grasa de cabeza|
|9.12|Grasa de centro de entraña|
|9.13|Grasa de tapa|
|9.14|Grasa de hígado|
|9.15|Grasa de molleja cogote|
|9.16|Grasa de molleja corazón|
|9.17|Grasa depáncreas|
|9.18|Grasa depulmón|
|9.19|Grasa de roseta|
|9.20|Grasa de suprarrenales|
|9.21|Grasa de tripa salame|
|9.22|Grasa de corazón|
|9.23|Grasa riñonada|
|9.24|Grasa de cogote|
|9.25|Oreja sinpelo(grasa)|
|9.26|Pellejo de medula(grasa)|
|9.27|Pellejo de tragapasto(grasa)|
|9.28|Pichico(grasa)|
|9.29|Recortes de cuero(grasa)|
|9.30|Recortes de librillo(grasa)|
|9.31|Recortes de mondongo(grasa)|
|9.32|Tela vacuna(grasa)|
|9.33|Tripa ciega(grasa)|
|9.34|Trompa(grasa)|
|9.35|Otrosgrasas|
||TABLA 10<br>BOVINA - HUESOS|
|10.1|Astas|
|10.2|Huesos de cabeza|
|10.3|Huesos de manos|
|10.4|Huesos de maxilar|
|10.5|Huesos depatas|
|10.6|Machos de astas|
|10.7|Pezuñas|
|10.8|Otros huesos|



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|||TABLA 11<br>BOVINA - OPOTERAPICOS|
|---|---|---|
|11.1|Epitelio||
|11.2|Hiel||
|11.3|Hipófisis||
|11.4|Hipotálamo||
|11.5|Páncreas||
|11.6|Paratiroides||
|11.7|Pineal||
|11.8|Próstata||
|11.9|Sangre nonato||
|11.10|Sarro||
|11.11|Suprarrenales||
|11.12|Tiroides||
|11.13|Otros opoterápicos||



TABLA 12 BOVINA - OTROS 

|12.1|Caldo de carne|
|---|---|
|12.2|Caldo de huesoy/o concentrados|
|12.3|Caldo depata|
|12.4|Carne cocidaycongelada en tubos|
|12.5|Chorizos - embutidos cocidos(salchichón)|
|12.6|Chorizos - embutidos frescos(chorizo)|
|12.7|Chorizos - embutidos secos(salame)|
|12.8|Cueros|
|12.9|Enlatado -pate de foieyde hígado|
|12.10|Enlatados -picadillo cárnico|
|12.11|Enlatados(corned beef)|
|12.12|Estiércol|
|12.13|Extracto|
|12.14|Gelatina|
|12.15|Hamburguesas|
|12.16|Mondongo semicocidoycongelado|
|12.17|Sangre|
|12.18|Otros subproductos|



|||TABLA 13<br>PORCINA|
|---|---|---|
|13.1|Anqueta||
|13.2|Bondiola sin hueso||
|13.3|Carne Chica Porcina||
|13.4|Corazón||
|13.5|Corteza||
|13.6|Costillar con huesoylomo||
|13.7|Costillar con hueso,lomoybondiola||
|13.8|Costillar sin hueso||
|13.9|Cuadril||
|13.10|Estómago||



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

||TABLA 13<br>PORCINA|
|---|---|
|13.11|Hígado|
|13.12|Jamón con hueso,corte corto|
|13.13|Jamón con hueso,corte largo|
|13.14|Jamón con hueso,corteparma|
|13.15|Jamón sin hueso desgrasado|
|13.16|Lengua|
|13.17|Lomo|
|13.18|Media Res Porcina|
|13.19|Nalga|
|13.20|Otros Cortes frescos|
|13.21|Paleta con hueso con cuero|
|13.22|Paleta sin hueso,sin cuero|
|13.23|Panceta con hueso,con cuero|
|13.24|Panceta sin hueso con o sin cuero|
|13.25|Pata|
|13.26|Peceto|
|13.27|Pechito con hueso|
|13.28|Productospreparados|
|13.29|Rabo|
|13.30|Res Porcina|
|13.31|Riñón|
|13.32|Tocino con o sin hueso|
|13.33|Tortuga|
|13.34|Sangre|
|13.35|Otros resultantes de la faenaporcina|
|13.36|Bronza|
|13.37|Cabezas|
|13.38|Carre con Solomillo|
|13.39|Churrasco|
|13.40|Cinta de Lomo|
|13.41|Cuero|
|13.42|Cuero congrasa|
|13.43|Cuero lonja|
|13.44|Desperdicio|
|13.45|Falda|
|13.46|Garrón|
|13.47|Grasa|
|13.48|Hueso de Bondiola|
|13.49|Huesos|
|13.50|Jamón Tubo|
|13.51|Matambre|
|13.52|Paleta Tubo|
|13.53|Paleta tubo con cuero|
|13.54|Panceta|
|13.55|Panceta nopiano|
|13.56|Papada|
|13.57|Pecho Pelado|



**_Generar RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|||TABLA 13<br>PORCINA|
|---|---|---|
|13.58|Pulpa Jamón||
|13.59|Pulpa Paleta||
|13.60|Punta de Pecho||
|13.61|Ribbs||
|13.62|Solomillo||
|13.63|Tapa con Cuero||
|13.64|Tapa Jamón||
|13.65|Tapa Paleta||
|13.66|Unto||



**_Generar Remito ImporteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.3 Generar Remito Importe** 

Mediante este método se podrán informar los datos necesarios para la generación de un remito nuevo, al igual que el anterior, pero con la posibilidad de informar el importe cot para arba 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se genera el remito según los datos informados. Si el Emisor no es el Titular de la Mercadería el remito quedará Pendiente de Autorizar por el Titular. Si el Emisor es el Titular y la mercadería se remite desde un depósito de un tercero el remito quedará Pendiente de Autorizar por el Depositario. Si el Emisor es Titular de la Mercadería y se remite desde un depósito propio el remito será Emitido. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la generación. 

#### **2.5.3.1 Mensaje de Solicitud** 

**Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0045-08.png)


**_Generar Remito ImporteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0046-01.png)


Donde: 

**<mark><generarRemitoImporteRequest></mark>** <mark>es del tipo</mark> **<mark><GenerarRemitoImporteRequestType>.</mark>** <mark>Contiene la información de autenticación y datos para la generación del Remito</mark> **<mark>.</mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|authRequest|Contiene información referida<br>a la autenticación|S|AuthRequestType|--|
|idReq|Número que utiliza el cliente<br>para identificar de manera<br>única el pedido de generación<br>del remito, el mismo debe ser<br>único por Punto de Emisión.<br>Su principal uso es evitar la<br>generación repetida ante un<br>envío por error del mismo<br>comprobante.|S|IdReqSimpleType|--|



**_Generar Remito ImporteConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
||Contiene los datos necesarios||||
|remito|para iniciar la generación del<br>Remito|S|RemitoImporteType|--|



###### **Request Completo** 

|<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>|
|---|
|xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/">|
|<br><soapenv:Header/><br>|
|<soapenv:Body><br>|
|<rem:generarRemitoImporteRequest><br>|
|<authRequest><br>|
|<token>?</token><br>|
|<sign>?</sign>|
|<br><cuitRepresentada>?</cuitRepresentada>|
|<br></authRequest>|
|<idReq>?</idReq>|
|<remito>|
|<!--Optional:-->|
|<codRemito>?</codRemito>|
|<tipoComprobante>?</tipoComprobante>|
|<tipoMovimiento>?</tipoMovimiento>|
|<!--Optional:-->|
|<categoriaEmisor>?</categoriaEmisor><br><!--Optional:-->|
|<puntoEmision>?</puntoEmision>|
|<!--Optional:-->|
|<cuitTitularMercaderia>?</cuitTitularMercaderia><br><!--Optional:-->|
|<cuitDepositario>?</cuitDepositario>|
|<!--Optional:-->|
|<tipoReceptor>?</tipoReceptor><br><!--Optional:-->|
|<categoriaReceptor>?</categoriaReceptor><br><!--Optional:-->|
|<br><cuitReceptor>?</cuitReceptor><br>|
|<!--Optional:-->|
|<br><codDomOrigen>?</codDomOrigen>|
|<br><!--Optional:-->|
|<br><codDomDestino>?</codDomDestino>|
|<!--Optional:-->|
|<viaje>|
|<cuitTransportista>?</cuitTransportista>|
|<!--Optional:-->|
|<cuitConductor>?</cuitConductor>|
|<fechaInicioViaje>?</fechaInicioViaje><br><distanciaKm>?</distanciaKm>|
|<vehiculo>|
|<dominioVehiculo>?</dominioVehiculo>|
|<!--Optional:-->|
|<dominioAcoplado>?</dominioAcoplado>|
|</vehiculo><br>|
|</viaje><br>|
|<arrayMercaderias>|
|<!--1 or more repetitions:--><br>|
|<mercaderia>|
|<br><orden>?</orden>|



**_Generar Remito ImporteConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|<codTipoProd>?</codTipoProd>|
|---|
|<!--Optional:--><br><tropa>?</tropa><br><!--Optional:--><br><kilos>?</kilos><br><!--Optional:--><br>|
|<unidades>?</unidades><br><!--Optional:-->|
|<kilosRec>?</kilosRec>|
|<!--Optional:-->|
|<unidadesRec>?</unidadesRec><br></mercaderia><br></arrayMercaderias><br><!--Optional:-->|
|<estado>?</estado><br><!--Optional:--><br>|
|<datosEmision>|
|<nroRemito>?</nroRemito>|
|<codAutorizacion>?</codAutorizacion><br><fechaEmision>?</fechaEmision>|
|<fechaVencimiento>?</fechaVencimiento><br></datosEmision>|
|<!--Optional:--><br><codRemRedestinado>?</codRemRedestinado><br><!--Optional:--><br>|
|<arrayContingencias>|
|<!--1 or more repetitions:--><br>|
|<contingencia>|
|<tipoContingencia>?</tipoContingencia><br><!--Optional:-->|
|<observacion>?</observacion><br></contingencia><br>|
|</arrayContingencias>|
|<!--Optional:-->|
|<importeCot>?</importeCot><br></remito>|
|</rem:generarRemitoImporteRequest><br>|
|</soapenv:Body>|
|</soapenv:Envelope>|



#### **2.5.3.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0048-05.png)


###### **_Generar Remito ImporteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0049-01.png)


###### Donde: 

**<mark><generarRemitoImporteResponse></mark>** <mark>es del tipo</mark> **<mark><GenerarRemitoImporteResponseType></mark>** <mark>que  contiene el elemento</mark> <u><mark>generarRemitoReturn del tipo</mark></u> **<mark>RemitoReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|generarRemitoReturn|Resultado de la<br>solicitud|S|RemitoReturnType|--|



###### **Response Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoResponse> <generarRemitoReturn> <!--Optional:--> <codRemito>?</codRemito> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <puntoEmision>?</puntoEmision> <!--Optional:--> <datosEmision> <nroRemito>?</nroRemito> <codAutorizacion>?</codAutorizacion> <fechaEmision>?</fechaEmision> <fechaVencimiento>?</fechaVencimiento> </datosEmision> <!--Optional:--> <estado>?</estado> <!--Optional:--> <qr>?</qr> <resultado>?</resultado> <!--Optional:--> <evento> <codigo>?</codigo> 

**_Generar Remito ImporteConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

<descripcion>?</descripcion> </evento> <!--Optional:--> <arrayObservaciones> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayObservaciones> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </generarRemitoReturn> </rem:generarRemitoResponse> </soapenv:Body> </soapenv:Envelope> 

#### **2.5.3.3 Validaciones** 

|**Campo / concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|---|---|---|---|
|fechaInicioViaje|140|La fecha de inicio del viaje no<br>puede ser anterior a la fecha de<br>proceso|Rechaza|
|puntoEmision|1205|En un movimiento que no sea de<br>REDESTINO debe informar el<br>punto de emisión|Rechaza|
|fechaInicioViaje|1206|En un movimiento que no sea de<br>REDESTINO debe informar la<br>fecha de inicio de viaje|Rechaza|
|distanciaKm|1207|En un movimiento que no sea de<br>REDESTINO debe informar los km<br>de distancia|Rechaza|
|categoriaEmisor|1208|En un movimiento que no sea de<br>REDESTINO debe informar la<br>categoría del emisor|Rechaza|



**_Generar Remito ImporteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo / concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|---|---|---|---|
|cuitRepresentada,<br>cuitTitularMercaderia,<br>cuitDepositario|1212|Si indica que el emisor no es el<br>titular de la mercadería no puede<br>generar un remito desde un<br>depositario|Rechaza|
|cuitRepresentada,<br>cuitDepositario|1213|La cuit del depositario no puede<br>ser igual a la del emisor|Rechaza|
|cuitDepositario,<br>codDomOrigen|1214|Si se remite desde un<br>depositario, tiene que indicar el<br>depósito de origen del mismo|Rechaza|
|cuitDepositario,<br>codDomOrigen|1215|Si no se remite desde un<br>depositario, no tiene que indicar<br>el depósito de origen del<br>traslado, ya que en ese caso<br>corresponde al domicilio del<br>punto de emisión|Rechaza|
|codRemRedestinado|1300|En un movimiento de REDESTINO<br>debe informar el código de remito<br>que está redestinando<br>|Rechaza|
|codDomDestino|1302|En un movimiento de ENVÍO<br>COMUN o REDESTINO debe<br>informar el depósito destino<br>|Rechaza|
|cuitReceptor|1303|En un movimiento de ENVÍO<br>COMUN o REDESTINO debe<br>informar la cuit del Receptor<br>|Rechaza|
|cuitReceptor,<br>tipoReceptor|1305|En un movimiento de ENVÍO<br>COMUN o REDESTINO para<br>mercado interno, debe informar<br>la categoría del Receptor|Rechaza|
|tipoReceptor|1310|tipoReceptor de Receptor debe<br>tener un valor válido|Rechaza|
|tipoReceptor|1311|En un movimiento de REPARTO<br>no se debe indicar el tipo de<br>Receptor|Rechaza|
|cuitReceptor|1312|No se debe informar la CUIT del<br>receptor|Rechaza|
|codDomDestino|1313|No se debe informar el depósito<br>destino|Rechaza|
|tipoReceptor|1314|En un movimiento de REPARTO<br>no se debe indicar la categoría<br>del Receptor|Rechaza|
|cuitTransportista|1400|<br>En un movimiento que no sea de<br>REDESTINO debe informar la cuit<br>del Transportista|Rechaza|
|dominioVehiculo|1401|<br>En un movimiento que no sea de<br>REDESTINO debe informar el<br>dominio del vehiculo|Rechaza|
|codTipoProd|1502|Formato válido del código de la<br>mercadería|Rechaza|
|tropa|1504|Debe informar el nro. de tropa si<br>la mercadería corresponde a<br>algun dato de la tabla**TROPA**|Rechaza|



**_Autorizar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo / concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|---|---|---|---|
|kilos|1506|Debe informar la cantidad de<br>kilos si la mercadería<br>corresponde a las tablas 1 a 6|Rechaza|
|unidades|1507|Debe informar la cantidad de<br>kilos ó de unidades si la<br>mercadería pertenece a una tabla<br>mayor o igual a 7|Rechaza|
|importeCot|1033|El campo debe tener como máximo 13<br>dígitos enteros|Rechaza|
|importeCot|1034|El campo debe tener como máximo 2<br>dígitos decimales|Rechaza|



### **2.5.4 Autorizar Remito** 

Mediante este método se puede Autorizar/Denegar la emisión de un remito que haya sido generado y se encuentre en estado “Pendiente de Autorizar por el Titular” (el dueño de la mercadería) o en estado “Pendiente de Autorizar por el Depositario” (quien tiene la mercadería en su depósito y no es quien emite el remito). 

Si el remito es Autorizado, queda Pendiente de Emisión por parte del Emisor del remito. De lo contrario quedará en estado Denegado, y ya no podrá ser modificado. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, Si el estado informado indica autorizar queda pendiente de emitir. Si el estado informado indica denegar, el remito queda en ese estado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la autorización. 

#### **2.5.4.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0052-10.png)


**_Autorizar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0053-01.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> <codRemito> **long** </codRemito> <estado> **string** </estado> </rem:autorizarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><autorizarRemitoRequest></mark>** <mark>es del tipo</mark> **<mark>AutorizarRemitoRequestType.</mark>** <mark>Contiene los datos necesarios para la autorización.</mark> 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo del remito que<br>se quiere autorizar|S|long|
|estado|Estado de la<br>autorización<br>(Autorizado/Denegado)|S|AutorizacionSimpleType|



#### **2.5.4.2 Mensaje de Respuesta** 

###### **Esquema:** 

**_Autorizar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0054-01.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0054-02.png)


###### Donde: 

###### **<mark><autorizarRemitoResponse></mark>** <mark>es del tipo</mark> **<mark>AutorizarRemitoResponseType</mark>** <mark>que contiene el resultado de la solicitud</mark> **<mark><autorizarRemitoReturn></mark>** <mark>del tipo</mark> **<mark>AutorizarRemitoReturnType</mark>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0054-05.png)


|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>AFIP para identificar<br>el remito<br>autorizado/denegado|N|long|
|resultado|Resultado de la<br>autorización.<br>A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|
|evento|Contiene, de existir,<br>un anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si la solicitud fue<br>observada, detalla el<br>o los motivos de la<br>observación.|N|ArrayCodigosDescripcionesType|



**_Autorizar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla el<br>o los motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescripcionesStringType|



###### **Response Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoResponse> <autorizarRemitoReturn> <codRemito>?</codRemito> <resultado>?</resultado> <!--Optional:--> <evento> <codigo>?</codigo> <descripcion>?</descripcion> </evento> <!--Optional:--> <arrayObservaciones> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayObservaciones> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </autorizarRemitoReturn> </rem:autorizarRemitoResponse> 

**_Autorizar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

</soapenv:Body> </soapenv:Envelope> 

#### **2.5.4.3 Ejemplo Autorizar Remito** 

a. Se aprueba la emisión del remito pendiente de autorización 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <codRemito>1811</codRemito> <estado>A</estado> </rem:autorizarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

b. Se deniega la emisión del remito pendiente de autorización 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>11111111111</cuitRepresentada> </authRequest> <codRemito>1811</codRemito> <estado>D</estado> </rem:autorizarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

**2.5.4.4 Validaciones** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|



**_Anular RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|cuitRepresentada,<br>codRemito,<br>estado|170|El remito debe encontrarse<br>pendiente de autorización|Rechaza|
|cuitRepresentada,<br>codRemito|2201|Que la cuit sea un autorizador<br>valido para el remito|Rechaza|



### **2.5.5 Anular Remito** 

Mediante este método el Emisor puede Anular un remito generado que aún no haya sido emitido. 

Si el remito es Anulado ya no podrá continuar con el circuito. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, el remito queda en estado Anulado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la anulación. 

#### **2.5.5.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0057-10.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0057-11.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:anularRemitoRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> 

<cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> <codRemito> **long** </codRemito> </rem:anularRemitoRequest> 

**_Anular RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

</soapenv:Body> 

</soapenv:Envelope> 

Donde: 

**<mark><anularRemitoRequest></mark>** <mark>es del tipo</mark> **<mark>AnularRemitoRequestType.</mark>** <mark>Contiene los datos necesarios para la anulación.</mark> 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo del remito que<br>se quiere autorizar|S|long|



#### **2.5.5.2 Mensaje de Respuesta** 

###### **Esquema:** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0058-08.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0058-09.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> 

<soapenv:Header/> <soapenv:Body> <rem:anularRemitoResponse> 

<anularRemitoReturn> <codRemito> **long** </codRemito> 

<resultado> **string** </resultado> 

**_Anular RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

<!--Optional:--> <evento> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </evento> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </anularRemitoReturn> </rem:anularRemitoResponse> </soapenv:Body> </soapenv:Envelope> 

###### **<u>Donde:</u>** 

**<mark><anularRemitoResponse></mark>** <mark>es del tipo</mark> **<mark>AnularRemitoResponseType</mark>** <mark>que  contiene el resultado de la solicitud</mark> **<mark><anularRemitoReturn></mark>** <mark>del tipo</mark> **<mark>AnularRemitoReturnType</mark>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0059-04.png)


|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo<br>devuelto por<br>AFIP para<br>identificar el<br>remito que se<br>quiere anular|N|long|



**_Anular RemitoConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

|**Campo**|**Descripción**|**Oblig**|<br>**Tipo**|
|---|---|---|---|
|resultado|Resultado de<br>la anulación.<br>A: Aprobada,<br>O:<br>Observada,<br>R: Rechazada|S|ResultadoSimpleType|
|evento|Contiene, de<br>existir, un<br>anuncio<br>informativo<br>del sistema.|N|CodigoDescripcionType|
|arrayErrores|Si la solicitud<br>fue<br>rechazada,<br>detalla el o<br>los motivos<br>que dieron<br>origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request<br>presenta<br>errores de<br>formato (tags<br>inválidos, sin<br>cerrar, datos<br>que no<br>corresponden<br>al tipo de dato<br>del elemento,<br>etc), en este<br>array se<br>detallan dichos<br>errores|N|ArrayCodigosDescripcionesStringType|



**_Emitir RemitosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.6 Emitir Remitos** 

Mediante este método se podrán emitir Remitos que se encuentren en estado Pendiente de Emitir. 

Al momento de emitir se pueden actualizar los datos del viaje: Cuit del Transportista, Cuit del Conductor, datos del vehículo, fecha de inicio de viaje y cantidad de km. de distancia. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se emite el Remito solicitado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la emisión. 

#### **2.5.6.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0061-09.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0061-10.png)


Donde: 

**<mark><emitirRemitoRequest></mark>** <mark>es del tipo</mark> **<mark>EmitirRemitoRequestType.</mark>** <mark>Contiene los datos necesarios para la emisión del remito.</mark> 

**_Emitir RemitosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo de remito<br>generado por AFIP, que<br>se quiere emitir|S|long|
|viaje|Contiene la información<br>referente al viaje|N|viajeType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> <codRemito> **long** </codRemito> </rem:emitirRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

#### **2.5.6.2 Mensaje de Respuesta** 

**Esquema:** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0062-06.png)


###### **_Emitir RemitosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0063-01.png)


Donde: 

**<mark><emitirRemitoResponse></mark>** <mark>es del tipo</mark> **<mark>EmitirRemitosResponseType</mark>** <mark>que  contiene el elemento emitirRemitoReturn del tipo</mark> **<mark>RemitoReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|emitirRemitoReturn|Resultado de la<br>solicitud|S|RemitoReturnType|--|



#### **2.5.6.3 Validaciones** 

|**Campo / concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|---|---|---|---|
|cuitTransportista|1400|Si modifica algún dato del viaje debe<br>informar la cuit deltransportista|Rechazada|
|vehículo|1510|Si modifica algún dato del viaje debe<br>completar también los datos del<br>vehículo.|Rechazada|



**_Registrar RecepciónConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.7 Registrar Recepción** 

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

#### **2.5.7.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0064-14.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0064-15.png)


**_Registrar RecepciónConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0065-01.png)


Donde: 

**<mark><registrarRecepcionRequest></mark>** <mark>es del tipo</mark> **<mark>RegistrarRecepcionRequestType.</mark>** <mark>Contiene los datos necesarios para registrar la recepción del remito.</mark> 

|**Campo / Grupo**|**Descripción**|**Obli**<br>**g**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo de remito<br>generado por AFIP, para el<br>que se registra la<br>recepción|S|long|
|estado|Estado de la recepción<br>|S|EstadoRecepcionSimpleType|
|arrayRecepcionMercaderi<br>a|Ítems del remito con el<br>detalle de las cantidades<br>de mercadería que se<br>recepcionan. Es<br>obligatorio si se trata de<br>una recepción Parcial.|N|ArrayRecepcionMercaderiaTyp<br>e|
|categoriaReceptor|Codigo de la categoría a la<br>que pertenece el<br>Receptor.<br>ConsultarCategoriaRecept<br>or|S|short|



**<mark>ArrayRecepcionMercaderiaType</mark>** <mark>es un array de elementos recepcionMercaderia del tipo</mark> **<mark>RecepcionMercaderiaType</mark>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0065-06.png)


|**<RecepcionMerca**|**deriaType>**|||
|---|---|---|---|
|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
||Nro. de orden que|||
|orden|identifica el item en el<br>remito|S|OrdenSimpleType|



**_Registrar RecepciónConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|kilos|Cantidad total del ítem|S<br>CantidadSimpleType|
|---|---|---|
|unidades|Cantidad total del ítem|S<br>CantidadSimpleType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:registrarRecepcionRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>20241423000</cuitRepresentada> </authRequest> <codRemito>?</codRemito> <estado>?</estado> <!--Optional:--> <!--<arrayRecepcionMercaderia> <!--1 or more repetitions:--> <recepcionMercaderia> <orden>?</orden> <kilos>?</kilos> <unidades>?</unidades> </recepcionMercaderia> </arrayRecepcionMercaderia> <categoriaReceptor>?</categoriaReceptor> </rem:registrarRecepcionRequest> </soapenv:Body> </soapenv:Envelope> 

#### **2.5.7.2 Mensaje de Respuesta** 

###### **Esquema:** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0066-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0066-07.png)


**_Registrar RecepciónConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0067-01.png)


Donde: 

**<mark><registrarRecepcionResponse></mark>** <mark>es del tipo</mark> **<mark>RegistrarRecepcionResponseType</mark>** <mark>que contiene el elemento registrarRecepcionReturn del tipo</mark> **<mark>RgistrarRecepcionReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo del<br>remito para el<br>que se<br>registra la<br>recepción|N|long|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|<br>S|ResultadoSimpleType|
|evento|Contiene, de<br>existir, un<br>anuncio<br>informativo<br>del sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si<br>existen<br>observaciones<br>a la emisión<br>se detallan los<br>motivos.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si la solicitud<br>fue rechazada,<br>detalla el o los<br>motivos<br>que<br>dieron origen<br>al rechazo.|N|ArrayCodigosDescripcionesType|



**_Registrar RecepciónConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|arrayErroresFormato|Si<br>el<br>request<br>presenta<br>errores<br>de<br>formato<br>(tags<br>inválidos,<br>sin<br>cerrar,<br>datos<br>que<br>no<br>corresponden al<br>tipo de dato del<br>elemento, etc),<br>en este array se<br>detallan dichos<br>errores|N|ArrayCodigosDescripcionesStringType|
|---|---|---|---|



**_Modificar ViajeConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.8 Modificar Viaje** 

Este método permite la modificación de los datos relacionados al viaje por cambios imprevistos en el transportista, conductor o vehículo, que pueden presentarse tras la emisión del remito. 

Esta modificación podrá realizarse dentro de las 24hs desde la emisión del remito siempre que el mismo no haya sido ya recepcionado. 

#### **2.5.8.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0069-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0069-07.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:modificarViajeRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> 

**_Modificar ViajeConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

</authRequest> <codRemito> **long** </codRemito> <!--Optional:--> <cuitTransportista> **<u>CuitSimpleType</u>** <u></cuitTransportista></u> <!--Optional:--> <cuitConductor> **<u>CuitSimpleType</u>** <u></cuitConductor></u> <!--Optional:--> <vehiculo> <dominioVehiculo> **string** </dominioVehiculo> <!--Optional:--> <dominioAcoplado> **string** </dominioAcoplado> </vehiculo> </rem:modificarViajeRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><modificarViajeRequest></mark>** <mark>es del tipo</mark> **<mark>ModificarViajeRequestType.</mark>** <mark>Contiene los datos necesarios para la actualización.</mark> 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo del remito<br>que se quiere<br>modificar|S|long|
|cuitTransportista|<sup>Cuit de la empresa</sup><br>transportista|S|CuitSimpleType|
|cuitConductor|Cuit/Cuil del<br>conductor del<br>transporte|S|CuitSimpleType|
|vehículo|Datos del transporte|S|VehiculoType|



#### **2.5.8.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0070-07.png)


###### **_Modificar ViajeConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0071-01.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0071-02.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:modificarViajeResponse> <modificarViajeReturn> <codRemito> **long** </codRemito> <resultado> **string** </resultado> <!--Optional:--> <evento> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </evento> <!--Optional:--> <arrayObservaciones> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayObservaciones> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> 

**_Modificar ViajeConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

</arrayErroresFormato> </modificarViajeReturn> 

</rem:modificarViajeResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><modificarViajeResponse></mark>** <mark>es del tipo</mark> **<mark>ModificarViajeResponseType</mark>** <mark>que  contiene el resultado de la solicitud</mark> **<mark><modificarViajeReturn></mark>** <mark>del tipo</mark> **<mark>ModificarViajeReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>AFIP para identificar<br>el remito<br>autorizado/denegado|N|long|
|resultado|Resultado de la<br>actualización.<br>A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|
|evento|Contiene, de existir,<br>un anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si la solicitud fue<br>observada, detalla el<br>o los motivos de la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla el<br>o los motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescripcionesStringType|



**_Informar ContingenciaConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.9 Informar Contingencia** 

Este método permite reportar un contingencia que impide el envio de la mercadería y realiza la anulación del remito. 

#### **2.5.9.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0073-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0073-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0073-07.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:informarContingenciaRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> <codRemito>25</codRemito> <contingencia> <tipoContingencia> **short** </tipoContingencia> <!--Optional:--> 

**_Informar ContingenciaConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

<observacion> **string** </observacion> </contingencia> </rem:informarContingenciaRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><informarContingenciaRequest></mark>** <mark>es del tipo</mark> **<mark>InformarContingenciaRequestType.</mark>** <mark>Contiene los datos necesarios para registrar la contingencia.</mark> 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthType|
|codRemito|Codigo del remito que<br>se quiere modificar|S|long|
|contingencia|Datos de la<br>contingencia que se<br>informa|S|ContingenciaType|



#### **2.5.9.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0074-08.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0074-09.png)


**_Informar ContingenciaConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0075-01.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:informarContingenciaResponse> <informarContingenciaReturn> <codRemito> **long** </codRemito> <resultado> **string** </resultado> <!--Optional:--> <evento> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </evento> <!--Optional:--> <arrayObservaciones> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayObservaciones> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </informarContingenciaReturn> </rem:informarContingenciaResponse> </soapenv:Body> </soapenv:Envelope> 

**_Informar ContingenciaConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

Donde: 

**<mark><informarContingenciaResponse></mark>** <mark>es del tipo</mark> **<mark>InformarContingenciaResponseType</mark>** <mark>que  contiene el resultado de la solicitud</mark> **<mark><informarContingenciaReturn></mark>** <mark>del tipo</mark> **<mark>InformarContingenciaReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig**|<br>**Tipo**|
|---|---|---|---|
|codRemito|Codigo para<br>identificar el<br>remito para el<br>que se quiere<br>informar la<br>contingencia|N|long|
|resultado|Resultado de la<br>actualización.<br>A: Aprobada,<br>O: Observada,<br>R: Rechazada|S|ResultadoSimpleType|
|evento|Contiene, de<br>existir, un<br>anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si la solicitud fue<br>observada,<br>detalla el o los<br>motivos de la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si la solicitud fue<br>rechazada,<br>detalla el o los<br>motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request<br>presenta errores de<br>formato (tags<br>inválidos, sin<br>cerrar, datos que<br>no corresponden al<br>tipo de dato del<br>elemento, etc), en<br>este array se<br>detallan dichos<br>errores|N|ArrayCodigosDescripcionesStringType|



**_Consultar Último Remito EmitidoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.10 Consultar Último Remito Emitido** 

Este método permite a un Emisor obtener el último número de remito que se emitió para un determinado tipo de comprobante y punto de emisión 

#### **2.5.10.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0077-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0077-06.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarUltimoRemitoEmitidoRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> <tipoComprobante> **short** </tipoComprobante> <puntoEmision> **<u>PuntoEmisionSimpleType</u>** <u></puntoEmision></u> </rem:consultarUltimoRemitoEmitidoRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><consultarUltimoRemitoEmitidoRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarUltimoRemitoEmitidoRequestType.</mark>** <mark>Contiene los datos necesarios para la consulta.</mark> 

**_Consultar Último Remito EmitidoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente<br>a la autenticación|S|AuthType|
|tipoComprobante|Codigo del tipos de<br>comprobante para remito<br>cárnico 995|S|short|
|puntoEmision|Nro. del punto de emisión para<br>el que se consulta el último<br>nro. de remito emitido|S|PuntoEmisionSimpleType|



#### **2.5.10.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0078-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0078-05.png)


###### <u>Donde:</u> 

**<mark><consultarUltimoRemitoEmitidoResponse></mark>** <mark>es del tipo</mark> **<mark>ConsultarUltimoRemitoEmitidoResponseType</mark>** <mark>que contiene un elemento consultarUltimoRemitoReturn del tipo</mark> **<u><mark>ConsultarRemitoReturnType</mark></u>** 

**_Consultar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.11 Consultar Remito** 

Este método permite obtener los datos de un remito generado. La consulta se puede realizar por una de las tres maneras siguientes: 

- Por el código informado por AFIP al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

- Por los datos del comprobante emitido: cuit del emisor, tipo de comprobante, punto de emisión y número de comprobante 

#### **2.5.11.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0079-08.png)


Donde: 

**<mark><consultarRemitoRequest></mark>** <mark>es del tipo</mark> **<u><mark>ConsultarRemitoRequestType.</mark></u>** <mark>Contiene los datos necesarios para la consulta.</mark> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitoRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> <!--Optional:--> <codRemito> **long** </codRemito> <!--Optional:--> <idReq> **<u>IdReqSimpleType</u>** </idReq> 

**_Consultar RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

<!--Optional:--> <cuitEmisor> **<u>CuitSimpleType</u>** <u></cuitEmisor></u> <!--Optional:--> <tipoComprobante> **short** </tipoComprobante> <!--Optional:--> <puntoEmision> **<u>PuntoEmisionSimpleType</u>** <u></puntoEmision></u> <!--Optional:--> <nroComprobante> **<u>NumeroRemitoSimpleType</u>** <u></nroComprobante></u> </rem:consultarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

#### **2.5.11.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0080-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0080-05.png)


Donde: 

**<mark><consultarRemitoResponse></mark>** <mark>es del tipo</mark> **<mark>ConsultarRemitoResponseType</mark>** <mark>que contiene un elemento consultarRemitoReturn del tipo</mark> **<u><mark>ConsultarRemitoReturnType</mark></u>** 

**_Consultar Remitos EmisorConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.12 Consultar Remitos Emisor** 

Este método permite obtener los remitos generados en el rol de emisor de la CUIT autenticada. La consulta debe realizarse para un Punto de Emisión específico e indicar un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Además la consulta puede especificar opcionalmente los filtros siguientes: 

- Tipo de Comprobante: 995 

- Estado de un remito: devolverá los remitos actualmente en ese estado. 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n-ésima página repitiendo los mismos parámetros de búsqueda. 

De existir datos para los filtros especificados, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. 

La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método _consultarRemito_ . 

#### **2.5.12.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0081-10.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0081-11.png)


Donde: 

**_Consultar Remitos EmisorConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

###### **<mark><consultarRemitosEmisorRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarRemitosEmisorRequestType.</mark>** <mark>Contiene los datos necesarios para la consulta.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a<br>la autenticación|S|AuthRequestType|
|rangoFechas|Fecha desde y hasta que indica el<br>rango a consultar. El período no<br>puede exceder los 31 días y debe<br>pertenecer a un mismo año<br>calendario.|S|RangoFechasType|
|puntoEmision|Nro. del punto de emisión para el<br>que se consulta|S|PuntoEmisionSimpleType|
|tipoComprobante|Codigo del tipos de comprobante<br>para remito carne (995)|N|short|
|estado|Estado actual por el cual filtrar los<br>remitos|N|EstadoRemitoSimpleType|
|nroPagina|Numero de página para obtener<br>más resultados de una misma<br>búsqueda|N|short|



<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosEmisorRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> <rangoFechas> <fechaDesde> **date** </fechaDesde> <fechaHasta> **date** </fechaHasta> </rangoFechas> <puntoEmision> **<u>PuntoEmisionSimpleType</u>** <u></puntoEmision></u> <!--Optional:--> <tipoComprobante> **short** </tipoComprobante> <!--Optional:--> <estado> **<u>EstadoRemitoSimpleType</u>** </estado> <!--Optional:--> <nroPagina> **short** </nroPagina> </rem:consultarRemitosEmisorRequest> </soapenv:Body> </soapenv:Envelope> 

**_Consultar Remitos AutorizadorConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

#### **2.5.12.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0083-03.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0083-04.png)


Donde: 

**<mark><consultarRemitosEmisorResponse></mark>** <mark>es del tipo</mark> **<mark>ConsultarRemitosResponseType</mark>** <mark>que contiene un elemento consultarRemitosReturn del tipo</mark> **<u><mark>ConsultarRemitosReturnType</mark></u>** 

### **2.5.13 Consultar Remitos Autorizador** 

Este método permite obtener los remitos generados donde la CUIT autenticada figura como Titular o Depositario, que debe autorizar la emisión de los mismos. La consulta debe indicar el rol del autorizador, Titular o Depositario, y el estado de la autorización por el cual se consulta: pendiente, autorizado o rechazado. Además la consulta puede especificar opcionalmente los filtros siguientes: 

- Cuit Emisor: permite filtrar por la CUIT del ciudadano que figure como emisor del remito. 

- Rango de fechas: permite indicar un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Este dato sólo se toma para filtrar aquellos remitos ya procesados (autorizados o rechazados) considerando la fecha del proceso. 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n-ésima página repitiendo los mismos parámetros de búsqueda. 

De existir datos para los filtros especificados, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, 

**_Consultar Remitos AutorizadorConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. 

La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método _consultarRemito_ . 

#### **2.5.13.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0084-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0084-06.png)


Donde: 

**<mark><consultarRemitosAutorizadorRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarRemitosAutorizadorRequestType.</mark>** <mark>Contiene los datos necesarios para la consulta.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|rolAutorizador|Rol por el cual la CUIT autenticada<br>está involucrada como Autorizador<br>de un remito:<br>TIT: Titular<br>DEP: Depositario|S|RolAutorizador<br>SimpleType|
|estadoAutorizacion|Estado o resultado de la autorización<br>por el cual se desea consultar:<br>PE: Pendientes<br>AU: Autorizados<br>RE: Rechazados|S|EstadoAutorizacion<br>SimpleType|



**_Consultar Remitos AutorizadorConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|rangoFechas|Fecha desde y hasta que indica el<br>rango a consultar. El período no<br>puede exceder los 31 días y debe<br>pertenecer a un mismo año<br>calendario.|N|RangoFechasType|
|cuitEmisor|CUIT del emisor del remito|N|CuitSimpleType|
|nroPagina|Numero de página para obtener más<br>resultados de una misma búsqueda|N|short|



<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosEmisorRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> <rangoFechas> <fechaDesde> **date** </fechaDesde> <fechaHasta> **date** </fechaHasta> </rangoFechas> <puntoEmision> **<u>PuntoEmisionSimpleType</u>** <u></puntoEmision></u> <!--Optional:--> <tipoComprobante> **short** </tipoComprobante> <!--Optional:--> <estado> **<u>EstadoRemitoSimpleType</u>** </estado> <!--Optional:--> <nroPagina> **short** </nroPagina> </rem:consultarRemitosEmisorRequest> </soapenv:Body> </soapenv:Envelope> 

#### **2.5.13.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0085-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0085-06.png)


**_Consultar Remitos ReceptorConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

Donde: 

**<mark><consultarRemitosAutorizadorResponse></mark>** <mark>es del tipo</mark> **<mark>ConsultarRemitosResponseType</mark>** <mark>que contiene un elemento consultarRemitosReturn del tipo</mark> **<u><mark>ConsultarRemitosReturnType</mark></u>** 

### **2.5.14 Consultar Remitos Receptor** 

Este método permite obtener los remitos generados donde la CUIT autenticada figura como Receptor del mismo. La consulta debe indicar el estado de la recepción por el cual se consulta: pendiente de registrar la recepción, aceptado totalmente, aceptado parcialmente o no aceptado. Además la consulta puede especificar opcionalmente los filtros siguientes: 

- Cuit Emisor: permite filtrar por la CUIT del ciudadano que figure como emisor del remito. 

- Rango de fechas: permite indicar un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Este dato sólo se toma para filtrar aquellos remitos ya recibidos (aceptados o rechazados) considerando la fecha de recepción informada. 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n-ésima página repitiendo los mismos parámetros de búsqueda. 

De existir datos para los filtros especificados, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. 

La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método _consultarRemito_ . 

#### **2.5.14.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0086-12.png)


**_Consultar Remitos ReceptorConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0087-01.png)


Donde: 

**<mark><consultarRemitosReceptorRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarRemitosReceptorRequestType.</mark>** <mark>Contiene los datos necesarios para la consulta.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente<br>a la autenticación|S|AuthRequestType|
|estadoRecepcion|Estado o resultado de la<br>recepción por el cual se desea<br>consultar:<br>PEN: Pendientes<br>ACE: Aceptados totalmente<br>ACP: Aceptados Parcialmente<br>REC: Rechazados (totalmente)|S|EstadoRecepcionSimpleType|
|rangoFechas|Fecha desde y hasta que indica<br>el rango a consultar. El período<br>no puede exceder los 31 días y<br>debe pertenecer a un mismo<br>año calendario.|N|RangoFechasType|
|cuitEmisor|CUIT del emisor del remito|N|CuitSimpleType|
|nroPagina|Numero de página para<br>obtener más resultados de una<br>misma búsqueda|N|short|



<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosReceptorRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> 

**_Consultar Estados de un RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

<estadoRecepcion> **<u>EstadoRecepcionSimpleType</u>** </estadoRecepcion> <!--Optional:--> <cuitEmisor> **<u>CuitSimpleType</u>** <u></cuitEmisor></u> <!--Optional:--> <rangoFechas> <fechaDesde> **date** </fechaDesde> <fechaHasta> **date** </fechaHasta> </rangoFechas> <!--Optional:--> <nroPagina> **short** </nroPagina> </rem:consultarRemitosReceptorRequest> </soapenv:Body> </soapenv:Envelope> 

#### **2.5.14.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0088-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0088-05.png)


Donde: 

**<mark><consultarRemitosReceptorResponse></mark>** <mark>es del tipo</mark> **<mark>ConsultarRemitosResponseType</mark>** <mark>que contiene un elemento consultarRemitosReturn del tipo</mark> **<u><mark>ConsultarRemitosReturnType</mark></u>** 

### **2.5.15 Consultar Estados de un Remito** 

Este método permite obtener los estados por los cuales pasó un remito generado. La consulta se puede realizar por una de las tres maneras siguientes: 

- Por el código informado por AFIP al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

**_Consultar Estados de un RemitoConsultar ProvinciasTratamiento de_** 

**_observaciones validaciones del negocio._** 

- Por los datos del comprobante emitido: cuit del emisor, tipo de comprobante, punto de emisión y número de comprobante 

#### **2.5.15.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0089-05.png)


Donde: 

**<mark><consultarEstadosRemitoRequest></mark>** <mark>es del tipo</mark> **<u><mark>ConsultarRemitoRequestType.</mark></u>** <mark>Contiene los datos necesarios para la consulta.</mark> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarEstadosRemitoRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> <!--Optional:--> <codRemito> **long** </codRemito> <!--Optional:--> <idReq> **<u>IdReqSimpleType</u>** </idReq> <!--Optional:--> <cuitEmisor> **<u>CuitSimpleType</u>** <u></cuitEmisor></u> <!--Optional:--> <tipoComprobante> **short** </tipoComprobante> <!--Optional:--> <puntoEmision> **<u>PuntoEmisionSimpleType</u>** <u></puntoEmision></u> <!--Optional:--> <nroComprobante> **<u>NumeroRemitoSimpleType</u>** <u></nroComprobante></u> </rem:consultarEstadosRemitoRequest> 

**_Consultar Estados de un RemitoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

</soapenv:Body> </soapenv:Envelope> 

#### **2.5.15.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0090-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0090-05.png)


Donde: 

**<mark><consultarEstadosRemitoResponse></mark>** <mark>es del tipo</mark> **<mark>ConsultarEstadosRemitoResponseType</mark>** <mark>que contiene un elemento consultarRemitoReturn del tipo</mark> **<mark>ConsultarEstadosRemitoReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>AFIP que identifica el<br>remito consultado|N|long|
|arrayEstados|Arreglo con los<br>estados por los cuales<br>pasó el remito<br>consultado|N|ArrayInfoEstadosRemitoType|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



**_Consultar Códigos DomicilioConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.16 Consultar Códigos Domicilio** 

Este método permite obtener los códigos para identificar los domicilios registrados ante esta Administración que posee la CUIT. 

Todos los códigos corresponderán a los domicilios comerciales, excepto el indicado con código 0 (cero) que será el domicilio fiscal. 

#### **2.5.16.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0091-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0091-07.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarCodigosDomicilioRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> <cuitTitularDomicilio> **<u>CuitSimpleType</u>** <u></cuitTitularDomicilio></u> </rem:consultarCodigosDomicilioRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**_Consultar Códigos DomicilioConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

**<mark><consultarCodigosDomicilioRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarCodigosDomicilioRequestType.</mark>** <mark>Contiene los datos necesarios para la consulta.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la autenticación|S|AuthType|
|cuitTitularDomicilio|Cuit del destinatario o<br>depositario|S|CuitSimpleType|



#### **2.5.16.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0092-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0092-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0092-07.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarCodigosDomicilioResponse> <consultarCodigosDomicilioReturn> <!--Optional:--> <arrayDomicilios> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayDomicilios> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> 

**_Consultar Códigos DomicilioConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

<descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarCodigosDomicilioReturn> </rem:consultarCodigosDomicilioResponse> </soapenv:Body> </soapenv:Envelope> 

###### Donde: 

**<mark><consultarCodigosDomicilioResponse></mark>** <mark>es del tipo</mark> **<mark><ConsultarCodigosDomicilioResponseType></mark>** <mark>que  contiene el elemento consultarCodigosDomicilioReturn del tipo</mark> **<mark>ConsultarCodigosDomicilioReturnType</mark>** <mark>que contiene los siguientes elementos</mark> 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayDomicilios|Contiene<br>los<br>datos<br>correspondientes<br>a los domicilios|N|ArrayCodigosDescripcionesType|
|arrayErrores|Detalla el o los<br>motivos por los<br>que no se pudo<br>realizar<br>la<br>consulta<br>del<br>grupo indicado|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si<br>el<br>request<br>presenta<br>errores<br>de formato (tags<br>inválidos,<br>sin<br>cerrar, datos que<br>no<br>corresponden<br>al tipo de dato del<br>elemento, etc), en<br>este<br>array<br>se<br>detallan<br>dichos<br>errores|N|ArrayCodigosDescripcionStringType|



**_Consultar Puntos de EmisiónConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.17 Consultar Puntos de Emisión** 

Este método permite obtener los Puntos de Emision que posee la CUIT representada. 

#### **2.5.17.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0094-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0094-06.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPuntosEmisionRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> </rem:consultarPuntosEmisionRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><consultarPuntosEmisionRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarPuntosEmisionRequestType.</mark>** <mark>Contiene los datos necesarios para la consulta.</mark> 

|**Campo /**|**Descripción**|**Oblig.**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a<br>la autenticación|S|AuthType|



**_Consultar Puntos de EmisiónConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

#### **2.5.17.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0095-03.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0095-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0095-05.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPuntosEmisionResponse> <consultarPuntosEmisionReturn> <!--Optional:--> <arrayPuntosEmision> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayPuntosEmision> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarPuntosEmisionReturn> </rem:consultarPuntosEmisionResponse> </soapenv:Body> </soapenv:Envelope> 

**_Consultar Tipos ComprobanteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

Donde: 

**<mark><consultarPuntosEmisionResponse></mark>** <mark>es del tipo</mark> **<mark>ConsultarPuntosEmisionResponseType</mark>** <mark>que contiene un elemento consultarPuntosEmisionReturn del tipo</mark> **<mark>ConsultarPuntosEmisionReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayPuntosEmision|Codigo y la dirección del<br>los puntos de emisión<br>que<br>posee<br>la<br>CUIT<br>representada.|S|ArrayCodigosDescripcionType|
|arrayErrores|Si<br>la<br>solicitud<br>fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigosDescripcionType|
|arrayErroresFormato|Si<br>el<br>request<br>presenta<br>errores de formato (tags<br>inválidos, sin cerrar, datos<br>que no corresponden al tipo<br>de dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



### **2.5.18 Consultar Tipos Comprobante** 

Este método permite obtener los códigos y la descripción para cada tipo de comprobante. 

#### **2.5.18.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0096-08.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0096-09.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> 

**_Consultar Tipos ComprobanteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

<soapenv:Body> <rem:consultarTiposComprobanteRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> </rem:consultarTiposComprobanteRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><authRequest></mark>** <mark>es del tipo</mark> **<u><mark>AuthType.</mark></u>** <mark>Contiene la información referente a la autenticación</mark> 

#### **1.1.1.1 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0097-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0097-07.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0097-08.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPuntosEmisionResponse> <consultarPuntosEmisionReturn> <!--Optional:--> <arrayPuntosEmision> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayPuntosEmision> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> 

**_Consultar Tipos ComprobanteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

<codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarPuntosEmisionReturn> </rem:consultarPuntosEmisionResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><consultarTiposComprobanteResponse></mark>** <mark>es del tipo</mark> **<mark><ConsultarTiposComprobanteResponseType></mark>** <mark>que  contiene el elemento consultarTiposComprobanteReturn del tipo</mark> **<mark>ConsultarTiposComprobanteReturnType</mark>** <u><mark>que contiene los siguientes elementos</mark></u> 

|**Campo**|**Descripción**|**Obli**<br>**g**|**Tipo**|**Lon**<br>**g**|
|---|---|---|---|---|
|arrayTiposComprobant<br>e|Contiene<br>los<br>datos<br>correspondiente<br>s a los tipos de<br>comprobante.|N|ArrayCodigosDescripcionesStringTyp<br>e|--|
|arrayErroresFormato|Si<br>el<br>request<br>presenta<br>errores<br>de formato (tags<br>inválidos,<br>sin<br>cerrar, datos que<br>no<br>corresponden<br>al tipo de dato del<br>elemento, etc), en<br>este<br>array<br>se<br>detallan<br>dichos<br>errores|N|ArrayCodigosDescripcionStringType|--|



**_Consultar Tipos ContingenciaConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.19 Consultar Tipos Contingencia** 

Este método permite obtener los códigos y la descripción para cada tipo de contingencia que puede reportar. 

#### **2.5.19.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0099-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0099-06.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposContingenciaRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> </rem:consultarTiposContingenciaRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><authRequest></mark>** <mark>es del tipo</mark> **<u><mark>AuthType.</mark></u>** <mark>Contiene la información referente a la autenticación</mark> 

#### **1.1.1.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0099-12.png)


**_Consultar Tipos ContingenciaConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0100-01.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0100-02.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposContingenciaResponse> <consultarTiposContingenciaReturn> <!--Optional:--> <arrayTiposContingencia> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayTiposContingencia> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarTiposContingenciaReturn> </rem:consultarTiposContingenciaResponse> </soapenv:Body> </soapenv:Envelope> 

<u>Donde:</u> 

**<mark><consultarTiposContingenciaResponse></mark>** <mark>es del tipo</mark> **<mark>ConsultarTiposContingenciaResponseType</mark>** <mark>que contiene un elemento consultarTiposContingenciaReturn del tipo</mark> **<mark>ConsultarTiposContingenciaReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayTiposContingencia|Codigo y descripción de<br>los<br>tipos<br>de<br>contingencia|S|ArrayCodigosDescripcionType|



**_Consultar Tipos ContingenciaConsultar ProvinciasTratamiento de_** 

**_observaciones validaciones del negocio._** 

|arrayErrores|Si<br>la<br>solicitud<br>fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigosDescripcionType|
|---|---|---|---|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos,<br>sin<br>cerrar,<br>datos<br>que<br>no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



**_Consultar Tipos Categoría EmisorConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.20 Consultar Tipos Categoría Emisor** 

Este método permite obtener los códigos y la descripción de los tipos de categorías de emisor. 

#### **2.5.20.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0102-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0102-06.png)


Donde: 

**<mark><authRequest></mark>** <mark>es del tipo</mark> **<u><mark>AuthType.</mark></u>** <mark>Contiene la información referente a la autenticación</mark> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposCategoriaEmisorRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> </rem:consultarTiposCategoriaEmisorRequest> </soapenv:Body> </soapenv:Envelope> 

**_Consultar Tipos Categoría EmisorConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

#### **1.1.1.3 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0103-03.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0103-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0103-05.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposCategoriaEmisorResponse> <consultarCategoriasEmisorReturn> <!--Optional:--> <arrayCategoriasEmisor> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayCategoriasEmisor> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarCategoriasEmisorReturn> </rem:consultarTiposCategoriaEmisorResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><consultarTiposCategoriasEmisorResponse></mark>** <mark>es del tipo</mark> **<mark>ConsultarTiposCategoriasEmisorResponseType</mark>** <mark>que contiene un elemento consultarTiposContingenciaReturn del tipo</mark> **<mark>ConsultarTiposCategoriaEmisorReturnType</mark>** 

**_Consultar Tipos Categoría EmisorConsultar ProvinciasTratamiento de_** 

**_observaciones validaciones del negocio._** 

|**Campo**|**Descripción**|**Oblig**|<br>**Tipo**|
|---|---|---|---|
|arrayCategoriasEmisor|Codigo y descripción de<br>los tipos de categorías<br>del emisor|S|ArrayCodigosDescripcionType|
|arrayErroresFormato|Si<br>el<br>request<br>presenta<br>errores de formato (tags<br>inválidos, sin cerrar, datos<br>que no corresponden al<br>tipo de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescripcionStringType|



**_Consultar Tipos Categoría ReceptorConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.21 Consultar Tipos Categoría Receptor** 

Este método permite obtener los códigos y la descripción de los tipos de categorías de receptor. 

#### **2.5.21.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0105-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0105-06.png)


Donde: 

**<mark><authRequest></mark>** <mark>es del tipo</mark> **<u><mark>AuthType.</mark></u>** <mark>Contiene la información referente a la autenticación</mark> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposCategoriaReceptorRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> </rem:consultarTiposCategoriaReceptorRequest> </soapenv:Body> </soapenv:Envelope> 

#### **1.1.1.4 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0105-12.png)


**_Consultar Tipos Categoría ReceptorConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0106-01.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0106-02.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposCategoriaReceptorResponse> <consultarCategoriasReceptorReturn> <!--Optional:--> <arrayCategoriasReceptor> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayCategoriasReceptor> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarCategoriasReceptorReturn> </rem:consultarTiposCategoriaReceptorResponse> </soapenv:Body> </soapenv:Envelope> 

<u>Donde:</u> 

**<mark><consultarTiposCategoriaReceptorResponse></mark>** <mark>es del tipo</mark> **<mark>ConsultarCategoriasReceptorResponseType</mark>** <mark>que contiene un elemento consultarTiposContingenciaReturn del tipo</mark> **<mark>ConsultarCategoriasReceptorReturnType</mark>** 

|**Campo**|**Descr**|**ipción**|**Oblig**|**Tipo**|
|---|---|---|---|---|
|arrayCategoriasReceptor|Codigo y<br>de<br>los<br>categorías<br>receptor|descripción<br>tipos<br>de<br> <br>del|S|ArrayCodigosDescripcionType|



**_Consultar Tipos EstadoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

||Si el request presenta<br>errores de formato (tags<br>inválidos,<br>sin<br>cerrar,|||
|---|---|---|---|
|arrayErroresFormato|datos<br>que<br>no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



### **2.5.22 Consultar Tipos Estado** 

Este método permite obtener los códigos y la descripción de los estados posibles en los que puede estar un remito cárnico. 

#### **2.5.22.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0107-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0107-07.png)


Donde: 

**<mark><authRequest></mark>** <mark>es del tipo</mark> **<u><mark>AuthType.</mark></u>** <mark>Contiene la información referente a la autenticación</mark> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEstadoRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> </rem:consultarTiposEstadoRequest> </soapenv:Body> </soapenv:Envelope> 

**_Consultar Tipos EstadoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

#### **1.1.1.5 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0108-03.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0108-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0108-05.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEstadoResponse> <!--Optional:--> <consultarTiposEstadoReturn> <!--Optional:--> <arrayTiposEstado> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo **string** codigo> <descripcion **string** descripcion> </codigoDescripcionString> </arrayTiposEstado> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarTiposEstadoReturn> </rem:consultarTiposEstadoResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><consultarTiposEstadoResponse></mark>** <mark>es del tipo</mark> **<mark><ConsultarTiposEstadoResponseType></mark>** <mark>que  contiene el elemento consultarTiposEstadoReturn del tipo</mark> **<mark>ConsultarTiposEstadoReturnType</mark>** <mark>que contiene los siguientes elementos</mark> 

**_Consultar Tipos EstadoConsultar ProvinciasTratamiento de observaciones_** 

###### **_validaciones del negocio._** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayTiposEstado|Contiene<br>los<br>datos<br>correspondientes<br>a los tipos de<br>estados<br>del<br>remito.|N|ArrayCodigosDescripcionesStringType|--|
|arrayErroresFormato|Si<br>el<br>request<br>presenta<br>errores<br>de formato (tags<br>inválidos,<br>sin<br>cerrar, datos que<br>no<br>corresponden<br>al tipo de dato del<br>elemento, etc), en<br>este<br>array<br>se<br>detallan<br>dichos<br>errores|N|ArrayCodigosDescripcionStringType|--|



**_Consultar Grupos CarneConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.23 Consultar Grupos Carne** 

Este método permite obtener los códigos y la descripción de los Grupos en los que se encuentran asociados los distintos tipos de cortes de carne. 

#### **2.5.23.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0110-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0110-06.png)


Donde: 

**<mark><auth></mark>** <mark>es del tipo</mark> **<u><mark>AuthType.</mark></u>** <mark>Contiene la información referente a la autenticación</mark> 

###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarGruposCarneRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> </rem:consultarGruposCarneRequest> </soapenv:Body> </soapenv:Envelope> 

#### **1.1.1.6 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0110-13.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0110-14.png)


**_Consultar Grupos CarneConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0111-01.png)


Donde: 

**<mark><consultarGruposCarneResponse></mark>** <mark>es del tipo</mark> **<mark><ConsultarGruposCarneType></mark>** <mark>que contiene el elemento consultarGruposCarneReturn del tipo</mark> **<mark>ConsultarGruposCarneReturnType</mark>** <u><mark>que contiene los siguientes elementos</mark></u> 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayGruposCarne|Contiene<br>los<br>datos<br>correspondientes<br>a los Grupos de<br>tipos de corte de<br>carne.|N|ArrayCodigosDescripcionesStringType|--|
|arrayErroresFormato|Si<br>el<br>request<br>presenta<br>errores<br>de formato (tags<br>inválidos,<br>sin<br>cerrar, datos que<br>no<br>corresponden<br>al tipo de dato del<br>elemento, etc), en<br>este<br>array<br>se<br>detallan<br>dichos<br>errores|N|ArrayCodigosDescripcionStringType|--|



<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarGruposCarneResponse> <consultarGruposCarneReturn> <!--Optional:--> <arrayGruposCarne> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayGruposCarne> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> 

**_Consultar Grupos CarneConsultar ProvinciasTratamiento de observaciones_** 

**_validaciones del negocio._** 

</arrayErroresFormato> </consultarGruposCarneReturn> </rem:consultarGruposCarneResponse> </soapenv:Body> </soapenv:Envelope> 

**_Consultar Tipos CarneConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.24 Consultar Tipos Carne** 

Este método permite obtener los códigos y la descripción de los Tipos de corte de carne. 

#### **2.5.24.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0113-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0113-06.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposCarneRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> <codGrupoCarne> **string** </codGrupoCarne> </rem:consultarTiposCarneRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><consultarTiposCarneRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarTiposCarneRequestType.</mark>** <mark>Contiene los datos necesarios para la consulta.</mark> 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la|S|AuthType|



**_Consultar Tipos CarneConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
||autenticación|||
|codGrupoCarne|Codigo del grupo de<br>carne para el que se<br>quiere consultar los<br>tipos de corte de carne|S|string|



#### **1.1.1.7 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0114-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0114-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0114-06.png)


Donde: 

**<mark><consultarTiposCarneResponse></mark>** <mark>es del tipo</mark> **<mark><ConsultarTiposCarneType></mark>** <mark>que contiene el elemento consultarTiposCarneReturn del tipo</mark> **<mark>ConsultarTiposCarneReturnType</mark>** <u><mark>que contiene los siguientes elementos</mark></u> 

|**Campo**|**Descripción**|**Oblig**|<br>**Tipo**|
|---|---|---|---|
|arrayTiposCarne|Contiene<br>los<br>datos<br>correspondientes<br>a los Grupos de<br>tipos de corte de<br>carne.|N|ArrayCodigosDescripcionesStringType|
|arrayErrores|Detalla el o los<br>motivos por los<br>que no se pudo<br>realizar<br>la<br>consulta<br>del<br>grupo indicado|N|ArrayCodigosDescripcionesType|



**_Consultar Tipos CarneConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|arrayErroresFormato|Si<br>el<br>request<br>presenta<br>errores<br>de formato (tags<br>inválidos,<br>sin<br>cerrar, datos que<br>no<br>corresponden<br>al tipo de dato del<br>elemento, etc), en<br>este<br>array<br>se<br>detallan<br>dichos<br>errores|N|ArrayCodigosDescripcionStringType|
|---|---|---|---|



<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposCarneResponse> <consultarTiposCarneReturn> <!--Optional:--> <arrayTiposCarne> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayTiposCarne> <!--Optional:--> <arrayErrores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarTiposCarneReturn> </rem:consultarTiposCarneResponse> </soapenv:Body> </soapenv:Envelope> 

**_DummyConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.25 Dummy** 

Permite verificar el funcionamiento del presente WS. 

#### **2.5.25.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
   <soapenv:Header/>
   <soapenv:Body/>
</soapenv:Envelope>
```

#### **2.5.25.2 Mensaje de Respuesta** 

Retorna el resultado de la verificación de los elementos principales de infraestructura del servicio. 

**Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0116-09.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0116-10.png)


`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <tab:dummyResponse> <return> <appserver>` **string** `</appserver> <authserver>` **string** `</authserver> <dbserver>` **string** `</dbserver> </return> </tab:dummyResponse> </soapenv:Body> </soapenv:Envelope>` 

Donde: 

**<mark><dummyResponse></mark>** <mark>detalla el resultado de la validación, contiene los siguientes campos:</mark> 

###### **<dummyResponse>** 

**_DummyConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo/Grupo**|**Detalle**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|appserver|Servidor de aplicaciones|S|string|
|authserver|Servidor de base de datos|S|string|
|dbserver|Servidor de autenticacion|S|string|



#### **2.5.25.3 Ejemplo para “Dummy”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
   <soapenv:Header/>
   <soapenv:Body/>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://ar.gob.afip.wsremcarne/RemCarneService/">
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

**_Generar Remito no CategorizadoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.26 Generar Remito no Categorizado** 

Mediante este método se podrán informar los datos necesarios para la generación de un remito nuevo emitido hacia un receptor que no posee CUIT/CUIL/CDI. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se genera el remito según los datos informados. Si el Emisor no es el Titular de la Mercadería el remito quedará Pendiente de Autorizar por el Titular. Si el Emisor es el Titular y la mercadería se remite desde un depósito de un tercero el remito quedará Pendiente de Autorizar por el Depositario. Si el Emisor es Titular de la Mercadería y se remite desde un depósito propio el remito será Emitido. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la generación. 

- Una vez emitido el remito, y luego del plazo de vigencia del mismo, éste quedará automáticamente aceptado. 

#### **2.5.26.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0118-09.png)


###### **_Generar Remito no CategorizadoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0119-01.png)


`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRecNoCategRequest> <authRequest> <token>` **String** `</token> <sign>` **String** `</sign> <cuitRepresentada>` **CuitSimpleType** `</cuitRepresentada> </authRequest> <idReq>` **IdReqSimpleType** `</idReq> <remito> <tipoMovimiento>` **TipoMovimientoSimpleType** `</tipoMovimiento> <!--Optional:--> <categoriaEmisor>` **consultarTiposCategoriaEmisor** `</categoriaEmisor> <!--Optional:--> <puntoEmision>` **PuntoEmisionSimpleType** `</puntoEmision> <!--Optional:--> <cuitTitularMercaderia>` **CuitSimpleType** `</cuitTitularMercaderia> <!--Optional:--> <cuitDepositario>` **CuitSimpleType** `</cuitDepositario>` 

**_Generar Remito no CategorizadoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

`<!--Optional:--> <codDomOrigen>` **long** `</codDomOrigen> <!--Optional:--> <tipoReceptor>` **TipoReceptorSimpleType** `</tipoReceptor> <!--Optional:--> <categoriaReceptor>` **short** `</categoriaReceptor> <documentoReceptor>` **long** `</documentoReceptor> <denomReceptor>` **String** `</denomReceptor> <domDestinoCalle>` **String** `</domDestinoCalle> <domDestinoNumero>` **String** `</domDestinoNumero> <domDestinoCp>` **String** `</domDestinoCp> <domDestinoLoc>` **String** `</domDestinoLoc> <domDestinoIdPcia>` **int** `</domDestinoIdPcia> <!--Optional:--> <viaje> <cuitTransportista>` **CuitSimpleType** `</cuitTransportista> <!--Optional:--> <cuitConductor>` **CuitSimpleType** `</cuitConductor> <fechaInicioViaje>` **date** `</fechaInicioViaje> <distanciaKm>` **decimal** `</distanciaKm> <vehiculo> <dominioVehiculo>` **String** `</dominioVehiculo> <!--Optional:--> <dominioAcoplado>` **String** `</dominioAcoplado> </vehiculo> </viaje> <arrayMercaderias> <!--1 or more repetitions:--> <mercaderia> <orden>` **OrdenSimpleType** `</orden> <codTipoProd>` **String** `</codTipoProd> <!--Optional:--> <tropa>` **tropaSimpleType** `</tropa> <!--Optional:--> <kilos>` **Decimal** `</kilos> <!--Optional:--> <unidades>` **Decimal** `</unidades> <!--Optional:--> <kilosRec>` **Decimal** `</kilosRec> <!--Optional:--> <unidadesRec>` **Decimal** `</unidadesRec> </mercaderia> </arrayMercaderias> <!--Optional:--> <codRemRedestinado>` **long** `</codRemRedestinado> </remito> </rem:generarRemitoRecNoCategRequest> </soapenv:Body> </soapenv:Envelope>` 

**_Generar Remito no CategorizadoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

Donde: 

**<mark><generarRemitoRecNoCategRequest></mark>** <mark>es del tipo</mark> **<mark>GenerarRemitoRecNoCategRequestType.</mark>** <mark>Contiene los datos necesarios para la consulta.</mark> 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|authRequest|Contiene información referida<br>a la autenticación|S|AuthRequestType|--|
|idReq|Número que utiliza el cliente<br>para identificar de manera<br>única el pedido de generación<br>del remito, el mismo debe ser<br>único por Punto de Emisión.<br>Su principal uso es evitar la<br>generación repetida ante un<br>envío por error del mismo<br>comprobante.|S|IdReqSimpleType|--|
|remito|Contiene los datos necesarios<br>para iniciar la generación del<br>Remito|S|RemitoType|--|



###### **2.5.26.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0121-06.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0121-07.png)


**_Generar Remito no CategorizadoConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0122-01.png)


Donde: 

**<mark><GenerarRemitoRecNoCategResponse></mark>** <mark>es del tipo</mark> **<mark><GenerarRemitoRecNoCategResponseType></mark>** <mark>que  contiene el elemento</mark> <u><mark>generarRemitoReturn del tipo RemitoReturnType que contiene los siguientes elementos</mark></u> 

|**Campo**|**Descripción**|**Oblig**|<br>**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>AFIP para identificar<br>el<br>remito<br>autorizado/denegado|N|long|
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

- Supera todas las validaciones, se genera el remito según los datos informados. Si el Emisor no es el Titular de la Mercadería el remito quedará Pendiente de Autorizar por el Titular. Si el Emisor es el Titular y la mercadería se remite desde un depósito de un tercero el remito quedará Pendiente de Autorizar por el Depositario. Si el Emisor es Titular de la Mercadería y se remite desde un depósito propio el remito será Emitido. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la generación. 

- Una vez emitido el remito, y luego del plazo de vigencia del mismo, éste quedará automáticamente aceptado. 

#### **2.5.27.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0123-09.png)


**_Generar Remito no Categorizado ImporteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0124-01.png)


Donde: 

**<mark><generarRemitoRecNoCategImporteRequest></mark>** <mark>es del tipo</mark> **<mark>GenerarRemitoRecNoCategImporteRequestType.</mark>** <mark>Contiene los datos necesarios para la consulta.</mark> 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|authRequest|Contiene información<br>referida a la autenticación|S|AuthRequestType|--|
|idReq|Número que utiliza el<br>cliente para identificar de<br>manera única el pedido de<br>generación del remito, el<br>mismo debe ser único por<br>Punto de Emisión. Su<br>principal uso es evitar la<br>generación repetida ante<br>un envío por error del<br>mismo comprobante.|S|IdReqSimpleType|--|
|remito|Contiene los datos<br>necesarios para iniciar la<br>generación del Remito|S|RemitoNoCategImporteType|--|



**_Generar Remito no Categorizado ImporteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

###### **Request Completo** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/">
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
               <!--1 or more repetitions:-->
               <mercaderia>
                  <orden>?</orden>
                  <codTipoProd>?</codTipoProd>
                  <!--Optional:-->
                  <tropa>?</tropa>
```

**_Generar Remito no Categorizado ImporteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

```
                  <!--Optional:-->
                  <kilos>?</kilos>
                  <!--Optional:-->
                  <unidades>?</unidades>
                  <!--Optional:-->
                  <kilosRec>?</kilosRec>
                  <!--Optional:-->
                  <unidadesRec>?</unidadesRec>
               </mercaderia>
            </arrayMercaderias>
            <!--Optional:-->
            <codRemRedestinado>?</codRemRedestinado>
            <!--Optional:-->
            <importeCot>?</importeCot>
         </remito>
      </rem:generarRemitoRecNoCategImporteRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

###### **2.5.27.2 Mensaje de Respuesta** 

**Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0126-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0126-05.png)


Donde: 

**_Consultar Remito ImporteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

**<mark><GenerarRemitoRecNoCategImporteResponse></mark>** <mark>es del tipo</mark> **<mark><GenerarRemitoRecNoCategImporteResponseType></mark>** <mark>que  contiene el elemento</mark> <u><mark>generarRemitoReturn del tipo RemitoReturnType que contiene los siguientes elementos</mark></u> 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>AFIP para identificar<br>el<br>remito<br>autorizado/denegado|N|long|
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

- Por el código informado por AFIP al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

- Por los datos del comprobante emitido: cuit del emisor, tipo de comprobante, punto de emisión y número de comprobante 

#### **2.5.28.1 Mensaje de Solicitud** 

**Esquema** 

###### **_Consultar Remito ImporteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0128-01.png)


Donde: 

**<mark><consultarRemitoImporteRequest></mark>** <mark>es del tipo</mark> **<u><mark>consultarRemitoImporteRequestType.</mark></u>** <mark>Contiene los datos necesarios para la consulta.</mark> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitoImporteRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **<u>CuitSimpleType</u>** <u></cuitRepresentada></u> </authRequest> <!--Optional:--> <codRemito> **long** </codRemito> <!--Optional:--> <idReq> **<u>IdReqSimpleType</u>** </idReq> <!--Optional:--> <cuitEmisor> **<u>CuitSimpleType</u>** <u></cuitEmisor></u> <!--Optional:--> <tipoComprobante> **short** </tipoComprobante> <!--Optional:--> <puntoEmision> **<u>PuntoEmisionSimpleType</u>** <u></puntoEmision></u> <!--Optional:--> <nroComprobante> **<u>NumeroRemitoSimpleType</u>** <u></nroComprobante></u> </rem:consultarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

**2.5.28.2 Mensaje de Respuesta** 

**Esquema** 

**_Consultar Remito ImporteConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0129-01.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0129-02.png)


Donde: 

**<mark><consultarRemitoImporteResponse></mark>** <mark>es del tipo</mark> **<mark>ConsultarRemitoImporteResponseType</mark>** <mark>que contiene un elemento consultarRemitoReturn del tipo</mark> **<u><mark>ConsultarRemitoReturnType</mark></u>** 

**_Consultar ProvinciasConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.29 Consultar Provincias** 

Mediante este metodo permite obtener los codigos y descripciones de las provincias. 

###### **2.5.29.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0130-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0130-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/">
```

```
   <soapenv:Header/>
```

```
   <soapenv:Body>
```

```
      <rem:consultarProvinciasRequest>
         <authRequest>
```

`<token>` **String** `</token>` 

`<sign>` **String** `</sign>` 

`<cuitRepresentada>` **<u>CuitSimpleType</u>** <u>`</cuitRepresentada>`</u> `</authRequest> </rem:consultarProvinciasRequest> </soapenv:Body> </soapenv:Envelope>` 

Donde: 

**<mark><consultarProvinciasRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarProvinciasRequestType.</mark>** <mark>Contiene los datos necesarios para la consulta.</mark> 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información|S|AuthRequestType|



**_Consultar ProvinciasConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
||referente a la<br>autenticación|||
|codGrupoCarne|Codigo del grupo de<br>carne para el que se<br>quiere consultar los<br>tipos de corte de carne|S|string|



###### **2.5.29.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0131-04.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0131-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0131-06.png)


Donde: 

**<mark><ConsultarProvinciasResponse></mark>** <mark>es del tipo</mark> **<mark><ConsultarProvinciasResponseType></mark>** <mark>que  contiene el elemento ConsultarProvinciasReturn del tipo</mark> **<mark>ConsultarProvinciasReturnType</mark>** <u><mark>que contiene los siguientes elementos</mark></u> 

**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

### **2.5.30 Consultar Receptores Válidos** 

Mediante este método permite obtener una lista de receptores que estan impedidos de recibir nuevos remitos 

###### **2.5.30.1 Mensaje de Solicitud** 

**Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0132-05.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0132-06.png)


`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremcarne/RemCarneService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarReceptoresValidosRequest> <authRequest> <token>` **String** `</token> <sign>` **String** `</sign> <cuitRepresentada>` **<u>CuitSimpleType</u>** <u>`</cuitRepresentada>`</u> `</authRequest> <arrayReceptores> <!--1 or more repetitions:--> <receptores> <cuitReceptor>` **<u>CuitSimpleType</u>** <u>`</cuitReceptor>`</u> `</receptores> </arrayReceptores>` 

**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

```
      </rem:consultarReceptoresValidosRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<mark><consultarReceptoresValidosRequest></mark>** <mark>es del tipo</mark> **<mark>consultarReceptoresValidosRequestType.</mark>** <mark>Contiene los datos necesarios para la consulta.</mark> 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthRequestType|
|cuitReceptor|Cuit/Cuil del receptor<br>a validar|S|CuitSimpleType|



#### **2.5.30.2 Mensaje de Respuesta** 

**Esquema** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0133-07.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0133-08.png)



![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0133-09.png)


**<u><mark>Campo Descripción Oblig Tipo</mark></u>** 

**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|resultado|Resultado de<br>la<br>actualización.<br>A: Aprobado,<br>O:<br>Observado,<br>R: Rechazado|S|ResultadoSimpleType|
|arrayObservaciones|Si la solicitud<br>fue<br>observada,<br>detalla el o<br>los motivos<br>de la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si la solicitud<br>fue<br>rechazada,<br>detalla el o<br>los motivos<br>que dieron<br>origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request<br>presenta<br>errores de<br>formato (tags<br>inválidos, sin<br>cerrar, datos<br>que no<br>corresponden<br>al tipo de dato<br>del elemento,<br>etc), en este<br>array se<br>detallan dichos<br>errores|N|ArrayCodigosDescripcionesStringType|



# **3 Definición de tipos de datos** 

## **_3.1 Simple Types_** 

|**Type**|**Tipo de dato**<br>**primitivo**|Restricción|
|---|---|---|
|AutorizacionSimpleType|string|**A**= aprueba el remito.<br>**D**= deniega el remito**.**|
|CuitSimpleType|long|Longitud 11.|
|DocumentoReceptorType|long|Longitud 8.|
|EstadoRecepcionSimpleType|string|**ACE**= remito aceptado totalmente (se<br>acepta toda la mercadería remitida)<br>**ACP**= remito aceptado parcialmente (se<br>acepta parte de la mercadería remitida)<br>**NAC**= remito no aceptado (no se acepta<br>nada delamercaderíaremitida)|
|EstadoRemitoSimpleType|string|Puede tomar valores de 3 caracteres. Se|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Type**|**Tipo de dato**<br>**primitivo**|Restricción|
|---|---|---|
|||obtienen con la consulta de Tipos Estado<br>Remito|
|IdReqSimpleType|long|Valor mínimo permitido 1<br>Valor máxpermitido 999999999999999|
|CantidadSimpleType|decimal|Valor mínimo permitido 0<br>Valor máxpermitido 999999.99|
|NumeroRemitoSimpleType|long|Puede tomar los valores comprendidos en el<br>intervalo desde 1 hasta 99999999|
|OrdenSimpleType|int|Valor mínimo permitido 1<br>Valor máxpermitido 9999|
|PuntoEmisionSimpleType|short|Puede tomar los valores comprendidos en el<br>intervalo desde1 hasta 99999|
|ResultadoSimpleType|string|**A**: Aprobado,<br>**O**: Observado,<br>**R**: Rechazado|
|RolAutorizadorSimpleType|string|Roles posibles para un autorizador<br>**TIT**= Titular<br>**DEP**= Depositario|
|Texto250SimpleType|string|Textohasta250 caracteres.|
|TipoMovimientoSimpleType|string|**ENV**: Envío Normal<br>**REP**: Reparto<br>**PLA**: Retiro en Planta<br>**RED**: Redestino|
|TipoReceptorSimpleType|string|**EM**: DEPOSITO EMISOR<br>**MI**: MERCADO INTERNO|
|TropaSimpleType|long|Puede tomar los valores comprendidos en el<br>intervalo desde1 hasta 9999999999.|
|ImporteCotType|string|Puede tomar valores numéricos decimales<br>de 13 enteros y 2 decimales max separados<br>por unpunto(.)|



## **_3.2 Complex Type_** 

**<mark>AuthRequestType.</mark>** <mark>Contiene la información referente a la autenticación</mark> 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0135-04.png)


**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el<br>WSAA|S|string|--|
|Sign|Signature devuelta por<br>el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente<br>representado|S|CuitSimpleType|11|



###### **<mark>ArrayCodigosDescripcionesType</mark>** <mark>es un array de elementos codigoDescripcion del tipo</mark> **<mark>CodigoDescripcionType</mark>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0136-03.png)


|**CodigoDescrip**|**cionType.**||||
|---|---|---|---|---|
|Campo / Grupo|Descripción|Obligatorio|Tipo|Longitud|
|Código|Indentificador del tipo que<br>representa|S|short|--|
|Descripción|Descripción del código|S|string|--|



###### **<mark>ArrayCodigosDescripcionesStringType</mark>** <mark>es un array de elementos codigoDescripcionString del tipo</mark> **<mark>CodigoDescripcionStringType</mark>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0136-06.png)


|**CodigoDescrip**|**cionStringType.**||||
|---|---|---|---|---|
|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|Código|Indentificador del tipo que<br>representa|S|string|--|
|Descripción|Descripción del código|S|string|--|



###### **<mark><Consultar</mark> RemitoRequest** **<mark>Type></mark>** 

###### **_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0137-01.png)


|**Campo / Grupo**|**Descripción**|**Obl.**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a<br>la autenticación|S|AuthType|
|codRemito|Codigo AFIP del remito que se<br>quiere consultar|N|long|
|idReq|Número del cliente que identifica<br>el remito a consultar|N|IdReqSimpleType|
|cuitEmisor|CUIT del emisor del remito que se<br>quiere consultar|N|CuitSimpleType|
|tipoComprobante|Codigo del tipos de comprobante<br>para remito cárnico 995|N|short|
|puntoEmision|Nro. del punto de emisión para el<br>que se consulta|N|PuntoEmisionSimpleType|
|nroComprobante|Nro. del comprobante emitido|N|NumeroRemitoSimpleType|



**<mark><Consultar</mark> RemitoImporteRequest** **<mark>Type></mark>** 

###### **_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0138-01.png)


|**Campo / Grupo**|**Descripción**|**Obl.**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a<br>la autenticación|S|AuthType|
|codRemito|Codigo AFIP del remito que se<br>quiere consultar|N|long|
|idReq|Número del cliente que identifica<br>el remito a consultar|N|IdReqSimpleType|
|cuitEmisor|CUIT del emisor del remito que se<br>quiere consultar|N|CuitSimpleType|
|tipoComprobante|Codigo del tipos de comprobante<br>para remito cárnico 995|N|short|
|puntoEmision|Nro. del punto de emisión para el<br>que se consulta|N|PuntoEmisionSimpleType|
|nroComprobante|Nro. del comprobante emitido|N|NumeroRemitoSimpleType|



###### **<mark><RemitoReturnType></mark>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0138-04.png)


**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto<br>por AFIP para<br>identificar el<br>remito<br>generado/emitido|N|long|
|tipoComprobante|Para remito<br>cárnico 995|N|short|
|puntoEmision|Numero del<br>punto de emisión|N|PuntoEmisionSimpleType|
|datosEmision|Datos de la<br>aprobación del<br>remito si de la<br>generación<br>resulta emitido|N|DatosEmisionType|
|estado|Estado en que<br>quedó generado<br>el remito|N|EstadoRemitoSimpleType|
||QR para imprimir<br>en el|||
|qr|comprobante en<br>caso de quedar<br>emitido el remito|N|Base64Binary|
|resultado|Resultado del<br>requerimiento.<br>A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|
|evento|Contiene, de<br>existir, un<br>anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si la solicitud fue<br>observada,<br>detalla el o los<br>motivos de la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si la solicitud fue<br>rechazada,<br>detalla el o los<br>motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo**|**Descripción**|**Oblig**|<br>**Tipo**|
|---|---|---|---|
|arrayErroresFormato|Si el request<br>presenta errores<br>de formato (tags<br>inválidos, sin<br>cerrar, datos que<br>no corresponden al<br>tipo de dato del<br>elemento, etc), en<br>este array se<br>detallan dichos<br>errores|N|ArrayCodigosDescripcionesStringType|



###### **<mark><Consultar</mark> RemitoReturn** **<mark>Type></mark>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0140-03.png)


|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|idReq|Codigo del<br>cliente para<br>identificar el<br>remito que<br>envía a<br>generar|N|IdReqSimpleType|
|remito|Datos del<br>remito que se<br>consulta|N|RemitoType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo**|**Descripción**|**Oblig**|<br>**Tipo**|
|---|---|---|---|
|qr|Imagen QR<br>para imprimir<br>en el<br>comprobante<br>en caso de<br>que el remito<br>esté emitido|N|Base64Binary|
|evento|Contiene, de<br>existir, un<br>anuncio<br>informativo<br>del sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si la solicitud<br>fue<br>observada,<br>detalla el o<br>los motivos<br>de la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si la solicitud<br>fue<br>rechazada,<br>detalla el o<br>los motivos<br>que dieron<br>origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request<br>presenta<br>errores de<br>formato (tags<br>inválidos, sin<br>cerrar, datos<br>que no<br>corresponden<br>al tipo de dato<br>del elemento,<br>etc), en este<br>array se<br>detallan dichos<br>errores|N|ArrayCodigosDescripcionesStringType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

###### **<mark><</mark> Remito** **<mark>Type></mark>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0142-02.png)


|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por AFIP<br>para identificar el remito<br>generado|N|long|
|tipoComprobante|Para remito cárnico siempre<br>será 995|S|Short|
|tipoMovimiento|Indica el movimiento que se<br>desea realizar.|S|TipoMovimientoSimpleType|
|categoríaEmisor|Tipo de categoría a la que<br>pertenece el Emisor|N|Short|
|puntoEmision|Numero del punto de<br>emisión|N|PuntoEmisionSimpleType|
|cuitTitularMercaderia|Cuit del dueño de la<br>mercadería|N|CuitSimpleType|
|cuitDepositario|Cuit del depositario de la<br>mercadería, para el caso de<br>que el envío se realice<br>desde un depósito que no<br>pertenece al emisor del<br>remito.|N|CuitSimpleType|
|tipoReceptor|Indica si el traslado es a|N|TipoReceptorSimpleType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

||otro domicilio del Emisor, o<br>a un Receptor del mercado<br>interno.|||
|---|---|---|---|
|categoríaReceptor|Tipo de categoría a la que<br>pertenece el Emisor|N|Short|
|cuitReceptor|Cuit del destinatario del<br>remito. Será obligatorio<br>excepto que el<br>tipoMovimiento sea “RP -<br>Reparto”|N|CuitSimpleType|
|codDomOrigen|Indica el código del<br>domicilio desde donde se<br>traslada la mercadería (Nro.<br>de Orden del Sistema<br>Registral). Es obligatorio<br>indicarlo al generar un<br>remito con domicilio de<br>origen de un Depositario. Si<br>se informa en 0 (cero) se<br>tomará el domicilio fiscal del<br>Depositario, de lo contrario<br>será el nro. de orden del<br>domicilio comercial.<br>Si la mercadería se traslada<br>desde el domicilio propio del<br>Emisor no es necesario<br>informarlo ya que se toma<br>el domicilio asociado al<br>Punto de Emisión. Para<br>obtener código domicilio<br>Depositario utilizar<br>consultarCodigosDomicilio<br>con Cuit correspondiente.|N|long|
|codDomDestino|Código del domicilio del<br>receptor (Nro. de Orden del<br>Sistema Registral). Será<br>obligatorio excepto que el<br>tipoMovimiento sea<br>“Reparto” o “Retiro en<br>Planta”. Para otro tipo de<br>movimiento, si se informa<br>en 0 (cero) se tomará el<br>domicilio fiscal del receptor,<br>de lo contrario será el nro.<br>de orden del domicilio<br>comercial. El código se<br>obtiene a través de<br>consultarCodigosDomicilio<br>con Cuit correspondiente.|N|long|
|viaje|Información agrupada de los<br>datos del viaje.|N|ViajeType|
|arrayMercaderias<br>estado|<br>Detalle de los ítems de<br>mercadería que conforman<br>el remito<br>Estado en que se encuentra|S<br>N|ArrayMercaderiasType<br>EstadoRemitoSimpleType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

||el remito|||
|---|---|---|---|
|datosEmision|Información generada<br>cuando el remito se<br>encuentra emitido|N|DatosEmisionType|
|codRemRedestinar|Código del remito que se<br>“redestina” con la<br>generación de este remito|N|long|
|arrayContingencias|Contingencias del remito|N|ArrayContingenciasType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

###### **<mark><</mark> RemitoNoCategImporte** **<mark>Type></mark>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0145-02.png)


|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|tipoMovimiento|Indica el movimiento que se<br>desea realizar.|S|TipoMovimientoSimpleType|
|categoríaEmisor|Tipo de categoría a la que<br>pertenece el Emisor|N|Short|
|puntoEmision|Numero del punto de<br>emisión|N|PuntoEmisionSimpleType|
|cuitTitularMercaderia|Cuit del dueño de la<br>mercadería|N|CuitSimpleType|
|cuitDepositario|Cuit del depositario de la<br>mercadería, para el caso de<br>que el envío se realice<br>desde un depósito que no|N|CuitSimpleType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

||pertenece al emisor del<br>remito.|||
|---|---|---|---|
|codDomOrigen|Indica el código del<br>domicilio desde donde se<br>traslada la mercadería (Nro.<br>de Orden del Sistema<br>Registral). Es obligatorio<br>indicarlo al generar un<br>remito con domicilio de<br>origen de un Depositario. Si<br>se informa en 0 (cero) se<br>tomará el domicilio fiscal del<br>Depositario, de lo contrario<br>será el nro. de orden del<br>domicilio comercial.<br>Si la mercadería se traslada<br>desde el domicilio propio del<br>Emisor no es necesario<br>informarlo ya que se toma<br>el domicilio asociado al<br>Punto de Emisión. Para<br>obtener código domicilio<br>Depositario utilizar<br>consultarCodigosDomicilio<br>con Cuit correspondiente.|N|long|
|tipoReceptor|Indica si el traslado es a<br>otro domicilio del Emisor, o<br>a un Receptor del mercado<br>interno.|N|TipoReceptorSimpleType|
|categoríaReceptor|Tipo de categoría a la que<br>pertenece el Emisor|N|Short|
|documentoReceptor|<br>Documento del destinatario<br>del remito. Será obligatorio<br>excepto que el<br>tipoMovimiento sea “RP -<br>Reparto”|N|DocumentoReceptorType|
|denomReceptor|???????????|N|long|
|domDestinoCalle|Indica la calle del destino|S|String|
|domDestinoNumero|Indica el numero de la calle del<br>destino|S|String|
|domDestinoCp|Indica el Cpdel destino|S|String|
|domDestinoLoc|Indica la localidad del destino<br>|S|String|
|domDestinoIdPcia|Debe indicar un id de provincia<br>dela TablaProvincias|S|int|



###### **_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|viaje|Información agrupada de los<br>datos del viaje.|N|ViajeType|
|---|---|---|---|
|arrayMercaderias|Detalle de los ítems de<br>mercadería que conforman<br>el remito|S|ArrayMercaderiasType|
|codRemRedestinar|Código del remito que se<br>“redestina” con la<br>generación de este remito|N|long|
|importeCot|Informa el importe cot para<br>ARBA|N|ImporteCotType|



###### **TablaProvincias** 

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

###### **<mark><RemitoImporteType></mark>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0148-02.png)


|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por AFIP<br>para identificar el remito<br>generado|N|long|
|tipoComprobante|Para remito cárnico siempre<br>será 995|S|Short|
|tipoMovimiento|Indica el movimiento que se<br>desea realizar.|S|TipoMovimientoSimpleType|
|categoríaEmisor|Tipo de categoría a la que<br>pertenece el Emisor|N|Short|
|puntoEmision|Numero del punto de<br>emisión|N|PuntoEmisionSimpleType|
|cuitTitularMercaderia|Cuit del dueño de la<br>mercadería|N|CuitSimpleType|
|cuitDepositario|Cuit del depositario de la<br>mercadería, para el caso de<br>que el envío se realice<br>desde un depósito que no<br>pertenece al emisor del<br>remito.|N|CuitSimpleType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|tipoReceptor|Indica si el traslado es a<br>otro domicilio del Emisor, o<br>a un Receptor del mercado<br>interno.<br>|N|TipoReceptorSimpleType|
|---|---|---|---|
|categoríaReceptor|Tipo de categoría a la que<br>pertenece el Emisor|N|Short|
|cuitReceptor|Cuit del destinatario del<br>remito. Será obligatorio<br>excepto que el<br>tipoMovimiento sea “RP -<br>Reparto”|N|CuitSimpleType|
|codDomOrigen|Indica el código del<br>domicilio desde donde se<br>traslada la mercadería (Nro.<br>de Orden del Sistema<br>Registral). Es obligatorio<br>indicarlo al generar un<br>remito con domicilio de<br>origen de un Depositario. Si<br>se informa en 0 (cero) se<br>tomará el domicilio fiscal del<br>Depositario, de lo contrario<br>será el nro. de orden del<br>domicilio comercial.<br>Si la mercadería se traslada<br>desde el domicilio propio del<br>Emisor no es necesario<br>informarlo ya que se toma<br>el domicilio asociado al<br>Punto de Emisión. Para<br>obtener código domicilio<br>Depositario utilizar<br>consultarCodigosDomicilio<br>con Cuit correspondiente.|N|long|
|codDomDestino|Código del domicilio del<br>receptor (Nro. de Orden del<br>Sistema Registral). Será<br>obligatorio excepto que el<br>tipoMovimiento sea<br>“Reparto” o “Retiro en<br>Planta”. Para otro tipo de<br>movimiento, si se informa<br>en 0 (cero) se tomará el<br>domicilio fiscal del receptor,<br>de lo contrario será el nro.<br>de orden del domicilio<br>comercial. El código se<br>obtiene a través de<br>consultarCodigosDomicilio<br>con Cuit correspondiente.|N|long|
|viaje|Información agrupada de los<br>datos del viaje.|N|ViajeType|
|arrayMercaderias|<br>Detalle de los ítems de<br>mercadería que conforman<br>el remito|S|ArrayMercaderiasType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|estado|Estado en que se encuentra<br>el remito|N|EstadoRemitoSimpleType|
|---|---|---|---|
|datosEmision|Información generada<br>cuando el remito se<br>encuentra emitido|N|DatosEmisionType|
|codRemRedestinar|Código del remito que se<br>“redestina” con la<br>generación de este remito|N|long|
|arrayContingencias|Contingencias del remito|N|ArrayContingenciasType|
|importeCot|Informa el importe cot para<br>ARBA|N|ImporteCotType|



###### **<mark><ConsultarRemitosReturnType></mark>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0150-03.png)


|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayRemitos|Arreglo con los<br>remitos que coinciden<br>con los parámetros de<br>la búsqueda|N|ArrayRemitosConsultaType|
|nroPagina|Numero de página<br>devuelta|N|short|
|hayMas|Indica si existen más<br>resultados posteriores<br>a los devueltos en<br>esta página|N|SiNoSimpleType|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

###### **<mark>ArrayRemitosConsultaType</mark>** <mark>es un array de elementos remitosConsulta del tipo</mark> **<u><mark>RemitoConsultaType</mark></u>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0151-02.png)


###### **<mark><RemitoConsultaType></mark>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0151-04.png)


|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|cuitEmisor|CUIT del Emisor del remito|S|CuitSimpleType|
|codRemito|Codigo AFIP del remito que se<br>quiere consultar|S|long|
|puntoEmision|Nro. del punto de emisión del<br>remito|S|PuntoEmisionSimpleType|
|tipoComprobante|<sup>Codigo del tipos de comprobante</sup><br>para remito cárnico (995)|S|short|
|nroRemito|Numero otorgado por AFIP en la<br>emisión del remito|N|NumeroRemitoSimpleType|
|idReq|Número del cliente que identifica<br>el remito a consultar.|N|IdReqSimpleType|
|estadoActual|Estado actual del remito|S|EstadoRemitoSimpleType|
|fechaOper|Fecha de realización de la<br>operación por la cual se consultó<br>(según el rol del usuario<br>consultante).<br>Puede ser la emisión, la<br>autorización o la recepción|N|date|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

###### **<mark>ArrayInfoEstadosRemitoType</mark>** <mark>es un array de elementos estados del tipo</mark> **<mark>InfoEstadoRemitoType</mark>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0152-02.png)


###### **<mark>InfoEstadoRemitoType.</mark>** 

|Campo / Grupo|Descripción|Obligatorio|Tipo|
|---|---|---|---|
|Estado|Estado de un remito|S|EstadoRemitoSimpleType|
|Fecha|Fecha a partir de la cual se<br>encontraba en ese estado|S|date|
|cuitUsuario|CUIT que operó el remito y<br>originó el cambio de estado|S|CuitSimpleType|
|cuitDesc|Descripción corta del usuario<br>que originó el cambio de estado|S|Texto250SimpleType|



###### **<mark><</mark> ArrayMercaderias** **<mark>Type></mark>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0152-06.png)


###### **<u><MercaderiaType></u>** 

|**Campo/Grupo**|**Descripción**|**Oblig.**|**Tipo**|
|---|---|---|---|
|orden|Nro. de orden que identifica el<br>item en el remito|S|OrdenSimpleType|
|codTipoProd|Codigo de la mercadería.|S|string|
|tropa|Nro. de tropa al que pertenece<br>el ítem, si corresponde<br>informar|N|TropaSimpleType|
|kilos|Cantidad total de kilos del ítem|S|CantidadSimpleType|
|unidades|Cantidad total de unidades del<br>ítem|S|CantidadSimpleType|



**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|kilosRec|Cantidad total de kilos del ítem<br>aceptada por el receptor. Este<br>elemento va a informarse<br>como resultado de una<br>consulta de remito, si el mismo<br>ya fue recibido.|N|CantidadSimpleType|
|---|---|---|---|
|UnidadesRec|Cantidad total de unidades del<br>ítem aceptada por el receptor.<br>Este elemento va a informarse<br>como resultado de una<br>consulta de remito, si el mismo<br>ya fue recibido.|N|CantidadSimpleType|



###### **<mark><</mark> Viaje** **<mark>Type></mark>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0153-03.png)


|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|cuitTransportista|Cuit de la Empresa<br>Transportista|S|CuitSimpleType|
|cuitConductor|Cuit/Cuil del conductor<br>del vehículo|N|CuitSimpleType|
|fechaInicioViaje|Fecha de inicio del viaje|S|date|
|distanciaKm|Distancia del viaje en<br>Kilometros|S|decimal|
|vehículo|Datos del vehiculo de<br>transporte.|S|VehiculoType|



###### **<mark><</mark> Vehiculo** **<mark>Type></mark>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0153-06.png)


**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|domicioVehiculo|Chapa patente del<br>vehiculo|S|string|
|domicioAcoplado|Chapa patente del<br>acoplado del vehiculo,<br>si corresponde|N|string|



|**<DatosEmisionType>**|
|---|




![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0154-03.png)


|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|nroRemito|Número asignado al<br>remito correspondiente<br>para el punto de emisión.|S|NumeroRemitoSimpleType|
|codAutorizacion|Codigo de autorización<br>asignado al remito (CRE)|S|long|
|fechaEmision|Fecha en que se emitió el<br>remito|S|date|
|fechaVencimiento|Fecha de vencimiento del<br>remito|S|date|



**<mark><</mark> ArrayContingencias** **<mark>Type></mark>** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0154-06.png)


**<mark><contingencia></mark>** <mark>es del tipo</mark> **<mark><</mark> Contingencia** **<mark>Type></mark>** 

**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0155-01.png)


Donde: 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|tipoContingencia|Tipo de contingencia<br>reportada. Para identificarlos<br>ver<br>consultarTiposContingencias.|S|short|
|observacion|Descripcion de la<br>contingencia ocurrida|N|Texto250SimpleType|



**<mark><</mark> ImporteCot** **<mark>Type></mark>** 

Anexo 

## **_3.3 Aclaraciones y Definiciones_** 

- (1) No se especifica la longitud del atributo token y del atributo sign porque es variable y depende de la respuesta del WSAA. 

- (2) Formato para el tipo de dato _date_ es: AAAA-MM-DD, sin uso horario. 

- (3) El separador de decimales es el punto “ **.** ” 

- (4) El método de redondeo a utilizar es Round Half Even. 

- (5) Error Absoluto y Error Relativo 


![](images/remitoElecCarnico__Manual_Desarrollador_WSREMCARNE_v3_6.pdf-0155-12.png)


Error Absoluto eabs: Es la diferencia entre el valor medido (calculado) y el valor real 

Error Relativo erel : Es el cociente entre el valor error absoluto y el valor real. 

En ambos casos se tomará el valor absoluto, es decir el signo resultante de la operación no se considerará. 

**_Consultar Receptores VálidosConsultar ProvinciasTratamiento de observaciones validaciones del negocio._** 

## **_3.4 Abreviaturas_** 

- (1) WSDL: Web Services Description Language. 

- (2) WS: Web Services. 

- (3) WSREMCARNE: Web Service para pera remitos de Carne. 

