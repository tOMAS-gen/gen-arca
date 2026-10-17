---
source_pdf: WSLSP__manual_wslsp_1.7.pdf
pages: 129
---

> **Fuente original:** [WSLSP__manual_wslsp_1.7.pdf](../../assets/pdf/WSLSP__manual_wslsp_1.7.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/WSLSP__manual_wslsp_1.7.pdf-0001-00.png)


# **Liquidación Sector Pecuario** 

**Web Service LspService** 

**Versión 1.7** 

24/05/2018 

Manual para el Desarrollador 


![](images/WSLSP__manual_wslsp_1.7.pdf-0002-00.png)


#### **Índice** 

|1 Introducción.......................................................................................................................5|
|---|
|1.1 Objetivo.......................................................................................................................5|
|1.2 Alcance.......................................................................................................................5<br>|
|1.3 Tratamiento de puntos de venta, tipo y númerodecomprobante................................5|
|1.4 Manejo detransaccionesfallidas..................................................................................7|
|1.5 DatosdePrueba...........................................................................................................7|
|2 WebService......................................................................................................................10<br>|
|2.1 Sitio de consulta y canaldeatención.........................................................................10<br>|
|2.2 URLs.........................................................................................................................10<br>|
|2.3 Autenticación............................................................................................................11<br>|
|2.4 TratamientodeErrores...............................................................................................11|
|2.5 MetadataResponse...................................................................................................13|
|2.6 Archivos PDF como parte delarespuesta.................................................................13<br>|
|2.7 Métodos....................................................................................................................14<br>|
|2<br>.7.1 Verificacióndelservicio.......................................................................................14|
|2.7.1.1 Solicitud......................................................................................................14|
|2.7.1.2 Respuesta..................................................................................................14|
|2.7.1.3 Ejemplos.....................................................................................................14|
|2<br>.7.2 Consultadeprovincias........................................................................................15|
|2.7.2.1 Solicitud......................................................................................................15|
|2.7.2.2 Respuesta..................................................................................................15|
|2.7.2.3 Ejemplos.....................................................................................................15<br>|
|2<br>.7.3 Consulta de localidadesporprovincia.................................................................18|
|2.7.3.1 Solicitud......................................................................................................18|
|2.7.3.2 Respuesta..................................................................................................18|
|2.7.3.3 Ejemplos.....................................................................................................19|
|2<br>.7.4 Consulta de puntosdeventa...............................................................................20<br>|
|2.7.4.1 Solicitud......................................................................................................20<br>|
|2.7.4.2 Respuesta..................................................................................................20|
|2.7.4.3 Ejemplos.....................................................................................................21|
|2<br>.7.5 Consultar último número de comprobante por puntodeventa...........................22|
|2.7.5.1 Solicitud......................................................................................................22|
|2.7.5.2 Respuesta..................................................................................................22|
|2.7.5.3 Ejemplos.....................................................................................................23|
|2<br>.7.6 ConsultarTiposdeOperaciones..........................................................................23|
|2.7.6.1 Solicitud......................................................................................................23|
|2.7.6.2 Respuesta..................................................................................................24|
|2.7.6.3 Ejemplos.....................................................................................................24|
|2<br><br>.7.7 ConsultarTiposdeComprobantes.......................................................................26|
|2.7.7.1 Solicitud......................................................................................................26|
|2.7.7.2 Respuesta..................................................................................................26|
|2.7.7.3 Ejemplos.....................................................................................................27|
|2<br>.7.8 ConsultarTiposdeLiquidaciones.........................................................................28|
|2.7.8.1 Solicitud......................................................................................................28|
|2.7.8.2 Respuesta..................................................................................................28|
|2.7.8.3 Ejemplos.....................................................................................................29|



```
2
```

|2.7.9 ConsultarCaracteres(emisor/receptor)..............................................................30|
|---|
|2.7.9.1 Solicitud......................................................................................................30|
|2<br>.7.9.2 Respuesta..................................................................................................30|
|2<br>.7.9.3 Ejemplos.....................................................................................................31<br><br>|
|2<br>.7.10 Consultar Categorías.......................................................................................32<br>|
|2.7.10.1 Solicitud....................................................................................................32<br>|
|2.7.10.2 Respuesta................................................................................................33<br>|
|2.7.10.3 Ejemplos...................................................................................................33<br>|
|2<br>.7.11 Consultar Motivos............................................................................................37|
|2.7.11.1 Solicitud....................................................................................................37<br>|
|2.7.11.2 Respuesta................................................................................................38|
|2.7.11.3 Ejemplos...................................................................................................38|
|2<br>.7.12 Consultar Razas..............................................................................................39|
|2.7.12.1 Solicitud....................................................................................................39|
|2.7.12.2 Respuesta................................................................................................40|
|2.7.12.3 Ejemplos...................................................................................................40|
|2<br>.7.13 Consultar Cortes..............................................................................................45|
|2.7.13.1 Solicitud....................................................................................................45|
|2.7.13.2 Respuesta................................................................................................45|
|2.7.13.3 Ejemplos...................................................................................................46|
|2<br>.7.14 ConsultarTiposdeGastos.................................................................................58|
|2.7.14.1 Solicitud....................................................................................................58|
|2.7.14.2 Respuesta................................................................................................58|
|2.7.14.3 Ejemplos...................................................................................................59|
|2<br>.7.15 ConsultarTiposdeTributos................................................................................60|
|2.7.15.1 Solicitud....................................................................................................60|
|2.7.15.2 Respuesta................................................................................................61|
|2.7.15.3 Ejemplos...................................................................................................61|
|2<br>.7.16 Generación de liquidación y obtencióndel CAE..............................................64|
|2.7.16.1 Solicitud....................................................................................................64|
|2.7.16.2 Respuesta................................................................................................67|
|2.7.16.3 Ejemplos...................................................................................................69|
|2<br>.7.17 Consultar una liquidación por númerodecomprobante....................................79|
|2.7.17.1 Solicitud....................................................................................................80|
|2.7.17.2 Respuesta................................................................................................80|
|2.7.17.3 Ejemplos...................................................................................................80|
|2<br>.7.18 Ajustedeliquidación..........................................................................................82|
|2.7.18.1 Solicitud....................................................................................................83|
|2.7.18.2 Respuesta................................................................................................85|
|2.7.18.3 Ejemplos...................................................................................................85|
|3<br>Definiciones deTiposdeDatos..........................................................................................90|
|3<br>.1 TiposdeDatosSimples...............................................................................................90|
|3<br><br>.2 TiposdeDatosComplejos...........................................................................................93|
|4<br>Anexos...........................................................................................................................112|
|4.1 Relaciones según operación, tipo de comprobanteyliquidación.............................112|
|4.2 Relaciones según operaciónycaracteres................................................................112|
|4.3 Relaciones según comprobantes y situación frentealIVA.......................................113|
|4.4 Cálculosrealizados..................................................................................................114|
|4.4.1 Cálculos porítem..............................................................................................114|
|4.4.1.1 Liquidación porcabeza.............................................................................114|



```
3
```

|4<br>.4.1.2 Liquidación porKiloVivo............................................................................114|
|---|
|4<br>.4.1.3 Liquidación por Kilo deCarne...................................................................114|
|4.4.1.4 LiquidaciónporCorte.................................................................................115|
|4.4.2 Gastos.............................................................................................................115|
|4.4.3 Tributos............................................................................................................115|
|4.4.4 Resumenimportetotales...................................................................................115<br>|
|4.5 Manejo de saldos disponibles en Liquidaciones de Compra, Cuenta|
|deVentayLíquido Producto (Hacienda) –ComprobantesAsociados..............................116|
|.6 Informe de alicuota deIVAy conformación de importes según tipo decomprobante<br>......................................................................................................................................1204.<br>4<br>.|
|7Validaciones/erroresdeNegocio...........................................................................120|
|4.8 Aclaracionesydefiniciones.......................................................................................125|
|4.9 Abreviaturas............................................................................................................125<br>|
|4.10 HistóricodeModificaciones....................................................................................125|
|4.10.1Versión1.1(18/01/2017)..................................................................................125|
|4.10.2Versión1.2(22/02/2017)..................................................................................125|
|4.10.3Versión1.3(10/04/2017)..................................................................................126|
|4.10.4Versión1.4(22/06/2017)..................................................................................127|
|4.10.5Versión1.4.1 (30/06/2017)..............................................................................127|
|4.10.6Versión1.5(07/08/2017)..................................................................................127|
|4.10.7Versión1.6(31/08/2017)..................................................................................128|
|4.10.8Versión1.7(24/05/2018)..................................................................................128|
|Índice de Tablas|
|1.5Tabla 1: Datos de prueba: CUITs receptores...................................................................8|
|1.5Tabla 2: Datos de prueba: CUITs para autorizados..........................................................8|
|1.5Tabla 3: CUITs – N° RUCA, receptores caracteres 4 y 9.................................................9|
|1.5Tabla 4: Números de Planta Frigorífico............................................................................9|
|1.5Tabla 5: Sujetos No Categorizados..................................................................................9|
|2.2Tabla 6: URLs de Testing y Producción del Web Service...............................................10|
|3.1Tabla 7: Tipos de Datos Simples....................................................................................93|
|3.2Tabla 8: Tipos de Datos Complejos..............................................................................112|
|4.1Tabla 9: Relaciones según tipo de operación..............................................................112|
|4.2Tabla 10: Relaciones según operación y caracteres....................................................113|
|4.3Tabla 11: Relaciones según tipos de comprobante y situación frente al IVA del<br>emisor/receptor.................................................................................................................113|
|4.4.1.1 Tabla 12: Cálculos por ítem liquidación 1 - Por Cabeza.........................................114|
|4.4.1.2 Tabla 13: Cálculos por ítem liquidación 2 - Por Kilo Vivo.......................................114|
|4.4.1.3 Tabla 14: Cálculos por ítem liquidación 3 - Por Kilo de Carne...............................115|
|4.4.1.4 Tabla 15: Cálculos por ítem liquidación 5 - Por Corte............................................115|
|4.6Tabla 16: Informe de IVA e importes según tipo de comprobante................................120|
|4.7Tabla 17: Código y descripción de errores / validaciones............................................125|



```
4
```


![](images/WSLSP__manual_wslsp_1.7.pdf-0005-00.png)


## **1 Introducción** 

### **1.1 Objetivo** 

El objetivo del presente documento es brindar la información necesaria para desarrollar un cliente del WS (Web Services – Servicios Web) Liquidación Sector Pecuario. 

### **1.2 Alcance** 

Comprende desde la definición del WSDL hasta las validaciones de negocio que realizará cada servicio. 

En resumen, se pueden llevar a cabo las siguientes operaciones: 

- Generación de una liquidación y obtención del CAE (Código de Autorización Electrónico). 

- Consultas: 

   - Liquidaciones por número de comprobante. 

   - Puntos de Venta y último número de comprobante por punto de venta. 

   - Listado de provincias y localidades por provincia. 

   - Tipos de comprobantes y liquidaciones. 

   - Operaciones permitidas, carácter emisor/receptor, categorías, motivos, razas, cortes, gastos y tributos. 

   - Gastos y tributos. 

### **1.3 Tratamiento de puntos de venta, tipo y número de comprobante** 

Los puntos de venta a utilizar para este servicio, deben estar habilitados y asociados a los siguientes sistemas: 

- **Inscriptos en IVA** : 

   - Régimen General: RECE para aplicativo y Web Services. 

   - Codificación Productos: Codificación de producto – Web Services. 

- **Exentos** : 

   - Régimen General: Factura Electrónica – Exento en IVA – Web Services. 

- **Monotributo** : 

   - Régimen General: Factura Electrónica – Monotributo – Web Services. 

```
5
```

Los campos punto de venta <puntoVenta>, tipo de comprobante <tipoComprobante> y número de comprobante <nroComprobante> identifica de forma única a una solicitud de CAE autorizada. 

El punto de venta permite que cada cliente del webservice, identifique los puestos por los que emitirá solicitudes de autorización. Estos pueden ser o no correlativos. El número de comprobante es un número secuencial ascendente en uno por CUIT, punto de venta y tipo de comprobante. 

Tanto el punto de venta como el número de comprobante deben ser informados y administrados por el cliente del webservices. Asimismo se recomienda llevar registro del punto de venta, tipo y número de comprobante utilizado en cada requerimiento. 

Cuando se envía la primera liquidación a autorizar para un punto de venta, por ej. el número 2, y un tipo de comprobante por ej. el 180, el número de comprobante deberá ser igual a 1. Si el requerimiento resulta autorizado, es decir que se otorga CAE, cuando se envíe el próximo requerimiento se deberá enviar el valor 2 para número de comprobante y así sucesivamente... 3, 4, 5, 6, etc, siempre que se mantenga el mismo punto de venta y tipo de comprobante. 

En el caso que se requiera enviar una primera solicitud desde el mismo punto de venta número 2 pero con un tipo de comprobante, por ej. el número 183, el número de comprobante deberá ser igual a 1. 

En el caso que se envíe la solicitud con número de comprobante 2 y esta fuese rechazada, el número de comprobante a utilizar para el mismo punto de venta y tipo de comprobante en la próxima solicitud de autorización deberá ser el mismo (es decir el número 2) dado que la solicitud no fue autorizada. 

El punto de venta, junto al tipo y número de comprobante se pueden utilizar para recuperar los datos de una liquidación mediante el método consultarLiquidacionPorNroComprobante. 

Además, para recuperar el último número de comprobante utilizado para una liquidación o ajuste según el punto de venta y tipo de comprobante, se puede utilizar el método consultarUltimoNroComprobantePorPtoVta. El próximo número de comprobante a utilizar debe ser el valor retornado por el método + 1. 

En todos los casos, si se informa una combinación incorrecta de los campos <puntoVenta>, <tipoComprobante> y <nroComprobante>, el servicio responderá con el mensaje de error 1009 (N° de comprobante incorrecto para el tipo de comprobante y punto de venta ingresados). 

```
6
```

### **1.4 Manejo de transacciones fallidas** 

Si no se obtiene respuesta luego de la invocación de un método, puede haber ocurrido un error de comunicación (corte de conexión, timeout, etc.) De ser así puede ocurrir que la solicitud no llegue a los servidores de ARCA o que llegue y se emita una respuesta pero la misma no llegue al cliente. 

Si se invoca el método de generación de liquidación y no se obtiene respuesta, se deberá consultar cual fue la última liquidación informada y aprobada. La última liquidación se determina por medio del último número de comprobante registrado en las bases para un determinado punto de venta y tipo de comprobante. 

### **1.5 Datos de Prueba** 

Con el objeto de facilitar las pruebas a realizar por los contribuyentes, se han creado las siguientes CUITs genéricas, a los fines que puedan ser utilizadas exclusivamente en el rol de Receptores. 

Asímismo, las validaciones correspondientes a los roles emisores, no serán efectuadas en el ambiente de testing/homologación. Por dicho motivo, en las respuestas al método generar liquidaciones, en el ítem situacionIVA del emisor, siempre se indicará independientemente de la condición real frente al IVA lo siguiente: 

- Comprobantes tipo A y B: RI 

###### • Comprobantes Tipo C: MO 

|**CUIT**|**Denominación**|**Carácter**|**Impuesto**|**CUIT**<br>**autorizado**|
|---|---|---|---|---|
|2<br>0160000024|Productor/criador|1 / 100|IVA||
|2<br>0160000032|Productor/criador|1 / 100|EXENTO||
|2<br>0160000067|Productor/criador|1 / 100|MONOTRIBUTO||
|2<br>0160000083|Feed lots|2|IVA||
|2<br>0160000105|Feed lots|2|EXENTO||
|2<br>0160000113|Feed lots|2|MONOTRIBUTO||
|2<br>0160000121|Invernador|3 / 101|IVA||
|2<br>3160000139|Invernador|3 / 101|EXENTO||
|2<br>0160000148|Invernador|3 / 101|MONOTRIBUTO||
|3<br>0160000011|Establecimientos<br>faenadores y/o<br>frigorífico|4 / 102|IVA|20160000261|
|20160000156|Establecimientos<br>faenadores y/o<br>frigorífico|4 / 102|EXENTO|20160000326|



```
7
```

|**CUIT**|**Denominación**|**Carácter**|**Impuesto**|**CUIT**<br>**autorizado**|
|---|---|---|---|---|
|20160000180|Establecimientos<br>faenadores y/o<br>frigorífico|4 / 102|MONOTRIBUTO|23160000279|
|20160000199|Matarifes<br>abastecedores y<br>carniceros y otros<br>usuarios de faena|9 / 103|IVA|20160000261|
|0160000210<br>2|Matarifes<br>abastecedores y<br>carniceros y otros<br>usuarios de faena|9 / 103|EXENTO|20160000326|
|0160000253<br>2|Matarifes<br>abastecedores y<br>carniceros y otros<br>usuarios de faena|9 / 103|MONOTRIBUTO|23160000279|
|2<br>0170000022|Productor RIVA sin<br>CBU con Registro|1 / 100|IVA||
|2<br>0170000030|Productor RIVA con<br>CBU con Registro|1 / 100|IVA||
|2<br>0170000065|Productor RIVA con<br>CBU sin Registro||IVA||
|2<br>0170000138|Matarife RIVA sin<br>CBU con Registro|4 / 102|IVA||
|2<br>0170000189|Matarife RIVA con<br>CBU con Registro|4 / 102|IVA||
|2<br>0170000197|Matarife RIVA con<br>CBU sin Registro||IVA||



_Tabla 1: Datos de prueba: CUITs receptores._ 

Las CUITs autorizadas para los caracteres 4 / 102 y 9 /103 son: 

|**CUIT**|**Denominación**|
|---|---|
|20160000261|CUIT para autorizados|
|20160000326|CUIT para autorizados|
|23160000279|CUIT para autorizados|



_Tabla 2: Datos de prueba: CUITs para autorizados._ 

Para las cuits receptoras identificadas con los caracteres 4 / 102 y 9 /103 la asignación de nros RUCA/Codigo Operador es la siguiente: 

|**CUIT**|**Denominación**|**N° de RUCA**|
|---|---|---|
|0160000011<br>3|Establecimientos faenadores y/o frigorífico|1011|



```
8
```

|20160000156|Establecimientos faenadores y/o frigorífico|1156|
|---|---|---|
|0160000180<br>2|Establecimientos faenadores y/o frigorífico|1180|
|20160000199|Matarifes abastecedores y carniceros y otros<br>usuarios de faena|1199|
|20160000210|Matarifes abastecedores y carniceros y otros<br>usuarios de faena|1210|
|20160000253|Matarifes abastecedores y carniceros y otros<br>usuarios de faena|1253|
|20160000083|Feed lots|1083|
|20160000105|Feed lots|1105|
|20160000113|Feed lots|1113|
|20170000138|Matarife RIVA sin CBU con Registro|1138|
|20170000189|Matarife RIVA con CBU con Registro|1189|
|20170000197|Matarife RIVA con CBU sin Registro|1197|



Tabla 3: CUITs – N° RUCA, receptores caracteres 4 / 102 y 9 / 103. Para envío de datos del campo frigorífico: 

|**Cuit con Nro de Planta Frigorífico**|**Nro de Planta Frigorífico**|
|---|---|
|30160000011|1|
|20160000156|1|
|20160000199|1|



_Tabla 4: Números de Planta Frigorífico_ 

CUITs receptoras de sujetos no categorizados para la aplicación de Retenciones IVA y Ganancias RG 2616/2009: 

|**Sujetos No Categorizados**|**Nro de Planta Frigorífico**|
|---|---|
|20170000243|CUIT No inscripto/activo en IVA ni Ganancias ni<br>adherido al Monotributo.|
|20170000286|CUIL.|



_Tabla 5: Sujetos No Categorizados_ 

Con respecto a los puntos de venta, en homologación se podrán utilizar cualquier nro de punto de venta, ya que no será validado la existencia de los mismos. Por dicho motivo, la ejecución del método consultarPuntosVenta no devolverá datos en 

```
9
```

###### su respuesta: 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> `<S:Body>` <ns2:ConsultarPuntosVentaResp xmlns:ns2="http://serviciosjava.arca.gob.ar/wslsp/"> `<respuesta> <metadata> <servidor>vivaldi</servidor> <fechaHora>2016-11-22T09:39:44</fechaHora> </metadata> </respuesta> </ns2:ConsultarPuntosVentaResp> </S:Body> </S:Envelope>` 

## **2 Web Service** 

### **2.1 Sitio de consulta y canal de atención** 

Para consultas acerca de la arquitectura de Web Services, autenticación y autorización dirigirse a <u>http://www.arca.gob.ar/ws/.</u> 

Las consultas sobre aspectos técnicos del WS deberán ser remitidas a la cuenta <u>sri@arca.gob.ar.</u> Para su mejor tratamiento, se solicita detallar en el asunto la denominación del WS y ambiente de que se trate (Producción y Homologación), como así también adjuntar _request_ y _response_ . 

Para consultas propias del negocio o normativas, contactarse mediante el sitio <u>www.arca.gob.ar/consultas.</u> 

### **2.2 URLs** 

|**Descripción**|**URL**|
|---|---|
|Conexión al servicio en ambiente<br>de _Testing_|https://fwshomo.arca.gov.ar/wslsp/LspService|
|Visualización WSDL en _Testing_|https://fwshomo.arca.gov.ar/wslsp/LspService?wsdl|
|Conexión al servicio en ambiente<br>de Producción|https://serviciosjava.arca.gob.ar/wslsp/LspService|
|Visualización WSDL en<br>Producción|https://serviciosjava.arca.gob.ar/wslsp/LspService?<br>wsdl|



_Tabla 6: URLs de Testing y Producción del Web Service_ 

```
10
```

### **2.3 Autenticación** 

Para la utilización de los métodos<sup>1</sup> del WS se debe enviar, en cada solicitud, la información obtenida del WSAA (Web Service de Autenticación y Autorización), mediante el siguiente esquema: 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `>` 

```
<soapenv:Header/>
<soapenv:Body>
...
<auth>
<token>?</token>
<sign>?</sign>
<cuit>?</cuit>
</auth>
...
</soapenv:Body>
</soapenv:Envelope>
```

El campo <auth> es del tipo complejo Auth. 

**Nota:** el token debe solicitarse para el servicio **wslsp** . 

### **2.4 Tratamiento de Errores** 

Los errores son informados en la respuesta o _response_ cuando se detectan fallas de distinta índole; sean producidos por el cliente en el armado de la solicitud o bien errores del lado del servidor en el procesamiento de los datos. 

Los mismos (a excepción de los errores excluyentes) se definen en el _response_ con una estructura de tipo <código> y <descripción>: 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:TipoResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> ... <errores> <error> <codigo>código error 1</codigo> <descripcion>descripción error 1</descripcion> </error> <error> <codigo>código error 2</codigo> <descripcion>descripción error 2</descripcion> </error> ... <error> <codigo>código error n</codigo> <descripcion>descripción error n</descripcion> </error> </errores> ... </respuesta>` 

1A exepción del método _dummy_ que se describe en secciones posteriores. 

```
11
```

```
</ns2:TipoResp>
</S:Body>
</S:Envelope>
```

Se pueden distinguir los siguientes tipos de errores: 

- de **Formato** : Son aquellos en el armado de la solicitud o _request_ ; esquema incompleto, error de tipo de dato (por ej. enviar una cadena de caracteres en un campo numérico) y orden incorrecto en los elementos de la solicitud. Algunos ejemplos de estos errores son: 

|**Código**|**Descripción**|
|---|---|
|cvc-type.3.1.3|El valor 'xxxxx' del elemento 'periodo' no es<br>válido.|
|cvc-complex-type.2.4.a|Se encontró contenido inválido en el<br>elemento<br>{periodo}'.<br>'puntoVenta'.<br>Se<br>espera<br>'|
|cvc-datatype-valid.1.2.1|'e1' no es un valor válido para 'integer'.|



- **Internos** : Originados por problemas de infraestructura en el lado del servidor. Los posibles errores de este tipo son: 

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**500**|Error general de aplicación.|Rechazada|
|**50**<br>**5**|Error al generar el archivo pdf.|Aceptada|



- de **Negocio** : Originados por validaciones lógicas del negocio. Consulte el Anexo <u>Validaciones de Negocio</u> para las definiciones de estos errores. 

- **Excepcionales** : Los errores excepcionales poseen una estructura de diferente siendo englobados en la etiqueta <S:Fault>: 

> `<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <S:Fault xmlns:ns4=` _"http://www.w3.org/2003/05/soap-envelope"_ `> <faultcode>S:Client</faultcode>` 

> `<faultstring>No se puede crear el mensaje SOAP debido a la excepción: error de lectura XML: com.ctc.wstx.exc.WstxEOFException: EOF inesperado; se esperaba un tag de cierre para el elemento <soapenv:Envelope> en [fila,columna {origen-desconocido}]:[2,3]` 

> `</faultstring>` 

> `</S:Fault> </S:Body> </S:Envelope>` 

```
12
```

Algunos errores son excluyentes, es decir, invalidan la solicitud y se produce un rechazo de la operación que se intenta realizar. Otros errores son admitidos y no cancelan la operación. 

### **2.5 Metadata Response** 

Cada respuesta contiene información adicional para identificar el equipo y fecha y hora del proceso de la solicitud (ver Metadata). 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:TipoResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> ... <metadata> <servidor>?</servidor> <fechaHora>?</fechaHora> </metadata> </respuesta> </ns2:TipoResp> </S:Body> </S:Envelope>` 

### **2.6 Archivos PDF como parte de la respuesta** 

Algunos métodos retornan el detalle de la liquidación en formato pdf, el mismo archivo que se imprime por la aplicación web. La Información se retorna en una etiqueta <pdf> con datos binarios<sup>2</sup> . 

```
LspPortTypeport=newLspServiceLocator().getLspEndPoint();
ConsultarLiquidacionPorNroComprobanteRequestreq=new
ConsultarLiquidacionPorNroComprobanteRequest();
req.setAuth(newAuth(“token”,“sign”,cuit));
ConsultarLiquidacionPorNroComprobanteSolicitudsol=new
ConsultarLiquidacionPorNroComprobanteSolicitud();
sol.setPuntoVenta(1000);
sol.setTipoComprobante(189);
sol.setNroComprobante(1000);
req.setSolicitud(sol);
LiquidacionDetalleRespuestaresp=
port.consultarLiquidacionPorCae(req).getRespuesta();
byte[]pdf=resp.getPdf();
FileOutputStreamout=newFileOutputStream("/dir/lspLiquidacion.pdf");
out.write(pdf);
out.close();
```

Los errores, por motivos de infraestructura, producidos en la generación de archivos pdf son informados mediante el error 550. Al menos que se indique lo contrario, estos errores no afectan la aceptación de la operación realizada. Como consecuencia, se generará la respuesta esperada pero sin el campo <pdf></pdf> 

2 El campo <pdf> contiene información en formato binario base 64: Caracteres de A hasta Z (minúscula y mayúscula), los signos (“+”), (“/”), (“=”) y espacios en blanco. En Java este tipo de datos se representa por un arreglo de bytes, byte[]. 

```
13
```

y además, en el campo <errores></errores> se informará el citado error. 

### **2.7 Métodos** 

#### **2.7.1** **<mark>Verificación del servicio</mark>** 

**Nombre método:** dummy 

**Descripción:** El método _dummy_ verifica el estado y la disponibilidad de los elementos principales del servicio (aplicación, autenticación y base de datos). 

##### **2.7.1.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <soapenv:Header/> <soapenv:Body/> </soapenv:Envelope>` 

##### **2.7.1.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:dummyResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <appserver>?</appserver> <authserver>?</authserver> <dbserver>?</dbserver> </respuesta> </ns2:dummyResp> </S:Body> </S:Envelope>` 

Donde <DummyResp> es del tipo DummyResponse y contiene la etiqueta <respuesta> del tipo DummyRespuesta. 

##### **2.7.1.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <soapenv:Header/> <soapenv:Body/> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:DummyResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <appserver>OK</appserver> <authserver>OK</authserver> <dbserver>OK</dbserver> </respuesta> </ns2:DummyResp>` 

```
14
```

```
</S:Body>
</S:Envelope>
```

#### **2.7.2** **<mark>Consulta de provincias</mark>** 

**Nombre método** : consultarProvincias 

**Descripción:** Retorna un listado con el código y descripción de todas las provincias. 

##### **2.7.2.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarProvinciasReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarProvinciasReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarProvinciasReq> es del tipo ConsultarProvinciasRequest que engloba un único elemento <auth> del tipo Auth. 

##### **2.7.2.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarProvinciasResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!--Zero or more repetitions:--> <provincia> <codigo>?</codigo> <descripcion>?</descripcion> </provincia> </respuesta> </ns2:ConsultarProvinciasResp> </S:Body> </S:Envelope>` 

Donde <ConsultarProvinciasResp> es del tipo ConsultarProvinciasResponse y contiene la etiqueta <respuesta> del tipo ConsultarProvinciasRespuesta. 

###### **2.7.2.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `>` 

```
15
```

```
<soapenv:Header/>
<soapenv:Body>
<wsl:ConsultarProvinciasReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>11111111111</cuit>
</auth>
</wsl:ConsultarProvinciasReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarProvinciasResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <provincia> <codigo>1</codigo> <descripcion>BUENOS AIRES</descripcion> </provincia> <provincia> <codigo>2</codigo> <descripcion>CATAMARCA</descripcion> </provincia> <provincia> <codigo>3</codigo> <descripcion>CORDOBA</descripcion> </provincia> <provincia> <codigo>4</codigo> <descripcion>CORRIENTES</descripcion> </provincia> <provincia> <codigo>5</codigo> <descripcion>ENTRE RIOS</descripcion> </provincia> <provincia> <codigo>0</codigo> <descripcion>CAP.FEDERAL</descripcion> </provincia> <provincia> <codigo>6</codigo> <descripcion>JUJUY</descripcion> </provincia> <provincia> <codigo>7</codigo> <descripcion>MENDOZA</descripcion> </provincia> <provincia> <codigo>8</codigo> <descripcion>LA RIOJA</descripcion> </provincia> <provincia> <codigo>9</codigo> <descripcion>SALTA</descripcion> </provincia> <provincia>` 

```
16
```

```
<codigo>10</codigo>
<descripcion>SANJUAN</descripcion>
</provincia>
<provincia>
<codigo>11</codigo>
<descripcion>SANLUIS</descripcion>
</provincia>
<provincia>
<codigo>12</codigo>
<descripcion>SANTAFE</descripcion>
</provincia>
<provincia>
<codigo>13</codigo>
<descripcion>SGO.DELESTERO</descripcion>
</provincia>
<provincia>
<codigo>14</codigo>
<descripcion>TUCUMAN</descripcion>
</provincia>
<provincia>
<codigo>16</codigo>
<descripcion>CHACO</descripcion>
</provincia>
<provincia>
<codigo>17</codigo>
<descripcion>CHUBUT</descripcion>
</provincia>
<provincia>
<codigo>18</codigo>
<descripcion>FORMOSA</descripcion>
</provincia>
<provincia>
<codigo>19</codigo>
<descripcion>MISIONES</descripcion>
</provincia>
<provincia>
<codigo>20</codigo>
<descripcion>NEUQUEN</descripcion>
</provincia>
<provincia>
<codigo>21</codigo>
<descripcion>LAPAMPA</descripcion>
</provincia>
<provincia>
<codigo>22</codigo>
<descripcion>RIONEGRO</descripcion>
</provincia>
<provincia>
<codigo>23</codigo>
<descripcion>SANTACRUZ</descripcion>
</provincia>
<provincia>
<codigo>24</codigo>
<descripcion>TIER.DELFUEGO</descripcion>
</provincia>
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2016-11-17T12:00:39</fechaHora>
</metadata>
```

```
17
```

```
</respuesta>
</ns2:ConsultarProvinciasResp>
</S:Body>
</S:Envelope>
```

#### **2.7.3** **<mark>Consulta de localidades por provincia</mark>** 

**Nombre método** : consultarLocalidadesPorProvincia 

**Descripción:** Retorna un listado con el código y descripción de todas las localidades pertenecientes a la provincia indicada como parámetro. 

##### **2.7.3.1 Solicitud** 

###### **Esquema** 

El método recibe un único elemento <ConsultarLocalidadesPorProvinciaReq> del tipo ConsultarLocalidadesPorProvinciaRequest que engloba dos elementos: 

- <auth>: Del tipo complejo Auth que contiene datos de autenticación y autorización. 

- <solicitud>: Del tipo complejo ConsultarLocalidadesPorProvinciaSolicitud y contiene datos propios del método (en este caso, el código de provincia de la cual se desean filtrar las localidades). 

El esquema <auth> <solicitud> es similar para todos los métodos del WS, variando el tipo de la etiqueta <solicitud> según el método. 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header /> <soapenv:Body> <wsl:ConsultarLocalidadesPorProvinciaReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> <solicitud> <codProvincia>?</codProvincia> </solicitud> </wsl:ConsultarLocalidadesPorProvinciaReq> </soapenv:Body> </soapenv:Envelope>` 

##### **2.7.3.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2: ConsultarLocalidadesPorProvinciaResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!--Zero or more repetitions:--> <localidad> <codigo>?</codigo>` 

```
18
```

```
<descripcion>?</descripcion>
</localidad>
</respuesta>
</ns2:ConsultarLocalidadesPorProvinciaResp>
</S:Body>
</S:Envelope>
```

Donde <ConsultarLocalidadesPorProvinciaResp> es del tipo ConsultarLocalidadesPorProvinciaResponse y contiene la etiqueta <respuesta> del tipo ConsultarLocalidadesPorProvinciaRespuesta. 

###### **2.7.3.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header /> <soapenv:Body> <wsl:ConsultarLocalidadesPorProvinciaReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> <solicitud> <codProvincia>1</codProvincia> </solicitud> </wsl:ConsultarLocalidadesPorProvinciaReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarLocalidadesPorProvinciaResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <localidad> <codigo>79</codigo> <descripcion>ACHALCO</descripcion> </localidad> <localidad> <codigo>82</codigo> <descripcion>ACHERAL</descripcion> </localidad> <localidad> <codigo>87</codigo> <descripcion>ACONQUIJA</descripcion> </localidad> <localidad> <codigo>90</codigo> <descripcion>ACOSTILLA</descripcion> </localidad> <localidad> <codigo>100</codigo> <descripcion>ADOLFO E CARRANZA</descripcion> </localidad>` 

```
19
```

```
<localidad>
<codigo>116</codigo>
<descripcion>AGUAAMARILLALA
HOYADA</descripcion>
</localidad>
<localidad>
<codigo>117</codigo>
<descripcion>AGUAAMARILLAPTADE
BALASTO</descripcion>
</localidad>
<localidad>
<codigo>127</codigo>
<descripcion>AGUACOLORADA</descripcion>
</localidad>
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2016-11-17T12:00:39</fechaHora>
</metadata>
</respuesta>
</ns2:ConsultarLocalidadesPorProvinciaResp>
</S:Body>
</S:Envelope>
```

#### **2.7.4** **<mark>Consulta de puntos de venta</mark>** 

**Nombre método** : consultarPuntosVenta 

**Descripción:** Retorna un listado de los puntos de ventas autorizados para la utilización de WS. 

##### **2.7.4.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarPuntosVentaReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarPuntosVentaReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarPuntosVentaReq> es del tipo ConsultarPuntosVentaRequest que engloba un único elemento <auth> del tipo Auth. 

##### **2.7.4.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarPuntosVentaResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `>` 

```
20
```

```
<respuesta>
<!--Zeroormorerepetitions:-->
<puntoVenta>
<codigo>?</codigo>
<descripcion>?</descripcion>
</puntoVenta>
</respuesta>
</ns2:ConsultarPuntosVentaResp>
</S:Body>
</S:Envelope>
```

Donde <ConsultarPuntosVentaResp> es del tipo ConsultarPuntosVentaResponsey contiene la etiqueta <respuesta> del tipo ConsultarPuntosVentaRespuesta. 

##### **2.7.4.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarPuntosVentaReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarPuntosVentaReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarPuntosVentaResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <puntoVenta> <codigo>1564</codigo> <descripcion>RODRIGUEZ PEÑA 2900 - MAIPU - MENDOZA</descripcion> </puntoVenta> <puntoVenta> <codigo>2588</codigo> <descripcion>RODRIGUEZ PEÑA 2900 - MAIPU - MENDOZA</descripcion> </puntoVenta> <puntoVenta> <codigo>2589</codigo> <descripcion>ALVAREZ 3045 - MAIPU - MENDOZA</descripcion> </puntoVenta> <metadata> <servidor>pecuaria-ws-desa</servidor> <fechaHora>2016-11-17T12:00:39</fechaHora> </metadata> </respuesta> </ns2:ConsultarPuntosVentaResp> </S:Body> </S:Envelope>` 

```
21
```

#### **2.7.5 Consultar último número de comprobante por punto de venta** 

**Nombre método** : consultarUltimoNroComprobantePorPtoVta 

**Descripción:** Retorna el último número de comprobante según el punto de venta y tipo de comprobante. 

##### **2.7.5.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarUltimoNroComprobantePorPtoVtaReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> <solicitud> <puntoVenta>?</puntoVenta> <tipoComprobante>?</tipoComprobante> </solicitud> </wsl:ConsultarUltimoNroComprobantePorPtoVtaReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarUltimoNroComprobantePorPtoVtaReq> es del tipo ConsultarUltimoNroComprobantePorPtoVtaRequest que engloba los elementos <auth> y <solicitud> de los tipos Auth y ConsultarUltNroComprobantePorPtoVtaSolicitud respectivamente. 

##### **2.7.5.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarUltimoNroComprobantePorPtoVtaResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <nroComprobante>?</nroComprobante> </respuesta> </ns2:ConsultarUltimoNroComprobantePorPtoVtaResp> </S:Body> </S:Envelope>` 

Donde <ConsultarUltimoNroComprobantePorPtoVtaResp> es del tipo ConsultarUltimoNroComprobantePorPtoVtaResponse y contiene la etiqueta <respuesta> del tipo ConsultarUltimoNroComprobantePorPtoVtaRespuesta. 

```
22
```

##### **2.7.5.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarUltimoNroComprobantePorPtoVtaReq> <auth> <token>?</token> <sign>?</sign> <cuit>12345678901</cuit> </auth> <solicitud> <puntoVenta>1</puntoVenta> <tipoComprobante>180</tipoComprobante> </solicitud> </wsl:ConsultarUltimoNroComprobantePorPtoVtaReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarUltimoNroComprobantePorPtoVtaResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <nroComprobante>1524</nroComprobante> <metadata> <servidor>pecuaria-ws-desa</servidor> <fechaHora>2016-11-17T12:00:39</fechaHora> </metadata> </respuesta> </ns2:ConsultarUltimoNroComprobantePorPtoVtaResp> </S:Body> </S:Envelope>` 

#### **2.7.6** **<mark>Consultar Tipos de Operaciones</mark>** 

**Nombre método** : consultarOperaciones 

**Descripción:** Retorna un listado con el código y descripción de las operaciones permitidas. 

##### **2.7.6.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarOperacionesReq> <auth> <token>?</token> <sign>?</sign>` 

```
23
```

```
<cuit>?</cuit>
</auth>
</wsl:ConsultarOperacionesReq>
</soapenv:Body>
</soapenv:Envelope>
```

Donde <ConsultarOperacionesReq> es del tipo ConsultarOperacionesRequest que engloba un único elemento <auth> del tipo Auth. 

##### **2.7.6.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarOperacionesResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!-0 o mas repeticiones --> <operacion> <codigo>?</codigo> <descripcion>?</descripcion> </operacion> <!-0 o mas repeticiones --> <operacionPorcina> <codigo>?</codigo> <descripcion>?</descripcion> </operacionPorcina> </respuesta> </ns2:ConsultarOperacionesResp> </S:Body> </S:Envelope>` 

Donde <ConsultarOperacionesResp> es del tipo ConsultarOperacionesResponse y contiene la etiqueta <respuesta> del tipo ConsultarOperacionesRespuesta. 

###### **2.7.6.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarOperacionesReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarOperacionesReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarOperacionesResp` 

```
24
```

`xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <operacion> <codigo>1</codigo> <descripcion>Cuenta de Venta y Líquido Producto - Hacienda</descripcion> </operacion> <operacion> <codigo>2</codigo> <descripcion>Cuenta de Venta y Líquido Producto - Directo</descripcion> </operacion> <operacion> <codigo>3</codigo> <descripcion>Cuenta de Venta y Líquido Producto - Carne</descripcion> </operacion> <operacion> <codigo>4</codigo> <descripcion>Liquidación de compra</descripcion> </operacion> <operacion> <codigo>5</codigo> <descripcion>Liquidación Compra Directa</descripcion> </operacion> <operacion> <codigo>6</codigo> <descripcion>Liquidación de venta directa</descripcion> </operacion> <operacionPorcina> <codigo>101</codigo> <descripcion>Cuenta de Venta y Líquido Producto - Hacienda - Porcinos</descripcion> </operacionPorcina> <operacionPorcina> <codigo>102</codigo> <descripcion>Cuenta de Venta y Líquido Producto - Directo - Porcinos</descripcion> </operacionPorcina> <operacionPorcina> <codigo>103</codigo> <descripcion>Cuenta de Venta y Líquido Producto - Carne - Porcinos</descripcion> </operacionPorcina> <operacionPorcina> <codigo>104</codigo> <descripcion>Liquidación de compra - Porcinos</descripcion> </operacionPorcina> <operacionPorcina> <codigo>105</codigo> <descripcion>Liquidación Compra Directa - Porcinos</descripcion> </operacionPorcina> <operacionPorcina> <codigo>106</codigo> <descripcion>Liquidación de venta directa - Porcinos</descripcion> </operacionPorcina> <metadata> <servidor>pecuaria-ws-desa</servidor>` 

```
25
```

```
<fechaHora>2018-05-21T11:27:09</fechaHora>
</metadata>
</respuesta>
</ns2:ConsultarOperacionesResp>
</S:Body>
</S:Envelope>
```

#### **2.7.7** **<mark>Consultar Tipos de Comprobantes</mark>** 

**Nombre método** : consultarTiposComprobante 

**Descripción:** Retorna un listado con el código y descripción de los tipos de comprobante. 

##### **2.7.7.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarTiposComprobanteReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarTiposComprobanteReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarTiposComprobanteReq> es del tipo ConsultarTiposComprobanteRequest que engloba un único elemento <auth> del tipo Auth. 

##### **2.7.7.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarTiposComprobanteResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!-1 o mas repeticiones --> <tipoComprobante> <codigo>?</codigo> <descripcion>?</descripcion> </tipoComprobante> </respuesta> </ns2:ConsultarTiposComprobanteResp> </S:Body> </S:Envelope>` 

Donde <ConsultarTiposComprobanteResp> es del tipo ConsultarTiposComprobanteResponse y contiene la etiqueta <respuesta> del tipo 

```
26
```

###### ConsultarTiposComprobanteRespuesta. 

###### **2.7.7.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarTiposComprobanteReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarTiposComprobanteReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarTiposComprobanteResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <tipoComprobante> <codigo>180</codigo> <descripcion>Cuenta de Venta y Líquido Producto A - Sector Pecuario</descripcion> </tipoComprobante> <tipoComprobante> <codigo>182</codigo> <descripcion>Cuenta de Venta y Líquido Producto B - Sector Pecuario</descripcion> </tipoComprobante> <tipoComprobante> <codigo>183</codigo> <descripcion>Liquidación de Compra A - Sector Pecuario</descripcion> </tipoComprobante> <tipoComprobante> <codigo>185</codigo> <descripcion>Liquidación de Compra B - Sector Pecuario</descripcion> </tipoComprobante> <tipoComprobante> <codigo>186</codigo> <descripcion>Liquidación de Compra Directa A - Sector Pecuario</descripcion> </tipoComprobante> <tipoComprobante> <codigo>188</codigo> <descripcion>Liquidación de Compra Directa B - Sector Pecuario</descripcion> </tipoComprobante> <tipoComprobante> <codigo>189</codigo> <descripcion>Liquidación de Compra Directa C - Sector` 

```
27
```

```
Pecuario</descripcion>
</tipoComprobante>
<tipoComprobante>
<codigo>190</codigo>
<descripcion>LiquidacióndeVentaDirectaA-Sector
Pecuario</descripcion>
</tipoComprobante>
<tipoComprobante>
<codigo>191</codigo>
<descripcion>LiquidacióndeVentaDirectaB-Sector
Pecuario</descripcion>
</tipoComprobante>
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2016-11-18T11:41:19</fechaHora>
</metadata>
</respuesta>
</ns2:ConsultarTiposComprobanteResp>
</S:Body>
</S:Envelope>
```

#### **2.7.8** **<mark>Consultar Tipos de Liquidaciones</mark>** 

**Nombre método** : consultarTiposLiquidacion 

**Descripción:** Retorna un listado con el código y descripción de los tipos de liquidaciones. 

##### **2.7.8.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarTiposLiquidacionReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarTiposComprobanteReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarTiposLiquidacionReq> es del tipo 

ConsultarTiposLiquidacionRequest que engloba un único elemento <auth> del tipo Auth. 

##### **2.7.8.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarTiposLiquidacionResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `>` 

```
28
```

```
<respuesta>
<!--1omásrepeticiones-->
<tipoLiquidacion>
<codigo>?</codigo>
<descripcion>?</descripcion>
</tipoLiquidacion>
</respuesta>
</ns2:ConsultarTiposLiquidacionResp>
</S:Body>
</S:Envelope>
```

Donde <ConsultarTiposLiquidacionResp> es del tipo ConsultarTiposLiquidacionResponse y contiene la etiqueta <respuesta> del tipo ConsultarTiposLiquidacionRespuesta. 

###### **2.7.8.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarTiposLiquidacionReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarTiposLiquidacionReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarTiposLiquidacionResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <tipoLiquidacion> <codigo>1</codigo> <descripcion>Por Cabeza</descripcion> </tipoLiquidacion> <tipoLiquidacion> <codigo>2</codigo> <descripcion>Por Kilo vivo</descripcion> </tipoLiquidacion> <tipoLiquidacion> <codigo>3</codigo> <descripcion>Por Kilo de carne</descripcion> </tipoLiquidacion> <tipoLiquidacion> <codigo>5</codigo> <descripcion>Por Corte</descripcion> </tipoLiquidacion> <metadata> <servidor>pecuaria-ws-desa</servidor> <fechaHora>2016-11-17T12:00:39</fechaHora>` 

```
29
```

```
</metadata>
</respuesta>
</ns2:ConsultarTiposLiquidacionResp>
</S:Body>
</S:Envelope>
```

#### **2.7.9** **<mark>Consultar Caracteres (emisor/receptor)</mark>** 

**Nombre método** : consultarCaracteresParticipante 

**Descripción:** Retorna un listado con el código y descripción de los caracteres de emisor/receptor. 

##### **2.7.9.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarCaracteresParticipanteReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarCaracteresParticipanteReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarCaracteresParticipanteReq> es del tipo ConsultarCaracteresParticipanteRequest que engloba un único elemento <auth> del tipo Auth. 

##### **2.7.9.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarCaracteresParticipanteResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!-0 o más repeticiones --> <caracter> <codigo>?</codigo> <descripcion>?</descripcion> </caracter> <!-0 o más repeticiones --> <caracterPorcino> <codigo>?</codigo> <descripcion>?</descripcion> </caracterPorcino> </respuesta> </ns2:ConsultarCaracteresParticipanteResp> </S:Body> </S:Envelope>` 

```
30
```

Donde <ConsultarCaracteresParticipanteResp> es del tipo ConsultarCaracteresParticipanteResponse y contiene la etiqueta <respuesta> del tipo ConsultarCaracteresParticipanteRespuesta. 

###### **2.7.9.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarCaracteresParticipanteReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarCaracteresParticipanteReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarCaracteresParticipanteResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <caracter> <codigo>1</codigo> <descripcion>Productor/criador</descripcion> </caracter> <caracter> <codigo>2</codigo> <descripcion>Feed lots</descripcion> </caracter> <caracter> <codigo>3</codigo> <descripcion>Invernador</descripcion> </caracter> <caracter> <codigo>4</codigo> <descripcion>Establecimiento faenador y/o frigorífico</descripcion> </caracter> <caracter> <codigo>5</codigo> <descripcion>Consignatario y/o comisionista</descripcion> </caracter> <caracter> <codigo>6</codigo> <descripcion>Consignatario directo</descripcion> </caracter> <caracter> <codigo>7</codigo> <descripcion>Consignatario de Carnes</descripcion> </caracter> <caracter>` 

```
31
```

```
<codigo>9</codigo>
<descripcion>Matarifeabastecedorycarniceroyusuariode
faena</descripcion>
</caracter>
<caracterPorcino>
<codigo>100</codigo>
<descripcion>Productores/CriadoresComerciales-
Porcinos</descripcion>
</caracterPorcino>
<caracterPorcino>
<codigo>101</codigo>
<descripcion>Invernadores-Porcinos</descripcion>
</caracterPorcino>
<caracterPorcino>
<codigo>102</codigo>
<descripcion>Matadero-Frigorífico-Porcinos</descripcion>
</caracterPorcino>
<caracterPorcino>
<codigo>103</codigo>
<descripcion>Matarifesabastecedoresycarnicerosyusuariosde
faenaporcina-Porcinos</descripcion>
</caracterPorcino>
<caracterPorcino>
<codigo>104</codigo>
<descripcion>Consignatariosy/ocomisionistasdehacienda-
Porcinos</descripcion>
</caracterPorcino>
<caracterPorcino>
<codigo>105</codigo>
<descripcion>Consignatariosdirectos-Porcinos</descripcion>
</caracterPorcino>
<caracterPorcino>
<codigo>106</codigo>
<descripcion>Consignatarioy/ocomisionistasdeCarnes-
Porcinos</descripcion>
</caracterPorcino>
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2018-05-21T11:33:38</fechaHora>
</metadata>
</respuesta>
</ns2:ConsultarCaracteresParticipanteResp>
</S:Body>
</S:Envelope>
```

#### **2.7.10** **<mark>Consultar Categorías</mark>** 

**Nombre método** : consultarCategorias 

**Descripción:** Retorna un listado con el código y descripción de las categorías existente. 

##### **2.7.10.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/>` 

```
32
```

```
<soapenv:Body>
<wsl:ConsultarCategoriasReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>?</cuit>
</auth>
</wsl:ConsultarCategoriasReq>
</soapenv:Body>
</soapenv:Envelope>
```

Donde <ConsultarCategoriasReq> es del tipo ConsultarCategoriasRequest que 

engloba un único elemento <auth> del tipo Auth. 

##### **2.7.10.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarCategoriasResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!-0 o más repeticiones --> <categoria> <codigo>?</codigo> <descripcion>?</descripcion> </categoria> <!--0 o más repeticiones --> <categoriaPorcina> <codigo>?</codigo> <descripcion>?</descripcion> </categoriaPorcina> </respuesta> </ns2:ConsultarCategoriasResp> </S:Body> </S:Envelope>` 

Donde <ConsultarCategoriasResp> es del tipo ConsultarCategoriasResponse y contiene la etiqueta <respuesta> del tipo ConsultarCategoriasRespuesta. 

###### **2.7.10.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarCategoriasReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarCategoriasReq> </soapenv:Body> </soapenv:Envelope>` 

```
33
```

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarCategoriasResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <categoria> <codigo>510101</codigo> <descripcion>Bovino Vaca Buenas</descripcion> </categoria> <categoria> <codigo>510102</codigo> <descripcion>Bovino Vaca Regulares</descripcion> </categoria> <categoria> <codigo>510103</codigo> <descripcion>Bovino Vaca Conserva Buena</descripcion> </categoria> <categoria> <codigo>510104</codigo> <descripcion>Bovino Vaca Conserva Inferior</descripcion> </categoria> <categoria> <codigo>510105</codigo> <descripcion>Bovino Vaca preñada</descripcion> </categoria> <categoria> <codigo>510106</codigo> <descripcion>Bovino Vaca con ternero al pie</descripcion> </categoria> <categoria> <codigo>51020101</codigo> <descripcion>Bovino Vaquillona Especiales y Buenas Medianas 351/390 kilos</descripcion> </categoria> <categoria> <codigo>51020102</codigo> <descripcion>Bovino Vaquillona Especiales y Buenas Pesadas 391/430 kilos</descripcion> </categoria> <categoria> <codigo>510202</codigo> <descripcion>Bovino Vaquillona Regulares</descripcion> </categoria> <categoria> <codigo>510203</codigo> <descripcion>Bovino Vaquillona preñada</descripcion> </categoria> <categoria> <codigo>51030101</codigo> <descripcion>Bovino Novillitos Especiales y Buenos Medianos 351/390 kilos</descripcion> </categoria> <categoria> <codigo>51030102</codigo> <descripcion>Bovino Novillitos Especiales y Buenos Pesados 391/430 kilos</descripcion> </categoria> <categoria>` 

```
34
```

```
<codigo>510302</codigo>
<descripcion>BovinoNovillitosRegulares</descripcion>
</categoria>
<categoria>
<codigo>51040101</codigo>
<descripcion>BovinoNovillosEspecialesyBuenos431/460
kilos</descripcion>
</categoria>
<categoria>
<codigo>51040102</codigo>
<descripcion>BovinoNovillosEspecialesyBuenos461/490
kilos</descripcion>
</categoria>
<categoria>
<codigo>51040103</codigo>
<descripcion>BovinoNovillosEspecialesyBuenos491/520
kilos</descripcion>
</categoria>
<categoria>
<codigo>51040104</codigo>
<descripcion>BovinoNovillosEspecialesyBuenosmás520
kilos</descripcion>
</categoria>
<categoria>
<codigo>51040201</codigo>
<descripcion>BovinoNovillosRegulareslivianos</descripcion>
</categoria>
<categoria>
<codigo>51040202</codigo>
<descripcion>BovinoNovillosRegularespesados</descripcion>
</categoria>
<categoria>
<codigo>510403</codigo>
<descripcion>BovinoNovillosOverosNegrosmásde500
kilos</descripcion>
</categoria>
<categoria>
<codigo>51040401</codigo>
<descripcion>BovinoNovillosCruzaCebúhasta440
kilos</descripcion>
</categoria>
<categoria>
<codigo>51040402</codigo>
<descripcion>BovinoNovillosCruzaCebúmás440
kilos</descripcion>
</categoria>
<categoria>
<codigo>51040501</codigo>
<descripcion>BovinoNovillosCruzaEuropeahasta470
kilos</descripcion>
</categoria>
<categoria>
<codigo>51040502</codigo>
<descripcion>BovinoNovillosCruzaEuropeamás470
kilos</descripcion>
</categoria>
<categoria>
<codigo>5105</codigo>
<descripcion>BovinoTerneroshasta350kilos</descripcion>
```

```
35
```

```
</categoria>
<categoria>
<codigo>5106</codigo>
<descripcion>BovinoTernerashasta350kilos</descripcion>
</categoria>
<categoria>
<codigo>510701</codigo>
<descripcion>BovinoTorosBuenos</descripcion>
</categoria>
<categoria>
<codigo>510702</codigo>
<descripcion>BovinoTorosRegulares</descripcion>
</categoria>
<categoria>
<codigo>5108</codigo>
<descripcion>BovinoBueyes</descripcion>
</categoria>
<categoria>
<codigo>510901</codigo>
<descripcion>BovinoMachosEnterosEspecialesy
Buenos</descripcion>
</categoria>
<categoria>
<codigo>510902</codigo>
<descripcion>BovinoMachosEnterosRegulares</descripcion>
</categoria>
<categoria>
<codigo>1201</codigo>
<descripcion>BubalinoVaca</descripcion>
</categoria>
<categoria>
<codigo>1202</codigo>
<descripcion>BubalinoVaquillona</descripcion>
</categoria>
<categoria>
<codigo>1203</codigo>
<descripcion>BubalinoNovillo</descripcion>
</categoria>
<categoria>
<codigo>1204</codigo>
<descripcion>BubalinoNovillito</descripcion>
</categoria>
<categoria>
<codigo>1205</codigo>
<descripcion>BubalinoTernero</descripcion>
</categoria>
<categoria>
<codigo>1206</codigo>
<descripcion>BubalinoTernera</descripcion>
</categoria>
<categoria>
<codigo>1207</codigo>
<descripcion>BubalinoToro</descripcion>
</categoria>
<categoria>
<codigo>1208</codigo>
<descripcion>BubalinoBueyes</descripcion>
</categoria>
<categoria>
```

```
36
```

```
<codigo>1209</codigo>
<descripcion>BubalinoTorito</descripcion>
</categoria>
<categoriaPorcina>
<codigo>520301</codigo>
<descripcion>PorcinaPadrillo</descripcion>
</categoriaPorcina>
<categoriaPorcina>
<codigo>520302</codigo>
<descripcion>PorcinaCerda/Chancha</descripcion>
</categoriaPorcina>
<categoriaPorcina>
<codigo>52030301</codigo>
<descripcion>PorcinaLechonesLivianos</descripcion>
</categoriaPorcina>
<categoriaPorcina>
<codigo>52030302</codigo>
<descripcion>PorcinaLechonesPesadosYCachorros
Parrilleros</descripcion>
</categoriaPorcina>
<categoriaPorcina>
<codigo>520304</codigo>
<descripcion>PorcinaCapón</descripcion>
</categoriaPorcina>
<categoriaPorcina>
<codigo>520305</codigo>
<descripcion>PorcinaCachorro</descripcion>
</categoriaPorcina>
<categoriaPorcina>
<codigo>520306</codigo>
<descripcion>PorcinaMachosEnteros
Inmunocastrados</descripcion>
</categoriaPorcina>
<categoriaPorcina>
<codigo>520307</codigo>
<descripcion>PorcinaCachorra</descripcion>
</categoriaPorcina>
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2018-05-21T11:32:36</fechaHora>
</metadata>
</respuesta>
</ns2:ConsultarCategoriasResp>
</S:Body>
</S:Envelope>
```

#### **2.7.11** **<mark>Consultar Motivos</mark>** 

###### **Nombre método** : consultarMotivos 

**Descripción:** Retorna un listado con el código y descripción de los motivos existente. 

##### **2.7.11.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `>` 

```
37
```

```
<soapenv:Header/>
<soapenv:Body>
<wsl:ConsultarMotivosReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>?</cuit>
</auth>
</wsl:ConsultarMotivosReq>
</soapenv:Body>
</soapenv:Envelope>
```

Donde <ConsultarMotivosReq> es del tipo ConsultarMotivosRequest que engloba un único elemento <auth> del tipo Auth. 

##### **2.7.11.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarMotivosResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!-1 o más repeticiones --> <motivo> <codigo>?</codigo> <descripcion>?</descripcion> </motivo> </respuesta> </ns2:ConsultarMotivosResp> </S:Body> </S:Envelope>` 

Donde <ConsultarMotivosResp> es del tipo ConsultarMotivosResponse y contiene la etiqueta <respuesta> del tipo ConsultarMotivosRespuesta. 

###### **2.7.11.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarMotivosReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarMotivosReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body>` 

3 

`<ns2:ConsultarMotivosResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <motivo> <codigo>1</codigo> <descripcion>FAENA</descripcion> </motivo> <motivo> <codigo>2</codigo> <descripcion>INVERNADA</descripcion> </motivo> <motivo> <codigo>3</codigo> <descripcion>REPRODUCCION</descripcion> </motivo> <motivo> <codigo>4</codigo> <descripcion>CRIA</descripcion> </motivo> <motivo> <codigo>5</codigo> <descripcion>REMATE DE CARNE</descripcion> </motivo> <motivo> <codigo>6</codigo> <descripcion>FAENA Y VENTA DE CARNE POR CUENTA Y ORDEN</descripcion> </motivo> <metadata> <servidor>pecuaria-ws-desa</servidor> <fechaHora>2016-11-17T12:00:39</fechaHora> </metadata> </respuesta> </ns2:ConsultarMotivosResp> </S:Body> </S:Envelope>` 

#### **2.7.12** **<mark>Consultar Razas</mark>** 

**Nombre método** : consultarRazas 

**Descripción:** Retorna un listado con el código y descripción de las razas. 

##### **2.7.12.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarRazasReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarRazasReq> </soapenv:Body> </soapenv:Envelope>` 

```
39
```

Donde <ConsultarRazasReq> es del tipo ConsultarRazasRequest que engloba un único elemento <auth> del tipo Auth. 

##### **2.7.12.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarRazasResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!--0 o más repeticiones --> <raza> <codigo>?</codigo> <descripcion>?</descripcion> </raza> <!--0 o más repeticiones --> <razaPorcina> <codigo>?</codigo> <descripcion>?</descripcion> </razaPorcina> </respuesta> </ns2:ConsultarRazasResp> </S:Body> </S:Envelope>` 

Donde <ConsultarRazasResp> es del tipo ConsultarRazasResponse y contiene la etiqueta <respuesta> del tipo ConsultarRazasRespuesta. 

###### **2.7.12.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarRazasReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarRazasReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarRazasResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <raza> <codigo>1</codigo> <descripcion>Aberdeen Angus</descripcion> </raza>` 

```
40
```

```
<raza>
<codigo>2</codigo>
<descripcion>BeltedGalloway</descripcion>
</raza>
<raza>
<codigo>3</codigo>
<descripcion>Blonded'aquitaine</descripcion>
</raza>
<raza>
<codigo>4</codigo>
<descripcion>BobinoCriollo</descripcion>
</raza>
<raza>
<codigo>5</codigo>
<descripcion>Braford</descripcion>
</raza>
<raza>
<codigo>6</codigo>
<descripcion>Brahman</descripcion>
</raza>
<raza>
<codigo>7</codigo>
<descripcion>Brangus</descripcion>
</raza>
<raza>
<codigo>8</codigo>
<descripcion>Charolais</descripcion>
</raza>
<raza>
<codigo>9</codigo>
<descripcion>Hereford</descripcion>
</raza>
<raza>
<codigo>10</codigo>
<descripcion>HolandoArgentino</descripcion>
</raza>
<raza>
<codigo>11</codigo>
<descripcion>Jersey</descripcion>
</raza>
<raza>
<codigo>12</codigo>
<descripcion>Limangus</descripcion>
</raza>
<raza>
<codigo>13</codigo>
<descripcion>Limuosin</descripcion>
</raza>
<raza>
<codigo>14</codigo>
<descripcion>Piemontese</descripcion>
</raza>
<raza>
<codigo>15</codigo>
<descripcion>PolledHereford</descripcion>
</raza>
<raza>
<codigo>16</codigo>
<descripcion>Retinta</descripcion>
```

```
41
```

```
</raza>
<raza>
<codigo>17</codigo>
<descripcion>SantaGertrudis</descripcion>
</raza>
<raza>
<codigo>18</codigo>
<descripcion>Shorthorn</descripcion>
</raza>
<raza>
<codigo>19</codigo>
<descripcion>FlieckviehSimmental</descripcion>
</raza>
<raza>
<codigo>20</codigo>
<descripcion>WestHighland</descripcion>
</raza>
<raza>
<codigo>99</codigo>
<descripcion>Otra</descripcion>
</raza>
<raza>
<codigo>21</codigo>
<descripcion>XD-Decomisado</descripcion>
</raza>
<raza>
<codigo>22</codigo>
<descripcion>XZ-Golpeado</descripcion>
</raza>
<raza>
<codigo>23</codigo>
<descripcion>Caído</descripcion>
</raza>
<razaPorcina>
<codigo>1</codigo>
<descripcion>AberdeenAngus</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>2</codigo>
<descripcion>BeltedGalloway</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>3</codigo>
<descripcion>Blonded'aquitaine</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>4</codigo>
<descripcion>BobinoCriollo</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>5</codigo>
<descripcion>Braford</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>6</codigo>
<descripcion>Brahman</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>7</codigo>
```

```
42
```

```
<descripcion>Brangus</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>8</codigo>
<descripcion>Charolais</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>9</codigo>
<descripcion>Hereford</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>10</codigo>
<descripcion>HolandoArgentino</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>11</codigo>
<descripcion>Jersey</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>12</codigo>
<descripcion>Limangus</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>13</codigo>
<descripcion>Limuosin</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>14</codigo>
<descripcion>Piemontese</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>15</codigo>
<descripcion>PolledHereford</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>16</codigo>
<descripcion>Retinta</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>17</codigo>
<descripcion>SantaGertrudis</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>18</codigo>
<descripcion>Shorthorn</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>19</codigo>
<descripcion>FlieckviehSimmental</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>20</codigo>
<descripcion>WestHighland</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>99</codigo>
<descripcion>Otra</descripcion>
</razaPorcina>
<razaPorcina>
```

```
43
```

```
<codigo>21</codigo>
<descripcion>XD-Decomisado</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>22</codigo>
<descripcion>XZ-Golpeado</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>23</codigo>
<descripcion>Caído</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>5201</codigo>
<descripcion>YORKSHIRE/LARGE-WHITE</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>5202</codigo>
<descripcion>LANDRACE(DANÉS)</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>5203</codigo>
<descripcion>LANDRACE(BELGA)</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>5204</codigo>
<descripcion>PIETRAIN</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>5205</codigo>
<descripcion>DUROCHERSEY</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>5206</codigo>
<descripcion>HAMPSHIRE</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>5207</codigo>
<descripcion>LÍNEAHÍBRIDAMATERNA</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>5208</codigo>
<descripcion>LÍNEAHÍBRIDAPATERNA</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>5299</codigo>
<descripcion>OTRASPUROoCRUZA(Detalle)</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>5221</codigo>
<descripcion>XD-Decomisado</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>5222</codigo>
<descripcion>XZ-Golpeado</descripcion>
</razaPorcina>
<razaPorcina>
<codigo>5223</codigo>
<descripcion>Caídos</descripcion>
</razaPorcina>
```

```
44
```

```
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2018-05-21T11:29:54</fechaHora>
</metadata>
</respuesta>
</ns2:ConsultarRazasResp>
</S:Body>
</S:Envelope>
```

#### **2.7.13** **<mark>Consultar Cortes</mark>** 

**Nombre método** : consultarCortes 

**Descripción:** Retorna un listado con el código y descripción de los cortes. 

##### **2.7.13.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarCortesReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarCortesReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarCortesReq> es del tipo ConsultarCortesRequest que engloba un único elemento <auth> del tipo Auth. 

##### **2.7.13.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarCortesResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!-0 o más repeticiones --> <corte> <codigo>?</codigo> <descripcion>?</descripcion> </corte> <!-0 o más repeticiones --> <cortePorcino> <codigo>?</codigo> <descripcion>?</descripcion> </cortePorcino> </respuesta> </ns2:ConsultarCortesResp> </S:Body> </S:Envelope>` 

```
45
```

Donde <ConsultarCortesResp> es del tipo ConsultarCortesResponse y contiene la etiqueta <respuesta> del tipo ConsultarCortesRespuesta. 

###### **2.7.13.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarCortesReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarCortesReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarCortesResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <corte> <codigo>2</codigo> <descripcion>Cuadril C/Tapa (S/Hueso Y S/Colita)</descripcion> </corte> <corte> <codigo>3</codigo> <descripcion>Corazon De Cuadril</descripcion> </corte> <corte> <codigo>4</codigo> <descripcion>Lomito De Corazon De Cuadril</descripcion> </corte> <corte> <codigo>5</codigo> <descripcion>Colita De Cuadril</descripcion> </corte> <corte> <codigo>6</codigo> <descripcion>Lomo Con O Sin Cordon</descripcion> </corte> <corte> <codigo>7</codigo> <descripcion>Nalga De Afuera</descripcion> </corte> <corte> <codigo>8</codigo> <descripcion>Peceto</descripcion> </corte> <corte> <codigo>9</codigo> <descripcion>Cuadrada (Carnaza De Cola)</descripcion>` 

```
46
```

```
</corte>
<corte>
<codigo>10</codigo>
<descripcion>NalgaDeAdentro-NalgaConTapa</descripcion>
</corte>
<corte>
<codigo>11</codigo>
<descripcion>NalgaDeAdentroSinTapa</descripcion>
</corte>
<corte>
<codigo>12</codigo>
<descripcion>TapaDeNalgaDeAdentro</descripcion>
</corte>
<corte>
<codigo>13</codigo>
<descripcion>BolaDeLomo</descripcion>
</corte>
<corte>
<codigo>14</codigo>
<descripcion>Tortuguita(Palomita)</descripcion>
</corte>
<corte>
<codigo>15</codigo>
<descripcion>Garron(SinHueso)</descripcion>
</corte>
<corte>
<codigo>16</codigo>
<descripcion>BifeAnchoConTapa(SinHueso)</descripcion>
</corte>
<corte>
<codigo>17</codigo>
<descripcion>BifeAnchoSinTapa</descripcion>
</corte>
<corte>
<codigo>18</codigo>
<descripcion>OjoDeBifeAncho</descripcion>
</corte>
<corte>
<codigo>19</codigo>
<descripcion>TapaDeBifeAncho</descripcion>
</corte>
<corte>
<codigo>20</codigo>
<descripcion>Paleta(CarnazaDePaleta)</descripcion>
</corte>
<corte>
<codigo>21</codigo>
<descripcion>CentroDeCarnazaDePaleta</descripcion>
</corte>
<corte>
<codigo>22</codigo>
<descripcion>AgujaSinHueso</descripcion>
</corte>
<corte>
<codigo>23</codigo>
<descripcion>AgujaSinTapa</descripcion>
</corte>
<corte>
<codigo>24</codigo>
```

```
47
```

```
<descripcion>TapaDeAguja</descripcion>
</corte>
<corte>
<codigo>25</codigo>
<descripcion>Cogote</descripcion>
</corte>
<corte>
<codigo>26</codigo>
<descripcion>Marucha</descripcion>
</corte>
<corte>
<codigo>27</codigo>
<descripcion>Chingolo</descripcion>
</corte>
<corte>
<codigo>28</codigo>
<descripcion>BrazueloSinHueso</descripcion>
</corte>
<corte>
<codigo>29</codigo>
<descripcion>Pecho</descripcion>
</corte>
<corte>
<codigo>30</codigo>
<descripcion>FaldaSinHueso</descripcion>
</corte>
<corte>
<codigo>31</codigo>
<descripcion>AsadoSinHueso</descripcion>
</corte>
<corte>
<codigo>32</codigo>
<descripcion>Vacio</descripcion>
</corte>
<corte>
<codigo>33</codigo>
<descripcion>BifeDeVacio</descripcion>
</corte>
<corte>
<codigo>34</codigo>
<descripcion>EntrañaFina</descripcion>
</corte>
<corte>
<codigo>35</codigo>
<descripcion>Matambre</descripcion>
</corte>
<corte>
<codigo>36</codigo>
<descripcion>Azotillo</descripcion>
</corte>
<corte>
<codigo>37</codigo>
<descripcion>BifeAngostoCon/SinCordon(Con
Hueso)</descripcion>
</corte>
<corte>
<codigo>38</codigo>
<descripcion>Garron(ConHueso)</descripcion>
</corte>
```

```
48
```

```
<corte>
<codigo>39</codigo>
<descripcion>BifeAnchoConTapa(ConHueso)</descripcion>
</corte>
<corte>
<codigo>40</codigo>
<descripcion>AgujaConHueso</descripcion>
</corte>
<corte>
<codigo>41</codigo>
<descripcion>Brazuelo(ConHueso)</descripcion>
</corte>
<corte>
<codigo>42</codigo>
<descripcion>FaldaConHueso</descripcion>
</corte>
<corte>
<codigo>43</codigo>
<descripcion>AsadoConHueso</descripcion>
</corte>
<corte>
<codigo>44</codigo>
<descripcion>TendonesONervios</descripcion>
</corte>
<corte>
<codigo>45</codigo>
<descripcion>Cuero</descripcion>
</corte>
<corte>
<codigo>46</codigo>
<descripcion>CerdaDeCola</descripcion>
</corte>
<corte>
<codigo>47</codigo>
<descripcion>CerdaDeOreja</descripcion>
</corte>
<corte>
<codigo>48</codigo>
<descripcion>HuesoDePatas</descripcion>
</corte>
<corte>
<codigo>49</codigo>
<descripcion>HuesoDeManos</descripcion>
</corte>
<corte>
<codigo>50</codigo>
<descripcion>Astas</descripcion>
</corte>
<corte>
<codigo>51</codigo>
<descripcion>MachosDeAstas</descripcion>
</corte>
<corte>
<codigo>52</codigo>
<descripcion>Pezuñas</descripcion>
</corte>
<corte>
<codigo>53</codigo>
<descripcion>Sangre</descripcion>
```

```
49
```

```
</corte>
<corte>
<codigo>54</codigo>
<descripcion>Hiel</descripcion>
</corte>
<corte>
<codigo>55</codigo>
<descripcion>Sarro</descripcion>
</corte>
<corte>
<codigo>56</codigo>
<descripcion>HuesoDeCabeza</descripcion>
</corte>
<corte>
<codigo>57</codigo>
<descripcion>HuesoDeMaxilar</descripcion>
</corte>
<corte>
<codigo>58</codigo>
<descripcion>TapaDeAsado</descripcion>
</corte>
<corte>
<codigo>59</codigo>
<descripcion>Hipofisis</descripcion>
</corte>
<corte>
<codigo>60</codigo>
<descripcion>Pineal</descripcion>
</corte>
<corte>
<codigo>61</codigo>
<descripcion>Hipotalamo</descripcion>
</corte>
<corte>
<codigo>62</codigo>
<descripcion>Paratiroides</descripcion>
</corte>
<corte>
<codigo>63</codigo>
<descripcion>Tiroides</descripcion>
</corte>
<corte>
<codigo>64</codigo>
<descripcion>Suprarrenales</descripcion>
</corte>
<corte>
<codigo>65</codigo>
<descripcion>Epitelio</descripcion>
</corte>
<corte>
<codigo>66</codigo>
<descripcion>Pancreas</descripcion>
</corte>
<corte>
<codigo>67</codigo>
<descripcion>Prostata</descripcion>
</corte>
<corte>
<codigo>68</codigo>
```

```
50
```

```
<descripcion>LenguaConEpitelio</descripcion>
</corte>
<corte>
<codigo>69</codigo>
<descripcion>Sesos</descripcion>
</corte>
<corte>
<codigo>70</codigo>
<descripcion>Quijadas</descripcion>
</corte>
<corte>
<codigo>71</codigo>
<descripcion>Pulmon</descripcion>
</corte>
<corte>
<codigo>72</codigo>
<descripcion>Corazon</descripcion>
</corte>
<corte>
<codigo>73</codigo>
<descripcion>MollejaDeCorazon</descripcion>
</corte>
<corte>
<codigo>74</codigo>
<descripcion>MollejaDeCogote</descripcion>
</corte>
<corte>
<codigo>75</codigo>
<descripcion>Higado</descripcion>
</corte>
<corte>
<codigo>76</codigo>
<descripcion>Riñones</descripcion>
</corte>
<corte>
<codigo>77</codigo>
<descripcion>Rabo-Cola</descripcion>
</corte>
<corte>
<codigo>78</codigo>
<descripcion>Medula</descripcion>
</corte>
<corte>
<codigo>79</codigo>
<descripcion>CarneChica-NuezDeQuijada</descripcion>
</corte>
<corte>
<codigo>80</codigo>
<descripcion>CarneChica-CarneDeTragapasto</descripcion>
</corte>
<corte>
<codigo>81</codigo>
<descripcion>CarneChica-CarneDeCabeza-Labio</descripcion>
</corte>
<corte>
<codigo>82</codigo>
<descripcion>CarneChica-CarneDeTraquea</descripcion>
</corte>
<corte>
```

```
51
```

```
<codigo>83</codigo>
<descripcion>Pajarilla-Bonete</descripcion>
</corte>
<corte>
<codigo>84</codigo>
<descripcion>Mondongo</descripcion>
</corte>
<corte>
<codigo>85</codigo>
<descripcion>Librillo</descripcion>
</corte>
<corte>
<codigo>86</codigo>
<descripcion>Cuajo</descripcion>
</corte>
<corte>
<codigo>87</codigo>
<descripcion>Chinchulines</descripcion>
</corte>
<corte>
<codigo>88</codigo>
<descripcion>TripaGorda</descripcion>
</corte>
<corte>
<codigo>89</codigo>
<descripcion>TripaOrillaPrimera</descripcion>
</corte>
<corte>
<codigo>90</codigo>
<descripcion>TripaOrillaSegunda</descripcion>
</corte>
<corte>
<codigo>91</codigo>
<descripcion>Tripon</descripcion>
</corte>
<corte>
<codigo>92</codigo>
<descripcion>TripaSalame</descripcion>
</corte>
<corte>
<codigo>93</codigo>
<descripcion>Vejiga</descripcion>
</corte>
<corte>
<codigo>94</codigo>
<descripcion>GrasaComestible</descripcion>
</corte>
<corte>
<codigo>95</codigo>
<descripcion>GrasaIndustrial</descripcion>
</corte>
<corte>
<codigo>96</codigo>
<descripcion>MediaResSinHueso</descripcion>
</corte>
<corte>
<codigo>97</codigo>
<descripcion>MediaResConHueso</descripcion>
</corte>
```

```
52
```

```
<corte>
<codigo>98</codigo>
<descripcion>CuartoDelanteroSinHueso</descripcion>
</corte>
<corte>
<codigo>99</codigo>
<descripcion>CuartoDelanteroConHueso</descripcion>
</corte>
<corte>
<codigo>100</codigo>
<descripcion>CuartoTraseroSinHueso</descripcion>
</corte>
<corte>
<codigo>101</codigo>
<descripcion>CuartoTraseroConHueso</descripcion>
</corte>
<corte>
<codigo>102</codigo>
<descripcion>CortePistolaA3CostillasSinHueso</descripcion>
</corte>
<corte>
<codigo>103</codigo>
<descripcion>CortePistolaA3CostillasConHueso</descripcion>
</corte>
<corte>
<codigo>104</codigo>
<descripcion>CortePistolaA7CostillasSinHueso</descripcion>
</corte>
<corte>
<codigo>105</codigo>
<descripcion>CortePistolaA7CostillasConHueso</descripcion>
</corte>
<corte>
<codigo>106</codigo>
<descripcion>CuartoDelanteroSinAsadoSinHueso</descripcion>
</corte>
<corte>
<codigo>107</codigo>
<descripcion>CuartoDelanteroSinAsadoConHueso</descripcion>
</corte>
<corte>
<codigo>108</codigo>
<descripcion>PechoA3Costillas(S/Hueso)OEn
Manta</descripcion>
</corte>
<corte>
<codigo>109</codigo>
<descripcion>PechoA3Costillas(ConHueso)</descripcion>
</corte>
<corte>
<codigo>110</codigo>
<descripcion>Rueda(SinHueso)</descripcion>
</corte>
<corte>
<codigo>111</codigo>
<descripcion>Rueda(ConHueso)</descripcion>
</corte>
<corte>
<codigo>112</codigo>
```

```
53
```

```
<descripcion>RuedaSinGarron(SinHueso)</descripcion>
</corte>
<corte>
<codigo>113</codigo>
<descripcion>RuedaSinGarron(ConHueso)</descripcion>
</corte>
<corte>
<codigo>114</codigo>
<descripcion>PiernaSinHueso</descripcion>
</corte>
<corte>
<codigo>115</codigo>
<descripcion>PiernaConHueso</descripcion>
</corte>
<corte>
<codigo>116</codigo>
<descripcion>PiernaMochaSinHueso</descripcion>
</corte>
<corte>
<codigo>117</codigo>
<descripcion>PiernaMochaConHueso</descripcion>
</corte>
<corte>
<codigo>118</codigo>
<descripcion>CuartoDelanteroEnManta</descripcion>
</corte>
<corte>
<codigo>119</codigo>
<descripcion>CuartoTraseroEnManta</descripcion>
</corte>
<corte>
<codigo>120</codigo>
<descripcion>AsadoConVacioSinHueso</descripcion>
</corte>
<corte>
<codigo>121</codigo>
<descripcion>AsadoConVacioConHueso</descripcion>
</corte>
<corte>
<codigo>122</codigo>
<descripcion>TapaDeCuadril</descripcion>
</corte>
<corte>
<codigo>123</codigo>
<descripcion>CorchoDeCuadril</descripcion>
</corte>
<corte>
```

```
54
```

```
<codigo>127</codigo>
<descripcion>Juegos(BifeAngosto-Cor.DeCuadril-
Lomo)</descripcion>
</corte>
<corte>
<codigo>128</codigo>
<descripcion>CentroDeNalgaDeAdentro</descripcion>
</corte>
<corte>
<codigo>129</codigo>
<descripcion>Recortes(CarneChica)</descripcion>
</corte>
<corte>
<codigo>130</codigo>
<descripcion>HuesosDeLosCortes</descripcion>
</corte>
<corte>
<codigo>131</codigo>
<descripcion>CuadrilConTapaYConColita</descripcion>
</corte>
<corte>
<codigo>132</codigo>
<descripcion>VacioSinBife</descripcion>
</corte>
<corte>
<codigo>133</codigo>
<descripcion>CuadrilSinTapa,SinColitaYSin
Corcho</descripcion>
</corte>
<corte>
<codigo>134</codigo>
<descripcion>CuadrilSinTapaYSinColita</descripcion>
</corte>
<corte>
<codigo>135</codigo>
<descripcion>CuadrilSinTapaYConColita</descripcion>
</corte>
<corte>
<codigo>136</codigo>
<descripcion>CentroDeEntraña</descripcion>
</corte>
<corte>
<codigo>137</codigo>
<descripcion>AsadoA3CostillasConHueso</descripcion>
</corte>
<corte>
<codigo>138</codigo>
<descripcion>AsadoA10CostillasConHueso</descripcion>
</corte>
<corte>
<codigo>139</codigo>
<descripcion>Entraña50%</descripcion>
</corte>
<corte>
<codigo>140</codigo>
```

```
55
```

```
<descripcion>AsadoA10CostillasConVacioY
Matambre</descripcion>
</corte>
<corte>
<codigo>142</codigo>
<descripcion>CuartoDelanteroA3CostillasConFaldaCon
Hueso</descripcion>
</corte>
<corte>
<codigo>143</codigo>
<descripcion>TapaDePecho</descripcion>
</corte>
<corte>
<codigo>144</codigo>
<descripcion>PechoSinTapa</descripcion>
</corte>
<corte>
<codigo>145</codigo>
<descripcion>TapaDeFalda</descripcion>
</corte>
<corte>
<codigo>146</codigo>
<descripcion>FaldaSinTapa</descripcion>
</corte>
<corte>
<codigo>147</codigo>
<descripcion>RalA10CostillasConHueso</descripcion>
</corte>
<corte>
<codigo>148</codigo>
<descripcion>RalA4CostillasConHueso</descripcion>
</corte>
<corte>
<codigo>149</codigo>
<descripcion>CentroDeAsado</descripcion>
</corte>
<corte>
<codigo>150</codigo>
<descripcion>TapaDeAsado</descripcion>
</corte>
<corte>
<codigo>151</codigo>
<descripcion>TapaDePaleta</descripcion>
</corte>
<corte>
<codigo>152</codigo>
<descripcion>BifeA4CostillasConLomoConHueso</descripcion>
</corte>
<corte>
<codigo>153</codigo>
<descripcion>BifeA10CostillasConLomoCon
```

```
56
```

```
<descripcion>Extracto</descripcion>
</corte>
<corte>
<codigo>902</codigo>
<descripcion>CaldoDeCarne</descripcion>
</corte>
<corte>
<codigo>903</codigo>
<descripcion>Jugos</descripcion>
</corte>
<corte>
<codigo>904</codigo>
<descripcion>Gelatina</descripcion>
</corte>
<corte>
<codigo>905</codigo>
<descripcion>CaldoDeHuesoY/OConcentrados</descripcion>
</corte>
<corte>
<codigo>906</codigo>
<descripcion>Enlatados(CornedBeef)</descripcion>
</corte>
<corte>
<codigo>907</codigo>
<descripcion>CarneCocidaYCongeladaEnTubos</descripcion>
</corte>
<corte>
<codigo>908</codigo>
<descripcion>CaldoDePata</descripcion>
</corte>
<corte>
<codigo>909</codigo>
<descripcion>Hamburguesas</descripcion>
</corte>
<corte>
<codigo>910</codigo>
<descripcion>Chorizos-EmbutidosFrescos
(Chorizo)</descripcion>
</corte>
<corte>
<codigo>911</codigo>
<descripcion>Chorizos-EmbutidosSecos(Salame)</descripcion>
</corte>
<corte>
<codigo>912</codigo>
<descripcion>Chorizos-EmbutidosCocidos
(Salchichon)</descripcion>
</corte>
<corte>
<codigo>913</codigo>
<descripcion>Enlatado-PateDeFoieYDeHigado</descripcion>
</corte>
<corte>
<codigo>914</codigo>
<descripcion>Enlatados-PicadilloDeCarnes</descripcion>
</corte>
<corte>
<codigo>915</codigo>
<descripcion>MondongoSemicocidoYCongelado</descripcion>
```

```
57
```

```
</corte>
<corte>
<codigo>1</codigo>
<descripcion>BifeAngostoCon/SinCordon(Sin
Hueso)</descripcion>
</corte>
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2018-05-21T11:31:19</fechaHora>
</metadata>
</respuesta>
</ns2:ConsultarCortesResp>
</S:Body>
</S:Envelope>
```

#### **2.7.14** **<mark>Consultar Tipos de Gastos</mark>** 

**Nombre método** : consultarGastos 

**Descripción:** Retorna un listado con el código y descripción de los tipos de gasto. 

##### **2.7.14.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarGastosReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarGastosReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarGastosReq> es del tipo ConsultarGastosRequest que engloba un único elemento <auth> del tipo Auth. 

##### **2.7.14.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarGastosResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!-1 o más repeticiones --> <gasto> <codigo>?</codigo> <descripcion>?</descripcion> </gasto> </respuesta> </ns2:ConsultarGastosResp> </S:Body> </S:Envelope>` 

```
58
```

Donde <ConsultarGastosResp> es del tipo ConsultarGastosResponse y contiene la etiqueta <respuesta> del tipo ConsultarGastosRespuesta. 

###### **2.7.14.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarGastosReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarGastosReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarGastosResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <gasto> <codigo>1</codigo> <descripcion>FONDO DE GARANTIA</descripcion> </gasto> <gasto> <codigo>2</codigo> <descripcion>GASTOS DE FRIGORIFICO</descripcion> </gasto> <gasto> <codigo>3</codigo> <descripcion>GUIA</descripcion> </gasto> <gasto> <codigo>4</codigo> <descripcion>FLETE</descripcion> </gasto> <gasto> <codigo>5</codigo> <descripcion>DERECHO DE REGISTRO</descripcion> </gasto> <gasto> <codigo>6</codigo> <descripcion>IPCVA</descripcion> </gasto> <gasto> <codigo>7</codigo> <descripcion>SERVICIO DE FAENA</descripcion> </gasto> <gasto> <codigo>8</codigo> <descripcion>ETIQUETADO</descripcion>` 

```
59
```

```
</gasto>
<gasto>
<codigo>9</codigo>
<descripcion>ARANCELFERIA</descripcion>
</gasto>
<gasto>
<codigo>10</codigo>
<descripcion>ARANCELREMATE</descripcion>
</gasto>
<gasto>
<codigo>11</codigo>
<descripcion>SELLOS</descripcion>
</gasto>
<gasto>
<codigo>12</codigo>
<descripcion>PSTA/DTA</descripcion>
</gasto>
<gasto>
<codigo>13</codigo>
<descripcion>DTE</descripcion>
</gasto>
<gasto>
<codigo>14</codigo>
<descripcion>CARAVANA</descripcion>
</gasto>
<gasto>
<codigo>15</codigo>
<descripcion>CONTROLYENTREGA</descripcion>
</gasto>
<gasto>
<codigo>16</codigo>
<descripcion>COMISION</descripcion>
</gasto>
<gasto>
<codigo>99</codigo>
<descripcion>OTROS</descripcion>
</gasto>
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2016-11-17T12:00:39</fechaHora>
</metadata>
</respuesta>
</ns2:ConsultarGastosResp>
</S:Body>
</S:Envelope>
```

#### **2.7.15** **<mark>Consultar Tipos de Tributos</mark>** 

**Nombre método** : consultarTributos 

**Descripción:** Retorna un listado con el código y descripción de los tipos de tributos. 

##### **2.7.15.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ 

```
60
```

`xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarTributosReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarTributosReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarTributosReq> es del tipo ConsultarTributosReq que engloba un único elemento <auth> del tipo Auth. 

##### **2.7.15.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarTributosResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!-0 o más repeticiones --> <tributo> <codigo>?</codigo> <descripcion>?</descripcion> </tributo> <!-0 o más repeticiones --> <tributoPorcino> <codigo>?</codigo> <descripcion>?</descripcion> </tributoPorcino> </respuesta> </ns2:ConsultarTributosResp> </S:Body> </S:Envelope>` 

Donde <ConsultarTributosResp> es del tipo ConsultarTributosRespuesta y contiene la etiqueta <respuesta> del tipo ConsultarTributosRespuesta. 

###### **2.7.15.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarTributosReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarTributosReq> </soapenv:Body>` 

```
61
```

```
</soapenv:Envelope>
```

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarTributosResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <tributo> <codigo>1</codigo> <descripcion>Impuestos nacionales</descripcion> </tributo> <tributo> <codigo>2</codigo> <descripcion>Impuestos provinciales</descripcion> </tributo> <tributo> <codigo>3</codigo> <descripcion>Impuestos municipales</descripcion> </tributo> <tributo> <codigo>4</codigo> <descripcion>Impuestos internos</descripcion> </tributo> <tributo> <codigo>5</codigo> <descripcion>IIBB</descripcion> </tributo> <tributo> <codigo>6</codigo> <descripcion>Percepción de IVA</descripcion> </tributo> <tributo> <codigo>7</codigo> <descripcion>Percepción de IIBB</descripcion> </tributo> <tributo> <codigo>8</codigo> <descripcion>Percepciones por Impuestos Municipales</descripcion> </tributo> <tributo> <codigo>9</codigo> <descripcion>Otras Percepciones</descripcion> </tributo> <tributo> <codigo>18</codigo> <descripcion>Retención IVA. RG 2616/2009</descripcion> </tributo> <tributo> <codigo>14</codigo> <descripcion>Retencion IIGG - RG 830</descripcion> </tributo> <tributo> <codigo>15</codigo> <descripcion>Retencion IVA - RG 3873</descripcion> </tributo> <tributo> <codigo>16</codigo>` 

```
62
```

```
<descripcion>PagoacuentaIVA-RG3873</descripcion>
</tributo>
<tributo>
<codigo>17</codigo>
<descripcion>PercepciónIVA.RG3873</descripcion>
</tributo>
<tributo>
<codigo>20</codigo>
<descripcion>PercepciónRG2126/06</descripcion>
</tributo>
<tributo>
<codigo>99</codigo>
<descripcion>Otros</descripcion>
</tributo>
<tributo>
<codigo>19</codigo>
<descripcion>RetenciónGanancias.RG2616/2009</descripcion>
</tributo>
<tributoPorcino>
<codigo>1</codigo>
<descripcion>Impuestosnacionales</descripcion>
</tributoPorcino>
<tributoPorcino>
<codigo>2</codigo>
<descripcion>Impuestosprovinciales</descripcion>
</tributoPorcino>
<tributoPorcino>
<codigo>3</codigo>
<descripcion>Impuestosmunicipales</descripcion>
</tributoPorcino>
<tributoPorcino>
<codigo>4</codigo>
<descripcion>Impuestosinternos</descripcion>
</tributoPorcino>
<tributoPorcino>
<codigo>5</codigo>
<descripcion>IIBB</descripcion>
</tributoPorcino>
<tributoPorcino>
<codigo>6</codigo>
<descripcion>PercepcióndeIVA</descripcion>
</tributoPorcino>
<tributoPorcino>
<codigo>7</codigo>
<descripcion>PercepcióndeIIBB</descripcion>
</tributoPorcino>
<tributoPorcino>
<codigo>8</codigo>
<descripcion>PercepcionesporImpuestos
```

```
Municipales</descripcion>
</tributoPorcino>
<tributoPorcino>
<codigo>9</codigo>
<descripcion>OtrasPercepciones</descripcion>
```

```
</tributoPorcino>
<tributoPorcino>
<codigo>18</codigo>
<descripcion>RetenciónIVA.RG2616/2009</descripcion>
</tributoPorcino>
```

```
63
```

```
<tributoPorcino>
<codigo>14</codigo>
<descripcion>RetencionIIGG-RG830</descripcion>
</tributoPorcino>
<tributoPorcino>
<codigo>99</codigo>
<descripcion>Otros</descripcion>
</tributoPorcino>
<tributoPorcino>
<codigo>19</codigo>
<descripcion>RetenciónGanancias.RG2616/2009</descripcion>
</tributoPorcino>
<tributoPorcino>
<codigo>20</codigo>
<descripcion>PercepciónRG2126/06</descripcion>
</tributoPorcino>
<tributoPorcino>
<codigo>21</codigo>
<descripcion>PagoacuentaIVA-RG4199</descripcion>
</tributoPorcino>
<tributoPorcino>
<codigo>22</codigo>
<descripcion>PercepciónIVARG4199</descripcion>
</tributoPorcino>
<tributoPorcino>
<codigo>23</codigo>
<descripcion>RetenciónIVA-RG4199</descripcion>
</tributoPorcino>
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2018-05-21T11:35:05</fechaHora>
</metadata>
</respuesta>
</ns2:ConsultarTributosResp>
</S:Body>
</S:Envelope>
```

#### **2.7.16** **<mark>Generación de liquidación y obtención del CAE</mark>** 

**Nombre método** : generarLiquidacion 

**Descripción:** Método para generar una liquidación y obtener el número de CAE. 

##### **2.7.16.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:GenerarLiquidacionReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> <solicitud> <codOperacion>?</codOperacion> <emisor>` 

```
64
```

```
<puntoVenta>?</puntoVenta>
<tipoComprobante>?</tipoComprobante>
<nroComprobante>?</nroComprobante>
<codCaracter>?</codCaracter>
<fechaInicioActividades>?</fechaInicioActividades>
<!--Optional:-->
<iibb>?</iibb>
<!--Optional:-->
<nroRUCA>?</nroRUCA>
<!--Optional:-->
<nroRenspa>?</nroRenspa>
<!--Optional:-->
<cuitAutorizado>?</cuitAutorizado>
</emisor>
<receptor>
<codCaracter>?</codCaracter>
<!--Optional:-->
<operador>
<cuit>?</cuit>
<!--Optional:-->
<iibb>?</iibb>
<!--Optional:-->
<nroRUCA>?</nroRUCA>
<!--Optional:-->
<nroRenspa>?</nroRenspa>
<!--Optional:-->
<cuitAutorizado>?</cuitAutorizado>
</operador>
</receptor>
<datosLiquidacion>
<fechaComprobante>?</fechaComprobante>
<fechaOperacion>?</fechaOperacion>
<!--Optional:-->
<lugarRealizacion>?</lugarRealizacion>
<codMotivo>?</codMotivo>
<!--Optional:-->
<fechaRecepcion>?</fechaRecepcion>
<!--Optional:-->
<fechaFaena>?</fechaFaena>
<!--Optional:-->
<frigorifico>
<cuit>?</cuit>
<nroPlanta>?</nroPlanta>
</frigorifico>
</datosLiquidacion>
<!--Zeroormorerepetitions:-->
<guia>
<nroGuia>?</nroGuia>
</guia>
<!--Zeroormorerepetitions:-->
<dte>
<nroDTE>?</nroDTE>
<nroRenspa>?</nroRenspa>
</dte>
<!--1ormorerepetitions:-->
<itemDetalleLiquidacion>
<!--Optional:-->
<cuitCliente>?</cuitCliente>
<codCategoria>?</codCategoria>
```

```
65
```

```
<tipoLiquidacion>?</tipoLiquidacion>
<cantidad>?</cantidad>
<precioUnitario>?</precioUnitario>
<!--Optional:-->
<alicuotaIVA>?</alicuotaIVA>
<!--Optional:-->
<tipoIVANulo>?</tipoIVANulo>
<!--Optional:-->
<cantidadCabezas>?</cantidadCabezas>
<raza>
<codRaza>?</codRaza>
<detalle>?</detalle>
</raza>
<!--Optional:-->
<nroTropa>?</nroTropa>
<!--Optional:-->
<codCorte>?</codCorte>
<!--Optional:-->
<cantidadKgVivo>?</cantidadKgVivo>
<!--Optional:-->
<precioRecupero>?</precioRecupero>
<!--Zeroormorerepetitions:-->
<liquidacionCompraAsociada>
<tipoComprobante>?</tipoComprobante>
<puntoVenta>?</puntoVenta>
<nroComprobante>?</nroComprobante>
<nroItem>?</nroItem>
<cantidadAsociada>?</cantidadAsociada>
</liquidacionCompraAsociada>
</itemDetalleLiquidacion>
<!--Zeroormorerepetitions:-->
<gasto>
<codGasto>?</codGasto>
<!--Optional:-->
<descripcion>?</descripcion>
<!--Optional:-->
<baseImponible>?</baseImponible>
<!--Optional:-->
<alicuota>?</alicuota>
<!--Optional:-->
<importe>?</importe>
<!--Optional:-->
<alicuotaIVA>?</alicuotaIVA>
<!--Optional:-->
<tipoIVANulo>?</tipoIVANulo>
</gasto>
<!--Zeroormorerepetitions:-->
<tributo>
<codTributo>?</codTributo>
<!--Optional:-->
<descripcion>?</descripcion>
<!--Optional:-->
<baseImponible>?</baseImponible>
<!--Optional:-->
<alicuota>?</alicuota>
<!--Optional:-->
<importe>?</importe>
</tributo>
<!--Optional:-->
```

```
66
```

```
<datosAdicionales>?</datosAdicionales>
</solicitud>
</wsl:GenerarLiquidacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

Donde <GenerarLiquidacionReq> es del tipo GenerarLiquidacionRequest que engloba los elementos <auth> y <solicitud> del tipo Auth y GenerarLiquidacionSolicitud respectivamente. 

Para un resumen de los valores permitidos según el tipo de operación ver Relaciones según operación. 

##### **2.7.16.2 Respuesta** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:GenerarLiquidacionResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <cabecera> <codOperacion>?</codOperacion> <cae>?</cae> <fechaVencimientoCae>?</fechaVencimientoCae> <nroCodigoBarras>?</nroCodigoBarras> <fechaProcesoARCA>?</fechaProcesoARCA> </cabecera> <ajuste> <tipoAjuste>?</tipoAjuste> <modoAjuste>?</modoAjuste> <comprobanteAjustado> <tipoComprobante>?</tipoComprobante> <puntoVenta>?</puntoVenta> <nroComprobante>?</nroComprobante> </comprobanteAjustado> </ajuste> <emisor> <puntoVenta>?</puntoVenta> <tipoComprobante>?</tipoComprobante> <nroComprobante>?</nroComprobante> <codCaracter>?</codCaracter> <fechaInicioActividades>?</fechaInicioActividades> <razonSocial>?</razonSocial> <iibb>?</iibb> <domicilioPuntoVenta>?</domicilioPuntoVenta> <situacionIVA>?</situacionIVA> <nroRUCA>?</nroRUCA> <nroRenspa>?</nroRenspa> <cuitAutorizado>?</cuitAutorizado> <nombreAutorizado>?</nombreAutorizado> </emisor> <receptor> <cuit>?</cuit> <tipoDoc>?</tipoDoc> <nroDoc>?</nroDoc> <nombre>?</nombre> <codCaracter>?</codCaracter> <iibb>?</iibb>` 

```
67
```

```
<nroRenspa>?</nroRenspa>
<nroRUCA>?</nroRUCA>
<cuitAutorizado>?</cuitAutorizado>
<nombreAutorizado>?</nombreAutorizado>
<situacionIVA>?</situacionIVA>
<domicilio>?</domicilio>
<nombreLocalidad>?</nombreLocalidad>
<codProvincia>?</codProvincia>
<codigoPostal>?</codigoPostal>
</receptor>
<datosLiquidacion>
<fechaComprobante>?</fechaComprobante>
<fechaOperacion>?</fechaOperacion>
<lugarRealizacion>?</lugarRealizacion>
<codMotivo>?</codMotivo>
<fechaRecepcion>?</fechaRecepcion>
<fechaFaena>?</fechaFaena>
<frigorifico>
<cuit>?</cuit>
<razonSocial>?</razonSocial>
<nroPlanta>?</nroPlanta>
</frigorifico>
</datosLiquidacion>
<guia>
<nroGuia>?</nroGuia>
</guia>
<dte>
<nroDTE>?</nroDTE>
<nroRenspa>?</nroRenspa>
</dte>
<itemDetalleLiquidacion>
<nroItem>?</nroItem>
<cuitCliente>?</cuitCliente>
<codCategoria>?</codCategoria>
<cantidad>?</cantidad>
<cantidadCabezas>?</cantidadCabezas>
<raza>
<codRaza>?</codRaza>
<detalle>?</detalle>
</raza>
<tipoLiquidacion>?</tipoLiquidacion>
<precioUnitario>?</precioUnitario>
<alicuotaIVA>?</alicuotaIVA>
<nroTropa>?</nroTropa>
<cantidadKgVivo>?</cantidadKgVivo>
<precioRecupero>?</precioRecupero>
<codCorte>?</codCorte>
<unidadMedida>?</unidadMedida>
<importeBruto>?</importeBruto>
<importeIVA>?</importeIVA>
<promedioKgVivo>?</promedioKgVivo>
<promedioUM>?</promedioUM>
<rinde>?</rinde>
<precioKgVivo>?</precioKgVivo>
<importeTotal>?</importeTotal>
<liquidacionCompraAsociada>
<tipoComprobante>?</tipoComprobante>
<puntoVenta>?</puntoVenta>
<nroComprobante>?</nroComprobante>
```

```
68
```

```
<cantidadAsociada>?</cantidadAsociada>
</liquidacionCompraAsociada>
</itemDetalleLiquidacion>
<gasto>
<codGasto>?</codGasto>
<descripcion>?</descripcion>
<baseImponible>?</baseImponible>
<alicuota>?</alicuota>
<importe>?</importe>
<alicuotaIVA>?</alicuotaIVA>
<importeIVA>?</importeIVA>
<tipoIVANulo>?</tipoIVANulo>
</gasto>
<tributo>
<codTributo>?</codTributo>
<descripcion>?</descripcion>
<baseImponible>?</baseImponible>
<alicuota>?</alicuota>
<importe>?</importe>
</tributo>
<datosAdicionales>?</datosAdicionales>
<resumenTotales>
<importeBruto>?</importeBruto>
<importeIVASobreBruto>?</importeIVASobreBruto>
<importeTotalGastos>?</importeTotalGastos>
<importeIVASobreGastos>?</importeIVASobreGastos>
<importeTotalTributos>?</importeTotalTributos>
<importeTotalNeto>?</importeTotalNeto>
</resumenTotales>
<pdf>?</pdf>
</respuesta>
</ns2:GenerarLiquidacionResp>
</S:Body>
</S:Envelope>
```

##### **2.7.16.3 Ejemplos** 

###### **Solicitud 1: Cuenta de Venta y Líquido Producto - Hacienda** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:GenerarLiquidacionReq> <auth> <token>?</token> <sign>?</sign> <cuit>111111111</cuit> </auth> <solicitud> <codOperacion>1</codOperacion> <emisor> <puntoVenta>3000</puntoVenta> <tipoComprobante>180</tipoComprobante> <nroComprobante>52</nroComprobante> <codCaracter>5</codCaracter> <fechaInicioActividades>2016-01-01</fechaInicioActividades> <iibb>123456789</iibb> <nroRUCA>305</nroRUCA> </emisor>` 

```
69
```

```
<receptor>
<codCaracter>3</codCaracter>
<operador>
<cuit>12222222222</cuit>
<iibb>3456</iibb>
<nroRenspa>22.123.1.12345/A4</nroRenspa>
</operador>
</receptor>
<datosLiquidacion>
<fechaComprobante>2016-11-12</fechaComprobante>
<fechaOperacion>2016-11-11</fechaOperacion>
<lugarRealizacion>'CORONELSUAREZ'</lugarRealizacion>
<codMotivo>6</codMotivo>
</datosLiquidacion>
<guia>
<nroGuia>1</nroGuia>
</guia>
<dte>
<nroDTE>123456789-2</nroDTE>
<nroRenspa>22.123.1.12345/45</nroRenspa>
</dte>
<itemDetalleLiquidacion>
<cuitCliente>12345688888</cuitCliente>
<codCategoria>51020102</codCategoria>
<tipoLiquidacion>1</tipoLiquidacion>
<cantidad>2</cantidad>
<precioUnitario>10</precioUnitario>
<alicuotaIVA>10.5</alicuotaIVA>
<raza>
<codRaza>1</codRaza>
</raza>
<liquidacionCompraAsociada>
<tipoComprobante>185</tipoComprobante>
<puntoVenta>3000</puntoVenta>
<nroComprobante>33</nroComprobante>
<cantidadAsociada>2</cantidadAsociada>
</liquidacionCompraAsociada>
</itemDetalleLiquidacion>
<gasto>
<codGasto>16</codGasto>
<baseImponible>230520.6</baseImponible>
<alicuota>3</alicuota>
<alicuotaIVA>10.5</alicuotaIVA>
</gasto>
<tributo>
<codTributo>5</codTributo>
<baseImponible>230520</baseImponible>
<alicuota>2.5</alicuota>
</tributo>
<tributo>
<codTributo>3</codTributo>
<importe>397</importe>
</tributo>
</solicitud>
</wsl:GenerarLiquidacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **Respuesta 1** 

```
70
```

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:GenerarLiquidacionResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <cabecera> <codOperacion>1</codOperacion> <cae>96465021584954</cae> <fechaVencimientoCae>2016-11-22</fechaVencimientoCae> <nroCodigoBarras>12222222222018000300096465021584954201611229</nroCodigoBarras> <fechaProcesoARCA>2016-11-16</fechaProcesoARCA> </cabecera> <emisor> <puntoVenta>3000</puntoVenta> <tipoComprobante>180</tipoComprobante> <nroComprobante>52</nroComprobante> <codCaracter>5</codCaracter> <fechaInicioActividades>2016-01-01</fechaInicioActividades> <razonSocial>LIQ-PECUARIACONSIGNATARIO/COMISIONISTA</razonSocial> <iibb>123456789</iibb> <domicilioPuntoVenta>FISCAL - 0001 - PASEO COLON 635 - CAPITAL FEDERAL</domicilioPuntoVenta> <situacionIVA>RI</situacionIVA> <nroRUCA>305</nroRUCA> </emisor> <receptor> <cuit>12222222222</cuit> <nombre>LIQ-PECUARIA-PRODUCTOR (Vendedor)</nombre> <codCaracter>3</codCaracter> <iibb>3456</iibb> <nroRenspa>22.123.1.12345/A4</nroRenspa> <situacionIVA>RI</situacionIVA> <domicilio>PASEO COLON 635</domicilio> <nombreLocalidad>CAPITAL FEDERAL</nombreLocalidad> <codProvincia>0</codProvincia> <codigoPostal>1426</codigoPostal> </receptor> <datosLiquidacion> <fechaComprobante>2016-11-12</fechaComprobante> <fechaOperacion>2016-11-11</fechaOperacion> <lugarRealizacion>'CORONEL SUAREZ'</lugarRealizacion> <codMotivo>6</codMotivo> </datosLiquidacion> <guia> <nroGuia>1</nroGuia> </guia> <dte> <nroDTE>123456789-2</nroDTE> <nroRenspa>22.123.1.12345/45</nroRenspa> </dte> <itemDetalleLiquidacion> <nroItem>1</nroItem> <cuitCliente>12345688888</cuitCliente> <codCategoria>51020102</codCategoria> <cantidad>2</cantidad> <raza> <codRaza>1</codRaza>` 

```
71
```

```
</raza>
<tipoLiquidacion>1</tipoLiquidacion>
<precioUnitario>10</precioUnitario>
<alicuotaIVA>10.5</alicuotaIVA>
<unidadMedida>Cabeza</unidadMedida>
<importeBruto>20.00</importeBruto>
<importeIVA>2.10</importeIVA>
<importeTotal>22.10</importeTotal>
<liquidacionCompraAsociada>
<tipoComprobante>185</tipoComprobante>
<puntoVenta>3000</puntoVenta>
<nroComprobante>33</nroComprobante>
<cantidadAsociada>2</cantidadAsociada>
</liquidacionCompraAsociada>
</itemDetalleLiquidacion>
<gasto>
<codGasto>16</codGasto>
<baseImponible>230520.6</baseImponible>
<alicuota>3.0</alicuota>
<importe>6915.62</importe>
<alicuotaIVA>10.5</alicuotaIVA>
<importeIVA>726.14</importeIVA>
</gasto>
<tributo>
<codTributo>5</codTributo>
<baseImponible>230520</baseImponible>
<alicuota>2.5</alicuota>
<importe>5763.00</importe>
</tributo>
<tributo>
<codTributo>3</codTributo>
<importe>397</importe>
</tributo>
<resumenTotales>
<importeBruto>20.00</importeBruto>
<importeIVASobreBruto>2.10</importeIVASobreBruto>
<importeTotalGastos>6915.62</importeTotalGastos>
<importeIVASobreGastos>726.14</importeIVASobreGastos>
<importeTotalTributos>6160.00</importeTotalTributos>
<importeTotalNeto>-13779.66</importeTotalNeto>
</resumenTotales>
<pdf>JVBERi0xLjQKJeLjz9MKNSAwIG9iago8PC9U...</pdf>
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2016-11-17T12:00:39</fechaHora>
</metadata>
</respuesta>
</ns2:GenerarLiquidacionResp>
</S:Body>
</S:Envelope>
```

###### **Solicitud 2: Liquidación de Compra** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:GenerarLiquidacionReq> <auth> <token>?</token>` 

```
72
```

```
<sign>?</sign>
<cuit>12345678900</cuit>
</auth>
<solicitud>
<codOperacion>4</codOperacion>
<emisor>
<puntoVenta>3000</puntoVenta>
<tipoComprobante>185</tipoComprobante>
<nroComprobante>33</nroComprobante>
<codCaracter>5</codCaracter>
<fechaInicioActividades>2000-01-01</fechaInicioActividades>
<iibb>1234567890</iibb>
<nroRUCA>305</nroRUCA>
</emisor>
<receptor>
<codCaracter>1</codCaracter>
<operador>
<cuit>31111111111</cuit>
<iibb>2345678</iibb>
<nroRenspa>22.123.1.12345/A4</nroRenspa>
</operador>
</receptor>
<datosLiquidacion>
<fechaComprobante>2016-11-12</fechaComprobante>
<fechaOperacion>2016-11-11</fechaOperacion>
<lugarRealizacion>'MERCEDES'</lugarRealizacion>
<codMotivo>2</codMotivo>
</datosLiquidacion>
<dte>
<nroDTE>443-1</nroDTE>
</dte>
<itemDetalleLiquidacion>
<cuitCliente>22222222222</cuitCliente>
<codCategoria>51020102</codCategoria>
<tipoLiquidacion>1</tipoLiquidacion>
<cantidad>40</cantidad>
<precioUnitario>5000</precioUnitario>
<alicuotaIVA>10.5</alicuotaIVA>
<raza>
<codRaza>1</codRaza>
</raza>
</itemDetalleLiquidacion>
<gasto>
<codGasto>16</codGasto>
<baseImponible>230520.6</baseImponible>
<alicuota>3</alicuota>
<alicuotaIVA>10.5</alicuotaIVA>
</gasto>
<tributo>
<codTributo>3</codTributo>
<baseImponible>10000</baseImponible>
<alicuota>5</alicuota>
</tributo>
</solicitud>
</wsl:GenerarLiquidacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

```
73
```

###### **Respuesta 2:** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:GenerarLiquidacionResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <cabecera> <codOperacion>4</codOperacion> <cae>96465021584941</cae> <fechaVencimientoCae>2016-11-22</fechaVencimientoCae> <nroCodigoBarras>31111111111018500300096465021584941201611227</nroCodigoBarras> <fechaProcesoARCA>2016-11-16</fechaProcesoARCA> </cabecera> <emisor> <puntoVenta>3000</puntoVenta> <tipoComprobante>185</tipoComprobante> <nroComprobante>33</nroComprobante> <codCaracter>5</codCaracter> <fechaInicioActividades>2000-01-01</fechaInicioActividades> <razonSocial>LIQ-PECUARIACONSIGNATARIO/COMISIONISTA</razonSocial> <iibb>1234567890</iibb> <domicilioPuntoVenta>FISCAL - 0001 - PASEO COLON 635 - CAPITAL FEDERAL</domicilioPuntoVenta> <situacionIVA>RI</situacionIVA> <nroRUCA>305</nroRUCA> </emisor> <receptor> <cuit>31111111111</cuit> <nombre>LIQ-PECUARIA-COMPRADOR (Productor)</nombre> <codCaracter>1</codCaracter> <iibb>2345678</iibb> <nroRenspa>22.123.1.12345/A4</nroRenspa> <situacionIVA>EX</situacionIVA> <domicilio>PASEO COLON 635</domicilio> <nombreLocalidad>CAPITAL FEDERAL</nombreLocalidad> <codProvincia>0</codProvincia> <codigoPostal>1426</codigoPostal> </receptor> <datosLiquidacion> <fechaComprobante>2016-11-12</fechaComprobante> <fechaOperacion>2016-11-11</fechaOperacion> <lugarRealizacion>'MERCEDES'</lugarRealizacion> <codMotivo>2</codMotivo> </datosLiquidacion> <dte> <nroDTE>443-1</nroDTE> </dte> <itemDetalleLiquidacion> <nroItem>1</nroItem> <cuitCliente>22222222222</cuitCliente> <codCategoria>51020102</codCategoria> <cantidad>40</cantidad> <raza> <codRaza>1</codRaza> </raza> <tipoLiquidacion>1</tipoLiquidacion> <precioUnitario>5000</precioUnitario>` 

```
74
```

```
<alicuotaIVA>10.5</alicuotaIVA>
<unidadMedida>Cabeza</unidadMedida>
<importeBruto>200000.00</importeBruto>
<importeTotal>200000.00</importeTotal>
</itemDetalleLiquidacion>
<gasto>
<codGasto>16</codGasto>
<baseImponible>230520.6</baseImponible>
<alicuota>3.0</alicuota>
<importe>6915.62</importe>
</gasto>
<tributo>
<codTributo>3</codTributo>
<baseImponible>10000</baseImponible>
<alicuota>5.0</alicuota>
<importe>500.00</importe>
</tributo>
<resumenTotales>
<importeBruto>200000.00</importeBruto>
<importeTotalGastos>6915.62</importeTotalGastos>
<importeTotalTributos>500.00</importeTotalTributos>
<importeTotalNeto>207415.62</importeTotalNeto>
</resumenTotales>
<pdf>JVBERi0xLjQKJeLjz9MKNSAwIG9iago8PC9U...</pdf>
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2016-11-17T12:00:39</fechaHora>
</metadata>
</respuesta>
</ns2:GenerarLiquidacionResp>
</S:Body>
</S:Envelope>
```

###### **Solicitud 3: Liquidación de Compra Directa** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:GenerarLiquidacionReq> <auth> <token>?</token> <sign>?</sign> <cuit>30160000402</cuit> </auth> <solicitud> <codOperacion>5</codOperacion> <emisor> <puntoVenta>3000</puntoVenta> <tipoComprobante>189</tipoComprobante> <nroComprobante>8</nroComprobante> <codCaracter>4</codCaracter> <fechaInicioActividades>2010-01-01</fechaInicioActividades> <iibb>11111111</iibb> <nroRuca>300</nroRuca> </emisor> <receptor> <codCaracter>3</codCaracter> <operador> <cuit>22222222222</cuit>` 

```
75
```

```
<iibb>4444444</iibb>
<nroRenspa>55.555.5.66666/55</nroRenspa>
</operador>
</receptor>
<datosLiquidacion>
<fechaComprobante>2016-11-10</fechaComprobante>
<fechaOperacion>2016-10-06</fechaOperacion>
<codMotivo>1</codMotivo>
<fechaRecepcion>2016-09-28</fechaRecepcion>
<fechaFaena>2016-10-06</fechaFaena>
</datosLiquidacion>
<dte>
<nroDTE>888888888-8</nroDTE>
<nroRenspa>55.555.5.55555/55</nroRenspa>
</dte>
<dte>
<nroDTE>988888888-8</nroDTE>
<nroRenspa>55.555.5.55555/55</nroRenspa>
</dte>
<itemDetalleLiquidacion>
<codCategoria>510101</codCategoria>
<tipoLiquidacion>3</tipoLiquidacion>
<cantidad>205</cantidad>
<precioUnitario>56.355</precioUnitario>
<cantidadCabezas>1</cantidadCabezas>
<raza>
<codRaza>1</codRaza>
</raza>
<cantidadKgVivo>355</cantidadKgVivo>
</itemDetalleLiquidacion>
<itemDetalleLiquidacion>
<codCategoria>1205</codCategoria>
<tipoLiquidacion>3</tipoLiquidacion>
<cantidad>13126</cantidad>
<precioUnitario>56.355</precioUnitario>
<cantidadCabezas>53</cantidadCabezas>
<raza>
<codRaza>2</codRaza>
</raza>
<cantidadKgVivo>22721</cantidadKgVivo>
</itemDetalleLiquidacion>
<itemDetalleLiquidacion>
<codCategoria>51020102</codCategoria>
<tipoLiquidacion>3</tipoLiquidacion>
<cantidad>591</cantidad>
<precioUnitario>56.355</precioUnitario>
<cantidadCabezas>2</cantidadCabezas>
<raza>
<codRaza>1</codRaza>
</raza>
<cantidadKgVivo>1023</cantidadKgVivo>
</itemDetalleLiquidacion>
<gasto>
<codGasto>4</codGasto>
<baseImponible>5000</baseImponible>
<alicuota>2</alicuota>
</gasto>
<gasto>
<codGasto>99</codGasto>
```

```
76
```

```
<descripcion>Traslado</descripcion>
<importe>24.2</importe>
</gasto>
<tributo>
<codTributo>5</codTributo>
<baseImponible>5000</baseImponible>
<alicuota>2</alicuota>
</tributo>
<tributo>
<codTributo>99</codTributo>
<descripcion>Gastosvarios</descripcion>
<importe>150</importe>
</tributo>
<datosAdicionales>Liquidacionespecial</datosAdicionales>
</solicitud>
</wsl:GenerarLiquidacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **Respuesta 3:** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:GenerarLiquidacionResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <cabecera> <codOperacion>5</codOperacion> <cae>96462021598300</cae> <fechaVencimientoCae>2016-11-20</fechaVencimientoCae>` 

```
<nroCodigoBarras>22222222222018900300096462021598300201611206</nroCodigoBarras>
<fechaProcesoARCA>2016-11-17</fechaProcesoARCA>
</cabecera>
<emisor>
<puntoVenta>3000</puntoVenta>
<tipoComprobante>189</tipoComprobante>
<nroComprobante>8</nroComprobante>
<codCaracter>4</codCaracter>
<fechaInicioActividades>2010-01-01</fechaInicioActividades>
<razonSocial>LIQ-PECUARIA-COMPRADOR(noProductor)</razonSocial>
<iibb>11111111</iibb>
<domicilioPuntoVenta>LOCALESYESTABLECIMIENTOS-0001-PASEO
COLON635-CAPITALFEDERAL</domicilioPuntoVenta>
<situacionIVA>EX</situacionIVA>
<nroRuca>300</nroRuca>
</emisor>
<receptor>
<cuit>22222222222</cuit>
<nombre>LIQ-PECUARIA-VENDEDOR(Noproductor)</nombre>
<codCaracter>3</codCaracter>
<iibb>4444444</iibb>
<nroRenspa>55.555.5.66666/55</nroRenspa>
<situacionIVA>EX</situacionIVA>
<domicilio>PASEOCOLON635</domicilio>
<nombreLocalidad>CAPITALFEDERAL</nombreLocalidad>
<codProvincia>0</codProvincia>
<codigoPostal>1426</codigoPostal>
</receptor>
<datosLiquidacion>
```

```
77
```

```
<fechaComprobante>2016-11-10</fechaComprobante>
<fechaOperacion>2016-10-06</fechaOperacion>
<codMotivo>1</codMotivo>
<fechaRecepcion>2016-09-28</fechaRecepcion>
<fechaFaena>2016-10-06</fechaFaena>
</datosLiquidacion>
<dte>
<nroDTE>888888888-8</nroDTE>
<nroRenspa>55.555.5.55555/55</nroRenspa>
</dte>
<dte>
<nroDTE>988888888-8</nroDTE>
<nroRenspa>55.555.5.55555/55</nroRenspa>
</dte>
<itemDetalleLiquidacion>
<nroItem>1</nroItem>
<codCategoria>510101</codCategoria>
<cantidad>205</cantidad>
<cantidadCabezas>1</cantidadCabezas>
<raza>
<codRaza>1</codRaza>
</raza>
<tipoLiquidacion>3</tipoLiquidacion>
<precioUnitario>56.355</precioUnitario>
<cantidadKgVivo>355</cantidadKgVivo>
<unidadMedida>Kg.Carne</unidadMedida>
<importeBruto>11552.78</importeBruto>
<promedioKgVivo>355.00</promedioKgVivo>
<promedioUM>205.00</promedioUM>
<rinde>57.75</rinde>
<precioKgVivo>32.54</precioKgVivo>
<importeTotal>11552.78</importeTotal>
</itemDetalleLiquidacion>
<itemDetalleLiquidacion>
<nroItem>2</nroItem>
<codCategoria>1205</codCategoria>
<cantidad>13126</cantidad>
<cantidadCabezas>53</cantidadCabezas>
<raza>
<codRaza>2</codRaza>
</raza>
<tipoLiquidacion>3</tipoLiquidacion>
<precioUnitario>56.355</precioUnitario>
<cantidadKgVivo>22721</cantidadKgVivo>
<unidadMedida>Kg.Carne</unidadMedida>
<importeBruto>739715.73</importeBruto>
<promedioKgVivo>428.70</promedioKgVivo>
<promedioUM>247.66</promedioUM>
<rinde>57.77</rinde>
<precioKgVivo>32.56</precioKgVivo>
<importeTotal>739715.73</importeTotal>
</itemDetalleLiquidacion>
<itemDetalleLiquidacion>
<nroItem>3</nroItem>
<codCategoria>51020102</codCategoria>
<cantidad>591</cantidad>
<cantidadCabezas>2</cantidadCabezas>
<raza>
<codRaza>1</codRaza>
```

```
78
```

```
</raza>
<tipoLiquidacion>3</tipoLiquidacion>
<precioUnitario>56.355</precioUnitario>
<cantidadKgVivo>1023</cantidadKgVivo>
<unidadMedida>Kg.Carne</unidadMedida>
<importeBruto>33305.80</importeBruto>
<promedioKgVivo>511.50</promedioKgVivo>
<promedioUM>295.50</promedioUM>
<rinde>57.77</rinde>
<precioKgVivo>32.56</precioKgVivo>
<importeTotal>33305.80</importeTotal>
</itemDetalleLiquidacion>
<gasto>
<codGasto>4</codGasto>
<baseImponible>5000</baseImponible>
<alicuota>2.0</alicuota>
<importe>100.00</importe>
</gasto>
<gasto>
<codGasto>99</codGasto>
<descripcion>Traslado</descripcion>
<importe>24.2</importe>
</gasto>
<tributo>
<codTributo>5</codTributo>
<baseImponible>5000</baseImponible>
<alicuota>2.0</alicuota>
<importe>100.00</importe>
</tributo>
<tributo>
<codTributo>99</codTributo>
<descripcion>Gastosvarios</descripcion>
<importe>150</importe>
</tributo>
<datosAdicionales>Liquidacionespecial</datosAdicionales>
<resumenTotales>
<importeBruto>784574.31</importeBruto>
<importeTotalGastos>124.20</importeTotalGastos>
<importeTotalTributos>250.00</importeTotalTributos>
<importeTotalNeto>784200.11</importeTotalNeto>
</resumenTotales>
<pdf>JVBERi0xLjQKJeLjz9MKNSAwIG9iago8PC9U...</pdf>
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2016-11-17T12:00:39</fechaHora>
</metadata>
</respuesta>
</ns2:GenerarLiquidacionResp>
</S:Body>
</S:Envelope>
```

#### **2.7.17** **<mark>Consultar una liquidación por número de comprobante</mark>** 

**Nombre método** : consultarLiquidacionPorNroComprobante 

**Descripción:** Busca una liquidación según el punto de venta, tipo y número de comprobante y retorna información detallada de la misma. 

```
79
```

##### **2.7.17.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarLiquidacionPorNroComprobanteReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> <solicitud> <puntoVenta>?</puntoVenta> <tipoComprobante>?</tipoComprobante> <nroComprobante>?</nroComprobante> </solicitud> </wsl:ConsultarLiquidacionPorNroComprobanteReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarLiquidacionPorNroComprobanteReq> es del tipo ConsultarLiquidacionPorNroComprobanteRequest que engloba los elementos <auth> y <solicitud> de los tipos Auth y ConsultarLiquidacionPorNroComprobanteSolicitud respectivamente. 

##### **2.7.17.2 Respuesta** 

El esquema es similar al del método generarLiquidacion. El mensaje retorna el elemento <ConsultarLiquidacionPorNroComprobanteResp> del tipo ConsultarLiquidacionPorNroComprobanteResponse que contiene la etiqueta <respuesta> del tipo LiquidacionDetalleRespuesta idéntica a la etiqueta <respuesta> del método generarLiquidacion. 

##### **2.7.17.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body>` 

```
<wsl:ConsultarLiquidacionPorNroComprobanteReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>11111111111</cuit>
</auth>
<solicitud>
<puntoVenta>3000</puntoVenta>
<tipoComprobante>180</tipoComprobante>
<nroComprobante>52</nroComprobante>
</solicitud>
</wsl:ConsultarLiquidacionPorNroComprobanteReq>
```

```
80
```

```
</soapenv:Body>
</soapenv:Envelope>
```

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarLiquidacionPorNroComprobanteResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <cabecera> <codOperacion>1</codOperacion> <cae>96465021584954</cae> <fechaVencimientoCae>2016-11-22</fechaVencimientoCae> <nroCodigoBarras>20160001608018000300096465021584954201611229</nroCodigoBarras> <fechaProcesoARCA>2016-11-16</fechaProcesoARCA> </cabecera> <emisor> <puntoVenta>3000</puntoVenta> <tipoComprobante>180</tipoComprobante> <nroComprobante>52</nroComprobante> <codCaracter>5</codCaracter> <fechaInicioActividades>2016-01-01</fechaInicioActividades> <razonSocial>LIQ-PECUARIACONSIGNATARIO/COMISIONISTA</razonSocial> <iibb>123456789</iibb> <domicilioPuntoVenta>FISCAL - 0001 - PASEO COLON 635 - CAPITAL FEDERAL</domicilioPuntoVenta> <situacionIVA>RI</situacionIVA> <nroRUCA>305</nroRUCA> </emisor> <receptor> <cuit>22222222222</cuit> <nombre>LIQ-PECUARIA-PRODUCTOR (Vendedor)</nombre> <codCaracter>3</codCaracter> <iibb>3456</iibb> <nroRenspa>22.123.1.12345/A4</nroRenspa> <situacionIVA>RI</situacionIVA> <domicilio>PASEO COLON 635</domicilio> <nombreLocalidad>CAPITAL FEDERAL</nombreLocalidad> <codProvincia>0</codProvincia> <codigoPostal>1426</codigoPostal> </receptor> <datosLiquidacion> <fechaComprobante>2016-11-12</fechaComprobante> <fechaOperacion>2016-11-11</fechaOperacion> <lugarRealizacion>'CORONEL SUAREZ'</lugarRealizacion> <codMotivo>6</codMotivo> </datosLiquidacion> <guia> <nroGuia>1</nroGuia> </guia> <dte> <nroDTE>418-1</nroDTE> <nroRenspa>22.123.1.12345/45</nroRenspa> </dte> <itemDetalleLiquidacion> <nroItem>1</nroItem> <cuitCliente>30160000364</cuitCliente>` 

```
81
```

```
<codCategoria>51020102</codCategoria>
<cantidad>2</cantidad>
<raza>
<codRaza>1</codRaza>
</raza>
<tipoLiquidacion>1</tipoLiquidacion>
<precioUnitario>10</precioUnitario>
<alicuotaIVA>10.5</alicuotaIVA>
<unidadMedida>Cabeza</unidadMedida>
<importeBruto>20</importeBruto>
<importeIVA>2.1</importeIVA>
<importeTotal>22.1</importeTotal>
<liquidacionCompraAsociada>
<tipoComprobante>185</tipoComprobante>
<puntoVenta>3000</puntoVenta>
<nroComprobante>33</nroComprobante>
<cantidadAsociada>2</cantidadAsociada>
</liquidacionCompraAsociada>
</itemDetalleLiquidacion>
<gasto>
<codGasto>16</codGasto>
<baseImponible>230520.6</baseImponible>
<alicuota>3.0</alicuota>
<importe>6915.62</importe>
<alicuotaIVA>10.5</alicuotaIVA>
<importeIVA>726.14</importeIVA>
</gasto>
<tributo>
<codTributo>5</codTributo>
<baseImponible>230520</baseImponible>
<alicuota>2.5</alicuota>
<importe>5763</importe>
</tributo>
<tributo>
<codTributo>3</codTributo>
<importe>397</importe>
</tributo>
<resumenTotales>
<importeBruto>20</importeBruto>
<importeIVASobreBruto>2.1</importeIVASobreBruto>
<importeTotalGastos>6915.62</importeTotalGastos>
<importeIVASobreGastos>726.14</importeIVASobreGastos>
<importeTotalTributos>6160</importeTotalTributos>
<importeTotalNeto>-13779.66</importeTotalNeto>
</resumenTotales>
<pdf>JVBERi0xLjQKJeLjz9MKNSAwIG9iago8PC9U...</pdf>
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2016-11-17T12:27:47</fechaHora>
</metadata>
</respuesta>
</ns2:ConsultarLiquidacionPorNroComprobanteResp>
</S:Body>
</S:Envelope>
```

#### **2.7.18** **<mark>Ajuste de liquidación</mark>** 

**Nombre método** : ajustarLiquidacion 

```
82
```

**Descripción:** Método para generar un ajuste sobre una liquidación y obtener el número de CAE. 

**Existen 3 modos de ajuste:** 

- **Físico** : Son los que se realizan sobre las cantidades que se identificaron en la unidad de medida en el comprobante a ajustar. 

- **Monetario** : Son los que afectan a los valores (precios) según sea el tipo de liquidación indicada en el comprobante a original. 

- **Financiero** : Son para ajustar, o agregar Gastos y/o Tributos sobre el comprobante a ajustar. 

**Nota** : No pueden indicarse ajustes Físicos y Monetarios conjuntamente pero sí se pueden combinar ajustes Físicos o Monetarios con Financieros. 

Los ajustes pueden ser del siguiente tipo: 

- **Crédito** : Se utiliza para indicar que el ajuste realiza una reducción en los datos del comprobante original. 

- **Débito** : Se utiliza para indicar que el ajuste realiza un incremento en los datos del comprobante orifinal. 

##### **2.7.18.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:GenerarAjusteReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> <solicitud> <tipoAjuste>?</tipoAjuste> <fechaComprobante>?</fechaComprobante> <emisor> <puntoVenta>?</puntoVenta> <nroComprobante>?</nroComprobante> <comprobanteAAjustar> <tipoComprobante>?</tipoComprobante> <puntoVenta>?</puntoVenta> <nroComprobante>?</nroComprobante> </comprobanteAAjustar> </emisor> <!--Zero or more repetitions:--> <itemDetalleAjusteLiquidacion> <!--Optional:--> <cuitCliente>?</cuitCliente> <codCategoria>?</codCategoria> <tipoLiquidacion>?</tipoLiquidacion>` 

```
83
```

```
<codRaza>?</codRaza>
<!--Optional:-->
<ajusteFisico>
<cantidad>?</cantidad>
<!--Optional:-->
<cantidadCabezas>?</cantidadCabezas>
<!--Optional:-->
<cantidadKgVivo>?</cantidadKgVivo>
</ajusteFisico>
<!--Optional:-->
<ajusteMonetario>
<precioUnitario>?</precioUnitario>
<!--Optional:-->
<precioRecupero>?</precioRecupero>
</ajusteMonetario>
<!--Zeroormorerepetitions:-->
<ajusteCompraAsociada>
<tipoComprobante>?</tipoComprobante>
<puntoVenta>?</puntoVenta>
<nroComprobante>?</nroComprobante>
<cantidadAsociada>?</cantidadAsociada>
</ajusteCompraAsociada>
</itemDetalleAjusteLiquidacion>
<!--Optional:-->
<ajusteFinanciero>
<!--Zeroormorerepetitions:-->
<gasto>
<codGasto>?</codGasto>
<!--Optional:-->
<descripcion>?</descripcion>
<!--Optional:-->
<baseImponible>?</baseImponible>
<!--Optional:-->
<alicuota>?</alicuota>
<!--Optional:-->
<importe>?</importe>
<!--Optional:-->
<alicuotaIVA>?</alicuotaIVA>
<!--Optional:-->
<tipoIVANulo>?</tipoIVANulo>
</gasto>
<!--Zeroormorerepetitions:-->
<tributo>
<codTributo>?</codTributo>
<!--Optional:-->
<descripcion>?</descripcion>
<!--Optional:-->
<baseImponible>?</baseImponible>
<!--Optional:-->
<alicuota>?</alicuota>
<!--Optional:-->
<importe>?</importe>
</tributo>
</ajusteFinanciero>
<!--Optional:-->
<datosAdicionales>?</datosAdicionales>
</solicitud>
</wsl:GenerarAjusteReq>
</soapenv:Body>
```

```
84
```

```
</soapenv:Envelope>
```

Donde <GenerarAjusteReq> es del tipo GenerarAjusteReques que engloba los elementos <auth> y <solicitud> del tipo Auth y GenerarAjusteSolicitud respectivamente. 

##### **2.7.18.2 Respuesta** 

El esquema es similar al del método generarLiquidacion. El mensaje retorna el elemento <GenerarAjusteResp> del tipo GenerarAjusteResponse que contiene la etiqueta <respuesta> del tipo LiquidacionDetalleRespuesta idéntica a la etiqueta <respuesta> del método generarLiquidacion. 

##### **2.7.18.3 Ejemplos** 

###### **Solicitud 1: Ajuste Sobre Liquidación de Compra Directa** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header /> <soapenv:Body> <wsl:GenerarAjusteReq> <auth> <token>?</token> <sign>?</sign> <cuit>33160000339</cuit> </auth> <solicitud> <fechaComprobante>2017-01-06</fechaComprobante> <tipoAjuste>C</tipoAjuste> <emisor> <tipoComprobante>186</tipoComprobante> <puntoVenta>3000</puntoVenta> <nroComprobante>35</nroComprobante> <comprobanteAAjustar> <tipoComprobante>186</tipoComprobante> <puntoVenta>2000</puntoVenta> <nroComprobante>4</nroComprobante> </comprobanteAAjustar> </emisor> <itemDetalleAjusteLiquidacion> <nroItemAjustar>3</nroItemAjustar> <ajusteMonetario> <precioUnitario>15.995</precioUnitario> </ajusteMonetario> </itemDetalleAjusteLiquidacion> <itemDetalleAjusteLiquidacion> <nroItemAjustar>4</nroItemAjustar> <codCategoria>510901</codCategoria> <tipoLiquidacion>2</tipoLiquidacion> <codRaza>2</codRaza> <ajusteMonetario> <precioUnitario>2</precioUnitario> </ajusteMonetario>` 

- `</itemDetalleAjusteLiquidacion>` 

```
<datosAdicionales>Ajustesobreliquidaciondecompra
```

```
directa
```

```
85
```

```
</datosAdicionales>
</solicitud>
</wsl:GenerarAjusteReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:GenerarAjusteResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <cabecera> <codOperacion>5</codOperacion> <cae>97029023118043</cae> <fechaVencimientoCae>2017-01-16</fechaVencimientoCae> <fechaProcesoARCA>2017-01-09</fechaProcesoARCA> </cabecera> <ajuste> <tipoAjuste>C</tipoAjuste> <modoAjuste>Monetario</modoAjuste> <comprobanteAjustado> <tipoComprobante>186</tipoComprobante> <puntoVenta>2000</puntoVenta> <nroComprobante>3</nroComprobante> </comprobanteAjustado> </ajuste> <emisor> <puntoVenta>3000</puntoVenta> <tipoComprobante>186</tipoComprobante> <nroComprobante>34</nroComprobante> <codCaracter>1</codCaracter> <fechaInicioActividades>2006-04-10</fechaInicioActividades> <razonSocial>LIQ-PECUARIA-COMPRADOR (Productor 2)</razonSocial> <domicilioPuntoVenta>LOCALES Y ESTABLECIMIENTOS - 0001 - PASEO COLON 635 - CAPITAL FEDERAL</domicilioPuntoVenta> <situacionIVA>RI</situacionIVA> <nroRenspa>55.555.5.55555/55</nroRenspa> </emisor> <receptor> <cuit>20160001624</cuit> <nombre>LIQ-PECUARIA-PRODUCTOR (Vendedor)</nombre> <codCaracter>2</codCaracter> <nroRenspa>55.555.5.55555/55</nroRenspa> <situacionIVA>RI</situacionIVA> <domicilio>PASEO COLON 635</domicilio> <nombreLocalidad>CAPITAL FEDERAL</nombreLocalidad> <codProvincia>0</codProvincia> <codigoPostal>1426</codigoPostal> </receptor> <datosLiquidacion> <fechaComprobante>2017-01-06</fechaComprobante> <fechaOperacion>2016-12-27</fechaOperacion> <codMotivo>4</codMotivo> </datosLiquidacion> <itemDetalleLiquidacion> <nroItem>1</nroItem> <codCategoria>5108</codCategoria>` 

```
86
```

```
<cantidad>1500</cantidad>
<raza>
<codRaza>1</codRaza>
</raza>
<tipoLiquidacion>1</tipoLiquidacion>
<precioUnitario>15.995</precioUnitario>
<alicuotaIVA>10.5</alicuotaIVA>
<unidadMedida>Cabeza</unidadMedida>
<importeBruto>23992.50</importeBruto>
<importeIVA>2519.21</importeIVA>
<importeTotal>26511.71</importeTotal>
</itemDetalleLiquidacion>
<itemDetalleLiquidacion>
<nroItem>2</nroItem>
<codCategoria>510901</codCategoria>
<cantidad>15000</cantidad>
<cantidadCabezas>650</cantidadCabezas>
<raza>
<codRaza>2</codRaza>
</raza>
<tipoLiquidacion>2</tipoLiquidacion>
<precioUnitario>2</precioUnitario>
<alicuotaIVA>10.5</alicuotaIVA>
<unidadMedida>Kg.Vivo</unidadMedida>
<importeBruto>30000.00</importeBruto>
<importeIVA>3150.00</importeIVA>
<promedioUM>23.08</promedioUM>
<importeTotal>33150.00</importeTotal>
</itemDetalleLiquidacion>
<datosAdicionales>preubaajustefisicodebitoconagregadodeun
gasto</datosAdicionales>
<resumenTotales>
<importeBruto>53992.50</importeBruto>
<importeIVASobreBruto>5669.21</importeIVASobreBruto>
<importeTotalGastos>0</importeTotalGastos>
<importeIVASobreGastos>0</importeIVASobreGastos>
<importeTotalTributos>0</importeTotalTributos>
<importeTotalNeto>59661.71</importeTotalNeto>
</resumenTotales>
<pdf>JVBERi0xLjQKJeLjz9MKNSAwIG9iago8PC9U...</pdf>
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2017-01-09T11:05:19</fechaHora>
</metadata>
</respuesta>
</ns2:GenerarAjusteResp>
</S:Body>
</S:Envelope>
```

###### **Solicitud 2: Anulación de Liquidación de Compra:** Este ejemplo es un ajuste que anula la Liquidación de Compra (CAE 96465021584941) generada en <u>Solicitud Liquidación de Compra.</u> 

Para anular una liquidación se combinan el ajuste físico y financiero. Por cada ítem de la liquidación original, se realiza un ajuste físico con la misma cantidad informada en la liquidación, y además, en caso de corresponder, se informan los tributos y gastos de la liquidación original. 

```
87
```

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:GenerarAjusteReq> <auth> <token>?</token> <sign>?</sign> <cuit>12345678900</cuit> </auth> <solicitud> <tipoAjuste>C</tipoAjuste> <fechaComprobante>2016-11-20</fechaComprobante> <emisor> <tipoComprobante>185</tipoComprobante> <puntoVenta>3000</puntoVenta> <nroComprobante>40</nroComprobante> <comprobanteAAjustar> <tipoComprobante>185</tipoComprobante> <puntoVenta>3000</puntoVenta> <nroComprobante>33</nroComprobante> </comprobanteAAjustar> </emisor> <itemDetalleAjusteLiquidacion> <nroItem>1</nroItem> <ajusteFisico> <cantidad>40</cantidad> </ajusteFisico> </itemDetalleAjusteLiquidacion> <ajusteFinanciero> <gasto> <codGasto>16</codGasto> <baseImponible>230520.6</baseImponible> <alicuota>3</alicuota> <alicuotaIVA>10.5</alicuotaIVA> </gasto> <tributo> <codTributo>3</codTributo> <baseImponible>10000</baseImponible> <alicuota>5</alicuota> </tributo> </ajusteFinanciero> </solicitud> </wsl:GenerarAjusteReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 2:** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:GenerarLiquidacionResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <cabecera> <codOperacion>4</codOperacion> <cae>96465021589999</cae> <fechaVencimientoCae>2016-12-22</fechaVencimientoCae> <fechaProcesoARCA>2016-11-16</fechaProcesoARCA> </cabecera>` 

```
88
```

```
<ajuste>
<tipoAjuste>C</tipoAjuste>
<modoAjuste>Fisico</modoAjuste>
<comprobanteAjustado>
<tipoComprobante>185</tipoComprobante>
<puntoVenta>3000</puntoVenta>
<nroComprobante>333</nroComprobante>
</comprobanteAjustado>
</ajuste>
<emisor>
<puntoVenta>3000</puntoVenta>
<tipoComprobante>185</tipoComprobante>
<nroComprobante>40</nroComprobante>
<codCaracter>5</codCaracter>
<fechaInicioActividades>2000-01-01</fechaInicioActividades>
<razonSocial>LIQ-PECUARIA-
CONSIGNATARIO/COMISIONISTA</razonSocial>
<iibb>1234567890</iibb>
<domicilioPuntoVenta>FISCAL-0001-PASEOCOLON635-CAPITAL
FEDERAL</domicilioPuntoVenta>
<situacionIVA>RI</situacionIVA>
<nroRUCA>305</nroRUCA>
</emisor>
<receptor>
<cuit>31111111111</cuit>
<nombre>LIQ-PECUARIA-COMPRADOR(Productor)</nombre>
<codCaracter>1</codCaracter>
<iibb>2345678</iibb>
<nroRenspa>22.123.1.12345/A4</nroRenspa>
<situacionIVA>EX</situacionIVA>
<domicilio>PASEOCOLON635</domicilio>
<nombreLocalidad>CAPITALFEDERAL</nombreLocalidad>
<codProvincia>0</codProvincia>
<codigoPostal>1426</codigoPostal>
</receptor>
<datosLiquidacion>
<fechaComprobante>2016-11-20</fechaComprobante>
<fechaOperacion>2016-11-11</fechaOperacion>
<lugarRealizacion>'MERCEDES'</lugarRealizacion>
<codMotivo>2</codMotivo>
</datosLiquidacion>
<dte>
<nroDTE>443-1</nroDTE>
</dte>
<itemDetalleLiquidacion>
<nroItem>1</nroItem>
<cuitCliente>22222222222</cuitCliente>
<codCategoria>51020102</codCategoria>
<cantidad>40</cantidad>
<raza>
<codRaza>1</codRaza>
</raza>
<tipoLiquidacion>1</tipoLiquidacion>
<precioUnitario>5000</precioUnitario>
<alicuotaIVA>10.5</alicuotaIVA>
<unidadMedida>Cabeza</unidadMedida>
<importeBruto>200000.00</importeBruto>
<importeTotal>200000.00</importeTotal>
</itemDetalleLiquidacion>
```

```
89
```

```
<gasto>
<codGasto>16</codGasto>
<baseImponible>230520.6</baseImponible>
<alicuota>3.0</alicuota>
<importe>6915.62</importe>
</gasto>
<tributo>
<codTributo>3</codTributo>
<baseImponible>10000</baseImponible>
<alicuota>5.0</alicuota>
<importe>500.00</importe>
</tributo>
<resumenTotales>
<importeBruto>200000.00</importeBruto>
<importeTotalGastos>6915.62</importeTotalGastos>
<importeTotalTributos>500.00</importeTotalTributos>
<importeTotalNeto>207415.62</importeTotalNeto>
</resumenTotales>
<pdf>JVBERi0xLjQKJeLjz9MKNSAwIG9iago8PC9U...</pdf>
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2016-11-20T12:54:12</fechaHora>
</metadata>
</respuesta>
</ns2:GenerarLiquidacionResp>
</S:Body>
</S:Envelope>
```

## **3 Definiciones de Tipos de Datos** 

### **3.1 Tipos de Datos Simples** 

Los datos simples tienen una longitud determinada. Según el tipo base se pueden dar los siguientes casos: 

- Longitud **N** : El campo tiene longitud fija de N dígitos o caracteres. 

- Longitud **M-N** : El campo tiene longitud variable de tamaño M a N, siendo M<N. 

- Longitud **E.F** : Campo numérico decimal donde la parte entera tiene E dígitos y la parte fraccionaria tiene F dígitos. 

|**Tipo**|**Base**|**Longi**<br>**tud**|**Restricciones / Notas**|
|---|---|---|---|
|**CUIT**|long|11|--|
|**IIBB**|string|1-15|--|
|**PuntoVenta**|int|1-5|Valores desde 1 hasta 99999.|



```
90
```

|**TipoDocumento**|string|--|Valores permitidos:<br>•<br>•<br>•<br>•<br>DNI<br>LE<br>LC<br>OTRO|
|---|---|---|---|
|**NroDocumento**|long|1-8|Número de hasta 8 dígitos.|
|**CodigoLocalidad**|int|1-6|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarLocalidadesPorProvincia.|
|**CodigoProvincia**|short|1-2|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarProvincias.|
|**CodigoPostal**|short|1-4|Valores desde 1 hasta 9999.|
|**Texto{N}**|string|N|Cadena alfanumérica de hasta N<br>caracteres de longitud. Ej: Texto80,<br>Texto1000.|
|**AlicuotaIVA**|decimal|--|Valores permitidos:<br>•<br>•<br>10.5<br>21|
|**Importe**|decimal|13.3|Valores desde 0.001 hasta<br>9999999999999.999|
|**BigDecimal**|decimal|17.3|--|
|**AlicuotaTributo**|decimal|2.3|Valores desde 0.001 hasta 99.999|
|**AlicuotaGasto**|decimal|2.3|Valores desde -99.999 hasta<br>99.999|
|**Cantidad**|int|1-5|--|
|**Kilogramos**|int|1-5|--|
|**CodigoOperacion**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarOperaciones.|
|**TipoComprobante**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarTiposComprobante.|



```
91
```

|**NroComprobante**|int|1-8|Valores desde 1 hasta 99999999.|
|---|---|---|---|
|**TipoLiquidacion**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarTiposLiquidacion.|
|**CodigoCaracter**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarCaracteresParticipante.|
|**CodigoMotivo**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarMotivos.|
|**CodigoGasto**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarGastos.|
|**CodigoTributo**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarTributos.|
|**CodigoCategoria**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarCategorias.|
|**CodigoRaza**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarRazas.|
|**CodigoCorte**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarCortes.|
|**NroRUCA**|long|1-10|--|
|**NroRenspa**|string|17|Acepta valores coincidentes con la<br>siguiente expresión regular: "(0[0-<br>9]|1[0-9]|2[0-3])[.]\d{3}[.]\d{1}.\d{5}<br>[/]\w{2}". Ej:01.123.1.12345/A4.|
|**NroDTE**|string|--|Acepta valores coincidentes con la<br>siguiente expresión regular: "\d{1,9}<br>[-]\d{1}". Ej: 123456789-0, 125-3.|
|**NroGuia**|string|1-50|Cadena alfanumérica de 1 a 50<br>caracteres de longitud.|
|**NroTropa**|long|1-10|--|



```
92
```

|**NroPlanta**|int|1-7|--|
|---|---|---|---|
|**TipoAjuste**|string|1|Valores posibles:<br>•<br>•<br>C: Crédito.<br>D: Débito.|
|**NumeroItem**|int|1-5|Valores de 1 a 10000.|
|**PrecioRecupero**|decimal|13.3|Valores desde 0.000 hasta<br>9999999999999.999|
|**TipoIVANulo**|string|2|Valores permitidos:<br>•<br>•<br>•<br>•<br>NG: No Gravado.<br>NA: No Alcanzado.<br>EX: Exento.<br>TF: Exento – Ley 19640.|



_Tabla 7: Tipos de Datos Simples_ 

### **3.2 Tipos de Datos Complejos** 

Los campos dentro de un tipo complejo tienen una multiplicidad (M) determinada, esto es, cuantas veces puede o debe aparecer la etiqueta de dicho campo. Las distintas variantes son: 

- 0..1: Campo opcional que se especifica como máximo una sola vez. 

- 0..*: Campo opcional que se especifica cero, una o muchas veces. 

- 1..1: Campo obligatorio que se especifica una vez. 

- 1..*: Campo obligatorio que se especifica una o más veces. 

El tipo de dato simple y la multiplicidad que define a un atributo tiene relevancia dentro de los tipos complejos utilizados en los _request_ o solicitud. El principal objetivo es ordenar y restringir el ingreso de datos por parte del usuario. 

En el _response_ o respuesta, los tipos simple y multiplicidad son ignorados en la documentación, ya que es la respuesta por parte de los servidores de ARCA. Por simplicidad, en los tipos de datos complejos pertenecientes exclusivamente a datos de respuesta, se declaran los atributos con multiplicidad opcional (0..1 o 0..*) y se definen con los tipos base (string, float, int, etc.). 

**Campo Descripción M Tipo Auth** : Información asociada a la autenticación y autorización requerida para la utilización del WS. 

```
93
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|token|Token devuelto por el WSAA.|1..1|string|
|sign|Signatura devuelta por el<br>WSAA.|1..1|string|
|cuit|CUIT del contribuyente emisor o<br>representado|1..1|Cuit|
|**Errores**: Listado d<br>uno de los método|.<br>e los errores producidos en el proces<br>s del servicio.<br>|amien|to de la llamada a<br>|
|error|Detalledelerror.|0..*|CodigoDescripcion|
|**Metadata**: Informa|<br>ción adicional.<br>|||
|servidor|Nombre del equipo que procesó<br>la solicitud.|0..1|string|
|fechaHora|Fecha y hora de proceso del<br>resonse|0..1|datetime|
|**CodigoDescripcio**<br>descripción.<br>|p.<br>**n**: Información de un objeto con cam<br>|pos d|e código y<br>|
|codigo|Código alfanumérico.|1..1|string|
|descripcion|Mensaje descriptivo.|1..1|string|
|**DummyRespuest**|**a**:|||
|appserver|Estado de la aplicación.|0..1|string|
|authserver|Estado de la autenticación y<br>autorización.|0..1|string|
|dbserver|Estado de la base de datos.|0..1|string|
|**ConsultarProvinc**|**iasRespuesta**: Listado de provincias|y pos|ibles errores.|
|provincia|Información de provincia.|0..*|CodigoDescripcion|
|errores|Listadodeerrores|01|Errores|
|**ConsultarLocalida**<br>para la consulta de|.<br>**desPorProvinciaSolicitud**: Recibe <br> localidades.|..<br> el cód|igo de provincia|
|codProvincia|Código de provincia.|1..1|CodProvincia|



```
94
```


![](images/WSLSP__manual_wslsp_1.7.pdf-0095-00.png)


<!-- Start of picture text -->
Campo Descripción M Tipo<br>ConsultarLocalidadesPorProvinciaRespuesta : Listado de localidades por<br>provincia y posibles errores.<br>localidad Información de localidad. 0..* CodigoDescripcion<br>errores Listado de errores. 0..1 Errores<br>ConsultarUltNroComprobantePorPtoVtaSolicitud : Parámetros de consulta<br>para obtener el último número de comprobante según punto de venta y tipo de<br>comprobante.<br>puntoVenta Número de punto de venta. 1..1 PuntoVenta<br>tipoComprobante Tipo de comprobante. 1..1 TipoComprobante<br>ConsultarUltimoNroComprobantePorPtoVtaRespuesta : Último número de<br>comprobante registrado por ARCA según punto de venta y tipo de comprobante.<br>nroComprobante Número de comprobante. 0..1 long<br>errores Listado de errores. 0..1 Errores<br>ConsultarPuntosVentaRespuesta: Listado de puntos de venta permitidos para<br>la emisión de comprobantes por web services.<br>Código y descripción del punto<br>puntoVenta 0..* CodigoDescripcion<br>de venta.<br>errores Listado de errores. 0..1 Errores<br>ConsultarOperacionesRespuesta: Listado de operaciones permitidas.<br>Código y descripción de la<br>operacion operación para liquidaciones de 0..* CodigoDescripcion<br>especies vacunas.<br>Código y descripción de la<br>operacionPorcina operación para liquidaciones de 0..* CodigoDescripcion<br>especies porcinas.<br>errores Listado de errores. 0..1 Errores<br>ConsultarTiposComprobanteRespuesta: Listado de tipos de comprobantes<br>permitidos.<br>Código y descripción del tipo de<br>tipoComprobante 0..* CodigoDescripcion<br>comprobante.<br><!-- End of picture text -->

```
95
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|errores|Listado de errores.|0..1|Errores|
|**ConsultarTiposLiqu**<br>permitidas.|**idacionRespuesta: **Listado de tip|os de l|iquidaciones|
|tipoLiquidacion|Código y descripción del tipo de<br>liquidación.|0..*|CodigoDescripcion|
|errores|Listado de errores.|0..1|Errores|
|**ConsultarCaractere**<br>receptor permitidos.|**sParticipanteRespuesta: **Listado|de car|acteres de emisor y|
|caracter|Código y descripción del<br>carácter para liquidaciones de<br>especies vacunas.|0..*|CodigoDescripcion|
|caracterPorcino|Código y descripción del<br>carácter para liquidaciones de<br>especies porcinas.|0..*|CodigoDescripcion|
|errores|Listado de errores.|0..1|Errores|
|**ConsultarCategoria**|**sRespuesta: **Listado de tipos de c|ategor|ías.|
|categoria|Código y descripción de la<br>categoría para liquidaciones de<br>especies vacunas.|0..*|CodigoDescripcion|
|categoriaPorcina|Código y descripción de la<br>categoría para liquidaciones de<br>especies porcinas.|0..*|CodigoDescripcion|
|errores|Listado de errores.|0..1|Errores|
|**ConsultarMotivosR**|**espuesta: **Listado de tipos motivos|.||
|motivo|Código y descripción del motivo.|0..*|CodigoDescripcion|
|errores|Listado de errores.|0..1|Errores|
|**ConsultarRazasRes**|**puesta: **Listado de razas.<br>|||
|raza|Código y descripción de la raza<br>para liquidaciones de especies<br>vacunas.|0..*|CodigoDescripcion|



```
96
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|razaPorcina|Código y descripción de la raza<br>para liquidaciones de especies<br>porcinas.|0..*|CodigoDescripcion|
|errores|Listado de errores.|0..1|Errores|
|**ConsultarCortesRe**|**spuesta**: Listado de cortes.<br>|||
|corte|Código y descripción del tipo de<br>corte para especies vacunas.|0..*|CodigoDescripcion|
|cortePorcino|Código y descripción del tipo de<br>corte para especies porcinas.|0..*|CodigoDescripcion|
|errores|Listado de errores.|0..1|Errores|
|**ConsultarGastosRe**|**spuesta**: Listados de gastos.<br>|||
|gasto|Código y descripción del tipo de<br>gasto.|0..*|CodigoDescripcion|
|errores|Listado de errores.|0..1|Errores|
|**ConsultarTributosR**|**espuesta**: Listado de tributos.<br>|||
|tributo|Código y descripción del tipo de<br>tributo que aplican a especies<br>vacunas.|0..*|CodigoDescripcion|
|tributoPorcino|Código y descripción del tipo de<br>tributo que aplican a especies<br>porcinas.|0..*|CodigoDescripcion|
|errores|Listado de errores.|0..1|Errores|
|**ConsultarLiquidaci**<br>búsqueda / consulta|**onPorNroComprobanteSolicitud: **<br> de una liquidación emitida.<br>|Pará|metros para la|
|puntoVenta|Número de punto de venta del<br>comprobante a consultar.|1..1|PuntoVenta|
|tipoComprobante|Tipo de comprobante del<br>comprobante a consultar.|1..1|TipoComprobante|
|nroComprobante|Número de comprobante del<br>comprobante a consultar.|1..1|NroComprobante|



```
97
```

|**Campo**<br>**EmisorSolicitud: **Da|**Descripción**<br>tos del emisor para el alta de una l<br>|**M**<br>iquidac|**Tipo**<br>ión.|
|---|---|---|---|
|puntoVenta|Número de punto de venta de<br>emisión.|1..1|PuntoVenta|
|tipoComprobante|Tipo de comprobante del<br>comprobante a consultar.|1..1|TipoComprobante|
|nroComprobante|Número de comprobante.|1..1|NroComprobante|
|codCaracter|Código de carácter.|1..1|CodigoCaracter|
|fechaInicioActivida<br>des|Fecha de inicio de actividades.|1..1|date|
|iibb|Número de Ingresos Brutos.|0..1|IIBB|
|nroRUCA|Número de RUCA. Obligatorio<br>siempre que el carácter del<br>emisor sea 2,4,5,6,7 y 9. Para<br>caracteres 1 y 3<br>(Productor/criador, Invernador)<br>no se deberá informar.|0..1|NroRUCA|
|nroRenspa|Número de Renspa. Si el<br>carácter es 1,2 o 3 será<br>obligatorio su ingreso.<br>Para el resto de los caracteres<br>(4,5,6,7 y 9) no se deberá<br>informar.|0..1|NroRenspa|
|cuitAutorizado<br>**ReceptorOperador**<br>contribuyente con nú|CUIT de la persona autorizada<br>para comprar hacienda.<br>•<br>Liquidación de compra<br>Directa: Cuando la CUIT del<br>emisor tenga carácter 4 o 9, y<br>además esté inscripto en el<br>registro, deberá indicarse la<br>CUIT del autorizado.<br>**Solicitud**: Datos del receptor cuan<br>mero de CUIT.|0..1<br>do es u|CUIT<br>n ciudadano|
|cuit|Número de CUIT.|1..1|CUIT|
|iibb|Número de Ingresos Brutos.|0..1|IIBB|



```
98
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|nroRUCA|Número de RUCA. Obligatorio<br>siempre que el carácter del<br>receptor sea 2,4,5,6,7 y 9. Para<br>caracteres 1 y 3<br>(Productor/criador, Invernador)<br>no se deberá informar.|0..1|NroRUCA|
|nroRenspa|Número de Renspa. Si el<br>carácter es 1,2 o 3 será<br>obligatorio su ingreso.<br>Para el resto de los caracteres<br>(4,5,6,7 y 9) no se deberá<br>informar.|0..1|NroRenspa|
|cuitAutorizado<br>**ReceptorSolicitud: **|CUIT de la persona autorizada<br>para comprar hacienda.<br>•<br>Liquidación de compra:<br>Cuando la CUIT del receptor<br>tenga carácter 4 o 9, y<br>además esté inscripto en el<br>registro, deberá indicarse la<br>CUIT del autorizado.<br>Datos del receptor para el alta de u|0..1<br>na liqu|CUIT<br>idación.|
|codCaracter|Código de carácter.|1..1|CodigoCaracter|
|operador|Datos del receptor con CUIT.|0..1|ReceptorOperadorS<br>liid|
|**FrigorificoSolicitud**|**: **Datos del frigorífico para el alta d|e una l|octu<br>iquidación.|
|cuit|CUIT frigorífico.|1..1|CUIT|
|nroPlanta|Número de planta.|1..1|NroPlanta|
|**DatosLiquidacionS**|**olicitud: **Datos generales para el a|lta de|una liquidación.|
|fechaComprobante|Fecha de comprobante.|1..1|date|
|fechaOperacion|Fecha de la operación.|1..1|date|
|lugarRealizacion|Feria, mercado, lugar de<br>realización.|0..1|Texto50|



```
99
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|codMotivo|Código de motivo.|1..1|CodigoMotivo|
|fechaRecepcion|Fecha de recepción / ingreso.<br>•<br>Obligatorio cuando el<br>motivo es faena.<br>•<br>Liquidación compra directa<br>y venta directa: Se envía si<br>el carácter del emisor es 4<br>o 9.<br>•<br>Liquidación cuenta de<br>venta y líquido producto:<br>Se envía si el carácter del<br>emisor es 6 Consignatario<br>directo.|0..1|date|
|fechaFaena|Fecha de faena.<br>•<br>Obligatorio cuando el<br>motivo es faena.<br>•<br>Liquidación compra directa<br>y venta directa: Se envía si<br>el carácter del emisor es 4<br>o 9.<br>•<br>Liquidación cuenta de<br>venta y líquido producto:<br>Se envía si el carácter del<br>emisor es 6 Consignatario<br>directo.|0..1|date|
|frigorifico<br>**GuiaSolicitud: **Dato<br>|Datos de frigorífico. Campo<br>obligatorio para operaciones<br>2/102 y 3/103 y nulo para las<br>operaciones 1/101, 5/105 y 6.<br>s de guías para el alta de una liquid<br>|0..1<br>ación.<br>|FrigorificoSolicitud<br>|
|nroGuia|Númerodeguía.|1..1|NroGuia|
|**DTESolicitud:**Datos|<br> de DTE para el alta de una liquidac|ión.||
|nroDTE|Número de DTE.|1..1|NroDTE|
|nroRenspa|Número de Renspa.|0..1|NroRenspa|



```
100
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|**Nota**: La informació<br>excepción de la ope<br>información, el N° d<br>operación 4.|n sobre DTE se envía para todas la<br>ración=3. Dentro de las operacione<br>e Renspa se informa en todos los c|s oper<br>s que s<br>asos s|aciones a<br>e envía dicha<br>alvo en la|
|**LiquidacionCompra**<br>el alta o ajuste de un<br>Hacienda (código de <br>más comprobantes a<br>la suma de <cantida<br>tipoComprobante|**Asociada**: Datos de liquidaciones <br>a liquidación “Cuenta de Venta y Lí<br> operación = 1/101)”. Cada ítem de <br>sociados y la cantidad informada e<br>dAsociada> de los comprobantes as<br>Tipo de comprobante. Sólo se<br>aceptan los tipos “Liquidación de <br>Compra” (códigos 183, 185).|de com<br>quido <br> la ven<br>n el íte<br>ociad<br>1..1|pra asociadas en<br>Producto –<br>ta debe tener uno <br>m debe ser igual a<br>os.<br>TipoComprobante|
|puntoVenta|Punto de venta.|1..1|PuntoVenta|
|nroComprobante|Número de comprobante.|1..1|NroComprobante|
|nroItem|N° del ítem asociado.|1..1|NumeroItem|
|cantidadAsociada|Cantidad a asociar.|1..1|Cantidad|
|**ItemDetalleLiquidac**<br>liquidación.|**ionSolicitud**: Listado de detalles e|n el alt|a de una|
|cuitCliente|CUIT cliente. Obligatorio solo<br>para las Liquidaciones de<br>Compra (183-185) y Cuenta de<br>Venta y Líquido Producto<br>Hacienda (180-182) y sus<br>respectivos Ajustes. Para el<br>resto de las liquidaciones no se<br>deberá informar.|0..1|CUIT|
|codCategoria|Código de categoría.|1..1|CodigoCategoria|
|tipoLiquidacion|Tipo de liquidación.|1..1|TipoLiquidacion|
|cantidad|Cantidad.|1..1|Cantidad|
|precioUnitario|Precio unitario.|1..1|Importe|
|alicuotaIVA|Alicuota IVA. Los valores<br>permitidos por ítem son: 10.5 o<br>21.|0..1|AlicuotaIVA|



**LiquidacionCompraAsociada** : Datos de liquidaciones de compra asociadas en el alta o ajuste de una liquidación “Cuenta de Venta y Líquido Producto – Hacienda (código de operación = 1/101)”. Cada ítem de la venta debe tener uno o más comprobantes asociados y la cantidad informada en el ítem debe ser igual a la suma de <cantidadAsociada> de los comprobantes asociados. 

```
101
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|tipoIVANulo|Exención de IVA. El único valor<br>permitido para los ítems de la<br>liquidación es TF.|0..1|TipoIVANulo|
|cantidadCabezas|Cantidad de cabezas. Sólo se<br>informa si tipo de liquidación es<br>distinto a “Por Cabeza”.|0..1|Cantidad|
|raza|Raza.|1..1|Raza|
|nroTropa|Número de tropa. Para Código<br>de Operación 2/102 y 3/103 será<br>obligatorio. Para Código de<br>Operación 5/105, si emisor es<br>4/102 o 9/103f, será obligatorio.|0..1|NroTropa|
|codCorte|Código de corte.|0..1|CodigoCorte|
|cantidadKgVivo|Cantidad de Kilogramos vivo.|0..1|Kilogramos|
|precioRecupero|Precio de recupero/subproducto.|0..1|PrecioRecupero|
|liquidacionCompra<br>Asociada|Datos de liquidación de compra<br>asociada a un ítem de la<br>liquidación. Sólo se informa para<br>tipo de operación es 1/101<br>(Cuenta de Venta y Líquido<br>Producto – Hacienda).|0..*|LiquidacionCompra<br>Asociada|
|**Notas: **Ver sección I<br>tipos<br>de<br>comprobant|nforme<br>de<br>alicuota<br>de<br>IVA<br>y<br>confor<br>es<br>.|mación|de<br>importes<br>según|



###### **GastoSolicitud:** Datos de gastos incluidos en el alta de una liquidación. 

|codGasto|Código de tipo de gasto.|1..1|CodigoGasto|
|---|---|---|---|
|descripcion|Descripción de gasto. Sólo debe<br>indicarse cuando codGasto es<br>igual a 99 (Otros).|0..1|Texto80|
|baseImponible|Base Imponible.|0..1|Importe|
|alicuota|Alicuota.|0..1|AlicuotaGasto|
|importe|Importe.|0..1|Importe|



```
102
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|alicuotaIVA|Alicuota IVA. Campo obligatorio<br>para comprobantes tipo A y B.|0..1|AlicuotaIVA|
|tipoIVANulo|Tipo IVA nulo. Obligatorio<br>cuando no se informa<br>alicuotaIVA.|0..1|TipoIVANulo|



###### **Notas** : 

- <baseImponible> <alicuota> <importe>:La obligatoriedad de envío del campo importe es mutuamente excluyente con los campos baseImponible y alícuota. 

- <importe> <alicuotaIVA>: En caso de corresponder, el importese informe con IVA incluído. 

- <baseImponible> <alicuota> <alicuotaIVA>: En caso de corresponder, la base imponible se informa con IVA incluído. 

- Ver Informe de alicuota de IVA y conformación de importes según tipos de comprobantes. 

|**TributoSolicitud: **D<br>|atos de tributos incluidos en el alta <br>|de una l<br>|iquidación.<br>|
|---|---|---|---|
|codTributo|Código de tipo de tributo.|1..1|CodigoTributo|
|descripcion|Descripción del tributo. Sólo<br>debe indicarse cuando<br>codTributo es igual a 99 (Otros).|0..1|Texto80|
|baseImponible|Base imponible.|0..1|Importe|
|alicuota|Alicuota.|0..1|AlicuotaTributo|
|importe|Importe|0..1|Importe|



Nota: La obligatoriedad de envío del campo importe es mutuamente excluyente con los campos baseImponible y alícuota. 

|**GenerarLiquidacio**<br>necesaria para la s|**nSolicitud: **Elemento principal con<br>olicitud de alta de una liquidación.|toda la|información|
|---|---|---|---|
|codOperacion|Código de operación.|1..1|CodigoOperacion|
|emisor|Datos del emisor.|1..1|EmisorSolicitud|
|receptor|Datos del receptor.|1..1|ReceptorSolicitud|



```
103
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|datosLiquidacion|Datos generales de la<br>liquidación.|1..1|DatosLiquidacionSol<br>icitud|
|guia|Guía.|0..*|GuiaSolicitud|
|dte|DTE.|0..*|DTESolicitud|
|itemDetalleLiquidac<br>ion|Detalle de item de liquidación.|1..*|ItemDetalleLiquidaci<br>onSolicitud|
|gasto|Gasto incluido en la liquidación.|0..*|GastoSolicitud|
|tributo|Tributo incluido en la liquidación.<br>Los tributos 15-17 y 22-23 serán<br>generados automáticamente<br>según corresponda (RG 3873/<br>RG 4199), por lo que no deben<br>informarse en el request.|0..*|TributoSolicitud|
|datosAdicionales|Datos adicionales.|0..1|Texto1000|
|**CabeceraLiquidacio**<br>emitida.|**nRespuesta: **Información de cabe|cera d|e una liquidación|
|codOperacion|Código de operación.|0..1|int|
|cae|Número de CAE (Código de<br>Autorización Electrónica)|0..1|long|
|fechaVencimientoC<br>ae|Fecha de vencimiento del CAE.|0..1|date|
|nroCodigoBarras|Número de código de barras del<br>CAE.|0..1|string|
|fechaProcesoARCA|Fecha de proceso del alta de<br>|0..1|date|
|**EmisorRespuesta: **I|liquidación.<br>nformación del emisor de una liqui|dación|emitida.|
|puntoVenta|Punto de venta de emisión.|0..1|int|
|tipoComprobante|Tipo de comprobante.|0..1|int|
|codCaracter|Código de carácter.|0..1|int|
|nroComprobante|Número de comprobante.|0..1|long|



```
104
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|razonSocial|Razón social del emisor.|0..1|string|
|iibb|Número de ingresos brutos.|0..1|string|
|domicilioPuntoVent<br>a|Domicilio del punto de venta.|0..1|string|
|situacionIVA|Situación frente al IVA.|0..1|string|
|fechaInicioActivida<br>des|Fecha de inicio de actividades.|0..1|date|
|nroRUCA|Número de RUCA.|0..1|int|
|nroRenspa|Número de Renspa.|0..1|string|
|cuitAutorizado|CUIT persona autorizada a<br>comprar la hacienda.|0..1|int|
|nombreAutorizado|Nombre de persona autorizada<br>lhid|0..1|long|
||a comprar a acena.|||
|**ReceptorRespuesta**|**: **Información del receptor de una|liquidación|emitida.|
|cuit|CUIT.|0..1|long|
|tipoDoc|Tipo de documento.|0..1|string|
|nroDoc|Número de documento.|0..1|long|
|nombre|Nombre Razón Social.|0..1|string|
|codCaracter|Código de carácter.|0..1|int|
|iibb|Número de Ingresos Brutos.|0..1|string|
|nroRenspa|Número de Renspa.|0..1|string|
|cuitAutorizado|CUIT persona autorizada a<br>comprar la hacienda.|0..1|int|
|nombreAutorizado|Nombre de persona autorizada<br>a comprar la hacienda.|0..1|long|
|situacionIVA|Situación frente a IVA.|0..1|string|



```
105
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|domicilio|Domicilio del receptor (nombre<br>calle + número).|0..1||
|nombreLocalidad|Nombre de localidad.|0..1|string|
|codProvincia|Código de provincia.|0..1|string|
|codigoPostal|Código postal|0..1|int|
|**FrigorificoRespues**|**ta: **Información del frigorífico de un|a liquid|ación emitida.|
|cuit|CUIT.|0..1|long|
|razonSocial|Razón social.|0..1|string|
|nroPlanta|Número de planta.|0..1|int|
|**DatosLiquidacionR**|**espuesta: **Información general de|una liq|uidación emitida.|
|fechaComprobante|Fecha del comprobante.|0..1|date|
|fechaOperacion|Fecha de operación.|0..1|date|
|lugarRealizacion|Feria, mercado, lugar de<br>realización.|0..1|string|
|codMotivo|Código motivo.|0..1|int|
|fechaRecepcion|Fecha de recepción.|0..1|date|
|fechaFaena|Fecha de faena.|0..1|date|
|frigorifico|Datos de frigorífico.|0..1|FrigorificoRespuesta|
|**GuiaRespuesta: **Inf|ormación de las guías de una liqui|dación|emitida.|
|nroGuia|NúmerodeGuía.|0..1|string|
|**DTERespuesta: **Info|<br>rmación de os DTE de una liquida|ción em|itida.<br>|
|nroDTE|Número de DTE.|0..1|long|
|nroRenspa|Número de Renspa.|0..1|string|
|**ItemDetalleLiquidac**<br>emitida. Ver Cálculos|**ionRespuesta: **Información del d<br><br>por<br>ítem<br> para un detalle de los ca|etalle d<br>mpos c|e una liquidación<br>alculados.|



```
106
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|nroItem|N° del ítem en la liquidación.<br>Este valor es asignado<br>automáticamente en la<br>generación de la liquidación con<br>la finalidad de identificar de<br>manera unívoca el ítem dentro<br>de lamisma.|0..1|int|
|cuitCliente|CUIT de cliente.|0..1|long|
|codCategoria|Código de categoría.|0..1|int|
|cantidad|Cantidad.|0..1|int|
|cantidadCabezas|Cantidad de cabezas.|0..1|int|
|raza|Raza|1..1|Raza|
|tipoLiquidacion|Tipo de liquidación.|0..1|int|
|precioUnitario|Precio unitario.|0..1|BigDecimal|
|alicuotaIVA|Alicuota IVA.|0..1|float|
|tipoIVANulo|Exención de IVA.|0..1|string|
|nroTropa|Número de tropa.|0..1|long|
|cantidadKgVivo|Cantidad Kg vivo.|0..1|int|
|precioRecupero|Precio de recupero.|0..1|BigDecimal|
|codCorte|Código de corte.|0..1|int|
|unidadMedida|Unidad de medida.|0..1|string|
|importeBruto|Importe bruto.|0..1|BigDecimal|
|importeIVA|Importe IVA.|0..1|BigDecimal|
|promedioKgVivo|Promedio Kg vivo.|0..1|BigDecimal|
|promedioUM|Promedio unidad de medida.|0..1|BigDecimal|
|rinde|Rinde.|0..1|BigDecimal|



```
107
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|precioKgVivo|Precio Kg vivo.|0..1|BigDecimal|
|importeTotal|Precio Kg vivo.|0..1|BigDecimal|
|liquidacionCompra<br>Asociada|Datos de liquidación de compra<br>asociada.|0..*|LiquidacionCompra<br>Asociada|
|**GastoRespuesta: **In<br>Gastos<br> para un detal|formación de gastos incluidos en u<br>le de campos calculados.|na liqu|idación emitida. Ver|
|codGasto|Código de tipo de gasto.|0..1|int|
|descripcion|Descripción del gasto.|0..1|string|
|baseImponible|Base imponible.|0..1|float|
|alicuota|Alicuota.|0..1|float|
|importe|Importe. Alicuota aplicada a la<br>base impnible.|0..1|BigDecimal|
|alicuotaIVA|Alicuota IVA.|0..1|float|
|importeIVA|Importe IVA. Alicuota de IVA<br>aplicada al importe.|0..1|BigDecimal|
|tipoIVANulo|Tipo de IVA nulo.|0..1|String|
|**TributoRespuesta: **I<br>Ver Tributos<br> para un|nformación de tributos incluidos en<br> detalle de campos calculados.|una li|quidación emitida.|
|codTributo|Código del tipo de tributo.|0..1|int|
|descripcion|Descripción del tributo.|0..1|string|
|baseImponible|Importe base impnoible.|0..1|BigDecimal|
|alicuota|Alicuota.|0..1|float|
|importe|Importe. Alicuota aplicada a la<br>|0..1|BigDecimal|
|**ResumenTotalesRe**<br>emitida. Ver Resume|base imponible.<br>**spuesta: **Resumen de importes tot<br>n<br>importe<br>totales<br> para un detalle d|ales d<br>e camp|e una liquidación<br>os calculados.|
|importeBruto|Importe bruto.|0..1|BigDecimal|



```
108
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|importeIVASobreBr <br>uto|Importe de IVA sobre el importe<br>bruto.|0..1|BigDecimal|
|importeTotalGastos|Importe total de los gastos<br>incluidos.|0..1|BigDecimal|
|importeIVASobreG <br>astos|Importe IVA sobre el total de los<br>gastos incluidos.|0..1|B<br>igDecimal|
|importeTotalTributo <br>s|Importe total de los tributos<br>incluidos.|..1<br>0|BigDecimal|
|importeTotalNeto|Importe total neto.|0..1|BigDecimal|



**LiquidacionDetalleRespuesta:** Elemento principal con toda la información disponible de una liquidación emitida. Este elemento se retorna el alta de una liquidación como también en los métodos de consultas de liquidaciones ya emitidas. 

|cabecera|Datos de cabecera de la<br>liquidación.|0..1|CabeceraLiquidacio<br>nRespuesta|
|---|---|---|---|
|ajuste|Datos adicionales en caso de<br>que la liquidación sea un ajuste.|0..1|AjusteRespuesta|
|emisor|Datos del emisor.|0..1|EmisorRespuesta|
|receptor|Datos del receptor.|0..1|ReceptorRespuesta|
|datosLiquidacion|Datos generales de la<br>liquidación.|0..1|DatosLiquidacionRe<br>spuesta|
|guia|Números de guía.|0..*|GuiaRespuesta|
|dte|Números de DTE.|0..*|DTERespuesta|
|itemDetalleLiquidac<br>ion|Detalle de item de la liquidación.|0..*|ItemDetalleLiquidaci<br>onRespuesta|
|gasto|Datos de gastos incluidos en la<br>liquidación.|0..*|GastoRespuesta|
|tributo|Datos de tributos incluidos en la<br>liquidación.|0..*|TributoRespuesta|
|datosAdicionales|Datos adicionales.|0..1|string|



```
109
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|resumenTotales|Resumen de totales.|0..1|ResumenTotalesRes<br>puesta|
|pdf|Archivo binario con información<br>de la liquidación.|0..1|base64Binary|
|errores|Listado de errores.|0..1|Errores|
|**EmisorAjusteSolici**|**tud**|||
|puntoVenta|Punto de venta del ajuste.|1..1|PuntoVenta|
|nroComprobante|N° de comprobante del<br>comprobante de ajuste.|1..1|NroComprobante|
|comprobanteAAjust<br>|Comprobante a ajustar.|1..1|ComprobanteAAjust<br>|
|ar<br>**ComprobanteAAju**<br>comprobante ajustad<br>|**star: **Identificación del comprobant<br>o).<br>|e a aju<br>|ar<br>star (o<br>|
|tipoComprobante|Tipo de comprobante.|1..1|TipoComprobante|
|puntoVenta|N° de comprobante.|1..1|PuntoVenta|
|nroComprobante|N° de comprobante.|1.1|NroComprobante|
|**AjusteRespuesta**: D|atos propios del ajuste.<br>|||
|tipoAjuste|Tipo de ajuste. Indica si es<br>ajuste de Crédito o Débito.|0..1|string|
|modoAjuste|Modo de ajuste. Indica si es un<br>ajuste Físico, Monetario o<br>Financiero.|0..1|string|
|comprobanteAjusta|Datos del comprobante|01|ComprobanteAAjust|
|do|ajustado.|..|ar|
|**AjusteFinancieroSo**|**licitud**:|||
|gasto|Detalle de gasto.|0..*|GastoSolicitud|
|tributo|Detalle de tributo.|0..*|TributoSolicitud|
|**AjusteFisicoSolicitu**|**d**:|||



```
110
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|cantidad|Cantidad.|1..1|Cantidad|
|cantidadCabezas|Cantidad de cabezas.|0..1|Cantidad|
|cantidadKgVivo|Cantidad Kg vivo.|0..1|Kilogramos|
|**AjusteMonetarioSol**|**icitud:**|||
|precioUnitario|Precio unitario.|1..1|Importe|
|precioRecupero|Precio recupero.|0..1|PrecioRecupero|
|**ItemDetalleAjusteSo**|**licitud:**|||
|nroItemAjustar|N° del ítem a ajustar (El N° de<br>ítem correspondiente a la<br>liquidación a ajustar).|1..1|NumeroItem|
|ajusteFisico|Datos a enviar en caso de ajuste<br>físico.|0..1|AjusteFisicoSolicitud|
|ajusteMonetario|Datos a enviar en caso de ajuste<br>monetario.|0..1|AjusteMonetarioSoli<br>citud|
|ajusteCompraAsoci <br>ada|Datos de comprobante<br>asociado.|0..*|LiquidacionCompra<br>Asociada|



**Nota** : En caso de ajustar ítems, las etiquetas ajusteFisico y ajusteMonetario son mutuamente excluyentes, pero al menos una de ellas es obligatoria. 

###### **GenerarAjusteSolicitud:** 

|tipoAjuste|Tipo de ajuste.|1..1|TipoAjuste|
|---|---|---|---|
|fechaComprobante|Fecha de comprobante.|1..1|date|
|emisor|Datos de emisor.|1..1|EmisorAjusteSolicitu<br>d|
|itemDetalleAjusteLi<br>quidacion|Detalle de ítem del ajuste.|0..*|ItemDetalleAjusteSo<br>licitud|
|ajusteFinanciero|Detalle de ajuste financiero<br>(gastos y/o tributos).|0..1|AjusteFinancieroSoli<br>citud|
|datosAdicionales|Datos adicionales.|0..1|Texto1000|



```
111
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|**Raza:**||||
|codRaza|Código de raza.|1..1|CodigoRaza|
|detalle|Detalle raza. Obligatorio cuando<br>codRaza = 99, nulo en otros<br>casos.|0..1|Texto90|



_Tabla 8: Tipos de Datos Complejos_ 

## **4 Anexos** 

### **4.1 Relaciones según operación, tipo de comprobante y liquidación** 

La siguiente tabla informa cuáles son los tipos de comprobantes y liquidaciones permitidos por cada tipo de operación. 

|**Tipo Operación**|**Tipo Comprobante**|**Tipo Liquidación**|
|---|---|---|
|1<br>- 101|180 – 182|1 – 2|
|2<br>- 102|180 – 182|3|
|3<br>- 103|180 – 182|4 – 5|
|4<br>- 104|183 – 185|1 – 2|
|5<br>- 105|186 – 188 – 189|1 – 2 – 3|
|6<br>- 106|190 – 191|1 – 2 – 3|



_Tabla 9: Relaciones según tipo de operación_ 

### **4.2 Relaciones según operación y caracteres** 

La siguiente tabla informa cuáles son, para cada tipo de operación, los caracteres permitidos para el emisor y receptor. 

```
112
```

|**Tipo Operación**|**Carácter Emisor**|**Carácter Receptor**|
|---|---|---|
|1|5|1-2-3|
|2|6|1-2-3|
|3|7|4-9|
|4|5|1-2-3-4-9|
|5|1-2-3-4-9|1-2-3-4-9|
|6|1-2-3|1-2-3-4-9|
|101|104|100-101-102-103|
|102|105|100-101|
|103|106|102-103|
|104|104|100-101-102-103|
|105|100-101-102-103|100-101-102-103|
|106|100-101|100-101-102-103|



_Tabla 10: Relaciones según operación y caracteres_ 

### **4.3 Relaciones según comprobantes y situación frente al IVA** 

La siguiente tabla informa cuáles son para cada tipo de comprobante las situaciones permitidas frente al IVA del emisor y receptor. 

- RI: Responsable Inscripto. 

- Ex: Exento. 

- MO: Monotributista. 

- NI: No Inscripto. 

|**Tipo Comprobante**|**Situación IVA Emisor**|**Situación IVA Receptor**|
|---|---|---|
|180|RI|RI|
|182|RI|EX – MO – NI|
|183|RI|RI|
|185|RI|EX – MO – NI|
|186|RI|RI|
|188|RI|EX – MO - NI|
|189|EX - MO|EX – MO - NI|
|190|RI|RI|
|191|RI|EX – MO - NI|



_Tabla 11: Relaciones según tipos de comprobante y situación frente al IVA del_ 

```
113
```

_emisor/receptor_ 

### **4.4 Cálculos realizados** 

Conforme los campos ingresados en el alta de una liquidación, el servicio realiza cálculos complementarios que son informados en el detalle de la respuesta. 

#### **4.4.1 Cálculos por ítem** 

Los cálculos por detalle de ítem de la liquidación varían según el tipo de liquidación asociada. 

##### **4.4.1.1 Liquidación por cabeza** 

**codLiquidacion = 1** 

|**Descripción**|**Cálculo**|
|---|---|
|**Importe Bruto**|importeBruto = cantidad * precioUnitario|
|**Importe IVA**: sólo para<br>comprobantes tipo A.|importeIVA = importeBruto * alicuotaIVA / 100|
|**Importe Total**|importeTotal = importeBruto + importeIVA|



_Tabla 12: Cálculos por ítem liquidación 1 - Por Cabeza_ 

##### **4.4.1.2 Liquidación por Kilo Vivo** 

**codLiquidacion = 2** 

|**Descripción**|**Cálculo**|
|---|---|
|**Importe Bruto**|importeBruto = cantidad * precioUnitario|
|**Importe IVA**: sólo para<br>comprobantes tipo A.|importeIVA = importeBruto * alicuotaIVA / 100|
|**Importe Total**|importeTotal = importeBruto + importeIVA|
|**Promedio Unidad Medida**|promedioUM = cantidad / cantidadCabezas|



_Tabla 13: Cálculos por ítem liquidación 2 - Por Kilo Vivo_ 

##### **4.4.1.3 Liquidación por Kilo de Carne** 

###### **codLiquidacion = 3** 

```
114
```

|**Descripción**|**Cálculo**|
|---|---|
|**Importe Bruto**|importeBruto = cantidad * (precioUnitario + precioRecupero)|
|**Importe IVA**: sólo para<br>comprobantes tipo A.|importeIVA = importeBruto * alicuotaIVA / 100|
|**Importe Total**|importeTotal = importeBruto + importeIVA|
|**Promedio Unidad Medida**|promedioUM = cantidad / cantidadCabezas|
|**Rinde**|rinde = (cantidad / cantidadKgVivo) * 100|
|**Promedio Kg Vivo**|promedioKgVivo = cantidadKgVivo / cantidadCabezas|
|**Precio Kg Vivo**|precioKgVivo = importeBruto / cantidadKgVivo|



_Tabla 14: Cálculos por ítem liquidación 3 - Por Kilo de Carne_ 

##### **4.4.1.4 Liquidación por Corte** 

**codLiquidacion = 5** 

|**Descripción**|**Cálculo**|
|---|---|
|**Importe Bruto**|importeBruto = cantidad * precioUnitario|
|**Importe IVA**: sólo para<br>comprobantes tipo A.|importeIVA = importeBruto * alicuotaIVA / 100|
|**Importe Total**|importeTotal = importeBruto + importeIVA|



_Tabla 15: Cálculos por ítem liquidación 5 - Por Corte_ 

#### **4.4.2 Gastos** 

|**Descripción**|**Cálculo**|
|---|---|
|**Importe: **El importe se calcula cuando<br>se informa la base imponible y alicuota.|<sup>importe = baseImponible * alicuota / 100</sup>|
|**Importe IVA**: sólo para comprobantes<br>tipo A.|importeIVA = importe * alicuotaIVA / 100|



#### **4.4.3 Tributos** 

|**Descripción**|**Cálculo**|
|---|---|
|**Importe: **El importe se calcula cuando se<br>informa la base imponible y alicuota.|importe = baseImponible * alicuota / 100|



#### **4.4.4 Resumen importe totales** 

|**Descripción**|**Cálculo**|
|---|---|



```
115
```

|**Importe Bruto: **Sumatoria de los<br>importes brutos de cada ítem.|n<br>∑<br>importeBruto=<br>importeBruto<br>item=1|
|---|---|
|**Importe IVA sobre Bruto:**<br>Sumatoria de los importes IVA de<br>cada ítem. Sólo para<br>comprobantes tipo A.|n<br>∑<br>importeIVASobreBruto=<br>importeIVA<br>item=1|
|**Importe Total Gastos: **Sumatoria<br>de importes totales de cada<br>gasto.|n<br>∑<br>importeTotalGastos=<br>importe<br>gasto=1|
|**Importe IVA sobre Gastos:**<br>Sumatoria de importe IVA de cada<br>gasto. Sólo para comprobantes<br>tipo A.|n<br>∑<br>importeIVASobreGastos=<br>importeIVA<br>gasto=1|
|**Importe Total Tributos:**<br>Sumatoria de importes totales de<br>cada tributo.|n<br>∑<br>importeTotalTributos=<br>importe<br>tributo=1|
|**Importe Total Neto: **Cálculo<br>correspondiente a las<br>operaciones 1/101, 2/102, 3/103,<br>5/105.|importeTotalNeto = importeBruto + importeIVASobreBruto -<br>importeTotalGastos - importeIVASobreGastos -<br>importeTotalTributos|
|**Importe Total Neto: **Cálculo<br>correspondiente a las<br>operaciones 4/104, 6/106.|importeTotalNeto = importeBruto + importeIVASobreBruto +<br>importeTotalGastos + importeIVASobreGastos +<br>importeTotalTributos|



### **4.5 Manejo de saldos disponibles en Liquidaciones de Compra, Cuenta de Venta y Líquido Producto (Hacienda) – Comprobantes Asociados** 

Para las operaciones 4/104 (liquidación de compra) y 1/101 (cuenta de venta y líquido producto – hacienda), en donde el emisor tiene carácter 5 (consignatario y/o comisionista), se lleva un registro de saldo disponible de cantidad de unidad de medida por cada ítem de la liquidación de compra. 

Las liquidaciones de cuenta de venta y líquido producto, los ajustes realizados sobre las mismas, y los ajustes sobre la liquidación de compra modifican dicho saldo. 

A continuación se resume con pequeños ejemplos cómo afecta cada operación sobre este saldo. 

**Alta liquidación de compra** 

Considerar las siguiente liquidación de compra C1 con el siguiente ítem de detalle: 

```
116
```

||**Liq de Compra C1**|
|---|---|
|**N° ítem**|#1|
|**categoría**|510901|
|**tipo liquidación**|2|
|**raza**|2|
|**cantidad**|**20**|
|**precio unitario**|500|
|**% IVA**|21|
|**saldo disponible**|**20**|



El alta de una liquidación de compra genera saldo disponible igual a la cantidad informada en el ítem. 

**Alta liquidación de cuenta de venta y líquido producto – hacienda** Consideremos ahora la liquidación de cuenta de venta y líquido producto V1. Cada ítem de la liquidación de venta debe tener uno y sólo un ítem de una liquidación de compra existente, indicando la cantidad asociada. Para asociar el ítem n° 1 de C1, el ítem de venta a generar debe coincidir en categoría, tipo de liquidación, raza, precio unitario y alicuota IVA: 

||**Liquidacion **<br>**Producto V1**|**de Cuenta de Venta y Líquido**|
|---|---|---|
|**categoría**||510901|
|**tipo liquidación**||2|
|**raza**||2|
|**cantidad**||**12**|
|**precio unidad**||500|
|**% IVA**||21|
|**Comprobante Asociado**||C1|
|**N° Ítem del comp. asoc.**||#1|
|**Cantidad asociada**||**12**|



```
117
```

Como resultado de la operación, disminuye el saldo disponible del ítem 1 de C1: 

|**Impacto sobre Liquidación de Compra C1**||
|---|---|
|**N° ítem**|#1|
|**Saldo disponible**|**8**|



###### **Ajuste físico sobre liquidación de compra Crédito** 

Un ajuste físico de crédito resta saldo disponible sobre el ítem ajustado igual a la cantidad informada en el ajuste. 

|**Ajuste d**|**e crédito sobre C1**|
|---|---|
|**N° ítem a ajustar**|#1|
|**cantidad**|**5**|
|**Impacto sobre Liquidación de Compra C1**||
|**N° ítem**|#1|
|**Saldo disponible**|**3**|



###### **Débito** 

Un ajuste físico de débito agrega saldo disponible sobre el ítem ajustado igual a la cantidad informada en el ajuste. 

|**Ajuste **|**de débit**|**o sobre C1**|
|---|---|---|
|**N° ítem a ajustar**|#1||
|**cantidad**|**10**||
|**Impacto sobre Liquidación de Compra C1**|||
|**N° ítem**||#1|
|**Saldo disponible**||**13**|



**Ajuste físico sobre liquidación de cuenta de venta y liquido producto** Los ajustes físicos realizados sobre una liquidación de venta modifican el saldo disponible sobre los ítems de las liquidaciones de compra asociados. Al igual que 

```
118
```

una liquidación de venta, en el ajuste se informa por cada ítem, el ítem de la liquidación de compra asociada y la cantidad utilizada en las liquidaciones de compra. 

###### **Crédito** 

Consideremos un ajuste de crédito sobre V1. En los ajustes físicos de crédito, el resultado es un aumento en el saldo disponible de las liquidaciones de compra asociadas. 

||**Ajuste crédito físico sobre V1**|
|---|---|
|**cantidad**|**18**|
|**Comprobante Asociado**|C1|
|**N° Ítem del comp. asoc.**|#1|
|**Cantidad asociada**|**18**|



|**Impacto sobre Liquidación de Compra C1**||
|---|---|
|**N° ítem**|#1|
|**Saldo disponible**|**31**|



###### **Débito** 

Consideremos un ajuste de débito sobre V1. En los ajustes físicos de débito, el resultado es una disminución en el saldo disponible de los ítems de las liquidaciones de compra asociadas. 

||**Ajuste débito físico **|**sobre V**|**1**|
|---|---|---|---|
|**cantidad**||**11**||
|**Comprobante Asociado**||C1||
|**N° Ítem del comp. asoc.**||#1||
|**Cantidad asociada**||**11**||
|**Impacto sobre Liquidació**|**n de Compra C1**|||
|**N° ítem**|||#1|
|**Saldo disponible**|||**20**|



```
119
```

### **4.6 Informe de alicuota de IVA y conformación de importes según tipo de comprobante** 

De acuerdo al tipo de comprobante es obligatorio o no informar la alicuota IVA; también, varía la composición de importes según deben incluir o no el valor de IVA. Los criterios rigen tanto para ítems como gastos de la liquidación. 

|**Tipo de Comprobante**|**Informar Alicuota IVA **|**Importe incluye IVA**|
|---|---|---|
|80 Líquido Producto A<br>1|SI|NO|
|1<br>82 Líquido Producto B|NO|NO|
|1<br>83 Liquidación de Compra A|SI|NO|
|1<br>85 Liquidación de Compra B|SI|SI|
|1<br>86 Liq. de Compra Directa A|SI|NO|
|1<br>88 Liq. de Compra Directa B|NO|NO|
|1<br>89 Liq. de Compra Directa C|NO|NO|
|1<br>90 Liq. Venta Directa A|SI|NO|
|1<br>91 Liq. Venta Directa B|SI|SI|



_Tabla 16: Informe de IVA e importes según tipo de comprobante._ 

### **4.7 Validaciones / errores de Negocio** 

Estado Operación: R(Rechazada), A(Aceptada). 

Para aquellos errores que refieran a un ítem dentro de un listado de tags similares (ej: gastos, tributos, dte, etc...) se indicará en el mensaje la secuencia #{n° orden}, donde n° orden informa la posición del ítem dentro del listado. 

###### **Ejemplo 1** 

<codigo>1002</codigo> 

<descripcion>Los siguientes campos son obligatorios para el tipo de operación que intenta realizar: Item #2: cantidadCabezas</descripcion> 

###### **Ejemplo 2** 

<codigo>2601</codigo> 

<descripcion>Gasto #1: El campo descripción es obligatorio y solo debe informarse para gastos de tipo Otros (código 99).</descripcion> 

```
120
```

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**500**|Error general de aplicación.|R|
|**50**<br>**5**|Error al generar el archivo pdf.|A|
|**1**<br>**000**|No se encontraron resultados según los parámetros de búsqueda<br>informados.|R|
|**1**<br>**001**|Los siguientes campos deben ser nulos para el tipo de operación<br>que intenta realizar: [campo1, campo2, ...]|R|
|**1**<br>**002**|Los siguientes campos son obligatorios para el tipo de operación<br>que intenta realizar: [campo1, campo2, ...]|R|
|**1**<br>**003**|Los siguientes campos deben ser nulos para el carácter indicado:<br>[campo1, campo2, ...]|R|
|**1004**|Los siguientes campos son obligatorios para el carácter indicado:<br>campo1, campo2, ...]<br>[|R|
|**1006**|Error de conexión al intentar obtener los puntos de venta.|R|
|**1007**|La CUIT representada no tiene puntos de venta activos para emitir<br>una liquidación.|R|
|**1008**|El punto de venta informado no es válido.|R|
|**1009**|N° de comprobante incorrecto para el tipo de comprobante y punto<br>de venta ingresados.|R|
|**1010**|Error en la solicitud del CAE.|R|
|**1013**|Emisor: Domicilio asociado a la CUIT no válido.|R|
|**1014**|La siguiente CUIT no es válida: [n° CUIT]|R|
|**1015**|La CUIT no está inscripta en ningún impuesto: [n° CUIT]|R|
|**2001**|Emisor: CUIT inválida / inactiva.|R|
|**2002**|Emisor: la fecha de inicio de actividades no puede ser mayor a la<br>fecha del comprobante.|R|
|**2004**|Emisor: Número de Ruca no válido.|R|
|**2005**|Emisor: El carácter del emisor no es válido para la operación que<br>intenta realizar.|R|
|**2006**|Emisor: El tipo de comprobante no es válido para el tipo de<br>operación que intenta realizar.|R|
|**008**<br>**2**|Emisor: El emisor no se encuentra registrado en el registro RFOCB<br>o bien se encuentra exlcuida del mismo.|R|
|**2100**|Receptor: CUIT inválida / inactiva.|R|
|**102**<br>**2**|Receptor: Problemas con el domicilio.|R|



```
121
```

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**2103**|Receptor: Situación IVA no válida.|R|
|**104**<br>**2**|Receptor: El carácter del receptor no es válido para la operación<br>que intenta realizar.|R|
|**2105**|Receptor: Número de Ruca no válido.|R|
|**107**<br>**2**|Receptor: Número de Ingresos Brutos no válido.|R|
|**2108**|Receptor: La situación IVA del receptor no coincide con el tipo de<br>comprobante elegido.|R|
|**2110**|Ingrese al servicio RFOCB para informar al autorizado antes de<br>continuar con la liquidación.|R|
|**111**<br>**2**|Receptor: La CUIT receptora y emisora no pueden ser iguales.|R|
|**2200**|Liquidación: La fecha de comprobante debe estar comprendida<br>entre los 10 días próximos o los 10 días anteriores a la fecha de<br>proceso.|R|
|**2201**|Liquidación: La fecha de operación debe ser anterior o igual a la<br>fecha de comprobante.|R|
|**2204**|Liquidación: La fecha de operación no puede ser mayor a la fecha<br>de ingreso/recepción.|R|
|**2205**|Liquidación: La fecha de faena debe ser posterior o igual a la fecha<br>de ingreso y anterior o igual a la fecha de proceso.|R|
|**2206**|Liquidación: La fecha de faena debe ser posterior o igual a la fecha<br>de operación.|R|
|**2207**|Liquidación: La localidad y/o la provincia ingresadas para la<br>procedencia no son válidas.|R|
|**2208**|Liquidación: La localidad y/o la provincia ingresadas para el destino<br>no son válidas.|R|
|**2209**|Liquidación: La planta y/o la CUIT del frigorífico no son válidas.|R|
|**2215**|Liquidación: Si el motivo de la liquidación no es faena la situación<br>de IVA del receptor debe ser: exento o monotributista.|R|
|**2300**|DTE: Es obligatorio indicar al menos un DTE.|R|
|**301**<br>**2**|DTE #[n° orden]: N° de DTE inválido.|R|
|**2303**|DTE #[n° orden]: No se debe informar N° de Renspa por DTE para<br>el tipo de operación que intenta realizar.|R|
|**304**<br>**2**|DTE #[n° orden]: Debe informar un N° de Renspa por DTE para el<br>tipo de operación que intenta realizar.|R|
|**2307**|No se puede ingresar dos DTE o Guías con el mismo número.|R|
|**400**<br>**2**|Ítem de Liquidación #[n° orden]: El corte informado no existe.|R|



```
122
```

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**2401**|Ítem de Liquidación #[n° orden]: la alícuota IVA informada no es<br>válida.|R|
|**2403**|Ítem de Liquidación #[n° orden]: CUIT inválida / inactiva: [n° CUIT]|R|
|**2405**|Ítem de Liquidación #[n° orden]: El tipo de liquidación informada no<br>es válida para el tipo de operación que intenta realizar.|R|
|**2409**|Ítem de Liquidación #[n° orden]: La CUIT cliente del ítem no puede<br>ser igual a la CUIT receptora de la liquidación que intenta generar.|R|
|**2410**|Ítem de Liquidación #[n° orden]: La CUIT cliente del ítem no puede<br>ser igual a la CUIT emisora de la liquidación que intenta generar.|R|
|**2411**|Ítem de Liquidación #[n° orden]: El detalle de la raza debe ser<br>indicada cuando la raza es XD-Decomisado(21) u Otra (99).|R|
|**2413**|Ítem de Liquidación #[n° orden]: Valor IVA nulo incorrecto. En el<br>detalle de ítems sólo se acepta el valor TF (Exento Ley 19640).|R|
|**2414**|Ítem de Liquidación #[n° orden]: Sólo debe informar uno (no<br>ambos) de los siguientes campos: alicuota IVA, tipo IVA Nulo.|R|
|**2500**|Comprobante asociado a ítem: Cada ítem de la liquidación debe<br>tener una y solo una liquidación de compra asociada.|R|
|**2502**|Comprobante asociado a ítem: Una de las liquidaciones que<br>intenta asociar es del tipo incorrecto. Tipos aceptados: 183, 185.|R|
|**2503**|Comprobante asociado a ítem: El siguiente comprobante que<br>intenta asociar es inexistente o tiene un motivo diferente: []|R|
|**2504**|Comprobante asociado a ítem: El siguiente comprobante que<br>intenta asociar no tiene la cantidad disponible indicada para el tipo<br>de liquidación, categoría y raza informadas en uno de los ítems: []|R|
|**2505**|Comprobante asociado a ítem: Los comprobantes asociados a<br>unos de los ítems no tienen cabezas disponibles para las cabezas<br>declaradas en el mismo.|R|
|**2506**|Comprobante asociado a ítem: No se puede asociar un mismo<br>ítem de compra a un mismo ítem de venta más de una vez.|R|
|**2507**|Comprobante asociado a ítem: La cantidad informada en uno de<br>los ítems, no se corresponde con la suma de cantidades<br>informadas en los comprobantes asociados.|R|
|**2508**|Comprobante asociado a ítem: Uno de los comprobantes<br>asociados, no se corresponde con la CUIT del cliente informada en<br>el ítem.|R|
|**2509**|Comprobante asociado a ítem: Los ítems de compra asociados al<br>ítem de venta deben tener el mismo precio y/o alicuota IVA.|R|
|**2510**|Comprobante asociado a ítem: Uno de los ítems que intenta<br>asociar es inexistente.|R|
|**2511**|Comprobante asociado a ítem: Los comprobantes asociados<br>deben ser de la misma especie animal que la liquidación a emitir.|R|



```
123
```

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**2601**|Gasto #[n° orden]: El campo descripción es obligatorio y sólo debe<br>informarse para gastos de tipo Otros (código 99).|R|
|**2602**|Gasto #[n° orden]: Si se indican base imponible y alícuota no debe<br>indicar el importe del gasto o viceversa.|R|
|**2603**|Gasto #[n° orden]: La alicuota y/o base imponible no puede ser<br>cero o nulo.|R|
|**2604**|Gasto #[n° orden]: Debe informar uno (y solo uno) de los siguientes<br>campos para el tipo de comprobante que intenta realizar: alicuota<br>IVA, tipo IVA nulo.|R|
|**2605**|Gasto #{n° orden}: La alícuota IVA y el tipo de IVA nulo no deben<br>informarse para el tipo de comprobante que intenta realizar.|R|
|**2701**|Tributo #[n° orden]: El campo descripción es obligatorio y sólo<br>debe informarse para tributos de tipo Otros (código 99).|R|
|**2702**|Tributo #[n° orden]: Si se indican base imponible y alícuota no<br>debe indicar el importe del tributo o viceversa.|R|
|**2705**|Tributo #[n° orden]: Los tributos Rg3873/ Rg4199 (código tributo 15<br>y 17/22 y 23) se generan automáticamente y no deben ser<br>informados|R|
|**3000**|La liquidación que intenta ajustar es inexistente.|R|
|**3001**|La fecha de comprobante de la liquidación que intenta ajustar debe<br>estar dentro de los 180 días previos a la fecha de comprobante del<br>ajuste.|R|
|**3002**|No se pueden realizar ajustes físicos y monetario en un mismo<br>comprobante.|R|
|**003**<br>**3**|Ítem de Ajuste #[n° orden]: El ítem que intenta ajustar no existe en<br>la liquidación original.|R|
|**3004**|Ítem de Ajuste #[n° orden] No hay suficiente saldo disponible. La<br>cantidad a ajustar debe ser menor o igual al saldo del ítem que<br>intenta ajustar. Saldo disponible: {..}.|R|
|**005**<br>**3**|Ítem de Ajuste #[n° orden]: Uno de los comprobantes asociados al<br>ítem de ajuste no se encuentra asociado al ítem de la liquidación<br>que intenta ajustar: [comprobante].|R|
|**3006**|No se determinó ningún tipo de ajuste (físico, monetario o<br>financiero).|R|
|**3007**|No se puede realizar un ajuste sobre otro ajuste.|R|
|**3008**|Ítem de Liquidación #[n° orden]: No puede haber dos ítems con el<br>mismo numero de item/orden a ajustar.|R|
|**3009**|Ítem de Ajuste #[n° orden]: Si informa ítems a ajustar, debe<br>informar en el detalle del mismo información del ajuste físico o<br>monetario.|R|
|**010**<br>**3**|Para ajustes financieros se admite o gastos o tributos (al menos<br>uno de los conceptos, pero no ambos).|R|



```
124
```

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**4000**|El importe neto de la operación no puede ser negativo.|R|



_Tabla 17: Código y descripción de errores / validaciones_ 

### **4.8 Aclaraciones y definiciones** 

1. Los atributos <token> y <sign> tienen longitud variable según la respuesta del WSAA. 

2. El formato para el tipo fecha ( _date_ ) es aaaa-MM-dd sin huso horario. 

3. El formato para el tipo _datetime_ es aaaa-MM-ddThh:MM:ss. Ejemplo: 2016-11-17T11:32:23 

4. El método de redondeo utilizado es _<u>Round Half Even</u>_ a dos decimales: Redondea al “vecino más cercano” y en caso de ser equidistantes a ambos vecinos redondea al vecino par. 

### **4.9 Abreviaturas** 

**CAE:** Código de Autorización Electrónico. **WS** : Web Services. **WSDL** : Web Services Description Language. **WSAA** : Web Service de Autenticación y Autorización. 

### **4.10 Histórico de Modificaciones** 

#### **4.10.1 Versión 1.1 (18/01/2017)** 

###### **Agregados** 

- Método ajustarLiquidacion. 

- Validaciones: <u>2409, 2410, 3000, 3001, 3002, 3003, 3004, 3005, 3006, 3007.</u> 

###### **Modificaciones** 

- Sección Datos de Prueba. 

- Ejemplo método consultarCategorias. 

#### **4.10.2 Versión 1.2 (22/02/2017)** 

###### **Agregados:** 

- Datos de Prueba: 

   - Números de Planta Frigorífico 

- ComplexTypes: 

```
125
```

- Raza: se modificó el envío y recepción de la información de la raza. 

- • Simple Types: 

   - PrecioRecupero: se agregó este tipo para el importe de precio recupero (Acepta el valor 0). 

   - NumeroItem: Se agregó un número de ítem para identificar de manera unívoca cada ítem dentro de una liquidación. Los números de ítems son generados automáticamente por el sistema en el alta de liquidaciones / ajuste. El valor asignado a los mismos son requeridos para realizar ajustes e indicar ítems asociados en liquidaciones de cuenta de venta y liquído producto – hacienda. 

- Validaciones: 2411, 3008, 2509, 2500, 2510 

- Sección <u>Archivos PDF como parte de la respuesta.</u> 

###### **Eliminaciones:** 

- Complex Types: Envío de códigos de localidad y provincia de procedencia y destino. DatosLiquidacionSolicitud y DatosLiquidacionRespuesta. 

- Validaciones: 2407. 

###### **Modificaciones:** 

- Datos de prueba: 

   - CUITs – N° RUCA, receptores caracteres 4 y 9. 

   - CUITs receptores 

- Validaciones: 2503, 2206, 2506, 2008 

- ComplexTypes: 

   - EmisorSolicitud y EmisorRespuesta: se añadieron campos para el informe de la CUIT autorizada en caso de compra directa. 

- Simple Types: 

   - NroRenspa: Cambió la expresión regular, los primeros dos dígitos del número de renspa deben estar comprendido en el rango [00-23]. 

- Sección <u>Manejo de saldos disponibles en Liquidaciones de Compra, Cuenta de Venta y Líquido Producto (Hacienda)</u> – <u>Comprobantes Asociados.</u> 

- • Sección <u>Relaciones según operación y caracteres</u> 

#### **4.10.3 Versión 1.3 (10/04/2017)** 

###### **Agregados** 

- Validaciones: 2705, 4000 , 2006 , 2215 , 2605 

```
126
```

- Ejemplo: <u>Anulación de liquidación mediante ajuste de Crédito.</u> 

- • Sección <u>Informe de alicuota de IVA y conformación de importes según tipo de comprobante.</u> 

###### **Modificaciones** 

- Validaciones: 2604 

- **Código de barras** : Por cuestiones de compatibilidad ya no se retornará valor en el campo <nroCodigoBarras>; la etiqueta no ha sido eliminada de la definición, se reserva para uso futuro. 

- Aclaración sobre tipos complejos <u>TributoSolicitud</u> y <u>FrigorificoSolicitud.</u> 

- Notas sobre <u>ItemDetalleLiquidacionSolicitud</u> y <u>GastoSolicitud.</u> 

#### **4.10.4 Versión 1.4 (22/06/2017)** 

###### **Agregados** 

- Validaciones: <u>2300, 2303, 2304, 2307.</u> 

- Tipos Simples: TipoIVANulo. 

- Tabla <u>Sujetos No Categorizados</u> 

###### **Modificaciones** 

- Validaciones: <u>2411, 2604, 2605.</u> 

- Tipos Simples: 

   - <u>AlicuotaIVA:</u> No se permite más el valor 0 (cero). 

- Tipos Complejos: 

   - <u>GastoSolicitud, GastoRespuesta:</u> Se agregó el campo tipoIVANulo. 

- Renumeración de categorías: consultar método <u>consultarCategorias.</u> 

#### **4.10.5 Versión 1.4.1 (30/06/2017)** 

###### **Agregados** 

- Validaciones: <u>2301</u> (N° DTE ejemplo válido para el ambiente de homologación: 123456789-2). 

#### **4.10.6 Versión 1.5 (07/08/2017)** 

###### **Modificaciones** 

- Tipos Simples: 

   - <u>TipoIVANulo:</u> Se agregó un nuevo valor para exención de IVA según Ley 19640, tanto en ítems como en gastos. 

- Tipos Complejos: 

```
127
```

- <u>ItemDetalleLiquidacionSolicitud,</u> agregó el campo <tipoIVANulo>. 

<u>ItemDetalleLiquidacionRespuesta:</u> Se 

###### **Agregados** 

- Validaciones: <u>2413, 2414, 3009.</u> 

#### **4.10.7 Versión 1.6 (31/08/2017)** 

###### **Agregados** 

- Validaciones: 3010. 

#### **4.10.8 Versión 1.7 (24/05/2018)** 

- Aceptación de Sujetos No Categorizados. 

- Inclusión de liquidaciones para especies porcinas. Se mantiene la compatibilidad para la generación de liquidaciones vacunas. 

###### **Agregados** 

- **Tributos** : 

   - 20 - Percepción RG 2126/06. 

   - 21 - Pago a cuenta IVA - RG 4199. 

   - 22 - Percepción IVA RG 4199. 

   - 23 - Retención RG 4199. 

- Validaciones: 

   - 2511 

###### **Modificaciones** 

- **Simple Types:** Se modificó la longitud de los siguientes tipos de datos: 

   - CodigoOperacion 

   - ◦ CodigoCaracter 

   - CodigoRaza 

- **ComplexTypes** : 

   - ConsultarOperacionesRespuesta: Se agrega el campo <operacionPorcina>. 

   - ◦ ConsultarCaracteresParticipanteRespuesta: Se agrega el campo <caracterPorcino>. 

   - ConsultarCategoriasRespuesta: Se agrega el campo <categoriaPorcina>. 

   - ConsultarRazasRespuesta: Se agrega el campo <razaPorcina>. 

   - ◦ ConsultarCortesRespuesta: Se agrega el campo <cortePorcino>. 

```
128
```

   - ConsultarTributosRespuesta: Se agrega el campo <tributoPorcino>. 

- **Anexos** : 

   - Relaciones según operación, tipo de comprobante y liquidación. 

   - ◦ Relaciones según operación y caracteres. 

   - Relaciones según comprobantes y situación frente al IVA. 

```
129
```

