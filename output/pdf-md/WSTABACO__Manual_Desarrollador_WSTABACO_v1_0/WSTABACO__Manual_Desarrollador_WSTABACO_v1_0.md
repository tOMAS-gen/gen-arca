---
source_pdf: WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf
pages: 165
---

> **Fuente original:** [WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf](../../assets/pdf/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.

## **Contenido** 

|1<br>Introducción<br>1.1<br>Objetiv|......................................................................................................................................5<br>o....................................................................................................................................5|
|---|---|
|1.1.1<br>F|uncionalidad..................................................................................................................5|
|1.2<br>Estruct|ura general del mensaje deRespuesta(response).......................................................6|
|1.3<br>Tratam|ientodeerrores..............................................................................................................7|
|1.3.1<br>T|ratamiento deerroresexcepcionales..............................................................................7|
|1.3.2<br>T<br><br>|ratamiento de errores por validacionesdelnegocio.......................................................8<br>|
|1.3.3<br>T|ratamiento de observaciones validacionesdelnegocio.................................................9|
|<br>1.4<br>Tratam|<br>ientodeeventos...........................................................................................................10|
|1.5<br>Operat|oria..............................................................................................................................11|
|1.6<br>Manej<br><br>|o transaccional.............................................................................................................12<br>|
|2<br>Web Servic<br>2.1<br>Direcci|s deNegocio...............................................................................................................13<br>onesURL.....................................................................................................................13|
|2.2<br>Valida|ciones sobre laEntidadinformante...............................................................................13|
|2.3<br>Autent|icación.........................................................................................................................13|
|2.4<br>Opera|ciones..........................................................................................................................15|
|2.4.1<br>O|peraciones a realizar según la RGdeaplicación.........................................................15|
|<br>2.4.2<br>In|<br>formarparámetros productivos...................................................................................16|
|2.4.2.1|Mensaje deSolicitud.................................................................................................16|
|2.4.2.2|Mensaje deRespuesta..............................................................................................18|
|2.4.2.3|<br>Ejemplo para “Informarparámetrosproductivos”......................................................19|
|2.4.2.4|ValidacionesdelNegocio...........................................................................................20|
|2.4.3<br>In|formar existencia inicialdeCATAs..............................................................................21|
|2.4.3.1|Mensaje deSolicitud.................................................................................................21|
|2.4.3.2|Mensaje deRespuesta..............................................................................................23|
|2.4.3.3|Ejemplo para “Informar existenciainicialCATA”........................................................24|
|2.4.3.4|<br>ValidacionesdelNegocio...........................................................................................25|
|2.4.4<br>S|olicitar CATHEs paratabacoelaborado.......................................................................26|
|2.4.4.1|Mensaje deSolicitud.................................................................................................26|
|2.4.4.2|Mensaje deRespuesta..............................................................................................27|
|2.4.4.3|Ejemplo para “Solicitar CATHEs para tabacoelaborado”.........................................29|
|2.4.4.4<br><br>|ValidacionesdelNegocio...........................................................................................30<br>|
|2.4.5<br>S|olicitar CATHEs paratabacoimportado.......................................................................31|
|<br>2.4.5.1|<br>Mensaje deSolicitud.................................................................................................31|
|2.4.5.2|Mensaje deRespuesta..............................................................................................33|
|2.4.5.3|Ejemplo para “Solicitar CATHEs para tabacoimportado”.........................................35|
|2.4.5.4|<br>ValidacionesdelNegocio...........................................................................................36|
|2.4.6<br>V|incular CATHEs solicitados paratabacoelaborado.....................................................38|
|2.4.6.1|Mensaje deSolicitud.................................................................................................38|
|2.4.6.2|<br>Mensaje deRespuesta..............................................................................................42|
|2.4.6.3|Ejemplo para “Vincular CATHEs para tabacoelaborado”........................................43|
|2.4.6.4|ValidacionesdelNegocio...........................................................................................45|
|2.4.7<br>V|incular CATHEs solicitados paratabacoimportado.....................................................49|
|2.4.7.1|Mensaje deSolicitud.................................................................................................49|
|2.4.7.2<br>|Mensaje deRespuesta..............................................................................................51<br>|
|2.4.7.3|Ejemplo para “Vincular CATHEs solicitados paratabacoimportado”.......................52|
|2.4.7.4|<br>ValidacionesdelNegocio...........................................................................................53|
|2.4.8<br>In|formar bajas de CATHEs por elaboracióndeproductos.............................................55|
|2.4.8.1|Mensaje deSolicitud.................................................................................................55|
|2.4.8.2|<br>Mensaje deRespuesta..............................................................................................57|
|2483|<br>Ejemplo para “Informar bajas de CATHEs por elaboracióndeproductos”59|
|...<br>2.4.8.4|...............<br>ValidacionesdelNegocio...........................................................................................59|
|2.4.9<br>S|olicitar desnaturalizacióndeCATHEs..........................................................................62|
|2.4.9.1|Mensaje deSolicitud.................................................................................................62|
|2.4.9.1|Mensaje deRespuesta..............................................................................................64|
|2.4.9.2|<br>Ejemplo para “Solicitar desnaturalización deCATHEs”............................................65|
|2.4.9.3|ValidacionesdelNegocio...........................................................................................66|
|2.4.10<br>S|olicitar cambio de titularidad sinmovimientofísico......................................................68|
|2.4.10.1|Mensaje deSolicitud.................................................................................................68|



|2.4.10.2 <br>24103|Mensaje deRespuesta..............................................................................................71<br>El  “Sliit bi d titlidd iiitfíi”71|
|---|---|
|... <br>2.4.10.4|jempo para ocar camo e uara snmovmenosco.........................<br> ValidacionesdelNegocio...........................................................................................72|
|2.4.11<br>C|onfirmar cambio de titularidad de CATHEs sinmovimientofísico...............................74|
|2.4.11.1 <br>|MensajedeSolicitud..................................................................................................74<br>|
|2.4.11.2|MensajedeRespuesta...............................................................................................75|
|2.4.11.3|Ejemplo para “Confirmar cambio de titularidad de CATHEs sin movimiento|
|físico”77|2.4.11.4  ValidacionesdelNegocio.............................................................................77|
|2.4.12<br>C|onsultarParámetrosProductivos.................................................................................79|
|2.4.12.1|MensajedeSolicitud..................................................................................................79|
|2.4.12.2|MensajedeRespuesta...............................................................................................79|
|2.4.12.3|Ejemplo para “ConsultarParámetrosProductivos”....................................................81|
|2.4.13<br>C<br>|onsultar Existencia InicialdeCATAs............................................................................83<br>|
|2.4.13.1 <br>2.4.13.2|MensajedeSolicitud..................................................................................................83<br> MensajedeRespuesta...............................................................................................84|
|2.4.13.3|Ejemplo para “Consultar Existencia InicialdeCATAs”..............................................85|
|2.4.14<br>C|onsultarCATHEssolicitados........................................................................................87|
|2.4.14.1|MensajedeSolicitud..................................................................................................87|
|2.4.14.2|MensajedeRespuesta...............................................................................................88|
|2.4.14.3|Ejemplo para “ConsultarCATHESsolicitados”..........................................................90|
|2.4.15<br>C<br>|onsultarCATHEsvinculados........................................................................................92<br>|
|2.4.15.1|MensajedeSolicitud..................................................................................................92|
|2.4.15.2|MensajedeRespuesta...............................................................................................93|
|2.4.15.3|Ejemplo para “ConsultarCATHESvinculados”..........................................................95|
|<br>2.4.16<br>C|<br>onsultar elaboracióndeproductos...............................................................................97|
|24161|MensajedeSolicitud97|
|... <br>2.4.16.2|..................................................................................................<br> MensajedeRespuesta...............................................................................................98|
|2.4.16.3|Ejemplo para “Consultar ElaboracióndeProductos”...............................................100|
|2.4.17<br>C|onsultar Solicitudes de cambio de titularidad deCATHEspendientes......................102|
|<br>2.4.17.1|<br> MensajedeSolicitud................................................................................................102|
|2.4.17.2 <br>2.4.17.3|MensajedeRespuesta.............................................................................................103<br> Ejemplopara“ConsultarSolicitudesdecambiodetitularidaddeCATHEspendientes”106|
|2.4.17.4|ValidacionesdelNegocio.........................................................................................107|
|2418<br>C|onsultar Solicitudes de cambio de titularidad deCATHEsaprobadas109|
|..<br> <br>2.4.18.1|......................<br> MensajedeSolicitud................................................................................................109|
|2.4.18.2|MensajedeRespuesta.............................................................................................110|
|2.4.18.3|Ejemplopara“ConsultarSolicitudesdecambiodetitularidaddeCATHEspendientes”113|
|2.4.18.4|ValidacionesdelNegocio.........................................................................................114|
|2.4.19<br>C|onsultar Solicitudes de cambio de titularidad deCATHEsrechazadas.....................115|
|2.4.19.1|MensajedeSolicitud................................................................................................115|
|2.4.19.2|MensajedeRespuesta.............................................................................................116|
|2.4.19.3|Ejemplopara“ConsultarSolicitudesdecambiodetitularidaddeCATHEsrechazadas”119|
|2.4.19.4|ValidacionesdelNegocio.........................................................................................120|
|2.4.20<br>C<br>|onsultar Solicitudes deDesnaturalizaciónpendientes...............................................121<br>|
|2.4.20.1|MensajedeSolicitud................................................................................................121|
|2.4.20.2|MensajedeRespuesta.............................................................................................122|
|2.4.20.3|Ejemplo para “Consultar Solicitudes deDesnaturalizaciónPendientes”.................124|
|2.4.20.4|<br> ValidacionesdelNegocio.........................................................................................125|
|2.4.21<br>C|onsultar Solicitudes deDesnaturalizaciónprocesadas..............................................127|
|2.4.21.1|MensajedeSolicitud................................................................................................127|
|2.4.21.2|MensajedeRespuesta.............................................................................................128|
|24213|Ejemlo ara “Consultar Solicitudes deDesnaturalizaciónrocesadas”130|
|... <br>2.4.21.4|p p   p................<br> ValidacionesdelNegocio.........................................................................................131|
|2422<br>C|nsultar Detalle de Solicitud de Cambio de Titularidad sinmovimientofísico133|
|..<br> <br>2.4.22.1|...........<br>MensajedeSolicitud................................................................................................133|
|<br>2.4.22.2|<br> MensajedeRespuesta.............................................................................................134|
|24223|Ejemplo para Consultar Tipos deDocumentos(consultarTiposDocumento)136|
|... <br>2.4.22.4|..........<br> ValidacionesdelNegocio.........................................................................................137|
|2.4.23<br>C<br>24231|onsultar Detalle de SolicituddeDesnaturalización....................................................139<br>MensajedeSolicitud139|
|... <br>2.4.23.2|................................................................................................<br> MensajedeRespuesta.............................................................................................140|



|2.4.23.3 Ejemplo para Consultar Tipos deDocumentos(consultarTiposDocumento)..........142|
|---|
|2.4.23.4 ValidacionesdelNegocio.........................................................................................143<br><br>|
|2.4.24<br>Consultar TiposdeComprobante.................................................................................144|
|2.4.24.1 MensajedeSolicitud................................................................................................144|
|2.4.24.2 MensajedeRespuesta.............................................................................................145<br>|
|2.4.24.3 Ejemplo para “Consultar TiposdeComprobante”...................................................146<br>|
|2.4.25<br>Consultar TiposdeMercadería.....................................................................................147<br>|
|2.4.25.1 MensajedeSolicitud................................................................................................147|
|2.4.25.2 MensajedeRespuesta.............................................................................................148|
|2.4.25.3 Ejemplo para “Consultar TiposdeMercadería”.......................................................149|
|2.4.26<br>Consultar Tipos deProductoElaborado.......................................................................150|
|2.4.26.1 MensajedeSolicitud................................................................................................150<br>|
|2.4.26.2 MensajedeRespuesta.............................................................................................150|
|2.4.26.3 Ejemplo para “Consultar Tipos deProductoElaborado”.........................................152|
|2.4.27<br>Consultar Tipos de Estado de Solicitud de Cambiode Titularidad.............................153|
|2.4.27.1 MensajedeSolicitud................................................................................................153|
|2.4.27.2 MensajedeRespuesta.............................................................................................154|
|2.4.27.3 Ejemplo para “Consultar Tipos de Estado de Solicitud de Cambio deTitularidad”155|
|2.4.28<br>Consultar Tipos de Resultado de SolicituddeDesnaturalización................................156|
|2.4.28.1 MensajedeSolicitud................................................................................................156|
|2.4.28.2 MensajedeRespuesta.............................................................................................157|
|2.4.28.3 Ejemplopara“ConsultarTiposdeResultadodeSolicituddeDesnaturalización”1582.4.2|
|9<br>Dummy........................................................................................................................159|
|2.4.29.1 MensajedeSolicitud................................................................................................159|
|2.4.29.2 MensajedeRespuesta.............................................................................................159|
|2.4.29.3 Ejemplopara“Dummy”.............................................................................................160|
|3<br>Definición de tiposdedatos...........................................................................................................161|
|3.1<br>SimpleTypes........................................................................................................................161|
|3.2<br>ComplexType.......................................................................................................................163|
|3.3<br>AclaracionesyDefiniciones...................................................................................................164|
|3.4<br>Abreviaturas.........................................................................................................................165|



**_Objetivo_** 

# **1 Introducción** 

## **_1.1 Objetivo_** 

Brindar la información necesaria para desarrollar un cliente del Web Service de Tabaco en Hebras. 

### **1.1.1 Funcionalidad** 

Comprende desde la definición del WSDL hasta las validaciones de negocio que realizará cada servicio. 

El presente WS permite llevar a cabo las siguientes operaciones: 

- Informar parámetros productivos 

- Informar existencia inicial de CATAs 

- Solicitar CATHEs para tabaco elaborado 

- Solicitar CATHEs para tabaco importado 

- Vincular CATHEs solicitados para tabaco elaborado 

- Vincular CATHEs solicitados para tabaco importado 

- Informar bajas de CATHEs por elaboración de productos 

- Solicitar desnaturalización de CATHEs 

- Solicitar cambio de titularidad de CATHEs sin movimiento físico 

- Confirmar cambio de titularidad de CATHEs sin movimiento físico 

- Consultar: 

   - Parámetros productivos 

   - Existencia inicial de CATAs 

   - Solicitudes de cambio de titularidad de CATHEs sin mov. físico pendientes 

   - Solicitudes de cambio de titularidad de CATHEs sin mov. físico aprobadas 

   - Solicitudes de cambio de titularidad de CATHEs sin mov. físico rechazadas 

   - Solicitudes de desnaturalización pendientes 

   - Solicitudes de desnaturalización procesadas 

   - Detalle de solicitud de cambio de titularidad de CATHEs sin movimiento físico 

   - Detalle de solicitud de desnaturalización de CATHEs 

   - Tipos de resultados para solicitud de desnaturalización de CATHEs 

   - Tipos de comprobante 

   - Tipos de mercadería 

   - Tipos de producto elaborado 

   - Tipos de Estados de solicitud de cambio de titularidad sin movimiento físico 

   - Tipos de Estados de CATHE 

- dummy 

Este documento debe complementarse con el documento relativo al SERVICIO DE AUTENTICACION DE CONTRIBUYENTES DE AFIP y Resoluciones Generales que norman los proyectos pertinentes. 

```
5
```

**_Estructura general del mensaje de Respuesta (response)_** 

## **_1.2 Estructura general del mensaje de Respuesta (response)_** 

Los mensajes de respuesta que se transmiten tienen implementado el subelemento opcional <Header>, que se contempla en la estructura SOAP. En este webservice se utiliza para brindar información contextual relacionada con el proceso del mensaje. El procesamiento de dicha información no es obligatoria en los respectivos clientes, pero contribuye con información contextual de procesamiento que es de utilidad ante posibles eventualidades. 

Ejemplo de mensaje de respuesta en el ambiente de Testing <?xml version='1.0' encoding='UTF-8'?> <S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> 

**<S:Header> <info xmlns="https://ar.gob.afip.** <u>wstabaco/TabacoService</u> **<u>/"></u> <ambiente>Testing - vii</ambiente> <fecha>2017-06-22T17:49:06.970-03:00</fecha> </info> </S:Header>** </S:Body> . . . </S:Body> </S:Envelope> 

Ejemplo de mensaje de respuesta en el ambiente de Producción <?xml version='1.0' encoding='UTF-8'?> <S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> **<S:Header> <info xmlns="https://ar.gob.afip.** <u>wstabaco/TabacoService</u> **<u>/"></u> <ambiente>Produccion - bus</ambiente> <fecha>2017-06-22T17:49:06.970-03:00</fecha> </info> </S:Header>** </S:Body> . . . </S:Body> </S:Envelope> 

```
6
```

**_Tratamiento de errores excepcionales_** 

## **_1.3 Tratamiento de errores_** 

En éste WS existen dos tipos de errores que hacen que se genere un rechazo a los requrimiento del cliente, los mismo son: Errores Excepcionales y Errores de Negocio. 

### **1.3.1 Tratamiento de errores excepcionales** 

Los errores excepcionales serán del tipo descriptivo y tendrán el siguiente tratamiento: 

<S:Envelope xmlns:S= "http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> 

<ns2:Fault xmlns:ns2="http://schemas.xmlsoap.org/soap/envelope/" 

xmlns:ns3="http://www.w3.org/2003/05/soap-envelope"> <faultcode>ns3: Receiver</faultcode> <faultstring>[wscommon_007] La firma no corresponde al token enviado.</faultstring> </ns2:Fault> </S:Body> </S:Envelope> _(ejemplo)_ 

donde: 

**<mark><faultstring></mark>** <mark>es del tipo string</mark> 

Describe al error que se generó al procesar la solicitud. 

Los errores excepcionales incluyen también errores de estructura (ej: tags sin cerrar, con nombres incorrectos o en orden incorrecto) y de tipos de datos. 

```
7
```

**_Tratamiento de errores por validaciones del negocio._** 

### **1.3.2 Tratamiento de errores por validaciones del negocio.** 

El tratamiento de errores originados por validaciones del negocio, para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“ http://ar.gob.afip.wstabaco/TabacoService/”> <soapenv:Header/> <soapenv:Body> … <resultado>string</resultado> <errores> <codigoDescripcion> <codigo>string<codigo> <descripcion>string</descripcion> </codigoDescripcion> </errores> … </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<errores>** es del tipo ArrayCodigosDescripcionesType que es un array de **<codigoDescripcion>** 

##### **<codigoDescripcion>** 

|**Campo**|**Descripción**|
|---|---|
|codigo|Código de error|
|descripcion|Descripción del error|



```
8
```

**_Tratamiento de observaciones validaciones del negocio._** 

### **1.3.3 Tratamiento de observaciones validaciones del negocio.** 

Las observaciones tendrán lugar cuando alguna validación del negocio no sea superada y esta no implique el rechazo de la operación, es decir la misma será aprobada con observaciones. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“ http://ar.gob.afip.wstabaco/TabacoService/”> <soapenv:Header/> <soapenv:Body> … <observaciones> <codigoDescripcion> <codigo>string</codigo> <descripcion>string</descripcion> </codigoDescripcion> </observaciones> … </soapenv:Body> </soapenv:Envelope> 

donde: 

**<observaciones** > es del tipo ArrayCodigosDescripcionesType que es un array de **<codigoDescripcion>** 

**<codigoDescripcion>** 

|**Campo**|**Descripción**|
|---|---|
|codigo|Código de observación|
|descripcion|Descripción de la observación|



```
9
```

**_Tratamiento de eventos_** 

## **_1.4 Tratamiento de eventos_** 

Los eventos programados se informarán en respuesta a los diferentes métodos disponibles en el presente WS y tendrán el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“ http://ar.gob.afip.wstabaco/TabacoService/”> <soapenv:Header/> <soapenv:Body> … <eventos> <codigoDescripcion> <codigo>string</codigo> <descripcion>string</descripcion> </codigoDescripcion> </eventos> 

… </soapenv:Body> </soapenv:Envelope> 

donde: 

**<eventos** > es del tipo ArrayCodigosDescripcionesType que es un array de **<codigoDescripcion>** 

|**Campo**|**Descripción**|
|---|---|
|codigo|Código de evento. Único para<br>un evento dado.|
|descripcion|Detalle del mensaje que se<br>transmite|



```
10
```

**_Operatoria_** 

## **_1.5 Operatoria_** 

Los depósitos a utilizar en la operatoria de Hebras serán aquellos que se encuentren previamente declarados en el Sistema Registral como domicilio comercial, con uno de los siguientes destinos comerciales: Depósito, Fábrica, Planta, Planta Fraccionadora ó Consolidación en Planta Exportadora. 

Se especifican dos operaciones principales para el otorgamiento y utilización de los Códigos de Autorización de Tabaco en Hebras (CATHE) 

Solicitud: mediante la que se pide la generación de una cantidad de códigos para un depósito determinado. 

Vinculación: mediante la que se informan los datos del tabaco al que se han vinculado los códigos previamente generados. 

Antes de poder informar existencias iniciales o solicitar CATHEs para un depósito dado, se debe realizar la declaración de stock inicial en la aplicación web del Régimen Tabacalero. 

La solicitud y vinculación de códigos para Hebras se realizará de forma diferenciada dependiendo si se trata de códigos para la elaboración de tabaco o para el ingreso de tabaco importado. 

La solicitud de códigos para elaboración se realizará por depósito y para ello se deberán informar previamente los parámetros productivos de cada depósito. 

La solicitud de códigos para tabaco importado se realizará por cada despacho de importación. 

```
11
```

**_Manejo transaccional_** 

## **_1.6 Manejo transaccional_** 

Si no se obtiene respuesta luego de la invocación de un método, puede haber ocurrido un error de comunicación (corte de conexión, timeout, etc.) De ser así puede ocurrir que el request no llegue a los servidores de AFIP o que llegue y se emita una respuesta pero la misma no llegue al cliente. 

Si se invoca a un método para solicitar la generación de CATHEs y no se obtiene respuesta, deberá utilizarse los métodos de consulta de CATHEs solicitados y no vinculados para verificar si se han generado los nuevos códigos. 

De la misma manera, si se invocan los métodos para informar vinculación, solicitudes de cambio de titularidad, de desnaturalización y no se obtiene respuesta, deberá utilizarse los métodos de consulta previstos. 

```
12
```

**_Web Services de Negocio_** 

# **2 Web Services de Negocio** 

## **_2.1_ Direcciones URL** 

Este servicio se llama en Testing desde: <u>https://fwshomo.afip.gov.ar/wstabaco/TabacoService</u> 

_Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web._ 

Para visualizar el WSDL en Testing: <u>https://fwshomo.afip.gov.ar/wstabaco/TabacoService?wsdl</u> 

Este servicio se llama en Producción desde: <u>https://serviciosjava.afip.gob.ar/wstabaco/TabacoService</u> 

_Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web._ 

Para visualizar el WSDL en Producción: <u>https://serviciosjava.afip.gob.ar/wstabaco/TabacoService?wsdl</u> 

## **_2.2_ Validaciones sobre la Entidad informante** 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
||100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
||101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
|CUIT|102|No debe registrar inconvenientes<br>con su domicilio fiscal|Rechaza|
||103|Debe tener registrado domicilio fiscal<br>electrónico|Rechaza|
||104|Debe poseer una actividad<br>relacionada con la actividad<br>tabacalera|Rechaza|



## **_2.3_ Autenticación** 

Para utilizar cualquiera de los métodos disponibles en el presente WS se deberá remitir la información obtenida del WS de Autenticación y Autorización (WSAA) resultante del proceso de autenticación, mediante el siguiente esquema: 

```
13
```

**_Web Services de Negocio_** 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser=“ http://ar.gob.afip.wstabaco/TabacoService/”>
<soapenv:Header/>
<soapenv:Body>
<...Request>
<auth>
<token>string</token>
<sign>string</sign>
<cuitRepresentada>long</cuitRepresentada>
</auth>
.
.
.
.
</...Request>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<mark><auth</mark>** <mark>> es del tipo</mark> **<mark>AuthType.</mark>** <mark>Contiene la información referente a la autenticación</mark> 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devueltopor el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT de la Contribuyente<br>representada o emisora|S|long|11|



Se validará en todos los casos que la CUIT solicitante se encuentre entre sus representados. El Token y el Sign remitidos deberán ser válidos y no estar vencidos. 

De no superarse algunas de las situaciones descriptas anteriormente retornará un error del <u>tipo excepcional.</u> 

Recordar que para poder consumir el WSAA es necesario obtener un certificado digital desde clave fiscal, y asociarlo al ws “Web Service de Tabaco – Régimen Tabacalero”. 

Al momento de solicitar un Ticket de Acceso por medio del WSAA tener en cuenta que debe enviar el tag service con el valor "wstabaco". 

Para más información deberá redirigirse a los manuales www.arca.gob.ar/ws. 

```
14
```

**_Operaciones a realizar según la RG de aplicación._** 

## **_2.4 Operaciones_** 

### **2.4.1 Operaciones a realizar según la RG de aplicación.** 

Se aplican los siguientes métodos: 

- informarParametrosProductivos 

- informarExistenciaInicialCata 

- solicitarCathesTabacoElaborado 

- solicitarCathesTabacoImportado 

- vincularCathesTabacoElaborado 

- vincularCathesTabacoImportado 

- informarElaboracionProductos 

- solicitarDesnaturalizacion 

- solicitarCambioTitularSinMovFisico 

- confirmarCambioTitularSinMovFisico 

- consultarParametrosProductivos 

- consultarExistenciaInicialCata 

- consultarCathesSolicitados 

- consultarCathesVinculados 

- consultarElaboracionProductos 

- consultarSolicitudDesnaturalizacion 

- consultarSolicDesnatPendientes 

- consultarSolicDesnatProcesadas 

- consultarSolicitudCambioTitular 

- consultarSolicCambioTitularPendientes 

- consultarSolicCambioTitularAprobadas 

- consultarSolicCambioTitularRechazadas 

- consultarTiposComprobante 

- consultarTiposMercadería 

- consultarTiposProductoElaborado 

- consultarTiposEstadoSolicitudCambioTitular 

- consultarTiposEstadoCathe 

- consultarTiposResultadoDesnaturalizacion 

- dummy 

```
15
```

**_Informar parámetros productivos_** 

### **2.4.2 Informar parámetros productivos** 

Mediante este método se podrán informar y/o modificar los parámetros que determinarán la capacidad productiva de cada depósito para el cual se solicitarán CATHEs para la elaboración de hebras. 

En caso de que se desee actualizar con nuevos valores los parámetros para un depósito ya informado deberá indicarse que el tipo de operación es una Modificación. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se registran los parámetros informados. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la actualización de los parámetros 

#### **2.4.2.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0016-09.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0016-10.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0016-11.png)


##### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> <soapenv:Header/> <soapenv:Body> <tab:informarParametrosProductivosRequest> <auth> 

<token>?</token> 

```
16
```

**_Informar parámetros productivos_** 

<sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </auth> <arrayParametros> <!--1 or more repetitions:--> <parametros> <deposito>?</deposito> <kilos>?</kilos> <cantidad>?</cantidad> </parametros> </arrayParametros> <operacion>?</operacion> </tab:informarParametrosProductivosRequest> </soapenv:Body> </soapenv:Envelope> 

##### Donde: 

**<informarParametrosProductivosRequest>** es del tipo **<InformarParametrosProductivosRequest>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|auth|Contiene información<br>referida a la<br>autenticación|S|AuthType|--|
|arrayParametros|Contiene los datos<br>sobre la capacidad<br>productiva de cada<br>depósito de elaboración<br>de hebras|S|ArrayParametrosProducti<br>vosType|--|
|operacion|Indica el tipo de<br>operación a realizar:<br>Alta (A) ó Modificación<br>(M)|S|OperacionSimpleType|--|



**ArrayParametrosProductivosType** es un array de elementos **<parametros>** del tipo **ParametrosProductivosType.** Que contiene la información referente a los parámetros que definen la capacidad productiva de un depósito 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**<br>**(máx.)**|
|---|---|---|---|---|
|deposito|Nro. de depósito que<br>identifica el domicilio<br>donde se elabora<br>tabaco en hebras|S|long|--|
|kilos|Kilogramos promedio<br>de producción diaria<br>de hebras de tabaco|S|KilosSimpleType|--|
|cantidad|Cantidad de unidades<br>de embalaje diarias|S|CantidadSimpleType|--|



```
17
```

**_Informar parámetros productivos_** 

#### **2.4.2.2 Mensaje de Respuesta** 

##### **Esquema - Request Completo** 

|<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"|
|---|
|xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"><br><soapenv:Header/><br><soapenv:Body><br><tab:informarParametrosProductivosResponse><br><resultado>?</resultado><br><!--Optional:-->|
|<observaciones><br><!--1 or more repetitions:--><br><codigoDescripcion>|
|<codigo>?</codigo><br><descripcion>?</descripcion><br></codigoDescripcion>|
|</observaciones><br><!--Optional:-->|
|<errores>|
|<!--1 or more repetitions:--><br><codigoDescripcion><br><codigo>?</codigo><br><descripcion>?</descripcion><br></codigoDescripcion>|
|</errores>|
|<!--Optional:-->|
|<eventos>|
|<!--1 or more repetitions:--><br><codigoDescripcion><br><codigo>?</codigo><br><descripcion>?</descripcion><br></codigoDescripcion><br></eventos>|
|</tab:informarParametrosProductivosResponse><br></soapenv:Body>|
|</soapenv:Envelope>|



Donde: 

##### **<informarParametrosProductivosResponse>** es del tipo **<InformarParametrosProductivosResponseType>** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0018-06.png)


```
18
```

**_Informar parámetros productivos_** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0019-01.png)


##### **<InformarParametrosProductivosResponseType>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleTy<br>pe|--|
|observaciones|Indica los depósitos<br>para los que se hayan<br>modificado los<br>parámetros informados,<br>en caso de<br>corresponder.|N|ArrayCodigoDescri<br>pcioneType|--|
|errores|Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigoDescri<br>pcioneType|--|
|eventos|Contiene, de existir, los<br>anuncios informativos<br>del sistema.|N|ArrayCodigoDescri<br>pcioneType|--|



#### **2.4.2.3 Ejemplo para “Informar parámetros productivos”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:informarParametrosProductivosRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>12345678901</cuitRepresentada>
</auth>
<arrayParametros>
<!--1 or more repetitions:-->
<parametros>
<deposito>4</deposito>
<kilos>1000</kilos>
<cantidad>500</cantidad>
</parametros>
</arrayParametros>
<operacion>A</operacion>
</tab:informarParametrosProductivosRequest>
</soapenv:Body>
</soapenv:Envelope>
```

```
19
```

**_Informar parámetros productivos_** 

#### **2.4.2.4 Validaciones del Negocio** 

##### **<informarParametrosProductivosRequest>…</ informarParametrosProductivosRequest >** 

|**<auth>...</auth**|**>**|||
|---|---|---|---|
|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|cuitRepresentada|100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|cuitRepresentada|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
|cuitRepresentada|102|No debe registrar inconvenientes con<br>su domicilio fiscal|Rechaza|
|cuitRepresentada|103|Debe tener registrado domicilio fiscal<br>electrónico|Rechaza|
|cuitRepresentada|104|Debe tener una actividad tabacalera<br>de manufactura vigente|Rechaza|



##### **<mark><arrayParametros>...</ arrayParametros ></mark>** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|deposito|1000|La información de parámetros para<br>cada depósito no debe repetirse en<br>el mismo envío|Rechaza|
|deposito|200|Debe ser un depósito con domicilio<br>comercial válido|Rechaza|
|operacion /<br>deposito|1001|Si se indicó que se trata de una<br>operación de Alta, no deben existir<br>parámetros ya informados para el<br>depósito|Rechaza|
|operacion /<br>deposito|1002|Si se indicó que se trata de una<br>operación de Modificacion, deben<br>existir parámetros ya informados<br>para el depósito|Rechaza|



```
20
```

**_Informar existencia inicial de CATAs_** 

### **2.4.3 Informar existencia inicial de CATAs** 

Esta operación permite informar los CATAs que se encuentren vinculados existentes en depósito al momento de entrada en vigencia de la operatoria de Hebras. Se debe indicar los kilos remanentes a la fecha del stock inicial de cada uno de los CATA informados. 

#### **2.4.3.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0021-05.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0021-06.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0021-07.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> <soapenv:Header/> <soapenv:Body> <tab:informarExistenciaInicialCataRequest> <auth> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </auth> 

```
21
```

**_Informar existencia inicial de CATAs_** 

<arrayExistenciasCata> <!--1 or more repetitions:--> <datosCata> <cata>?</cata> <deposito>?</deposito> 

<kilosRemanentes>?</kilosRemanentes> </datosCata> </arrayExistenciasCata> 

</tab:informarExistenciaInicialCataRequest> </soapenv:Body> </soapenv:Envelope> 

##### Donde: 

**<informarExistenciaInicialCataRequest>** es del tipo **InformarExistenciaInicialCataRequestType.** Contiene la información necesaria de los CATAs cuya existencia se informa en depósito 

##### **<u>< informarExistenciaInicialCataRequest ></u>** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|auth|Contien<br>información<br>referente<br>a<br>la<br>autenticación|S|AuthType|--|
|arrayExistenciasCata|Contiene los datos de<br>los CATAs en existencia<br>en los depósitos|S|ArrayExistenciasCata<br>Type|--|



**<mark><auth></mark>** <mark>es del tipo</mark> **<mark>AuthType.</mark>** <mark>Contiene la información referente a la autenticación</mark> 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devueltopor el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente<br>representado|S|long|11|



**<arrayExistenciasCata>** es del tipo **ArrayExistenciasCataType,** que es un array de **<datosCata>** del tipo **DatosCataType.** 

Donde se detallan el o los CATAs cuya existencia se desea informar. 

Está compuesto por los siguientes campos: 

##### **<datosCata>** 

```
22
```

**_Informar existencia inicial de CATAs_** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|cata|Código de autorización que<br>identifica el tabaco<br>acondicionado|S|CodAutorizacionTab<br>acoSimpleType|14|
|deposito|Número del depósito donde se<br>encuentra el CATA|S|long||
|kilosRemanentes|Cantidad de kilos disponibles<br>en el CATA|S|KilosSimpleType||



#### **2.4.3.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0023-04.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:informarExistenciaInicialCataResponse>
<resultado>?</resultado>
<!--Optional:-->
<observaciones>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</observaciones>
<!--Optional:-->
<errores>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</errores>
<!--Optional:-->
<eventos>
<!--1 or more repetitions:-->
<codigoDescripcion>
```

```
23
```

**_Informar existencia inicial de CATAs_** 

```
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</eventos>
</tab:informarExistenciaInicialCataResponse>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|Resultado|A: Aprobado,<br>R: Rechazado|S|ResultadoType|
|Errores|Si la solicitud fue<br>rechazada, especifica los<br>motivos que dieron origen<br>al rechazo.|N|ArrayCodigoDescripcionType|
|Eventos|Contiene, de existir,<br>anuncios informativos|N|ArrayCodigoDescripcionType|



#### **2.4.3.3 Ejemplo para “Informar existencia inicial CATA”** 

##### **request** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:informarExistenciaInicialCataRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>12345678901</cuitRepresentada>
</auth>
<arrayExistenciasCata>
<!--1 or more repetitions:-->
<datosCata>
<cata> 78031002166396</cata>
<deposito>12</deposito>
<kilosRemanentes>210</kilosRemanentes>
</datosCata>
</arrayExistenciasCata>
</tab:informarExistenciaInicialCataRequest>
</soapenv:Body>
</soapenv:Envelope>
```

```
24
```

**_Informar existencia inicial de CATAs_** 

#### **2.4.3.4 Validaciones del Negocio** 

##### **<mark><auth>...</auth></mark>** 

|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|cuitRepresentada|100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|cuitRepresentada|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
|cuitRepresentada|102|No debe registrar inconvenientes con<br>su domicilio fiscal|Rechaza|
|cuitRepresentada|103|Debe tener registrado domicilio fiscal<br>electrónico|Rechaza|
|cuitRepresentada|104|Debe tener una actividad tabacalera<br>de manufactura vigente|Rechaza|



##### **<mark><datosCata>...</datosCata></mark>** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|cata|1100|No debe haber catas repetidos en el<br>informe|Rechaza|
|cata|1101|Debe ser un código válido|Rechaza|
|deposito|200|Debe ser un depósito con domicilio<br>comercial válido|Rechaza|
|cata / deposito|1102|El cata debe figurar en stock en el<br>depósito informado según lo<br>indicado a través del Régimen<br>Tabacalero|Rechaza|
|cata / deposito|1103|No debe haber sido informada su<br>existencia inicial|Rechaza|
|Kilos<br>remanentes|1104|No debe superar la cantidad de kilos<br>con los que fue originalmente<br>vinculado el CATA|Rechaza|



```
25
```

**_Solicitar CATHEs para tabaco elaborado_** 

### **2.4.4 Solicitar CATHEs para tabaco elaborado** 

Mediante este método se podrán solicitar códigos de autorización de tabaco para elaboración (CATHE). Ya sea para tabaco en hebras, reconstituído o polvo para elaboración de tabaco reconstituído. 

La solicitud se podrá realizar por cada depósito que tenga declarado previamente los parámetros productivos. 

Se otorgará como máximo la cantidad de CATHEs necesarios para una producción quincenal, calculada en base a estos parámetros (informados mediante el método informarParametrosProductivos). 

Si se indica que la solicitud se realiza para generar códigos que serán vinculados a tabaco en hebras que se encuentra en stock previo a la vigencia de esta operatoria (stock inicial) no se tendrá en cuenta ese límite de la producción quincenal para la cantidad de CATHEs a generar. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se generan los CATHEs solicitados. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la generación de códigos. 

#### **2.4.4.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0026-11.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:solicitarCathesTabacoElaboradoRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
```

```
26
```

**_Solicitar CATHEs para tabaco elaborado_** 

```
<!--Optional:-->
<inicial>?</inicial>
<deposito>?</deposito>
<cantidad>?</cantidad>
</tab:solicitarCathesTabacoElaboradoRequest>
</soapenv:Body>
</soapenv:Envelope>
```

##### Donde: 

**<solicitarCathesTabacoElaboradoRequest>** es del tipo **SolicitarCathesTabacoElaboradoRequestType.** Contiene los datos necesarios para la generación de CATHEs para un depósito determinado. 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Contiene<br>información<br>referente<br>a<br>la<br>autenticación|S|AuthType|--|
|inicial|Indica si se solicitan<br>códigos para tabaco en<br>hebras correspondiente<br>al stock inicial. Debe ser<br>N ó S. Si no se informa<br>se asume que NO es<br>para hebras de tabaco<br>elaborado de stock<br>inicial|N|SiNoSimpleType|--|
|deposito|Número<br>del<br>depósito<br>para el que se solicita<br>generar CATHE|S|long|--|
|cantidad|Cantidad de CATHEs a<br>generar|S|CantidadSimpleType|--|



#### **2.4.4.2 Mensaje de Respuesta** 

##### **Esquema:** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0027-07.png)


```
27
```

**_Solicitar CATHEs para tabaco elaborado_** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0028-01.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> <soapenv:Header/> <soapenv:Body> <tab:solicitarCathesTabacoElaboradoResponse> <resultado>?</resultado> <!--Optional:--> <arrayCathes> <!--1 or more repetitions:--> <CATHE>?</CATHE> </arrayCathes> <!--Optional:--> <observaciones> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </observaciones> <!--Optional:--> <errores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </errores> <!--Optional:--> <eventos> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </eventos> </tab:solicitarCathesTabacoElaboradoResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

```
28
```

**_Solicitar CATHEs para tabaco elaborado_** 

**<solicitarCathesTabacoElaboradoResponse>** es del tipo **SolicitarCathesTabacoElaboradoResponseType** . Contiene el resultado del proceso de la solicitud de códigos de autorización para tabaco elaborado. 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|1|
|arrayCathes|Lista de códigos de<br>autorización (CATHEs)<br>generados para el<br>depósito|N|ArrayCathesType|--|
|observaciones|Si<br>la<br>solicitud<br>fue<br>aceptada<br>con<br>observaciones,<br>en<br>caso de corresponder.|N|ArrayCodigoDescripcion<br>Type|--|
|errores|Si la solicitud<br>fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigoDescripcion<br>Type|--|
|eventos|Contiene,<br>de<br>existir,<br>anuncios informativos<br>del sistema.|N|ArrayCodigoDescripcion<br>Type|--|



**<arrayCathes>** es del tipo **<ArrayCathesType>** . Contiene los códigos generados para el depósito. 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|th|Código de Autorizacion de|S|Cod<br>Autorizacio|
|cae|tabaco acondicionado||nSimpleType|



#### **2.4.4.3 Ejemplo para “Solicitar CATHEs para tabaco elaborado ”** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> <soapenv:Header/> <soapenv:Body> <tab:solicitarCathesTabacoElaboradoRequest> <auth> <token>?</token> <sign>?</sign> <cuitRepresentada>12345678901</cuitRepresentada> </auth> <!--Optional:--> <inicial>S</inicial> <deposito>14</deposito> <cantidad>540</cantidad> </tab:solicitarCathesTabacoElaboradoRequest> </soapenv:Body> </soapenv:Envelope> 

```
29
```

**_Solicitar CATHEs para tabaco elaborado_** 

#### **2.4.4.4 Validaciones del Negocio** 

##### **<mark><solicitarCathesTabacoElaboradoRequest></mark>** 

|**<auth>**||||
|---|---|---|---|
|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|cuitRepresentada|100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|cuitRepresentada|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
|cuitRepresentada|102|No debe registrar inconvenientes con<br>su domicilio fiscal|Rechaza|
|cuitRepresentada|103|Debe tener registrado domicilio fiscal<br>electrónico|Rechaza|
|cuitRepresentada|104|Debe tener una actividad tabacalera<br>de manufactura vigente|Rechaza|



##### **<mark></auth></mark>** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|deposito|200|Debe ser un depósito con domicilio<br>comercial válido|Rechaza|
|deposito|1200|Si no es por existencia inicial: el<br>depósito debe tener informados los<br>parámetrosproductivos|Rechaza|
|cantidad|1201|Si no es por existencia inicial: No<br>debe superar la cantidad estimada<br>para unaproducciónquincenal.|Rechaza|
|cantidad|1202|Si no es por existencia inicial: Debe<br>haberse informado la vinculación de<br>al menos el 80% de los CATHE<br>previamente solicitados|Rechaza|



##### **<mark></solicitarCathesTabacoElaboradoRequest></mark>** 

```
30
```

**_Solicitar CATHEs para tabaco importado_** 

### **2.4.5 Solicitar CATHEs para tabaco importado** 

Mediante este método se podrán solicitar códigos de autorización (CATHE) para tabaco importado. Sea éste tabaco en hebras, tabaco reconstituído o polvo para elaboración de tabaco reconstituído. 

La solicitud se deberá realizar por cada despacho de importación. Indicando el o los depósitos para los que se solicita generar los CATHEs y la cantidad de códigos para cada uno. Se otorgará como máximo tantos CATHEs como bultos se indique que tiene el despacho de importación. 

Se debe indicar si la solicitud se realiza para generar códigos que serán vinculados a tabaco que se encuentra en stock previo a la vigencia de esta operatoria (stock inicial). 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se generan los CATHEs solicitados para los depósitos indicados. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la generación de códigos. 

#### **2.4.5.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0031-10.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0031-11.png)


```
31
```

**_Solicitar CATHEs para tabaco importado_** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0032-01.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:solicitarCathesTabacoImportadoRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
<!--Optional:-->
<inicial>?</inicial>
<nroDespachoImp>?</nroDespachoImp>
<cuitDespachante>?</cuitDespachante>
<cantBultos>?</cantBultos>
<arrayCantSolicitadas>
<!--1 or more repetitions:-->
<cantPorDeposito>
<deposito>?</deposito>
<cantidad>?</cantidad>
</cantPorDeposito>
</arrayCantSolicitadas>
</tab:solicitarCathesTabacoImportadoRequest>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<solicitarCathesTabacoImportadoRequest>** es del tipo **SolicitarCathesTabacoImportadoRequestType.** Contiene los datos necesarios para la generación de CATHEs para un despacho de importación determinado. 

|**Campo / Grupo**|**Descripción**|**Obligatori**<br>**o**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
||Contiene||||
|auth|información<br>referente a la<br>autenticación|S|AuthType|--|



```
32
```

**_Solicitar CATHEs para tabaco importado_** 

|**Campo / Grupo**|**Descripción**|**Obligatori**<br>**o**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|inicial|Indica<br>si<br>se<br>solicitan<br>códigos<br>para<br>tabaco<br>en<br>hebras<br>correspondien<br>te<br>al<br>stock<br>inicial|N|SiNoSimpleType|1|
|nroDespachoImp|N°<br>de<br>despacho<br>de<br>importación|S|DespachoImportacionSimpleT<br>ype||
|cuitDespachante|Cuit<br>del<br>despachante<br>de Aduana|S|CuitSimpleType||
|cantBultos|Total<br>de<br>bultos<br>del<br>despacho<br>de<br>importacion|S|CantidadSimpleType|--|
|arrayCantSolicitad<br>as|Lista<br>de<br>depósitos con<br>las cantidades<br>solicitadas<br>para cada uno|S|ArrayCantidadesPorDepositoT<br>ype|--|



##### **<arrayCantSolicitadas>** es del tipo **ArrayCantidadesPorDepositoType,** que es un array de **<cantPorDeposito>** del tipo **CantidadPorDepositoType.** 

Donde se detallan la cantidad de CATHEs solicitados por depósito. Está compuesto por los siguientes campos: 

##### **<u><cantPorDeposito></u>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|deposito|Número del depósito<br>donde se encuentra el<br>CATA|S|long||
|cantidad|Cantidad de CATHEs a<br>generar|S|CantidadSimple<br>Type|--|



#### **2.4.5.2 Mensaje de Respuesta** 

##### **Esquema:** 

```
33
```

**_Solicitar CATHEs para tabaco importado_** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0034-01.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0034-02.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0034-03.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> <soapenv:Header/> <soapenv:Body> <tab:solicitarCathesTabacoImportadoResponse> <resultado>?</resultado> <!--Optional:--> <arrayCathes> <!--1 or more repetitions:--> <datosCathes> <cathe>?</cathe> <deposito>?</deposito> </datosCathes> </arrayCathes> <!--Optional:--> <observaciones> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </observaciones> <!--Optional:--> <errores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </errores> <!--Optional:--> 

```
34
```

**_Solicitar CATHEs para tabaco importado_** 

<eventos> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </eventos> </tab:solicitarCathesTabacoImportadoResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<solicitarCathesTabacoImportadoResponse>** es del tipo **SolicitarCathesTabacoImportadoResponseType** . Contiene el resultado del proceso de la solicitud de códigos de autorización para tabaco importado. 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|1|
|arrayCathes|Lista de códigos de<br>autorización (CATHEs)<br>generados para el<br>depósito|N|ArrayCathesGeneradosT<br>ype|--|
|observaciones|Si<br>la<br>solicitud<br>fue<br>aceptada<br>con<br>observaciones,<br>en<br>caso de corresponder.|N|ArrayCodigoDescripcion<br>Type|--|
|errores|Si la solicitud<br>fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigoDescripcion<br>Type|--|
|eventos|Contiene,<br>de<br>existir,<br>anuncios informativos<br>del sistema.|N|ArrayCodigoDescripcion<br>Type|--|



##### **<arrayCathes>** es del tipo **<ArrayCathesGeneradosType>** . Contiene los códigos generados para el depósito. 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|cathe|Código de Autorizacion de<br>tabaco acondicionado|S|Cod<br>Autorizacio<br>nSimpleType|
|deposito|Depósito para el que fue<br>generado|S|long|



#### **2.4.5.3 Ejemplo para “Solicitar CATHEs para tabaco importado ”** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> 

```
35
```

**_Solicitar CATHEs para tabaco importado_** 

<soapenv:Header/> <soapenv:Body> <tab:solicitarCathesTabacoImportadoRequest> <auth> <token>?</token> <sign>?</sign> <cuitRepresentada>12345678901</cuitRepresentada> </auth> <!--Optional:--> <inicial>N</inicial> <nroDespachoImp>99999ZZZZ999999E</nroDespachoImp> <cuitDespachante>66666666666</cuitDespachante> <cantBultos>50</cantBultos> <arrayCantSolicitadas> <!--1 or more repetitions:--> <cantPorDeposito> <deposito>1</deposito> <cantidad>30</cantidad> </cantPorDeposito> <cantPorDeposito> <deposito>2</deposito> <cantidad>20</cantidad> </cantPorDeposito> </arrayCantSolicitadas> </tab:solicitarCathesTabacoImportadoRequest> </soapenv:Body> </soapenv:Envelope> 

#### **2.4.5.4 Validaciones del Negocio** 

##### **<mark><solicitarCathesTabacoImportadoRequest></mark>** 

##### **<mark><auth></mark>** 

|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|cuitRepresentada|100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|cuitRepresentada|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
|cuitRepresentada|102|No debe registrar inconvenientes con<br>su domicilio fiscal|Rechaza|
|cuitRepresentada|103|Debe tener registrado domicilio fiscal<br>electrónico|Rechaza|
|cuitRepresentada|104|Debe tener una actividad tabacalera<br>vigente|Rechaza|
|**</auth>**||||



```
36
```

**_Solicitar CATHEs para tabaco importado_** 

|**Campo /**<br>**concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|---|---|---|---|
|cuitDespachante|1300|Debe ser válida|Rechaza|
|deposito|200|Debe ser un depósito con domicilio<br>comercial válido|Rechaza|
|deposito|1301|El depósito no debe repetirse en la<br>lista de cantidadespor depósito.|Rechaza|
|cantBultos y<br>cantidad|1302|La sumatoria de los campos cantidad<br>indicada para cada deposito no puede<br>superar la cantidad de bultos del<br>despacho de importacion|Rechaza|



##### **<mark></solicitarCathesTabacoImportadoRequest></mark>** 

```
37
```

**_Vincular CATHEs solicitados para tabaco elaborado_** 

### **2.4.6 Vincular CATHEs solicitados para tabaco elaborado** 

Mediante este método se podrá informar las características del tabaco elaborado vinculado a los códigos de autorización de tabaco para elaboración ya solicitados (CATHE) 

La vinculación de CATHEs involucra datos de elaboración de los mismos y la lista de los CATHEs / CATAs utilizados en su elaboración. 

Para cada uno de estos CATHE/CATA que se indique que fue utilizado se debe informar la cantidad de kilos usada del mismo, con la que se actualizarán los kilos. En caso de utilizarse la totalidad de los kilos netos disponibles, el CATHE/CATA se dará de baja automáticamente, imposibilitando la reutilización de los mismos. 

Si en un proceso de elaboración se realiza recupero de hebras se puede realizar la vinculación de este tabaco a los CATHE indicando con la marca dispuesta a tal fin. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se actualizan los CATHEs vinculados. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la actualización de la información. 

#### **2.4.6.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0038-11.png)


```
38
```

**_Vincular CATHEs solicitados para tabaco elaborado_** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0039-01.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0039-02.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0039-03.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0039-04.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:vincularCathesTabacoElaboradoRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
<recupero>?</recupero>
<tipoMercaderia>?</tipoMercaderia>
<!--Optional:-->
<fechaElaboracion>?</fechaElaboracion>
<!--Optional:-->
<nroOrdenProduccion>?</nroOrdenProduccion>
<arrayCathesElaborados>
<!--1 or more repetitions:-->
```

```
39
```

**_Vincular CATHEs solicitados para tabaco elaborado_** 

```
<datosTabacoElaborado>
<cathe>?</cathe>
<cuitTitular>?</cuitTitular>
<kilosBrutos>?</kilosBrutos>
<kilosNetos>?</kilosNetos>
</datosTabacoElaborado>
</arrayCathesElaborados>
<!--Optional:-->
<arrayCathesUsados>
<!--1 or more repetitions:-->
<datosCatheUsado>
<cathe>?</cathe>
<kilosNetos>?</kilosNetos>
</datosCatheUsado>
</arrayCathesUsados>
<!--Optional:-->
<arrayCatasUsados>
<!--1 or more repetitions:-->
<datosCataUsado>
<cata>?</cata>
<kilosNetos>?</kilosNetos>
</datosCataUsado>
</arrayCatasUsados>
</tab:vincularCathesTabacoElaboradoRequest>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<vincularCathesTabacoElaboradoRequest>** es del tipo **VincularCathesTabacoElaboradoRequestType.** Contiene los datos necesarios para la vinculación de CATHEs de tabaco elaborado. 

|**Campo / Grupo**|**Descripción**|**Obligator**<br>**io**|**Tipo**|**Longit**<br>**ud**|
|---|---|---|---|---|
|auth|Contiene información<br>referente<br>a<br>la<br>autenticación|S|AuthType|--|
|recupero|Indica si se solicitan<br>códigos para tabaco<br>en<br>hebras<br>correspondiente al<br>stock inicial|S|SiNoSimpleType|--|
|tipoMercaderia|Código del tipo de<br>mercadería<br>vinculada al CATHE.<br>Para consultar<br>los<br>posibles valores ver<br>método:|S|short|2|



```
40
```

**_Vincular CATHEs solicitados para tabaco elaborado_** 

|**Campo / Grupo**|**Descripción**|**Obligator**<br>**io**|**Tipo**|**Longit**<br>**ud**|
|---|---|---|---|---|
||consultarTiposMerca<br>deria||||
|fechaElaboracion|Fecha de elaboración<br>de los CATHEs que<br>se están vinculando|N|date|--|
|nroOrdenProduccio<br>n|Orden de producción|N|OrdenProduccionSimple<br>Type|--|
|arrayCathesElabor<br>ados|Lista de CATHEs con<br>los<br>datos<br>cuya<br>vinculación<br>se<br>informa|S|ArrayCathesElaborados<br>Type|--|
|arrayCathesUsados|Lista<br>de<br>CATHEs<br>cuya vinculación se<br>informa|N|ArrayCathesUsadosTy<br>p e|--|
|arrayCatasUsados|Lista<br>de<br>CATHEs<br>cuya vinculación se<br>informa|N|ArrayCatasUsadosType|--|



##### **<arrayCathesElaborados>** es del tipo **ArrayCathesElaboradosType,** que es un array de **<datosTabacoElaborado>** del tipo **DatosTabacoElaboradoType.** 

Donde se detallan los datos del tabaco vinculado al CATHE. 

Está compuesto por los siguientes campos: 

##### **<u><datosTabacoElaborado></u>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|cathe|Código de Autorización de<br>tabaco elaborado cuyo<br>detalle se informa|S|long||
|cuitTitular|Cuit del Titular del tabaco<br>vinculado al Cathe|S|CuitSimpleType|--|
|kilosBrutos|Peso bruto del tabaco<br>vinculado al Cathe|S|KilosSimpleTy<br>p<br>e|--|
|kilosNetos|Peso neto del tabaco<br>vinculado al Cathe|S|KilosSimpleTyp<br>e|--|



##### **<arrayCathesUsados>** es del tipo **ArrayCathesUsadosType,** que es un array de **<datosCatheUsado>** del tipo **DatosCatheUsadoType.** 

Donde se detallan los CATHE y los kilos netos utilizados de cada uno para la elaboración del lote de CATHEs cuya vinculación se informa. Está compuesto por los siguientes campos: 

##### **<u><datosCodigoUsado></u>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|cathe|Código de Autorización de|S|long|14|



```
41
```

**_Vincular CATHEs solicitados para tabaco elaborado_** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
||tabaco elaborado cuyo<br>detalle se informa||||
|kilosNetos|Peso neto del tabaco<br>vinculado al lote de Cathe|S|KilosSimpleTy<br>p<br>e|--|



##### **<arrayCatasUsados>** es del tipo **ArrayCatasUsadosType,** que es un array de **<datosCataUsado>** del tipo **DatosCataUsadoType.** 

Donde se detallan los CATA y los kilos netos utilizados de cada uno para la elaboración del lote de CATHEs cuya vinculación se informa. 

Está compuesto por los siguientes campos: 

##### **<u><datosCodigoUsado></u>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|cata|Código de Autorización de<br>tabaco elaborado cuyo<br>detalle se informa|S|long|14|
|kilosNetos|Peso neto del tabaco<br>vinculado al lote de Cathe|S|KilosSimpleTy<br>p<br>e|--|



#### **2.4.6.2 Mensaje de Respuesta** 

**Esquema:** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0042-09.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> <soapenv:Header/> <soapenv:Body> <tab:vincularCathesTabacoElaboradoResponse> <resultado>?</resultado> <!--Optional:--> 

```
42
```

**_Vincular CATHEs solicitados para tabaco elaborado_** 

<observaciones> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </observaciones> <!--Optional:--> <errores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </errores> <!--Optional:--> <eventos> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </eventos> </tab:vincularCathesTabacoElaboradoResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<vincularCathesTabacoElaboradoResponse>** es del tipo **VincularCathesTabacoElaboradoResponseType** . Contiene el resultado del proceso de la vinculación de códigos de autorización para tabaco elaborado. 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|1|
|observaciones|Si<br>la<br>solicitud<br>fue<br>aceptada<br>con<br>observaciones,<br>en<br>caso de corresponder.|N|ArrayCodigoDescripcion<br>Type|--|
|errores|Si la solicitud<br>fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigoDescripcion<br>Type|--|
|eventos|Contiene,<br>de<br>existir,<br>anuncios informativos<br>del sistema.|N|ArrayCodigoDescripcion<br>Type|--|



#### **2.4.6.3 Ejemplo para “Vincular CATHEs para tabaco elaborado ”** 

Recupero: 

```
43
```

**_Vincular CATHEs solicitados para tabaco elaborado_** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> <soapenv:Header/> <soapenv:Body> <tab:vincularCathesTabacoElaboradoRequest> <auth> <token>?</token> <sign>?</sign> <cuitRepresentada>12345678901</cuitRepresentada> </auth> <recupero>S</recupero> <tipoMercaderia>1</tipoMercaderia> <arrayCathesElaborados> <datosTabacoElaborado> <cathe>20170123456789</cathe> <cuitTitular>12345678901</cuitTitular> <kilosBrutos>210</kilosBrutos> <kilosNetos>200</kilosNetos> </datosTabacoElaborado> <datosTabacoElaborado> <cathe>20170123456788</cathe> <cuitTitular>12345678901</cuitTitular> <kilosBrutos>210</kilosBrutos> <kilosNetos>200</kilosNetos> </datosTabacoElaborado> <datosTabacoElaborado> <cathe>20170123456786</cathe> <cuitTitular>12345678901</cuitTitular> <kilosBrutos>210</kilosBrutos> <kilosNetos>200</kilosNetos> </datosTabacoElaborado> </arrayCathesElaborados> </tab:vincularCathesTabacoElaboradoRequest> </soapenv:Body> </soapenv:Envelope> Elaboración: <soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> <soapenv:Header/> <soapenv:Body> <tab:vincularCathesTabacoElaboradoRequest> <auth> <token>?</token> <sign>?</sign> <cuitRepresentada>12345678901</cuitRepresentada> </auth> <recupero>N</recupero> <tipoMercaderia>1</tipoMercaderia> <fechaElaboracion>2017-08-22</fechaElaboracion> <nroOrdenProduccion>P1-456</nroOrdenProduccion> <arrayCathesElaborados> <datosTabacoElaborado> <cathe>201701234567890</cathe> <cuitTitular>12345678901</cuitTitular> 

```
44
```

**_Vincular CATHEs solicitados para tabaco elaborado_** 

<kilosBrutos>210</kilosBrutos> <kilosNetos>200</kilosNetos> </datosTabacoElaborado> <datosTabacoElaborado> <cathe>201701234567898</cathe> <cuitTitular>12345678901</cuitTitular> <kilosBrutos>210</kilosBrutos> <kilosNetos>200</kilosNetos> </datosTabacoElaborado> <datosTabacoElaborado> <cathe>201701234567898</cathe> <cuitTitular>12345678901</cuitTitular> <kilosBrutos>210</kilosBrutos> <kilosNetos>200</kilosNetos> </datosTabacoElaborado> </arrayCathesElaborados> <arrayCathesUsados> <datosCatheUsado> <cathe>20171234567890</cathe> <kilosNetos>200</kilosNetos> </datosCatheUsado> </arrayCathesUsados> <arrayCatasUsados> <datosCataUsado> <cata>78031000471754</cata> <kilosNetos>150</kilosNetos> </datosCataUsado> </arrayCatasUsados> </tab:vincularCathesTabacoElaboradoRequest> </soapenv:Body> 

</soapenv:Envelope> 

#### **2.4.6.4 Validaciones del Negocio** 

##### **<mark><vincularCathesTabacoElaboradoRequest></mark>** 

|**<auth>…</auth**|**>**|||
|---|---|---|---|
|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|cuitRepresentada|100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|cuitRepresentada|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
|cuitRepresentada|102|No debe registrar inconvenientes con<br>su domicilio fiscal|Rechaza|
|cuitRepresentada|103|Debe tener registrado domicilio fiscal<br>electrónico|Rechaza|
|cuitRepresentada|104|Debe tener una actividad tabacalera<br>de manufactura vigente|Rechaza|



```
45
```

**_Vincular CATHEs solicitados para tabaco elaborado_** 

##### **<mark><auth>…</auth></mark>** 

|**Campo / concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es**<br>**superada**|
|---|---|---|---|
|tipoMercaderia|1400|El tipo de mercaderia debe ser un<br>valor válido. (Para consultar los<br>posibles valores ver método:<br>consultarTiposMercaderia)|Rechaza|
|nroOrdenProduccion|1401|Es obligatorio para tipo de mercadería<br>1 – Tabaco en Hebras<br>2 – Tabaco reconstituido|Rechaza|
|arrayCathesUsados /<br>arrayCatasUsados|1420|Si no se informa lista de CATHEs<br>usados debe informarse lista de<br>CATAs usados en la elaboración de los<br>CATHEs que se están vinculando (o<br>viceversa)|Rechaza|



##### **<mark><arrayCathesElaborados>…</arrayCathesElaborados></mark>** 

##### **<u><datosTabacoElaborado></u>** 

|**Campo / concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es**<br>**superada**|
|---|---|---|---|
|cathe|1402|Los CATHEs incluidos en la lista deben<br>ser códigos válidos, estar solicitados<br>sin haberse realizado aún su<br>vinculación.|Rechaza|
|cathe|1403|No<br>debe<br>haber<br>códigos<br>CATHEs<br>repetidos incluidos en la lista.|Rechaza|
|cathe|1404|Los CATHEs incluidos en la lista deben<br>pertenecer todos al mismo depósito.|Rechaza|
|fechaElaboracion /<br>cathe|1405|Si fechaElaboración es anterior a la de<br>entrada en vigencia de la operatoria<br>de Hebras cada CATHE debe haberse<br>solicitado para stock inicial.<br>Si fechaElaboracion es igual o<br>posterior a la de entrada en vigencia<br>de la operatoria de Hebras ningún<br>CATHE debe corresponder a stock<br>inicial.|Rechaza|
|cuitTitular|300|Debe tener una actividad tabacalera<br>de manufactura vigente|Rechaza|
|cuitTitular|301|Debe<br>estar<br>activa<br>activa<br>y<br>sin<br>limitaciones en el Sistema Registral|Rechaza|



```
46
```

**_Vincular CATHEs solicitados para tabaco elaborado_** 

##### **<mark><arrayCathesUsados>…</arrayCathesUsados></mark>** 

|**<datosCatheUsado>**||||
|---|---|---|---|
|**Campo / concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es**<br>**superada**|
|cathe|1406|Solamente deben informarse cuando<br>no se trate de recupero de hebras.<br>Los CATHEs incluidos en la lista no<br>deben aparecer repetidos.|Rechaza|
|cathe|1407|Los CATHEs incluidos en la lista de<br>CATHEs USADOS deben ser códigos<br>existentes.|Rechaza|
|cathe|1408|Los CATHEs incluidos en la lista de<br>CATHEs USADOS deben encontrarse<br>VINCULADOS.|Rechaza|
|cathe|1409|Los CATHEs incluidos en la lista de<br>CATHEs USADOS deben encontrarse<br>en el mismo depósito que los CATHEs<br>cuya elaboración se informa|Rechaza|
|kilosNetos|1410|La cantidad de Kilos Netos usados<br>debe ser menor o igual a la cantidad<br>de Kilos Netos disponibles (Los kilos<br>disponibles se obtienen de los kilos<br>netos informados al vincular el CATHE<br>menos los kilos netos usados que se<br>informen cada vez que sea usado para<br>la elaboración de un lote de CATHEs)|Rechaza|



##### **<mark><arrayCatasUsados>…</arrayCatasUsados></mark>** 

|**<datosCataUsado>**||||
|---|---|---|---|
|**Campo / concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es**<br>**superada**|
|arrayCatasUsados|1411|Solamente deben informarse cuando<br>no se trate de recupero de hebras.<br>Los CATAs incluidos en la lista no<br>deben aparecer repetidos.|Rechaza|
|arrayCatasUsados|1412|Los CATAs incluidos en la lista de<br>CATHEs USADOS deben ser códigos<br>existentes.|Rechaza|
|arrayCatasUsados|1413|Los CATAs incluidos en la lista de<br>CATAs USADOS deben encontrarse<br>VINCULADOS.|Rechaza|
|arrayCatasUsados|1414|Los CATAs incluidos en la lista de<br>CATAs USADOS deben encontrarse en<br>el mismo depósito que los CATHEs<br>cuya elaboración se informa|Rechaza|



```
47
```

**_Vincular CATHEs solicitados para tabaco elaborado_** 

|**Campo / concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es**<br>**superada**|
|---|---|---|---|
|arrayCatasUsados /<br>kilosNetos|1415|La cantidad de Kilos Netos usados No<br>debe superar la cantidad de kilos<br>disponibles que tiene el CATA (Los<br>kilos disponibles se obtienen de los<br>kilos netos informados al vincular el<br>CATA menos los kilos netos usados<br>que se informen cada vez que sea<br>usado para la elaboración de un lote<br>de CATHEs)|Rechaza|



##### **<mark></vincularCathesTabacoElaboradoRequest></mark>** 

```
48
```

**_Vincular CATHEs solicitados para tabaco importado_** 

### **2.4.7 Vincular CATHEs solicitados para tabaco importado** 

Mediante este método se podrá informar las características del tabaco importado vinculado a los códigos de autorización previamente solicitados (CATHE) 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se actualizan los CATHEs vinculados. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la actualización de la información. 

#### **2.4.7.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0049-08.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0049-09.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0049-10.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0049-11.png)


```
49
```

**_Vincular CATHEs solicitados para tabaco importado_** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> <soapenv:Header/> <soapenv:Body> <tab:vincularCathesTabacoImportadoRequest> <auth> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </auth> <arrayCathesImportados> <!--1 or more repetitions:--> <datosTabacoImportado> <cathe>?</cathe> <tipoMercaderia>?</tipoMercaderia> <fechaIngreso>?</fechaIngreso> <cuitTitular>?</cuitTitular> <kilosBrutos>?</kilosBrutos> <kilosNetos>?</kilosNetos> </datosTabacoImportado> </arrayCathesImportados> </tab:vincularCathesTabacoImportadoRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

##### **<vincularCathesTabacoImportadoRequest>** es del tipo **<VincularCathesTabacoImportadoRequestType>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Contiene<br>información<br>referente a la<br>autenticación|S|AuthType|--|
|arrayCathesImp|Lista<br>de<br>CATHEs con<br>los<br>datos<br>cuya<br>vinculación<br>se informa|S|ArrayDatosVincTabacoImportadoType|--|



**<arrayCathesImp>** es del tipo **ArrayDatosTabacoImportadoType,** que es un array de **<datosTabacoImportado>** del tipo **DatosTabacoImportadoType.** 

Donde se detallan los datos del tabaco vinculado al CATHE. 

```
50
```

**_Vincular CATHEs solicitados para tabaco importado_** 

Está compuesto por los siguientes campos: 

##### **<u><datosTabacoElaborado></u>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|cathe|Código de Autorización de<br>tabaco elaborado cuyo detalle<br>se informa|S|long||
|tipoMercaderia|Código del tipo de mercadería<br>vinculada al CATHE. Para<br>consultar los posibles valores ver<br>método:<br>consultarTiposMercaderia|S|short|2|
|fechaIngreso|Fecha de ingreso aplanta|S|date|--|
|cuitTitular|Cuit del Titular del tabaco<br>vinculado al Cathe|S|CuitSimpleType|--|
|kilosBrutos|Peso bruto del tabaco vinculado<br>al Cathe|S|KilosSimpleType|--|
|kilosNetos|Peso neto del tabaco vinculado<br>al Cathe|S|KilosSimpleType|--|



```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
```

```
<soapenv:Header/>
<soapenv:Body>
<tab:vincularCathesTabacoImportadoResponse>
<resultado>?</resultado>
<!--Optional:-->
<observaciones>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
```


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0051-06.png)


```
51
```

**_Vincular CATHEs solicitados para tabaco importado_** 

#### **2.4.7.2 Mensaje de Respuesta** 

```
</codigoDescripcion>
</observaciones>
<!--Optional:-->
<errores>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</errores>
<!--Optional:-->
<eventos>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</eventos>
</tab:vincularCathesTabacoImportadoResponse>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<vincularCathesTabacoImportadoResponse>** es del tipo **VincularCathesTabacoImportadoResponseType** . Contiene el resultado del proceso de la vinculación de códigos de autorización para tabaco elaborado. 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|1|
|observaciones|Si<br>la<br>solicitud<br>fue<br>aceptada<br>con<br>observaciones,<br>en<br>caso de corresponder.|N|ArrayCodigoDescripcion<br>Type|--|
|errores|Si la solicitud<br>fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigoDescripcion<br>Type|--|
|eventos|Contiene,<br>de<br>existir,<br>anuncios informativos<br>del sistema.|N|ArrayCodigoDescripcion<br>Type|--|



```
52
```

**_Vincular CATHEs solicitados para tabaco importado_** 

#### **2.4.7.3 Ejemplo para “Vincular CATHEs solicitados para tabaco importado”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:vincularCathesTabacoImportadoRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>12345678901</cuitRepresentada>
</auth>
<arrayCathesImp>
<!--1 or more repetitions:-->
<datosTabacoImportado>
<cathe>20170123456789</cathe>
<tipoMercaderia>1</tipoMercaderia>
<fechaIngreso>2014-08-05</fechaIngreso>
<cuitTitular>66666666666</cuitTitular>
<kilosBrutos>210</kilosBrutos>
<kilosNetos>200</kilosNetos>
</datosTabacoImportado>
</arrayCathesImp>
</tab:vincularCathesTabacoImportadoRequest>
</soapenv:Body>
</soapenv:Envelope>
```

#### **2.4.7.4 Validaciones del Negocio** 

##### **<mark><vincularCathesTabacoImportadoRequest></mark>** 

##### **<mark><auth>…</auth></mark>** 

|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|cuitRepresentada|100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|cuitRepresentada|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
|cuitRepresentada|102|No debe registrar inconvenientes con<br>su domicilio fiscal|Rechaza|
|cuitRepresentada|103|Debe tener registrado domicilio fiscal<br>electrónico|Rechaza|
|cuitRepresentada|104|Debe tener una actividad tabacalera<br>vigente|Rechaza|



```
53
```

**_Vincular CATHEs solicitados para tabaco importado_** 

##### **<mark><datosTabacoImportado>…</datosTabacoImportado></mark>** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|tipoMercaderia|1500|El tipo de mercaderia debe ser un<br>valor válido. (Para consultar los<br>posibles valores ver método:<br>consultarTiposMercaderia)|Rechaza|
|cathe|1501|No<br>debe<br>haber<br>códigos<br>CATHEs<br>repetidos incluidos en la lista.|Rechaza|
|cathe|1502|No debe haberse informado aún su<br>vinculación|Rechaza|
|cathe /<br>fechaIngreso|1503|Si fechaIngreso es anterior a la de<br>entrada en vigencia de la operatoria<br>de Hebras el CATHE debe haberse<br>solicitado para stock inicial.<br>Si fechaIngreso es igual o posterior a<br>la de entrada en vigencia de la<br>operatoria de Hebras el CATHE no<br>debe corresponder a stock inicial.|Rechaza|
|cuitTitular|300|Debe tener una actividad tabacalera<br>de manufactura vigente|Rechaza|
|cuitTitular|301|Debe<br>estar<br>activa<br>activa<br>y<br>sin<br>limitaciones en el Sistema Registral|Rechaza|



##### **<mark></vincularCathesTabacoImportadoRequest></mark>** 

```
54
```

**_Informar bajas de CATHEs por elaboración de productos_** 

### **2.4.8 Informar bajas de CATHEs por elaboración de productos** 

Este método permite informar la elaboración de productos de un depósito para cada día en el que se utilizaron CATHEs, los que serán dados de baja automáticamente, imposibilitando la reutilización de los mismos. 

Se debe indicar también el tipo de producto en que fue utilizado cada CATHE. 

En caso de tener que rectificar la elaboración ya informada para un día determinado, se debe volver a realizar el envío completo para la misma fecha, indicando que se trata de una rectificativa. Se dejará sin efecto el informe anterior y quedarán dados de baja los CATHEs incluídos en el informe rectificado. 

El envío original para la elaboración de productos en un depósito y fecha determinados, debe realizarse indicando que se trata de rectificativa 0. Los sucesivos informes para la misma fecha y depósito deben indicarse con el nro. de rectificativa inmediato siguiente. 

#### **2.4.8.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0055-08.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0055-09.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0055-10.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0055-11.png)


##### **Request Completo** 

```
55
```

**_Informar bajas de CATHEs por elaboración de productos_** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:informarElaboracionProductosRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
<deposito>?</deposito>
<fechaElaboracion>?</fechaElaboracion>
<rectificativa>?</rectificativa>
<arrayCathesBajas>
<!--1 or more repetitions:-->
<datosCatheProducto>
<cathe>?</cathe>
<tipoProducto>?</tipoProducto>
<!--Optional:-->
<descripcionOtroProducto>?</descripcionOtroProducto>
</datosCatheProducto>
</arrayCathesBajas>
</tab:informarElaboracionProductosRequest>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

##### **<informarElaboracionProductosRequest>** es del tipo **IormarElaboracionProductosRequestType** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Contiene<br>información referente a la<br>autenticación.|S|AuthType|--|
|deposito|Número del depósito para el<br>que se informa la baja de<br>CATHEs por elaboración de<br>productos|S|long|--|
|fechaElaboracion|Fecha<br>de<br>elaboración<br>de<br>productos|S|date|--|
|rectificativa|Indica si el informe es<br>original o rectificativa de uno<br>ya realizado.<br>0 = original<br>1,2,… = nro. de rectificativa|N|RectificativaSimple<br>Type|--|
|arrayCathesBajas|Lista<br>de<br>CATHEs<br>con<br>los|S|ArrayCathesProduct|--|



```
56
```

**_Informar bajas de CATHEs por elaboración de productos_** 

|datos de la elaboración en la|osType|
|---|---|
|que fueron usados||



**<arrayCathesBajas>** es del tipo **<ArrayCathesProductosType>** . Que es un array de **<datosCatheProducto>** del tipo **DatosCatheProductoType.** Contiene los códigos que se darán de baja por haber sido utilizados en la elaboración de productos. 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|cathe|Código de Autorizacion<br>de tabaco acondicionado|S|Cod<br>AutorizacionSimpleTy<br>p<br>e|
|tipoProducto|Codigo del producto<br>elaborado. Para consultar<br>los posibles valores ver<br>método:<br>consultarTiposProductoEl<br>aborado|S|short|
|descripcionOtroPr<br>oducto|Descripcion del producto<br>elaborado cuando se<br>trate del código 4 - Otro|N|DescripcionSimpleType|



#### **2.4.8.2 Mensaje de Respuesta** 

##### **Esquema – Response Completo** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:informarElaboracionProductosResponse>
<resultado>?</resultado>
<!--Optional:-->
<observaciones>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</observaciones>
<!--Optional:-->
<errores>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</errores>
<!--Optional:-->
<eventos>
```

```
57
```

**_Informar bajas de CATHEs por elaboración de productos_** 

```
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</eventos>
</tab:informarElaboracionProductosResponse>
</soapenv:Body>
</soapenv:Envelope>
```

##### Donde: 

##### **<informarElaboracionProductosResponse>** es del tipo **InformarElaboracionProductosResponseType** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0058-04.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0058-05.png)


##### **<u><InformarElaboracionProductosResponseType></u>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoType|--|
|observaciones|Indica los depósitos<br>para los que se hayan<br>modificado los<br>parámetros informados,<br>en caso de<br>corresponder.|N|ArrayCodigoDescri<br>pcioneType|--|
|errores|Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigoDescri<br>pcioneType|--|
|eventos|Contiene, de existir, los<br>anuncios informativos<br>del sistema.|N|ArrayCodigoDescri<br>pcioneType|--|



```
58
```

**_Informar bajas de CATHEs por elaboración de productos_** 

#### **2.4.8.3 Ejemplo para “** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:informarElaboracionProductosRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>12345678901</cuitRepresentada>
</auth>
<deposito>15</deposito>
<fechaElaboracion>2017-08-15</fechaElaboracion>
<rectificativa>0</rectificativa>
<arrayCathes>
<datosCatheProducto>
<cathe>20171600135808</cathe>
<tipoProducto>2</tipoProducto>
</datosCatheProducto>
<datosCatheProducto>
<cathe>20171600135828</cathe>
<tipoProducto>99</tipoProducto>
<descripcionOtroProducto>Otro producto
</descripcionOtroProducto>
</datosCatheProducto>
<datosCatheProducto>
<cathe>20171600135848</cathe>
<tipoProducto>1</tipoProducto>
</datosCatheProducto>
</arrayCathes>
</tab:informarElaboracionProductosRequest>
</soapenv:Body>
</soapenv:Envelope>
```

#### **2.4.8.4 Validaciones del Negocio** 

**<mark><informarElaboracionProductosRequest></mark>** 

|**<auth>…</aut**|**h>**|||
|---|---|---|---|
|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|



```
59
```

**_Informar bajas de CATHEs por elaboración de productos_** 

|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|cuitRepresentada|100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|cuitRepresentada|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
|cuitRepresentada|102|No debe registrar inconvenientes con<br>su domicilio fiscal|Rechaza|
|cuitRepresentada|103|Debe tener registrado domicilio fiscal<br>electrónico|Rechaza|
|cuitRepresentada|104|Debe tener una actividad tabacalera<br>de manufactura vigente|Rechaza|



##### **<mark><auth>…</auth></mark>** 

|**Campo /**<br>**concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|---|---|---|---|
|deposito|200|Debe ser un depósito con domicilio<br>comercial válido|Rechaza|
|fechaElaboracion|1600|Debe ser una fecha anterior o igual a<br>la fecha del día.|Rechaza|
|rectificativa /<br>deposito /<br>fechaElaboracion|1601|Si se indica valor 0 para<br><rectificativa>, se trata del envío<br>original.<br>Debe ser el primer informe que se<br>realiza para el deposito y la<br>fechaElaboracion.|Rechaza|
|rectificativa /<br>deposito /<br>fechaElaboracion|1602|Si se indica un nro. mayor a 0 para<br><rectificativa> se trata de un nuevo<br>informe que rectifica uno anterior.<br>Debe existir un informe previo para<br>el deposito y la fechaElaboracion,<br>donde el nro. de rectificativa debe<br>ser el correlativo anterior al indicado<br>en el informe actual|Rechaza|
|rectificativa /<br>deposito /<br>fechaElaboracion|1603|Si se indica un nro. mayor a 0 para<br><rectificativa> el nro. de<br>rectificativa debe ser el correlativo<br>anterior al indicado en el informe<br>actual|Rechaza|



##### **<mark><arrayCathes>…</arrayCathes></mark>** 

##### **<u><datosCatheProducto></u>** 

|**Campo / Concepto**|**Código de**<br>**Error**|**Validación**|**No es**<br>**superada**|
|---|---|---|---|
|cathe|1604|No<br>deben<br>informarse<br>códigos repetidos en la<br>lista|Rechaza|



```
60
```

**_Informar bajas de CATHEs por elaboración de productos_** 

|**Campo / Concepto**|**Código de**<br>**Error**|**Validación**|**No es**<br>**superada**|
|---|---|---|---|
|cathe|1605|Debe corresponder a un<br>código VINCULADO|Rechaza|
|cathe / deposito|1606|Debe encontrarse en el<br>depósito indicado|Rechaza|
|tipoProducto|1607|El tipo de producto<br>debe ser un valor<br>válido. (Para consultar<br>los posibles valores ver<br>método:<br>consultarTiposProducto<br>Elaborado)|Rechaza|
|tipoProducto /<br>descripcionOtroProdu<br>cto|1608|Si<br>tipoProducto<br>=<br>4<br>debe<br>aclarar<br>la<br>descripción<br>del<br>producto elaborado|Rechaza|



```
61
```

**_Solicitar desnaturalización de CATHEs_** 

### **2.4.9 Solicitar desnaturalización de CATHEs** 

Este método permite solicitar la desnaturalización de CATHEs que van a realizarse, generando una solicitud de Verificación. 

La solicitud de desnaturalización generada quedará “pendiente de procesar”. 

Una vez realizada la verificación, ésta dará como resultado una de las siguientes opciones: 

- A - Procedente la baja de la totalidad de los CATHE solicitados 

- B – No procedente la baja de la totalidad de los CATHE solicitados 

C - Procedente la baja de los CATHE que se detallan 

De acuerdo a la opción resultante de la verificación se reflejará la desnaturalización de los CATHEs incluídos en la solicitud. Mientras tanto, los CATHE incluídos en la solicitud no podrán participar de ninguna otra operación. 

#### **2.4.9.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0062-11.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0062-12.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0062-13.png)


```
62
```

**_Solicitar desnaturalización de CATHEs_** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> 

<soapenv:Header/> <soapenv:Body> <tab:solicitarDesnaturalizacionRequest> <auth> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </auth> <deposito>?</deposito> <fecha>?</fecha> <motivo>?</motivo> <arrayCathes> <!--1 or more repetitions:--> <cathe>?</cathe> </arrayCathes> </tab:solicitarDesnaturalizacionRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<solicitarDesnaturalizacionRequest>** es del tipo **SolicitarDesnaturalizacionRequestType.** Contiene la información necesaria para generar una solicitud de desnaturalización de CATHE 

##### **<u><solicitarDesnaturalizacionRequest></u>** 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Contien<br>información<br>referente<br>a<br>la<br>autenticación|S|AuthType|--|
|deposito|Número<br>del<br>depósito<br>donde<br>se encuentran<br>los CATHEs a<br>desnaturalizar|S|long|--|
|fecha|Fecha en que se<br>va a realizar la<br>desnaturalizació<br>n|S|date|--|
|arrayCathes|Lista de CATHEs<br>que van a ser<br>desnaturalizados|S|ArrayCathesType|--|



```
63
```

**_Solicitar desnaturalización de CATHEs_** 

**<arrayCathes>** es del tipo **<ArrayCathesType>** . Contiene los códigos del tabaco a desnaturalizar. 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|th|Código de Autorizacion de|S|Cod<br>Autorizacio|
|cae|tabaco acondicionado||nSimpleType|



#### **2.4.9.1 Mensaje de Respuesta** 

##### **Esquema:** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0064-05.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0064-06.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> <soapenv:Header/> <soapenv:Body> <tab:solicitarDesnaturalizacionResponse> <resultado>?</resultado> <!--Optional:--> <idSolicitud>?</idSolicitud> <!--Optional:--> <observaciones> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </observaciones> <!--Optional:--> <errores> <!--1 or more repetitions:--> <codigoDescripcion> 

```
64
```

**_Solicitar desnaturalización de CATHEs_** 

<codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </errores> <!--Optional:--> <eventos> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </eventos> </tab:solicitarDesnaturalizacionResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<solicitarDesnaturalizacionResponse>** es del tipo **SolicitarDesnaturalizacionResponseType** . Contiene el resultado de la generación de la solicitud de desnaturalización. 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|1|
|idSolicitud|Si la solicitud es<br>Aprobada, este nro.<br>identifica la solicitud<br>generada.|N|long|--|
|observaciones|Si<br>la<br>solicitud<br>fue<br>aceptada<br>con<br>observaciones,<br>en<br>caso de corresponder.|N|ArrayCodigoDescripcion<br>Type|--|
|errores|Si<br>la<br>solicitud<br>fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigoDescripcion<br>Type|--|
|eventos|Contiene,<br>de<br>existir,<br>anuncios informativos<br>del sistema.|N|ArrayCodigoDescripcion<br>Type|--|



#### **2.4.9.2 Ejemplo para “Solicitar desnaturalización de CATHEs ”** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> 

```
65
```

**_Solicitar desnaturalización de CATHEs_** 

<soapenv:Header/> <soapenv:Body> <tab:solicitarDesnaturalizacionRequest> <auth> <token>?</token> <sign>?</sign> <cuitRepresentada>12345678901</cuitRepresentada> </auth> <deposito>5</deposito> <fecha>2017-10-12</fecha> <motivo>Detalle del motivo de la desnaturalizacion</motivo> <arrayCathes> <cathe>20171600135861</cathe> <cathe>20171600135862</cathe> <cathe>20171600135863</cathe> <cathe>20171600135864</cathe> <cathe>20171600135865</cathe> <cathe>20171600135866</cathe> </arrayCathes> </tab:solicitarDesnaturalizacionRequest> </soapenv:Body> </soapenv:Envelope> 

#### **2.4.9.3 Validaciones del Negocio** 

##### **<mark><solicitarDesnaturalizacionRequest></mark>** 

|**<auth>**||||
|---|---|---|---|
|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|cuitRepresentada|100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|cuitRepresentada|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
|cuitRepresentada|102|No debe registrar inconvenientes con<br>su domicilio fiscal|Rechaza|
|cuitRepresentada|103|Debe tener registrado domicilio fiscal<br>electrónico|Rechaza|
|cuitRepresentada|104|Debe tener una actividad tabacalera<br>de manufactura vigente|Rechaza|



```
66
```

**_Solicitar desnaturalización de CATHEs_** 

##### **<mark></auth></mark>** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|deposito|200|Debe ser un depósito con domicilio<br>comercial válido|Rechaza|
|fecha|1700|La fecha de desnaturalización debe<br>ser posterior a la fecha del día en que<br>se realiza la solicitud.|Rechaza|
|fecha|1701|La fecha de desnaturalización debe<br>ser posterior en 15 días corridos a la<br>fecha del día en que se realiza la<br>solicitud.|Observa|
|arrayCathes|1702|No debe haber CATHEs repetidos en<br>la lista|Rechaza|
|arrayCathes|1703|Cada CATHE debe ser un código<br>válidoyen estado VINCULADO|Rechaza|
|arrayCathes /<br>cuitRepresenta<br>da/deposito|1704|Cada<br>CATHE<br>debe<br>estar<br>en<br>el<br>depósito indicado.|Rechaza|



##### **<mark></solicitarDesnaturalizacionRequest></mark>** 

```
67
```

**_Solicitar cambio de titularidad sin movimiento físico_** 

### **2.4.10 Solicitar cambio de titularidad sin movimiento físico** 

Este método permite informar el cambio de titularidad del tabaco vinculado a un grupo de CATHEs, sin que se realice el movimiento físico de los mismos. 

La solicitud de cambio de titularidad debe ser realizada por quien tenga en depósito los CATHEs, y quedará generada en un estado pendiente de recibir las aprobaciones del comprador y vendedor que sean necesarias. 

Si quien genera la solicitud es el vendedor, la solicitud necesitará la aprobación del comprador. Si se trata del comprador la solicitud debe ser aprobada solamente por el vendedor. Y en caso que no sea ni el comprador ni el vendedor del tabaco quien tenga los CATHEs en depósito y genere la solicitud, la misma deberá ser aprobada por ambos. 

Para realizar consultas de solicitudes de cambio de titularidad sin movimiento físico y las aprobaciones correspondientes, están disponibles las operaciones “Consultar Solicitudes de cambio de titularidad de CATHEs pendientes” y “Confirmar cambio de titularidad de CATHEs sin movimiento físico” 

Al momento de generar la solicitud de cambio de titularidad se deben  informar los datos del comprobante involucrado en la operación. 

El cambio de titularidad se hará efectivo cuando la solicitud reciba todas las aprobaciones necesarias y figure en estado “Aprobada”. Mientras tanto, ninguno de los CATHE incluídos en la misma podrá participar en otra operación. 

#### **2.4.10.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0068-10.png)


```
68
```

**_Solicitar cambio de titularidad sin movimiento físico_** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0069-01.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0069-02.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> <soapenv:Header/> <soapenv:Body> <tab:solicitarCambioTitularSinMovFisicoRequest> <auth> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </auth> <cuitComprador>?</cuitComprador> <cuitVendedor>?</ cuitVendedor > <fechaCambio>?</fechaCambio> <modoFactura>?</modoFactura> <tipoComprobante>?</tipoComprobante> <puntoVenta>?</puntoVenta> <numeroComprobante>?</numeroComprobante> <importeNetoGravado>?</importeNetoGravado> <importeTotal>?</importeTotal> <arrayCathes> <!--1 or more repetitions:--> <cathe>?</cathe> </arrayCathes> </tab:solicitarCambioTitularSinMovFisicoRequest> </soapenv:Body> </soapenv:Envelope> 

```
69
```

**_Solicitar cambio de titularidad sin movimiento físico_** 

Donde: 

**<solicitarCambioTitularSinMovFisicoRequest>** es del tipo **SolicitarCambioTitularSinMovFisicoRequestType.** Contiene la información necesaria para generar una solicitud de cambio de titularidad de CATHE 

##### **<u><solicitarCambioTitularSinMovFisicoRequest></u>** 

|**Campo / Grupo**|**Descripción**|**Obligator**<br>**io**|**Tipo**|**Longit**<br>**ud**|
|---|---|---|---|---|
||Contiene información<br><br>||||
|auth|referente<br>a<br>la<br>autenticación|S|AuthType|--|
|cuitComprador|Cuit del nuevo titular<br>del tabaco|S|long|--|
|cuitVendedor|Cuit del actual titular<br>del tabaco|S|long|--|
|fechaCambio|Fecha del cambio de<br>titularidad|S|date|--|
|modoFactura|Modalidad<br>de<br>facturación<br>(Papel/Electrónica)|S|date|--|
|tipoComprobante|Tipo del comprobante.<br>Para<br>consultar<br>los<br>posibles<br>valores<br>ver<br>método:<br>_consultarTiposComprob_<br>_ante_|S|Short|3|
|puntoVenta|Punto<br>de<br>venta<br>del<br>comprobante|S|NumeroPtoVtaSimple<br>Type|--|
|numeroComproba<br>nte|Número<br>del<br>comprobante|S|NumeroCbteSimpleType|--|
|importeNetoGrav<br>ado|Importe Neto Gravado<br>del comprobante|S|ImporteSimpleType|--|
|importeTotal|Importe<br>Total<br>del<br>comprobante|S|ImporteSimpleType|--|
|arrayCathes|Lista de CATHEs que<br>cambian de titularidad|S|ArrayCathesType|--|



##### **<mark><auth></mark>** <mark>es del tipo</mark> **<mark>AuthType.</mark>** <mark>Contiene la información referente a la autenticación</mark> 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devueltopor el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente<br>representado|S|long|11|



**<arrayCathes>** es del tipo **ArrayCathesType,** que es un array de **<CATHE>** del tipo **CodAutorizacionTabacoSimpleType.** 

```
70
```

**_Solicitar cambio de titularidad sin movimiento físico_** 

Donde se detallan cada uno de los CATHE para los que se informa el cambio de titularidad. 

#### **2.4.10.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0071-04.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0071-05.png)


#### **2.4.10.3 Ejemplo para “Solicitar cambio de titularidad sin movimiento físico”** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> <soapenv:Header/> <soapenv:Body> <tab:solicitarCambioTitularSinMovFisicoRequest> <auth> <token>?</token> <sign>?</sign> <cuitRepresentada>12345678901</cuitRepresentada> </auth> <cuitComprador>66666666666</cuitComprador> <cuitVendedor>44444444444</cuitVendedor> <fechaCambio>2017-08-23</fechaCambio> <modoFactura>E</modoFactura> <tipoComprobante>1</tipoComprobante> <puntoVenta>2</puntoVenta> <numeroComprobante>584</numeroComprobante> <importeNetoGravado>5000</importeNetoGravado> <importeTotal>6050</importeTotal> <arrayCathes> 

```
71
```

**_Solicitar cambio de titularidad sin movimiento físico_** 

<cathe>20171600136521</cathe> <cathe>20171600136522</cathe> <cathe>20171600136523</cathe> <cathe>20171600136524</cathe> <cathe>20171600136525</cathe> <cathe>20171600136526</cathe> </arrayCathes> </tab:solicitarCambioTitularSinMovFisicoRequest> </soapenv:Body> </soapenv:Envelope> 

#### **2.4.10.4 Validaciones del Negocio** 

##### **<mark><solicitarCambioTitularSinMovFisicoRequest></mark>** 

##### **<mark><auth></mark>** 

|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|cuitRepresentada|100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|cuitRepresentada|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
|cuitRepresentada|102|No debe registrar inconvenientes con<br>su domicilio fiscal|Rechaza|
|cuitRepresentada|103|Debe tener registrado domicilio fiscal<br>electrónico|Rechaza|
|cuitRepresentada|104|Debe tener una actividad tabacalera<br>vigente|Rechaza|



##### **<mark></auth></mark>** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|cuitComprador|104|Deberá tener una actividad tabacalera<br>vigente|Rechaza|
|cuitComprador|105|La cuit no debe tener inconsistencias|Rechaza|
|cuitVendedor /<br>puntoVenta /<br>tipoComproban<br>te /<br>numeroCompro<br>bante|1800|Debe ser un comprobante válido|Rechaza|



```
72
```

**_Solicitar cambio de titularidad sin movimiento físico_** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|arrayCathes|1801|Cada CATHE debe figurar una única<br>vez en la lista|Rechaza|
|arrayCathes|1802|Cada CATHE debe figurar en estado<br>VINCULADO|Rechaza|
|cuitVendedor/a<br>rrayCathes|1803|Deberá ser el actual titular del tabaco<br>vinculado a los CATHEs incluídos en<br>la solicitud.|Rechaza|
|arrayCathes|201|Cada CATHE debe figurar en el<br>depósito de quien realiza la solicitud<br>de desnaturalización|Rechaza|



##### **<mark></solicitarCambioTitularSinMovFisicoRequest></mark>** 

```
73
```

**_Confirmar cambio de titularidad de CATHEs sin movimiento físico_** 

### **2.4.11Confirmar cambio de titularidad de CATHEs sin movimiento físico** 

Mediante este método se podrá confirmar el cambio de titularidad de los códigos de autorización de tabaco (CATHE) incluídos en una solicitud que se encuentre pendiente de aprobación. 

Si la solicitud se encuentra “Pendiente de aprobación del Comprador” debe ser aprobada por quien haya sido informado como cuitComprador en la solicitud 

Si la solicitud se encuentra “Pendiente de aprobación del Vendedor” debe ser aprobada por quien haya sido informado como cuitVendedor en la solicitud 

Si quien generó la solicitud de cambio de titularidad no es el Comprador ni el Vendedor del tabaco, entonces la solicitud deberá recibir la aprobación de ambos, primeramente del Vendedor y luego pasará a estar pendiente de aprobación del Comprador. 

Después de haber recibido las confirmaciones necesarias y que la solicitud se encuentre en estado APROBADA será actualizada la titularidad del tabaco. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se actualiza el estado de la solicitud. Si queda en estado APROBADA se registra el cambio de titularidad del tabaco vinculado a los CATHE 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la actualización de la información. 

#### **2.4.11.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0074-12.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0074-13.png)


```
74
```

**_Confirmar cambio de titularidad de CATHEs sin movimiento físico_** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> <soapenv:Header/> <soapenv:Body> <tab:confirmarCambioTitularSinMovFisicoRequest> <auth> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </auth> <idSolicitud>?</idSolicitud> <confirma>?</confirma> </tab:confirmarCambioTitularSinMovFisicoRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<confirmarCambioTitularSinMovFisicoRequest>** es del tipo **<ConfirmarCambioTitularSinMovFisicoRequestType>** 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Contiene<br>información<br>referente a la autenticación|S|AuthType|--|
|idSolicitud|Numero identificador de la<br>solicitud de cambio de<br>titularidad|S|long|--|
|confirma|Indica si confirma o no el<br>cambio<br>de<br>titularidad<br>solicitado|S|SiNoSimpleType|--|



#### **2.4.11.2 Mensaje de Respuesta** 

##### **Esquema:** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0075-07.png)


```
75
```

**_Confirmar cambio de titularidad de CATHEs sin movimiento físico_** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0076-01.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> <soapenv:Header/> <soapenv:Body> <tab:confirmarCambioTitularSinMovFisicoResponse> <resultado>?</resultado> <!--Optional:--> <observaciones> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </observaciones> <!--Optional:--> <errores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </errores> <!--Optional:--> <eventos> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </eventos> </tab:confirmarCambioTitularSinMovFisicoResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<confirmarCambioTitularSinMovFisicoResponse>** es del tipo **ConfirmarCambioTitularSinMovFisicoResponseType** . Contiene el resultado de la aprobación de la solicitud de cambio de titularidad de los CATHE. 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
||A: Aprobado,||||
|resultado|O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|1|



```
76
```

**_Confirmar cambio de titularidad de CATHEs sin movimiento físico_** 

|observaciones|Si<br>la<br>solicitud<br>fue<br>aceptada<br>con<br>observaciones,<br>en<br>caso de corresponder.|N|ArrayCodigoDescripcion<br>Type|--|
|---|---|---|---|---|
|errores|Si la solicitud<br>fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigoDescripcion<br>Type|--|
|eventos|Contiene,<br>de<br>existir,<br>anuncios informativos<br>del sistema.|N|ArrayCodigoDescripcion<br>Type|--|



#### **2.4.11.3Ejemplo para “Confirmar cambio de titularidad de CATHEs sin movimiento físico”** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> <soapenv:Header/> <soapenv:Body> <tab:confirmarCambioTitularSinMovFisicoRequest> <auth> <token>?</token> <sign>?</sign> <cuitRepresentada>12345678901</cuitRepresentada> </auth> <idSolicitud>620</idSolicitud> <confirma>S</confirma> </tab:confirmarCambioTitularSinMovFisicoRequest> </soapenv:Body> </soapenv:Envelope> 

#### **2.4.11.4 Validaciones del Negocio** 

##### **<mark><confirmarCambioTitularSinMovFisicoRequest></mark>** 

##### **<mark><auth></mark>** 

|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|cuitRepresentada|100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|cuitRepresentada|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
|cuitRepresentada|102|No debe registrar inconvenientes con<br>su domicilio fiscal|Rechaza|
|cuitRepresentada|103|Debe tener registrado domicilio fiscal<br>electrónico|Rechaza|



```
77
```

**_Confirmar cambio de titularidad de CATHEs sin movimiento físico_** 

|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|cuitRepresentada|104|Debe tener una actividad tabacalera<br>vigente|Rechaza|



##### **<mark></auth></mark>** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|idSolicitud|1900|Debe ser una solicitud existente|Rechaza|
|idSolicitud|1901|Debe ser una solicitud pendiente de<br>aprobación|Rechaza|
|idSolicitud /<br>cuitRepresenta<br>da|1902|Debe ser aprobada por quien<br>corresponda|Rechaza|



##### **<mark></confirmarCambioTitularSinMovFisicoRequest></mark>** 

```
78
```

**_Consultar Parámetros Productivos_** 

### **2.4.12 Consultar Parámetros Productivos** 

Este método permite obtener los parámetros productivos ya informados. Se listarán los valores actuales para cada depósito. 

#### **2.4.12.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0079-05.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> 

<soapenv:Header/> <soapenv:Body> <tab:consultarParametrosProductivosRequest> <auth> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </auth> </tab:consultarParametrosProductivosRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><auth></mark>** <mark>es del tipo</mark> **<u><mark>AuthType.</mark></u>** <mark>Contiene la información referente a la autenticación</mark> 

#### **2.4.12.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0079-12.png)


```
79
```

**_Consultar Parámetros Productivos_** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0080-01.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0080-02.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> <soapenv:Header/> <soapenv:Body> <tab:consultarParametrosProductivosResponse> <!--Optional:--> <arrayParametros> <!--1 or more repetitions:--> <parametros> <deposito>?</deposito> <kilos>?</kilos> <unidades>?</unidades> </parametros> </arrayParametros> <!--Optional:--> <errores> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </errores> <!--Optional:--> <eventos> <!--1 or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </eventos> </tab:consultarParametrosProductivosResponse> </soapenv:Body> </soapenv:Envelope> 

##### Donde: 

**<consultarParametrosProductivosResponse>** es del tipo **ConsultarParametrosProductivosResponseType** , que contiene los siguientes elementos 

##### **<u><consultarParametrosProductivosResponse></u>** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|arrayParametros|Devuelve la lista de<br>depósitos<br>con<br>los|N|ArrayParametrosProductivosType|



```
80
```

**_Consultar Parámetros Productivos_** 

||últimos<br>valores<br>informados para cada<br>uno.|||
|---|---|---|---|
|errores|Si la solicitud<br>fue<br>rechazada, detalla el<br>o los motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigoDescripcionType|
|eventos|Contiene, de existir,<br>un<br>anuncio<br>informativo<br>del<br>sistema.|N|ArrayCodigoDescripcionType|



**<arrayParametros>** es del tipo **ArrayParametrosProductivosType,** que es un array de **<parametros>** del tipo **ParametrosProductivosType.** 

Donde se detallan los datos de cada depósito que se ha informado 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|deposito|Nro.<br>identificador<br>del<br>domicilio<br>donde<br>se<br>encuentra el depósito para<br>los CATHE de elaboración<br>de hebras.|S|long|
|kilos|Kilos<br>promedio<br>de<br>producción diaria|S|long|
|unidades|Cantidad de unidades de<br>embalaje diarias|S|long|



#### **2.4.12.3 Ejemplo para “Consultar Parámetros Productivos”** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> <soapenv:Header/> <soapenv:Body> <tab:consultarParametrosProductivosRequest> <auth> <token>T</token> <sign>S</sign> <cuitRepresentada>12345678901</cuitRepresentada> </auth> </tab:consultarParametrosProductivosRequest> </soapenv:Body> </soapenv:Envelope> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> <soapenv:Header/> 

```
81
```

**_Consultar Parámetros Productivos_** 

<soapenv:Body> <tab:consultarParametrosProductivosResponse> <arrayParametros> <parametros> <deposito>4</deposito> <kilos>20000</kilos> <unidades>100</unidades> </parametros> <parametros> <deposito>3</deposito> <kilos>10500</kilos> <unidades>50</unidades> </parametros> <parametros> <deposito>7</deposito> <kilos>40000</kilos> <unidades>200</unidades> </parametros> </arrayParametros> </tab:consultarParametrosProductivosResponse> </soapenv:Body> </soapenv:Envelope> 

```
82
```

**_Consultar Existencia Inicial de CATAs_** 

### **2.4.13 Consultar Existencia Inicial de CATAs** 

Este método permite consultar los CATA que se encuentren en un determinado depósito y se hayan informado en existencia al inicio de la nueva operatoria de Gestión de Hebras. 

#### **2.4.13.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0083-05.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
```

```
<soapenv:Header/>
<soapenv:Body>
<tab:consultarExistenciaInicialCataRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
<!--Optional:-->
<deposito>?</deposito>
</tab:consultarExistenciaInicialCataRequest>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarExistenciaInicialCataRequest>** es del tipo **<ConsultarExistenciaInicialCataRequestType>** . Contiene la información referente al depósito que se desea consultar 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Contiene información<br>referente a la utenticación|S|AuthType|--|
|deposito|Número del depósito para el<br>que se solicita consultar la<br>existencia inicial de CATAs.|S|long||



```
83
```

**_Consultar Existencia Inicial de CATAs_** 

#### **2.4.13.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0084-03.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarExistenciaInicialCataResponse>
<!--Optional:-->
<arrayExistenciasCata>
<!--1 or more repetitions:-->
<datosCata>
<cata>?</cata>
<deposito>?</deposito>
<kilos>?</kilos>
</datosCata>
</arrayExistenciasCata>
<!--Optional:-->
<errores>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</errores>
<!--Optional:-->
<eventos>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
```

```
84
```

**_Consultar Existencia Inicial de CATAs_** 

```
</codigoDescripcion>
</eventos>
</tab:consultarExistenciaInicialCataResponse>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarExistenciaInicialCataResponse>** es del tipo **ConsultarExistenciaInicialCataResponseType** , que contiene los siguientes elementos: 

##### **<u><consultarExistenciaInicialCataResponse></u>** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|arrayExistenciasCata|Lista de los CATAs con<br>los datos informados|N|ArrayExistenciasCataType|
|errores|Si la consulta fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigoDescripcionType|
|eventos|Contiene, de existir, un<br>anuncio informativo del<br>sistema.|N|ArrayCodigoDescripcionType|



**<arrayExistenciasCata>** es del tipo **<ArrayExistenciasCataType>** . Contiene los datos de cada CATA cuya existencia inicial se ha informado 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|cata|Código de Autorizacion de<br>tabaco acondicionado|S|Cod<br>Autorizacio<br>nSimpleType|
|deposito|Deposito|S|long|
|kilos|Kilos<br>disponibles<br>actualmente en el CATA|S|long|



#### **2.4.13.3 Ejemplo para “Consultar Existencia Inicial de CATAs”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarExistenciaInicialCataRequest>
<auth>
<token>T</token>
<sign>S</sign>
<cuitRepresentada>12345678901</cuitRepresentada>
</auth>
<deposito>3</deposito>
</tab:consultarExistenciaInicialCataRequest>
</soapenv:Body>
</soapenv:Envelope>
```

```
85
```

**_Consultar Existencia Inicial de CATAs_** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
```

```
<soapenv:Header/>
<soapenv:Body>
```

```
<tab:consultarExistenciaInicialCataResponse>
<arrayExistenciasCata>
<datosCata>
<cata>78031001787064</cata>
<deposito>3</deposito>
<kilosRemanentes>200</kilosRemanentes>
</datosCata>
<datosCata>
```

```
<cata>78031001787065</cata>
<deposito>3</deposito>
<kilos>200</kilos>
</datosCata>
</arrayExistenciasCata>
```

```
</tab:consultarExistenciaInicialCataResponse>
```

```
</soapenv:Body>
</soapenv:Envelope>
```

```
86
```

**_Consultar CATHEs solicitados_** 

### **2.4.14 Consultar CATHEs solicitados** 

Este método permite consultar los códigos de autorización que hayan sido solicitados y aún no se haya realizado su vinculación. 

Se puede refinar la búsqueda indicando opcionalmente el depósito, nro. de despacho de importación o fechas desde y hasta de solicitud de CATHEs. 

#### **2.4.14.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0087-06.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0087-07.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarCathesSolicitadosRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
<!--Optional:-->
<deposito>?</deposito>
<!--Optional:-->
<nroDespachoImp>?</nroDespachoImp>
<!--Optional:-->
<fechaDesde>?</fechaDesde>
<!--Optional:-->
<fechaHasta>?</fechaHasta>
</tab:consultarCathesSolicitadosRequest>
</soapenv:Body>
</soapenv:Envelope>
```

```
87
```

**_Consultar CATHEs solicitados_** 

##### Donde: 

**<consultarCathesSolicitadosRequest>** es del tipo **<ConsultarCathesSolicitadosRequestType>** . Contiene datos de los CATHEs que se encuentran actualmente solicitados sin vincular. 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|auth|Contiene<br>información<br>referente a la<br>utenticación|S|AuthType|--|
|deposito|Número<br>del<br>depósito  para<br>el<br>que<br>se<br>solicita<br>consultar<br>el<br>informe.|N|long||
|nroDespachoImp|N° de despacho<br>de importación|N|DespachoImportacionSimpleType||
|fechaDesde|Se buscarán los<br>Cathes que<br>hayan sido<br>solicitados a<br>partir de esta<br>fecha|N|date||
|fechaHasta|Se buscarán los<br>Cathes que<br>hayan sido<br>solicitados<br>hasta esta<br>fecha|N|date||



#### **2.4.14.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0088-06.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0088-07.png)


```
88
```

**_Consultar CATHEs solicitados_** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0089-01.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarCathesSolicitadosResponse>
<resultado>?</resultado>
<!--Optional:-->
<arrayCathes>
<!--1 or more repetitions:-->
<datosCathe>
<cathe>?</cathe>
<deposito>?</deposito>
<!--Optional:-->
<nroDespachoImp>?</nroDespachoImp>
</datosCathe>
</arrayCathes>
<!--Optional:-->
<errores>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</errores>
<!--Optional:-->
<observaciones>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</observaciones>
<!--Optional:-->
<eventos>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</eventos>
</tab:consultarCathesSolicitadosResponse>
</soapenv:Body>
</soapenv:Envelope>
```

```
89
```

**_Consultar CATHEs solicitados_** 

Donde: 

**<consultarCathesSolicitadosResponse>** es del tipo **ConsultarCathesSolicitadosResponseType** , que contiene los siguientes elementos: 

##### **<u><consultarElaboracionProductosResponse></u>** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoType|
|arrayCathes|Lista de los<br>cathes que se<br>encuentran<br>solicitados.|N|ArrayConsultaCathesType|
|errores|Si la consulta<br>fue rechazada,<br>detalla el o los<br>motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigoDescripcionType|
|observaciones|Si la consulta<br>fue observada,<br>detalla el o los<br>motivos que<br>dieron origen a<br>la observación.|N|ArrayCodigoDescripcioneType|
|eventos|Contiene, de<br>existir, un<br>anuncio<br>informativo del<br>sistema.|N|ArrayCodigoDescripcionType|



**<arrayCathes>** es del tipo **<ArrayConsultaCathesType>** . Contiene los datos de cada CATHE que se encuentra solicitado aún sin vincular. 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|cathe|Código de Autorizacion de<br>tabaco en hebras|S|Cod<br>Autorizacio<br>nTabacoSimple<br>Type|
|deposito|Identificador del deposito|S|long|
|nroDespachoImp|N°<br>de<br>despacho<br>de<br>importación|N|DespachoImpo<br>rtacionSimpleT<br>ype|



```
90
```

**_Consultar CATHEs solicitados_** 

#### **2.4.14.3 Ejemplo para “Consultar CATHES solicitados”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarCathesSolicitadosRequest>
<auth>
<token>T</token>
<sign>S</sign>
<cuitRepresentada>12345678901</cuitRepresentada>
</auth>
</tab:consultarCathesSolicitadosRequest>
</soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarCathesSolicitadosResponse>
<resultado>A</resultado>
<arrayCathes>
<datosCathe>
<cathe>20172000321328</cathe>
<deposito>5</deposito>
</datosCathe>
<datosCathe>
<cathe>20172000321329</cathe>
<deposito>5</deposito>
</datosCathe>
<datosCathe>
<cathe>20172000321334</cathe>
<deposito>15</deposito>
</datosCathe>
</arrayCathes>
</tab:consultarCathesSolicitadosResponse>
</soapenv:Body>
</soapenv:Envelope>
```

```
91
```

**_Consultar CATHEs vinculados_** 

### **2.4.15 Consultar CATHEs vinculados** 

Este método permite consultar los códigos de autorización que hayan sido vinculados y que estén en stock disponibles para el establecimiento que realiza la consulta. Se puede refinar la búsqueda indicando opcionalmente el depósito, nro. de despacho de importación o fechas desde y hasta de vinculación de los CATHEs. 

#### **2.4.15.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0092-05.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0092-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarCathesVinculadosRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
<!--Optional:-->
<deposito>?</deposito>
<!--Optional:-->
<nroDespachoImp>?</nroDespachoImp>
<!--Optional:-->
<fechaDesde>?</fechaDesde>
<!--Optional:-->
<fechaHasta>?</fechaHasta>
</tab:consultarCathesVinculadosRequest>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

```
92
```

**_Consultar CATHEs vinculados_** 

##### **<consultarCathesVinculadosRequest>** es del tipo 

**<ConsultarCathesVinculadosRequestType>** . Contiene datos de los CATHEs que se encuentran actualmente vinculados en depósito de quien realiza la consulta. 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|auth|Contiene<br>información<br>referente a la<br>utenticación|S|AuthType|--|
|deposito|Número<br>del<br>depósito<br>para<br>el<br>que<br>se<br>solicita<br>consultar<br>el<br>informe.|N|long||
|nroDespachoImp|N° de despacho<br>de importación|N|DespachoImportacionSimpleType||
|fechaDesde|Se buscarán los<br>Cathes que<br>hayan sido<br>solicitados a<br>partir de esta<br>fecha|N|date||
|fechaHasta|Se buscarán los<br>Cathes que<br>hayan sido<br>solicitados<br>hasta esta<br>fecha|N|date||



#### **2.4.15.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0093-06.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0093-07.png)


```
93
```

**_Consultar CATHEs vinculados_** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0094-01.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0094-02.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarCathesVinculadosResponse>
<resultado>?</resultado>
<!--Optional:-->
<arrayCathes>
<!--1 or more repetitions:-->
<datosCathe>
<cathe>?</cathe>
<deposito>?</deposito>
<!--Optional:-->
<nroDespachoImp>?</nroDespachoImp>
</datosCathe>
</arrayCathes>
<!--Optional:-->
<errores>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</errores>
<!--Optional:-->
<observaciones>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</observaciones>
<!--Optional:-->
<eventos>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</eventos>
</tab:consultarCathesVinculadosResponse>
</soapenv:Body>
</soapenv:Envelope>
```

```
94
```

**_Consultar CATHEs vinculados_** 

##### Donde: 

##### **<consultarCathesVinculadosResponse>** es del tipo **ConsultarCathesVinculadosResponseType** , que contiene los siguientes elementos: 

##### **<u><consultarElaboracionProductosResponse></u>** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoType|
|arrayCathes|Lista de los<br>cathes que se<br>encuentran<br>solicitados.|N|ArrayConsultaCathesType|
|errores|Si la consulta<br>fue rechazada,<br>detalla el o los<br>motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigoDescripcionType|
|observaciones|Si la consulta<br>fue observada,<br>detalla el o los<br>motivos que<br>dieron origen a<br>la observación.|N|ArrayCodigoDescripcioneType|
|eventos|Contiene, de<br>existir, un<br>anuncio<br>informativo del<br>sistema.|N|ArrayCodigoDescripcionType|



**<arrayCathes>** es del tipo **<ArrayConsultaCathesType>** . Contiene los datos de cada CATHE que se encuentra solicitado aún sin vincular. 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|cathe|Código de Autorizacion de<br>tabaco en hebras|S|Cod<br>Autorizacio<br>nTabacoSimple<br>Type|
|deposito|Identificador del deposito|S|long|
|nroDespachoImp|N°<br>de<br>despacho<br>de<br>importación|N|DespachoImpo<br>rtacionSimpleT<br>ype|



#### **2.4.15.3 Ejemplo para “Consultar CATHES vinculados”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarCathesVinculadosRequest>
```

```
95
```

**_Consultar CATHEs vinculados_** 

```
<auth>
<token>T</token>
<sign>S</sign>
<cuitRepresentada>1234567890</cuitRepresentada>
</auth>
<nroDespachoImp>91234ZZZZ123456E</nroDespachoImp>
</tab:consultarCathesVinculadosRequest>
</soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarCathesVinculadosResponse>
<resultado>A</resultado>
<arrayCathes>
<datosCathe>
<cathe>20172000321417</cathe>
<deposito>4</deposito>
<nroDespachoImp>91234ZZZZ123456E</nroDespachoImp>
</datosCathe>
<datosCathe>
<cathe>20172000321516</cathe>
<deposito>4</deposito>
<nroDespachoImp>91234ZZZZ123456E</nroDespachoImp>
</datosCathe>
<datosCathe>
<cathe>20172000321615</cathe>
<deposito>12</deposito>
<nroDespachoImp>91234ZZZZ123456E</nroDespachoImp>
</datosCathe>
<datosCathe>
<cathe>20172000321713</cathe>
<deposito>12</deposito>
<nroDespachoImp>91234ZZZZ123456E</nroDespachoImp>
</datosCathe>
<datosCathe>
<cathe>20172000321712</cathe>
<deposito>12</deposito>
<nroDespachoImp>91234ZZZZ123456E</nroDespachoImp>
</datosCathe>
</arrayCathes>
</tab:consultarCathesVinculadosResponse>
</soapenv:Body>
</soapenv:Envelope>
```

```
96
```

**_Consultar elaboración de productos_** 

### **2.4.16 Consultar elaboración de productos** 

Este método permite consultar los datos de elaboración de productos informados en un depósito para una fecha determinada. 

#### **2.4.16.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0097-05.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
```

```
<soapenv:Header/>
<soapenv:Body>
<tab:consultarElaboracionProductosRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
<deposito>?</deposito>
<fecha>?</fecha>
```

```
</tab:consultarElaboracionProductosRequest>
```

   - `</soapenv:Body>` 

- `</soapenv:Envelope>` 

Donde: 

**<consultarElaboracionProductosRequest>** es del tipo **<ConsultarElaboracionProductosRequestType>** . Contiene la fecha y el depósito del informe de bajas de CATHE por elaboración de productos que se quiere consultar 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Contiene información<br>referente a la utenticación|S|AuthType|--|



```
97
```

**_Consultar elaboración de productos_** 

|deposito|Número del depósito para el<br>que se solicita consultar el<br>informe.|S|long|
|---|---|---|---|
|fecha|Fecha en que se realizó el<br>informe.|S|date|



#### **2.4.16.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0098-04.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0098-05.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0098-06.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0098-07.png)


```
98
```

**_Consultar elaboración de productos_** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarElaboracionProductosResponse>
<resultado>?</resultado>
<!--Optional:-->
<deposito>?</deposito>
<!--Optional:-->
<fechaElaboracion>?</fechaElaboracion>
<!--Optional:-->
<fechaInformacion>?</fechaInformacion>
<!--Optional:-->
<arrayCathes>
<!--1 or more repetitions:-->
<datosCatheProducto>
<cathe>?</cathe>
<tipoProducto>?</tipoProducto>
<!--Optional:-->
<descripcionOtroProducto>?</descripcionOtroProducto>
</datosCatheProducto>
</arrayCathes>
<!--Optional:-->
<errores>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</errores>
<!--Optional:-->
<observaciones>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</observaciones>
<!--Optional:-->
<eventos>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</eventos>
</tab:consultarElaboracionProductosResponse>
</soapenv:Body>
</soapenv:Envelope>
```

```
99
```

**_Consultar elaboración de productos_** 

Donde: 

**<consultarElaboracionProductosResponse>** es del tipo **ConsultarElaboracionProductosResponseType** , que contiene los siguientes elementos: 

##### **<consultarElaboracionProductosResponse>** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoType|
|deposito|Identificador<br>del deposito|N|Long|
||Fecha de|||
|fechaElaboracion|elaboración<br>informada|N|Date|



```
100
```

**_Consultar elaboración de productos_** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|fechaInformacion|Fecha en que<br>se realizó el<br>informe de<br>elaboración de<br>productos|N|Date|
|arrayCathes|Lista de los<br>cathes dados<br>de baja por<br>utilizarse en la<br>elaboración de<br>productos.|N|ArrayCathesProductosType|
|errores|Si la consulta<br>fue rechazada,<br>detalla el o los<br>motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigoDescripcionType|
|observaciones|Si la consulta<br>fue observada,<br>detalla el o los<br>motivos que<br>dieron origen a<br>la observación.|N|ArrayCodigoDescripcioneType|
|eventos|Contiene, de<br>existir, un<br>anuncio<br>informativo del<br>sistema.|N|ArrayCodigoDescripcionType|



**<arrayCathes>** es del tipo **<ArrayCathesProductosType>** . Contiene los datos de cada CATHE dado de baja y el producto en el que participó en la elaboración. 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|cathe|Código de Autorizacion de<br>tabaco en hebras|S|Cod<br>Autorizacio<br>nTabacoSimple<br>Type|
|tipoProducto|Identificador del tipo de<br>producto elaborado|S|short|
|descripcionOtroP<br>roducto|En caso de ser un producto<br>no tipificado, la descripción<br>informada|N|string|



#### **2.4.16.3 Ejemplo para “Consultar Elaboración de Productos”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
```

```
101
```

**_Consultar elaboración de productos_** 

```
<tab:consultarElaboracionProductosRequest>
<auth>
<token>T</token>
<sign>S</sign>
<cuitRepresentada>12345678901</cuitRepresentada>
</auth>
<deposito>3</deposito>
<fecha>2017-08-01</fecha>
</tab:consultarElaboracionProductosRequest>
</soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarElaboracionProductosResponse>
<resultado>A?</resultado>
<deposito>3</deposito>
<fechaElaboracion>?</fechaElaboracion>
<fechaInformacion>?</fechaInformacion>
<arrayCathes>
<datosCatheProducto>
<cathe>20170123456780</cathe>
<tipoProducto>2</tipoProducto>
</datosCatheProducto>
<datosCatheProducto>
<cathe>20170123456788</cathe>
<tipoProducto>2</tipoProducto>
</datosCatheProducto>
<datosCatheProducto>
<cathe>20170123456789</cathe>
<tipoProducto>99</tipoProducto>
<descripcionOtroProducto>Producto no
tipificado</descripcionOtroProducto>
</datosCatheProducto>
</arrayCathes>
</tab:consultarElaboracionProductosResponse>
</soapenv:Body>
</soapenv:Envelope>
```

```
102
```

**_Consultar Solicitudes de cambio de titularidad de CATHEs pendientes_** 

### **2.4.17Consultar Solicitudes de cambio de titularidad de CATHEs pendientes** 

Este método permite consultar las solicitudes que estén pendientes de recibir aprobación del Vendedor, del Comprador o de ambos, según corresponda. Opcionalmente se puede indicar un rango de fechas de cambio de titularidad para acotar la búsqueda. 

#### **2.4.17.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0103-05.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0103-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicCambioTitularPendientesRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
<!--Optional:-->
<fechaDesde>?</fechaDesde>
<!--Optional:-->
<fechaHasta>?</fechaHasta>
</tab:consultarSolicCambioTitularPendientesRequest>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

```
102
```

**_Consultar Solicitudes de cambio de titularidad de CATHEs pendientes_** 

##### **<consultarSolicCambioTitularPendientesRequest>** es del tipo **<ConsultarRangoFechasRequestType>** . Contiene la información que permite consultar solicitudes pendientes 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Contiene información<br>referente a la utenticación|S|AuthType|--|
|fechaDesde|Fecha de cambio de<br>titularidad a partir de la cual<br>se buscaran solicitudes<br>pendientes de aprobación|N|date|--|
|fechaHasta|Fecha de cambio de<br>titularidad hasta la que se<br>buscaran solicitudes<br>pendientes de aprobación|N|date|--|



#### **2.4.17.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0104-05.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0104-06.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0104-07.png)


```
103
```

**_Consultar Solicitudes de cambio de titularidad de CATHEs pendientes_** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicCambioTitularPendientesResponse>
<resultado>?</resultado>
<!--Optional:-->
<arraySolicitudes>
<!--1 or more repetitions:-->
<datosSolicitud>
<idSolicitud>?</idSolicitud>
<cuitInformante>?</cuitInformante>
<cuitComprador>?</cuitComprador>
<cuitVendedor>?</cuitVendedor>
<fechaCambio>?</fechaCambio>
<tipoComprobante>?</tipoComprobante>
<puntoVenta>?</puntoVenta>
<numeroComprobante>?</numeroComprobante>
<estado>?</estado>
</datosSolicitud>
</arraySolicitudes>
<!--Optional:-->
<errores>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</errores>
<!--Optional:-->
<observaciones>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</observaciones>
<!--Optional:-->
<eventos>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</eventos>
</tab:consultarSolicCambioTitularPendientesResponse>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

```
104
```

**_Consultar Solicitudes de cambio de titularidad de CATHEs pendientes_** 

**<consultarSolicCambioTitularPendientesResponse>** es del tipo **consultarSolicitudesCambioTitularResponseType** , que contiene los siguientes elementos: 

##### **<u><consultarSolicCambioTitularPendientesResponse></u>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoType|--|
|arraySolicitudes|Lista con los datos de<br>las solicitudes<br>pendientes|S|ArraySolicitudesCa<br>mbioTitularType|--|
|observaciones|Si la solicitud fue<br>observada, detalla el o<br>los motivos que dieron<br>origen a la observación.|N|ArrayCodigoDescri<br>pcioneType|--|
|errores|Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigoDescri<br>pcioneType|--|
|eventos|Contiene, de existir, los<br>anuncios informativos<br>del sistema.|N|ArrayCodigoDescri<br>pcioneType|--|



##### **<arraySolicitudes>** es del tipo **ArraySolicitudesCambioTitularType,** que es un array de **<datosSolicitud>** del tipo **DatosSolicCambioTitularType.** 

Donde se detallan los datos cabecera de las solicitudes de cambio de titularidad. 

Está compuesto por los siguientes campos: 

##### **<u><datosSolicitud></u>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|idSolicitud|identifica la solicitud<br>generada|S|long||
|cuitInformante|Cuit de quien informa el<br>cambio de titularidad. Es<br>quien posee los CATHE en<br>depósito|S|CuitSimpleType|--|
|cuitComprador|Cuit del nuevo Titular del<br>tabaco vinculado al Cathe|S|CuitSimpleType|--|
|cuitVendedor|Cuit del Titular Actual del<br>tabaco vinculado al Cathe|S|CuitSimpleType|--|
|fechaCambio|Fecha<br>del<br>cambio<br>de<br>titularidad|S|date||
|tipoComprobante|Tipo<br>del<br>comprobante.<br>Para<br>consultar<br>los|S|short|3|



```
105
```

**_Consultar Solicitudes de cambio de titularidad de CATHEs pendientes_** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
||posibles<br>valores<br>ver<br>método:<br>_consultarTiposComproban_<br>_te_||||
|puntoVenta|Punto<br>de<br>venta<br>del<br>comprobante|S|NumeroPtoVta<br>SimpleType|--|
|numeroComprobante|Número del comprobante|S|NumeroCbteSi<br>mpleType|--|
|estado|Código de estado de la<br>solicitud. Para consultar<br>los posibles valores ver<br>método:<br>consultarTiposEstadoSolic<br>itudCambioTitular|S|string|--|



#### **2.4.17.3Ejemplo para “Consultar Solicitudes de cambio de titularidad de CATHEs pendientes”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicCambioTitularPendientesRequest>
<auth>
<token>T</token>
<sign>S</sign>
<cuitRepresentada>12345678901</cuitRepresentada>
</auth>
<fechaDesde>2017-08-01</fechaDesde>
</tab:consultarSolicCambioTitularPendientesRequest>
</soapenv:Body>
</soapenv:Envelope>
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicCambioTitularPendientesResponse>
<resultado>A</resultado>
<arraySolicitudes>
<datosSolicitud>
<idSolicitud>120</idSolicitud>
<cuitInformante>12345678901</cuitInformante>
<cuitComprador>12345678901</cuitComprador>
<cuitVendedor>66666666666</cuitVendedor>
<fechaCambio>2017-08-05</fechaCambio>
<tipoComprobante>1</tipoComprobante>
<puntoVenta>3</puntoVenta>
<numeroComprobante>223</numeroComprobante>
<estado>PV</estado>
```

```
106
```

**_Consultar Solicitudes de cambio de titularidad de CATHEs pendientes_** 

```
</datosSolicitud>
<datosSolicitud>
<idSolicitud>121</idSolicitud>
<cuitInformante>12345678901</cuitInformante>
<cuitComprador>55555555555</cuitComprador>
<cuitVendedor>12345678901</cuitVendedor>
<fechaCambio>2017-08-15</fechaCambio>
<tipoComprobante>1</tipoComprobante>
<puntoVenta>3</puntoVenta>
<numeroComprobante>270</numeroComprobante>
<estado>PC</estado>
</datosSolicitud>
</arraySolicitudes>
</tab:consultarSolicCambioTitularPendientesResponse>
</soapenv:Body>
</soapenv:Envelope>
```

#### **2.4.17.4 Validaciones del Negocio** 

##### **<mark><consultarSolicCambioTitularPendientesRequest></mark>** 

##### **<mark><auth></mark>** 

|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|cuitRepresentada|100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|cuitRepresentada|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
|cuitRepresentada|102|No debe registrar inconvenientes con<br>su domicilio fiscal|Rechaza|
|cuitRepresentada|103|Debe tener registrado domicilio fiscal<br>electrónico|Rechaza|
|cuitRepresentada|104|Debe tener una actividad tabacalera<br>de manufactura vigente|Rechaza|



##### **<mark></auth></mark>** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|fechaDesde /<br>fechaHasta|2000|La fechaDesde debe ser anterior o<br>igual a la fechaHasta|Rechaza|
|cuitRepresenta<br>da /<br>fechaDesde /<br>fechaHasta|2001|Verifica<br>que<br>haya<br>solicitudes<br>pendientes donde la cuitRepresentada<br>esté involucrada|Observa|



```
107
```

**_Consultar Solicitudes de cambio de titularidad de CATHEs pendientes_** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|cuitRepresenta<br>da /<br>fechaDesde /|2002|Que la cantidad de solicitudes<br>pendientes encontradas en el rango<br>indicado no supere el máximo|Observa. Se<br>indica que se<br>ingrese un rango<br>menor para|
|fechaHasta||establecido.|obtener todos los<br>resultados|



```
108
```

**_Consultar Solicitudes de cambio de titularidad de CATHEs aprobadas_** 

### **2.4.18Consultar Solicitudes de cambio de titularidad de CATHEs aprobadas** 

Este método permite consultar las solicitudes que estén aprobadas. Opcionalmente se puede indicar un rango de fechas de cambio de titularidad para acotar la búsqueda. 

#### **2.4.18.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0110-05.png)


~~Donde:~~ 

**<consultarSolicCambioTitularAprobadasRequest>** es del tipo **<ConsultarRangoFechasRequestType>** . Contiene la información que permite consultar solicitudes pendientes **Campo Descripción Obligatorio Tipo Longitud** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicCambioTitularAprobadasRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
<!--Optional:-->
<fechaDesde>?</fechaDesde>
<!--Optional:-->
<fechaHasta>?</fechaHasta>
</tab:consultarSolicCambioTitularAprobadasRequest>
</soapenv:Body>
</soapenv:Envelope>
```

```
109
```

**_Consultar Solicitudes de cambio de titularidad de CATHEs aprobadas_** 

|auth|Contiene información<br>referente a la utenticación|S|AuthType|--|
|---|---|---|---|---|
|fechaDesde|Fecha de cambio de<br>titularidad a partir de la cual<br>se buscaran solicitudes ya<br>aprobadas|N|date|--|
|fechaHasta|Fecha de cambio de<br>titularidad hasta la que se<br>buscaran solicitudes<br>aprobadas|N|date|--|



#### **2.4.18.2 Mensaje de Respuesta** 

##### **Esquem** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0111-04.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0111-05.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0111-06.png)


```
110
```

**_Consultar Solicitudes de cambio de titularidad de CATHEs aprobadas_** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicCambioTitularAprobadasResponse>
<resultado>?</resultado>
<!--Optional:-->
<arraySolicitudes>
<!--1 or more repetitions:-->
<datosSolicitud>
<idSolicitud>?</idSolicitud>
<cuitInformante>?</cuitInformante>
<cuitComprador>?</cuitComprador>
<cuitVendedor>?</cuitVendedor>
<fechaCambio>?</fechaCambio>
<tipoComprobante>?</tipoComprobante>
<puntoVenta>?</puntoVenta>
<numeroComprobante>?</numeroComprobante>
<estado>?</estado>
</datosSolicitud>
</arraySolicitudes>
<!--Optional:-->
<errores>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</errores>
<!--Optional:-->
<observaciones>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</observaciones>
<!--Optional:-->
<eventos>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</eventos>
</tab:consultarSolicCambioTitularAprobadasResponse>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarSolicCambioTitularAprobadasResponse>** es del tipo **consultarSolicitudesCambioTitularResponseType** , que contiene los siguientes elementos: 

|**<consultarSolicCambioTitularPendientes**|**Response>**|||
|---|---|---|---|
|**Campo**<br>**Descripción**|**Oblig**|**Tipo**|**Long**|



```
111
```

**_Consultar Solicitudes de cambio de titularidad de CATHEs aprobadas_** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoType|--|
|arraySolicitudes|Lista con los datos de<br>las solicitudes<br>pendientes|S|ArraySolicitudesCa<br>mbioTitularType|--|
|observaciones|Si la solicitud fue<br>observada, detalla el o<br>los motivos que dieron<br>origen a la observación.|N|ArrayCodigoDescri<br>pcioneType|--|
|errores|Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigoDescri<br>pcioneType|--|
|eventos|Contiene, de existir, los<br>anuncios informativos<br>del sistema.|N|ArrayCodigoDescri<br>pcioneType|--|



##### Donde se detallan los datos cabecera de las solicitudes de cambio de titularidad. **<arraySolicitudes>** es del tipo **ArraySolicitudesCambioTitularType,** que es un array de **<datosSolicitud>** del tipo **DatosSolicCambioTitularType.** 

Está compuesto por los siguientes campos: 

##### **<u><datosSolicitud></u>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|idSolicitud|identifica la solicitud<br>generada|S|long||
|cuitInformante|Cuit de quien informa el<br>cambio de titularidad. Es<br>quien posee los CATHE en<br>depósito|S|CuitSimpleType|--|
|cuitComprador|Cuit del nuevo Titular del<br>tabaco vinculado al Cathe|S|CuitSimpleType|--|
|cuitVendedor|Cuit del Titular Actual del<br>tabaco vinculado al Cathe|S|CuitSimpleType|--|
|fechaCambio|Fecha<br>del<br>titularidad<br>cambio<br>de|S|date||
||Tipo del comprobante.<br>Para consultar<br>los||||
|tipoComprobante|posibles<br>valores<br>ver<br>método:<br>_consultarTiposComproban_<br>_te_|S|short|3|
|puntoVenta|Punto<br>de<br>comprobante<br>venta<br>del|S|NumeroPtoVta<br>SimpleType|--|
|numeroComprobante|Número del comprobante|S|NumeroCbteSim<br>pleType|--|
|estado|Código de estado de la<br>solicitud. Para consultar|S|string|--|



```
112
```

**_Consultar Solicitudes de cambio de titularidad de CATHEs aprobadas_** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
||los posibles valores ver<br>método:<br>consultarTiposEstadoSolic<br>itudCambioTitular||||



#### **2.4.18.3Ejemplo para “Consultar Solicitudes de cambio de titularidad de CATHEs pendientes”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicCambioTitularAprobadasRequest>
<auth>
<token>T</token>
<sign>S</sign>
<cuitRepresentada>12345678901</cuitRepresentada>
</auth>
<fechaDesde>2017-07-15</fechaDesde>
<fechaHasta>2017-08-15</fechaHasta>
</tab:consultarSolicCambioTitularAprobadasRequest>
</soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicCambioTitularAprobadasResponse>
<resultado>A</resultado>
<arraySolicitudes>
<datosSolicitud>
<idSolicitud>120</idSolicitud>
<cuitInformante>12345678901</cuitInformante>
<cuitComprador>66666666666</cuitComprador>
<cuitVendedor>12345678901</cuitVendedor>
<fechaCambio>2017-07-25</fechaCambio>
<tipoComprobante>1</tipoComprobante>
<puntoVenta>3</puntoVenta>
<numeroComprobante>254</numeroComprobante>
<estado>PV</estado>
</datosSolicitud>
</arraySolicitudes>
</tab:consultarSolicCambioTitularAprobadasResponse>
</soapenv:Body>
</soapenv:Envelope>
```

```
113
```

**_Consultar Solicitudes de cambio de titularidad de CATHEs aprobadas_** 

#### **2.4.18.4 Validaciones del Negocio** 

##### **<mark><consultarSolicCambioTitularAprobadasRequest></mark>** 

##### **<mark><auth></mark>** 

|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|cuitRepresentada|100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|cuitRepresentada|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
|cuitRepresentada|102|No debe registrar inconvenientes con<br>su domicilio fiscal|Rechaza|
|cuitRepresentada|103|Debe tener registrado domicilio fiscal<br>electrónico|Rechaza|
|cuitRepresentada|104|Debe tener una actividad tabacalera<br>de manufactura vigente|Rechaza|



##### **<mark></auth></mark>** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|fechaDesde /<br>fechaHasta|2000|La fechaDesde debe ser anterior o<br>igual a la fechaHasta|Rechaza|
|cuitRepresenta<br>da /<br>fechaDesde /<br>fechaHasta|2001|Verifica<br>que<br>haya<br>solicitudes<br>aprobadas donde la cuitRepresentada<br>esté involucrada|Observa|
|cuitRepresenta<br>da /<br>fechaDesde /<br>fechaHasta|2002|La cantidad de solicitudes aprobadas<br>encontradas en el rango indicado no<br>supera el máximo establecido.|Observa. Se<br>indica que se<br>ingrese un rango<br>menor para<br>obtener todos los<br>resultados|



```
114
```

**_Consultar Solicitudes de cambio de titularidad de CATHEs rechazadas_** 

### **2.4.19Consultar Solicitudes de cambio de titularidad de CATHEs rechazadas** 

Este método permite consultar las solicitudes que hayan sido rechazadas por el Vendedor o el Comprador. Opcionalmente se puede indicar un rango de fechas de cambio de titularidad para acotar la búsqueda. 

#### **2.4.19.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0116-05.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0116-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicCambioTitularRechazadasRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
<!--Optional:-->
<fechaDesde>?</fechaDesde>
<!--Optional:-->
<fechaHasta>?</fechaHasta>
</tab:consultarSolicCambioTitularRechazadasRequest>
</soapenv:Body>
</soapenv:Envelope>
```

```
115
```

**_Consultar Solicitudes de cambio de titularidad de CATHEs rechazadas_** 

Donde: 

**<consultarSolicCambioTitularRechazadasRequest>** es del tipo **<ConsultarRangoFechasRequestType>** . Contiene la información que permite consultar solicitudes pendientes 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Contiene información<br>referente a la utenticación|S|AuthType|--|
|fechaDesde|Fecha de cambio de<br>titularidad a partir de la cual<br>se buscaran solicitudes ya<br>aprobadas|N|date|--|
|fechaHasta|Fecha de cambio de<br>titularidad hasta la que se<br>buscaran solicitudes<br>aprobadas|N|date|--|



#### **2.4.19.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0117-06.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0117-07.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0117-08.png)


< `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">` 

```
<soapenv:Header/>
```


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0117-11.png)


```
116
```

**_Consultar Solicitudes de cambio de titularidad de CATHEs rechazadas_** 

```
<soapenv:Body>
<tab:consultarSolicCambioTitularRechazadasResponse>
<resultado>?</resultado>
<!--Optional:-->
<arraySolicitudes>
<!--1 or more repetitions:-->
<datosSolicitud>
<idSolicitud>?</idSolicitud>
<cuitInformante>?</cuitInformante>
<cuitComprador>?</cuitComprador>
<cuitVendedor>?</cuitVendedor>
<fechaCambio>?</fechaCambio>
<tipoComprobante>?</tipoComprobante>
<puntoVenta>?</puntoVenta>
<numeroComprobante>?</numeroComprobante>
<estado>?</estado>
</datosSolicitud>
</arraySolicitudes>
<!--Optional:-->
<errores>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</errores>
<!--Optional:-->
<observaciones>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</observaciones>
<!--Optional:-->
<eventos>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</eventos>
</tab:consultarSolicCambioTitularRechazadasResponse>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarSolicCambioTitularRechazadasResponse>** es del tipo **consultarSolicitudesCambioTitularResponseType** , que contiene los siguientes elementos: 

```
117
```

**_Consultar Solicitudes de cambio de titularidad de CATHEs rechazadas_** 

##### **<u><consultarSolicCambioTitularPendientesResponse></u>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoType|--|
|arraySolicitudes|Lista con los datos de<br>las solicitudes<br>rechazadas|S|ArraySolicitudesCa<br>mbioTitularType|--|
|observaciones|Si la solicitud fue<br>observada, detalla el o<br>los motivos que dieron<br>origen a la observación.|N|ArrayCodigoDescri<br>pcioneType|--|
|errores|Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigoDescri<br>pcioneType|--|
|eventos|Contiene, de existir, los<br>anuncios informativos<br>del sistema.|N|ArrayCodigoDescri<br>pcioneType|--|



Donde se detallan los datos cabecera de las solicitudes de cambio de titularidad. 

**<arraySolicitudes>** es del tipo **ArraySolicitudesCambioTitularType,** que es un array de **<datosSolicitud>** del tipo **DatosSolicCambioTitularType.** 

Está compuesto por los siguientes campos: 

##### **<u><datosSolicitud></u>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|idSolicitud|identifica la solicitud<br>generada|S|long||
|cuitInformante|Cuit de quien informa el<br>cambio de titularidad. Es<br>quien posee los CATHE en<br>depósito|S|CuitSimpleType|--|
|cuitComprador|Cuit del nuevo Titular del<br>tabaco vinculado al Cathe|S|CuitSimpleType|--|
|cuitVendedor|Cuit del Titular Actual del<br>tabaco vinculado al Cathe|S|CuitSimpleType|--|
|fechaCambio|Fecha<br>del<br>titularidad<br>cambio<br>de|S|date||
|tipoComprobante|Tipo<br>del<br>comprobante.<br>Para<br>consultar<br>los<br>posibles<br>valores<br>ver<br>método:<br>_consultarTiposComproban_<br>_te_|S|short|3|
|puntoVenta|Punto<br>de<br>comprobant<br>e<br>venta<br>del|S|NumeroPtoVta<br>SimpleType|--|
|numeroComprobante|Número del comprobante|S|NumeroCbteSim<br>pleType|--|



```
118
```

**_Consultar Solicitudes de cambio de titularidad de CATHEs rechazadas_** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|estado|Código de estado de la<br>solicitud. Para consultar<br>los posibles valores ver<br>método:<br>consultarTiposEstadoSolic<br>itudCambioTitular|S|string|--|



#### **2.4.19.3Ejemplo para “Consultar Solicitudes de cambio de titularidad de CATHEs rechazadas”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicCambioTitularRechazadasRequest>
<auth>
<token>T</token>
<sign>S</sign>
<cuitRepresentada>12345678901</cuitRepresentada>
</auth>
</tab:consultarSolicCambioTitularRechazadasRequest>
</soapenv:Body>
</soapenv:Envelope>
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicCambioTitularRechazadasResponse>
<resultado>A</resultado>
<arraySolicitudes>
<datosSolicitud>
<idSolicitud>130</idSolicitud>
<cuitInformante>12345678901</cuitInformante>
<cuitComprador>33333333333</cuitComprador>
<cuitVendedor>12345678901</cuitVendedor>
<fechaCambio>2017-07-05</fechaCambio>
<tipoComprobante>1</tipoComprobante>
<puntoVenta>3</puntoVenta>
<numeroComprobante>505</numeroComprobante>
<estado>RC</estado>
</datosSolicitud>
</arraySolicitudes>
</tab:consultarSolicCambioTitularRechazadasResponse>
</soapenv:Body>
</soapenv:Envelope>
```

```
119
```

**_Consultar Solicitudes de cambio de titularidad de CATHEs rechazadas_** 

#### **2.4.19.4 Validaciones del Negocio** 

##### **<mark><consultarSolicCambioTitularRechazadasRequest></mark>** 

##### **<mark><auth></mark>** 

|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|cuitRepresentada|100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|cuitRepresentada|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
|cuitRepresentada|102|No debe registrar inconvenientes con<br>su domicilio fiscal|Rechaza|
|cuitRepresentada|103|Debe tener registrado domicilio fiscal<br>electrónico|Rechaza|
|cuitRepresentada|104|Debe tener una actividad tabacalera<br>de manufactura vigente|Rechaza|



##### **<mark></auth></mark>** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|fechaDesde /<br>fechaHasta|2000|La fechaDesde debe ser anterior o<br>igual a la fechaHasta|Rechaza|
|cuitRepresenta<br>da /<br>fechaDesde /<br>fechaHasta|2001|Verifica<br>que<br>haya<br>solicitudes<br>rechazadas<br>donde<br>la<br>cuitRepresentada esté involucrada|Observa|
|cuitRepresenta<br>da /<br>fechaDesde /<br>fechaHasta|2002|La cantidad de solicitudes rechazadas<br>encontradas en el rango indicado no<br>supera el máximo establecido.|Observa. Se<br>indica que se<br>ingrese un rango<br>menor para<br>obtener todos los<br>resultados|



```
120
```

**_Consultar Solicitudes de Desnaturalización pendientes_** 

### **2.4.20 Consultar Solicitudes de Desnaturalización pendientes** 

Este método permite consultar las solicitudes que estén pendientes de ser procesadas por SEFI. 

Opcionalmente se puede indicar un rango de fechas de desnaturalización para acotar la búsqueda. 

#### **2.4.20.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0122-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicDesnatPendientesRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
<!--Optional:-->
<fechaDesde>?</fechaDesde>
<!--Optional:-->
<fechaHasta>?</fechaHasta>
</tab:consultarSolicDesnatPendientesRequest>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarSolicDesnatPendientesRequest>** es del tipo **<ConsultarRangoFechasRequestType>** . Contiene la información que permite consultar solicitudes pendientes 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Contiene información|S|AuthType|--|



```
121
```

**_Consultar Solicitudes de Desnaturalización pendientes_** 

||referente a la utenticación||||
|---|---|---|---|---|
|fechaDesde|Fecha de desnaturalización a<br>partir de la cual se buscaran<br>solicitudes pendientes de<br>procesar|N|date|--|
|fechaHasta|Fecha de desnaturalización<br>hasta la que se buscaran<br>solicitudes pendientes de<br>procesar|N|date|--|



#### **2.4.20.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0123-04.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0123-05.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0123-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
```

```
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicDesnatPendientesResponse>
```

```
<resultado>?</resultado>
<!--Optional:-->
```

```
<arraySolicitudes>
<!--1 or more repetitions:-->
<datosSolicitud>
```

```
122
```

**_Consultar Solicitudes de Desnaturalización pendientes_** 

```
<idSolicitud>?</idSolicitud>
<deposito>?</deposito>
<fechaDesnat>?</fechaDesnat>
<motivo>?</motivo>
</datosSolicitud>
</arraySolicitudes>
<!--Optional:-->
<errores>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</errores>
<!--Optional:-->
<observaciones>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</observaciones>
<!--Optional:-->
<eventos>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</eventos>
</tab:consultarSolicDesnatPendientesResponse>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarSolicDesnatPendientesResponse>** es del tipo **ConsultarSolicDesnatPendientesResponseType** , que contiene los siguientes elementos: 

##### **<u><consultarSolicDesnatPendientesResponse></u>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoType|--|
|arraySolicitudes|Lista con los datos de<br>las solicitudes<br>pendientes de ser<br>procesadas|S|ArraySolicDesnatP<br>endientesType|--|



```
123
```

**_Consultar Solicitudes de Desnaturalización pendientes_** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|observaciones|Si la consulta fue<br>observada, detalla el o<br>los motivos que dieron<br>origen a la observación.|N|ArrayCodigoDescri<br>pcioneType|--|
|errores|Si la consulta fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigoDescri<br>pcioneType|--|
|eventos|Contiene, de existir, los<br>anuncios informativos<br>del sistema.|N|ArrayCodigoDescri<br>pcioneType|--|



**<arraySolicitudes>** es del tipo **ArraySolicDesnatPendientesType,** que es un array de **<datosSolicitud>** del tipo **DatosSolicDesnatPendienteType.** 

Donde se detallan los datos cabecera de las solicitudes de cambio de titularidad. 

Está compuesto por los siguientes campos: 

##### **<u><datosSolicitud></u>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|idSolicitud|identifica la solicitud<br>generada|S|long||
|deposito|Nro. de depósito que<br>identifica el domicilio<br>donde se encuentran los<br>CATHE a desnaturalizar|S|long|--|
|fechaDesnat|Fecha<br>del<br>cambio<br>de<br>titularidad|S|date||
|motivo|Tipo del comprobante|S|date|--|



#### **2.4.20.3Ejemplo para “Consultar Solicitudes de Desnaturalización Pendientes”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicDesnatPendientesRequest>
<auth>
<token>T</token>
<sign>S</sign>
<cuitRepresentada>12345678901</cuitRepresentada>
</auth>
<fechaDesde>2017-07-01</fechaDesde>
<fechaHasta>2017-08-01</fechaHasta>
</tab:consultarSolicDesnatPendientesRequest>
</soapenv:Body>
```

```
124
```

**_Consultar Solicitudes de Desnaturalización pendientes_** 

```
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicDesnatPendientesResponse>
<resultado>A</resultado>
<arraySolicitudes>
<datosSolicitud>
<idSolicitud>50</idSolicitud>
<deposito>2</deposito>
<fechaDesnat>2017-07-20</fechaDesnat>
<motivo>Motivo de desnaturalización informado</motivo>
</datosSolicitud>
</arraySolicitudes>
</tab:consultarSolicDesnatPendientesResponse>
</soapenv:Body>
</soapenv:Envelope>
```

#### **2.4.20.4 Validaciones del Negocio** 

##### **<mark><consultarSolicDesnatPendientesRequest></mark>** 

##### **<mark><auth></mark>** 

|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|cuitRepresentada|100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|cuitRepresentada|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
|cuitRepresentada|102|No debe registrar inconvenientes con<br>su domicilio fiscal|Rechaza|
|cuitRepresentada|103|Debe tener registrado domicilio fiscal<br>electrónico|Rechaza|
|cuitRepresentada|104|Debe tener una actividad tabacalera<br>de manufactura vigente|Rechaza|



|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|fechaDesde /<br>fechaHasta|2100|La fechaDesde debe ser anterior o<br>igual a la fechaHasta|Rechaza|



##### **<mark></auth></mark>** 

```
125
```

**_Consultar Solicitudes de Desnaturalización pendientes_** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|cuitRepresenta<br>da /<br>fechaDesde /<br>fechaHasta|2101|Verifica que cuitRepresentada tenga<br>solicitudes pendientes de ser<br>procesadas|Observa|
|cuitRepresenta<br>da /<br>fechaDesde /<br>fechaHasta|2102|La cantidad de solicitudes pendientes<br>encontradas en el rango indicado no<br>supera el máximo establecido.|Observa. Se<br>indica que se<br>ingrese un rango<br>menor para<br>obtener todos los<br>resultados|



```
126
```

**_Consultar Solicitudes de Desnaturalización procesadas_** 

### **2.4.21 Consultar Solicitudes de Desnaturalización procesadas** 

Este método permite consultar las solicitudes que ya han sido procesadas por SEFI. Opcionalmente se puede indicar un rango de fechas de desnaturalización para acotar la búsqueda. 

#### **2.4.21.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0128-05.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
```

```
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicDesnatProcesadasRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
<!--Optional:-->
<fechaDesde>?</fechaDesde>
<!--Optional:-->
<fechaHasta>?</fechaHasta>
</tab:consultarSolicDesnatProcesadasRequest>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarSolicDesnatProcesadasRequest>** es del tipo **<ConsultarRangoFechasRequestType>** . Contiene la información que permite consultar solicitudes procesadas 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Contiene información<br>referente a la autenticación|S|AuthType|--|



```
127
```

**_Consultar Solicitudes de Desnaturalización procesadas_** 

|fechaDesde|Fecha de desnaturalización a<br>partir de la cual se buscaran<br>solicitudesyaprocesadas|N|date|--|
|---|---|---|---|---|
|fechaHasta|Fecha de desnaturalización<br>hasta la que se buscaran<br>solicitudesyaprocesadas|N|date|--|



#### **2.4.21.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0129-04.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0129-05.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0129-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
```

```
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicDesnatProcesadasResponse>
<resultado>?</resultado>
<!--Optional:-->
<arraySolicitudes>
<!--1 or more repetitions:-->
```

```
128
```

**_Consultar Solicitudes de Desnaturalización procesadas_** 

```
<datosSolicitud>
<idSolicitud>?</idSolicitud>
<deposito>?</deposito>
<fechaDesnat>?</fechaDesnat>
<motivo>?</motivo>
<resultado>?</resultado>
<fechaResultado>?</fechaResultado>
</datosSolicitud>
</arraySolicitudes>
<!--Optional:-->
<errores>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</errores>
<!--Optional:-->
<observaciones>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</observaciones>
<!--Optional:-->
<eventos>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</eventos>
</tab:consultarSolicDesnatProcesadasResponse>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarSolicDesnatProcesadasResponse>** es del tipo **ConsultarSolicDesnatProcesadasResponseType** , que contiene los siguientes elementos: 

##### **<u><consultarSolicDesnatProcesadasResponse></u>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoType|--|
|arraySolicitudes|Lista con los datos de<br>las solicitudes<br>procesadas|S|ArraySolicDesnatPr<br>ocesadasType|--|



```
129
```

**_Consultar Solicitudes de Desnaturalización procesadas_** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|observaciones|Si la consulta fue<br>observada, detalla el o<br>los motivos que dieron<br>origen a la observación.|N|ArrayCodigoDescri<br>pcioneType|--|
|errores|Si la consulta fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigoDescri<br>pcioneType|--|
|eventos|Contiene, de existir, los<br>anuncios informativos<br>del sistema.|N|ArrayCodigoDescri<br>pcioneType|--|



**<arraySolicitudes>** es del tipo **ArraySolicDesnatProcesadasType,** que es un array de **<datosSolicitud>** del tipo **DatosSolicDesnatProcesadaType.** 

Donde se detallan los datos cabecera de las solicitudes de cambio de titularidad. 

Está compuesto por los siguientes campos: 

##### **<u><datosSolicitud></u>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|idSolicitud|identifica la solicitudgenerada|S|long||
|deposito|Nro. de depósito que identifica el<br>domicilio donde se encuentran<br>los CATHE a desnaturalizar|S|long|--|
|fechaDesnat|Fecha del cambio de titularidad|S|date||
|motivo|Descripción del motivo de la<br>desnaturalización|S|MotivoSimpleT<br>ype|100|
|resultado|Resultado de la solicitud de<br>desnaturalización. Para consultar<br>los posibles valores ver método:<br>consultarTiposResultadoDesnatu<br>ralizacion|S|string|--|
|fechaResultado|Fecha deprocesamiento|S|date||



#### **2.4.21.3Ejemplo para “Consultar Solicitudes de Desnaturalización procesadas”** 

soapenv:Envelope xmlns:soapenttp" xmlns:tabtt"> <soapenv:Header/> <soapenv:Body> <tab:consultarSolicDesnatProcesadasRequest> <auth> <token>T</token> <sign>S</sign> <cuitRepresentada>12345678901</cuitRepresentada> </auth> <fechaDesde>2017-08-10</fechaDesde> 

```
130
```

**_Consultar Solicitudes de Desnaturalización procesadas_** 

<fechaHasta>2017-08-20</fechaHasta> </tab:consultarSolicDesnatProcesadasRequest> </soapenv:Body> </soapenv:Envelope> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> 

<soapenv:Header/> <soapenv:Body> <tab:consultarSolicDesnatProcesadasResponse> <resultado>A</resultado> <arraySolicitudes> <datosSolicitud> <idSolicitud>114</idSolicitud> <deposito>3</deposito> <fechaDesnat>2017-08-12</fechaDesnat> <motivo>Motivo de la desnaturalizacion</motivo> <resultado>A</resultado> <fechaResultado>2017-07-02</fechaResultado> </datosSolicitud> </arraySolicitudes> </tab:consultarSolicDesnatProcesadasResponse> </soapenv:Body> </soapenv:Envelope> 

#### **2.4.21.4 Validaciones del Negocio** 

##### **<mark><consultarSolicDesnatProcesadasRequest></mark>** 

##### **<mark><auth></mark>** 

|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|cuitRepresentada|100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|cuitRepresentada|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
|cuitRepresentada|102|No debe registrar inconvenientes con<br>su domicilio fiscal|Rechaza|
|cuitRepresentada|103|Debe tener registrado domicilio fiscal<br>electrónico|Rechaza|
|cuitRepresentada|104|Debe tener una actividad tabacalera<br>de manufactura vigente|Rechaza|



##### **<mark></auth></mark>** 

```
131
```

**_Consultar Solicitudes de Desnaturalización procesadas_** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|fechaDesde /<br>fechaHasta|2100|La fechaDesde debe ser anterior o<br>igual a la fechaHasta|Rechaza|
|cuitRepresenta<br>da /<br>fechaDesde /<br>fechaHasta|2101|Verifica que cuitRepresentada tenga<br>solicitudes<br>de<br>desnaturalización<br>procesadas|Observa|
|cuitRepresenta<br>da /<br>fechaDesde /<br>fechaHasta|2102|La cantidad de solicitudes procesadas<br>encontradas en el rango indicado no<br>supera el máximo establecido.|Observa. Se<br>indica que se<br>ingrese un rango<br>menor para<br>obtener todos los<br>resultados|



```
132
```

**_Consultar Detalle de Solicitud de Cambio de Titularidad sin movimiento físico_** 

### **2.4.22Consultar Detalle de Solicitud de Cambio de Titularidad sin movimiento físico** 

Este método retorna el universo de tipos de documentos de identidad, aceptados en el presente WS. 

#### **2.4.22.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0134-05.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
```

```
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicitudCambioTitularRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
<idSolicitud>?</idSolicitud>
</tab:consultarSolicitudCambioTitularRequest>
</soapenv:Body>
</soapenv:Envelope>
```

**<mark><auth></mark>** <mark>es del tipo</mark> **<mark>AuthType.</mark>** <mark>Contiene la información referente a la autenticación</mark> 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devueltopor el WSAA|S|string|--|
|sign|Signature devueltapor el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|
|idSolicitud|Numero identificador de la<br>solicitud de cambio de<br>titularidad|S|long|--|



```
133
```

**_Consultar Detalle de Solicitud de Cambio de Titularidad sin movimiento físico_** 

#### **2.4.22.2 Mensaje de Respuesta** 

##### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicitudCambioTitularResponse>
<idSolicitud>?</idSolicitud>
<!--Optional:-->
<cuitInformante>?</cuitInformante>
<!--Optional:-->
<cuitVendedor>?</cuitVendedor>
```


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0135-04.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0135-05.png)


```
134
```

**_Consultar Detalle de Solicitud de Cambio de Titularidad sin movimiento físico_** 

```
<!--Optional:-->
<cuitComprador>?</cuitComprador>
<!--Optional:-->
<fechaCambio>?</fechaCambio>
<!--Optional:-->
<modoFactura>?</modoFactura>
<!--Optional:-->
<tipoComprobante>?</tipoComprobante>
<!--Optional:-->
<puntoVenta>?</puntoVenta>
<!--Optional:-->
<numeroComprobante>?</numeroComprobante>
<!--Optional:-->
<importeNetoGravado>?</importeNetoGravado>
<!--Optional:-->
<importeTotal>?</importeTotal>
<!--Optional:-->
<arrayCathes>
<!--1 or more repetitions:-->
<cathe>?</cathe>
</arrayCathes>
<!--Optional:-->
<estado>?</estado>
<!--Optional:-->
<errores>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</errores>
<!--Optional:-->
<eventos>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</eventos>
</tab:consultarSolicitudCambioTitularResponse>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarSolicitudCambioTitularResponse>** es del tipo **ConsultarSolicitudCambioTitularResponseType** , que contiene los siguientes elementos: 

##### **<u><consultarSolicitudCambioTitularResponse></u>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|idSolicitud|identifica la solicitud<br>generada|N|long|--|
|cuitInformante|Cuit de quien informa<br>el cambio de<br>titularidad. Es quien<br>posee los CATHE en<br>depósito|N|CuitSimpleType|--|



```
135
```

**_Consultar Detalle de Solicitud de Cambio de Titularidad sin movimiento físico_** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|cuitComprador|Cuit del nuevo Titular<br>del tabaco vinculado al<br>Cathe|N|CuitSimpleType|--|
|cuitVendedor|Cuit del Titular Actual<br>del tabaco vinculado al<br>Cathe|N|CuitSimpleType|--|
|fechaCambio|Fecha del cambio de<br>titularidad|N|date|--|
|modoFactura|Modalidad<br>de<br>facturacion|N|ModoFacturaSimpl<br>eType|--|
|tipoComprobante|Tipo de comprobante.<br>Para<br>consultar<br>los<br>posiblesvalores<br>ver<br>método:<br>_consultarTiposComprob_<br>_ante_|N|short|3|
|puntoVenta|Punto<br>de<br>venta<br>del<br>comprobante|N|NumeroPtoVtaSim<br>pleType|--|
|numeroComprobante|Número<br>del<br>comprobante|N|NumeroCbteSimple<br>Type|--|
|importeNetoGravado|Importe Neto Gravado<br>del comprobante|N|ImporteSimpleTyp<br>e|--|
|importeTotal|Importe<br>Total<br>del<br>comprobante|N|ImporteSimpleTyp<br>e|--|
|estado|Código de estado de la<br>solicitud.<br>Para<br>consultar los posibles<br>valores ver método:<br>consultarTiposEstadoS<br>olicitudCambioTitular|N|string|--|
|arrayCathes|Lista con los CATHEs<br>involucrados en el<br>cambio de titularidad|N|ArrayCathesType|--|
|errores|Si la consulta fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigoDescri<br>pcioneType|--|
|eventos|Contiene, de existir,<br>los anuncios<br>informativos del<br>sistema.|N|ArrayCodigoDescri<br>pcioneType|--|



**<arrayCathes>** es del tipo **ArrayCathesType,** que es un array de **<cathe>** del tipo **CodAutorizacionTabacoSimpleType.** 

#### **2.4.22.3Ejemplo para Consultar Tipos de Documentos (consultarTiposDocumento)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> 

```
136
```

**_Consultar Detalle de Solicitud de Cambio de Titularidad sin movimiento físico_** 

<soapenv:Header/> <soapenv:Body> <tab:consultarSolicitudCambioTitularRequest> <auth> <token>T</token> <sign>S</sign> <cuitRepresentada>12345678901</cuitRepresentada> </auth> <idSolicitud>234</idSolicitud> </tab:consultarSolicitudCambioTitularRequest> </soapenv:Body> </soapenv:Envelope> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/"> <soapenv:Header/> <soapenv:Body> <tab:consultarSolicitudCambioTitularResponse> <idSolicitud>234</idSolicitud> <cuitInformante>12345678901</cuitInformante> <cuitVendedor>12345678901</cuitVendedor> <cuitComprador>66666666666</cuitComprador> <fechaCambio>2017-07-15</fechaCambio> <modoFactura>E</modoFactura> <tipoComprobante>1</tipoComprobante> <puntoVenta>2</puntoVenta> <numeroComprobante>205</numeroComprobante> <importeNetoGravado>1000</importeNetoGravado> <importeTotal>1250</importeTotal> <arrayCathes> <cathe>20171234567890</cathe> </arrayCathes> <estado>AP</estado> </tab:consultarSolicitudCambioTitularResponse> </soapenv:Body> </soapenv:Envelope> 

#### **2.4.22.4 Validaciones del Negocio** 

##### **<mark><consultarSolicitudCambioTitularRequest></mark>** 

|**<auth>**|
|---|



|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|cuitRepresentada|100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|cuitRepresentada|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
|cuitRepresentada|102|No debe registrar inconvenientes con<br>su domicilio fiscal|Rechaza|



```
137
```

**_Consultar Detalle de Solicitud de Cambio de Titularidad sin movimiento físico_** 

|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|cuitRepresentada|103|Debe tener registrado domicilio fiscal<br>electrónico|Rechaza|
|cuitRepresentada|104|Debe tener una actividad tabacalera<br>de manufactura vigente|Rechaza|



##### **<mark></auth></mark>** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|itRt||Verifica que cuitRepresentada haya||
|cuepresena<br>da / idSolicitud|2200|presentado la solicitud de cambio de<br>titularidadque se consulta|Observa|



```
138
```

**_Consultar Detalle de Solicitud de Desnaturalización_** 

### **2.4.23 Consultar Detalle de Solicitud de Desnaturalización** 

Este método retorna el universo de tipos de documentos de identidad, aceptados en el presente WS. 

#### **2.4.23.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0140-05.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicitudDesnaturalizacionRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
<idSolicitud>?</idSolicitud>
</tab:consultarSolicitudDesnaturalizacionRequest>
</soapenv:Body>
</soapenv:Envelope>
```

**<mark><auth></mark>** <mark>es del tipo</mark> **<mark>AuthType.</mark>** <mark>Contiene la información referente a la autenticación</mark> 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devueltopor el WSAA|S|string|--|
|sign|Signature devueltapor el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|
|idSolicitud|Numero identificador de la<br>solicitud de desnaturalización|S|long|--|



```
139
```

**_Consultar Detalle de Solicitud de Desnaturalización_** 

#### **2.4.23.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0141-03.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0141-04.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0141-05.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarSolicitudDesnaturalizacionResponse>
<!--Optional:-->
<idSolicitud>?</idSolicitud>
<!--Optional:-->
<deposito>?</deposito>
<!--Optional:-->
<fechaDesnat>?</fechaDesnat>
<!--Optional:-->
<motivo>?</motivo>
<!--Optional:-->
<arrayCathesDesnat>
<!--1 or more repetitions:-->
<estadoCathe>
```

```
140
```

**_Consultar Detalle de Solicitud de Desnaturalización_** 

```
<cathe>?</cathe>
<estado>?</estado>
</estadoCathe>
</arrayCathesDesnat>
<!--Optional:-->
<resultadoSolicitud>?</resultadoSolicitud>
<!--Optional:-->
<fechaResultado>?</fechaResultado>
<!--Optional:-->
<errores>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</errores>
<!--Optional:-->
<eventos>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</eventos>
</tab:consultarSolicitudDesnaturalizacionResponse>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarSolicitudDesnaturalizacionResponse>** es del tipo **ConsultarSolicitudDesnaturalizacionResponseType** , que contiene los siguientes elementos: 

##### **<u><consultarSolicitudDesnaturalizacionResponse></u>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|idSolicitud|identifica la solicitud<br>generada|N|long|--|
|deposito|Nro. de depósito que<br>identifica el domicilio<br>donde se encuentran<br>los CATHE a<br>desnaturalizar|N|long|--|
|fechaDesnat|Fecha<br>de<br>desnaturalizacion|N|date|--|
|motivo|Descripcion del motivo<br>de la desnaturalización|N|MotivoSimpleType|--|
|resultadoSolicitud|Resultado       de      la<br>solicitud<br>de<br>desnaturalización. Para<br>consultar los posibles<br>valores ver método:<br>consultarTiposResultad<br>oDesnaturalizacion|N|string|--|
|fechaResultado|Fecha de proceso de<br>SEFI|N|date|--|



```
141
```

**_Consultar Detalle de Solicitud de Desnaturalización_** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayCathesDesnat|Lista con los CATHEs<br>involucrados en la<br>desnaturalizacion|N|ArrayEstadoCathes<br>Type|--|
|errores|Si la consulta fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigoDescri<br>pcioneType|--|
|eventos|Contiene, de existir,<br>los anuncios<br>informativos del<br>sistema.|N|ArrayCodigoDescri<br>pcioneType|--|



**<arrayCathesDesnat>** es del tipo **ArrayEstadoCathesType,** que es un array de **<estadoCathe>** del tipo **CatheADesnaturalizarType.** 

Está compuesto por los siguientes campos: 

##### **<u><estadoCathe></u>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|cathe|Descripción del motivo de la<br>desnaturalización|S|MotivoSimpleT<br>ype|100|
|estado|Estado de la solicitud de<br>desnaturalización del cathe en<br>particular. Si se encuentra<br>pendiente de procesar, o el<br>resultado delprocesamiento|S|EstadoCatheD<br>e<br>snatSimpleTyp<br>e|1|



#### **2.4.23.3Ejemplo para Consultar Tipos de Documentos (consultarTiposDocumento)** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser=“ http://ar.gob.afip.wstabaco/TabacoService/”>
<soapenv:Header/>
<soapenv:Body>
<ser:consultarTiposDocumentoRequest>
<auth>
<token>Un string</token>
<sign>Un string</sign>
<cuitRepresentada>66666666666</cuitRepresentada>
</auth>
</ser:consultarTiposDocumentoRequest>
</soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser=“ http://ar.gob.afip.wstabaco/TabacoService/”>
<soapenv:Header/>
<soapenv:Body>
<ser:consultarTiposDocumentoResponse>
<arrayTiposDocumento>
```

```
142
```

**_Consultar Detalle de Solicitud de Desnaturalización_** 

```
<codigoDescripcion>
<codigo>0</codigo>
<descripcion>CI Policía Federal</descripcion>
</codigoDescripcion>
<codigoDescripcion>
<codigo>1</codigo>
<descripcion>CI Buenos Aires</descripcion>
</codigoDescripcion>
<codigoDescripcion>
<codigo>2</codigo>
<descripcion>CI Catamarca</descripcion>
</codigoDescripcion>
.
.
.
</arrayTiposDocumento>
</ser:consultarTiposDocumentoResponse>
</soapenv:Body>
</soapenv:Envelope>
```

#### **2.4.23.4 Validaciones del Negocio** 

##### **<mark><consultarSolicitudCambioTitularRequest></mark>** 

##### **<mark><auth></mark>** 

|**Campo/**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|cuitRepresentada|100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|cuitRepresentada|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
|cuitRepresentada|102|No debe registrar inconvenientes con<br>su domicilio fiscal|Rechaza|
|cuitRepresentada|103|Debe tener registrado domicilio fiscal<br>electrónico|Rechaza|
|cuitRepresentada|104|Debe tener una actividad tabacalera<br>de manufactura vigente|Rechaza|



##### **<mark></auth></mark>** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|itRt||Verifica que cuitRepresentada haya||
|cuepresena<br>da / idSolicitud|2300|presentado la solicitud de cambio de<br>titularidadque se consulta|Observa|



```
143
```

**_Consultar Tipos de Comprobante_** 

### **2.4.24 Consultar Tipos de Comprobante** 

Este método proporciona los diferentes tipos de comprobante aceptados en el presente Web Service. 

#### **2.4.24.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0145-05.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0145-06.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devueltopor el WSAA|S|string|--|
|sign|Signature devueltapor el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|



```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarTiposComprobanteRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
</tab:consultarTiposComprobanteRequest>
</soapenv:Body>
</soapenv:Envelope>
```

**<mark><auth></mark>** <mark>es del tipo</mark> **<mark>AuthType.</mark>** <mark>Contiene la información referente a la autenticación</mark> 

```
144
```

**_Consultar Tipos de Comprobante_** 

#### **2.4.24.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0146-03.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarTiposComprobanteResponse>
<arrayTiposComprobante>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</arrayTiposComprobante>
<!--Optional:-->
<eventos>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</eventos>
</tab:consultarTiposComprobanteResponse>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarTiposComprobanteResponse>** es del tipo **ConsultarTiposComprobanteResponseType** , que contiene los siguientes elementos 

##### **<u><consultarTiposDocumentoResponse></u>** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|arrayTiposComproban<br>te|Devuelve<br>todos los<br>tipos de<br>comprobante.|S|ArrayCodigoDescripcionType|
||Contiene, de<br>existir,|||
|eventos|anuncios<br>informativos<br>del sistema.|N|ArrayCodigoDescripcionType|



```
145
```

**_Consultar Tipos de Comprobante_** 

#### **2.4.24.3 Ejemplo para “Consultar Tipos de Comprobante”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarTiposComprobanteRequest>
<auth>
<token>T</token>
<sign>S</sign>
<cuitRepresentada>12345678901</cuitRepresentada>
</auth>
</tab:consultarTiposComprobanteRequest>
</soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarTiposComprobanteResponse>
<arrayTiposComprobante>
<codigoDescripcion>
<codigo>1</codigo>
<descripcion>Factura A</descripcion>
</codigoDescripcion>
<codigoDescripcion>
<codigo>6</codigo>
<descripcion>Factura B</descripcion>
</codigoDescripcion>
</arrayTiposComprobante>
</tab:consultarTiposComprobanteResponse>
</soapenv:Body>
</soapenv:Envelope>
```

```
146
```

**_Consultar Tipos de Mercadería_** 

### **2.4.25 Consultar Tipos de Mercadería** 

Este método proporciona los diferentes tipos de mercadería aceptados en el presente Web Service. 

#### **2.4.25.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0148-05.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
```

```
<soapenv:Header/>
<soapenv:Body>
<tab:consultarTiposMercaderiaRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
</tab:consultarTiposMercaderiaRequest>
</soapenv:Body>
</soapenv:Envelope>
```

**<mark><auth></mark>** <mark>es del tipo</mark> **<mark>AuthType.</mark>** <mark>Contiene la información referente a la autenticación</mark> 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devueltopor el WSAA|S|string|--|
|sign|Signature devueltapor el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|



```
147
```

**_Consultar Tipos de Mercadería_** 

#### **2.4.25.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0149-03.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarTiposMercaderiaResponse>
<arrayTiposMercaderia>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</arrayTiposMercaderia>
<!--Optional:-->
<eventos>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</eventos>
</tab:consultarTiposMercaderiaResponse>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarTiposMercaderiaResponse>** es del tipo **ConsultarTiposMercaderiaResponseType** , que contiene los siguientes elementos 

##### **<u><consultarTiposMercaderiaResponse></u>** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|arrayTiposMercaderia|Devuelve<br>todos los<br>tipos de<br>mercadería<br>permitidos.|S|ArrayCodigoDescripcionType|
|eventos|Contiene, de<br>existir,<br>anuncios<br>informativos<br>del sistema.|N|ArrayCodigoDescripcionType|



```
148
```

**_Consultar Tipos de Mercadería_** 

#### **2.4.25.3 Ejemplo para “Consultar Tipos de Mercadería”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser=“ http://ar.gob.afip.wstabaco/TabacoService/”>
<soapenv:Header/>
<soapenv:Body>
<ser:consultarTiposDocumentoRequest>
<auth>
<token>T</token>
<sign>S</sign>
<cuitRepresentada>12345678901</cuitRepresentada>
</auth>
</ser:consultarTiposDocumentoRequest>
</soapenv:Body>
</soapenv:Envelope>
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarTiposMercaderiaResponse>
<arrayTiposMercaderia>
<codigoDescripcion>
<codigo>1</codigo>
<descripcion>Tabaco en Hebras</descripcion>
</codigoDescripcion>
<codigoDescripcion>
<codigo>2</codigo>
<descripcion>Tabaco reconstituido</descripcion>
</codigoDescripcion>
.
.
</arrayTiposMercaderia>
</tab:consultarTiposMercaderiaResponse>
</soapenv:Body>
</soapenv:Envelope>
```

```
149
```

**_Consultar Tipos de Producto Elaborado_** 

### **2.4.26 Consultar Tipos de Producto Elaborado** 

Este método proporciona los diferentes tipos de mercadería aceptados en el presente Web Service. 

#### **2.4.26.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0151-05.png)


Donde: 

**<mark><auth></mark>** <mark>es del tipo</mark> **<mark>AuthType.</mark>** <mark>Contiene la información referente a la autenticación</mark> 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarTiposProductoElaboradoRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
</tab:consultarTiposProductoElaboradoRequest>
</soapenv:Body>
</soapenv:Envelope>
```

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devueltopor el WSAA|S|string|--|
|sign|Signature devueltapor el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|



#### **2.4.26.2 Mensaje de Respuesta** 

```
150
```

**_Consultar Tipos de Producto Elaborado_** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0152-02.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarTiposProductoElaboradoResponse>
<arrayTiposProductoElaborado>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</arrayTiposProductoElaborado>
<eventos>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</eventos>
</tab:consultarTiposProductoElaboradoResponse>
</soapenv:Body>
</soapenv:Envelope>
```

##### Donde: 

**<consultarTiposProductoElaboradoResponse>** es del tipo **ConsultarTiposProductoElaboradoResponseType** , que contiene los siguientes elementos 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|`arrayTiposProductoElabora`<br>`d o`|Devuelve todos<br>los tipos de<br>producto<br>elaborado.|S|ArrayCodigoDescripcionT<br>ype|
|eventos|Contiene, de<br>existir,<br>anuncios<br>informativos<br>del sistema.|N|ArrayCodigoDescripcionT<br>ype|



```
151
```

**_Consultar Tipos de Producto Elaborado_** 

#### **2.4.26.3 Ejemplo para “Consultar Tipos de Producto Elaborado”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarTiposProductoElaboradoRequest>
<auth>
<token>T</token>
<sign>S</sign>
<cuitRepresentada>12345678901</cuitRepresentada>
</auth>
</tab:consultarTiposProductoElaboradoRequest>
</soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarTiposProductoElaboradoResponse>
<arrayTiposProductoElaborado>
<codigoDescripcion>
<codigo>1</codigo>
<descripcion>Cigarrillos</descripcion>
</codigoDescripcion>
<codigoDescripcion>
<codigo>2</codigo>
<descripcion>Cigarros</descripcion>
</codigoDescripcion>
.
.
</arrayTiposProductoElaborado>
</tab:consultarTiposProductoElaboradoResponse>
</soapenv:Body>
</soapenv:Envelope>
```

```
152
```

**_Consultar Tipos de Estado de Solicitud de Cambio de Titularidad_** 

### **2.4.27 Consultar Tipos de Estado de Solicitud de Cambio de Titularidad** 

Este método proporciona los diferentes tipos de estado posibles de una Solicitud de Cambio de Titularidad de CATHEs sin movimiento físico. 

#### **2.4.27.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0154-05.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
```

```
<soapenv:Header/>
<soapenv:Body>
<tab:consultarTiposEstadoSolicitudCambioTitularRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
```

```
</tab:consultarTiposEstadoSolicitudCambioTitularRequest>
```

```
</soapenv:Body>
</soapenv:Envelope>
```

##### Donde: 

##### **<mark><auth></mark>** <mark>es del tipo</mark> **<mark>AuthType.</mark>** <mark>Contiene la información referente a la autenticación</mark> 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devueltopor el WSAA|S|string|--|
|sign|Signature devueltapor el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|



```
153
```

**_Consultar Tipos de Estado de Solicitud de Cambio de Titularidad_** 

#### **2.4.27.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0155-03.png)


Donde: 

**<consultarTiposEstadoSolicitudCambioTitularResponse>** es del tipo **ConsultarTiposEstadoSolicitudCambioTitularResponseType** , que contiene los siguientes elementos 

##### **<consultarUnidadesMedidaResponse>** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarTiposEstadoSolicitudCambioTitularResponse>
<arrayTiposEstados>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</arrayTiposEstados>
<!--Optional:-->
<eventos>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</eventos>
</tab:consultarTiposEstadoSolicitudCambioTitularResponse>
</soapenv:Body>
</soapenv:Envelope>
```

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|arrayTiposEstado|Devuelve todos los<br>tipos de estado de<br>las solicitudes de<br>cambio de<br>titularidad.|S|ArrayCodigoDescripcionType|



```
154
```

**_Consultar Tipos de Estado de Solicitud de Cambio de Titularidad_** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|eventos|Contiene, de<br>existir, anuncios<br>informativos del<br>sistema.|N|ArrayCodigoDescripcionType|



#### **2.4.27.3Ejemplo para “Consultar Tipos de Estado de Solicitud de Cambio de Titularidad”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarTiposEstadoSolicitudCambioTitularRequest>
<auth>
<token>T</token>
<sign>S</sign>
<cuitRepresentada>12345678901</cuitRepresentada>
</auth>
</tab:consultarTiposEstadoSolicitudCambioTitularRequest>
</soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarTiposEstadoSolicitudCambioTitularResponse>
<arrayTiposEstados>
<codigoDescripcion>
<codigo>PC</codigo>
<descripcion>Pendiente aprobación del Comprador</descripcion>
</codigoDescripcion>
<codigoDescripcion>
<codigo>PV</codigo>
<descripcion>Pendiente aprobación del Vendedor</descripcion>
</codigoDescripcion>
.
.
</arrayTiposEstados>
</tab:consultarTiposEstadoSolicitudCambioTitularResponse>
</soapenv:Body>
</soapenv:Envelope>
```

```
155
```

**_Consultar Tipos de Resultado de Solicitud de Desnaturalización_** 

### **2.4.28Consultar Tipos de Resultado de Solicitud de Desnaturalización** 

Este método proporciona los diferentes tipos de resultado posibles de una Solicitud de Desnaturalización de CATHEs. 

#### **2.4.28.1 Mensaje de Solicitud** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0157-05.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0157-06.png)


Donde: 

**<mark><auth></mark>** <mark>es del tipo</mark> **<mark>AuthType.</mark>** <mark>Contiene la información referente a la autenticación</mark> 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devueltopor el WSAA|S|string|--|
|sign|Signature devueltapor el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|



```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
```

```
<soapenv:Header/>
<soapenv:Body>
<tab:consultarTiposResultadoDesnaturalizacionRequest>
<auth>
<token>?</token>
<sign>?</sign>
<cuitRepresentada>?</cuitRepresentada>
</auth>
</tab:consultarTiposResultadoDesnaturalizacionRequest>
</soapenv:Body>
</soapenv:Envelope>
```

```
156
```

**_Consultar Tipos de Resultado de Solicitud de Desnaturalización_** 

#### **2.4.28.2 Mensaje de Respuesta** 

##### **Esquema** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0158-03.png)



![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0158-04.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarTiposResultadoDesnaturalizacionResponse>
<arrayTiposResultado>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</arrayTiposResultado>
<!--Optional:-->
<eventos>
<!--1 or more repetitions:-->
<codigoDescripcion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</codigoDescripcion>
</eventos>
</tab:consultarTiposResultadoDesnaturalizacionResponse>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarTiposResultadoDesnaturalizacionResponse>** es del tipo **ConsultarTiposResultadoDesnaturalizacionResponseType** , que contiene los siguientes elementos 

|**<consultarTiposRe**<br>**Campo/Grupo**|**sultadoDesnaturalizaci**<br>**Descripción**|**onResponse>**<br>**Obligatorio**|**Tipo**|
|---|---|---|---|
|arrayTiposResultado|Devuelve todos los<br>tipos de resultado<br>existentes.|S|ArrayCodigoDescripcionType|
|eventos|Contiene, de existir,<br>anuncios informativos<br>del sistema.|N|ArrayCodigoDescripcionType|



```
157
```

**_Consultar Tipos de Resultado de Solicitud de Desnaturalización_** 

#### **2.4.28.3Ejemplo para “Consultar Tipos de Resultado de Solicitud de Desnaturalización”** 

<soapenv:Envelope 

<soapenv:Header/> <soapenv:Body> <tab:consultarTiposResultadoDesnaturalizacionRequest> <auth> <token>T</token> <sign>S</sign> <cuitRepresentada>12345678901</cuitRepresentada> </auth> </tab:consultarTiposResultadoDesnaturalizacionRequest> </soapenv:Body> </soapenv:Envelope> 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
<soapenv:Header/>
<soapenv:Body>
<tab:consultarTiposResultadoDesnaturalizacionResponse>
<arrayTiposResultado>
<codigoDescripcion>
<codigo>P</codigo>
<descripcion>Pendiente de procesar en SEFI</descripcion>
</codigoDescripcion>
<codigoDescripcion>
<codigo>A</codigo>
<descripcion>Procedente la baja de la totalidad de los CATHE
solicitados</descripcion>
</codigoDescripcion>
.
.
</arrayTiposResultado>
</tab:consultarTiposResultadoDesnaturalizacionResponse>
</soapenv:Body>
</soapenv:Envelope>
```

```
158
```

**_Dummy_** 

### **2.4.29 Dummy** 

Permite verificar el funcionamiento del presente WS. 

#### **2.4.29.1 Mensaje de Solicitud** 

##### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
<soapenv:Header/>
<soapenv:Body/>
</soapenv:Envelope>
```

#### **2.4.29.2 Mensaje de Respuesta** 

Retorna el resultado de la verificación de los elementos principales de infraestructura del servicio. 

##### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wstabaco/TabacoService/">
```

```
<soapenv:Header/>
<soapenv:Body>
<tab:dummyResponse>
<return>
<appserver>?</appserver>
<authserver>?</authserver>
<dbserver>?</dbserver>
</return>
```

```
</tab:dummyResponse>
</soapenv:Body>
</soapenv:Envelope>
```


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0160-12.png)


Donde: 

**<mark><dummyResponse></mark>** <mark>detalla el resultado de la validación, contiene los siguientes campos:</mark> 

##### **<u><dummyResponse></u>** 

|**Campo/Grupo**<br>appserver|**Detalle**<br>Servidor de aplicaciones|**Obligatorio**<br>S|**Tipo**<br>string|
|---|---|---|---|



**_Dummy_** 

|**Dummy**<br>**2.4.29**||
|---|---|
|authserver<br>Servidor de base de datos|S<br>string|
|dbserver<br>Servidor de autenticacion|S<br>string|



#### **2.4.29.3 Ejemplo para “Dummy”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
<soapenv:Header/>
<soapenv:Body/>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://ar.gob.afip.wstabaco/TabacoService/">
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

**_Simple Types_** 

# **3 Definición de tipos de datos** 

## **_3.1 Simple Types_** 

|**Type**|**Tipo de dato**<br>**primitivo**|Restricción|
|---|---|---|
|CantidadSimpleType|long|Cantidad de unidades.<br>Valor mínimo permitido 0<br>Valor máximopermitido 999999|
|CodAutorizacionTabacoSimpleType|string|Código de Autorización (CATA ó CATHE)<br>Debe tener 14 dígitos.|
|CodigoSimpleType|string|Identificador del tipo del dato representado<br>según su aplicación longitud máxima 6|
|CuitSimpleType|long|Longitud 11.|
|DescripSimpleType|string|Descripción<br>de<br>CodigoType<br>según<br>su<br>aplicación longitud máxima: 250|
|DescripcionSimpleType|string|Descripción<br>de<br>CodigoType<br>según<br>su<br>aplicación longitud máxima: 50|
|DespachoImportacionSimpleType|string|Debe<br>cumplir<br>con<br>formato:<br>99999ZZZZ999999Z|
|EstadoCatheDesnatSimpleType|string|Conjunto de valores devueltos:<br>P: Pendiente<br>S: Sí puede desnaturalizar<br>N: Nopuede desnaturalizar|
|ImporteSimpleType|decimal|Total de dígitos 15 (13 enteros y 2<br>decimales).<br>Valor mínimo permitido 0<br>Valor máximopermitido 9999999999999.99|
|KilosSimpleType|decimal|Total de dígitos 8 (6 enteros y 2 decimales).<br>Valor mínimo permitido 0<br>Valor máximopermitido 999999.99|
|ModoFacturaSimpleType|string|Conjunto de valores devueltos:<br>P: Factura Papel<br>E: Factura Electrónica|
|MotivoSimpleType|string|Descripción<br>de<br>CodigoType<br>según<br>su<br>aplicación longitud máxima: 100|
|NumeroCbteSimpleType|long|Puede tomar los valores comprendidos en el<br>intervalo desde 1 hasta 99999999.|
|NumeroPtoVentaSimpleType|long|Puede tomar los valores comprendidos en el<br>intervalo desde 1 hasta 09999.|
|OperacionSimpleType|string|Puede tomar los valores:<br>A - Alta<br>M - Modificación|
|OrdenProduccionSimpleType|string|Identificador de orden de producción.<br>Longitud máxima: 30|
|RectificativaSimpleType|short|Puede tomar los valores:<br>0 - original<br>1 - 1er. rectificativa<br>2 - 2da. rectificativa|
|ResultadoSimpleType|string|...<br>Conjunto de valores devueltos:<br>A: Aprobado<br>O: Observado<br>R: Rechazado|
|SiNoSimpleType|string|Puede tomar los valores:<br>S: Sí<br>N: No|



```
161
```

**_Simple Types_** 

## **_3.2 Complex Type_** 

##### **ArrayCodigoDescripcionType** es un array de elementos codigoDescripcion del tipo **CodigoDecripcionType** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0163-03.png)


##### **<mark>CodigoDescripcionType.</mark>** 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0163-05.png)


|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|codigo|Indentificador del tipo que<br>representa|S|CodigoType|--|
|descripcion|Descripción del código|S|DescripType|--|



##### **<mark>AuthType.</mark>** <mark>Contiene la información referente a la autenticación</mark> 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0163-08.png)


|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devueltopor el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente<br>representado|S|long|11|



```
162
```

**_Aclaraciones y Definiciones_** 

Anexo 

## **_3.3 Aclaraciones y Definiciones_** 

- (1) No se especifica la longitud del atributo token y del atributo sign porque es variable y depende de la respuesta del WSAA. 

- (2) Formato para el tipo de dato _date_ es: AAAA-MM-DD, sin uso horario. 

- (3) El separador de decimales es el punto “ **.** ” 

- (4) El método de redondeo a utilizar es Round Half Even. 

- (5) Error Absoluto y Error Relativo 


![](images/WSTABACO__Manual_Desarrollador_WSTABACO_v1_0.pdf-0164-08.png)


Error Absoluto eabs: Es la diferencia entre el valor medido (calculado) y el valor real Error Relativo erel : Es el cociente entre el valor error absoluto y el valor real. 

En ambos casos se tomará el valor absoluto, es decir el signo resultante de la operación no se considerará. 

```
164
```

**_Abreviaturas_** 

## **_3.4 Abreviaturas_** 

- (1) CATA: Código de Autorización Tabaco Acondicionado. 

- (2) CATHE: Código de Autorización Tabaco en Hebras. 

- (3) WSDL: Web Services Description Language. 

- (4) WS: Web Services. 

- (5) WSTABACO: Web Service de Tabaco. 

```
165
```

