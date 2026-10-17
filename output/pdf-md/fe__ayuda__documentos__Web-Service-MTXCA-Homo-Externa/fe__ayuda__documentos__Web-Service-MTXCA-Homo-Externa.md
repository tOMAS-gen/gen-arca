---
source_pdf: fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf
pages: 384
---

> **Fuente original:** [fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf](../../assets/pdf/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0001-00.png)


FACTURA ELECTRÓNICA 

# **WEB SERVICE MTXCA** 

# **MANUAL PARA EL DESARROLLADOR** 

VERSIÓN - 0.25.8 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0002-00.png)


###### **Contenido** 

|1 Introducción.................................................................................................................................1|
|---|
|Objetivo......................................................................................................................................1|
|Alcance.......................................................................................................................................1|
|Tratamiento de errores Excepcionales en el WS.......................................................................3|
|Tratamiento de errores en el WS por validaciones del negocio................................................4|
|Tratamiento de observaciones en el WS por validaciones del negocio....................................5|
|Tratamiento de eventos.............................................................................................................6|
|Manejo transaccional.................................................................................................................7|
|Web Services de Negocio...............................................................................................................8|
|Dirección URL.............................................................................................................................8|
|Sitio de Consulta y Canal de Atención.......................................................................................9|
|Validaciones sobre el emisor del comprobante al solicitar CAE o CAEA.................................10|
|Autenticación...........................................................................................................................10|
|Operaciones.............................................................................................................................13|
|Operaciones a realizar según la RG de aplicación...............................................................13|
|Autorizar un Comprobante CAE (autorizarComprobante)..................................................15|
|Mensaje de Solicitud.......................................................................................................15|
|Mensaje de Respuesta....................................................................................................21|
|Ejemplo para “Autorizar Comprobante”.........................................................................24|
|Validaciones del Negocio................................................................................................31|
|Autorizar un Ajuste IVA CAE (autorizarAjusteIVA)..............................................................75|
|Mensaje de Solicitud.......................................................................................................76|
|Mensaje de Respuesta....................................................................................................81|
|Ejemplo para “Autorizar Ajuste IVA”...............................................................................84|
|Validaciones del Negocio................................................................................................91|
|Solicitar CAEA (solicitarCAEA)............................................................................................116|
|Mensaje de Solicitud.....................................................................................................116|
|Mensaje de Respuesta..................................................................................................119|



2 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0003-00.png)


|Ejemplo para “Solicitar CAEA”.......................................................................................121|
|---|
|Validaciones del Negocio..............................................................................................122|
|Informar un Comprobante CAEA (informarComprobanteCAEA)......................................125|
|Mensaje de Solicitud.....................................................................................................125|
|Mensaje de Respuesta..................................................................................................131|
|Ejemplo para “Informar Comprobante CAEA”..............................................................134|
|Validaciones del Negocio..............................................................................................142|
|Informar un Ajuste IVA CAEA (informarAjusteIVACAEA)..................................................184|
|Mensaje de Solicitud.....................................................................................................184|
|Mensaje de Respuesta..................................................................................................190|
|Ejemplo para “Informar Ajuste IVA CAEA”....................................................................193|
|Validaciones del Negocio..............................................................................................199|
|Informar un CAEA no utilizado (informarCAEANoUtilizado).............................................220|
|Mensaje de Solicitud.....................................................................................................220|
|Mensaje de Respuesta..................................................................................................222|
|Ejemplo para “Informar un CAEA no utilizado”............................................................223|
|Validaciones del Negocio..............................................................................................224|
|Informar un CAEA no utilizado para un Punto de Venta (informarCAEANoUtilizadoPtoVta)<br>...........................................................................................................................................226|
|Mensaje de Solicitud.....................................................................................................226|
|Mensaje de Respuesta..................................................................................................227|
|Ejemplo para “Informar un CAEA no utilizado para un Punto de Venta”.....................229|
|Consultar Puntos de Venta aún no informados para un CAEA|
|(consultarPtosVtaCAEANoInformados).............................................................................232|
|Mensaje de Solicitud.....................................................................................................232|
|Mensaje de Respuesta..................................................................................................233|
|Ejemplo para “Consultar Puntos de Venta aún no informados para un CAEA”...........236|
|Validaciones del Negocio..............................................................................................238|
|Consultar un CAEA previamente otorgado (consultarCAEA)............................................239|
|Mensaje de Solicitud.....................................................................................................239|
|Mensaje de Respuesta..................................................................................................241|
|Ejemplo para “Consultar un CAEA previamente otorgado”.........................................243|



3 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0004-00.png)


|Validaciones del Negocio..............................................................................................244<br>Consultar CAEAs en un rango de fechas (consultarCAEAEntreFechas).............................246|
|---|
|Mensaje de Solicitud.....................................................................................................246|
|Mensaje de Respuesta..................................................................................................247|
|Ejemplo para “Consultar CAEAs en un rango de fechas”..............................................250|
|Validaciones del Negocio..............................................................................................251|
|Consultar el último comprobante autorizado (consultarUltimoComprobanteAutorizado)<br>...........................................................................................................................................252|
|Mensaje de Solicitud.....................................................................................................252|
|Mensaje de Respuesta..................................................................................................253|
|Ejemplo para “Consultar el Último Comprobante Autorizado”....................................255|
|Validaciones del Negocio..............................................................................................257|
|Consultar un comprobante autorizado (consultarComprobante)....................................259|
|Mensaje de Solicitud.....................................................................................................259|
|Mensaje de Respuesta..................................................................................................261|
|Ejemplo para “Consultar un Comprobante autorizado”...............................................267|
|Validaciones del Negocio..............................................................................................270|
|Consultar Tipos de Comprobantes (consultarTiposComprobante)...................................272|
|Mensaje de Solicitud.....................................................................................................272|
|Mensaje de Respuesta..................................................................................................273|
|Ejemplo para “Consultar Tipos de Comprobantes”......................................................274|
|Consultar Tipos de Documentos (consultarTiposDocumento).........................................277|
|Mensaje de Solicitud.....................................................................................................277|
|Mensaje de Respuesta..................................................................................................278|
|Ejemplo para Consultar Tipos de Documentos (consultarTiposDocumento)...............279|
|Consultar Alícuotas de IVA (consultarAlicuotasIVA)..........................................................281|
|Mensaje de Solicitud.....................................................................................................281|
|Mensaje de Respuesta..................................................................................................282|
|Ejemplo para “Consultar Alícuotas de IVA”..................................................................283|
|Consultar Condiciones de IVA (consultarCondicionesIVA)................................................286|
|Mensaje de Solicitud.....................................................................................................286|
|Mensaje de Respuesta..................................................................................................287|



4 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0005-00.png)


|Ejemplo para “Consultar Condiciones de IVA”..............................................................289|
|---|
|Consultar Condiciones de IVA Receptor (consultarCondicionesIVAReceptor).................291|
|Mensaje de Solicitud.....................................................................................................291|
|Mensaje de Respuesta..................................................................................................293|
|Ejemplo para “Consultar Condiciones de IVA Receptor”..............................................295|
|Consultar Monedas (consultarMonedas)..........................................................................298|
|Mensaje de Solicitud.....................................................................................................298|
|Mensaje de Respuesta..................................................................................................299|
|Ejemplo para “Consultar Monedas”..............................................................................300|
|Consultar Cotización de Moneda (consultarCotizacionMoneda)......................................301|
|Mensaje de Solicitud.....................................................................................................302|
|Mensaje de Respuesta..................................................................................................303|
|Ejemplo para “Consultar Cotización de Moneda”........................................................305|
|Validaciones del Negocio..............................................................................................306|
|Consultar Unidades de Medida (consultarUnidadesMedida)...........................................307|
|Mensaje de Solicitud.....................................................................................................307|
|Mensaje de Respuesta..................................................................................................308|
|Ejemplo para “Consultar Unidades de Medida”...........................................................309|
|Consultar Puntos de Ventas (consultarPuntosVenta).......................................................311|
|Mensaje de Solicitud.....................................................................................................311|
|Mensaje de Respuesta..................................................................................................312|
|Ejemplo para “Consultar Puntos de Ventas”................................................................314|
|Consultar Puntos de Ventas CAE (consultarPuntosVentaCAE).........................................316|
|Mensaje de Solicitud.....................................................................................................316|
|Mensaje de Respuesta..................................................................................................317|
|Ejemplo para “Consultar Puntos de Ventas CAE”.........................................................319|
|Consultar Puntos de Ventas CAEA (consultarPuntosVentaCAEA).....................................321|
|Mensaje de Solicitud.....................................................................................................321|
|Mensaje de Respuesta..................................................................................................322|
|Ejemplo para “Consultar Puntos de Ventas CAEA”.......................................................324|
|Consultar Tipos de Tributo (consultarTiposTributo).........................................................326|
|Mensaje de Solicitud.....................................................................................................326|



5 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0006-00.png)


|Mensaje de Respuesta..................................................................................................327|
|---|
|Ejemplo para “Consultar Tipos de Tributo”..................................................................328|
|Consultar Tipos de Datos Adicionales (consultarTiposDatosAdicionales)........................330|
|Mensaje de Solicitud.....................................................................................................330|
|Mensaje de Respuesta..................................................................................................332|
|Ejemplo para “Consultar Tipos de Datos Adicionales”.................................................334|
|Consultar Actividades Vigentes (consultarActividadesVigentes)......................................336|
|Mensaje de Solicitud.....................................................................................................336|
|Mensaje de Respuesta..................................................................................................337|
|Ejemplo para “Consultar Tipos de Datos Adicionales”.................................................339|
|Dummy...............................................................................................................................341|
|Mensaje de Solicitud.....................................................................................................341|
|Mensaje de Respuesta..................................................................................................341|
|Ejemplo para “Dummy”................................................................................................342|
|Definición de tipos de datos.......................................................................................................343|
|Simple Types..........................................................................................................................343|
|Complex Types (genéricos)....................................................................................................345|
|Anexo..........................................................................................................................................360|
|Rubros de Actividades y Remitos...........................................................................................360|
|Cotización Monedas del Banco de la Nación Argentina........................................................365|
|Histórico de Modificaciones...................................................................................................367|
|Aclaraciones y Definiciones....................................................................................................385|
|Abreviaturas...........................................................................................................................385|



6 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0007-00.png)


## **1 Introducción** 

### **_Objetivo_** 

Brindar la información necesaria para desarrollar un cliente del Web Service de Factura Electrónica MTXCA. 

### **_Alcance_** 

Comprende desde la definición del WSDL hasta las validaciones de negocio que realizará cada servicio. 

El presente WS permite llevar a cabo las siguientes operaciones: 

- Autorizar Comprobante CAE 

- Solicitar CAEA 

- Informar un Comprobante con tipo de código de autorización: CAEA 

- Informar un CAEA como no utilizado en ningún comprobante 

- Informar un CAEA como no utilizado para un punto de venta 

- Consultar: 

   - Último comprobante Autorizado para un determinado punto de ventas y tipo de comprobante 

   - Un comprobante determinado 

   - Tipos de comprobante disponibles en WS MTXCA 

   - Tipos de documento 

   - Alícuotas de IVA 

   - Códigos de condición de IVA para un ítem 

   - Códigos de Moneda 

   - Última cotización disponible para una determinada moneda. 

   - Códigos de Unidades de Medida 

   - Puntos de Venta del contribuyente comprendidos en el presente Web Service 

   - Códigos de tributos que puede contener un comprobante 

   - Detalles de un CAEA determinado 

1 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0008-00.png)


   - Detalles de CAEAs para un rango de fechas determinado 

   - Puntos de Venta aún no informados para un CAEA determinado 

   - Tipos de Datos Adicionales disponibles 

   - Consultar las actividades vigentes para el contribuyente 

- dummy 

Este documento debe complementarse con el documento relativo al SERVICIO DE AUTENTICACION DE CONTRIBUYENTES DE ARCA y Resoluciones Generales que norman los proyectos pertinentes. 

2 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0009-00.png)


### **_Tratamiento de errores Excepcionales en el WS_** 

Los errores excepcionales serán del tipo descriptivo y tendrán el siguiente tratamiento: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"> <soapenv:Body> <soapenv:Fault> <faultcode>soapenv:Client</faultcode> 

<faultstring>Token vencido Fecha y Hora de Vencimiento del Token Enviado: 01-112010 00:32:37 - Fecha y Hora Actual del Servidor: 02-11-2010 13:49:41</faultstring> <detail/> </soapenv:Fault> </soapenv:Body> </soapenv:Envelope> _(ejemplo)_ 

donde: 

**<faultstring>** es del tipo string 

Describe al error que se generó al procesar la solicitud. 

Los errores excepcionales incluyen también errores de estructura (ej: tags sin cerrar, con nombres incorrectos o en orden incorrecto) y de tipos de datos. 

3 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0010-00.png)


### **_Tratamiento de errores en el WS por validaciones del negocio._** 

El tratamiento de errores originados por validaciones del negocio, para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/"> 

<soapenv:Header/> 

<soapenv:Body> 

… <arrayErrores> <codigoDescripcion> 

<codigo>short</codigo> 

<descripcion>string</descripcion> 

</codigoDescripcion> 

</arrayErrores> 

… </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<arrayErrores>** es del tipo ArrayCodigosDescripcionesType que es un array de **<codigoDescripcion>** 

###### **<codigoDescripcion>** 

|**Campo**|**Descripción**|
|---|---|
|codigo|Código de error|
|descripcion|Descripción del error|



4 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0011-00.png)


### **_Tratamiento de observaciones en el WS por validaciones del negocio._** 

Las observaciones tendrán lugar cuando alguna validación del negocio no sea superada y esta no implique el rechazo de la solicitud, es decir la misma será aprobada con observaciones. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/"> 

<soapenv:Header/> <soapenv:Body> … <arrayObservaciones> <codigoDescripcion> <codigo>short</codigo> <descripcion>string</descripcion> </codigoDescripcion> </arrayObservaciones> 

… </soapenv:Body> </soapenv:Envelope> 

donde: 

**<arrayObservaciones** > es del tipo ArrayCodigosDescripcionesType que es un array de **<codigoDescripcion>** 

###### **<codigoDescripcion>** 

|**Campo**|**Descripción**|
|---|---|
|codigo|Código de observación|
|descripcion|Descripción de la observación|



5 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0012-00.png)


### **_Tratamiento de eventos_** 

Los eventos programados se informarán en respuesta a los diferentes métodos disponibles en el presente WS y tendrán el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/"> <soapenv:Header/> <soapenv:Body> … <evento> <codigo>short</codigo> <descripcion>string</descripcion> </evento> … </soapenv:Body> </soapenv:Envelope> 

donde: 

**<evento>** es del tipo <u>CodigoDescripcionType</u> 

|**Campo**|**Descripción**|
|---|---|
|codigo|Código de evento. Único para<br>un evento dado.|
|descripcion|Detalle del mensaje que se<br>transmite|



6 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0013-00.png)


### **_Manejo transaccional_** 

Al autorizar o informar un comprobante, el cliente envía una solicitud, la cual es atendida y procesada por el WSMTXCA obteniéndose luego una respuesta. Puede ocurrir que por algún error de comunicación la solicitud no sea recibida por el WS, con lo cual nunca se emitirá una respuesta, o que la respuesta una vez enviada no sea recibida por el cliente. En esta situación se podrá utilizar el método de consulta de comprobante (consultarComprobante) para verificar si el comprobante fue procesado y aceptado (lo que indicaría que el problema de comunicación ocurrió luego de que el WS recibiera la solicitud correctamente) o no, en cuyo caso podrá repetirse la solicitud. Es importante destacar que si se envía una solicitud nuevamente y esta ya había sido aceptada, el sistema la rechazará indicando un error de correlatividad en la numeración del comprobante. 

Otro método que puede utilizarse en estas situaciones es “Consultar el Último Comprobante Autorizado” (consultarUltimoComprobanteAutorizado). 

7 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0014-00.png)


## **Web Services de Negocio** 

### **_Dirección URL_** 

Este servicio se llama en Testing desde: 

<u>https://fwshomo.afip.gov.ar/wsmtxca/services/MTXCAService</u> 

_Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web._ 

Para visualizar el WSDL en Testing: 

<u>https://fwshomo.afip.gov.ar/wsmtxca/services/MTXCAService?wsdl</u> 

Este servicio se llama en Producción desde: 

<u>https://serviciosjava.afip.gob.ar/wsmtxca/services/MTXCAService</u> 

_Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web._ 

Para visualizar el WSDL en Producción: 

<u>https://serviciosjava.afip.gob.ar/wsmtxca/services/MTXCAService?wsdl</u> 

8 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0015-00.png)


### **_Sitio de Consulta y Canal de Atención_** 

Para consultas acerca de la arquitectura de Web Services, autenticación y autorización 

dirigirse a http://www.arca.gob.ar/ws/ . 

Las consultas sobre aspectos técnicos del WS deberán ser remitidas a la cuenta 

<u>sri@arca.gob.ar. Para su mejor tratamiento, se solicita detallar en el asunto la</u> denominación del WS y ambiente de que se trate (Producción y Homologación), como así también **adjuntar request y response** . 

Para consultas propias del negocio o normativas, contactarse mediante el sitio <u>http://www.arca.gob.ar/consultas</u> 

9 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0016-00.png)


### **_Validaciones sobre el emisor del comprobante al solicitar CAE o CAEA_** 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
||10000|Debe encontrarse activa en el<br>Sistema Registral|Rechaza|
||10001|Debe poseer al menos una actividad<br>activa.|Rechaza|
|CUIT|10002|No debe registrar inconvenientes<br>con su domicilio fiscal.|Rechaza|
||10003|Debe estar dado de alta en el<br>Impuesto al Valor Agregado al<br>momento del envío de la solicitud.|Rechaza|



### **_Autenticación_** 

Para utilizar cualquiera de los métodos disponibles en el presente WS se deberá remitir la información obtenida del WSAA resultante del proceso de autenticación, mediante el siguiente esquema: 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <...Request>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
.
.
.
.
```

10 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0017-00.png)


```
      </...Request>
   </soapenv:Body>
</soapenv:Envelope>
```

11 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0018-00.png)


###### Donde: 

**<authRequest** > es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT de la Contribuyente<br>representada o emisora|S|long|11|



Se validará en todos los casos que la CUIT solicitante se encuentre entre sus representados. El Token y el Sign remitidos deberán ser válidos y no estar vencidos. 

De no superarse algunas de las situaciones descriptas anteriormente retornará un error del <u>tipo excepcional.</u> 

12 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0019-00.png)


### **_Operaciones_** 

#### **Operaciones a realizar según la RG de aplicación.** 

- Para “CAE - Codificación de Productos - opción Factura con Detalle” aplican los siguientes métodos: 

   - autorizarComprobante 

   - consultarPuntosVentaCAE 

- Para “CAEA - Codificación de Productos - opción Factura con Detalle” aplican los siguientes métodos: 

   - solicitarCAEA 

   - informarComprobanteCAEA 

   - consultarPuntosVentaCAEA 

   - informarCAEANoUtilizado 

   - informarCAEANoUtilizadoPtoVta 

   - consultarPtosVtaCAEANoInformados 

   - consultarCAEA 

   - consultarCAEAEntreFechas 

- Para ambos: 

   - consultarAlicuotasIVA 

   - consultarComprobante 

   - consultarCondicionesIVA 

   - consultarCondicionesIVAReceptor 

   - consultarCotizacionMoneda 

   - consultarMonedas 

   - consultarPuntosVenta 

   - consultarTiposComprobante 

   - consultarTiposDocumento 

   - consultarTiposTributo 

   - consultarUltimoComprobanteAutorizado 

   - consultarUnidadesMedida 

   - consultarTiposDatosAdicionales 

   - consultarActividadesVigentes 

13 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0020-00.png)


- dummy 

Un contribuyente sólo necesita implementar un cliente para los métodos del WS correspondientes a la RG por la cual esté alcanzado. Por ejemplo, si optó por CAEA no es necesario que implemente soporte para los métodos autorizarComprobante y consultarPuntosVentaCAE. 

14 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0021-00.png)


#### **Autorizar un Comprobante CAE (autorizarComprobante)** 

El sistema cliente envía la información del comprobante que desea autorizar mediante un requerimiento el cual es atendido por WS MTXCA pudiendo producirse las siguientes situaciones: 

- Supere todas las validaciones, el comprobante es aprobado, se asigna el CAE y su respectiva fecha de vencimiento, 

- No supera alguna de las validaciones no excluyentes, el comprobante es aprobado con observaciones, se le asigna el CAE con la fecha de vencimiento, 

- No supere alguna de las validaciones excluyentes, el comprobante no es aprobado y la solicitud es rechazada. 

Cabe aclarar que las validaciones excluyentes son aquellas que en el caso de no ser superadas provocan un rechazo y las validaciones no excluyentes aprueban la solicitud pero con observaciones. 

#### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0021-09.png)


15 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0022-01.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:autorizarComprobanteRequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
         <comprobanteCAERequest>
```

16 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

```
            <codigoTipoComprobante>short</codigoTipoComprobante>
            <numeroPuntoVenta>NumeroPuntoVentaSimpleType</numeroPuntoVenta>
            <numeroComprobante>NumeroComprobanteSimpleType
                         </numeroComprobante>
            <fechaEmision>date</fechaEmision>
            <codigoTipoAutorizacion>CodigoTipoAutorizacionSimpleType
</codigoTipoAutorizacion>
            <codigoAutorizacion>long</codigoAutorizacion>
            <fechaVencimiento>date</fechaVencimiento>
            <codigoTipoDocumento>short</codigoTipoDocumento>
            <numeroDocumento>long</numeroDocumento>
<condicionIVAReceptor>short</condicionIVAReceptor>
            <importeGravado>ImporteTotalSimpleType</importeGravado>
            <importeNoGravado>ImporteTotalSimpleType</importeNoGravado>
            <importeExento>ImporteTotalSimpleType</importeExento>
            <importeSubtotal>ImporteTotalSimpleType</importeSubtotal>
            <importeOtrosTributos>ImporteTotalSimpleType
</importeOtrosTributos>
            <importeTotal>ImporteTotalSimpleType</importeTotal>
            <codigoMoneda>string</codigoMoneda>
            <cotizacionMoneda>decimal</cotizacionMoneda>
            <cancelaEnMismaMonedaExtranjera>SiNoSimpleType
</cancelaEnMismaMonedaExtranjera>
            <observaciones>string</observaciones>
            <codigoConcepto>short</codigoConcepto>
            <fechaServicioDesde>date</fechaServicioDesde>
            <fechaServicioHasta>date</fechaServicioHasta>
            <fechaVencimientoPago>date</fechaVencimientoPago>
            <fechaHoraGen>dateTime</fechaHoraGen>
            <arrayComprobantesAsociados>
```

17 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

```
               <comprobanteAsociado>
                  <codigoTipoComprobante>short</codigoTipoComprobante>
                  <numeroPuntoVenta>NumeroPuntoVentaSimpleType
</numeroPuntoVenta>
                  <numeroComprobante>NumeroComprobanteSimpleType
                                     </numeroComprobante>
                  <cuit>long</cuit>
                  <fechaEmision>date</fechaEmision>
               </comprobanteAsociado>
            </arrayComprobantesAsociados>
            <periodoComprobantesAsociados>
               <fechaDesde>date</fechaDesde>
               <fechaHasta>date</fechaHasta>
            </periodoComprobantesAsociados>
            <arrayOtrosTributos>
               <otroTributo>
                  <codigo>short</codigo>
                  <descripcion>string</descripcion>
                  <baseImponible>ImporteTotalSimpleType</baseImponible>
                  <importe>ImporteTotalSimpleType</importe>
               </otroTributo>
            </arrayOtrosTributos>
            <arrayItems>
               <item>
<unidadesMtx>int</unidadesMtx>
                  <codigoMtx>string</codigoMtx>
                  <codigo>string</codigo>
                  <descripcion>string</descripcion>
                  <cantidad>DecimalSimpleType</cantidad>
                  <codigoUnidadMedida>short</codigoUnidadMedida>
```

18 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

```
                  <precioUnitario>DecimalSimpleType</precioUnitario>
                  <importeBonificacion>DecimalSimpleType
</importeBonificacion>
                  <codigoCondicionIVA>short</codigoCondicionIVA>
                  <importeIVA>ImporteSubtotalSimpleType</importeIVA>
                  <importeItem>ImporteSubtotalSimpleType</importeItem>
               </item>
            </arrayItems>
            <arraySubtotalesIVA>
               <subtotalIVA>
                  <codigo>short</codigo>
                  <importe>ImporteTotalSimpleType</importe>
               </subtotalIVA>
            </arraySubtotalesIVA>
            <arrayDatosAdicionales>
               <datoAdicional>
                  <t>short</t>
                  <c1>string</c1>
                  <c2>string</c2>
                  <c3>string</c3>
                  <c4>string</c4>
                  <c5>string</c5>
                  <c6>string</c6>
               </datoAdicional>
            </arrayDatosAdicionales>
            <arrayCompradores>
               <comprador>
                  <codigoTipoDocumento>short</codigoTipoDocumento>
                  <numeroDocumento>long</numeroDocumento>
                  <porcentaje>PorcentajeSimpleType</porcentaje>
```

19 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

```
                </comprador>
            </arrayCompradores>
            <arrayActividades>
               <actividad>
                  <codigo>long</codigo>
               </actividad>
            </arrayActividades>
         </comprobanteCAERequest>
      </ser:autorizarComprobanteRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

###### **<authRequest>** es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente<br>representado|S|long|11|



**<comprobanteCAEARequest>** contiene los datos del comprobante. Es del tipo **<u>C  omprobanteType. IMPORTANTE: para mas detalles sobre éste y otros tipos de</u> datos consultar la Sección 3: “Definición de Tipos de Datos”** 

20 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0027-03.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0027-04.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
   <soapenv:Body>
```

```
      <ser:autorizarComprobanteResponse>
```

```
         <resultado>ResultadoSimpleType</resultado>
```

```
         <comprobanteResponse>
            <cuit>long</cuit>
            <codigoTipoComprobante>short</codigoTipoComprobante>
```

```
            <numeroPuntoVenta>NumeroPuntoVentaSimpleType</numeroPuntoVenta>
```

```
            <numeroComprobante>NumeroComprobanteSimpleType
```

```
</numeroComprobante>
```

21 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

```
            <fechaEmision>date</fechaEmision>
            <CAE>long</CAE>
            <fechaVencimientoCAE>date</fechaVencimientoCAE>
         </comprobanteResponse>
         <arrayObservaciones>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayObservaciones>
         <arrayErrores>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayErrores>
         <evento>
            <codigo>short</codigo>
            <descripcion>string</descripcion>
         </evento>
      </ser:autorizarComprobanteResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

22 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

###### Donde: 

###### **<autorizarComprobanteResponse>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleTy<br>pe|1|
|comprobanteRespo<br>nse|Existe si el resultado es<br>Aprobado. Contiene los<br>datos que identifican al<br>comprobante y los<br>referentes a la<br>autorización.|N|ComprobanteCAER<br>esponseType|--|
|arrayObservaciones|Indica los motivos por<br>los cuales el<br>comprobante fue<br>autorizado con<br>observaciones, en caso<br>de corresponder.|N|ArrayCodigosDescr<br>ipcionesType|--|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigosDescr<br>ipcionesType|--|
|evento|Contiene, de existir, un<br>anuncio informativo del<br>sistema.|N|CodigoDescripcion<br>Type|--|



###### **<comprobanteResponse>** es del tipo **ComprobanteCAEResponseType** 

###### **<comprobanteResponse>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|cuit|Cuit Emisora del<br>comprobante|S|long|11|
|codigoTipoComprob<br>ante|Especifica el tipo de<br>comprobante|S|short|3|
|numeroPuntoVenta|Indica el número de<br>punto de venta del|S|NumeroPuntoVentaS|5|



23 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
||comprobante<br>autorizado||impleType||
|numeroComprobant<br>e|Indica el número del<br>comprobante<br>aprobado-|S|NumeroComprobant<br>eSimpleType|8|
|fechaEmision|Fecha de emisión del<br>comprobante.|S|date|--|
|CAE|CAE asignado al<br>comprobante<br>autorizado.|S|long|14|
|fechaVencimientoC<br>AE|Fecha de<br>vencimiento del CAE<br>otorgado.|S|date|--|



##### **Ejemplo para “Autorizar Comprobante”** 

Ejemplo Factura A 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:autorizarComprobanteRequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
         <comprobanteCAERequest>
            <codigoTipoComprobante>1</codigoTipoComprobante>
            <numeroPuntoVenta>4000</numeroPuntoVenta>
            <numeroComprobante>1</numeroComprobante>
            <fechaEmision>2010-11-01</fechaEmision>
            <codigoTipoDocumento>80</codigoTipoDocumento>
```

24 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

```
            <numeroDocumento>30000000007</numeroDocumento>
<condicionIVAReceptor>1</condicionIVAReceptor>
            <importeGravado>100.00</importeGravado>
            <importeNoGravado>0.00</importeNoGravado>
            <importeExento>0.00</importeExento>
            <importeSubtotal>100.00</importeSubtotal>
            <importeOtrosTributos>1.00</importeOtrosTributos>
            <importeTotal>122.00</importeTotal>
            <codigoMoneda>PES</codigoMoneda>
            <cotizacionMoneda>1</cotizacionMoneda>
            <cancelaEnMismaMonedaExtranjera>N
</cancelaEnMismaMonedaExtranjera>
            <observaciones>Observaciones Comerciales, libre</observaciones>
            <codigoConcepto>1</codigoConcepto>
            <arrayOtrosTributos>
               <otroTributo>
                  <codigo>99</codigo>
                  <descripcion>Otro Tributo</descripcion>
                  <baseImponible>100.00</baseImponible>
                  <importe>1.00</importe>
               </otroTributo>
            </arrayOtrosTributos>
            <arrayItems>
               <item>
            <unidadesMtx>123456</unidadesMtx>
                  <codigoMtx>0123456789913</codigoMtx>
                  <codigo>P0001</codigo>
                  <descripcion>Descripción del producto P0001<descripcion>
                  <cantidad>1.00</cantidad>
                  <codigoUnidadMedida>7</codigoUnidadMedida>
                  <precioUnitario>100.00</precioUnitario>
                  <importeBonificacion>0.00</importeBonificacion>
                  <codigoCondicionIVA>5</codigoCondicionIVA>
```

25 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

```
                  <importeIVA>21.00</importeIVA>
                  <importeItem>121.00</importeItem>
               </item>
            </arrayItems>
            <arraySubtotalesIVA>
               <subtotalIVA>
                  <codigo>5</codigo>
                  <importe>21.00</importe>
               </subtotalIVA>
            </arraySubtotalesIVA>
            <arrayActividades>
               <actividad>
                  <codigo>120010</codigo>
               </actividad>
               <actividad>
                  <codigo>463300</codigo>
               </actividad>
            </arrayActividades>
         </comprobanteCAERequest>
      </ser:autorizarComprobanteRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:autorizarComprobanteResponse>
         <resultado>A</resultado>
         <comprobanteResponse>
            <cuit>66666666666</cuit>
            <codigoTipoComprobante>1</codigoTipoComprobante>
            <numeroPuntoVenta>4000</numeroPuntoVenta>
```

26 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

```
            <numeroComprobante>1</numeroComprobante>
            <fechaEmision>2010-11-01</fechaEmision>
            <CAE>12345678901234</CAE>
            <fechaVencimientoCAE>2010-11-16</fechaVencimientoCAE>
         </comprobanteResponse>
      </ser:autorizarComprobanteResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

###### Ejemplo Factura B 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:autorizarComprobanteRequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
         <comprobanteCAERequest>
            <codigoTipoComprobante>6</codigoTipoComprobante>
            <numeroPuntoVenta>4000</numeroPuntoVenta>
            <numeroComprobante>1</numeroComprobante>
            <fechaEmision>2010-12-15</fechaEmision>
            <codigoTipoDocumento>96</codigoTipoDocumento>
            <numeroDocumento>24999999</numeroDocumento>
<condicionIVAReceptor>5</condicionIVAReceptor>
            <importeGravado>100.00</importeGravado>
            <importeNoGravado>0.00</importeNoGravado>
            <importeExento>100.00</importeExento>
            <importeSubtotal>200.00</importeSubtotal>
```

27 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

```
            <importeOtrosTributos>0.01</importeOtrosTributos>
            <importeTotal>221.01</importeTotal>
            <codigoMoneda>PES</codigoMoneda>
            <cotizacionMoneda>1</cotizacionMoneda>
<cancelaEnMismaMonedaExtranjera>N
</cancelaEnMismaMonedaExtranjera>
            <observaciones>Campo Observaciones </observaciones>
            <codigoConcepto>1</codigoConcepto>
            <arrayOtrosTributos>
               <otroTributo>
                  <codigo>99</codigo>
                  <descripcion>Descripcion de otros tributos</descripcion>
                  <baseImponible>100</baseImponible>
                  <importe>0.01</importe>
               </otroTributo>
            </arrayOtrosTributos>
            <arrayItems>
               <item>
                  <unidadesMtx>1</unidadesMtx>
                  <codigoMtx>0123456789913</codigoMtx>
                  <codigo>Codigo interno de la empresa</codigo>
                  <descripcion>Producto 1</descripcion>
                  <cantidad>1</cantidad>
                  <codigoUnidadMedida>1</codigoUnidadMedida>
                  <precioUnitario>121</precioUnitario>
                  <importeBonificacion>0</importeBonificacion>
                  <codigoCondicionIVA>5</codigoCondicionIVA>
                  <importeItem>121.00</importeItem>
               </item>
               <item>
                  <unidadesMtx>1</unidadesMtx>
                  <codigoMtx>0123456779914</codigoMtx>
                  <codigo>Codigo interno de la empresa</codigo>
```

28 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

```
                  <descripcion>Producto 2</descripcion>
                  <cantidad>1</cantidad>
                  <codigoUnidadMedida>7</codigoUnidadMedida>
                  <precioUnitario>100</precioUnitario>
                  <codigoCondicionIVA>2</codigoCondicionIVA>
                  <importeItem>100</importeItem>
               </item>
            </arrayItems>
            <arraySubtotalesIVA>
               <subtotalIVA>
                  <codigo>5</codigo>
                  <importe>21</importe>
               </subtotalIVA>
            </arraySubtotalesIVA>
      <arrayActividades>
               <actividad>
                  <codigo>120010</codigo>
               </actividad>
               <actividad>
                  <codigo>463300</codigo>
               </actividad>
            </arrayActividades>
         </comprobanteCAERequest>
      </ser:autorizarComprobanteRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
   <soapenv:Body>
      <ns1:autorizarComprobanteResponse
xmlns:ns1="http://impl.service.wsmtxca.afip.gob.ar/service/">
         <resultado>A</resultado>
         <comprobanteResponse>
```

29 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

```
            <cuit>66666666666</cuit>
            <codigoTipoComprobante>6</codigoTipoComprobante>
            <numeroPuntoVenta>1</numeroPuntoVenta>
            <numeroComprobante>10</numeroComprobante>
            <fechaEmision>2010-12-15</fechaEmision>
            <CAE>60504000053157</CAE>
            <fechaVencimientoCAE>2010-12-25</fechaVencimientoCAE>
         </comprobanteResponse>
      </ns1:autorizarComprobanteResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

30 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

#### **Validaciones del Negocio** 

###### **<authRequest>...</authRequest>** 

|**Campo**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|cuitRepresentada|10005|La cuit emisora ha sido incluída<br>en la consulta de facturas<br>apócrifas|Rechaza|
|cuitRepresentada|10010|Debe encontrarse empadronado<br>en Codificación de Productos -<br>opción Factura con Detalle|Rechaza|



31 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

###### **<comprobanteCAERequest>…</comprobanteCAERequest>** 

###### Validaciones Excluyentes 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante|100|Podrá ser:<br>1 – Factura A<br>2 – Nota de Débito A<br>3 – Nota de Crédito A<br>6 – Factura B<br>7 – Nota de Débito B<br>8 – Nota de Crédito B<br>51 – Factura A con leyenda<br>OPERACIÓN SUJETA A RETENCIÓN<br>52 – Nota de Débito A con leyenda<br>OPERACIÓN SUJETA A RETENCIÓN<br>53 – Nota de Crédito A con<br>leyenda OPERACIÓN SUJETA A<br>RETENCIÓN<br>201 - Factura de Crédito<br>Electrónica MiPyMEs (FCE) A<br>202 - Nota de Débito Electrónica<br>MiPyMEs (FCE) A<br>203 - Nota de Crédito Electrónica<br>MiPyMEs (FCE) A<br>206- Factura de Crédito<br>Electrónica MiPyMEs (FCE) B<br>207 - Nota de Débito Electrónica<br>MiPyMEs (FCE) B<br>208 - Nota de Crédito Electrónica<br>MiPyMEs (FCE) B|Rechaza|
|||Consultar método<br>_consultarTiposComprobante_||



32 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante/<br>cuitRepresentada|100|El contribuyente no se encuentra<br>habilitado a emitir (según el tipo<br>de comprobante indicado)<br>comprobantes A, A con leyenda<br>PAGO EN CBU INFORMADA o A<br>con leyenda OPERACIÓN SUJETA<br>A RETENCIÓN|Rechaza|
|numeroPuntoVenta|101|Debe ser del tipo habilitado para<br>el régimen CAE Codificación de<br>Productos – Web Services y no<br>debe estar bloqueado. Consultar<br>método_consultarPuntosVenta_o<br>_consultarPuntosVentaCAE_|Rechaza|
|numeroPuntoVenta /<br>numeroComprobante /<br>codigoTipoComprobante|102|El número de comprobante<br>informado debe ser mayor en 1 al<br>último informado para igual punto<br>de venta y tipo de comprobante.<br>De no existir comprobante<br>informado para igual punto de<br>venta y codigoTipoComprobante,<br>el número de comprobante debe<br>ser igual a 1 (uno)|Rechaza|
|fechaEmision|103|Opcional. Para <codigoConcepto><br>igual a 1, la fecha de emisión del<br>comprobante puede ser hasta 5<br>días anteriores o posteriores<br>respecto de la fecha de<br>generación, pero sin extenderse al<br>mes siguiente;<br>si se indica <codigoConcepto><br>igual a 2 ó 3 puede ser hasta 10<br>días anteriores o posteriores a la<br>fecha de generación<br>Obs.: Si no se envía se le asignará<br>la fecha de proceso.|Rechaza|
|fechaEmision /<br>numeroPuntoVenta /<br>numeroComprobante /<br>codigoTipoComprobante|104|La fecha de emisión debe ser<br>mayor o igual a la fecha de<br>emisión del último comprobante<br>del mismo tipo e igual número de<br>punto de venta.|Rechaza|
|codigoTipoAutorizacion|105|No debe informarse|Rechaza|
|codigoAutorizacion|106|No debe informarse|Rechaza|
|fechaVencimiento|107|No debe informarse|Rechaza|



33 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoDocumento /<br>numeroDocumento|108|Si se informa uno de los campos<br>debe informarse el otro.|Rechaza|
|importeGravado|110|Si <codigoTipoComprobante> es<br>igual a 1, 2, 3, 51, 52, 53, 201,<br>202 ó 203:<br>Deberá ser igual a la sumatoria de<br><importeItem> menos<br><importeIVA> para la totalidad de<br>los ítems con<br><codigoCondicionIVA> igual a 3,<br>4, 5 ó 6.<br>Si <codigoTipoComprobante> es<br>igual a 6, 7 , 8, 206, 207 u 208:<br>Deberá ser igual a la sumatoria de<br><importeItem> menos el IVA<br>correspondiente (calculado en<br>base al importe y la alícuota de<br>cada ítem), para la totalidad de<br>los ítems con<br><codigoCondicionIVA> igual a 3,<br>4, 5 ó 6.<br>Margen de error:<br>Error relativo porcentual deberá<br>ser <= 0.01% o el error absoluto<br><=0.01*cantidad de ítems<br>gravados*|Rechaza|
|||Deberá coincidir con la sumatoria<br>de <importeItem> para los ítems<br>con <codigoCondicionIVA> igual a<br>1.||
|importeNoGravado|111|Margen de error:<br>Error relativo porcentual deberá<br>ser <= 0.01% o el error absoluto<br><=0.01*cantidad de ítems no<br>gravados*|Rechaza|



34 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||Deberá coincidir con la sumatoria<br>de <importeItem> para los ítems<br>con <codigoCondicionIVA> igual a<br>2.||
|importeExento|112|Margen de error:<br>Error relativo porcentual deberá<br>ser <= 0.01% o el error absoluto<br><=0.01*cantidad de ítems<br>exentos*|Rechaza|
|importeSubtotal|113|Deberá coincidir con la sumatoria<br>de los campos<br><importeNoGravado>,<br><importeGravado>,<br><importeExento>.<br>Margen de error:<br>Error relativo porcentual deberá<br>ser <= 0.01% o el error absoluto<br><=0.01*|Rechaza|
|||Debe ser igual a la sumatoria de<br>la totalidad de los campos<br><otroTributo><importe> (dentro<br>de <arrayOtrosTributos>).||
|importeOtrosTributos|114|Margen de error:<br>Error relativo porcentual deberá<br>ser <= 0.01% o el error absoluto<br><=0.01*cantidad de tributos*|Rechaza|
|importeTotal|115|Debe ser igual a<br><importeSubtotal>+<br><importeOtrosTributos> +<br>sumatoria de<br><subtotalIVA><importe> (dentro<br>del arraySubtotalesIVA).<br>Margen de error:<br>Error relativo porcentual deberá<br>ser <= 0.01% o el error absoluto<br><=0.01*|Rechaza|



35 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|importeTotal|116|Debe ser igual a<br><importeOtrosTributos> + la<br>sumatoria de la totalidad de los<br>campos <importeItem>.<br>Margen de error:<br>Error relativo porcentual deberá<br>ser <= 0.01% o el error absoluto<br><=0.01*cantidad de ítems*|Rechaza|
|codigoMoneda|117|Deberá ser igual a alguno de los<br>valores permitidos. Consultar<br>método_consultarMonedas_|Rechaza|
|cancelaEnMismaMonedaExtra<br>njera|118|En caso de enviar la marca de que<br>el pago del comprobante se<br>realiza en la misma moneda<br>extranjera para comprobantes que<br>no sean facturas. Unicamente se<br>puede utilizar con los códigos<br>habilitados (1,6,51,201,206)|Rechaza|
|cotizacionMoneda|119|No podrá ser inferior al 2% ni<br>superior en un 400% del que<br>suministra ARCA como orientativo<br>de acuerdo a la cotización oficial|Rechaza|
|cotizacionMoneda|120|Debe ser igual a 1 (uno) si<br><codigoMoneda> es igual a PES|Rechaza|
|cancelaEnMismaMonedaExtra<br>njera|164|En caso de enviar un valor<br>inválido para la marca de que el<br>pago de la factura se realiza en la<br>misma moneda extranjera. Los<br>valores válidos son S, N o vacío|Rechaza|
|codigoMoneda/<br>cancelaEnMismaMonedaExtra<br>njera|169|En caso de enviar la marca de que<br>el pago de la factura se realiza en<br>la misma moneda extranjera y<br>enviar como código de moneda el<br>Peso Argentino|Rechaza|



36 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoMoneda/<br>cotizacionMoneda/<br>cancelaEnMismaMonedaExtra<br>njera|192|En caso de enviar la marca de que<br>el pago de la factura se realiza en<br>la misma moneda extranjera, que<br>codigoMoneda es del grupo de<br>monedas con cotización del Banco<br>de la Nación Argentina (verAnexo<br>Monedas BNA<br>), que haya<br>cotización y que la misma no<br>coincida exactamente con el valor<br>enviado en el campo<br>cotizacionMoneda. En cuyo caso<br>se podrá omitir el mismo para que<br>la cotización de la factura sea la<br>obtenida de los registros de ARCA|Rechaza|
|cotizacionMoneda|194|El campo es obligatorio a<br>excepción de los casos para los<br>cuales se envia el campo<br>cancelaEnMismaMonedaExtranjera<br>y se puede obtener la cotizacion<br>asociada al codigoMoneda si esta<br>es del grupo de monedas del<br>Banco de la Nación Argentina (ver<br>Anexo Monedas BNA<br>)|Rechaza|
|cotizacionMoneda|195|No es posible indicar una<br>cotización negativa|Rechaza|
|codigoTipoComprobante /<br>codigoTipoDocumento /<br>numeroDocumento|253|Si <codigoTipoComprobante> NO<br>es 3, 8, 53, 203 o 208 (Nota de<br>Crédito), <codigoTipoDocumento><br>es igual a 80 (CUIT) y el<br><numeroDocumento> del<br>receptor/comprador fue inactivado<br>o invalidado.|Rechaza|
|codigoTipoComprobante /<br>codigoTipoDocumento /<br>numeroDocumento|265|Si <codigoTipoComprobante> NO<br>es 3, 8, 53, 203 o 208 (Nota de<br>Crédito), <codigoTipoDocumento><br>es igual a 80 (CUIT) y el<br><numeroDocumento> del<br>receptor/comprador fue limitada<br>por haber sido caracterizada como<br>sujeto no confiable en materia de<br>Seguridad Social.|Rechaza|
|codigoTipoDocumento /<br>numeroDocumento|303|Si <codigoTipoDocumento> es<br>igual a 80 (CUIT) y el<br><numeroDocumento> del<br>receptor/comprador fue limitada<br>por haber sido marcada como<br>Apocrifa.|Rechaza|



37 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||Deberá ser igual a alguno de los<br>siguientes valores:||
|codigoConcepto|121|1 – Productos<br>2 – Servicios<br>3 – Productos y Servicios|Rechaza|
|fechaServicioDesde|122|Opcional. Debe informarse si<br><codigoConcepto> es igual a 2 ó<br>3. En otro caso no corresponde.|Rechaza|
|fechaServicioHasta|123|Opcional. Debe informarse si<br><codigoConcepto> es igual a 2 ó<br>3. En otro caso no corresponde.|Rechaza|
|fechaVencimientoPago|124|Opcional. Debe informarse si<br><codigoConcepto> es igual a 2 ó<br>3. En otro caso no corresponde.|Rechaza|
|fechaVencimientoPago /<br>fechaEmision|125|La fecha de vencimiento de pago<br>debe ser posterior o igual a la<br>fecha de emisión.|Rechaza|
|arraySubtotalesIVA|127|Opcional. Debe informarse si<br>algún ítem tiene<br><codigoCondicionIVA> igual a 4,<br>5 ó 6. En otro caso no<br>corresponde.|Rechaza|
|codigoTipoDocumento /<br>numeroDocumento|128|Opcionales.<br>Deberán informarse en los<br>siguientes casos:<br>- cuando<br><codigoTipoComprobante> es<br>igual a 1, 2, 3, 51, 52, 53, 201,<br>202, 203, 206, 207 ó 208.<br>-cuando<br><codigoTipoComprobante> es<br>igual a 6, 7 u 8 y el importe<br>total del comprobante<br><importeTotal> es mayor ó<br>igual almonto en pesos<br>resultante según RG4444.|Rechaza|
|codigoTipoDocumento|129|Si <codigoTipoComprobante> es<br>igual a 1, 2, 3, 51, 52, 53, 201,<br>202, 203, 206, 207 ó 208.<br><codigoTipoDocumento> deberá<br>ser igual a 80 (CUIT)|Rechaza|



38 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|numeroDocumento|131|El Receptor no puede ser igual al<br>Emisor|Rechaza|
|codigoTipoDocumento|132|Deberá ser igual a alguno de los<br>valores permitidos. Consultar<br>método_consultarTiposDocumento_|Rechaza|
|fechaServicioDesde /<br>fechaServicioHasta|133|La Fecha de Servicio desde debe<br>ser menor o igual a la Fecha de<br>Servicio Hasta|Rechaza|
|numeroPuntoVenta /<br>codigoTipoComprobante|135|Solicitudes de autorización para<br>un mismo punto de venta y tipo<br>de comprobante deben ser<br>enviadas en forma sincrónica: si el<br>WS recibe una nueva solicitud<br>para un punto de venta y tipo de<br>comprobante dado mientras la<br>anterior está siendo procesada, la<br>nueva solicitud será rechazada|Rechaza|



39 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante/<br>codigoTipoDocumento/||Falta incluir en la sección<br>OtrosTributos la Percepción de IVA<br>No Categorizado (ID 13), según lo<br>dispuesto por la RG 2126/2006.<br>Se debe informar el tributo<br><codigo> 13 (Percepción de IVA<br>No Categorizado) con un<br><importe> mayor a 0 (cero)<br>dentro del nodo<br><arrayOtrosTributos> cuando se<br>cumplan simultáneamente las<br>siguientes condiciones:||
|numeroDocumento/<br>importeGravado/<br>arraySubtotalesIVA/<br>arrayOtrosTributos/<br>importeOtrosTributos|145|-<br><codigoTipoComprobante><br>corresponda a un<br>comprobante clase B (6, 7<br>u 8).<br>-<br><codigoTipoDocumento><br>sea igual a 80 (CUIT).<br>-<br><numeroDocumento><br>corresponda a<br>23000000000 (No<br>Categorizado).<br>-<br>La suma de<br><importeGravado> más la<br>sumatoria de los campos<br><importe> dentro de<br><arraySubtotalesIVA> sea<br>mayor a 0 (cero).|Rechaza|
|fechaHoraGen|146|La fecha/hora de generación solo<br>debe informarse para<br>comprobantes CAEA|Rechaza|
|cuitRepresentada|147|Si <codigoTipoComprobante> es<br>igual a 201, 202, 203, 206, 207 ó<br>208. Por las condiciones de la<br>CUIT Emisora, no corresponde<br>realizar FCE|Rechaza|
|fechaVencimientoPago|148|Si <codigoTipoComprobante> es<br>igual a 201 ó 206. La Fecha de<br>Vencimiento de Pago es<br>obligatorio para Facturas de<br>Crédito MiPyME|Rechaza|



40 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|fechaVencimientoPago|149|Si <codigoTipoComprobante> es<br>igual a 202, 203, 207 ó 208. La<br>Fecha de Vencimiento de Pago no<br>debe informarse para Notas de<br>Crédito o Débito de las Facturas<br>de Crédito MiPYME|Rechaza|
|codigoTipoDocumento /<br>numeroDocumento|150|Si <codigoTipoComprobante> es<br>igual a 201, 202, 203, 206, 207 ó<br>208. La CUIT Receptora no está<br>incluida en el listado de empresas<br>grandes según cronograma<br>vigente ni optó por ser receptora<br>de Factura de Crédito MiPyme|Rechaza|
|cuitRepresentada /<br>codigoTipoDocumento /<br>numeroDocumento /<br>importeTotal|151|Si <codigoTipoComprobante> es<br>igual a 1 ó 6,**y**<br>La CUIT Receptora está incluida<br>en el listado de empresas<br>grandes según cronograma<br>vigente u optó por ser receptora<br>de Factura de Crédito MiPyme,**y**<br>Por las condiciones de la CUIT<br>Emisora,**y**<br>El monto facturado es mayor o<br>igual al Reglamentado<br>Corresponde realizar Factura<br>Electrónica de Crédito MiPyME,<br>realice un comprobante con<br><codigoTipoComprobante> 201 o<br>206.|Rechaza|



41 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|cuitRepresentada /<br>codigoTipoDocumento /<br>numeroDocumento /<br>importeTotal|152|Si <codigoTipoComprobante> es<br>igual a 201 ó 206,**y**<br>La CUIT Receptora está incluida<br>en el listado de empresas<br>grandes según cronograma<br>vigente u optó por ser receptora<br>de Factura de Crédito MiPyme,**y**<br>Por las condiciones de la CUIT<br>Emisora,**y**<br>El monto facturado es menor al<br>Reglamentado<br>NO Corresponde realizar Factura<br>Electrónica de Crédito MiPyME,<br>realice un comprobante con<br><codigoTipoComprobante> 1 o 6.|Rechaza|
|importeTotal|153|Si <codigoTipoComprobante> es<br>igual a 203 ó 208. El importe total<br>del comprobante a autorizar no<br>puede ser mayor o igual al saldo<br>de la operación actual de la cuenta<br>corriente|Rechaza|
|codigoMoneda|154|Si <codigoTipoComprobante> es<br>igual a 202, 203, 207 ó 208, la<br>moneda debe:<br><br>coincidir con la Factura<br>vinculada, ó<br><br>ser Pesos Argentinos si la<br>Factura vinculada ya fue<br>aceptada, cancelada o<br>rechazada y se desea<br>realizar un ajuste por<br>diferencia de cambio|Rechaza|
|numeroDocumento|155|Si <codigoTipoComprobante> es<br>igual a 201, 202, ó 203 la CUIT<br>del receptor debe encontrarse<br>activa en IVAo en monotributo.|Rechaza|
|numeroDocumento|156|Si <codigoTipoComprobante> es<br>igual a 206, 207, ó 208 la CUIT<br>del receptor debe encontrarse<br>activa como Responsable Inscripto<br>en IVA, IVA Exento o<br>Monotributista.|Rechaza|



42 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|numeroDocumento|157|Si <codigoTipoComprobante> es<br>igual a 201, 202, 203, 206, 207 ó<br>208. La CUIT Receptora no<br>registra alta en el Domicilio Fiscal<br>Electrónico|Rechaza|
|fechaEmision /<br>codigoMoneda|158|Si <codigoTipoComprobante> es<br>igual a 202, 203, 207 ó 208. Para<br>realizar una Nota de Débito o<br>Crédito con moneda distinta a la<br>Factura la <fechaEmision> de la<br>misma debe ser posterior a la<br>aceptación de la Factura o Cuenta<br>Corriente Asociada|Rechaza|
|codigoTipoComprobante /<br>periodoComprobantesAsociad<br>os|159|Si <codigoTipoComprobante> es<br>igual a 202, 203, 207 ó 208<br>perteneciente a Factura de Crédito<br>Electrónica no corresponde<br>informar un periodo de<br>comprobantes asociados.|Rechaza|
|codigoTipoComprobante /<br>arrayComprobantesAsociados<br>/<br>periodoComprobantesAsociad<br>os|160|Si <codigoTipoComprobante> es<br>igual a 2, 3, 7, 8, 52 ó 53. Falta<br>informar comprobante/s<br>asociado/s puntual del tipo<br>factura, nota de debito o nota de<br>crédito válido/s o informar un<br>período de comprobantes<br>asociados válido|Rechaza|
|codigoTipoComprobante /<br>arrayComprobantesAsociados<br>/<br>periodoComprobantesAsociad<br>os|161|Si <codigoTipoComprobante> es<br>igual a 2, 3, 7, 8, 52 ó 53.<br>No debe informar un período de<br>comprobantes asociados cuando<br>informa comprobante/s asociado/s<br>puntual del tipo factura, nota de<br>debito o nota de crédito|Rechaza|
|codigoTipoComprobante /<br>periodoComprobantesAsociad<br>os|162|Si <codigoTipoComprobante> es<br>igual a 1, 2, 51, 201 ó 206<br>correspondientes a Facturas no<br>corresponde informar un periodo<br>de comprobantes asociados.|Rechaza|
|codigoTipoDocumento /<br>numeroDocumento|163|La cuit receptora se encuentra<br>inactiva por haber sido inlcuída en<br>la consulta de facturas apócrifas.|Rechaza|



43 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigo / arrayActividades|165|Si ocurrió un error imprevisto al<br>momento de validar las<br>actividades a quedar asociadas al<br>comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Rechaza|
|codigo / arrayActividades|166|Si <codigo> se encuentra mas de<br>una vez en el array de actividades<br>(no admite repetidos). Ver el<br>Anexo de Rubros de Actividades y<br>Remitos|Rechaza|
|codigo / arrayActividades|167|Si <codigo> no se encuentra<br>entre las actividades vigentes para<br>la cuit representada. Ver elAnexo<br>de Rubros de Actividades y<br>Remitos|Rechaza|
|codigo / arrayActividades|168|Si <codigo> se encuentra<br>asociado a un conjunto de<br>actividades de un “rubro” y se<br>encontraron otros <codigo><br>dentro del array que se<br>encuentran asociados a otro<br>conjunto de un “rubro” distinto.<br>Ver elAnexo de Rubros de<br>Actividades y Remitos|Rechaza|
|codigoTipoComprobante /<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>fechaEmision /<br>arrayComprobantesAsociados|170|Si ocurrio un error imprevisto al<br>validar los comprobantes<br>asociados que sean de tipo remito<br>(88, 990, 91, 995, 997, 993,<br>994). Ver elAnexo de Rubros de<br>Actividades y Remitos|Rechaza|
|codigoTipoComprobante /<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>fechaEmision /<br>arrayComprobantesAsociados|171|Si el comprobante asociado es del<br>tipo remito (88, 990, 91, 995,<br>997, 993, 994), y no fue<br>encontrado en los registros de<br>ARCA, o bien fue encontrado, pero<br>la información asociada al mismo<br>no es la esperada. Ver elAnexo de<br>Rubros de Actividades y Remitos|Rechaza|



44 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante /<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>fechaEmision /<br>arrayComprobantesAsociados|172|Si el comprobante asociado es del<br>tipo remito (88, 990, 91, 995,<br>997, 993, 994), y fue encontrado<br>en los registros de ARCA, pero el<br>mismo se encuentra en un estado<br>inválido. Dichos estados varian<br>según el tipo de remito del que se<br>trate. Ver elAnexo de Rubros de<br>Actividades y Remitos|Rechaza|
|numeroDocumento /<br>arrayComprobantesAsociados|173|Si el comprobante asociado es del<br>tipo remito (91, 995, 997, 993,<br>994), y fue encontrado en los<br>registros de ARCA, pero la cuit del<br>receptor de dicho remito no<br>coincide con la cuit del receptor<br>del comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Rechaza|
|codigoTipoComprobante /<br>arrayComprobantesAsociados<br>codigo / arrayActividades|175|Si el conjunto de códigos<br>indicados en el Array de<br>Actividades identifican el<br>comprobante como perteneciente<br>al rubro “Compra y Venta de<br>Carne” y el tipo de comprobante<br>asociado es remito, pero el mismo<br>no es carnico (88, 990, 91, 997,<br>993, 994), se rechazara el<br>comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Rechaza|
|codigoTipoComprobante /<br>arrayComprobantesAsociados<br>codigo / arrayActividades|176|Si el conjunto de códigos<br>indicados en el Array de<br>Actividades identifican el<br>comprobante como perteneciente<br>al rubro “Tabaco Acondicionado” o<br>“Tabaco en Hebras” y el tipo de<br>comprobante asociado es remito,<br>pero el mismo no es Tabaco<br>Acondicionado o Tabaco en Hebras<br>(91, 997, 993, 994, 995), se<br>rechazara el comprobante. Ver el<br>Anexo de Rubros de Actividades y<br>Remitos|Rechaza|



45 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante /<br>arrayComprobantesAsociados<br>codigo / arrayActividades|177|Si el conjunto de códigos<br>indicados en el Array de<br>Actividades identifican el<br>comprobante como perteneciente<br>al rubro “Tabaco Acondicionado” y<br>el tipo de comprobante asociado<br>es remito, pero el mismo no es<br>Tabaco Acondicionado (990, 91,<br>997, 993, 994, 995), se rechazara<br>el comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Rechaza|
|codigoTipoComprobante /<br>arrayComprobantesAsociados<br>codigo / arrayActividades|178|Si el conjunto de códigos<br>indicados en el Array de<br>Actividades identifican el<br>comprobante como perteneciente<br>al rubro “Tabaco en Hebras” y el<br>tipo de comprobante asociado es<br>remito, pero el mismo no es<br>Tabaco en Hebras (88, 91, 997,<br>993, 994, 995), se rechazara el<br>comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Rechaza|
|codigoTipoComprobante /<br>arrayComprobantesAsociados<br>codigo / arrayActividades|180|Si el conjunto de códigos<br>indicados en el Array de<br>Actividades identifican el<br>comprobante como perteneciente<br>al rubro “Harina” y el tipo de<br>comprobante asociado es remito,<br>pero el mismo no es Harina (88,<br>91, 997, 995), se rechazara el<br>comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Rechaza|
|codigoTipoComprobante /<br>arrayComprobantesAsociados<br>codigo / arrayActividades|181|Si el conjunto de códigos<br>indicados en el Array de<br>Actividades identifican el<br>comprobante como perteneciente<br>al rubro “Harina” y no se<br>especifico ningún Remito del tipo<br>Harina (993 y 994), se rechazara<br>el comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Rechaza/<br>Observa<br>según<br>fechas en<br>la RG<br>5264/202<br>2|



46 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante /<br>arrayComprobantesAsociados<br>codigo / arrayActividades|182|Si el conjunto de códigos<br>indicados en el Array de<br>Actividades identifican el<br>comprobante como perteneciente<br>al rubro “Compra y Venta de<br>Carne” y no se especifico ningún<br>Remito del tipo Carnico (995), se<br>rechazara el comprobante. Ver el<br>Anexo de Rubros de Actividades y<br>Remitos|Rechaza/<br>Observa<br>según<br>fechas en<br>RG<br>5259/202<br>2|
|codigoConcepto /<br>arrayComprobantesAsociados|183|Los códigos de concepto<br>permitidos para asociar Remitos<br>Cárnicos (995) al Comprobante<br>son 1 – Productos y 3 – Productos<br>y Servicios|Rechaza|
|codigoTipoComprobante /<br>arrayComprobantesAsociados<br>arrayActividades|184|Si no se especifican actividades, y<br>el Remito a Asociar es un Remito<br>Sectorial (88, 990, 993, 994, 995,<br>997), se rechazara el<br>comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Rechaza|
|codigoTipoComprobante /<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>fechaEmision /<br>arrayComprobantesAsociados|185|Si el comprobante asociado es del<br>tipo remito (88, 990, 91, 995,<br>997, 993, 994), y fue encontrado<br>en los registros de ARCA, pero se<br>encuentra marcado como de<br>exportación, mientras que el<br>presente servicio solo acepta<br>Remitos para el Mercado. Ver el<br>Anexo de Rubros de Actividades y<br>Remitos|Rechaza|
|codigoTipoComprobante /<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>arrayComprobantesAsociados|186|Si el comprobante asociado es del<br>tipo remito (88, 990, 91, 995,<br>997, 993, 994), y ya fue<br>declarado una vez en el array de<br>comprobantes asociados. Ver el<br>Anexo de Rubros de Actividades y<br>Remitos|Rechaza|



47 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|condicionIVAReceptor/<br>fechaEmision|190|Si no se informa la condición de<br>IVA del Receptor (obligatoria) o<br>bien se informa un valor no<br>contemplado por el servicio. Ver<br>método<br>consultarCondicionesIVAReceptor|Rechaza|
|condicionIVAReceptor/<br>codigoTipoComprobante/<br>fechaEmision|191|Si se informa una combinación<br>invalida de Condición de IVA del<br>Receptor y Tipo de Comprobante.<br>Ver método<br>consultarCondicionesIVAReceptor|Rechaza|



48 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

###### **Validaciones NO Excluyentes** 

|**Campo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoDocumento /<br>numeroDocumento|109|Si <codigoTipoDocumento> es<br>igual a 80, 86 o 87,<br><numeroDocumento> debe ser<br>válido y activo, excepto para<br><codigoTipoComprobante> 6, 7 u<br>8, <codigoTipoDocumento> 80 y<br><numeroDocumento> igual a<br>23000000000.|Observa|
|numeroDocumento|130|Si <codigoTipoComprobante> es<br>igual a 1, 2, 3, 51, 52 ó 53 la CUIT<br>del receptor debe encontrarse<br>activa en IVA o en monotributo|Observa|
|numeroDocumento|134|Si <codigoTipoComprobante> es<br>igual a 1, 2, 3, 51, 52 ó 53 y<br><codigoTipoDocumento> es igual<br>a 80 (CUIT), dicha CUIT deberá<br>encontrarse activa en el Sistema<br>Registral|Observa|



49 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante/<br>codigoTipoDocumento/<br>numeroDocumento/<br>importeGravado/<br>arraySubtotalesIVA/<br>arrayOtrosTributos/<br>importeOtrosTributos|150|Falta incluir en la sección<br>OtrosTributos la Percepción de IVA<br>No Categorizado (ID 13), según lo<br>dispuesto por la RG 2126/2006.<br>Se debe informar el tributo<br><codigo> 13 (Percepción de IVA<br>No Categorizado) con un<br><importe> mayor a 0 (cero)<br>dentro del nodo<br><arrayOtrosTributos> cuando se<br>cumplan simultáneamente las<br>siguientes condiciones:<br>-<br><codigoTipoComprobante><br>corresponda a un<br>comprobante clase B (6, 7<br>u 8).<br>-<br><codigoTipoDocumento><br>sea igual a 80 (CUIT).<br>-<br><numeroDocumento><br>corresponda a<br>23000000000 (No<br>Categorizado).<br>-<br>La suma de<br><importeGravado> más la<br>sumatoria de los campos<br><importe> dentro de<br><arraySubtotalesIVA> sea<br>mayor a 0 (cero).|Observa|
|codigoTipoDocumento /<br>numeroDocumento|164|Si <codigoTipoComprobante> es<br>igual a 1, 2, 3, 51, 52 ó 53 la CUIT<br>del receptor es activa en<br>monotributo|Observa|
|cuitRepresentada|169|Si <cuitRepresentada> tiene<br>pendiente de presentación el<br>formulario de habilitación de<br>comprobantes o su fecha de<br>presentación es anterior a tu alta<br>en IVA|Observa|
|numeroDocumento|188|Si <numeroDocumento> es<br>inexistente en el padron del<br>Organismo|Observa|



50 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante/<br>arrayComprobantesAsoci<br>ados/importeTotal|194|Siendo <codigoTipoComprobante><br>una Nota de Crédito (3, 8, 53, 203<br>y 208), si la sumatoria de los<br>importes totales de los elementos<br>del array<br><arrayComprobantesAsociados><br>(sin incluir Remitos) supera el<br><importeTotal> de la Nota de<br>Crédito|Observa|
|codigoTipoComprobante/<br>codigoTipoDocumento/<br>numeroDocumento|253|Si <codigoTipoComprobante> es<br>3, 8, 53, 203 o 208 (Nota de<br>Crédito), <codigoTipoDocumento><br>es igual a 80 (CUIT) y el<br><numeroDocumento> del<br>receptor/comprador fue inactivado<br>o invalidado.|Observa|
|codigoTipoComprobante/<br>codigoTipoDocumento/<br>numeroDocumento|265|Si <codigoTipoComprobante> es<br>3, 8, 53, 203 o 208 (Nota de<br>Crédito), <codigoTipoDocumento><br>es igual a 80 (CUIT) y el<br><numeroDocumento> del<br>receptor/comprador fue limitada<br>por haber sido caracterizada como<br>sujeto no confiable en materia de<br>Seguridad Social.|Observa|
|codigoTipoComprobante<br>/ numeroDocumento|311|Si el <numeroDocumento> del<br>receptor/comprador se encuentra<br>marcada como fallecido y no está<br>marcado como sucesión indivisa.|Observa|



51 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

###### **<comprobanteAsociado>…</comprobanteAsociado>** 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante|200|Deberá ser igual a  88 o 990 si el tipo<br>de comprobante cuya autorización<br>se solicita es igual a 1, 6 o 51<br>Deberá ser igual a 1, 2, 3, 88 o 990 si<br>el tipo de comprobante cuya<br>autorización se solicita es igual a 2 o<br>3.<br>Deberá ser igual a 6, 7, 8, 88 o 990 si<br>el tipo de comprobante cuya<br>autorización se solicita es igual a 7 u<br>8.<br>Deberá ser igual a 51, 52, 53, 88 o<br>990 si el tipo de comprobante cuya<br>autorización se solicita es igual a 52<br>o 53.<br>Deberá ser igual a 201, 202, 203, 88,<br>91, 990 o 995 si el tipo de<br>comprobante cuya autorización se<br>solicita es igual a 202 o 203.<br>Deberá ser igual a 206, 207, 208, 88,<br>91, 990 o 995 si el tipo de<br>comprobante cuya autorización se<br>solicita es igual a 207 u 208.|Rechaza|
|numeroPuntoVenta|202|El tipo de punto de venta, en caso de<br>ser electrónico, deberá ser alguno de<br>los siguientes: RECE para aplicativo y<br>web services, Factura en Línea -<br>Responsable Inscripto, Factura en<br>Línea - Método Alternativo al RECE<br>(límite de 100), Codificación de<br>Productos - Web services,<br>Codificación de Productos - Factura<br>en Línea,CAEA - Fact. Elect.(RECE)-|Rechaza|



52 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||RI IVA o CAEA - Codificación de<br>Productos.||
|codigoTipoComprobante|203|Deberá ser igual a 1, 2, 3, 6, 7, 8, 51,<br>52, 53, 201, 202, 203, 206, 207, 208,<br>88, 91, 990 o 995.|Rechaza|
|codigoTipoComprobante /<br>cuit|204|El campo cuit es opcional y solo<br>puede completarse si el tipo de<br>comprobante es 88 o 990 (solo es<br>necesario si el remito fue emitido<br>por un tercero)|Rechaza|
|codigoTipoComprobante /<br>numeroPuntoVenta /<br>numeroComprobante / cuit|205|El remito asociado deberá obrar en<br>las bases del organismo.|Rechaza|
|codigoTipoComprobante /<br>numeroPuntoVenta /<br>numeroComprobante / cuit|206|Si remito asociado corresponde a<br>tabaco de terceros, deberá estar en<br>estado Confirmado|Rechaza|
|codigoTipoComprobante /<br>numeroPuntoVenta /<br>numeroComprobante / cuit|207|El receptor del remito asociado<br>deberá conicidir con el receptor del<br>comprobante|Rechaza|
|codigoTipoComprobante|208|Deberá ser igual a 88, 91, 990 o 995<br>si el tipo de comprobante cuya<br>autorización se solicita es igual a 201<br>o 206|Rechaza|
|cuit|209|Al autorizar una nota de débito o<br>crédito de Factura Electrónica de<br>Crédito MiPyME (202, 203, 207,<br>208), debe enviar el campo cuit para<br>el tipo de comprobante asociado<br>indicado|Rechaza|
|cuit|210|Al autorizar una nota de débito o<br>crédito de Factura Electrónica de<br>Crédito MiPyME (202, 203, 207,<br>208), el campo cuit para el tipo de<br>comprobante asociado indicado<br>debe coincidir con la cuit emisora del<br>comprobante a autorizar|Rechaza|
|codigoTipoComprobante /<br>numeroPuntoVenta /<br>numeroComprobante|211|Si el punto de venta es del tipo<br>electrónico el comprobante asociado<br><codigoTipoComprobante>|Rechaza|



53 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||<numeroPuntoVenta><br><numeroComprobante> deberá<br>obrar en las bases del organismo.||
|arrayComprobantesAsociados|212|Al autorizar una nota de débito o<br>crédito de Factura Electrónica de<br>Crédito MiPyME (202, 203, 207,<br>208), debe haber un y sólo un<br>comprobante asociado de Factura<br>Electrónica de Crédito MiPyME:<br><br>201 o 206, para NO<br>anulación<br><br>201, 202, 203, 206, 207 o<br>208, para Anulación|Rechaza|
|arrayComprobantesAsociados|213|Para CUITS Emisoras y Receptoras<br>candidatas al Régimen de Factura<br>Electrónica de Crédito, al autorizar<br>una nota de débito o crédito de<br>Factura Electrónica (2, 3, 7, 8, 52,<br>53), debe haber al menos un<br>comprobante asociado de Factura<br>Electrónica (1, 2, 3, 6, 7, 8, 51, 52 o<br>53)|Rechaza|
|codigoTipoComprobante|214|Si está presente el dato adicional<br>código 22 en S (es una nota de<br>anulación):<br><br>Si el tipo de comprobante a<br>autorizar es una nota de<br>crédito (203 o 208) el tipo de<br>comprobante asociado a<br>revertir debe ser 201, 202,<br>206 ó 207<br>Si el tipo de comprobante a<br>autorizar es una nota de<br>débito (202 o 207) el tipo de<br>comprobante asociado a<br>revertir debe ser 203 ó 208|Rechaza|
|codigoTipoComprobante|215|Si está presente el dato adicional<br>código 22 en N (NO es una nota de<br>anulación),debe existir un|Rechaza|



54 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||comprobante asociado del tipo 201<br>o 206.||
|codigoTipoComprobante /<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit|216|Si el comprobante a autorizar es de<br>Anulación, el comprobante asociado<br>debe haber sido rechazado por el<br>comprador mediante el Sistema de<br>Regitro de Facturas Electrónicas de<br>Crédito MiPyME.|Rechaza|
|codigoTipoComprobante /<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit|217|Si el comprobante a autorizar NO es<br>de Anulación, el comprobante<br>asociado NO debe haber sido<br>rechazado por el comprador<br>mediante el Sistema de Regitro de<br>Facturas Electrónicas de Crédito<br>MiPyME.|Rechaza|
|fechaEmision|218|Al autorizar un comprobante de<br>Factura Electrónica de Crédito<br>MiPyME (201, 202, 203, 206, 207,<br>208), debe enviar el campo<br>fechaEmision para el comprobante<br>asociado del tipo Remito|Rechaza|
|fechaEmision|219|La fecha de emisión del<br>comprobante asociado no puede ser<br>posterior a la fecha del comprobante<br>a autorizar|Rechaza|
|fechaEmision|220|La fecha de emisión del<br>comprobante asociado informada no<br>coincide con la existente en nuestros<br>registros|Rechaza|
|fechaEmision|221|La fecha de emisión de este<br>comprobante no puede ser anterior<br>a la factura asociada|Rechaza|
|codigoTipoComprobante /<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit|222|El comprobante asociado no posee<br>cuit del receptor|Rechaza|
|codigoTipoComprobante /<br>numeroPuntoVenta /<br>numeroComprobante /|223|El comprobante asociado posee otro<br>cuit de receptor|Rechaza|



55 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|cuit||||
|fechaEmision|224|Si el punto de venta del<br>comprobante asociado NO es del<br>tipo electrónico debe informar la<br>fecha de emisión|Rechaza|
|fechaEmision|225|Si el punto de venta del<br>comprobante asociado NO es del<br>tipo electrónico la fecha de emisión<br>no puede ser posterior a la fecha de<br>la autorización|Rechaza|
|numeroDocumento|188|Si <numeroDocumento> es<br>inexistente en el padron del<br>Organismo|Observa|



56 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

###### **Validaciones NO Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|



###### **<periodoComprobantesAsociados>…</** **<u>periodoComprobantesAsociados></u>** 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|fechaDesde /<br>fechaHasta|2200|La fechaHasta debe ser posterior o<br>igual fechaDesde|Rechaza|
|fechaHasta /<br>fechaEmision|2201|La fechaHasta del<br>periodoComprobantesAsociados<br>debe ser anterior o igual a la fecha<br>de emisión del comprobante por el<br>cual se está solicitando la<br>autorización|Rechaza|



###### **Validaciones NO Excluyentes** 

|**Campo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|fechaDesde /<br>fechaHasta|2202|Si el comprobante a autorizar<br>incluye percepciones, el rango de<br>fecha informado debe<br>corresponder al mismo Mes/Año|Observa|



57 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

###### **<otroTributo>...</otroTributo>** 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigo|300|Valores permitidos: consultar método<br>_consultarTiposTributo_|Rechaza|
|descripcion|301|Opcional. Deberá informarse si<br><codigo> es igual a 99|Rechaza|
|descripcion|302|Es obligatorio ingresar una Descripción<br>al realizar un tipo de comprobante de<br>Factura Electrónica de Crédito MiPyME|Rechaza|



###### **<subtotalIVA>...</subtotalIVA>** 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigo|400|Valores permitidos: 4, 5, 6|Rechaza|
|importe|401|Para comprobantes clase “A” o “A con<br>leyenda OPERACIÓN SUJETA A<br>RETENCIÓN”:<br>Deberá coincidir con la sumatoria de<br>todos los <importeIVA> de <item><br>donde la alícuota de IVA coincida con la<br>indicada, es decir, donde<br><codigoCondicionIVA> de <item> =<br><codigo> de <subtotalIVA>.|Rechaza|
|||Para comprobantes clase “B”:<br>Deberá coincidir con la sumatoria de<br>todos los importes IVA calculados en<br>base al importe y alícuota IVA de<br><item> donde la alícuota de IVA<br>coincida con la indicada, es decir,<br>donde<codigoCondicionIVA>de||



58 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||<item> = <codigo> de <subtotalIVA>.||
|||Margen de error:<br>Error relativo porcentual deberá ser <=<br>0.01% o el error absoluto <=0.01*<br>cantidad de ítems con igual código de<br>alícuota de IVA*||
|codigo|402|No se deberá repetir (no pueden<br>incluírse dos subtotales IVA con el<br>mismo código)|Rechaza|
|codigo|403|Si existen uno o más ítems con una<br>determinada alícuota IVA, deberá<br>existir el correspondiente subtotal IVA<br>para dicha alícuota. No se sebe incluír<br>un subtotal IVA si dicha alícuota no<br>está presente en al menos un ítem.|Rechaza|
|importe|405|La suma de los subtotales de IVA no<br>puede ser negativa.|Rechaza|



###### **<item>...</item>** 

###### **Validaciones NO Excluyentes** 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoMtx|504|Si <codigoMtx> no se corresponde con un<br>GTIN registrado, activo y vigente, el<br>comprobante quedara observado.|Observa|



###### **Validaciones Excluyentes** 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|unidadesMtx|500|Opcional si <codigoUnidadMedida> es 99 ó<br>97, para el resto de los casos es obligatorio.|Rechaza|



59 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|unidadesMtx|501|De informarse deberá ser mayor o igual a 1<br>(uno)|Rechaza|
|unidadesMtx|502|Longitud máxima 6 posiciones.|Rechaza|
|codigoMtx|503|Opcional si <codigoUnidadMedida> es 99 ó<br>97, para el resto de los casos es obligatorio.|Rechaza|
|codigo|505|Opcional. Longitud máxima 50 posiciones.|Rechaza|
|descripcion|506|Cantidad máxima de caracteres permitidos<br>es 4000. Importante: no es necesario (ni<br>recomendable) completar con espacios.|Rechaza|
|cantidad|507|No corresponde para<br><codigoUnidadMedida> igual a 99 o 97.<br>En otro caso es obligatorio.|Rechaza|
|codigoUnidad<br>Medida|508|Deberá ser alguno de los valores<br>permitidos: consultar método<br>_consultarUnidadesMedida_|Rechaza|
|precioUnitario|509|No corresponde para<br><codigoUnidadMedida> igual a 99 o 97.<br>En otro caso es obligatorio.|Rechaza|
|importeBonific<br>acion|510|Opcional. No corresponde para<br><codigoUnidadMedida> igual a 99 o 97.|Rechaza|
|importeBonific<br>acion|511|De informarse deberá ser menor o igual a<br><precioUnitario>*<cantidad>|Rechaza|
|codigoCondicio<br>nIVA|512|Deberá coincidir con alguno de los valores<br>permitidos: consultar método<br>_consultarCondicionesIVA_|Rechaza|
|codigoCondicio<br>nIVA /<br>codigoUnidad<br>Medida|513|Si <codigoUnidadMedida> es 99 deberá<br>existir por lo menos otro ítem con igual<br><codigoCondicionIVA> y<br><codigoUnidadMedida> distinta a la<br>informada para este ítem.|Rechaza|
|importeIVA|514|Obligatorio si <codigoTipoComprobante> es<br>igual a 1, 2, 3, 51, 52 ó 53.<br>No corresponde para<br><codigoTipoComprobante> igual a 6, 7 u 8.|Rechaza|



60 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||Para <codigoTipoComprobante> igual a 1,<br>2 ó 3 y unidad de medida distinto a 95, 97<br>o 99, deberá ser igual a<br>(<precioUnitario> * <cantidad><br>-<importeBonificacion>) * alícuota de IVA<br>correspondiente.||
|importeIVA|515|Para <codigoTipoComprobante> igual a 1,<br>2, 3, 51, 52 ó 53 y unidad de medida igual<br>a 95 deberá ser igual a (-1) *<br>(<precioUnitario> * <cantidad> -<br><importeBonificacion>) * alícuota de IVA<br>correspondiente.<br>Para <codigoTipoComprobante> igual a 1,<br>2, 3, 51, 52 ó 53 y unidad de medida igual<br>a 97 o 99, deberá ser igual a<br><importeItem> - <importeItem> / (1 +<br>alícuota de IVA correspondiente).<br>El error relativo porcentual deberá ser <=<br>0.01% o el error absoluto <= 0.01*|Rechaza|
|importeIVA|516|Si <codigoTipoComprobante> es igual a 1,<br>2, 3, 51, 52 ó 53 y <codigoUnidadMedida><br>es 99, el valor absoluto de la sumatoria de<br>los importes ingresados para este campo no<br>puede superar a la sumatoria de los<br>importes <importeIVA> informado con la<br>misma alícuota.<br>El error relativo porcentual deberá ser <=<br>0.01% o el error absoluto <= 0.01*|Rechaza|
|importeIVA|517|Si <codigoTipoComprobante> es igual a 1,<br>2, 3, 51, 52 ó 53 y <codigoUnidadMedida><br>es:<br>- 99 deberá ser menor o igual a 0 (cero),<br>- 97 podrá ser menor, mayor o igual a 0<br>(cero).<br>- 95 deberá ser menor o igual a 0 (cero),<br>- Cualquier otro caso deberá ser mayor o<br>igual a 0 (cero).|Rechaza|



61 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|importeItem|518|Si <codigoUnidadMedida> es:<br>- 99 deberá ser menor a 0 (cero),<br>- 97 podrá ser menor, o mayor igual a 0<br>(cero).<br>- 95 deberá ser menor a 0 (cero),<br>- Cualquier otro caso deberá ser mayor o<br>igual a 0 (cero).|Rechaza|
|||Si <codigoTipoComprobante> es igual a 1,<br>2, 3, 51, 52 ó 53 y <codigoUnidadMedida><br>es distinto a 95, 97 ó 99, deberá ser igual a<br>(<precioUnitario> sin IVA * <cantidad><br>-<importeBonificacion>)*(1+alícuota).<br>Si <codigoTipoComprobante> es igual a 1,<br>2, 3, 51, 52 ó 53 y <codigoUnidadMedida><br>es igual a 95 ser igual a (-1) *<br>(<precioUnitario> sin IVA * <cantidad><br>-<importeBonificacion>)*(1+alícuota).||
|importeItem|519|Si <codigoTipoComprobante> es igual a 6,<br>7 u 8 y <codigoUnidadMedida> es distinto<br>a 95, 97 ó 99 deberá ser igual a<br>(<precioUnitario> con IVA * <cantidad><br>-<importeBonificacion>).<br>Si <codigoTipoComprobante> es igual a 6,<br>7 u 8 y <codigoUnidadMedida> es igual a<br>95 ser igual a (-1) * (<precioUnitario> con<br>IVA * <cantidad> -<importeBonificacion>).<br>En ambos casos el error relativo porcentual<br>deberá ser <= 0.01% o el error absoluto<br><=0.01*|Rechaza|
|unidadesMtx/<br>codigoMtx|520|Si se informa el campo <unidadesMtx><br>entonces debe informarse el campo<br><codigoMtx> y viceversa.|Rechaza|
|importeIVA|521|Si <codigoCondicionIVA> es igual a_1, 2 ó 3_<br>entonces <importeIVA> deberá ser igual a<br>0 (cero).|Rechaza|



62 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

63 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

###### **<datoAdicional>...</datoAdicional>** 

Los datos adicionales sólo deberán ser incluídos si el emisor pertenece al conjunto de emisores habilitado para usar datos adicionales (“Adicionales por R.G.”). En ese caso podrá incluír el o los datos adicionales que correspondan, especificando el tipo de dato adicional de acuerdo a la situación del emisor. El listado de tipos de datos adicionales se puede consultar con el método consultarTiposDatosAdicionales. 

Por ejemplo, si el emisor está incluído en el Régimen de Promoción Industrial, deberá incluír un dato adicional tipo 2. 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|t|320|Valores permitidos: consultar método<br>_consultarTiposDatosAdicionales_|Rechaza|
|t / c1…c6|321|Si t es igual a 2 (“Dato Adicional para<br>Empresas Promovidas”), en c1 se<br>deberá indicar el id de proyecto (el<br>mismo deberá corresponder a la cuit<br>emisora del comprobante) o cero (0) en<br>caso de que la actividad facturada no<br>esté alcanzada por el Régimen de<br>Promoción Industrial.<br>Los campos c2 a c6 no deberán<br>informarse (reservados para uso futuro)|Rechaza|
|t / c1…c6|323|Si t es igual a:<br>11(“Dato Adicional para Operaciones<br>Económicas Relacionadas con Bienes<br>Inmuebles”)<br>12(“Dato Adicional para Locacion<br>temporaria de Inmuebles con fines<br>Turisticos”)<br>13(“Dato Adicional para Representantes<br>de Modelos”)<br>14 (“Dato Adicional para Agencias de<br>Publicidad”)|Rechaza|



64 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||15 (“Dato Adicional para Personas<br>Físicas que desarrollen actividad de<br>Modelaje”)<br>En c1 se deberá indicar cero (0) en<br>caso de que la actividad facturada no<br>esté alcanzada por el Régimen o 1<br>(uno) en caso de que la actividad<br>facturada esté alcanzada por el<br>Régimen.<br>Los campos c2 a c6 no deberán<br>informarse (reservados para uso futuro)||
|||Si t es igual a 10 (“Dato Adicional para<br>Educación Pública de Gestión Privada”)<br>En c1 se deberá indicar cero (0) en<br>caso de que la actividad facturada no<br>esté alcanzada por el Régimen o 1<br>(uno) en caso de que la actividad<br>facturada esté alcanzada por el<br>Régimen.||
|t / c1…c6|324|Si se informa el campo c1 igual a<br>1(uno) debe informar en el campo c2 el<br>Tipo de Documento y en el campo c3 el<br>Numero de Documento (los mismos<br>corresponden a los identificadores<br>10.11 y 10.12 respectivamente segun<br>la R.G. 4291 - Anexo (art. 15, 17 y 19),<br>1 - Establecimientos de educación<br>publica de gestion privadas ).<br>Los campos c4 a c6 no deberán<br>informarse (reservados para uso futuro)|Rechaza|
|||Si t es igual a 10 (“Dato Adicional para<br>Educación Pública de Gestión Privada”)<br>y c1 igual a 1(uno).||
|t / c1…c6|325|En c2 debe informar alguno de los<br>valores permitidos: consultar método<br>consultarTiposDocumento. Si se indica<br>c2 con 80, 86 ú 87 (CUIT, CUIL y CDI<br>respectivamente) el número informado<br>en c3 deberá obrar en las bases del|Rechaza|



65 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||organismo.||
|t / c1…c6|322|No se puede incluír más de un dato<br>adicional (sólo se permite un id por<br>comprobante)|Rechaza|
|t|326|Los tipos de dato adicional 21, 22 o 23<br>sólo corresponden a comprobantes de<br>Factura Electrónica de Crédito MiPyME|Rechaza|
|t / c1…c6|327|Para el tipo de dato adicional 22,<br>Anulación, debe indicar en el campo c1<br>S (si) si es de anulación o N (no) si no<br>es de anulación|Rechaza|
|t / c1…c6|328|Para el tipo de dato adicional 21, CBU y<br>Alias del Emisor, el CBU informado en el<br>campo c1 no corresponde al Emisor<br>según nuestros registros|Rechaza|
|t / c1…c6|329|Si el tipo de Comprobante a autorizar<br>es 202, 203, 207 o 208, debe indicar el<br>dato adicional código 22, Anulación,<br>para indicar si este es un comprobante<br>de anulación o no|Rechaza|
|t / c1…c6|330|Si el tipo de Comprobante a autorizar<br>es 201 o 206, NO debe indicar el dato<br>adicional código 22, Anulación. No<br>corresponde a un comprobante Factura.|Rechaza|
|t / c1…c6|331|Si el tipo de Comprobante a autorizar<br>es 201 o 206, debe indicar el dato<br>adicional código 21, CBU y Alias emisor.|Rechaza|
|t / c1…c6|332|Si el tipo de Comprobante a autorizar<br>es 202, 203, 207 o 208, NO debe<br>indicar el dato adicional código 21, CBU<br>y Alias emisor.|Rechaza|
|t / c1…c6|333|Para el tipo de dato adicional 21, 22 y<br>23, debe indicar el campo c1|Rechaza|
|t / c1…c6|334|Para el tipo de dato adicional 27,<br>Opción de Transferencia, las opciones<br>válidas son ADC para Agente de<br>Depósito Colectivo o SCA para Sistema<br>de Circulación Abierta|Rechaza|
|t / c1…c6|335|Si el tipo de Comprobante a autorizar<br>es 201 o 206, debe indicar el dato<br>adicional código 27, Opción de<br>Transferencia.|Rechaza|
|t / c1…c6|336|Si el tipo de Comprobante a autorizar<br>es 202, 203, 207 o 208, NO debe|Rechaza|



66 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||indicar el dato adicional código 27,<br>Opción de Transferencia.||
|t / c1…c6|337|Si el tipo de Comprobante a autorizar<br>NO es 1, 2, 3, 201, 202, 203, NO debe<br>indicar el dato adicional código 5,<br>Motivo de Excepcion - Cómputo IVA<br>Crédito Fiscal.|Rechaza|
|t / c1…c6|338|Si el tipo de Comprobante a autorizar<br>es 1, 2, 3, 201, 202, 203, y se indica el<br>dato adicional código 5, se debera<br>indicar el campo c1 (Motivo de<br>Excepcion) de forma obligatoria.|Rechaza|
|t / c1…c6|339|Si el tipo de Comprobante a autorizar<br>es 1, 2, 3, 201, 202, 203, y se indica el<br>dato adicional código 5, y el campo el<br>campo c1 (Motivo de Excepcion) NO es<br>un numérico del 1 al 6.|Rechaza|
|t / c1…c6|340|Si el tipo de Comprobante a autorizar<br>es 1, 2, 3, 201, 202, 203, y se indica el<br>dato adicional código 5, y no se<br>deberán utilizar ninguno de los<br>restantes campos reservados a futuro<br>campos de c2 a c6.|Rechaza|



###### **<comprador>...</comprador>** 

El grupo de compradores sólo se deberá incluír para respaldar las operaciones de venta de bienes muebles registrables a un conjunto de adquirentes. 

###### **Validaciones Excluyentes** 

|**Campo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|arrayCompradores|420|Si se informar el grupo de<br>compradores debe tener mas de un<br>comprador|Rechaza|
|codigoTipoDocumento/<br>numeroDocumento|421|Si se informa el grupo de<br>compradores, el tipo y número de<br>documento del Receptor es<br>obligatorio. Cuando se informan<br>compradores múltiples, el que se|Rechaza|



67 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||indique con mayor porcentaje deberá<br>figurar como receptor del<br>comprobante. En caso de no haber<br>un único comprador con porcentaje<br>mayor, debe informar uno de ellos.||
|codigoTipoDocumento|422|El tipo de documento de los<br>compradores debe ser CUIT, CUIL o<br>CDI|Rechaza|
|codigoTipoDocumento/<br>numeroDocumento|423|Número de documento informado<br>repetido. Sólo Se debe informar una<br>vez al comprador|Rechaza|
|porcentaje|424|El Porcentaje de Titularidad del<br>Comprador debe ser mayor a 0<br>(cero)|Rechaza|
|porcentaje|425|El Porcentaje de Titularidad del<br>Comprador debe ser menor a 100<br>(cien)|Rechaza|
|porcentaje|426|El Emisor del comprobante no puede ser<br>comprador|Rechaza|
|porcentaje|427|La suma de los porcentajes indicados<br>en la lista de compradores debe ser<br>igual a 100|Rechaza|
|codigoTipoDocumento/<br>numeroDocumento|428|El receptor del comprobante debe<br>incluírse con el mismo tipo y número<br>de documento en el grupo de<br>compradores|Rechaza|
|codigoTipoDocumento/<br>numeroDocumento/<br>porcentaje|429|El receptor del comprobante (tipo y<br>número de documento) debe<br>coincidir con el comprador que tenga<br>el mayor porcentaje en la lista de<br>compradores. En caso de no haber<br>un único comprador con porcentaje<br>mayor, deberá coincidir con uno de<br>ellos|Rechaza|
|codigoTipoDocumento/<br>numeroDocumento|430|Las CUIT/CUIL/CDI de los<br>compradores deberán encontrarse<br>activas en el Sistema Registral|Rechaza|
|codigoTipoComprobante<br>/numeroDocumento|431|Si <codigoTipoComprobante> es<br>igual a 1, 2, 3, 51, 52 ó 53 las CUITs<br>de los compradores deben<br>encontrarse activa en IVAo en<br>monotributo.|Rechaza|



68 de 384 

Autorizar un Comprobante CAE (autorizarComprobante) 

|**Campo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|arrayCompradores<br>/codigoConcepto|432|Sólo se puede informar el<br>arrayCompradores para<br>codigoConcepto igual a 1 (Productos)|Rechaza|
|arrayCompradores /<br>codigoTipoComprobante|433|Si <codigoTipoComprobante> es<br>igual a 201, 202, 203, 206, 207 ó<br>208, no puede informar compradores<br>múltiples.|Rechaza|
|numeroDocumento/<br>codigoTipoDocumento/<br>condicionIVAReceptor|342|Si <numeroDocumento> es la CUIT<br>para Sujeto No Categorizado<br>(23000000000) y el<br><codigoTipoDocumento> es distinto<br>de B (6, 7 u 8) o si la<br><condicionIVAReceptor> no se<br>corresponde con Sujeto No<br>Categorizado|Rechaza|
|||Si <codigoTipoDocumento> es igual<br>a 80 (CUIT), se debe validar que el<br>número ingresado esté registrado en<br>el padrón del Organismo y se<br>encuentre en estado activo para<br>dicho tipo de documento.<br>Esta validación aplica para<br>comprobantes:||
|codigoTipoDocumento/<br>numeroDocumento/<br>codigoTipoComprobante|349|-<br>Comprobantes Clase A<br>-<br>Comprobantes Clase B. Donde<br><numeroDocumento> es<br>distinto de la CUIT de Sujeto<br>No Categorizado y no sea una<br>CUIT Pais, y el<br><importeTotal> del<br>comprobante (pesificado al<br>tipo de cambio informado en<br>caso de moneda extranjera)<br>sea igual o mayor a<br>$10.000.000.|Rechaza|



69 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0076-00.png)


#### **Autorizar un Ajuste IVA CAE (autorizarAjusteIVA)** 

El sistema cliente envía la información del comprobante de ajuste de IVA que desea autorizar mediante un requerimiento el cual es atendido por WS MTXCA pudiendo producirse las siguientes situaciones: 

- Supere todas las validaciones, el comprobante es aprobado, se asigna el CAE y su respectiva fecha de vencimiento, 

- No supera alguna de las validaciones no excluyentes, el comprobante es aprobado con observaciones, se le asigna el CAE con la fecha de vencimiento, 

   - No supere alguna de las validaciones excluyentes, el comprobante no es aprobado y la solicitud es rechazada. 

Cabe aclarar que las validaciones excluyentes son aquellas que en el caso de no ser superadas provocan un rechazo y las validaciones no excluyentes aprueban la solicitud pero con observaciones. 

70 de 384 

Autorizar un Ajuste IVA CAE 

#### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0077-03.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0077-04.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
```

```
   <soapenv:Body>
```

71 de 384 

Autorizar un Ajuste IVA CAE 

```
      <ser:autorizarAjusteIVARequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
         <comprobanteCAERequest>
            <codigoTipoComprobante>short</codigoTipoComprobante>
            <numeroPuntoVenta>NumeroPuntoVentaSimpleType</numeroPuntoVenta>
            <numeroComprobante>NumeroComprobanteSimpleType
                         </numeroComprobante>
            <fechaEmision>date</fechaEmision>
            <codigoTipoAutorizacion>CodigoTipoAutorizacionSimpleType
</codigoTipoAutorizacion>
            <codigoAutorizacion>long</codigoAutorizacion>
            <fechaVencimiento>date</fechaVencimiento>
            <codigoTipoDocumento>short</codigoTipoDocumento>
            <numeroDocumento>long</numeroDocumento>
<condicionIVAReceptor>short</condicionIVAReceptor>
            <importeGravado>ImporteTotalSimpleType</importeGravado>
            <importeNoGravado>ImporteTotalSimpleType</importeNoGravado>
            <importeExento>ImporteTotalSimpleType</importeExento>
            <importeSubtotal>ImporteTotalSimpleType</importeSubtotal>
            <importeOtrosTributos>ImporteTotalSimpleType
</importeOtrosTributos>
            <importeTotal>ImporteTotalSimpleType</importeTotal>
            <codigoMoneda>string</codigoMoneda>
            <cotizacionMoneda>decimal</cotizacionMoneda>
            <observaciones>string</observaciones>
            <codigoConcepto>short</codigoConcepto>
```

72 de 384 

Autorizar un Ajuste IVA CAE 

```
            <fechaServicioDesde>date</fechaServicioDesde>
            <fechaServicioHasta>date</fechaServicioHasta>
            <fechaVencimientoPago>date</fechaVencimientoPago>
            <fechaHoraGen>dateTime</fechaHoraGen>
            <arrayComprobantesAsociados>
               <comprobanteAsociado>
                  <codigoTipoComprobante>short</codigoTipoComprobante>
                  <numeroPuntoVenta>NumeroPuntoVentaSimpleType
</numeroPuntoVenta>
                  <numeroComprobante>NumeroComprobanteSimpleType
                                     </numeroComprobante>
                  <cuit>long</cuit>
                  <fechaEmision>date</fechaEmision>
               </comprobanteAsociado>
            </arrayComprobantesAsociados>
            <periodoComprobantesAsociados>
               <fechaDesde>date</fechaDesde>
               <fechaHasta>date</fechaHasta>
            </periodoComprobantesAsociados>
            <arrayItems>
               <item>
<unidadesMtx>int</unidadesMtx>
                  <codigoMtx>string</codigoMtx>
                  <codigo>string</codigo>
                  <descripcion>string</descripcion>
                  <cantidad>DecimalSimpleType</cantidad>
                  <codigoUnidadMedida>short</codigoUnidadMedida>
                  <precioUnitario>DecimalSimpleType</precioUnitario>
                  <importeBonificacion>DecimalSimpleType
</importeBonificacion>
```

73 de 384 

Autorizar un Ajuste IVA CAE 

```
                  <codigoCondicionIVA>short</codigoCondicionIVA>
                  <importeIVA>ImporteSubtotalSimpleType</importeIVA>
                  <importeItem>ImporteSubtotalSimpleType</importeItem>
               </item>
            </arrayItems>
            <arraySubtotalesIVA>
               <subtotalIVA>
                  <codigo>short</codigo>
                  <importe>ImporteTotalSimpleType</importe>
               </subtotalIVA>
            </arraySubtotalesIVA>
            <arrayDatosAdicionales>
               <datoAdicional>
                  <t>short</t>
                  <c1>string</c1>
                  <c2>string</c2>
                  <c3>string</c3>
                  <c4>string</c4>
                  <c5>string</c5>
                  <c6>string</c6>
               </datoAdicional>
            </arrayDatosAdicionales>
            <arrayCompradores>
               <comprador>
                  <codigoTipoDocumento>short</codigoTipoDocumento>
                  <numeroDocumento>long</numeroDocumento>
                  <porcentaje>PorcentajeSimpleType</porcentaje>
                </comprador>
            </arrayCompradores>
            <arrayActividades>
```

74 de 384 

Autorizar un Ajuste IVA CAE 

```
               <actividad>
                  <codigo>long</codigo>
```

```
               </actividad>
            </arrayActividades>
         </comprobanteCAERequest>
      </ser:autorizarAjusteIVARequest>
   </soapenv:Body>
</soapenv:Envelope>
```

###### Donde: 

###### **<authRequest>** es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente<br>representado|S|long|11|



75 de 384 

Autorizar un Ajuste IVA CAE 

**<comprobanteCAEARequest>** contiene los datos del comprobante. Es del tipo **<u>C  omprobanteType. IMPORTANTE: para mas detalles sobre éste y otros tipos de</u> datos consultar la Sección 3: “Definición de Tipos de Datos”** 

##### **Mensaje de Respuesta** 

**Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0082-04.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0082-05.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
```

76 de 384 

Autorizar un Ajuste IVA CAE 

```
   <soapenv:Body>
      <ser:autorizarAjusteIVAResponse>
         <resultado>ResultadoSimpleType</resultado>
         <comprobanteResponse>
            <cuit>long</cuit>
            <codigoTipoComprobante>short</codigoTipoComprobante>
            <numeroPuntoVenta>NumeroPuntoVentaSimpleType</numeroPuntoVenta>
            <numeroComprobante>NumeroComprobanteSimpleType
</numeroComprobante>
            <fechaEmision>date</fechaEmision>
            <CAE>long</CAE>
            <fechaVencimientoCAE>date</fechaVencimientoCAE>
         </comprobanteResponse>
         <arrayObservaciones>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayObservaciones>
         <arrayErrores>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayErrores>
         <evento>
            <codigo>short</codigo>
            <descripcion>string</descripcion>
         </evento>
      </ser:autorizarAjusteIVAResponse>
```

77 de 384 

Autorizar un Ajuste IVA CAE 

```
   </soapenv:Body>
```

```
</soapenv:Envelope>
```

###### Donde: 

###### **<autorizarAjusteIVAResponse>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleTy<br>pe|1|
|comprobanteRespo<br>nse|Existe si el resultado es<br>Aprobado. Contiene los<br>datos que identifican al<br>comprobante y los<br>referentes a la<br>autorización.|N|ComprobanteCAER<br>esponseType|--|
|arrayObservaciones|Indica los motivos por<br>los cuales el<br>comprobante fue<br>autorizado con<br>observaciones, en caso<br>de corresponder.|N|ArrayCodigosDescr<br>ipcionesType|--|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigosDescr<br>ipcionesType|--|
|evento|Contiene, de existir, un<br>anuncio informativo del<br>sistema.|N|CodigoDescripcion<br>Type|--|



###### **<comprobanteResponse>** es del tipo **ComprobanteCAEResponseType** 

###### **<comprobanteResponse>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|cuit|Cuit Emisora del<br>comprobante|S|long|11|
|codigoTipoComprob<br>ante|Especifica el tipo de<br>comprobante|S|short|3|



78 de 384 

Autorizar un Ajuste IVA CAE 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|numeroPuntoVenta|Indica el número de<br>punto de venta del<br>comprobante<br>autorizado|S|NumeroPuntoVentaS<br>impleType|5|
|numeroComprobant<br>e|Indica el número del<br>comprobante<br>aprobado-|S|NumeroComprobant<br>eSimpleType|8|
|fechaEmision|Fecha de emisión del<br>comprobante.|S|date|--|
|CAE|CAE asignado al<br>comprobante<br>autorizado.|S|long|14|
|fechaVencimientoC<br>AE|Fecha de<br>vencimiento del CAE<br>otorgado.|S|date|--|



##### **Ejemplo para “Autorizar Ajuste IVA”** 

Ejemplo Nota Débito A 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:autorizarAjusteIVARequest>
         <authRequest>
            <token>?</token>
            <sign>?</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
         <comprobanteCAERequest>
            <codigoTipoComprobante>2</codigoTipoComprobante>
            <numeroPuntoVenta>1</numeroPuntoVenta>
            <numeroComprobante>31</numeroComprobante>
            <fechaEmision>2011-02-22</fechaEmision>
```

79 de 384 

Autorizar un Ajuste IVA CAE 

```
            <codigoTipoDocumento>80</codigoTipoDocumento>
            <numeroDocumento>30000000007</numeroDocumento>
<condicionIVAReceptor>1</condicionIVAReceptor>
            <importeSubtotal>0</importeSubtotal>
            <importeTotal>200</importeTotal>
            <codigoMoneda>DOL</codigoMoneda>
            <cotizacionMoneda>4</cotizacionMoneda>
            <codigoConcepto>1</codigoConcepto>
            <arrayComprobantesAsociados>
               <comprobanteAsociado>
                  <codigoTipoComprobante>1</codigoTipoComprobante>
                  <numeroPuntoVenta>1</numeroPuntoVenta>
                  <numeroComprobante>1</numeroComprobante>
               </comprobanteAsociado>
            </arrayComprobantesAsociados>
            <arrayItems>
               <item>
                  <unidadesMtx>1</unidadesMtx>
                  <codigoMtx>7790001001139</codigoMtx>
                  <codigo></codigo>
                  <descripcion>Nota de Débito - Ajuste de IVA</descripcion>
                  <codigoUnidadMedida>7</codigoUnidadMedida>
                  <codigoCondicionIVA>5</codigoCondicionIVA>
                  <importeIVA>100</importeIVA>
                  <importeItem>100</importeItem>
               </item>
               <item>
                  <unidadesMtx>1</unidadesMtx>
                  <codigoMtx>7790001001139</codigoMtx>
                  <codigo></codigo>
                  <descripcion>Nota de Débito - Ajuste de IVA</descripcion>
                  <codigoUnidadMedida>7</codigoUnidadMedida>
                  <codigoCondicionIVA>6</codigoCondicionIVA>
```

80 de 384 

Autorizar un Ajuste IVA CAE 

```
                  <importeIVA>100</importeIVA>
                  <importeItem>100</importeItem>
               </item>
            </arrayItems>
            <arraySubtotalesIVA>
               <subtotalIVA>
                  <codigo>5</codigo>
                  <importe>100</importe>
               </subtotalIVA>
               <subtotalIVA>
                  <codigo>6</codigo>
                  <importe>100</importe>
               </subtotalIVA>
            </arraySubtotalesIVA>
            <arrayActividades>
               <actividad>
                  <codigo>120010</codigo>
               </actividad>
               <actividad>
                  <codigo>463300</codigo>
               </actividad>
            </arrayActividades>
         </comprobanteCAERequest>
      </ser:autorizarAjusteIVARequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
   <soapenv:Body>
      <ns1:autorizarAjusteIVAResponse
xmlns:ns1="http://impl.service.wsmtxca.afip.gob.ar/service/">
         <resultado>A</resultado>
```

81 de 384 

Autorizar un Ajuste IVA CAE 

```
         <comprobanteResponse>
            <cuit>66666666666</cuit>
            <codigoTipoComprobante>2</codigoTipoComprobante>
            <numeroPuntoVenta>1</numeroPuntoVenta>
            <numeroComprobante>31</numeroComprobante>
            <fechaEmision>2011-02-22</fechaEmision>
            <CAE>61084001078528</CAE>
            <fechaVencimientoCAE>2011-03-04</fechaVencimientoCAE>
         </comprobanteResponse>
      </ns1:autorizarAjusteIVAResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

Ejemplo Nota de Débito B 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:autorizarAjusteIVARequest>
         <authRequest>
            <token>?</token>
            <sign>?</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
         <comprobanteCAERequest>
            <codigoTipoComprobante>7</codigoTipoComprobante>
            <numeroPuntoVenta>1</numeroPuntoVenta>
            <numeroComprobante>5</numeroComprobante>
            <fechaEmision>2011-02-22</fechaEmision>
<condicionIVAReceptor>5<condicionIVAReceptor/>
            <importeSubtotal>0</importeSubtotal>
```

82 de 384 

Autorizar un Ajuste IVA CAE 

```
<importeTotal>200</importeTotal>
            <codigoMoneda>DOL</codigoMoneda>
            <cotizacionMoneda>4</cotizacionMoneda>
            <codigoConcepto>1</codigoConcepto>
            <arrayComprobantesAsociados>
               <comprobanteAsociado>
                  <codigoTipoComprobante>6</codigoTipoComprobante>
                  <numeroPuntoVenta>1</numeroPuntoVenta>
                  <numeroComprobante>1</numeroComprobante>
               </comprobanteAsociado>
            </arrayComprobantesAsociados>
            <arrayItems>
               <item>
                  <unidadesMtx>1</unidadesMtx>
                  <codigoMtx>7790001001139</codigoMtx>
                  <codigo></codigo>
                  <descripcion>Nota de Débito - Ajuste de IVA</descripcion>
                  <codigoUnidadMedida>7</codigoUnidadMedida>
                  <codigoCondicionIVA>5</codigoCondicionIVA>
                  <importeItem>100</importeItem>
               </item>
               <item>
                  <unidadesMtx>1</unidadesMtx>
                  <codigoMtx>7790001001139</codigoMtx>
                  <codigo></codigo>
                  <descripcion>Nota de Débito - Ajuste de IVA</descripcion>
                  <codigoUnidadMedida>7</codigoUnidadMedida>
                  <codigoCondicionIVA>6</codigoCondicionIVA>
                  <importeItem>100</importeItem>
               </item>
            </arrayItems>
            <arraySubtotalesIVA>
               <subtotalIVA>
```

83 de 384 

Autorizar un Ajuste IVA CAE 

```
                  <codigo>5</codigo>
                  <importe>100</importe>
               </subtotalIVA>
               <subtotalIVA>
                  <codigo>6</codigo>
                  <importe>100</importe>
               </subtotalIVA>
            </arraySubtotalesIVA>
            <arrayActividades>
               <actividad>
                  <codigo>120010</codigo>
               </actividad>
               <actividad>
                  <codigo>463300</codigo>
               </actividad>
            </arrayActividades>
         </comprobanteCAERequest>
      </ser:autorizarAjusteIVARequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
   <soapenv:Body>
      <ns1:autorizarAjusteIVAResponse
xmlns:ns1="http://impl.service.wsmtxca.afip.gob.ar/service/">
         <resultado>A</resultado>
         <comprobanteResponse>
            <cuit>66666666666</cuit>
            <codigoTipoComprobante>7</codigoTipoComprobante>
            <numeroPuntoVenta>1</numeroPuntoVenta>
            <numeroComprobante>5</numeroComprobante>
            <fechaEmision>2011-02-22</fechaEmision>
```

84 de 384 

Autorizar un Ajuste IVA CAE 

```
            <CAE>61084001078557</CAE>
            <fechaVencimientoCAE>2011-03-04</fechaVencimientoCAE>
         </comprobanteResponse>
      </ns1:autorizarAjusteIVAResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

85 de 384 

Autorizar un Ajuste IVA CAE 

#### **Validaciones del Negocio** 

###### **<authRequest>...</authRequest>** 

|**Campo**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|cuitRepresentada|10010|Debe encontrarse<br>empadronado en Codificación<br>de Productos - opción Factura<br>con Detalle|Rechaza|



###### **<comprobanteCAERequest>…</comprobanteCAERequest>** 

###### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||Podrá ser:<br>2 – Nota de Débito A<br>3 – Nota de Crédito A<br>7 – Nota de Débito B||
|codigoTipoComprobante|136|8 – Nota de Crédito B<br>52 – Nota de Débito A con<br>leyenda OPERACIÓN<br>SUJETA A RETENCIÓN<br>53 – Nota de Crédito A con<br>leyenda OPERACIÓN<br>SUJETA A RETENCIÓN|Rechaza|
|codigoTipoComprobante/<br>cuitRepresentada|136|El contribuyente no se<br>encuentra habilitado a<br>emitir (según el tipo de<br>comprobante indicado)<br>comprobantes A, A con<br>Leyenda o A con leyenda<br>OPERACIÓN SUJETA A<br>RETENCIÓN|Rechaza|



86 de 384 

Autorizar un Ajuste IVA CAE 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|numeroPuntoVenta|101|Debe ser del tipo habilitado<br>para el régimen CAE<br>Codificación de Productos –<br>Web Services y no debe<br>estar bloqueado. Consultar<br>método<br>_consultarPuntosVenta_o<br>_consultarPuntosVentaCAE_|Rechaza|
|numeroPuntoVenta /<br>numeroComprobante /<br>codigoTipoComprobante|102|El número de comprobante<br>informado debe ser mayor<br>en 1 al último informado<br>para igual punto de venta y<br>tipo de comprobante.<br>De no existir comprobante<br>informado para igual punto<br>de venta y<br>codigoTipoComprobante, el<br>número de comprobante<br>debe ser igual a 1 (uno)|Rechaza|
|fechaEmision|103|Opcional. Para<br><codigoConcepto> igual a<br>1, la fecha de emisión del<br>comprobante puede ser<br>hasta 5 días anteriores o<br>posteriores respecto de la<br>fecha de generación, pero<br>sin extenderse al mes<br>siguiente;<br>si se indica<br><codigoConcepto> igual a 2<br>ó 3 puede ser hasta 10 días<br>anteriores o posteriores a la<br>fecha de generación<br>Obs.: Si no se envía se le<br>asignará la fecha de<br>proceso.|Rechaza|
|fechaEmision /<br>numeroPuntoVenta /<br>numeroComprobante /<br>codigoTipoComprobante|104|La fecha de emisión debe<br>ser mayor o igual a la fecha<br>de emisión del último<br>comprobante del mismo<br>tipo e igual número de<br>punto de venta.|Rechaza|
|codigoTipoAutorizacion|105|No debe informarse|Rechaza|
|codigoAutorizacion|106|No debe informarse|Rechaza|
|fechaVencimiento|107|No debe informarse|Rechaza|



87 de 384 

Autorizar un Ajuste IVA CAE 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoDocumento /<br>numeroDocumento|108|Si se informa uno de los<br>campos debe informarse el<br>otro.|Rechaza|
|importeGravado|137|No debe informarse|Rechaza|
|importeNoGravado|138|No debe informarse|Rechaza|
|importeExento|139|No debe informarse|Rechaza|
|importeSubtotal|140|Deberá informarse en 0<br>(cero)|Rechaza|
|importeOtrosTributos|141|No debe informarse|Rechaza|
|importeTotal|142|Debe ser igual a la<br>sumatoria de<br><subtotalIVA><importe><br>(dentro del<br>arraySubtotalesIVA).|Rechaza|
|importeTotal|143|Debe ser igual a la<br>sumatoria de la totalidad de<br>los campos <importeItem>.|Rechaza|
|codigoMoneda|117|Deberá ser igual a alguno<br>de los valores permitidos.<br>Consultar método<br>_consultarMonedas_|Rechaza|
|cancelaEnMismaMonedaE<br>xtranjera|118|En caso de enviar la marca<br>de que el pago del<br>comprobante se realiza en<br>la misma moneda<br>extranjera para<br>comprobantes que no sean<br>facturas. Unicamente se<br>puede utilizar con los<br>códigos habilitados<br>(1,6,51,201,206)|Rechaza|
|cotizacionMoneda|119|No podrá ser inferior al 2%<br>ni superior en un 400% del<br>que suministra ARCA como<br>orientativo de acuerdo a la<br>cotización oficial|Rechaza|
|cotizacionMoneda|120|Debe ser igual a 1 (uno) si<br><codigoMoneda> es igual a<br>PES|Rechaza|



88 de 384 

Autorizar un Ajuste IVA CAE 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|cancelaEnMismaMonedaE<br>xtranjera|164|En caso de enviar un valor<br>inválido para la marca de<br>que el pago de la factura se<br>realiza en la misma moneda<br>extranjera. Los valores<br>válidos son S, N o vacío|Rechaza|
|codigoMoneda/<br>cancelaEnMismaMonedaE<br>xtranjera|169|En caso de enviar la marca<br>de que el pago de la factura<br>se realiza en la misma<br>moneda extranjera y enviar<br>como código de moneda el<br>Peso Argentino|Rechaza|
|codigoMoneda/<br>cotizacionMoneda/<br>cancelaEnMismaMonedaE<br>xtranjera|192|En caso de enviar la marca<br>de que el pago de la factura<br>se realiza en la misma<br>moneda extranjera, que<br>codigoMoneda es del grupo<br>de monedas con cotización<br>del Banco de la Nación<br>Argentina (verAnexo<br>Monedas BNA<br>), que haya<br>cotización y que la misma<br>no coincida exactamente<br>con el valor enviado en el<br>campo cotizacionMoneda.<br>En cuyo caso se podrá<br>omitir el mismo para que la<br>cotización de la factura sea<br>la obtenida de los registros<br>de ARCA|Rechaza|
|cotizacionMoneda|194|El campo es obligatorio a<br>excepción de los casos para<br>los cuales se envia el campo<br>cancelaEnMismaMonedaExtr<br>anjera y se puede obtener<br>la cotizacion asociada al<br>codigoMoneda si esta es del<br>grupo de monedas del<br>Banco de la Nación<br>Argentina (verAnexo<br>Monedas BNA<br>)|Rechaza|
|cotizacionMoneda|195|No es posible indicar una<br>cotización negativa|Rechaza|



89 de 384 

Autorizar un Ajuste IVA CAE 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoConcepto|121|Deberá ser igual a alguno<br>de los siguientes valores:<br>1 – Productos<br>2 – Servicios<br>3 – Productos y Servicios|Rechaza|
|fechaServicioDesde|122|Opcional. Debe informarse<br>si <codigoConcepto> es<br>igual a 2 ó 3. En otro caso<br>no corresponde.|Rechaza|
|fechaServicioHasta|123|Opcional. Debe informarse<br>si <codigoConcepto> es<br>igual a 2 ó 3. En otro caso<br>no corresponde.|Rechaza|
|fechaVencimientoPago|124|Opcional. Debe informarse<br>si <codigoConcepto> es<br>igual a 2 ó 3. En otro caso<br>no corresponde.|Rechaza|
|fechaVencimientoPago /<br>fechaEmision|125|La fecha de vencimiento de<br>pago debe ser posterior o<br>igual a la fecha de emisión.|Rechaza|
|arrayOtrosTributos|144|No debe informarse|Rechaza|
|arraySubtotalesIVA|127|Debe informarse si algún<br>ítem tiene<br><codigoCondicionIVA> igual<br>a 4, 5 ó 6.|Rechaza|
|codigoTipoDocumento /<br>numeroDocumento|128|Opcionales.<br>Deberán informarse en los<br>siguientes casos:<br>- cuando<br><codigoTipoComprobante<br>> es igual a 2, 3, 52 ó<br>53.<br>-cuando<br><codigoTipoComprobante<br>> es igual a 7 u 8 y el<br>importe total del<br>comprobante<br><importeTotal> es mayor<br>ó igual almonto en pesos<br>resultante según<br>RG4444.|Rechaza|



90 de 384 

Autorizar un Ajuste IVA CAE 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoDocumento|129|Si<br><codigoTipoComprobante><br>es igual a 2, 3, 52 ó<br>53.<codigoTipoDocumento<br>> deberá ser igual a 80<br>(CUIT)|Rechaza|
|numeroDocumento|131|El Receptor no puede ser<br>igual al Emisor|Rechaza|
|codigoTipoDocumento|132|Deberá ser igual a alguno<br>de los valores permitidos.<br>Consultar método<br>_consultarTiposDocumento_|Rechaza|
|fechaServicioDesde /<br>fechaServicioHasta|133|La Fecha de Servicio desde<br>debe ser menor o igual a la<br>Fecha de Servicio Hasta|Rechaza|
|numeroPuntoVenta /<br>codigoTipoComprobante|135|Solicitudes de autorización<br>para un mismo punto de<br>venta y tipo de<br>comprobante deben ser<br>enviadas en forma<br>sincrónica: si el WS recibe<br>una nueva solicitud para un<br>punto de venta y tipo de<br>comprobante dado mientras<br>la anterior está siendo<br>procesada, la nueva<br>solicitud será rechazada|Rechaza|
|fechaHoraGen|146|La fecha/hora de generación<br>solo debe informarse para<br>comprobantes CAEA|Rechaza|
|codigoTipoComprobante<br>/<br>periodoComprobantesAso<br>ciados|159|Si<br><codigoTipoComprobante><br>es igual a 202, 203, 207 ó<br>208 perteneciente a Factura<br>de Crédito Electrónica no<br>corresponde informar un<br>periodo de comprobantes<br>asociados.|Rechaza|



91 de 384 

Autorizar un Ajuste IVA CAE 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados /<br>periodoComprobantesAso<br>ciados|160|Si<br><codigoTipoComprobante><br>es igual a 2, 3, 7, 8, 52 ó<br>53. Falta informar<br>comprobante/s asociado/s<br>puntual del tipo factura,<br>nota de debito o nota de<br>crédito válido/s o informar<br>un período de<br>comprobantes asociados<br>válido|Rechaza|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados /<br>periodoComprobantesAso<br>ciados|161|Si<br><codigoTipoComprobante><br>es igual a 2, 3, 7, 8, 52 ó<br>53.<br>No debe informar un<br>período de comprobantes<br>asociados cuando informa<br>comprobante/s asociado/s<br>puntual del tipo factura,<br>nota de debito o nota de<br>crédito|Rechaza|
|codigoTipoComprobante<br>/<br>periodoComprobantesAso<br>ciados|162|Si<br><codigoTipoComprobante><br>es igual a 1, 2, 51, 201 ó<br>206 correspondientes a<br>Facturas no corresponde<br>informar un periodo de<br>comprobantes asociados.|Rechaza|
|codigo / arrayActividades|165|Si ocurrió un error<br>imprevisto al momento de<br>validar las actividades a<br>quedar asociadas al<br>comprobante. Ver elAnexo<br>de Rubros de Actividades y<br>Remitos|Rechaza|
|codigoTipoComprobante<br>/ codigoTipoDocumento /<br>numeroDocumento|261|Si<br><codigoTipoComprobante><br>NO es 3, 8, 53, 203 o 208<br>(Nota de Crédito),<br><codigoTipoDocumento> es<br>igual a 80 (CUIT) y el<br><numeroDocumento> del<br>receptor/comprador fue<br>inactivado o invalidado.|Rechaza|



92 de 384 

Autorizar un Ajuste IVA CAE 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante<br>/ codigoTipoDocumento /<br>numeroDocumento|297|Si<br><codigoTipoComprobante><br>NO es 3, 8, 53, 203 o 208<br>(Nota de Crédito),<br><codigoTipoDocumento> es<br>igual a 80 (CUIT) y el<br><numeroDocumento> del<br>receptor/comprador fue<br>limitada por haber sido<br>caracterizada como sujeto<br>no confiable en materia de<br>Seguridad Social.|Rechaza|
|codigoTipoDocumento /<br>numeroDocumento|304|Si <codigoTipoDocumento><br>es igual a 80 (CUIT) y el<br><numeroDocumento> del<br>receptor/comprador fue<br>limitada por haber sido<br>marcada como Apocrifa.|Rechaza|
|codigo / arrayActividades|266|Si <codigo> se encuentra<br>mas de una vez en el array<br>de actividades (no admite<br>repetidos). Ver elAnexo de<br>Rubros de Actividades y<br>Remitos|Rechaza|
|codigo / arrayActividades|267|Si <codigo> no se<br>encuentra entre las<br>actividades vigentes para la<br>cuit representada. Ver el<br>Anexo de Rubros de<br>Actividades y Remitos|Rechaza|
|codigo / arrayActividades|268|Si <codigo> se encuentra<br>asociado a un conjunto de<br>actividades de un “rubro” y<br>se encontraron otros<br><codigo> dentro del array<br>que se encuentran<br>asociados a otro conjunto<br>de un “rubro” distinto. Ver<br>elAnexo de Rubros de<br>Actividades y Remitos|Rechaza|



93 de 384 

Autorizar un Ajuste IVA CAE 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante<br>/<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>fechaEmision /<br>arrayComprobantesAsoci<br>ados|270|Si ocurrio un error<br>imprevisto al validar los<br>comprobantes asociados<br>que sean de tipo remito<br>(88, 990, 91, 995, 997,<br>993, 994). Ver elAnexo de<br>Rubros de Actividades y<br>Remitos|Rechaza|
|codigoTipoComprobante<br>/<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>fechaEmision /<br>arrayComprobantesAsoci<br>ados|271|Si el comprobante asociado<br>es del tipo remito (88, 990,<br>91, 995, 997, 993, 994), y<br>no fue encontrado en los<br>registros de ARCA, o bien<br>fue encontrado, pero la<br>información asociada al<br>mismo no es la esperada.<br>Ver elAnexo de Rubros de<br>Actividades y Remitos|Rechaza|
|codigoTipoComprobante<br>/<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>fechaEmision /<br>arrayComprobantesAsoci<br>ados|272|Si el comprobante asociado<br>es del tipo remito (88, 990,<br>91, 995, 997, 993, 994), y<br>fue encontrado en los<br>registros de ARCA, pero el<br>mismo se encuentra en un<br>estado inválido. Dichos<br>estados varian según el tipo<br>de remito del que se trate.<br>Ver elAnexo de Rubros de<br>Actividades y Remitos|Rechaza|
|numeroDocumento /<br>arrayComprobantesAsoci<br>ados|273|Si el comprobante asociado<br>es del tipo remito (91, 995,<br>997, 993, 994), y fue<br>encontrado en los registros<br>de ARCA, pero la cuit del<br>receptor de dicho remito no<br>coincide con la cuit del<br>receptor del comprobante.<br>Ver elAnexo de Rubros de<br>Actividades y Remitos|Rechaza|



94 de 384 

Autorizar un Ajuste IVA CAE 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados<br>codigo / arrayActividades|275|Si el conjunto de códigos<br>indicados en el Array de<br>Actividades identifican el<br>comprobante como<br>perteneciente al rubro<br>“Compra y Venta de Carne”<br>y el tipo de comprobante<br>asociado es remito, pero el<br>mismo no es carnico (88,<br>990, 91, 997, 993, 994), se<br>rechazara el comprobante.<br>Ver elAnexo de Rubros de<br>Actividades y Remitos|Rechaza|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados<br>codigo / arrayActividades|276|Si el conjunto de códigos<br>indicados en el Array de<br>Actividades identifican el<br>comprobante como<br>perteneciente al rubro<br>“Tabaco Acondicionado” o<br>“Tabaco en Hebras” y el tipo<br>de comprobante asociado es<br>remito, pero el mismo no es<br>Tabaco Acondicionado o<br>Tabaco en Hebras (91, 997,<br>993, 994, 995), se<br>rechazara el comprobante.<br>Ver elAnexo de Rubros de<br>Actividades y Remitos|Rechaza|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados<br>codigo / arrayActividades|277|Si el conjunto de códigos<br>indicados en el Array de<br>Actividades identifican el<br>comprobante como<br>perteneciente al rubro<br>“Tabaco Acondicionado” y el<br>tipo de comprobante<br>asociado es remito, pero el<br>mismo no es Tabaco<br>Acondicionado (990, 91,<br>997, 993, 994, 995), se<br>rechazara el comprobante.<br>Ver elAnexo de Rubros de<br>Actividades y Remitos|Rechaza|



95 de 384 

Autorizar un Ajuste IVA CAE 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados<br>codigo / arrayActividades|278|Si el conjunto de códigos<br>indicados en el Array de<br>Actividades identifican el<br>comprobante como<br>perteneciente al rubro<br>“Tabaco en Hebras” y el tipo<br>de comprobante asociado es<br>remito, pero el mismo no es<br>Tabaco en Hebras (88, 91,<br>997, 993, 994, 995), se<br>rechazara el comprobante.<br>Ver elAnexo de Rubros de<br>Actividades y Remitos|Rechaza|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados<br>codigo / arrayActividades|280|Si el conjunto de códigos<br>indicados en el Array de<br>Actividades identifican el<br>comprobante como<br>perteneciente al rubro<br>“Harina” y el tipo de<br>comprobante asociado es<br>remito, pero el mismo no es<br>Harina (88, 91, 997, 995),<br>se rechazara el<br>comprobante. Ver elAnexo<br>de Rubros de Actividades y<br>Remitos|Rechaza|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados<br>codigo / arrayActividades|281|Si el conjunto de códigos<br>indicados en el Array de<br>Actividades identifican el<br>comprobante como<br>perteneciente al rubro<br>“Harina” y no se especifico<br>ningún Remito del tipo<br>Harina (993 y 994), se<br>rechazara el comprobante.<br>Ver elAnexo de Rubros de<br>Actividades y Remitos|Rechaza/<br>Observa según<br>fechas en la RG<br>5264/2022|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados<br>codigo / arrayActividades|282|Si el conjunto de códigos<br>indicados en el Array de<br>Actividades identifican el<br>comprobante como<br>perteneciente al rubro<br>“Compra y Venta de Carne”<br>y no se especifico ningún<br>Remito del tipo Carnico<br>(995), se rechazara el<br>comprobante. Ver elAnexo<br>de Rubros de Actividades y<br>Remitos|Rechaza/<br>Observa según<br>fechas en RG<br>5259/2022|



96 de 384 

Autorizar un Ajuste IVA CAE 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoConcepto /<br>arrayComprobantesAsoci<br>ados|283|Los códigos de concepto<br>permitidos para asociar<br>Remitos Cárnicos (995) al<br>Comprobante son 1 –<br>Productos y 3 – Productos y<br>Servicios|Rechaza|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados<br>arrayActividades|284|Si no se especifican<br>actividades, y el Remito a<br>Asociar es un Remito<br>Sectorial (88, 990, 993,<br>994, 995, 997), se<br>rechazara el comprobante.<br>Ver elAnexo de Rubros de<br>Actividades y Remitos|Rechaza|
|codigoTipoComprobante<br>/<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>fechaEmision /<br>arrayComprobantesAsoci<br>ados|285|Si el comprobante asociado<br>es del tipo remito (88, 990,<br>91, 995, 997, 993, 994), y<br>fue encontrado en los<br>registros de ARCA, pero se<br>encuentra marcado como de<br>exportación, mientras que<br>el presente servicio solo<br>acepta Remitos para el<br>Mercado. Ver elAnexo de<br>Rubros de Actividades y<br>Remitos|Rechaza|
|codigoTipoComprobante<br>/<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>arrayComprobantesAsoci<br>ados|286|Si el comprobante asociado<br>es del tipo remito (88, 990,<br>91, 995, 997, 993, 994), y<br>ya fue declarado una vez en<br>el array de comprobantes<br>asociados. Ver elAnexo de<br>Rubros de Actividades y<br>Remitos|Rechaza|
|condicionIVAReceptor/<br>fechaEmision|290|Si no se informa la<br>condición de IVA del<br>Receptor (obligatoria) o<br>bien se informa un valor no<br>contemplado por el servicio.<br>Ver método<br>consultarCondicionesIVARec<br>eptor|Rechaza|



97 de 384 

Autorizar un Ajuste IVA CAE 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|condicionIVAReceptor/<br>codigoTipoComprobante/<br>fechaEmision|291|Si se informa una<br>combinación invalida de<br>Condición de IVA del<br>Receptor y Tipo de<br>Comprobante. Ver método<br>consultarCondicionesIVARec<br>eptor|Rechaza|



98 de 384 

Autorizar un Ajuste IVA CAE 

###### **Validaciones NO Excluyentes** 

|**Campo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoDocumento /<br>numeroDocumento|109|Si <codigoTipoDocumento> es<br>igual a 80, 86 o 87,<br><numeroDocumento> debe ser<br>válido y activo, excepto para<br><codigoTipoComprobante> 6, 7 u<br>8, <codigoTipoDocumento> 80 y<br><numeroDocumento> igual a<br>23000000000.|Observa|
|numeroDocumento|130|Si <codigoTipoComprobante> es<br>igual a 2, 3, 52 ó 53 la CUIT del<br>receptor debe encontrarse activa<br>en IVA o en monotributo.|Observa|
|numeroDocumento|134|Si <codigoTipoComprobante> es<br>igual a 2, 3, 52 ó 53 y<br><codigoTipoDocumento> es igual<br>a 80 (CUIT), dicha CUIT deberá<br>encontrarse activa en el Sistema<br>Registral|Observa|
|codigoTipoDocumento /<br>numeroDocumento|164|Si <codigoTipoComprobante> es<br>igual a 1, 2, 3, 51, 52 ó 53 la CUIT<br>del receptor es activa en<br>monotributo|Observa|
|cuitRepresentada|187|Si <cuitRepresentada> tiene<br>pendiente de presentación el<br>formulario de habilitación de<br>comprobantes o su fecha de<br>presentación es anterior a tu alta<br>en IVA|Observa|
|numeroDocumento|189|Si <numeroDocumento> es<br>inexistente en el padron del<br>Organismo|Observa|
|codigoTipoComprobante/<br>arrayComprobantesAsoci<br>ados/importeTotal|195|Siendo <codigoTipoComprobante><br>una Nota de Crédito (3, 8, 53, 203<br>y 208), si la sumatoria de los<br>importes totales de los elementos<br>del array<br><arrayComprobantesAsociados><br>(sin incluir Remitos) supera el<br><importeTotal> de la Nota de<br>Crédito|Observa|



99 de 384 

Autorizar un Ajuste IVA CAE 

|**Campo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante/<br>codigoTipoDocumento/<br>numeroDocumento|261|Si <codigoTipoComprobante> es<br>3, 8, 53, 203 o 208 (Nota de<br>Crédito), <codigoTipoDocumento><br>es igual a 80 (CUIT) y el<br><numeroDocumento> del<br>receptor/comprador fue inactivado<br>o invalidado.|Observa|
|codigoTipoComprobante/<br>codigoTipoDocumento/<br>numeroDocumento|297|Si <codigoTipoComprobante> es<br>3, 8, 53, 203 o 208 (Nota de<br>Crédito), <codigoTipoDocumento><br>es igual a 80 (CUIT) y el<br><numeroDocumento> del<br>receptor/comprador fue limitada<br>por haber sido caracterizada como<br>sujeto no confiable en materia de<br>Seguridad Social.|Observa|
|numeroDocumento|312|Si el <numeroDocumento> del<br>receptor/comprador se encuentra<br>marcada como fallecido y no está<br>marcado como sucesión indivisa.|Observa|



100 de 384 

Autorizar un Ajuste IVA CAE 

###### **<comprobanteAsociado>…</comprobanteAsociado>** 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante|200|Deberá ser igual a  88 o 990 si el tipo<br>de comprobante cuya autorización se<br>solicita es igual a 1, 6 o 51<br>Deberá ser igual a 1, 2, 3, 88 o 990 si el<br>tipo de comprobante cuya<br>autorización se solicita es igual a 2 o 3.<br>Deberá ser igual a 6, 7, 8, 88 o 990 si el<br>tipo de comprobante cuya<br>autorización se solicita es igual a 7 u 8.<br>Deberá ser igual a 51, 52, 53, 88 o 990<br>si el tipo de comprobante cuya<br>autorización se solicita es igual a 52 o<br>53.|Rechaza|
|numeroPuntoVenta|202|El tipo de punto de venta, en caso de<br>ser electrónico, deberá ser alguno de<br>los siguientes: RECE para aplicativo y<br>web services, Factura en Línea -<br>Responsable Inscripto, Factura en<br>Línea - Método Alternativo al RECE<br>(límite de 100), Codificación de<br>Productos - Web services, Codificación<br>de Productos - Factura en Línea, CAEA<br>- Fact. Elect. (RECE) - RI IVA o CAEA -<br>Codificación de Productos.|Rechaza|
|codigoTipoComprobante|203|Deberá ser igual a 1, 2, 3, 6, 7, 8, 51,<br>52, 53, 88 o 990.|Rechaza|
|codigoTipoComprobante<br>/ cuit|204|El campo cuit es opcional y solo puede<br>completarse si el tipo de comprobante<br>es 88 o 990 (solo es necesario si el<br>remito fue emitido por un tercero)|Rechaza|
|codigoTipoComprobante<br>/ numeroPuntoVenta /<br>numeroComprobante /|205|El remito asociado deberá obrar en las<br>bases del organismo.|Rechaza|



101 de 384 

Autorizar un Ajuste IVA CAE 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|cuit||||
|codigoTipoComprobante<br>/ numeroPuntoVenta /<br>numeroComprobante /<br>cuit|206|Si remito asociado corresponde a<br>tabaco de terceros, deberá estar en<br>estado Confirmado|Rechaza|
|codigoTipoComprobante<br>/ numeroPuntoVenta /<br>numeroComprobante /<br>cuit|207|El receptor del remito asociado deberá<br>conicidir con el receptor del<br>comprobante|Rechaza|
|fechaEmision|220|La fecha de emisión del comprobante<br>asociado informada no coincide con la<br>existente en nuestros registros|Rechaza|
|fechaEmision|221|La fecha de emisión de este<br>comprobante no puede ser anterior a<br>la factura asociada|Rechaza|
|codigoTipoComprobante<br>/ numeroPuntoVenta /<br>numeroComprobante /<br>cuit|222|El comprobante asociado no posee<br>cuit del receptor|Rechaza|
|codigoTipoComprobante<br>/ numeroPuntoVenta /<br>numeroComprobante /<br>cuit|223|El comprobante asociado posee otro<br>cuit de receptor|Rechaza|
|fechaEmision|224|Si el punto de venta del comprobante<br>asociado NO es del tipo electrónico<br>debe informar la fecha de emisión|Rechaza|
|fechaEmision|225|Si el punto de venta del comprobante<br>asociado NO es del tipo electrónico la<br>fecha de emisión  no puede ser<br>posterior a la fecha de la autorización|Rechaza|
|numeroDocumento/<br>codigoTipoDocumento/<br>condicionIVAReceptor|342|Si <numeroDocumento> es la<br>CUIT para Sujeto No Categorizado<br>(23000000000) y el<br><codigoTipoDocumento> es<br>distinto de B (6, 7 u 8) o si la<br><condicionIVAReceptor> no se<br>corresponde con Sujeto No<br>Categorizado|Rechaza|



102 de 384 

Autorizar un Ajuste IVA CAE 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||Si <codigoTipoDocumento> es<br>igual a 80 (CUIT), se debe validar<br>que el número ingresado esté<br>registrado en el padrón del<br>Organismo y se encuentre en<br>estado activo para dicho tipo de<br>documento.<br>Esta validación aplica para<br>comprobantes:||
|codigoTipoDocumento/<br>numeroDocumento/<br>codigoTipoComprobante|353|-<br>Comprobantes Clase A<br>-<br>Comprobantes Clase B.<br>Donde<br><numeroDocumento> es<br>distinto de la CUIT de<br>Sujeto No Categorizado y<br>no sea una CUIT Pais, y el<br><importeTotal> del<br>comprobante (pesificado al<br>tipo de cambio informado<br>en caso de moneda<br>extranjera) sea igual o<br>mayor a $10.000.000.|Rechaza|



103 de 384 

Autorizar un Ajuste IVA CAE 

###### **Validaciones NO Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|



###### **<periodoComprobantesAsociados>…</** **<u>periodoComprobantesAsociados></u>** 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|fechaDesde /<br>fechaHasta|2200|La fechaHasta debe ser posterior o<br>igual fechaDesde|Rechaza|
|fechaHasta /<br>fechaEmision|2201|La fechaHasta del<br>periodoComprobantesAsociados<br>debe ser anterior o igual a la fecha<br>de emisión del comprobante por el<br>cual se está solicitando la<br>autorización|Rechaza|



###### **Validaciones NO Excluyentes** 

|**Campo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|fechaDesde /<br>fechaHasta|2202|Si el comprobante a autorizar<br>incluye percepciones, el rango de<br>fecha informado debe<br>corresponder al mismo Mes/Año|Observa|



###### **<subtotalIVA>...</subtotalIVA>** 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigo|400|Valores permitidos: 4, 5, 6|Rechaza|



104 de 384 

Autorizar un Ajuste IVA CAE 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigo|402|No se deberá repetir (no pueden<br>incluírse dos subtotales IVA con el<br>mismo código)|Rechaza|
|codigo|403|Si existen uno o más ítems con una<br>determinada alícuota IVA, deberá<br>existir el correspondiente subtotal IVA<br>para dicha alícuota. No se sebe incluír<br>un subtotal IVA si dicha alícuota no<br>está presente en al menos un ítem.|Rechaza|
|importe|404|Deberá coincidir con la sumatoria de<br>todos los <importeItem> de <item><br>donde la alícuota de IVA coincida con la<br>indicada, es decir, donde<br><codigoCondicionIVA> de <item> =<br><codigo> de <subtotalIVA>.|Rechaza|



105 de 384 

Autorizar un Ajuste IVA CAE 

###### **<item>...</item>** 

###### **Validaciones Excluyentes** 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|unidadesMtx|522|Deberá informarse 1 (uno).|Rechaza|
|codigoMtx|523|Deberá informarse el código<br>7790001001139|Rechaza|
|codigo|505|Opcional. Longitud máxima 50 posiciones.|Rechaza|
|descripcion|506|Cantidad máxima de caracteres permitidos<br>es 4000. Importante: no es necesario (ni<br>recomendable) completar con espacios.|Rechaza|
|cantidad|524|No debe informarse|Rechaza|
|codigoUnidad<br>Medida|525|Deberá informarse el código 7 - unidades|Rechaza|
|precioUnitario|526|No debe informarse|Rechaza|
|importeBonific<br>acion|527|No debe informarse|Rechaza|
|codigoCondicio<br>nIVA|528|Deberá coincidir con alguno de los<br>siguientes valores permitidos: 4, 5 o 6|Rechaza|
|importeIVA|514|Obligatorio si <codigoTipoComprobante> es<br>igual a 2, 3, 52 ó 53.<br>No corresponde para<br><codigoTipoComprobante> igual a 7 u 8.|Rechaza|
|importeIVA|529|Para <codigoTipoComprobante> igual a 2,<br>3, 52 ó 53 deberá ser igual a<br><importeItem>|Rechaza|
|importeIVA|530|Si <codigoTipoComprobante> es igual a 2,<br>3, 52 ó 53 deberá ser mayor a 0 (cero)|Rechaza|
|importeItem|531|Deberá ser mayor a 0 (cero)|Rechaza|



106 de 384 

Autorizar un Ajuste IVA CAE 

###### **<datoAdicional>...</datoAdicional>** 

Los datos adicionales sólo deberán ser incluídos si el emisor pertenece al conjunto de emisores habilitado para usar datos adicionales (“Adicionales por R.G.”). En ese caso podrá incluír el o los datos adicionales que correspondan, especificando el tipo de dato adicional de acuerdo a la situación del emisor. El listado de tipos de datos adicionales se puede consultar con el método consultarTiposDatosAdicionales. 

Por ejemplo, si el emisor está incluído en el Régimen de Promoción Industrial, deberá incluír un dato adicional tipo 2. 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|t|320|Valores permitidos: consultar método<br>_consultarTiposDatosAdicionales_|Rechaza|
|t / c1…c6|321|Si t es igual a 2 (“Dato Adicional para<br>Empresas Promovidas”), en c1 se<br>deberá indicar el id de proyecto (el<br>mismo deberá corresponder a la cuit<br>emisora del comprobante) o cero (0) en<br>caso de que la actividad facturada no<br>esté alcanzada por el Régimen de<br>Promoción Industrial.<br>Los campos c2 a c6 no deberán<br>informarse (reservados para uso futuro)|Rechaza|
|t / c1…c6|323|Si t es igual a:<br>11(“Dato Adicional para Operaciones<br>Económicas Relacionadas con Bienes<br>Inmuebles”)<br>12(“Dato Adicional para Locacion<br>temporaria de Inmuebles con fines<br>Turisticos”)<br>13(“Dato Adicional para Representantes<br>de Modelos”)<br>14 (“Dato Adicional para Agencias de<br>Publicidad”)<br>15 (“Dato Adicional para Personas<br>Físicas que desarrollen actividad de<br>Modelaje”)|Rechaza|



107 de 384 

Autorizar un Ajuste IVA CAE 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||En c1 se deberá indicar cero (0) en<br>caso de que la actividad facturada no<br>esté alcanzada por el Régimen o 1<br>(uno) en caso de que la actividad<br>facturada esté alcanzada por el<br>Régimen.<br>Los campos c2 a c6 no deberán<br>informarse (reservados para uso futuro)||
|||Si t es igual a 10 (“Dato Adicional para<br>Educación Pública de Gestión Privada”)<br>En c1 se deberá indicar cero (0) en<br>caso de que la actividad facturada no<br>esté alcanzada por el Régimen o 1<br>(uno) en caso de que la actividad<br>facturada esté alcanzada por el<br>Régimen.||
|t / c1…c6|324|Si se se informa c1 igual a 1(uno) debe<br>informar:<br>c2 = Tipo de Documento (corresponde<br>a 10.11 según R.G.).<br>c3 = Numero de Documento<br>(corresponde 10.12 según R.G.).<br>Los campos c4 a c6 no deberán<br>informarse (reservados para uso futuro)|Rechaza|
|||Si t es igual a 10 (“Dato Adicional para<br>Educación Pública de Gestión Privada”)<br>y c1 igual a 1(uno).||
|t / c1…c6|325|En c2 debe informar alguno de los<br>valores permitidos: consultar método<br>consultarTiposDocumento. Si se indica<br>c2 con 80, 86 ú 87 (CUIT, CUIL y CDI<br>respectivamente) el número informado<br>en c3 deberá obrar en las bases del<br>organismo.|Rechaza|
|t / c1…c6|322|No se puede incluír más de un dato<br>adicional (sólo se permite un id por<br>comprobante)|Rechaza|



108 de 384 

Autorizar un Ajuste IVA CAE 

###### **<comprador>...</comprador>** 

El grupo de compradores sólo deberán ser incluídos para respaldar las operaciones de venta de bienes muebles registrables a un conjunto de adquirentes. 

###### **Validaciones Excluyentes** 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|arrayCompradores|420|Si se informar el grupo de<br>compradores debe tener mas de<br>un comprador|Rechaza|
|codigoTipoDocumento/<br>numeroDocumento|421|Si se infroma el grupo de<br>compradores, el tipo y número de<br>documento del Receptor es<br>obligatorio. Cuando se informan<br>compradores múltiples, el que se<br>indique con mayor porcentaje<br>deberá figurar como receptor del<br>comprobante. En caso de no<br>haber un único comprador con<br>porcentaje mayor, debe informar<br>uno de ellos.|Rechaza|
|codigoTipoDocumento|422|El tipo de documento de los<br>compradores debe ser CUIT, CUIL<br>o CDI|Rechaza|
|codigoTipoDocumento/<br>numeroDocumento|423|Número de documento informado<br>repetido. Sólo Se debe informar<br>una vez al comprador|Rechaza|
|porcentaje|424|El Porcentaje de Titularidad del<br>Comprador debe ser mayor a 0<br>(cero)|Rechaza|
|porcentaje|425|El Porcentaje de Titularidad del<br>Comprador debe ser menor a 100<br>(cien)|Rechaza|
|porcentaje|426|El Emisor del comprobante no puede<br>ser comprador|Rechaza|
|porcentaje|427|La suma de los porcentajes<br>indicados en la lista de<br>compradores debe ser igual a<br>100|Rechaza|
|codigoTipoDocumento/<br>numeroDocumento|428|El receptor del comprobante debe<br>incluírse con el mismo tipo y<br>número de documento en el<br>grupo de compradores|Rechaza|
|codigoTipoDocumento/|429|El receptor del comprobante (tipo|Rechaza|



109 de 384 

Autorizar un Ajuste IVA CAE 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|numeroDocumento/<br>porcentaje||y número de documento) debe<br>coincidir con el comprador que<br>tenga el mayor porcentaje en la<br>lista de compradores. En caso de<br>no haber un único comprador con<br>porcentaje mayor, deberá<br>coincidir con uno de ellos||
|codigoTipoDocumento/<br>numeroDocumento|430|Las CUIT/CUIL/CDI de los<br>compradores deberán<br>encontrarse activas en el Sistema<br>Registral|Rechaza|
|codigoTipoComprobante<br>/numeroDocumento|431|Si <codigoTipoComprobante> es<br>igual a 1, 2, 3, 51, 52 ó 53 las<br>CUITs de los compradores deben<br>encontrarse activa en IVAo en<br>monotributo.|Rechaza|
|arrayCompradores<br>/codigoConcepto|432|Sólo se puede informar el<br>arrayCompradores para<br>codigoConcepto igual a 1<br>(Productos)|Rechaza|



110 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0117-00.png)


#### **Solicitar CAEA (solicitarCAEA)** 

Esta operación permite solicitar un CAEA. El cliente envía el requerimiento, el cual es atendido por el WS, superadas las validaciones se otorgará un CAEA y su respectivo período de vigencia (fecha de validez desde y fecha de validez hasta). 

Podrá ser solicitado dentro de los 5 (cinco) días corridos anteriores al comienzo de cada quincena y hasta el final de la misma. Habrá dos quincenas, la primera abarca desde el primero hasta el quince de cada mes y la segunda desde el dieciséis hasta el último día del mes. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0117-06.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0117-07.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/"> 

<soapenv:Header/> <soapenv:Body> <ser:solicitarCAEARequest> <authRequest> <token>string</token> 

<sign>string</sign> 

111 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

<cuitRepresentada>long</cuitRepresentada> </authRequest> <solicitudCAEA> <periodo>int</periodo> <orden>short</orden> </solicitudCAEA> </ser:solicitarCAEARequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

###### **<authRequest>** es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente<br>representado|S|long|11|



###### **<solicitudCAEA>** es del tipo **SolicitudCAEAType** 

Se debe indicar el período y orden para la cual se solicita el CAEA. 

###### **<solicitudCAEA>** 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|periodo|Indica año y el mes al que<br>corresponde el CAEA.<br>Formato AAAAMM|S|int|6|
|orden|Especifica el orden de<br>secuencia en el trascurso del<br>tiempo.|S|short|1|



112 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
||Valores permitidos:||||
||1: primer quincena||||
||2: segunda quincena||||



113 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0120-03.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0120-04.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:solicitarCAEAResponse>
         <CAEAResponse>
            <fechaProceso>date</fechaProceso>
            <CAEA>long</CAEA>
            <periodo>int</periodo>
            <orden>short</orden>
            <fechaDesde>date</fechaDesde>
            <fechaHasta>date</fechaHasta>
            <fechaTopeInforme>date</fechaTopeInforme>
            <arrayObservaciones>
```

114 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

```
               <codigoDescripcion>
                  <codigo>short</codigo>
                  <descripcion>string</descripcion>
               </codigoDescripcion>
            </arrayObservaciones>
         </CAEAResponse>
         <arrayErrores>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayErrores>
         <evento>
           <codigo>short</codigo>
           <descripcion>string</descripcion>
         </evento>
      </ser:solicitarCAEAResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

###### Donde: 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|CAEAResponse|Datos del CAEA<br>otorgado, en caso de<br>corresponder.|N|CAEAResponseType|
|arrayErrores|Si la solicitud fue<br>rechazada, especifica<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigosDescripcionesType|
|evento|Contiene, de existir, un<br>anuncio informativo del<br>sistema.|N|CodigoDescripcionType|



**<CAEAResponse>** es del tipo **CAEAResponseType** 

115 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

Si la solicitud fue aprobada se informará el CAEA otorgado y la vigencia. 

**<CAEA** Response> 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|fechaProceso|Fecha en que se otorgó el<br>CAEA.|S|date|--|
|CAEA|CAEA otorgado|S|long|14|
|periodo|Indica año y el mes al que<br>corresponde el CAEA.<br>Formato AAAAMM|S|int|6|
||Especifica el orden de<br>secuencia en el trascurso del<br>tiempo.||||
|orden|Valores permitidos:<br>1: primer quincena<br>2: segunda quincena|S|short|1|
|fechaDesde|Fecha de inicio de la vigencia<br>del CAEA|S|date|--|
|fechaHasta|Fecha de fin de la vigencia<br>del CAEA|S|date|--|
|fechaTopeInforme|Fecha tope para informar los<br>comprobantes donde se<br>utilizó el CAEA|S|date|--|
|arrayObservaciones|Indica los motivos por los<br>cuales el comprobante  fue<br>aceptado con observaciones,<br>en caso de corresponder.|N|ArrayCodigosDe<br>scripcionesType|--|



##### **Ejemplo para “Solicitar CAEA”** 

```
 <soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:solicitarCAEARequest>
         <authRequest>
            <token>un string</token>
            <sign>un string</sign>
```

116 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

```
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
         <solicitudCAEA>
            <periodo>201011</periodo>
            <orden>1</orden>
         </solicitudCAEA>
      </ser:solicitarCAEARequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:solicitarCAEAResponse>
         <CAEAResponse>
            <fechaProceso>2010-10-28</fechaProceso>
            <CAEA>12345678901235</CAEA>
            <periodo>201011</periodo>
            <orden>1</orden>
            <fechaDesde>2010-11-01</fechaDesde>
            <fechaHasta>2010-11-15</fechaHasta>
            <fechaTopeInforme>2010-12-15</fechaTopeInforme>
         </CAEAResponse>
      </ser:solicitarCAEAResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

##### **Validaciones del Negocio** 

**<authRequest>...</authRequest>** 

117 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo**|**Código**<br>**de Error**|**Validación**|**No es superada**|
|---|---|---|---|
|cuitRepresentada|10005|La cuit emisora ha sido incluída en<br>la consulta de facturas apócrifas|Rechaza|
|cuitRepresentada|10020|Deberá encontrarse empadronado y<br>activo en el Régimen para solicitar<br>CAEA. Se informa que esta<br>validación quedará fuera de vigencia<br>a partir del 01/06/2026|Rechaza|
|cuitRepresentada|10021|Deberá encontrarse empadronado y<br>activo en Codificación de Productos<br>– opción Facturas con Detalle|Rechaza|
|cuitRepresentada|10022|Deberá estar registrado como<br>Autoimpresor. Se informa que esta<br>validación quedará fuera de vigencia<br>a partir del 01/06/2026|Rechaza|
|cuitRepresentada|10024|Deberá poseer al menos un punto<br>de venta activo correspondiente al<br>régimen CAEA - Codificación de<br>Productos - opción Facturas con<br>Detalle|Rechaza|
|cuitRepresentada|10025|Deberá estar adherida al Domicilio<br>Fiscal Electrónico|Observa|
|cuitRepresentada|10026|El contribuyente registra<br>incumplimientos en la rendición del<br>régimen CAEA. La CUIT adeuda la<br>presentación de 2 quincenas<br>consecutivas o 4 alternadas.<br>Retornará el listado de las<br>rendiciones pendientes con el<br>siguiente formato "periodo ;<br>orden ; punto de venta".|Observa|
|cuitRepresentada|10027|Se recuerda que según la RG<br>5782/2025 el régimen de CAEA se<br>aplica exclusivamente a situaciones<br>de contingencia, motivo por el cual<br>solo se permitirá su uso en<br>domicilios que cuenten con al<br>menos un punto de venta activo<br>bajo la modalidad CAE o<br>Controlador Fiscal como modalidad<br>principal|Rechaza|
|cuitRepresentada|10028|Existen Puntos de Venta CAEA que<br>no comparten domicilio con algún<br>Punto de Venta CAE o Controlador<br>Fiscal que actúe como modalidad<br>principal. Retornará el listado de los<br>Puntos de Venta afectados.|Observa|



118 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

###### **<solicitudCAEA>...</solicitudCAEA>** 

|**Campo /**<br>**concepto**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|periodo|600|Debe tener el formato AAAAMM,<br>donde AAAA indica el año y MM el<br>mes en números.|Rechaza|
|orden|601|Debe ser igual a 1 ó 2.|Rechaza|
|fecha en que se<br>envía la<br>solicitud|602|Fecha de envío podrá ser hasta 5<br>(cinco) días corridos anteriores del<br>inicio cada quincena y hasta el final<br>de la misma.|Rechaza|
|periodo / orden|604|No debe existir un CAEA otorgado<br>para la CUIT solicitante con igual<br>periodo y orden.|Rechaza|



119 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0126-00.png)


#### **Informar un Comprobante CAEA (informarComprobanteCAEA)** 

Este método permite informar para cada CAEA otorgado, la totalidad de los comprobantes emitidos y asociados a cada CAEA. Por cada comprobante se enviará una solicitud, la cual será procesada por el WS pudiendo producirse alguna de las siguientes situaciones: 

- Supere todas las validaciones, la solicitud es aprobada. 

- No supere alguna de las validaciones excluyentes, la solicitud será rechazada. 

- No supere alguna de las validaciones no excluyentes, la solicitud es aprobada con observaciones. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0126-08.png)


ss 

120 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0127-01.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:informarComprobanteCAEARequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
         <comprobanteCAEARequest>
            <codigoTipoComprobante>short</codigoTipoComprobante>
```

121 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

```
            <numeroPuntoVenta>NumeroPuntoVentaSimpleType</numeroPuntoVenta>
            <numeroComprobante>NumeroComprobanteSimpleType
                         </numeroComprobante>
            <fechaEmision>date</fechaEmision>
            <codigoTipoAutorizacion>CodigoTipoAutorizacionSimpleType
</codigoTipoAutorizacion>
            <codigoAutorizacion>long</codigoAutorizacion>
            <fechaVencimiento>date</fechaVencimiento>
            <codigoTipoDocumento>short</codigoTipoDocumento>
            <numeroDocumento>long</numeroDocumento>
<condicionIVAReceptor>short</condicionIVAReceptor>
            <importeGravado>ImporteTotalSimpleType</importeGravado>
            <importeNoGravado>ImporteTotalSimpleType</importeNoGravado>
            <importeExento>ImporteTotalSimpleType</importeExento>
            <importeSubtotal>ImporteTotalSimpleType</importeSubtotal>
            <importeOtrosTributos>ImporteTotalSimpleType
</importeOtrosTributos>
            <importeTotal>ImporteTotalSimpleType</importeTotal>
            <codigoMoneda>string</codigoMoneda>
            <cotizacionMoneda>decimal</cotizacionMoneda>
<cancelaEnMismaMonedaExtranjera>SiNoSimpleType
</cancelaEnMismaMonedaExtranjera>
            <observaciones>string</observaciones>
            <codigoConcepto>short</codigoConcepto>
            <fechaServicioDesde>date</fechaServicioDesde>
            <fechaServicioHasta>date</fechaServicioHasta>
            <fechaVencimientoPago>date</fechaVencimientoPago>
            <fechaHoraGen>dateTime</fechaHoraGen>
            <arrayComprobantesAsociados>
               <comprobanteAsociado>
                  <codigoTipoComprobante>short</codigoTipoComprobante>
                  <numeroPuntoVenta>NumeroPuntoVentaSimpleType
</numeroPuntoVenta>
```

122 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

```
                  <numeroComprobante>NumeroComprobanteSimpleType
                                     </numeroComprobante>
                  <cuit>long</cuit>
                  <fechaEmision>date</fechaEmision>
               </comprobanteAsociado>
            </arrayComprobantesAsociados>
            <periodoComprobantesAsociados>
               <fechaDesde>date</fechaDesde>
               <fechaHasta>date</fechaHasta>
            </periodoComprobantesAsociados>
            <arrayOtrosTributos>
               <otroTributo>
                  <codigo>short</codigo>
                  <descripcion>string</descripcion>
                  <baseImponible>ImporteTotalSimpleType</baseImponible>
                  <importe>ImporteTotalSimpleType</importe>
               </otroTributo>
            </arrayOtrosTributos>
            <arrayItems>
               <item>
<unidadesMtx>int</unidadesMtx>
                  <codigoMtx>string</codigoMtx>
                  <codigo>string</codigo>
                  <descripcion>string</descripcion>
                  <cantidad>DecimalSimpleType</cantidad>
                  <codigoUnidadMedida>short</codigoUnidadMedida>
                  <precioUnitario>DecimalSimpleType</precioUnitario>
                  <importeBonificacion>DecimalSimpleType
</importeBonificacion>
                  <codigoCondicionIVA>short</codigoCondicionIVA>
                  <importeIVA>ImporteSubtotalSimpleType</importeIVA>
                  <importeItem>ImporteSubtotalSimpleType</importeItem>
```

123 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

```
               </item>
            </arrayItems>
            <arraySubtotalesIVA>
               <subtotalIVA>
                  <codigo>short</codigo>
                  <importe>ImporteTotalSimpleType</importe>
               </subtotalIVA>
            </arraySubtotalesIVA>
            <arrayDatosAdicionales>
               <datoAdicional>
                  <t>short</t>
                  <c1>string</c1>
                  <c2>string</c2>
                  <c3>string</c3>
                  <c4>string</c4>
                  <c5>string</c5>
                  <c6>string</c6>
               </datoAdicional>
            </arrayDatosAdicionales>
            <arrayActividades>
               <actividad>
                  <codigo>long</codigo>
               </actividad>
            </arrayActividades>
         </comprobanteCAEARequest>
      </ser:informarComprobanteCAEARequest>
   </soapenv:Body>
</soapenv:Envelope>
```

124 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

###### Donde: 

###### **<authRequest>** es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente<br>representado|S|long|11|



125 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

**<comprobanteCAEARequest>** contiene los datos del comprobante. Es del tipo **<u>C  omprobanteType. IMPORTANTE: para mas detalles sobre éste y otros tipos de</u> datos consultar la Sección 3: “Definición de Tipos de Datos”** 

##### **Mensaje de Respuesta** 

###### **Esquema:** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0132-04.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0132-05.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
   <soapenv:Body>
      <ser:informarComprobanteCAEAResponse>
         <resultado>ResultadoSimpleType</resultado>
         <fechaProceso>date</fechaProceso>
         <comprobanteCAEAResponse>
            <CAEA>long</CAEA>
```

```
            <codigoTipoComprobante>short</codigoTipoComprobante>
```

```
            <numeroPuntoVenta>NumeroPuntoVentaSimpleType</numeroPuntoVenta>
```

126 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

```
            <numeroComprobante>NumeroComprobanteSimpleType
</numeroComprobante>
         </comprobanteCAEAResponse>
         <arrayObservaciones>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayObservaciones>
         <arrayErrores>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayErrores>
         <evento>
            <codigo>short</codigo>
            <descripcion>string</descripcion>
         </evento>
      </ser:informarComprobanteCAEAResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

127 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

###### Donde: 

**<informarComprobanteCAEAResponse>** contiene el resultado del proceso informar un comprobante CAEA. 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|1|
|fechaProceso|Especifica la fecha de<br>proceso de la solicitud|S|date|--|
|comprobanteCAEAR<br>esponse|Existe si el resultado<br>es Aprobado.<br>Contiene los datos que<br>identifican al<br>comprobante y los<br>referentes a la<br>autorización.|N|ComprobanteCAEAResp<br>onseType|--|
|arrayObservaciones|Indica los motivos por<br>los cuales el<br>comprobante  fue<br>aceptado con<br>observaciones, en<br>caso de corresponder.|N|ArrayCodigosDescripcio<br>nesType|--|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigosDescripcio<br>nesType|--|
|evento|Contiene, de existir,<br>un anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|--|



128 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

###### **<comprobanteCAEAResponse>** es del tipo **ComprobanteCAEAResponseType** 

###### **<comprobanteCAEAResponse>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|CAEA|CAEA asignado al<br>comprobante<br>autorizado.|S|long|14|
|codigoTipoComproba<br>nte|Tipo de<br>Comprobante|S|short|3|
|numeroPuntoVenta|Número del punto<br>de venta del<br>comprobante<br>informado|S|NumeroPuntoVentaSimp<br>leType|5|
|numeroComprobante|Número del<br>comprobante<br>informado|S|NumerocomprobanteSi<br>mpleType|8|



##### **Ejemplo para “Informar Comprobante CAEA”** 

###### Ejemplo Factura A 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:informarComprobanteCAEARequest>
         <authRequest>
            <token>un string</token>
            <sign>un string</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
         <comprobanteCAEARequest>
            <codigoTipoComprobante>1</codigoTipoComprobante>
            <numeroPuntoVenta>1000</numeroPuntoVenta>
```

129 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

```
            <numeroComprobante>1</numeroComprobante>
            <fechaEmision>2010-11-01</fechaEmision>
            <codigoTipoAutorizacion>A</codigoTipoAutorizacion>
            <codigoAutorizacion>12345678901235</codigoAutorizacion>
            <fechaVencimiento>2010-11-15</fechaVencimiento>
            <codigoTipoDocumento>80</codigoTipoDocumento>
            <numeroDocumento>5555555555</numeroDocumento>
<condicionIVAReceptor>1</condicionIVAReceptor>
            <importeGravado>10916.04</importeGravado>
            <importeNoGravado>12.00</importeNoGravado>
            <importeExento>4132.00</importeExento>
            <importeSubtotal>15060.04</importeSubtotal>
            <importeOtrosTributos>16.00</importeOtrosTributos>
            <importeTotal>17645.00</importeTotal>
            <codigoMoneda>PES</codigoMoneda>
            <cotizacionMoneda>1.000000</cotizacionMoneda>
<cancelaEnMismaMonedaExtranjera>N
</cancelaEnMismaMonedaExtranjera
            <observaciones>observaciones comerciales</observaciones>
            <codigoConcepto>1</codigoConcepto>
            <arrayOtrosTributos>
               <otroTributo>
                  <codigo>1</codigo>
                  <baseImponible>1000.00</baseImponible>
                  <importe>16.00</importe>
               </otroTributo>
            </arrayOtrosTributos>
            <arrayItems>
               <item>
                  <unidadesMtx>1</unidadesMtx>
                  <codigoMtx>0123456779914</codigoMtx>
                  <codigo>P0001</codigo>
                  <descripcion>Producto P0001</descripcion>
```

130 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

```
                  <cantidad>1</cantidad>
                  <codigoUnidadMedida>7</codigoUnidadMedida>
                  <precioUnitario>12383.00</precioUnitario>
                  <codigoCondicionIVA>5</codigoCondicionIVA>
                  <importeIVA>2600.43</importeIVA>
                  <importeItem>14983.43</importeItem>
               </item>
               <item>
                  <descripcion>Descuento general</descripcion>
                  <codigoUnidadMedida>99</codigoUnidadMedida>
                  <codigoCondicionIVA>5</codigoCondicionIVA>
                  <importeIVA>-31.47</importeIVA>
                  <importeItem>-1498.43</importeItem>
               </item>
               <item>
                  <unidadesMtx>1</unidadesMtx>
                  <codigoMtx>0123456744912</codigoMtx>
                  <codigo>P0002</codigo>
                  <descripcion>Producto P0002</descripcion>
                  <cantidad>1</cantidad>
                  <codigoUnidadMedida>1</codigoUnidadMedida>
                  <precioUnitario>12.00</precioUnitario>
                  <codigoCondicionIVA>1</codigoCondicionIVA>
                  <importeIVA>0</importeIVA>
                  <importeItem>12.00</importeItem>
               </item>
               <item>
                  <unidadesMtx>3</unidadesMtx>
                  <codigoMtx>0111111111117</codigoMtx>
                  <codigo>P0003</codigo>
                  <descripcion>Producto P0003</descripcion>
                  <cantidad>1</cantidad>
                  <codigoUnidadMedida>1</codigoUnidadMedida>
```

131 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

```
                  <precioUnitario>4132.00</precioUnitario>
                  <codigoCondicionIVA>2</codigoCondicionIVA>
                  <importeIVA>0</importeIVA>
                  <importeItem>4132.00</importeItem>
               </item>
            </arrayItems>
            <arraySubtotalesIVA>
               <subtotalIVA>
                  <codigo>5</codigo>
                  <importe>2568.96</importe>
               </subtotalIVA>
            </arraySubtotalesIVA>
      <arrayActividades>
               <actividad>
                  <codigo>120010</codigo>
               </actividad>
               <actividad>
                  <codigo>463300</codigo>
               </actividad>
            </arrayActividades>
         </comprobanteCAEARequest>
      </ser:informarComprobanteCAEARequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
   <soapenv:Body>
      <ns1:informarComprobanteCAEAResponse
xmlns:ns1="http://impl.service.wsmtxca.afip.gob.ar/service/">
         <resultado>A</resultado>
         <fechaProceso>2010-12-15</fechaProceso>
         <comprobanteCAEAResponse>
```

132 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

```
            <CAEA>20484821994807</CAEA>
            <codigoTipoComprobante>1</codigoTipoComprobante>
            <numeroPuntoVenta>1000</numeroPuntoVenta>
            <numeroComprobante>1</numeroComprobante>
         </comprobanteCAEAResponse>
      </ns1:informarComprobanteCAEAResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

###### Ejemplo Factura B 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:informarComprobanteCAEARequest>
         <authRequest>
            <token>un string</token>
            <sign>un string</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
         <comprobanteCAEARequest>
            <codigoTipoComprobante>6</codigoTipoComprobante>
            <numeroPuntoVenta>1</numeroPuntoVenta>
            <numeroComprobante>3</numeroComprobante>
            <fechaEmision>2010-12-15</fechaEmision>
            <codigoTipoAutorizacion>A</codigoTipoAutorizacion>
            <codigoAutorizacion>20484821994807</codigoAutorizacion>
            <codigoTipoDocumento>96</codigoTipoDocumento>
            <numeroDocumento>24999999</numeroDocumento>
<condicionIVAReceptor>5</condicionIVAReceptor>
            <importeGravado>11118.62</importeGravado>
            <importeNoGravado>12.00</importeNoGravado>
```

133 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

```
            <importeExento>4132.00</importeExento>
            <importeSubtotal>15262.62</importeSubtotal>
            <importeOtrosTributos>16.00</importeOtrosTributos>
            <importeTotal>17613.53</importeTotal>
            <codigoMoneda>PES</codigoMoneda>
            <cotizacionMoneda>1.000000</cotizacionMoneda>
<cancelaEnMismaMonedaExtranjera>N
</cancelaEnMismaMonedaExtranjera>
            <observaciones>observaciones comerciales</observaciones>
            <codigoConcepto>1</codigoConcepto>
            <arrayOtrosTributos>
               <otroTributo>
                  <codigo>1</codigo>
                  <baseImponible>1000.00</baseImponible>
                  <importe>16.00</importe>
               </otroTributo>
            </arrayOtrosTributos>
            <arrayItems>
               <item>
                  <unidadesMtx>1</unidadesMtx>
                  <codigoMtx>1234567890123</codigoMtx>
                  <codigo>P0001</codigo>
                  <descripcion>Producto P0001</descripcion>
                  <cantidad>1</cantidad>
                  <codigoUnidadMedida>7</codigoUnidadMedida>
                  <precioUnitario>14983.43</precioUnitario>
                  <codigoCondicionIVA>5</codigoCondicionIVA>
                  <importeItem>14983.43</importeItem>
               </item>
               <item>
                  <descripcion>Descuento general</descripcion>
                  <codigoUnidadMedida>99</codigoUnidadMedida>
                  <codigoCondicionIVA>5</codigoCondicionIVA>
```

134 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

```
                  <importeItem>-1529.90</importeItem>
               </item>
               <item>
                  <unidadesMtx>1</unidadesMtx>
                  <codigoMtx>0123456744912</codigoMtx>
                  <codigo>P0002</codigo>
                  <descripcion>Producto P0002</descripcion>
                  <cantidad>1</cantidad>
                  <codigoUnidadMedida>1</codigoUnidadMedida>
                  <precioUnitario>12.00</precioUnitario>
                  <codigoCondicionIVA>1</codigoCondicionIVA>
                  <importeItem>12.00</importeItem>
               </item>
               <item>
                  <unidadesMtx>3</unidadesMtx>
                  <codigoMtx>0111111111117</codigoMtx>
                  <codigo>P0003</codigo>
                  <descripcion>Producto P0003</descripcion>
                  <cantidad>1</cantidad>
                  <codigoUnidadMedida>1</codigoUnidadMedida>
                  <precioUnitario>4132.00</precioUnitario>
                  <codigoCondicionIVA>2</codigoCondicionIVA>
                  <importeItem>4132.00</importeItem>
               </item>
            </arrayItems>
            <arraySubtotalesIVA>
               <subtotalIVA>
                  <codigo>5</codigo>
                  <importe>2334.91</importe>
               </subtotalIVA>
            </arraySubtotalesIVA>
      <arrayActividades>
               <actividad>
```

135 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

```
                  <codigo>120010</codigo>
               </actividad>
               <actividad>
                  <codigo>463300</codigo>
               </actividad>
            </arrayActividades>
         </comprobanteCAEARequest>
      </ser:informarComprobanteCAEARequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
   <soapenv:Body>
      <ns1:informarComprobanteCAEAResponse
xmlns:ns1="http://impl.service.wsmtxca.afip.gob.ar/service/">
         <resultado>A</resultado>
         <fechaProceso>2010-12-15</fechaProceso>
         <comprobanteCAEAResponse>
            <CAEA>20484821994807</CAEA>
            <codigoTipoComprobante>6</codigoTipoComprobante>
            <numeroPuntoVenta>1</numeroPuntoVenta>
            <numeroComprobante>3</numeroComprobante>
         </comprobanteCAEAResponse>
      </ns1:informarComprobanteCAEAResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

136 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

##### **Validaciones del Negocio** 

###### **<authRequest>...</authRequest>** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**No es**<br>**superada**|
|---|---|---|---|
|cuitRepresentada|10006|La cuit emisora ha sido inlcuída en la<br>consulta de facturas apócrifas|Rechaza|
|cuitRepresentada|10030|Debe estar empadronada en el<br>régimen de CAEA con estado activo o<br>baja. Se informa que esta validación<br>quedará fuera de vigencia a partir del<br>01/06/2026.|Rechaza|



###### **<comprobanteCAEARequest>…</comprobanteCAEARequest>** 

###### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante /<br>periodoComprobantesAsociados|162|Si <codigoTipoComprobante><br>es igual a 1, 2, 51, 201 ó 206<br>correspondientes a Facturas<br>no corresponde informar un<br>periodo de comprobantes<br>asociados|Rechaza|
|codigoTipoDocumento /<br>numeroDocumento|163|La cuit receptora se encuentra<br>inactiva por haber sido<br>inlcuída en la consulta de<br>facturas apócrifas|Rechaza|
|codigo / arrayActividades|165|Si ocurrió un error imprevisto<br>al momento de validar las<br>actividades a quedar<br>asociadas al comprobante. Ver<br>elAnexo de Rubros de<br>Actividades y Remitos|Rechaza|



137 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|condicionIVAReceptor/<br>fechaEmision|390|Si no se informa la condición<br>de IVA del Receptor<br>(obligatoria) o bien se informa<br>un valor no contemplado por<br>el servicio. Ver método<br>consultarCondicionesIVARecep<br>tor|Rechaza|
|codigoTipoComprobante|700|Podrá ser:<br>1 – Factura A<br>2 – Nota de Débito A<br>3 – Nota de Crédito A<br>6 – Factura B<br>7 – Nota de Débito B<br>8 – Nota de Crédito B<br>51 – Factura A con leyenda<br>OPERACIÓN SUJETA A<br>RETENCIÓN<br>52 – Nota de Débito A con<br>leyenda OPERACIÓN SUJETA A<br>RETENCIÓN<br>53 – Nota de Crédito A con<br>leyenda OPERACIÓN SUJETA A<br>RETENCIÓN<br>201 - Factura de Crédito<br>Electrónica MiPyMEs (FCE) A<br>202 - Nota de Débito<br>Electrónica MiPyMEs (FCE) A<br>203 - Nota de Crédito<br>Electrónica MiPyMEs (FCE) A<br>206- Factura de Crédito<br>Electrónica MiPyMEs (FCE) B<br>207 - Nota de Débito<br>Electrónica MiPyMEs (FCE) B<br>208 - Nota de Crédito<br>Electrónica MiPyMEs (FCE) B|Rechaza|



138 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante/<br>cuitRepresentada|700|El contribuyente no se<br>encuentra habilitado a emitir<br>(según el tipo de comprobante<br>indicado) comprobantes A, A<br>con Leyenda o A con leyenda<br>OPERACIÓN SUJETA A<br>RETENCIÓN|Observa|
|numeroPuntoVenta|701|Debe ser del tipo habilitado<br>para CAEA - Codificación de<br>Productos - opción Factura con<br>Detalle y no debe estar<br>bloqueado a la fecha en que<br>se emitió el comprobante.<br>Consultar método<br>_consultarPuntosVenta_o<br>_consultarPuntosVentaCAEA_|Rechaza|
|fechaEmision|702|Debe estar comprendida<br>dentro de la fecha desde y<br>fecha hasta de vigencia del<br>CAEA|Rechaza|
|numeroPuntoVenta /<br>numeroComprobante /<br>codigoTipoComprobante|703|El número de comprobante<br>informado debe ser mayor en<br>1 al último informado para<br>igual punto de venta y tipo de<br>comprobante.<br>De no existir comprobante<br>informado para igual punto de<br>venta y<br>codigoTipoComprobante, el<br>número de comprobante debe<br>ser igual a 1 (uno)|Rechaza|
|fechaEmision /<br>numeroPuntoVenta /<br>numeroComprobante /<br>codigoTipoComprobante|704|La fecha de emisión del<br>comprobante debe ser mayor<br>o igual a la fecha del último<br>comprobante informado para<br>igual tipo de comprobante y<br>punto de venta.|Rechaza|
|codigoAutorizacion|705|Debe informarse y<br>corresponder a la CUIT|Rechaza|
|fecha en que se envía la solicitud|706|Debe ser mayor a la fecha de<br>entrada en vigencia del CAEA<br><fechaDesde>|Rechaza|
|codigoTipoDocumento /<br>numeroDocumento|707|Si se informa uno de los<br>campos debe informarse el<br>otro.|Rechaza|



139 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|CAEA / numeroPuntoVenta|709|La fecha de alta del<br>numeroPuntoVenta debe ser<br>menor o igual a la fechaHasta<br>de la vigencia del CAEA que<br>posee el comprobante que se<br>está informando.|Rechaza|
|codigoConcepto|713|Deberá ser igual a alguno de<br>los siguientes valores:<br>1 – Productos<br>2 – Servicios<br>3 – Productos y Servicios|Rechaza|
|arraySubtotalesIVA|715|Opcional. Debe informarse si<br>algún ítem tiene<br><codigoCondicionIVA> igual a<br>4, 5 ó 6.|Rechaza|
|codigoTipoDocumento /<br>numeroDocumento|718|Opcionales.<br>Deberá informarse en los<br>siguientes casos:<br>- cuando<br><codigoTipoComprobante><br>es igual a 1, 2, 3, 51, 52,<br>53, 201, 202, 203, 206,<br>207 o 208.<br>-cuando<br><codigoTipoComprobante><br>es igual a 6, 7 u 8 y el<br>importe total del<br>comprobante<br><importeTotal> es mayor ó<br>igual almonto en pesos<br>resultante según RG4444.|Rechaza|
|codigoTipoAutorizacion|731|Opcional. Si se informa debe<br>informarse “A” (sin comillas)|Rechaza|
|fechaVencimiento|732|Opcional. Si se informa debe<br>coincidir con la Fecha Hasta<br>del CAEA informado|Rechaza|



140 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoDocumento|733|Si <codigoTipoComprobante><br>es igual a 1, 2, 3, 51,<br>52, 53, 201, 202, 203,<br>206, 207 o 208<br><codigoTipoDocumento<br>> deberá ser igual a 80<br>(CUIT)|Rechaza|
|codigoTipoDocumento|736|Deberá ser igual a alguno de<br>los valores permitidos.<br>Consultar método<br>_consultarTiposDocumento_|Rechaza|
|numeroPuntoVenta /<br>codigoTipoComprobante|739|Los informes de comprobantes<br>para un mismo punto de venta<br>y tipo de comprobante deben<br>ser enviados en forma<br>sincrónica: si el WS recibe una<br>nueva solicitud para un punto<br>de venta y tipo de<br>comprobante dado mientras la<br>anterior está siendo<br>procesada, la nueva solicitud<br>será rechazada|Rechaza|
|arrayCompradores|753|Grupo de compradores no<br>habilitado para el método|Rechaza|
|numeroPuntoVenta /<br>fechaHoraGen|754|La fecha/hora de generación<br>es obligatoria para<br>comprobantes CAEA por<br>contingencia (no se informó el<br>campo fecha/hora generación<br>y el punto de venta es del tipo<br>CAEA por Contingencia). A<br>partir del 01/08/2026 sera<br>obligatoria para comprobantes<br>CAEA sin distinción del tipo de<br>punto de venta (por<br>Contingencia o no)|Rechaza|
|cuitRepresentada|757|Si <codigoTipoComprobante><br>es igual a 201, 202, 203, 206,<br>207 ó 208. Por las condiciones<br>de la CUIT Emisora, no<br>corresponde realizar FCE|Rechaza|



141 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoDocumento /<br>numeroDocumento|758|Si <codigoTipoComprobante><br>es igual a 201, 202, 203, 206,<br>207 ó 208,<br><codigoTipoDocumento> debe<br>ser igual a 80 y<br><numeroDocumento> debe<br>ser válido y activo.|Rechaza|
|codigoTipoDocumento /<br>numeroDocumento|759|Si <codigoTipoComprobante><br>es igual a 201, 202, 203, 206,<br>207 ó 208. La CUIT Receptora<br>no registra alta en el Domicilio<br>Fiscal Electrónico|Rechaza|
|codigoTipoDocumento /<br>numeroDocumento|760|Si <codigoTipoComprobante><br>es igual a 201, 202, 203, 206,<br>207 ó 208. La CUIT Receptora<br>no está incluida en el listado<br>de empresas grandes según<br>cronograma vigente ni optó<br>por ser receptora de Factura<br>de Crédito MiPyMe|Rechaza|
|numeroDocumento|761|Si <codigoTipoComprobante><br>es igual a 201, 202, 203, 206,<br>207 ó 208, el Receptor no<br>puede ser igual al Emisor|Rechaza|
|codigoTipoDocumento /<br>numeroDocumento|762|Si <codigoTipoComprobante><br>es igual a 201, 202 o 203 la<br>CUIT del receptor debe<br>encontrarse activa en IVAo en<br>monotributo.|Rechaza|
|codigoTipoDocumento /<br>numeroDocumento|763|Si <codigoTipoComprobante><br>es igual a 206, 207 o 208 la<br>CUIT del receptor debe<br>encontrarse activa como<br>Responsable Inscripto en IVA,<br>IVA Exento o Monotributista.|Rechaza|
|fechaVencimientoPago|764|Si <codigoTipoComprobante><br>es igual a 201 ó 206. La Fecha<br>de Vencimiento de Pago es<br>obligatorio para Facturas de<br>Crédito MiPyME|Rechaza|



142 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|fechaVencimientoPago|765|Si <codigoTipoComprobante><br>es igual a 202, 203, 207 ó<br>208. La Fecha de Vencimiento<br>de Pago no debe informarse<br>para Notas de Crédito o Débito<br>de las Facturas de Crédito<br>MiPYME|Rechaza|
|fechaVencimientoPago /<br>fechaEmision|766|La fecha de vencimiento de<br>pago debe ser posterior o<br>igual a la fecha de emisión.|Rechaza|
|importeTotal|769|El importe no puede ser<br>negativo ni nulo|Rechaza|
|importeTotal|770|Si <codigoTipoComprobante><br>es igual a 203 ó 208. El<br>importe total del comprobante<br>a autorizar no puede ser<br>mayor o igual al saldo de la<br>operación actual de la cuenta<br>corriente|Rechaza|
|codigoMoneda|771|Si <codigoTipoComprobante><br>es igual a 202, 203, 207 ó<br>208, la moneda debe:<br><br>coincidir con la Factura<br>vinculada, ó<br><br>ser Pesos Argentinos si<br>la Factura vinculada ya<br>fue aceptada,<br>cancelada o rechazada<br>y se desea realizar un<br>ajuste por diferencia de<br>cambio|Rechaza|
|fechaEmision|774|Si <codigoTipoComprobante><br>es igual a 201, 202, 203, 206,<br>207 ó 208, la Fecha de<br>Emisión debe ser anterior a la<br>fecha en que se envía la<br>solicitud|Rechaza|



143 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|fechaEmision /<br>codigoMoneda|776|Si <codigoTipoComprobante><br>es igual a 202, 203, 207 ó<br>208. Para realizar una Nota de<br>Débito o Crédito con moneda<br>distinta a la Factura la<br><fechaEmision> de la misma<br>debe ser posterior a la<br>aceptación de la Factura o<br>Cuenta Corriente Asociada|Rechaza|
|codigoTipoComprobante /<br>periodoComprobantesAsociados|777|Si <codigoTipoComprobante><br>es igual a 202, 203, 207 ó 208<br>perteneciente a Factura de<br>Crédito Electrónica no<br>corresponde informar un<br>periodo de comprobantes<br>asociados.|Rechaza|
|codigoTipoComprobante /<br>arrayComprobantesAsociados /<br>periodoComprobantesAsociados|778|Si <codigoTipoComprobante><br>es igual a 2, 3, 7, 8, 52 ó 53.<br>Falta informar comprobante/s<br>asociado/s puntual del tipo<br>factura, nota de debito o nota<br>de crédito válido/s o informar<br>un período de comprobantes<br>asociados válido|Rechaza|
|codigoTipoComprobante /<br>arrayComprobantesAsociados /<br>periodoComprobantesAsociados|779|Si <codigoTipoComprobante><br>es igual a 2, 3, 7, 8, 52 ó 53.<br>No debe informar un período<br>de comprobantes asociados<br>cuando informa<br>comprobante/s asociado/s<br>puntual del tipo factura, nota<br>de debito o nota de crédito|Rechaza|
|codigoTipoComprobante /<br>periodoComprobantesAsociados|780|Si <codigoTipoComprobante><br>es igual a 1, 2, 51, 201 ó 206<br>correspondientes a Facturas<br>no corresponde informar un<br>periodo de comprobantes<br>asociados.|Rechaza|



144 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoDocumento/<br>numeroDocumento/<br>codigoTipoComprobante|884|Si <codigoTipoDocumento> es<br>igual a 80 (CUIT), se debe<br>validar que el número<br>ingresado esté registrado en<br>el padrón del Organismo y se<br>encuentre en estado activo<br>para dicho tipo de documento.<br>Esta validación aplica para<br>comprobantes:<br>-<br>Comprobantes Clase A<br>-<br>Comprobantes Clase B.<br>Donde<br><numeroDocumento><br>es distinto de la CUIT<br>de Sujeto No<br>Categorizado y no sea<br>una CUIT Pais, y el<br><importeTotal> del<br>comprobante<br>(pesificado al tipo de<br>cambio informado en<br>caso de moneda<br>extranjera) sea igual o<br>mayor a $10.000.000.|Rechaza|



145 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

###### **Validaciones NO Excluyentes** 

|**Campo / Grupo**|**Códig**<br>**o de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoDocumento /<br>numeroDocumento|140|Si <codigoTipoDocumento> es igual a 80<br>(CUIT) y el <numeroDocumento> del<br>receptor/comprador fue inactivado o<br>invalidado.|Observa|
|codigoTipoDocumento /<br>numeroDocumento|142|Si <codigoTipoDocumento> es igual a 80<br>(CUIT) y el <numeroDocumento> del<br>receptor/comprador fue limitada por<br>haber sido caracterizada como sujeto no<br>confiable en materia de Seguridad<br>Social.|Observa|
|codigoTipoDocumento /<br>numeroDocumento|144|Si <codigoTipoDocumento> es igual a 80<br>(CUIT) y el <numeroDocumento> del<br>receptor/comprador fue limitada por<br>haber sido marcada como Apocrifa.|Observa|
|numeroDocumento|146|Si el <numeroDocumento> del<br>receptor/comprador se encuentra<br>marcada como fallecido y no está<br>marcado como sucesión indivisa.|Observa|
|codigo / arrayActividades|366|Si <codigo> se encuentra mas de<br>una vez en el array de actividades<br>(no admite repetidos). Ver elAnexo<br>de Rubros de Actividades y Remitos|Observa|
|codigo / arrayActividades|367|Si <codigo> no se encuentra entre<br>las actividades vigentes para la cuit<br>representada. Ver elAnexo de<br>Rubros de Actividades y Remitos|Observa|
|codigo / arrayActividades|368|Si <codigo> se encuentra asociado<br>a un conjunto de actividades de un<br>“rubro” y se encontraron otros<br><codigo> dentro del array que se<br>encuentran asociados a otro<br>conjunto de un “rubro” distinto. Ver<br>elAnexo de Rubros de Actividades<br>y Remitos|Observa|



146 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Códig**<br>**o de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante /<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>fechaEmision /<br>arrayComprobantesAsociados|370|Si ocurrio un error imprevisto al<br>validar los comprobantes asociados<br>que sean de tipo remito (88, 990,<br>91, 995, 997, 993, 994). Ver el<br>Anexo de Rubros de Actividades y<br>Remitos|Observa|
|codigoTipoComprobante /<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>fechaEmision /<br>arrayComprobantesAsociados|371|Si el comprobante asociado es del<br>tipo remito (88, 990, 91, 995, 997,<br>993, 994), y no fue encontrado en<br>los registros de ARCA, o bien fue<br>encontrado, pero la información<br>asociada al mismo no es la<br>esperada. Ver elAnexo de Rubros<br>de Actividades y Remitos|Observa|
|codigoTipoComprobante /<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>fechaEmision /<br>arrayComprobantesAsociados|372|Si el comprobante asociado es del<br>tipo remito (88, 990, 91, 995, 997,<br>993, 994), y fue encontrado en los<br>registros de ARCA, pero el mismo<br>se encuentra en un estado inválido.<br>Dichos estados varian según el tipo<br>de remito del que se trate. Ver el<br>Anexo de Rubros de Actividades y<br>Remitos|Observa|
|numeroDocumento /<br>arrayComprobantesAsociados|373|Si el comprobante asociado es del<br>tipo remito (91, 995, 997, 993,<br>994), y fue encontrado en los<br>registros de ARCA, pero la cuit del<br>receptor de dicho remito no<br>coincide con la cuit del receptor del<br>comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Observa|



147 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Códig**<br>**o de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante /<br>arrayComprobantesAsociados<br>codigo / arrayActividades|375|Si el conjunto de códigos indicados<br>en el Array de Actividades<br>identifican el comprobante como<br>perteneciente al rubro “Compra y<br>Venta de Carne” y el tipo de<br>comprobante asociado es remito,<br>pero el mismo no es carnico (88,<br>990, 91, 997, 993, 994), se<br>observara el comprobante. Ver el<br>Anexo de Rubros de Actividades y<br>Remitos|Observa|
|codigoTipoComprobante /<br>arrayComprobantesAsociados<br>codigo / arrayActividades|376|Si el conjunto de códigos indicados<br>en el Array de Actividades<br>identifican el comprobante como<br>perteneciente al rubro “Tabaco<br>Acondicionado” o “Tabaco en<br>Hebras” y el tipo de comprobante<br>asociado es remito, pero el mismo<br>no es Tabaco Acondicionado o<br>Tabaco en Hebras (91, 997, 993,<br>994, 995), se observara el<br>comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Observa|
|codigoTipoComprobante /<br>arrayComprobantesAsociados<br>codigo / arrayActividades|377|Si el conjunto de códigos indicados<br>en el Array de Actividades<br>identifican el comprobante como<br>perteneciente al rubro “Tabaco<br>Acondicionado” y el tipo de<br>comprobante asociado es remito,<br>pero el mismo no es Tabaco<br>Acondicionado (990, 91, 997, 993,<br>994, 995), se observara el<br>comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Observa|
|codigoTipoComprobante /<br>arrayComprobantesAsociados<br>codigo / arrayActividades|378|Si el conjunto de códigos indicados<br>en el Array de Actividades<br>identifican el comprobante como<br>perteneciente al rubro “Tabaco en<br>Hebras” y el tipo de comprobante<br>asociado es remito, pero el mismo<br>no es Tabaco en Hebras (88, 91,<br>997, 993, 994, 995), se observara<br>el comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Observa|



148 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Códig**<br>**o de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante /<br>arrayComprobantesAsociados<br>codigo / arrayActividades|380|Si el conjunto de códigos indicados<br>en el Array de Actividades<br>identifican el comprobante como<br>perteneciente al rubro “Harina” y el<br>tipo de comprobante asociado es<br>remito, pero el mismo no es Harina<br>(88, 91, 997, 995), se observara el<br>comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Observa|
|codigoTipoComprobante /<br>arrayComprobantesAsociados<br>codigo / arrayActividades|381|Si el conjunto de códigos indicados<br>en el Array de Actividades<br>identifican el comprobante como<br>perteneciente al rubro “Harina” y<br>no se especifico ningún Remito del<br>tipo Harina (993 y 994), se<br>observara el comprobante. Ver el<br>Anexo de Rubros de Actividades y<br>Remitos|Observa|
|codigoTipoComprobante /<br>arrayComprobantesAsociados<br>codigo / arrayActividades|382|Si el conjunto de códigos indicados<br>en el Array de Actividades<br>identifican el comprobante como<br>perteneciente al rubro “Compra y<br>Venta de Carne” y no se especifico<br>ningún Remito del tipo Carnico<br>(995), se observara el<br>comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Observa|
|codigoConcepto /<br>arrayComprobantesAsociados|383|Los códigos de concepto permitidos<br>para asociar Remitos Cárnicos<br>(995) al Comprobante son 1 –<br>Productos y 3 – Productos y<br>Servicios|Observa|
|codigoTipoComprobante /<br>arrayComprobantesAsociados<br>arrayActividades|384|Si no se especifican actividades, y<br>el Remito a Asociar es un Remito<br>Sectorial (88, 990, 993, 994, 995,<br>997), se observara el comprobante.<br>Ver elAnexo de Rubros de<br>Actividades y Remitos|Observa|



149 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Códig**<br>**o de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante /<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>fechaEmision /<br>arrayComprobantesAsociados|385|Si el comprobante asociado es del<br>tipo remito (88, 990, 91, 995, 997,<br>993, 994), y fue encontrado en los<br>registros de ARCA, pero se<br>encuentra marcado como de<br>exportación, mientras que el<br>presente servicio solo acepta<br>Remitos para el Mercado. Ver el<br>Anexo de Rubros de Actividades y<br>Remitos|Observa|
|codigoTipoComprobante /<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>arrayComprobantesAsociados|386|Si el comprobante asociado es del<br>tipo remito (88, 990, 91, 995, 997,<br>993, 994), y ya fue declarado una<br>vez en el array de comprobantes<br>asociados. Ver elAnexo de Rubros<br>de Actividades y Remitos|Observa|
|CondicionIVAReceptor/<br>codigoTipoComprobante/<br>fechaEmision|391|Si se informa una combinación<br>invalida de Condición de IVA del<br>Receptor y Tipo de Comprobante.<br>Ver método<br>consultarCondicionesIVAReceptor|Observa|
|codigoTipoDocumento /<br>numeroDocumento|708|Si <codigoTipoDocumento> es<br>igual a 80, 86 o 87,<br><numeroDocumento> debe ser<br>válido y activo, excepto para<br><codigoTipoComprobante> 6, 7 u<br>8, <codigoTipoDocumento> 80 y<br><numeroDocumento> igual a<br>23000000000.|Observa|
|codigoAutorizacion|717|No debe estar informado como<br>CAEA No utilizado|Observa|



150 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Códig**<br>**o de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||Si <codigoTipoComprobante> es<br>igual a 1, 2, 3, 51, 52 o 53:<br>- Deberá ser igual a la sumatoria de<br>importeItem menos importeIVA<br>para los ítems con<br><codigoCondicionIVA> igual a 3, 4,<br>5, 6.||
|importeGravado|719|Si <codigoTipoComprobante> es<br>igual a 6, 7 u 8:<br>- Deberá ser igual a la sumatoria de<br><importeItem> menos el IVA<br>correspondiente (calculado en base<br>al importe y la alícuota de cada<br>ítem), para la totalidad de los ítems<br>con <codigoCondicionIVA> igual a<br>3, 4, 5 ó 6.|Observa|
|||Margen de error:<br>Error relativo porcentual deberá ser<br><= 0.01% o el error absoluto<br><=0.01*cantidad de ítems<br>gravados*||
|||Deberá coincidir con la sumatoria<br>de <importeItem> para los ítems<br>con <codigoCondicionIVA> igual a<br>1.||
|importeNoGravado|720|Margen de error:<br>Error relativo porcentual deberá ser<br><= 0.01% o el error absoluto<br><=0.01*cantidad de ítems no<br>gravados*|Observa|



151 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Códig**<br>**o de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||Deberá coincidir con la sumatoria<br>de <importeItem> para los ítems<br>con <codigoCondicionIVA> igual a<br>2.||
|importeExento|721|Margen de error:<br>Error relativo porcentual deberá ser<br><= 0.01% o el error absoluto<br><=0.01*cantidad de ítems exentos<br>*|Observa|
|importeSubtotal|722|Deberá coincidir con la sumatoria<br>de los campos<br><importeNoGravado>,<br><importeGravado>,<br><importeExento>.<br>Margen de error:<br>Error relativo porcentual deberá ser<br><= 0.01% o el error absoluto<br><=0.01*|Observa|
|||Debe ser igual a la sumatoria de la<br>totalidad de los campos<br><importe><otroTributo> (dentro<br>de <arrayOtrosTributos>).||
|importeOtrosTributos|723|Margen de error:<br>Error relativo porcentual deberá ser<br><= 0.01% o el error absoluto<br><=0.01*cantidad de tributos*|Observa|
|importeTotal|724|Debe ser igual a<br><importeSubtotal>+<br><importeOtrosTributos> +<br>sumatoria de<br><subtotalIVA><importe> (dentro<br>del arraySubtotalesIVA).<br>Margen de error:<br>Error relativo porcentual deberá ser<br><= 0.01% o el error absoluto<br><=0.01*|Observa|



152 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Códig**<br>**o de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|importeTotal|725|Debe ser igual a<br><importeOtrosTributos> + la<br>sumatoria de la totalidad de los<br>campos <importeItem>.<br>Margen de error:<br>Error relativo porcentual deberá ser<br><= 0.01% o el error absoluto<br><=0.01*cantidad de ítems*|Observa|
|codigoMoneda|710|Deberá ser igual a alguno de los<br>valores permitidos. Consultar<br>método_consultarMonedas_|Rechaza|
|cancelaEnMismaMonedaExtra<br>njera|122|En caso de enviar la marca de que<br>el pago del comprobante se realiza<br>en la misma moneda extranjera<br>para comprobantes que no sean<br>facturas. Unicamente se puede<br>utilizar con los códigos habilitados<br>(1,6,51,201,206)|Observa|
|cotizacionMoneda|182|No podrá ser inferior al 2% ni<br>superior en un 400% del que<br>suministra ARCA como orientativo<br>de acuerdo a la cotización oficial|Observa|
|cotizacionMoneda|726|Debe ser igual a 1 (uno) si<br><codigoMoneda> es igual a PES|Observa|
|cancelaEnMismaMonedaExtra<br>njera|174|En caso de enviar un valor inválido<br>para la marca de que el pago de la<br>factura se realiza en la misma<br>moneda extranjera. Los valores<br>válidos son S, N o vacío|Observa|
|codigoMoneda/<br>cancelaEnMismaMonedaExtra<br>njera|175|En caso de enviar la marca de que<br>el pago de la factura se realiza en<br>la misma moneda extranjera y<br>enviar como código de moneda el<br>Peso Argentino|Observa|



153 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Códig**<br>**o de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoMoneda/<br>cotizacionMoneda/<br>cancelaEnMismaMonedaExtra<br>njera|181|En caso de enviar la marca de que<br>el pago de la factura se realiza en<br>la misma moneda extranjera, que<br>codigoMoneda es del grupo de<br>monedas con cotización del Banco<br>de la Nación Argentina (verAnexo<br>Monedas BNA<br>), que haya cotización<br>y que la misma no coincida<br>exactamente con el valor enviado<br>en el campo cotizacionMoneda. En<br>cuyo caso se podrá omitir el mismo<br>para que la cotización de la factura<br>sea la obtenida de los registros de<br>ARCA|Observa|
|cotizacionMoneda|194|El campo es obligatorio a excepción<br>de los casos para los cuales se<br>envia el campo<br>cancelaEnMismaMonedaExtranjera<br>y se puede obtener la cotizacion<br>asociada al codigoMoneda si esta es<br>del grupo de monedas del Banco de<br>la Nación Argentina (verAnexo<br>Monedas BNA<br>)|Rechaza|
|cotizacionMoneda|195|No es posible indicar una cotización<br>negativa|Rechaza|
|fechaServicioDesde|727|Debe informarse solo si<br><codigoConcepto> es igual a 2 ó 3.<br>En otro caso no corresponde.|Observa|
|fechaServicioHasta|728|Debe informarse solo si<br><codigoConcepto> es igual a 2 ó 3.<br>En otro caso no corresponde.|Observa|
|fechaVencimientoPago|729|Debe informarse solo si<br><codigoConcepto> es igual a 2 ó 3.<br>En otro caso no corresponde.|Observa|
|fechaVencimientoPago /<br>fechaEmision|730|La fecha de vencimiento de pago<br>debe ser mayor o igual a la fecha<br>de emisión.|Observa|
|codigoTipoDocumento /<br>numeroDocumento|734|Si <codigoTipoComprobante> es<br>igual a 1, 2, 3, 51, 52 o 53 la CUIT<br>del receptor debe encontrarse<br>activa en IVAo en monotributo.|Observa|
|numeroDocumento|735|El Receptor no puede ser igual al<br>Emisor|Observa|



154 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Códig**<br>**o de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|fechaServicioDesde /<br>fechaServicioHasta|737|La Fecha de Servicio desde debe<br>ser menor o igual a la Fecha de<br>Servicio Hasta|Observa|
|numeroDocumento|738|Si <codigoTipoComprobante> es<br>igual a 1, 2, 3, 51, 52 o 53 y<br><codigoTipoDocumento> es igual a<br>80 (CUIT), dicha CUIT deberá<br>encontrarse activa en el Sistema<br>Registral|Observa|
|codigoTipoComprobante/<br>codigoTipoDocumento/<br>numeroDocumento/<br>importeGravado/<br>arraySubtotalesIVA/<br>arrayOtrosTributos/<br>importeOtrosTributos|749|Falta incluir en la sección<br>OtrosTributos la Percepción de IVA<br>No Categorizado (ID 13), según lo<br>dispuesto por la RG 2126/2006.<br>Se debe informar el tributo<br><codigo> 13 (Percepción de IVA No<br>Categorizado) con un <importe><br>mayor a 0 (cero) dentro del nodo<br><arrayOtrosTributos> cuando se<br>cumplan simultáneamente las<br>siguientes condiciones:<br>-<br><codigoTipoComprobante><br>corresponda a un<br>comprobante clase B (6, 7 u<br>8).<br>-<br><codigoTipoDocumento><br>sea igual a 80 (CUIT).<br>-<br><numeroDocumento><br>corresponda a 23000000000<br>(No Categorizado).<br>-<br>La suma de<br><importeGravado> más la<br>sumatoria de los campos<br><importe> dentro de<br><arraySubtotalesIVA> sea<br>mayor a 0 (cero).|Observa|



155 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Códig**<br>**o de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante/<br>codigoTipoDocumento/<br>numeroDocumento/<br>importeGravado/<br>arraySubtotalesIVA/<br>arrayOtrosTributos/<br>importeOtrosTributos|178|Falta incluir en la sección<br>OtrosTributos la Percepción de IVA<br>No Categorizado (ID 13), según lo<br>dispuesto por la RG 2126/2006.<br>Se debe informar el tributo<br><codigo> 13 (Percepción de IVA No<br>Categorizado) con un <importe><br>mayor a 0 (cero) dentro del nodo<br><arrayOtrosTributos> cuando se<br>cumplan simultáneamente las<br>siguientes condiciones:<br>-<br><codigoTipoComprobante><br>corresponda a un<br>comprobante clase B (6, 7 u<br>8).<br>-<br><codigoTipoDocumento><br>sea igual a 80 (CUIT).<br>-<br><numeroDocumento><br>corresponda a 23000000000<br>(No Categorizado).<br>-<br>La suma de<br><importeGravado> más la<br>sumatoria de los campos<br><importe> dentro de<br><arraySubtotalesIVA> sea<br>mayor a 0 (cero).|Observa|
|cuitRepresentada /<br>fechaEmision|750|Debe estar dado de alta en el<br>Impuesto al Valor Agregado al<br>momento de la fecha de emisión<br>del comprobante|Observa|
|cuitRepresentada /<br>codigoTipoComprobante /<br>fechaEmision|751|Debe encontrarse habilitado a<br>comprobantes clase 'A' a la fecha<br>de emisión del comprobante|Observa|
|numeroPuntoVenta /<br>fechaHoraGen|755|La fecha/hora de generación solo<br>debe informarse para<br>comprobantes CAEA por<br>contingencia (se informó el campo<br>fecha/hora generación pero el<br>punto de venta no es del tipo CAEA<br>por Contingencia). Se informa que<br>esta validación quedará fuera de<br>vigencia a partir del 31/07/2026,<br>siendo absorbida por las<br>condiciones de la validación**_754_**.|Observa|



156 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Códig**<br>**o de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|numeroPuntoVenta /<br>fechaHoraGen /<br>fechaEmision /<br>codigoConcepto|756|Para comprobantes CAEA: si se<br>indica <codigoConcepto> igual a 1,<br>la fecha de emisión del<br>comprobante puede ser hasta 5<br>días anteriores o posteriores<br>respecto de la fecha de generación,<br>pero sin extenderse al mes<br>siguiente;<br>si se indica <codigoConcepto><br>igual a 2 ó 3 puede ser hasta 10<br>días anteriores o posteriores a la<br>fecha de generación|Observa|
|cuitRepresentada /<br>codigoTipoDocumento /<br>numeroDocumento /<br>importeTotal|767|Si <codigoTipoComprobante> es<br>igual a 1 ó 6, y<br>La CUIT Receptora está incluida<br>en el listado de empresas grandes<br>según cronograma vigente u optó<br>por ser receptora de Factura de<br>Crédito MiPyme, y<br>Por las condiciones de la CUIT<br>Emisora, y<br>El monto facturado es mayor o<br>igual al Reglamentado|Observa|
|||Corresponde realizar Factura<br>Electrónica de Crédito MiPyME,<br>realice un comprobante con<br><codigoTipoComprobante> 201 o<br>206.||



157 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Códig**<br>**o de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|cuitRepresentada /<br>codigoTipoDocumento /<br>numeroDocumento /<br>importeTotal|768|Si <codigoTipoComprobante> es<br>igual a 201 ó 206, y<br>La CUIT Receptora está incluida<br>en el listado de empresas grandes<br>según cronograma vigente u optó<br>por ser receptora de Factura de<br>Crédito MiPyme, y<br>Por las condiciones de la CUIT<br>Emisora, y<br>El monto facturado es menor al<br>Reglamentado<br>NO Corresponde realizar Factura<br>Electrónica de Crédito MiPyME,<br>realice un comprobante con<br><codigoTipoComprobante> 1 o 6.|Observa|
|cuitRepresentada|772|Por las condiciones de la CUIT<br>Emisora, no corresponde realizar<br>FCE - Está habilitado para<br>Comprobantes A con leyenda<br>OPERACIÓN SUJETA A RETENCIÓN<br>- EXCLUIDO – Art. N° 4 Resolución<br>209/2018  RESOL-2018-209-APN-<br>MPYT|Observa|
|fechaHoraGen|773|La Fecha y Hora de Generación no<br>puede ser posterior a un día corrido<br>del vencimiento del CAEA|Observa|
|fechaEmision|775|Régimen informado fuera de<br>término.<br>Si <codigoTipoComprobante> es<br>igual a 201, 202, 203, 206, 207 ó<br>208, La Fecha de Emisión del<br>comprobante debe ser hasta un día<br>anterior a la fecha en que se envía<br>la solicitud|Observa|
|codigoTipoDocumento /<br>numeroDocumento /<br>fechaEmision|781|LA CUIT RECEPTORA SE<br>ENCUENTRA INACTIVA POR HABER<br>SIDO INLCUÍDA EN LA CONSULTA<br>DE FACTURAS APÓCRIFAS - NO<br>PODRÁ COMPUTARSE EL CRÉDITO<br>FISCAL.|Observa|



158 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo / Grupo**|**Códig**<br>**o de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoDocumento /<br>numeroDocumento|782|Si <codigoTipoComprobante> es<br>igual a 1, 2, 3, 51, 52 ó 53 la CUIT<br>del receptor es activa en<br>monotributo|Observa|
|cuitRepresentada|783|Si <cuitRepresentada> tiene<br>pendiente de presentación el<br>formulario de habilitación de<br>comprobantes o su fecha de<br>presentación es anterior a tu alta<br>en IVA|Observa|
|numeroDocumento|785|Si <numeroDocumento> es<br>inexistente en el padron del<br>Organismo|Observa|
|codigoTipoComprobante/<br>arrayComprobantesAsociados<br>/importeTotal|791|Siendo <codigoTipoComprobante><br>una Nota de Crédito (3, 8, 53, 203<br>y 208), si la sumatoria de los<br>importes totales de los elementos<br>del array<br><arrayComprobantesAsociados><br>(sin incluir Remitos) supera el<br><importeTotal> de la Nota de<br>Crédito|Observa|



159 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

160 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

**<comprobanteAsociado>…</comprobanteAsociado>** 

###### **Validaciones Excluyentes** 

161 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo**|**Código de**<br>**Observ.**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante|803|El comprobante asociado podrá<br>ser:<br>1 – Factura A<br>2 – Nota de Débito A<br>3 – Nota de Crédito A<br>6 – Factura B<br>7 – Nota de Débito B<br>8 – Nota de Crédito B<br>51 – Factura A con leyenda<br>OPERACIÓN SUJETA A RETENCIÓN<br>52 – Nota de Débito A con leyenda<br>OPERACIÓN SUJETA A RETENCIÓN<br>53 – Nota de Crédito A con<br>leyenda OPERACIÓN SUJETA A<br>RETENCIÓN<br>201 - Factura de Crédito<br>Electrónica MiPyMEs (FCE) A<br>202 - Nota de Débito Electrónica<br>MiPyMEs (FCE) A<br>203 - Nota de Crédito Electrónica<br>MiPyMEs (FCE) A<br>206- Factura de Crédito<br>Electrónica MiPyMEs (FCE) B<br>207 - Nota de Débito Electrónica<br>MiPyMEs (FCE) B<br>208 - Nota de Crédito Electrónica<br>MiPyMEs (FCE) B<br>91 – Remito Papel<br>88 – Remito Electrónico de Tabaco<br>Acondicionado<br>990 – Remito Electrónico de Tabaco en<br>Hebras<br>993 – Remito Electrónico de Harina en<br>Camion<br>994 – Remito Electrónico de Harina en<br>Tren|Rechaza|



162 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo**|**Código de**<br>**Observ.**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||995 – Remito Electrónico de Carne<br>997 – Remito Electrónico Azucar<br>Mercado Interno||
|||Consultar método<br>_consultarTiposComprobante_||
|codigoTipoComprobante<br>/ cuit|804|El campo cuit es opcional y solo puede<br>completarse si el tipo de comprobante<br>es 88 o 990 (solo es necesario si el<br>remito fue emitido por un tercero)|Rechaza|
|codigoTipoComprobante|808|Deberá ser igual a 88, 91, 990 o 995 si<br>el tipo de comprobante cuya<br>autorización se solicita es igual a 201 o<br>206|Rechaza|
|cuit|809|Al autorizar una nota de débito o<br>crédito de Factura Electrónica de<br>Crédito MiPyME (202, 203, 207, 208),<br>debe enviar el campo cuit para el tipo<br>de comprobante asociado indicado|Rechaza|
|cuit|810|Al autorizar una nota de débito o<br>crédito de Factura Electrónica de<br>Crédito MiPyME (202, 203, 207, 208), el<br>campo cuit para el tipo de<br>comprobante asociado indicado debe<br>coincidir con la cuit emisora del<br>comprobante a autorizar|Rechaza|
|codigoTipoComprobante<br>/ numeroPuntoVenta /<br>numeroComprobante|811|Al autorizar una nota de débito o<br>crédito de Factura Electrónica de<br>Crédito MiPyME (202, 203, 207, 208), el<br>comprobante asociado<br><codigoTipoComprobante><br><numeroPuntoVenta><br><numeroComprobante> deberá obrar<br>en las bases del organismo.|Rechaza|



163 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo**|**Código de**<br>**Observ.**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|arrayComprobantesAso<br>ciados|812|Al autorizar una nota de débito o<br>crédito de Factura Electrónica de<br>Crédito MiPyME (202, 203, 207, 208),<br>debe haber un y sólo un comprobante<br>asociado de Factura Electrónica de<br>Crédito MiPyME:<br><br>201 o 206, para NO anulación<br><br>201, 202, 203, 206, 207 o 208,<br>para Anulación|Rechaza|
|codigoTipoComprobante|814|Si está presente el dato adicional<br>código 22 en S (es una nota de<br>anulación):<br><br>Si el tipo de comprobante a<br>autorizar es una nota de<br>crédito (203 o 208) el tipo de<br>comprobante asociado a<br>revertir debe ser 201, 202, 206<br>ó 207<br>Si el tipo de comprobante a autorizar es<br>una nota de débito (202 o 207) el tipo<br>de comprobante asociado a revertir<br>debe ser 203 ó 208|Rechaza|
|codigoTipoComprobante|815|Si está presente el dato adicional<br>código 22 en N (NO es una nota de<br>anulación), debe existir un<br>comprobante asociado del tipo 201 o<br>206.|Rechaza|
|codigoTipoComprobante<br>/ numeroPuntoVenta /<br>numeroComprobante /<br>cuit|816|Si el comprobante a autorizar es de<br>Anulación, el comprobante asociado<br>debe haber sido rechazado por el<br>comprador mediante el Sistema de<br>Regitro de Facturas Electrónicas de<br>Crédito MiPyME.|Rechaza|



164 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo**|**Código de**<br>**Observ.**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante<br>/ numeroPuntoVenta /<br>numeroComprobante /<br>cuit|817|Si el comprobante a autorizar NO es de<br>Anulación, el comprobante asociado<br>NO debe haber sido rechazado por el<br>comprador mediante el Sistema de<br>Regitro de Facturas Electrónicas de<br>Crédito MiPyME.|Rechaza|
|fechaEmision|818|Al autorizar un comprobante de<br>Factura Electrónica de Crédito MiPyME<br>(201, 202, 203, 206, 207, 208), debe<br>enviar el campo fechaEmision para el<br>comprobante asociado del tipo Remito|Rechaza|
|fechaEmision|819|La fecha de emisión del comprobante<br>asociado no puede ser posterior a la<br>fecha del comprobante a autorizar|Rechaza|
|fechaEmision|820|La fecha de emisión del comprobante<br>asociado informada no coincide con la<br>existente en nuestros registros|Rechaza|
|fechaEmision|821|La fecha de emisión de este<br>comprobante no puede ser anterior a<br>la factura asociada|Rechaza|
|codigoTipoComprobante<br>/ numeroPuntoVenta /<br>numeroComprobante /|822|El comprobante asociado no posee cuit<br>del receptor|Rechaza|
|cuit||||
|codigoTipoComprobante<br>/ numeroPuntoVenta /<br>numeroComprobante /<br>cuit|823|El comprobante asociado posee otro<br>cuit de receptor|Rechaza|
|fechaEmision|824|Si el punto de venta del comprobante<br>asociado NO es del tipo electrónico<br>debe informar la fecha de emisión|Rechaza|
|fechaEmision|825|Si el punto de venta del comprobante<br>asociado NO es del tipo electrónico la<br>fecha de emisión  no puede ser<br>posterior a la fecha de la autorización|Rechaza|



165 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo**|**Código de**<br>**Observ.**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|numeroDocumento/<br>codigoTipoDocumento/<br>condicionIVAReceptor|889|Si <numeroDocumento> es la<br>CUIT para Sujeto No Categorizado<br>(23000000000) y el<br><codigoTipoDocumento> es<br>distinto de B (6, 7 u 8) o si la<br><condicionIVAReceptor> no se<br>corresponde con Sujeto No<br>Categorizado|Rechaza|



###### **Validaciones NO Excluyentes** 

|**Campo**|**Código de**<br>**Observ.**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante|800|Deberá ser igual a 88 o 990 si el tipo de<br>comprobante cuya autorización se<br>solicita es igual a 1, 6 o 51<br>Deberá ser igual a 1, 2, 3, 88 o 990 si el<br>tipo de comprobante cuya autorización<br>se solicita es igual a 2 o 3.<br>Deberá ser igual a 6, 7, 8, 88 o 990 si el<br>tipo de comprobante cuya autorización<br>se solicita es igual a 7 u 8.<br>Deberá ser igual a 51, 52, 53, 88 o 990<br>si el tipo de comprobante cuya<br>autorización se solicita es igual a 52 o<br>53.<br>Deberá ser igual a 201, 202, 203, 88,<br>91, 990 o 995 si el tipo de comprobante<br>cuya autorización se solicita es igual a<br>202 o 203.<br>Deberá ser igual a 206, 207, 208, 88,<br>91, 990 o 995 si el tipo de comprobante<br>cuya autorización se solicita es igual a<br>207 u 208.|Observa|



166 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo**|**Código de**<br>**Observ.**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante<br>/ numeroPuntoVenta /<br>numeroComprobante|801|Si el punto de venta es del tipo<br>electrónico el comprobante<br>asociado<br><codigoTipoComprobante><br><numeroPuntoVenta><br><numeroComprobante> deberá<br>obrar en las bases del organismo.|Observa|
|numeroPuntoVenta|802|El tipo de punto de venta, en caso de<br>ser electrónico, deberá ser alguno de<br>los siguientes: RECE para aplicativo y<br>web services, Factura en Línea -<br>Responsable Inscripto, Factura en Línea<br>- Método Alternativo al RECE (límite de<br>100), Codificación de Productos - Web<br>services, Codificación de Productos -<br>Factura en Línea, CAEA - Fact. Elect.<br>(RECE) - RI IVA o CAEA - Codificación de<br>Productos.|Observa|
|codigoTipoComprobante<br>/ numeroPuntoVenta /<br>numeroComprobante /<br>cuit|805|El remito asociado deberá obrar en las<br>bases del organismo.|Observa|
|codigoTipoComprobante<br>/ numeroPuntoVenta /<br>numeroComprobante /<br>cuit|806|Si remito asociado corresponde a<br>tabaco de terceros, deberá estar en<br>estado Confirmado|Observa|
|codigoTipoComprobante<br>/ numeroPuntoVenta /<br>numeroComprobante /<br>cuit|807|El receptor del remito asociado deberá<br>conicidir con el receptor del<br>comprobante|Observa|
|arrayComprobantesAso<br>ciados|813|Para CUITS Emisoras y Receptoras<br>candidatas al Régimen de Factura<br>Electrónica de Crédito, al autorizar una<br>nota de débito o crédito de Factura<br>Electrónica (2, 3, 7, 8, 52, 53), debe<br>haber al menos un comprobante<br>asociado de Factura Electrónica (1, 2, 3,<br>6, 7, 8, 51, 52 o 53)|Observa|



167 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

###### **<periodoComprobantesAsociados>…</** **<u>periodoComprobantesAsociados></u>** 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|fechaDesde /<br>fechaHasta|2800|La fechaHasta debe ser posterior o<br>igual fechaDesde|Rechaza|
|fechaHasta /<br>fechaEmision|2801|La fechaHasta del<br>periodoComprobantesAsociados<br>debe ser anterior o igual a la fecha<br>de emisión del comprobante por el<br>cual se está solicitando la<br>autorización|Rechaza|



###### **Validaciones NO Excluyentes** 

|**Campo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|fechaDesde /<br>fechaHasta|2802|Si el comprobante a autorizar<br>incluye percepciones, el rango de<br>fecha informado debe<br>corresponder al mismo Mes/Año|Observa|



**<otroTributo>...</otroTributo>** de existir se realizaran las siguientes validaciones 

###### **Validaciones Excluyentes** 

|**Campo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigo|900|Valores permitidos: consultar método<br>_consultarTiposTributo_|Rechaza|
|descripcion|901|Opcional.  Debe informarse si <codigo> es<br>igual a 99.|Rechaza|



168 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

###### **<subtotalIVA>...</subtotalIVA>** de existir se realizaran las siguientes validaciones 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|codigo|1000|Valores permitidos: 4, 5, 6|Rechaza|
|codigo|1002|No se deberá repetir (no pueden<br>incluírse dos subtotales IVA con el<br>mismo código)|Rechaza|
|codigo|1003|Si existen uno o más ítems con<br>una determinada alícuota IVA,<br>deberá existir el correspondiente<br>subtotal IVA para dicha alícuota.<br>No se sebe incluír un subtotal IVA<br>si dicha alícuota no está presente<br>en al menos un ítem.|Rechaza|



169 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

###### **Validaciones No Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|importe|1001|Para comprobantes clase “A”:<br>Deberá coincidir con la sumatoria de<br>todos los <importeIVA> de <item> donde<br>la alícuota de IVA coincida con la<br>indicada, es decir, donde<br><codigoCondicionIVA> de <item> =<br><codigo> de <subtotalIVA>.<br>Para comprobantes clase “B”:<br>Deberá coincidir con la sumatoria de<br>todos los importes IVA calculados en base<br>al importe y alícuota IVA de <item><br>donde la alícuota de IVA coincida con la<br>indicada, es decir, donde<br><codigoCondicionIVA> de <item> =<br><codigo> de <subtotalIVA>.|Observa|
|||Margen de error:<br>Error relativo porcentual deberá ser <=<br>0.01% o el error absoluto <=0.01*<br>cantidad de ítems con igual código de<br>alícuota de IVA*||
|importe|1005|La suma de los subtotales de IVA no<br>puede ser negativa.|Observa|



170 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

###### **<item>...</item>** 

###### **Validaciones NO Excluyentes** 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoMtx|1104|Si <codigoMtx> no se corresponde con un<br>GTIN registrado, activo y vigente, el<br>comprobante quedara observado.|Observa|



###### **Validaciones Excluyentes** 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|unidadesMtx|1100|Es opcional si <codigoUnidadMedida> es 99<br>ó 97, para el resto de los casos es<br>obligatorio.|Rechaza|
|unidadesMtx|1101|De informarse deberá ser mayor o igual a 1<br>(uno)|Rechaza|
|unidadesMtx|1102|Longitud máxima 6 posiciones.|Rechaza|
|codigoMtx|1103|Es opcional si <codigoUnidadMedida> es 99<br>ó 97, para el resto de los casos es<br>obligatorio.|Rechaza|
|codigo|1105|Opcional. Longitud máxima 50 posiciones.|Rechaza|
|descripcion|1106|Cantidad máxima de caracteres permitidos<br>4000. Importante: no es necesario (ni<br>recomendable) completar con espacios.|Rechaza|
|cantidad|1107|No corresponde para<br><codigoUnidadMedida> igual a 99 o 97.<br>En otro caso es obligatorio.|Rechaza|
|codigoUnidad<br>Medida|1108|Debe ser alguno de los valores permitidos:<br>consultar método_consultarUnidadesMedida_|Rechaza|
|precioUnitario|1109|No corresponde para<br><codigoUnidadMedida> igual a 99 o 97.<br>En otro caso es obligatorio.|Rechaza|



171 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|importeBonific<br>acion|1110|No corresponde para<br><codigoUnidadMedida> igual a 99 o 97.<br>Es opcional para el resto de los casos.|Rechaza|
|codigoCondicio<br>nIVA|1111|Deberá coincidir con alguno de los valores<br>permitidos: consultar método<br>_consultarCondicionesIVA_|Rechaza|
|importeIVA|1112|Obligatorio para <codigoTipoComprobante><br>igual a 1, 2, 3, 51, 52 o 53.<br>No corresponde para<br><codigoTipoComprobante> igual a 6, 7 u 8.|Rechaza|
|unidadesMtx/<br>codigoMtx|1121|Si se informa el campo <unidadesMtx><br>entonces debe informarse el campo<br><codigoMtx> y viceversa.|Rechaza|



###### **Validaciones No Excluyentes** 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|importeBonific<br>acion|1114|De informarse deberá ser menor o igual a<br><precioUnitario>*<cantidad>|Observa|
|codigoCondicio<br>nIVA /<br><codigoUnidad<br>Medida>|1115|Si <codigoUnidadMedida> es 99 deberá<br>existir por lo menos otro item con igual<br><codigoCondicionIVA> y<br><codigoUnidadMedida> distinta a la<br>informada para este item.|Observa|



172 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|importeIVA|1116|Para <codigoTipoComprobante> igual a 1, 2,<br>3, 51, 52 o 53 y unidad de medida es<br>distinto a  95, 97 o 99 deberá ser igual<br>(<precioUnitario> * <cantidad><br>-<importeBonificación>) * alícuota de IVA<br>correspondiente.<br>Para <codigoTipoComprobante> igual a 1, 2,<br>3, 51, 52 o 53 y unidad de medida igual a<br>95 deberá ser igual a (-1) *<br>(<precioUnitario> * <cantidad> -<br><importeBonificacion>) * alícuota de IVA<br>correspondiente.<br>Para <codigoTipoComprobante> igual a 1, 2,<br>3, 51, 52 o 53 y unidad de medida igual a<br>97 o 99, deberá ser igual a<br><importeItem> - <importeItem> / (1 +<br>alícuota de IVA correspondiente).|Observa|
|importeIVA|1117|Si <codigoTipoComprobante> es igual a 1, 2<br>ó 3 y <codigoUnidadMedida> es 99, el valor<br>absoluto de la sumatoria de los importes<br>ingresados para este campo no puede<br>superar a la sumatoria de los importes<br><importeIVA> informado con la misma<br>alícuota.|Observa|
|importeIVA|1118|Si <codigoTipoComprobante> es igual a 1,<br>2, 3, 51, 52 o 53 y <codigoUnidadMedida><br>es:<br>- 99 deberá ser menor o igual a 0 (cero),<br>- 97 podrá ser menor, mayor o igual a 0<br>(cero).<br>- 95 deberá ser menor o igual a 0 (cero),<br>- Cualquier otro caso deberá ser mayor o<br>igual a 0 (cero)|Observa|



173 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|importeItem|1119|Si <codigoUnidadMedida> es:<br>- 99 deberá ser menor a 0 (cero),<br>- 97 podrá ser menor, mayor o igual a 0<br>(cero)<br>- 95 deberá ser menor a 0 (cero),<br>- Cualquier otro caso deberá ser mayor o<br>igual a 0 (cero).|Observa|
|||Si <codigoTipoComprobante> es igual a 1,<br>2, 3, 51, 52 o 53 y <codigoUnidadMedida><br>es distinto a 95, 97 ó 99 deberá ser igual a<br>(<precioUnitario> sin IVA *<cantidad><br>-<importeBonificacion>)*(1+alícuota).<br>Si <codigoTipoComprobante> es igual a 1,<br>2, 3, 51, 52 o 53 y <codigoUnidadMedida><br>es igual a 95 deberá ser igual a (-1) *<br>(<precioUnitario> sin IVA * <cantidad><br>-<importeBonificacion>)*(1+alícuota).||
|importeItem|1120|Si <codigoTipoComprobante> es igual a 6, 7<br>u 8 y <codigoUnidadMedida> es distinto a<br>95, 97 ó 99  deberá ser igual a<br>(<precioUnitario> con IVA * <cantidad> -<br><importeBonificacion>).<br>Si <codigoTipoComprobante> es igual a 6, 7<br>u 8  y <codigoUnidadMedida> es igual a 95<br>ser igual a (-1) * (<precioUnitario> con IVA<br>* <cantidad> - <importeBonificacion>).<br>En ambos casos el error relativo porcentual<br>deberá ser <= 0.01% o el error absoluto<br><=0.01*|Observa|
|importeIVA|1122|Si <codigoCondicionIVA> es igual a 1, 2, 3,<br>51, 52 o 53 entonces <importeIVA> deberá<br>ser igual a 0 (cero).|Observa|



174 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

###### **<datoAdicional>...</datoAdicional>** 

Los datos adicionales sólo deberán ser incluídos si el emisor pertenece al conjunto de emisores habilitado para usar datos adicionales (“Adicionales por R.G.”). En ese caso podrá incluír el o los datos adicionales que correspondan, especificando el tipo de dato adicional de acuerdo a la situación del emisor. El listado de tipos de datos adicionales se puede consultar con el método consultarTiposDatosAdicionales. 

Por ejemplo, si el emisor está incluído en el Régimen de Promoción Industrial, deberá incluír un dato adicional tipo 2. 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|t|920|Valores permitidos: consultar método<br>_consultarTiposDatosAdicionales_|Rechaza|
|t / c1…c6|922|Si <codigoTipoComprobante> es igual a<br>1, 2, 3, 6, 7, 8, 51, 52 o 53, sólo se<br>puede incluír un dato adicional con t =<br>2 (sólo se permite un id de proyecto por<br>comprobante)|Rechaza|
|t / c1…c6|925|Para el tipo de dato adicional 22,<br>Anulación, debe indicar en el campo c1<br>S (si) si es de anulación o N (no) si no<br>es de anulación|Rechaza|
|t / c1…c6|926|Para el tipo de dato adicional 21, CBU y<br>Alias del Emisor, el CBU informado en el<br>campo c1 no corresponde al Emisor<br>según nuestros registros|Rechaza|
|t / c1…c6|927|Si el tipo de Comprobante a autorizar<br>es 202, 203, 207 o 208, debe indicar el<br>dato adicional código 22, Anulación,<br>para indicar si este es un comprobante<br>de anulación o no|Rechaza|
|t / c1…c6|928|Si el tipo de Comprobante a autorizar<br>es 201 o 206, NO debe indicar el dato<br>adicional código 22, Anulación. No<br>corresponde a un comprobante Factura.|Rechaza|
|t / c1…c6|929|Si el tipo de Comprobante a autorizar<br>es 201 o 206, debe indicar el dato<br>adicional código 21, CBU y Alias emisor.|Rechaza|



175 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|t / c1…c6|930|Si el tipo de Comprobante a autorizar<br>es 202, 203, 207 o 208, NO debe<br>indicar el dato adicional código 21, CBU<br>y Alias emisor.|Rechaza|
|t / c1…c6|931|Para el tipo de dato adicional 21, 22 y<br>23, debe indicar el campo c1|Rechaza|
|t / c1…c6|932|Para el tipo de dato adicional 27,<br>Opción de Transferencia, las opciones<br>válidas son ADC para Agente de<br>Depósito Colectivo o SCA para Sistema<br>de Circulación Abierta|Rechaza|
|t / c1…c6|933|Si el tipo de Comprobante a autorizar<br>es 201 o 206, debe indicar el dato<br>adicional código 27, Opción de<br>Transferencia.|Rechaza|
|t / c1…c6|934|Si el tipo de Comprobante a autorizar<br>es 202, 203, 207 o 208, NO debe<br>indicar el dato adicional código 27,<br>Opción de Transferencia.|Rechaza|
|t / c1…c6|935|Si el tipo de Comprobante a autorizar<br>NO es 1, 2, 3, 201, 202, 203, NO debe<br>indicar el dato adicional código 5,<br>Cómputo IVA Crédito Fiscal.|Rechaza|
|t / c1…c6|936|Si el tipo de Comprobante a autorizar<br>es 1, 2, 3, 201, 202, 203, y se indica el<br>dato adicional código 5, se debera<br>indicar el campo c1 (Motivo de<br>Excepcion) de forma obligatoria.|Rechaza|
|t / c1…c6|937|Si el tipo de Comprobante a autorizar<br>es 1, 2, 3, 201, 202, 203, y se indica el<br>dato adicional código 5, y el campo el<br>campo c1 (Motivo de Excepcion) NO es<br>un numérico del 1 al 6.|Rechaza|
|t / c1…c6|938|Si el tipo de Comprobante a autorizar<br>es 1, 2, 3, 201, 202, 203, y se indica el<br>dato adicional código 5, y no se<br>deberán utilizar ninguno de los<br>restantes campos reservados a futuro<br>campos de c2 a c6.|Rechaza|



176 de 384 

Informar un Comprobante CAEA (informarComprobanteCAEA) 

###### **Validaciones No Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|t / c1…c6|921|Si t es igual a 2 (“Dato Adicional para<br>Empresas Promovidas”), en c1 se<br>deberá indicar el id de proyecto (el<br>mismo deberá corresponder a la cuit<br>emisora del comprobante) o cero (0) en<br>caso de que la actividad facturada no<br>esté alcanzada por el Régimen de<br>Promoción Industrial. Los campos c2 a<br>c6 no deberán informarse (reservados<br>para uso futuro)|Observa|
|t|923|Los tipos de dato adicional 21, 22 o 23<br>sólo corresponden a comprobantes de<br>Factura Electrónica de Crédito MiPyME|Observa|
|t / c1…c6|924|Para el tipo de dato adicional 21, los<br>campos c3 a c6 no deberán informarse<br>(reservados para uso futuro)<br>Para los tipos de dato adicional 22 o 23,<br>los campos c2 a c6 no deberán<br>informarse (reservados para uso futuro)|Observa|



177 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0184-00.png)


#### **Informar un Ajuste IVA CAEA (informarAjusteIVACAEA)** 

Este método permite informar para cada CAEA otorgado, los comprobantes de ajuste de IVA emitidos. Por cada comprobante de ajuste se enviará una solicitud, la cual será procesada por el WS pudiendo producirse alguna de las siguientes situaciones: 

- Supere todas las validaciones, la solicitud es aprobada. 

- No supere alguna de las validaciones excluyentes, la solicitud será rechazada. 

- No supere alguna de las validaciones no excluyentes, la solicitud es aprobada con observaciones. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0184-08.png)


178 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0185-01.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:informarAjusteIVACAEARequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
         <comprobanteCAEARequest>
```

179 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

```
            <codigoTipoComprobante>short</codigoTipoComprobante>
            <numeroPuntoVenta>NumeroPuntoVentaSimpleType</numeroPuntoVenta>
            <numeroComprobante>NumeroComprobanteSimpleType
                         </numeroComprobante>
            <fechaEmision>date</fechaEmision>
            <codigoTipoAutorizacion>CodigoTipoAutorizacionSimpleType
</codigoTipoAutorizacion>
            <codigoAutorizacion>long</codigoAutorizacion>
            <fechaVencimiento>date</fechaVencimiento>
            <codigoTipoDocumento>short</codigoTipoDocumento>
            <numeroDocumento>long</numeroDocumento>
<condicionIVAReceptor>short</condicionIVAReceptor>
            <importeGravado>ImporteTotalSimpleType</importeGravado>
            <importeNoGravado>ImporteTotalSimpleType</importeNoGravado>
            <importeExento>ImporteTotalSimpleType</importeExento>
            <importeSubtotal>ImporteTotalSimpleType</importeSubtotal>
            <importeOtrosTributos>ImporteTotalSimpleType
</importeOtrosTributos>
            <importeTotal>ImporteTotalSimpleType</importeTotal>
            <codigoMoneda>string</codigoMoneda>
            <cotizacionMoneda>decimal</cotizacionMoneda>
            <observaciones>string</observaciones>
            <codigoConcepto>short</codigoConcepto>
            <fechaServicioDesde>date</fechaServicioDesde>
            <fechaServicioHasta>date</fechaServicioHasta>
            <fechaVencimientoPago>date</fechaVencimientoPago>
            <fechaHoraGen>dateTime</fechaHoraGen>
            <arrayComprobantesAsociados>
               <comprobanteAsociado>
                  <codigoTipoComprobante>short</codigoTipoComprobante>
                  <numeroPuntoVenta>NumeroPuntoVentaSimpleType
</numeroPuntoVenta>
```

180 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

```
                  <numeroComprobante>NumeroComprobanteSimpleType
                                     </numeroComprobante>
                  <cuit>long</cuit>
                  <fechaEmision>date</fechaEmision>
               </comprobanteAsociado>
            </arrayComprobantesAsociados>
            <periodoComprobantesAsociados>
               <fechaDesde>date</fechaDesde>
               <fechaHasta>date</fechaHasta>
            </periodoComprobantesAsociados>
            <arrayOtrosTributos>
               <otroTributo>
                  <codigo>short</codigo>
                  <descripcion>string</descripcion>
                  <baseImponible>ImporteTotalSimpleType</baseImponible>
                  <importe>ImporteTotalSimpleType</importe>
               </otroTributo>
            </arrayOtrosTributos>
            <arrayItems>
               <item>
<unidadesMtx>int</unidadesMtx>
                  <codigoMtx>string</codigoMtx>
                  <codigo>string</codigo>
                  <descripcion>string</descripcion>
                  <cantidad>DecimalSimpleType</cantidad>
                  <codigoUnidadMedida>short</codigoUnidadMedida>
                  <precioUnitario>DecimalSimpleType</precioUnitario>
                  <importeBonificacion>DecimalSimpleType
</importeBonificacion>
                  <codigoCondicionIVA>short</codigoCondicionIVA>
                  <importeIVA>ImporteSubtotalSimpleType</importeIVA>
                  <importeItem>ImporteSubtotalSimpleType</importeItem>
```

181 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

```
               </item>
            </arrayItems>
            <arraySubtotalesIVA>
               <subtotalIVA>
                  <codigo>short</codigo>
                  <importe>ImporteTotalSimpleType</importe>
               </subtotalIVA>
            </arraySubtotalesIVA>
            <arrayDatosAdicionales>
               <datoAdicional>
                  <t>short</t>
                  <c1>string</c1>
                  <c2>string</c2>
                  <c3>string</c3>
                  <c4>string</c4>
                  <c5>string</c5>
                  <c6>string</c6>
               </datoAdicional>
            </arrayDatosAdicionales>
            <arrayActividades>
               <actividad>
                  <codigo>long</codigo>
               </actividad>
            </arrayActividades>
         </comprobanteCAEARequest>
      </ser:informarAjusteIVACAEARequest>
   </soapenv:Body>
</soapenv:Envelope>
```

182 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

###### Donde: 

###### **<authRequest>** es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente<br>representado|S|long|11|



183 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

**<comprobanteCAEARequest>** contiene los datos del comprobante. Es del tipo **<u>C  omprobanteType. IMPORTANTE: para mas detalles sobre éste y otros tipos de</u> datos consultar la Sección 3: “Definición de Tipos de Datos”** 

##### **Mensaje de Respuesta** 

**Esquema:** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0190-04.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0190-05.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
```

```
   <soapenv:Body>
```

184 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

```
      <ser:informarAjusteIVACAEAResponse>
         <resultado>ResultadoSimpleType</resultado>
         <fechaProceso>date</fechaProceso>
         <comprobanteCAEAResponse>
            <CAEA>long</CAEA>
            <codigoTipoComprobante>short</codigoTipoComprobante>
            <numeroPuntoVenta>NumeroPuntoVentaSimpleType</numeroPuntoVenta>
            <numeroComprobante>NumeroComprobanteSimpleType
</numeroComprobante>
         </comprobanteCAEAResponse>
         <arrayObservaciones>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayObservaciones>
         <arrayErrores>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayErrores>
         <evento>
            <codigo>short</codigo>
            <descripcion>string</descripcion>
         </evento>
      </ser:informarAjusteIVACAEAResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

185 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

###### Donde: 

**<informarAjusteIVACAEAResponse>** contiene el resultado del proceso informar un ajuste IVA CAEA. 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|A: Aprobado,<br>O: Observado,<br>R: Rechazado|S|ResultadoSimpleType|1|
|fechaProceso|Especifica la fecha de<br>proceso de la solicitud|S|date|--|
|comprobanteCAEAR<br>esponse|Existe si el resultado<br>es Aprobado.<br>Contiene los datos que<br>identifican al<br>comprobante y los<br>referentes a la<br>autorización.|N|ComprobanteCAEAResp<br>onseType|--|
|arrayObservaciones|Indica los motivos por<br>los cuales el<br>comprobante  fue<br>aceptado con<br>observaciones, en<br>caso de corresponder.|N|ArrayCodigosDescripcio<br>nesType|--|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla el o<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigosDescripcio<br>nesType|--|
|evento|Contiene, de existir,<br>un anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|--|



186 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

**<comprobanteCAEAResponse>** es del tipo **ComprobanteCAEAResponseType** 

###### **<comprobanteCAEAResponse>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|CAEA|CAEA asignado al<br>comprobante<br>autorizado.|S|long|14|
|codigoTipoComproba<br>nte|Tipo de<br>Comprobante|S|short|3|
|numeroPuntoVenta|Número del punto<br>de venta del<br>comprobante<br>informado|S|NumeroPuntoVentaSimp<br>leType|5|
|numeroComprobante|Número del<br>comprobante<br>informado|S|NumerocomprobanteSi<br>mpleType|8|



##### **Ejemplo para “Informar Ajuste IVA CAEA”** 

Ejemplo Nota Débito A 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:informarAjusteIVACAEARequest>
         <authRequest>
            <token>un string</token>
            <sign>un string</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
         <comprobanteCAEARequest>
            <codigoTipoComprobante>2</codigoTipoComprobante>
            <numeroPuntoVenta>1100</numeroPuntoVenta>
            <numeroComprobante>25</numeroComprobante>
```

187 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

```
            <fechaEmision>2011-01-31</fechaEmision>
            <codigoTipoAutorizacion>A</codigoTipoAutorizacion>
            <codigoAutorizacion>21024364479618</codigoAutorizacion>
            <codigoTipoDocumento>80</codigoTipoDocumento>
            <numeroDocumento>30000000007</numeroDocumento>
<condicionIVAReceptor>1</condicionIVAReceptor>
<importeSubtotal>0</importeSubtotal>
            <importeTotal>200</importeTotal>
            <codigoMoneda>DOL</codigoMoneda>
            <cotizacionMoneda>4</cotizacionMoneda>
            <codigoConcepto>1</codigoConcepto>
            <arrayComprobantesAsociados>
               <comprobanteAsociado>
                  <codigoTipoComprobante>1</codigoTipoComprobante>
                  <numeroPuntoVenta>1</numeroPuntoVenta>
                  <numeroComprobante>1</numeroComprobante>
               </comprobanteAsociado>
            </arrayComprobantesAsociados>
            <arrayItems>
               <item>
                  <unidadesMtx>1</unidadesMtx>
                  <codigoMtx>7790001001139</codigoMtx>
                  <codigo></codigo>
                  <descripcion>Nota de Débito - Ajuste de IVA</descripcion>
                  <codigoUnidadMedida>7</codigoUnidadMedida>
                  <codigoCondicionIVA>5</codigoCondicionIVA>
                  <importeIVA>100</importeIVA>
                  <importeItem>100</importeItem>
               </item>
               <item>
                  <unidadesMtx>1</unidadesMtx>
                  <codigoMtx>7790001001139</codigoMtx>
                  <codigo></codigo>
```

188 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

```
                  <descripcion>Nota de Débito - Ajuste de IVA</descripcion>
                  <codigoUnidadMedida>7</codigoUnidadMedida>
                  <codigoCondicionIVA>6</codigoCondicionIVA>
                  <importeIVA>100</importeIVA>
                  <importeItem>100</importeItem>
               </item>
            </arrayItems>
            <arraySubtotalesIVA>
               <subtotalIVA>
                  <codigo>5</codigo>
                  <importe>100</importe>
               </subtotalIVA>
               <subtotalIVA>
                  <codigo>6</codigo>
                  <importe>100</importe>
               </subtotalIVA>
            </arraySubtotalesIVA>
            <arrayActividades>
               <actividad>
                  <codigo>120010</codigo>
               </actividad>
               <actividad>
                  <codigo>463300</codigo>
               </actividad>
            </arrayActividades>
         </comprobanteCAEARequest>
      </ser:informarAjusteIVACAEARequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
```

189 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

```
   <soapenv:Body>
      <ns1:informarAjusteIVACAEAResponse
xmlns:ns1="http://impl.service.wsmtxca.afip.gob.ar/service/">
         <resultado>A</resultado>
         <fechaProceso>2011-02-26-02:00</fechaProceso>
         <comprobanteCAEAResponse>
            <CAEA>21024364479618</CAEA>
            <codigoTipoComprobante>2</codigoTipoComprobante>
            <numeroPuntoVenta>1100</numeroPuntoVenta>
            <numeroComprobante>25</numeroComprobante>
         </comprobanteCAEAResponse>
      </ns1:informarAjusteIVACAEAResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

Ejemplo Nota de Débito B 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:informarAjusteIVACAEARequest>
         <authRequest>
            <token>un string</token>
            <sign>un string</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
         <comprobanteCAEARequest>
            <codigoTipoComprobante>7</codigoTipoComprobante>
            <numeroPuntoVenta>1100</numeroPuntoVenta>
            <numeroComprobante>6</numeroComprobante>
            <fechaEmision>2011-01-31</fechaEmision>
            <codigoTipoAutorizacion>A</codigoTipoAutorizacion>
            <codigoAutorizacion>21024364479618</codigoAutorizacion>
```

190 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

```
            <codigoTipoDocumento>80</codigoTipoDocumento>
            <numeroDocumento>30000000007</numeroDocumento>
<condicionIVAReceptor>5</condicionIVAReceptor>
            <importeSubtotal>0</importeSubtotal>
            <importeTotal>200</importeTotal>
            <codigoMoneda>DOL</codigoMoneda>
            <cotizacionMoneda>4</cotizacionMoneda>
            <codigoConcepto>1</codigoConcepto>
            <arrayComprobantesAsociados>
               <comprobanteAsociado>
                  <codigoTipoComprobante>6</codigoTipoComprobante>
                  <numeroPuntoVenta>1</numeroPuntoVenta>
                  <numeroComprobante>1</numeroComprobante>
               </comprobanteAsociado>
            </arrayComprobantesAsociados>
            <arrayItems>
               <item>
                  <unidadesMtx>1</unidadesMtx>
                  <codigoMtx>7790001001139</codigoMtx>
                  <codigo></codigo>
                  <descripcion>Nota de Débito - Ajuste de IVA</descripcion>
                  <codigoUnidadMedida>7</codigoUnidadMedida>
                  <codigoCondicionIVA>5</codigoCondicionIVA>
                  <importeItem>100</importeItem>
               </item>
               <item>
                  <unidadesMtx>1</unidadesMtx>
                  <codigoMtx>7790001001139</codigoMtx>
                  <codigo></codigo>
                  <descripcion>Nota de Débito - Ajuste de IVA</descripcion>
                  <codigoUnidadMedida>7</codigoUnidadMedida>
                  <codigoCondicionIVA>6</codigoCondicionIVA>
                  <importeItem>100</importeItem>
```

191 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

```
               </item>
            </arrayItems>
            <arraySubtotalesIVA>
               <subtotalIVA>
                  <codigo>5</codigo>
                  <importe>100</importe>
               </subtotalIVA>
               <subtotalIVA>
                  <codigo>6</codigo>
                  <importe>100</importe>
               </subtotalIVA>
            </arraySubtotalesIVA>
            <arrayActividades>
               <actividad>
                  <codigo>120010</codigo>
               </actividad>
               <actividad>
                  <codigo>463300</codigo>
               </actividad>
            </arrayActividades>
         </comprobanteCAEARequest>
      </ser:informarAjusteIVACAEARequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
   <soapenv:Body>
      <ns1:informarAjusteIVACAEAResponse
xmlns:ns1="http://impl.service.wsmtxca.afip.gob.ar/service/">
         <resultado>A</resultado>
         <fechaProceso>2011-02-26-02:00</fechaProceso>
         <comprobanteCAEAResponse>
            <CAEA>21024364479618</CAEA>
```

192 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

```
            <codigoTipoComprobante>7</codigoTipoComprobante>
            <numeroPuntoVenta>1100</numeroPuntoVenta>
            <numeroComprobante>6</numeroComprobante>
         </comprobanteCAEAResponse>
      </ns1:informarAjusteIVACAEAResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

##### **Validaciones del Negocio** 

###### **<authRequest>...</authRequest>** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**No es**<br>**superada**|
|---|---|---|---|
|cuitRepresentada|10030|Debe estar empadronada en el régimen<br>de CAEA con estado activo o baja. Se<br>informa que esta validación quedará<br>fuera de vigencia a partir del<br>01/06/2026.|Rechaza|



###### **<comprobanteCAEARequest>…</comprobanteCAEARequest>** 

###### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigo / arrayActividades|165|Si ocurrió un error imprevisto al<br>momento de validar las<br>actividades a quedar asociadas al<br>comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Rechaza|
|condicionIVAReceptor/<br>fechaEmision|490|Si no se informa la condición de<br>IVA del Receptor (obligatoria) o<br>bien se informa un valor no<br>contemplado por el servicio. Ver<br>método<br>consultarCondicionesIVAReceptor|Rechaza|



193 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante|740|Valores permitidos:<br>2 - Nota de Débito A<br>3 - Nota de Crédito A<br>7 - Nota de Débito B<br>8 - Nota de Crédito B<br>52 - Nota de Débito A con<br>leyenda OPERACIÓN SUJETA A<br>RETENCIÓN<br>53 - Nota de Crédito A con<br>leyenda OPERACIÓN SUJETA A<br>RETENCIÓN|Rechaza|
|codigoTipoComprobante/<br>cuitRepresentada|740|El contribuyente no se encuentra<br>habilitado a emitir (según el tipo<br>de comprobante indicado)<br>comprobantes A, A con Leyenda<br>o A con leyenda OPERACIÓN<br>SUJETA A RETENCIÓN|Observa|
|numeroPuntoVenta|701|Debe ser del tipo habilitado para<br>CAEA - Codificación de Productos<br>- opción Factura con Detalle y no<br>debe estar bloqueado a la fecha<br>en que se emitió el comprobante.<br>Consultar método<br>_consultarPuntosVenta_o<br>_consultarPuntosVentaCAEA_|Rechaza|
|fechaEmision|702|Debe estar comprendida dentro<br>de la fecha desde y fecha hasta<br>de vigencia del CAEA|Rechaza|
|numeroPuntoVenta /<br>numeroComprobante /<br>codigoTipoComprobante|703|El número de comprobante<br>informado debe ser mayor en 1<br>al último informado para igual<br>punto de venta y tipo de<br>comprobante.<br>De no existir comprobante<br>informado para igual punto de<br>venta y codigoTipoComprobante,<br>el número de comprobante debe<br>ser igual a 1 (uno)|Rechaza|



194 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|fechaEmision /<br>numeroPuntoVenta /<br>numeroComprobante /<br>codigoTipoComprobante|704|La fecha de emisión del<br>comprobante debe ser mayor o<br>igual a la fecha del último<br>comprobante informado para<br>igual tipo de comprobante y<br>punto de venta.|Rechaza|
|codigoAutorizacion|705|Debe informarse y corresponder<br>a la CUIT|Rechaza|
|fecha en que se envía la<br>solicitud|706|Debe ser mayor a la fecha de<br>entrada en vigencia del CAEA<br><fechaDesde>|Rechaza|
|codigoTipoDocumento /<br>numeroDocumento|707|Si se informa uno de los campos<br>debe informarse el otro.|Rechaza|
|CAEA /<br>numeroPuntoVenta|709|La fecha de alta del<br>numeroPuntoVenta debe ser<br>menor o igual a la fechaHasta de<br>la vigencia del CAEA que posee<br>el comprobante que se está<br>informando.|Rechaza|
|codigoConcepto|713|Deberá ser igual a alguno de los<br>siguientes valores:<br>1 – Productos<br>2 – Servicios<br>3 – Productos y Servicios|Rechaza|
|arraySubtotalesIVA|715|Opcional. Debe informarse si<br>algún ítem tiene<br><codigoCondicionIVA> igual a 4,<br>5 ó 6.|Rechaza|
|codigoTipoDocumento /<br>numeroDocumento|718|Opcionales.<br>Deberá informarse en los<br>siguientes casos:<br>- cuando<br><codigoTipoComprobante> es<br>igual a 1, 2, 3, 51, 52, 53,<br>201, 202, 203, 205, 206 o<br>207.<br>-cuando<br><codigoTipoComprobante> es<br>igual a 6, 7 u 8 y el importe<br>total del comprobante<br><importeTotal> es mayor ó<br>igual almonto en pesos<br>resultante según RG4444.|Rechaza|



195 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoAutorizacion|731|Opcional. Si se informa debe<br>informarse “A” (sin comillas)|Rechaza|
|fechaVencimiento|732|Opcional. Si se informa debe<br>coincidir con la Fecha Hasta del<br>CAEA informado|Rechaza|
|codigoTipoDocumento|733|Si <codigoTipoComprobante> es<br>igual a 1, 2, 3, 51, 52 o 53<br><codigoTipoDocumento> deberá<br>ser igual a 80 (CUIT)|Rechaza|
|codigoTipoDocumento|736|Deberá ser igual a alguno de los<br>valores permitidos. Consultar<br>método<br>_consultarTiposDocumento_|Rechaza|
|numeroPuntoVenta /<br>codigoTipoComprobante|739|Los informes de comprobantes<br>para un mismo punto de venta y<br>tipo de comprobante deben ser<br>enviados en forma sincrónica: si<br>el WS recibe una nueva solicitud<br>para un punto de venta y tipo de<br>comprobante dado mientras la<br>anterior está siendo procesada,<br>la nueva solicitud será rechazada|Rechaza|
|importeGravado|741|No debe informarse|Rechaza|
|importeNoGravado|742|No debe informarse|Rechaza|
|importeExento|743|No debe informarse|Rechaza|
|importeSubtotal|744|Deberá informarse en 0 (cero)|Rechaza|
|importeOtrosTributos|745|No debe informarse|Rechaza|
|arrayOtrosTributos|746|No debe informarse|Rechaza|
|arrayCompradores|753|Grupo de compradores no<br>habilitado para el método|Rechaza|
|numeroPuntoVenta /<br>fechaHoraGen|754|La fecha/hora de generación es<br>obligatoria para comprobantes<br>CAEA por contingencia (no se<br>informó el campo fecha/hora<br>generación y el punto de venta<br>es del tipo CAEA por<br>Contingencia). A partir del<br>01/08/2026 sera obligatoria para<br>comprobantes CAEA sin<br>distinción del tipo de punto de<br>venta (por Contingencia o no)|Rechaza|



196 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoDocumento/<br>numeroDocumento/<br>codigoTipoComprobante|886|Si <codigoTipoDocumento> es<br>igual a 80 (CUIT), se debe<br>validar que el número ingresado<br>esté registrado en el padrón del<br>Organismo y se encuentre en<br>estado activo para dicho tipo de<br>documento.<br>Esta validación aplica para<br>comprobantes:<br>-<br>Comprobantes Clase A<br>-<br>Comprobantes Clase B.<br>Donde<br><numeroDocumento> es<br>distinto de la CUIT de<br>Sujeto No Categorizado y<br>no sea una CUIT Pais, y el<br><importeTotal> del<br>comprobante (pesificado<br>al tipo de cambio<br>informado en caso de<br>moneda extranjera) sea<br>igual o mayor a<br>$10.000.000.|Rechaza|



###### **Validaciones NO Excluyentes** 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoDocumento /<br>numeroDocumento|141|Si <codigoTipoDocumento> es igual a<br>80 (CUIT) y el <numeroDocumento> del<br>receptor/comprador fue inactivado o<br>invalidado.|Observa|
|codigoTipoDocumento /<br>numeroDocumento|143|Si <codigoTipoDocumento> es igual a<br>80 (CUIT) y el <numeroDocumento> del<br>receptor/comprador fue limitada por<br>haber sido caracterizada como sujeto<br>no confiable en materia de Seguridad<br>Social.|Observa|



197 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoDocumento /<br>numeroDocumento|145|Si <codigoTipoDocumento> es igual a<br>80 (CUIT) y el <numeroDocumento> del<br>receptor/comprador fue limitada por<br>haber sido marcada como Apocrifa.|Observa|
|numeroDocumento|148|Si el <numeroDocumento> del<br>receptor/comprador se encuentra<br>marcada como fallecido y no está<br>marcado como sucesión indivisa.|Observa|
|codigo / arrayActividades|466|Si <codigo> se encuentra mas de<br>una vez en el array de actividades<br>(no admite repetidos). Ver el<br>Anexo de Rubros de Actividades y<br>Remitos|Observa|
|codigo / arrayActividades|467|Si <codigo> no se encuentra entre<br>las actividades vigentes para la<br>cuit representada. Ver elAnexo de<br>Rubros de Actividades y Remitos|Observa|
|codigo / arrayActividades|468|Si <codigo> se encuentra asociado<br>a un conjunto de actividades de un<br>“rubro” y se encontraron otros<br><codigo> dentro del array que se<br>encuentran asociados a otro<br>conjunto de un “rubro” distinto.<br>Ver elAnexo de Rubros de<br>Actividades y Remitos|Observa|
|codigoTipoComprobante<br>/<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>fechaEmision /<br>arrayComprobantesAsoci<br>ados|470|Si ocurrio un error imprevisto al<br>validar los comprobantes<br>asociados que sean de tipo remito<br>(88, 990, 91, 995, 997, 993, 994).<br>Ver elAnexo de Rubros de<br>Actividades y Remitos|Observa|



198 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante<br>/<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>fechaEmision /<br>arrayComprobantesAsoci<br>ados|471|Si el comprobante asociado es del<br>tipo remito (88, 990, 91, 995, 997,<br>993, 994), y no fue encontrado en<br>los registros de ARCA, o bien fue<br>encontrado, pero la información<br>asociada al mismo no es la<br>esperada. Ver elAnexo de Rubros<br>de Actividades y Remitos|Observa|
|codigoTipoComprobante<br>/<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>fechaEmision /<br>arrayComprobantesAsoci<br>ados|472|Si el comprobante asociado es del<br>tipo remito (88, 990, 91, 995, 997,<br>993, 994), y fue encontrado en los<br>registros de ARCA, pero el mismo<br>se encuentra en un estado<br>inválido. Dichos estados varian<br>según el tipo de remito del que se<br>trate. Ver elAnexo de Rubros de<br>Actividades y Remitos|Observa|
|numeroDocumento /<br>arrayComprobantesAsoci<br>ados|473|Si el comprobante asociado es del<br>tipo remito (91, 995, 997, 993,<br>994), y fue encontrado en los<br>registros de ARCA, pero la cuit del<br>receptor de dicho remito no<br>coincide con la cuit del receptor del<br>comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Observa|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados<br>codigo / arrayActividades|475|Si el conjunto de códigos indicados<br>en el Array de Actividades<br>identifican el comprobante como<br>perteneciente al rubro “Compra y<br>Venta de Carne” y el tipo de<br>comprobante asociado es remito,<br>pero el mismo no es carnico (88,<br>990, 91, 997, 993, 994), se<br>observara el comprobante. Ver el<br>Anexo de Rubros de Actividades y<br>Remitos|Observa|



199 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados<br>codigo / arrayActividades|476|Si el conjunto de códigos indicados<br>en el Array de Actividades<br>identifican el comprobante como<br>perteneciente al rubro “Tabaco<br>Acondicionado” o “Tabaco en<br>Hebras” y el tipo de comprobante<br>asociado es remito, pero el mismo<br>no es Tabaco Acondicionado o<br>Tabaco en Hebras (91, 997, 993,<br>994, 995), se observara el<br>comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Observa|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados<br>codigo / arrayActividades|477|Si el conjunto de códigos indicados<br>en el Array de Actividades<br>identifican el comprobante como<br>perteneciente al rubro “Tabaco<br>Acondicionado” y el tipo de<br>comprobante asociado es remito,<br>pero el mismo no es Tabaco<br>Acondicionado (990, 91, 997, 993,<br>994, 995), se observara el<br>comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Observa|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados<br>codigo / arrayActividades|478|Si el conjunto de códigos indicados<br>en el Array de Actividades<br>identifican el comprobante como<br>perteneciente al rubro “Tabaco en<br>Hebras” y el tipo de comprobante<br>asociado es remito, pero el mismo<br>no es Tabaco en Hebras (88, 91,<br>997, 993, 994, 995), se observara<br>el comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Observa|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados<br>codigo / arrayActividades|480|Si el conjunto de códigos indicados<br>en el Array de Actividades<br>identifican el comprobante como<br>perteneciente al rubro “Harina” y<br>el tipo de comprobante asociado es<br>remito, pero el mismo no es<br>Harina (88, 91, 997, 995), se<br>observara el comprobante. Ver el<br>Anexo de Rubros de Actividades y<br>Remitos|Observa|



200 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados<br>codigo / arrayActividades|481|Si el conjunto de códigos indicados<br>en el Array de Actividades<br>identifican el comprobante como<br>perteneciente al rubro “Harina” y<br>no se especifico ningún Remito del<br>tipo Harina (993 y 994), se<br>observara el comprobante. Ver el<br>Anexo de Rubros de Actividades y<br>Remitos|Observa|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados<br>codigo / arrayActividades|482|Si el conjunto de códigos indicados<br>en el Array de Actividades<br>identifican el comprobante como<br>perteneciente al rubro “Compra y<br>Venta de Carne” y no se especifico<br>ningún Remito del tipo Carnico<br>(995), se observara el<br>comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Observa|
|codigoConcepto /<br>arrayComprobantesAsoci<br>ados|483|Los códigos de concepto<br>permitidos para asociar Remitos<br>Cárnicos (995) al Comprobante<br>son 1 – Productos y 3 – Productos<br>y Servicios|Observa|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados<br>arrayActividades|484|Si no se especifican actividades, y<br>el Remito a Asociar es un Remito<br>Sectorial (88, 990, 993, 994, 995,<br>997), se observara el<br>comprobante. Ver elAnexo de<br>Rubros de Actividades y Remitos|Observa|
|codigoTipoComprobante<br>/<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>fechaEmision /<br>arrayComprobantesAsoci<br>ados|485|Si el comprobante asociado es del<br>tipo remito (88, 990, 91, 995, 997,<br>993, 994), y fue encontrado en los<br>registros de ARCA, pero se<br>encuentra marcado como de<br>exportación, mientras que el<br>presente servicio solo acepta<br>Remitos para el Mercado. Ver el<br>Anexo de Rubros de Actividades y<br>Remitos|Observa|



201 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante<br>/<br>numeroPuntoVenta /<br>numeroComprobante /<br>cuit /<br>arrayComprobantesAsoci<br>ados|486|Si el comprobante asociado es del<br>tipo remito (88, 990, 91, 995, 997,<br>993, 994), y ya fue declarado una<br>vez en el array de comprobantes<br>asociados. Ver elAnexo de Rubros<br>de Actividades y Remitos|Observa|
|condicionIVAReceptor/<br>codigoTipoComprobante/<br>fechaEmision|491|Si se informa una combinación<br>invalida de Condición de IVA del<br>Receptor y Tipo de Comprobante.<br>Ver método<br>consultarCondicionesIVAReceptor|Observa|
|codigoTipoDocumento /<br>numeroDocumento|708|Si <codigoTipoDocumento> es<br>igual a 80, 86 o 87,<br><numeroDocumento> debe ser<br>válido y activo, excepto para<br><codigoTipoComprobante> 6, 7 u<br>8, <codigoTipoDocumento> 80 y<br><numeroDocumento> igual a<br>23000000000.|Observa|
|codigoAutorizacion|717|No debe estar informado como<br>CAEA No utilizado|Observa|
|importeTotal|747|Debe ser igual a la sumatoria de<br><subtotalIVA><importe> (dentro<br>del arraySubtotalesIVA).|Observa|
|codigoMoneda|710|Deberá ser igual a alguno de los<br>valores permitidos. Consultar<br>método_consultarMonedas_|Rechaza|
|cancelaEnMismaMonedaE<br>xtranjera|122|En caso de enviar la marca de que<br>el pago del comprobante se realiza<br>en la misma moneda extranjera<br>para comprobantes que no sean<br>facturas. Unicamente se puede<br>utilizar con los códigos habilitados<br>(1,6,51,201,206)|Observa|
|cotizacionMoneda|182|No podrá ser inferior al 2% ni<br>superior en un 400% del que<br>suministra ARCA como orientativo<br>de acuerdo a la cotización oficial|Observa|



202 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|cotizacionMoneda|726|Debe ser igual a 1 (uno) si<br><codigoMoneda> es igual a PES|Observa|
|cancelaEnMismaMonedaE<br>xtranjera|174|En caso de enviar un valor inválido<br>para la marca de que el pago de la<br>factura se realiza en la misma<br>moneda extranjera. Los valores<br>válidos son S, N o vacío|Observa|
|codigoMoneda/<br>cancelaEnMismaMonedaE<br>xtranjera|175|En caso de enviar la marca de que<br>el pago de la factura se realiza en<br>la misma moneda extranjera y<br>enviar como código de moneda el<br>Peso Argentino|Observa|
|codigoMoneda/<br>cotizacionMoneda/<br>cancelaEnMismaMonedaE<br>xtranjera|181|En caso de enviar la marca de que<br>el pago de la factura se realiza en<br>la misma moneda extranjera, que<br>codigoMoneda es del grupo de<br>monedas con cotización del Banco<br>de la Nación Argentina (verAnexo<br>Monedas BNA<br>), que haya<br>cotización y que la misma no<br>coincida exactamente con el valor<br>enviado en el campo<br>cotizacionMoneda. En cuyo caso se<br>podrá omitir el mismo para que la<br>cotización de la factura sea la<br>obtenida de los registros de ARCA|Observa|
|cotizacionMoneda|194|El campo es obligatorio a<br>excepción de los casos para los<br>cuales se envia el campo<br>cancelaEnMismaMonedaExtranjera<br>y se puede obtener la cotizacion<br>asociada al codigoMoneda si esta<br>es del grupo de monedas del<br>Banco de la Nación Argentina (ver<br>Anexo Monedas BNA<br>)|Rechaza|
|cotizacionMoneda|195|No es posible indicar una<br>cotización negativa|Rechaza|
|importeTotal|748|Debe ser igual a la sumatoria de la<br>totalidad de los campos<br><importeItem>.|Observa|
|fechaServicioDesde|727|Debe informarse solo si<br><codigoConcepto> es igual a 2 ó<br>3. En otro caso no corresponde.|Observa|
|fechaServicioHasta|728|Debe informarse solo si<br><codigoConcepto> es igual a 2 ó<br>3. En otro caso no corresponde.|Observa|



203 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|fechaVencimientoPago|729|Debe informarse solo si<br><codigoConcepto> es igual a 2 ó<br>3. En otro caso no corresponde.|Observa|
|fechaVencimientoPago /<br>fechaEmision|730|La fecha de vencimiento de pago<br>debe ser mayor o igual a la fecha<br>de emisión.|Observa|
|codigoTipoDocumento /<br>numeroDocumento|734|Si <codigoTipoComprobante> es<br>igual a 1, 2, 3, 51, 52 o 53, la<br>CUIT del receptor debe<br>encontrarse activa en IVAo en<br>monotributo.|Observa|
|numeroDocumento|735|El Receptor no puede ser igual al<br>Emisor|Observa|
|fechaServicioDesde /<br>fechaServicioHasta|737|La Fecha de Servicio desde debe<br>ser menor o igual a la Fecha de<br>Servicio Hasta|Observa|
|numeroDocumento|738|Si <codigoTipoComprobante> es<br>igual a 1, 2, 3, 51, 52 o 53 y<br><codigoTipoDocumento> es igual<br>a 80 (CUIT), dicha CUIT deberá<br>encontrarse activa en el Sistema<br>Registral|Observa|
|cuitRepresentada /<br>fechaEmision|750|Debe estar dado de alta en el<br>Impuesto al Valor Agregado al<br>momento de la fecha de emisión<br>del comprobante|Observa|
|cuitRepresentada /<br>codigoTipoComprobante /<br>fechaEmision|751|Debe encontrarse habilitado a<br>comprobantes clase 'A' a la fecha<br>de emisión del comprobante|Observa|
|numeroPuntoVenta /<br>fechaHoraGen|755|La fecha/hora de generación solo<br>debe informarse para<br>comprobantes CAEA por<br>contingencia (se informó el campo<br>fecha/hora generación pero el<br>punto de venta no es del tipo<br>CAEA por Contingencia). Se<br>informa que esta validación<br>quedará fuera de vigencia a partir<br>del 31/07/2026, siendo absorbida<br>por las condiciones de la validación<br>**_754_**.|Observa|



204 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|numeroPuntoVenta /<br>fechaHoraGen /<br>fechaEmision /<br>codigoConcepto|756|Para comprobantes CAEA por<br>contingencia: si se indica<br><codigoConcepto> igual a 1, la<br>fecha de emisión del comprobante<br>puede ser hasta 5 días anteriores o<br>posteriores respecto de la fecha de<br>generación, pero sin extenderse al<br>mes siguiente;<br>si se indica <codigoConcepto><br>igual a 2 ó 3 puede ser hasta 10<br>días anteriores o posteriores a la<br>fecha de generación|Observa|
|codigoTipoComprobante<br>/<br>periodoComprobantesAso<br>ciados|777|Si <codigoTipoComprobante> es<br>igual a 202, 203, 207 ó 208<br>perteneciente a Factura de Crédito<br>Electrónica no corresponde<br>informar un periodo de<br>comprobantes asociados.|Rechaza|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados /<br>periodoComprobantesAso<br>ciados|778|Si <codigoTipoComprobante> es<br>igual a 2, 3, 7, 8, 52 ó 53. Falta<br>informar comprobante/s<br>asociado/s puntual del tipo factura,<br>nota de debito o nota de crédito<br>válido/s o informar un período de<br>comprobantes asociados válido|Rechaza|
|codigoTipoComprobante<br>/<br>arrayComprobantesAsoci<br>ados /<br>periodoComprobantesAso<br>ciados|779|Si <codigoTipoComprobante> es<br>igual a 2, 3, 7, 8, 52 ó 53.<br>No debe informar un período de<br>comprobantes asociados cuando<br>informa comprobante/s asociado/s<br>puntual del tipo factura, nota de<br>debito o nota de crédito|Rechaza|
|codigoTipoComprobante<br>/<br>periodoComprobantesAso<br>ciados|780|Si <codigoTipoComprobante> es<br>igual a 1, 2, 51, 201 ó 206<br>correspondientes a Facturas no<br>corresponde informar un periodo<br>de comprobantes asociados.|Rechaza|
|codigoTipoDocumento /<br>numeroDocumento|782|Si <codigoTipoComprobante> es<br>igual a 1, 2, 3, 51, 52 ó 53 la CUIT<br>del receptor es activa en<br>monotributo|Observa|



205 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|cuitRepresentada|784|Si <cuitRepresentada> tiene<br>pendiente de presentación el<br>formulario de habilitación de<br>comprobantes o su fecha de<br>presentación es anterior a tu alta<br>en IVA|Observa|
|numeroDocumento|786|Si <numeroDocumento> es<br>inexistente en el padron del<br>Organismo|Observa|
|codigoTipoComprobante/<br>arrayComprobantesAsoci<br>ados/importeTotal|792|Siendo <codigoTipoComprobante><br>una Nota de Crédito (3, 8, 53, 203<br>y 208), si la sumatoria de los<br>importes totales de los elementos<br>del array<br><arrayComprobantesAsociados><br>(sin incluir Remitos) supera el<br><importeTotal> de la Nota de<br>Crédito|Observa|



###### **<comprobanteAsociado>…</comprobanteAsociado>** 

###### **Validaciones Excluyentes** 

206 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

|**Campo**|**Código de**<br>**Observ.**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante|803|El comprobante asociado podrá<br>ser:<br>1 – Factura A<br>2 – Nota de Débito A<br>3 – Nota de Crédito A<br>6 – Factura B<br>7 – Nota de Débito B<br>8 – Nota de Crédito B<br>51 – Factura A con leyenda<br>OPERACIÓN SUJETA A RETENCIÓN<br>52 – Nota de Débito A con leyenda<br>OPERACIÓN SUJETA A RETENCIÓN<br>53 – Nota de Crédito A con<br>leyenda OPERACIÓN SUJETA A<br>RETENCIÓN<br>91 – Remito Papel<br>88 – Remito Electrónico de Tabaco<br>Acondicionado<br>990 – Remito Electrónico de Tabaco en<br>Hebras<br>993 – Remito Electrónico de Harina en<br>Camion<br>994 – Remito Electrónico de Harina en<br>Tren<br>995 – Remito Electrónico de Carne<br>997 – Remito Electrónico Azucar<br>Mercado Interno|Rechaza|
|||Consultar método<br>_consultarTiposComprobante_||
|fechaEmision|820|La fecha de emisión del<br>comprobante asociado informada<br>no coincide con la existente en<br>nuestros registros|Rechaza|



207 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

|**Campo**|**Código de**<br>**Observ.**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|fechaEmision|821|La fecha de emisión de este<br>comprobante no puede ser<br>anterior a la factura asociada|Rechaza|
|codigoTipoComprobante<br>/ numeroPuntoVenta /<br>numeroComprobante /<br>cuit|822|El comprobante asociado no posee<br>cuit del receptor|Rechaza|
|codigoTipoComprobante<br>/ numeroPuntoVenta /<br>numeroComprobante /<br>cuit|823|El comprobante asociado posee<br>otro cuit de receptor|Rechaza|
|fechaEmision|824|Si el punto de venta del<br>comprobante asociado NO es del<br>tipo electrónico debe informar la<br>fecha de emisión|Rechaza|
|fechaEmision|825|Si el punto de venta del<br>comprobante asociado NO es del<br>tipo electrónico la fecha de emisión<br>no puede ser posterior a la fecha<br>de la autorización|Rechaza|
|numeroDocumento/<br>codigoTipoDocumento/<br>condicionIVAReceptor|889|Si <numeroDocumento> es la<br>CUIT para Sujeto No Categorizado<br>(23000000000) y el<br><codigoTipoDocumento> es<br>distinto de B (6, 7 u 8) o si la<br><condicionIVAReceptor> no se<br>corresponde con Sujeto No<br>Categorizado|Rechaza|



208 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

###### **Validaciones NO Excluyentes** 

|**Campo**|**Código de**<br>**Observ.**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante|800|Deberá ser igual a  88 o 990 si el tipo de<br>comprobante cuya autorización se<br>solicita es igual a 1, 6 o 51<br>Deberá ser igual a 1, 2, 3, 88 o 990 si el<br>tipo de comprobante cuya autorización<br>se solicita es igual a 2 o 3.<br>Deberá ser igual a 6, 7, 8, 88 o 990 si el<br>tipo de comprobante cuya autorización<br>se solicita es igual a 7 u 8.<br>Deberá ser igual a 51, 52, 53, 88 o 990<br>si el tipo de comprobante cuya<br>autorización se solicita es igual a 52 o<br>53.|Observa|
|codigoTipoComprobante<br>/ numeroPuntoVenta /<br>numeroComprobante|801|Si el punto de venta es del tipo<br>electrónico el comprobante<br>asociado<br><codigoTipoComprobante><br><numeroPuntoVenta><br><numeroComprobante> deberá<br>obrar en las bases del organismo.|Observa|
|numeroPuntoVenta|802|El tipo de punto de venta, en caso de<br>ser electrónico, deberá ser alguno de<br>los siguientes: RECE para aplicativo y<br>web services, Factura en Línea -<br>Responsable Inscripto, Factura en Línea<br>- Método Alternativo al RECE (límite de<br>100), Codificación de Productos - Web<br>services, Codificación de Productos -<br>Factura en Línea, CAEA - Fact. Elect.<br>(RECE) - RI IVA o CAEA - Codificación de<br>Productos.|Observa|



209 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

###### **<periodoComprobantesAsociados>…</** **<u>periodoComprobantesAsociados></u>** 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|fechaDesde /<br>fechaHasta|2800|La fechaHasta debe ser posterior o<br>igual fechaDesde|Rechaza|
|fechaHasta /<br>fechaEmision|2801|La fechaHasta del<br>periodoComprobantesAsociados<br>debe ser anterior o igual a la fecha<br>de emisión del comprobante por el<br>cual se está solicitando la<br>autorización|Rechaza|



###### **Validaciones NO Excluyentes** 

|**Campo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|fechaDesde /<br>fechaHasta|2802|Si el comprobante a autorizar<br>incluye percepciones, el rango de<br>fecha informado debe<br>corresponder al mismo Mes/Año|Observa|



###### **<subtotalIVA>...</subtotalIVA>** de existir se realizaran las siguientes validaciones 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|codigo|1000|Valores permitidos: 4, 5, 6|Rechaza|
|codigo|1002|No se deberá repetir (no pueden<br>incluírse dos subtotales IVA con el<br>mismo código)|Rechaza|



210 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|codigo|1003|Si existen uno o más ítems con<br>una determinada alícuota IVA,<br>deberá existir el correspondiente<br>subtotal IVA para dicha alícuota.<br>No se sebe incluír un subtotal IVA<br>si dicha alícuota no está presente<br>en al menos un ítem.|Rechaza|



###### **Validaciones No Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|importe|1004|Deberá coincidir con la sumatoria de<br>todos los <importeItem> de <item><br>donde la alícuota de IVA coincida con la<br>indicada, es decir, donde<br><codigoCondicionIVA> de <item> =<br><codigo> de <subtotalIVA>.|Observa|
|importe|1005|La suma de los subtotales de IVA no<br>puede ser negativa.|Observa|



###### **<item>...</item>** 

###### **Validaciones Excluyentes** 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|unidadesMtx|1123|Deberá informarse 1 (uno).|Rechaza|
|codigoMtx|1124|Deberá informarse el código<br>7790001001139|Rechaza|
|codigo|1105|Opcional. Longitud máxima 50 posiciones.|Rechaza|
|descripcion|1106|Cantidad máxima de caracteres permitidos<br>4000. Importante: no es necesario (ni<br>recomendable) completar con espacios.|Rechaza|
|cantidad|1125|No debe informarse|Rechaza|
|codigoUnidad<br>Medida|1126|Deberá informarse el código 7 - unidades|Rechaza|



211 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|precioUnitario|1127|No debe informarse|Rechaza|
|importeBonific<br>acion|1128|No debe informarse|Rechaza|
|codigoCondicio<br>nIVA|1129|Deberá coincidir con alguno de los<br>siguientes valores permitidos: 4, 5 o 6|Rechaza|
|importeIVA|1112|Obligatorio para <codigoTipoComprobante><br>igual a 1, 2, 3, 51, 52 o 53. No corresponde<br>para <codigoTipoComprobante> igual a 6,<br>7 u 8.|Rechaza|
|importeIVA|1130|Para <codigoTipoComprobante> igual a 2,<br>3, 52 o 53 deberá ser igual a<br><importeItem>|Rechaza|
|importeIVA|1131|Si <codigoTipoComprobante> es igual a 2,<br>3, 52 o 53 deberá ser mayor a 0 (cero).|Rechaza|
|importeItem|1132|Deberá ser mayor a 0 (cero)|Rechaza|



###### **<datoAdicional>...</datoAdicional>** 

Los datos adicionales sólo deberán ser incluídos si el emisor pertenece al conjunto de emisores habilitado para usar datos adicionales (“Adicionales por R.G.”). En ese caso podrá incluír el o los datos adicionales que correspondan, especificando el tipo de dato adicional de acuerdo a la situación del emisor. El listado de tipos de datos adicionales se puede consultar con el método consultarTiposDatosAdicionales. 

Por ejemplo, si el emisor está incluído en el Régimen de Promoción Industrial, deberá incluír un dato adicional tipo 2. 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|t|920|Valores permitidos: consultar método<br>_consultarTiposDatosAdicionales_|Rechaza|
|t / c1…c6|922|Sólo se puede incluír un dato adicional<br>con t = 2 (sólo se permite un id de<br>proyecto por comprobante)|Rechaza|



212 de 384 

Informar un Ajuste IVA CAEA (informarAjusteIVACAEA) 

###### **Validaciones No Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|t / c1…c6|921|Si t es igual a 2 (“Dato Adicional para<br>Empresas Promovidas”), en c1 se<br>deberá indicar el id de proyecto (el<br>mismo deberá corresponder a la cuit<br>emisora del comprobante) o cero (0) en<br>caso de que la actividad facturada no<br>esté alcanzada por el Régimen de<br>Promoción Industrial. Los campos c2 a<br>c6 no deberán informarse (reservados<br>para uso futuro)|Observa|



213 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0220-00.png)


#### **Informar un CAEA no utilizado (informarCAEANoUtilizado)** 

Este método permite informar un CAEA que no fue utilizado, es decir que ningún comprobante fue emitido con ese CAEA. Cabe aclarar que el CAEA no deberá ser utilizado en comprobantes que se emitan posteriormente. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0220-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0220-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:informarCAEANoUtilizadoRequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
         <CAEA>long</CAEA>
      </ser:informarCAEANoUtilizadoRequest>
   </soapenv:Body>
```

214 de 384 

Informar un CAEA no utilizado (informarCAEANoUtilizado) 

```
</soapenv:Envelope>
```

###### Donde: 

**<authRequest>** del tipo **AuthRequestType.** Contiene información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente<br>representado|S|long|11|



###### **<informarCAEANoUtilizadoRequest>** es del tipo **InformarCAEANoUtilizadoRequestType** 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|CAEA|Especifica el CAEA que se<br>informa como no utilizado.|S|long|14|



215 de 384 

Informar un CAEA no utilizado (informarCAEANoUtilizado) 

##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0222-03.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0222-04.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:informarCAEANoUtilizadoResponse>
         <resultado>ResultadoSimpleType</resultado>
         <fechaProceso>date</fechaProceso>
         <CAEA>long</CAEA>
         <arrayErrores>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayErrores>
         <evento>
            <codigo>short</codigo>
```

216 de 384 

Informar un CAEA no utilizado (informarCAEANoUtilizado) 

```
            <descripcion>string</descripcion>
         </evento>
      </ser:informarCAEANoUtilizadoResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

###### Donde: 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|**Long**<br>**(máx)**|
|---|---|---|---|---|
|resultado|Indica si la<br>solicitud fue:<br>A:Aprobada<br>R:Rechazada|S|ResultadoSimpleType|1|
|fechaProceso|Fecha de<br>procesamiento|S|date|--|
|CAEA|CAEA informado|S|long|14|
|arrayErrores|En caso de ser<br>rechazado indicará<br>los motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|--|
|evento|Contiene, de<br>existir, un anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|--|



##### **Ejemplo para “Informar un CAEA no utilizado”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
   <soapenv:Body>
      <ser:informarCAEANoUtilizadoRequest>
         <authRequest>
            <token>Un String</token>
            <sign>Un String</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
```

217 de 384 

Informar un CAEA no utilizado (informarCAEANoUtilizado) 

```
         </authRequest>
         <CAEA>12345678901234</CAEA>
      </ser:informarCAEANoUtilizadoRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
   <soapenv:Body>
      <ser:informarCAEANoUtilizadoResponse>
         <resultado>A</resultado>
         <fechaProceso>2010-12-10</fechaProceso>
         <CAEA>12345678901234</CAEA>
      </ser:informarCAEANoUtilizadoResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

##### **Validaciones del Negocio** 

###### **<authRequest>...</authRequest>** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**No es**<br>**superada**|
|---|---|---|---|
|cuitRepresentada|10030|Debe estar empadronada en el<br>régimen de CAEA con estado activo o<br>baja. Se informa que esta validación<br>quedará fuera de vigencia a partir del<br>01/06/2026.|Rechaza|



218 de 384 

Informar un CAEA no utilizado (informarCAEANoUtilizado) 

###### **<informarCAEANoUtilizadoRequest>...</informarCAEANoUtilizadoRequest>** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|CAEA|1200|Debe ser del tipo de código de<br>autorización CAEA|Rechaza|
|CAEA|1201|Debe corresponder a la CUIT indicada<br>en <cuitRepresentada>|Rechaza|
|CAEA|1202|No debe estar informado como<br>utilizado en algún comprobante|Rechaza|
|fecha de envío de<br>la solicitud|1203|La fecha de envío de la solicitud debe<br>ser mayor a la fecha de inicio de<br>vigencia del CAEA que se está<br>informando.|Rechaza|
|CAEA|1208|No debe estar informado como no<br>utilizado|Rechaza|



219 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0226-00.png)


#### **Informar un CAEA no utilizado para un Punto de Venta (informarCAEANoUtilizadoPtoVta)** 

Este método permite informar un CAEA que no fue utilizado para un Punto de Venta, es decir que ningún comprobante fue emitido con ese CAEA y ese Punto de Venta. Cabe aclarar que el CAEA y Punto de Venta indicados no deberán ser utilizados en comprobantes que se emitan posteriormente. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0226-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0226-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:informarCAEANoUtilizadoPtoVtaRequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
         <CAEA>long</CAEA>
         <numeroPuntoVenta>NumeroPuntoVentaSimpleType</numeroPuntoVenta>
      </ser:informarCAEANoUtilizadoPtoVtaRequest>
   </soapenv:Body>
```

220 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0227-00.png)


```
</soapenv:Envelope>
```

Donde: 

###### **<authRequest>** es del tipo **AuthRequestType.** Contiene información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente<br>representado|S|long|11|



###### **<informarCAEANoUtilizadoPtoVtaRequest>** es del tipo **InformarCAEANoUtilizadoPtoVtaRequestType** 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|CAEA|Especifica el<br>CAEA que se<br>informa<br>como no<br>utilizado<br>para el<br>punto de<br>venta<br>indicado|S|long|14|
|numeroPuntoVenta|Especifica el<br>punto de<br>venta que se<br>informa<br>como no<br>utilizado<br>para el CAEA<br>indicado|S|NumeroPuntoVentaSimpleType|5|



##### **Mensaje de Respuesta** 

###### **Esquema** 

221 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0228-00.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0228-01.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0228-02.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:informarCAEANoUtilizadoPtoVtaResponse>
         <resultado>ResultadoSimpleType</resultado>
         <fechaProceso>date</fechaProceso>
         <CAEA>long</CAEA>
         <numeroPuntoVenta>NumeroPuntoVentaSimpleType</numeroPuntoVenta>
         <arrayErrores>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayErrores>
         <evento>
            <codigo>short</codigo>
            <descripcion>string</descripcion>
         </evento>
      </ser:informarCAEANoUtilizadoPtoVtaResponse>
```

222 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0229-00.png)


```
   </soapenv:Body>
</soapenv:Envelope>
```

###### Donde: 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|**Long**<br>**(máx)**|
|---|---|---|---|---|
|resultado|Indica si la<br>solicitud fue:<br>A:Aprobada<br>R:Rechazada|S|ResultadoSimpleType|1|
|fechaProceso|Fecha de<br>procesamiento|S|date|--|
|CAEA|CAEA informado|S|long|14|
|numeroPunto<br>Venta|Número de<br>punto de venta<br>informado|S|NumeroPuntoVentaSimpleType|5|
|arrayErrores|En caso de ser<br>rechazado<br>indicará los<br>motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|--|
|evento|Contiene, de<br>existir, un<br>anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|--|



##### **Ejemplo para “Informar un CAEA no utilizado para un Punto de Venta”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
```

```
      <ser:informarCAEANoUtilizadoPtoVtaRequest>
```

```
         <authRequest>
```

223 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0230-00.png)


```
            <token>Un String</token>
            <sign>Un String</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
         <CAEA>12345678901234</CAEA>
         <numeroPuntoVenta>123</numeroPuntoVenta>
      </ser:informarCAEANoUtilizadoPtoVtaRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:informarCAEANoUtilizadoPtoVtaResponse>
         <resultado>A</resultado>
         <fechaProceso>2010-12-10</fechaProceso>
         <CAEA>12345678901234</CAEA>
         <numeroPuntoVenta>123</numeroPuntoVenta>
      </ser:informarCAEANoUtilizadoPtoVtaResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

224 de 384 

Validaciones del Negocio 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0231-01.png)


###### **<authRequest>...</authRequest>** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**No es**<br>**superada**|
|---|---|---|---|
|cuitRepresentada|10030|Debe estar empadronada en el<br>régimen de CAEA con estado activo o<br>baja. Se informa que esta validación<br>quedará fuera de vigencia a partir del<br>01/06/2026.|Rechaza|



###### **<informarCAEANoUtilizadoPtoVtaRequest>...</ informarCAEANoUtilizadoPtoVtaRequest>** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|CAEA|1200|Debe ser del tipo de código de<br>autorización CAEA|Rechaza|
|CAEA|1201|Corresponda a la CUIT indicada en<br><cuitRepresentada>|Rechaza|
|fecha de envío de la<br>solicitud|1203|La fecha de envío de la solicitud<br>debe ser mayor a la fecha de inicio<br>de vigencia del CAEA que se está<br>informando.|Rechaza|
|numeroPuntoVenta|1204|Debe corresponder a un punto de<br>venta CAEA|Rechaza|
|numeroPuntoVenta|1205|El punto de venta deberá haber<br>estado activo durante la vigencia<br>del CAEA|Rechaza|
|CAEA /<br>numeroPuntoVenta|1206|No debe estar informado como<br>utilizado en algún comprobante<br>para el punto de venta indicado|Rechaza|
|CAEA /<br>numeroPuntoVenta|1207|No debe estar informado como no<br>utilizado para el punto de venta<br>indicado|Rechaza|



225 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0232-00.png)


#### **Consultar Puntos de Venta aún no informados para un CAEA (consultarPtosVtaCAEANoInformados)** 

Este método permite consultar que puntos de venta aún no fueron informados para un CAEA determinado. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0232-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0232-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarPtosVtaCAEANoInformadosRequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
         <CAEA>long</CAEA>
```

226 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0233-00.png)


```
      </ser:consultarPtosVtaCAEANoInformadosRequest>
```

```
   </soapenv:Body>
```

```
</soapenv:Envelope>
```

###### Donde: 

###### **<authRequest>** es del tipo **AuthRequestType.** Contiene información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente<br>representado|S|long|11|



###### **<consultarCAEARequest>** es del tipo **ConsultarCAEARequestType** 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|CAEA|Especifica el CAEA<br>sobre el cual se<br>desea obtener el<br>listado de puntos de<br>venta aún no<br>informados|S|long|14|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0233-11.png)


227 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0234-00.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0234-01.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarPtosVtaCAEANoInformadosResponse>
         <arrayPuntosVenta>
            <puntoVenta>
               <numeroPuntoVenta>NumeroPuntoVentaSimpleType
</numeroPuntoVenta>
               <bloqueado>SiNoSimpleType </bloqueado>
               <fechaBaja>date</fechaBaja>
            </puntoVenta>
         </arrayPuntosVenta>
         <arrayErrores>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayErrores>
         <evento>
           <codigo>short</codigo>
           <descripcion>string</descripcion>
         </evento>
      </ser:consultarPtosVtaCAEANoInformadosResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

228 de 384 

Donde: 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0235-01.png)


|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayPuntos<br>Venta|Devuelve los puntos de<br>Venta del tipo CAEA<br>que aún no fueron<br>informados para el<br>CAEA indicado en el<br>request|N|ArrayPuntosVentaType|
|arrayErrores|En caso de que no se<br>pueda obtener la<br>información (si no se<br>superan las<br>validaciones) indicará<br>los motivos que dieron<br>origen al rechazo.|N|ArrayCodigosDescripcionesType|
|evento|Contiene, de existir, un<br>anuncio informativo del<br>sistema.|N|CodigoDescripcionType|



229 de 384 

**Ejemplo para “Consultar Puntos de Venta aún no informados para un CAEA”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarPtosVtaCAEANoInformadosRequest>
         <authRequest>
            <token>Un String</token>
            <sign>Un String</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
         <CAEA>12345678901235</CAEA>
      </ser:consultarPtosVtaCAEANoInformadosRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarPtosVtaCAEANoInformadosResponse>
         <arrayPuntosVenta>
            <puntoVenta>
               <numeroPuntoVenta>193</numeroPuntoVenta>
               <bloqueado>No</bloqueado>
            </puntoVenta>
            <puntoVenta>
               <numeroPuntoVenta>243</numeroPuntoVenta>
               <bloqueado>No</bloqueado>
            </puntoVenta>
            <puntoVenta>
```

230 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0237-00.png)


```
               <numeroPuntoVenta>410</numeroPuntoVenta>
               <bloqueado>No</bloqueado>
            </puntoVenta>
.
.
.
         </arrayPuntosVenta>
      </ser:consultarPtosVtaCAEANoInformadosResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

231 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0238-00.png)


##### **Validaciones del Negocio** 

###### **<authRequest>...</authRequest>** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**No es**<br>**superada**|
|---|---|---|---|
|cuitRepresentada|10030|Debe estar empadronada en el<br>régimen de CAEA con estado activo o<br>baja. Se informa que esta validación<br>quedará fuera de vigencia a partir del<br>01/06/2026.|Rechaza|



###### **<consultarPtosVtaCAEANoInformadosRequest>...</ consultarPtosVtaCAEANoInformadosRequest>** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|CAEA|1300|Debe ser un CAEA previamente<br>otorgado|Rechaza|
|CAEA|1301|Debe corresponder a la CUIT indicada<br>en <cuitRepresentada>|Rechaza|



232 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0239-00.png)


#### **Consultar un CAEA previamente otorgado (consultarCAEA)** 

Este método permite consultar la información correspondiente a un CAEA previamente otorgado. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0239-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0239-06.png)


233 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0240-00.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarCAEARequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
         <CAEA>long</CAEA>
      </ser:consultarCAEARequest>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<authRequest>** es del tipo **AuthRequestType.** Contiene información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente<br>representado|S|long|11|



**<consultarCAEARequest>** es del tipo **ConsultarCAEARequestType** 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|CAEA|Especifica el CAEA<br>previamente<br>otorgado sobre el|S|long|14|



234 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0241-00.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
||cual se solicita<br>información||||



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0241-04.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0241-05.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarCAEAResponse>
         <CAEAResponse>
            <fechaProceso>date</fechaProceso>
            <CAEA>long</CAEA>
            <periodo>int</periodo>
            <orden>short</orden>
            <fechaDesde>date</fechaDesde>
            <fechaHasta>date</fechaHasta>
            <fechaTopeInforme>date</fechaTopeInforme>
            <arrayObservaciones>
```

235 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0242-00.png)


```
               <codigoDescripcion>
                  <codigo>short</codigo>
                  <descripcion>string</descripcion>
               </codigoDescripcion>
            </arrayObservaciones>
         </CAEAResponse>
         <arrayErrores>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayErrores>
         <evento>
           <codigo>short</codigo>
           <descripcion>string</descripcion>
         </evento>
      </ser:consultarCAEAResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

###### Donde: 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|CAEAResponse|Datos del CAEA<br>consultado, el cual<br>deberá haber sido<br>otorgado previamente|N|CAEAResponseType|
|arrayErrores|En caso de que no se<br>pueda obtener la<br>información indicará los<br>motivos que dieron<br>origen al rechazo.|N|ArrayCodigosDescripcionesType|
|evento|Contiene, de existir, un<br>anuncio informativo del<br>sistema.|N|CodigoDescripcionType|



236 de 384 

**Ejemplo para “Consultar un CAEA previamente otorgado”** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0243-01.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarCAEARequest>
         <authRequest>
            <token>Un String</token>
            <sign>Un String</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
         <CAEA>12345678901235</CAEA>
      </ser:consultarCAEARequest>
   </soapenv:Body>
</soapenv:Envelope>
```

237 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0244-00.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarCAEAResponse>
         <CAEAResponse>
            <fechaProceso>2010-10-28</fechaProceso>
            <CAEA>12345678901235</CAEA>
            <periodo>201011</periodo>
            <orden>1</orden>
            <fechaDesde>2010-11-01</fechaDesde>
            <fechaHasta>2010-11-15</fechaHasta>
            <fechaTopeInforme>2010-12-15</fechaTopeInforme>
         </CAEAResponse>
      </ser:consultarCAEAResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

##### **Validaciones del Negocio** 

###### **<authRequest>...</authRequest>** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**No es**<br>**superada**|
|---|---|---|---|
|cuitRepresentada|10030|Debe estar empadronada en el<br>régimen de CAEA con estado activo o<br>baja. Se informa que esta validación<br>quedará fuera de vigencia a partir del<br>01/06/2026.|Rechaza|



###### **<consultarCAEARequest>...</consultarCAEARequest>** 

238 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0245-00.png)


|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|CAEA|1300|Debe ser un CAEA previamente<br>otorgado|Rechaza|
|CAEA|1301|Debe corresponder a la CUIT indicada<br>en <cuitRepresentada>|Rechaza|



239 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0246-00.png)


#### **Consultar CAEAs en un rango de fechas (consultarCAEAEntreFechas)** 

Este método permite consultar la información correspondiente a CAEAs que hayan tenido vigencia en algún momento dentro de un rango de fechas determinado. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0246-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0246-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarCAEAEntreFechasRequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
         <fechaDesde>date</fechaDesde>
         <fechaHasta>date</fechaHasta>
      </ser:consultarCAEAEntreFechasRequest>
   </soapenv:Body>
```

240 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0247-00.png)


```
</soapenv:Envelope>
```

Donde: 

**<authRequest>** es del tipo **AuthRequestType.** Contiene información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente<br>representado|S|long|11|



###### **<consultarCAEAEntreFechasRequest>** es del tipo **ConsultarCAEAEntreFechasRequestType** 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|fechaDesde|Especifica la fecha<br>de inicio (inclusive)<br>del rango que se<br>quiere consultar|S|date|--|
|fechaHasta|Especifica la fecha<br>de fin (inclusive) del<br>rango que se quiere<br>consultar|S|date|--|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0247-09.png)


241 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0248-00.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0248-01.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarCAEAEntreFechasResponse>
         <arrayCAEAResponse>
            <CAEAResponse>
               <fechaProceso>date</fechaProceso>
               <CAEA>long</CAEA>
               <periodo>int</periodo>
               <orden>short</orden>
               <fechaDesde>date</fechaDesde>
               <fechaHasta>date</fechaHasta>
               <fechaTopeInforme>date</fechaTopeInforme>
               <arrayObservaciones>
                  <codigoDescripcion>
                     <codigo>short</codigo>
                     <descripcion>string</descripcion>
                  </codigoDescripcion>
               </arrayObservaciones>
            </CAEAResponse>
         </arrayCAEAResponse>
         <arrayErrores>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayErrores>
         <evento>
```

242 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0249-00.png)


```
           <codigo>short</codigo>
           <descripcion>string</descripcion>
         </evento>
      </ser:consultarCAEAEntreFechasResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|arrayCAEAResponse|Array. Contiene los<br>datos de aquellos CAEA<br>con validez en algún<br>momento dentro del<br>rango de fechas<br>ingresado|N|ArrayCAEAResponseType|
|arrayErrores|En caso de que no se<br>pueda obtener la<br>información indicará los<br>motivos que dieron<br>origen al rechazo.|N|ArrayCodigosDescripcionesType|
|evento|Contiene, de existir, un<br>anuncio informativo del<br>sistema.|N|CodigoDescripcionType|



**<arrayCAEAResponse>** es del tipo **ArrayCAEAResponseType,** que es un array de **<CAEAResponse>** del tipo **CAEAResponseType** 

Si la solicitud no presentó errores se retornará un array con los CAEA que cumplan las condiciones. 

243 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0250-00.png)


##### **Ejemplo para “Consultar CAEAs en un rango de fechas”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarCAEAEntreFechasRequest>
         <authRequest>
            <token>Un String</token>
            <sign>Un String</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
         <fechaDesde>2010-10-01</fechaDesde>
         <fechaHasta>2010-12-31</fechaHasta>
      </ser:consultarCAEAEntreFechasRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarCAEAEntreFechasResponse>
         <arrayCAEAResponse>
            <CAEAResponse>
               <fechaProceso>2010-10-28</fechaProceso>
               <CAEA>12345678901235</CAEA>
               <periodo>201011</periodo>
               <orden>1</orden>
               <fechaDesde>2010-11-01</fechaDesde>
               <fechaHasta>2010-11-15</fechaHasta>
               <fechaTopeInforme>2010-12-15</fechaTopeInforme>
```

244 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0251-00.png)


```
            </CAEAResponse>
            <CAEAResponse>
               <fechaProceso>2010-11-13</fechaProceso>
               <CAEA>99876543210987</CAEA>
               <periodo>201011</periodo>
               <orden>2</orden>
               <fechaDesde>2010-11-16</fechaDesde>
               <fechaHasta>2010-11-31</fechaHasta>
               <fechaTopeInforme>2010-12-31</fechaTopeInforme>
            </CAEAResponse>
         </arrayCAEAResponse>
      </ser:consultarCAEAEntreFechasResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

##### **Validaciones del Negocio** 

###### **<authRequest>...</authRequest>** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**No es**<br>**superada**|
|---|---|---|---|
|cuitRepresentada|10030|Debe estar empadronada en el<br>régimen de CAEA con estado activo o<br>baja. Se informa que esta validación<br>quedará fuera de vigencia a partir del<br>01/06/2026.|Rechaza|



###### **<consultarCAEAEntreFechasRequest>...</consultarCAEAEntreFechasRequest>** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|fechaDesde /<br>fechaHasta|1400|fechaDesde debe ser menor o igual a<br>fechaHasta|Rechaza|



245 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0252-00.png)


#### **Consultar el último comprobante autorizado (consultarUltimoComprobanteAutorizado)** 

Este método permite consultar el último número de comprobante autorizado para un determinado punto de venta y tipo de comprobante, tanto para comprobantes con código de autorización CAE como CAEA. 

A tales efectos se enviará el punto de venta y el tipo de comprobante de interés, de ser válidos, se devolverá el último número de comprobante que se informó o autorizó. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0252-06.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0252-07.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarUltimoComprobanteAutorizadoRequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
         <consultaUltimoComprobanteAutorizadoRequest>
```

246 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0253-00.png)


```
            <codigoTipoComprobante>short</codigoTipoComprobante>
            <numeroPuntoVenta>NumeroPuntoVentaSimpleType</numeroPuntoVenta>
         </consultaUltimoComprobanteAutorizadoRequest>
      </ser:consultarUltimoComprobanteAutorizadoRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<authRequest>** es del tipo **AuthRequestType** Contiene la información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente<br>representado|S|long|11|



###### **<consultaUltimoComprobanteAutorizadoRequest>** es del tipo **ConsultaUltimoComprobanteAutorizadoRequestType** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|codigoTipoComprobante|Tipo de<br>comprobante que se<br>desea consultar|S|short|3|
|numeroPuntoVenta|Punto de venta para<br>el cual se requiera<br>conocer el último<br>número de<br>comprobante<br>autorizado.|S|NumeroPuntoVent<br>aSimpleType|5|



##### **Mensaje de Respuesta** 

247 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0254-00.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0254-01.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0254-02.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarUltimoComprobanteAutorizadoResponse>
         <numeroComprobante>NumeroComprobanteSimpleType</numeroComprobante>
         <arrayErrores>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayErrores>
         <evento>
            <codigo>short</codigo>
            <descripcion>string</descripcion>
         </evento>
      </ser:consultarUltimoComprobanteAutorizadoResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

248 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0255-00.png)


|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|numeroComprobante|Especifica el último<br>numero de<br>comprobante<br>autorizado o<br>informado para el<br>tipo de comprobante<br>y punto de venta<br>indicado|N|NumeroComprobanteSimpleType|
|arrayErrores|En caso de no<br>superar alguna<br>validación indicará el<br>motivo.|N|ArrayCodigosDescripcionesType|
|evento|Contiene, de existir,<br>un anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|



##### **Ejemplo para “Consultar el Último Comprobante Autorizado”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarUltimoComprobanteAutorizadoRequest>
         <authRequest>
            <token>Un string</token>
            <sign>Un tring</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
         <consultaUltimoComprobanteAutorizadoRequest>
            <codigoTipoComprobante>1</codigoTipoComprobante>
            <numeroPuntoVenta>4000</numeroPuntoVenta>
         </consultaUltimoComprobanteAutorizadoRequest>
      </ser:consultarUltimoComprobanteAutorizadoRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

249 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0256-00.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarUltimoComprobanteAutorizadoResponse>
         <numeroComprobante>1</numeroComprobante>
      </ser:consultarUltimoComprobanteAutorizadoResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

250 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0257-00.png)


##### **Validaciones del Negocio** 

###### **<consultaUltimoComprobanteAutorizadoRequest > ...</consultaUltimoComprobanteAutorizadoRequest>** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||Podrá ser:<br>1 – Factura A<br>2 – Nota de Débito A<br>3 – Nota de Crédito A<br>6 – Factura B<br>7 – Nota de Débito B<br>8 – Nota de Crédito B||
|codigoTipoComprobante|1500|51 – Factura A con leyenda<br>OPERACIÓN SUJETA A RETENCIÓN<br>52 – Nota de Débito A con leyenda<br>OPERACIÓN SUJETA A RETENCIÓN<br>53 – Nota de Crédito A con<br>leyenda OPERACIÓN SUJETA A<br>RETENCIÓN|Rechaza|
|||Consultar método<br>_consultarTiposComprobante_||
|numeroPuntoVenta|1501|Debe ser del tipo habilitado para el<br>régimen CAE Codificación de<br>Productos – Web Services ó del<br>régimen CAEA. Consultar método<br>_consultarPuntosVenta,_<br>_consultarPuntosVentaCAE o_<br>_consultarPuntosVentaCAEA._|Rechaza|
|codigoTipoComprobante<br>/ numeroPuntoVenta|1502|Debe obrar en las bases del<br>organismo al menos un<br>comprobante emitido con el tipo<br>de comprobante y punto de ventas<br>indicados.|Rechaza|



251 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0258-00.png)


252 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0259-00.png)


#### **Consultar un comprobante autorizado (consultarComprobante)** 

Este método permite consultar los datos de un comprobante previamente autorizado, ya sea del tipo Código de Autorización CAE ó CAEA. 

En la solicitud se enviará el tipo de comprobante, punto de venta y número de comprobante que se desea consultar. De ser estos datos válidos se devolverán todos los datos asociados a ese comprobante, caso contrario retornará el error asociado. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0259-06.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0259-07.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
   <soapenv:Body>
      <consultarComprobanteRequest>
```

```
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
```

```
         <consultaComprobanteRequest>
```

```
            <codigoTipoComprobante>short</codigoTipoComprobante>
```

253 de 384 

Consultar un comprobante autorizado (consultarComprobante) 

```
            <numeroPuntoVenta>NumeroPuntoVentaSimpleType</numeroPuntoVenta>
            <numeroComprobante>NumeroComprobanteSimpleType
</numeroComprobante>
         </consultaComprobanteRequest>
      </consultarComprobanteRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

###### Donde: 

###### **<authRequest>...</authRequest>** contiene la información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obliga**<br>**torio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|Token|Token devuelto por el WSAA|S|string|--|
|Sign|Signature devuelta por el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente<br>representado|S|long|11|



**<consultaComprobanteRequest>** es del tipo **ConsultaComprobanteRequestType,** identifica al comprobante que se desea consultar 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|codigoTipoComprobante|Tipo de<br>comprobante que<br>se desea consultar|S|short|3|
|numeroPuntoVenta|Número de punto<br>de venta al que<br>corresponde el<br>comprobante que<br>se desea consultar|S|NumeroPuntoVenta<br>SimpleType|5|
|numeroComprobante|Número del<br>comprobante que<br>se está consultando|S|NumeroComprobant<br>eSimpleType|8|



254 de 384 

Consultar un comprobante autorizado (consultarComprobante) 

##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0261-03.png)


255 de 384 

Consultar un comprobante autorizado (consultarComprobante) 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0262-01.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0262-02.png)


<!-- Start of picture text -->
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/"><br>   <soapenv:Header/><br>   <soapenv:Body><br>      <ser:consultarComprobanteResponse><br>         <comprobante><br>            <codigoTipoComprobante>short</codigoTipoComprobante><br>            <numeroPuntoVenta>NumeroPuntoVentaSimpleType</numeroPuntoVenta><br>            <numeroComprobante>NumeroComprobanteSimpleType<br></numeroComprobante><br>            <fechaEmision>date</fechaEmision><br><!-- End of picture text -->

256 de 384 

Consultar un comprobante autorizado (consultarComprobante) 

```
            <codigoTipoAutorizacion>CodigoTipoAutorizacionSimpleType
</codigoTipoAutorizacion>
            <codigoAutorizacion>long</codigoAutorizacion>
            <fechaVencimiento>date</fechaVencimiento>
            <codigoTipoDocumento>short</codigoTipoDocumento>
            <numeroDocumento>long</numeroDocumento>
<condicionIVAReceptor>short</condicionIVAReceptor>
            <importeGravado>ImporteTotalSimpleType</importeGravado>
            <importeNoGravado>ImporteTotalSimpleType</importeNoGravado>
            <importeExento>ImporteTotalSimpleType</importeExento>
            <importeSubtotal>ImporteTotalSimpleType</importeSubtotal>
            <importeOtrosTributos>ImporteTotalSimpleType
</importeOtrosTributos>
            <importeTotal>ImporteTotalSimpleType</importeTotal>
            <codigoMoneda>string</codigoMoneda>
<cancelaEnMismaMonedaExtranjera>SiNoSimpleType
</cancelaEnMismaMonedaExtranjera>
            <cotizacionMoneda>decimal</cotizacionMoneda>
            <observaciones>string</observaciones>
            <codigoConcepto>short</codigoConcepto>
            <fechaServicioDesde>date</fechaServicioDesde>
            <fechaServicioHasta>date</fechaServicioHasta>
            <fechaVencimientoPago>date</fechaVencimientoPago>
            <fechaHoraGen>dateTime</fechaHoraGen>
            <arrayComprobantesAsociados>
               <comprobanteAsociado>
                  <codigoTipoComprobante>short</codigoTipoComprobante>
                  <numeroPuntoVenta>NumeroPuntoVentaSimpleType
</numeroPuntoVenta>
                  <numeroComprobante>NumeroComprobanteSimpleType
                                     </numeroComprobante>
```

257 de 384 

Consultar un comprobante autorizado (consultarComprobante) 

```
                  <cuit>long</cuit>
                  <fechaEmision>date</fechaEmision>
               </comprobanteAsociado>
            </arrayComprobantesAsociados>
            <periodoComprobantesAsociados>
               <fechaDesde>date</fechaDesde>
               <fechaHasta>date</fechaHasta>
            </periodoComprobantesAsociados>
            <arrayOtrosTributos>
               <otroTributo>
                  <codigo>short</codigo>
                  <descripcion>string</descripcion>
                  <baseImponible>ImporteTotalSimpleType</baseImponible>
                  <importe>ImporteTotalSimpleType</importe>
               </otroTributo>
            </arrayOtrosTributos>
            <arrayItems>
               <item>
                  <unidadesMtx>int</unidadesMtx>
                  <codigoMtx>string</codigoMtx>
                  <codigo>string</codigo>
                  <descripcion>string</descripcion>
                  <cantidad>DecimalSimpleType</cantidad>
                  <codigoUnidadMedida>short</codigoUnidadMedida>
                  <precioUnitario>DecimalSimpleType<precioUnitario>
                  <importeBonificacion>DecimalSimpleType
</importeBonificacion>
                  <codigoCondicionIVA>short</codigoCondicionIVA>
                  <importeIVA>ImporteSubtotalSimpleType</importeIVA>
                  <importeItem>ImporteSubtotalSimpleType</importeItem>
               </item>
```

258 de 384 

Consultar un comprobante autorizado (consultarComprobante) 

```
            </arrayItems>
            <arraySubtotalesIVA>
               <subtotalIVA>
                  <codigo>short</codigo>
                  <importe>ImporteTotalSimpleType</importe>
               </subtotalIVA>
            </arraySubtotalesIVA>
            <arrayDatosAdicionales>
               <datoAdicional>
                  <t>short</t>
                  <c1>string</c1>
                  <c2>string</c2>
                  <c3>string</c3>
                  <c4>string</c4>
                  <c5>string</c5>
                  <c6>string</c6>
               </datoAdicional>
            </arrayDatosAdicionales>
            <arrayCompradores>
               <comprador>
                  <codigoTipoDocumento>short</codigoTipoDocumento>
                  <numeroDocumento>long</numeroDocumento>
                  <porcentaje>PorcentajeSimpleType</porcentaje>
                </comprador>
            </arrayCompradores>
            <arrayActividades>
               <actividad>
                  <codigo>long</codigo>
               </actividad>
            </arrayActividades>
         </comprobante>
```

259 de 384 

Consultar un comprobante autorizado (consultarComprobante) 

```
         <arrayObservaciones>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayObservaciones>
         <arrayErrores>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayErrores>
         <evento>
            <codigo>short</codigo>
            <descripcion>string</descripcion>
         </evento>
      </ser:consultarComprobanteResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

260 de 384 

Consultar un comprobante autorizado (consultarComprobante) 

###### Donde: 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|comprobante|Contiene los datos del<br>comprobante consultado,<br>en caso de existir.|N|ComprobanteType|
|arrayErrores|En caso de no superar<br>alguna validación<br>indicará el motivo.|N|ArrayCodigosDescripcionesType|
|arrayObservaciones|Indica los motivos por los<br>cuales el comprobante<br>fue aceptado con<br>observaciones, en caso<br>de corresponder.|N|ArrayCodigosDescripcionesType|
|Evento|Contiene, de existir, un<br>anuncio informativo del<br>sistema.|N|CodigoDescripcionType|



##### **Ejemplo para “Consultar un Comprobante autorizado”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <consultarComprobanteRequest>
         <authRequest>
            <token>unstring</token>
            <sign>unstring</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
         <consultaComprobanteRequest>
            <codigoTipoComprobante>1</codigoTipoComprobante>
            <numeroPuntoVenta>4000</numeroPuntoVenta>
            <numeroComprobante>1</numeroComprobante>
         </consultaComprobanteRequest>
```

261 de 384 

Consultar un comprobante autorizado (consultarComprobante) 

```
      </consultarComprobanteRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarComprobanteResponse>
         <comprobante>
            <codigoTipoComprobante>1</codigoTipoComprobante>
            <numeroPuntoVenta>4000</numeroPuntoVenta>
            <numeroComprobante>1</numeroComprobante>
            <fechaEmision>2010-11-01</fechaEmision>
            <codigoTipoAutorizacion>E</codigoTipoAutorizacion>
            <codigoAutorizacion>12345678901234</codigoAutorizacion>
            <fechaVencimiento>2010-11-16</fechaVencimiento>
            <codigoTipoDocumento>80</codigoTipoDocumento>
            <numeroDocumento>30000000007</numeroDocumento>
<condicionIVAReceptor>1</condicionIVAReceptor>
            <importeGravado>100.00</importeGravado>
            <importeNoGravado>0.00</importeNoGravado>
            <importeExento>0.00</importeExento>
            <importeSubtotal>100.00</importeSubtotal>
            <importeOtrosTributos>100.00</importeOtrosTributos>
            <importeTotal>122.00</importeTotal>
            <codigoMoneda>PES</codigoMoneda>
            <cotizacionMoneda>1</cotizacionMoneda>
<cancelaEnMismaMonedaExtranjera>N
</cancelaEnMismaMonedaExtranjera>
            <observaciones>Observaciones Comerciales, libre</observaciones>
```

262 de 384 

Consultar un comprobante autorizado (consultarComprobante) 

```
            <codigoConcepto>1</codigoConcepto>
            <arrayOtrosTributos>
               <otroTributo>
                  <codigo>99</codigo>
                  <descripcion>Otro Tributo</descripcion>
                  <baseImponible>100</baseImponible>
                  <importe>1.00</importe>
               </otroTributo>
            </arrayOtrosTributos>
            <arrayItems>
               <item>
                  <codigoMtx>mtx0001</codigoMtx>
                  <codigo>P0001</codigo>
                  <descripcion>Descripción del producto P0001</descripcion>
                  <cantidad>1.00</cantidad>
                  <codigoUnidadMedida>7</codigoUnidadMedida>
                  <precioUnitario>100.00</precioUnitario>
                  <importeBonificacion>0.00</importeBonificacion>
                  <codigoCondicionIVA>5</codigoCondicionIVA>
                  <importeIVA>21.00</importeIVA>
                  <importeItem>121.00</importeItem>
               </item>
            </arrayItems>
            <arraySubtotalesIVA>
               <subtotalIVA>
                  <codigo>5</codigo>
                  <importe>21.00</importe>
               </subtotalIVA>
            </arraySubtotalesIVA>
         </comprobante>
```

263 de 384 

Consultar un comprobante autorizado (consultarComprobante) 

```
      </ser:consultarComprobanteResponse>
   </soapenv:Body>
</soapenv:Envelope>
/soapenv:Envelope>
```

##### **Validaciones del Negocio** 

###### **<consultaComprobanteRequest>...</consultaComprobanteRequest>** 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante|1500|Podrá ser:<br>1 – Factura A<br>2 – Nota de Débito A<br>3 – Nota de Crédito A<br>6 – Factura B<br>7 – Nota de Débito B<br>8 – Nota de Crédito B<br>51 – Factura A con leyenda<br>OPERACIÓN SUJETA A RETENCIÓN<br>52 – Nota de Débito A con leyenda<br>OPERACIÓN SUJETA A RETENCIÓN<br>53 – Nota de Crédito A con leyenda<br>OPERACIÓN SUJETA A RETENCIÓN|Rechaza|
|||Consultar método<br>_consultarTiposComprobante_||
|numeroPuntoVenta|1501|Debe ser del tipo habilitado para el<br>régimen CAE Codificación de<br>Productos – Web Services ó del<br>régimen CAEA. Consultar método<br>_consultarPuntosVenta,_<br>_consultarPuntosVentaCAE o_<br>_consultarPuntosVentaCAEA._|Rechaza|



264 de 384 

Consultar un comprobante autorizado (consultarComprobante) 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoTipoComprobante<br>/ numeroPuntoVenta /<br>numeroComprobante|1503|Deberá obrar en las bases del<br>organismo un comprobante con el<br>tipo, punto de venta y número de<br>comprobante indicados.|Rechaza|



265 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0272-00.png)


#### **Consultar Tipos de Comprobantes (consultarTiposComprobante)** 

Este método permite consultar los tipos de comprobantes habilitados en este WS. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0272-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0272-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarTiposComprobanteRequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
      </ser:consultarTiposComprobanteRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

266 de 384 

Consultar Tipos de Comprobantes (consultarTiposComprobante) 

**<authRequest>** es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0273-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0273-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarTiposComprobanteResponse>
         <arrayTiposComprobante>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayTiposComprobante>
         <evento>
            <codigo>short</codigo>
            <descripcion>string</descripcion>
```

267 de 384 

Consultar Tipos de Comprobantes (consultarTiposComprobante) 

```
         </evento>
      </ser:consultarTiposComprobanteResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarTiposComprobanteResponse>** es del tipo **ConsultarTiposComprobanteResponseType** <u>, que contiene los siguientes elementos</u> 

###### **<consultarTiposComprobanteResponse>** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|arrayTiposComprob<br>ante|Devuelve los<br>diferentes tipos de<br>comprobantes<br>disponibles en este<br>WS.|S|ArrayCodigosDescripcionesType|
|evento|Contiene, de<br>existir, un anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|



##### **Ejemplo para “Consultar Tipos de Comprobantes”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarTiposComprobanteRequest>
         <authRequest>
            <token>Un string</token>
            <sign>Un string</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
      </ser:consultarTiposComprobanteRequest>
   </soapenv:Body>
```

268 de 384 

Consultar Tipos de Comprobantes (consultarTiposComprobante) 

```
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarTiposComprobanteResponse>
         <arrayTiposComprobante>
            <codigoDescripcion>
               <codigo>1</codigo>
               <descripcion>Factura A</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>2</codigo>
               <descripcion>Nota de Débito A</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>3</codigo>
               <descripcion>Nota de Crédito A</descripcion>
            <codigoDescripcion>
               <codigo>6</codigo>
               <descripcion>Factura B</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>7</codigo>
               <descripcion>Nota de Débito B</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>8</codigo>
               <descripcion>Nota de Crédito B</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>51</codigo>
```

269 de 384 

Consultar Tipos de Comprobantes (consultarTiposComprobante) 

```
               <descripcion>Factura A con leyenda OPERACIÓN SUJETA A
RETENCIÓN</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>52</codigo>
               <descripcion>Nota de Débito A con leyenda OPERACIÓN SUJETA A
RETENCIÓN</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>53</codigo>
               <descripcion>Nota de Crédito A con leyenda OPERACIÓN SUJETA A
RETENCIÓN</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>88</codigo>
               <descripcion>Remito Electrónico de Tabaco Acondicionado (sólo
para comprobantes asociados)</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>990</codigo>
               <descripcion>Remito Electrónico de Tabaco en Hebras (sólo para
comprobantes asociados)</descripcion>
            </codigoDescripcion>
         </arrayTiposComprobante>
      </ser:consultarTiposComprobanteResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

270 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0277-00.png)


#### **Consultar Tipos de Documentos (consultarTiposDocumento)** 

Este método retorna el universo de tipos de documentos de identidad, aceptados en el presente WS. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0277-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0277-06.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0277-07.png)


<!-- Start of picture text -->
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/"><br>   <soapenv:Header/><br>   <soapenv:Body><br>      <ser:consultarTiposDocumentoRequest><br>         <authRequest><br>            <token>string</token><br>            <sign>string</sign><br>            <cuitRepresentada>long</cuitRepresentada><br>         </authRequest><br>      </ser:consultarTiposDocumentoRequest><br>   </soapenv:Body><br></soapenv:Envelope><br><!-- End of picture text -->

**<authRequest>** es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

271 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0278-00.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0278-04.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0278-05.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarTiposDocumentoResponse>
         <arrayTiposDocumento>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayTiposDocumento>
         <evento>
            <codigo>short</codigo>
            <descripcion>string</descripcion>
         </evento>
      </ser:consultarTiposDocumentoResponse>
```

272 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0279-00.png)


`</soapenv:Body> </soapenv:Envelope>` Donde: 

**<consultarTiposDocumentoResponse>** es del tipo ConsultarTiposDocumentoResponseType, <u>que contiene los siguientes elementos</u> 

###### **<consultarTiposDocumentoResponse>** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|arrayTiposDocumento|Devuelve<br>todos los<br>tipos de<br>documentos<br>de identidad<br>permitidos.|S|ArrayCodigosDescripcionesType|
|evento|Contiene, de<br>existir, un<br>anuncio<br>informativo<br>del sistema.|N|CodigoDescripcionType|



##### **Ejemplo para Consultar Tipos de Documentos (consultarTiposDocumento)** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarTiposDocumentoRequest>
         <authRequest>
            <token>Un string</token>
            <sign>Un string</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
      </ser:consultarTiposDocumentoRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

273 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0280-00.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarTiposDocumentoResponse>
         <arrayTiposDocumento>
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

274 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0281-00.png)


#### **Consultar Alícuotas de IVA (consultarAlicuotasIVA)** 

Este método proporciona las diferentes Alícuotas de IVA disponibles en este WS. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0281-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0281-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarAlicuotasIVARequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
      </ser:consultarAlicuotasIVARequest>
   </soapenv:Body>
</soapenv:Envelope>
```

275 de 384 

Donde: 

###### **<authRequest>** es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0282-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0282-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarAlicuotasIVAResponse>
         <arrayAlicuotasIVA>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayAlicuotasIVA>
         <evento>
```

276 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0283-00.png)


```
            <codigo>short</codigo>
            <descripcion>string</descripcion>
         </evento>
      </ser:consultarAlicuotasIVAResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarAlicuotasIVAResponse>** es del tipo **ConsultarAlicuotasIVAResponseType** <u>, que contiene los siguientes elementos</u> 

###### **<ConsultarAlicuotasIVAResponse>** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|arrayAlicuotasIVA|Devuelve el universo<br>de alícuotas de IVA<br>factibles.|S|ArrayCodigosDescripcionesType|
|evento|Contiene, de existir,<br>un anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|



##### **Ejemplo para “Consultar Alícuotas de IVA”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarAlicuotasIVARequest>
         <authRequest>
            <token>Un string</token>
            <sign>Un string</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
      </ser:consultarAlicuotasIVARequest>
   </soapenv:Body>
</soapenv:Envelope>
```

277 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0284-00.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarAlicuotasIVAResponse>
         <arrayAlicuotasIVA>
            <codigoDescripcion>
               <codigo>3</codigo>
               <descripcion>0%</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>4</codigo>
               <descripcion>10.5%</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>5</codigo>
               <descripcion>21%</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>6</codigo>
               <descripcion>27%</descripcion>
            </codigoDescripcion>
         </arrayAlicuotasIVA>
      </ser:consultarAlicuotasIVAResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

278 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0285-00.png)


#### **Consultar Condiciones de IVA (consultarCondicionesIVA)** 

Este método permite consultar las Condiciones de IVA que se pueden asociar a un item, tales como No Gravado, Exento, etc. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0285-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0285-06.png)


`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/"> <soapenv:Header/> <soapenv:Body> <ser:consultarCondicionesIVARequest> <authRequest> <token>string</token> <sign>string</sign> <cuitRepresentada>long</cuitRepresentada> </authRequest> </ser:consultarCondicionesIVARequest> </soapenv:Body> </soapenv:Envelope>` Donde: 

279 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0286-00.png)


**<authRequest>** es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0286-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0286-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarCondicionesIVAResponse>
         <arrayCondicionesIVA>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayCondicionesIVA>
         <evento>
            <codigo>short</codigo>
            <descripcion>string</descripcion>
```

280 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0287-00.png)


```
         </evento>
      </ser:consultarCondicionesIVAResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

281 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0288-00.png)


Donde: 

###### **<consultarCondicionesIVAResponse>** es del tipo **ConsultarCondicionesIVAResponseType** <u>, que contiene los siguientes elementos</u> 

###### **<consultarCondicionesIVAResponse>** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|arrayCondicionesIVA|Devuelve las<br>posibles condiciones<br>de IVA que se<br>pueden asociar a un<br>item.|S|ArrayCodigosDescripcionesType|
|evento|Contiene, de existir,<br>un anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|



##### **Ejemplo para “Consultar Condiciones de IVA”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarCondicionesIVARequest>
         <authRequest>
            <token>Un string</token>
            <sign>Un string</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
      </ser:consultarCondicionesIVARequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
```

282 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0289-00.png)


```
      <ser:consultarCondicionesIVAResponse>
         <arrayCondicionesIVA>
            <codigoDescripcion>
               <codigo>1</codigo>
               <descripcion>No gravado</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>2</codigo>
               <descripcion>Exento</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>3</codigo>
               <descripcion>0%</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>4</codigo>
               <descripcion>10.5%</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>5</codigo>
               <descripcion>21%</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>6</codigo>
               <descripcion>27%</descripcion>
            </codigoDescripcion>
         </arrayCondicionesIVA>
      </ser:consultarCondicionesIVAResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

283 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0290-00.png)


#### **Consultar Condiciones de IVA Receptor (consultarCondicionesIVAReceptor)** 

Este método permite consultar las Condiciones de IVA que se le pueden atribuir al receptor según el tipo de comprobante elegido al momento de autorizar el comprobante ya sea CAE o CAEA. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0290-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0290-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarCondicionesIVAReceptorRequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>string</cuitRepresentada>
         </authRequest>
```

284 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0291-00.png)


```
         <consultaCondicionesIVAReceptorRequest>
            <codigoTipoComprobante>short</codigoTipoComprobante>
         </consultaCondicionesIVAReceptorRequest>
      </ser:consultarCondicionesIVAReceptorRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<authRequest>** es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

285 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0292-00.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|token|Token devuelto<br>por el WSAA|S|string|--|
|sign|Signature<br>devuelta por el<br>WSAA|S|string|--|
|cuitRepresentad<br>a|CUIT del<br>Contribuyente<br>que realiza la<br>consulta|S|long|11|
|consultarCondici<br>onesIVARecepto<br>rRequest|Filtros<br>utilizados para<br>realizar la<br>consulta (Tipo<br>de<br>Comprobante a<br>Autorizar)|S|**ConsultaCondicionesIVARequ**<br>**estType**|--|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0292-04.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0292-05.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
```

```
   <soapenv:Body>
```

```
      <ser:consultarCondicionesIVAReceptorResponse>
```

286 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0293-00.png)


```
         <arrayCondicionesIVAReceptor>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayCondicionesIVAReceptor>
         <arrayErrores>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayErrores>
         <evento>
            <codigo>short</codigo>
            <descripcion>string</descripcion>
         </evento>
      </ser:consultarCondicionesIVAReceptorResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarCondicionesIVAReceptorResponse>** es del tipo **ConsultarCondicionesIVAReceptorResponseType** , que contiene los siguientes elementos 

###### **<consultarCondicionesIVAReceptorResponse>** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|arrayCondicionesIVA|Devuelve las<br>posibles<br>condiciones de<br>IVA que puede<br>adoptar el<br>Receptor según<br>el Tipo de<br>Comprobante|N|ArrayCodigosDescripcionesType|



287 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0294-00.png)


||enviado.|||
|---|---|---|---|
|arrayErrores|Si la solicitud fue<br>rechazada,<br>detalla el o los<br>motivos que<br>dieron origen al<br>rechazo.|N|ArrayCodigosDescripcionesType|
|evento|Contiene, de<br>existir, un<br>anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|



##### **Ejemplo para “Consultar Condiciones de IVA Receptor”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarCondicionesIVAReceptorRequest>
         <authRequest>
            <token>token</token>
            <sign>sign</sign>
            <cuitRepresentada>30000000007</cuitRepresentada>
         </authRequest>
         <consultaCondicionesIVAReceptorRequest>
            <codigoTipoComprobante>6</codigoTipoComprobante>
         </consultaCondicionesIVAReceptorRequest>
      </ser:consultarCondicionesIVAReceptorRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarCondicionesIVAReceptorResponse>
```

288 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0295-00.png)


```
         <arrayCondicionesIVAReceptor>
            <codigoDescripcion>
               <codigo>4</codigo>
               <descripcion>IVA Sujeto Exento</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>5</codigo>
               <descripcion>Consumidor Final</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>7</codigo>
               <descripcion>Sujeto No Categorizado</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>10</codigo>
               <descripcion>IVA Liberado – Ley N° 19.640</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>15</codigo>
               <descripcion>IVA No Alcanzado</descripcion>
            </codigoDescripcion>
         </arrayCondicionesIVAReceptor>
      </ser:consultarCondicionesIVAReceptorResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

###### Validaciones Excluyentes 

289 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0296-00.png)


|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|codigoTipoComprobante|196|En caso de no estar<br>contemplado dentro de los<br>tipos de comprobantes<br>validos para el servicio|Rechaza|



290 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0297-00.png)


#### **Consultar Monedas (consultarMonedas)** 

Este método retorna el universo de Monedas disponibles en el presente WS, indicando código y descripción de cada una. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0297-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0297-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarMonedasRequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
      </ser:consultarMonedasRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

291 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0298-00.png)


**<authRequest>** es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0298-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0298-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarMonedasResponse>
         <arrayMonedas>
            <codigoDescripcion>
               <codigo>string</codigo>
```

```
               <descripcion>string</descripcion>
```

```
            </codigoDescripcion>
```

```
         </arrayMonedas>
```

292 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0299-00.png)


```
         <evento>
            <codigo>short</codigo>
            <descripcion>string</descripcion>
         </evento>
      </ser:consultarMonedasResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarMonedasResponse>** es del tipo ConsultarMonedasResponseType, que contiene los siguientes elementos 

###### **<consultarMonedasResponse>** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|arrayMonedas|Devuelve todos los tipos<br>de Monedas existentes.|S|CodigoDescripcionStringType|
|evento|Contiene, de existir, un<br>anuncio informativo del<br>sistema.|N|CodigoDescripcionType|



##### **Ejemplo para “Consultar Monedas”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarMonedasRequest>
         <authRequest>
            <token>Un string</token>
            <sign>Un string</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
      </ser:consultarMonedasRequest>
   </soapenv:Body>
```

293 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0300-00.png)


```
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarMonedasResponse>
         <arrayMonedas>
            <codigoDescripcion>
               <codigo>DOL</codigo>
               <descripcion>Dólar Estadounidense</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>PES</codigo>
               <descripcion>Pesos Argentinos</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>002</codigo>
               <descripcion>Dólar Libre EEUU</descripcion>
            </codigoDescripcion>
.
.
.
         </arrayMonedas>
      </ser:consultarMonedasResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

#### **Consultar Cotización de Moneda (consultarCotizacionMoneda)** 

294 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0301-00.png)


Este método permite consultar la última cotización disponible para un determinado código de Moneda. Pudiéndose dar las siguientes situaciones: 

- a) De existir la cotización devolverá el valor correspondiente. 

- b) Si no existe cotización para la moneda indicada no retornará valor alguno. 

- c) Si el código de moneda enviado es inválido devolverá un error. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0301-07.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0301-08.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0301-09.png)


<!-- Start of picture text -->
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/"><br>   <soapenv:Header/><br>   <soapenv:Body><br>      <ser:consultarCotizacionMonedaRequest><br>         <authRequest><br>            <token>string</token><br>            <sign>string</sign><br><!-- End of picture text -->

295 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0302-00.png)


```
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
         <codigoMoneda>string</codigoMoneda>
   <fechaCotizacion>date</fechaCotizacion>
      </ser:consultarCotizacionMonedaRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<authRequest>** es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|
|codigoMoneda|Código de la Moneda por la cual<br>se intenta consultar la última<br>cotización disponible.|S|string|3|
|fechaCotizacion|Fecha para la cual se quiere<br>obtener la Cotización|S|date|-|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0302-07.png)


296 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0303-00.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0303-01.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarCotizacionMonedaResponse>
         <cotizacionMoneda>decimal</cotizacionMoneda>
         <arrayErrores>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayErrores>
         <evento>
            <codigo>short</codigo>
            <descripcion>string</descripcion>
         </evento>
      </ser:consultarCotizacionMonedaResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarCotizacionMonedaResponse>** es del tipo **ConsultarCotizacionMonedaResponseType** <u>, que contiene los siguientes elementos:</u> 

**<consultarCotizacionMonedaResponse>** 

297 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0304-00.png)


|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|cotizacionMoneda|Devuelve la cotización<br>de la moneda<br>especificada.|N|decimal|
|arrayErrores|En caso de no existir<br>el código de moneda<br>por el que se pide la<br>cotización devuelve un<br>mensaje de error.|N|ArrayCodigosDescripcionesType|
|evento|Contiene, de existir,<br>un anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|



##### **Ejemplo para “Consultar Cotización de Moneda”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarCotizacionMonedaRequest>
         <authRequest>
            <token>Un string</token>
            <sign>Un string</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
         <codigoMoneda>DOL</codigoMoneda>
   <fechaCotizacion>AAAA-MM-DD</fechaCotizacion>
      </ser:consultarCotizacionMonedaRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
```

298 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0305-00.png)


```
   <soapenv:Body>
      <ser:consultarCotizacionMonedaResponse>
         <cotizacionMoneda>3.943216</cotizacionMoneda>
      </ser:consultarCotizacionMonedaResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

##### **Validaciones del Negocio** 

###### **<codigoMoneda>** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|codigoMoneda|1600|Deberá coincidir con alguno de<br>los códigos de moneda<br>disponibles. Consultar método<br>_consultarMonedas_|Rechaza|



299 de 384 

#### **Consultar Unidades de Medida (consultarUnidadesMedida)** 

Este método permite consultar las diferentes unidades de medida posibles de uso en este WS. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0306-04.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0306-05.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarUnidadesMedidaRequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
      </ser:consultarUnidadesMedidaRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<authRequest>** es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0307-01.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0307-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0307-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarUnidadesMedidaResponse>
         <arrayUnidadesMedida>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayUnidadesMedida>
         <evento>
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0308-00.png)


```
            <codigo>short</codigo>
            <descripcion>string</descripcion>
         </evento>
      </ser:consultarUnidadesMedidaResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarUnidadesMedidaResponse>** es del tipo ConsultarUnidadesMedidaResponseType, <u>que contiene los siguientes elementos</u> 

###### **<consultarUnidadesMedidaResponse>** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|arrayUnidadesMedida|Devuelve el<br>universo de<br>unidades de<br>medida posibles de<br>uso.|S|ArrayCodigosDescripcionesType|
|evento|Contiene, de<br>existir, un anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|



##### **Ejemplo para “Consultar Unidades de Medida”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarUnidadesMedidaRequest>
         <authRequest>
            <token>Un string</token>
            <sign>Un string</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
      </ser:consultarUnidadesMedidaRequest>
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0309-00.png)


```
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarUnidadesMedidaResponse>
         <arrayUnidadesMedida>
            <codigoDescripcion>
               <codigo>0</codigo>
               <descripcion> </descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>1</codigo>
               <descripcion>kilogramos</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>2</codigo>
               <descripcion>metros</descripcion>
            </codigoDescripcion>
.
.
.
         </arrayUnidadesMedida>
      </ser:consultarUnidadesMedidaResponse>
   </soapenv:Body>
</soapenv:Envelope>
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0310-00.png)


#### **Consultar Puntos de Ventas (consultarPuntosVenta)** 

Este método permite consultar los puntos de venta para ambos tipos de Código de Autorización (CAE y CAEA) gestionados por la CUIT emisora. 

De encontrar valores devuelve los puntos de venta y de no existir ninguno para la cuit emisora no retorna valor alguno. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0310-06.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0310-07.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarPuntosVentaRequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
      </ser:consultarPuntosVentaRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0311-01.png)


###### **<authRequest>** es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0311-06.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0311-07.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarPuntosVentaResponse>
```

```
         <arrayPuntosVenta>
```

```
            <puntoVenta>
```

```
               <numeroPuntoVenta>NumeroPuntoVentaSimpleType
</numeroPuntoVenta>
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0312-00.png)


```
               <bloqueado>SiNoSimpleType</bloqueado>
               <fechaBaja>date</fechaBaja>
            </puntoVenta>
         </arrayPuntosVenta>
         <evento>
            <codigo>short</codigo>
            <descripcion>string</descripcion>
         </evento>
      </ser:consultarPuntosVentaResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarPuntosVentaResponse>** es del tipo ConsultarPuntosVentaResponseType, que contiene los siguientes elementos 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|arrayPuntos<br>Venta|Devuelve los puntos de<br>Venta del tipo CAE y<br>CAEA existentes para<br>la cuit del emisor<br>habilitados para este<br>WS.|S|ArrayPuntosVentaType|
|evento|Contiene, de existir, un<br>anuncio informativo del<br>sistema.|N|CodigoDescripcionType|



###### **<arrayPuntosVenta>** es del tipo **ArrayPuntosVentaType,** que es un array de **<puntoVenta>** del tipo **PuntoVentaType** 

De corresponder, se detallan el o los puntos de venta existentes.  Está compuesto por los siguientes campos: 

###### **<puntoVenta>** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0313-00.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Long**<br>**(máx**<br>**)**|
|---|---|---|---|---|
|numeroPuntoVenta|Número de punto de venta|S|NumeroPun<br>toVentaSim<br>pleType|5|
|bloqueado|Indica si el punto de venta<br>se encuentra o no<br>bloqueado. ‘Si’: Bloqueado,<br>‘No’: No Bloqueado.|S|SiNoSimple<br>Type|1|
|fechaBaja|Fecha en la que se dio de<br>baja el punto de venta.<br>Formato AAAA-MM-DD.|N|date|--|



##### **Ejemplo para “Consultar Puntos de Ventas”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarPuntosVentaRequest>
         <authRequest>
            <token>Un string</token>
            <sign>Un string</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
      </ser:consultarPuntosVentaRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarPuntosVentaResponse>
         <arrayPuntosVenta>
            <puntoVenta>
               <numeroPuntoVenta>13</numeroPuntoVenta>
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0314-00.png)


```
               <bloqueado>No</bloqueado>
               <fechaBaja>2010-10-01</fechaBaja>
            </puntoVenta>
            <puntoVenta>
               <numeroPuntoVenta>1333</numeroPuntoVenta>
               <bloqueado>No</bloqueado>
            </puntoVenta>
            <puntoVenta>
               <numeroPuntoVenta>166</numeroPuntoVenta>
               <bloqueado>No</bloqueado>
            </puntoVenta>
.
.
.
         </arrayPuntosVenta>
      </ser:consultarPuntosVentaResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

#### **Consultar Puntos de Ventas CAE (consultarPuntosVentaCAE)** 

Este método permite consultar los puntos de venta habilitados para generar comprobantes con tipo de Código de Autorización CAE, comprendidos en el presente WS. 

De encontrar valores devuelve el detalle de los mismos y de no existir ninguno para la cuit emisora no devuelve valor alguno. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0315-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0315-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarPuntosVentaCAERequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
      </ser:consultarPuntosVentaCAERequest>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<authRequest>** es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0316-01.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0316-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0316-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarPuntosVentaCAEResponse>
         <arrayPuntosVenta>
            <puntoVenta>
               <numeroPuntoVenta>NumeroPuntoVentaSympleType
</numeroPuntoVenta>
               <bloqueado>SiNoSimpleType</bloqueado>
               <fechaBaja>date</fechaBaja>
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0317-00.png)


```
            </puntoVenta>
         </arrayPuntosVenta>
         <evento>
            <codigo>short</codigo>
            <descripcion>string</descripcion>
         </evento>
      </ser:consultarPuntosVentaCAEResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarPuntosVentaCAEResponse>** es del tipo ConsultarPuntosVentaResponseType, <u>que contiene los siguientes elementos</u> 

###### **<consultarPuntosVentaCAEResponse>** 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|arrayPuntos<br>Venta|Devuelve los puntos de<br>Venta CAE existentes<br>para la cuit del emisor.|S|ArrayPuntosVentaType|
|evento|Contiene, de existir, un<br>anuncio informativo del<br>sistema.|N|CodigoDescripcionType|




![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0318-00.png)


###### **<arrayPuntosVenta>** es del tipo **ArrayPuntosVentaType,** que es un array de **<puntoVenta>** del tipo **PuntoVentaType** . 

###### **<puntoVenta>** 

|**Campo**|**Descripción**|**Obligatori**<br>**o**|**Tipo**|**Long**<br>**(máx)**|
|---|---|---|---|---|
|numeroPuntoVenta|Número de punto de venta<br>CAE|S|NumeroPun<br>toVentaSim<br>pleType|5|
|bloqueado|Identifica si el punto de venta<br>se encuentra o no bloqueado.<br>‘S’: Bloqueado, ‘N’: No<br>Bloqueado.|S|SiNoSimple<br>Type|1|
|fechaBaja|Fecha en la que se dio de<br>baja el punto de venta (si<br>corresponde). Formato AAAA-<br>MM-DD|N|date|--|



##### **Ejemplo para “Consultar Puntos de Ventas CAE”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarUnidadesMedidaRequest>
         <authRequest>
            <token>Un string</token>
            <sign>Un string</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
      </ser:consultarUnidadesMedidaRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0319-00.png)


```
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarPuntosVentaCAEResponse>
         <arrayPuntosVenta>
            <puntoVenta>
               <numeroPuntoVenta>123</numeroPuntoVenta>
               <bloqueado>Si</bloqueado>
            </puntoVenta>
            <puntoVenta>
               <numeroPuntoVenta>199</numeroPuntoVenta>
               <bloqueado>No</bloqueado>
            </puntoVenta>
            <puntoVenta>
               <numeroPuntoVenta>1000</numeroPuntoVenta>
               <bloqueado>No</bloqueado>
               <fechaBaja>2010-11-01</fechaBaja>
            </puntoVenta>
.
.
.
         </arrayPuntosVenta>
      </ser:consultarPuntosVentaCAEResponse>
   </soapenv:Body>
</soapenv:Envelope>
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0320-00.png)


#### **Consultar Puntos de Ventas CAEA (consultarPuntosVentaCAEA)** 

Este método permite consultar los puntos de venta habilitados para generar comprobantes con tipo de Código de Autorización CAEA, comprendidos en el presente WS. 

De encontrar valores devuelve los puntos de venta para el Código de Autorización CAEA y de no existir ninguno para la cuit emisora no devuelve dato alguno. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0320-06.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0320-07.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarPuntosVentaCAEARequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
      </ser:consultarPuntosVentaCAEARequest>
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0321-00.png)


```
   </soapenv:Body>
</soapenv:Envelope>
```

###### Donde: 

**<authRequest>** es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0321-07.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0321-08.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarPuntosVentaCAEAResponse>
         <arrayPuntosVenta>
            <puntoVenta>
               <numeroPuntoVenta>NumeroPuntoVentaTypeSympleType
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0322-00.png)


```
</numeroPuntoVenta>
               <bloqueado>SiNoSimpleType</bloqueado>
               <fechaBaja>date</fechaBaja>
            </puntoVenta>
         </arrayPuntosVenta>
         <evento>
            <codigo>short</codigo>
            <descripcion>string</descripcion>
         </evento>
      </ser:consultarPuntosVentaCAEAResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarPuntosVentaCAEAResponse>** es del tipo **ConsultarPuntosVentaResponseType** <u>, que contiene los siguientes elementos</u> 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|arrayPuntos<br>Venta|Devuelve los puntos de<br>Venta CAEA existentes<br>para la cuit del emisor.|S|ArrayPuntosVentaType|
|evento|Contiene, de existir, un<br>anuncio informativo del<br>sistema.|N|CodigoDescripcionType|



**<arrayPuntosVenta** > es del tipo **ArrayPuntosVentaType,** que es un array de **<puntoVenta>** del tipo **PuntoVentaType.** 

###### **<puntoVenta>** 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Long**<br>**(máx)**|
|---|---|---|---|---|
|numeroPuntoVenta|Número de punto de venta|S|NumeroPun|5|
||CAEA||toVentaSim||




![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0323-00.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Long**<br>**(máx)**|
|---|---|---|---|---|
||||pleType||
|bloqueado|Identifica si el punto de<br>venta se encuentra o no<br>bloqueado. ‘S’: Bloqueado,<br>‘N’: No Bloqueado.|S|SiNoSimple<br>Type|1|
|fechaBaja|Fecha en la que se dio de<br>baja el punto de venta (si<br>corresponde). Formato<br>AAAA-MM-DD.|N|date|--|



##### **Ejemplo para “Consultar Puntos de Ventas CAEA”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarPuntosVentaCAEARequest>
         <authRequest>
            <token>Un string</token>
            <sign>Un string</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
      </ser:consultarPuntosVentaCAEARequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarPuntosVentaCAEAResponse>
         <arrayPuntosVenta>
            <puntoVenta>
               <numeroPuntoVenta>1</numeroPuntoVenta>
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0324-00.png)


```
               <bloqueado>No</bloqueado>
            </puntoVenta>
            <puntoVenta>
               <numeroPuntoVenta>2</numeroPuntoVenta>
               <bloqueado>Si</bloqueado>
               <fechaBaja>2010-10-01</fechaBaja>
            </puntoVenta>
            <puntoVenta>
               <numeroPuntoVenta>22</numeroPuntoVenta>
               <bloqueado>No</bloqueado>
               <fechaBaja>2010-11-01</fechaBaja>
            </puntoVenta>
.
.
.
         </arrayPuntosVenta>
      </ser:consultarPuntosVentaCAEAResponse>
   </soapenv:Body>
</soapenv:Envelope>
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0325-00.png)


#### **Consultar Tipos de Tributo (consultarTiposTributo)** 

Devuelve los posibles códigos de tributos que puede contener un comprobante y su descripción. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0325-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0325-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarTiposTributoRequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
      </ser:consultarTiposTributoRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0326-00.png)


**<authRequest>** es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0326-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0326-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarTiposTributoResponse>
         <arrayTiposTributo>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayTiposTributo>
         <evento>
            <codigo>short</codigo>
            <descripcion>string</descripcion>
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0327-00.png)


```
         </evento>
      </ser:consultarTiposTributoResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarTiposTributoResponse>** es del tipo **ConsultarTiposTributoResponseType** , <u>que contiene los siguientes elementos</u> 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|arrayTiposTributo|Devuelve el<br>universo de<br>Tributos.|S|ArrayCodigosDescripcionesType|
|evento|Contiene, de<br>existir, un anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|



##### **Ejemplo para “Consultar Tipos de Tributo”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarTiposTributoRequest>
         <authRequest>
            <token>Un string</token>
            <sign>Unstring</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
      </ser:consultarTiposTributoRequest>
   </soapenv:Body>
</soapenv:Envelope>
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0328-00.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarTiposTributoResponse>
         <arrayTiposTributo>
            <codigoDescripcion>
               <codigo>01</codigo>
               <descripcion>impuestos nacionales</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>02</codigo>
               <descripcion>impuestos provinciales</descripcion>
            </codigoDescripcion>
      .
      .
      .
         </arrayTiposTributo>
      </ser:consultarTiposTributoResponse>
   </soapenv:Body>
</soapenv:Envelope>
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0329-00.png)


#### **Consultar Tipos de Datos Adicionales (consultarTiposDatosAdicionales)** 

Devuelve los posibles códigos de tipos de datos adicionales que puede contener un comprobante y sus respectivas descripciones. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0329-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0329-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarTiposDatosAdicionalesRequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
      </ser:consultarTiposDatosAdicionalesRequest>
   </soapenv:Body>
```

323 de 384 

```
</soapenv:Envelope>
```

324 de 384 

###### Donde: 

###### **<authRequest>** es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0331-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0331-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
```

```
   <soapenv:Body>
```

325 de 384 

```
      <ser:consultarTiposDatosAdicionalesResponse>
         <arrayTiposTributo>
            <codigoDescripcion>
               <codigo>short</codigo>
               <descripcion>string</descripcion>
            </codigoDescripcion>
         </arrayTiposTributo>
         <evento>
            <codigo>short</codigo>
            <descripcion>string</descripcion>
         </evento>
      </ser:consultarTiposDatosAdicionalesResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

326 de 384 

Donde: 

###### **<consultarTiposDatosAdicionalesResponse>** es del tipo **ConsultarTiposDatosAdicionalesResponseType** <u>, que contiene los siguientes elementos</u> 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|arrayTiposDatosAdicionales|Devuelve el<br>universo de<br>Datos<br>Adicionales<br>permitidos.|S|ArrayCodigosDescripcionesType|
||Contiene, de<br>existir, un|||
|evento|anuncio<br>informativo<br>del sistema.|N|CodigoDescripcionType|



##### **Ejemplo para “Consultar Tipos de Datos Adicionales”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarTiposDatosAdicionalesRequest>
         <authRequest>
            <token>Un string</token>
            <sign>Unstring</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
      </ser:consultarTiposDatosAdicionalesRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
   <soapenv:Header/>
   <soapenv:Body>
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0334-00.png)


```
      <ser:consultarTiposDatosAdicionalesResponse>
         <arrayTiposDatosAdicionales>
            <codigoDescripcion>
               <codigo>1</codigo>
               <descripcion>Datos adicionales para Entes Reguladores
[…]</descripcion>
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>2</codigo>
               <descripcion> Datos adicionales para Empresas Promovidas
[…]</descripcion>
            </codigoDescripcion>
      .
      .
      .
         </arrayTiposDatosAdicionales>
      </ser:consultarTiposDatosAdicionalesResponse>
   </soapenv:Body>
</soapenv:Envelope>
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0335-00.png)


#### **Consultar Actividades Vigentes (consultarActividadesVigentes)** 

Este método permite consultar las actividades vigentes para el contribuyente en las bases del organismo. Las mismas podran ser vinculadas de manera optativa a los comprobantes generados por CAE o CAEA mediante los métodos de autorizacion de comprobantes CAE e informacion de comprobantes CAEA. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0335-05.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0335-06.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarActividadesVigentesRequest>
         <authRequest>
            <token>string</token>
            <sign>string</sign>
            <cuitRepresentada>long</cuitRepresentada>
         </authRequest>
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0336-00.png)


```
      </ser:consultarActividadesVigentesRequest>
```

```
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

###### **<authRequest>** es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el WSAA|S|string|--|
|cuitRepresentada|CUIT del Contribuyente que<br>realiza la consulta|S|long|11|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0336-08.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0336-09.png)



![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0337-00.png)


```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarActividadesVigentesResponse>
         <arrayActividades>
            <actividad>
               <codigo>long</codigo>
         <orden>long</orden>
               <descripcion>string</descripcion>
            </actividad>
         </arrayActividades>
         <arrayErrores>
      <codigoDescripcion>
   <codigo>short</codigo>
   <descripcion>string</descripcion>
      </codigoDescripcion>
         </arrayErrores>
         <evento>
            <codigo>short</codigo>
            <descripcion>string</descripcion>
         </evento>
      </ser:consultarActividadesVigentesResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<consultarActividadesVigentesResponse>** es del tipo **ConsultarActividadesVigentesResponseType** <u>, que contiene los siguientes elementos</u> 

|**Campo/Grupo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|arrayActividades|Retorna el conjunto<br>de actividades<br>vigentes para el<br>contribuyente a la|N|ArrayActividadesVigentesType|




![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0338-00.png)


||fecha de ejecución|||
|---|---|---|---|
|arrayErrores|Si la solicitud fue<br>rechazada, detalla<br>el o los motivos<br>que dieron origen<br>al rechazo.|N|CodigoDescripcionType|
|evento|Contiene, de<br>existir, un anuncio<br>informativo del<br>sistema.|N|CodigoDescripcionType|



##### **Ejemplo para “Consultar Tipos de Datos Adicionales”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarTiposDatosAdicionalesRequest>
         <authRequest>
            <token>Un string</token>
            <sign>Unstring</sign>
            <cuitRepresentada>66666666666</cuitRepresentada>
         </authRequest>
      </ser:consultarTiposDatosAdicionalesRequest>
   </soapenv:Body>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:consultarTiposDatosAdicionalesResponse>
         <arrayTiposDatosAdicionales>
            <codigoDescripcion>
               <codigo>1</codigo>
               <descripcion>Datos adicionales para Entes Reguladores
[…]</descripcion>
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0339-00.png)


```
            </codigoDescripcion>
            <codigoDescripcion>
               <codigo>2</codigo>
               <descripcion> Datos adicionales para Empresas Promovidas
[…]</descripcion>
            </codigoDescripcion>
      .
      .
      .
         </arrayTiposDatosAdicionales>
      </ser:consultarTiposDatosAdicionalesResponse>
   </soapenv:Body>
</soapenv:Envelope>
```


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0340-00.png)


#### **Dummy** 

Permite verificar el funcionamiento del presente WS. 

##### **Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
   <soapenv:Header/>
   <soapenv:Body/>
</soapenv:Envelope>
```

##### **Mensaje de Respuesta** 

Retorna el resultado de la verificación de los elementos principales de infraestructura del servicio. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
   <soapenv:Header/>
   <soapenv:Body>
      <ser:dummyResponse>
         <appserver>string</appserver>
         <authserver>string</authserver>
         <dbserver>string</dbserver>
      </ser:dummyResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0341-01.png)


**<dummyResponse>** detalla el resultado de la validación, contiene los siguientes campos: 

###### **<dummyResponse>** 

|**Campo/Grupo**|**Detalle**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|appserver|Servidor de aplicaciones|S|string|
|authserver|Servidor de base de datos|S|string|
|dbserver|Servidor de autenticacion|S|string|



##### **Ejemplo para “Dummy”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
   <soapenv:Header/>
   <soapenv:Body/>
</soapenv:Envelope>
```

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ser="http://impl.service.wsmtxca.afip.gob.ar/service/">
```

```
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

## **Definición de tipos de datos** 

### **_Simple Types_** 

|**Type**|**Tipo de dato**<br>**primitivo**|**Restricción**|
|---|---|---|
|CodigoTipoAutorizacionSimpleType|string|Conjunto de valores<br>permitidos: { 'A', 'E' }|
|NumeroPuntoVentaSimpleType|int|Puede tomar los valores<br>comprendidos en el<br>intervalo desde 1 hasta<br>99998|
|NumeroComprobanteSimpleType|long|Valores comprendidos en<br>el intervalo desde 1 hasta<br>99999999|
|ResultadoSimpleType|string|Conjunto de valores<br>permitidos: { 'A', 'O', 'R' }|
|SiNoSimpleType|string|Conjunto de valores<br>permitidos: { 'S', 'N' }|
|ImporteTotalSimpleType|decimal|Total de dígitos 15 (13<br>enteros y 2 decimales).<br>Valor mínimo permitido 0<br>Valor máximo permitido<br>9999999999999.99|
|||Total de dígitos 18 (12<br>enteros y 6 decimales).|
|DecimalSimpleType|decimal|Valor mínimo permitido 0<br>Valor máximo permitido<br>999999999999.999999|
|ImporteSubtotalSimpleType|decimal|Total de dígitos 15 (13<br>enteros y 2 decimales).<br>Valor mínimo permitido<br>-9999999999999.99<br>Valor máximo permitido<br>-9999999999999.99|
|PorcentajeSimpleTypedecimal|Total de dígitos 5 (3<br>enteros y 2<br>decimales). Valor<br>mínimo permitido 0||



336 de 384 

Valor máximo permitido 100 

337 de 384 

### **_Complex Types (genéricos)_** 

**ArrayCodigosDescripcionesType** es un Array de <codigoDescripcion> del tipo CodigoDescripcionType 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0344-02.png)


<codigoDescripcion> 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|codigo|codigo|S|short|4|
|descripcion|descripción|S|string|2000|



**ArrayCodigosDescripcionesStringType** es un Array de <codigoDescripcion> que es del tipo <CodigoDescripcionStringType> 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0344-06.png)


###### **<codigoDescripcion>** 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|codigo|codigo|S|string|4|
|descripcion|descripción|S|string|2000|



338 de 384 

###### **ComprobanteType** contiene los datos de un comprobante. 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0345-01.png)


###### **ComprobanteType** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|codigoTipoComprobante|Tipo de comprobante. Para<br>consultar los posibles valores<br>ver método:<br>_consultarTiposComprobante_|S|short|3|
|numeroPuntoVenta|Número del punto de venta<br>por el cual se emite el<br>comprobante|S|NumeroPunto<br>VentaSimpleT<br>ype|5|
|numeroComprobante|Número del comprobante|S|NumeroComp<br>robanteSimpl<br>eType|8|
|fechaEmision|Fecha de emisión del<br>comprobante|N|date|--|



339 de 384 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|codigoTipoAutorizacion|Indica el tipo del código de<br>autorización. Ej.<br>E: CAE (Código de<br>Autorización Electrónico) A:<br>CAEA (Código de Autorización<br>Electrónico Anticipado)|N|CodigoTipoAu<br>torizacionSim<br>pleType|1|
|codigoAutorizacion|Código de autorización<br>(Código de Autorización<br>Electrónico o Código de<br>Autorización Electrónico<br>Anticipado, según lo indique<br>el campo<br>codigoTipoAutorizacion)|N|long|14|
|fechaVencimiento|Fecha de vencimiento del<br>código de autorización|N|date|--|
|codigoTipoDocumento|Código de documento del<br>receptor del comprobante.<br>Los posibles valores pueden<br>ser consultados en el método<br>_consultarTiposDocumento_|N|short|2|
|numeroDocumento|Número de documento del<br>receptor del comprobante|N|long|11|
|condicionIVAReceptor|Condición de IVA del Receptor<br>la combinación de este campo<br>y el campo<br>consultarCondicionesIVARece<br>ptor|N|short|2|
|importeGravado|Importe neto total de<br>conceptos gravados|N|ImporteSubtot<br>alSimpleType|15.2|
|importeNoGravado|Importe total de conceptos no<br>gravados.|N|ImporteSubtot<br>alSimpleType|15.2|
|importeExento|Importe total de conceptos<br>exentos|N|ImporteSubtot<br>alSimpleType|15.2|
|importeSubtotal|Importe subtotal del<br>comprobante|S|ImporteSubtot<br>alSimpleType|15.2|
|importeOtrosTributos|Importe total de Otros<br>Tributos|N|ImporteTotalSi<br>mpleType|15.2|
|importeTotal|Importe total del<br>comprobante|S|ImporteTotalSi<br>mpleType|15.2|
|codigoMoneda|Código de la moneda en que<br>se emite el comprobante.|S|string|3|
|cotizacionMoneda|Tipo de cambio<br>Total de dígitos 10 (4 enteros|N|decimal|10.6|



340 de 384 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
||y 6 decimales)<br>Mayor a cero.<br>Máximo permitido:<br>9999.999999||||
|cancelaEnMismaMoneda<br>Extranjera|Indicador que denota que el<br>pago de la factura (no<br>habilitado para Notas de<br>Crédito y Débito) se realizara<br>en la misma moneda<br>extranjera que esta misma.<br>Puede ser S, N o Vacío. Para<br>mas detalle sobre este campo<br>consultar elAnexo Monedas<br>BNA|N|string|1<br>(máx)|
|observaciones|Observaciones comerciales<br>(Importante: NO es necesario<br>completar con espacios)|N|string|2000<br>(máx)|
||Concepto incluido en el<br>comprobante. Valores<br>permitidos:||||
|codigoConcepto|1: Productos<br>2: Servicios<br>3: Productos y Servicios|S|short|2|
|fechaServicioDesde|Fecha desde del servicio|N|date|--|
|fechaServicioHasta|Fecha hasta del servicio|N|date|--|
|fechaVencimientoPago|Fecha de vencimiento para el<br>pago.|N|date|--|
|fechaHoraGen|Fecha/Hora de generación,<br>formato AAAA-MM-<br>DDTHH:MM:SS<br>Campo exclusivo para<br>comprobantes emitidos con<br>puntos de venta CAEA|N|dateTime|--|
|arrayComprobantesAso<br>ciados|Array.  Detalle de los<br>comprobantes asociados al<br>comprobante que se solicita<br>autorizar.|N|ArrayCompro<br>bantesAsocia<br>dosType|--|
|periodoComprobantesA<br>sociados|Detalle del periodo de los<br>comprobantes asociados al<br>comprobante que se solicita<br>autorizar|N|PeriodoComp<br>robantesAsoci<br>adosType|--|
|arrayOtrosTributos|Array. Detalle de los tributos|N|ArrayOtrosTri|--|



341 de 384 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
||alistados en el comprobante.||butosType||
|arrayItems|Array. Detalle de los ítems<br>que componen el<br>comprobante.|S|ArrayItemsTy<br>pe|--|
|arraySubtotalesIVA|Array. Detalle de las Alícuotas<br>de IVA e importes de IVA<br>liquidados en  el comprobante|N|ArraySubtotal<br>esIVAType|--|
|arrayDatosAdicionales|Array. Detalle de los datos<br>adicionales incluidos en el<br>comprobante con sus<br>respectivos valores|N|ArrayDatosAd<br>icionalesType|--|
|arrayCompradores|Array. Detalle de los<br>compradores incluidos en el<br>comprobante para respaldar<br>las operaciones de venta de<br>bienes muebles registrables a<br>un conjunto de adquirentes|N|ArrayCompra<br>doresType|--|
|arrayActividades|Array. Detalle de las<br>actividades incluidas en el<br>comprobante con sus<br>respectivos códigos|N|ArrayActivida<br>desType||



**<arrayComprobantesAsociados>** es del tipo **ArrayComprobantesAsociadosType,** <u>que es un array de</u> **<comprobanteAsociado>** del tipo **ComprobanteAsociadoType.** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0348-02.png)


De corresponder, se detallan el o los comprobantes asociados al comprobante que se envía en la solicitud. 

Está compuesto por los siguientes campos: 

342 de 384 

###### **<comprobanteAsociado>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|codigoTipoComprobante|Código que identifica al<br>tipo de comprobante.<br>Valores permitidos:<br>consultar método<br>_consultarTiposComproban_<br>_te_|S|short|3|
|numeroPuntoVenta|Número del punto de<br>venta|S|NumeroPuntoV<br>entaSimpleTyp<br>e|5|
|numeroComprobante|Número de Comprobante|S|NumeroCompro<br>banteSimpleTy<br>pe|8|
|cuit|CUIT del emisor de<br>comprobante|N|long|11|
|fechaEmision|Fecha de Emisión del<br>comprobante|N|date|--|



**<periodoComprobantesAsociados>** es del tipo **<u>periodoComprobantesAsociadosType</u>** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0349-03.png)


De corresponder, se detalla el período del o de los comprobantes asociados al comprobante que se envía en la solicitud. 

Está compuesto por los siguientes campos: 

###### **< periodoComprobantesAsociados >** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|fechaDesde|Fecha Desde del periodo<br>Emisión del o de los<br>comprobante/s<br>asociado/s|S|date|--|
|fechaHasta|Fecha Desde del periodo|S|Date|--|



343 de 384 

|**Campo**|**Descripción**|**Oblig**<br>**Tipo**|**Long**|
|---|---|---|---|
||Emisión del o de los<br>comprobante/s<br>asociado/s|||
|**<arrayOtrosTributos>** <br>**<otroTributo>**del tipo|es del tipo**ArrayOtrosTr**<br>**OtroTributoType.**|**ibutosType,**que es un array|de|




![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0350-01.png)


De corresponder se detallan el o los tributos incluidos en el comprobante ingresado en la solicitud. Está formado por los siguientes campos: 

###### **<otroTributo>** 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|codigo|Código de tributo. Para<br>obtener los posibles<br>valores consultar<br>método<br>_consultarTiposTributo_|S|short|2|
|decripcion|Descripción del tributo|N|string|25|
|baseImponible|Base imponible|S|ImporteTotalSimpleType|15.2|
|importe|Importe del tributo|S|ImporteTotalSimpleType|15.2|



344 de 384 

**<arrayItems>** es del tipo **ArrayItemsType,** que es un array de **<Item>** del tipo **ItemType** . 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0351-01.png)


Detalle de los ítems que integran el comprobante. Todos los comprobantes deben contener al menos un ítem. Cada ítem se compone de los siguientes campos: 

<item> 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|unidadesMtx|Unidad de Referencia del<br>código Producto/Servicio.<br>Cuando la<br>comercialización de los<br>productos se realice en<br>presentaciones distintas a<br>la unidad de consumo<br>minorista o presentación<br>al consumidor final, a la<br>que hace referencia la<br>codificación del producto,<br>se deberán indicar las<br>cantidades de unidades<br>de consumo minoristas<br>contenidas en la<br>presentación que se<br>comercializa. En caso que<br>el producto ya se<br>encuentre individualizado<br>en su unidad de consumo<br>minorista, la unidad de<br>referencia deberá ser<br>igual a UNO (1)|N|int|6|
|codigoMtx|Código de|N|string|13|



345 de 384 

|**Campo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
||Producto/Servicio.<br>Deberán corresponder a<br>la estructura provista por<br>la ASOCIACION<br>ARGENTINA DE<br>CODIFICACION DE<br>PRODUCTOS<br>COMERCIALES —CODIGO<br>—, códigos GTIN 13,<br>GTIN 12 y GTIN 8,<br>correspondientes a la<br>unidad de consumo<br>minorista o presentación<br>al consumidor final|||(máx)|
|codigo|Código interno asignado<br>por la empresa<br>(Importante: NO es<br>necesario completar con<br>espacios)|N|string|50<br>(máx)|
|descripcion|Descripción del Producto<br>(Importante: NO es<br>necesario completar con<br>espacios)|S|string|4000<br>(máx.)|
|cantidad|Cantidad|N|DecimalSimpleTyp<br>e|18.6|
|codigoUnidadMedida|Unidad de medida.<br>Consultar método<br>_consultarUnidadesMedida_|S|short|2|
|precioUnitario|Precio Unitario. Para<br>comprobantes clase “A”<br>_no_de incluir el IVA, en<br>cambio para los clase “B”<br>_si_debe incluir IVA.|N|DecimalSimpleTyp<br>e|18.6|
|importeBonificacion|Importe Descuento o<br>Bonificación|N|DecimalSimpleTyp<br>e|18.6|
|codigoCondicionIVA|Código de IVA. Para<br>obtener los posibles<br>valores consultar método<br>_consultarCondicionesIVA_|S|short|2|
|importeIVA|Importe IVA según<br>codigoCondicionIVA<br>indicado|N|ImporteSubtotalSi<br>mpleType|15.2|
|importeItem|Importe total del ítem|S|ImporteSubtotalSi<br>mpleType|15.2|



346 de 384 

347 de 384 

###### **<arraySubtotalesIVA>** es del tipo **ArraySubtotalesIVAType,** que es un array de **<subtotalIVA>** del tipo **SubtotalIVAType.** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0354-01.png)


De corresponder se detallan las alícuotas de IVA incluidas en el comprobante con sus respectivos importes.  Se compone de los siguientes campos: 

###### **<subtotalIVA>** 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Long**|
|---|---|---|---|---|
|codigo|Código de IVA. Para<br>obtener los posibles<br>valores consultar<br>método<br>_consultarAlicuotasIVA_|S|short|2|
|importe|Importe liquidado según<br>la alícuota de IVA<br>indicada en el campo<br><codigo>|S|ImporteSubtotalSimpleT<br>ype|15.2|



348 de 384 

**<arrayDatosAdicionales>** es del tipo **ArrayDatosAdicionalesType,** que es un array de **<datoAdicional>** del tipo **DatoAdicionalType.** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0355-01.png)


De corresponder se detallan los datos adicionales incluidos en el comprobante con sus respectivos valores.  Se compone de los siguientes campos: 

###### **<datoAdicional>** 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Long**|
|---|---|---|---|---|
|T|Identificador del tipo de dato adicional|S|short|4|
|c1|Campo multipropósito 1<br>(el significado de los campos c1…c6<br>dependerá del valor indicado en t)|N|string|50<br>(máx)|
|c2|Campo multipropósito 2|N|string|50<br>(máx)|
|c3|Campo multipropósito 3|N|string|50<br>(máx)|
|c4|Campo multipropósito 4|N|string|50<br>(máx)|
|c5|Campo multipropósito 5|N|string|50<br>(máx)|
|c6|Campo multipropósito 6|N|string|50|



349 de 384 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Long**<br>(máx)|
|---|---|---|---|---|



**<arrayCompradores>** es del tipo **ArrayCompradoresType,** que es un array de **<comprador>** del tipo **CompradoresType.** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0356-02.png)


###### **<comprador>** 

|**Campo**|**Descripción**|**Obligat**<br>**orio**|**Tipo**|**Long.**|
|---|---|---|---|---|
|codigoTipoDocu<br>mento|Código de documento del<br>comprador. Los posibles valores<br>pueden ser consultados en el<br>método_consultarTiposDocumento_|S|short|2|
|numeroDocum<br>ento|Número de documento del<br>comprador|S|long|11|
|porcentaje|Porcentaje de la titularidad del<br>bien|S|PorcentajeSi<br>mpleType|5.2|



**ArrayActividadesType** es un Array de <actividad> que es del tipo <ActividadType> 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0356-06.png)


350 de 384 

###### **<ActividadType>** 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
||Código de la Actividad||||
|codigo|registrada en las bases de<br>ARCA|S|long|6|



**ArrayActividadesVigentesType** es un Array de <actividad> que es del tipo <ActividadVigenteType> 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0357-03.png)


###### **<ActividadVigenteType>** 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|codigo|Código de la Actividad<br>registrada en las bases de<br>ARCA|S|long|6|
|orden|Orden dentro de las Actividades<br>registradas en las bases de<br>ARCA|S|long|3|
|descripcion|Descripción|S|string|200|



351 de 384 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0358-00.png)


###### **ConsultaCondicionesIVARequestType** 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0358-02.png)


###### **<ConsultaCondicionesIVARequestType>** 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|codigoTipoCompr<br>obante|Código de Tipo de Comprobante<br>para el que se quiere obtener<br>las posibles Condiciones de IVA<br>que el Receptor podría adoptar<br>al momento de la autorización<br>del comprobante ya sea CAE o<br>CAEA|S|short|3|



Definición de tipos de datos 

## **Anexo** 

### **_Rubros de Actividades y Remitos_** 

Al momento de informar o autorizar un comprobante (CAE o CAEA), es posible asociar al mismo un cojunto de actividades que serán identificadas como pertenecientes a un “Rubro” si el mismo existe dentro del servicio, o a un Rubro “Otros” en caso de no existir. Los Rubros son excluyentes entre si, es decir un conjunto de actividades identificadas con un Rubro, no pueden pertenecer a otro. Para identificar a que Rubro pertenece un conjunto de actividades, existen dos posibilidades, que el conjunto completo de códigos de actividad pertenezca a un Rubro en particular o bien que además de esto ultimo existan algunas actividades que pertenecen al Rubro “Otros” (es decir aun no poseen un Rubro en particular). Casos Posibles: 

Caso 1 - Se Informa o Autoriza (CAE o CAEA) un comprobante con los siguientes códigos de actividad: 

- 101040 - MATANZA DE GANADO EXCEPTO EL BOVINO Y PROCESAMIENTO DE SU CARNE (INCLUYE GANADO OVINO, PORCINO, EQUINO, ETC.) 

- 101099 - MATANZA DE ANIMALES N.C.P. Y PROCESAMIENTO DE SU CARNE, ELABORACIÓN DE SUBPRODUCTOS CÁRNICOS N.C.P. (INCLUYE PRODUCCIÓN DE CARNE FRESCA, REFRIGERADA O CONGELADA DE LIEBRE, CONEJO, ANIMALES DE CAZA, ETC.) 

Este caso es Valido, ya que todas las actividades declaradas pertenecen al Rubro “Compra y Venta de Carne”. 

Caso 2 - Se Informa o Autoriza (CAE o CAEA) un comprobante con los siguientes códigos de actividad: 

- 101040 - MATANZA DE GANADO EXCEPTO EL BOVINO Y PROCESAMIENTO DE SU CARNE (INCLUYE GANADO OVINO, PORCINO, EQUINO, ETC.) 

- 101099 - MATANZA DE ANIMALES N.C.P. Y PROCESAMIENTO DE SU CARNE, ELABORACIÓN DE SUBPRODUCTOS CÁRNICOS N.C.P. (INCLUYE PRODUCCIÓN DE CARNE FRESCA, REFRIGERADA O CONGELADA DE LIEBRE, CONEJO, ANIMALES DE CAZA, ETC.) 

- 464141 – VENTA AL POR MAYOR DE PIELES Y CUEROS CURTIDOS Y SALADOS 

Este caso es Valido, ya que si bien, no todas las actividades declaradas pertenecen al Rubro “Compra y Venta de Carne”, las que no pertenecen tampoco tienen un Rubro identificado, pertenecen al Rubro “Otros”, en este caso la actividad de código 464141. 

Caso 3 - Se Informa o Autoriza (CAE o CAEA) un comprobante con los siguientes códigos de actividad: 

353 de 384 

Definición de tipos de datos 

- 101040 - MATANZA DE GANADO EXCEPTO EL BOVINO Y PROCESAMIENTO DE SU CARNE (INCLUYE GANADO OVINO, PORCINO, EQUINO, ETC.) 

- 101099 - MATANZA DE ANIMALES N.C.P. Y PROCESAMIENTO DE SU CARNE, ELABORACIÓN DE SUBPRODUCTOS CÁRNICOS N.C.P. (INCLUYE PRODUCCIÓN DE CARNE FRESCA, REFRIGERADA O CONGELADA DE LIEBRE, CONEJO, ANIMALES DE CAZA, ETC.) 

- 461039 – VENTA AL POR MAYOR EN COMISIÓN O CONSIGNACIÓN DE ALIMENTOS, BEBIDAS Y TABACO N.C.P. 

Este caso es Invalido, ya que si bien, la mayoría de las actividades declaradas pertenecen al Rubro “Compra y Venta de Carne”, las que no pertenecen tienen un Rubro identificado, en este caso la actividad de código 461039 pertenecen al Rubro “Tabaco”, es por esto que no es posible identificar al conjunto de actividades por un Rubro o el otro y como consecuencia el comprobante será rechazado u observado según corresponda. 

En funcion del Rubro al que pertenezca el conjunto de Actividades, se permitirá asociar Remitos que se encuentren en una situación valida dentro de las bases de ARCA. Al ser opcional el conjunto de actividades, de no indicar por lo menos una, no se podrá identificar el Rubro y por ende no se podrá validar el o los remitos asociados en el caso de ser sectoriales (88, 990, 993, 994, 995, 997), lo cual generara un rechazo o una observación según corresponda (códigos 184, 284, 384, 484). Las asociaciones posibles son las siguientes: 

|**Rubro**|**Codigos**<br>**Actividades**|**Descripcion de Actividades**|**Tipos de Remitos**<br>**Asociables**|
|---|---|---|---|
||461039|VENTA AL POR MAYOR EN COMISIÓN O<br>CONSIGNACIÓN DE ALIMENTOS, BEBIDAS Y<br>TABACO N.C.P.|**Remito Tabaco**<br>**Acondicionado**<br>**(Codigo 88) o**<br>**Remito Tabaco en**|
||463300|VENTA AL POR MAYOR DE CIGARRILLOS Y<br>PRODUCTOS DE TABACO|<br>**Hebras (Codigo**<br>**990)**|
|**Tabaco**|120010|PREPARACIÓN DE HOJAS DE TABACO|**Remito Tabaco**<br>**Acondicionado**<br>**(Codigo 88)**|
||120099|ELABORACIÓN DE PRODUCTOS DE TABACO<br>N.C.P.|**Remito Tabaco en**<br>**Hebras (Codigo**<br>**990)**|



354 de 384 

Definición de tipos de datos 

355 de 384 

Definición de tipos de datos 

|**Rubro**|**Codigos**<br>**Actividades**|**Descripcion de Actividades**|**Tipos de Remitos**<br>**Asociables**|
|---|---|---|---|
||469090|VENTA AL POR MAYOR DE<br>MERCANCÍAS N.C.P.||
||471120|VENTA AL POR MENOR EN<br>SUPERMERCADOS||
||471130|VENTA AL POR MENOR EN<br>MINIMERCADOS||
||472120|VENTA AL POR MENOR DE PRODUCTOS<br>DE ALMACÉN Y DIETÉTICA||
|**Harina**|472190|VENTA AL POR MENOR DE PRODUCTOS<br>ALIMENTICIOS N.C.P., EN COMERCIOS<br>ESPECIALIZADOS|**Remito Harina en**<br>**Camion (Codigo**<br>**993) o Remito**<br>**Harina en Tren**|
||106110|MOLIENDA DE TRIGO|**(Codigo 994)**|
||463159|VENTA AL POR MAYOR DE PRODUCTOS<br>Y SUBPRODUCTOS DE MOLINERÍA<br>N.C.P.||
||463180|VENTA AL POR MAYOR EN<br>SUPERMERCADOS MAYORISTAS DE<br>ALIMENTOS||
||463199|VENTA AL POR MAYOR DE PRODUCTOS<br>ALIMENTICIOS N.C.P.||



356 de 384 

Definición de tipos de datos 

|**Rubro**|**Codigos**<br>**Actividades**|**Descripcion de Actividades**|**Tipos de Remitos**<br>**Asociables**|
|---|---|---|---|
||101040|MATANZA DE GANADO EXCEPTO EL<br>BOVINO Y PROCESAMIENTO DE SU CARNE<br>(INCLUYE GANADO OVINO, PORCINO,<br>EQUINO, ETC.)||
||101099|MATANZA DE ANIMALES N.C.P. Y<br>PROCESAMIENTO DE SU CARNE,<br>ELABORACIÓN DE SUBPRODUCTOS<br>CÁRNICOS N.C.P. (INCLUYE PRODUCCIÓN<br>DE CARNE FRESCA, REFRIGERADA O<br>CONGELADA DE LIEBRE, CONEJO,<br>ANIMALES DE CAZA, ETC.)||
|**Compra y Venta**<br>**de Carne**|101011|MATANZA DE GANADO BOVINO (INCLUYE<br>BÚFALOS)|**Remito Carnico**<br>**(Codigo 995)**|
||101012|PROCESAMIENTO DE CARNE DE GANADO<br>BOVINO||
||463121|VENTA AL POR MAYOR DE CARNES ROJAS<br>Y DERIVADOS (INCLUYE ABASTECEDORES<br>Y DISTRIBUIDORES DE CARNE)||
||461031|OPERACIONES DE INTERMEDIACIÓN DE<br>CARNE - CONSIGNATARIO DIRECTO -||
||461032|OPERACIONES DE INTERMEDIACIÓN DE<br>CARNE EXCEPTO CONSIGNATARIO<br>DIRECTO (INCLUYE MATARIFES<br>ABASTECEDORES DE CARNE, ETC.)||



357 de 384 

Definición de tipos de datos 

### **_Cotización Monedas del Banco de la Nación Argentina_** 

De acuerdo con el manejo de la cotización en los casos en que se indique que el pago de la factura se realizará en la misma moneda extranjera en la que está expresada, conforme a lo dispuesto por la Resolución General N° 5616/2024, se pone a disposición una tabla de monedas con las cotizaciones del Banco de la Nación Argentina. Para estas monedas, al indicar el campo "cancelaEnMismaMonedaExtranjera" al momento de informar o autorizar la factura (CAE o CAEA), se podrá obtener automáticamente la cotización correspondiente sin necesidad de especificarla a través del campo "cotizacionMoneda". Si se incluye este último campo, se ha especificado también "cancelaEnMismaMonedaExtranjera", si se trata de alguna de las monedas incluidas en la tabla y existe una cotización de dicha moneda en las bases de ARCA, la cotización informada deberá coincidir exactamente con la registrada en el campo "cotizacionMoneda". Monedas del Banco de la Nación Argentina para las que se puede obtener una cotización automática: 

|**Código**|**Descripción**|
|---|---|
|9|Franco Suizo|
|14|Coronas Danesas|
|15|Coronas Noruegas|
|16|Coronas Suecas|
|18|Dólar Canadiense|
|19|Yenes|
|21|Libra Esterlina|
|26|Dólar Australiano|
|60|Euro|
|64|Yuan|
|DOL|Dólar Estadounidense|
|2|Dólar Libre EEUU|



Cabe aclarar que la fecha utilizada para obtener la cotización al momento de informar o autorizar la factura (CAE o CAEA) se obtiene de la siguiente forma: 

- Si la fecha de emisión de la factura es mayor o igual a la fecha actual, se toma como base esta ultima y se obtiene el día hábil anterior a la misma. 

- Si la fecha de emisión de la factura es menor a la fecha actual, se toma como base la fecha de emisión del comprobante y se obtiene el día hábil anterior a la misma. 

358 de 384 

Definición de tipos de datos 

En cualquier caso para acceder a esta funcionalidad de calculo automático de cotización se debe enviar el campo "cancelaEnMismaMonedaExtranjera", la moneda especificada debe pertenecer a la tabla y adicionalmente debe haber cotización para la fecha calculada mas arriba. 

359 de 384 

Definición de tipos de datos 

### **_Histórico de Modificaciones_** 

|Versión|Fecha|Descri|pción|
|---|---|---|---|
|V0|09/09/2010|Versió|n inicial del documento|
|V0.1|18/03/2011|Versió|n correspondiente al Release 0.1|
|||Agrega<br>a)|dos:<br> MétodoAutorizar un Ajuste IVA CAE<br>(autorizarAjusteIVA)|
|||b)|MétodoInformar un Ajuste IVA CAEA<br>(informarAjusteIVACAEA)|
|||c)<br>d)|MétodoConsultar Tipos de Datos<br>Adicionales<br>(consultarTiposDatosAdicionales)<br>.<br> En el método para autorizar un<br>comprobante CAE se agregaron los<br>controles correspondientes a los errores<br>131,132,133,134,135 y 145 en<br>validaciones excluyentes (rechazo).|
|||e) <br>f)|En el método para autorizar un<br>comprobante CAE se agregó el control<br>correspondiente al error 130 en<br>validaciones no excluyentes (observación).<br>En el método para autorizar un<br>comprobante CAE se agregó el control<br>correspondiente al error 202 para el<br>número de punto de venta de<br>comprobante asociado, validaciones<br>excluyentes (rechazo).|
|||g) <br>h) <br>i)|En el método para autorizar un<br>comprobante CAE se agregaron los<br>controles correspondientes a los errores<br>402 y 403 para el campo <codigo> de<br><subtotalIVA>, validaciones excluyentes<br>(rechazo).<br> En el método informar un comprobante<br>CAEA se agregaron los controles<br>correspondientes a los errores 734, 735,<br>737, 738, 749, 803, 1002, y 1003.<br>En las validaciones de negocio para el<br>método informar un CAEA como no<br>utilizado para un punto de venta, se<br>agregaron los controles correpondientes a|



360 de 384 

Definición de tipos de datos 

||los errores 1206 y 1207.|
|---|---|
|j)|En las validaciones de negocio para el<br>método informar un CAEA como no<br>utilizado, se agregó el control<br>correpondiente al error 1208.|
|Modific|aciones:|
|k)|Se habilitó la condición de sujeto no<br>categorizado para receptores de<br>comprobantes B.|
|l)|Se cambiaron redacciones de descripciones<br>de errores y validaciones para su mejor<br>interpretación.|
|m)|La logitud del campo <codigoMtx> se pasó<br>14 a 13 posiciones.|
|n)|Se agrego el array opcional de datos<br>adicionales a la estructura de<br>C<br>omprobanteType<br>.|
|o)|El campo <importeOtrosTributos> se pasó<br>de obligatorio a no obligatorio.|
|p)|En el método Consultar Cotización Moneda<br>(consultarCotizacionMoneda<br>),se cambió el<br>número de código de error 1500 por 1600.|
|q)|En el método para autorizar un<br>comprobante CAE, se cambió y modificó el<br>error 128 de validaciones no excluyentes<br>(observación) a excluyentes (rechazo).|
|r)|En el método para informar un<br>comprobante CAEA se cambió el resultado<br>de la validación de Rechaza a Observa<br>para los controles correspondientes a los<br>errores 708 y 800.|
|s)|En el método para informar un<br>comprobante CAEA se cambió el resultado<br>de la validación de Observa a Rechaza<br>para el control correspondiente al error<br>718.|
|Elimina|dos:|
|a)|En las validaciones excluyentes de negocio<br>para el método autorizar comprobantes, se<br>sacaron las validaciones correspondientes<br>a los códigos de error 118 y 119 por|



361 de 384 

Definición de tipos de datos 

|||b) <br>c)<br>d)|pertenecer a validaciones de formato.<br> En las validaciones de negocio excluyentes<br>para el método Solicitar CAEA, se eliminó<br>el control correspondeinte al error 10023.<br>En las validaciones de negocio excluyentes<br>y no excluyentes para el método informar<br>un comprobante CAEA, se eliminaron los<br>controles correspondientes a los errores<br>711, 712, 716 y 1113.<br> En las validaciones de negocio para el<br>método informar un CAEA como no<br>utilizado para un punto de venta, se<br>eliminó el control correpondiente al error<br>1202.|
|---|---|---|---|
|V0.2|04/08/2014|Versió|n correspondiente al Release 0.2|
|||Agrega<br>a) <br>b) <br>Modific<br>a) <br>b) <br>c)|dos:<br> En el método para autorizar un<br>comprobante CAE se agregó el control<br>correspondiente al error 405 en<br>validaciones excluyentes (rechazo).<br> En el método para autorizar un<br>comprobante CAEA se agregó el control<br>correspondiente al error 1005 en<br>validaciones no excluyentes (observación).<br>aciones:<br> En los métodos para autorizar un<br>comprobante CAE y ajuste IVA CAE, se<br>cambiaron los errores 109 y 134 de<br>validaciones excluyentes (rechazo) a no<br>excluyentes (observación).<br> En el método para autorizar un<br>comprobante CAE se modificaron los<br>errores 515, 517, 518 y 519 para<br>contemplar la unidad de medida 95<br>(anulación)<br>En el método para informar un<br>comprobante CAEA se modificaron los<br>errores 1116, 1118, 1119 y 1120 para<br>contemplar la unidad de medida 95<br>(anulación)|



362 de 384 

Definición de tipos de datos 

|||Eliminados:<br>a) En las validaciones excluyentes de negocio<br>para el método autorizar comprobantes, se<br>sacó la validación correspondiente al<br>código de error 504 por pertenecer a<br>validaciones de formato.|
|---|---|---|
|V0.3|01/01/2016|Versión correspondiente al Release 0.3<br>Agregados:<br>a) En las validaciones de los métodos para<br>autorizar un comprobante CAE y ajuste<br>IVA CAE se agregaron los errores 323, 324<br>y 325 que corresponden a los nuevos<br>datos adicionales.|
|||Modificaciones:<br>a) En los métodos para autorizar un<br>comprobante CAE se cambiaron los errores<br>100, 110, 126, 128, 129, 130, 134, 200,<br>401, 514, 515, 516, 517, 519 debido a que<br>se agregaron nuevos tipos de<br>comprobantes.<br>b) En el método ajuste IVA CAE se modificó el<br>error 136, 126, 128, 129, 130, 134, 136,<br>200, 514, 529 y 530 para incluir a los<br>nuevos tipos de comprobantes.<br>c)<br>En los métodos para autorizar un<br>comprobante CAE y ajuste IVA CAE se<br>modificó el error 322 para incluir a los<br>nuevos datos adicionales.|
|V0.4|13/09/2016|Versión correspondiente al Release 0.4<br>Agregados:<br>a) En las validaciones de los métodos para<br>informar un comprobante CAEA y ajuste<br>IVA CAEA se agregaron los códigos: 750,<br>751 y 752 en validaciones no excluyentes<br>(observación).<br>Modificaciones:<br>_a)_ El código 10004 correspondiente a<br>validaciones sobre el emisor ahora es un<br>motivo de observación y se aplica sólo a|



363 de 384 

Definición de tipos de datos 

|||solicitud de CAEA.<br>_b)_ En_CAEAResponseType_se agrega el array<br>no obligatorio_arrayObservaciones_|
|---|---|---|
|V0.5|15/03/2017|Versión correspondiente al Release 0.5<br>Agregados:<br>a) En el elemento <comprobanteAsociado><br>se agregó el campo opcional <cuit><br>b) En las validaciones de los métodos para<br>autorizar un comprobante y ajuste IVA se<br>agregaron los códigos: 203, 204, 205, 206<br>y 207 en validaciones excluyentes.<br>c)<br>En las validaciones de los métodos para<br>informar un comprobante CAEA y ajuste<br>IVA CAEA se agregaron los códigos: 803 y<br>804 en validaciones excluyentes.<br>d) En las validaciones de los métodos para<br>informar un comprobante CAEA y ajuste<br>IVA CAEA se agregaron los códigos: 805,<br>806 y 807 en validaciones no excluyentes<br>(observación).|
|||Modificaciones:<br>a) Se agregaron los códigos de tipos de<br>comprobante 88 y 990 (Remitos de<br>Tabaco) como valores permitidos en<br>comprobantes asociados|
|||Eliminados:<br>a) En las validaciones de los métodos para<br>autorizar un comprobante y ajuste IVA se<br>eliminó el código 126.<br>b) En las validaciones de los métodos para<br>informar un comprobante CAEA y ajuste<br>IVA CAEA se eliminó el código 714.|
|V0.6|28/08/2017|Versión correspondiente al Release 0.6<br>Agregados:<br>a) En_ComprobanteType_se agregó la<br>estructura opcional <arrayCompradores><br>b) En las validaciones de los métodos para<br>autorizar un comprobante y ajuste IVA se|



364 de 384 

Definición de tipos de datos 

|||agregaron los códigos: 420, 421, 422,<br>423, 424, 425, 426, 427, 428, 429, 430,<br>431 y 432 en validaciones excluyentes.<br>c)<br>En las validaciones de los métodos para<br>informar un comprobante CAEA e informar<br>un ajuste de IVA CAEA, se agregó el<br>código 753 en validaciones excluyentes.|
|---|---|---|
|V0.7|04/08/2018|Versión correspondiente al Release 0.7<br>Agregados:<br>a) En_ComprobanteType_se agregó el<br>elemento opcional <fechaHoraGen><br>b) En las validaciones de los métodos para<br>autorizar un comprobante CAE y ajuste<br>IVA se agrego el código 146 en<br>validaciones excluyentes<br>c)<br>En las validaciones de los métodos para<br>informar un comprobante CAEA y ajuste<br>IVA CAEA se agregó el código 754 en<br>validaciones excluyentes y los códigos 755<br>y 756 en validaciones no excluyentes<br>d) En las validaciones del método para<br>solicitar un CAEA se agregaron los códigos:<br>10025 y 10026 en validaciones no<br>excluyentes|
|||Modificaciones:|
|||a) En las validaciones del método para<br>autorizar un comprobante CAE y ajuste<br>IVA se modificó la validación con código<br>103 para el concepto “Productos”<br>b) En las validaciones del método para<br>solicitar un CAEA se modificó el rango de la<br>fecha de envío (validación código 602)<br>c)<br>En las validaciones con códigos: 700, 718,<br>719, 733, 734, 738, 740, 803, 1112, 1130<br>y 1131 se eliminaron las observaciones<br>relacionadas a comprobantes A con<br>leyenda OPERACIÓN SUJETA A RETENCIÓN<br>d) En las validaciones de los métodos para<br>autorizar un comprobante CAE y ajuste<br>IVA se incrementó el tope de<br>comprobantes tipo B de $1000 a $5000<br>(validación código 128)<br>e) En las validaciones de los métodos para|



365 de 384 

Definición de tipos de datos 

|||informar un comprobante CAEA y ajuste<br>IVA CAEA se incrementó el tope de<br>comprobantes tipo B de $1000 a $5000<br>(validación código 718)<br>Eliminados:<br>a) En las validaciones del método para<br>solicitar un CAEA se eliminaron los códigos<br>603 y 10004<br>b) En las validaciones de los métodos para<br>informar un comprobante CAEA e informar<br>un ajuste de IVA CAEA se eliminó el código<br>752|
|---|---|---|
|V0.8|01/10/2018|Versión correspondiente al Release 0.8<br>Modificaciones:<br>a) Se modificó el tipo de datos base de<br>NumeroPuntoVentaSimpleType de short a<br>int, y el valor máximo permitido de 9999 a<br>99998.|
|V0.9|01/05/2019|Versión correspondiente al Release 0.9<br>Modificaciones:<br>a) En las validaciones de los métodos para<br>autorizar un comprobante CAE y ajuste<br>IVA se incrementó el tope de<br>comprobantes tipo B de $5000 a $10000<br>(validación código 128)<br>b) En las validaciones de los métodos para<br>informar un comprobante CAEA y ajuste<br>IVA CAEA se incrementó el tope de<br>comprobantes tipo B de $5000 a $10000<br>(validación código 718)|
|V0.10|01/09/2019|Versión correspondiente al Release 0.10<br>Agregados:<br>a) Se agrega la posibilidad de autorizar<br>comprobantes CAE para el Régimen de<br>Factura Electrónica de Crédito MiPyMe.<br>Tipos de comprobantes 201, 202, 203,<br>206, 207 y 208.|



366 de 384 

Definición de tipos de datos 

|||b) <br>c)<br>d) <br>Modific<br>a) <br>b)|En el elemento<comprobanteAsociado><br>se agregó el campo opcional<br><fechaEmision><br>En las validaciones de los métodos para<br>autorizar un comprobante CAE se<br>agregaron las validaciones excluyentes<br>correspondientes a la emisión de Factura<br>Electrónica de Crédito MiPyME. Códigos:<br>147 a 157, 208 a 223, 302, 326 a 333,<br>433.<br> En las validaciones de los métodos para<br>informar un comprobante CAEA se<br>agregaron las validaciones excluyentes y<br>no excluyentes correspondientes a la<br>emisión de Factura Electrónica de Crédito<br>MiPyME. Códigos: 757 a 775, 808 a 823,<br>923 a 931.<br>aciones:<br> Se agregan nuevos tipos de comprobantes<br>para este sistema. Ver<br>_consultarTiposComprobantes_<br> Se agregan nuevos tipos de datos<br>adicionales para el Régimen de Factura<br>Electrónica de Crédito MiPyMe. Ver<br>_consultarTiposDatosAdicionales_|
|---|---|---|---|
|V0.11|16/01/2020|Versió<br>Agrega<br>a) <br>b)|n correspondiente al Release 0.11<br>dos:<br> En las validaciones de los métodos para<br>autorizar un comprobante CAE se<br>agregaron las validaciones excluyentes<br>correspondientes a la emisión de Factura<br>Electrónica de Crédito MiPyME.<br>Códigos:158.<br> En las validaciones de los métodos para<br>informar un comprobante CAEA se<br>agregaron las validaciones excluyentes<br>correspondientes a la emisión de Factura<br>Electrónica de Crédito MiPyME.<br>Códigos:776.|
|V0.12|12/03/2020|Versió<br>Modific|n correspondiente al Release 0.12<br>aciones:|



367 de 384 

Definición de tipos de datos 

|||a) En las validaciones de los métodos para<br>autorizar un comprobante CAE y ajuste<br>IVA se incrementó el tope de<br>comprobantes tipo B al monto en pesos<br>resultante según RG4444 (validación<br>código 128)<br>b) En las validaciones de los métodos para<br>informar un comprobante CAEA y ajuste<br>IVA CAEA se incrementó el tope de<br>comprobantes tipo B al monto en pesos<br>resultante según RG4444 (validación<br>código 718)|
|---|---|---|
|V0.13|01/07/2020|Versión correspondiente al Release 0.13<br>Adecuaciones en la autorización de notas de<br>débito y crédito a partir de la obligatoriedad de<br>informar comprobante asociado según<br>RESOLUCIÓN GENERAL N° 4.540/2019<br>Modificaciones:<br>a) En las validaciones de los métodos para<br>autorizar un comprobante CAE y ajuste<br>IVA se incorporan las validaciones<br>excluyentes con códigos: 159 a 162, 224 a<br>225, y 2200 a 2201.<br>b) En las validaciones de los métodos para<br>autorizar un comprobante CAE y ajuste<br>IVA se incorporan las validaciones NO<br>excluyentes con códigos: 2202.<br>c)<br>En las validaciones de los métodos para<br>autorizar un comprobante CAE y ajuste<br>IVA se incorporan para el régimen general<br>las validación excluyentes (ya existentes<br>del régimen de factura de crédito): 211,<br>220 a 223.<br>d) En las validaciones de los métodos para<br>autorizar un comprobante CAE y ajuste<br>IVA se quita la validación no excluyente<br>con código 201.<br>e) En las validaciones de los métodos para<br>informar un comprobante CAEA y ajuste<br>IVA CAEA se incorporan las validaciones<br>excluyentes con códigos: 777 a 780, 824 a<br>825, y 2800 a 2801.|



368 de 384 

Definición de tipos de datos 

|||f)<br>En las validaciones de los métodos para<br>informar un comprobante CAEA y ajuste<br>IVA CAEA se incorporan las validaciones<br>NO excluyentes con códigos: 2802.<br>g) En las validaciones de los métodos para<br>informar un comprobante CAEA y ajuste<br>IVA CAEA se incorporan para el régimen<br>general las validación excluyentes (ya<br>existentes del régimen de factura de<br>crédito): 811, 820 a 823.|
|---|---|---|
|V0.14|25/11/2020|Versión correspondiente al Release 0.14<br>Se agrega la obligatoriedad de informar el dato<br>adicional 27 para el Régimen de Factura<br>Electrónica de Crédito MiPyMe. Tipos de<br>comprobantes 201 y 206.|
|||Agregados:<br>a) En las validaciones de los métodos para<br>autorizar un comprobante CAE se<br>agregaron las validaciones excluyentes<br>correspondientes a la emisión de Factura<br>Electrónica de Crédito MiPyME. Códigos:<br>334 a 336.<br>b) En las validaciones de los métodos para<br>informar un comprobante CAEA se<br>agregaron las validaciones excluyentes y<br>no excluyentes correspondientes a la<br>emisión de Factura Electrónica de Crédito<br>MiPyME. Códigos: 932 a 934.|
|V0.15|05/04/2021|Versión correspondiente al Release 0.15<br>Se agregan validaciones sobre emisores y<br>receptores apócrifos. Códigos 10005, 10006, 163<br>y 781.|
|V0.16|03/06/2021|Versión correspondiente al Release 0.16<br>Adecuaciones Ley "REGIMEN DE SOSTENIMIENTO<br>E INCLUSIÓN FISCAL PARA PEQUEÑOS<br>COTRIBUYENTES "<br>Modificaciones:<br>a) En las validaciones de los métodos para<br>autorizar un comprobante CAE y ajuste|



369 de 384 

Definición de tipos de datos 

|||IVA se agregó validación de observación<br>con código 164 al autorizar un<br>comprobante A o A con leyenda<br>OPERACIÓN SUJETA A RETENCIÓN a un<br>receptor monotributista.<br>b) En las validaciones de los métodos para<br>autorizar un comprobante CAE y ajuste<br>IVA se adecuaron las  validaciones con<br>códigos 130, 155, 156 y 431.<br>c)<br>En las validaciones de los métodos para<br>informar un comprobante CAEA y ajuste<br>IVA CAEA se agregó validación de<br>observación con código 782 al informar un<br>comprobante A o A con leyenda<br>OPERACIÓN SUJETA A RETENCIÓN a un<br>receptor monotributista.<br>d) En las validaciones de los métodos para<br>informar un comprobante CAEA y ajuste<br>IVA CAEA se adecuaron las  validaciones<br>con códigos 734, 762 y 763.<br>e) Se modifico la validación 431 para que en<br>los tipos de comprobante A o A con<br>leyenda OPERACIÓN SUJETA A RETENCIÓN<br>en caso de compradores multiples, al<br>menos uno de ellos sea Monotributista o<br>Responsable Inscripto|
|---|---|---|
|V0.17|13/08/2021|Versión correspondiente al Release 0.17|
|||Modificaciones:|
|||a)<br>Se habilita la posibilidad de emitir<br>Facturas Electronicas de Credito de<br>Tipo B (Cod. 206) CAE o CAEA a<br>Receptores Cuya Condición Frente<br>al IVA sea Responsable Inscripto o<br>Monotributista. Anteriormente solo<br>se daba esta posibilidad a<br>Recepotres IVA Excentos. Se<br>modificaron las validaciones<br>asociadas a los códigos 156 y 763.|
|V0.18|20/09/2022|Versión correspondiente al Release 0.18 –<br>Adecuaciónes para las RG  5259/2022 y la RG<br>5264/2022 de Vinculación de Remitos<br>Electronicos. Las validaciones se harán efectivas a<br>partir de las fechas:<br><br>RG 5259/2022 –SectorCarnico:|



370 de 384 

Definición de tipos de datos 

||Optativas a partir del 15/11/2022 y<br>Obligatorias a partir del 15/12/2022|
|---|---|
||RG 5264/2022 – Sector Harinero:<br>Optativas a partir del 01/02/2023 y<br>Obligatorias a partir del 01/03/2023|
|Modific|aciones:|
|a)|Se agrega un nuevo método<br>consultarActividadesVigentes con el<br>objetivo de poder obtener aquellas<br>actividades vigentes para el contribuyente,<br>que se encuentren registradas en las bases<br>de ARCA|
|b)|Se agrega la opción de asociar un conjunto<br>de actividades al comprobante dadas por<br>un array, tanto para autorizar o informar<br>comprobantes CAE o CAEA o ajustes de<br>IVA CAE o CAEA|
|c)|Se agregan nuevos códigos de errores y<br>observaciones para autorizar o informar<br>comprobantes o ajustes de IVA de CAE o<br>CAEA por validaciones en funcion de las<br>actividades y los tipos de remitos<br>asociados al comprobante.|
||<br>Codigos CAE Autorizacion de|
||<br>Comprobantes: 165, 166, 167, 168,|
||170, 171, 172, 173, 175, 176, 177,|
||178, 180, 181, 182, 183, 184, 185,<br>186.|
||<br>Codigos CAE Autorizacion de Ajuste<br>de IVA: 165, 266, 267, 268, 270,<br>271, 272, 273, 275, 276, 277, 278,<br>280, 281, 282, 283, 284, 285, 286.|
||<br>Codigos CAEA Información de|
||Comprobantes: 165, 366, 367, 368,|
||370, 371, 372, 373, 375, 376, 377,|
||378, 380, 381, 382, 383, 384, 385,<br>386.|
||<br>Codigos CAEA Información de|
||Ajuste de IVA: 165, 466, 467, 468,|
||470, 471, 472, 473, 475, 476, 477,|
||478, 480, 481, 482, 483, 484, 485,<br>486.|
|d)|Se agrega unAnexo de Rubros de<br> <br>|
||Actividades y Remitos<br>para mayor detalle<br>de las validaciones asociadas a los códigos|



371 de 384 

Definición de tipos de datos 

|||de errores y observaciones del punto c)<br>e) Se modifica el método de<br>consultaComprobante para que en caso de<br>tener actividades asociadas al<br>comprobante las retorne|
|---|---|---|
|V0.18.1|29/12/2022|Versión correspondiente al Release 0.18.1<br>Modificaciones:<br>a) Se modifica la validación correspondiente<br>al código 119 (cotización de moneda).|
|||No podrá ser superior en un 200% del que<br>suministra ARCA como orientativo de<br>acuerdo a la cotización oficial|
|V0.19|16/02/2023|Versión correspondiente al Release 0.19|
|||Modificaciones:|
|||a) Se agrego el Tipo de Dato Adicional Codigo<br>5 - Cómputo IVA Crédito Fiscal –<br>Perteneciente a la RG4520/19 con las<br>correspondientes validaciones de su único<br>campo Motivo de Excepcion:<br>337, 338, 339, 935, 936, 937<br>b) Se agrega sección “2.2 Sitio de consulta y<br>canal de atención”|
|V0.20|21/07/2023|Versión correspondiente al Release 0.20|
|||Modificaciones:|
|||a) Se agregan nuevos códigos de observación<br>(504 y 1104) para indicar si los<br><codigoMtx> de los items no corresponda<br>con un GTIN registrado, activo o vigente,<br>tanto para autorizar como para informar<br>comprobantes CAE o CAEA.|
|||b) Para pruebas en ambiente de|



372 de 384 

Definición de tipos de datos 

|||homologación de las validaciones, se<br>podrán utilizar los Códigos Genéricos<br>establecidos en el Apartado B, del Anexo<br>VII de la Resolución General AFIP N°<br>2.904/2010.|
|---|---|---|
|V0.20.1|27/11/2023|Versión correspondiente al Release 0.20.1<br>Modificaciones:|
|||a) Se modifica la validación correspondiente<br>al código 119 (cotización de moneda).|
|V0.20.2|20/12/2023|No podrá ser superior en un 400% del que<br>suministra ARCA como orientativo de<br>acuerdo a la cotización oficial<br>Versión correspondiente al Release 0.20.2<br>Modificaciones:<br>b) Se modifica la validación correspondiente<br>al código 119 (cotización de moneda).|
|||No podrá ser inferior en un 2% del que<br>suministra ARCA como orientativo de<br>acuerdo a la cotización oficial|
|V0.21.2|20/12/2023|Versión correspondiente al Release 0.21.2<br>Modificaciones:|
|||c)<br>Se agregan nuevos códigos de observación<br>(169, 187, 783, 784) para indicar si el<br>emisor tiene pendiente de presentación el<br>formulario de habilitación de comprobantes<br>o su fecha de presentación es anterior a tu<br>alta en IVA.<br>d) Se reutilizan los códigos de error 100 y<br>136 (al autorizar un comprobante o<br>efectuar un ajuste de IVA, ambos CAE), y<br>los códigos de observación 700 y 740 (al<br>informar un comprobante o efectuar un|



373 de 384 

Definición de tipos de datos 

|||ajuste de IVA, ambos CAEA) para indicar<br>los casos donde el contribuyente no se<br>encuentre habilitado a emitir<br>comprobantes A, A con leyenda PAGO EN<br>CBU INFORMADA o A con leyenda<br>OPERACIÓN SUJETA A RETENCIÓN<br>c)<br>Se agregan nuevos códigos de observación<br>(188, 189, 785, 786) para indicar si la<br>CUIT del receptor existe en el padrón del<br>Organismo.<br>d) Se agregan nuevos códigos de observación<br>(194, 195, 791, 792) para indicar si<br>queriendo autorizar o informar una Nota<br>de Crédito, el importe de la misma supera<br>el monto del o los comprobante/s<br>asociado/s que estás ajustando|
|---|---|---|
|V0.22.0|15/08/2024|Mejoras Técnicas para el Servicio|
|V0.25.0|17/03/2025|Versión correspondiente al Pago en Moneda Extranjera -<br>Resolución General N° 5616/2024<br>Modificaciones:<br>a) Se agrega un nuevo método para consultar<br>las posibles combinaciones de Tipo de<br>Comprobante y Condición de IVA del<br>Receptor a enviar al momento de Autorizar<br>o Informar el comprobante (CAE o CAEA).<br>Ver consultarCondicionesIVAReceptor<br>.<br>Codigo de Error 196<br>b) Se modifico el metodo<br>consultarCotizacionMoneda<br>para agregar el<br>campo obligatorio fechaCotizacion<br>indicando la fecha para la cual se quiere<br>obtener la misma<br>c)<br>Se agregan los campos optativos<br>condicionIVAReceptor y<br>cancelaEnMismaMonedaExtranjera al<br>mismo tiempo que se vuelve optativo el<br>campo cotizacionMoneda para los metodos<br>autorizarComprobante, autorizarAjusteIVA,<br>informarComprobante, informarAjusteIVA|



374 de 384 

Definición de tipos de datos 

|||y consultarComprobante. Ver los errores y<br>observaciones asociados a cada:<br>1.<br>condicionIVAReceptor. A partir del 6 de<br>abril de 2025 podrá enviarse de forma<br>opcional el campo Condición Frente al<br>IVA del receptor, hasta tanto entre en<br>vigencia su obligatoriedad<br>reglamentada por la Resolución<br>General N° 5616, en cuyo momento<br>pasará a rechazar la emisión de<br>comprobantes sin este dato:<br><br>Observaciones: 190, 191, 290, 291,<br>390, 391, 490 y 491<br>2.<br>codigoMoneda, cotizacionMoneda,<br>cancelaEnMismaMonedaExtranjera:<br><br>Errores: 117, 118, 119, 120, 164,<br>169, 192, 194, 195, 710<br><br>Observaciones: 122, 174, 175, 181,<br>182, 726|
|---|---|---|
|V0.25.2|06/06/2025|Será obligatorio el campo Condición Frente al IVA del<br>receptor, atento a la entrada en vigencia reglamentada<br>por la Resolución General N°5616. Por tal motivo los<br>códigos de observación 190, 191, 290, 291, 390 y 490<br>pasan ahora a ser de error, mientras que 391 y 491<br>permanecen como observaciones.|
|V0.25.4|01/12/2025|Versión correspondiente al reemplazo de los<br>comprobantes clase “M”. Se actualiza el método<br>consultarTiposComprobante y los siguientes códigos<br>para contemplar el cambio:<br><br>Códigos de Observación: 130, 134, 163, 169,<br>187, 718, 734, 738, 772, 781, 783, 784, 793, 794,<br>800<br><br>Códigos de Error: 128, 129, 196, 197, 200, 431,<br>733|
|V0.25.5|16/12/2025|Versión correspondiente al agregado de una serie de<br>controles sobre la CUIT o Numero de Documento del<br>Receptor del comprobante asi como tambien a los<br>Compradores multiples si los hubiera que se agregan a|



375 de 384 

Definición de tipos de datos 

|||continuación:<br><br>CUIT del Receptor/Comprador comprobante<br>informada inactivada o invalidada:<br>-<br>Códigos de Error Facturas CAE: 253, 261.<br>-<br>Códigos de Observación Notas de Crédito<br>CAE: 253, 261.<br>-<br>Códigos de Observación CAEA: 140, 141.<br><br>CUIT del Receptor/Comprador del comprobante<br>se encuentre limitada por haber sido<br>caracterizada como sujeto no confiable en<br>materia de Seguridad Social:<br>-<br>Códigos de Error Facturas CAE: 265, 297.<br>-<br>Códigos de Observación Notas de Crédito<br>CAE: 265, 297.<br>-<br>Códigos de Observación todos los<br>Comprobantes CAEA: 142, 143.<br><br>CUIT del Receptor/Comprador del comprobante<br>considerada Apócrifa (actualización de<br>validaciones. Existentes):<br>-<br>Códigos de Error CAE: 303, 304.<br>-<br>Códigos de Observación CAEA: 144, 145.<br><br>Número de Documento del<br>Receptor/Comprador marcado como fallecido y<br>no sucesión indivisa.<br>-<br>Códigos de Observación todos los<br>Comprobantes CAEA: 146, 148, 311 y 312.|
|---|---|---|
|V0.25.6|01/06/2026|En cumplimiento con la RG 5782, la cual establece<br>cambios en la modalidad de Código de Autorización<br>Electrónico Anticipado (CAEA), se implementarán las<br>siguientes modificaciones a partir del 01/06/2026:<br>-<br>Eliminación de Empadronamiento CAEA: se<br>elimina el requisito de empadronamiento para la<br>utilización del CAEA. Para tal fin entraran en<br>desuso las siguientes observaciones: 10020,<br>10022 y 10030.|
|V0.25.7|01/07/2026|En cumplimiento con la RG 5782, la cual establece<br>cambios en la modalidad de Código de Autorización<br>Electrónico Anticipado (CAEA), se implementarán las<br>siguientes modificaciones a partir del 01/08/2026:|



376 de 384 

Definición de tipos de datos 

|||-<br>Cambio de condición: todos los puntos de venta<br>CAEA pasarán a ser considerados como<br>Contingencia.<br>-<br>Vinculación de domicilio: Los puntos de venta<br>CAEA deberán estar asociados a un domicilio de<br>factura electrónica (CAE o Controlador Fiscal de<br>nueva generación).<br>-<br>Obligatoriedad de campos: El campo<br>fechaHoraGen pasará a ser de integración<br>obligatoria. Para tal fin la observación 755<br>entrara en desuso y a partir de la fecha de<br>implementación los casos pasaran a ser<br>rechazados por el código de error 754<br>-<br>Con la implementación de la nueva versión, la<br>gestión de códigos para la solicitud de CAEA se<br>actualizará de la siguiente manera:<br>-<br>Altas: Se agregan los códigos 10027 de error<br>y 10028 de observación.<br>-<br>Modificaciones: Se reconfigura el código de<br>observación 10026.|
|---|---|---|
|V0.25.8|01/08/2026|En cumplimiento de la RG 2126/2006 se realizan las<br>siguientes modificaciones:<br>-<br>Se modifican las validaciones correspondientes a<br>los códigos CAE 145 y CAEA 749.<br>-<br>Se incorporan las nuevas observaciones<br>correspondientes a los códigos CAE 150 y CAEA<br>178.|
|||-<br>Se incorporan los nuevos errores<br>correspondientes a los códigos CAE 342, 349,<br>353 y CAEA 884, 886, 889|



377 de 384 

Definición de tipos de datos 

### **_Aclaraciones y Definiciones_** 

- (1) No se especifica la longitud del atributo token y del atributo sign porque es variable y depende de la respuesta del WSAA. 

- (2) Formato para el tipo de dato _date_ es: AAAA-MM-DD, sin uso horario. 

- (3) El separador de decimales es el punto “ **.** ” 

- (4) El método de redondeo a utilizar es Round Half Even. 

- (5) Error Absoluto y Error Relativo 


![](images/fe__ayuda__documentos__Web-Service-MTXCA-Homo-Externa.pdf-0384-07.png)


Error Absoluto _eabs_ : Es la diferencia entre el valor medido (calculado) y el valor real 

Error Relativo _erel_ : Es el cociente entre el valor error absoluto y el valor real. 

En ambos casos se tomará el valor absoluto, es decir el signo resultante de la operación no se considerará. 

### **_Abreviaturas_** 

- (1) CAE: Código de Autorización Electrónico. 

- (2) CAEA: Código de Autorización Electrónico Anticipado. 

- (3) WSDL: Web Services Description Language. 

- (4) WS: Web Services. 

378 de 384 

