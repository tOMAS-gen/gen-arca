---
source_pdf: registroICBD__manual_wsicdb1.2.pdf
pages: 41
---

> **Fuente original:** [registroICBD__manual_wsicdb1.2.pdf](../../assets/pdf/registroICBD__manual_wsicdb1.2.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/registroICBD__manual_wsicdb1.2.pdf-0001-00.png)



![](images/registroICBD__manual_wsicdb1.2.pdf-0001-01.png)


**Registro de Beneficios Fiscales en el Impuesto sobre los Créditos y Débitos en Cuentas Bancarias y Otras** 

**Web Service IcdbService** 

**Versión 1.2** 

21/12/2016 

Manual para el Desarrollador 


![](images/registroICBD__manual_wsicdb1.2.pdf-0001-07.png)



![](images/registroICBD__manual_wsicdb1.2.pdf-0002-00.png)


### **Índice** 

|1 Introducción.........................................................................................................................4|
|---|
|1<br>.1 Objetivo........................................................................................................................4|
|1<br>.2 Alcance........................................................................................................................4|
|2 WebService.........................................................................................................................4|
|2.1 Sitio de consulta y canal deatención...........................................................................4<br>|
|2.2 URLs............................................................................................................................5|
|2.3 Autenticación................................................................................................................5|
|2.4 TratamientodeErrores..................................................................................................5<br>|
|2.5 Métodos.......................................................................................................................7|
|2<br>.5.1 Consulta denovedades.........................................................................................7<br>|
|2.5.1.1 Solicitud.........................................................................................................7|
|2.5.1.2 Respuesta.....................................................................................................8|
|2.5.1.3 Ejemplos........................................................................................................8|
|2<br>.5.2 Verificación delservicio.........................................................................................9|
|2.5.2.1 Solicitud.........................................................................................................9|
|2.5.2.2 Respuesta.....................................................................................................9<br>|
|2.5.2.3 Ejemplos......................................................................................................10|
|2<br>.5.3 Consulta de estadosdecuenta............................................................................10|
|2.5.3.1 Solicitud.......................................................................................................10|
|2.5.3.2 Respuesta...................................................................................................11<br>|
|2.5.3.3 Ejemplos......................................................................................................11|
|2<br>.5.4 Consulta debeneficios........................................................................................12|
|2.5.4.1 Solicitud.......................................................................................................12|
|2.5.4.2 Respuesta...................................................................................................12|
|2.5.4.3 Ejemplos......................................................................................................13|
|2<br>.5.5 Consulta deestados............................................................................................22|
|2.5.5.1 Solicitud.......................................................................................................22|
|2.5.5.2 Respuesta...................................................................................................23|
|2.5.5.3 Ejemplos......................................................................................................23<br>|
|2<br>.5.6 Consulta de ente exento por laLey25413..........................................................24<br>|
|2.5.6.1 Solicitud.......................................................................................................24|
|2.5.6.2 Respuesta...................................................................................................25|
|2.5.6.3 Ejemplos......................................................................................................25<br>|
|2<br>.5.7 Consulta deregistrosinscriptos...........................................................................26|
|2.5.7.1 Solicitud.......................................................................................................26|
|2.5.7.2 Respuesta...................................................................................................26|
|2.5.7.3 Ejemplos......................................................................................................27|
|2<br> <br>.5.8 Consulta de entes exentos por laLay25143.......................................................28|
|2.5.8.1 Solicitud.......................................................................................................28|
|2.5.8.2 Respuesta...................................................................................................28|
|2.5.8.3 Ejemplos......................................................................................................28<br><br>|
|3<br>Definiciones deTiposdeDatos...........................................................................................29|
|3<br>.1 Tiposde DatosSimples...............................................................................................29|
|3<br>.2 Tiposde DatosComplejos...........................................................................................30|
|4<br>Anexos...............................................................................................................................33|
|4.1 Validaciones / erroresdeNegocio...............................................................................33|
|4.2 Aclaraciones ydefiniciones........................................................................................34|
|4.3 Abreviaturas...............................................................................................................34|



|4<br>.4 Tabladebeneficios......................................................................................................34|
|---|
|4<br>.5 HistóricodeModificaciones.........................................................................................39|
|4<br>.5.1Versión1.2(27/07/2016).......................................................................................39|
|4<br>.5.2Versión1.1(16/06/2016).......................................................................................39|
|4<br>.5.3Versión1.2(21/12/2016).......................................................................................39|
|Índice de Tablas|
|Tabla 1: URLs de Testing y Producción del Web Service......................................................5|
|Tabla 2: Tipos de Datos Simples..........................................................................................30|
|Tabla 3: Tipos de Datos Complejos.....................................................................................33|
|Tabla 4: Código y descripción de errores / validaciones.....................................................34|
|Tabla 5: Detalle Beneficios...................................................................................................39|



```
3
```


![](images/registroICBD__manual_wsicdb1.2.pdf-0004-00.png)


# **1 Introducción** 

## **1.1 Objetivo** 

El objetivo del presente documento es brindar la información necesaria para desarrollar un cliente del WS (Web Services – Servicios Web) Registro de Beneficios Fiscales en el Impuesto sobre los Créditos y Débitos en Cuentas Bancarias y Otras 

## **1.2 Alcance** 

Comprende desde la definición del WSDL hasta las validaciones de negocio que realizará cada servicio. 

En resumen, se pueden llevar a cabo las siguientes operaciones: 

- Consultas: 

   - Estados y cambios de estado de cuentas de clientes según distintos parámetros. 

   - Beneficios existentes. 

   - Estados existentes. 

   - Entes públicos. 

# **2 Web Service** 

## **2.1 Sitio de consulta y canal de atención** 

Para consultas acerca de la arquitectura de Web Services, autenticación y autorización dirigirse a http://www.arca.gob.ar/ws/. 

Las consultas sobre aspectos técnicos del WS deberán ser remitidas a la cuenta <u>sri@arca.gob.ar. Para su mejor tratamiento, se solicita detallar en el asunto la</u> denominación del WS y ambiente de que se trate (Producción y Homologación), como así también adjuntar _request_ y _response_ . 

```
4
```

## **2.2 URLs** 

|**Descripción**|**URL**|
|---|---|
|Conexión al servicio en ambiente<br>de_Testing_|https://fwshomo.arca.gov.ar/wsicdb/IcdbService|
|Visualización WSDL en_Testing_|https://fwshomo.arca.gov.ar/wsicdb/IcdbService?<br>wsdl|
|Conexión al servicio en ambiente<br>de Producción|https://serviciosjava.arca.gov.ar/wsicdb/IcdbService|
|Visualización WSDL en|https://serviciosjava.arca.gov.ar/wsicdb/IcdbService|
|Producción|?wsdl|



_Tabla 1: URLs de Testing y Producción del Web Service_ 

## **2.3 Autenticación** 

Para la utilización de los métodos del WS se debe enviar, en cada solicitud, la1 información obtenida del WSAA (Web Service de Autenticación y Autorización), mediante el siguiente esquema: 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <soapenv:Header/> <soapenv:Body> ... <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> ... </soapenv:Body> </soapenv:Envelope>` 

El campo <auth> es del tipo complejo Auth. 

## **2.4 Tratamiento de Errores** 

Los errores son informados en la respuesta o _response_ cuando se detectan fallas de distinta índole; sean producidos por el cliente en el armado de la solicitud o bien errores del lado del servidor en el procesamiento de los datos. 

Los mismos (a exepción de los errores excluyentes) se definen en el _response_ con una estructura de tipo <código> y <descripción>: 

> `<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body>` 

> 1A exepción del método _dummy_ que se describe en secciones posteriores. 

```
5
```

`<ns2:TipoResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <respuesta> ... <errores> < </error> <error> <codigo>código error 2</codigo> <descripcion>descripción error 2</descripcion> </error> ... <error> <codigo>código error n</codigo> <descripcion>descripción error n</descripcion> </error> </errores> ... </respuesta> </ns2:TipoResp> </S:Body> </S:Envelope>` 

Se pueden distinguir los siguientes tipos de errores: 

- de **Formato** : Son aquellos en el armado de la solicitiud o _request_ ; esquema incompleto, error de tipo de dato (por ej. enviar una cadena de caracteres en un campo numérico) y orden incorrecto en los elementos de la solicitud. Algunos ejemplos de estos errores son: 

|**Código**|**Descripción**|
|---|---|
|cvc-type.3.1.3|The value 'xxxxx' of element 'periodo' is not<br>valid.|
|cvc-complex-type.2.4.a|Invalid content was found starting with<br>element 'fecha'. One of '{cbu}' is expected.|



- **Internos** : Originados por problemas de infraestructura en el lado del servidor. Los posibles errores de este tipo son: 

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**500**|Error general de aplicación.|Rechazada|
|**550**|Error al generar el archivo pdf.|Aceptada|
|**700**|Error de sincronismo.|Rechazada|
|**800**|Servicio no disponible.|Rechazada|



```
6
```

- de **Negocio** : Originados por validaciones lógicas del negocio. Consulte el Anexo <u>Validaciones de Negocio</u> para las definiciones de estos errores. 

- **Excepcionales** : Los errores excepcionales poseen una estructura diferente siendo englobados en la etiqueta <S:Fault>: 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <S:Fault xmlns:ns4=` _"http://www.w3.org/2003/05/soap-envelope"_ `> <faultcode>S:Client</faultcode> <faultstring>Couldn't create SOAP message due to exception: XML reader error: com.ctc.wstx.exc.WstxEOFException: Unexpected EOF; was expecting a close tag for element &lt;soapenv:Envelope> at [row,col {unknown-source}]: [2,3]</faultstring> </S:Fault> </S:Body> </S:Envelope>` 

Algunos errores son excluyentes, es decir, invalidan la solicitud y se produce un rechazo de la operación que se intenta realizar. Otros errores son admitidos y no cancelan la operación. 

## **2.5 Métodos** 

### **2.5.1** **<mark>Consulta de novedades</mark>** 

**Nombre método** : consultarNovedadesPorFecha 

**Descripción:** Consulta de los cambios de estado de las cuentas de sus clientes, recibiendo como parámetro la fecha de cambio de estado. 

#### **2.5.1.1 Solicitud** 

##### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarNovedadesPorFechaReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> <solicitud> <fecha>?</fecha> </solicitud> </wsl:ConsultarNovedadesPorFechaReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarNovedadesPorFechaReq> es del tipo ConsultarNovedadesPorFechaRequest que engloba los elementos <auth> y 

```
7
```

<solicitud> del tipo Auth y ConsultarNovedadesPorFechaSolicitud respectivamente. 

#### **2.5.1.2 Respuesta** 

##### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarNovedadesPorFechaResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <respuesta> <registro> <cuit>?</cuit> <cbu>?</cbu> <codigoBeneficio>?</codigoBeneficio> <codigoEstado>?</codigoEstado> <fechaVigencia>?</fechaVigencia> </registro> </respuesta> </ns2:ConsultarNovedadesPorFechaResp> </S:Body> </S:Envelope>` 

Donde <ConsultarNovedadesPorFechaResp> es del tipo ConsultarNovedadesPorFechaResponse y contiene la etiqueta <respuesta> del tipo ConsultarNovedadesPorFechaRespuesta. 

##### **2.5.1.3 Ejemplos** 

##### **Solicitud** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsic=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <soapenv:Header/> <soapenv:Body> <wsic:ConsultarNovedadesPorFechaReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> <solicitud> <fecha>2016-05-18</fecha> </solicitud> </wsic:ConsultarNovedadesPorFechaReq> </soapenv:Body> </soapenv:Envelope>` 

##### **Respuesta** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarNovedadesPorFechaResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <respuesta> <registro> <cuit>12345678901</cuit> <cbu>1234567890123456789012</cbu> <codigoBeneficio>4</codigoBeneficio>` 

```
8
```

```
<codigoEstado>UI</codigoEstado>
<fechaVigencia>2016-05-18</fechaVigencia>
</registro>
<registro>
<cuit>12345678901</cuit>
<cbu>1234567890123456789012</cbu>
<codigoBeneficio>2</codigoBeneficio>
<codigoEstado>AC</codigoEstado>
<fechaVigencia>2016-05-18</fechaVigencia>
</registro>
<registro>
<cuit>12345678901</cuit>
<cbu>1234567890123456789012</cbu>
<codigoBeneficio>26</codigoBeneficio>
<codigoEstado>BA</codigoEstado>
<fechaVigencia>2016-05-18</fechaVigencia>
</registro>
</respuesta>
</ns2:ConsultarNovedadesPorFechaResp>
</S:Body>
</S:Envelope>
```

### **2.5.2** **<mark>Verificación del servicio</mark>** 

**Nombre método:** dummy 

**Descripción:** El método _dummy_ verifica el estado y la disponibilidad de los elementos principales del servicio (aplicación, autenticación y base de datos). 

#### **2.5.2.1 Solicitud** 

##### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <soapenv:Header/> <soapenv:Body/> </soapenv:Envelope>` 

#### **2.5.2.2 Respuesta** 

##### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:dummyResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <respuesta> <appserver>?</appserver> <authserver>?</authserver> <dbserver>?</dbserver> </respuesta> </ns2:dummyResp> </S:Body> </S:Envelope>` 

Donde <DummyResp> es del tipo DummyResponse y contiene la etiqueta <respuesta> del tipo DummyRespuesta. 

```
9
```

#### **2.5.2.3 Ejemplos** 

##### **Solicitud 1** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <soapenv:Header/> <soapenv:Body/> </soapenv:Envelope>` 

##### **Respuesta 1** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:DummyResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <respuesta> <appserver>OK</appserver> <authserver>OK</authserver> <dbserver>OK</dbserver> </respuesta> </ns2:DummyResp> </S:Body> </S:Envelope>` 

### **2.5.3** **<mark>Consulta de estados de cuenta</mark>** 

**Nombre método** : consultarEstadoCuentaPorFecha 

**Descripción:** Método que permite la consulta de estados de cuenta según distintos parámetros: 

- CUIT del banco. 

- CUIT del titular del beneficio. 

- Fecha. 

#### **2.5.3.1 Solicitud** 

##### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarEstadoCuentaPorFechaReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> <solicitud> <cuitCliente>?</cuitCliente> <cbu>?</cbu> <fecha>?</fecha> </solicitud> </wsl:ConsultarEstadoCuentaPorFechaReq> </soapenv:Body> </soapenv:Envelope>` 

Donde 

<ConsultarEstadoCuentaPorFechaReq> 

es 

del tipo 

```
10
```

ConsultarEstadoCuentaPorFechaRequest que engloba los elementos <auth> y <solicitud> del tipo Auth y ConsultarEstadoCuentaPorFechaSolicitud respectivamente. 

#### **2.5.3.2 Respuesta** 

##### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarEstadoCuentaPorFechaResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <respuesta> <registro> <cuit>?</cuit> <cbu>?</cbu> <codigoBeneficio>?</codigoBeneficio> <codigoEstado>?</codigoEstado> <fechaVigencia>?</fechaVigencia> </registro> </respuesta> </ns2:ConsultarEstadoCuentaPorFechaResp> </S:Body> </S:Envelope>` 

Donde <ConsultarNovedadesPorFechaResp> es del tipo ConsultarNovedadesPorFechaResponse y contiene la etiqueta <respuesta> del tipo ConsultarNovedadesPorFechaRespuesta. 

##### **2.5.3.3 Ejemplos** 

##### **Solicitud** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsic=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <soapenv:Header/> <soapenv:Body> <wsic:ConsultarEstadoCuentaPorFechaReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> <solicitud> <cuitCliente>12345678901</cuitCliente> <cbu>0110659230065901863283</cbu> <fecha>2016-05-18</fecha> </solicitud> </wsic:ConsultarEstadoCuentaPorFechaReq> </soapenv:Body> </soapenv:Envelope>` 

##### **Respuesta** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarEstadoCuentaPorFechaResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `>` 

```
11
```

```
<respuesta>
<registro>
<cuit>12345678901</cuit>
<cbu>0110659230065901863283</cbu>
<codigoBeneficio>4</codigoBeneficio>
<codigoEstado>AC</codigoEstado>
<fechaVigencia>2016-05-18</fechaVigencia>
</registro>
</respuesta>
</ns2:ConsultarEstadoCuentaPorFechaResp>
</S:Body>
</S:Envelope>
```

### **2.5.4** **<mark>Consulta de beneficios</mark>** 

**Nombre método** : consultarBeneficios 

**Descripción:** Método que retorna un listado con la información de cada uno de los beneficios existentes. 

#### **2.5.4.1 Solicitud** 

##### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarBeneficiosReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarBeneficiosReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarBeneficiosReq> es del tipo ConsultarBeneficiosRequest que engloba un único elemento <auth> del tipo Auth. 

#### **2.5.4.2 Respuesta** 

##### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarBeneficiosResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <respuesta> <beneficio> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> <norma>?</norma> <articulo>?</articulo> <inciso>?</inciso> </beneficio>` 

```
12
```

```
</respuesta>
</ns2:ConsultarBeneficiosResp>
</S:Body>
</S:Envelope>
```

Donde <ConsultarBeneficiosResp> es del tipo ConsultarBeneficiosResponse y contiene la etiqueta <respuesta> del tipo ConsultarBeneficiosRespuesta. 

##### **2.5.4.3 Ejemplos** 

##### **Solicitud** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsic=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <soapenv:Header/> <soapenv:Body> <wsic:ConsultarBeneficiosReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsic:ConsultarBeneficiosReq> </soapenv:Body> </soapenv:Envelope>` 

##### **Respuesta** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarBeneficiosResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <respuesta> <beneficio> <codigoDescripcion> <codigo>1</codigo> <descripcion>Débitos y Créditos en cuenta corriente cuando se trate de Obra Sociales creadas o reconocidas por normas legales, nacionales o provinciales.</descripcion> </codigoDescripcion> <norma>Anexo del Decreto N° 380/2001</norma> <articulo>7°</articulo> <inciso>Primer párrafo</inciso> </beneficio> <beneficio> <codigoDescripcion> <codigo>2</codigo> <descripcion>Sujetos que concurrentemente tengan exenta y/o no alcanzada en el Impuesto al Valor Agregado la totalidad de las operaciones que realizan y resulten exentos del Impuesto a las Ganancias.</descripcion> </codigoDescripcion> <norma>Anexo del Decreto N° 380/2001</norma> <articulo>7°</articulo> <inciso>Primer párrafo</inciso> </beneficio> <beneficio> <codigoDescripcion> <codigo>3</codigo> <descripcion>Sujetos que concurrentemente tengan exenta y/o` 

```
13
```

```
no alcanzada en el Impuesto al Valor Agregado la totalidad de las operaciones
que realizan y resulten exentos del Impuesto a las Ganancias.
Mutuales.</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>7°</articulo>
<inciso>Primer párrafo</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>4</codigo>
<descripcion>Débitos y Créditos en cuenta corriente cuando se
trate de Sujetos inscriptos en el Régimen Simplificado -
Monotributo.</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>7°</articulo>
<inciso>Primer párrafo</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>5</codigo>
<descripcion>Débitos y Créditos en cuenta corriente cuando
correspondan exclusivamente a las Transacciones beneficiadas por el régimen de
exenciones impositivas establecido en los artículos 1º, 2º, 3º y 4º de la Ley
Nº 19.640.Con proyecto promovido</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>7°</articulo>
<inciso>Primer párrafo</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>6</codigo>
<descripcion>Débitos y Créditos en cuenta corriente cuando
correspondan exclusivamente a las Transacciones beneficiadas por el régimen de
exenciones impositivas establecido en los artículos 1º, 2º, 3º y 4º de la Ley
Nº 19.640. Sin proyecto promovido</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>7°</articulo>
<inciso>Primer párrafo</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>7</codigo>
<descripcion>Débitos y Créditos en cuenta corriente cuando
correspondan exclusivamente a las Transacciones beneficiadas por el régimen de
exenciones impositivas establecido por las Leyes Nro. 21.608 yNro. 22.021,
con liberación al 100% del Impuesto al Valor Agregado vigente.</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>7°</articulo>
<inciso>Primer párrafo</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>8</codigo>
```

```
<descripcion>Débitos y Créditos en cuenta corriente cuando se
```

```
14
```

```
trate de Corredores y comisionistas de granos.</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>7°</articulo>
<inciso>a.1</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>9</codigo>
<descripcion>Débitos y Créditos en cuenta corriente cuando se
trate de Consignatarios de ganado.</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>7°</articulo>
<inciso>a.1</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>10</codigo>
<descripcion>Débitos y Créditos en cuenta corriente cuando se
trate de Empresas que operen sistemas de tarjetas de crédito, compra y/o
débito</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>7°</articulo>
<inciso>a.2</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>11</codigo>
<descripcion>Débitos y Créditos en cuenta corriente cuando se
trate de Empresas especializadas en el servicio de vales de almuerzo, vales
alimentarios o cajas de alimentos.</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>7°</articulo>
<inciso>a.2</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>12</codigo>
<descripcion>Débitos y Créditos en cuenta corriente cuando se
trate de Empresas especializadas en el servicio de tarjetas de
transporte.</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>7°</articulo>
<inciso>a.2</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>13</codigo>
<descripcion>Débitos y Créditos en cuenta corriente cuando se
trate de Empresas que operen sistemas de transferencias electrónicas por
Internet.</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>7°</articulo>
<inciso>a.3</inciso>
```

```
15
```

```
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>14</codigo>
<descripcion>Débitos y Créditos en cuenta corriente cuando se
trate de Droguerías y distribuidoras de especialidades
medicinales.</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>7°</articulo>
<inciso>a.4</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>15</codigo>
<descripcion>Débitos y Créditos en cuenta corriente cuando se
trate de la Federación Argentina de Cámaras de Farmacias y Cámaras
asociadas.</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>7°</articulo>
<inciso>a.4</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>16</codigo>
<descripcion>Débitos y Créditos en cuenta corriente cuando se
trate de la Confederación Farmacéutica Argentina y Colegios
asociados.</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>7°</articulo>
<inciso>a.4</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>17</codigo>
<descripcion>Débitos y Créditos en cuenta corriente cuando se
trate de Fideicomisos en garantía en los que el fiduciario sea una entidad
financiera.</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>7°</articulo>
<inciso>a.5</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>18</codigo>
<descripcion>Cuentas utilizadas en forma exclusiva para las
operaciones inherentes a su actividad específica y los giros y transferencias
de los que sean ordenantes con igual finalidad por los Mercados autorizados por
la COMISION NACIONAL DE VALORES.</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>a</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
```

```
16
```

```
<codigo>19</codigo>
```

```
<descripcion>Cuentas utilizadas en forma exclusiva para las
operaciones inherentes a su actividad específica y los giros y transferencias
de los que sean ordenantes con igual finalidad por los Agentes de mercados
autorizados por la COMISION NACIONAL DE VALORES.</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>a</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>20</codigo>
```

```
<descripcion>Cuentas utilizadas en forma exclusiva para las
operaciones inherentes a su actividad específica y los giros y transferencias
de los que sean ordenantes con igual finalidad por las Bolsas de comercio que
no tengan organizados mercados de valores y/o cereales.</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>a</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>21</codigo>
```

```
<descripcion>Cuentas utilizadas en forma exclusiva para las
operaciones inherentes a su actividad específica y los giros y transferencias
de los que sean ordenantes con igual finalidad por las Cajas de valores y
entidades de liquidación y compensación de operaciones, autorizadas por la
COMISION NACIONAL DE VALORES.</descripcion>
```

```
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>a</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>22</codigo>
```

```
<descripcion>Cuentas utilizadas en forma exclusiva para las
operaciones inherentes a su actividad específica y los giros y transferencias
de los que sean ordenantes con igual finalidad por las Casas y agencias de
cambio autorizadas por el BANCO CENTRAL DE LA REPUBLICA
ARGENTINA.</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>a</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>23</codigo>
```

```
<descripcion>Fondos comunes de inversión comprendidos en el
primer párrafo del artículo 1º de la Ley N° 24.083</descripcion>
```

```
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>c</inciso>
</beneficio>
<beneficio>
```

```
17
```

```
<codigoDescripcion>
<codigo>24</codigo>
<descripcion>Fideicomisos financieros comprendidos en los
artículos 19 y 20 de la Ley N° 24.441</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>c</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>25</codigo>
<descripcion>Fondos comunes de inversión comprendidos en el
segundo párrafo del artículo 1º de la Ley N° 24.083</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>c</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>26</codigo>
<descripcion>Compañías aéreas</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>c</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>27</codigo>
<descripcion>Empresas dedicadas al servicio electrónico de
pagos y/o cobranzas por cuenta y orden de terceros</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>d</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>28</codigo>
<descripcion>Aseguradoras de Riesgos del
Trabajo</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>e</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>29</codigo>
<descripcion>Compañías de Seguro de Vida</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>e</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
```

```
18
```

```
<codigo>30</codigo>
<descripcion>Compañías de Seguro de Retiro</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>e</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>31</codigo>
<descripcion>Cajas de Previsión Provinciales para
Profesionales</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>e</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>32</codigo>
<descripcion>Cajas Complementarias de Previsión</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>e</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>33</codigo>
<descripcion>Fondos Compensadores de Previsión creados o
reconocidos por normas legales nacionales, provinciales, municipales o de
CABA</descripcion>
```

```
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>e</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>34</codigo>
```

```
19
```

```
<codigo>36</codigo>
<descripcion>Sujetos comprendidos en la Ley N°
24.196</descripcion>
</codigoDescripcion>
<norma>Decreto 380/01</norma>
<articulo>10°</articulo>
<inciso>t</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>37</codigo>
<descripcion>Sujetos comprendidos en la Ley N°
25.080</descripcion>
</codigoDescripcion>
<norma>Decreto 380/01</norma>
<articulo>10°</articulo>
<inciso>t</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>38</codigo>
<descripcion>Sujetos comprendidos en la Ley N°
25.019</descripcion>
</codigoDescripcion>
<norma>Decreto 380/01</norma>
<articulo>10°</articulo>
<inciso>t</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>39</codigo>
<descripcion>Entidades comprendidas en el inciso e) del
artículo 20 de la Ley de Impuesto a las Ganancias</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>v</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>40</codigo>
<descripcion>Cooperadoras escolares comprendidas en la Ley N°
14.613</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>w</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>41</codigo>
<descripcion>Servicios de atención médica integral para la
comunidad comprendidos en la Ley N° 17.102</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>x</inciso>
</beneficio>
<beneficio>
```

```
20
```

```
<codigoDescripcion>
<codigo>42</codigo>
<descripcion>Distribuidores de diarios, revistas y
afines</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>s/n° agregado por Dto. 240/07</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>43</codigo>
```

```
<descripcion>Cuentas bancarias correspondientes a las
misiones diplomáticas y consulares extranjeras acreditadas en la República
Argentina, a condición de reciprocidad</descripcion>
```

```
</codigoDescripcion>
<norma>Ley N° 25.413</norma>
<articulo>2°</articulo>
<inciso>b</inciso>
</beneficio>
<beneficio>
```

```
<codigoDescripcion>
```

```
<codigo>44</codigo>
```

```
<descripcion>Sujetos exentos en virtud de convenios, tratados
o acuerdos internacionales, suscriptos por la Nación y aprobados por
Ley</descripcion>
```

```
</codigoDescripcion>
<norma>Ley N° 25.413</norma>
<articulo>2°</articulo>
<inciso>Penúltimo párrafo</inciso>
</beneficio>
<beneficio>
```

```
<codigoDescripcion>
```

```
<codigo>45</codigo>
```

```
<descripcion>Cuenta utilizada en forma exclusiva en la
administración y manejo de fondos públicos de las que sean cotitulares una
jurisdicción estatal y una entidad civil sin fines de lucro reconocida como
exenta</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>a</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>46</codigo>
<descripcion>Cuenta utilizada en forma exclusiva por la
Empresa Correo Argentino SA</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>k</inciso>
</beneficio>
<beneficio>
```

```
<codigoDescripcion>
<codigo>47</codigo>
```

```
<descripcion>Los débitos y créditos en cuenta corriente,
cuyos titulares sean establecimientos de enseñanza privada e instituciones que
pertenezcan a las entidades del inc. e) del artículo 20</descripcion>
```

```
21
```

```
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>v</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>48</codigo>
<descripcion>Cuentas en las que se depositan exclusivamente
fondos destinados al pago de pensiones y retiros militares y de las fuerzas de
seguridad y policiales, abiertas a nombre de apoderados o mandatarios que
actúan por cuenta y orden de los beneficiarios</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>y</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>49</codigo>
<descripcion>Cuentas utilizadas en forma exclusiva por el
Organismo Encargado del Despacho (OED), en la operatoria de cobros y pagos por
cuenta y orden de los agentes del Mercado Eléctrico Mayorista, regulado por la
Ley Nº 24.065 y sus modificaciones.
</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>z</inciso>
</beneficio>
<beneficio>
<codigoDescripcion>
<codigo>50</codigo>
<descripcion>Cuentas utilizadas en forma exclusiva para la
operatoria del Sistema Unico de Boleto Electrónico (SUBE), por los operadores
de carga que hubieren celebrado el 'Convenio Acuerdo Red de Carga' con las
entidades designadas como administradoras del mismo, en el desarrollo de sus
actividades específicas, que implique el servicio de carga de Tarjetas SUBE y
de Tarjetas Compatibles Autorizadas y/o cualquier otro soporte compatible
determinado por la autoridad de aplicación.</descripcion>
</codigoDescripcion>
<norma>Anexo del Decreto N° 380/2001</norma>
<articulo>10°</articulo>
<inciso>s/n° agregado por Dto. 2008/11</inciso>
</beneficio>
</respuesta>
</ns2:ConsultarBeneficiosResp>
</S:Body>
</S:Envelope>
```

### **2.5.5** **<mark>Consulta de estados</mark>** 

**Nombre método** : consultarEstados 

**Descripción:** Método que retorna un listado de los estados existentes. 

#### **2.5.5.1 Solicitud** 

##### **Esquema** 

```
22
```

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarEstadosReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsl:ConsultarEstadosReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarEstadosReq> es del tipo ConsultarEstadosRequest que engloba un único elemento <auth> del tipo Auth. 

#### **2.5.5.2 Respuesta** 

##### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarEstadosResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <respuesta> <estado> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </estado> </respuesta> </ns2:ConsultarEstadosResp> </S:Body> </S:Envelope>` 

Donde <ConsultarEstadosResp> es del tipo ConsultarEstadosResponse y contiene la etiqueta <respuesta> del tipo ConsultarEstadosRespuesta. 

##### **2.5.5.3 Ejemplos** 

##### **Solicitud** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsic=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <soapenv:Header/> <soapenv:Body> <wsic:ConsultarEstadosReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsic:ConsultarEstadosReq> </soapenv:Body> </soapenv:Envelope>` 

##### **Respuesta** 

```
23
```

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarEstadosResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <respuesta> <estado> <codigoDescripcion> <codigo>AC</codigo> <descripcion>Autorizado</descripcion> </codigoDescripcion> </estado> <estado> <codigoDescripcion> <codigo>BA</codigo> <descripcion>Baja</descripcion> </codigoDescripcion> </estado> <estado> <codigoDescripcion> <codigo>EX</codigo> <descripcion>Excluido</descripcion> </codigoDescripcion> </estado> <estado> <codigoDescripcion> <codigo>UI</codigo> <descripcion>Baja por Uso Indebido</descripcion> </codigoDescripcion> </estado> </respuesta> </ns2:ConsultarEstadosResp> </S:Body> </S:Envelope>` 

### **2.5.6** **<mark>Consulta de ente exento por la Ley 25413</mark>** 

**Nombre método** : consultarEnteExentoLey25413 

**Descripción:** Método que retorna un ente exento por la Ley 25413 según el cuit ingresado. 

#### **2.5.6.1 Solicitud** 

##### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsl=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <soapenv:Header/> <soapenv:Body> <wsl:ConsultarEnteExentoLey25413Req> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> <solicitud> <cuitCliente>?</cuitCliente> </solicitud> </wsl:ConsultarEnteExentoLey25413Req>` 

```
24
```

```
</soapenv:Body>
</soapenv:Envelope>
```

Donde <ConsultarEnteExentoLey25413Req> es del tipo ConsultarEnteExentoLey25413Request que engloba los elementos <auth> y <solicitud> del tipo Auth y ConsultarEnteExentoLey25413Solicitud respectivamente. 

#### **2.5.6.2 Respuesta** 

##### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarEnteExentoLey25413Resp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <respuesta> <ente> <cuit>?</cuit> <razonSocial>?</razonSocial> </ente> </respuesta> </ns2:ConsultarEnteExentoLey25413Resp> </S:Body> </S:Envelope>` 

Donde <ConsultarEnteExentoLey25413Resp> es del tipo ConsultarEnteExentoLey25413Response y contiene la etiqueta <respuesta> del tipo ConsultarEnteExentoLey25413Respuesta. 

##### **2.5.6.3 Ejemplos** 

##### **Solicitud** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsic=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <soapenv:Header/> <soapenv:Body> <wsic:ConsultarEnteExentoLey25413Req> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> <solicitud> <cuitCliente>12345678901</cuitCliente> </solicitud> </wsic:ConsultarEnteExentoLey25413Req> </soapenv:Body> </soapenv:Envelope>` 

##### **Respuesta** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarEnteExentoLey25413Resp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <respuesta>` 

```
25
```

```
<ente>
<cuit>12345678901</cuit>
<razonSocial>RAZÓN SOCIAL ENTE PÚBLICO</razonSocial>
</ente>
</respuesta>
</ns2:ConsultarEnteExentoLey25413Resp>
</S:Body>
</S:Envelope>
```

### **2.5.7** **<mark>Consulta de registros inscriptos</mark>** 

**Nombre método** : consultarInscriptosRegistro 

**Descripción:** Método que retorna un listado completo de CBU activas. 

#### **2.5.7.1 Solicitud** 

##### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsic=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <soapenv:Header/> <soapenv:Body> <wsic:ConsultarInscriptosRegistroReq> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsic:ConsultarInscriptosRegistroReq> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarInscriptosRegistroReq> es del tipo ConsultarInscriptosRegistroRequest que engloba un único elemento <auth> del tipo Auth. 

#### **2.5.7.2 Respuesta** 

##### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarInscriptosRegistroResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <respuesta> <registro> <cuit>?</cuit> <cbu>?</cbu> <codBeneficio>?</codBeneficio> <fechaVigencia>?</fechaVigencia> </registro> </respuesta> </ns2:ConsultarInscriptosRegistroResp> </S:Body> </S:Envelope>` 

Donde 

<ConsultarInscriptosRegistroResp> 

es del tipo 

```
26
```

ConsultarInscriptosRegistroResponse y contiene la etiqueta <respuesta> del tipo ConsultarInscriptosRegistroRespuesta. 

##### **2.5.7.3 Ejemplos** 

##### **Solicitud** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsic=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <soapenv:Header/> <soapenv:Body> <wsic:ConsultarInscriptosRegistroReq> <auth> <token>?</token> <sign>?</sign> <cuit>11111111111</cuit> </auth> </wsic:ConsultarInscriptosRegistroReq> </soapenv:Body> </soapenv:Envelope>` 

##### **Respuesta** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `>` 

`<S:Body> <ns2:ConsultarInscriptosRegistroResp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <respuesta> > <registro> <cuit>22222222222</cuit> <cbu>1111111111111111111111</cbu> <codBeneficio>3</codBeneficio> <fechaVigencia>2016-06-11</fechaVigencia> </registro> <registro> <cuit>12345678901</cuit> <cbu>0111234567899231589721</cbu> <codBeneficio>3</codBeneficio> <fechaVigencia>2016-06-11</fechaVigencia> </registro> <registro> <cuit>33333333333</cuit> <cbu>2222222222222222222222</cbu> <codBeneficio>3</codBeneficio> <fechaVigencia>2016-06-11</fechaVigencia> </registro> <registro> <cuit>44444444444</cuit> <cbu>3333333333333333333333</cbu> <codBeneficio>3</codBeneficio> <fechaVigencia>2016-06-11</fechaVigencia> </registro> </respuesta> </ns2:ConsultarInscriptosRegistroResp> </S:Body> </S:Envelope>` 

```
27
```

### **2.5.8** **<mark>Consulta de entes exentos por la Lay 25143</mark>** 

**Nombre método** : consultarEntesExentosLey25413 

**Descripción:** Método que retorna un listado completo de los entes exentos por la Ley 25413. 

#### **2.5.8.1 Solicitud** 

##### **Esquema** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsic=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <soapenv:Header/> <soapenv:Body> <wsic:ConsultarEntesExentosLey25413Req> <auth> <token>?</token> <sign>?</sign> <cuit>?</cuit> </auth> </wsic:ConsultarEntesExentosLey25413Req> </soapenv:Body> </soapenv:Envelope>` 

Donde <ConsultarEntesExentosLey25413Req> es del tipo ConsultarEntesExentosLey25413Request que engloba un único elemento <auth> del tipo Auth. 

#### **2.5.8.2 Respuesta** 

##### **Esquema** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarEntesExentosLey25413Resp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <respuesta>` _<!-- 1 or more repetitions-->_ `<ente> <cuit>?</cuit> <razonSocial>?</razonSocial> </ente> </respuesta> </ns2:ConsultarEntesExentosLey25413Resp> </S:Body> </S:Envelope>` 

Donde <ConsultarEntesExentosLey25413Resp> es del tipo ConsultarEntesExentosLey25413Response y contiene la etiqueta <respuesta> del tipo ConsultarEntesExentosLey25413Respuesta. 

##### **2.5.8.3 Ejemplos** 

##### **Solicitud** 

`<soapenv:Envelope xmlns:soapenv=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `xmlns:wsic=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `>` 

```
28
```

```
<soapenv:Header/>
<soapenv:Body>
<wsic:ConsultarEntesExentosLey25413Req>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>11111111111</cuit>
</auth>
</wsic:ConsultarEntesExentosLey25413Req>
</soapenv:Body>
</soapenv:Envelope>
```

##### **Respuesta** 

`<S:Envelope xmlns:S=` _"http://schemas.xmlsoap.org/soap/envelope/"_ `> <S:Body> <ns2:ConsultarEntesExentosLey25413Resp xmlns:ns2=` _"http://serviciosjava.arca.gob.ar/wsicdb/"_ `> <respuesta> <ente> <cuit>22222222222</cuit> <razonSocial>Razón Social 1</razonSocial> </ente> <ente> <cuit>33333333333</cuit> <razonSocial>Razón Social 2</razonSocial> </ente> <ente> <cuit>44444444444</cuit> <razonSocial>Razón Social 3</razonSocial> </ente> <ente> <cuit>55555555555</cuit> <razonSocial>Razón Social 4</razonSocial> </ente> </respuesta> </ns2:ConsultarEntesExentosLey25413Resp> </S:Body> </S:Envelope>` 

# **3 Definiciones de Tipos de Datos** 

## **3.1 Tipos de Datos Simples** 

Los datos simples tienen una longitud determinada. Según el tipo base se pueden dar los siguientes casos: 

- Longitud **N** : El campo tiene longitud fija de N dígitos o caracteres según el tipo. 

- Longitud **M-N** : El campo tiene longitud variable de tamaño N a M, siendo M < N. 

- Longitud **E.F** : Campo numérico decimal donde la parte entera tiene E dígitos y la parte fraccionaria tiene F dígitos. 

```
29
```

|**Tipo**|**Base**|**Longi**<br>**tud**|**Restricciones / Notas**|
|---|---|---|---|
|**CUIT**|long|11|--|
|**CBU**|string|22|Cadena númerica de exactamente<br>22 dígitos.|



_Tabla 2: Tipos de Datos Simples_ 

## **3.2 Tipos de Datos Complejos** 

Los campos dentro de un tipo complejo tienen una multiplicidad determinada, esto es, cuantas veces puede o debe aparecer la etiqueta de dicho campo. Las distintas variantes son: 

- 0..1: Campo opcional que se especifica como máximo una sola vez. 

- 0..*: Campo opcional que se especifica cero, una o muchas veces. 

- 1..1: Campo obligatorio que se especifica una vez. 

- 1..*: Campo obligatorio que se especifica una o más veces. 

|**Campo**|**Descripción**|**Multipli**<br>**cidad**|**Tipo**|
|---|---|---|---|
|**Auth**:Información a<br>utilización del WS.|sociada a la autenticación y aut|orización|requerida para la|
|token|Token devuelto por el WSAA.|1..1|string|
|sign|Signatura devuelta por el<br>WSAA.|1..1|string|
|cuit|CUIT del ciudadano emisor o<br>|1..1|CUIT|
|**Errores**: Listado de<br>uno de los métodos|representado.<br>los errores producidos en el pro<br>del servicio.|cesamien|to de la llamada a|
|error|Detalle del error.|0..*|CodigoDescripcion|
|**CodigoDescripcio**<br>descripción.|**n**: Información de un objeto con|campos d|e código y|
|codigo|Código alfanumérico.|1..1|string|
|descripcion|Mensaje descriptivo.|1..1|string|



```
30
```

|**Campo**|**Descripción**|**Multipli**<br>**cidad**|**Tipo**|
|---|---|---|---|
|**DummyRespuesta**|:|||
|appserver|Estado de la aplicación.|0..1|string|
|authserver|Estado de la autenticación y<br>autorización.|0..1|string|
|dbserver|Estado de la base de datos.|0..1|string|
|**ConsultaSolicitudR**|**espuesta:**|||
|cuit|CUIT del banco /<br>representado.|1..1|long|
|cbu|Número de CBU.|1..1|string|
|codigoBeneficio|Código de beneficio.|1..1|string|
|codigoEstado|Código de estado.|1..1|string|
|fechavigencia|Fecha de vigencia.|1..1|date|
|errores|Lista de errores.|0..1|Errores|
|**ConsultarNovedad**|**esPorFechaSolicitud:**<br>|||
|fecha|Fecha novedad /cambio de<br>|1..1|date|
|**ConsultarNovedad**|estado.<br>**esPorFechaRespuesta:**|||
|registro|Registro de solicitud.|0..*|ConsultaSolicitudRe<br>spuesta|
|errores|Lista de errores.|0..1|Errores|
|**ConsultarEstadoCu**|**entaPorFechaSolicitud:**|||
|cuitCliente|CUIT cliente.|1..1|CUIT|
|cbu|Número de CBU.|1..1|CBU|
|fecha|Fecha de consulta.|1..1|date|
|**ConsultarEstadoCu**|**entaPorFechaRespuesta:**|||



```
31
```

|**Campo**|**Descripción**|**Multipli**<br>**cidad**|**Tipo**|
|---|---|---|---|
|registro|Registro de solicitud.|0..*|ConsultaSolicitudRe<br>spuesta|
|errores|Lista de errores.|0..1|Errores|
|**BeneficioRespuesta**|**:**|||
|codigoDescripcion|Código y descripción del<br>beneficio.|0..1|CodigoDescripcion|
|norma|Norma.|0..1|string|
|articulo|Artículo.|0..1|string|
|inciso|Inciso.|0..1|string|
|documentacionReq<br>id|Documentación requerida.|0..1|string|
|uera<br>**ConsultarBeneficio**|**sRespuesta:**|||
|beneficio|Detalle del beneficio.|0..*|BeneficioRespuesta|
|errores|Lista de errores|01|Errores|
|**EstadoRespuesta:**|.|..||
|codigoDescripcion|Código y descripcion del<br>|0..1|CodigoDescripcion|
|**ConsultarEstadosR**|beneficio.<br>**espuesta:**|||
|estado|Detalle del beneficio.|0..*|EstadoRespuesta|
|errores|Lista de errores.|0..1|Errores|
|**ConsultarEnteExen**|**toLey25413Solicitud:**|||
|cuitCliente|CUIT cliente|11|CUIT|
|<br>**ConsultarEnteExen**|.<br>**toLey25413Respuesta:**|..||
|ente|Información de ente público.|0..1|EnteExentoLey2541<br>3|



```
32
```

|**Campo**|**Descripción**|**Multipli**<br>**cidad**|**Tipo**|
|---|---|---|---|
|errores|Lista de errores.|0..1|Errores|
|**EnteExentoLey254**|**13:**|||
|cuit|CUIT.|0..1|long|
|razonSocial|Razón social.|0..1|string|
|**InscriptoRegistroR**|**espuesta:**|||
|cuit|CUIT representada.|0..1|long|
|cbu|N° de CBU.|0..1|string|
|codBeneficio|Código de beneficio|0..1|string|
|fechaVigencia|Fecha vigencia desde.|0..1|date|
|**ConsultarInscripto**|<br>**sRegistroRespuesta:**|||
|registro|Información del registro.|0..*|InscriptoRegistroRe<br>spuesta|
|errores|Lista de errores.|0..1|Errores|
|**ConsultarEntesEx**|**entosLey25413Respuesta:**|||
|ente|Información de ente público.|0..*|EnteExentoLey2541<br>3|
|errores|Lista de errores.|0..1|Errores|



_Tabla 3: Tipos de Datos Complejos_ 

# **4 Anexos** 

## **4.1 Validaciones / errores de Negocio** 

Estado Operación: R(Rechazada), A(Aceptada). 

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**1000**|La CUIT ingresada es inválida o inexistente.|R|



```
33
```

|**Código**|**Descripción**|**Estado**<br>**Operación**|
|---|---|---|
|**1001**|La cuitCliente ingresada, pertenece a un ente público<br>Exento por Ley 25.413 art. 2.|R|
|**1002**|La fecha a consultar no debe ser posterior al día actual.|R|
|**003**<br>**1**|El número de CBU es inválido.|R|
|**1004**|No existen registros según los parámetros de búsqueda<br>ingresados.|R|



_Tabla 4: Código y descripción de errores / validaciones_ 

## **4.2 Aclaraciones y definiciones** 

1. Los atributos <token> y <sign> tienen longitud variable según la respuesta del WSAA. 

2. El formato para el tipo fecha ( _date_ ) es AAAA-MM-DD sin huso horario. 

3. El método de redondeo utilizado es _<u>Round Half Even</u>_ a dos decimales: Redondea al “vecino más cercano” y en caso de ser equidistantes a ambos vecinos redondea al vecino par. 

## **4.3 Abreviaturas** 

**WS** : Web Services. 

**WSDL** : Web Services Description Language. 

**WSAA** : Web Service de Autenticación y Autorización. 

## **4.4 Tabla de beneficios** 

|**N°**|**Descripción**|**Norma**|**Artículo**|**Inciso**|
|---|---|---|---|---|
|1|Débitos y Créditos en cuenta corriente cuando<br>se trate de Obra Sociales creadas o<br>reconocidas por normas legales, nacionales o<br>provinciales.|Anexo del<br>Decreto<br>N°<br>380/2001|7°|Primer<br>párrafo|
|2|Sujetos que concurrentemente tengan exenta<br>y/o no alcanzada en el Impuesto al Valor<br>Agregado la totalidad de las operaciones que<br>realizan y resulten exentos del Impuesto a las<br>Ganancias.|Anexo del<br>Decreto<br>N°<br>380/2001|7°|Primer<br>párrafo|
|3|Sujetos que concurrentemente tengan exenta<br>y/o no alcanzada en el Impuesto al Valor<br>Agregado la totalidad de las operaciones que<br>realizan y resulten exentos del Impuesto a las<br>Ganancias. Mutuales.|Anexo del<br>Decreto<br>N°<br>380/2001|7°|Primer<br>párrafo|
|4|Débitos y Créditos en cuenta corriente cuando|Anexo del|7°|Primer|



```
34
```

||se trate de Sujetos inscriptos en el Régimen<br>Simplificado - Monotributo.|Decreto N°<br>380/2001||párrafo|
|---|---|---|---|---|
|5|Débitos y Créditos en cuenta corriente cuando<br>correspondan exclusivamente a las<br>Transacciones beneficiadas por el régimen de<br>exenciones impositivas establecido en los<br>artículos 1º, 2º, 3º y 4º de la Ley Nº 19.640.<br>Con proyecto promovido|Anexo del<br>Decreto<br>N°<br>380/2001|7°|Primer<br>párrafo|
|6|Débitos y Créditos en cuenta corriente cuando<br>correspondan exclusivamente a las<br>Transacciones beneficiadas por el régimen de<br>exenciones impositivas establecido en los<br>artículos 1º, 2º, 3º y 4º de la Ley Nº 19.640.<br>Sin proyecto promovido|Anexo del<br>Decreto<br>N°<br>380/2001|7°|Primer<br>párrafo|
|7|Débitos y Créditos en cuenta corriente cuando<br>correspondan exclusivamente a las<br>Transacciones beneficiadas por el régimen de<br>exenciones impositivas establecido por las<br>Leyes Nro. 21.608 y Nro. 22.021, con<br>liberación al 100% del Impuesto al Valor<br>Agregado vigente.|Anexo del<br>Decreto<br>N°<br>380/2001|7°|Primer<br>párrafo|
||Débitos y Créditos en cuenta corriente cuando|Anexo del|||
|8|<br>se trate de Corredores y comisionistas de<br>granos.|Decreto N°<br>380/2001<br>|7°|a.1|
|9|Débitos y Créditos en cuenta corriente cuando<br>se trate de Consignatarios de ganado.|Anexo del<br>Decreto N°<br>380/2001|7°|a.1|
|0<br>1|Débitos y Créditos en cuenta corriente cuando<br>se trate de Empresas que operen sistemas de<br>tarjetas de crédito, compra y/o débito|Decreto N°<br>Anexo del<br>380/2001|7°|a.2|
||Débitos y Créditos en cuenta corriente cuando|Anexo del|||
|1<br>1|se trate de Empresas especializadas en el<br>servicio de vales de almuerzo, vales<br>alimentarios o cajas de alimentos.|<br>Decreto<br>N°<br>380/2001|7°|a.2|
|2<br>1|Débitos y Créditos en cuenta corriente cuando<br>se trate de Empresas especializadas en el<br>servicio de tarjetas de transporte.|Anexo del<br>Decreto N°<br>380/2001|7°|a.2|
|3<br>1|Débitos y Créditos en cuenta corriente cuando<br>se trate de Empresas que operen sistemas de<br>transferencias electrónicas por Internet.|Decreto N°<br>Anexo del<br>380/2001|7°|a.3|
||Débitos y Créditos en cuenta corriente cuando|Anexo del|||
|4<br>1|<br>se trate de Droguerías y distribuidoras de<br>especialidades medicinales.|<br>Decreto N°<br>380/2001|7°|a.4|
||<br>Débitos y Créditos en cuenta corriente cuando|Anexo del|||
|5<br>1|<br>se trate de la Federación Argentina de<br>Cámaras de Farmacias y Cámaras asociadas.|Decreto N°<br>380/2001|7°|a.4|
|6<br>1|Débitos y Créditos en cuenta corriente cuando<br>se trate de la Confederación Farmacéutica|Anexo del<br>Decreto N°|7°|a.4|
||Argentina y Colegios asociados.|380/2001|||
|1<br>7|<br>Débitos y Créditos en cuenta corriente cuando|Anexo del|7°|a.5|



```
35
```

||se trate de Fideicomisos en garantía en los<br>que el fiduciario sea una entidad financiera.|Decreto N°<br>380/2001|||
|---|---|---|---|---|
|1<br>8|Cuentas utilizadas en forma exclusiva para las<br>operaciones inherentes a su actividad<br>específica y los giros y transferencias de los<br>que sean ordenantes con igual finalidad por<br>los Mercados autorizados por la COMISION<br>NACIONAL DE VALORES.|Anexo del<br>Decreto<br>N°<br>380/2001|10°|a|
|1<br>9|Cuentas utilizadas en forma exclusiva para las<br>operaciones inherentes a su actividad<br>específica y los giros y transferencias de los<br>que sean ordenantes con igual finalidad por<br>los Agentes de mercados autorizados por la<br>COMISION NACIONAL DE VALORES.|Anexo del<br>Decreto<br>N°<br>380/2001|10°|a|
|2<br>0|Cuentas utilizadas en forma exclusiva para las<br>operaciones inherentes a su actividad<br>específica y los giros y transferencias de los<br>que sean ordenantes con igual finalidad por<br>las Bolsas de comercio que no tengan<br>organizados mercados de valores y/o<br>cereales.|Anexo del<br>Decreto<br>N°<br>380/2001|10°|a|
|2<br>1|Cuentas utilizadas en forma exclusiva para las<br>operaciones inherentes a su actividad<br>específica y los giros y transferencias de los<br>que sean ordenantes con igual finalidad por<br>las Cajas de valores y entidades de<br>liquidación y compensación de operaciones,<br>autorizadas<br>por la COMISION NACIONAL DE VALORES.|Anexo del<br>Decreto<br>N°<br>380/2001|10°|a|
|2<br>2|Cuentas utilizadas en forma exclusiva para las<br>operaciones inherentes a su actividad<br>específica y los giros y transferencias de los<br>que sean ordenantes con igual finalidad por<br>las Casas y agencias de cambio autorizadas<br>por el BANCO CENTRAL DE LA REPUBLICA<br>ARGENTINA.|Anexo del<br>Decreto<br>N°<br>380/2001|10°|a|
|3<br>2|Fondos comunes de inversión comprendidos<br>en el primer párrafo del artículo 1º de la Ley N°<br>24.083|Decreto N°<br>Anexo del<br>380/2001|10°|c|
|2<br>4|Fideicomisos financieros comprendidos en los<br>artículos 19 y 20 de la Ley N° 24.441|Anexo del<br>Decreto N°<br>380/2001|10°|c|
|2<br>5|Fondos comunes de inversión comprendidos<br>en el segundo párrafo del artículo 1º de la Ley<br>N° 24.083|Anexo del<br>Decreto N°<br>380/2001|10°|c|
|2<br>6|Compañías aéreas|Anexo del<br>Decreto N°<br>380/2001|10°|c'|
|2<br>7|Empresas dedicadas al servicio electrónico de<br>pagos y/o cobranzas por cuenta y orden de<br>terceros|Anexo del<br>Decreto N°<br>380/2001|10°|d|



```
36
```

```
37
```

|2<br>8|Aseguradoras de Riesgos del Trabajo|Anexo del<br>Decreto N°<br>380/2001|10°|e|
|---|---|---|---|---|
|2<br>9|Compañías de Seguro de Vida|Anexo del<br>Decreto N°<br>380/2001|10°|e|
|3<br>0|Compañías de Seguro de Retiro|Anexo del<br>Decreto N°<br>380/2001|10°|e|
|3<br>1|Cajas de Previsión Provinciales para<br> Profesionales|Anexo del<br>Decreto N°<br>380/2001|10°|e|
|3<br>2|Cajas Complementarias de Previsión|Anexo del<br>Decreto N°<br>380/2001|10°|e|
||Fondos Compensadores de Previsión creados|Anexo del|||
|3<br>3|<br>o reconocidos por normas legales nacionales,<br>provinciales, municipales o de CABA|Decreto N°<br>380/2001|10°|e|
|3<br>4|Administradoras de redes de cajeros<br>automáticos|Anexo del<br>Decreto N°<br>380/2001|10°|m|
|3<br>5|Instituciones que suscriban convenios para la<br>gestión de cobro de tributos con organismos<br>estatales|Anexo del<br>Decreto N°<br>380/2001|10°|p|
|3<br>6|Sujetos comprendidos en la Ley N° 24.196|Decreto<br>380/01|10°|t|
|3<br>7|Sujetos comprendidos en la Ley N° 25.080|Decreto<br>80/01<br>3|10°|t|
|3<br>8|Sujetos comprendidos en la Ley N° 25.019|Decreto<br>80/01<br>3|10°|t|
|9<br>3|Entidades comprendidas en el inciso e) del<br>artículo 20 de la Ley de Impuesto a las<br>Ganancias|Anexo del<br>Decreto N°<br>380/2001|10°|v|
|4<br>0|Cooperadoras escolares comprendidas en la<br>Ley N° 14.613|Anexo del<br>Decreto N°<br>380/2001|10°|w|
|4<br>1|Servicios de atención médica integral para la<br>comunidad comprendidos en la Ley N° 17.102|Anexo del<br>Decreto N°<br>380/2001|10°|x|
|42|Distribuidores de diarios, revistas y afines|Anexo del<br>Decreto<br>N°<br>380/2001|10°|s/n°<br>agregad<br>o por<br>Dto.<br>240/07|
|4<br>3|Cuentas bancarias correspondientes a las<br>misiones diplomáticas y consulares<br>extranjeras acreditadas en la República<br>Argentina, a condición de reciprocidad|Ley N°<br>25.413|2°|b|
|4<br>4|Sujetos exentos en virtud de convenios,<br>tratados o acuerdos internacionales,<br>suscriptos por la Nación y aprobados por Ley|Ley N°<br>25.413|2°|Penúltimo<br>párrafo|



```
38
```

```
39
```

|5<br>4|Cuenta utilizada en forma exclusiva en la<br>administración y manejo de fondos públicos<br>de las que sean cotitulares una jurisdicción<br>estatal y una entidad civil sin fines de lucro<br>reconocida como exenta|Anexo del<br>Decreto<br>N°<br>380/2001<br>|10°|a'|
|---|---|---|---|---|
|4<br>6|Cuenta utilizada en forma exclusiva por la<br> Empresa Correo Argentino SA|Anexo del<br>Decreto N°<br>380/2001|10°|k|
|4<br>7|Establecimientos de enseñanza privada e<br>instituciones que pertenezcan a las entidades<br>del inc. e) del artículo 20 de la Ley de<br>Impuesto a las Ganancias. (Consignar la CUIT<br>de la entidad dependiente). Este beneficio<br>EXCLUYE a las casas matrices de los<br>mismos.|Anexo del<br>Decreto<br>N°<br>380/2001|10°|v|
|4<br>9|Cuentas utilizadas en forma exclusiva por el<br>Organismo Encargado del Despacho (OED),<br>en la operatoria de cobros y pagos por cuenta<br>y orden de los agentes del Mercado Eléctrico<br>Mayorista, regulado por la Ley Nº 24.065 y sus<br>modificaciones.|Anexo del<br>Decreto<br>N°<br>380/2001|10°|z|
|50|Cuentas utilizadas en forma exclusiva para la<br>operatoria del Sistema Unico de Boleto<br>Electrónico (SUBE), por los operadores de<br>carga que hubieren celebrado el 'Convenio<br>Acuerdo Red de Carga' con las entidades<br>designadas como administradoras del mismo,<br>en el desarrollo de sus actividades<br>específicas, que implique el servicio de carga<br>de Tarjetas SUBE y de Tarjetas Compatibles<br>Autorizadas y/o cualquier otro soporte<br>compatible determinado por la autoridad de<br>aplicación.|Anexo del<br>Decreto<br>N°<br>380/2001|10°|s/n°<br>agregad<br>o por<br>Dto.<br>2008/11|
|5<br>1|Cuentas utilizadas en forma exclusiva para las<br>operaciones inherentes a su actividad<br>específica y los giros y transferencias de los<br>que sean ordenantes con igual finalidad por<br>los AGENTES DE MERCADOS A TÉRMINO<br>autorizados por la COMISION NACIONAL DE<br>VALORES EXCLUIDOS LOS QUE OPEREN<br>CON PRODUCTOS AGROPECUARIOS<br>(Excluye a los agentes de Mercados de<br>Valores).|Anexo del<br>Decreto<br>N°<br>380/2001|10°|a|
|5<br>2|Cuentas utilizadas en forma exclusiva para las<br>operaciones inherentes a su actividad<br>específica y los giros y transferencias de los<br>que sean ordenantes con igual finalidad por<br>los AGENTES DE MERCADOS A TÉRMINO<br>autorizados por la COMISION NACIONAL DE<br>VALORES QUE OPEREN CON PRODUCTOS|Anexo del<br>Decreto<br>N°<br>380/2001|10°|a|



```
40
```

AGROPECUARIOS (Excluye a los agentes de Mercados de Valores). 

_Tabla 5: Detalle Beneficios_ 

## **4.5 Histórico de** 

## **Modificaciones 4.5.1 Versión 1.2** 

**(27/07/2016) Modificaciones:** 

- Eliminación de los incisos 47 y 48 y renumeración de la <u>Tabla de Beneficios.</u> 

### **4.5.2 Versión 1.1 (16/06/2016)** 

##### **Agregados** 

- Métodos: 

   - <u>consultarInscriptosRegistro</u> 

   - <u>consultarEntesExentosLey25413</u> 

- Anexo: 

   - <u>Tabla de Beneficios</u> 

##### **Modificaciones:** 

- 

- Métodos: 

- Renombre del método (y todos los complex types involucrados) consultarEntePublico por consultarEnteExentoLey25413. 

### **4.5.3 Versión 1.2 (21/12/2016)** 

##### **Agregados** 

- Incisos 51 y 52 de la tabla Detalle Beneficios según RG 3900. 

- **Eliminaciones** 

   - Inciso 48 de la tabla <u>Detalle Beneficios</u> según RG 3900. 

```
41
```

