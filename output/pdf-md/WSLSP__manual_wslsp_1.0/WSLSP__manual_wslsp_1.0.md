---
source_pdf: WSLSP__manual_wslsp_1.0.pdf
pages: 87
---

> **Fuente original:** [WSLSP__manual_wslsp_1.0.pdf](../../assets/pdf/WSLSP__manual_wslsp_1.0.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/WSLSP__manual_wslsp_1.0.pdf-0001-00.png)


# **Liquidación Sector Pecuario** 

**Web Service LspService** 

**Versión 1.0** 

18/11/2016 

Manual para el Desarrollador 


![](images/WSLSP__manual_wslsp_1.0.pdf-0002-00.png)


#### **Índice** 

|1 Introducción.......................................................................................................................5|
|---|
|1.1 Objetivo.......................................................................................................................5|
|1.2 Alcance.......................................................................................................................5<br>|
|1.3 Tratamiento de puntos de venta, tipo y númerodecomprobante................................5|
|1.4 Manejo detransaccionesfallidas..................................................................................6<br>|
|1.5 Datos dePrueba..........................................................................................................7|
|2 WebService........................................................................................................................8<br>|
|2.1 Sitio de consulta y canal deatención..........................................................................8<br>|
|2.2 URLs...........................................................................................................................8<br>|
|2.3 Autenticación..............................................................................................................8|
|2.4 TratamientodeErrores.................................................................................................9|
|2.5 Metadata Response..................................................................................................10|
|2.6 Métodos....................................................................................................................11<br>|
|2<br>.6.1 Verificación delservicio......................................................................................11|
|2.6.1.1 Solicitud......................................................................................................11|
|2.6.1.2 Respuesta..................................................................................................11|
|2.6.1.3 Ejemplos....................................................................................................11|
|2<br>.6.2 Consulta deprovincias.......................................................................................12|
|2.6.2.1 Solicitud......................................................................................................12|
|2.6.2.2 Respuesta..................................................................................................12|
|2.6.2.3 Ejemplos....................................................................................................13<br>|
|2<br>.6.3 Consulta de localidadesporprovincia.................................................................15<br>|
|2.6.3.1 Solicitud......................................................................................................15|
|2.6.3.2 Respuesta..................................................................................................15|
|2.6.3.3 Ejemplos....................................................................................................16|
|2<br>.6.4 Consulta de puntosdeventa...............................................................................17<br>|
|2.6.4.1 Solicitud......................................................................................................17|
|2.6.4.2 Respuesta..................................................................................................18<br>|
|2.6.4.3 Ejemplos....................................................................................................18|
|2<br>.6.5 Consultar último número de comprobante por puntodeventa...........................19|
|2.6.5.1 Solicitud......................................................................................................19|
|2.6.5.2 Respuesta..................................................................................................19|
|2.6.5.3 Ejemplos....................................................................................................20<br>|
|2<br>.6.6 ConsultarTiposdeOperaciones..........................................................................20<br>|
|2.6.6.1 Solicitud......................................................................................................20|
|2.6.6.2 Respuesta..................................................................................................21|
|2.6.6.3 Ejemplos....................................................................................................21|
|2<br>.6.7 ConsultarTiposdeComprobantes.......................................................................22|
|2.6.7.1 Solicitud......................................................................................................22|
|2.6.7.2 Respuesta..................................................................................................23|
|2.6.7.3 Ejemplos....................................................................................................23|
|2<br>.6.8 ConsultarTiposdeLiquidaciones.........................................................................24|
|2.6.8.1 Solicitud......................................................................................................24|
|2.6.8.2 Respuesta..................................................................................................25|
|2.6.8.3 Ejemplos....................................................................................................25|
|2<br>.6.9 Consultar Caracteres(emisor/receptor).............................................................26|



```
2
```

|2<br>.6.9.1 Solicitud......................................................................................................26|
|---|
|2<br>.6.9.2 Respuesta..................................................................................................27|
|2.6.9.3 Ejemplos....................................................................................................27|
|2<br>.6.10 ConsultarCategorías........................................................................................28|
|2.6.10.1 Solicitud....................................................................................................28<br>|
|2.6.10.2 Respuesta................................................................................................29<br>|
|2.6.10.3 Ejemplos..................................................................................................29<br>|
|2<br>.6.11 ConsultarMotivos.............................................................................................33<br>|
|2.6.11.1 Solicitud....................................................................................................33|
|2.6.11.2 Respuesta................................................................................................33<br>|
|2.6.11.3 Ejemplos..................................................................................................34<br>|
|2<br>.6.12 ConsultarRazas...............................................................................................35|
|2.6.12.1 Solicitud....................................................................................................35|
|2.6.12.2 Respuesta................................................................................................35|
|2.6.12.3 Ejemplos..................................................................................................35<br>|
|2<br>.6.13 ConsultarCortes...............................................................................................37|
|2.6.13.1 Solicitud....................................................................................................37|
|2.6.13.2 Respuesta................................................................................................38|
|2.6.13.3 Ejemplos..................................................................................................38|
|2<br>.6.14 ConsultarTiposdeGastos.................................................................................39|
|2.6.14.1 Solicitud....................................................................................................39|
|2.6.14.2 Respuesta................................................................................................40|
|2.6.14.3 Ejemplos..................................................................................................40|
|2<br>.6.15 ConsultarTiposdeTributos................................................................................42|
|2.6.15.1 Solicitud....................................................................................................42|
|2.6.15.2 Respuesta................................................................................................42|
|2.6.15.3 Ejemplos..................................................................................................43|
|2<br>.6.16 Generación de liquidación y obtencióndelCAE...............................................44|
|2.6.16.1 Solicitud....................................................................................................44|
|2.6.16.2 Respuesta................................................................................................47|
|2.6.16.3 Ejemplos..................................................................................................49|
|2<br>.6.17 Consultar una liquidación por númerodecomprobante....................................59|
|2.6.17.1 Solicitud....................................................................................................59|
|2.6.17.2 Respuesta................................................................................................60|
|2.6.17.3 Ejemplos..................................................................................................60|
|3<br>Definiciones deTiposdeDatos..........................................................................................62|
|3<br>.1 Tiposde DatosSimples..............................................................................................62|
|3<br>.2 Tiposde DatosComplejos..........................................................................................65|
|4<br>Anexos.............................................................................................................................79|
|4.1 Relaciones según operación, tipo de comprobanteyliquidación...............................79|
|4.2 Relaciones según operaciónycaracteres..................................................................80|
|4.3 Relaciones según comprobantes y situación frentealIVA.........................................80|
|4.4 Cálculos realizados...................................................................................................81|
|4.4.1 Cálculosporítem.................................................................................................81|
|4.4.1.1 Liquidaciónporcabeza................................................................................81|
|4.4.1.2 Liquidación porKiloVivo..............................................................................81|
|4.4.1.3 Liquidación por KilodeCarne......................................................................82|
|4.4.1.4 LiquidaciónporCorte...................................................................................82|
|4<br>.4.2 Gastos...............................................................................................................82|
|4<br>.4.3 Tributos..............................................................................................................83|



```
3
```

|4.4.4 Resumen importetotales....................................................................................83|
|---|
|4.5 Validaciones / erroresdeNegocio..............................................................................83|
|4.6 Aclaraciones ydefiniciones........................................................................................86|
|4.7 Abreviaturas..............................................................................................................87|
|4.8 HistóricodeModificaciones........................................................................................87|
|Índice de Tablas|
|2.2Tabla 1: URLs de Testing y Producción del Web Service................................................8|
|3.1Tabla 2: Tipos de Datos Simples....................................................................................65|
|3.2Tabla 3: Tipos de Datos Complejos................................................................................79|
|4.1Tabla 4: Relaciones según tipo de operación................................................................80|
|4.2Tabla 5: Relaciones según operación y caracteres........................................................80|
|4.3Tabla 6: Relaciones según tipos de comprobante y situación frente al IVA del<br>emisor/receptor...................................................................................................................81|
|4.4.1.1 Tabla 7: Cálculos por ítem liquidación 1 - Por Cabeza.............................................81|
|4.4.1.2 Tabla 8: Cálculos por ítem liquidación 2 - Por Kilo Vivo...........................................82|
|4.4.1.3 Tabla 9: Cálculos por ítem liquidación 3 - Por Kilo de Carne...................................82|
|4.4.1.4 Tabla 10: Cálculos por ítem liquidación 5 - Por Corte..............................................82|
|4.5Tabla 11: Código y descripción de errores / validaciones..............................................86|



```
4
```


![](images/WSLSP__manual_wslsp_1.0.pdf-0005-00.png)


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

Los campos punto de venta <puntoVenta>, tipo de comprobante <tipoComprobante> y número de comprobante <nroComprobante> identifica de forma única a una solicitud de CAE autorizada. 

El punto de venta<sup>1</sup> permite que cada cliente del webservice, identifique los puestos por los que emitirá solicitudes de autorización. Estos pueden ser o no correlativos. El número de comprobante es un número secuencial ascendente en uno por CUIT, punto de venta y tipo de comprobante. 

Tanto el punto de venta como el número de comprobante deben ser informados y administrados por el cliente del webservices. Asimismo se recomienda llevar 

1Los puntos de ventas deben estar habilitados y asociados al sistema Rece para aplicativos y Web Services. 

```
5
```

registro del punto de venta, tipo y número de comprobante utilizado en cada requerimiento. 

Cuando se envía la primera liquidación a autorizar para un punto de venta, por ej. el número 2, y un tipo de comprobante por ej. el 180, el número de comprobante deberá ser igual a 1. Si el requerimiento resulta autorizado, es decir que se otorga CAE, cuando se envíe el próximo requerimiento se deberá enviar el valor 2 para número de comprobante y así sucesivamente... 3, 4, 5, 6, etc, siempre que se mantenga el mismo punto de venta y tipo de comprobante. 

En el caso que se requiera enviar una primera solicitud desde el mismo punto de venta número 2 pero con un tipo de comprobante, por ej. el número 183, el número de comprobante deberá ser igual a 1. 

En el caso que se envíe la solicitud con número de comprobante 2 y esta fuese rechazada, el número de comprobante a utilizar para el mismo punto de venta y tipo de comprobante en la próxima solicitud de autorización deberá ser el mismo (es decir el número 2) dado que la solicitud no fue autorizada. 

El punto de venta, junto al tipo y número de comprobante se pueden utilizar para recuperar los datos de una liquidación mediante el método consultarLiquidacionPorNroComprobante. 

Además, para recuperar el último número de comprobante utilizado para una liquidación o ajuste según el punto de venta y tipo de comprobante, se puede utilizar el método consultarUltimoNroComprobantePorPtoVta. El próximo número de comprobante a utilizar debe ser el valor retornado por el método + 1. 

En todos los casos, si se informa una combinación incorrecta de los campos <puntoVenta>, <tipoComprobante> y <nroComprobante>, el servicio responderá con el mensaje de error 1009 (N° de comprobante incorrecto para el tipo de comprobante y punto de venta ingresados). 

### **1.4 Manejo de transacciones fallidas** 

Si no se obtiene respuesta luego de la invocación de un método, puede haber ocurrido un error de comunicación (corte de conexión, timeout, etc.) De ser así puede ocurrir que la solicitud no llegue a los servidores de ARCA o que llegue y se emita una respuesta pero la misma no llegue al cliente. 

Si se invoca el método de generación de liquidación y no se obtiene respuesta, se deberá consultar cual fue la última liquidación informada y aprobada. La última liquidación se determina por medio del último número de comprobante registrado en las bases para un determinado punto de venta y tipo de comprobante. 

```
6
```

### **1.5 Datos de Prueba** 

Con el objeto de facilitar las pruebas a realizar por los contribuyentes, se han creado las siguientes CUITs genéricas, a los fines que puedan ser utilizadas exclusivamente en el rol de Receptores. 

Asímismo, las validaciones correspondientes a los roles emisores, no serán efectuadas en el ambiente de testing/homologación. 

|**CUIT**|**Denominación**|**Carácter**|**Impuesto**|**CUIT**<br>**autorizado**|
|---|---|---|---|---|
|2<br>0160000024|Productor/criador|1|IVA||
|2<br>0160000032|Productor/criador|1|EXENTO||
|2<br>0160000067|Productor/criador|1|MONOTRIBUTO||
|2<br>0160000083|Feed lots|2|IVA||
|2<br>0160000105|Feed lots|2|EXENTO||
|2<br>0160000113|Feed lots|2|MONOTRIBUTO||
|2<br>0160000121|Invernador|3|IVA||
|2<br>3160000139|Invernador|3|EXENTO||
|2<br>0160000148|Invernador|3|MONOTRIBUTO||
|3<br>0160000011|Establecimientos<br>faenadores y/o<br>frigorífico|4|IVA|20160000261|
|20160000156|Establecimientos<br>faenadores y/o<br>frigorífico|4|EXENTO|20160000326|
|20160000180|Establecimientos<br>faenadores y/o<br>frigorífico|4|MONOTRIBUTO|23160000279|
|20160000199|Matarifes<br>abastecedores y<br>carniceros y otros<br>usuarios de faena|9|IVA|20160000261|
|20160000210|Matarifes<br>abastecedores y<br>carniceros y otros<br>usuarios de faena|9|EXENTO|20160000326|
|0160000253<br>2|Matarifes<br>abastecedores y<br>carniceros y otros<br>usuarios de faena|9|MONOTRIBUTO|23160000279|



Los CUITs autorizados para los caracteres 4 y 9 son: 

|**CUIT**|**Denominación**|
|---|---|
|20160000261|CUIT PARA AUTORIZADOS|



```
7
```

|20160000326|CUIT PARA AUTORIZADOS|
|---|---|
|3160000279<br>2|CUIT PARA AUTORIZADOS|



## **2 Web Service** 

### **2.1 Sitio de consulta y canal de atención** 

Para consultas acerca de la arquitectura de Web Services, autenticación y autorización dirigirse a <u>http://www.arca.gob.ar/ws/.</u> 

Las consultas sobre aspectos técnicos del WS deberán ser remitidas a la cuenta <u>sri@arca.gob.ar.</u> Para su mejor tratamiento, se solicita detallar en el asunto la denominación del WS y ambiente de que se trate (Producción y Homologación), como así también adjuntar _request_ y _response_ . 

Para consultar propias del negocio onormativas, contactarse mediante el sitio <u>www.arca.gob.ar/consultas.</u> 

### **2.2 URLs** 

|**Descripción**|**URL**|
|---|---|
|Conexión al servicio en ambiente<br>de _Testing_|https://fwshomo.arca.gov.ar/wslsp/LspService|
|Visualización WSDL en _Testing_|https://fwshomo.arca.gov.ar/wslsp/LspService?wsdl|
|Conexión al servicio en ambiente<br>de Producción|https://serviciosjava.arca.gov.ar/wslsp/LspService|
|Visualización WSDL en<br>Producción|https://serviciosjava.arca.gov.ar/wslsp/LspService?<br>wsdl|



_Tabla 1: URLs de Testing y Producción del Web Service_ 

### **2.3 Autenticación** 

Para la utilización de los métodos<sup>2</sup> del WS se debe enviar, en cada solicitud, la información obtenida del WSAA (Web Service de Autenticación y Autorización), mediante el siguiente esquema: 

> `<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `>` 

> `<soapenv:Header/>` 

```
<soapenv:Body>
...
```

> `<auth>` 

> 2A exepción del método _dummy_ que se describe en secciones posteriores. 

```
8
```

```
<token>?</token>
<sign>?</sign>
<cuit>?</cuit>
</auth>
...
</soapenv:Body>
</soapenv:Envelope>
```

El campo <auth> es del tipo complejo Auth. 

### **2.4 Tratamiento de Errores** 

Los errores son informados en la respuesta o _response_ cuando se detectan fallas de distinta índole; sean producidos por el cliente en el armado de la solicitud o bien errores del lado del servidor en el procesamiento de los datos. 

Los mismos (a excepción de los errores excluyentes) se definen en el _response_ con una estructura de tipo <código> y <descripción>: 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:TipoResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> ... <errores> <error> <codigo>código error 1</codigo> <descripcion>descripción error 1</descripcion> </error> <error> <codigo>código error 2</codigo> <descripcion>descripción error 2</descripcion> </error> ... <error> <codigo>código error n</codigo> <descripcion>descripción error n</descripcion> </error> </errores> ... </respuesta> </ns2:TipoResp> </S:Body> </S:Envelope>` 

Se pueden distinguir los siguientes tipos de errores: 

- de **Formato** : Son aquellos en el armado de la solicitud o _request_ ; esquema incompleto, error de tipo de dato (por ej. enviar una cadena de caracteres en un campo numérico) y orden incorrecto en los elementos de la solicitud. Algunos ejemplos de estos errores son: 

**Código Descripción** 

```
9
```

|cvc-type.3.1.3|El valor 'xxxxx' del elemento 'periodo' no es<br>válido.|
|---|---|
|cvc-complex-type.2.4.a|Se encontró contenido inválido en el<br>elemento<br>'{periodo}'.<br>'puntoVenta'.<br>Se<br>espera|
|cvc-datatype-valid.1.2.1|'e1' no es un valor válido para 'integer'.|



- **Internos** : Originados por problemas de infraestructura en el lado del servidor. Los posibles errores de este tipo son: 

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**500**|Error general de aplicación.|Rechazada|



- de **Negocio** : Originados por validaciones lógicas del negocio. Consulte el Anexo <u>Validaciones de Negocio</u> para las definiciones de estos errores. 

- **Excepcionales** : Los errores excepcionales poseen una estructura de diferente siendo englobados en la etiqueta <S:Fault>: 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <S:Fault xmlns:ns4=` _"http://www.w3.org/2003/05/soap-envelope"_ `> <faultcode>S:Client</faultcode> <faultstring>No se puede crear el mensaje SOAP debido a la excepción: error de lectura XML: com.ctc.wstx.exc.WstxEOFException: EOF inesperado; se esperaba un tag de cierre para el elemento <soapenv:Envelope> en [fila,columna {origen-desconocido}]:[2,3] </faultstring> </S:Fault> </S:Body> </S:Envelope>` 

Algunos errores son excluyentes, es decir, invalidan la solicitud y se produce un rechazo de la operación que se intenta realizar. Otros errores son admitidos y no cancelan la operación. 

### **2.5 Metadata Response** 

Cada respuesta contiene información adicional para identificar el equipo y fecha y hora del proceso de la solicitud (ver Metadata). 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:TipoResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta>` 

```
10
```

```
<metadata>
<servidor>?</servidor>
<fechaHora>?</fechaHora>
</metadata>
</respuesta>
</ns2:TipoResp>
</S:Body>
</S:Envelope>
```

### **2.6 Métodos** 

#### **2.6.1** **<mark>Verificación del servicio</mark>** 

**Nombre método:** dummy 

**Descripción:** El método _dummy_ verifica el estado y la disponibilidad de los elementos principales del servicio (aplicación, autenticación y base de datos). 

##### **2.6.1.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <soapenv:Header/> <soapenv:Body/> </soapenv:Envelope>` 

##### **2.6.1.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:dummyResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <appserver>?</appserver> <authserver>?</authserver> <dbserver>?</dbserver> </respuesta> </ns2:dummyResp> </S:Body> </S:Envelope>` 

Donde <DummyResp> es del tipo DummyResponse y contiene la etiqueta <respuesta> del tipo DummyRespuesta. 

##### **2.6.1.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <soapenv:Header/> <soapenv:Body/> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body>` 

```
11
```

`<ns2:DummyResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <appserver>OK</appserver> <authserver>OK</authserver> <dbserver>OK</dbserver> </respuesta> </ns2:DummyResp> </S:Body> </S:Envelope>` 

#### **2.6.2** **<mark>Consulta de provincias</mark>** 

**Nombre método** : consultarProvincias 

**Descripción:** Retorna un listado con el código y descripción de todas las provincias. 

##### **2.6.2.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarProvinciasReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarProvinciasReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarProvinciasReq> es del tipo ConsultarProvinciasRequest que engloba un único elemento <auth> del tipo Auth. 

##### **2.6.2.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarProvinciasResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!--Zero or more repetitions:--> <provincia> <codigo>?</codigo> <descripcion>?</descripcion> </provincia> </respuesta> </ns2:ConsultarProvinciasResp> </S:Body> </S:Envelope>` 

Donde <ConsultarProvinciasResp> es del tipo ConsultarProvinciasResponse y 

```
12
```

###### contiene la etiqueta <respuesta> del tipo ConsultarProvinciasRespuesta. 

###### **2.6.2.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarProvinciasReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarProvinciasReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarProvinciasResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <provincia> <codigo>1</codigo> <descripcion>BUENOS AIRES</descripcion> </provincia> <provincia> <codigo>2</codigo> <descripcion>CATAMARCA</descripcion> </provincia> <provincia> <codigo>3</codigo> <descripcion>CORDOBA</descripcion> </provincia> <provincia> <codigo>4</codigo> <descripcion>CORRIENTES</descripcion> </provincia> <provincia> <codigo>5</codigo> <descripcion>ENTRE RIOS</descripcion> </provincia> <provincia> <codigo>0</codigo> <descripcion>CAP.FEDERAL</descripcion> </provincia> <provincia> <codigo>6</codigo> <descripcion>JUJUY</descripcion> </provincia> <provincia> <codigo>7</codigo> <descripcion>MENDOZA</descripcion> </provincia> <provincia>` 

```
13
```

```
<codigo>8</codigo>
<descripcion>LARIOJA</descripcion>
</provincia>
<provincia>
<codigo>9</codigo>
<descripcion>SALTA</descripcion>
</provincia>
<provincia>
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
```

```
14
```

```
<provincia>
<codigo>24</codigo>
<descripcion>TIER.DELFUEGO</descripcion>
</provincia>
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2016-11-17T12:00:39</fechaHora>
</metadata>
</respuesta>
</ns2:ConsultarProvinciasResp>
</S:Body>
</S:Envelope>
```

#### **2.6.3** **<mark>Consulta de localidades por provincia</mark>** 

**Nombre método** : consultarLocalidadesPorProvincia 

**Descripción:** Retorna un listado con el código y descripción de todas las localidades pertenecientes a la provincia indicada como parámetro. 

##### **2.6.3.1 Solicitud** 

###### **Esquema** 

El método recibe un único elemento <ConsultarLocalidadesPorProvinciaReq> del tipo ConsultarLocalidadesPorProvinciaRequest que engloba dos elementos: 

- <auth>: Del tipo complejo Auth que contiene datos de autenticación y autorización. 

- <solicitud>: Del tipo complejo ConsultarLocalidadesPorProvinciaSolicitud y contiene datos propios del método (en este caso, el código de provincia de la cual se desean filtrar las localidades). 

El esquema <auth> <solicitud> es similar para todos los métodos del WS, variando el tipo de la etiqueta <solicitud> según el método. 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header /> <soapenv:Body> <wsl:ConsultarLocalidadesPorProvinciaReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> <solicitud> <codProvincia>?</codProvincia> </solicitud> </wsl:ConsultarLocalidadesPorProvinciaReq> </soapenv:Body> </soapenv:Envelope>` 

##### **2.6.3.2 Respuesta** 

###### **Esquema** 

```
15
```

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2: ConsultarLocalidadesPorProvinciaResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!--Zero or more repetitions:--> <localidad> <codigo>?</codigo> <descripcion>?</descripcion> </localidad> </respuesta> </ns2:ConsultarLocalidadesPorProvinciaResp> </S:Body> </S:Envelope>` 

Donde <ConsultarLocalidadesPorProvinciaResp> es del tipo ConsultarLocalidadesPorProvinciaResponse y contiene la etiqueta <respuesta> del tipo ConsultarLocalidadesPorProvinciaRespuesta. 

###### **2.6.3.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header /> <soapenv:Body> <wsl:ConsultarLocalidadesPorProvinciaReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> <solicitud> <codProvincia>1</codProvincia> </solicitud> </wsl:ConsultarLocalidadesPorProvinciaReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarLocalidadesPorProvinciaResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <localidad> <codigo>79</codigo> <descripcion>ACHALCO</descripcion> </localidad> <localidad> <codigo>82</codigo> <descripcion>ACHERAL</descripcion> </localidad> <localidad> <codigo>87</codigo> <descripcion>ACONQUIJA</descripcion> </localidad>` 

```
16
```

```
<localidad>
<codigo>90</codigo>
<descripcion>ACOSTILLA</descripcion>
</localidad>
<localidad>
<codigo>100</codigo>
<descripcion>ADOLFOECARRANZA</descripcion>
</localidad>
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

#### **2.6.4** **<mark>Consulta de puntos de venta</mark>** 

**Nombre método** : consultarPuntosVenta 

**Descripción:** Retorna un listado de los puntos de ventas autorizados para la utilización de WS. 

##### **2.6.4.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarPuntosVentaReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarPuntosVentaReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarPuntosVentaReq> es del tipo ConsultarPuntosVentaRequest que engloba un único elemento <auth> del tipo Auth. 

```
17
```

##### **2.6.4.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarPuntosVentaResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!--Zero or more repetitions:--> <puntoVenta> <codigo>?</codigo> <descripcion>?</descripcion> </puntoVenta> </respuesta> </ns2:ConsultarPuntosVentaResp> </S:Body> </S:Envelope>` 

Donde <ConsultarPuntosVentaResp> es del tipo ConsultarPuntosVentaResponsey contiene la etiqueta <respuesta> del tipo ConsultarPuntosVentaRespuesta. 

##### **2.6.4.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarPuntosVentaReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarPuntosVentaReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarPuntosVentaResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <puntoVenta> <codigo>1564</codigo> <descripcion>RODRIGUEZ PEÑA 2900 - MAIPU - MENDOZA</descripcion> </puntoVenta> <puntoVenta> <codigo>2588</codigo> <descripcion>RODRIGUEZ PEÑA 2900 - MAIPU - MENDOZA</descripcion> </puntoVenta> <puntoVenta> <codigo>2589</codigo> <descripcion>ALVAREZ 3045 - MAIPU - MENDOZA</descripcion> </puntoVenta> <metadata>` 

```
18
```

```
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2016-11-17T12:00:39</fechaHora>
</metadata>
</respuesta>
</ns2:ConsultarPuntosVentaResp>
</S:Body>
</S:Envelope>
```

#### **2.6.5 Consultar último número de comprobante por punto de venta** 

**Nombre método** : consultarUltimoNroComprobantePorPtoVta 

**Descripción:** Retorna el último número de comprobante según el punto de venta y tipo de comprobante. 

##### **2.6.5.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarUltimoNroComprobantePorPtoVtaReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> <solicitud> <puntoVenta>?</puntoVenta> <tipoComprobante>?</tipoComprobante> </solicitud> </wsl:ConsultarUltimoNroComprobantePorPtoVtaReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarUltimoNroComprobantePorPtoVtaReq> es del tipo ConsultarUltimoNroComprobantePorPtoVtaRequest que engloba los elementos <auth> y <solicitud> de los tipos Auth y ConsultarUltNroComprobantePorPtoVtaSolicitud respectivamente. 

##### **2.6.5.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarUltimoNroComprobantePorPtoVtaResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <nroComprobante>?</nroComprobante> </respuesta> </ns2:ConsultarUltimoNroComprobantePorPtoVtaResp> </S:Body> </S:Envelope>` 

```
19
```

Donde <ConsultarUltimoNroComprobantePorPtoVtaResp> es del tipo ConsultarUltimoNroComprobantePorPtoVtaResponse y contiene la etiqueta <respuesta> del tipo ConsultarUltimoNroComprobantePorPtoVtaRespuesta. 

##### **2.6.5.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarUltimoNroComprobantePorPtoVtaReq> <auth> <token>?</token> <sign>?</sign> <cuit>12345678901</cuit> </auth> <solicitud> <puntoVenta>1</puntoVenta> <tipoComprobante>180</tipoComprobante> </solicitud> </wsl:ConsultarUltimoNroComprobantePorPtoVtaReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarUltimoNroComprobantePorPtoVtaResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <nroComprobante>1524</nroComprobante> <metadata> <servidor>pecuaria-ws-desa</servidor> <fechaHora>2016-11-17T12:00:39</fechaHora> </metadata> </respuesta> </ns2:ConsultarUltimoNroComprobantePorPtoVtaResp> </S:Body> </S:Envelope>` 

#### **2.6.6** **<mark>Consultar Tipos de Operaciones</mark>** 

**Nombre método** : consultarOperaciones 

**Descripción:** Retorna un listado con el código y descripción de las operaciones permitidas. 

##### **2.6.6.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/>` 

```
20
```

```
<soapenv:Body>
<wsl:ConsultarOperacionesReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>?</cuit>
</auth>
</wsl:ConsultarOperacionesReq>
</soapenv:Body>
</soapenv:Envelope>
```

Donde <ConsultarOperacionesReq> es del tipo ConsultarOperacionesRequest que engloba un único elemento <auth> del tipo Auth. 

##### **2.6.6.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarOperacionesResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!-1 o mas repeticiones --> <operacion> <codigo>?</codigo> <descripcion>?</descripcion> </operacion> </respuesta> </ns2:ConsultarOperacionesResp> </S:Body> </S:Envelope>` 

Donde <ConsultarOperacionesResp> es del tipo ConsultarOperacionesResponse y contiene la etiqueta <respuesta> del tipo ConsultarOperacionesRespuesta. 

###### **2.6.6.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarOperacionesReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarOperacionesReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarOperacionesResp` 

```
21
```

`xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <operacion> <codigo>1</codigo> <descripcion>Cuenta de Venta y Líquido Producto - Hacienda</descripcion> </operacion> <operacion> <codigo>2</codigo> <descripcion>Cuenta de Venta y Líquido Producto - Directo</descripcion> </operacion> <operacion> <codigo>3</codigo> <descripcion>Cuenta de Venta y Líquido Producto - Carne</descripcion> </operacion> <operacion> <codigo>4</codigo> <descripcion>Liquidación de compra</descripcion> </operacion> <operacion> <codigo>5</codigo> <descripcion>Liquidación Compra Directa</descripcion> </operacion> <operacion> <codigo>6</codigo> <descripcion>Liquidación de venta directa</descripcion> </operacion> <metadata> <servidor>pecuaria-ws-desa</servidor> <fechaHora>2016-11-17T12:00:39</fechaHora> </metadata> </respuesta> </ns2:ConsultarOperacionesResp> </S:Body> </S:Envelope>` 

#### **2.6.7** **<mark>Consultar Tipos de Comprobantes</mark>** 

**Nombre método** : consultarTiposComprobante 

**Descripción:** Retorna un listado con el código y descripción de los tipos de comprobante. 

##### **2.6.7.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarTiposComprobanteReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth>` 

```
22
```

```
</wsl:ConsultarTiposComprobanteReq>
</soapenv:Body>
</soapenv:Envelope>
```

Donde <ConsultarTiposComprobanteReq> es del tipo ConsultarTiposComprobanteRequest que engloba un único elemento <auth> del tipo Auth. 

del tipo 

##### **2.6.7.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarTiposComprobanteResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!-1 o mas repeticiones --> <tipoComprobante> <codigo>?</codigo> <descripcion>?</descripcion> </tipoComprobante> </respuesta> </ns2:ConsultarTiposComprobanteResp> </S:Body> </S:Envelope>` 

Donde <ConsultarTiposComprobanteResp> es del tipo 

ConsultarTiposComprobanteResponse y contiene la etiqueta <respuesta> del tipo ConsultarTiposComprobanteRespuesta. 

###### **2.6.7.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarTiposComprobanteReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarTiposComprobanteReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarTiposComprobanteResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <tipoComprobante> <codigo>180</codigo>` 

```
23
```

```
<descripcion>CuentadeVentayLíquidoProductoA-Sector
Pecuario</descripcion>
</tipoComprobante>
<tipoComprobante>
<codigo>182</codigo>
<descripcion>CuentadeVentayLíquidoProductoB-Sector
Pecuario</descripcion>
</tipoComprobante>
<tipoComprobante>
<codigo>183</codigo>
<descripcion>LiquidacióndeCompraA-Sector
Pecuario</descripcion>
</tipoComprobante>
<tipoComprobante>
<codigo>185</codigo>
<descripcion>LiquidacióndeCompraB-Sector
Pecuario</descripcion>
</tipoComprobante>
<tipoComprobante>
<codigo>186</codigo>
<descripcion>LiquidacióndeCompraDirectaA-Sector
Pecuario</descripcion>
</tipoComprobante>
<tipoComprobante>
<codigo>188</codigo>
<descripcion>LiquidacióndeCompraDirectaB-Sector
Pecuario</descripcion>
</tipoComprobante>
<tipoComprobante>
<codigo>189</codigo>
<descripcion>LiquidacióndeCompraDirectaC-Sector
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

#### **2.6.8** **<mark>Consultar Tipos de Liquidaciones</mark>** 

**Nombre método** : consultarTiposLiquidacion 

**Descripción:** Retorna un listado con el código y descripción de los tipos de liquidaciones. 

##### **2.6.8.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ 

```
24
```

`xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarTiposLiquidacionReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarTiposComprobanteReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarTiposLiquidacionReq> es del tipo 

ConsultarTiposLiquidacionRequest que engloba un único elemento <auth> del tipo Auth. 

##### **2.6.8.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarTiposLiquidacionResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!-1 o más repeticiones --> <tipoLiquidacion> <codigo>?</codigo> <descripcion>?</descripcion> </tipoLiquidacion> </respuesta> </ns2:ConsultarTiposLiquidacionResp> </S:Body> </S:Envelope>` 

Donde <ConsultarTiposLiquidacionResp> es del tipo ConsultarTiposLiquidacionResponse y contiene la etiqueta <respuesta> del tipo ConsultarTiposLiquidacionRespuesta. 

###### **2.6.8.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarTiposLiquidacionReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarTiposLiquidacionReq> </soapenv:Body> </soapenv:Envelope>` 

```
25
```

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarTiposLiquidacionResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <tipoLiquidacion> <codigo>1</codigo> <descripcion>Por Cabeza</descripcion> </tipoLiquidacion> <tipoLiquidacion> <codigo>2</codigo> <descripcion>Por Kilo vivo</descripcion> </tipoLiquidacion> <tipoLiquidacion> <codigo>3</codigo> <descripcion>Por Kilo de carne</descripcion> </tipoLiquidacion> <tipoLiquidacion> <codigo>5</codigo> <descripcion>Por Corte</descripcion> </tipoLiquidacion> <metadata> <servidor>pecuaria-ws-desa</servidor> <fechaHora>2016-11-17T12:00:39</fechaHora> </metadata> </respuesta> </ns2:ConsultarTiposLiquidacionResp> </S:Body> </S:Envelope>` 

#### **2.6.9** **<mark>Consultar Caracteres (emisor/receptor)</mark>** 

**Nombre método** : consultarCaracteresParticipante 

**Descripción:** Retorna un listado con el código y descripción de los caracteres de emisor/receptor. 

##### **2.6.9.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarCaracteresParticipanteReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarCaracteresParticipanteReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarCaracteresParticipanteReq> es del tipo ConsultarCaracteresParticipanteRequest que engloba un único elemento <auth> 

```
26
```

###### del tipo Auth. 

##### **2.6.9.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarCaracteresParticipanteResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!-1 o más repeticiones --> <caracter> <codigo>?</codigo> <descripcion>?</descripcion> </caracter> </respuesta> </ns2:ConsultarCaracteresParticipanteResp> </S:Body> </S:Envelope>` 

Donde <ConsultarCaracteresParticipanteResp> es del tipo ConsultarCaracteresParticipanteResponse y contiene la etiqueta <respuesta> del tipo ConsultarCaracteresParticipanteRespuesta. 

###### **2.6.9.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarCaracteresParticipanteReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarCaracteresParticipanteReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarCaracteresParticipanteResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <caracter> <codigo>1</codigo> <descripcion>Productor/criador</descripcion> </caracter> <caracter> <codigo>2</codigo> <descripcion>Feed lots</descripcion> </caracter> <caracter>` 

```
27
```

```
<codigo>3</codigo>
<descripcion>Invernador</descripcion>
</caracter>
<caracter>
<codigo>4</codigo>
<descripcion>Establecimientofaenadory/o
frigorífico</descripcion>
</caracter>
<caracter>
<codigo>5</codigo>
<descripcion>Consignatarioy/ocomisionista</descripcion>
</caracter>
<caracter>
<codigo>6</codigo>
<descripcion>Consignatariodirecto</descripcion>
</caracter>
<caracter>
<codigo>7</codigo>
<descripcion>ConsignatariodeCarnes</descripcion>
</caracter>
<caracter>
<codigo>9</codigo>
<descripcion>Matarifeabastecedorycarniceroyusuariode
faena</descripcion>
</caracter>
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2016-11-17T12:00:39</fechaHora>
</metadata>
</respuesta>
</ns2:ConsultarCaracteresParticipanteResp>
</S:Body>
</S:Envelope>
```

#### **2.6.10** **<mark>Consultar Categorías</mark>** 

**Nombre método** : consultarCategorias 

**Descripción:** Retorna un listado con el código y descripción de las categorías existente. 

##### **2.6.10.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarCategoriasReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarCategoriasReq> </soapenv:Body> </soapenv:Envelope>` 

```
28
```

Donde <ConsultarCategoriasReq> es del tipo ConsultarCategoriasRequest que engloba un único elemento <auth> del tipo Auth. 

##### **2.6.10.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarCategoriasResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!-1 o más repeticiones --> <categoria> <codigo>?</codigo> <descripcion>?</descripcion> </categoria> </respuesta> </ns2:ConsultarCategoriasResp> </S:Body> </S:Envelope>` 

Donde <ConsultarCategoriasResp> es del tipo ConsultarCategoriasResponse y contiene la etiqueta <respuesta> del tipo ConsultarCategoriasRespuesta. 

###### **2.6.10.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarCategoriasReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarCategoriasReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarCategoriasResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <categoria> <codigo>5101</codigo> <descripcion>Vaca Buena</descripcion> </categoria> <categoria> <codigo>5102</codigo> <descripcion>Vaca Regular</descripcion> </categoria> <categoria>` 

```
29
```

```
<codigo>5103</codigo>
<descripcion>VacaConservaBuena</descripcion>
</categoria>
<categoria>
<codigo>5104</codigo>
<descripcion>VacaConservaInferior</descripcion>
</categoria>
<categoria>
<codigo>51020101</codigo>
<descripcion>VaquillonaEspecialesyBuenas,
Medianas</descripcion>
</categoria>
<categoria>
<codigo>51020102</codigo>
<descripcion>VaquillonaEspecialesyBuenas,
Pesadas</descripcion>
</categoria>
<categoria>
<codigo>510202</codigo>
<descripcion>VaquillonaRegulares</descripcion>
</categoria>
<categoria>
<codigo>51030101</codigo>
<descripcion>NovillitosEspecialesyBuenos,
Medianos</descripcion>
</categoria>
<categoria>
<codigo>51030102</codigo>
<descripcion>NovillitosEspecialesyBuenos,
Pesados</descripcion>
</categoria>
<categoria>
<codigo>510302</codigo>
<descripcion>NovillitosRegulares</descripcion>
</categoria>
<categoria>
<codigo>510101</codigo>
<descripcion>BovinoVacaBuenas</descripcion>
</categoria>
<categoria>
<codigo>510102</codigo>
<descripcion>BovinoVacaRegulares</descripcion>
</categoria>
<categoria>
<codigo>510103</codigo>
<descripcion>BovinoVacaConservaBuena</descripcion>
</categoria>
<categoria>
<codigo>510104</codigo>
<descripcion>BovinoVacaConservaInferior</descripcion>
</categoria>
<categoria>
<codigo>510105</codigo>
<descripcion>BovinoVacapreñada</descripcion>
</categoria>
<categoria>
<codigo>510106</codigo>
<descripcion>BovinoVacaconterneroalpie</descripcion>
</categoria>
```

```
30
```

```
<categoria>
<codigo>510203</codigo>
<descripcion>BovinoVaquillonapreñada</descripcion>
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
```

```
31
```

```
<descripcion>BovinoTerneroshasta350kilos</descripcion>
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
```

```
32
```

```
<categoria>
<codigo>1209</codigo>
<descripcion>BubalinoTorito</descripcion>
</categoria>
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2016-11-18T11:40:06</fechaHora>
</metadata>
</respuesta>
</ns2:ConsultarCategoriasResp>
</S:Body>
</S:Envelope>
```

#### **2.6.11** **<mark>Consultar Motivos</mark>** 

**Nombre método** : consultarMotivos 

**Descripción:** Retorna un listado con el código y descripción de los motivos existente. 

##### **2.6.11.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarMotivosReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarMotivosReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarMotivosReq> es del tipo ConsultarMotivosRequest que engloba un único elemento <auth> del tipo Auth. 

##### **2.6.11.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarMotivosResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!-1 o más repeticiones --> <motivo> <codigo>?</codigo> <descripcion>?</descripcion> </motivo> </respuesta> </ns2:ConsultarMotivosResp> </S:Body> </S:Envelope>` 

```
33
```

Donde <ConsultarMotivosResp> es del tipo ConsultarMotivosResponse y contiene la etiqueta <respuesta> del tipo ConsultarMotivosRespuesta. 

###### **2.6.11.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarMotivosReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarMotivosReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarMotivosResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <motivo> <codigo>1</codigo> <descripcion>FAENA</descripcion> </motivo> <motivo> <codigo>2</codigo> <descripcion>INVERNADA</descripcion> </motivo> <motivo> <codigo>3</codigo> <descripcion>REPRODUCCION</descripcion> </motivo> <motivo> <codigo>4</codigo> <descripcion>CRIA</descripcion> </motivo> <motivo> <codigo>5</codigo> <descripcion>REMATE DE CARNE</descripcion> </motivo> <motivo> <codigo>6</codigo> <descripcion>FAENA Y VENTA DE CARNE POR CUENTA Y ORDEN</descripcion> </motivo> <metadata> <servidor>pecuaria-ws-desa</servidor> <fechaHora>2016-11-17T12:00:39</fechaHora> </metadata> </respuesta> </ns2:ConsultarMotivosResp>` 

```
34
```

```
</S:Body>
</S:Envelope>
```

#### **2.6.12** **<mark>Consultar Razas</mark>** 

**Nombre método** : consultarRazas 

**Descripción:** Retorna un listado con el código y descripción de las razas. 

##### **2.6.12.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarRazasReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarRazasReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarRazasReq> es del tipo ConsultarRazasRequest que engloba un único elemento <auth> del tipo Auth. 

##### **2.6.12.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarRazasResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!-1 o más repeticiones --> <raza> <codigo>?</codigo> <descripcion>?</descripcion> </raza> </respuesta> </ns2:ConsultarRazasResp> </S:Body> </S:Envelope>` 

Donde <ConsultarRazasResp> es del tipo ConsultarRazasResponse y contiene la etiqueta <respuesta> del tipo ConsultarRazasRespuesta. 

###### **2.6.12.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/>` 

```
35
```

```
<soapenv:Body>
<wsl:ConsultarRazasReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>11111111111</cuit>
</auth>
</wsl:ConsultarRazasReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarRazasResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <raza> <codigo>1</codigo> <descripcion>Aberdeen Angus</descripcion> </raza> <raza> <codigo>2</codigo> <descripcion>Belted Galloway</descripcion> </raza> <raza> <codigo>3</codigo> <descripcion>Blonde d'aquitaine</descripcion> </raza> <raza> <codigo>4</codigo> <descripcion>Bobino Criollo</descripcion> </raza> <raza> <codigo>5</codigo> <descripcion>Braford</descripcion> </raza> <raza> <codigo>6</codigo> <descripcion>Brahman</descripcion> </raza> <raza> <codigo>7</codigo> <descripcion>Grangus</descripcion> </raza> <raza> <codigo>8</codigo> <descripcion>Charolais</descripcion> </raza> <raza> <codigo>9</codigo> <descripcion>Hereford</descripcion> </raza> <raza> <codigo>10</codigo> <descripcion>Holando Argentino</descripcion> </raza> <raza> <codigo>11</codigo>` 

```
36
```

```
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
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2016-11-17T12:00:39</fechaHora>
</metadata>
</respuesta>
</ns2:ConsultarRazasResp>
</S:Body>
</S:Envelope>
```

#### **2.6.13** **<mark>Consultar Cortes</mark>** 

**Nombre método** : consultarCortes 

**Descripción:** Retorna un listado con el código y descripción de los cortes. 

##### **2.6.13.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/>` 

```
37
```

```
<soapenv:Body>
<wsl:ConsultarCortesReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>?</cuit>
</auth>
</wsl:ConsultarCortesReq>
</soapenv:Body>
</soapenv:Envelope>
```

Donde <ConsultarCortesReq> es del tipo ConsultarCortesRequest que engloba un único elemento <auth> del tipo Auth. 

##### **2.6.13.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarCortesResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!-1 o más repeticiones --> <corte> <codigo>?</codigo> <descripcion>?</descripcion> </corte> </respuesta> </ns2:ConsultarCortesResp> </S:Body> </S:Envelope>` 

Donde <ConsultarCortesResp> es del tipo ConsultarCortesResponse y contiene la etiqueta <respuesta> del tipo ConsultarCortesRespuesta. 

###### **2.6.13.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarCortesReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarCortesReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarCortesResp` 

```
38
```

`xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <corte> <codigo>2</codigo> <descripcion>CUADRIL C/TAPA (S/HUESO Y S/COLITA)</descripcion> </corte> <corte> <codigo>3</codigo> <descripcion>CORAZON DE CUADRIL</descripcion> </corte> <corte> <codigo>4</codigo> <descripcion>LOMITO DE CORAZON DE CUADRIL</descripcion> </corte> <corte> <codigo>5</codigo> <descripcion>COLITA DE CUADRIL</descripcion> </corte> <corte> <codigo>6</codigo> <descripcion>LOMO CON O SIN CORDON</descripcion> </corte> <corte> <codigo>7</codigo> <descripcion>NALGA DE AFUERA</descripcion> </corte> <corte> <codigo>8</codigo> <descripcion>PECETO</descripcion> </corte> <metadata> <servidor>pecuaria-ws-desa</servidor> <fechaHora>2016-11-17T12:00:39</fechaHora> </metadata> </respuesta> </ns2:ConsultarCortesResp> </S:Body> </S:Envelope>` 

#### **2.6.14** **<mark>Consultar Tipos de Gastos</mark>** 

**Nombre método** : consultarGastos 

**Descripción:** Retorna un listado con el código y descripción de los tipos de gasto. 

##### **2.6.14.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarGastosReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarGastosReq>` 

```
39
```

```
</soapenv:Body>
</soapenv:Envelope>
```

Donde <ConsultarGastosReq> es del tipo ConsultarGastosRequest que engloba un único elemento <auth> del tipo Auth. 

##### **2.6.14.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarGastosResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!-1 o más repeticiones --> <gasto> <codigo>?</codigo> <descripcion>?</descripcion> </gasto> </respuesta> </ns2:ConsultarGastosResp> </S:Body> </S:Envelope>` 

Donde <ConsultarGastosResp> es del tipo ConsultarGastosResponse y contiene la etiqueta <respuesta> del tipo ConsultarGastosRespuesta. 

###### **2.6.14.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarGastosReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarGastosReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarGastosResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <gasto> <codigo>1</codigo> <descripcion>FONDO DE GARANTIA</descripcion> </gasto> <gasto> <codigo>2</codigo>` 

40 

```
<descripcion>GASTOSDEFRIGORIFICO</descripcion>
</gasto>
<gasto>
<codigo>3</codigo>
<descripcion>GUIA</descripcion>
</gasto>
<gasto>
<codigo>4</codigo>
<descripcion>FLETE</descripcion>
</gasto>
<gasto>
<codigo>5</codigo>
<descripcion>DERECHODEREGISTRO</descripcion>
</gasto>
<gasto>
<codigo>6</codigo>
<descripcion>IPCVA</descripcion>
</gasto>
<gasto>
<codigo>7</codigo>
<descripcion>SERVICIODEFAENA</descripcion>
</gasto>
<gasto>
<codigo>8</codigo>
<descripcion>ETIQUETADO</descripcion>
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
```

```
41
```

```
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

#### **2.6.15** **<mark>Consultar Tipos de Tributos</mark>** 

**Nombre método** : consultarTributos 

**Descripción:** Retorna un listado con el código y descripción de los tipos de tributos. 

##### **2.6.15.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarTributosReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarTributosReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarTributosReq> es del tipo ConsultarTributosReq que engloba un único elemento <auth> del tipo Auth. 

##### **2.6.15.2 Respuesta** 

###### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarTributosResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <!-1 o más repeticiones --> <tributo> <codigo>?</codigo> <descripcion>?</descripcion> </tributo> </respuesta> </ns2:ConsultarTributosResp> </S:Body> </S:Envelope>` 

```
42
```

Donde <ConsultarTributosResp> es del tipo ConsultarTributosRespuesta y contiene la etiqueta <respuesta> del tipo ConsultarTributosRespuesta. 

###### **2.6.15.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarTributosReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarTributosReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarTributosResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <tributo> <codigo>1</codigo> <descripcion>Impuestos nacionales</descripcion> </tributo> <tributo> <codigo>2</codigo> <descripcion>Impuestos provinciales</descripcion> </tributo> <tributo> <codigo>3</codigo> <descripcion>Impuestos municipales</descripcion> </tributo> <tributo> <codigo>4</codigo> <descripcion>Impuestos internos</descripcion> </tributo> <tributo> <codigo>5</codigo> <descripcion>IIBB</descripcion> </tributo> <tributo> <codigo>6</codigo> <descripcion>Percepción de IVA</descripcion> </tributo> <tributo> <codigo>7</codigo> <descripcion>Percepción de IIBB</descripcion> </tributo> <tributo> <codigo>8</codigo> <descripcion>Percepciones por Impuestos` 

```
43
```

```
Municipales</descripcion>
</tributo>
<tributo>
<codigo>9</codigo>
<descripcion>OtrasPercepciones</descripcion>
</tributo>
<tributo>
<codigo>14</codigo>
<descripcion>RetencionIIGG-RG830</descripcion>
</tributo>
<tributo>
<codigo>15</codigo>
<descripcion>RetencionIVA</descripcion>
</tributo>
<tributo>
<codigo>16</codigo>
<descripcion>PagoacuentaIVA</descripcion>
</tributo>
<tributo>
<codigo>17</codigo>
<descripcion>PercepciónIVA.</descripcion>
</tributo>
<tributo>
<codigo>99</codigo>
<descripcion>Otros</descripcion>
</tributo>
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2016-11-17T12:00:39</fechaHora>
</metadata>
</respuesta>
</ns2:ConsultarTributosResp>
</S:Body>
</S:Envelope>
```

#### **2.6.16** **<mark>Generación de liquidación y obtención del CAE</mark>** 

**Nombre método** : generarLiquidacion 

**Descripción:** Método para generar o ajustar una liquidación única y obtención del número de CAE. 

##### **2.6.16.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:GenerarLiquidacionReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> <solicitud> <codOperacion>?</codOperacion> <emisor>` 

```
44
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
<codLocalidadProcedencia>?</codLocalidadProcedencia>
<codProvinciaProcedencia>?</codProvinciaProcedencia>
<codLocalidadDestino>?</codLocalidadDestino>
<codProvinciaDestino>?</codProvinciaDestino>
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
```

```
45
```

```
<cuitCliente>?</cuitCliente>
<codCategoria>?</codCategoria>
<tipoLiquidacion>?</tipoLiquidacion>
<cantidad>?</cantidad>
<precioUnitario>?</precioUnitario>
<alicuotaIVA>?</alicuotaIVA>
<!--Optional:-->
<cantidadCabezas>?</cantidadCabezas>
<codRaza>?</codRaza>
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
<alicuotaIVA>?</alicuotaIVA>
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
<datosAdicionales>?</datosAdicionales>
</solicitud>
</wsl:GenerarLiquidacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

Donde <GenerarLiquidacionReq> es del tipo GenerarLiquidacionRequest que engloba los elementos <auth> y <solicitud> del tipo Auth y 

```
46
```

GenerarLiquidacionSolicitud respectivamente. 

Para un resumen de los valores permitidos según el tipo de operación ver Relaciones según operación. 

##### **2.6.16.2 Respuesta** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:GenerarLiquidacionResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <cabecera> <codOperacion>?</codOperacion> <cae>?</cae> <fechaVencimientoCae>?</fechaVencimientoCae> <nroCodigoBarras>?</nroCodigoBarras> <fechaProcesoARCA>?</fechaProcesoARCA> </cabecera> <emisor> <puntoVenta>?</puntoVenta> <tipoComprobante>?</tipoComprobante> <nroComprobante>?</nroComprobante> <codCaracter>?</codCaracter> <fechaInicioActividades>?</fechaInicioActividades> <razonSocial>?</razonSocial> <iibb>?</iibb> <domicilioPuntoVenta>?</domicilioPuntoVenta> <situacionIVA>?</situacionIVA> <nroRUCA>?</nroRUCA> <nroRenspa>?</nroRenspa> </emisor> <receptor> <cuit>?</cuit> <tipoDoc>?</tipoDoc> <nroDoc>?</nroDoc> <nombre>?</nombre> <codCaracter>?</codCaracter> <iibb>?</iibb> <nroRenspa>?</nroRenspa> <nroRUCA>?</nroRUCA> <cuitAutorizado>?</cuitAutorizado> <nombreAutorizado>?</nombreAutorizado> <situacionIVA>?</situacionIVA> <domicilio>?</domicilio> <nombreLocalidad>?</nombreLocalidad> <codProvincia>?</codProvincia> <codigoPostal>?</codigoPostal> </receptor> <datosLiquidacion> <fechaComprobante>?</fechaComprobante> <fechaOperacion>?</fechaOperacion> <lugarRealizacion>?</lugarRealizacion> <codMotivo>?</codMotivo> <codLocalidadProcedencia>?</codLocalidadProcedencia> <codProvinciaProcedencia>?</codProvinciaProcedencia> <codLocalidadDestino>?</codLocalidadDestino> <codProvinciaDestino>?</codProvinciaDestino> <fechaRecepcion>?</fechaRecepcion>` 

```
47
```

```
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
<cuitCliente>?</cuitCliente>
<codCategoria>?</codCategoria>
<cantidad>?</cantidad>
<cantidadCabezas>?</cantidadCabezas>
<codRaza>?</codRaza>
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
</gasto>
<tributo>
<codTributo>?</codTributo>
<descripcion>?</descripcion>
<baseImponible>?</baseImponible>
<alicuota>?</alicuota>
<importe>?</importe>
</tributo>
<datosAdicionales>?</datosAdicionales>
```

```
48
```

```
<resumenTotales>
<importeBruto>?</importeBruto>
<importeIVASobreBruto>?</importeIVASobreBruto>
<importeTotalGastos>?</importeTotalGastos>
<importeIVASobreGastos>?</importeIVASobreGastos>
<importeTotalTributos>?</importeTotalTributos>
<importeTotalNeto>?</importeTotalNeto>
</resumenTotales>
</respuesta>
</ns2:GenerarLiquidacionResp>
</S:Body>
</S:Envelope>
```

##### **2.6.16.3 Ejemplos** 

###### **Solicitud 1: Cuenta de Venta y Líquido Producto - Hacienda** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:GenerarLiquidacionReq> <auth> <token>?</token> <sign>?</sign> <cuit>111111111</cuit> </auth> <solicitud> <codOperacion>1</codOperacion> <emisor> <puntoVenta>3000</puntoVenta> <tipoComprobante>180</tipoComprobante> <nroComprobante>52</nroComprobante> <codCaracter>5</codCaracter> <fechaInicioActividades>2016-01-01</fechaInicioActividades> <iibb>123456789</iibb> <nroRUCA>305</nroRUCA> </emisor> <receptor> <codCaracter>3</codCaracter> <operador> <cuit>12222222222</cuit> <iibb>3456</iibb> <nroRenspa>22.123.1.12345/A4</nroRenspa> </operador> </receptor> <datosLiquidacion> <fechaComprobante>2016-11-12</fechaComprobante> <fechaOperacion>2016-11-11</fechaOperacion> <lugarRealizacion>'CORONEL SUAREZ'</lugarRealizacion> <codMotivo>6</codMotivo> <codLocalidadProcedencia>8274</codLocalidadProcedencia> <codProvinciaProcedencia>1</codProvinciaProcedencia> <codLocalidadDestino>8274</codLocalidadDestino> <codProvinciaDestino>1</codProvinciaDestino> </datosLiquidacion> <guia> <nroGuia>1</nroGuia> </guia> <dte>` 

```
49
```

```
<nroDTE>418-1</nroDTE>
<nroRenspa>22.123.1.12345/45</nroRenspa>
</dte>
<itemDetalleLiquidacion>
<cuitCliente>12345688888</cuitCliente>
<codCategoria>51020102</codCategoria>
<tipoLiquidacion>1</tipoLiquidacion>
<cantidad>2</cantidad>
<precioUnitario>10</precioUnitario>
<alicuotaIVA>10.5</alicuotaIVA>
<codRaza>1</codRaza>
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

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:GenerarLiquidacionResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <cabecera> <codOperacion>1</codOperacion> <cae>96465021584954</cae> <fechaVencimientoCae>2016-11-22</fechaVencimientoCae> <nroCodigoBarras>12222222222018000300096465021584954201611229</nroCodigoBarras> <fechaProcesoARCA>2016-11-16</fechaProcesoARCA> </cabecera> <emisor> <puntoVenta>3000</puntoVenta> <tipoComprobante>180</tipoComprobante> <nroComprobante>52</nroComprobante> <codCaracter>5</codCaracter> <fechaInicioActividades>2016-01-01</fechaInicioActividades> <razonSocial>LIQ-PECUARIA-` 

```
50
```

```
CONSIGNATARIO/COMISIONISTA</razonSocial>
<iibb>123456789</iibb>
<domicilioPuntoVenta>FISCAL-0001-PASEOCOLON635-CAPITAL
FEDERAL</domicilioPuntoVenta>
<situacionIVA>RI</situacionIVA>
<nroRUCA>305</nroRUCA>
</emisor>
<receptor>
<cuit>12222222222</cuit>
<nombre>LIQ-PECUARIA-PRODUCTOR(Vendedor)</nombre>
<codCaracter>3</codCaracter>
<iibb>3456</iibb>
<nroRenspa>22.123.1.12345/A4</nroRenspa>
<situacionIVA>RI</situacionIVA>
<domicilio>PASEOCOLON635</domicilio>
<nombreLocalidad>CAPITALFEDERAL</nombreLocalidad>
<codProvincia>0</codProvincia>
<codigoPostal>1426</codigoPostal>
</receptor>
<datosLiquidacion>
<fechaComprobante>2016-11-12</fechaComprobante>
<fechaOperacion>2016-11-11</fechaOperacion>
<lugarRealizacion>'CORONELSUAREZ'</lugarRealizacion>
<codMotivo>6</codMotivo>
<codLocalidadProcedencia>8274</codLocalidadProcedencia>
<codProvinciaProcedencia>1</codProvinciaProcedencia>
<codLocalidadDestino>8274</codLocalidadDestino>
<codProvinciaDestino>1</codProvinciaDestino>
</datosLiquidacion>
<guia>
<nroGuia>1</nroGuia>
</guia>
<dte>
<nroDTE>418-1</nroDTE>
<nroRenspa>22.123.1.12345/45</nroRenspa>
</dte>
<itemDetalleLiquidacion>
<cuitCliente>12345688888</cuitCliente>
<codCategoria>51020102</codCategoria>
<cantidad>2</cantidad>
<codRaza>1</codRaza>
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
```

```
51
```

```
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

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:GenerarLiquidacionReq> <auth> <token>?</token> <sign>?</sign> <cuit>12345678900</cuit> </auth> <solicitud> <codOperacion>4</codOperacion> <emisor> <puntoVenta>3000</puntoVenta> <tipoComprobante>185</tipoComprobante> <nroComprobante>33</nroComprobante> <codCaracter>5</codCaracter> <fechaInicioActividades>2000-01-01</fechaInicioActividades> <iibb>1234567890</iibb> <nroRUCA>305</nroRUCA> </emisor> <receptor> <codCaracter>1</codCaracter> <operador> <cuit>31111111111</cuit> <iibb>2345678</iibb> <nroRenspa>22.123.1.12345/A4</nroRenspa>` 

```
52
```

```
</operador>
</receptor>
<datosLiquidacion>
<fechaComprobante>2016-11-12</fechaComprobante>
<fechaOperacion>2016-11-11</fechaOperacion>
<lugarRealizacion>'MERCEDES'</lugarRealizacion>
<codMotivo>2</codMotivo>
<codLocalidadProcedencia>9821</codLocalidadProcedencia>
<codProvinciaProcedencia>1</codProvinciaProcedencia>
<codLocalidadDestino>9821</codLocalidadDestino>
<codProvinciaDestino>1</codProvinciaDestino>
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
<codRaza>1</codRaza>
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

###### **Respuesta 2:** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:GenerarLiquidacionResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <cabecera> <codOperacion>4</codOperacion> <cae>96465021584941</cae> <fechaVencimientoCae>2016-11-22</fechaVencimientoCae> <nroCodigoBarras>31111111111018500300096465021584941201611227</nroCodigoBarras> <fechaProcesoARCA>2016-11-16</fechaProcesoARCA> </cabecera> <emisor> <puntoVenta>3000</puntoVenta> <tipoComprobante>185</tipoComprobante> <nroComprobante>33</nroComprobante>` 

```
53
```

```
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
<fechaComprobante>2016-11-12</fechaComprobante>
<fechaOperacion>2016-11-11</fechaOperacion>
<lugarRealizacion>'MERCEDES'</lugarRealizacion>
<codMotivo>2</codMotivo>
<codLocalidadProcedencia>9821</codLocalidadProcedencia>
<codProvinciaProcedencia>1</codProvinciaProcedencia>
<codLocalidadDestino>9821</codLocalidadDestino>
<codProvinciaDestino>1</codProvinciaDestino>
</datosLiquidacion>
<dte>
<nroDTE>443-1</nroDTE>
</dte>
<itemDetalleLiquidacion>
<cuitCliente>22222222222</cuitCliente>
<codCategoria>51020102</codCategoria>
<cantidad>40</cantidad>
<codRaza>1</codRaza>
<tipoLiquidacion>1</tipoLiquidacion>
<precioUnitario>5000</precioUnitario>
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
```

```
54
```

```
<resumenTotales>
<importeBruto>200000.00</importeBruto>
<importeTotalGastos>6915.62</importeTotalGastos>
<importeTotalTributos>500.00</importeTotalTributos>
<importeTotalNeto>207415.62</importeTotalNeto>
</resumenTotales>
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

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:GenerarLiquidacionReq> <auth> <token>?</token> <sign>?</sign> <cuit>30160000402</cuit> </auth> <solicitud> <codOperacion>5</codOperacion> <emisor> <puntoVenta>3000</puntoVenta> <tipoComprobante>189</tipoComprobante> <nroComprobante>8</nroComprobante> <codCaracter>1</codCaracter> <fechaInicioActividades>2010-01-01</fechaInicioActividades> <iibb>11111111</iibb> <nroRenspa>55.555.5.55555/55</nroRenspa> </emisor> <receptor> <codCaracter>3</codCaracter> <operador> <cuit>22222222222</cuit> <iibb>4444444</iibb> <nroRenspa>55.555.5.66666/55</nroRenspa> </operador> </receptor> <datosLiquidacion> <fechaComprobante>2016-11-10</fechaComprobante> <fechaOperacion>2016-10-06</fechaOperacion> <codMotivo>1</codMotivo> <codLocalidadProcedencia>4119</codLocalidadProcedencia> <codProvinciaProcedencia>1</codProvinciaProcedencia> <codLocalidadDestino>3058</codLocalidadDestino> <codProvinciaDestino>0</codProvinciaDestino> <fechaRecepcion>2016-09-28</fechaRecepcion> <fechaFaena>2016-10-06</fechaFaena> </datosLiquidacion> <dte> <nroDTE>888888888-8</nroDTE> <nroRenspa>55.555.5.55555/55</nroRenspa>` 

```
55
```

```
</dte>
<dte>
<nroDTE>988888888-8</nroDTE>
<nroRenspa>55.555.5.55555/55</nroRenspa>
</dte>
<itemDetalleLiquidacion>
<codCategoria>5101</codCategoria>
<tipoLiquidacion>3</tipoLiquidacion>
<cantidad>205</cantidad>
<precioUnitario>56.355</precioUnitario>
<cantidadCabezas>1</cantidadCabezas>
<codRaza>1</codRaza>
<cantidadKgVivo>355</cantidadKgVivo>
</itemDetalleLiquidacion>
<itemDetalleLiquidacion>
<codCategoria>1205</codCategoria>
<tipoLiquidacion>3</tipoLiquidacion>
<cantidad>13126</cantidad>
<precioUnitario>56.355</precioUnitario>
<cantidadCabezas>53</cantidadCabezas>
<codRaza>2</codRaza>
<cantidadKgVivo>22721</cantidadKgVivo>
</itemDetalleLiquidacion>
<itemDetalleLiquidacion>
<codCategoria>51020102</codCategoria>
<tipoLiquidacion>3</tipoLiquidacion>
<cantidad>591</cantidad>
<precioUnitario>56.355</precioUnitario>
<cantidadCabezas>2</cantidadCabezas>
<codRaza>1</codRaza>
<cantidadKgVivo>1023</cantidadKgVivo>
</itemDetalleLiquidacion>
<gasto>
<codGasto>4</codGasto>
<baseImponible>5000</baseImponible>
<alicuota>2</alicuota>
</gasto>
<gasto>
<codGasto>99</codGasto>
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

```
56
```

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:GenerarLiquidacionResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <cabecera> <codOperacion>5</codOperacion> <cae>96462021598300</cae> <fechaVencimientoCae>2016-11-20</fechaVencimientoCae> <nroCodigoBarras>22222222222018900300096462021598300201611206</nroCodigoBarras> <fechaProcesoARCA>2016-11-17</fechaProcesoARCA> </cabecera> <emisor> <puntoVenta>3000</puntoVenta> <tipoComprobante>189</tipoComprobante> <nroComprobante>8</nroComprobante> <codCaracter>1</codCaracter> <fechaInicioActividades>2010-01-01</fechaInicioActividades> <razonSocial>LIQ-PECUARIA-COMPRADOR (no Productor)</razonSocial> <iibb>11111111</iibb> <domicilioPuntoVenta>LOCALES Y ESTABLECIMIENTOS - 0001 - PASEO COLON 635 - CAPITAL FEDERAL</domicilioPuntoVenta> <situacionIVA>EX</situacionIVA> <nroRenspa>55.555.5.55555/55</nroRenspa> </emisor> <receptor> <cuit>22222222222</cuit> <nombre>LIQ-PECUARIA-VENDEDOR (No productor)</nombre> <codCaracter>3</codCaracter> <iibb>4444444</iibb> <nroRenspa>55.555.5.66666/55</nroRenspa> <situacionIVA>EX</situacionIVA> <domicilio>PASEO COLON 635</domicilio> <nombreLocalidad>CAPITAL FEDERAL</nombreLocalidad> <codProvincia>0</codProvincia> <codigoPostal>1426</codigoPostal> </receptor> <datosLiquidacion> <fechaComprobante>2016-11-10</fechaComprobante> <fechaOperacion>2016-10-06</fechaOperacion> <codMotivo>1</codMotivo> <codLocalidadProcedencia>4119</codLocalidadProcedencia> <codProvinciaProcedencia>1</codProvinciaProcedencia> <codLocalidadDestino>3058</codLocalidadDestino> <codProvinciaDestino>0</codProvinciaDestino> <fechaRecepcion>2016-09-28</fechaRecepcion> <fechaFaena>2016-10-06</fechaFaena> </datosLiquidacion> <dte> <nroDTE>888888888-8</nroDTE> <nroRenspa>55.555.5.55555/55</nroRenspa> </dte> <dte> <nroDTE>988888888-8</nroDTE> <nroRenspa>55.555.5.55555/55</nroRenspa> </dte> <itemDetalleLiquidacion> <codCategoria>5101</codCategoria>` 

```
57
```

```
<cantidad>205</cantidad>
<cantidadCabezas>1</cantidadCabezas>
<codRaza>1</codRaza>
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
<codCategoria>1205</codCategoria>
<cantidad>13126</cantidad>
<cantidadCabezas>53</cantidadCabezas>
<codRaza>2</codRaza>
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
<codCategoria>51020102</codCategoria>
<cantidad>591</cantidad>
<cantidadCabezas>2</cantidadCabezas>
<codRaza>1</codRaza>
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
```

```
58
```

```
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
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2016-11-17T12:00:39</fechaHora>
</metadata>
</respuesta>
</ns2:GenerarLiquidacionResp>
</S:Body>
</S:Envelope>
```

#### **2.6.17** **<mark>Consultar una liquidación por número de comprobante</mark>** 

**Nombre método** : consultarLiquidacionPorNroComprobante 

**Descripción:** Busca una liquidación según el punto de venta, tipo y número de comprobante y retorna información detallada de la misma. 

##### **2.6.17.1 Solicitud** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarLiquidacionPorNroComprobanteReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> <solicitud> <puntoVenta>?</puntoVenta> <tipoComprobante>?</tipoComprobante> <nroComprobante>?</nroComprobante> </solicitud> </wsl:ConsultarLiquidacionPorNroComprobanteReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarLiquidacionPorNroComprobanteReq> es del tipo ConsultarLiquidacionPorNroComprobanteRequest que engloba los elementos <auth> y <solicitud> de los tipos Auth y 

```
59
```

ConsultarLiquidacionPorNroComprobanteSolicitud respectivamente. 

##### **2.6.17.2 Respuesta** 

El esquema es similar al del método generarLiquidacion. El mensaje retorna el elemento <ConsultarLiquidacionPorNroComprobanteResp> del tipo ConsultarLiquidacionPorNroComprobanteResponse que contiene la etiqueta <respuesta> del tipo LiquidacionDetalleRespuesta idéntica a la etiqueta <respuesta> del método generarLiquidacion. 

##### **2.6.17.3 Ejemplos** 

###### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarLiquidacionPorNroComprobanteReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> <solicitud> <puntoVenta>3000</puntoVenta> <tipoComprobante>180</tipoComprobante> <nroComprobante>52</nroComprobante> </solicitud> </wsl:ConsultarLiquidacionPorNroComprobanteReq> </soapenv:Body> </soapenv:Envelope>` 

###### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarLiquidacionPorNroComprobanteResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wslsp/"_ `> <respuesta> <cabecera> <codOperacion>1</codOperacion> <cae>96465021584954</cae> <fechaVencimientoCae>2016-11-22</fechaVencimientoCae> <nroCodigoBarras>20160001608018000300096465021584954201611229</nroCodigoBarras> <fechaProcesoARCA>2016-11-16</fechaProcesoARCA> </cabecera> <emisor> <puntoVenta>3000</puntoVenta> <tipoComprobante>180</tipoComprobante> <nroComprobante>52</nroComprobante> <codCaracter>5</codCaracter> <fechaInicioActividades>2016-01-01</fechaInicioActividades> <razonSocial>LIQ-PECUARIACONSIGNATARIO/COMISIONISTA</razonSocial> <iibb>123456789</iibb>` 

```
<domicilioPuntoVenta>FISCAL-0001-PASEOCOLON635-CAPITAL
```

```
60
```

```
FEDERAL</domicilioPuntoVenta>
<situacionIVA>RI</situacionIVA>
<nroRUCA>305</nroRUCA>
</emisor>
<receptor>
<cuit>22222222222</cuit>
<nombre>LIQ-PECUARIA-PRODUCTOR(Vendedor)</nombre>
<codCaracter>3</codCaracter>
<iibb>3456</iibb>
<nroRenspa>22.123.1.12345/A4</nroRenspa>
<situacionIVA>RI</situacionIVA>
<domicilio>PASEOCOLON635</domicilio>
<nombreLocalidad>CAPITALFEDERAL</nombreLocalidad>
<codProvincia>0</codProvincia>
<codigoPostal>1426</codigoPostal>
</receptor>
<datosLiquidacion>
<fechaComprobante>2016-11-12</fechaComprobante>
<fechaOperacion>2016-11-11</fechaOperacion>
<lugarRealizacion>'CORONELSUAREZ'</lugarRealizacion>
<codMotivo>6</codMotivo>
<codLocalidadProcedencia>8274</codLocalidadProcedencia>
<codProvinciaProcedencia>1</codProvinciaProcedencia>
<codLocalidadDestino>8274</codLocalidadDestino>
<codProvinciaDestino>1</codProvinciaDestino>
</datosLiquidacion>
<guia>
<nroGuia>1</nroGuia>
</guia>
<dte>
<nroDTE>418-1</nroDTE>
<nroRenspa>22.123.1.12345/45</nroRenspa>
</dte>
<itemDetalleLiquidacion>
<cuitCliente>30160000364</cuitCliente>
<codCategoria>51020102</codCategoria>
<cantidad>2</cantidad>
<codRaza>1</codRaza>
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
```

```
61
```

```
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
<metadata>
<servidor>pecuaria-ws-desa</servidor>
<fechaHora>2016-11-17T12:27:47</fechaHora>
</metadata>
</respuesta>
</ns2:ConsultarLiquidacionPorNroComprobanteResp>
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
62
```

|**TipoDocumento**|string|--|Valores permitidos:<br>•<br>•<br>•<br>•<br>DNI<br>LE<br>LC<br>OTRO|
|---|---|---|---|
|**NroDocumento**|long|1-8|Número de hasta 8 dígitos.|
|**CodigoLocalidad**|int|1-6|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarLocalidadesPorProvincia.|
|**CodigoProvincia**|short|1-2|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarProvincias.|
|**CodigoPostal**|short|1-4|Valores desde 1 hasta 9999.|
|**Texto{N}**|string|N|Cadena alfanumérica de hasta N<br>caracteres de longitud. Ej: Texto80,<br>Texto1000.|
|**AlicuotaIVA**|decimal|--|Valores permitidos:<br>•<br>•<br>•<br>0<br>10.5<br>21|
|**Importe**|decimal|13.3|Valores desde 0.001 hasta<br>9999999999999.999|
|**BigDecimal**|decimal|17.3|--|
|**AlicuotaTributo**|decimal|2.3|Valores desde 0.001 hasta 99.999|
|**AlicuotaGasto**|decimal|2.2|Valores desde -99.999 hasta<br>99.999|
|**Cantidad**|int|1-5|--|
|**Kilogramos**|int|1-5|--|
|**CodigoOperacion**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarOperaciones.|



```
63
```

|**TipoComprobante**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarTiposComprobante.|
|---|---|---|---|
|**NroComprobante**|int|1-8|Valores desde 1 hasta 99999999.|
|**TipoLiquidacion**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarTiposLiquidacion.|
|**CodigoCaracter**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarCaracteresParticipante.|
|**CodigoMotivo**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarMotivos.|
|**CodigoGasto**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarGastos.|
|**CodigoTributo**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarTributos.|
|**CodigoCategoria**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarCategorias.|
|**CodigoRaza**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarRazas.|
|**CodigoCorte**|short|--|Los valores permitidos son los<br>códigos de la respuesta del método<br>consultarCortes.|
|**NroRUCA**|long|1-10|--|
|**NroRenspa**|string|17|Acepta valores coincidentes con la<br>siguiente expresión regular: "\d{1,2}<br>[.]\d{3}[.]\d{1}.\d{5}[/]\w{2}".<br>Ej:12.123.1.12345/A4.|
|**NroDTE**|string|--|Acepta valores coincidentes con la<br>siguiente expresión regular: "\d{1,9}<br>[-]\d{1}". Ej: 123456789-0, 125-3.|



```
64
```

|**NroGuia**|string|1-50|Cadena alfanumérica de 1 a 50<br>caracteres de longitud.|
|---|---|---|---|
|**NroTropa**|long|1-10|--|
|**NroPlanta**|int|1-7|--|



_Tabla 2: Tipos de Datos Simples_ 

### **3.2 Tipos de Datos Complejos** 

Los campos dentro de un tipo complejo tienen una multiplicidad (M) determinada, esto es, cuantas veces puede o debe aparecer la etiqueta de dicho campo. Las distintas variantes son: 

- 0..1: Campo opcional que se especifica como máximo una sola vez. 

- 0..*: Campo opcional que se especifica cero, una o muchas veces. 

- 1..1: Campo obligatorio que se especifica una vez. 

- 1..*: Campo obligatorio que se especifica una o más veces. 

El tipo de dato simple y la multiplicidad que define a un atributo tiene relevancia dentro de los tipos complejos utilizados en los _request_ o solicitud. El principal objetivo es ordenar y restringir el ingreso de datos por parte del usuario. 

En el _response_ o respuesta, los tipos simple y multiplicidad son ignorados en la documentación, ya que es la respuesta por parte de los servidores de ARCA. Por simplicidad, en los tipos de datos complejos pertenecientes exclusivamente a datos de respuesta, se declaran los atributos con multiplicidad opcional (0..1 o 0..*) y se definen con los tipos base (string, float, int, etc.). 

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|**Auth**: Información a<br>utilización del WS.|sociada a la autenticación y autoriz|ación|requerida para la|
|token|Token devuelto por el WSAA.|1..1|string|
|sign|Signatura devuelta por el<br>WSAA.|1..1|string|
|cuit|CUIT del contribuyente emisor o<br>representado.|1..1|Cuit|
|**Errores**: Listado de <br>uno de los métodos|los errores producidos en el proces<br> del servicio.|amien|to de la llamada a|
|error|Detalle del error.|0..*|CodigoDescripcion|



```
65
```

|**Campo**<br>**Metadata**: Informa|**Descripción**<br>ción adicional.<br>|**M**|**Tipo**|
|---|---|---|---|
|servidor|Nombre del equipo que procesó<br>la solicitud.|0..1|string|
|fechaHora|Fecha y hora de proceso del<br>response.|0..1|datetime|
|**CodigoDescripcio**<br>descripción.|**n**: Información de un objeto con cam|pos d|e código y|
|codigo|Código alfanumérico.|1..1|string|
|descripcion|Mensaje descriptivo.|1..1|string|
|**DummyRespuesta**|:<br>|||
|appserver|Estado de la aplicación.|0..1|string|
|authserver|Estado de la autenticación y<br>autorización.|0..1|string|
|dbserver|Estado de la base de datos.|0..1|string|
|**ConsultarProvinci**<br>|**asRespuesta**: Listado de provincias<br>|y pos<br>|ibles errores.<br>|
|provincia|Información de provincia.|0..*|CodigoDescripcion|
|errores|Listado de errores.|0..1|Errores|
|**ConsultarLocalida**<br>para la consulta de <br>|**desPorProvinciaSolicitud**: Recibe <br>localidades.<br>|el códi<br>|go de provincia<br>|
|codProvincia|Código de provincia.|1..1|CodProvincia|
|**ConsultarLocalida**<br>provincia y posibles|**desPorProvinciaRespuesta**: Listad<br> errores.|o de lo|calidades por|
|localidad|Información de localidad.|0..*|CodigoDescripcion|
|errores|Listado de errores.|0..1|Errores|
|**ConsultarUltNroC**<br>para obtener el últi<br>comprobante.|**omprobantePorPtoVtaSolicitud**: P<br>mo número de comprobante según p|arámet<br>unto d|ros de consulta<br>e venta y tipo de|



```
66
```


![](images/WSLSP__manual_wslsp_1.0.pdf-0067-00.png)


<!-- Start of picture text -->
Campo Descripción M Tipo<br>puntoVenta Número de punto de venta. 1..1 PuntoVenta<br>tipoComprobante Tipo de comprobante. 1..1 TipoComprobante<br>ConsultarUltimoNroComprobantePorPtoVtaRespuesta : Último número de<br>comprobante registrado por ARCA según punto de venta y tipo de comprobante.<br>nroComprobante Número de comprobante. 0..1 long<br>errores Listado de errores. 0..1 Errores<br>ConsultarPuntosVentaRespuesta: Listado de puntos de venta permitidos para<br>la emisión de comprobantes por web services.<br>Código y descripción del punto<br>puntoVenta 0..* CodigoDescripcion<br>de venta.<br>errores Listado de errores. 0..1 Errores<br>ConsultarOperacionesRespuesta: Listado de operaciones permitidas.<br>Código y descripción de la<br>operacion 0..* CodigoDescripcion<br>operación<br>errores Listado de errores. 0..1 Errores<br>ConsultarTiposComprobanteRespuesta: Listado de tipos de comprobantes<br>permitidos.<br>Código y descripción del tipo de<br>tipoComprobante 0..* CodigoDescripcion<br>comprobante.<br>errores Listado de errores. 0..1 Errores<br>ConsultarTiposLiquidacionRespuesta: Listado de tipos de liquidaciones<br>permitidas.<br>Código y descripción del tipo de<br>tipoLiquidacion 0..* CodigoDescripcion<br>liquidación.<br>errores Listado de errores. 0..1 Errores<br>ConsultarCaracteresParticipanteRespuesta: Listado de caracteres de emisor y<br>receptor permitidos.<br>Código y descripción del<br>caracter 0..* CodigoDescripcion<br>carácter.<br><!-- End of picture text -->

```
67
```


![](images/WSLSP__manual_wslsp_1.0.pdf-0068-00.png)


<!-- Start of picture text -->
Campo Descripción M Tipo<br>errores Listado de errores. 0..1 Errores<br>ConsultarCategoriasRespuesta: Listado de tipos de categorías.<br>Código y descripción de la<br>categoria 0..* CodigoDescripcion<br>categoría.<br>errores Listado de errores. 0..1 Errores<br>ConsultarMotivosRespuesta: Listado de tipos motivos.<br>motivo Código y descripción del motivo. 0..* CodigoDescripcion<br>errores Listado de errores. 0..1 Errores<br>ConsultarRazasRespuesta: Listado de razas.<br>raza Código y descripción de la raza. 0..* CodigoDescripcion<br>errores Listado de errores. 0..1 Errores<br>ConsultarCortesRespuesta : Listado de cortes.<br>Código y descripción del tipo de<br>corte 0..* CodigoDescripcion<br>corte.<br>errores Listado de errores. 0..1 Errores<br>ConsultarGastosRespuesta : Listados de gastos.<br>Código y descripción del tipo de<br>gasto 0..* CodigoDescripcion<br>gasto.<br>errores Listado de errores. 0..1 Errores<br>ConsultarTributosRespuesta : Listado de tributos.<br>Código y descripción del tipo de<br>tributo 0..* CodigoDescripcion<br>tributo.<br>errores Listado de errores. 0..1 Errores<br>ConsultarLiquidacionPorNroComprobanteSolicitud: Parámetros para la<br>búsqueda / consulta de una liquidación emitida.<br>Número de punto de venta del<br>puntoVenta 1..1 PuntoVenta<br>comprobante a consultar.<br><!-- End of picture text -->

```
68
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|tipoComprobante|Tipo de comprobante del<br>comprobante a consultar.|1..1|TipoComprobante|
|nroComprobante|Número de comprobante del<br>comprobante a consultar.|1..1|NroComprobante|
|**EmisorSolicitud: **Da|tos del emisor para el alta de una|liquida|ción.|
|puntoVenta|Número de punto de venta de<br>emisión.|1..1|PuntoVenta|
|tipoComprobante|Tipo de comprobante del<br>comprobante a consultar.|1..1|TipoComprobante|
|nroComprobante|Número de comprobante.|1..1|NroComprobante|
|codCaracter|Código de carácter.|1..1|CodigoCaracter|
|fechaInicioActivida<br>des|Fecha de inicio de actividades.|1..1|date|
|iibb|Número de Ingresos Brutos.|0..1|IIBB|
|nroRUCA|Número de RUCA.|0..1|NroRUCA|
|nroRenspa|Número de Renspa.|0..1|NroRenspa|
|**ReceptorOperador**<br>contribuyente con nú|**Solicitud**: Datos del receptor cuan<br>mero de CUIT.|do es u|n ciudadano|
|cuit|Número de CUIT.|1..1|CUIT|
|iibb|Número de Ingresos Brutos.|0..1|IIBB|
|nroRUCA|Número de RUCA.|0..1|NroRUCA|
|nroRenspa|Número de Renspa.|0..1|NroRenspa|
|cuitAutorizado|CUIT de la persona autorizada<br>|0..1|CUIT|
|**ReceptorSolicitud: **|para comprar hacienda.<br>Datos del receptor para el alta de|una liqu|idación.|
|codCaracter|Código de carácter.|1..1|CodigoCaracter|
|operador|Datos del receptor con CUIT.|0..1|ReceptorOperadorS<br>olicitud|



```
69
```

|**Campo**<br>**FrigorificoSolicitud:**|**Descripción**<br> Datos del frigorífico para el alta d|**M**<br>e una li|**Tipo**<br>quidación.|
|---|---|---|---|
|cuit|CUIT frigorífico.|1..1|CUIT|
|nroPlanta|Número de planta.|1..1|NroPlanta|
|**DatosLiquidacionSo**|**licitud: **Datos generales para el a|lta de|una liquidación.|
|fechaComprobante|Fecha de comprobante.|1..1|date|
|fechaOperacion|Fecha de la operación.|1..1|date|
|lugarRealizacion|Feria, mercado, lugar de<br>realización.|0..1|Texto50|
|codMotivo|Código de motivo.|1..1|CodigoMotivo|
|codLocalidadProce <br>dencia|Código de localidad de<br>procedencia.|1..1|CodigoLocalidad|
|codProvinciaProce<br>dencia|Código de provincia de<br>procedencia.|..1<br>1|CodigoProvincia|
|codLocalidadDestin<br>o|Código de localidad de destino.|1..1|CodigoLocalidad|
|codProvinciaDestin<br>o|Código de provincia de destino.|1..1|CodigoProvincia|
|fechaRecepcion|Fecha de recepción / ingreso.|0..1|date|
|fechaFaena|Fecha de faena.|0..1|date|
|frigorifico|Datos de frigorífico.|0..1|FrigorificoSolicitud|
|**GuiaSolicitud: **Datos|de guías para el alta de una liqui|dación.||
|nroGuia|Númerodeguía|11|NroGuia|
|**DTESolicitud:**Datos|.<br>de DTE para el alta de una liquida|..<br>ción.||
|nroDTE|Número de DTE.|1..1|NroDTE|
|nroRenspa|Número de Renspa.|0..1|NroRenspa|



```
70
```

**Campo Descripción M Tipo LiquidacionCompraAsociada** : Datos de liquidaciones de compra asociadas en el alta de una liquidación “Cuenta de Venta y Líquido Producto – Hacienda (código de operación = 1)”. Cada ítem de la venta debe tener uno o más comprobantes asociados y la cantidad informada en el ítem debe ser igual a la suma de <cantidadAsociada> de los comprobantes asociados. 

|tipoComprobante|Tipo de comprobante. Sólo se<br>aceptan los tipos “Liquidación de <br>Compra” (códigos 183, 185).|1..1|TipoComprobante|
|---|---|---|---|
|puntoVenta|Punto de venta.|1..1|PuntoVenta|
|nroComprobante|Número de comprobante.|1..1|NroComprobante|
|cantidadAsociada|Cantidad a asociar.|1..1|Cantidad|
|**ItemDetalleLiquidac**<br>liquidación.|**ionSolicitud**: Listado de detalles e|n el alt|a de una|
|cuitCliente|CUIT cliente.|0..1|CUIT|
|codCategoria|Código de categoría.|1..1|CodigoCategoria|
|tipoLiquidacion|Tipo de liquidación.|1..1|TipoLiquidacion|
|cantidad|Cantidad.|1..1|Cantidad|
|precioUnitario|Precio unitario.|1..1|Importe|
|alicuotaIVA|Alicuota IVA. Los valores<br>permitidos por ítem son: 10.5 o<br>21.|0..1|AlicuotaIVA|
|cantidadCabezas|Cantidad de cabezas. Sólo se<br>informa si tipo de liquidación es<br>distinto a “Por Cabeza”.|0..1|Cantidad|
|codRaza|Código de raza.|1..1|CodigoRaza|
|nroTropa|Número de tropa.|0..1|NroTropa|
|codCorte|Código de corte.|0..1|CodigoCorte|
|cantidadKgVivo|Cantidad de Kilgramos vivo.|0..1|Kilogramos|
|precioRecupero|Precio de recupero/subproducto.|0..1|Importe|



```
71
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|liquidacionCompra<br>Asociada|Datos de liquidación de compra<br>asociada a un ítem de la<br>liquidación. Sólo se informa para<br>tipo de operación es 1 (Cuenta<br>de Venta y Líquido Producto –<br>Hacienda).|0..*|LiquidacionCompra<br>Asociada|



###### **Notas:** 

- <alicuotaIVA>: El campo alicuotaIVA es obligatorio para comprobantes tipo A y B. No debe informarse para comprobantes tipo C. 

- <precioUnitario>: valor según tipo de comprobante: 

   - tipo A: Se debe enviar el precio sin IVA. El importe de IVA e importe bruto correspondiente es calculado por el servicio. 

   - tipo B: Se debe enviar el precio con IVA incluido. 

|**GastoSolicitud: **Da<br>|tos de gastos incluidos en el alta de<br>|una liq<br>|uidación.<br>|
|---|---|---|---|
|codGasto|Código de tipo de gasto.|1..1|CodigoGasto|
|descripcion|Descripción de gasto.|0..1|Texto80|
|baseImponible|Base Imponible.|0..1|Importe|
|alicuota|Alicuota.|0..1|AlicuotaGasto|
|importe|Importe.|0..1|Importe|
|alicuotaIVA|Alicuota IVA. Campo obligatorio<br>para comprobantes tipo A y B.<br>Para comprobantes tipo C no se<br>debe informar.|0..1|AlicuotaIVA|



```
72
```

**Descripción** 

**M** 

###### **Campo** 

**Tipo** 

###### **Notas** : 

- <baseImponible> <alicuota> <importe>:La obligatoriedad de envío del campo importe es mutuamente excluyente con los campos baseImponible y alícuota. 

- <alicuotaIVA>: El campo alicuotaIVA es obligatorio para comprobantes tipo A y B. No debe informarse para comprobantes tipo C. 

- <importe> <alicuotaIVA>: valor según tipo de comprobante: 

   - tipo A: Se debe enviar el importe sin IVA. 

   - tipo B: Se debe enviar el importe con IVA incluido. 

- <baseImponible> <alicuota> <alicuotaIVA>: 

   - tipo A: Se debe enviar base imponible sin IVA incluido. 

   - tipo B: Se debe enviar base imponible con IVA incluido. 

###### **TributoSolicitud:** Datos de tributos incluidos en el alta de una liquidación. 

|codTributo|Código de tipo de tributo.|1..1|CodigoTributo|
|---|---|---|---|
|descripcion|Descripción del tributo.|0..1|Texto80|
|baseImponible|Base imponible.|0..1|Importe|
|alicuota|Alicuota.|0..1|AlicuotaTributo|
|importe|Importe|0..1|Importe|



Nota: La obligatoriedad de envío del campo importe es mutuamente excluyente con los campos baseImponible y alícuota. 

###### **GenerarLiquidacionSolicitud:** Elemento principal con toda la información necesaria para la solicitud de alta de una liquidación. 

|codOperacion|Código de operación.|1..1|CodigoOperacion|
|---|---|---|---|
|emisor|Datos del emisor.|1..1|EmisorSolicitud|
|receptor|Datos del receptor.|1..1|ReceptorSolicitud|
|datosLiquidacion|Datos generales de la<br>liquidación.|1..1|DatosLiquidacionSol<br>icitud|
|guia|Guía.|0..*|GuiaSolicitud|
|dte|DTE.|0..*|DTESolicitud|



```
73
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|itemDetalleLiquidac<br>ion|Detalle de item de liquidación.|1..*|ItemDetalleLiquidaci<br>onSolicitud|
|gasto|Gasto incluido en la liquidación.|0..*|GastoSolicitud|
|tributo|Tributo incluido en la liquidación.|0..*|TributoSolicitud|
|datosAdicionales|Datos adicionales.|0..1|Texto1000|
|**CabeceraLiquidacio**<br>emitida.|**nRespuesta: **Información de cabe|cera d|e una liquidación|
|codOperacion|Código de operación.|0..1|int|
|cae|Número de CAE (Código de<br>Autorización Electrónica)|0..1|long|
|fechaVencimientoC<br>ae|Fecha de vencimiento del CAE.|0..1|date|
|nroCodigoBarras|Número de código de barras del<br>CAE.|0..1|string|
|fechaProcesoARCA|Fecha de proceso del alta de<br>liuidación|0..1|date|
|**EmisorRespuesta: **I<br>|q.<br>nformación del emisor de una liqui<br>|dación<br>|emitida.<br>|
|puntoVenta|Punto de venta de emisión.|0..1|int|
|tipoComprobante|Tipo de comprobante.|0..1|int|
|codCaracter|Código de carácter.|0..1|int|
|nroComprobante|Número de comprobante.|0..1|long|
|razonSocial|Razón social del emisor.|0..1|string|
|iibb|Número de ingresos brutos.|0..1|string|
|domicilioPuntoVent<br>a|Domicilio del punto de venta.|0..1|string|
|situacionIVA|Situación frente al IVA.|0..1|string|
|fechaInicioActivida<br>des|Fecha de inicio de actividades.|0..1|date|



```
74
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|nroRUCA|Número de RUCA.|0..1|int|
|nroRenspa|Número de Renspa.|0..1|string|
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
|domicilio|Domicilio del receptor (nombre<br>calle + número).|0..1||
|nombreLocalidad|Nombre de localidad.|0..1|string|
|codProvincia|Código de provincia.|0..1|string|
|codigoPostal|Código postal|0..1|int|
|**FrigorificoRespues**|**ta: **Información del frigorífico de un|a liquidaci|ón emitida.|
|cuit|CUIT.|0..1|long|
|razonSocial|Razón social.|0..1|string|
|nroPlanta|Número de planta.|0..1|int|
|**DatosLiquidacionR**|**espuesta: **Información general de|una liquid|ación emitida.|



```
75
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|fechaComprobante|Fecha del comprobante.|0..1|date|
|fechaOperacion|Fecha de operación.|0..1|date|
|lugarRealizacion|Feria, mercado, lugar de<br>realización.|0..1|string|
|codMotivo|Código motivo.|0..1|int|
|codLocalidadProce<br>dencia|Código localidad procedencia.|0..1|int|
|codProvinciaProce<br>dencia|Código provincia procedencia.|0..1|int|
|codLocalidaddestin<br>o|Código localidad destino.|0..1|int|
|codProvinciaDestin<br>o|Código provincia destino.|0..1|int|
|fechaRecepcion|Fecha de recepción.|0..1|date|
|fechaFaena|Fecha de faena.|0..1|date|
|frigorifico|Datos de frigorífico.|0..1|FrigorificoRespuesta|
|**GuiaRespuesta: **Info<br>|rmación de las guías de una liqui<br>|dación|emitida.|
|nroGuia|Número de Guía.|0..1|string|
|**DTERespuesta: **Info|rmación de os DTE de una liquida<br>|ción e|mitida.|
|nroDTE|Número de DTE.|0..1|long|
|nroRenspa|Número de Renspa.|0..1|string|
|**ItemDetalleLiquidac**<br>emitida. Ver Cálculos|**ionRespuesta: **Información del d<br><br>por<br>ítem<br> para un detalle de los ca|etalle d<br>mpos|e una liquidación<br>calculados.|
|cuitCliente|CUIT de cliente.|0..1|cuitCliente|
|codCategoria|Código de categoría.|0..1|int|
|cantidad|Cantidad.|0..1|int|
|cantidadCabezas|Cantidad de cabezas.|0..1|int|



```
76
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|codRaza|Código de raza.|0..1|int|
|tipoLiquidacion|Tipo de liquidación.|0..1|int|
|precioUnitario|Precio unitario.|0..1|BigDecimal|
|alicuotaIVA|Alicuota IVA.|0..1|float|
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
|precioKgVivo|Precio Kg vivo.|0..1|BigDecimal|
|importeTotal|Precio Kg vivo.|0..1|BigDecimal|
|liquidacionCompra<br>Asociada|Datos de liquidación de compra<br>asociada.|0..*|LiquidacionCompra<br>Asociada|
|**GastoRespuesta: **In<br>Gastos<br> para un detal|formación de gastos incluidos en u<br>le de campos calculados.|na liqu|idación emitida. Ver|
|codGasto|Código de tipo de gasto.|0..1|int|
|descripcion|Descripción del gasto.|0..1|string|
|baseImponible|Base imponible.|0..1|float|
|alicuota|Alicuota.|0..1|float|



```
77
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|importe|Importe. Alicuota aplicada a la<br>base impnible.|0..1|BigDecimal|
|alicuotaIVA|Alicuota IVA.|0..1|float|
|importeIVA|Importe IVA. Alicuota de IVA<br>alicadaalimorte|0..1|BigDecimal|
|**TributoRespuesta: **I<br>Ver Tributos<br> para un|p  p.<br>nformación de tributos incluidos en<br>detalle de campos calculados.|una li|quidación emitida.|
|codTributo|Código del tipo de tributo.|0..1|int|
|descripcion|Descripción del tributo.|0..1|string|
|baseImponible|Importe base impnoible.|0..1|BigDecimal|
|alicuota|Alicuota.|0..1|float|
|importe|Importe. Alicuota aplicada a la<br>baseimonible|0..1|BigDecimal|
|**ResumenTotalesRe**<br>emitida. Ver Resume|p.<br>**spuesta: **Resumen de importes tot<br>n<br>importe<br>totales<br> para un detalle d|ales d<br>e camp|e una liquidación<br>os calculados.|
|importeBruto|Importe bruto.|0..1|BigDecimal|
|importeIVASobreBr <br>uto|Importe de IVA sobre el importe<br>bruto.|0..1|BigDecimal|
|importeTotalGastos|Importe total de los gastos<br>incluidos.|0..1|BigDecimal|
|importeIVASobreG <br>astos|Importe IVA sobre el total de los<br>gastos incluidos.|0..1|B<br>igDecimal|
|importeTotalTributo <br>s|Importe total de los tributos<br>incluidos.|..1<br>0|BigDecimal|
|importeTotalNeto|Importe total neto.|0..1|BigDecimal|
|**LiquidacionDetalleR**<br>disponible de una liq<br>liquidación como tam<br>emitidas.|**espuesta: **Elemento principal con<br>uidación emitida. Este elemento se <br>bién en los métodos de consultas <br>|toda l<br> retorn<br>de liqu|a información<br>a el alta de una<br>idaciones ya|
|cabecera|Datos de cabecera de la<br>liquidación.|0..1|CabeceraLiquidacio<br>nRespuesta|



```
78
```

|**Campo**|**Descripción**|**M**|**Tipo**|
|---|---|---|---|
|emisor|Datos del emisor.|0..1|EmisorRespuesta|
|receptor|Datos del receptor.|0..1|ReceptorRespuesta|
|datosLiquidacion|Datos generales de la<br>liquidación.|0..1|DatosLiquidacionRe<br>spuesta|
|guia|Números de guía.|0..*|GuiaRespuesta|
|dte|Números de DTE.|0..*|DTERespuesta|
|itemDetalleLiquidac<br>ion|Detalle de item de la liquidación.|0..*|ItemDetalleLiquidaci<br>onRespuesta|
|gasto|Datos de gastos incluidos en la<br>liquidación.|0..*|GastoRespuesta|
|tributo|Datos de tributos incluidos en la<br>liquidación.|0..*|TributoRespuesta|
|datosAdicionales|Datos adicionales.|0..1|string|
|resumenTotales|Resumen de totales.|0..1|ResumenTotalesRes<br>puesta|
|errores|Listado de errores.|0..1|Errores|



_Tabla 3: Tipos de Datos Complejos_ 

## **4 Anexos** 

### **4.1 Relaciones según operación, tipo de comprobante y liquidación** 

La siguiente tabla informa cuáles son los tipos de comprobantes y liqudaciones permitidos por cada tipo de operación. 

```
79
```

|**Tipo Operación**|**Tipo Comprobante**|**Tipo Liquidación**|
|---|---|---|
|1|180 – 182|1 – 2|
|2|180 – 182|3|
|3|180 – 182|4 – 5|
|4|183 – 185|1 – 2|
|5|186 – 188 – 189|1 – 2 – 3|
|6|191|1 – 2 – 3|



_Tabla 4: Relaciones según tipo de operación_ 

### **4.2 Relaciones según operación y caracteres** 

La siguiente tabla informa cuáles son para cada tipo de operación los caracteres permitidos para el emisor y receptor. 

|**Tipo Operación**|**Carácter Emisor**|**Carácter Receptor**|
|---|---|---|
|1|5|1-2-3|
|2|6|1-2-3|
|3|7|4-9|
|4|5|1-2-3-4-9|
|5|1-2-3-4-9|1-2-3|
|6|1-2-3|1-2-3-4-9|



_Tabla 5: Relaciones según operación y caracteres_ 

### **4.3 Relaciones según comprobantes y situación frente al IVA** 

La siguiente tabla informa cuáles son para cada tipo de comprobante las situaciones permitidas frente al IVA del emisor y receptor. 

- RI: Responsable Inscripto. 

- Ex: Exento. 

- MO: Monotributista. 

```
80
```

|**Tipo Comprobante**|**Situación IVA Emisor**|**Situación IVA Receptor**|
|---|---|---|
|180|RI|RI|
|182|RI|EX - MO|
|183|RI|RI|
|185|RI|EX - MO|
|186|RI|RI|
|188|RI|EX - MO|
|189|EX - MO|EX - MO|
|191|RI|EX - MO|



_Tabla 6: Relaciones según tipos de comprobante y situación frente al IVA del emisor/receptor_ 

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



_Tabla 7: Cálculos por ítem liquidación 1 - Por Cabeza_ 

##### **4.4.1.2 Liquidación por Kilo Vivo** 

**codLiquidacion = 2** 

```
81
```

|**Descripción**|**Cálculo**|
|---|---|
|**Importe Bruto**|importeBruto = cantidad * precioUnitario|
|**Importe IVA**: sólo para<br>comprobantes tipo A.|importeIVA = importeBruto * alicuotaIVA / 100|
|**Importe Total**|importeTotal = importeBruto + importeIVA|
|**Promedio Unidad Medida**|promedioUM = cantidad / cantidadCabezas|



_Tabla 8: Cálculos por ítem liquidación 2 - Por Kilo Vivo_ 

##### **4.4.1.3 Liquidación por Kilo de Carne** 

###### **codLiquidacion = 3** 

|**Descripción**|**Cálculo**|
|---|---|
|**Importe Bruto**|importeBruto = cantidad * (precioUnitario + precioRecupero)|
|**Importe IVA**: sólo para<br>comprobantes tipo A.|importeIVA = importeBruto * alicuotaIVA / 100|
|**Importe Total**|importeTotal = importeBruto + importeIVA|
|**Promedio Unidad Medida**|promedioUM = cantidad / cantidadCabezas|
|**Rinde**|rinde = (cantidad / cantidadKgVivo) * 100|
|**Promedio Kg Vivo**|promedioKgVivo = cantidadKgVivo / cantidadCabezas|
|**Precio Kg Vivo**|precioKgVivo = importeBruto / cantidadKgVivo|



_Tabla 9: Cálculos por ítem liquidación 3 - Por Kilo de Carne_ 

##### **4.4.1.4 Liquidación por Corte** 

**codLiquidacion = 5** 

|**Descripción**|**Cálculo**|
|---|---|
|**Importe Bruto**|importeBruto = cantidad * precioUnitario|
|**Importe IVA**: sólo para<br>comprobantes tipo A.|importeIVA = importeBruto * alicuotaIVA / 100|
|**Importe Total**|importeTotal = importeBruto + importeIVA|



_Tabla 10: Cálculos por ítem liquidación 5 - Por Corte_ 

#### **4.4.2 Gastos** 

|**Descripción**|**Cálculo**|
|---|---|
|**Importe: **El importe se calcula cuando<br>se informa la base imponible y alicuota.|importe = baseImponible * alicuota / 100|



```
82
```

**Importe IVA** : sólo para comprobantes importeIVA = importe * alicuotaIVA / 100 tipo A. 

#### **4.4.3 Tributos** 

**Descripción Cálculo Importe:** El importe se calcula cuando se importe = baseImponible * alicuota / 100 informa la base imponible y alicuota. 

#### **4.4.4 Resumen importe totales** 

|**Descripción**|**Cálculo**|
|---|---|
|**Importe Bruto: **Sumatoria de los<br>importes brutos de cada ítem.|n<br>∑<br>importeBruto=<br>importeBruto<br>item=1|
|**Importe IVA sobre Bruto:**<br>Sumatoria de los importes IVA de<br>cada ítem. Sólo para<br>comprobantes tipo A.|n<br>∑<br>importeIVASobreBruto=<br>importeIVA<br>item=1|
|**Importe Total Gastos: **Sumatoria<br>de importes totales de cada<br>gasto.|n<br>∑<br>importeTotalGastos=<br>importe<br>gasto=1|
|**Importe IVA sobre Gastos:**<br>Sumatoria de importe Iva de cada<br>gasto. Sólo para comprobantes<br>tipo A.|n<br>∑<br>importeIVASobreGastos<sup>=</sup><br>importeIVA<br>gasto=1|
|**Importe Total Tributos:**<br>Sumatoria de importes totales de<br>cada tributo.|n<br>∑<br>importeTotalTributos=<br>importe<br>tributo=1|
|**Importe Total Neto: **Cálculo<br>correspondiente a las<br>operaciones 1, 2, 3 y 5.|importeTotalNeto = importeBruto + importeIVASobreBruto -<br>importeTotalGastos - importeIVASobreGastos -<br>importeTotalTributos|
|**Importe Total Neto: **Cálculo<br>correspondiente a las<br>operaciones 4 y 6.|importeTotalNeto = importeBruto + importeIVASobreBruto +<br>importeTotalGastos + importeIVASobreGastos +<br>importeTotalTributos|



### **4.5 Validaciones / errores de Negocio** 

Estado Operación: R(Rechazada), A(Aceptada). 

Para aquellos errores que refieran a un ítem dentro de un listado de tags similares (ej: gastos, tributos, dte, etc...) se indicará en el mensaje la secuencia #{n° orden}, donde n° orden informa la posición del ítem dentro del listado. 

```
83
```

###### Ejemplo 1 

<codigo>1002</codigo> <descripcion>Los siguientes campos son obligatorios para el tipo de operación que intenta realizar: Item #2: cantidadCabezas</descripcion> 

###### Ejemplo2 

<codigo>2601</codigo> <descripcion>Gasto #1: El campo descripción es obligatorio y solo debe informarse para gastos de tipo Otros (código 99).</descripcion> 

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**500**|Error general de aplicación.|R|
|**1000**|No se encontraron resultados según los parámetros de búsqueda<br>informados.|R|
|**1001**|Los siguientes campos deben ser nulos para el tipo de operación<br>que intenta realizar: [campo1, campo2, ...]|R|
|**1002**|Los siguientes campos son obligatorios para el tipo de operación<br>que intenta realizar: [campo1, campo2, ...]|R|
|**1003**|Los siguientes campos deben ser nulos para el carácter indicado:<br>[campo1, campo2, ...]|R|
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
|**004**<br>**2**|Emisor: Número de Ruca no válido.|R|



```
84
```

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**2005**|Emisor: El carácter del emisor no es válido para la operación que<br>intenta realizar.|R|
|**008**<br>**2**|Emisor: El emisor no se encuentra registrado con el caracter<br>informado en el registro RFOCB.|R|
|**2100**|Receptor: CUIT inválida / inactiva.|R|
|**2102**|Receptor: Problemas con el domicilio.|R|
|**2103**|Receptor: Situación IVA no válida.|R|
|**2104**|Receptor: El carácter del receptor no es válido para la operación<br>que intenta realizar.|R|
|**2105**|Receptor: Número de Ruca no válido.|R|
|**107**<br>**2**|Receptor: Número de Ingresos Brutos no válido.|R|
|**2108**|Receptor: La situación IVA del receptor no coincide con el tipo de<br>comprobante elegido.|R|
|**2110**|Ingrese al servicio RFOCB para informar al autorizado antes de<br>continuar con la liquidación.|R|
|**111**<br>**2**|Receptor: La CUIT receptora y emisora no pueden ser iguales.|R|
|**2200**|Liquidación: La fecha de comprobante debe estar comprendida<br>entre los 10 días próximos o los 10 días anteriores a la fecha de<br>proceso.|R|
|**2201**|Liquidación: La fecha de operación debe ser anterior o igual a la<br>fecha de comprobante.|R|
|**2204**|Liquidación: La fecha de ingreso/recepción no puede ser mayor a<br>la fecha de operación.|R|
|**2205**|Liquidación: La fecha de faena debe ser posterior o igual a la fecha<br>de ingreso y anterior o igual a la fecha de proceso.|R|
|**2206**|Liquidación: La fecha de faena debe ser anterior o igual a la fecha<br>de operación.|R|
|**2207**|Liquidación: La localidad y/o la provincia ingresadas para la<br>procedencia no son válidas.|R|
|**2208**|Liquidación: La localidad y/o la provincia ingresadas para el destino<br>no son válidas.|R|
|**2209**|Liquidación: La planta y/o la CUIT del frigorífico no son válidas.|R|
|**400**<br>**2**|Ítem de Liquidación #[n° orden]: El corte informado no existe.|R|
|**2401**|Ítem de Liquidación #[n° orden]: la alícuota IVA informada no es<br>válida.|R|
|**403**<br>**2**|Ítem de Liquidación #[n° orden]: CUIT inválida / inactiva: [n° CUIT]|R|



```
85
```

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**2405**|Ítem de Liquidación #[n° orden]: El tipo de liquidación informada no<br>es válida para el tipo de operación que intenta realizar.|R|
|**2407**|Ítem de Liquidación #[n° orden]: No puede haber dos ítems con<br>igual raza y categoría.|R|
|**2502**|Comprobante asociado a ítem: Una de las liquidaciones que<br>intenta asociar es del tipo incorrecto. Tipos aceptados: 183, 185.|R|
|**2503**|Comprobante asociado a ítem: El siguiente comprobante que<br>intenta asociar es inexistente: []|R|
|**2504**|Comprobante asociado a ítem: El siguiente comprobante que<br>intenta asociar no tiene la cantidad disponible indicada para el tipo<br>de liquidación, categoría y raza informadas en uno de los ítems: []|R|
|**2505**|Comprobante asociado a ítem: Los comprobantes asociados a<br>unos de los ítems no tienen cabezas disponibles para las cabezas<br>declaradas en el mismo.|R|
|**2506**|Comprobante asociado a ítem: No se puede asociar un<br>comprobante a un mismo ítem más de una vez.|R|
|**2507**|Comprobante asociado a ítem: La cantidad informada en uno de<br>los ítems, no se corresponde con la suma de cantidades<br>informadas en los comprobantes asociados.|R|
|**2508**|Comprobante asociado a ítem: Uno de los comprobantes<br>asociados, no se corresponde con la CUIT del cliente informada en<br>el ítem.|R|
|**2601**|Gasto #[n° orden]: El campo descripción es obligatorio y sólo debe<br>informarse para gastos de tipo Otros (código 99).|R|
|**2602**|Gasto #[n° orden]: Si se indican base imponible y alícuota no debe<br>indicar el importe del gasto o viceversa.|R|
|**2603**|Gasto #[n° orden]: La alicuota y/o base imponible no puede ser<br>cero o nulo.|R|
|**2604**|Gasto #[n° orden]: La alícuota IVA debe informarse para<br>comprobantes tipo A y B, no para tipo C.|R|
|**2701**|Tributo #[n° orden]: El campo descripción es obligatorio y sólo<br>debe informarse para tributos de tipo Otros (código 99).|R|
|**2702**|Tributo #[n° orden]: Si se indican base imponible y alícuota no<br>debe indicar el importe del tributo o viceversa.|R|



_Tabla 11: Código y descripción de errores / validaciones_ 

### **4.6 Aclaraciones y definiciones** 

1. Los atributos <token> y <sign> tienen longitud variable según la respuesta del WSAA. 

2. El formato para el tipo fecha ( _date_ ) es aaaa-MM-dd sin huso horario. 

3. El formato para el tipo _datetime_ es aaaa-MM-ddThh:MM:ss. Ejemplo: 2016-11-17T11:32:23 

```
86
```

4. El método de redondeo utilizado es _<u>Round Half Even</u>_ a dos decimales: Redondea al “vecino más cercano” y en caso de ser equidistantes a ambos vecinos redondea al vecino par. 

### **4.7 Abreviaturas** 

**CAE:** Código de Autorización Electrónico. **WS** : Web Services. **WSDL** : Web Services Description Language. **WSAA** : Web Service de Autenticación yAutorización. 

### **4.8 Histórico de Modificaciones** 

```
87
```

