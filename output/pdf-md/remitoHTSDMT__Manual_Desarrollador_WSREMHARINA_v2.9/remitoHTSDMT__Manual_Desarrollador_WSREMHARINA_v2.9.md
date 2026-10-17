---
source_pdf: remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf
pages: 145
---

> **Fuente original:** [remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf](../../assets/pdf/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.

# **REMITO ELECTRONICO HARINERO** 

**WEB SERVICE RemHarinaService** 

**Remito de harinas de trigo y los subproductos derivados de la molienda de trigo** 

## **Manual para el Desarrollador** 

**Versión 2.9** 

**25/09/2024** 

#### **Contenido** 

|Tabla de cambios ........................................................................................................................................ 5<br>|
|---|
|1 Introducción_.............................................................................................................................................. 6_|
|1.1 Objetivo ............................................................................................................................................. 6|
|1.1.1 Funcionalidad ........................................................................................................................... 6|
|1.2 Estructura general del mensaje de Respuesta (response) .............................................................. 7|
|1.3 Tratamiento de errores ..................................................................................................................... 8<br>|
|1.3.1 Tratamiento de errores excepcionales ..................................................................................... 8<br>|
|1.3.2 Tratamiento de errores en el WS por validaciones de formato ............................................... 8|
|1.3.3 Tratamiento de errores por validaciones del negocio. ............................................................. 9|
|1.3.4 Tratamiento de observaciones validaciones del negocio. ..................................................... 11|
|1.4 Tratamiento de eventos .................................................................................................................. 12|
|1.5 Operatoria ....................................................................................................................................... 13|
|1.5.1 Diagrama de estados y operaciones ..................................................................................... 14|
|<br>1.6 Manejo transaccional ...................................................................................................................... 15|
|2 Web Service de Negocio ........................................................................................................................ 16|
|2.1 Direcciones URL ............................................................................................................................. 16|
|2.2 Sitio de consulta y canal de atención ............................................................................................. 16|
|<br>2.3 Validaciones sobre la Entidad informante ...................................................................................... 16|
|2.4 Autenticación ................................................................................................................................... 16|
|2.5 Operaciones .................................................................................................................................... 18|
|<br>2.5.1 Operaciones a realizar según la RG de aplicación. ............................................................... 18|
|2.5.2 Validaciones excluyentes ....................................................................................................... 18|
|2.5.3 Generar Remito ...................................................................................................................... 19|
|2.5.3.1 Mensaje de Solicitud ...................................................................................................... 19|
|2.5.3.2 Mensaje de Respuesta .................................................................................................. 22|
|2.5.3.3 Ejemplos Generar Remito ............................................................................................. 23|
|2.5.3.3.1 Envio Común .............................................................................................................. 23|
|2.5.3.3.2 Respuesta de envío común ........................................................................................ 24|
|2.5.3.4 Validaciones excluyentes .............................................................................................. 25|
|2.5.4 Autorizar Remito .................................................................................................................... 27|
|2.5.4.1 Mensaje de Solicitud ...................................................................................................... 27|
|2.5.4.2 Mensaje de Respuesta .................................................................................................. 28|
|<br>2.5.4.3.1 Ejemplo Autorizar Remito ........................................................................................... 29|
|2.5.4.3.2 Respuesta ................................................................................................................... 29|
|2.5.4.4 Validaciones excluyentes .............................................................................................. 30|
|<br>2.5.5 Anular Remito ........................................................................................................................ 30|
|2.5.5.3 Mensaje de Solicitud ...................................................................................................... 30|
|2.5.5.4 Mensaje de Respuesta .................................................................................................. 31|
|2.5.5.4.1 Ejemplo anular Remito ............................................................................................... 32|
|2.5.5.4.2 Respuesta ................................................................................................................... 33|
|2.5.5.5 Validaciones excluyentes .............................................................................................. 33|
|<br>2.5.6 Emitir Remito .......................................................................................................................... 34|
|2.5.6.3 Mensaje de Solicitud ...................................................................................................... 34|
|<br>2.5.6.4 Mensaje de Respuesta .................................................................................................. 36|
|<br>2.5.6.4.1 Ejemplo emitir Remito ................................................................................................. 36|
|<br>2.5.6.4.2 Respuesta ................................................................................................................... 37|
|2.5.6.5 Validaciones excluyentes .............................................................................................. 37|
|<br>2.5.7 Registrar Recepción............................................................................................................... 39|
|<br>2.5.7.3 Mensaje de Solicitud ...................................................................................................... 39|
|<br>2.5.7.4 Mensaje de Respuesta .................................................................................................. 41|
|2.5.7.4.1 Ejemplo Registrar Recepción ..................................................................................... 42|
|<br>2.5.7.4.2 Respuesta ................................................................................................................... 42|
|<br>2.5.7.5 Validaciones excluyentes .............................................................................................. 43|



|2.5.8 Modificar Viaje ........................................................................................................................ 44<br>|
|---|
|2.5.8.3 Mensaje de Solicitud ...................................................................................................... 44<br>2.5.8.4 Mensaje de Respuesta .................................................................................................. 46|
|2.5.8.4.1 Ejemplo modificar viaje ............................................................................................... 47|
|<br>2.5.8.4.2 Respuesta ................................................................................................................... 47|
|2.5.8.5 Validaciones excluyentes .............................................................................................. 48|
|2.5.9 Informar Contingencia ............................................................................................................ 48<br>|
|2.5.9.3 Mensaje de Solicitud ...................................................................................................... 48<br>|
|2.5.9.4 Mensaje de Respuesta .................................................................................................. 49|
|2.5.9.4.1 Ejemplo informar contingencia ................................................................................... 51<br>|
|2.5.9.4.2 Respuesta ................................................................................................................... 51<br>|
|2.5.9.5 Validaciones excluyentes .............................................................................................. 51|
|2.5.10 Registrar Reingreso ............................................................................................................. 52|
|2.5.10.3 Mensaje de Solicitud .................................................................................................... 52|
|2.5.10.4 Mensaje de Respuesta ................................................................................................ 53|
|2.5.10.4.1 Ejemplo registrar reingreso ....................................................................................... 54<br>|
|2.5.10.4.2 Respuesta ................................................................................................................. 54<br>|
|2.5.10.5 Validaciones excluyentes ............................................................................................ 55<br>|
|2.5.11 Consultar Último Remito Emitido ......................................................................................... 56|
|2.5.11.3 Mensaje de Solicitud .................................................................................................... 56|
|2.5.11.4 Mensaje de Respuesta ................................................................................................ 57|
|2.5.11.4.1 Ejemplo consultar último remito emitido ................................................................... 57|
|2.5.11.4.2 Respuesta ................................................................................................................. 57|
|2.5.11.5 Validaciones excluyentes ............................................................................................ 58|
|2.5.12 Consultar Remito ................................................................................................................. 59|
|2.5.12.3 Mensaje de Solicitud .................................................................................................... 59|
|2.5.12.4 Mensaje de Respuesta ................................................................................................ 60<br>|
|2.5.12.5 Ejemplo consultar remito ............................................................................................. 61|
|<br>2.5.12.5.1 Respuesta ................................................................................................................. 61|
|2.5.12.6 Validaciones excluyentes ............................................................................................ 63<br>|
|2.5.13 Consultar Estados de un Remito ......................................................................................... 63|
|2.5.13.3 Mensaje de Solicitud .................................................................................................... 63<br>|
|2.5.13.4 Mensaje de Respuesta ................................................................................................ 64|
|<br>2.5.13.5 Ejemplo consultar estado de un remito ....................................................................... 65|
|2.5.13.5.1 Respuesta ................................................................................................................. 65<br>|
|2.5.13.6 Validaciones excluyentes ............................................................................................ 66|
|<br>2.5.14 Consultar Remitos Emisor ................................................................................................... 66|
|2.5.14.3 Mensaje de Solicitud .................................................................................................... 66<br>|
|2.5.14.4 Mensaje de Respuesta ................................................................................................ 68|
|<br>2.5.14.4.1 Ejemplo consultar remitos emisor ............................................................................. 69|
|2.5.14.4.2 Respuesta ................................................................................................................. 69|
|2.5.14.5 Validaciones excluyentes ............................................................................................ 70|
|2.5.15 Consultar Remitos Autorizador ............................................................................................ 71|
|2.5.15.3 Mensaje de Solicitud .................................................................................................... 71|
|2.5.15.4 Mensaje de Respuesta ................................................................................................ 73|
|2.5.15.4.1 Ejemplo consultar remitos autorizador ..................................................................... 73|
|2.5.15.4.2 Respuesta ................................................................................................................. 74|
|2.5.15.5 excluyentes .................................................................................................................. 75|
|2.5.16 Consultar Remitos Receptor ................................................................................................ 75|
|2.5.16.3 Mensaje de Solicitud .................................................................................................... 76|
|<br>2.5.16.4 Mensaje de Respuesta ................................................................................................ 77|
|<br>2.5.16.4.1 Ejemplo consultar remitos receptor .......................................................................... 77|
|<br>2.5.16.4.2 Respuesta ................................................................................................................. 78|
|<br>2.5.16.5 Validaciones excluyentes ............................................................................................ 78|
|<br>2.5.17 Consultar Códigos Domicilio ................................................................................................ 79|
|2.5.17.3 Mensaje de Solicitud .................................................................................................... 79|
|<br>2.5.17.4 Mensaje de Respuesta ................................................................................................ 79|
|2.5.17.5 Ejemplo ........................................................................................................................ 80<br>2.5.17.5.1 Respuesta ................................................................................................................. 80|
|<br>2.5.17.6 Validaciones excluyentes ............................................................................................ 81|



|2.5.18 Consultar Puntos de Emisión ............................................................................................... 81<br>|
|---|
|2.5.18.3 Mensaje de Solicitud .................................................................................................... 81<br>2.5.18.4 Mensaje de Respuesta ................................................................................................ 82|
|2.5.18.4.1 Ejemplo consultar puntos emisión ............................................................................ 83|
|<br>2.5.18.4.2 Respuesta ................................................................................................................. 83|
|2.5.18.5 Validaciones excluyentes ............................................................................................ 83<br>|
|2.5.19 Consultar Tipos de Comprobante ........................................................................................ 84|
|<br>2.5.19.3 Mensaje de Solicitud .................................................................................................... 84|
|1.1.1.1 Mensaje de Respuesta .................................................................................................. 84<br>|
|2.5.19.3.1 Ejemplo ..................................................................................................................... 85<br>2.5.19.3.2 Respuesta ................................................................................................................. 85|
|2.5.20 Consultar Tipos de Estado ................................................................................................... 86<br>|
|2.5.20.3 Mensaje de Solicitud .................................................................................................... 86<br>|
|1.1.1.2 Mensaje de Respuesta .................................................................................................. 86|
|2.5.20.3.1 Ejemplo consultar tipos estados ............................................................................... 87<br>|
|2.5.20.3.2 Respuesta ................................................................................................................. 87|
|<br>2.5.21 Consultar Tipos de Contingencia ......................................................................................... 89|
|2.5.21.3 Mensaje de Solicitud .................................................................................................... 89|
|1.1.1.3 Mensaje de Respuesta .................................................................................................. 90<br>|
|2.5.21.3.1 Ejemplo consultar tipos contengencia ...................................................................... 90|
|2.5.21.3.2 Respuesta ................................................................................................................. 91<br>|
|2.5.22 Consultar Tipos de Mercadería ............................................................................................ 92|
|2.5.22.3 Mensaje de Solicitud .................................................................................................... 92|
|1.1.1.4 Mensaje de Respuesta .................................................................................................. 92<br>|
|2.5.22.3.1 Ejemplo consultar tipos de mercadería .................................................................... 93|
|<br>2.5.22.3.2 Respuesta ................................................................................................................. 93|
|2.5.23 Consultar Tipos de Unidades de Venta ............................................................................... 95|
|<br>2.5.23.3 Mensaje de Solicitud .................................................................................................... 95|
|1.1.1.5 Mensaje de Respuesta .................................................................................................. 95|
|2.5.23.3.1 Ejemplo consultar unidades venta ............................................................................ 96<br>|
|2.5.23.3.2 Respuesta ................................................................................................................. 96|
|2.5.24 Consultar Tipos de Unidades de Embalaje ......................................................................... 97|
|2.5.24.3 Mensaje de Solicitud .................................................................................................... 97|
|<br>1.1.1.6 Mensaje de Respuesta .................................................................................................. 97|
|2.5.24.3.1 Ejemplo consultar tipos de unidades de embalaje ................................................... 98|
|2.5.24.3.2 Respuesta ................................................................................................................. 98<br>|
|2.5.25 Registrar Redestino ........................................................................................................... 100|
|2.5.25.3 Mensaje de Solicitud .................................................................................................. 100<br>|
|2.5.25.4 Mensaje de Respuesta .............................................................................................. 101|
|<br>2.5.25.4.1 Ejemplo Registrar Redestino .................................................................................. 102|
|2.5.25.4.2 Respuesta ............................................................................................................... 103|
|2.5.25.5 Validaciones excluyentes .......................................................................................... 104|
|2.5.26 Consultar Países ................................................................................................................ 105|
|2.5.26.3 Mensaje de Solicitud .................................................................................................. 105|
|2.5.26.4 Mensaje de Respuesta .............................................................................................. 105|
|2.5.26.4.1 Ejemplo Consultar Países ...................................................................................... 106|
|2.5.26.4.2 Respuesta ............................................................................................................... 107<br>|
|2.5.27 Consultar Provincias .......................................................................................................... 108|
|2.5.27.3 Mensaje de Solicitud .................................................................................................. 108|
|2.5.27.4 Mensaje de Respuesta .............................................................................................. 108|
|<br>2.5.27.4.1 Ejemplo Consultar Provincias ................................................................................. 109|
|<br>2.5.27.4.2 Respuesta ............................................................................................................... 109|
|<br>2.5.28 Consultar Aduana .............................................................................................................. 111|
|2.5.28.3 Mensaje de Solicitud .................................................................................................. 111|
|<br>2.5.28.4 Mensaje de Respuesta .............................................................................................. 111|
|<br>2.5.28.4.1 Ejemplo Consultar Aduanas ................................................................................... 112|
|<br>2.5.28.4.2 Respuesta ............................................................................................................... 112|
|2.5.29 Consultar Receptores Válidos ........................................................................................... 113<br>|
|2.5.29.3 Mensaje de Solicitud .................................................................................................. 113|
|<br>2.5.29.4 Mensaje de Respuesta .............................................................................................. 114|



|2.5.29.5 Ejemplo Consultar Receptores Válidos ..................................................................... 115|
|---|
|2.5.29.6 Respuesta .................................................................................................................. 115|
|2.5.30 dummy ............................................................................................................................... 117|
|2.5.30.3 Mensaje de Solicitud .................................................................................................. 117|
|2.5.30.4 Mensaje de Respuesta .............................................................................................. 117|
|3 Definición de tipos de datos ................................................................................................................. 119|
|3.5 Simple Types ................................................................................................................................ 119|
|3.6 Complex Type ............................................................................................................................... 120|
|3.7 Aclaraciones y Definiciones .......................................................................................................... 137|
|4 ANEXO 1: TABLAS .............................................................................................................................. 138|
|Tabla de tipo de Mercadería bajo control ..................................................................................... 138|
|Tabla de tipo de embalaje ............................................................................................................. 138|
|Tabla de Unidad de Venta ............................................................................................................ 139|
|Tabla de Causales de Contingencias ........................................................................................... 139|
|Tabla de Actividades - Remitentes ............................................................................................... 139|
|Tabla de Actividad válida para Empresa transportista ................................................................. 139|
|Tabla de período de validez según distancia................................................................................ 140|



### **Tabla de cambios** 

|**Versión **|**Fecha**|**Descripción de la Modificación **|
|---|---|---|
|1.0-BETA.1|21/09/2018|Versión Inicial|
|1.0-BETA.2|15/02/2019|-Se amplían para mayor detalle los Tipos de Movimiento de un<br>remito, pudiendo indicar si el remito es de ENVIO, CANJE, RETIRO o<br>REDESTINO (TipoMovimientoSimpleType)<br>-Se incorpora un método para declarar el reingreso de la<br>mercadería por el emisor (registrarReingreso)<br>-En el detalle de un remito se devuelve la cantidad de kg<br>redestinados y reingresados en un ítem. (MercaderiaType)<br>-Se<br>renombra<br>el<br>tipo<br>_ArrayRecepcionMercaderiaType_<br>por<br>_ArrayMercaderiaKgType_<br>-Se codifican los errores emitidos por las validaciones del sistema|
|2.1|01/10/2019|Se modifican los circuitos por adecuaciones solicitadas por el sector, se<br>agregan los anexos con información para enviar en los métodos<br>Se agregaImporte COT|
|2.2|03/12/2019|Arreglo en método de recepción de mercadería|
|2.3|12/12/2019|Arreglo en descripción de recepción de mercadería|
|2.4|15/05/2020|Se agrega el campo descripción, tanto en el alta, como en la consulta<br>deremito.|
|2.5|09/03/2022|Se incluye parámetro opcional “esMercaderiaEnConsignacion” en el<br>método GenerarRemito. Por tal motivo, también es necesario modificar<br>el RemitoBaseType.<br>Se agrega una validación que controla que no se puedan reigresar<br>remitos del tipo Retiro.<br>Se quita el tipo de moviento Canje (CAN)|
|2.6|29/04/2022|Se agrega nuevo método consultarReceptoresValidos|
|2.7|28/07/2022|Se agrega tipo de movimiento REPARTO, dicho movimiento no debe<br>informar datos del receptor, por lo tanto el receptor ya no es un dato<br>obligatorio.<br>Se agrega tipo de emisor Mayorista|
|2.8|16/08/2022|Losremitoreparto puedenser reingresados.|
|2.9|25/09/2024|Se agregan validaciones de actividades según el tipo de emisor|



### **1 Introducción** 

#### **1.1 Objetivo** 

Brindar la información necesaria para desarrollar un cliente del Web Service para Remitos Harineros. 

##### **1.1.1 Funcionalidad** 

Comprende desde la definición del WSDL hasta las validaciones de negocio que realizará cada servicio. 

El presente WS permite llevar a cabo las siguientes operaciones: 

- Generar un Remito 

- Autorizar/Rechazar un Remito por el Titular o el Depositario de la Mercadería 

- Anular un Remito no emitido 

- Emitir un Remito 

- Registrar la Recepción de la Mercadería (Aceptar/Aceptar Parcialmente/Rechazar) 

- Modificar el Viaje (dentro de las 24hs de emitido) 

- Informar una Contingencia 

- Registrar Reingreso 

- Consultar: 

   - Último Remito Emitido 

   - Remito 

   - Estados de un Remito 

   - Remitos como Emisor 

   - Remitos como Autorizante (Titular o Depositario) 

   - Remitos como Receptor 

   - Códigos de domicilio 

   - Puntos de emisión 

   - Tipos de comprobante 

   - Tipos de estado 

   - Tipos de contingencia 

   - Tipos de mercadería 

   - Tipos de unidades de venta 

   - Tipos de embalaje 

- Registrar Redestino 

- Dummy 

Este documento debe complementarse con el documento relativo al SERVICIO DE AUTENTICACION DE CONTRIBUYENTES DE AFIP y Resoluciones Generales que norman los proyectos pertinentes. 

#### **_1.2 Estructura general del mensaje de Respuesta (response)_** 

Los mensajes de respuesta que se transmiten tienen implementado el subelemento opcional <Header>, que se contempla en la estructura SOAP. En este webservice se utiliza para brindar información contextual relacionada con el proceso del mensaje. El procesamiento de dicha información no es obligatoria en los respectivos clientes, pero contribuye con información contextual de procesamiento que es de utilidad ante posibles eventualidades. 

###### <u>Ejemplo de mensaje de respuesta en el ambiente de Testing</u> 

<?xml version='1.0' encoding='UTF-8'?> <S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> 

**<S:Header>** 

**<info xmlns="https://ar.gob.afip.** <u>wsremharina/RemHarinaService</u> **<u>/"></u> <ambiente>Testing - vii</ambiente> <fecha>2018-06-22T17:49:06.970-03:00</fecha> </info> </S:Header>** </S:Body> 

. . . </S:Body> </S:Envelope> 

<u>Ejemplo de mensaje de respuesta en el ambiente de Producción</u> 

<?xml version='1.0' encoding='UTF-8'?> <S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> 

**<S:Header>** 

**<info xmlns=""https://ar.gob.afip.** <u>wsremharina/RemHarinaService</u> **<u>/"></u> <ambiente>Producción - bus</ambiente> <fecha>2018-06-22T17:49:06.970-03:00</fecha> </info> </S:Header>** </S:Body> . . . </S:Body> </S:Envelope> 

#### **_1.3 Tratamiento de errores_** 

En este WS existen tres tipos de errores que hacen que se genere un rechazo a los requerimientos del cliente, los mismos son: Errores Excepcionales, Errores de Formato y Errores de Negocio. 

##### **1.3.1 Tratamiento de errores excepcionales** 

Los errores excepcionales serán del tipo descriptivo y tendrán el siguiente tratamiento: 

<S:Envelope xmlns:S= "http://schemas.xmlsoap.org/soap/envelope/"> 

<S:Body> 

<ns2:Fault xmlns:ns2="http://schemas.xmlsoap.org/soap/envelope/" 

xmlns:ns3="http://www.w3.org/2003/05/soap-envelope"> <faultcode>ns3: Receiver</faultcode> <faultstring>[wscommon_007] La firma no corresponde al token enviado.</faultstring> </ns2:Fault> </S:Body> </S:Envelope> 

donde: 

**<mark><faultstring></mark>** <mark>es del tipo string</mark> 

Describe al error que se generó al procesar la solicitud. 

Los errores excepcionales incluyen también errores de estructura (ej: tags sin cerrar, con nombres incorrectos o en orden incorrecto) y de tipos de datos. 

##### **1.3.2 Tratamiento de errores en el WS por validaciones de formato** 

El tratamiento de errores originados por validaciones de formato (definido en los diferentes tipos de datos), para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHa rinaService/"> <soapenv:Header/> <soapenv:Body> ….. <arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> 

</arrayErroresFormato> ….. </soapenv:Envelope> 

Donde: 

**<mark><arrayErroresFormato></mark>** <mark>es del tipo ArrayCodigosDescripcionesStringType que es un array de</mark> **<mark><codigoDescripcionString></mark>** 

|**<co**|**digoDescripcionString> **|
|---|---|
|**Campo**|**Descripción**|
|Código|Código de error|
|descripción|Descripción del error|



Cabe aclarar que, de no superar alguna de las validaciones de formato, el WS devolverá el arrayErroresFormato y no continuará con las validaciones de negocio, por lo cual no existirá el elemento arrayErrores.  Son excluyentes. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHa rinaService/"> <soapenv:Header/> <soapenv:Body> … <arrayErroresFormato> <codigoDescripcionString> <codigo> **cvc-datatypevalid.1.2.1** </codigo> <descripcion> **'?' no es un valor válido para un tipo de dato entero.** </descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo> **cvc-type.3.1.3** </codigo> <descripcion> **El valor '?' en el elemento ' cuitTitularMercaderia' no es válido.** </descripcion> </codigoDescripcionString> ... <arrayErroresFormato> … </soapenv:Envelope> 

##### **1.3.3 Tratamiento de errores por validaciones del negocio.** 

El tratamiento de errores originados por validaciones del negocio, para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soa p/envelope/" xmlns:ser=“ http://ar.gob.afip.wsremharina/RemHarinaService /”> 

<soapenv:Header/> 

<soapenv:Body> 

… <resultado> **string** </resultado> 

<errores> 

<codigoDescripcion> 

<codigo> **short** <codigo> <descripcion> **string** </descripcion> </codigoDescripcion> 

</errores> 

… </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><errores></mark>** <mark>es del tipo ArrayCodigosDescripcionesType  que es un array de</mark> **<mark><codigoDescripcion></mark>** 

|**<co**<br>**Campo**|**digoDescripcion>**<br>**Descripción**|
|---|---|
|codigo|Código de error|
|descripcion|Descripción del error|



##### **1.3.4 Tratamiento de observaciones validaciones del negocio.** 

Las observaciones tendrán lugar cuando alguna validación del negocio no sea superada y esta no implique el rechazo de la operación, es decir la misma será aprobada con observaciones. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soa p/envelope/" xmlns:ser=“ http://ar.gob.afip.wsremharina/RemHarinaService /”> <soapenv:Header/> <soapenv:Body> … <observaciones> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </observaciones> … </soapenv:Body> </soapenv:Envelope> 

donde: 

**<mark><observaciones</mark>** <mark>> es del tipo ArrayCodigosDescripcionesType  que es un array de</mark> **<mark><codigoDescripcion></mark>** 

###### **<codigoDescripcion>** 

|**Campo**|**Descripción**|
|---|---|
|codigo|Código de observación|
|descripcion|Descripción de la observación|



**_Tratamiento de eventosOperatoriaOperatoriaOperatoriaTratamiento de eventosOperatoriaOperatoriaManejo transaccional_** 

#### **_1.4 Tratamiento de eventos_** 

Los eventos programados se informarán en respuesta a los diferentes métodos disponibles en el presente WS y tendrán el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“ http://ar.gob.afip.wsremharina/RemHarinaService/”> <soapenv:Header/> <soapenv:Body> … <evento> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </evento> … </soapenv:Body> </soapenv:Envelope> 

donde: 

**<mark><eventos</mark>** <mark>> es del tipo CodigoDescripcionType</mark> 

|**Campo**|**Descripción**<br>|
|---|---|
|codigo|Código de evento. Único para<br>un evento dado.|
|descripcion|Detalle del mensaje que se<br>transmite|



**_OperatoriaOperatoriaOperatoriaOperatoriaTratamiento de eventosOperatoriaOperatoriaManejo transaccional_** 

#### **_1.5 Operatoria_** 

El Web Service para Remitos Electrónicos Harineros permite administrar los comprobantes para el traslado de harinas y subproductos derivados. 

Para poder generar remitos electrónicos se deberán declarar previamente los puntos de emisión correspondientes, a través del servicio denominado “Administración de Puntos de Venta y Domicilios”, en la opción “ABM Puntos de Venta/Emisión”. Los nuevos puntos de emisión se deberán dar de alta para el sistema “Remito Electrónico Web Services” y elegir un domicilio de entre los domicilios comerciales declarados en el “Sistema Registral”. 

Los depósitos a utilizar en la operatoria serán aquellos domicilios que se encuentren previamente declarados en el Sistema Registral como domicilio de tipo comercial. 

Los perfiles que intervienen en el Remito Electrónico de Harinas son: 

Emisor: Es quien confecciona y emite un remito. Es propietario (Titular) de la mercadería que se va a remitir (desde un depósito propio o de un tercero); ó bien es quien posee en un depósito propio la mercadería de un tercero que se va a trasladar. 

- Titular: Es el propietario de la mercadería que se va a transportar. Puede ser que el emisor del remito sea también el titular de la mercadería. Solamente cuando el emisor no sea el titular, este último debe acceder al sistema para autorizar el remito que se va a emitir. 

- Depositario: Es quien posee en depósito la mercadería que se va a remitir, pero no confecciona el remito, solamente autoriza el remito que un Emisor Titular confeccionó. Este rol va a existir cuando el Emisor Titular de la mercadería va a remitirla desde el depósito de un tercero (que es el Depositario). 

- Receptor: Es el destinatario de la mercadería. Una vez emitido el remito, debe Registrar la recepción de la mercadería indicando la Aceptación Total, Parcial o el Rechazo de la mercadería del remito recibido. 

**_OperatoriaOperatoriaOperatoriaOperatoriaOperatoriaOperatoriaOperatoriaMa nejo transaccional_** 

##### **1.5.1 Diagrama de estados y operaciones** 

El siguiente diagrama grafica la operatoria definida. Se presentan los estados y las operaciones principales que realizan los distintos perfiles: 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0014-03.png)


**_Manejo transaccionalManejo transaccionalManejo transaccionalManejo transaccionalManejo transaccionalManejo transaccionalManejo transaccionalManejo transaccional_** 

#### **_1.6 Manejo transaccional_** 

Si no se obtiene respuesta luego de la invocación de un método, puede haber ocurrido un error de comunicación (corte de conexión, timeout, etc.) De ser así puede ocurrir que el request no llegue a los servidores de AFIP o que llegue y se emita una respuesta pero la misma no llegue al cliente. 

Si se invoca a un método para solicitar la Generación de un Remito y no se obtiene respuesta, puede volver a enviar el mismo remito con el mismo <idReqCliente> o puede utilizar los métodos de consulta de Remito para verificar si se ha Generado/Emitido. Si se invocan otros métodos que implican cambios de datos en el remito y no se obtiene respuesta, deberá utilizarse los métodos de consultas previstos. 

**_Mensajes de Solicitud y Respuesta_** 

### **2 Web Service de Negocio** 

#### **2.1 Direcciones URL** 

Este servicio se llama en Testing desde: <u>https://fwshomo.afip.gov.ar/wsremharina/RemHarinaService</u> 

_Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web._ 

Para visualizar el WSDL en Testing: <u>https://fwshomo.afip.gov.ar/wsremharina/RemHarinaService?wsdl</u> 

Este servicio se llama en Producción desde: <u>https://serviciosjava.afip.gob.ar/wsremharina/RemHarinaService</u> 

_Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web._ 

Para visualizar el WSDL en Producción: <u>https://serviciosjava.afip.gob.ar/wsremharina/RemHarinaService?wsdl</u> 

#### **2.2 Sitio de consulta y canal de atención** 

Para consultas acerca de la arquitectura de Web Services, autenticación y autorización dirigirse a <u>http://www.afip.gob.ar/ws/.</u> 

Las consultas sobre aspectos técnicos del WS deberán ser remitidas a la cuenta sri@afip.gob.ar. Para su mejor tratamiento, se solicita detallar en el asunto la denominación del WS y ambiente de que se trate (Producción y Homologación), como así también adjuntar _request_ y _response_ . 

Para consultas propias del negocio o normativas, contactarse mediante el sitio <u>http://www.afip.gob.ar/consultas</u> 

#### **_2.3_ Validaciones sobre la Entidad informante** 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
||100|Debe encontrarse en el Sistema<br>Registral|Rechaza|
|CUIT|101|Debe encontrarse activa y sin<br>limitaciones en el Sistema Registral|Rechaza|
||102|No debe registrar inconvenientes<br>con su domicilio fiscal|Rechaza|



#### **2.4 Autenticación** 

Para utilizar cualquiera de los métodos disponibles en el presente WS se deberá remitir la información obtenida del WS de Autenticación y Autorización (WSAA) resultante del proceso de autenticación, mediante el siguiente esquema: 

**_Mensajes de Solicitud y Respuesta_** 

`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser=“ http://ar.gob.afip.wsremharina/RemHarinaService/”> <soapenv:Header/> <soapenv:Body> <...Request> <authRequest> <token>` **string** `</token> <sign>` **string** `</sign> <cuitRepresentada>` **long** `</cuitRepresentada> </authRequest> . . . . </...Request> </soapenv:Body> </soapenv:Envelope>` 

Donde: 

**<mark><authRequest</mark>** <mark>> es del tipo</mark> **<mark>AuthRequestType.</mark>** <mark>Contiene la información referente a la autenticación</mark> 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT de la Contribuyente<br>representada o emisora|S|long|11|



Se validará en todos los casos que la CUIT solicitante se encuentre entre sus representados. El Token y el Sign remitidos deberán ser válidos y no estar vencidos. 

De no superarse algunas de las situaciones descriptas anteriormente retornará un error del <u>tipo excepcional.</u> 

Recordar que para poder consumir el WSAA es necesario obtener un certificado digital desde clave fiscal, y asociarlo al ws “Web Service de Remito Harinero”. 

Al momento de solicitar un Ticket de Acceso por medio del WSAA tener en cuenta que debe enviar el tag service con el valor "wsremharina". 

Para más información deberá redirigirse a los manuales www.afip.gob.ar/ws. 

**_Mensajes de Solicitud y Respuesta_** 

#### **_2.5 Operaciones_** 

##### **2.5.1 Operaciones a realizar según la RG de aplicación.** 

Se aplican los siguientes métodos: 

- Generar un Remito 

- Autorizar/Rechazar un Remito por el Titular o el Depositario de la Mercadería 

- Anular un Remito 

- Emitir un Remito 

- Registrar la Recepción de la Mercadería 

- Modificar los datos del Viaje 

- Informar una Contingencia 

- Registrar Reingreso 

- Consultar último remito emitido 

- Consultar un Remito 

- Consultar Estados de un Remito 

- Consultar Remitos como Emisor 

- Consultar Remitos como Autorizador 

- Consultar Remitos como Receptor 

- Consultar Códigos de domicilio 

- Consultar Puntos de emisión 

- Consultar tipos de comprobante 

- Consultar tipos de estado 

- Consultar tipos de contingencia 

- Consultar tipos de mercadería 

- Consultar tipos de unidades de venta 

- Consultar tipos de embalaje 

- Dummy 

##### **2.5.2 Validaciones excluyentes** 

Se aplican validaciones comunes a todos los métodos pudiendo arrojar los siguientes errores: 

|**Campo / Grupo**|**Cod**<br>**error**|**Mensaje**|
|---|---|---|
|codRemito|3070|Operación nopermitida|
|-|1000|Debe informar este valor[campo obligatorio]|
|codRemito|120|Se encuentra otra transacción activa operando sobre los datos<br>informados|
|codRemito|160|Remito no encontrado o inválido[codRemito]|
|genérico|500|Error [ticketId]: si el problema persiste consulte con el administrador o<br>reintente más tarde|



Ante la recepción de una respuesta detallando error interno recibirá un código [ticketId], por favor, indíquelo al informar el error junto con su request a sri@afip.gob.ar. 

**_Mensajes de Solicitud y Respuesta_** 

##### **2.5.3 Generar Remito** 

Mediante este método se podrán informar los datos necesarios para la generación de un remito nuevo. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se genera el remito según los datos informados. Si el Emisor no es el Titular de la Mercadería el remito quedará Pendiente de Autorizar por el Titular. Si el Emisor es el Titular y la mercadería se remite desde un depósito de un tercero el remito quedará Pendiente de Autorizar por el Depositario. Si el Emisor es Titular de la Mercadería y se remite desde un depósito propio el remito será Emitido. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la generación. 

###### **2.5.3.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0019-08.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0019-09.png)


Donde: 

**_Mensajes de Solicitud y Respuesta_** 

**<mark><generarRemitoRequest></mark>** <mark>es del tipo</mark> **<mark><GenerarRemitoRequestType>.</mark>** <mark>Contiene la información de autenticación y datos para la generación del Remito</mark> **<mark>.</mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referida a la<br>autenticación|S|AuthRequestType|
|IdReqCliente|Identificador que utiliza el cliente para<br>identificar de manera única el remito, el<br>mismo debe ser único por Punto de<br>Emisión. Su principal uso es evitar la<br>generación repetida ante un envío por<br>error del mismo comprobante.|S|IdReqClienteSimpleType|
|remito|Contiene los datos necesarios para<br>iniciar la generación del Remito|S|RemitoBaseType|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <idReqCliente>?</idReqCliente> <remito> <tipoMovimiento>?</tipoMovimiento> <!--Optional:--> <tipoCmp>?</tipoCmp> <!--Optional:--> <esEntregaMostrador>?</esEntregaMostrador> <!--Optional:--> <esMercaderiaEnConsignacion>?</esMercaderiaEnConsignacion> <tipoEmisor>?</tipoEmisor> <!--Optional:--> <rucaEstEmisor>?</rucaEstEmisor> <puntoEmision>?</puntoEmision> <cuitTitular>?</cuitTitular> <depositario> <tipoDepositario>?</tipoDepositario> <!--Optional:--> <cuitDepositario>?</cuitDepositario> <!--Optional:--> <rucaEstDepositario>?</rucaEstDepositario> <!--Optional:--> <tipoDomOrigen>?</tipoDomOrigen> <!--Optional:--> <codDomOrigen>?</codDomOrigen> </depositario> <!--Optional:--> <receptor> <cuitPaisReceptor>?</cuitPaisReceptor> <!--You have a CHOICE of the next 3 items at this level--> <receptorNacional> <cuitReceptor>?</cuitReceptor> <tipoDomReceptor>?</tipoDomReceptor> <codDomReceptor>?</codDomReceptor> 

**_Mensajes de Solicitud y Respuesta_** 

</receptorNacional> <receptorNacionalNoCateg> <documento>?</documento> <razonSocial>?</razonSocial> <domDestinoCalle>?</domDestinoCalle> <domDestinoNumero>?</domDestinoNumero> <domDestinoCp>?</domDestinoCp> <domDestinoLoc>?</domDestinoLoc> <domDestinoIdPcia>?</domDestinoIdPcia> </receptorNacionalNoCateg> <receptorExtranjero> <denominacionReceptor>?</denominacionReceptor> <domicilioReceptor>?</domicilioReceptor> <cuitDespachante>?</cuitDespachante> <codigoAduana>?</codigoAduana> </receptorExtranjero> </receptor> <!--Optional:--> <viaje> <transportista> <codPaisTransportista>?</codPaisTransportista> <!--You have a CHOICE of the next 2 items at this level--> <transporteNacional> <!--Optional:--> <cuitTransportista>?</cuitTransportista> <!--Optional:--> <cuitConductor>?</cuitConductor> </transporteNacional> <transporteExtranjero> <!--Optional:--> <denomTransportista>?</denomTransportista> <!--Optional:--> <cedulaConductor>?</cedulaConductor> <!--Optional:--> <nombreConductor>?</nombreConductor> <!--Optional:--> <apellidoConductor>?</apellidoConductor> </transporteExtranjero> </transportista> <fechaInicioViaje>?</fechaInicioViaje> <distanciaKm>?</distanciaKm> <vehiculo> <!--You have a CHOICE of the next 2 items at this level--> <ferroviario> <arrayIdLocomotora> <!--1 or more repetitions:--> <identificador>?</identificador> </arrayIdLocomotora> <arrayIdVagon> <!--1 or more repetitions:--> <identificador>?</identificador> </arrayIdVagon> </ferroviario> <automotor> <dominioVehiculo>?</dominioVehiculo> <!--Optional:--> <arrayDominioAcoplado> <!--1 or more repetitions:--> <identificador>?</identificador> </arrayDominioAcoplado> 

**_Mensajes de Solicitud y Respuesta_** 

|</automotor><br></vehiculo><br>|
|---|
|</viaje>|
|<arrayMercaderia><br>|
|<!--1 or more repetitions:--><br><mercaderia><br>|
|<orden>?</orden>|
|<codTipo>?</codTipo><br><!--Optional:-->|
|<codComer>?</codComer><br><!--Optional:-->|
|<descComer>?</descComer><br><codTipoEmb>?</codTipoEmb>|
|<cantidadEmb>?</cantidadEmb><br><codTipoUnidad>?</codTipoUnidad><br><cantidadUnidad>?</cantidadUnidad><br><!--Optional:-->|
|<pesoNetoKg>?</pesoNetoKg><br><!--Optional:-->|
|<pesoNetoRecKg>?</pesoNetoRecKg><br><!--Optional:-->|
|<pesoNetoPerKg>?</pesoNetoPerKg><br><!--Optional:-->|
|<pesoNetoRedKg>?</pesoNetoRedKg><br><!--Optional:-->|
|<pesoNetoReiKg>?</pesoNetoReiKg><br></mercaderia>|
|</arrayMercaderia><br><!--Optional:-->|
|<codRemRedestinar>?</codRemRedestinar><br><!--Optional:-->|
|<reingresado>?</reingresado><br><!--Optional:-->|
|<importeCot>?</importeCot><br><!--Optional:-->|
|<observaciones>?</observaciones><br></remito>|
|</rem:generarRemitoRequest><br>|
|</soapenv:Body>|
|</soapenv:Envelope>|



###### **2.5.3.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0022-04.png)


Donde: 

**<mark><generarRemitoResponse></mark>** <mark>es del tipo</mark> **<mark><GenerarRemitoResponseType></mark>** <mark>que contiene el elemento generarRemitoReturn del tipo</mark> **<mark>RemitoReturnType</mark>** 

**_Mensajes de Solicitud y Respuesta_** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0023-01.png)


**<u><mark>Campo Descripción Oblig Tipo</mark></u>** <u><mark>generarRemitoReturn Resultado de la solicitud S RemitoReturnType</mark></u> 

###### **2.5.3.3 Ejemplos Generar Remito** 

###### 2.5.3.3.1 **Envio Común** 

**Remito de ENVÍO COMÚN, con Emisor que es Titular de la mercadería y realiza el traslado desde el domicilio del punto de emisión (No utiliza un Depositario)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> <idReqCliente>218467285362911</idReqCliente> <remito> <tipoMovimiento>ENV</tipoMovimiento> <tipoEmisor>I</tipoEmisor> <rucaEstEmisor>1031</rucaEstEmisor> <puntoEmision>1</puntoEmision> <cuitTitular>20287531894</cuitTitular> <depositario> <tipoDepositario>E</tipoDepositario> </depositario> <receptor> <cuitPaisReceptor>55000002002</cuitPaisReceptor> <receptorNacional> <cuitReceptor>20111111112</cuitReceptor> <tipoDomReceptor>1</tipoDomReceptor> <codDomReceptor>1</codDomReceptor> </receptorNacional> </receptor> <viaje> <transportista> <codPaisTransportista>200</codPaisTransportista> <transporteNacional> <cuitTransportista>20138835899</cuitTransportista> <cuitConductor>20111111112</cuitConductor> </transporteNacional> </transportista> <fechaInicioViaje>2020-05-29</fechaInicioViaje> <distanciaKm>200</distanciaKm> 

**_Mensajes de Solicitud y Respuesta_** 

<vehiculo> <automotor> <dominioVehiculo>asd123</dominioVehiculo> <arrayDominioAcoplado> <identificador>1</identificador> </arrayDominioAcoplado> </automotor> </vehiculo> </viaje> <arrayMercaderia> <mercaderia> <orden>1</orden> <codTipo>1</codTipo> <codComer>1</codComer> <descComer>desc</descComer> <codTipoEmb>1</codTipoEmb> <cantidadEmb>1</cantidadEmb> <codTipoUnidad>1</codTipoUnidad> <cantidadUnidad>1</cantidadUnidad> <pesoNetoKg>1</pesoNetoKg> </mercaderia> </arrayMercaderia> <importeCot>2550.25</importeCot> <observaciones>Observaciones del remito</observaciones> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

###### 2.5.3.3.2 **Respuesta de envío común** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Producciï¿½n - WS4 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2020-05-29 15:26:16</fecha> </info> </S:Header> <S:Body> <ns2:generarRemitoResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <generarRemitoReturn> <remitoOutput> <codRemito>9297</codRemito> <cuitEmisor>20287531894</cuitEmisor> <remito> <tipoMovimiento>ENV</tipoMovimiento> <tipoCmp>993</tipoCmp> <esEntregaMostrador>N</esEntregaMostrador> <tipoEmisor>I</tipoEmisor> <rucaEstEmisor>1031</rucaEstEmisor> <puntoEmision>1</puntoEmision> <cuitTitular>20287531894</cuitTitular> <depositario> <tipoDepositario>E</tipoDepositario> <codDomOrigen>2</codDomOrigen> </depositario> <receptor> <cuitPaisReceptor>55000002002</cuitPaisReceptor> 

**_Mensajes de Solicitud y Respuesta_** 

<receptorNacional> <cuitReceptor>20111111112</cuitReceptor> <tipoDomReceptor>1</tipoDomReceptor> <codDomReceptor>1</codDomReceptor> </receptorNacional> </receptor> <viaje> <transportista> <codPaisTransportista>200</codPaisTransportista> <transporteNacional> <cuitTransportista>20138835899</cuitTransportista> <cuitConductor>20111111112</cuitConductor> </transporteNacional> </transportista> <fechaInicioViaje>2020-05-29-03:00</fechaInicioViaje> <distanciaKm>200</distanciaKm> <vehiculo> <automotor> <dominioVehiculo>asd123</dominioVehiculo> <arrayDominioAcoplado> <identificador>1</identificador> </arrayDominioAcoplado> </automotor> </vehiculo> </viaje> <arrayMercaderia> <mercaderia> <orden>1</orden> <codTipo>1</codTipo> <codComer>1</codComer> <descComer>desc</descComer> <codTipoEmb>1</codTipoEmb> <cantidadEmb>1</cantidadEmb> <codTipoUnidad>1</codTipoUnidad> <cantidadUnidad>1</cantidadUnidad> <pesoNetoKg>1</pesoNetoKg> </mercaderia> </arrayMercaderia> <importeCot>2550.25</importeCot> <observaciones>Observaciones del remito</observaciones> </remito> <datosAutAFIP> <nroRemito>81</nroRemito> <codAutorizacion>40224000075854</codAutorizacion> <fechaEmision>2020-05-29-03:00</fechaEmision> <fechaVencimiento>2020-06-01-03:00</fechaVencimiento> </datosAutAFIP> <estadoRemito>EMI</estadoRemito> <qr>/9j/4AAQSkZJRgABAgAAAQABAAD/2...OFck8kDgUAf/9k=</qr> </remitoOutput> <resultado>O</resultado> <arrayObservaciones> <codigoDescripcion> <codigo>1404</codigo> <descripcion>Emisor: es un Industrial de Molienda de Harina…</descripcion> </codigoDescripcion> </arrayObservaciones> </generarRemitoReturn> </ns2:generarRemitoResponse> </S:Body> 

**_Mensajes de Solicitud y Respuesta_** 

</S:Envelope> 

###### **2.5.3.4 Validaciones excluyentes** 

Se aplican validaciones pudiendo arrojar los siguientes errores: 

|**Campo / Grupo**|**Cod**<br>**error**|**Mensaje**|
|---|---|---|
|idReqCliente,<br>puntoEmision|151|El ID de request [idRequest] ya existe para el punto de emisión<br>[puntoEmision]|
|idReqCliente|152|ID de request inválido|
|tipoMovimiento,<br>puntoEmision,<br>tipoRespEmisor,<br>cuitTitular,<br>entregaMostrador,<br>viaje (distanciaKm),<br>viaje (fechaInicioViaje),<br>cuitEmisor,<br>cuitReceptor|1000|Debe informar este valor|
|cuitReceptor,<br>cuit Depositario|3001|La CUIT debe ser diferente a la del Emisor|
|viaje(fechaIncioViaje)|3002|La fecha nopuede ser inferior a hoy|
|cuitEmisor,<br>cuitTitular,<br>cuitReceptor,<br>cuitTransportista|3003|No está Activa o es CUIT Activa con Limitaciones|
|cuitEmisor,<br>cuitTitular,<br>cuitTransportista|3004|Registra problemas con el domicilio fiscal|
|cuitEmisor,<br>cuitTitular|3005|No posee alta en ninguna actividad relacionada con la<br>elaboración deproductos derivados de  la molienda de trigo|
||3006|No posee punto de  emisión habilitado declarado en el Sistema<br>Registral|
|cuitEmisor|3007|El tipo de responsable es inválido|
|cuitEmisor|5002|No posee alta en ninguna actividad relacionada con la<br>elaboración deproductos derivados de la molienda de trigo|
|CuitEmisor|5003|No posee alta en ninguna actividad relacionada con la reventa<br>deproductos derivados de la molienda de trigo|
||3008|Tipo de movimiento no encontrado|
|viaje|3010|Solo sepermite informar 1 camión|
|viaje|3011|El código de de tipo de vehículo es inválido|
|viaje|3012|Los vehículos deben ser del mismo tipo de transporte|
|viaje|3013|Necesita informar al menos una locomotora|
|viaje|3014|Necesita informa un camión|
|arrayMercaderia|3015|Existe otra mercadería con el mismo orden|
|cuitTransportista|3016|La CUIT ingresadaposee limitaciones|
|cuitTransportista|3017|no posee declaradas actividades válidas para operar como<br>empresa transportista|
|arrayMercaderia|3019|Tipo deproducto: El campo es inválido|
|arrayMercaderia|3020|Unidad de medida: El campo es inválido|



**_Mensajes de Solicitud y Respuesta_** 

|**Campo / Grupo**|**Cod**<br>**error**|**Mensaje**|
|---|---|---|
|arrayMercaderia|3021|Tipo de embalaje: El campo es inválido|



**_Mensajes de Solicitud y Respuesta_** 

##### **2.5.4 Autorizar Remito** 

Mediante este método se puede Autorizar/Denegar la emisión de un remito que haya sido generado y se encuentre en estado “Pendiente de Autorizar por el Titular” (el dueño de la mercadería) o en estado “Pendiente de Autorizar por el Depositario” (quien tiene la mercadería en su depósito y no es quien emite el remito). 

Si el remito es Autorizado, queda Pendiente de Emisión por parte del Emisor del remito, o autorizar por las partes respectivas. De lo contrario quedará en estado Denegado, y ya no podrá ser modificado. 

Pueden producirse las siguientes situaciones: 

- Superadas las validaciones y las autorizaciones (si las hubiese), el estado queda pendiente de emitir o denegado, el remito quedará en ese estado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la autorización. 

###### **2.5.4.1 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0028-09.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0028-10.png)


Donde: 

**<mark><autorizarRemitoRequest></mark>** <mark>es del tipo</mark> **<mark>AutorizarRemitoRequestType.</mark>** <mark>Contiene los datos necesarios para la autorización.</mark> 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a<br>la autenticación|S|AuthRequestType|
|codRemito|Codigo del remito que se quiere<br>autorizar|S|long|
|estado|Estado de la autorización<br>Autorizado(A) / Denegado(D)|S|AutorizacionSimpleType|



**_Mensajes de Solicitud y Respuesta_** 

###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codRemito>?</codRemito> <estado>?</estado> </rem:autorizarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.4.2 Mensaje de Respuesta** 

###### **Esquema:** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0029-05.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0029-06.png)


Donde: 

**<mark><autorizarRemitoResponse></mark>** <mark>es del tipo</mark> **<mark>OperacionResponseType</mark>** <mark>que  contiene el resultado de la solicitud</mark> **<mark><operacionReturn></mark>** <mark>del tipo</mark> **<mark>OperacionReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>AFIP para identificar el<br>remito|S|long|
|resultado|Resultado<br>de<br>la<br>solicitud.<br>A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|
|evento|Contiene, de existir,<br>un<br>anuncio<br>informativo<br>del<br>sistema.|N|CodigoDescripcionType|



**_Mensajes de Solicitud y Respuesta_** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayObservaciones|Si el resultado de la<br>solicitud<br>fue<br>observado, detalla el o<br>los<br>motivos<br>de<br>la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si<br>la<br>solicitud<br>fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos,<br>sin<br>cerrar,<br>datos<br>que<br>no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



###### **2.5.4.3.1 Ejemplo Autorizar Remito** 

##### **Se autoriza un remito que esta en estado pendiente de autorización por el titular (PAT)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>20241423000</cuitRepresentada> </authRequest> <codRemito>1725</codRemito> <estado>A</estado> </rem:autorizarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.4.3.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-09 13:46:28</fecha> </info> </S:Header> <S:Body> <ns2:autorizarRemitoResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <operacionReturn> <codRemito>1725</codRemito> 

**_Mensajes de Solicitud y Respuesta_** 

</operacionReturn> </ns2:autorizarRemitoResponse> </S:Body> </S:Envelope> 

###### **2.5.4.4 Validaciones excluyentes** 

|Se aplican validacio|nes pudiendo arrojar los siguientes errores:|
|---|---|
|**Campo / Grupo**|**Cod error**<br>**Mensaje**|
|codRemito|3022<br>Remito no encontrado|



##### **2.5.5 Anular Remito** 

Mediante este método el Emisor puede Anular un remito **generado** **_que aún no haya sido emitido_** . 

Si el remito es Anulado ya no podrá continuar con el circuito. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, el remito queda en estado Anulado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la anulación. 

###### **2.5.5.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0031-12.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0031-13.png)


###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:anularRemitoRequest> <authRequest> <token>?</token> 

**_Mensajes de Solicitud y Respuesta_** 

<sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codRemito>?</codRemito> <!--Optional:--> <observacion>?</observacion> </rem:anularRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><anularRemitoRequest></mark>** <mark>es del tipo</mark> **<mark>AnularRemitoRequestType.</mark>** <mark>Contiene los datos necesarios para la anulación.</mark> 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|codRemito|Codigo del remito que se quiere<br>anular|S|long|
|observacion|Observación que se quiera indicar<br>como motivo de anulacion|N|Texto250SimpleType|



###### **2.5.5.4 Mensaje de Respuesta** 

###### **Esquema:** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0032-07.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0032-08.png)


**<mark><anularRemitoResponse></mark>** <mark>es del tipo</mark> **<mark>OperacionResponseType</mark>** <mark>que  contiene el resultado de la solicitud</mark> **<mark><operacionReturn></mark>** <mark>del tipo</mark> **<mark>OperacionReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>AFIP para identificar el<br>remito|S|long|
|resultado|Resultado<br>de<br>la<br>operación.<br>A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|



**_Mensajes de Solicitud y Respuesta_** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|evento|Contiene, de existir,<br>un<br>anuncio<br>informativo<br>del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si<br>la<br>solicitud<br>fue<br>observada, detalla el o<br>los<br>motivos<br>de<br>la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si<br>la<br>solicitud<br>fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos,<br>sin<br>cerrar,<br>datos<br>que<br>no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



###### **2.5.5.4.1 Ejemplo anular Remito** 

##### **Se anula un remito que esta en estado pendiente de emisión (PEM)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:anularRemitoRequest> <authRequest> 

<token>PD94bWwgdmVyc2lvbj0iMS4wIiBlbmNvZGluZz0iVVRGLTgiIHN0YW5kYWxvbmU9Inllc yI/Pgo8c3NvIHZlcnNpb249IjIuMCI+CiAgICA8aWQgc3JjPSJDTj13c2FhaG9tbywgTz1BRklQLCB DPUFSLCBTRVJJQUxOVU1CRVI9Q1VJVCAzMzY5MzQ1MDIzOSIgdW5pcXVlX2lkPSIzODEz ODMwNjg5IiBnZW5fdGltZT0iMTU3MDAyNjA0MiIgZXhwX3RpbWU9IjE1NzAwNjkzMDIiLz4KICA gIDxvcGVyYXRpb24gdHlwZT0ibG9naW4iIHZhbHVlPSJncmFudGVkIj4KICAgICAgICA8bG9na W4gZW50aXR5PSIzMzY5MzQ1MDIzOSIgc2VydmljZT0id3NyZW1oYXJpbmEiIHVpZD0iU0VSS UFMTlVNQkVSPUNVSVQgMjAyODc1MzE4OTQsIENOPXdzcmVtYXJiYSIgYXV0aG1ldGhvZD0 iY21zIiByZWdtZXRob2Q9IjIyIj4KICAgICAgICAgICAgPHJlbGF0aW9ucz4KICAgICAgICAgICAgIC AgIDxyZWxhdGlvbiBrZXk9IjIwMTExMTExMTEyIiByZWx0eXBlPSI0Ii8+CiAgICAgICAgICAgICAg ICA8cmVsYXRpb24ga2V5PSIyMDI4NzUzMTg5NCIgcmVsdHlwZT0iNCIvPgogICAgICAgICAgIC A8L3JlbGF0aW9ucz4KICAgICAgICA8L2xvZ2luPgogICAgPC9vcGVyYXRpb24+Cjwvc3NvPgo= </token> 

<sign>Gyl0povGyM3g7frH1hKHdlkKHbifJWWwm+EhAn5t4nWma+/7zARpc57O9rSU8cDs8/L+e LeDWELT42H4LVv3ckB4eFEGve3vj/7jM3eeFQISV/mtUixHm5hpFdW6N+OVbtQrjua/wNOyGN dWG9P1KuH9IOjRE+Nvm84nJQY6s/Y=</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> <codRemito>9573</codRemito> <!--Optional:--> 

**_Mensajes de Solicitud y Respuesta_** 

<observacion>El remito no corresponde por error</observacion> </rem:anularRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.5.4.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Testing - VII - Versiï¿½n BETA sujeta a modificaciones</ambiente> <fecha>2019-10-02 21:30:06</fecha> </info> </S:Header> <S:Body> <ns2:anularRemitoResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <operacionReturn> <codRemito>9573</codRemito> <resultado>A</resultado> </operacionReturn> </ns2:anularRemitoResponse> </S:Body> </S:Envelope> 

**2.5.5.5 Validaciones excluyentes** 

|Se aplican validacion|es pudiendo arrojar los siguientes errores:|
|---|---|
|**Campo / Grupo**|**Cod error**<br>**Mensaje**|
|codRemito|3022<br>Remito no encontrado|



**_Mensajes de Solicitud y Respuesta_** 

##### **2.5.6 Emitir Remito** 

Mediante este método se podrán emitir Remitos que se encuentren en estado Pendiente de Emitir. 

Al momento de emitir se pueden actualizar los datos del viaje: Cuit del Transportista, los datos del Trasnporte según su tipo (ferroviario o automotor), fecha de inicio de viaje y cantidad de km. de distancia. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se emite el Remito solicitado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la emisión. 

###### **2.5.6.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0035-09.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0035-10.png)


###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:emitirRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> 

**_Mensajes de Solicitud y Respuesta_** 

<codRemito>?</codRemito> <viaje> <transportista> <codPaisTransportista>?</codPaisTransportista> <!--You have a CHOICE of the next 2 items at this level--> <transporteNacional> <!--Optional:--> <cuitTransportista>?</cuitTransportista> <!--Optional:--> <cuitConductor>?</cuitConductor> </transporteNacional> <transporteExtranjero> <!--Optional:--> <denomTransportista>?</denomTransportista> <!--Optional:--> <cedulaConductor>?</cedulaConductor> <!--Optional:--> <nombreConductor>?</nombreConductor> <!--Optional:--> <apellidoConductor>?</apellidoConductor> </transporteExtranjero> </transportista> <fechaInicioViaje>?</fechaInicioViaje> <distanciaKm>?</distanciaKm> <vehiculo> <!--You have a CHOICE of the next 2 items at this level--> <ferroviario> <arrayIdLocomotora> <!--1 or more repetitions:--> <identificador>?</identificador> </arrayIdLocomotora> <arrayIdVagon> <!--1 or more repetitions:--> <identificador>?</identificador> </arrayIdVagon> </ferroviario> <automotor> <dominioVehiculo>?</dominioVehiculo> <!--Optional:--> <arrayDominioAcoplado> <!--1 or more repetitions:--> <identificador>?</identificador> </arrayDominioAcoplado> </automotor> </vehiculo> </viaje> </rem:emitirRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

###### <u>Donde:</u> 

**<mark><emitirRemitoRequest></mark>** <mark>es del tipo</mark> **<mark>EmitirRemitoRequestType.</mark>** <mark>Contiene los datos necesarios para la emisión del remito.</mark> 

|**Campo /**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



**_Mensajes de Solicitud y Respuesta_** 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo de remito generado por AFIP,<br>que se quiere emitir|S|long|
|viaje|Contiene toda la informacion sobre el viaje<br>y eltransportista|S|ViajeType|



###### **2.5.6.4 Mensaje de Respuesta** 

**Esquema:** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0037-04.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0037-05.png)


Donde: 

**<mark><emitirRemitoResponse></mark>** <mark>es del tipo</mark> **<mark>EmitirRemitosResponseType</mark>** <mark>que  contiene el elemento emitirRemitoReturn del tipo</mark> **<mark>RemitoReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|emitirRemitoReturn|Resultado de la<br>solicitud|S|RemitoReturnType|--|



###### **2.5.6.4.1 Ejemplo emitir Remito** 

##### **Se emite un remito que esta en estado pendiente de emisión (PEM), esto se utiliza usualmente después del método Generar Remito, pasadas sus autorizaciones si correspondieren** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:emitirRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>20241423000</cuitRepresentada> </authRequest> <codRemito>1693</codRemito> <viaje> <transportista> <codPaisTransportista>200</codPaisTransportista> <transporteNacional> 

**_Mensajes de Solicitud y Respuesta_** 

<cuitTransportista>20241423000</cuitTransportista> <cuitConductor>20241423000</cuitConductor> </transporteNacional> </transportista> <fechaInicioViaje>2019-10-11</fechaInicioViaje> <distanciaKm>500</distanciaKm> <vehiculo> <automotor> <dominioVehiculo>ASD123</dominioVehiculo> <arrayDominioAcoplado> <identificador>ASD123</identificador> </arrayDominioAcoplado> </automotor> </vehiculo> </viaje> </rem:emitirRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.6.4.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Testing - VII - Versiï¿½n BETA sujeta a modificaciones</ambiente> <fecha>2019-10-02 21:30:06</fecha> </info> </S:Header> <S:Body> <ns2:anularRemitoResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <operacionReturn> <codRemito>9573</codRemito> <resultado>A</resultado> </operacionReturn> </ns2:anularRemitoResponse> </S:Body> </S:Envelope> 

###### **2.5.6.5 Validaciones excluyentes** 

Se aplican validaciones pudiendo arrojar los siguientes errores: 

|**Campo / Grupo**|**Cod**<br>**error**|**Mensaje**|
|---|---|---|
|codRemito|120|Se encuentra otra transacción activa operando sobre los datos<br>informados|
|viaje(fechaInicioViaje)|140|La fecha de inicio del viaje nopuede ser anterior a hoy|
|viaje (fechaInicioViaje)|141|La fecha de inicio del viaje no puede ser posterior a la fecha de<br>entrega|
|codRemito|160|Remito no encontrado o inválido[codRemito]|
|viaje (distanciaKm),<br>viaje(fechaInicioViaje)|1000|Debe informar este valor|
|viaje(fechaIncioViaje)|3002|La fecha nopuede ser inferior a hoy|
|cuitTransportista|3003|No está Activa o es CUIT Activa con Limitaciones|



**_Mensajes de Solicitud y Respuesta_** 

|**Campo / Grupo**|**Cod**<br>**error**|**Mensaje**|
|---|---|---|
|cuitTransportista|3004|Registraproblemas con el domicilio fiscal|
|viaje|3010|Solo sepermite informar 1 camión|
|viaje|3011|El código de de tipo de vehículo es inválido|
|viaje|3012|Los vehículos deben ser del mismo tipo de transporte|
|viaje|3013|Necesita informar al menos una locomotora|
|viaje|3014|Necesita informa un camión|
|cuitTransportista|3016|La CUIT ingresadaposee limitaciones|
|cuitTransportista|3017|no posee declaradas actividades válidas para operar como<br>empresa transportista|



**_Mensajes de Solicitud y Respuesta_** 

##### **2.5.7 Registrar Recepción** 

Mediante este método el Receptor debe registrar la recepción del remito, rechazando o aceptando la totalidad de la mercadería del remito o aceptándola en forma parcial. Además indicará la fecha de recepción efectiva de la mercadería. 

La recepción se podrá realizar para los remitos que se encuentren emitidos. 

Si se rechazan todos los ítems del remito, no es necesario enviar el array con el detalle de los ítems. 

Solamente cuando se realice una **_aceptación_** del remito, se debe enviar la **totalidad** de los ítems con el detalle de la mercadería aceptada. (Si de algún ítem no se recibe nada de lo remitido, las cantidades de kilos y unidades deben informarse en cero para ese ítem). En base a los ítems enviados el sistema calculara si se trata de una aceptación total o parcial. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se registra la recepción y el remito queda en estado de Aceptación Total, Parcial o No Aceptado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la actualización, el remito sigue en estado emitido con la recepción pendiente de ser registrada. 

###### **2.5.7.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0040-11.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0040-12.png)


**_Mensajes de Solicitud y Respuesta_** 

###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:registrarRecepcionRequest> <authRequest> <token>ABAV….</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codRemito>?</codRemito> <fecha>?</fecha> <aceptado>?</aceptado> <!--Optional:--> <arrayRecepcionMercaderia> <!--1 or more repetitions:--> <recepcionMercaderia> <orden>?</orden> <pesoNetoKG>?</pesoNetoKG> </recepcionMercaderia> </arrayRecepcionMercaderia> </rem:registrarRecepcionRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><registrarRecepcionRequest></mark>** <mark>es del tipo</mark> **<mark>RegistrarRecepcionRequestType.</mark>** <mark>Contiene los datos necesarios para registrar la recepción del remito.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la<br>autenticación|S|AuthRequestType|
|codRemito|Codigo de remito<br>generado por AFIP, para<br>el que se registra la<br>recepción|S|long|
|fecha|Fecha efectiva de la<br>recepción de la<br>mercadería|S|date|
|estado|Estado de la recepción<br>ACE: Aceptación Total<br>ACP: Aceptación Parcial<br>NAC: Rechazo Total<br>|S|EstadoRecepcion<br>SimpleType|
|arrayRecepcionMercaderia|Ítems del remito con el<br>detalle de la mercadería<br>que se acepta<br>parcialmente|N|ArrayMercaderiaKgType|



**_Mensajes de Solicitud y Respuesta_** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0042-01.png)


Donde: 

**<mark>ArrayMercaderiaKgType</mark>** <mark>es un array de elementos recepcionMercaderia del tipo</mark> **<mark>MercaderiaKgType</mark>** 

|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|orden|Nro. de orden que identifica el<br>item en el remito|S|OrdenSimpleType|
|pesoNetoKG|Cantidad de kilos netos recibidos<br>del ítem|S|Decimal62SimpleType|



###### **2.5.7.4 Mensaje de Respuesta** 

###### **Esquema:** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0042-07.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0042-08.png)


Donde: 

**<mark><registrarRecepcionResponse></mark>** <mark>es del tipo</mark> **<mark>OperacionResponseType</mark>** <mark>que contiene el elemento operacionReturn del tipo</mark> **<mark><OperacionReturnType></mark>** 

|**Campo**|**Descripción**<br>|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>AFIP para identificar el<br>remito|S|long|
|resultado|Resultado<br>de<br>la<br>operación.<br>A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|
|evento|Contiene, de existir,<br>un<br>anuncio<br>informativo<br>del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si<br>la<br>solicitud<br>fue<br>observada, detalla el o<br>los<br>motivos<br>de<br>la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si<br>la<br>solicitud<br>fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigosDescripcionesType|



**_Mensajes de Solicitud y Respuesta_** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos,<br>sin<br>cerrar,<br>datos<br>que<br>no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



###### **2.5.7.4.1 Ejemplo Registrar Recepción** 

##### **Se rechaza totalmente mercadería (REC)** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:registrarRecepcionRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>20241423000</cuitRepresentada> </authRequest> <codRemito>1726</codRemito> <fecha>2019-10-09</fecha> <estado>REC</estado> </rem:registrarRecepcionRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.7.4.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-09 14:47:25</fecha> </info> </S:Header> <S:Body> <ns2:registrarRecepcionResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <operacionReturn> <codRemito>1726</codRemito> <resultado>A</resultado> </operacionReturn> </ns2:registrarRecepcionResponse> </S:Body> </S:Envelope> 

**_Mensajes de Solicitud y Respuesta_** 

###### **2.5.7.5 Validaciones excluyentes** 

Se aplican validaciones pudiendo arrojar los siguientes errores: 

|**Campo / Grupo**|**Cod**<br>**error**|**Mensaje**|
|---|---|---|
|codRemito|120|Se encuentra otra transacción activa operando sobre los datos<br>informados|
|codRemito|160|Remito no encontrado o inválido[codRemito]|
|orden,<br>pesoNetoKg|1000|Debe informar este valor|
|pesoNetoKg|3023|El valor no debe superar los[peso máximo a informar]kg|
|orden|3024|Mercadería no encontrada|
|estado,<br>arrayRecepcionMercadería|3026|Debe informar la mercadería a recibir|
|orden|3027|La mercadería no tiene existencias|



**_Mensajes de Solicitud y Respuesta_** 

##### **2.5.8 Modificar Viaje** 

Este método permite la modificación de los datos relacionados al viaje de la mercadería: transportista y los datos del tipo de transporte. Este método es para cambios imprevistos ante modificaciones que pueden presentarse tras la emisión del remito y previo a la carga de mercadería. Esto método estará disponible por 24hs desde la emisión del remito. Fuera de ese plazo no podrá modificarse y deberá utilizarse el método para informar contingencias, anulando o no el remito. 

###### **2.5.8.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0045-05.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0045-06.png)


###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:modificarViajeRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codRemito>?</codRemito> <viaje> <transportista> <codPaisTransportista>?</codPaisTransportista> <!--You have a CHOICE of the next 2 items at this level--> <transporteNacional> <!--Optional:--> <cuitTransportista>?</cuitTransportista> 

**_Mensajes de Solicitud y Respuesta_** 

<!--Optional:--> <cuitConductor>?</cuitConductor> </transporteNacional> <transporteExtranjero> <!--Optional:--> <denomTransportista>?</denomTransportista> <!--Optional:--> <cedulaConductor>?</cedulaConductor> <!--Optional:--> <nombreConductor>?</nombreConductor> <!--Optional:--> <apellidoConductor>?</apellidoConductor> </transporteExtranjero> </transportista> <fechaInicioViaje>?</fechaInicioViaje> <distanciaKm>?</distanciaKm> <vehiculo> <!--You have a CHOICE of the next 2 items at this level--> <ferroviario> <arrayIdLocomotora> <!--1 or more repetitions:--> <identificador>?</identificador> </arrayIdLocomotora> <arrayIdVagon> <!--1 or more repetitions:--> <identificador>?</identificador> </arrayIdVagon> </ferroviario> <automotor> <dominioVehiculo>?</dominioVehiculo> <!--Optional:--> <arrayDominioAcoplado> <!--1 or more repetitions:--> <identificador>?</identificador> </arrayDominioAcoplado> </automotor> </vehiculo> </viaje> </rem:modificarViajeRequest> </soapenv:Body> </soapenv:Envelope> 

###### <u>Donde:</u> 

**<mark><modificarViajeRequest></mark>** <mark>es del tipo</mark> **<mark>ModificarViajeRequestType.</mark>** <mark>Contiene los datos necesarios para la actualización.</mark> 

|**Campo /**<br>**Grupo**|**Descripción**|**Obligatori**<br>**o**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|codRemito|Codigo del remito que se quiere<br>modificar|S|long|
|viaje|Datos referentes al viaje|S|ViajeType|



###### **2.5.8.4 Mensaje de Respuesta** 

**_Mensajes de Solicitud y Respuesta_** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0047-02.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0047-03.png)


Donde: 

**<mark><modificarViajeResponse></mark>** <mark>es del tipo</mark> **<mark>OperacionResponseType</mark>** <mark>que  contiene el resultado de la solicitud</mark> **<mark><operacionReturn></mark>** <mark>del tipo</mark> **<mark>OperacionReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>AFIP para identificar el<br>remito|S|long|
|resultado|Resultado<br>de<br>la<br>operación.<br>A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|
|evento|Contiene, de existir,<br>un<br>anuncio<br>informativo<br>del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si<br>la<br>solicitud<br>fue<br>observada, detalla el o<br>los<br>motivos<br>de<br>la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si<br>la<br>solicitud<br>fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos,<br>sin<br>cerrar,<br>datos<br>que<br>no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



**_Mensajes de Solicitud y Respuesta_** 

###### **2.5.8.4.1 Ejemplo modificar viaje** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:modificarViajeRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> <codRemito>8391</codRemito> <viaje> <transportista> <codPaisTransportista>200</codPaisTransportista> <transporteNacional> <cuitTransportista>20241423000</cuitTransportista> <cuitConductor>20241423000</cuitConductor> </transporteNacional> </transportista> <fechaInicioViaje>2019-10-11</fechaInicioViaje> <distanciaKm>65</distanciaKm> <vehiculo> <automotor> <dominioVehiculo>ASD123</dominioVehiculo> <arrayDominioAcoplado> <identificador>ASD123</identificador> </arrayDominioAcoplado> </automotor> </vehiculo> </viaje> </rem:modificarViajeRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.8.4.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-10 09:58:44</fecha> </info> </S:Header> <S:Body> <ns2:modificarViajeResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <operacionReturn> <codRemito>8391</codRemito> <resultado>A</resultado> </operacionReturn> </ns2:modificarViajeResponse> </S:Body> </S:Envelope> 

**_Mensajes de Solicitud y Respuesta_** 

###### **2.5.8.5 Validaciones excluyentes** 

Se aplican validaciones pudiendo arrojar los siguientes errores: 

|**Campo / Grupo**|**Cod**<br>**error**|**Mensaje**|
|---|---|---|
|codRemito|120|Se encuentra otra transacción activa operando sobre los datos<br>informados|
|codRemito|160|Remito no encontrado o inválido[codRemito]|
|cuitTransportista|3003|No está Activa o es CUIT Activa con Limitaciones|
|cuitTransportista|3004|Registraproblemas con el domicilio fiscal|
|vehiculo|3010|Solo sepermite informar 1 camión|
|vehiculo|3011|El código de de tipo de vehículo es inválido|
|vehiculo|3012|Los vehículos deben ser del mismo tipo de transporte|
|vehiculo|3013|Necesita informar al menos una locomotora|
|vehiculo|3014|Necesita informa un camión|
|cuitTransportista|3016|La CUIT ingresadaposee limitaciones|
|cuitTransportista|3017|no posee declaradas actividades válidas para operar como<br>empresa transportista|



##### **2.5.9 Informar Contingencia** 

Este método permite reportar una contingencia que altera o impide el envío de la mercadería. La contingencia puede implicar la pérdida (parcial o total) o no de mercadería y, además, puede implicar la anulación o no del remito. Por último, existe una contingencia para indicar una demora en el viaje que extiende la validez del remito en 1 día. Ante una pérdida parcial deberá informar el nro de orden de ítem y la cantidad de kilos netos perdidos de aquellos ítems afectados. 

###### **2.5.9.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0049-08.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0049-09.png)


**_Mensajes de Solicitud y Respuesta_** 

###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> 

<soapenv:Header/> <soapenv:Body> <rem:informarContingenciaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codRemito>?</codRemito> <contingencia> <codTipoContingencia>?</codTipoContingencia> <fecha>?</fecha> <!--Optional:--> <arrayMercaderiaPerdida> <!--1 or more repetitions:--> <recepcionMercaderia> <orden>?</orden> <pesoNetoKG>?</pesoNetoKG> </recepcionMercaderia> </arrayMercaderiaPerdida> <!--Optional:--> <observacion>?</observacion> </contingencia> </rem:informarContingenciaRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><informarContingenciaRequest></mark>** <mark>es del tipo</mark> **<mark>InformarContingenciaRequestType.</mark>** <mark>Contiene los datos necesarios para registrar la contingencia.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|codRemito|Codigo del remito que se quiere<br>modificar|S|long|
|contingencia|Datos de la contingencia que se informa|S|ContingenciaType|



###### **2.5.9.4 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0050-09.png)


**_Mensajes de Solicitud y Respuesta_** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0051-01.png)


Donde: 

**<mark><informarContingenciaResponse></mark>** <mark>es del tipo</mark> **<mark>OperacionResponseType</mark>** <mark>que contiene el resultado de la solicitud</mark> **<mark><operacionReturn></mark>** <mark>del tipo</mark> **<mark>OperacionReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>AFIP para identificar el<br>remito|S|long|
|resultado|Resultado<br>de<br>la<br>operación.<br>A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|
|evento|Contiene, de existir,<br>un<br>anuncio<br>informativo<br>del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si<br>la<br>solicitud<br>fue<br>observada, detalla el o<br>los<br>motivos<br>de<br>la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si<br>la<br>solicitud<br>fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos,<br>sin<br>cerrar,<br>datos<br>que<br>no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



**_Mensajes de Solicitud y Respuesta_** 

###### **2.5.9.4.1 Ejemplo informar contingencia** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:informarContingenciaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> <codRemito>8391</codRemito> <contingencia> <codTipoContingencia>9</codTipoContingencia> <fecha>2019-10-10</fecha> <observacion>anulacion del remito...</observacion> </contingencia> </rem:informarContingenciaRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.9.4.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-10 10:20:51</fecha> </info> </S:Header> <S:Body> <ns2:informarContingenciaResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <operacionReturn> <codRemito>8391</codRemito> </operacionReturn> </ns2:informarContingenciaResponse> </S:Body> </S:Envelope> 

###### **2.5.9.5 Validaciones excluyentes** 

Se aplican validaciones pudiendo arrojar los siguientes errores: 

|**Campo / Grupo**|**Cod**<br>**error**|**Mensaje**|
|---|---|---|
|codRemito|120|Se encuentra otra transacción activa operando sobre los datos<br>informados|
|codRemito|160|Remito no encontrado o inválido[codRemito]|
|codTipoContingencia,<br>observaciones,<br>orden,<br>pesoNetoKgPerdido|1000|Debe informar este valor|
|pesoNetoKgPerdido|3023|El valor no debe superar los[peso máximo a informar]kg|
|orden|3024|Mercadería no encontrada|



**_Mensajes de Solicitud y Respuesta_** 

|**Campo / Grupo**|**Cod**<br>**error**|**Mensaje**|
|---|---|---|
|codTipoContingencia|3025|Debe informar mercaderíaperdida|
|pesoNetoKgPerdido|5540|Para pérdida total de mercadería debe informar una contingencia del<br>tipo 'Evento que produjo pérdida Total de mercadería y que ocasiona<br>anulación del Remito|



##### **2.5.10 Registrar Reingreso** 

Mediante este método el Emisor debe registrar el reingreso a planta de toda la mercadería no entregada de un remito. Este método debe utilizarse para finalizar la declaración de lo ocurrido con la mercadería enviada en aquellos remitos que no fueron aceptados totalmente. Una vez informado el reingreso no podrán informarse más redestinos o nuevas contingencias. Tras el plazo normado se darán por reingresada las cantidades de mercaderías no aceptadas, no redestinadas y no perdidas. 

Este método podrá llamarse sobre aquellos remitos en estado Aceptación Parcial, Rechazados o Remito de Reparto. La cantidad de mercadería informada debe coincidir con la cantidad de mercadería enviada en cada ítem que no fue aceptada en la recepción, que no fue redestinada en otro remito y que no fue informada como pérdida en una contingencia. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se registra la recepción y el remito queda en estado de Aceptación Total, Parcial o No Aceptado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la actualización, el remito sigue en estado emitido con la recepción pendiente de ser registrada. 

###### **2.5.10.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0053-10.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0053-11.png)


###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> 

**_Mensajes de Solicitud y Respuesta_** 

<soapenv:Body> 

<rem:registrarReingresoRequest> 

- <authRequest> 

<token>?</token> 

- <sign>?</sign> 

- <cuitRepresentada>?</cuitRepresentada> 

- </authRequest> 

- <idReqCliente>?</idReqCliente> 

<codRemito>?</codRemito> 

- </rem:registrarReingresoRequest> 

</soapenv:Body> 

</soapenv:Envelope> 

Donde: 

**<mark><registrarReingresoRequest></mark>** <mark>es del tipo</mark> **<mark>RegistrarReingresoRequestType.</mark>** <mark>Contiene los datos necesarios para registrar el reingreso del remito.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la autenticación|S|AuthRequestType|
|idReqCliente|Identificador que le da cada<br>cliente al requerimiento de<br>generación de un remito|S|IdReqClienteSimpleType|
|codRemito|Codigo de remito generado<br>por AFIP, para el que se<br>registra el reingreso|S|long|



###### **2.5.10.4 Mensaje de Respuesta** 

###### **Esquema:** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0054-18.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0054-19.png)


Donde: 

**<mark><registrarReingresoResponse></mark>** <mark>es del tipo</mark> **<mark>OperacionResponseType</mark>** <mark>que contiene el elemento operacionReturn del tipo</mark> **<mark><OperacionReturnType></mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
||Codigo devuelto por|||
|codRemito|AFIP para identificar el<br>remito|S|long|



**_Mensajes de Solicitud y Respuesta_** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|resultado|Resultado<br>de<br>la<br>operación.<br>A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|
|evento|Contiene, de existir,<br>un<br>anuncio<br>informativo<br>del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si<br>la<br>solicitud<br>fue<br>observada, detalla el o<br>los<br>motivos<br>de<br>la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si<br>la<br>solicitud<br>fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos,<br>sin<br>cerrar,<br>datos<br>que<br>no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



###### **2.5.10.4.1 Ejemplo registrar reingreso** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:registrarReingresoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>20266223162</cuitRepresentada> </authRequest> <idReqCliente>143</idReqCliente> <codRemito>8253</codRemito> </rem:registrarReingresoRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.10.4.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-10 10:46:26</fecha> </info> </S:Header> <S:Body> 

**_Mensajes de Solicitud y Respuesta_** 

<ns2:registrarReingresoResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <operacionReturn> <codRemito>8253</codRemito> <resultado>A</resultado> </operacionReturn> </ns2:registrarReingresoResponse> </S:Body> </S:Envelope> 

###### **2.5.10.5 Validaciones excluyentes** 

Se aplican validaciones pudiendo arrojar los siguientes errores: 

|**Campo / Grupo**|**Cod**<br>**error**|**Mensaje**|
|---|---|---|
|codRemito|120|Se encuentra otra transacción activa operando sobre los datos<br>informados|
|codRemito|160|Remito no encontrado o inválido[codRemito]|
|orden,<br>pesoNetoKg|1000|Debe informar este valor|
|codRemito,<br>tipoMovimiento|1570|El remito [codRemito] es un remito de retiro, no puede ser<br>reingresado.|
|pesoNetoKg|3023|El valor no debe superar los[peso máximo a informar]kg|
|orden|3024|Mercadería no encontrada|
|pesoNetoKg|3029|El peso neto (kg) a reingresar es diferente al reigstrado en el<br>Organismo|
|codRemito|3030|Existe mercadería a reingresar sin informar|
|codRemito|3031|Debe informar la mercadería a reingresar|



**_Mensajes de Solicitud y Respuesta_** 

##### **2.5.11 Consultar Último Remito Emitido** 

Este método permite a un Emisor obtener el último número de remito que se emitió o exportó para un determinado tipo de comprobante y punto de emisión 

###### **2.5.11.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0057-05.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0057-06.png)


###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarUltimoRemitoEmitidoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <tipoComprobante>?</tipoComprobante> <puntoEmision>?</puntoEmision> </rem:consultarUltimoRemitoEmitidoRequest> </soapenv:Body> </soapenv:Envelope> 

###### <u>Donde:</u> 

**<mark><consultarUltimoRemitoEmitidoRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarUltimoRemitoEmitidoRequestType.</mark>** <mark>Contiene los datos necesarios para la consulta.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a<br>la autenticación|S|AuthRequestType|
|tipoComprobante|Codigo del tipos de comprobante<br>para remito harina 993<br>(transporte automotor) o 994<br>(transporte ferroviario)|S|short|
|puntoEmision|Nro. del punto de emisión para el<br>que se consulta el último nro. de|S|PuntoEmisionSimpleType|



**_Mensajes de Solicitud y Respuesta_** 

**<u><mark>Campo / Grupo Descripción</mark></u>** <u>remito emitido</u> 

**<u><mark>Oblig.</mark></u>** 

**<u><mark>Tipo</mark></u>** 

###### **2.5.11.4 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0058-06.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0058-07.png)


###### <u>Donde:</u> 

**<mark><consultarUltimoRemitoEmitidoResponse></mark>** <mark>es del tipo</mark> **<mark>ConsultarUltimoRemitoResponseType</mark>** <mark>que contiene un elemento consultarUltimoRemitoReturn del tipo</mark> **<u><mark>ConsultarRemitoReturnType</mark></u>** 

###### **2.5.11.4.1 Ejemplo consultar último remito emitido** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarUltimoRemitoEmitidoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> <tipoComprobante>993</tipoComprobante> <puntoEmision>1</puntoEmision> </rem:consultarUltimoRemitoEmitidoRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.11.4.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-10 12:05:23</fecha> </info> </S:Header> <S:Body> <ns2:consultarUltimoRemitoEmitidoResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <consultarUltimoRemitoReturn> <remitoOutput> <codRemito>8388</codRemito> <idReqCliente>557579464327286</idReqCliente> <cuitEmisor>20287531894</cuitEmisor> <remito> <tipoMovimiento>ENV</tipoMovimiento> <tipoCmp>993</tipoCmp> <tipoEmisor>I</tipoEmisor> 

**_Mensajes de Solicitud y Respuesta_** 

<puntoEmision>1</puntoEmision> <cuitTitular>20287531894</cuitTitular> <tipoDepositario>E</tipoDepositario> <codDomOrigen>2</codDomOrigen> <receptor> <cuitPaisReceptor>0</cuitPaisReceptor> <receptorNacional> <cuitReceptor>20111111112</cuitReceptor> <tipoDomReceptor>0</tipoDomReceptor> <codDomReceptor>1</codDomReceptor> </receptorNacional> </receptor> <viaje> <transportista> <codPaisTransportista>0</codPaisTransportista> <transporteNacional/> </transportista> <fechaInicioViaje>2019-10-09-03:00</fechaInicioViaje> <distanciaKm>200</distanciaKm> <vehiculo> <automotor> <dominioVehiculo>ABC 234</dominioVehiculo> <arrayDominioAcoplado/> </automotor> </vehiculo> </viaje> <arrayMercaderia> <mercaderia> <orden>1</orden> <codTipo>1</codTipo> <codComer>1</codComer> <descComer>desc</descComer> <codTipoEmb>1</codTipoEmb> <cantidadEmb>10</cantidadEmb> <codTipoUnidad>1</codTipoUnidad> <cantidadUnidad>100</cantidadUnidad> <pesoNetoKg>10</pesoNetoKg> </mercaderia> </arrayMercaderia> </remito> <datosAutAFIP> <nroRemito>40</nroRemito> <codAutorizacion>39414000068689</codAutorizacion> <fechaEmision>2019-10-09-03:00</fechaEmision> <fechaVencimiento>2019-10-12-03:00</fechaVencimiento> </datosAutAFIP> <estadoRemito>EMI</estadoRemito> <qr>QrBase64...</qr> <fechaAut>2019-10-12-03:00</fechaAut> </remitoOutput> </consultarUltimoRemitoReturn> </ns2:consultarUltimoRemitoEmitidoResponse> </S:Body> </S:Envelope> 

**_Mensajes de Solicitud y Respuesta_** 

###### **2.5.11.5 Validaciones excluyentes** 

|Se aplican validacio|nes pudiendo arrojar los siguientes errores:|
|---|---|
|**Campo / Grupo**|**Cod error**<br>**Mensaje**|
|request|3022<br>Remito no encontrado|



##### **2.5.12 Consultar Remito** 

Este método permite obtener los datos de un remito generado. La consulta se puede realizar por una de las tres maneras siguientes: 

- Por el código informado por AFIP al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReqCliente) dado un Punto de Emisión 

- Por el Tipo de Comprobante (para remitos de harina 993 o 994), Punto de Emisión, Número de Comprobante (Número asignado al remito correspondiente para el punto de emisión) y Cuit Emisor 

###### **2.5.12.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0060-10.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0060-11.png)


###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> 

<soapenv:Header/> <soapenv:Body> <rem:consultarRemitoRequest> <authRequest> 

**_Mensajes de Solicitud y Respuesta_** 

<token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <!--Optional:--> <codRemito>?</codRemito> <!--Optional:--> <idReqCliente>?</idReqCliente> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <puntoEmision>?</puntoEmision> <!--Optional:--> <nroComprobante>?</nroComprobante> <!--Optional:--> <cuitEmisor>?</cuitEmisor> </rem:consultarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

###### <u>Donde:</u> 

**<mark><consultarRemitoRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarRemitoRequestType.</mark>** <mark>Contiene los datos necesarios para la consulta.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente<br>a la autenticación|S|AuthRequestType|
|codRemito|Codigo AFIP del remito que se<br>quiere consultar|N|long|
|idReqCliente|Número del cliente que<br>identifica el remito a consultar.|N|IdReqClienteSimpleType|
|tipoComprobant<br>e|Codigo del tipos de<br>comprobante para remito<br>harina 993 o 994|N|short|
|puntoEmision|Nro. del punto de emisión para<br>el que se consulta|N|PuntoEmisionSimpleType|
|nroComprobante|Nro. del comprobante emitido<br>(Número asignado al remito<br>correspondiente para el punto<br>de emisión)|N|NumeroRemitoSimpleType|
|cuitEmisor|CUIT del Emisor del remito|N|CuitSimpleType|



###### **2.5.12.4 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0061-07.png)


**_Mensajes de Solicitud y Respuesta_** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0062-01.png)


<u>Donde:</u> 

**<mark><consultarRemitoResponse></mark>** <mark>es del tipo</mark> **<mark>ConsultarRemitoResponseType</mark>** <mark>que contiene un elemento consultarRemitoReturn del tipo</mark> **<u><mark>ConsultarRemitoReturnType</mark></u>** 

###### **2.5.12.5 Ejemplo consultar remito** 

Por el número enviado por el cliente al generar el remito (idReqCliente) dado un Punto de Emisión 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> <codRemito>9296</codRemito> </rem:consultarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.12.5.1 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Producciï¿½n - WS4 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2020-05-29 15:39:35</fecha> </info> </S:Header> <S:Body> <ns2:consultarRemitoResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <consultarRemitoReturn> <remitoOutput> <codRemito>9296</codRemito> <idReqCliente>218467285362910</idReqCliente> <cuitEmisor>20287531894</cuitEmisor> <remito> <tipoMovimiento>ENV</tipoMovimiento> <tipoCmp>993</tipoCmp> 

**_Mensajes de Solicitud y Respuesta_** 

<esEntregaMostrador>N</esEntregaMostrador> <tipoEmisor>I</tipoEmisor> <puntoEmision>1</puntoEmision> <cuitTitular>20287531894</cuitTitular> <depositario> <tipoDepositario>E</tipoDepositario> <codDomOrigen>2</codDomOrigen> </depositario> <receptor> <cuitPaisReceptor>55000002002</cuitPaisReceptor> <receptorNacional> <cuitReceptor>20111111112</cuitReceptor> <tipoDomReceptor>1</tipoDomReceptor> <codDomReceptor>1</codDomReceptor> </receptorNacional> </receptor> <viaje> <transportista> <codPaisTransportista>200</codPaisTransportista> <transporteNacional> <cuitTransportista>20138835899</cuitTransportista> <cuitConductor>20111111112</cuitConductor> </transporteNacional> </transportista> <fechaInicioViaje>2020-05-29-03:00</fechaInicioViaje> <distanciaKm>200</distanciaKm> <vehiculo> <automotor> <dominioVehiculo>asd123</dominioVehiculo> <arrayDominioAcoplado> <identificador>1</identificador> </arrayDominioAcoplado> </automotor> </vehiculo> </viaje> <arrayMercaderia> <mercaderia> <orden>1</orden> <codTipo>1</codTipo> <codComer>1</codComer> <descComer>desc</descComer> <codTipoEmb>1</codTipoEmb> <cantidadEmb>1</cantidadEmb> <codTipoUnidad>1</codTipoUnidad> <cantidadUnidad>1</cantidadUnidad> <pesoNetoKg>1</pesoNetoKg> </mercaderia> </arrayMercaderia> <reingresado>N</reingresado> <importeCot>2550.25</importeCot> <observaciones>Observaciones del remito</observaciones> </remito> <datosAutAFIP> <nroRemito>80</nroRemito> <codAutorizacion>40224000075841</codAutorizacion> <fechaEmision>2020-05-29-03:00</fechaEmision> <fechaVencimiento>2020-06-01-03:00</fechaVencimiento> </datosAutAFIP> <estadoRemito>EMI</estadoRemito> <qr>/9j/4AAQSkZJRgABA…gAAAQABAAD/2w=</qr> 

**_Mensajes de Solicitud y Respuesta_** 

<fechaAut>2020-06-01-03:00</fechaAut> </remitoOutput> </consultarRemitoReturn> </ns2:consultarRemitoResponse> </S:Body> </S:Envelope> 

###### **2.5.12.6 Validaciones excluyentes** 

<u>Se aplican validaciones pudiendo arrojar los siguientes errores:</u> 

|**Campo / Grupo**|**Cod**<br>**error**|**Mensaje**|
|---|---|---|
|<codRemito><br><idReqCliente, puntoEmision><br><cuitEmisor, puntoEmision, tipoComprobante,<br>numeroComprobante>|3022|Remito no encontrado|



##### **2.5.13 Consultar Estados de un Remito** 

Este método permite obtener los estados por los cuales pasó un remito generado. La consulta se puede realizar por una de las tres maneras siguientes: 

- Por el código informado por AFIP al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReqCliente) dado un Punto de Emisión 

- Por los datos del comprobante emitido: tipo de comprobante, Punto de Emisión, número de comprobante y Cuit Emisor 

###### **2.5.13.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0064-12.png)


**_Mensajes de Solicitud y Respuesta_** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0065-01.png)


###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarEstadosRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> 

</authRequest> <!--Optional:--> <codRemito>?</codRemito> <!--Optional:--> <idReqCliente>?</idReqCliente> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <puntoEmision>?</puntoEmision> <!--Optional:--> <nroComprobante>?</nroComprobante> <!--Optional:--> 

<cuitEmisor>?</cuitEmisor> 

</rem:consultarEstadosRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

###### <u>Donde:</u> 

**<mark><consultarRemitoRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarRemitoRequestType.</mark>** <mark>Contiene los datos necesarios para la consulta.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a<br>la autenticación|S|AuthRequestType|
|codRemito|Codigo AFIP del remito que se<br>quiere consultar|N|long|
|idReqCliente|Número del cliente que identifica<br>el remito a consultar.|N|IdReqClienteSimpleType|
|tipoComprobant|Codigo del tipos de comprobante|N|short|



**_Mensajes de Solicitud y Respuesta_** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|e|para remito harina 993 o 994|||
|puntoEmision|Nro. del punto de emisión para el<br>que se consulta|N|PuntoEmisionSimpleType|
|nroComprobante|Nro. del comprobante emitido|N|NumeroRemitoSimpleType|



###### **2.5.13.4 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0066-04.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0066-05.png)


###### <u>Donde:</u> 

**<mark><consultarEstadosRemitoResponse></mark>** <mark>es del tipo</mark> **<mark>ConsultarEstadosRemitoResponseType</mark>** <mark>que contiene un elemento consultarRemitoReturn del tipo</mark> **<mark>ConsultarEstadosRemitoReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Codigo devuelto por<br>AFIP que identifica el<br>remito consultado|N|long|
|arrayEstados|Arreglo con los<br>estados por los cuales<br>pasó el remito<br>consultado|N|ArrayInfoEstadosRemitoType|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



###### **2.5.13.5 Ejemplo consultar estado de un remito** 

Por tipo de comprobante, punto de emisión, número de comprobante y cuit emisor 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarEstadosRemitoRequest> <authRequest> <token>T</token> <sign>S</sign> 

**_Mensajes de Solicitud y Respuesta_** 

<cuitRepresentada>20287531894</cuitRepresentada> </authRequest> <tipoComprobante>993</tipoComprobante> <puntoEmision>1</puntoEmision> <nroComprobante>40</nroComprobante> <cuitEmisor>20287531894</cuitEmisor> </rem:consultarEstadosRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.13.5.1 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-11 11:14:52</fecha> </info> </S:Header> <S:Body> <ns2:consultarEstadosRemitoResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <estadosRemitoReturn> <arrayEstados> <estados> <estado>EMI</estado> <fecha>2019-10-09-03:00</fecha> <cuitUsuario>20287531894</cuitUsuario> <cuitDesc>20287531894</cuitDesc> </estados> </arrayEstados> </estadosRemitoReturn> </ns2:consultarEstadosRemitoResponse> </S:Body> </S:Envelope> 

###### **2.5.13.6 Validaciones excluyentes** 

<u>Se aplican validaciones pudiendo arrojar los siguientes errores:</u> 

|**Campo / Grupo**|**Cod**<br>**error**|**Mensaje**|
|---|---|---|
|codRemito|3022|Remito no encontrado|



##### **2.5.14 Consultar Remitos Emisor** 

Este método permite obtener los remitos generados en el rol de emisor de la CUIT autenticada. La consulta debe realizarse para un Punto de Emisión específico e indicar un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Además la consulta puede especificar opcionalmente los filtros siguientes: 

- Tipo de Comprobante: 993 o 994 

- Estado de un remito: devolverá los remitos actualmente en ese estado. 

**_Mensajes de Solicitud y Respuesta_** 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desarlos se deberá solicitar la n-ésima página repitiendo los mismos parámetros de búsqueda. 

De existir, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniedo los mismos parámetros de la búsqueda. La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método _consultarRemito_ . 

###### **2.5.14.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0068-05.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0068-06.png)


###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> 

<soapenv:Header/> <soapenv:Body> 

<rem:consultarRemitosEmisorRequest> 

<authRequest> <token>?</token> 

<sign>?</sign> 

<cuitRepresentada>?</cuitRepresentada> 

</authRequest> 

<rangoFecha> <fechaDesde>?</fechaDesde> <fechaHasta>?</fechaHasta> </rangoFecha> 

**_Mensajes de Solicitud y Respuesta_** 

<ptoEmision>?</ptoEmision> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <estado>?</estado> <!--Optional:--> <nroPagina>?</nroPagina> </rem:consultarRemitosEmisorRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><consultarRemitosEmisorRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarRemitosEmisorRequestType.</mark>** <mark>Contiene los datos necesarios para la consulta.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|rangoFecha|Fecha desde y hasta que indica el<br>rango a consultar. El período no<br>puede exceder los 31 días y debe<br>pertenecer a un mismo año<br>calendario.|S|RangoFechasType|
|ptoEmision|Nro. del punto de emisión para el<br>que se consulta|S|PuntoEmisionSimpleType|
|tipoComprobant<br>e|Codigo del tipos de comprobante<br>para remito harina (993 ó 994)|N|short|
|estado|Estado actual por el cual filtrar los<br>remitos|N|EstadoRemitoSimpleType|
|nroPagina|Numero de página para obtener<br>más resultados de una misma<br>búsqueda|N|short|



###### **2.5.14.4 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0069-07.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0069-08.png)


###### <u>Donde:</u> 

**<mark><consultarRemitosEmisorResponse></mark>** <mark>es del tipo</mark> **<mark>ConsultarRemitosResponseType</mark>** <mark>que contiene un elemento consultarRemitosReturn del tipo</mark> **<mark>ConsultarRemitosReturnType</mark>** 

**_Mensajes de Solicitud y Respuesta_** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayRemitos|Arreglo con los<br>remitos que coinciden<br>con los parámetros de<br>la búsqueda|N|ArrayRemitosInfoType|
|nroPagina|Numero de página<br>devuelta|N|short|
|hayMas|Indicador si existen<br>más resultados<br>posteriores a los<br>devueltos en esta<br>página|N|SiNoSimpleType|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



###### **2.5.14.4.1 Ejemplo consultar remitos emisor** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosEmisorRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> <rangoFecha> <fechaDesde>2019-10-01</fechaDesde> <fechaHasta>2019-10-11</fechaHasta> </rangoFecha> <ptoEmision>1</ptoEmision> </rem:consultarRemitosEmisorRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.14.4.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-11 11:29:16</fecha> </info> 

**_Mensajes de Solicitud y Respuesta_** 

</S:Header> <S:Body> <ns2:consultarRemitosEmisorResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <consultarRemitosReturn> <arrayRemitos> <infoRemito> <cuitEmisor>20287531894</cuitEmisor> <codRemito>8314</codRemito> <puntoEmision>1</puntoEmision> <tipoCmp>993</tipoCmp> <idReqCliente>12</idReqCliente> <estadoActual>PAT</estadoActual> <fechaOper>2019-10-08-03:00</fechaOper> </infoRemito> <infoRemito> <cuitEmisor>20287531894</cuitEmisor> <codRemito>8321</codRemito> <puntoEmision>1</puntoEmision> <tipoCmp>993</tipoCmp> <idReqCliente>13</idReqCliente> <estadoActual>PAT</estadoActual> <fechaOper>2019-10-08-03:00</fechaOper> </infoRemito> <infoRemito> <cuitEmisor>20287531894</cuitEmisor> <codRemito>8322</codRemito> <puntoEmision>1</puntoEmision> <tipoCmp>993</tipoCmp> <idReqCliente>14</idReqCliente> <estadoActual>PAT</estadoActual> <fechaOper>2019-10-08-03:00</fechaOper> </infoRemito> <infoRemito> <cuitEmisor>20287531894</cuitEmisor> <codRemito>8323</codRemito> <puntoEmision>1</puntoEmision> <tipoCmp>993</tipoCmp> <idReqCliente>15</idReqCliente> <estadoActual>PAT</estadoActual> <fechaOper>2019-10-08-03:00</fechaOper> </infoRemito> <infoRemito> <cuitEmisor>20287531894</cuitEmisor> <codRemito>8324</codRemito> <puntoEmision>1</puntoEmision> <tipoCmp>993</tipoCmp> <idReqCliente>16</idReqCliente> <estadoActual>PAT</estadoActual> <fechaOper>2019-10-08-03:00</fechaOper> </infoRemito> </arrayRemitos> <nroPagina>1</nroPagina> <hayMas>S</hayMas> </consultarRemitosReturn> </ns2:consultarRemitosEmisorResponse> </S:Body> </S:Envelope> 

**_Mensajes de Solicitud y Respuesta_** 

###### **2.5.14.5 Validaciones excluyentes** 

<u>Se aplican validaciones pudiendo arrojar los siguientes errores:</u> 

|**Campo / Grupo**|**Cod**<br>**error**|**Mensaje**|
|---|---|---|
|request|3034|Remitos no encontrados|



##### **2.5.15 Consultar Remitos Autorizador** 

Este método permite obtener los remitos generados donde la CUIT autenticada está relacionada con el rol de Autorizador. La consulta debe indicar el rol del autorizador, Titular o Depositario, y el estado de la autorización por el cual se consulta: pendiente, autorizado o denegado. Además la consulta puede especificar opcionalmente los filtros siguientes: 

- Cuit Emisor: permite filtrar por la CUIT del ciudadano que figure como emisor del remito. 

- Rango de fechas: permite indicar un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Este dato **es obligatorio** para filtrar aquellos remitos ya procesados (autorizados o denegados) considerando la fecha del proceso. No tendrá efecto si se consulta por _pendiente._ 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n-ésima página repitiendo los mismos parámetros de búsqueda. 

De existir, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniedo los mismos parámetros de la búsqueda. La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método _consultarRemito_ . 

###### **2.5.15.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0072-12.png)


**_Mensajes de Solicitud y Respuesta_** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0073-01.png)


###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosAutorizadorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <rolAutorizador>?</rolAutorizador> <estadoAutorizacion>?</estadoAutorizacion> <!--Optional:--> <rangoFecha> <fechaDesde>?</fechaDesde> <fechaHasta>?</fechaHasta> </rangoFecha> <!--Optional:--> <cuitEmisor>?</cuitEmisor> <!--Optional:--> <nroPagina>?</nroPagina> </rem:consultarRemitosAutorizadorRequest> </soapenv:Body> </soapenv:Envelope> 

###### <u>Donde:</u> 

**<mark><consultarRemitosAutorizadorRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarRemitosAutorizadorRequestType.</mark>** <mark>Contiene los datos necesarios para la consulta.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|rolAutorizador|Rol por el cual la CUIT autenticada<br>está involucrada como Autorizador<br>de un remito:<br>TIT: Titular<br>DEP: Depositario|S|RolAutorizador<br>SimpleType|



**_Mensajes de Solicitud y Respuesta_** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|estadoAutorizacion|Estado o resultado de la autorización<br>por el cual se desea consultar:<br>PE: Pendientes<br>AU: Autorizados<br>RE: Rechazados|S|EstadoAutorizacion<br>SimpleType|
|rangoFecha|Fecha desde y hasta que indica el<br>rango a consultar. El período no<br>puede exceder los 31 días y debe<br>pertenecer a un mismo año<br>calendario.|N|RangoFechasType|
|cuitEmisor|CUIT del emisor del remito|N|CuitSimpleType|
|nroPagina|Numero de página para obtener más<br>resultados de una misma búsqueda|N|short|



###### **2.5.15.4 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0074-04.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0074-05.png)


###### <u>Donde:</u> 

**<mark><consultarRemitosAutorizadorResponse></mark>** <mark>es del tipo</mark> **<mark>ConsultarRemitosResponseType</mark>** <mark>que contiene un elemento consultarRemitosReturn del tipo</mark> **<u><mark>ConsultarRemitosReturnType</mark></u>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayRemitos|Arreglo con los<br>remitos que coinciden<br>con los parámetros de<br>la búsqueda|N|ArrayRemitosInfoType|
|nroPagina|Numero de página<br>devuelta|N|short|
|hayMas|Indicador si existen<br>más resultados<br>posteriores a los<br>devueltos en esta<br>página|N|SiNoSimpleType|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|



**_Mensajes de Solicitud y Respuesta_** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescripcionStringType|



###### **2.5.15.4.1 Ejemplo consultar remitos autorizador** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosAutorizadorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>20266223162</cuitRepresentada> </authRequest> <rolAutorizador>TIT</rolAutorizador> <estadoAutorizacion>PE</estadoAutorizacion> <!--Optional:--> <rangoFecha> <fechaDesde>2019-10-01</fechaDesde> <fechaHasta>2019-10-11</fechaHasta> </rangoFecha> </rem:consultarRemitosAutorizadorRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.15.4.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-11 11:36:42</fecha> </info> </S:Header> <S:Body> <ns2:consultarRemitosAutorizadorResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <consultarRemitosReturn> <arrayRemitos> <infoRemito> <cuitEmisor>20287531894</cuitEmisor> <codRemito>8390</codRemito> <puntoEmision>1</puntoEmision> <tipoCmp>993</tipoCmp> <idReqCliente>150</idReqCliente> <estadoActual>PAT</estadoActual> <fechaOper>2019-10-10-03:00</fechaOper> </infoRemito> <infoRemito> <cuitEmisor>20287531894</cuitEmisor> 

**_Mensajes de Solicitud y Respuesta_** 

<codRemito>8366</codRemito> <puntoEmision>1</puntoEmision> <tipoCmp>993</tipoCmp> <idReqCliente>36</idReqCliente> <estadoActual>PAT</estadoActual> <fechaOper>2019-10-08-03:00</fechaOper> </infoRemito> <infoRemito> <cuitEmisor>20287531894</cuitEmisor> <codRemito>8338</codRemito> <puntoEmision>1</puntoEmision> <tipoCmp>993</tipoCmp> <idReqCliente>24</idReqCliente> <estadoActual>PAT</estadoActual> <fechaOper>2019-10-08-03:00</fechaOper> </infoRemito> <infoRemito> <cuitEmisor>20287531894</cuitEmisor> <codRemito>8339</codRemito> <puntoEmision>1</puntoEmision> <tipoCmp>993</tipoCmp> <idReqCliente>25</idReqCliente> <estadoActual>PAT</estadoActual> <fechaOper>2019-10-08-03:00</fechaOper> </infoRemito> <infoRemito> <cuitEmisor>20287531894</cuitEmisor> <codRemito>8342</codRemito> <puntoEmision>1</puntoEmision> <tipoCmp>993</tipoCmp> <idReqCliente>28</idReqCliente> <estadoActual>PAT</estadoActual> <fechaOper>2019-10-08-03:00</fechaOper> </infoRemito> </arrayRemitos> <nroPagina>1</nroPagina> <hayMas>N</hayMas> </consultarRemitosReturn> </ns2:consultarRemitosAutorizadorResponse> </S:Body> </S:Envelope> 

###### **2.5.15.5 excluyentes** 

<u>Se aplican validaciones pudiendo arrojar los siguientes errores:</u> 

|**Campo / Grupo**|**Cod**<br>**error**|**Mensaje**|
|---|---|---|
|request|3034|Remitos no encontrados|



##### **2.5.16 Consultar Remitos Receptor** 

Este método permite obtener los remitos generados donde la CUIT autenticada está relacionada con el rol de Destinatario o Receptor. La consulta debe indicar el estado de la recepción por el cual se consulta: pendiente, aceptado totalmente, aceptado parcialmente o 

**_Mensajes de Solicitud y Respuesta_** 

rechazado totalmente. Además, la consulta puede especificar opcionalmente los filtros siguientes: 

- Cuit Emisor: permite filtrar por la CUIT del ciudadano que figure como emisor del remito. 

- Rango de fechas: permite indicar un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Este dato **es obligatorio** para filtrar aquellos remitos ya recibidos (aceptados o rechazados) considerando la fecha de recepción informada. No tendrá efecto si se consulta por _pendiente._ 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n-ésima página repitiendo los mismos parámetros de búsqueda. 

De existir, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el número de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. 

La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método _consultarRemito_ . 

###### **2.5.16.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0077-09.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0077-10.png)


###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> 

<soapenv:Header/> 

<soapenv:Body> 

<rem:consultarRemitosReceptorRequest> 

<authRequest> <token>?</token> 

<sign>?</sign> 

**_Mensajes de Solicitud y Respuesta_** 

<cuitRepresentada>?</cuitRepresentada> </authRequest> <estadoRecepcion>?</estadoRecepcion> <!--Optional:--> <cuitEmisor>?</cuitEmisor> <!--Optional:--> <rangoFecha> <fechaDesde>?</fechaDesde> <fechaHasta>?</fechaHasta> </rangoFecha> <!--Optional:--> <nroPagina>?</nroPagina> </rem:consultarRemitosReceptorRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><consultarRemitosReceptorRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarRemitosReceptorRequestType.</mark>** <mark>Contiene los datos necesarios para la consulta.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|estadoRecepcion|Estado o resultado de la recepción por<br>el cual se desea consultar:<br>PEN: Pendientes<br>ACE: Aceptados totalmente<br>ACP: Aceptados Pacialmente<br>REC: Rechazados (totalmente)|S|EstadoRecepcion<br>SimpleType|
|rangoFecha|Fecha desde y hasta que indica el<br>rango a consultar. El período no<br>puede exceder los 31 días y debe<br>pertenecer a un mismo año<br>calendario.|N|RangoFechasType|
|cuitEmisor|CUIT del emisor del remito|N|CuitSimpleType|
|nroPagina|Numero de página para obtener más<br>resultados de una misma búsqueda|N|short|



###### **2.5.16.4 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0078-07.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0078-08.png)


Donde: 

**_Mensajes de Solicitud y Respuesta_** 

**<mark><consultarRemitosReceptorResponse></mark>** <mark>es del tipo</mark> **<mark>ConsultarRemitosResponseType</mark>** <mark>que contiene un elemento consultarRemitosReturn del tipo</mark> **<u><mark>ConsultarRemitosReturnType</mark></u>** 

###### **2.5.16.4.1 Ejemplo consultar remitos receptor** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosReceptorRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>20241423000</cuitRepresentada> </authRequest> <estadoRecepcion>PEN</estadoRecepcion> </rem:consultarRemitosReceptorRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.16.4.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-11 11:58:54</fecha> </info> </S:Header> <S:Body> <ns2:consultarRemitosReceptorResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <consultarRemitosReturn> <arrayRemitos> <infoRemito> <cuitEmisor>20266223162</cuitEmisor> <codRemito>1641</codRemito> <puntoEmision>8</puntoEmision> <tipoCmp>994</tipoCmp> <nroRemito>20</nroRemito> <estadoActual>EMI</estadoActual> <fechaOper>2019-01-03-03:00</fechaOper> </infoRemito> <infoRemito> <cuitEmisor>20266223162</cuitEmisor> <codRemito>1657</codRemito> <puntoEmision>8</puntoEmision> <tipoCmp>994</tipoCmp> <nroRemito>28</nroRemito> <estadoActual>EMI</estadoActual> <fechaOper>2019-01-03-03:00</fechaOper> </infoRemito> <infoRemito> <cuitEmisor>20266223162</cuitEmisor> <codRemito>1659</codRemito> <puntoEmision>8</puntoEmision> 

**_Mensajes de Solicitud y Respuesta_** 

<tipoCmp>994</tipoCmp> <nroRemito>30</nroRemito> <estadoActual>EMI</estadoActual> <fechaOper>2019-01-03-03:00</fechaOper> </infoRemito> </arrayRemitos> <nroPagina>1</nroPagina> <hayMas>S</hayMas> </consultarRemitosReturn> </ns2:consultarRemitosReceptorResponse> </S:Body> </S:Envelope> 

###### **2.5.16.5 Validaciones excluyentes** 

<u>Se aplican validaciones pudiendo arrojar los siguientes errores:</u> 

|**Campo / Grupo**|**Cod**<br>**error**|**Mensaje**|
|---|---|---|
|request|3034|Remitos no encontrados|



**_Mensajes de Solicitud y Respuesta_** 

##### **2.5.17 Consultar Códigos Domicilio** 

Este método permite obtener los códigos para identificar los domicilios registrados que posee la CUIT indicada. 

###### **2.5.17.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0081-05.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0081-06.png)


###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarCodigosDomicilioRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <cuitTitularDomicilio>?</cuitTitularDomicilio> </rem:consultarCodigosDomicilioRequest> </soapenv:Body> </soapenv:Envelope> 

###### <u>Donde:</u> 

**<mark><consultarCodigosDomicilioRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarCodigosDomicilioRequestType.</mark>** <mark>Contiene los datos necesarios para la consulta.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|cuitTitularDomicilio|Cuit del destinatario o depositario|S|CuitSimpleType|



###### **2.5.17.4 Mensaje de Respuesta** 

###### **Esquema** 

**_Mensajes de Solicitud y Respuesta_** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0082-01.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0082-02.png)


###### <u>Donde:</u> 

**<mark><consultarCodigosDomicilioResponse></mark>** <mark>es del tipo</mark> **<mark><ConsultarCodigosDomicilioResponseType></mark>** <mark>que  contiene el elemento consultarCodigosDomicilioReturn del tipo</mark> **<mark>ConsultarCodigosDomicilioReturnType</mark>** <mark>que contiene los siguientes elementos</mark> 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayDomicilios|Contiene<br>los<br>datos<br>correspondientes<br>a<br>los<br>domicilios|N|ArrayCodigosDescripcionesType|
|arrayErrores|Detalla el o los motivos<br>por los que no se pudo<br>realizar la consulta del<br>grupo indicado|N|ArrayCodigosDescripcionType|
|arrayErroresFormato|Contiene,<br>de<br>existir,<br>anuncios informativos del<br>sistema.|N|ArrayCodigosDescripcionStringType|



###### **2.5.17.5 Ejemplo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarCodigosDomicilioRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> <cuitTitularDomicilio>20287531894</cuitTitularDomicilio> </rem:consultarCodigosDomicilioRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.17.5.1 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-11 12:00:42</fecha> </info> </S:Header> <S:Body> <ns2:consultarCodigosDomicilioResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <consultarCodigosDomicilioReturn> 

**_Mensajes de Solicitud y Respuesta_** 

<arrayDomicilios> <codigoDescripcion> <codigo>1</codigo> <descripcion>Belgica 1234 - CIUDAD AUTONOMA BUENOS AIRES</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>2</codigo> <descripcion>Belgica 1234 - CIUDAD AUTONOMA BUENOS AIRES</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>1</codigo> <descripcion>(Fiscal) 27 De Febrero 1218 - Rosario Sud, SANTA FE</descripcion> </codigoDescripcion> </arrayDomicilios> </consultarCodigosDomicilioReturn> </ns2:consultarCodigosDomicilioResponse> </S:Body> </S:Envelope> 

###### **2.5.17.6 Validaciones excluyentes** 

<u>Se aplican validaciones pudiendo arrojar los siguientes errores:</u> 

|**Campo / Grupo**|**Cod**<br>**error**|**Mensaje**|
|---|---|---|
|cuitTitularDomicilio|3032|Domicilios no encontrados|



##### **2.5.18 Consultar Puntos de Emisión** 

Este método permite obtener los Puntos de Emision que posee la CUIT representada. 

###### **2.5.18.3 Mensaje de Solicitud** 

**Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0083-09.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0083-10.png)


###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> 

**_Mensajes de Solicitud y Respuesta_** 

<soapenv:Body> <rem:consultarPuntosEmisionRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarPuntosEmisionRequest> </soapenv:Body> </soapenv:Envelope> 

###### <u>Donde:</u> 

|**<consultarPunt**<br>**ConsultarPunto**|**osEmisionRequest>**es del tipo<br>**sEmisionRequestType.**Contiene los da|tos necesari|ospara la consulta.|
|---|---|---|---|
|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



###### **2.5.18.4 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0084-06.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0084-07.png)


###### <u>Donde:</u> 

**<mark><consultarPuntosEmisionResponse></mark>** <mark>es del tipo</mark> **<mark>ConsultarPuntosEmisionResponseType</mark>** <mark>que contiene un elemento consultarPuntosEmisionReturn del tipo</mark> **<mark>ConsultarPuntosEmisionReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayPuntosEmision|Codigo y la dirección del<br>los puntos de emisión que<br>posee<br>la<br>CUIT<br>representada.|S|ArrayCodigosDescripcionType|
|arrayErrores|Si<br>la<br>solicitud<br>fue<br>rechazada, detalla el o los<br>motivos que dieron origen<br>al rechazo.|N|ArrayCodigosDescripcionType|
|arrayErroresFormato|Contiene,<br>de<br>existir,<br>anuncios informativos del<br>sistema.|N|ArrayCodigosDescripcionStringType|



**_Mensajes de Solicitud y Respuesta_** 

###### **2.5.18.4.1 Ejemplo consultar puntos emisión** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPuntosEmisionRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> </rem:consultarPuntosEmisionRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.18.4.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-11 12:02:40</fecha> </info> </S:Header> <S:Body> <ns2:consultarPuntosEmisionResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <consultarPuntosEmisionReturn> <arrayPuntosEmision> <codigoDescripcion> <codigo>1</codigo> <descripcion>SUCURSAL BANFIELD</descripcion> </codigoDescripcion> </arrayPuntosEmision> </consultarPuntosEmisionReturn> </ns2:consultarPuntosEmisionResponse> </S:Body> </S:Envelope> 

###### **2.5.18.5 Validaciones excluyentes** 

<u>Se aplican validaciones pudiendo arrojar los siguientes errores:</u> 

|**Campo / Grupo**|**Cod**<br>**error**|**Mensaje**|
|---|---|---|
|cuitRepresentada|3033|Puntos de emisión no encontrados|



**_Mensajes de Solicitud y Respuesta_** 

##### **2.5.19 Consultar Tipos de Comprobante** 

Este método permite obtener los códigos y la descripción para cada tipo de comprobante. 

###### **2.5.19.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0086-05.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0086-06.png)


###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposComprobanteRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposComprobanteRequest> </soapenv:Body> </soapenv:Envelope> 

<u>Donde:</u> 

**<mark><authRequest></mark>** <mark>es del tipo</mark> **<u><mark>AuthRequestType.</mark></u>** <mark>Contiene la información referente a la autenticación</mark> 

**1.1.1.1 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0086-13.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0086-14.png)


<u>Donde:</u> 

**<mark><consultarTiposComprobanteResponse></mark>** <mark>es del tipo</mark> **<mark><ConsultarCodigoDescripcionResponseType></mark>** <mark>que  contiene el elemento</mark> 

**_Mensajes de Solicitud y Respuesta_** 

<mark>codigoDescripcionReturn del tipo</mark> **<mark>ConsultarCodigoDescripcionReturnType</mark>** <mark>que contiene los siguientes elementos</mark> 

|**Campo**|**Descripción**|**Oblig**|<br>**Tipo**|
|---|---|---|---|
|arrayCodigoDescripcion|Contiene<br>los<br>datos<br>correspondientes a los<br>tipos de comprobante.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Contiene,<br>de<br>existir,<br>anuncios informativos<br>del sistema.|N|ArrayCodigosDescripcionStringType|
|arrayErrores|Si<br>la<br>solicitud<br>fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigosDescripcionesType|



###### **2.5.19.3.1 Ejemplo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposComprobanteRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> </rem:consultarTiposComprobanteRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.19.3.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-11 12:05:05</fecha> </info> </S:Header> <S:Body> <ns2:consultarTiposComprobanteResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <codigoDescripcionReturn> <arrayCodigoDescripcion> <codigoDescripcion> <codigo>993</codigo> <descripcion>Remito Electrónico Harinero Automotor</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>994</codigo> <descripcion>Remito Electrónico Harinero Ferroviario</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> </codigoDescripcionReturn> 

**_Mensajes de Solicitud y Respuesta_** 

</ns2:consultarTiposComprobanteResponse> </S:Body> </S:Envelope> 

##### **2.5.20 Consultar Tipos de Estado** 

Este método permite obtener los códigos y la descripción de los estados por los cuales puede pasar un remito. 

###### **2.5.20.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0088-06.png)


###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEstadoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposEstadoRequest> </soapenv:Body> </soapenv:Envelope> 

<u>Donde:</u> 

**<mark><authRequest></mark>** <mark>es del tipo</mark> **<u><mark>AuthRequestType.</mark></u>** <mark>Contiene la información referente a la autenticación</mark> 

###### **1.1.1.2 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0088-13.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0088-14.png)


<u>Donde:</u> 

**<mark><consultarTiposEstadoResponse></mark>** <mark>es del tipo</mark> **<mark><ConsultarCodigoDescripcionStringResponseType></mark>** <mark>que  contiene el elemento</mark> 

**_Mensajes de Solicitud y Respuesta_** 

<mark>codigoDescripcionReturn del tipo</mark> **<mark>ConsultarCodigoDescripcionStringReturnType</mark>** <mark>que contiene los siguientes elementos</mark> 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayCodigoDescripcion|Contiene los datos<br>correspondientes<br>a<br>los tipos de estados.|N|ArrayCodigosDescripcionesStringType|
|arrayErroresFormato|Contiene, de existir,<br>anuncios<br>informativos<br>del<br>sistema.|N|ArrayCodigosDescripcionStringType|
|arrayErrores|Si<br>la<br>solicitud<br>fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origenal rechazo.|N|ArrayCodigosDescripcionesType|



###### **2.5.20.3.1 Ejemplo consultar tipos estados** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEstadoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> </rem:consultarTiposEstadoRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.20.3.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-11 12:06:10</fecha> </info> </S:Header> <S:Body> <ns2:consultarTiposEstadoResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <codigoDescripcionReturn> <arrayCodigoDescripcion> <codigoDescripcionString> <codigo>EMI</codigo> <descripcion>Emitido</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>VEN</codigo> <descripcion>Vencido</descripcion> 

**_Mensajes de Solicitud y Respuesta_** 

</codigoDescripcionString> <codigoDescripcionString> <codigo>PAD</codigo> <descripcion>Pendiente de Autorizar por Depositario</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>EXO</codigo> <descripcion>Exportado</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>PAT</codigo> <descripcion>Pendiente de Autorizar por Titular</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>EXP</codigo> <descripcion>Exportado Parcialmente</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>ANS</codigo> <descripcion>Anulado sin emisión</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>NFI</codigo> <descripcion>No finalizado</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>NAC</codigo> <descripcion>No Aceptado</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>ANUR</codigo> <descripcion>Anulado por Redestino</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>ACP</codigo> <descripcion>Aceptado Parcialmente</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>BOR</codigo> <descripcion>Borrador</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>EXT</codigo> <descripcion>Exportado Totalmente</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>PEM</codigo> <descripcion>Pendiente de Emitir</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>ACE</codigo> <descripcion>Aceptado</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>ANU</codigo> <descripcion>Anulado</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>DEN</codigo> <descripcion>Denegado</descripcion> 

**_Mensajes de Solicitud y Respuesta_** 

</codigoDescripcionString> <codigoDescripcionString> <codigo>EXR</codigo> <descripcion>Exportación Rechazada</descripcion> </codigoDescripcionString> </arrayCodigoDescripcion> </codigoDescripcionReturn> </ns2:consultarTiposEstadoResponse> </S:Body> </S:Envelope> 

##### **2.5.21 Consultar Tipos de Contingencia** 

Este método permite obtener los códigos y la descripción para cada tipo de contingencia que puede reportar. 

###### **2.5.21.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0091-06.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0091-07.png)


###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposContingenciaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposContingenciaRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**_Mensajes de Solicitud y Respuesta_** 

**<mark><authRequest></mark>** <mark>es del tipo</mark> **<u><mark>AuthRequestType.</mark></u>** <mark>Contiene la información referente a la autenticación</mark> 

###### **1.1.1.3 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0092-04.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0092-05.png)


###### <u>Donde:</u> 

**<mark>< consultarTiposContingenciaResponse></mark>** <mark>es del tipo</mark> **<mark><ConsultarCodigoDescripcionResponseType></mark>** <mark>que  contiene el elemento codigoDescripcionReturn del tipo</mark> **<mark>ConsultarCodigoDescripcionReturnType</mark>** <mark>que contiene los siguientes elementos</mark> 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayCodigoDescripcion|Contiene<br>los<br>datos<br>correspondientes a los<br>tipos de contingencia.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Contiene,<br>de<br>existir,<br>anuncios informativos<br>del sistema.|N|ArrayCodigosDescripcionStringType|
|arrayErrores|Si<br>la<br>solicitud<br>fue<br>rechazada, detalla el o los<br>motivos que dieron origen<br>al rechazo.|N|ArrayCodigosDescripcionesType|



###### **2.5.21.3.1 Ejemplo consultar tipos contengencia** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposContingenciaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> </rem:consultarTiposContingenciaRequest> </soapenv:Body> </soapenv:Envelope> 

**_Mensajes de Solicitud y Respuesta_** 

###### **2.5.21.3.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-11 12:07:30</fecha> </info> </S:Header> <S:Body> <ns2:consultarTiposContingenciaResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <codigoDescripcionReturn> <arrayCodigoDescripcion> <codigoDescripcion> <codigo>9</codigo> <descripcion>Evento que ocasiona anulación del Remito SIN Pérdida de Mercadería</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>10</codigo> <descripcion>Evento que produjo pérdida parcial de mercadería y que NO ocasiona anulación del Remito</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>11</codigo> <descripcion>Evento que produjo pérdida parcial de mercadería y que ocasiona anulación del Remito</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>12</codigo> <descripcion>Evento que produjo pérdida Total de mercadería y que ocasiona anulación del Remito</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>13</codigo> <descripcion>Demoras en traslado</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>14</codigo> <descripcion>Corrección de pérdida informada, mercadería recuperada</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> </codigoDescripcionReturn> </ns2:consultarTiposContingenciaResponse> </S:Body> </S:Envelope> 

**_Mensajes de Solicitud y Respuesta_** 

##### **2.5.22 Consultar Tipos de Mercadería** 

Este método permite obtener los códigos y la descripción para cada tipo de mercadería que puede remitirse en Remitos de Harina. 

###### **2.5.22.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0094-05.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0094-06.png)


Donde: 

**<mark><authRequest></mark>** <mark>es del tipo</mark> **<u><mark>AuthRequestType.</mark></u>** <mark>Contiene la información referente a la autenticación</mark> 

###### **1.1.1.4 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0094-11.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0094-12.png)


###### <u>Donde:</u> 

**<mark>< consultarTiposMercaderiaResponse></mark>** <mark>es del tipo</mark> **<mark><ConsultarCodigoDescripcionResponseType></mark>** <mark>que  contiene el elemento codigoDescripcionReturn del tipo</mark> **<mark>ConsultarCodigoDescripcionReturnType</mark>** <mark>que contiene los siguientes elementos</mark> 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayCodigoDescripcion|Contiene<br>los<br>datos<br>correspondientes a los<br>tipos de mercaderia.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Contiene,<br>de<br>existir,<br>anuncios informativos<br>del sistema.|N|ArrayCodigosDescripcionStringType|
|arrayErrores|Si<br>la<br>solicitud<br>fue<br>rechazada, detalla el o los<br>motivos que dieron origen<br>al rechazo.|N|ArrayCodigosDescripcionesType|



**_Mensajes de Solicitud y Respuesta_** 

###### **2.5.22.3.1 Ejemplo consultar tipos de mercadería** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposMercaderiaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> </rem:consultarTiposMercaderiaRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.22.3.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-11 12:08:39</fecha> </info> </S:Header> <S:Body> <ns2:consultarTiposMercaderiaResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <codigoDescripcionReturn> <arrayCodigoDescripcion> <codigoDescripcion> <codigo>1</codigo> <descripcion>Harina 0</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>10</codigo> <descripcion>Afrechillo</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>11</codigo> <descripcion>Pellets de Afrechillo</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>12</codigo> <descripcion>Salvado</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>13</codigo> <descripcion>Gérmen</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>14</codigo> <descripcion>Semitín, Rebacillo y otros subproductos</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>15</codigo> <descripcion>Otros productos ajenos a la molienda de trigo</descripcion> </codigoDescripcion> <codigoDescripcion> 

**_Mensajes de Solicitud y Respuesta_** 

<codigo>2</codigo> <descripcion>Harina 00</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>3</codigo> <descripcion>Harinas 000</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>4</codigo> <descripcion>Harinas 0000</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>5</codigo> <descripcion>Otras Harinas (½ 0, Harinilla de 1ª, Harinilla de 2ª, Harina para Pastelería, Harina para Fideería)</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>6</codigo> <descripcion>Harinas Acondicionadas (Leudantes)</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>7</codigo> <descripcion>Premezclas (a base de Harina de Trigo)</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>8</codigo> <descripcion>Sémolas y Semolines (todas las granulometrías)</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>9</codigo> <descripcion>Harinas Integrales o de Graham. (gruesas, medianas o finas)</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> </codigoDescripcionReturn> </ns2:consultarTiposMercaderiaResponse> </S:Body> </S:Envelope> 

**_Mensajes de Solicitud y Respuesta_** 

##### **2.5.23 Consultar Tipos de Unidades de Venta** 

Este método permite obtener los códigos y la descripción para cada tipo de unidades de venta que puede utilizarse en cada ítem de la descripción de la mercadería que puede remitirse en Remitos de Harina. 

###### **2.5.23.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0097-05.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0097-06.png)


Donde: 

**<mark><authRequest></mark>** <mark>es del tipo</mark> **<u><mark>AuthRequestType.</mark></u>** <mark>Contiene la información referente a la autenticación</mark> 

###### **1.1.1.5 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0097-11.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0097-12.png)


Donde: 

**<mark>< consultarUnidadesVentaResponse></mark>** <mark>es del tipo</mark> **<mark><ConsultarCodigoDescripcionResponseType></mark>** <mark>que  contiene el elemento codigoDescripcionReturn del tipo</mark> **<mark>ConsultarCodigoDescripcionReturnType</mark>** <mark>que contiene los siguientes elementos</mark> 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayCodigoDescripcion|Contiene<br>los<br>datos<br>correspondientes a los<br>tipos de unidades de<br>venta.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Contiene,<br>de<br>existir,<br>anuncios informativos<br>del sistema.|N|ArrayCodigosDescripcionStringType|
|arrayErrores|Si<br>la<br>solicitud<br>fue<br>rechazada, detalla el o los<br>motivos que dieron origen<br>al rechazo.|N|ArrayCodigosDescripcionesType|



###### **2.5.23.3.1 Ejemplo consultar unidades venta** 

**_Mensajes de Solicitud y Respuesta_** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarUnidadesVentaRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> </rem:consultarUnidadesVentaRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.23.3.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-11 12:09:48</fecha> </info> </S:Header> <S:Body> <ns2:consultarUnidadesVentaResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <codigoDescripcionReturn> <arrayCodigoDescripcion> <codigoDescripcion> <codigo>1</codigo> <descripcion>Kilogramo</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>4</codigo> <descripcion>Litro</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>5</codigo> <descripcion>Metro cúbico</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>2</codigo> <descripcion>Tonelada</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>3</codigo> <descripcion>Unidad</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> </codigoDescripcionReturn> </ns2:consultarUnidadesVentaResponse> </S:Body> </S:Envelope> 

**_Mensajes de Solicitud y Respuesta_** 

##### **2.5.24 Consultar Tipos de Unidades de Embalaje** 

Este método permite obtener los códigos y la descripción para cada tipo de embalaje que puede utilizarse en cada ítem de la descripción de la mercadería que puede remitirse en Remitos de Harina. 

###### **2.5.24.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0099-05.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0099-06.png)


Donde: 

**<mark><authRequest></mark>** <mark>es del tipo</mark> **<u><mark>AuthRequestType.</mark></u>** <mark>Contiene la información referente a la autenticación</mark> 

###### **1.1.1.6 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0099-11.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0099-12.png)


Donde: 

**<mark>< consultarTiposEmbalajeResponse></mark>** <mark>es del tipo</mark> **<mark><ConsultarCodigoDescripcionResponseType></mark>** <mark>que  contiene el elemento codigoDescripcionReturn del tipo</mark> **<mark>ConsultarCodigoDescripcionReturnType</mark>** <mark>que contiene los siguientes elementos</mark> 

|**Campo**|**Descripción**|**Oblig**|<br>**Tipo**|
|---|---|---|---|
|arrayCodigoDescripcion|Contiene<br>los<br>datos<br>correspondientes a los<br>tipos de embalaje.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Contiene,<br>de<br>existir,<br>anuncios informativos<br>del sistema.|N|ArrayCodigosDescripcionStringType|
|arrayErrores|Si<br>la<br>solicitud<br>fue<br>rechazada, detalla el o los<br>motivos que dieron origen<br>al rechazo.|N|ArrayCodigosDescripcionesType|



###### **2.5.24.3.1 Ejemplo consultar tipos de unidades de embalaje** 

**_Mensajes de Solicitud y Respuesta_** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEmbalajeRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> </rem:consultarTiposEmbalajeRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.24.3.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-11 12:10:53</fecha> </info> </S:Header> <S:Body> <ns2:consultarTiposEmbalajeResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <codigoDescripcionReturn> <arrayCodigoDescripcion> <codigoDescripcion> <codigo>1</codigo> <descripcion>A granel</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>6</codigo> <descripcion>Bidón</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>4</codigo> <descripcion>Big Bag</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>3</codigo> <descripcion>Bolsa &lt;= 1kg</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>2</codigo> <descripcion>Bolsa > 1kg</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>8</codigo> <descripcion>Botella</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>18</codigo> <descripcion>Bultos</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>11</codigo> <descripcion>Caja</descripcion> </codigoDescripcion> 

**_Mensajes de Solicitud y Respuesta_** 

<codigoDescripcion> <codigo>10</codigo> <descripcion>Cajón</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>12</codigo> <descripcion>Contenedor</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>14</codigo> <descripcion>Fardo</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>5</codigo> <descripcion>Frasco</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>7</codigo> <descripcion>Lata Cuñete</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>15</codigo> <descripcion>Pallets</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>13</codigo> <descripcion>Paquete</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>17</codigo> <descripcion>Pieza</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>16</codigo> <descripcion>Rollo</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>9</codigo> <descripcion>Tambor</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> </codigoDescripcionReturn> </ns2:consultarTiposEmbalajeResponse> </S:Body> </S:Envelope> 

**_Mensajes de Solicitud y Respuesta_** 

##### **2.5.25 Registrar Redestino** 

Mediante este método el Emisor debe registrar el redestino a planta de una parte de la mercadería no entregada de un remito. Este método debe utilizarse para finalizar la declaración de lo ocurrido con la mercadería enviada en aquellos remitos que no fueron aceptados totalmente. Una vez informado el reingreso no podrán informarse más redestinos o nuevas contingencias. Tras el plazo normado se darán por reingresada las cantidades de mercaderías no aceptadas, no redestinadas y no perdidas. 

Este método podrá llamarse sobre aquellos remitos en estado Aceptación Parcial o Rechazados. La cantidad de mercadería informada debe coincidir con la cantidad de mercadería enviada en cada ítem que no fue aceptada en la recepción, que no fue redestinada en otro remito y que no fue informada como pérdida en una contingencia. 

Pueden producirse las siguientes situaciones: 

Supera todas las validaciones, se registra la recepción y el remito queda en estado de Aceptación Total, Parcial o No Aceptado. 

No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la actualización, el remito sigue en estado emitido con la recepción pendiente de ser registrada. 

###### **2.5.25.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0102-09.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0102-10.png)


**_Mensajes de Solicitud y Respuesta_** 

Donde: 

**<mark><registrarRedestinoRequest></mark>** <mark>es del tipo</mark> **<mark>RegistrarRedestinoRequestType.</mark>** <mark>Contiene los datos necesarios para registrar el redestino del remito.</mark> 

|**Campo / Grupo**|**Descripción**|**Obli**<br>**g**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene<br>información<br>referente a la<br>autenticación|S|AuthRequestType|
|idReqCliente|Identificador<br>que le da<br>cada cliente al<br>requerimiento<br>de generación<br>de un remito|S|IdReqClienteSimpleType|
|codRemito|Codigo de<br>remito<br>generado por<br>AFIP, para el<br>que se<br>registra el<br>reingreso|S|long|
|cuitReceptor|Cuit del<br>Receptor|S|CuitSimpleType|
|tipoDomReceptor|Tipo de<br>Domicilio del<br>receptor|S|TipoDomicilioSimpletype|
|codDomReceptor|Domicilio del<br>receptor<br>|S|int|
|arrayRedestinoMercaderi<br>a|Ítems del<br>remito con el<br>detalle de la<br>mercadería<br>del redestino|S|ArrayMercaderiaKgType|



###### **2.5.25.4 Mensaje de Respuesta Esquema:** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0103-05.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0103-06.png)


**_Mensajes de Solicitud y Respuesta_** 

###### Donde: 

**<mark><registrarRedestinoResponse></mark>** <mark>es del tipo</mark> **<mark>RegistrarRedestinoResponseType</mark>** <u><mark>que contiene el elemento registrarRedestinoReturn del tipo</mark></u> **<mark><RemitoReturnType></mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|remitoOutput|Información del<br>remito|S|RemitoReturnType|
|resultado|Resultado de la<br>operación.<br>A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|
|evento|Contiene,<br>de<br>existir,<br>un<br>anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si la solicitud<br>fue observada,<br>detalla el o los<br>motivos de la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si la solicitud<br>fue rechazada,<br>detalla el o los<br>motivos<br>que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si<br>el<br>request<br>presenta errores<br>de formato (tags<br>inválidos,<br>sin<br>cerrar, datos que<br>no corresponden<br>al tipo de dato del<br>elemento,<br>etc),<br>en este array se<br>detallan<br>dichos<br>errores|N|ArrayCodigosDescripcionStringType|



###### **2.5.25.4.1 Ejemplo Registrar Redestino** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:registrarRedestinoRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> <idReqCliente>532</idReqCliente> <codRemito>8398</codRemito> 

**_Mensajes de Solicitud y Respuesta_** 

<cuitReceptor>20287531894</cuitReceptor> <tipoDomReceptor>1</tipoDomReceptor> <codDomReceptor>1</codDomReceptor> <arrayRedestinoMercaderia> <recepcionMercaderia> <orden>1</orden> <pesoNetoKG>1</pesoNetoKG> </recepcionMercaderia> </arrayRedestinoMercaderia> </rem:registrarRedestinoRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.25.4.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-15 11:55:39</fecha> </info> </S:Header> <S:Body> <ns2:registrarRedestinoResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <registrarRedestinoReturn> <remitoOutput> <codRemito>8399</codRemito> <idReqCliente>532</idReqCliente> <cuitEmisor>20287531894</cuitEmisor> <remito> <tipoMovimiento>RED</tipoMovimiento> <tipoCmp>993</tipoCmp> <tipoEmisor>I</tipoEmisor> <rucaEstEmisor>1031</rucaEstEmisor> <puntoEmision>1</puntoEmision> <cuitTitular>20287531894</cuitTitular> <tipoDepositario>E</tipoDepositario> <codDomOrigen>1</codDomOrigen> <receptor> <cuitPaisReceptor>0</cuitPaisReceptor> <receptorNacional> <cuitReceptor>20287531894</cuitReceptor> <tipoDomReceptor>0</tipoDomReceptor> <codDomReceptor>1</codDomReceptor> </receptorNacional> </receptor> <viaje> <transportista> <codPaisTransportista>0</codPaisTransportista> <transporteNacional> <cuitTransportista>20138835899</cuitTransportista> <cuitConductor>20111111112</cuitConductor> </transporteNacional> </transportista> <fechaInicioViaje>2019-10-15-03:00</fechaInicioViaje> <distanciaKm>200</distanciaKm> <vehiculo> <automotor> <dominioVehiculo>asd123</dominioVehiculo> 

**_Mensajes de Solicitud y Respuesta_** 

<arrayDominioAcoplado> <identificador>1</identificador> </arrayDominioAcoplado> </automotor> </vehiculo> </viaje> <arrayMercaderia> <mercaderia> <orden>1</orden> <codTipo>1</codTipo> <codComer>1</codComer> <descComer>desc</descComer> <codTipoEmb>1</codTipoEmb> <cantidadEmb>1</cantidadEmb> <codTipoUnidad>1</codTipoUnidad> <cantidadUnidad>1</cantidadUnidad> <pesoNetoKg>1</pesoNetoKg> </mercaderia> </arrayMercaderia> </remito> <datosAutAFIP> <nroRemito>45</nroRemito> <codAutorizacion>39424000068763</codAutorizacion> <fechaEmision>2019-10-15-03:00</fechaEmision> <fechaVencimiento>2019-10-14-03:00</fechaVencimiento> </datosAutAFIP> <estadoRemito>EMI</estadoRemito> <qr>/9j/4AAQSkZJRgABAgAAAQABAAD...</qr> </remitoOutput> <resultado>A</resultado> </registrarRedestinoReturn> </ns2:registrarRedestinoResponse> </S:Body> </S:Envelope> 

###### **2.5.25.5 Validaciones excluyentes** 

Se aplican validaciones pudiendo arrojar los siguientes errores: 

|**Campo / Grupo**|**Cod**<br>**error**|**Mensaje**|
|---|---|---|
|codRemito|120|Se encuentra otra transacción activa operando sobre<br>los datos informados|
|codRemito|160|Remito no encontrado o inválido[codRemito]|
|orden,<br>pesoNetoKg|1000|Debe informar este valor|
|pesoNetoKg|3023|El valor no debe superar los [peso máximo a informar]<br>kg|
|orden|3024|Mercadería no encontrada|
|pesoNetoKg|3029|El peso neto (kg) a reingresar es diferente al registrado<br>en el Organismo|
|codRemito|3030|Existe mercadería a reingresar sin informar|
|codRemito|3031|Debe informar la mercadería a reingresar|



**_Mensajes de Solicitud y Respuesta_** 

##### **2.5.26 Consultar Países** 

Mediante este método se pueden consultar los códigos y cuit de los países para completar en métodos donde sea solicitado cuit y/o código de país 

###### **2.5.26.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0107-05.png)


Donde: 

**<mark><consultarPaisesRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarPaisesRequestType.</mark>** <mark>Contiene los datos necesarios para consultar los datos de los paises.</mark> 

|authRequest|Contiene<br>información<br>referente a la<br>autenticación|S|AuthRequestType|
|---|---|---|---|



###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPaisesRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarPaisesRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.26.4 Mensaje de Respuesta** 

###### **Esquema:** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0107-13.png)


**_Mensajes de Solicitud y Respuesta_** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0108-01.png)


###### <u>Donde:</u> 

**<mark><consultarPaisesResponse></mark>** <mark>es del tipo</mark> **<mark>ConsultarPaisesResponseType</mark>** <mark>que contiene el elemento ConsultarPaisesReturn del tipo</mark> **<mark><ConsultarPaisesReturnType></mark>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayPaises|Información de<br>los países|S|ArrayPaisesType|
|arrayErrores|Si la solicitud<br>fue rechazada,<br>detalla el o los<br>motivos<br>que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si<br>el<br>request<br>presenta errores<br>de formato (tags<br>inválidos,<br>sin<br>cerrar, datos que<br>no corresponden<br>al tipo de dato del<br>elemento,<br>etc),<br>en este array se<br>detallan<br>dichos<br>errores|N|ArrayCodigosDescripcionStringType|



###### **2.5.26.4.1 Ejemplo Consultar Países** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPaisesRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> </rem:consultarPaisesRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.26.4.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> 

**_Mensajes de Solicitud y Respuesta_** 

<ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-15 12:00:18</fecha> </info> </S:Header> <S:Body> <ns2:consultarPaisesResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <consultarCodigosPaisReturn> <arrayPaises> <pais> <codigo>200</codigo> <cuit>50000002000</cuit> <nombre>ARGENTINA</nombre> <tipoSujeto>Físico</tipoSujeto> </pais> <pais> <codigo>200</codigo> <cuit>55000002002</cuit> <nombre>ARGENTINA</nombre> <tipoSujeto>Jurídico</tipoSujeto> </pais> <pais> <codigo>200</codigo> <cuit>51600002000</cuit> <nombre>ARGENTINA</nombre> <tipoSujeto>Otro tipo de entidad</tipoSujeto> </pais> <pais> <codigo>202</codigo> <cuit>50000000040</cuit> <nombre>BOLIVIA</nombre> <tipoSujeto>Físico</tipoSujeto> </pais> <pais> <codigo>202</codigo> <cuit>55000000042</cuit> <nombre>BOLIVIA</nombre> <tipoSujeto>Jurídico</tipoSujeto> </pais> <pais> <codigo>202</codigo> <cuit>51600000040</cuit> <nombre>BOLIVIA</nombre> <tipoSujeto>Otro tipo de entidad</tipoSujeto> </pais> … </arrayPaises> </consultarCodigosPaisReturn> </ns2:consultarPaisesResponse> </S:Body> </S:Envelope> 

**_Mensajes de Solicitud y Respuesta_** 

##### **2.5.27 Consultar Provincias** 

Este método permite obtener los códigos y la descripción de cada provincia. 

###### **2.5.27.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0110-05.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0110-06.png)


###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarProvinciasRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarProvinciasRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><consultarProvinciasRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarProvinciasRequestType.</mark>** <mark>Contiene los datos necesarios para consultar los datos de las provincias.</mark> 

###### **2.5.27.4 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0110-13.png)


**_Mensajes de Solicitud y Respuesta_** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0111-01.png)


###### <u>Donde:</u> 

**<mark><consultarProvinciasResponse></mark>** <mark>es del tipo</mark> **<mark><ConsultarProvinciasResponseType></mark>** <mark>que  contiene el elemento consultarProvinciasReturn del tipo</mark> **<mark>ConsultarProvinciasReturnType</mark>** <u><mark>que contiene los siguientes elementos</mark></u> 

|**Campo**|**Descripción**|**Oblig**|<br>**Tipo**|
|---|---|---|---|
|arrayProvincias|Contiene<br>los<br>datos<br>correspondientes a las<br>provincias|N|ArrayCodigosDescripcionStringType|
|arrayErroresFormato|Contiene,<br>de<br>existir,<br>anuncios informativos<br>del sistema.|N|ArrayCodigosDescripcionStringType|
|arrayErrores|Si<br>la<br>solicitud<br>fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigosDescripcionesType|



###### **2.5.27.4.1 Ejemplo Consultar Provincias** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarProvinciasRequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> </rem:consultarProvinciasRequest> </soapenv:Body> </soapenv:Envelope> 

###### **2.5.27.4.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Desarrollo - WS8 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2019-10-15 12:01:57</fecha> </info> </S:Header> <S:Body> <ns2:consultarProvinciasResponse xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <consultarProvinciasReturn> <arrayProvincias> <codigoDescripcionString> <codigo>1</codigo> 

**_Mensajes de Solicitud y Respuesta_** 

<descripcion>BUENOS AIRES</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>2</codigo> <descripcion>CATAMARCA</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>16</codigo> <descripcion>CHACO</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>17</codigo> <descripcion>CHUBUT</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>0</codigo> <descripcion>CIUDAD AUTONOMA BUENOS AIRES</descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo>3</codigo> <descripcion>CORDOBA</descripcion> </codigoDescripcionString> </consultarProvinciasReturn> </ns2:consultarProvinciasResponse> </S:Body> </S:Envelope> 

**_Mensajes de Solicitud y Respuesta_** 

##### **2.5.28 Consultar Aduana** 

Este método permite obtener los códigos y la descripción de cada aduana. 

###### **2.5.28.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0113-05.png)


###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarAduanasRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </rem:consultarAduanasRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><consultarAduanasRequest></mark>** <mark>contiene los datos necesarios para consultar los datos de las provincias.</mark> 

###### **2.5.28.4 Mensaje de Respuesta** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0113-12.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0113-13.png)


**_Mensajes de Solicitud y Respuesta_** 

###### <u>Donde:</u> 

**<mark><consultarAduanasResponse></mark>** <mark>es del tipo</mark> **<mark><ConsultarCodigoDescripcionResponseType></mark>** <mark>que  contiene el elemento codigoDescripcionsReturn del tipo</mark> **<mark>ConsultarCodigoDescripcionReturnType</mark>** <mark>que contiene los siguientes elementos</mark> 

|**Campo**|**Desc**|**ripción**|**Oblig**|<br>**Tipo**|
|---|---|---|---|---|
|arrayCodigoDescripcion|Contiene<br>correspon<br>provincias|los<br>datos<br>dientes a las|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Contiene,<br>anuncios<br>del sistem|<br>de<br>existir,<br>informativos<br>a.|N|ArrayCodigosDescripcionStringType|
|arrayErrores|Si<br>la<br>s<br>rechazada<br>los motivo<br>origen al r|olicitud<br>fue<br>, detalla el o<br>s que dieron<br>echazo.|N|ArrayCodigosDescripcionesType|



###### **2.5.28.4.1 Ejemplo Consultar Aduanas** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> <soapenv: 

###### **2.5.28.4.2 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> 

<S:Header> 

**_Mensajes de Solicitud y Respuesta_** 

##### **2.5.29 Consultar Receptores Válidos** 

Mediante este método permite obtener una lista de receptores que estan impedidos de recibir nuevos remitos. 

###### **2.5.29.3 Mensaje de Solicitud** 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0115-05.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0115-06.png)


###### **Request Completo** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> 

<soapenv:Header/> <soapenv:Body> <rem:consultarReceptoresValidosRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <arrayReceptores> <!--1 or more repetitions:--> <receptores> <cuitReceptor>?</cuitReceptor> </receptores> </arrayReceptores> 

**_Mensajes de Solicitud y Respuesta_** 

</rem:consultarReceptoresValidosRequest> 

</soapenv:Body> 

</soapenv:Envelope> 

###### <u>Donde:</u> 

**<mark><consultarReceptoresValidosRequest></mark>** <mark>es del tipo</mark> **<mark>consultarReceptoresValidosRequestType.</mark>** <mark>Contiene los datos necesarios para la actualización.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|cuitReceptor|CUIT del receptor a validar|S|CuitSimpleType|



###### **2.5.29.4 Mensaje de Respuesta** 

**Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0116-09.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0116-10.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0116-11.png)


###### <u>Donde:</u> 

**<mark><consultarReceptoresValidosResponse></mark>** <mark>es del tipo</mark> **<mark>consultarReceptoresValidosResponseType</mark>** <mark>que contiene un elemento consultarRemitosReturn del tipo</mark> 

**2.5.29.5 Ejemplo Consultar Receptores Válidos** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:rem="http://ar.gob.afip.wsremharina/RemHarinaService/"> 

**_Mensajes de Solicitud y Respuesta_** 

<soapenv:Header/> <soapenv:Body> <rem:consultarReceptoresValidosRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> <arrayReceptores> <!--1 or more repetitions:--> <receptores> <cuitReceptor>20287531894</cuitReceptor> </receptores> <receptores> <cuitReceptor>20241423000</cuitReceptor> </receptores> <receptores> <cuitReceptor>20149722484</cuitReceptor> </receptores> </arrayReceptores> </rem:consultarReceptoresValidosRequest> </soapenv:Body> </soapenv:Envelope> 

**2.5.29.6 Respuesta** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsremharina/RemHarinaService/"> <ambiente>Producciï¿½n - NB2 - Versión BETA sujeta a modificaciones</ambiente> <fecha>2022-04-28 10:11:02</fecha> </info> </S:Header> <S:Body> <ns2:consultarReceptoresValidosResponse 

**_Mensajes de Solicitud y Respuesta_** 

xmlns:ns2="http://ar.gob.afip.wsremharina/RemHarinaService/"> <consultarReceptoresValidosReturn> <resultado>R</resultado> <arrayErrores> <codigoDescripcion> <codigo>2602</codigo> <descripcion>Actualmente, la CUIT 20287531894 NO está habilitada para ser destinatario de nuevos remitos de mercadería</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>2602</codigo> 

<descripcion>Actualmente, la CUIT 20241423000 NO está habilitada para ser destinatario de nuevos remitos de mercadería</descripcion> 

</codigoDescripcion> </arrayErrores> </consultarReceptoresValidosReturn> </ns2:consultarReceptoresValidosResponse> </S:Body> </S:Envelope> 

**_Mensajes de Solicitud y Respuesta_** 

##### **2.5.30 dummy** 

Permite verificar el funcionamiento del presente WS. 

###### **2.5.30.3 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
   <soapenv:Header/>
   <soapenv:Body/>
</soapenv:Envelope>
```

###### **2.5.30.4 Mensaje de Respuesta** 

Retorna el resultado de la verificación de los elementos principales de infraestructura del servicio. 

###### **Esquema** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0119-09.png)



![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0119-10.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:tab="http://ar.gob.afip.wsremharina/RemHarinaService/">
   <soapenv:Header/>
   <soapenv:Body>
      <tab:dummyResponse>
         <return>
            <appserver>?</appserver>
            <authserver>?</authserver>
            <dbserver>?</dbserver>
         </return>
      </tab:dummyResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

**_Mensajes de Solicitud y Respuesta_** 

Donde: 

**<mark><dummyResponse></mark>** <mark>detalla el resultado de la validación, contiene los siguientes campos:</mark> 

**<u><dummyResponse></u>** 

|**Campo/Grupo**|**Detalle**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|appserver|Servidor de aplicaciones|S|string|
|authserver|Servidor de base de datos|S|string|
|dbserver|Servidor de autenticacion|S|string|



2.5.30.4.1 Ejemplo de dummy 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
   <soapenv:Header/>
```

```
   <soapenv:Body/>
```

```
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://ar.gob.afip.wsremharina/RemHarinaService/">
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

### **3 Definición de tipos de datos** 

#### **_3.5 Simple Types_** 

|**Type**|**Tipo de dato**<br>**primitivo**|<br>Restricción|
|---|---|---|
|AutorizacionSimpleType|string|**A**= aprueba el remito.<br>**D**= deniega el remito**.**|
|CuitSimpleType<br>|long<br>|Longitud 11.<br>|
|documentoType<br>|long<br>|Longitud 11.<br>|
|razonSocialType|String|Longitud 160.|
|domDestinoCalleType|String|Longitud 40.|
|domDestinoNumeroType|String|Longitud 30.|
|domDestinoCpType|String|Longitud 10.|
|<br>domDestinoLocType|String|<br>Longitud 60.|
|domDestinoIdPciaType|int|Max99|
|Decimal62SimpleType|decimal|0<d<999999.99|
|EstadoAutorizacionSimpleType|string|**PE**= Pendiente<br>**AU**= Autorizado<br>**RE**= Rechazado|
|EstadoRecepcionSimpleType|string|**PEN**= remito pendiente de recepción<br>**ACE**= remito aceptado totalmente (se<br>acepta toda la mercadería remitida)<br>**ACP**= remito aceptado parcialmente (se<br>acepta parte de la mercadería remitida)<br>**NAC**= remito rechazado o no aceptado (no<br>se aceptanada delamercaderíaremitida)|
|EstadoRemitoSimpleType|string|Puede tomar valores de 3 caracteres. Se<br>obtienen con la consulta de Tipos Estado<br>Remito|
|GrupoSimpleType|string|Grupo de información dentro de un remito.<br>Utilizado para la ubicación de la leyenda.<br>**EMI =**Emisor<br>**TIT =**Titular<br>**DEP =**Depositario<br>**OPE =**Operación<br>**TRA =**Transporte|
|IdReqClienteSimpleType|long|Valor mínimo permitido 1<br>Valor máxpermitido 999999999999999|
|NumeroRemitoSimpleType|long|Puede tomar los valores comprendidos en el<br>intervalo desde1 hasta 99999999|
|OrdenSimpleType|int|Valor mínimo permitido 1<br>Valor máxpermitido 999|
|PuntoEmisionSimpleType|short|Puede tomar los valores comprendidos en el<br>intervalo desde1 hasta 99999|
|ResultadoSimpleType|string|A: Aprobado,<br>O: Observado,<br>R: Rechazado|
|RolAutorizadorSimpleType|string|Roles posibles para un autorizador<br>**TIT**= Titular<br>**DEP**= Depositario|
|SiNoSimpleType|string|**S**= Si<br>**N**= No|
|Texto250SimpleType|string|Texto hasta 250 caracteres.|
|TipoMovimientoSimpleType|string|Tipo de movimiento del Remito:<br>**ENV =**Envío Normal<br>**RET=**Retiro|



|**Type**|**Tipo de dato**<br>**rimitivo**|<br>Restricción|
|---|---|---|
||**p**|**~~CAN =~~**~~Canje.~~**Opción no disponible.**<br>**RED =**Redestino<br>**REP** =Reparto|
|TipoDepositarioSimpleType|String|**I: Industrial de Molino/Trigo**<br>**E: Emisor**<br>**D: Depositario**|
|TipoEmisorSimpleType|string|**U: Usiario de molienda de trigo**<br>**I: Industrial**<br>**M: Mayorista y/o depósito de**<br>**harinas**|
|RUCASimpleType|int|Valor mínimo permitido 1<br>Valor máx permitido 999999999999999|
|TipoDomicilioSimpleType|int|**1:Fiscal**<br>**2:Legal**<br>**3:Comercial**|
|ImporteCotSimpleType|String|Texto hasta 15 caracteres.|
|ObservacionesSimpleType|String|Texto hasta 250 caracteres.|



#### **_3.6 Complex Type_** 

**<mark>ArrayCodigosDescripcionesType</mark>** <mark>es un array de elementos codigoDescripcion del tipo</mark> **<mark>CodigoDescripcionType</mark>** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0122-03.png)


<!-- Start of picture text -->
CodigoDescripcionType.<br>Campo / Grupo  Descripción  Obligatorio  Tipo  Longitud<br>Identificador del tipo que<br>Código  S  short  --<br>representa<br>Descripción  Descripción del código  S  string  --<br>ArrayCodigosDescripcionesStringType  es un array de elementos<br>codigoDescripcionString del tipo  CodigoDescripcionStringType<br>CodigoDescripcionStringType.<br>Campo / Grupo  Descripción  Obligatorio  Tipo  Longitud<br>Identificador del tipo que<br>Código  S  string  --<br>representa<br>Descripción  Descripción del código  S  string  --<br><!-- End of picture text -->

###### **<mark>ArrayInfoEstadosRemitoType</mark>** <mark>es un array de elementos estados del tipo</mark> **<mark>InfoEstadoRemitoType</mark>** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0123-01.png)


###### **<mark>InfoEstadoRemitoType.</mark>** 

|Campo / Grupo|Descripción|Obligatori<br>o|Tipo|
|---|---|---|---|
|estado|Estado de un remito|S|EstadoRemitoSimpleType|
|fecha|Fecha a partir de la cual se<br>encontraba en ese estado|S|date|
|cuitUsuario|CUIT que operó el remito y<br>originó el cambio de estado|S|CuitSimpleType|
|cuitDesc|Descripción corta del usuario<br>que originó el cambio de estado|S|Texto250SimpleType|



###### **<mark>ArrayLeyendasType</mark>** <mark>es un array de elementos leyenda del tipo</mark> **<mark>LeyendaType</mark>** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0123-05.png)


###### **<mark>LeyendaType.</mark>** 

|Campo / Grupo|Descripción|Obligatorio|Tipo|
|---|---|---|---|
|codLeyenda|Código que el sistema le da a la<br>leyenda|S|int|
|descripcion|Texto de la leyenda que debe<br>figurar en el remito impreso|S|Texto250SimpleType|
|grupo|Sección del remito impreso a la<br>cual pertenece la leyenda<br>**EMI**= Emisor<br>**TIT**= Titular<br>**DEP**= Depositario<br>**OPE**= Operación<br>**TRA**= Transporte|S|GrupoSimpleType|



**<mark>ArrayRemitosInfoType</mark>** <mark>es un array de elementos infoRemito del tipo</mark> **<mark>InfoRemitoType</mark>** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0123-09.png)


|**InfoRemitoTy**|**pe.**<br>|||
|---|---|---|---|
|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|cuitEmisor|CUIT del Emisor del remito|S|CuitSimpleType|
|codRemito|Codigo AFIP del remito que se<br>quiere consultar|S|long|
|puntoEmision|Nro. del punto de emisión del<br>remito|S|PuntoEmisionSimpleType|
|tipoCmp|Codigo del tipos de comprobante<br>para remito harina 993 o 994|S|short|
|nroRemito|Numero otorgado por AFIP en la<br>emisión del remito|N|NumeroRemitoSimpleType|
|idReqCliente|Número del cliente que identifica el<br>remito a consultar.|N|IdReqClienteSimpleType|
|estadoActual|Estado actual del remito resultado|S|EstadoRemitoSimpleType|
|fechaOper|Fecha de realización de la<br>operación por la cual se consultó<br>(según el rol del usuario<br>consultante).<br>Puede ser la emisión, la<br>autorización o la recepción|N|date|



|**AuthRequestType.**Contiene la información referente a la autenticación|
|---|




![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0124-02.png)


|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el<br>WSAA|S|string|--|
|sign|Signature devuelta por<br>el WSAA|S|string|--|
|cuitRepresentada|<sup>CUIT del Contribuyente</sup><br>representado|S|CuitSimpleTyp<br>e|11|



**<mark><RemitoReturnType></mark>** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0125-00.png)


|**Campo**|**Descripción**|**Oblig**|<br>**Tipo**|
|---|---|---|---|
|remitoOutput|Estructura con la<br>información<br>completa de un<br>remito|N|RemitoOutputType|
|resultado|Resultado del<br>requerimiento.<br>A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|
|evento|Contiene, de existir,<br>un anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si la solicitud fue<br>observada, detalla el<br>o los motivos de la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla el<br>o los motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo de<br>dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescripcionStringType|



###### **<mark><ArrayPaisesType></mark>** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0126-01.png)


|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codigo|Código del país|S|long|
|cuit|Cuit del país|S|CuitSimpleType|
|nombre|Nombre delpaís|S|String|
|tipoSujeto|Puede ser jurídico,<br>físico, u otro||String|



**<mark><RemitoOutputType></mark>** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0127-00.png)


|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codRemito|Código devuelto por AFIP para<br>identificar el remito<br>generado/emitido|S|long|
|idReqCliente|Identificador dado por el cliente<br>emisor al momento de pedir<br>generarlo|S|IdReqClienteSimpleType|
|cuitEmisor|Cuit del emisor del remito|S|CuitSimpleType|
|remito|Estructura base con la<br>información ingresada para ese<br>remito|S|RemitoBaseType|
|datosAutAFIP|Datos de la aprobación de AFIP<br>para la emisión del remito|N|DatosAutAFIPType|
|estadoRemito|Estado en el que se encuentra el<br>remito|S|EstadoRemitoSimpleType|
||QR para imprimir en el|||
|qr|comprobante en caso de quedar<br>emitido el remito|N|Base64Binary|
|arrayLeyendas|Arreglo con las leyendas<br>generadas por el sistema que<br>deben imprimirse en el remito|N|ArrayLeyendasType|
|arrayContingencias|Arreglo con la información de las<br>contingencias informadas para<br>ese remito|N|ArrayContingenciasType|



|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|fechaAut|Fecha que el remito fue<br>autorizado por el autorizador|N|date|
|fechaRec|Fecha que el destinatario<br>informa la recepción efectiva de<br>la mercadería|N|date|
|**<ConsultarRemit**|**oReturnType>**|||




![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0128-01.png)


|**Campo**|**Descripción**|**Oblig**|<br>**Tipo**|
|---|---|---|---|
|remitoOutput|Todos los datos del<br>remito que se<br>consulta|N|RemitoOutputType|
|evento|Contiene, de existir,<br>un anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|
|arrayObservaciones|Si la solicitud fue<br>observada, detalla el<br>o los motivos de la<br>observación.|N|ArrayCodigosDescripcionesType|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla el<br>o los motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo de<br>dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescripcionStringType|
|**<RemitoBaseType>**||||




![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0129-00.png)


|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|tipoMovimiento|Indica si el remito es para:<br><br>envío Normal (ENV)<br>de mercadería,<br>desde el emisor al<br>receptor<br>exclusivamente.<br><br>Retiro (RET), el<br>emisor busca<br>mercadería que<br>devuelve el receptor<br>exclusivamente<br>~~~~<br>~~Canje (CAN), el~~<br>~~emisor envía~~<br>~~mercadería por~~<br>~~cambio al receptor y~~<br>~~vuelve con la~~<br>~~mercadería~~<br>~~devuelta.~~ **Opción no**<br>**disponible.**<br><br>Redestino (RED), es<br>mercadería<br>redestinada de otro<br>remito.<br><br>Reparto (REP),|S|TipoMovimientoSimpleType|



||remito reparto que<br>no tiene receptor<br>informado.|||
|---|---|---|---|
|tipoCmp|Para remito harina 993<br>(para transporte camión) o<br>994 (para transporte tren),<br>de no informar nada el<br>sistema lo calcula<br>automáticamente|N|short|
|esEntregaMostrador|Informa si es entrega en<br>mostrador, en caso de no<br>informarse el sistema entiende<br>como que no es una entrega en<br>mostrador|N|SiNoSimpleType|
|esMercaderiaEnConsignacion|Informa si es entrega en<br>mostrador, en caso de no<br>informarse el sistema entiende<br>como que no es una entrega en<br>mostrador|N|SiNoSimpleType|
|tipoEmisor|Condición frente al IVA del<br>emisor|S|TipoEmisorSimpleType|
|rucaEstEmisor|Número de inscripción ruca|N|RUCASimpleType|
||Número del punto de<br>|||
|puntoEmision|emisión, se obtiene a través<br>de la consulta<br>consultarPuntoEmisión|S|PuntoEmisionSimpleType|
|cuitTitular|CUIT del dueño de la<br>mercadería – en el caso de<br>ser el mismo emisor el<br>titular de la mercadería se<br>repetirá aquí esa CUIT|S|CuitSimpleType|
|depositario|Datosreferentes aldepositario|S|DepositarioType|
|receptor|Informacion sobre el<br>receptor|N|ReceptorComplexType|
|viaje|Información agrupada de los<br>datos del viaje. Si selecciona<br>entrega en mostrador (S)<br>esta información no se debe<br>completar|N|ViajeType|
|arrayMercaderia|Detalle de los ítems de<br>mercadería que conforman<br>el remito|S|ArrayMercaderiaType|
|codRemRedestinar|Código del remito que se<br>“redestina” con la<br>generación de este remito|N|long|
|importeCot|Importe Cot si desea informar a<br>ARBA|N|ImporteCotSimpleType|
|observaciones|Observaciones|N|ObservacionesSimpleType|



**<mark>ArrayMercaderiaType</mark>** <mark>es un array de elementos mercaderia del tipo</mark> **<u><mark>MercaderiaType</mark></u>** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0131-00.png)


###### **<mark>MercaderiaType.</mark>** 

|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|orden|Nro. de orden que identifica el item en<br>el remito|S|OrdenSimpleType|
|codTipo|Codigo del tipo de mercadería. Debe<br>ser un código válido de los obtenidos<br>en**consultarTiposMercaderia**|S|short|
|codComer|Codigo Comercial que desee introducir<br>el emisor|N|string|
|descComer|Descripcion Comercial que desee<br>introducir el emisor|N|string|
|codTipoEmbalaje|Codigo del tipo de embalaje con el cual<br>se envía la mercadería. Debe ser un<br>código válido de los obtenidos en<br>**consultarTiposEmbalaje**|S|short|
|cantidadEmbalaje|<sup>Cantidad de unidades del embalaje</sup><br>utilizado en el envío|S|int|
|codTipoUnidad|Codigo del tipo de unidad de venta<br>elegido para el ítem. Debe ser un<br>código válido de los obtenidos en<br>**consultarUnidadesVenta**|S|short|
|cantidadUnidad|Cantidad de unidades de venta<br>enviadas.|S|Decimal62SimpleType|
|pesoNetoKg|Peso Neto Total en kilogramos del ítem<br>enviado. Obligatorio en todos los tipos<br>de mercaderías excepto en el tipo<br>“Otros”|N|Decimal62SimpleType|
|pesoNetoRecKg|Información que devolverá el sistema<br>una vez recibido el remito. Indica el<br>Peso Neto Total en kilogramos<br>**aceptado por el receptor**|N|Decimal62SimpleType|
|pesoNetoPerKg|Información que devolverá el sistema<br>que totaliza el Peso Neto Total en<br>kilogramos**perdido informado por**<br>**el emisor a través de**<br>**contingencias**|N|Decimal62SimpleType|
|pesoNetoRedKg|Información que devolverá el sistema<br>cuando el remito haya sido|N|Decimal62SimpleType|



|pesoNetoReiKg<br>**<RangoFechasT**|redestinado. Indica el Peso Neto Total<br>en kilogramos**redestinado por el**<br>**emisor.**<br>Información que devolverá el sistema<br>una vez informado un reingreso del<br>remito. Indica el Peso Neto Total en<br>kilogramos**reingresado**<br>**ype>**|N|Decimal62SimpleType|
|---|---|---|---|
|**Campo/Grup**<br>**o**|**Descripción**|**Obli**<br>**g**|**Tipo**|
|fechaDesde<br>fechaHasta|Fecha desde de la consulta (inclusive)<br>Fecha hasta de la consulta (inclusive).<br>Debe ser el mismo año calendario de la<br>fecha desde y hasta 31 días posterior a<br>la misma|S<br>S|date<br>date|



###### **<mark><R</mark> eceptorComplexType** **<mark>></mark>** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0132-02.png)


|**Campo/Grupo**|**Descripción**|**Obli**<br>**g**|**Tipo**|
|---|---|---|---|
|cuitPaisReceptor|Cuit del pais del<br>receptor, se<br>puede obtener<br>de|S|cuitSimpleType|



||consultarPaises|||
|---|---|---|---|
|receptorNacional|Informacion<br>sobre el receptor<br>nacional|N|receptorNacionalXomplexType|
|receptorNacionalNoCateg|Información<br>sobre el receptor<br>nacional que no<br>posee cuit|N|receptorNacionalNoCategComplexType|
|receptorExtranjero|Información<br>sobre el receptor<br>extranjero|N|ReceptorExtranjeroComplexType|



###### **<mark><ReceptorNacionalComplexType></mark>** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0133-02.png)


|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|cuitPaisReceptor|Cuit del pais del receptor, se puede<br>obtener de consultarPaises|S|cuitSimpleType|
|tipoDomRecepto<br>r|Tipo de domicilio del receptor, fiscal o<br>comercial|S|TipoDomicilioSimpleType|
|codDomReceptor|Codigo del domicilio del receptor, de<br>la consulta consultarCodigosDomicilio|S|int|



###### **<mark><R</mark> eceptorNacionalNoCategComplexType** **<mark>></mark>** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0134-00.png)


|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|documento|Documento del receptor|S|cuitSimpleType|
|razonSocial|Razon social del receptor|S|razonSocialType|
|domDestinoCalle|Calle del domicilio destino|S|domDestinoCalleType|
|domDestinoNumero|Número del domicilio destino|S|domDestinoNumeroType|
|domDestinoCp|Cpdel domicilio destino|S|domDestinoCpType|
|domDestinoLoc|Localidad del domicilio destino|S|domDestinoLocType|
|domDestinoIdPcia|Id de la provincia destino, de la consulta<br>Consultar Provincias|S|domDestinoIdPciaType|



###### **<mark><R</mark> eceptorExtranjeroComplexType** **<mark>></mark>** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0134-03.png)


|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|denominacionRecepto<br>r|Denominación del receptor|S|String|
|domicilioReceptor|Domicilio del receptor|S|String|



|cuitDespachante|Cuit del despachante|S<br>CuitSimpleType|
|---|---|---|
|codigoAduana|Código de aduana, de la consulta<br>Consultar Aduana|S<br>String|



###### **<mark><</mark> Viaje** **<mark>Type></mark>** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0135-02.png)


|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|transportista|Datos del transportista|S|TransportistaComplexType|
|fechaInicioViaje|Fecha de inicio del viaje ‘YYYY-MM-<br>DD’|S|date|
|distanciaKm|Distancia del viaje en Kilómetros|S|decimal|
|vehículo|Datos del vehículo de transporte.|S|VehiculoType|



###### **<mark><</mark> DepositarioType** **<mark>></mark>** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0135-05.png)


|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|tipoDepositario|Tipo de Depositario.<br>Si el emisor posee deposito<br>propio (E) no debe declarar los<br>campos del depositario|S|TipoDepositarioSimpleType|
|cuitDepositario|Cuit del depositario de la<br>mercadería|N|CuitSimpleType|
|rucaEstDepositario|Numero de RUCA del Depositario|N|RUCASimpleType|
|tipoDomOrigen|Tipo de Domicilio origen|N|TipoDomicilioSimpleType|
|codDomOrigen|Código del domicilio desde donde<br>se traslada la mercadería.  Debe<br>corresponder al domicilio<br>asociado al Punto de Emisión si la<br>mercadería la tiene el Emisor, de<br>lo contrario debe corresponder al<br>domicilio del Depositario.|N|int|



<u>consultarCodigosDomicilio</u> con <u>Cuit correspondiente.</u> 

###### **<mark><</mark> TransportistaComplexType** **<mark>></mark>** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0136-02.png)


|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codPaisTransportista|Codigo del pais del<br>transportista, el codigo se<br>saca de consultarPaises|S|int|
|transporteNacional|Datos del transportista<br>nacional|S|TransporteNacionalComplexType|
|transporteExtranjero|<sup>Datos del transportista</sup><br>extranjero|S|TransporteExtranjero|



###### **<mark><</mark> TransporteNacionalComplexType** **<mark>></mark>** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0136-05.png)


|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|cuitTransportista|Cuit del transportista|S|CuitSompleType|
|cuitConductor|Cuit del conductor|S|CuitSompleType|



###### **<mark><</mark> TransporteExtranjeroComplexType** **<mark>></mark>** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0137-00.png)


|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|denomTransportista|Denominación del transportista|S|String(60)|
|cedulaConductor|Cedula del conductor|S|String(20)|
|nombreConductor|Nombre del conductor|S|String(60)|
|apellidoConductor|Apellido del conductor|S|String(60)|



###### **<mark><</mark> Vehiculo** **<mark>Type> CHOICE</mark>** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0137-03.png)


**<mark>Este tipo de dato es un choice, donde debe contener 1 y sólo 1 de los siguientes tipos:</mark>** 

|**Campo/Grup**<br>**o**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|ferroviario|Datos del transporte tipo<br>ferroviario|choice|FerroviarioType|
|automotor|Datos del transporte tipo<br>automotor|choice|AutomotorType|



**<mark><</mark> Ferroviario** **<mark>Type></mark>** 

|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayIdLocomotora|Arreglo con el/los número/s que<br>identifica/n a la/s locomotor/as|S|ArrayIdStringType|
|arrayIdVagon|Arreglo con el/los número/s que<br>identifica/n a el/los vagón/es|S|ArrayIdStringType|



**<mark><</mark> Automotor** **<mark>Type></mark>** 

|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|dominioVehiculo|Chapa patente del vehículo|S|string|
|arrayDominioAcoplad<br>o|Chapa patente de el/los acoplado/s del<br>vehículo, si corresponde|N|ArrayIdStringType|



|**<DatosAutAFIPType>**|
|---|




![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0138-02.png)


|**Campo/Grupo**|**Descripción**|**Obli**<br>**g**|**Tipo**|
|---|---|---|---|
|nroRemito|Número asignado al remito<br>correspondiente para el punto de<br>emisión.|S|NumeroRemitoSimpleType|
|codAutorizacion|Código de autorización asignado al<br>remito (CRE)|S|long|
|fechaEmision|Fecha en que se emitió el remito|S|date|
|fechaVencimient<br>o|Fecha de vencimiento del remito|S|date|



###### **<mark><</mark> ArrayContingencias** **<mark>Type></mark>** 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0138-05.png)


###### **<mark><contingencia></mark>** <mark>es del tipo</mark> **<mark><</mark> Contingencia** **<mark>Type></mark>** 

|**Campo/Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|codTipoContingencia|Tipo de contingencia reportada.<br>Para identificarlos ver<br>consultarTiposContingencias.|S|short|
|fecha|Fecha de ocurrencia de la<br>contingencia|S|date|
|arrayMercaderiaPerdid<br>a|Arreglo con el detalle de los kilos<br>perdidos de los ítems afectados,<br>**sólo los afectados**. Es obligatorio<br>cuando el tipo de contingencia<br>implica pérdida parcial de<br>mercadería|N|ArrayMercaderiaKgType|
|observacion|Descripción de la contingencia<br>ocurrida|N|Texto250SimpleType|



#### **_3.7 Aclaraciones y Definiciones_** 

- (1) No se especifica la longitud del atributo token y del atributo sign porque es variable y depende de la respuesta del WSAA. 

- (2) Formato para el tipo de dato _date_ es: AAAA-MM-DD, sin uso horario. 

- (3) El separador de decimales es el punto “ **.** ” 

- (4) El método de redondeo a utilizar es Round Half Even. 

- (5) Error Absoluto y Error Relativo 


![](images/remitoHTSDMT__Manual_Desarrollador_WSREMHARINA_v2.9.pdf-0139-06.png)


Error Absoluto eabs: Es la diferencia entre el valor medido (calculado) y el valor real Error Relativo erel : Es el cociente entre el valor error absoluto y el valor real. 

En ambos casos se tomará el valor absoluto, es decir el signo resultante de la operación no se considerará. 

Abreviaturas 

- (1) WSDL: Web Services Description Language. 

- (2) WS: Web Services. 

- (3) WSREMHARINA: Web Service para pera remitos de Harina. 

### **4 ANEXO 1: TABLAS** 

##### **Tabla de tipo de Mercadería bajo control** 

|**TIPO**|**Detalle**|
|---|---|
|1|Harina 0|
|2|Harina 00|
|3|Harinas 000|
|4|Harinas 0000|
|5|Otras Harinas (½ 0, Harinilla de 1ª, Harinilla de 2ª, Harina para<br>Pastelería, Harina para Fideería)|
|6|Harinas Acondicionadas (Leudantes)|
|7|Premezclas (a base de Harina de Trigo)|
|8|Sémolas y Semolines (todas las granulometrías)|
|9|Harinas Integrales o de Graham. (gruesas, medianas o finas)|
|10|Afrechillo,|
|11|Pellets de Afrechillo|
|12|Salvado|
|13|Gérmen|
|14|Semitín, Rebacillo y otros subproductos|
|15|Otrosproductos ajenos a molienda de trigo|



##### **Tabla de tipo de embalaje** 

|**CO**<br>**D**|**Detalle**|
|---|---|
|**01**|A granel|
|**02**|Bolsa > 1kg|
|**03**|Bolsa ≤. 1kg|
|**04**|BigBag|
|**05**|Frasco|
|**06**|Bidón|
|**07**|Lata Cuñete|
|**08**|Botella|
|**09**|Tambor|
|**10**|Cajón|
|**11**|Caja|
|**12**|Contenedor|
|**13**|Paquete|
|**14**|Fardo|



|**15**|Pallets|
|---|---|
|**16**|Rollo|
|**17**|Pieza|
|**18**|Bultos|



##### **Tabla de Unidad de Venta** 

|**CO**<br>**D**|**Detalle**|
|---|---|
|**01**|Kilogramo|
|**02**|Tonelada|
|**03**|Unidad|
|**04**|Litro|
|**05**|Metro cúbico|



##### **Tabla de Causales de Contingencias** 

|**COD**|**DESCRIPCION**|**ANULA**<br>**REM.**|
|---|---|---|
|1|Evento que ocasiona anulación del Remito SIN Pérdida de<br>Mercadería|Si|
|2|Evento que produjo pérdida parcial de mercadería y que NO<br>ocasiona anulación del Remito|No|
|3|Evento que produjo pérdida parcial de mercadería y que ocasiona<br>anulación del Remito|Si|
||Evento que produjo pérdida Total de mercadería y que ocasiona||
|4|anulación del Remito|Si|
|5|Demoras en traslado|No|



##### **Tabla de Actividades - Remitentes** 

|**COD. ACTIVIDAD**|**DESCRIPCION ACTIVIDAD**|
|---|---|
|106110|Molienda de trigo|



##### **Tabla de Actividad válida para Empresa transportista** 

|**COD.**<br>**ACTIVIDA**<br>**D**|**DESCRIPCION ACTIVIDAD**|
|---|---|
|491200|Servicio de transporte ferroviario de cargas|
|492221|Servicio de transporte automotor de cereales|
|492229|Servicio de transporte automotor de mercaderías a granel n.c.p.|
|492240|Servicio de transporte por camión cisterna|



|492280|Servicio de transporte automotor urbano de carga n.c.p.|
|---|---|
|492290|Servicio de transporte automotor de cargas n.c.p.|



##### **Tabla de período de validez según distancia** 

|**KILOMETRAJ**|**TIPODE**||**Plazo para**|
|---|---|---|---|
|**E**<br>**RECORRIDO**|<br>**PRESENTACIÓN**|**TIEMPO DE VALIDEZ**|**modificar**<br>**Transporte**|
|0-100|TODOS LOS PROD.|Fecha de emisión + 2 días|24 hs|
|101-500|TODOS LOS PROD.|Fecha de emisión + 3 días|48 hs|
|501-1000|TODOS LOS PROD.|Fecha de emisión + 5 días|96 hs|
|1001 o más|TODOS LOS PROD.|Fecha de emisión + 10 días|240 hs|



##### TABLA PAIS 

||**CUIT PAÍS**|**POR TIPO SOCI**|**ETARIO**|
|---|---|---|---|
|**PAÍS**|**JURÍDICO**|**FÍSICA**|**OTRO TIPO DE**<br>**ENTIDAD**|
||**1**|**2**|**0**|
|ANGOLA|50000001497|51600001497|55000001499|
|BOLIVIA|50000000040|51600000040|55000000042|
|BRASIL|50000000059|51600000059|55000000050|
|CANADA|50000002043|51600002043|55000002045|
|COLOMBIA|50000002051|51600002051|55000002053|
|CONGO REPÚBLICA POPULAR|50000001527|51600001527|55000001529|
|Congo, República Democrática del (Ex<br>Zaire)|50000001098|51600001098|55600001093|
|COSTA RICA|50000001586|51600001586|55000001588|
|CHILE|50000000032|51600000032|55000000034|
|ECUADOR|50000002426|51600002426|55000002428|
|ESPAÑA|50000004100|51600004100|55000004102|
|ESTADOS UNIDOS|50000002124|51600002124|55000002126|
|FRANCIA|50000004127|51600004127|55000004129|
|GAMBIA|50000001160|51600001160|55000001162|
|HAITI|50000002159|51600002159|55000002150|
|HONDURAS|50000002167|51600002167|55000002169|
|HONG KONG|50000006685|51600006685|55000006687|



|ITALIA|50000003546|51600003546|55000003548|
|---|---|---|---|
|JAMAICA|50000002175|51600002175|55000002177|
|MEXICO|50000002183|51600002183|55000002185|
|PANAMA|50000002205|51600002205|55000002207|
|PARAGUAY|50000000024|51600000024|55000000026|
|REP. DOMINICANA|50000002094|51600002094|55000002096|
|Rep. Fed.de ALEMANIA|50000004380|51600004380|55000004382|
|SENEGAL|50000001349|51600001349|55000001340|
|SIERRA LEONA|50000001357|51600001357|55000001359|
|URUGUAY|50000000016|51600000016|55000000018|
|VENEZUELA|50000002264|51600002264|55000002266|



###### TABLA ADUANAS 

|COD. ADUANA|DESCRIPCIÓN DE LA ADUANA|
|---|---|
|0|SUBD.GRAL. RECAUDACIÓN|
|1|ADUANA DE BUENOS AIRES|
|3|ADUANA DE BAHIA BLANCA|
|4|ADUANA SAN CARLOS DE BARILOCHE|
|8|ADUANA CAMPANA|
|10|ADUANA BARRANQUERAS|
|12|ADUANA CLORINDA|
|13|ADUANA COLON|
|14|ADUANA COMODORO RIVADAVIA|
|15|ADUANA CONCEPCIÓN DEL URUGUAY|
|16|ADUANA CONCORDIA|
|17|ADUANA CORDOBA|
|18|ADUANA CORRIENTES|
|19|ADUANA PUERTO DESEADO|
|20|ADUANA DIAMANTE|
|23|ADUANA ESQUEL|
|24|ADUANA FORMOSA|
|25|ADUANA GOYA|
|26|ADUANA GUALEGUAYCHÚ|



|COD. ADUANA|DESCRIPCIÓN DE LA ADUANA|
|---|---|
|29|ADUANA IGUAZÚ|
|31|ADUANA JUJUY|
|33|ADUANA LA PLATA|
|34|ADUANA LA QUIACA|
|37|ADUANA MAR DEL PLATA|
|38|ADUANA MENDOZA|
|40|ADUANA NECOCHEA|
|41|ADUANA PARANÁ|
|42|ADUANA PASO DE LOS LIBRES|
|45|ADUANA POCITOS|
|46|ADUANA POSADAS|
|47|ADUANA PUERTO MADRYN|
|48|ADUANA RIO GALLEGOS|
|49|ADUANA RIO GRANDE|
|52|ADUANA ROSARIO|
|53|ADUANA SALTA|
|54|ADUANA SAN JAVIER|
|55|ADUANA SAN JUAN|
|57|ADUANA SAN LORENZO|
|58|ADUANA SAN MARTIN DE LOS ANDES|
|59|ADUANA SAN NICOLAS|
|60|ADUANA SAN PEDRO|
|61|ADUANA SANTA CRUZ|
|62|ADUANA SANTA FE|
|66|ADUANA TINOGASTA|
|67|ADUANA USHUAIA|
|69|ADUANA VILLA CONSTITUCION|
|73|ADUANA DE EZEIZA|
|74|ADUANA TUCUMAN|
|75|ADUANA NEUQUEN|



|COD. ADUANA|DESCRIPCIÓN DE LA ADUANA|
|---|---|
|76|ADUANA ORAN|
|78|ADUANA SAN RAFAEL|
|79|ADUANA LA RIOJA|
|80|ADUANA SAN ANTONIO OESTE|
|82|ADUANA BERNARDO DE IRIGOYEN|
|83|ADUANA SAN LUIS|
|84|ADUANA SANTO TOME|
|85|ADUANA VILLA REGINA|
|86|ADUANA OBERÁ|
|87|ADUANA CALETA OLIVIA|
|88|ADUANA GENERAL DEHEZA|
|89|ADUANA SANTIAGO DEL ESTERO|
|90|ADUANA GENERAL PICO|
|91|ADUANA BUENOS AIRES NORTE|
|92|ADUANA BUENOS AIRES SUR|
|93|ADUANA DE RAFAELA|
|258|ZONA FRANCA GENERAL PICO|
|266|Z.F. CORONEL ROSALES|
|267|ZONA FRANCA CONCEPCIÓN DEL URUGUAY|
|268|ZONA FRANCA VILLA CONSTITUCIÓN|
|269|ZONA FRANCA PUERTO GALVÁN|
|800|ADUANA DE BUENOS AIRES|
|999|ADUANA EXCEPCIÓN|



