---
source_pdf: tabaco__manual-wsltv-1.4.pdf
pages: 72
---

> **Fuente original:** [tabaco__manual-wsltv-1.4.pdf](../../assets/pdf/tabaco__manual-wsltv-1.4.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/tabaco__manual-wsltv-1.4.pdf-0001-00.png)



![](images/tabaco__manual-wsltv-1.4.pdf-0001-01.png)


# **Liquidación de Tabaco Verde** 

## **Web Service LtvService** 

**Manual para el Desarrollador** 

**Versión 1.4** 

**11/01/2019** 

##### **Índice** 

|1 Introducción.......................................................................................................................4|
|---|
|1.1 Objetivo.......................................................................................................................4|
|1.2 Alcance.......................................................................................................................4|
|1.3 Tratamiento de puntos de venta, tipo y númerodecomprobante................................4|
|1.4 Manejo detransaccionesfallidas..................................................................................5|
|2 WebService........................................................................................................................6|
|2.1 Sitio de consulta y canalde atención..........................................................................6|
|2.2 URLs...........................................................................................................................6|
|2.3 Autenticación..............................................................................................................6|
|2.4 TratamientodeErrores.................................................................................................7|
|2.5 Archivos PDF como parte delarespuesta...................................................................8|
|2.6 Métodos......................................................................................................................9|
|2<br>.6.1 Verificacióndelservicio.........................................................................................9|
|2.6.1.1 Solicitud........................................................................................................9|
|2.6.1.2 Respuesta....................................................................................................9|
|2.6.1.3 Ejemplos.....................................................................................................10|
|2<br>.6.2 Consultadeprovincias........................................................................................10|
|2.6.2.1 Solicitud......................................................................................................10|
|2.6.2.2 Respuesta..................................................................................................11|
|2.6.2.3 Ejemplos.....................................................................................................11|
|2<br>.6.3 Generación de unaliquidaciónelectrónica..........................................................13<br>|
|2.6.3.1 Solicitud......................................................................................................13|
|2.6.3.2 Respuesta..................................................................................................15|
|2.6.3.3 Ejemplos.....................................................................................................18|
|2<br>.6.4 Ajustedeliquidación............................................................................................21|
|2.6.4.1 Solicitud......................................................................................................21|
|2.6.4.2 Respuesta..................................................................................................22|
|2.6.4.3 Ejemplos.....................................................................................................22|
|2<br>.6.5 Consulta de puntosdeventas.............................................................................25<br>|
|2.6.5.1 Solicitud......................................................................................................25|
|2.6.5.2 Respuesta..................................................................................................25|
|2.6.5.3 Ejemplos.....................................................................................................26|
|2<br>.6.6 Consulta del último número de comprobante por tipo de comprobante y<br>|
|puntodeventa..............................................................................................................27|
|2.6.6.1 Solicitud......................................................................................................27|
|2.6.6.2 Respuesta..................................................................................................27|
|2.6.6.3 Ejemplos.....................................................................................................28|
|2.6.7 Consultar depósitosdeacopio............................................................................28|
|2.6.7.1 Solicitud......................................................................................................28|
|2.6.7.2 Respuesta..................................................................................................29|
|2.6.7.3 Ejemplos.....................................................................................................29|
|2.6.8 Consultar condicionesdeventa..........................................................................30|
|2<br>.6.8.1 Solicitud......................................................................................................30|
|2<br>.6.8.2 Respuesta..................................................................................................31|



2 

|2.6.8.3 Ejemplos.....................................................................................................31|
|---|
|2.6.9 Consulta de variedades y clasesdetabaco........................................................32|
|2.6.9.1 Solicitud......................................................................................................32|
|2.6.9.2 Respuesta..................................................................................................32|
|2.6.9.3 Ejemplos.....................................................................................................33<br><br>|
|2<br>.6.10 Consulta deretencionestabacaleras................................................................34<br>|
|2.6.10.1 Solicitud....................................................................................................34<br>|
|2.6.10.2 Respuesta................................................................................................35<br>|
|2.6.10.3 Ejemplos...................................................................................................35|
|2<br>.6.11 Consulta detributos..........................................................................................36|
|2.6.11.1 Solicitud....................................................................................................36|
|2.6.11.2 Respuesta................................................................................................36|
|2.6.11.3 Ejemplos...................................................................................................37|
|2<br>.6.12 Consulta de liquidación por númerodeCAE.....................................................38<br>|
|2.6.12.1 Solicitud....................................................................................................38<br>|
|2.6.12.2 Respuesta................................................................................................39<br>|
|2.6.12.3 Ejemplos...................................................................................................39|
|2<br>.6.13 Consulta de liquidación por númerodecomprobante.......................................41|
|2.6.13.1 Solicitud....................................................................................................41|
|2.6.13.2 Respuesta................................................................................................41|
|2.6.13.3 Ejemplos...................................................................................................41|
|2<br>.6.14 Consulta de totales de clases por comprobante pararealizarajuste................43|
|2.6.14.1 Solicitud....................................................................................................44|
|2.6.14.2 Respuesta................................................................................................44|
|2.6.14.3 Ejemplos...................................................................................................45|
|2<br>.6.15 Generación deajustefísico...............................................................................46|
|2.6.15.1 Solicitud....................................................................................................46|
|2.6.15.2 Respuesta................................................................................................46|
|2.6.15.3 Ejemplos...................................................................................................46|
|3<br>Definiciones deTiposdeDatos..........................................................................................49<br>|
|3<br>.1 TiposdeDatosSimples...............................................................................................49|
|3<br>.2 TiposdeDatosComplejos...........................................................................................51|
|4<br>Anexos.............................................................................................................................64|
|4.1 Validaciones / erroresdeNegocio..............................................................................64|
|4.2 Aclaracionesydefiniciones.........................................................................................70|
|4.3 Definiciones yAbreviaturas.......................................................................................70|
|4.4 Histórico deModificaciones.......................................................................................70|
|4.4.1Versión1.1(29/01/2016)......................................................................................70|
|4.4.2Versión1.2(18/04/2016)......................................................................................71|
|4.4.3Versión1.308/11/2016.........................................................................................71|
|Índice de Tablas|
|Tabla 1: URLs de Testing y Producción del Web Service.....................................................6|
|Tabla 2: Tipos de Datos Simples.........................................................................................49<br>|
|Tabla 3: Tipos de Datos Complejos.....................................................................................62|
|Tabla 4: Código y descripción de errores / validaciones.....................................................68|



3 

### **1 Introducción** 

#### **1.1 Objetivo** 

El objeto del presente documento es brindar la información necesaria para desarrollar un cliente del WS (Web Services – Servicios Web) Liquidación de Tabaco Verde. 

#### **1.2 Alcance** 

Comprende desde la definición del WSDL hasta las validaciones de negocio que realizará cada servicio. 

En resumen, se pueden llevar a cabo las siguientes operaciones: 

- Generación de una liquidación de tabaco comprado a productores y obtención del CAE (Código de Autorización Electrónico). 

- Ajustar una o varias liquidaciones hechas con anterioridad. 

- Consultas: 

   - Liquidaciones por CAE y número de comprobante. 

   - Último número de comprobante por punto de venta. 

   - Listado de provincias. 

   - Listado de variedades y clases de tabaco. 

   - Listado de puntos de venta. 

   - Listado de condiciones de venta. 

   - Listado de depósitos de acopio. 

   - Listado de retenciones tabacaleras y tributos. 

   - Consulta de totales liquidados para un conjunto de CAEs. 

#### **1.3 Tratamiento de puntos de venta, tipo y número de comprobante** 

El Punto de Venta <puntoVenta>, tipo de comprobante <tipoComprobante> y número de comprobante <nroComprobante> identifica de forma única a una solicitud de CAE autorizada. 

El punto de venta permite que cada cliente del webservice, identifique los puestos por los que emitirá solicitudes de autorización. Estos pueden ser o no correlativos. 

4 

El número de comprobante es un número secuencial ascendente, que se incrementa en una unidad para el mismo CUIT, punto de venta y tipo de comprobante. 

Tanto el punto de venta como el número de comprobante deben ser informados y administrados por el cliente del webservices. Asimismo se recomienda llevar registro del punto de venta, tipo y número de comprobante utilizado en cada requerimiento. 

Cuando se envía la primera liquidación a autorizar para un punto de venta, por ej. el punto de venta número 2, y un tipo de comprobante por ej. el tipo de comprobante número 34, el número de comprobante deberá ser igual a 1. Si el requerimiento resulta autorizado, es decir que se otorga CAE, cuando se envíe el próximo requerimiento se deberá enviar el valor 2 para número de comprobante y así sucesivamente... 3, 4, 5, 6, etc, siempre que se mantenga el mismo punto de venta y tipo de comprobante. 

En el caso que se requiera enviar una primera solicitud desde el mismo punto de venta número 2 pero con un tipo de comprobante, por ej. el número 35, el número de comprobante deberá ser igual a 1. 

En el caso que se envíe la solicitud con número de comprobante 2 y esta fuese rechazada, el número de comprobante a utilizar para el mismo punto de venta y tipo de comprobante en la próxima solicitud de autorización deberá ser el mismo (es decir el número 2) dado que la primer solicitud no fue autorizada, y en consecuencia no fue utilizado el número de comprobante propuesto. 

Además, para recuperar el último número de comprobante utilizado para una liquidación o ajuste según el punto de venta y tipo de comprobante, se puede utilizar el método consultarUltimoComprobanteXPuntoVenta. El próximo número de comprobante a utilizar debe ser el valor retornado por el método + 1. 

En todos los casos, si se informa una combinación incorrecta de los campos <puntoVenta>, <tipoComprobante> y <nroComprobante>, el servicio responderá con un mensaje de error.. 

#### **1.4 Manejo de transacciones fallidas** 

Si no se obtiene respuesta luego de la invocación de un método, puede haber ocurrido un error de comunicación (corte de conexión, timeout, etc.) De ser así puede ocurrir que la solicitud no llegue a los servidores de ARCA o que llegue y se emita una respuesta pero la misma no llegue al cliente. 

Si se invoca el método de generación de liquidación y no se obtiene respuesta, se 

5 

deberá consultar cual fue la última liquidación informada y aprobada. La última liquidación se determina por medio del último número de comprobante registrado en las bases para un determinado punto de venta y tipo de comprobante. 

### **2 Web Service** 

#### **2.1 Sitio de consulta y canal de atención** 

Para consultas acerca de la arquitctura de Web Services, autenticación y autorización dirigirse a <u>http://www.arca.gob.ar/ws/.</u> 

Las consultas sobre aspectos técnicos del WS deberán ser remitidas a la cuenta <u>sri@arca.gob.ar.</u> Para su mejor tratamiento, se solicita detallar en el asunto la denominación del WS y ambiente de que se trate (Producción y Homologación), como así también adjuntar _request_ y _response_ . 

#### **2.2 URLs** 

|**Descripción**|**URL**|
|---|---|
|Conexión al servicio en ambiente<br>de _Testing_|https://fwshomo.arca.gov.ar/wsltv/LtvService|
|Visualización WSDL en _Testing_|https://fwshomo.arca.gov.ar/wsltv/LtvService?wsdl|
|Conexión al servicio en ambiente<br>de Producción|https://serviciosjava.arca.gov.ar/wsltv/LtvService|
|Visualización WSDL en<br>Producción|https://serviciosjava.arca.gov.ar/wsltv/LtvService?<br>wsdl|



_Tabla 1: URLs de Testing y Producción del Web Service_ 

#### **2.3 Autenticación** 

Para la utilización de los métodos<sup>1</sup> del WS se debe enviar, en cada solicitud, la información obtenida del WSAA (Web Service de Autenticación y Autorización), mediante el siguiente esquema: 

> <soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > 

> <soapenv:Header/> 

> <soapenv:Body> ... 

> 1A exepción del método _dummy_ que se describe en secciones posteriores. 

6 

<auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> ... </soapenv:Body> </soapenv:Envelope> 

El campo <auth> es del tipo complejo Auth. 

#### **2.4 Tratamiento de Errores** 

Los errores son informados en la respuesta o _response_ cuando se detectan fallas de distinta índole; sean producidos por el cliente en el armado de la solicitud o bien errores del lado del servidor en el procesamiento de los datos. 

Los mismos (a exepción de los errores excluyentes) se definen en el _response_ con una estructura de tipo <código> y <descripción>: 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:TipoResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> ... <errores> <error> <codigo>código error 1</codigo> <descripcion>descripción error 1</descripcion> </error> <error> <codigo>código error 2</codigo> <descripcion>descripción error 2</descripcion> </error> ... <error> <codigo>código error n</codigo> <descripcion>descripción error n</descripcion> </error> </errores> ... </respuesta> </ns2:TipoResp> </S:Body> </S:Envelope> 

Se pueden distinguir los siguientes tipos de errores: 

- de **Formato** : Son aquellos en el armado de la solicitiud o _request_ ; esquema incompleto, error de tipo de dato (por ej. enviar una cadena de caracteres en un campo numérico) y orden incorrecto en los elementos de la solicitud. Algunos ejemplos de estos errores son: 

7 

|**Código**|**Descripción**|
|---|---|
|cvc-type.3.1.3|The value 'xxxxx' of element 'periodo' is not<br>valid.|
|cvc-complex-type.2.4.a|Invalid content was found starting with<br>element 'puntoVenta'. One of '{periodo}' is<br>expected.|



- **Internos** : Originados por problemas de infraestructura en el lado del servidor. Los posibles errores de este tipo son: 

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**500**|Error general de aplicación.|Rechazada|
|**550**|Error al generar el archivo pdf.|Aceptada|
|**700**|Error de sincronismo.|Rechazada|
|**800**|Servicio no disponible.|Rechazada|



- de **Negocio** : Originados por validaciones lógicas del negocio. Consulte el Anexo <u>Validaciones de Negocio</u> para las definiciones de estos errores. 

- **Excepcionales** : Los errores excepcionales poseen una estructura de diferente siendo englobados en la etiqueta <S:Fault>: 

> <S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <S:Fault xmlns:ns4= _"http://www.w3.org/2003/05/soap-envelope"_ > <faultcode>S:Client</faultcode> 

<faultstring>Couldn't create SOAP message due to exception: XML reader error: com.ctc.wstx.exc.WstxEOFException: Unexpected EOF; was expecting a close tag for element &lt;soapenv:Envelope> at [row,col {unknown-source}]: [2,3]</faultstring> </S:Fault> </S:Body> </S:Envelope> 

Algunos errores son excluyentes, es decir, invalidan la solicitud y se produce un rechazo de la operación que se intenta realizar. Otros errores son admitidos y no cancelan la operación. 

#### **2.5 Archivos PDF como parte de la respuesta** 

Algunos métodos retornan el detalle de la liquidación en formato pdf, el mismo 

8 

archivo que se imprime por la aplicación web. La Información se retorna en una etiqueta <pdf> con datos binarios<sup>2</sup> . 

LtvPortType port = **new** LtvServiceLocator().getLtvEndPoint(); ConsultarLiquidacionXCAERequest req = **new** ConsultarLiquidacionXCAERequest(); req.setAuth(new Auth(“”, “”, 123456789101)); ConsultarLiquidacionPorCAESolicitud sol = **new** ConsultarLiquidacionPorCAESolicitud(); sol.setCae(111111111111l); sol.setPdf( **true** ); req.setSolicitud(sol); LiquidacionDetalleRespuesta resp = port.consultarLiquidacionPorCAE( req).getRespuesta(); **byte** [] pdf = liq.getPdf(); FileOutputStream out = **new** FileOutputStream("/dir/ltvLiquidacion.pdf"); out.write(pdf); out.close(); 

Los errores, por motivos de infraestructura, producidos en la generación de archivos pdf son informados mediante el error 550. Al menos que se indique lo contrario, estos errores no afectan la aceptación de la operación realizada. Como consecuencia, se generará la respuesta esperada pero sin el campo <pdf></pdf> y además, en el campo <errores></errores> se informará el citado error. 

#### **2.6 Métodos** 

##### **2.6.1 Verificación del servicio** 

**Nombre método:** dummy 

**Descripción:** El método _dummy_ verifica el estado y la disponibilidad de los elementos principales del servicio (aplicación, autenticación y base de datos). 

###### **2.6.1.1 Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <soapenv:Header/> <soapenv:Body/> </soapenv:Envelope> 

###### **2.6.1.2 Respuesta** 

###### **Esquema** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> 

<ns2:dummyResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > 

2 El campo <pdf> contiene información en formato binario base 64: Caracteres de A hasta Z (minúscula y mayúscula, los signos (“+”), (“/”), (“=”) y espacios en blanco). En Java este tipo de datos se representa por un arreglo de bytes, byte[]. 

9 

<respuesta> <appserver>?</appserver> <authserver>?</authserver> <dbserver>?</dbserver> </respuesta> </ns2:dummyResp> </S:Body> </S:Envelope> 

Donde <DummyResp> es del tipo DummyResponse y contiene la etiqueta <respuesta> del tipo DummyRespuesta. 

###### **2.6.1.3 Ejemplos** 

###### **Solicitud 1** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <soapenv:Header/> <soapenv:Body/> </soapenv:Envelope> 

###### **Respuesta 1** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:DummyResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <appserver>OK</appserver> <authserver>OK</authserver> <dbserver>OK</dbserver> </respuesta> </ns2:DummyResp> </S:Body> </S:Envelope> 

##### **2.6.2 Consulta de provincias** 

**Nombre método** : consultarProvincias 

**Descripción:** Retorna un listado con el código y descripción de todas las provincias. 

###### **2.6.2.1 Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > 

<soapenv:Header/> <soapenv:Body> <wsl:ConsultarProvinciasReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarProvinciasReq> 

10 

</soapenv:Body> </soapenv:Envelope> 

Donde <ConsultarProvinciasReq> es del tipo ConsultarProvinciasRequest que engloba un único elemento <auth> del tipo Auth. 

###### **2.6.2.2 Respuesta** 

###### **Esquema** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarProvinciasResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <!--Zero or more repetitions:--> <provincia> <codigo>?</codigo> <descripcion>?</descripcion> </provincia> </respuesta> </ns2:ConsultarProvinciasResp> </S:Body> </S:Envelope> 

Donde <ConsultarProvinciasResp> es del tipo ConsultarProvinciasResponse y contiene la etiqueta <respuesta> del tipo ConsultarProvinciasRespuesta. 

###### **2.6.2.3 Ejemplos** 

###### **Solicitud 1** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header/> <soapenv:Body> <wsl:ConsultarProvinciasReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarProvinciasReq> </soapenv:Body> </soapenv:Envelope> 

###### **Respuesta 1** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarProvinciasResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <provincia> <codigo>1</codigo> <descripcion>BUENOS AIRES</descripcion> </provincia> 

11 

<provincia> <codigo>0</codigo> <descripcion>CAP.FEDERAL</descripcion> </provincia> <provincia> <codigo>2</codigo> <descripcion>CATAMARCA</descripcion> </provincia> <provincia> <codigo>16</codigo> <descripcion>CHACO</descripcion> </provincia> <provincia> <codigo>17</codigo> <descripcion>CHUBUT</descripcion> </provincia> <provincia> <codigo>3</codigo> <descripcion>CORDOBA</descripcion> </provincia> <provincia> <codigo>4</codigo> <descripcion>CORRIENTES</descripcion> </provincia> <provincia> <codigo>5</codigo> <descripcion>ENTRE RIOS</descripcion> </provincia> <provincia> <codigo>18</codigo> <descripcion>FORMOSA</descripcion> </provincia> <provincia> <codigo>6</codigo> <descripcion>JUJUY</descripcion> </provincia> <provincia> <codigo>21</codigo> <descripcion>LA PAMPA</descripcion> </provincia> <provincia> <codigo>8</codigo> <descripcion>LA RIOJA</descripcion> </provincia> <provincia> <codigo>7</codigo> <descripcion>MENDOZA</descripcion> </provincia> <provincia> <codigo>19</codigo> <descripcion>MISIONES</descripcion> </provincia> <provincia> <codigo>20</codigo> <descripcion>NEUQUEN</descripcion> </provincia> <provincia> 

12 

<codigo>22</codigo> <descripcion>RIO NEGRO</descripcion> </provincia> <provincia> <codigo>9</codigo> <descripcion>SALTA</descripcion> </provincia> <provincia> <codigo>10</codigo> <descripcion>SAN JUAN</descripcion> </provincia> <provincia> <codigo>11</codigo> <descripcion>SAN LUIS</descripcion> </provincia> <provincia> <codigo>23</codigo> <descripcion>SANTA CRUZ</descripcion> </provincia> <provincia> <codigo>12</codigo> <descripcion>SANTA FE</descripcion> </provincia> <provincia> <codigo>13</codigo> <descripcion>SGO.DEL ESTERO</descripcion> </provincia> <provincia> <codigo>24</codigo> <descripcion>TIER.DEL FUEGO</descripcion> </provincia> <provincia> <codigo>14</codigo> <descripcion>TUCUMAN</descripcion> </provincia> </respuesta> </ns2:ConsultarProvinciasResp> </S:Body> 

</S:Envelope> 

##### **2.6.3 Generación de una liquidación electrónica** 

**Nombre método** : generarLiquidacion 

**Descripción:** Método para la generación de una liquidación electrónica y obtención del número de CAE. 

###### **2.6.3.1 Solicitud** 

El método recibe un único elemento <GenerarLiquidacionReq> del tipo GenerarLiquidacionRequest que engloba dos elementos: 

- <auth>: Del tipo complejo Auth que contiene datos de autenticación y autorización del tipo complejo 

- <solicitud>: Del tipo complejo GenerarLiquidacionSolicitud y contiene datos 

13 

propios requeridos para la generación de la liquidación. 

El esquema <auth> <solicitud> es similar para todos los métodos del WS, variando el tipo de la etiqueta <solicitud> según el método. 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header /> <soapenv:Body> <wsl:GenerarLiquidacionReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> <solicitud> <liquidacion> <tipoComprobante>?</tipoComprobante> <nroComprobante>?</nroComprobante> <puntoVenta>?</puntoVenta> <!--Optional: --> <iibbEmisor>?</iibbEmisor> <codDepositoAcopio>?</codDepositoAcopio> <fechaLiquidacion>?</fechaLiquidacion> <tipoCompra>?</tipoCompra> <!--1 or more repetitions: --> <condicionVenta> <codigo>?</codigo> <!--Optional: --> <descripcion>?</descripcion> </condicionVenta> <variedadTabaco>?</variedadTabaco> <codProvinciaOrigenTabaco> ? </codProvinciaOrigenTabaco> <!--Optional: --> <puerta>?</puerta> <!--Optional: --> <nroTarjeta>?</nroTarjeta> <!--Optional: --> <horas>?</horas> <!--Optional: --> <control>?</control> <!--Optional: --> <nroInterno>?</nroInterno> <fechaInicioActividad>?</fechaInicioActividad> </liquidacion> <receptor> <cuit>?</cuit> <!--Optional: --> <iibb>?</iibb> <!--Optional: --> <nroSocio>?</nroSocio> <!--Optional: --> <nroFET>?</nroFET> 

14 

</receptor> <!--1 or more repetitions: --> <romaneo> <nroRomaneo>?</nroRomaneo> <fechaRomaneo>?</fechaRomaneo> <!--1 or more repetitions: --> <fardo> <codTrazabilidad>?</codTrazabilidad> <claseTabaco>?</claseTabaco> <peso>?</peso> </fardo> </romaneo> <!--1 or more repetitions: --> <precioClase> <claseTabaco>?</claseTabaco> <precio>?</precio> </precioClase> <!--Zero or more repetitions: --> <retencion> <codRetencion>?</codRetencion> <!--Optional: --> <descripcion>?</descripcion> <importe>?</importe> </retencion> <!--Zero or more repetitions: --> <tributo> <codigoTributo>?</codigoTributo> <!--Optional: --> <descripcion>?</descripcion> <baseImponible>?</baseImponible> <alicuota>?</alicuota> <importe>?</importe> </tributo> <!--Optional: --> <flete> <descripcion>?</descripcion> <importe>?</importe> </flete> <!--Optional: --> <bonificacion> <porcentaje>?</porcentaje> <importe>?</importe> </bonificacion> </solicitud> </wsl:GenerarLiquidacionReq> </soapenv:Body> </soapenv:Envelope> 

###### **2.6.3.2 Respuesta** 

###### **Esquema** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:GenerarLiquidacionResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> 

15 

<liquidacion> <cabecera> <tipoComprobante>?</tipoComprobante> <fechaLiquidacion>?</fechaLiquidacion> <fechaVencimiento>?</fechaVencimiento> <puntoVenta>?</puntoVenta> <domicilioPuntoVenta>?</domicilioPuntoVenta> <codDepositoAcopio>?</codDepositoAcopio> <domicilioDepositoAcopio >?</domicilioDepositoAcopio> <nroComprobante>?</nroComprobante> <cae>?</cae> <tipoAjuste>?</tipoAjuste> </cabecera> <emisor> <cuit>?</cuit> <razonSocial>?</razonSocial> <situacionIVA>?</situacionIVA> <domicilio>?</domicilio> <nombreLocalidad>?</nombreLocalidad> <codProvincia>?</codProvincia> <iibb>?</iibb> <fechaInicioActividad>?</fechaInicioActividad> </emisor> <receptor> <cuit>?</cuit> <razonSocial>?</razonSocial> <situacionIVA>?</situacionIVA> <domicilio>?</domicilio> <nombreLocalidad>?</nombreLocalidad> <codProvincia>?</codProvincia> <iibb>?</iibb> <nroSocio>?</nroSocio> <nroFET>?</nroFET> </receptor> <datosOperacion> <tipoCompra>?</tipoCompra> <variedadTabaco>?</variedadTabaco> <puerta>?</puerta> <nroTarjeta>?</nroTarjeta> <horas>?</horas> <control>?</control> <nroInterno>?</nroInterno> <codProvinciaOrigenTabaco>?</codProvinciaOrigenTabaco> <!--0 or more repetitions:--> <condicionVenta> <codigo>?</codigo> <descripcion>?</descripcion> </condicionVenta> </datosOperacion> <detalleOperacion> <romaneo> <!--0 or more repetitions: (en caso de liquidacion)--> <nroRomaneo>?</nroRomaneo> <fechaRomaneo>?</fechaRomaneo> <!--0 or more repetitions:--> <detalleClase> <codClase>?</codClase> 

16 

<cantidadFardos>?</cantidadFardos> <pesoFardosKg>?</pesoFardosKg> <precioXKgFardo>?</precioXKgFardo> <importe>?</importe> </detalleClase> </romaneo> <!--0 or more repetitions: (en caso de ser un ajuste)--> <claseAjuste> <detalleClase> <codClase>?</codClase> <cantidadFardos>?</cantidadFardos> <pesoFardosKg>?</pesoFardosKg> <precioXKgFardo>?</precioXKgFardo> <importe>?</importe> </detalleClase> <claseAjuste> <cantidadTotalFardos>?</cantidadTotalFardos> <pesoTotalFardosKg>?</pesoTotalFardosKg> </detalleOperacion> <!--Zero or more repetitions:--> <retencion> <codigo>?</codigo> <descripcion>?</descripcion> <importe>?</importe> <fechaInicioActividad>?</fechaInicioActividad> </retencion> <!--Zero or more repetitions:--> <tributo> <codigo>?</codigo> <descripcion>?</descripcion> <baseImponible>?</baseImponible> <alicuota>?</alicuota> <importe>?</importe> </tributo> <totalesOperacion> <importeNeto>?</importeNeto> <alicuotaIVA>?</alicuotaIVA> <importeIVA>?</importeIVA> <subtotal>?</subtotal> <totalRetenciones>?</totalRetenciones> <totalTributos>?</totalTributos> <total>?</total> </totalesOperacion> <!--Zero or more repetitions:--> <caeAjustado>?</caeAjustado> <pdf>?</pdf> </liquidacion> </respuesta> </ns2:GenerarLiquidacionResp> </S:Body> </S:Envelope> 

Donde <GenerarLiquidacionResp> es del tipo GenerarLiquidacionResponse y contiene la etiqueta <respuesta> del tipo LiquidacionDetalleRespuesta. 

17 

###### **2.6.3.3 Ejemplos** 

###### **Solicitud 1** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > 

<soapenv:Header/> <soapenv:Body> <wsl:GenerarLiquidacionReq> <auth> <token>?</token> <sign>?</sign> <cuit>30000000007</cuit> </auth> <solicitud> <liquidacion> <tipoComprobante>150</tipoComprobante> <nroComprobante>31</nroComprobante> <puntoVenta>2002</puntoVenta> <codDepositoAcopio>207</codDepositoAcopio> <fechaLiquidacion>2016-01-01</fechaLiquidacion> <tipoCompra>CPS</tipoCompra> <!--1 or more repetitions:--> <condicionVenta> <codigo>1</codigo> <!--descripcion>otra</descripcion--> </condicionVenta> <variedadTabaco>BR</variedadTabaco> <codProvinciaOrigenTabaco>1</codProvinciaOrigenTabaco> <!--Optional:--> <puerta>22</puerta> <!--Optional:--> <nroTarjeta>6569866</nroTarjeta> <!--Optional:--> <horas>12</horas> <!--Optional:--> <control>FFAA</control> <!--Optional:--> <nroInterno>77888</nroInterno> <fechaInicioActividad>2010-01-01</fechaInicioActividad> <!--1 or more repetitions:--> <condicionVenta> <codigo>0</codigo> <fechaInicioActividad>?</fechaInicioActividad> </condicionVenta> </liquidacion> <receptor> <cuit>20111111112</cuit> <iibb>123456</iibb> <!--Optional:--> <nroSocio>11223</nroSocio> <!--Optional:--> <nroFET>22</nroFET> </receptor> <!--1 or more repetitions:--> <romaneo> <nroRomaneo>321</nroRomaneo> <fechaRomaneo>2015-12-10</fechaRomaneo> 

18 

<!--1 or more repetitions:--> <fardo> <codTrazabilidad>355</codTrazabilidad> <claseTabaco>4</claseTabaco> <peso>900</peso> </fardo> </romaneo> <!--1 or more repetitions:--> <precioClase> <claseTabaco>4</claseTabaco> <precio>190</precio> </precioClase> <!--Zero or more repetitions:--> <retencion> <codRetencion>12</codRetencion> <importe>12</importe> </retencion> <retencion> <codRetencion>14</codRetencion> <importe>12</importe> </retencion> <!--Zero or more repetitions:--> <tributo> <codigoTributo>2</codigoTributo> <!--Optional:--> <descripcion>Ganancias</descripcion> <baseImponible>15000</baseImponible> <alicuota>8</alicuota> <importe>1200.54</importe> </tributo> </solicitud> </wsl:GenerarLiquidacionReq> </soapenv:Body> </soapenv:Envelope> 

###### **Respuesta 1:** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:GenerarLiquidacionResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <liquidacion> <cabecera> <tipoComprobante>150</tipoComprobante> <fechaLiquidacion>2016-01-01</fechaLiquidacion> <fechaVencimiento>2016-01-15</fechaVencimiento> <puntoVenta>2002</puntoVenta> <domicilioPuntoVenta>pto vta al 3500</domicilioPuntoVenta> <codDepositoAcopio>1</codDepositoAcopio> <domicilioDepositoAcopio >av dep acopio 2233</domicilioDepositoAcopio> <nroComprobante>31</nroComprobante> <cae>85523002502850</cae> <condicionVenta> <codigo>0</codigo> </condicionVenta> 

19 

</cabecera> <emisor> <cuit>30000000007</cuit> <razonSocial>JOCKER</razonSocial> <situacionIVA>IVA Responsable Inscripto</situacionIVA> <domicilio>Peru 100</domicilio> <nombreLocalidad>Nombre Loc</nombreLocalidad> <codProvincia>1236</codProvincia> <fechaInicioActividad>2010-01-01</fechaInicioActividad> </emisor> <receptor> <cuit>20111111112</cuit> <razonSocial>CUIT PF de Prueba genérica</razonSocial> <situacionIVA>IVA Responsable Inscripto</situacionIVA> <domicilio>Calle 1</domicilio> <nombreLocalidad>Nombre Loc</nombreLocalidad> <codProvincia>1236</codProvincia> <iibb>123456</iibb> <nroSocio>11223</nroSocio> <nroFET>22</nroFET> </receptor> <datosOperacion> <tipoCompra>CPS</tipoCompra> <variedadTabaco>BR</variedadTabaco> <puerta>22</puerta> <nroTarjeta>6569866</nroTarjeta> <horas>12</horas> <control>FFAA</control> <nroInterno>77888</nroInterno> <codProvinciaOrigenTabaco>1</codProvinciaOrigenTabaco> <condicionVenta> <codigo>1</codigo> </condicionVenta> </datosOperacion> <detalleOperacion> <romaneo> <nroRomaneo>321</nroRomaneo> <fechaRomaneo>2015-12-10</fechaRomaneo> <detalleClase> <codClase>4</codClase> <cantidadFardos>1</cantidadFardos> <pesoFardosKg>900</pesoFardosKg> <precioXKgFardo>190.0</precioXKgFardo> <importe>171000.0</importe> </detalleClase> </romaneo> <cantidadTotalFardos>1</cantidadTotalFardos> <pesoTotalFardosKg>900</pesoTotalFardosKg> </detalleOperacion> <retencion> <codigo>14</codigo> <importe>12.0</importe> </retencion> <retencion> <codigo>12</codigo> <importe>12.0</importe> </retencion> 

20 

<tributo> <codigo>2</codigo> <descripcion>Ganancias</descripcion> <baseImponible>15000</baseImponible> <alicuota>8</alicuota> <importe>1200.54</importe> </tributo> <totalesOperacion> <importeNeto>171000.0</importeNeto> <alicuotaIVA>21.0</alicuotaIVA> <importeIVA>35910.0</importeIVA> <subtotal>206910.0</subtotal> <totalRetenciones>24.0</totalRetenciones> <totalTributos>1200.54</totalTributos> <total>205685.46</total> </totalesOperacion> <pdf>******</pdf> </liquidacion> </respuesta> </ns2:GenerarLiquidacionResp> </S:Body> </S:Envelope> 

##### **2.6.4 Ajuste de liquidación** 

**Nombre método** : ajustarLiquidacion 

**Descripción** : Método para ajustar una liquidación existente. 

###### **2.6.4.1 Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header /> <soapenv:Body> <wsl:AjustarLiquidacionReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> <solicitud> <liquidacionAjuste> <tipoComprobante>?</tipoComprobante> <nroComprobante>?</nroComprobante> <fechaAjusteLiquidacion> ? </fechaAjusteLiquidacion> <puntoVenta>?</puntoVenta> <!--Optional: --> <iibbEmisor>?</iibbEmisor> <codDepositoAcopio>?</codDepositoAcopio> <tipoAjuste>?</tipoAjuste> <!--1 or more repetitions: --> <comprobanteAAjustar> <tipoComprobante>?</tipoComprobante> 

21 

<puntoVenta>?</puntoVenta> <nroComprobante>?</nroComprobante> </comprobanteAAjustar> <cuitReceptor>?</cuitReceptor> <!--Optional: --> <iibbReceptor>?</iibbReceptor> <fechaInicioActividad>?</fechaInicioActividad> </liquidacionAjuste> <!--1 or more repetitions: --> <precioClase> <claseTabaco>?</claseTabaco> 

<totalKilos>?</totalKilos> 

<totalFardos>?</totalFardos> <precio>?</precio> </precioClase> <!--Zero or more repetitions: --> <retencion> <codRetencion>?</codRetencion> <!--Optional: --> <descripcion>?</descripcion> <importe>?</importe> </retencion> <!--Zero or more repetitions: --> <tributo> <codigoTributo>?</codigoTributo> <!--Optional: --> <descripcion>?</descripcion> <baseImponible>?</baseImponible> <alicuota>?</alicuota> <importe>?</importe> </tributo> </solicitud> 

</wsl:AjustarLiquidacionReq> </soapenv:Body> </soapenv:Envelope> 

Donde <AjustarLiquidacionReq> es del tipo AjustarLiquidacionRequest que engloba los elementos <auth> y <solicitud> de los tipos Auth y AjustarLiquidacionSolicitud respectivamente. 

###### **2.6.4.2 Respuesta** 

El mensaje retorna el elemento <AjustarLiquidacionResp> del tipo AjustarLiquidacionResponse que contiene la etiqueta <respuesta> del tipo LiquidacionDetalleRespuesta identica a la etiqueta <respuesta> del método generarLiquidacion. 

###### **2.6.4.3 Ejemplos** 

###### **Solicitud 1:** 

> <?xml version= _"1.0"_ encoding= _"UTF-8"_ ?> 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > 

22 

<soapenv:Header/> <soapenv:Body> <wsl:AjustarLiquidacionReq> <auth> <token>1</token> <sign>2</sign> <cuit>11111111111</cuit> </auth> <solicitud> <liquidacionAjuste> <tipoComprobante>151</tipoComprobante> <nroComprobante>13</nroComprobante> <fechaAjusteLiquidacion>2015-12-31</fechaAjusteLiquidacion> <puntoVenta>2958</puntoVenta> <codDepositoAcopio>201</codDepositoAcopio> <tipoAjuste>C</tipoAjuste> <!--1 or more repetitions:--> <comprobanteAAjustar> <tipoComprobante>151</tipoComprobante> <puntoVenta>4521</puntoVenta> <nroComprobante>12345678</nroComprobante> </comprobanteAAjustar> <cuitReceptor>22222222222</cuitReceptor> <!--Optional:--> <iibbReceptor>2</iibbReceptor> <fechaInicioActividad>2010-01-01</fechaInicioActividad> </liquidacionAjuste> <!--1 or more repetitions:--> <precioClase> <claseTabaco>111</claseTabaco> <totalKilos>41</totalKilos> <totalFardos>1</totalFardos> <precio>25</precio> </precioClase> <!--Zero or more repetitions:--> <retencion> <codRetencion>11</codRetencion>LiquidacionDetalleRespuesta <importe>20</importe> </retencion> <!--Zero or more repetitions:--> <tributo> <codigoTributo>99</codigoTributo> <!--Optional:--> <descripcion>descripción otros tributos</descripcion> <baseImponible>2</baseImponible> <alicuota>2</alicuota> <importe>10</importe> </tributo> </solicitud> </wsl:AjustarLiquidacionReq> </soapenv:Body> </soapenv:Envelope> 

###### **Respuesta 1:** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> 

23 

<ns2:AjustarLiquidacionResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <liquidacion> <cabecera> <tipoComprobante>151</tipoComprobante> <fechaLiquidacion>2015-12-31</fechaLiquidacion> <fechaVencimiento>2016-01-15</fechaVencimiento> <puntoVenta>2958</puntoVenta> <domicilioPuntoVenta>pto vta al 3500</domicilioPuntoVenta> <codDepositoAcopio>1</codDepositoAcopio> <domicilioDepositoAcopio >av dep acopio 2233</domicilioDepositoAcopio> <nroComprobante>13</nroComprobante> <cae>86011002510675</cae> <tipoAjuste>C</tipoAjuste> </cabecera> <emisor> <cuit>11111111111</cuit> <razonSocial>PRUEBA 2</razonSocial> <situacionIVA>IVA Responsable Inscripto</situacionIVA> <domicilio>SARMIENTO 1664 Piso:PB</domicilio> <nombreLocalidad>CAPITAL FEDERAL</nombreLocalidad> <codProvincia>0</codProvincia> <fechaInicioActividad>2010-01-01</fechaInicioActividad> </emisor> <receptor> <cuit>22222222222</cuit> <razonSocial>Prueba Razón Social</razonSocial> <situacionIVA>IVA Exento</situacionIVA> <domicilio>Calle 1</domicilio> <nombreLocalidad>CAPITAL FEDERAL</nombreLocalidad> <codProvincia>0</codProvincia> <iibb>2</iibb> </receptor> <datosOperacion> <variedadTabaco>CA</variedadTabaco> </datosOperacion> <detalleOperacion> <cantidadTotalFardos>1</cantidadTotalFardos> <pesoTotalFardosKg>41</pesoTotalFardosKg> </detalleOperacion> <retencion> <codigo>11</codigo> <importe>20.0</importe> </retencion> <tributo> <codigo>99</codigo> <descripcion>descripción otros tributos</descripcion> <baseImponible>2</baseImponible> <alicuota>2</alicuota> <importe>10.0</importe> </tributo> <totalesOperacion> <importeNeto>1025.0</importeNeto> <alicuotaIVA>0.0</alicuotaIVA> <importeIVA>0.0</importeIVA> 

24 

<subtotal>1025.0</subtotal> <totalRetenciones>20.0</totalRetenciones> <totalTributos>10.0</totalTributos> <total>995.0</total> </totalesOperacion> </liquidacion> <errores> <error> <codigo>550</codigo> <descripcion>Error al generar el archivo pdf.</descripcion> </error> </errores> </respuesta> </ns2:AjustarLiquidacionResp> </S:Body> </S:Envelope> 

##### **2.6.5 Consulta de puntos de ventas** 

**Nombre método** : consultarPuntosVentas 

**Descripción:** Retorna un listado de los puntos de ventas autorizados para la utilización de WS. 

###### **2.6.5.1 Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header/> <soapenv:Body> <wsl:ConsultarPuntosVentasReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarPuntosVentasReq> </soapenv:Body> </soapenv:Envelope> 

Donde <ConsultarPuntosVentasReq> es del tipo ConsultarPuntosVentasRequest que engloba un único elemento <auth> del tipo Auth. 

###### **2.6.5.2 Respuesta** 

###### **Esquema** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarPuntosVentasResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <!--Zero or more repetitions:--> <puntoVenta> <codigo>?</codigo> 

25 

<descripcion>?</descripcion> </puntoVenta> </respuesta> </ns2:ConsultarPuntosVentasResp> </S:Body> </S:Envelope> 

Donde <ConsultarPuntosVentasResp> 

es del tipo 

ConsultarPuntosVentasResponse y contiene la etiqueta <respuesta> del tipo ConsultarPuntosVentasRespuesta. 

###### **2.6.5.3 Ejemplos** 

###### **Solicitud 1** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header/> <soapenv:Body> <wsl:ConsultarPuntosVentasReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarPuntosVentasReq> </soapenv:Body> </soapenv:Envelope> 

###### **Respuesta 1** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarPuntosVentasResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <puntoVenta> <codigo>1564</codigo> <descripcion>RODRIGUEZ PEÑA 2900 - MAIPU - MENDOZA</descripcion> </puntoVenta> <puntoVenta> <codigo>2588</codigo> <descripcion>RODRIGUEZ PEÑA 2900 - MAIPU - MENDOZA</descripcion> </puntoVenta> <puntoVenta> <codigo>2589</codigo> <descripcion>ALVAREZ 3045 - MAIPU - MENDOZA</descripcion> </puntoVenta> </respuesta> </ns2:ConsultarPuntosVentasResp> </S:Body> </S:Envelope> 

26 

##### **2.6.6 Consulta del último número de comprobante por tipo de comprobante y punto de venta** 

**Nombre método** : consultarUltimoComprobanteXPuntoVenta 

**Descripción:** Retorna el último número de comprobante según el tipo de comprobante y punto de venta. 

###### **2.6.6.1 Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header/> <soapenv:Body> <wsl:ConsultarUltimoComprobanteXPuntoVentaReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> <solicitud> <puntoVenta>?</puntoVenta> <tipoComprobante>?</tipoComprobante> </solicitud> </wsl:ConsultarUltimoComprobanteXPuntoVentaReq> </soapenv:Body> </soapenv:Envelope> 

Donde <ConsultarUltimoComprobanteXPuntoVentaReq> es del tipo ConsultarUltimoComprobanteXPuntoVentaRequest que engloba los elementos <auth> y <solicitud> de los tipos Auth y ConsultarUltCompXPtoVtaSolicitud respectivamente. 

###### **2.6.6.2 Respuesta** 

###### **Esquema** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarUltimoComprobanteXPuntoVentaResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <nroComprobante>?</nroComprobante> </respuesta> </ns2:ConsultarUltimoComprobanteXPuntoVentaResp> </S:Body> </S:Envelope> 

Donde <ConsultarUltimoComprobanteXPuntoVentaResp> es del tipo ConsultarUltComprobanteXPuntoVentaResponse y contiene la etiqueta <respuesta> del tipo ConsultarUltCompXPtoVtaRespuesta. 

27 

###### **2.6.6.3 Ejemplos** 

###### **Solicitud 1** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header/> <soapenv:Body> <wsl:ConsultarUltimoComprobanteXPuntoVentaReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> <solicitud> <puntoVenta>1564</puntoVenta> <tipoComprobante>150</tipoComprobante> </solicitud> </wsl:ConsultarUltimoComprobanteXPuntoVentaReq> </soapenv:Body> </soapenv:Envelope> 

###### **Respuesta 1** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarUltimoComprobanteXPuntoVentaResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <nroComprobante>2</nroComprobante> </respuesta> </ns2:ConsultarUltimoComprobanteXPuntoVentaResp> </S:Body> </S:Envelope> 

##### **2.6.7 Consultar depósitos de acopio** 

**Nombre método** : consultarDepositosAcopio 

**Descripción:** Retorna un listado de códigos y descripciones de los depósitos de acopio pertenecientes al ciudadano. 

###### **2.6.7.1 Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header/> <soapenv:Body> <wsl:ConsultarDepositosAcopioReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarDepositosAcopioReq> </soapenv:Body> 

28 

</soapenv:Envelope> 

Donde <ConsultarCodigosDepositoAcopioReq> es 

del 

tipo 

ConsultarCodigosDepositoAcopioRequest y contiene el elemento de autorización <auth> del tipo Auth. 

###### **2.6.7.2 Respuesta** 

###### **Esquema** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarDepositosAcopioResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta/> <!--Zero or more repetitions:--> <acopio> <codigo>?</codigo> <direccion>?</direccion> <localidad>?</localidad> <codigoPostal>?</codigoPostal> </acopio> <respuesta/> </ns2:ConsultarDepositosAcopioResp> </S:Body> </S:Envelope> 

Donde <ConsultarDepositosAcopioResp> es del tipo ConsultarDepositosAcopioResponse y contiene la etiqueta <respuesta> del tipo ConsultarDepositosAcopioRespuesta. 

###### **2.6.7.3 Ejemplos** 

###### **Solicitud** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header/> <soapenv:Body> <wsl:ConsultarDepositosAcopioReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsl:ConsultarDepositosAcopioReq> </soapenv:Body> </soapenv:Envelope> 

###### **Respuesta** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarDepositosAcopioResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> 

29 

<acopio> <codigo>211</codigo> <direccion>Dirección 1</direccion> <localidad>MAIPU</localidad> <codigoPostal>5515</codigoPostal> </acopio> <acopio> <codigo>212</codigo> <direccion>Dirección 2</direccion> <localidad>RESISTENCIA</localidad> <codigoPostal>3500</codigoPostal> </acopio> <acopio> <codigo>214</codigo> <direccion>Dirección 3</direccion> <localidad>MERLO</localidad> <codigoPostal>1722</codigoPostal> </acopio> <acopio> <codigo>215</codigo> <direccion>Dirección 4</direccion> <localidad>BANDA DEL RIO SALI</localidad> <codigoPostal>4109</codigoPostal> </acopio> <acopio> <codigo>217</codigo> <direccion>Dirección 5</direccion> <localidad>MERLO</localidad> <codigoPostal>1722</codigoPostal> </acopio> </respuesta> </ns2:ConsultarDepositosAcopioResp> </S:Body> </S:Envelope> 

##### **2.6.8 Consultar condiciones de venta** 

**Nombre método** : consultarCondicionesVenta 

**Descripción:** Retorna un listado de códigos y descripciones de las condiciones de ventas. 

###### **2.6.8.1 Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header/> <soapenv:Body> <wsl:ConsultarCondicionesVentaReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarCondicionesVentaReq> 

30 

</soapenv:Body> </soapenv:Envelope> 

Donde <ConsultarCondicionesVentaReq> es del tipo ConsultarCondicionesVentaRequest y contiene el elemento de autorización <auth> del tipo Auth. 

tipo 

###### **2.6.8.2 Respuesta** 

###### **Esquema** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarCondicionesVentaResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <!--Zero or more repetitions:--> <condicionVenta> <codigo>?</codigo> <descripcion>?</descripcion> </condicionVenta> </respuesta> </ns2:ConsultarCondicionesVentaResp> </S:Body> </S:Envelope> 

Donde <ConsultarCondicionesVentaResp> es del tipo ConsultarCondicionesVentaResponse y contiene la etiqueta <respuesta> del tipo ConsultarCondicionesVentaRespuesta. 

###### **2.6.8.3 Ejemplos** 

###### **Solicitud 1** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header/> <soapenv:Body> <wsl:ConsultarCondicionesVentaReq> <auth> <token>?</token> <sign>?</sign> <cuit>12345678901</cuit> </auth> </wsl:ConsultarCondicionesVentaReq> </soapenv:Body> </soapenv:Envelope> 

###### **Respuesta 1** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarCondicionesVentaResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <condicionVenta> 

31 

<codigo>1</codigo> <descripcion>Contado</descripcion> </condicionVenta> <condicionVenta> <codigo>96</codigo> <descripcion>Cuenta Corriente</descripcion> </condicionVenta> <condicionVenta> <codigo>97</codigo> <descripcion>Cheque</descripcion> </condicionVenta> <condicionVenta> <codigo>99</codigo> <descripcion>Otra</descripcion> </condicionVenta> </respuesta> </ns2:ConsultarCondicionesVentaResp> </S:Body> </S:Envelope> 

##### **2.6.9 Consulta de variedades y clases de tabaco** 

**Nombre método** : consultarVariedadesClasesTabaco 

**Descripción:** Retorna un listado 

###### **2.6.9.1 Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > 

<soapenv:Header/> <soapenv:Body> <wsl:ConsultarVariedadesClasesTabacoReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarVariedadesClasesTabacoReq> </soapenv:Body> </soapenv:Envelope> 

Donde <ConsultarVariedadesClasesTabacoReq> es del tipo ConsultarVariedadesClasesTabacoRequest y contiene el elemento de autorización <auth> del tipo Auth. 

es del tipo 

###### **2.6.9.2 Respuesta** 

###### **Esquema** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarVariedadesClasesTabacoResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> 

32 

<!--Zero or more repetitions:--> <variedad> <codigo>?</codigo> <descripcion>?</descripcion> <!--Zero or more repetitions:--> <clase> <codigo>?</codigo> <descripcion>?</descripcion> </clase> </variedad> </respuesta> </ns2:ConsultarVariedadesClasesTabacoResp> </S:Body> </S:Envelope> 

Donde <ConsultarVariedadesClasesTabacoResp> es del tipo ConsultarVariedadesClasesTabacoResponse y contiene la etiqueta <respuesta> del tipo ConsultarVariedadesClasesTabacoRespuesta. 

###### **2.6.9.3 Ejemplos** 

**Solicitud 1** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header/> <soapenv:Body> <wsl:ConsultarVariedadesClasesTabacoReq> <auth> <token>?</token> <sign>?</sign> <cuit>12345678901</cuit> </auth> </wsl:ConsultarVariedadesClasesTabacoReq> </soapenv:Body> </soapenv:Envelope> 

###### **Respuesta 1** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarVariedadesClasesTabacoResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <variedad> <codigo>BR</codigo> <descripcion>Burley</descripcion> <clase> <codigo>1</codigo> <descripcion>T1F</descripcion> </clase> <clase> <codigo>10</codigo> <descripcion>T2FR</descripcion> </clase> </variedad> <variedad> 

33 

<codigo>CA</codigo> <descripcion>Criollo Argentino</descripcion> <clase> <codigo>109</codigo> <descripcion>C1</descripcion> </clase> <clase> <codigo>108</codigo> <descripcion>X4</descripcion> </clase> </variedad> <variedad> <codigo>CH</codigo> <descripcion>Criollo Chaqueño</descripcion> <clase> <codigo>38</codigo> <descripcion>ND</descripcion> </clase> <clase> <codigo>37</codigo> <descripcion>CH3</descripcion> </clase> </variedad> </respuesta> </ns2:ConsultarVariedadesClasesTabacoResp> </S:Body> </S:Envelope> 

##### **2.6.10 Consulta de retenciones tabacaleras** 

**Nombre método** : consultarRetencionesTabacaleras 

**Descripción:** Retorna un listado de retenciones tabacaleras con código y descripción 

###### **2.6.10.1 Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > 

<soapenv:Header/> <soapenv:Body> <wsl:ConsultarRetencionesTabacalerasReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarRetencionesTabacalerasReq> </soapenv:Body> </soapenv:Envelope> 

Donde <ConsultarRetencionesTabacalerasReq> es del tipo 

34 

ConsultarRetencionesTabacalerasRequest y contiene el elemento de autorización <auth> del tipo Auth. 

###### **2.6.10.2 Respuesta** 

###### **Esquema** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarRetencionesTabacalerasResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <!--Zero or more repetitions:--> <retencion> <codigo>?</codigo> <descripcion>?</descripcion> </retencion> </respuesta> </ns2:ConsultarRetencionesTabacalerasResp> </S:Body> </S:Envelope> 

Donde <ConsultarRetencionesTabacalerasResp> es del tipo ConsultarRetencionesTabacalerasResponse y contiene la etiqueta <respuesta> del tipo ConsultarRetencionesTabacalerasRespuesta. 

###### **2.6.10.3 Ejemplos** 

###### **Solicitud 1** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header/> <soapenv:Body> <wsl:ConsultarRetencionesTabacalerasReq> <auth> <token>?</token> <sign>?</sign> <cuit>12345678901</cuit> </auth> </wsl:ConsultarRetencionesTabacalerasReq> </soapenv:Body> </soapenv:Envelope> 

###### **Respuesta 1** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarRetencionesTabacalerasResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <retencion> <codigo>11</codigo> <descripcion>Cámara Tabacalera</descripcion> </retencion> <retencion> 

35 

<codigo>12</codigo> <descripcion>Seguro Granizo</descripcion> </retencion> <retencion> <codigo>13</codigo> <descripcion>Asociación Mutual de Prod. Tabacaleros</descripcion> </retencion> <retencion> <codigo>14</codigo> <descripcion>Adelantos de insumos</descripcion> </retencion> <retencion> <codigo>15</codigo> <descripcion>Otra</descripcion> </retencion> </respuesta> </ns2:ConsultarRetencionesTabacalerasResp> </S:Body> </S:Envelope> 

##### **2.6.11 Consulta de tributos** 

**Nombre método** : consultarTributos 

**Descripción:** Retorna un listado de tributos con código, descripción y signo. 

###### **2.6.11.1 Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header/> <soapenv:Body> <wsl:ConsultarTributosReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarTributosReq> </soapenv:Body> </soapenv:Envelope> 

Donde <ConsultarTributosReq> es del tipo ConsultarTributosRequest y contiene el elemento de autorización <auth> del tipo Auth. 

###### **2.6.11.2 Respuesta** 

###### **Esquema** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarTributosResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> 

36 

<!--Zero or more repetitions:--> <tributo> <codigo>?</codigo> <descripcion>?</descripcion> </tributo> </respuesta> </ns2:ConsultarTributosResp> </S:Body> </S:Envelope> 

Donde <ConsultarTributosResp> es del tipo ConsultarTributosResponse y contiene la etiqueta <respuesta> del tipo ConsultarTributosRespuesta. 

###### **2.6.11.3 Ejemplos** 

###### **Solicitud 1** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header/> <soapenv:Body> <wsl:ConsultarTributosReq> <auth> <token>?</token> <sign>?</sign> <cuit>12345678901</cuit> </auth> </wsl:ConsultarTributosReq> </soapenv:Body> </soapenv:Envelope> 

###### **Respuesta 1** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarTributosResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <tributo> <codigo>1</codigo> <descripcion>Impuestos nacionales</descripcion> </tributo> <tributo> <codigo>2</codigo> <descripcion>Impuestos provinciales</descripcion> </tributo> <tributo> <codigo>3</codigo> <descripcion>Impuestos municipales</descripcion> </tributo> <tributo> <codigo>4</codigo> <descripcion>Impuestos internos</descripcion> </tributo> <tributo> <codigo>5</codigo> <descripcion>IIBB</descripcion> 

37 

</tributo> <tributo> <codigo>6</codigo> <descripcion>Percepción de IVA</descripcion> </tributo> <tributo> <codigo>7</codigo> <descripcion>Percepción de IIBB</descripcion> </tributo> <tributo> <codigo>8</codigo> <descripcion>Percepciones por Impuestos Municipales</descripcion> </tributo> <tributo> <codigo>9</codigo> <descripcion>Otras Percepciones</descripcion> </tributo> <tributo> <codigo>99</codigo> <descripcion>Otros</descripcion> </tributo> </respuesta> </ns2:ConsultarTributosResp> </S:Body> </S:Envelope> 

##### **2.6.12 Consulta de liquidación por número de CAE** 

**Nombre método** : consultarLiquidacionXCAE 

**Descripción:** Retorna información detallada de una liquidación. El método recibe como entrada el número de CAE de la liquidación a consultar. 

###### **2.6.12.1 Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header/> <soapenv:Body> <wsl:ConsultarLiquidacionXCAEReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> <solicitud> <cae>?</cae> <pdf>?</pdf> </solicitud> </wsl:ConsultarLiquidacionXCAEReq> </soapenv:Body> </soapenv:Envelope> 

Donde 

<ConsultarLiquidacionXCAEReq> es 

del tipo 

38 

ConsultarLiquidacionXCAERequest que engloba los elementos <auth> y <solicitud> de los tipos Auth y ConsultarLiquidacionXCAESolicitud respectivamente. 

###### **2.6.12.2 Respuesta** 

El mensaje retorna el elemento <ConsultarLiquidacionXCAEResp> del tipo ConsultarLiquidacionXCAEResponse que contiene la etiqueta <respuesta> del tipo LiquidacionDetalleRespuesta identica a la etiqueta <respuesta> del método generarLiquidacion. 

###### **2.6.12.3 Ejemplos** 

###### **Solicitud** 

<?xml version= _"1.0"_ encoding= _"UTF-8"_ ?> <soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header/> <soapenv:Body> <wsl:ConsultarLiquidacionXCAEReq> <auth> <token>1</token> <sign>2</sign> <cuit>11111111111</cuit> </auth> <solicitud> <cae>85521002503177</cae> <pdf>true</pdf> </solicitud> </wsl:ConsultarLiquidacionXCAEReq> </soapenv:Body> </soapenv:Envelope> 

###### **Respuesta** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarLiquidacionXCAEResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <liquidacion> <cabecera> <tipoComprobante>151</tipoComprobante> <fechaLiquidacion>2016-01-05</fechaLiquidacion> <fechaVencimiento>2016-01-15</fechaVencimiento> <puntoVenta>1112</puntoVenta> <domicilioPuntoVenta>pto vta al 3500</domicilioPuntoVenta> <codDepositoAcopio>1</codDepositoAcopio> <domicilioDepositoAcopio >av dep acopio 2233</domicilioDepositoAcopio> <nroComprobante>20</nroComprobante> <cae>85521002503177</cae> <tipoAjuste>D</tipoAjuste> 

39 

</cabecera> <emisor> <cuit>11111111111</cuit> <razonSocial>PRUEBA 2</razonSocial> <situacionIVA>IVA Responsable Inscripto</situacionIVA> <domicilio>SARMIENTO 1664 Piso:PB</domicilio> <nombreLocalidad>Nombre Loc</nombreLocalidad> <codProvincia>1236</codProvincia> <iibb>1</iibb> <fechaInicioActividad>2000-01-01</fechaInicioActividad> </emisor> <receptor> <cuit>22222222222</cuit> <razonSocial>Prueba Nombre</razonSocial> <situacionIVA>IVA Exento</situacionIVA> <domicilio>Calle 1</domicilio> <nombreLocalidad>Nombre Loc</nombreLocalidad> <codProvincia>1236</codProvincia> <iibb>2</iibb> </receptor> <datosOperacion> <variedadTabaco>BR</variedadTabaco> </datosOperacion> <detalleOperacion> <cantidadTotalFardos>8</cantidadTotalFardos> <pesoTotalFardosKg>1200</pesoTotalFardosKg> </detalleOperacion> <retencion> <codigo>15</codigo> <descripcion>Gastos varios</descripcion> <importe>888.0</importe> </retencion> <tributo> <codigo>1</codigo> <descripcion>4</descripcion> <baseImponible>15000</baseImponible> <alicuota>8</alicuota> <importe>3.0</importe> </tributo> <totalesOperacion> <importeNeto>5400.0</importeNeto> <alicuotaIVA>0.0</alicuotaIVA> <importeIVA>0.0</importeIVA> <subtotal>5400.0</subtotal> <totalRetenciones>888.0</totalRetenciones> <totalTributos>3.0</totalTributos> <total>4509</total> 

</totalesOperacion> 

<pdf>JVBERi0xm+w6gSqixxYqeso55JgDIkUlXGvLsDc9/Dy611vfRhQvpNxxze+r0gar831Dm/wCfr 7b631z9+691737r3VCX/Cjf/t3ZB/4n/qL/AKH3B72OI+3r3RY/5VP/AGQp07/1G77/APe73H7f6qeB 6sQ976p1737ry61TrvFf8Jd9g02Qo5ct8w9312KSYPXUOM6ZwGHr6iEK6+Ojys2/cstFIS97yU9RHx/ m/z794nyn+Hr3Vx380jvzqz5FfyZOyt59R72m3/ALdwW8+ntiZHcGQz22tw5+bcG2N/7FSufdFbtbN5 /HJn8hSVdPXSq04mdKtJSir7PLeK3KOPfARK91GZFp7QNRsXolcqCGz5fYlSXSKLxZOF1634R0lJjTd PtVf+ZjsMUjExNjg+PDEzZmExMzI0YTdhNGFjMjY3N2M3ZTZkOTM3NGJlZmUzPl0vSW5mbyAxMCAwIF IvU2l6ZSAxMT4+CnN0YXJ0eHJlZgo1MTAxMAolJUVPRgo=</pdf> 

</liquidacion> 

40 

</respuesta> </ns2:ConsultarLiquidacionXCAEResp> </S:Body> </S:Envelope> 

##### **2.6.13 Consulta de liquidación por número de comprobante** 

**Nombre método** : consultarLiquidacionXNroComprobante 

**Descripción:** Busca una liquidación según el punto de venta, tipo y número de comprobante y retorna información detallada de la misma. Opcionalmente puede solicitarse dicha información en formato pdf. 

###### **2.6.13.1 Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header /> <soapenv:Body> <wsl:ConsultarLiquidacionXNroComprobanteReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> <solicitud> <puntoVenta>?</puntoVenta> <tipoComprobante>?</tipoComprobante> <nroComprobante>?</nroComprobante> <pdf>?</pdf> </solicitud> </wsl:ConsultarLiquidacionXNroComprobanteReq> </soapenv:Body> </soapenv:Envelope> 

Donde <ConsultarLiquidacionXNroComprobanteReq> es del tipo ConsultarLiquidacionXNroComprobanteRequest que engloba los elementos <auth> y <solicitud> de los tipos Auth y ConsultarLiquidacionXNroComprobanteSolicitud respectivamente. 

###### **2.6.13.2 Respuesta** 

El mensaje retorna el elemento <ConsultarLiquidacionXNroComprobanteResp> del tipo ConsultarLiquidacionXNroComprobanteResponse que contiene la etiqueta <respuesta> del tipo LiquidacionDetalleRespuesta identica a la etiqueta <respuesta> del método generarLiquidacion. 

###### **2.6.13.3 Ejemplos** 

###### **Solicitud** 

<?xml version= _"1.0"_ encoding= _"UTF-8"_ ?> 

41 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header/> <soapenv:Body> <wsl:ConsultarLiquidacionXNroComprobanteReq> <auth> <token>1</token> <sign>2</sign> <cuit>11111111111</cuit> </auth> <solicitud> <puntoVenta>1112</puntoVenta> <tipoComprobante>150</tipoComprobante> <nroComprobante>20</nroComprobante> <pdf>true</pdf> </solicitud> </wsl:ConsultarLiquidacionXNroComprobanteReq> </soapenv:Body> </soapenv:Envelope> 

###### **Respuesta** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarLiquidacionXCAEResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <liquidacion> <cabecera> <tipoComprobante>150</tipoComprobante> <fechaLiquidacion>2016-01-05</fechaLiquidacion> <fechaVencimiento>2016-01-15</fechaVencimiento> <puntoVenta>1112</puntoVenta> <domicilioPuntoVenta>pto vta al 3500</domicilioPuntoVenta> <codDepositoAcopio>1</codDepositoAcopio> <domicilioDepositoAcopio >av dep acopio 2233</domicilioDepositoAcopio> <nroComprobante>20</nroComprobante> <cae>85521002503177</cae> <tipoAjuste>D</tipoAjuste> </cabecera> <emisor> <cuit>11111111111</cuit> <razonSocial>PRUEBA 2</razonSocial> <situacionIVA>IVA Responsable Inscripto</situacionIVA> <domicilio>SARMIENTO 1664 Piso:PB</domicilio> <nombreLocalidad>Nombre Loc</nombreLocalidad> <codProvincia>1236</codProvincia> <iibb>1</iibb> <fechaInicioActividad>1983-08-11</fechaInicioActividad> </emisor> <receptor> <cuit>22222222222</cuit> <razonSocial>Prueba DNombre</razonSocial> <situacionIVA>IVA Exento</situacionIVA> <domicilio>Calle 1</domicilio> <nombreLocalidad>Nombre Loc</nombreLocalidad> 

42 

<codProvincia>1236</codProvincia> <iibb>2</iibb> </receptor> <datosOperacion> <variedadTabaco>BR</variedadTabaco> </datosOperacion> <detalleOperacion> <cantidadTotalFardos>8</cantidadTotalFardos> <pesoTotalFardosKg>1200</pesoTotalFardosKg> </detalleOperacion> <retencion> <codigo>15</codigo> <descripcion>descripcion retencion</descripcion> <importe>888.0</importe> </retencion> <tributo> <codigo>1</codigo> <descripcion>4</descripcion> <baseImponible>15000</baseImponible> <alicuota>8</alicuota> <importe>3.0</importe> </tributo> <totalesOperacion> <importeNeto>5400.0</importeNeto> <alicuotaIVA>0.0</alicuotaIVA> <importeIVA>0.0</importeIVA> <subtotal>5400.0</subtotal> <totalRetenciones>888.0</totalRetenciones> <totalTributos>3.0</totalTributos> <total>4509.0</total> </totalesOperacion> 

<pdf>JVBERi0xm+w6gSqixxYqeso55JgDIkUlXGvLsDc9/Dy611vfRhQvpNxxze+r0gar831Dm/wCfr 7b631z9+691737r3VCX/Cjf/t3ZB/4n/qL/AKH3B72OI+3r3RY/5VP/AGQp07/1G77/APe73H7f6qeB 6sQ976p1737ry61TrvFf8Jd9g02Qo5ct8w9312KSYPXUOM6ZwGHr6iEK6+Ojys2/cstFIS97yU9RHx/ m/z794nyn+Hr3Vx380jvzqz5FfyZOyt59R72m3/ALdwW8+ntiZHcGQz22tw5+bcG2N/7FSufdFbtbN5 /HJn8hSVdPXSq04mdKtJSir7PLeK3KOPfARK91GZFp7QNRsXolcqCGz5fYlSXSKLxZOF1634R0lJjTd PtVf+ZjsMUjExNjg+PDEzZmExMzI0YTdhNGFjMjY3N2M3ZTZkOTM3NGJlZmUzPl0vSW5mbyAxMCAwIF IvU2l6ZSAxMT4+CnN0YXJ0eHJlZgo1MTAxMAolJUVPRgo=</pdf> 

</liquidacion> </respuesta> </ns2:ConsultarLiquidacionXCAEResp> </S:Body> </S:Envelope> 

##### **2.6.14 Consulta de totales de clases por comprobante para realizar ajuste** 

**Nombre método** : consultarTotalesDeClasesPorComprobantesParaAjustar **Descripción:** Retorna un listado de totales de kilos y fardos sumarizados por clase y precio de clase. Dichos totales corresponden a todas las clases de tabaco que se ven involucradas en liquidaciones correspondientes a los Comprobantes que se pretenden ajustar. 

43 

###### **2.6.14.1 Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > 

<soapenv:Header/> <soapenv:Body> <wsl:ConsultarTotalesDeClasesPorComprobantesParaAjustarReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> <solicitud> <!--1 or more repetitions: --> <comprobante> <tipoComprobante>?</tipoComprobante> <puntoVenta>?</puntoVenta> <nroComprobante>?</nroComprobante> </comprobante> </solicitud> </wsl:ConsultarTotalesDeClasesPorComprobantesParaAjustarReq> </soapenv:Body> </soapenv:Envelope> 

Donde <ConsultarTotalesDeClasesPorComprobantesParaAjustarReq> es del tipo ConsultarTotalesDeClasesPorComprobantesParaAjustarRequest que engloba los elementos <auth> y <solicitud> de los tipos Auth y ConsultarTotalesDeClasesPorComprobantesParaAjustarSolicitud respectivamente. 

###### **2.6.14.2 Respuesta** 

###### **Esquema** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarTotalesDeClasesPorComprobanteParaAjustarResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <!--0 or more repetitions:--> <detalleTotalClase> <codClase>?</codClase> <descripcionClase>?</descripcionClase> <totalFardos>?/totalFardos> <totalKilos>?</totalKilos> <precioXKilo>?</precioXKilo> </detalleTotalClase> </respuesta> </ns2:ConsultarTotalesDeClasesPorComprobanteParaAjustarResp> </S:Body> </S:Envelope> 

Donde <ConsultarTotalesDeClasesPorComprobanteParaAjustarResp> es del tipo ConsultarTotalesDeClasesPorCAEsParaAjustarResponse y contiene la etiqueta 

44 

del 

tipo 

<respuesta> 

ConsultarTotalesDeClasesPorComprobantesParaAjustarRespuesta. 

###### **2.6.14.3 Ejemplos** 

###### **Solicitud 1** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header/> <soapenv:Body> <wsl:ConsultarTotalesDeClasesPorComprobantesParaAjustarReq> <auth> <token>?</token> <sign>?</sign> <cuit>12345678901</cuit> </auth> <solicitud> <!--1 or more repetitions: --> <comprobante> <tipoComprobante>150</tipoComprobante> <puntoVenta>1</puntoVenta> <nroComprobante>1566</nroComprobante> </comprobante> <comprobante> <tipoComprobante>150</tipoComprobante> <puntoVenta>1</puntoVenta> <nroComprobante>1567</nroComprobante> </comprobante> </solicitud> </wsl:ConsultarTotalesDeClasesPorComprobantesParaAjustarReq> </soapenv:Body> </soapenv:Envelope> 

###### **Respuesta 1** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:ConsultarTotalesDeClasesPorComprobanteParaAjustarResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <detalleTotalClase> <codClase>57</codClase> <descripcionClase>T1F</descripcionClase> <totalFardos>2</totalFardos> <totalKilos>80</totalKilos> <precioXKilo>18.65</precioXKilo> </detalleTotalClase> <detalleTotalClase> <codClase>64</codClase> <descripcionClase>X1L</descripcionClase> <totalFardos>2</totalFardos> <totalKilos>79</totalKilos> <precioXKilo>20.17</precioXKilo> </detalleTotalClase> </respuesta> </ns2:ConsultarTotalesDeClasesPorComprobanteParaAjustarResp> 

45 

</S:Body> </S:Envelope> 

##### **2.6.15 Generación de ajuste físico** 

**Nombre método** : generarAjusteFisico 

**Descripción:** Método para realizar un ajuste físico sobre una liquidación existente. 

###### **2.6.15.1 Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <soapenv:Header /> <soapenv:Body> <wsl:GenerarAjusteFisicoReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> <solicitud> <tipoComprobante>?</tipoComprobante> <puntoVenta>?</puntoVenta> <nroComprobante>?</nroComprobante> <fechaLiquidacion>?</fechaLiquidacion> <fechaInicioActividad>?</fechaInicioActividad> <comprobanteAAjustar> <tipoComprobante>?</tipoComprobante> <puntoVenta>?</puntoVenta> <nroComprobante>?</nroComprobante> </comprobanteAAjustar> </solicitud> </wsl:GenerarAjusteFisicoReq> </soapenv:Body> </soapenv:Envelope> 

Donde <GenerarAjusteFisicoReq> es del tipo GenerarAjusteFisicoRequest que engloba los elementos <auth> y <solicitud> de los tipos Auth y GenerarAjusteFisicoSolicitud respectivamente. 

###### **2.6.15.2 Respuesta** 

###### **Esquema** 

El mensaje retorna el elemento <GenerarAjusteFisicoResp> del tipo GenerarAjusteFisicoResponse que contiene la etiqueta <respuesta> del tipo LiquidacionDetalleRespuesta identica a la etiqueta <respuesta> del método generarLiquidacion. 

###### **2.6.15.3 Ejemplos** 

###### **Solicitud 1** 

46 

<soapenv:Envelope xmlns:wsl= _"http://serviciosjava.arca.gob.ar/wsltv/"_ xmlns:soapenv= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <soapenv:Header /> <soapenv:Body> <wsl:GenerarAjusteFisicoReq> <auth> <token>1</token> <sign>2</sign> <cuit>11111111111</cuit> </auth> <solicitud> <tipoComprobante>151</tipoComprobante> <puntoVenta>2</puntoVenta> <nroComprobante>1</nroComprobante> <fechaLiquidacion>2016-09-19</fechaLiquidacion> <fechaInicioActividad>1901-01-01</fechaInicioActividad> <comprobanteAAjustar> <tipoComprobante>151</tipoComprobante> <puntoVenta>3697</puntoVenta> <nroComprobante>2</nroComprobante> </comprobanteAAjustar> </solicitud> </wsl:GenerarAjusteFisicoReq> </soapenv:Body> </soapenv:Envelope> 

###### **Respuesta 1** 

<S:Envelope xmlns:S= _"http://schemas.xmlsoap.org/soap/envelope/"_ > <S:Body> <ns2:GenerarAjusteFisicoResp xmlns:ns2= _"http://serviciosjava.arca.gob.ar/wsltv/"_ > <respuesta> <liquidacion> <cabecera> <tipoComprobante>151</tipoComprobante> <fechaLiquidacion>2016-09-19</fechaLiquidacion> <fechaVencimiento>2016-09-29</fechaVencimiento> <puntoVenta>2</puntoVenta> <domicilioPuntoVenta>RODRIGUEZ PEÑA 2900 - MAIPU - MENDOZA </domicilioPuntoVenta> <codDepositoAcopio>217</codDepositoAcopio> <domicilioDepositoAcopio>AV RIVADAVIA 26950, MERLO(1722) </domicilioDepositoAcopio> <nroComprobante>1</nroComprobante> <cae>86399016432409</cae> <tipoAjuste>F</tipoAjuste> </cabecera> <emisor> <cuit>11111111111</cuit> <razonSocial>PRUEBA 2</razonSocial> <situacionIVA>IVA Responsable Inscripto</situacionIVA> <domicilio>AV PTE JUAN DOMINGO PERON 26950</domicilio> <nombreLocalidad>MERLO</nombreLocalidad> <codProvincia>1</codProvincia> <fechaInicioActividad>1901-01-01</fechaInicioActividad> 

47 

</emisor> <receptor> <cuit>22222222222</cuit> <razonSocial>RAZON SOCIAL RECEPTOR</razonSocial> <situacionIVA>Monotributista</situacionIVA> <domicilio>FINCA ANACHURI 0</domicilio> <nombreLocalidad>PUESTO VIEJO</nombreLocalidad> <codProvincia>6</codProvincia> </receptor> <datosOperacion> <tipoCompra>CPST</tipoCompra> <variedadTabaco>CM</variedadTabaco> <codProvinciaOrigenTabaco>2</codProvinciaOrigenTabaco> <condicionVenta> <codigo>96</codigo> </condicionVenta> <condicionVenta> <codigo>1</codigo> </condicionVenta> </datosOperacion> <detalleOperacion> <romaneo> <nroRomaneo>232314352133</nroRomaneo> <fechaRomaneo>2016-01-06</fechaRomaneo> <detalleClase> <codClase>45</codClase> <cantidadFardos>1</cantidadFardos> <pesoFardosKg>48</pesoFardosKg> <precioXKgFardo>45.0</precioXKgFardo> <importe>2160.0</importe> </detalleClase> <detalleClase> <codClase>46</codClase> <cantidadFardos>1</cantidadFardos> <pesoFardosKg>47</pesoFardosKg> <precioXKgFardo>32.0</precioXKgFardo> <importe>1504.0</importe> </detalleClase> </romaneo> <cantidadTotalFardos>2</cantidadTotalFardos> <pesoTotalFardosKg>95</pesoTotalFardosKg> </detalleOperacion> <retencion> <codigo>14</codigo> <importe>200.0</importe> </retencion> <tributo> <codigo>6</codigo> <baseImponible>3000.0</baseImponible> <alicuota>2.16</alicuota> <importe>64.8</importe> </tributo> <totalesOperacion> <importeFlete>0.0</importeFlete> <importeBonificacion>0.0</importeBonificacion> <importeNeto>3664.0</importeNeto> <alicuotaIVA>0.0</alicuotaIVA> 

48 

<importeIVA>0.0</importeIVA> <subtotal>3664.0</subtotal> <totalRetenciones>200.0</totalRetenciones> <totalTributos>64.8</totalTributos> <total>3399.2</total> </totalesOperacion> <flete /> <bonificacion /> <caeAjustado>86029002591067</caeAjustado> <pdf>JVBERi0xLjQKJeLjz9MKMyAwIG9iago8PCHzS0==...</pdf> </liquidacion> </respuesta> </ns2:GenerarAjusteFisicoResp> </S:Body> </S:Envelope> 

### **3 Definiciones de Tipos de Datos** 

#### **3.1 Tipos de Datos Simples** 

Los datos simples tienen una longitud determinada. Según el tipo base se pueden dar los siguientes casos: 

- Longitud **N** : El campo tiene longitud fija de N dígitos o caracteres según el tipo. 

- Longitud **M-N** : El campo tiene longitud variable de tamaño N a M, siendo M < N. 

- Longitud **E.F** : Campo numérico decimal donde la parte entera tiene E dígitos y la parte fraccionaria tiene F dígitos. 

|**Tipo**|**Base**|**Longitud**|**Restricciones / Notas**|
|---|---|---|---|
|**AlicuotaIVA**|float|--|Valores posibles:<br>•<br>•<br>0<br>21|
|**AlicuotaTributo**|float|3.2|Valores desde 0.00 hasta 999.99|
|**CUIT**|long|11|--|
|**CantidadFardos**|int|1-8|Valores desde 1 hasta 99999999|
|**CodigoClaseTabaco**|short|1-3|Valores desde 1 hasta 999|
|**CodigoCondicionVenta**|short|1-2|Valores desde 1 hasta 99|



49 

|**CodigoProvincia**|short|1-2|Valores desde 0 hasta 99|
|---|---|---|---|
|**CodigoRetencionTribut**<br>**o**|short|1-2|Valores desde 1 hasta 99|
|**CodigoTrazabilidad**|string|1-30|Hasta 30 dígitos.|
|**CodigoVariedadTabaco**|string|2|--|
|**IIBB**|string|11|--|
|**Importe**|decimal|12.2|Valores desde 0.01 hasta<br>999999999999.99|
|**ImporteClase**|decimal|3.2|Valores desde 0.01 hasta 999.99|
|**ImporteTributoRetenci**<br>**on**|decimal|11.2|Valores desde 0.01 hasta<br>99999999999.99|
|**Kilogramos**|int|1-8|Valores desde 1 hasta 99999999|
|**NroComprobante**|int|1-8|Valores desde 1 hasta 99999999|
|**NroRomaneo**|long|1-15|Valores desde 1 hasta<br>999999999999999|
|**PesoFardo**|short|1-3|Valores desde 1 hasta 999|
|**PuntoVenta**|short|1-5|Valores desde 1 hasta 99999.|
|**Texto{N}**|string|N|Cadena alfanumérica con un<br>máximo de {N} caracteres. Ej:<br>Texto100, Texto20|
|**TipoAjuste**|string|--|Valores posibles:<br>•<br>•<br>C: Crédito<br>D: Débito|
|**TipoCompra**|string|--|Valores posibles:<br>•<br>•<br>•<br>CPS: Compra a productores<br>por si.<br>CPT: Compra a productores<br>por terceros.<br>CPST: Compra a productores<br>por si y por terceros.|



50 


![](images/tabaco__manual-wsltv-1.4.pdf-0051-00.png)


<!-- Start of picture text -->
Valores posibles:<br>•<br>150: Liquidación de compra<br>primaria para el sector<br>TipoComprobante string -- tabacalero A.<br>•<br>151: Liquidación de compra<br>primaria para el sector<br>tabacalero B.<br>Valores posibles:<br>-- •<br>TipoLiquidacion string L: Liquidación<br>•<br>A: Ajuste<br>NroCAE long 14 --<br>Valores desde -99999999.99<br>ImporteFlete decimal 8.2<br>hasta 99999999.99<br>Porcentaje decimal 2.2 Valores desde 0.00 hasta 99.99<br><!-- End of picture text -->

_Tabla 2: Tipos de Datos Simples_ 

#### **3.2 Tipos de Datos Complejos** 

Los campos dentro de un tipo complejo tienen una multiplicidad determinada, esto es, cuantas veces puede o debe aparecer la etiqueta de dicho campo. Las distintas variantes son: 

- 0..1: Campo opcional que se especifica como máximo una sola vez. 

- 0..*: Campo opcional que se especifica cero, una o muchas veces. 

- 1..1: Campo obligatorio que se especifica una vez. 

- 1..*: Campo obligatorio que se especifica una o más veces. 

|**Campo**|**Descripción**|**Multipli**<br>**cidad**|**Tipo**|
|---|---|---|---|



- **Auth** : Información asociada a la autenticación y autorización requerida para la utilización del WS. 

|token|Token devuelto por el WSAA.|1..1|string|
|---|---|---|---|
|sign|Signatura devuelta por el<br>WSAA.|1..1|string|



51 

|**Campo**|**Descripción**|**Multipli**<br>**cidad**|**Tipo**|
|---|---|---|---|
|cuit|CUIT del ciudadano emisor o<br>representado|1..1|Cuit|
|**Errores**: Listado de<br>uno de los métodos|.<br> los errores producidos en el pro<br> del servicio.<br>|cesamien|to de la llamada a<br>|
|error|Detalle del error.|0..*|CodigoDescripcion|
|**CodigoDescripcio**<br>descripción.|**n**: Información de un objeto con|campos d|e código y|
|codigo|Código alfanumérico.|1..1|string|
|descripcion|Mensajedescriptivo.|1..1|string|
|**DummyRespuesta**|<br>:|||
|appserver|Estado de la aplicación.|0..1|string|
|authserver|Estado de la autenticación y<br>autorización.|0..1|string|
|dbserver|Estadodelabasededatos|01|string|
|**AjustarLiquidacio**|.<br>**nSolicitud:**|..||
|liquidacionAjuste|Datos cabecera de ajuste.|1..1|LiquidacionAjusteS<br>olicitud|
|precioClase|Datos clases de tabaco.|1..*|PrecioClaseAjuste<br>Solicitud|
|retencion|Retenciones|0..*|RetencionSolicitud|
|tributo|Tributos|0..*|TributoSolicitud|
|**CabeceraLiquidac**|**ion:**|||
|tipoComprobante|Tipo de comprobante.|0..1|string|
|fechaLiquidacion|Fecha liquidación.|0..1|date|



52 

|**Campo**|**Descripción**|**Multipli**<br>**cidad**|**Tipo**|
|---|---|---|---|
|fechaVencimiento|Fecha vencimiento<br>comprobante.|0..1|date|
|puntoVenta|Punto de venta.|0..1|short|
|domicilioPuntoVen<br>ta|Domicilio del punto de venta.|0..1|string|
|codDepositoAcopi <br>o|Código de depósito de<br>acopio.|0..1|int|
|domicilioDeposito<br>Acopio|Domicilio de depósito de<br>acopio.|..1<br>0|string|
|nroComprobante|Número de comprobante.|0..1|int|
|cae|Número de CAE.|0..1|long|
|tipoAjuste|Tipo de ajuste.|0..1|string|
|**ClaseLiquidacionD**<br>|**etalle:**<br>|||
|codClase|Código clase de tabaco.|0..1|short|
|cantidadFardos|Cantidad de fardos.|0..1|int|
|pesoFardosKg|Peso fardos en kg.|0..1|short|
|precioXKgFardo|Precio de fardo por kg.|0..1|float|
|importe|Importe|0..1|double|
|**CondicionVenta:**||||
|codigo|Código condición de venta.|1..1|CodigoCondicionV<br>enta|
|descripcion|Descripción condicion de<br>venta.|0..1|Texto200|



**Nota** : el campo <descripcion> se debe enviar solamente y de carácter obligatorio cuando la condición de venta es 'OTRA' (código 99). 

**ConsultarDepositosAcopioRespuesta:** 

53 

|**Campo**|**Descripción**|**Multipli**<br>**cidad**|**Tipo**|
|---|---|---|---|
|acopio|Código de acopio.|0..*|AcopioDetalle|
|errores|Listado de errores.|0..1|Errores|
|**AcopioDetalle:**||||
|codigo|Código del depósito de<br>acopio.|0..1|string|
|direccion|Dirección.|0..1|string|
|localidad|Localidad.|0..1|string|
|codigoPostal|Código postal|0..1|string|
|**ConsultarCondici**|**onesVentaRespuesta:**<br>|||
|condicionVenta|Código y descripción de la<br>condición de venta.|0..*|CodigoDescripcion|
|errores|Listado de errores.|0..1|Errores|
|**ConsultarLiquidac**|**ionXCAESolicitud:**<br>|||
|cae|Número de CAE.|1..1|long|
|pdf|Solicitud de pdf.|1..1|boolean|
|**ConsultarLiquidac**<br>|**ionXNroComprobanteSolicitu**<br>|**d:**<br>||
|puntoVenta|Punto de venta.|1..1|PuntoVenta|
|tipoComprobante|Tipo de comprobante.|1..1|TipoComprobante|
|nroComprobante|Número de comprobante.|1..1|NroComprobante|
|pdf|Solicitudpdf|11|boolean|
|**ConsultarProvinci**|.<br>**asRespuesta:**<br>|..||
|provincia|Código y descripción de<br>provincia.|0..*|CodigoDescripcion|



54 


![](images/tabaco__manual-wsltv-1.4.pdf-0055-00.png)


<!-- Start of picture text -->
Multipli<br>Campo Descripción Tipo<br>cidad<br>errores Listado de errores. 0..1 Errores<br>ConsultarPuntosVentasRespuesta:<br>Código y descripción del<br>puntoVenta 0..* CodigoDescripcion<br>punto de venta.<br>errores Listado de errores. 0..1 Errores<br>ConsultarRetencionesTabacalerasRespuesta:<br>retencion Retención. 0..* CodigoDescripcion<br>errores Listado de errores. 0..1 Errores<br>ConsultarTotalesDeClasesPorComprobantesParaAjustarRespuesta:<br>TotalesPorPrecioCl<br>detalleTotalClase Detalle. 0..*<br>aseRespuesta<br>errores Listado de errores. 0..1 Errores<br>ConsultarTotalesDeClasesPorComprobantesParaAjustarSolicitud:<br>ComprobanteAAju<br>comprobante Datos del comprobante. 1..*<br>star<br>ConsultarTributosRespuesta:<br>tributo Datos tributo. 0..* TributoRespuesta<br>errores Listado de errores. 0..1 Errores<br>ConsultarUltCompXPtoVtaRespuesta:<br>nroComprobante Número de comprobante. 0..1 NroComprobante<br>errores Listado de errores. 0..1 Errores<br>ConsultarUltCompXPtoVtaSolicitud:<br>puntoVenta Punto de venta. 1..1 PuntoVenta<br><!-- End of picture text -->

55 

|**Campo**|**Descripción**|**Multipli**<br>**cidad**|**Tipo**|
|---|---|---|---|
|tipoComprobante|Tipo de comprobante|1..1|TipoComprobante|
|**ConsultarVariedad**|**esClasesTabacoRespuesta:**|||
||dliddd|||
|variedad|Datos e a varea e<br>tabaco.|0..*|VariedadTabaco|
|errores|Listadodeerrores|01|Errores|
|**DatosOperacionD**|.<br>**etalle:**<br>|..||
|tipoCompra|Tipo de compra a<br>productores.|0..1|string|
|variedadTabaco|Código variedad tabaco.|0..1|string|
|puerta|Puerta.|0..1|string|
|nroTarjeta|Número tarjeta.|0..1|string|
|horas|Horas.|0..1|string|
|control|Control.|0..1|string|
|nroInterno|Número Interno|0..1|string|
|codProvinciaOrige <br>nTabaco|Código de provincia de origen<br>del tabaco.|0..1|short|
|condicionVenta|Condición de venta.|0..*|CondicionVenta|
|**DetalleOperacionL**|**iquidacion:**<br>|||
|romaneo|Detalle de romaneo y clases<br>cuando se consulta una<br>liquidación.|0..*|RomaneoDetalleLi<br>quidacion|
|claseAjuste|Detalle de clase cuando se<br>consulta un ajuste.|0..*|ClaseLiquidacionDet<br>alle|
|cantidadTotalFard<br>os|Cantidad total de fardos.|0..1|int|



56 

|**Campo**|**Descripción**|**Multipli**<br>**cidad**|**Tipo**|
|---|---|---|---|
|pesoTotalFardosK<br>g|Peso total en kg de fardos.|0..1|int|
|**EmisorDetalle:**||||
|cuit|Número de CUIT.|0..1|long|
|razonSocial|Razón social.|0..1|string|
|situacionIVA|Situación respecto al IVA.|0..1|string|
|domicilio|Domicilio fiscal.|0..1|string|
|nombreLocalidad|Nombre de localidad.|0..1|string|
|codProvincia|Código de provincia|0..1|int|
|iibb|Número de Ingresos Brutos.|0..1|string|
|fechaInicioActivida <br>d|Fecha de inicio de<br>actividades.|0..1|date|
|**FardoSolicitud:**||||
|codTrazabilidad|Código de trazabilidad.|1..1|CodigoTrazabilida<br>d|
|claseTabaco|Código clase de tabaco.|1..1|CodigoClaseTabac<br>o|
|peso|Peso.|1..1|PesoFardo|
|**GenerarLiquidacio**|**nSolicitud:**|||
|liquidacion|Datos de cabecera de<br>liquidación.|1..1|LiquidacionSolicitu<br>d|
|receptor|Datos del receptor.|1..1|ReceptorSolicitud|
|romaneo|Datos de romaneo.|1..*|RomaneoSolicitud|
|precioClase|Datos de precio por clase de<br>tabaco.|1..*|PrecioClaseSolicit<br>ud|



57 

|**Campo**|**Descripción**|**Multipli**<br>**cidad**|**Tipo**|
|---|---|---|---|
|retencion|Rentención.|0..*|RetencionSolicitud|
|tributo|Tributo.|0..*|TributoSolicitud|
|**LiquidacionAjuste**|**Solicitud:**|||
|tipoComprobante|Tipo de comprobante.|1..1|TipoComprobante|
|nroComprobante|Número de comprobante|1..1|NroComprobante|
|fechaAjusteLiquid<br>acion|Fecha de ajuste de<br>liquidación.|1..1|date|
|puntoVenta|Punto de venta.|1..1|PuntoVenta|
|iibbEmisor|N° de Ingresos Brutos del<br>emisor.|0..1|IIBB|
|codDepositoAcopi<br>o|Código depósito de acopio.|1..1|long|
|tipoAjuste|Tipo de ajuste.|1..1|TipoAjuste|
|comprobanteAAju<br>star|Comprobante a ajustar.|1..*|ComprobanteAAju<br>star|
|cuitReceptor|CUIT del receptor|1..1|CUIT|
|iibbReceptor|N° de Ingresos Brutos del<br>receptor.|0..1|IIBB|
|fechaInicioActivida <br>|Fecha de inicio de<br>|1..1|date|
|d<br>**ComprobanteAAju**|actividades.<br>**star:**|||
|tipoComprobante|Tipo de comprobante.|1..1|TipoComprobante|
|puntoVenta|Punto de venta.|1..1|PuntoVenta|
|nroComprobante|Número de comprobante.|1..1|NroComprobante|
|**LiquidacionDetalle**|**:**|||



58 

|**Campo**|**Descripción**|**Multipli**<br>**cidad**|**Tipo**|
|---|---|---|---|
|cabecera|Datos de cabecera.|0..1|CabeceraLiquidaci<br>on|
|emisor|Datos de emisor.|0..1|EmisorDetalle|
|receptor|Datos receptor.|0..1|ReceptorDetalle|
|datosOperacion|Datos de operación.|0..1|DatosOperacionDe<br>talle|
|detalleOperacion|Detalle de operación.|0..1|DetalleOperacionLi<br>quidacion|
|retencion|Retención.|0..*|RetencionDetalle|
|tributo|Tributo|0..*|TributoDetalle|
|totalesOperacion|Importes totales de la<br>operación.|0..1|TotalesOperacion|
|caeAjustado|CAE ajustado.|0..*|long|
|pdf|Datos binarios archivo pdf.|0..1|base64Binary|
|**LiquidacionDetall**|**eRespuesta:**|||
|liquidacion|Datos de liquidación.|0..1|LiquidacionDetalle|
|errores|Listado de errores.|0..1|Errores|
|**LiquidacionSolicit**|**ud:**|||
|tipoComprobante|Tipo de comprobante.|1..1|TipoComprobante|
|nroComprobante|Número de comprobante.|1..1|NroComprobante|
|puntoVenta|Punto de venta.|1..1|PuntoVenta|
|iibbEmisor|N° de Ingresos Brutos del<br>emisor.|0..1|IIBB|
|codDepositoAcopi <br>o|Código de depósito de<br>acopio.|1..1|long|



59 

|**Campo**|**Descripción**|**Multipli**<br>**cidad**|**Tipo**|
|---|---|---|---|
|fechaLiquidacion|Fecha liquidación.|1..1|date|
|tipoCompra|Tipo de compra a<br>productores.|1..1|TipoCompra|
|condicionVenta|Condición de venta.|1..*|CondicionVenta|
|variedadTabaco|Variedad tabaco.|1..1|CodigoVariedadTa<br>baco|
|codProvinciaOrige <br>nTabaco|Código provincia de origen de<br>tabaco.|0..1|CodigoProvincia|
|puerta|Puerta.|0..1|Texto20|
|nroTarjeta|Número de tarjeta.|0..1|Texto20|
|horas|Horas.|0..1|Texto20|
|control|Control.|0..1|Texto20|
|nroInterno|Número interno.|0..1|Texto20|
|fechaInicioActivida<br>|Fechainiciodeactividades|11|date|
|d<br>**PrecioClaseAjuste**|.<br>**Solicitud:**|..||
|claseTabaco|Código clase tabaco.|1..1|CodigoClaseTabac<br>o|
|totalKilos|Total kilos.|1..1|Kilogramos|
|totalFardos|Total fardos.|1..1|CantidadFardos|
|precio|Precio|11|Importe|
|**PrecioClaseSolicit**|.<br>**ud:**|..||
|claseTabaco|Código clase tabaco.|1..1|CodigoClaseTabac<br>o|
|precio|Precio.|1..1|Importe|



60 

|**Campo**|**Descripción**|**Multipli**<br>**cidad**|**Tipo**|
|---|---|---|---|
|**ReceptorDetalle:**||||
|cuit|Número de CUIT.|0..1|long|
|razonSocial|Razón social.|0..1|string|
|situacionIVA|Situación respecto al IVA.|0..1|string|
|domicilio|Domicilio fiscal.|0..1|string|
|nombreLocalidad|Nombre de localidad.|0..1|string|
|codProvincia|Código de provincia|0..1|int|
|iibb|Número de Ingresos Brutos.|0..1|string|
|nroSocio|Número de socio.|0..1|string|
|nroFET|Número de FET.|0..1|string|
|**ReceptorSolicitud**|**:**|||
|cuit|Número de CUIT.|1..1|CUIT|
|iibb|Número de Ingresos Brutos.|0..1|IIBB|
|nroSocio|Número de socio.|0..1|Texto20|
|nroFET|Número de FET.|0..1|Texto15|
|**RetencionDetalle:**||||
|codigo|Código retención.|0..1|string|
|descripcion|Descripción retención.|0..1|string|
|importe|Importe.|0..1|double|
|**RetencionSolicitu**|**d:**|||
|codRetencion|Código de retención.|1..1|CodigoRetencionT<br>ributo|



61 

|**Campo**|**Descripción**|**Multipli**<br>**cidad**|**Tipo**|
|---|---|---|---|
|descripcion|Descripción retención.|0..1|Texto80|
|importe|Importe.|1..1|ImporteTributoRet<br>encion|



**Nota** : El campo <descripcion> es obligatorio cuando la retención es del tipo “Otra”. 

|**RomaneoDetalleL**|**iquidacion:**|||
|---|---|---|---|
|nroRomaneo|Número de romaneo.|0..1|long|
|fechaRomaneo|Fecha de romaneo.|0..1|date|
|detalleClase|Detalle de clase.|0..*|ClaseLiquidacionD<br>|
|**RomaneoSolicitud**<br>|**:**<br>||etalle<br>|
|nroRomaneo|Número de romaneo.|1..1|NroRomaneo|
|fechaRomaneo|Fecha de romaneo.|1..1|date|
|fardo|Datos de fardo.|1..*|FardoSolicitud|
|**TotalesOperacion:**<br>|Resumen de importes totale<br>|s de la liquid<br>|ación.<br>|
|importeNeto|Importe neto.|0..1|double|
|alicuotaIVA|Alícuota IVA.|0..1|double|
|importeIVA|Importe IVA.|0..1|double|
|subtotal|Subtotal.|0..1|double|
|totalRetenciones|Total retenciones|0..1|double|
|totalTributos|Total tributos.|0..1|double|
|total|Total.|0..1|double|
|**TotalesPorPrecioC**|**laseRespuesta:**|||



62 

|**Campo**|**Descripción**|**Multipli**<br>**cidad**|**Tipo**|
|---|---|---|---|
|codClase|Código clase.|0..1|string|
|descripcionClase|Descripción clase.|0..1|string|
|totalFardos|Cantidad total de fardos.|0..1|int|
|totalKilos|Total de kilogramos.|0..1|int|
|precioXKilo|Precio por kilogramo.|0..1|float|
|**TributoDetalle:**||||
|codigo|Código tributo.|0..1|string|
|descripcion|Descripción tributo.|0..1|string|
|baseImponible|Base Imponible.|0..1|float|
|alicuota|Alícuota.|0..1|float|
|importe|Importe|01|double|
|**TributoRespuesta**|.<br>**:**<br>|..||
|codigo|Código tributo.|0..1|string|
|descripcion|Descripción tributo.|0..1|string|
|**TributoSolicitud:**||||
|codigoTributo|Código tributo.|1..1|CodigoRetencionT<br>ributo|
|descripcion|Descripción tributo.|0..1|Texto80|
|baseImponible|Base imponible.|1..1|Importe|
|alicuota|Alícuota.|1..1|AlicuotaTributo|
|importe|Importe.|1..1|ImporteTributoRet<br>encion|
|**VariedadTabaco:**||||



63 

|**Campo**|**Descripción**|**Multipli**<br>**cidad**|**Tipo**|
|---|---|---|---|
|codigo|Código.|1..1|string|
|descripcion|Descripción.|1..1|string|
|clase|Código y descripción de clase<br>|0..*|CodigoDescripcion|
|**FleteDetalle:**|de tabaco.|||
|descripcion|Descripción.|1..1|Texto20|
|importe|Importeflete.|1..1|ImporteFlete|
|**BonificacionDetall**|<br>**e**|||
|porcentaje|Porcentaje bonificación.|1..1|Porcentaje|
|importe|Importebonificación|11|Importe|
|**GenerarAjusteFisi**|.<br>**coSolicitud**|..||
|tipoComprobante|Tipo de comprobante.|1..1|TipoComprobante|
|puntoVenta|Punto de venta.|1..1|PuntoVenta|
|nroComprobante|Número de comprobante.|1..1|NroComprobante|
|fechaLiquidacion|Fecha de liquidación.|1..1|date|
|fechaInicioActivida <br>d|Fecha de inicio de<br>actividades.|1..1|date|
|comprobanteAAju <br>star|Datos del comprobante a<br>ajustar.|..1<br>1|ComprobanteAAju<br>star|



_Tabla 3: Tipos de Datos Complejos_ 

### **4 Anexos** 

#### **4.1 Validaciones / errores de Negocio** 

Estado Operación: R(Rechazada), A(Aceptada). 

64 

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**0001**|No se encuentra la dirección IP del equipo utilizado para<br>emitir el comprobante.|R|
|**0002**|No se encuentra la cuit del representante conectado al<br>servicio.|R|
|**1000**|La CUIT ingresada se encuentra pasiva o inactiva en el<br>PUC.|R|
|**1001**|La CUIT ingresada registra inconvenientes en el<br>domicilio.|R|
|**1002**|Usted no posee alta en ninguna actividad.|R|
|**1003**|No posee puntos de venta habilitados para el actual<br>sistema de ingreso.|R|
|**1004**|La CUIT no registra alta en IVA.|R|
|**1005**|El punto de venta es un dato obligatorio y no puede ser<br>nulo.|R|
|**1006**|El punto de venta ingresado no es válido.|R|
|**1011**|La CUIT no se encuentra activa en el registro de<br>acopiadores de tabaco.|R|
|**1012**|La fecha de liquidación no puede diferir en más de 10<br>días anteriores o posteriores a la fecha actual.|R|
|**013**<br>**1**|La fecha de comprobante no puede ser anterior a la<br>fecha del último comprobante generado para el mismo<br>punto de venta.|R|
|**1014**|Tipo de comprobante no válido para la cuit de receptor.<br>La misma corresponde a tipo A.|R|
|**1015**|Tipo de comprobante no válido para la cuit de receptor.<br>La misma corresponde a tipo B.|R|
|**1016**|El emisor no puede ser la misma persona que el<br>receptor.|R|
|**1018**|La CUIT ingresada como receptor es inválida o<br>inexistente.|R|



65 

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**1019**|La CUIT del Receptor no registra posición frente al IVA.|R|
|**024**<br>**1**|La descripción de condición de venta es obligatoria para<br>el tipo 'Otra'.|R|
|**1025**|Uno o más códigos de condición de venta ingresados no<br>son válidos.|R|
|**1026**|Una o más condiciones de venta están repetidas.|R|
|**1027**|La descripción de condición de venta solo se define para<br>el tipo 'Otra'.|R|
|**1034**|La fecha de romaneo no puede ser posterior a la fecha<br>de liquidación.|R|
|**1037**|El código de clase correspondiente al fardo a agregar es<br>inválido.|R|
|**1039**|Un código de trazabilidad de un fardo que intenta<br>agregar, ya fue utilizado en otra liquidación.|R|
|**1041**|Uno o más fardos poseen peso no válido, revise los<br>datos ingresados.|R|
|**1042**|Uno o más fardos no tienen asociada la variedad de<br>tabaco, revise los datos ingresados.|R|
|**1043**|Uno o más fardos tienen asociada una variedad<br>diferente a la seleccionada para la liquidación, revise los<br>datos ingresados.|R|
|**1044**|El código de trazabilidad del fardo que intenta agregar a<br>la liquidación, ya fue agregado.|R|
|**1045**|No existe el Fardo referenciado para eliminar.|R|
|**1046**|El valor ingresado en el campo Compra de Tabaco<br>Verde a Productores no es válido.|R|
|**1047**|El valor ingresado en el campo Variedad de Tabaco no<br>es válido.|R|
|**048**<br>**1**|El valor ingresado en el campo provincia de Origen del<br>Tabaco no es válido.|R|



66 

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**1049**|Romaneo que intenta agregar ya fue agregado a la<br>liquidación.|R|
|**1050**|El romaneo al que intenta agregar un fardo es<br>inexistente.|R|
|**1051**|Es obligatorio referenciar la clase de tabaco para<br>establecer su precio.|R|
|**1052**|Una o más clases de tabaco a las que se intenta<br>establecer precio no fueron referenciadas por ningún<br>fardo, o bien hay fardos con clase sin precio.|R|
|**1053**|El precio para cada clase referenciada por los fardos es<br>obligatorio.|R|
|**1054**|El uno o más precios de clase ingresados no son<br>válidos.|R|
|**1055**|El código de Retención o Tirbuto es obligatorio, ya sea<br>para agregar o eliminar alguno de ellos.|R|
|**1056**|Uno o más códigos de retención o tributo ingresados no<br>son válidos.|R|
|**1057**|Una o más retenciones o tributos poseen código de<br>identificación repetido.|R|
|**1058**|Una o más retenciones agregadas no posee importe, es<br>un dato obligatorio.|R|
|**1059**|La Descripción es un dato obligatorio para el tributo<br>Otro.|R|
|**1060**|Uno o más tributos agregados no posee base imponible,<br>es un dato obligatorio.|R|
|**1061**|Uno o más tributos agregados posee importe menor o<br>igual a cero, el mismo no es válido.|R|
|**1062**|Uno o más tributos agregados no posee importe, es un<br>dato obligatorio.|R|



67 

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**1063**|El sistema de ingreso es un dato obligatorio y no puede<br>ser nulo.|R|
|**1064**|Sistema de ingreso inválido.|R|
|**1065**|El número de comprobante no puede ser nulo para una<br>transacción por Web-Service.|R|
|**1066**|Error de autorización de número de comprobante.<br>{Detalle de error}|R|
|**1067**|Un código de trazabilidad de un fardo que intenta<br>agregar, está siendo utilizado más de una vez en la<br>misma liquidación.|R|
|**1068**|El código de depósito de acopio ingresado no es válido<br>para la CUIT del emisor.|R|
|**069**<br>**1**|No se encontraron depósitos de acopio para la CUIT del<br>emisor.|R|
|**1070**|La Descripción es un dato obligatorio para la retención<br>del tipo "Otra".|R|
|**1071**|Número de Comprobante no válido.|R|
|**1072**|El importe total de la liquidación o ajuste debe ser mayor<br>a cero.|R|
|**1076**|La fecha de inicio de actividad debe ser anterior a la<br>fecha actual.|R|
|**110**<br>**1**|Falta ingresar los valores de ajuste, son datos<br>obligatorios.|R|
|**1111**|Se registra una inconsistencia en alguno de los valores<br>de ajuste ingresados. Controle que los datos de clase de<br>tabaco y totales de ajuste sean los correctos.|R|
|**112**<br>**1**|Falta ingresar datos de ajuste para alguna de las clases<br>de tabaco referenciada por los CAEs.|R|
|**1113**|Se han ingresado precios de clases que no son<br>necesarios. Debe eliminar los mismos.|R|
|**1114**|El ajuste debe tener al menos un certificado asociado.|R|
|**1115**|El campo 'Descripción no debe superar los 80<br>caracteres.|R|



68 

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**1116**|La fecha del CAE que intenta ajustar es posterior a la<br>fecha de liquidación de ajuste. Debe ser menor o igual a<br>la misma.|R|
|**1117**|Para generar un comprobante de ajuste debe agregar al<br>menos un comprobante correspondiente a una<br>liquidación.|R|
|**1118**|Uno o más comprobantes que intenta ajustar,<br>pertenecen a liquidaciones emitidas para distintos<br>vendedores.|R|
|**1119**|El comprobante ingresado no corresponde a una<br>liquidación emitida por el actual ciudadano.|R|
|**1120**|El comprobante ingresado es inexistente.|R|
|**1121**|El comprobante que intenta ajustar ya fue agregado al<br>presente ajuste.|R|
|**1122**|El comprobante ingresado pertenece a una liquidación<br>emitida para un receptor distinto.|R|
|**1123**|El comprobante ingresado no corresponde a una<br>liquidación.|R|
|**1124**|El comprobante ingresado coresponde a una liquidación<br>de tabaco de distinta variedad.|R|
|**125**<br>**1**|El ajuste debe tener al menos un comprobante asociado.|R|
|**1126**|La fecha del CAE que intenta ajustar es posterior a la<br>fecha de liquidación de ajuste. Debe ser menor o igual a<br>la misma.|R|
|**127**<br>**1**|No hay datos para los comprobantes ingresados, o bien,<br>alguno de ellos corresponde a un ajuste.|R|
|**1128**|El código de clase de tabaco es inválido.|R|
|**1129**|La cantidad de fardos es inválida.|R|
|**1130**|La cantidad de kilos es inválida.|R|
|**1131**|El campo descripción de tributo sólo debe enviarse si el<br>tributo es del tipo 'Otros'.|R|
|**132**<br>**1**|El código de uno de los tributos ingresado es incorrecto.|R|



69 

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**1133**|El código de una de las retenciones ingresada es<br>incorrecto.|R|
|**1134**|Para realizar un ajuste físico se de debe cargar<br>exactamente un comprobante asociado.|R|
|**1135**|El comprobante ingresado ya fue ajustado previamente.|R|
|**1136**|El tipo de comprobante del ajuste debe ser el mismo que<br>el del comprobante a ajustar.|R|
|**1200**|El tipo de liquidación seleccionado en la consulta es<br>inválido.|R|
|**201**<br>**1**|El código de liquidación consultado es inválido.|R|



_Tabla 4: Código y descripción de errores / validaciones_ 

#### **4.2 Aclaraciones y definiciones** 

1. Los atributos <token> y <sign> tienen longitud variable según la respuesta del WSAA. 

2. El formato para el tipo fecha ( _date_ ) es AAAA-MM-DD sin huso horario. 

3. El método de redondeo utilizado es _<u>Round Half Even</u>_ a dos decimales: Redondea al “vecino más cercano” y en caso de ser equidistantes a ambos vecinos redondea al vecino par. 

#### **4.3 Definiciones y Abreviaturas** 

**CAE:** Código de Autorización Electrónico. **CAI:** Código de Autorización de Impresión. **WS** : Web Services. **WSDL** : Web Services Description Language. 

**WSAA** : Web Service de Autenticación y Autorización. 

#### **4.4 Histórico de Modificaciones** 

##### **4.4.1 Versión 1.1 (29/01/2016)** 

###### **Modificaciones** 

- Multiplicidad en tipos de datos simples. 

70 

- Validaciones / errores. 

- Tipos simples: 

   - PuntoVenta: Acepta 5 dígitos en lugar de 4. 

   - IIBB. 

- Tipos Complejos: 

   - CabeceraLiquidacion 

   - EmisorDetalle 

   - ReceptorDetalle 

   - LiquidacionSolicitud: Se agregó el campo <fechaInicioActividad>. 

   - LiquidacionDetalle: Se agregó el atributo <caeAjustado>, el cual informa, en caso de ajuste, un listado de los CAEs ajustados. 

##### **4.4.2 Versión 1.2 (18/04/2016)** 

###### **Modificaciones** 

- Tipos simples: 

   - PuntoVenta: Acepta 5 dígitos en lugar de 4. 

   - IIBB. 

- Tipos Complejos: 

   - CabeceraLiquidacion 

   - EmisorDetalle 

   - ReceptorDetalle 

###### **Agregados** 

- LiquidacionSolicitud: Se agregó el campo <fechaInicioActividad>. 

- LiquidacionDetalle: Se agregó el campo <caeAjustado>, el cual informa, en caso de ajuste, un listado de los CAEs ajustados. 

##### **4.4.3 Versión 1.3 08/11/2016** 

###### **Agregados** 

- Métodos: 

   - generarAjusteFisico 

- Tipos simples: 

   - ImporteFlete 

71 

   - Porcentaje 

- Tipos complejos: 

- GenerarAjusteFisicoSolicitud 

- ◦ FleteDetalle ◦ BonificacionDetalle 

- • Validaciones: ◦ 1134, 1135, 1136 

##### **4.4.4 Versión 1.4 (11/01/2019)** 

**Modificaciones** : 

- Corrección URL Visualización WSDL en Producción. 

72 

