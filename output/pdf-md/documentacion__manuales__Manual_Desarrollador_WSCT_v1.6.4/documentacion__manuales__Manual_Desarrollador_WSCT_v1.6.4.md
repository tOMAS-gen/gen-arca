---
source_pdf: documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf
pages: 144
---

> **Fuente original:** [documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf](../../assets/pdf/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0001-00.png)


FACTURA ELECTRÓNICA 

# **WEB SERVICE Turismo MANUAL PARA EL DESARROLLADOR** 

VERSIÓN – 1.6.4 

### **Contenido** 

|Introducción................................................................................................................................6|
|---|
|Objetivo...................................................................................................................................6|
|Alcance.................................................................................................................................... 6|
|Estructura General del mensaje de Respuesta (response)......................................................8|
|Tratamiento de errores Excepcionales en el WS...................................................................10|
|Tratamiento de errores en el WS por validaciones de formato............................................11|
|Tratamiento de errores en el WS por validaciones del negocio o errores de Aplicación.....13|
|Operatoria.............................................................................................................................15|
|Autorizar comprobante clase T.........................................................................................15|
|Casos de Uso.........................................................................................................................15|
|Autorizar comprobante de Turismo Clase T......................................................................15|
|Manejo transaccional............................................................................................................ 15|
|Web Services de Negocio.......................................................................................................... 17|
|Particularidades del ambiente de prueba.............................................................................17|
|Canales de Atención..............................................................................................................17|
|Dirección URL........................................................................................................................17|
|Validaciones sobre el emisor del comprobante....................................................................18|
|Autenticación........................................................................................................................19|
|Operaciones..........................................................................................................................21|
|Autorizar Comprobante (autorizarComprobante)............................................................21|
|Mensaje de Solicitud....................................................................................................21|
|Mensaje de Respuesta..................................................................................................25|
|Validaciones del Negocio..............................................................................................29|
|Consultar un comprobante autorizado (consultarComprobanteTipoPVentaNro)............46|
|Mensaje de Solicitud....................................................................................................46|
|Mensaje de Respuesta..................................................................................................48|
|Validaciones del Negocio..............................................................................................52|
|Consultar último comprobante autorizado (consultarUltimoComprobanteAutorizado). .54<br>Mensaje de Solicitud....................................................................................................54|



2 de 144 

|Mensaje de Respuesta..................................................................................................55|
|---|
|Validaciones del Negocio..............................................................................................57|
|Consultar puntos de venta (consultarPuntosVenta).........................................................59|
|Mensaje de Solicitud....................................................................................................59|
|Mensaje de Respuesta..................................................................................................60|
|Validaciones del Negocio..............................................................................................62|
|Consulta códigos de ítem de turismo (consultarCodigosItemTurismo).............................64|
|Mensaje de Solicitud....................................................................................................64|
|Mensaje de Respuesta..................................................................................................65|
|Consulta los tipos de comprobantes habilitados (consultarTiposComprobantes)............67|
|Mensaje de Solicitud....................................................................................................67|
|Mensaje de Respuesta..................................................................................................68|
|Consulta los tipos de documentos habilitados (consultarTiposDocumento)....................70|
|Mensaje de Solicitud....................................................................................................70|
|Mensaje de Respuesta..................................................................................................71|
|Consulta los tipos de ítems (consultarTiposItem).............................................................74|
|Mensaje de Respuesta..................................................................................................74|
|Consulta los tipos de IVA (consultarTiposIVA)..................................................................77|
|Mensaje de Solicitud....................................................................................................77|
|Mensaje de Respuesta..................................................................................................78|
|Consulta los tipos de Tributo (consultarTiposTributo)......................................................80|
|Mensaje de Solicitud....................................................................................................80|
|Mensaje de Respuesta..................................................................................................81|
|Consulta relaciones Emisor Receptor (consultarRelacionEmisorReceptor)......................83|
|Mensaje de Solicitud....................................................................................................83|
|Mensaje de Respuesta..................................................................................................84|
|Consultar Países (consultarPaises)....................................................................................87|
|Mensaje de Solicitud....................................................................................................87|
|Mensaje de Respuesta..................................................................................................88|
|Consultar Monedas (consultarMonedas)..........................................................................90|
|Mensaje de Solicitud....................................................................................................90|
|Mensaje de Respuesta..................................................................................................91|



3 de 144 

|Consultar formas de pago (consultarFormasPago)...........................................................94|
|---|
|Mensaje de Solicitud....................................................................................................94|
|Mensaje de Respuesta..................................................................................................95|
|Consultar condiciones de IVA (consultarCondicionesIVA)................................................98|
|Mensaje de Solicitud....................................................................................................98|
|Mensaje de Respuesta..................................................................................................99|
|Consultar CUIT Países (consultarCUITsPaises)................................................................102|
|Mensaje de Solicitud..................................................................................................102|
|Mensaje de Respuesta................................................................................................103|
|Consultar Cotización de la moneda (consultarCotizacion)..............................................105|
|Mensaje de Solicitud..................................................................................................105|
|Mensaje de Respuesta................................................................................................106|
|Validaciones del Negocio............................................................................................108|
|Consultar Novedades (consultarNovedades)..................................................................108|
|Mensaje de Solicitud..................................................................................................108|
|Mensaje de Respuesta................................................................................................110|
|Consultar tipos de tarjetas (consultarTiposTarjeta)........................................................112|
|Mensaje de Solicitud..................................................................................................112|
|Mensaje de Respuesta................................................................................................113|
|Validaciones del Negocio............................................................................................115|
|Consultar tipos de cuenta (consultarTiposCuenta).........................................................115|
|Mensaje de Solicitud..................................................................................................116|
|Mensaje de Respuesta................................................................................................117|
|Consultar tipos de datos adicionales (consultarTiposDatosAdicionales)........................120|
|Mensaje de Solicitud..................................................................................................120|
|Mensaje de Respuesta................................................................................................121|
|Ejemplo para consultar datos adicionales..................................................................123|
|Dummy........................................................................................................................... 125|
|Mensaje de Solicitud..................................................................................................125|
|Mensaje de Respuesta...............................................................................................125|
|Ejemplo.......................................................................................................................126|
|Definición de tipos de datos....................................................................................................128|



4 de 144 

|Simple Types....................................................................................................................... 128|
|---|
|Complex Types (genéricos).................................................................................................129|
|Anexo...................................................................................................................................... 139|
|Cotización Monedas del Banco de la Nación Argentina......................................................139|
|Histórico de Modificaciones................................................................................................141|
|Aclaraciones y Definiciones.................................................................................................143|
|Abreviaturas........................................................................................................................144|



5 de 144 

## **Introducción** 

### **_Objetivo_** 

Permitir autorizar comprobantes clase T 

### **_Alcance_** 

Comprende desde la definición del WSDL hasta las validaciones de negocio que realizará el servicio. 

El presente WS permite llevar a cabo las siguientes operaciones: 

- Autorizar comprobantes clase T. 

- Consultar comprobantes clase T por tipo, punto venta y número 

- Consultar condiciones de IVA. 

- Consultar cotizaciones de las monedas. 

- Consultas las CUIT país habilitadas. 

- Consultar las formas de pago. 

- Consultar las Monedas habilitadas. 

- Consultar las Novedades emitidas por esta organización con el fin de poder interactuar con el servicio de forma ordenada. 

- Consultar los códigos de países habilitados. 

- Consultar los puntos de venta habilitados para utilizar con el servicio. 

- Consultar los tipos de comprobantes habilitados a autorizar en el ws. 

- Consultar los tipos de datos adicionales (generalmente utilizados para adicionar información al negocio, información no soportada por los tags vigentes) 

- Consultar los tipos de documentos habilitados a informar al momento de autorizar el receptor de un comprobante. 

- Consultar los tipos de IVA. 

- Consultar los tipos de tributos habilitados. 

- Consultar los tipos de Tarjetas. 

- Consultar los tipos de Cuentas. 

6 de 144 

- Consultar el último comprobante autorizado para un CUIT, punto de venta y tipo de comprobante. 

- Dummy (verificación del estado del webservice) 

Este documento debe complementarse con los documentos correspondientes al Servicio de Autenticación y Autorización (WSAA), al SERVICIO DE AUTENTICACION DE CONTRIBUYENTES DE ARCA y Resoluciones Generales que norman los proyectos pertinentes. 

7 de 144 

### **_Estructura General del mensaje de Respuesta (response)_** 

Los mensajes de respuesta que se transmiten tienen implementado el subelemento opcional <Header>, que se contempla en la estructura SOAP. En este webservice se utiliza 

para brindar información contextual relacionada con el proceso del mensaje. El procesamiento de dicha información no es obligatoria en los respectivos clientes, pero 

contribuye con información contextual de procesamiento que es de utilidad ante posibles eventualidades. 

Ejemplo de mensaje de respuesta en el ambiente de Testing 

```
<?xml version='1.0' encoding='UTF-8'?>
```

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
```

###### **`<S:Header>`** 

```
        <info xmlns="https://ar.gob.afip.wsct/CTService/">
```

```
<ambiente>Testing - vii</ambiente>
<fecha>2017-06-22T17:49:06.970-03:00</fecha>
```

```
        </info>
```

###### **`</S:Header>`** 

```
  <S:Body>
```

```
  </S:Body>
```

```
</S:Envelope>
```

Ejemplo de mensaje de respuesta en el ambiente de Producción 

```
<?xml version='1.0' encoding='UTF-8'?>
```

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
```

###### **`<S:Header>`** 

```
        <info xmlns="https://ar.gob.afip.wsct/CTService/">
```

```
<ambiente>Produccion - bus</ambiente>
```

8 de 144 

```
<fecha>2017-06-22T17:49:06.970-03:00</fecha>
```

```
        </info>
```

###### **`</S:Header>`** 

```
  <S:Body>
```

```
  </S:Body>
```

```
</S:Envelope>
```

9 de 144 

### **_Tratamiento de errores Excepcionales en el WS_** 

Los errores excepcionales serán del tipo descriptivo y tendrán el siguiente tratamiento: 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <info xmlns="https://ar.gob.afip.wsct/CTService/"> <ambiente>Testing - vii</ambiente> <fecha>2017-06-22T17:49:06.970-03:00</fecha> </info> </S:Header> <S:Body> <ns2:Fault xmlns:ns2="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ns3="http://www.w3.org/2003/05/soap-envelope"> <faultcode>ns3: Receiver</faultcode> <faultstring>[wscommon_007] La firma no corresponde al token enviado.</faultstring> </ns2:Fault> </S:Body> </S:Envelope> 

_(Ejemplo)_ 

10 de 144 

dónde: 

###### **<faultstring>** es del tipo string 

Describe al error que se generó al procesar la solicitud. 

Los errores excepcionales incluyen también errores graves de estructura XML (ej: tags sin cerrar). 

### **_Tratamiento de errores en el WS por validaciones de formato._** 

El tratamiento de errores originados por validaciones de formato (definido en los diferentes tipos de datos), para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> <soapenv:Header/> <soapenv:Body> ….. <arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> ….. </soapenv:Envelope> 

Dónde: 

11 de 144 

**<arrayErroresFormato>** es del tipo ArrayCodigosDescripcionesStringType que es un array de **<codigoDescripcionString>** 

###### **<codigoDescripcionString>** 

|**Campo**|**Descripción**|
|---|---|
|Código|Código de error|
|descripción|Descripción del error|



Cabe aclarar que, de no superar alguna de las validaciones de formato, el WS devolverá el arrayErroresFormato y no continuará con las validaciones de negocio, por lo cual no existirá el elemento arrayErrores.  Son excluyentes. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> <soapenv:Header/> <soapenv:Body> … <arrayErroresFormato> <codigoDescripcionString> <codigo> **cvc-datatype-valid.1.2.1** </codigo> <descripcion> **'?' no es un valor válido para un tipo de dato entero.** </descripcion> </codigoDescripcionString> <codigoDescripcionString> <codigo> **cvc-type.3.1.3** </codigo> <descripcion> **El valor '?' en el elemento 'cuitRepresentada' no es válido.** </descripcion> </codigoDescripcionString> ... <arrayErroresFormato> … 

12 de 144 

</soapenv:Envelope> 

### **_Tratamiento de errores en el WS por validaciones del negocio o errores de Aplicación._** 

El tratamiento de errores originados por validaciones del negocio, para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> <soapenv:Body> 

<arrayErrores> 

<codigo> **short** </codigo> 

<descripcion> **string** </descripcion> </arrayErrores> ….. </soapenv:Envelope> 

Dónde: 

**<arrayErrores>** es del tipo ArrayCodigosDescripcionesType  que es un array de **<codigoDescripcion>** 

###### **<codigoDescripcion>** 

|**Campo**|**Descripción**|
|---|---|
|codigo|Código de error|
|descripcion|Descripción del error|



13 de 144 

En el caso de existir errores generales de aplicación por problemas de infraestructura, el código es el sig.: 

|**Código**<br>**de Error**|**Causa**|**NO es**<br>**superada**|
|---|---|---|
|5000|Error general de aplicación|Rechaza|



14 de 144 

### **_Operatoria._** 

#### **Autorizar comprobante clase T** 

Se podrán obtener los siguientes resultados: 

Aceptado sin inconsistencias. En este caso el response NO va a contener el arrayErrores ni el arrayErroresFormato. 

Rechazado. El requerimiento presenta errores que impiden la aceptación. Esto puede suceder ante errores de formato o errores de validaciones de negocio excluyentes (ejemplo el código de país no corresponde con un código valido). 

Los errores de formato serán indicados mediante el array _arrayErroresFormato_ , mientras que los errores por validaciones del negocio serán detallados mediante el array _arrayErrores_ . 

### **_Casos de Uso_** 

#### **Autorizar comprobante de Turismo Clase T** 

Para poder autorizar un comprobante clase T previamente debe: 

1. Estar habilitado a emitir comprobantes T 

2. Tener un punto de venta habilitado 

3. Evaluar cuál es el último comprobante autorizado para la combinación CUIT, punto de venta y tipo de comprobante. 

### **_Manejo transaccional_** 

Si no se obtiene respuesta luego de la invocación de un método, puede haber ocurrido un error de comunicación (corte de conexión, timeout, etc.) De ser así puede ocurrir que el request no llegue a los servidores de ARCA o que llegue y se emita una respuesta pero la misma no llegue al cliente. 

Si se invoca el método para autorizar un comprobante y no se obtiene respuesta, deberá utilizarse el método de consulta de ultimo comprobante autorizado para el 

15 de 144 

CUIT, punto de venta y tipo de comprobante para evaluar si ya fue autorizado y registrado en los servidores ARCA. De no ser así, se deberá reenviar la información. Cabe aclarar que si se reenvía la información sin verificar previamente la no recepción del envío previo, el sistema rechazará el envío en caso de ser un duplicado (mismo CUIT, punto de venta, tipo de comprobante y número de comprobante). 

16 de 144 

## **Web Services de Negocio** 

### **_Particularidades del ambiente de prueba_** 

Las validaciones de negocio detalladas en el presente documento sobre el emisor del comprobante NO se realizarán en el ambiente de testing/prueba. 

Con respecto a los puntos de venta, en homologación se podrán utilizar cualquier número de punto de venta, ya que no será validada la existencia de los mismos. Por dicho motivo, la ejecución del método consultarPuntosVenta no devolverá datos en su respuesta. 

### **_Canales de Atención_** 

- (1) Consultas acerca de la arquitectura de Web Services, autenticación y autorización dirigirse a <u>http://www.afip.gob.ar/ws/.</u> 

- (2) Consultas sobre aspectos técnicos del presente WS deberán ser remitidas a la cuenta sri@afip.gob.ar. Para su mejor tratamiento, se solicita detallar en el asunto la denominación del WS y ambiente de que se trate (Producción y Homologación), como así también adjuntar _request_ y _response_ . 

- (3) Consultas propias del negocio o normativas, contactarse mediante el sitio <u>www.afip.gob.ar/consultas.</u> 

### **_Dirección URL_** 

Este servicio se llama en Testing desde: 

<u>https://fwshomo.afip.gov.ar/wsct/CTService</u> 

_Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web._ 

Para visualizar el WSDL en Testing: 

<u>https://fwshomo.afip.gov.ar/wsct/CTService?wsdl</u> 

Este servicio se llama en Producción desde: 

17 de 144 

###### <u>https://serviciosjava.afip.gob.ar/wsct/CTService</u> 

_Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web._ 

Para visualizar el WSDL en Producción: 

<u>https://serviciosjava.afip.gob.ar/wsct/CTService?wsdl</u> 

### **_Validaciones sobre el emisor del comprobante_** 

|**Campo**|**Código**<br>**de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
||100|El emisor del comprobante debe<br>encontrarse activo en el sistema<br>registral.|Rechaza|
||101|El emisor del comprobante debe<br>estar empadronado en alguna<br>actividad de hospedaje/turismo.|Rechaza|
||102|El emisor del comprobante no<br>debe tener domicilios con<br>inconsistencias.|Rechaza|
|<cuitRepresentada>|103|El emisor del comprobante debe<br>estar registrado en el impuesto al<br>Valor Agregado al momento de<br>autorizar el comprobante.|Rechaza|
||104|El emisor del comprobante debe<br>tener un punto de venta<br>habilitado a “RECE para aplicativo<br>y web services” o “Codificación<br>de producto - Web services”,<br>vigente, no bloqueado y no dado<br>de baja.|Rechaza|



18 de 144 

### **_Autenticación_** 

Para utilizar cualquiera de los métodos disponibles en el presente WS se deberá remitir la información obtenida del WSAA resultante del proceso de autenticación, mediante el siguiente esquema: 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0019-02.png)


<!-- Start of picture text -->
<soapenv:Envelope<br>xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:cts="http://ar.gob.afip.wsct/CTService/"><br>   <soapenv:Header/><br>   <soapenv:Body><br>    .<br>    .<br>         <authRequest><br>            <token> string </token><br>            <sign> string </sign><br>            <cuitRepresentada> CuitSimpleType </cuitRepresentada><br>         </authRequest><br>    .<br>    .<br>   </soapenv:Body><br></soapenv:Envelope><br><!-- End of picture text -->

Dónde: 

**<authRequest** > es del tipo **AuthRequestType.** Contiene la información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el<br>WSAA|S|String|--|
|sign|Signature devuelta por<br>el WSAA|S|String|--|



19 de 144 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|cuitRepresentada|CUIT de la Entidad|S|CuitSimpleType|11|



Se validará en todos los casos que la CUIT informante se encuentre entre sus representados. El Token y el Sign remitidos deberán ser válidos y no estar vencidos. 

De no superarse algunas de las situaciones descriptas anteriormente retornará un error del tipo excepcional. 

20 de 144 

### **_Operaciones_** 

#### **Autorizar Comprobante (autorizarComprobante)** 

Mediante este método se podrá autorizar un comprobante clase T identificando, emisor, receptor, tipo de comprobante, punto de venta, número y fecha de emisión. 

El sistema cliente envía la información del comprobante que desea autorizar mediante un requerimiento el cual es atendido por WS WSCT pudiendo producirse las siguientes situaciones: 

- Supere todas las validaciones, el comprobante es aprobado, se asigna el CAE y su respectiva fecha de vencimiento, 

- No supera alguna de las validaciones no excluyentes, el comprobante es aprobado con observaciones, se le asigna el CAE con la fecha de vencimiento, 

- No supere alguna de las validaciones excluyentes, el comprobante no es aprobado y la solicitud es rechazada. 

Cabe aclarar que las validaciones excluyentes son aquellas que en el caso de no ser superadas provocan un rechazo y las validaciones no excluyentes aprueban la solicitud pero con observaciones. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0021-10.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> 

21 de 144 

<soapenv:Body> <cts:autorizarComprobanteRequest> <authRequest> <token> **`string`** </token> <sign> **`string`** </sign> <cuitRepresentada>CuitSimpleType</cuitRepresentada> </authRequest> <comprobanteRequest> <codigoTipoComprobante> **`short`** </codigoTipoComprobante> <numeroPuntoVenta>NumeroPuntoVentaSimpleType</numeroPuntoVenta> <numeroComprobante>NumeroComprobanteSimpleType</numeroComprobante> <fechaEmision> **`date`** </fechaEmision> <codigoTipoAutorizacion>CodigoTipoAutorizacionSimpleType</codigoTipoAutorizaci on> <codigoAutorizacion> **`long`** </codigoAutorizacion> <fechaVencimiento> **`date`** </fechaVencimiento> <codigoTipoDocumento> **`short`** </codigoTipoDocumento> <numeroDocumento> **`string`** </numeroDocumento> <idImpositivo> **`string`** </idImpositivo> <codigoPais> **`short`** </codigoPais> <domicilioReceptor> **`string`** </domicilioReceptor> <codigoRelacionEmisorReceptor> **`short`** </codigoRelacionEmisorReceptor> <importeGravado> **`ImporteNoNegativoSimpleType`** </importeGravado> <importeNoGravado> **`ImporteNoNegativoSimpleType`** </importeNoGravado> <importeExento> **`ImporteNoNegativoSimpleType`** </importeExento> <importeOtrosTributos> **`ImporteNoNegativoSimpleType`** </importeOtrosTributos> <importeReintegro> **`ImporteSimpleType`** </importeReintegro> 

22 de 144 

<importeTotal> **`ImporteNoNegativoSimpleType`** </importeTotal> 

<codigoMoneda> **`string`** </codigoMoneda> 

<cotizacionMoneda> **`decimal`** </cotizacionMoneda> 

<cancelaEnMismaMonedaExtranjera> 

```
SiNoSimpleType
```

</cancelaEnMismaMonedaExtranjera> 

<observaciones> **`string`** </observaciones> 

<arrayItems> 

<item> 

<tipo> **`short`** </tipo> 

<codigoTurismo> **`short`** </codigoTurismo> 

<codigo> **`Texto50SimpleType`** </codigo> 

<descripcion> **`Texto4000SimpleType`** </descripcion> 

<codigoCondicionIVA> **`short`** </codigoCondicionIVA> 

<importeIVA> **`ImporteSimpleType`** </importeIVA> 

<importeItem> **`ImporteSimpleType`** </importeItem> 

</item> </arrayItems> 

<arrayComprobantesAsociados> 

<comprobanteAsociado> 

<codigoTipoComprobante> **`short`** </codigoTipoComprobante> 

<numeroPuntoVenta> **`NumeroPuntoVentaSimpleType`** </numeroPuntoVenta> <numeroComprobante> **`NumeroComprobanteSimpleType`** </numeroComprobante> </comprobanteAsociado> </arrayComprobantesAsociados> <arrayOtrosTributos> <otroTributo> <codigo> **`short`** </codigo> <descripcion> **`Texto50SimpleType`** </descripcion> <baseImponible> **`ImporteSimpleType`** </baseImponible> 

23 de 144 

<importe> **`ImporteSimpleType`** </importe> </otroTributo> </arrayOtrosTributos> <arraySubtotalesIVA> <subtotalIVA> <codigo> **`short`** </codigo> <importe> **`ImporteSimpleType`** </importe> </subtotalIVA> </arraySubtotalesIVA> <arrayDatosAdicionales> <tipoDatoAdicional> <t> **`short`** </t> <c1> **`string`** </c1> <c2> **`string`** </c2> <c3> **`string`** </c3> <c4> **`string`** </c4> <c5> **`string`** </c5> <c6> **`string`** </c6> </tipoDatoAdicional> </arrayDatosAdicionales> <arrayFormasPago> <formaPago> <codigo> **`short`** </codigo> <swiftCode>SwiftCodeSimpleType</swiftCode> <tipoCuenta>TipoCuentaSimpleType</tipoCuenta> <numeroCuenta>NumeroCuentaSimpleType</numeroCuenta> <numeroTarjeta>NumeroTarjetaSeisPrimerosSympleType </numeroTarjeta> <importe>ImporteSimpleType</importe> </formaPago> </arrayFormasPago> 

24 de 144 

</comprobanteRequest> </cts:autorizarComprobanteRequest> </soapenv:Body> </soapenv:Envelope> 

Dónde: 

**<autorizarComprobanteRequest>** es del tipo **AutorizarComprobanteRequestType.** Contiene todos los atributos necesarios <u>para autorizar un comprobante.</u> 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|
|comprobanteRequest|Atributos propios del<br>comprobante|S|ComprobanteType|--|



##### **Mensaje de Respuesta** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> 

<soapenv:Body> 

<cts:autorizarComprobanteResponse> 

<autorizarComprobanteReturn> 

<comprobanteResponse> 

25 de 144 

<cuit>CuitSimpleType</cuit> 

<codigoTipoComprobante> **`short`** </codigoTipoComprobante> 

<numeroPuntoVenta>NumeroPuntoVentaSimpleType</numeroPuntoVenta> <numeroComprobante>NumeroComprobanteSimpleType</numeroComprobante> 

<fechaEmision> **`date`** </fechaEmision> 

<CAE> **`long`** </CAE> 

<fechaVencimientoCAE> **`date`** </fechaVencimientoCAE> 

</comprobanteResponse> 

<arrayObservaciones> 

<codigoDescripcion> 

<codigo> **`short`** </codigo> 

<descripcion> **`string`** </descripcion> 

</codigoDescripcion> 

</arrayObservaciones> 

<arrayErrores> 

<codigoDescripcion> 

<codigo> **`short`** </codigo> 

<descripcion> **`string`** </descripcion> 

</codigoDescripcion> 

</arrayErrores> 

<arrayErroresFormato> 

<codigoDescripcionString> 

<codigo> **`string`** </codigo> 

<descripcion> **`string`** </descripcion> 

</codigoDescripcionString> 

</arrayErroresFormato> 

<resultado>ResultadoSimpleType</resultado> 

</autorizarComprobanteReturn> 

</cts:autorizarComprobanteResponse> 

</soapenv:Body> 

26 de 144 

</soapenv:Envelope> 

Dónde: 

###### **<autorizarComprobanteReturn>** es del tipo **AutorizarComprobanteReturnType** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0027-03.png)



![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0027-04.png)


###### Dónde 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|comprobanteResponse|Datos del comprobante<br>autorizado|N|ComprobanteRespon<br>seType|--|
|arrayObservaciones|Si el negocio requiere<br>identificar validaciones,<br>el resultado de las no<br>superadas quedan<br>identificadas en el sig.<br>array.|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErrores|Si la información enviada<br>no supera las<br>validaciones de negocio,<br>en este array se detallan<br>los errores detectados|N|ArrayCodigosDescrip<br>cionesType|--|



27 de 144 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|
|resultado|Resultado del<br>procesamiento del<br>método.|S|ResultadoSimpleType|--|



###### Dónde: 

###### **<comprobanteResponse>** es del tipo **ComprobanteResponseType** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0028-03.png)


|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|cuit|Cuit del emisor del<br>comprobante|S|CuitSimpleType|11|
|codigoTipoComprobante|Codigo del tipo de<br>comprobante autorizado|S|Short|3|
|numeroPuntoVenta|Punto de venta<br>autorizado|S|NumeroPuntoVentaSi<br>mpleType|4|
|numeroComprobante|Número de comprobante<br>autorizado|S|NumeroCompronbate<br>SimpleType|8|
|fechaEmision|Fecha de emisión del<br>comprobante autorizado|S|date|--|



28 de 144 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|CAE|Codigo de autorización<br>electrónico del<br>comprobante.|S|long|14|
|fechaVencimientoCAE|Fecha de vencimiento del<br>código de autorización.|S|date|--|



##### **Validaciones del Negocio** 

###### **<autorizarComprobanteRequest>…</autorizarComprobanteRequest>** 

###### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|<codigoTipoAutorizacion>|200|Informar el campo<br>codigoTipoAutorizacion según el<br>tipo de autorización a efectuar.<br>Siempre debe informarse.|Rechaza|
|<codigoTipoAutorizacion>|201|Solo se encuentra disponible la<br>modalidad de autorización E =<br>CAE|Rechaza|
|<codigoTipoAutorizacion>/<br><codigoAutorizacion>|202|Si informa<br><codigoTipoAutorizacion> = “E”,<br>no informar el código de<br>autorización.|Rechaza|
|<codigoTipoAutorizacion>/<br><fechaVencimiento>|203|Si informa<br><codigoTipoAutorizacion> = “E”,<br>no informar la fecha de<br>vencimiento del código de<br>autorización.|Rechaza|
|<codigoTipoComprobante>|300|El tipo de comprobante debe<br>corresponder a alguno de los<br>comprobantes habilitados. Ver el<br>método<br>consultarTiposComprobantes<br>().|Rechaza|
|<numeroPuntoVenta>|301|El punto de venta debe ser un<br>punto de venta habilitado.<br>Consultar el método<br>consultarPuntosVenta<br>().|Rechaza|



29 de 144 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|<fechaEmision>|302|La numeración no corresponde<br>con el próximo a autorizar.<br>Consultar método<br>consultarUltimoComprobanteAut<br>orizado<br>().|Rechaza|
|<cuitRepresentada>/<br><codigoTipoComprobante>/<br><numeroPuntoVenta>/<br><numeroComprobante>/<br><fechaEmision>|303|Si se envía puede ser hasta 10<br>días anteriores o posteriores a la<br>fecha de generación.<br>Si no se envía se le<br>asignará la fecha de proceso|Rechaza|
|<codigoMoneda>|304|El tipo de moneda debe ser<br>alguno de los tipos de moneda<br>habilitados. Consultar el método<br>consultarMonedas<br>().|Rechaza|
|<codigoMoneda>/<br><cotizacionMoneda>|305|Si el código de moneda es PES,<br>la cotización debe ser 1.|Rechaza|
|<codigoMoneda>/<br><cotizacionMoneda>|306|El tipo de cambio no podrá ser<br>inferior al 2% ni superior en un<br>400% del que suministra ARCA<br>como orientativo de acuerdo a la<br>cotización oficial. Consultar<br>métodoconsultarCotizacion<br>().|Rechaza|
|<codigoPais>|307|El código de país debe ser uno<br>de los habilitados. Consultar el<br>métodoconsultarPaises<br>().|Rechaza|
|<idImpositivo>|308|El identificador impositivo o<br>condición de IVA del receptor<br>debe ser uno de los habilitados.<br>Consultar el método<br>consultarCondicionesIVA<br>().|Rechaza|
|<idImpositivo>/<br><codigoTipoDocumento>|309|Cuando informa identificador<br>impositivo “IVA Responsable<br>Inscripto” el tipo de documento<br>debe ser CUIT.|Rechaza|



30 de 144 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|<idImpositivo>/<br><codigoTipoDocumento>/<br><numeroDocumento>|310|Cuando informa identificador<br>impositivo “IVA Responsable<br>Inscripto”, con tipo de<br>documento CUIT, el número de<br>documento debe encontrarse<br>registrado en las bases de esta<br>administración de forma activa.|Rechaza|
|<idImpositivo>/<br><codigoTipoDocumento>|311|Cuando informa identificador<br>impositivo “Consumidor Final”,<br>los tipos de documentos<br>habilitados para informar sobre<br>el receptor son CUIT país / CI<br>Extranjera / Pasaporte / DNI.|Rechaza|
|<idImpositivo>/<br><codigoTipoDocumento>/<br><numeroDocumento>|312|Cuando informa identificador<br>impositivo “Consumidor Final”, el<br>número de documento debe ser<br>un valor alfanumérico.|Rechaza|
|<idImpositivo>/<br><codigoTipoDocumento>|313|Cuando informa identificador<br>impositivo “Cliente del Exterior”,<br>los tipos de documentos<br>habilitados para informar sobre<br>el receptor son CUIT país, CI<br>Extranjera / Pasaporte / DNI.|Rechaza|
|<idImpositivo>/<br><codigoTipoDocumento>/<br><numeroDocumento>|314|Cuando informa identificador<br>impositivo “Cliente del Exterior”,<br>con tipo de documento CUIT, es<br>obligatorio informar un CUIT País<br>habilitado. Consultar método<br>consultarCUITsPaises<br>()|Rechaza|
|<idImpositivo>/<br><codigoTipoDocumento>/<br><numeroDocumento>|315|Cuando informa identificador<br>impositivo “Cliente del Exterior”,<br>el número de documento debe<br>ser un valor alfanumérico.|Rechaza|
|<idImpositivo>/<br><codigoTipoDocumento>/<br><numeroDocumento>|316|Cuando informa identificador<br>impositivo “IVA Responsable<br>Inscripto”, con tipo de<br>documento CUIT, el número de<br>documento debe encontrarse<br>registrado en las bases de esta<br>en el Impuesto al Valor<br>Agregado.||
|<cotizacionMoneda>|317|Deberá debe ser mayor a cero|Rechaza|



31 de 144 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|<cancelaEnMismaMonedaEx<br>tranjera>|318|En caso de enviar la marca de<br>que el pago del comprobante se<br>realiza en la misma moneda<br>extranjera para comprobantes<br>que no sean facturas.<br>Unicamente se puede utilizar con<br>los códigos habilitados (195)|Rechaza|
|<codigoMoneda>/<br><cancelaEnMismaMonedaEx<br>tranjera>|319|En caso de enviar la marca de<br>que el pago de la factura se<br>realiza en la misma moneda<br>extranjera y enviar como código<br>de moneda el Peso Argentino|Rechaza|
|<codigoMoneda>/<br><cotizacionMoneda>/<br><cancelaEnMismaMonedaEx<br>tranjera>|320|En caso de enviar la marca de<br>que el pago de la factura se<br>realiza en la misma moneda<br>extranjera, que codigoMoneda es<br>del grupo de monedas con<br>cotización del Banco de la Nación<br>Argentina (verAnexo Monedas<br>BNA<br>), que haya cotización y que<br>la misma no coincida<br>exactamente con el valor<br>enviado en el campo<br>cotizacionMoneda. En cuyo caso<br>se podrá omitir el mismo para<br>que la cotización de la factura<br>sea la obtenida de los registros<br>de ARCA|Rechaza|
|<cotizacionMoneda>|322|El campo es obligatorio a<br>excepción de los casos para los<br>cuales se envia el campo<br>cancelaEnMismaMonedaExtranjer<br>a y se puede obtener la<br>cotizacion asociada al<br>codigoMoneda si esta es del<br>grupo de monedas del Banco de<br>la Nación Argentina (verAnexo<br>Monedas BNA<br>)|Rechaza|
|<domicilioReceptor>|350|El domicilio del receptor es<br>obligatorio informarlo. Su<br>dimensión máxima son 300<br>caracteres alfanuméricos.|Rechaza|
|<codigoRelacionEmisorRece<br>ptor>|351|La relación entre el emisor y el<br>receptor debe ser alguna de las<br>habilitadas. Consultar el método<br>consultarRelacionEmisorReceptor<br>()|Rechaza|



32 de 144 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|<cuitRepresentada>/<br><codigoRelacionEmisorRece<br>ptor>|352|Si el tipo de relación Emisor<br>Receptor  seleccionada<br>corresponde a:<br>1 - Alojamiento Directo a Turista<br>No Residente<br>2 - Alojamiento a Agencia de<br>Viaje Residente<br>3 - Alojamiento a Agencia de<br>Viaje No Residente<br>el emisor debe tener al menos<br>una actividad de hospedaje<br>vigente.<br>Si el tipo de relación es:<br>4 - Agencia de Viaje Residente a<br>Agencia de Viaje No Residente<br>5 - Agencia de Viaje Residente a<br>Turista No Residente<br>6 - Agencia de Viaje Residente a<br>Agencia de Viaje Residente<br>el emisor debe estar registrado<br>en el padrón de agencias de la<br>secretaría de turismo.|Rechaza|



33 de 144 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||Cuando la relación Emisor<br>Receptor es:<br>1 - Alojamiento Directo a Turista<br>No Residente /<br>5 - Agencia de Viaje Residente a<br>Turista No Residente, los tipos de<br>documentos de receptor<br>habilitados son 80 - Cuit / 91 -<br>CI Extranjera / 94 - Pasaporte /<br>96 – DNI||
|<codigoRelacionEmisorRece<br>ptor>/<br><codigoTipoDocumento>|353|Cuando es:<br>2 - Alojamiento a Agencia de<br>Viaje Residente /<br>3 - Alojamiento a Agencia de<br>Viaje No Residente /<br>4 - Agencia de Viaje Residente a<br>Agencia de Viaje No Residente /<br>6 - Agencia de Viaje Residente a<br>Agencia de Viaje Residente<br>El tipo de documento habilitado<br>es  80 – CUIT|Rechaza|
|<cuitRepresentada>/<br><numeroDocumento>|354|Al momento de informar emisor<br>y receptor, los mismos deben ser<br>distintos.|Rechaza|
|<codigoRelacionEmisorRece<br>ptor>/<br><codigoPais>|355|Si el tipo de relación Emisor<br>Receptor  seleccionada<br>corresponde a 1,3,4 o 5, el<br>código de país informado no<br>podrá ser 200 – Argentina ni los<br>sig. valores sig. valores 295, 296<br>y rango 250 al 265.<br>Si el tipo de relación es 2 o 6, el<br>código de país informado deberá<br>ser 200 – Argentina.|Rechaza|



34 de 144 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|<codigoRelacionEmisorRece<br>ptor>/<br><codigoTipoDocumento>|356|Si el identificador impositivo es<br>IVA Responsable Inscripto, la<br>relación emisor receptor debe ser<br>2 o 6.<br>Si el identificador impositivo es<br>Consumidor final o Cliente del<br>Exterior y el tipo de documento<br>es 80 - CUIT, la relación debe<br>ser 3 o 4.<br>Si el identificador impositivo es<br>Consumidor final o Cliente del<br>Exterior y el tipo de documento<br>es  91 - CI Extranjera / 94 -<br>Pasaporte / 96 – DNI, la relación<br>debe ser 1 o 5.||
|<importeGravado>|360|Es obligatorio informarlo y debe<br>ser mayor o igual a cero.|Rechaza|
|<importeGravado>|361|Deberá coincidir con la sumatoria<br>de <importeItem> menos el IVA<br>correspondiente<br><importeIVA>(calculado en base<br>al importe y la alícuota de cada<br>ítem), para la totalidad de los<br>ítems.<br>Margen de error:<br>Error relativo porcentual deberá<br>ser <= 0.01% o el error absoluto<br><=0.01*cantidad de ítems<br>gravados*|Rechaza|
|<importeNoGravado>|362|No informar el campo. Previsto<br>para alícuotas de IVA futuras. Si<br>informa el campo, el mismo debe<br>venir en cero.|Rechaza|
|<importeExento>|363|No informar el campo. Previsto<br>para alícuotas de IVA futuras. Si<br>informa el campo, el mismo debe<br>venir en cero.|Rechaza|



35 de 144 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|<importeReintegro>/<br><codigoTurismo>/<br><codigoTipoComprobante>|364|El campo <importeReintegro><br>debe ser informado, menor o<br>igual a cero si dentro del array<br>de item existe al menos un item<br>con <codigoTurismo> igual a 1 -<br>Servicio de hotelería -<br>alojamiento sin desayuno / 2 -<br>Servicio de hotelería -<br>alojamiento con desayuno.|Rechaza|
|<importeReintegro>/<br><codigoTurismo>/<br><codigoTipoComprobante>|365|El campo <importeReintegro> no<br>debe ser informado o ser igual a<br>0 por tener todos sus items con<br><codigoTurismo> igual a 5 -<br>Excedente cuando el tipo de<br>comprobante es 196 - Nota de<br>Débito T / 197 - Nota de Crédito<br>T|Rechaza|
|<importeReintegro>/<br><codigoTurismo>|366|El campo <importeReintegro><br>debe ser igual a la sumatoria de<br>los importes de iva de todos los<br>ítems que tengan<br><codigoTurismo> igual a 1 -<br>Servicio de hotelería -<br>alojamiento sin desayuno / 2 -<br>Servicio de hotelería -<br>alojamiento con desayuno<br>Margen de error:<br>Error relativo porcentual deberá<br>ser <= 0.01% o el error absoluto<br><=0.01*cantidad de ítems<br>gravados con código de turismo<br>igual a 1 - Servicio de hotelería -<br>alojamiento sin desayuno / 2 -<br>Servicio de hotelería -<br>alojamiento con desayuno*|Rechaza|
|<importeOtrosTributos>|367|Si informa el campo, el mismo<br>debe ser mayor o igual a cero.|Rechaza|



36 de 144 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|<otroTributo>/<br><importe>/<br><importeOtrosTributos>|368|La sumatoria de campos importe<br>de otros tributos debe ser igual<br>al campo<br><importeOtrosTributos>.<br>Margen de error:<br>Error relativo porcentual deberá<br>ser <= 0.01% o el error absoluto<br><=0.01*cantidad de tributos*|Rechaza|
|<importeTotal><br><importeGravado>/<br><importeNoGravado>/<br><importeExento>/<br><importeReintegro>/<br><importeOtrosTributos>|369|El importe total debe ser igual a<br>la sumatoria de los campos:<br><importeGravado>,<br><importeNoGravado>,<br><importeExento>,<br><importeReintegro>,<br><importeOtrosTributos>,<br>sumatoria de<br><subtotalIVA><importe><br>(dentro del arraySubtotalesIVA).|Rechaza|
|||Margen de error:<br>Error relativo porcentual deberá<br>ser <= 0.01% o el error absoluto<br><=0.01*||



###### **<arrayItems>…</arrayItems>** 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|<tipo>|400|Al momento de informar los<br>ítems, el tipo de ítem debe ser<br>alguno de los habilitados.<br>Consultar el método<br>consultarTiposItem()|Rechaza|



37 de 144 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|<codigoTurismo>|401|Al momento de informar los<br>códigos de turismo, informar<br>alguno de los habilitados.<br>Consultar el método<br>consultarCodigosItemTurismo()|Rechaza|
|<codigoAlicuotaIVA>|403|Al momento de identificar la<br>alícuota de IVA aplicada al ítem<br>verificar que solo se corresponda<br>con el código 5 - 21%|Rechaza|
|<descripcion>|404|Es obligatorio identificar la<br>descripción del ítem. Su<br>dimensión no puede superar los<br>4000 caracteres alfanuméricos y<br>no puede venir vacío.|Rechaza|
|<tipo>/<br><importeItem>|406|Si el tipo de ítem es 0 - Item<br>general el importe del item debe<br>ser mayor o igual a 0 (cero).|Rechaza|
|<tipo>/<br><importeItem>|407|Si el tipo de ítem es 97 - Anticipo<br>se aceptan importes positivos o<br>negativos.|Rechaza|
|<tipo>/<br><importeItem>|408|Si el tipo de ítem es 99 -<br>Descuento General, el importe<br>deberá ser negativo.|Rechaza|
|<tipo>/<br><importeIVA>|409|Si el tipo de ítem es 0 - Item<br>general el importe IVA del ítem<br>debe ser mayor o igual a 0<br>(cero).|Rechaza|
|<tipo>/<br><importeIVA>|410|Si el tipo de ítem es 97 - Anticipo<br>se aceptan importes de importe<br>IVA positivos o negativos.|Rechaza|
|<tipo>/|411|Si el tipo de ítem es 99 -<br>Descuento General, el importe de|Rechaza|



38 de 144 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|<importeIVA>||IVA deberá ser negativo.||
|<codigoAlicuotaIVA>|412|La alícuota de IVA debe ser del<br>tipo (5 - 21%).|Rechaza|
|<codigoAlicuotaIVA>/<br><importeIVA>/<br><importeItem>|413|Aplicando el porcentaje de IVA al<br>importe del ítem <importeItem>,<br>el valor resultante debe ser igual<br>al importe de IVA <importeIVA><br>informado.|Rechaza|
|<importeIVA>/<br><importeItem>|414|El signo del campo <importeIVA><br>debe corresponder con el signo<br><importeItem>|Rechaza|
|<comprobanteRequest>/<br><codigoTipoComprobante><br><codigoTurismo>|415|Para comprobantes 195 - Factura<br>T, no se permite facturar solo<br>(codigoTurismo) 5 – Excedente.|Rechaza|



###### **<arraySubtotalesIVA>…</arraySubtotalesIVA>** 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|arraySubtotalesIVA|500|El array de subtotales de IVA es<br>obligatorio informarlo|Rechaza|
|<arraySubtotalesIVA><br><subtotalIVA><br><codigo>|501|Al momento de informar los<br>subtotales de IVA, informar<br>códigos habilitados. Consultar<br>métodoconsultarTiposIVA()<br>.|Rechaza|



39 de 144 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|<arraySubtotalesIVA><br><subtotalIVA><br><codigo>|502|No se permite repetir los códigos<br>de los subtotales de IVA.|Rechaza|
|<arraySubtotalesIVA>/<br><subtotalIVA>/<br><importe>|503|El campo importe de subtotales de<br>IVA es obligatorio informarlo y<br>mayor o igual a cero.|Rechaza|
|<arraySubtotalesIVA>/<br><subtotalIVA>/<br><codigo>||||
|<importe><br><arrayItems>/<br><item>/<br><codigoAlicuotaIVA>/|504|La suma de todos importes de IVA<br>del array de IVA para la misma<br>alícuota debe ser igual al valor<br>identificado en el campo importe<br>de subtotales de IVA para la<br>alícuota en cuestión.|Rechaza|
|<importeIVA>/||||



###### **<arrayOtrosTributos>…</arrayOtrosTributos>** 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|<otroTributo>/<br><codigo>|600|El código de tributo debe<br>corresponder con alguno de los<br>habilitados. Consultar el método<br>consultarTiposTributo()|Rechaza|
|<otroTributo>/<br><descripcion>/<br><codigo>|602|La descripción de otros tributos<br>puede no informarse. Si se<br>informa, su dimensión no puede<br>superar los 50 caracteres<br>alfanuméricos.|Rechaza|



40 de 144 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||Es obligatoria para <codigo> 99 –<br>Otro.||
|<otroTributo>/<br><baseImponible>|603|El campo base imponible puede no<br>informarse. Si se informa, debe<br>contener un valor mayor o igual a<br>cero.|Rechaza|
|<otroTributo>/<br><importe>|604|El campo importe debe informarse<br>con un valor mayor o igual a cero.|Rechaza|



###### **<arrayFormasPago>…</arrayFormasPago>** 

###### **Validaciones Excluyentes** 

|**Campo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|<formaPago>/<br><codigo>|700|Verificar que el código sea uno<br>de los habilitados. Consultar el<br>métodoconsultarFormasPago()|Rechaza|
|<formaPago>/<br><codigo>/<br><swiftCode>|701|Si el código de forma de pago<br>hace referencia a Tarjeta de<br>Débito o Crédito, no informar<br>código SWIFT.|Rechaza|
|<formaPago>/<br><codigo>/<br><tipoCuenta>|702|Si el código de forma de pago<br>hace referencia a Tarjeta de<br>Débito o Crédito, no informar<br>tipo de cuenta.|Rechaza|
|<formaPago>/<br><codigo>/<br><numeroCuenta>|703|Si el código de forma de pago<br>hace referencia a Tarjeta de<br>Débito o Crédito, no informar<br>número de cuenta.|Rechaza|
|<formaPago>/|704|Si el código de forma de pago<br>hace referencia a Tarjeta de|Rechaza|



41 de 144 

|**Campo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|<codigo>/<br><tipoTarjeta>||Débito o Crédito, el tipo de<br>tarjeta es obligatorio informarlo y<br>debe ser un tipo habilitado.<br>Consultar el método<br>consultarTiposTarjeta().||
|<formaPago>/<br><codigo>/<br><numeroTarjeta>|705|Si el código de forma de pago<br>hace referencia a Tarjeta de<br>Débito o Crédito, el número de<br>tarjeta es obligatorio informarlo y<br>solo los primeros 6 caracteres.|Rechaza|
|<formaPago>/<br><codigo>/<br><tipoTarjeta>|720|Si el código de forma de pago<br>hace referencia a Transferencia<br>Bancaria, no informar tipo de<br>tarjeta.|Rechaza|
|<formaPago>/<br><codigo>/<br><numeroTarjeta>|721|Si el código de forma de pago<br>hace referencia a Transferencia<br>Bancaria, no informar número de<br>tarjeta|Rechaza|
|<formaPago>/<br><codigo>/<br><tipoCuenta>|722|Si el código de forma de pago<br>hace referencia a Transferencia<br>Bancaria, es obligatorio informar<br>el tipo de cuenta y debe estar<br>habilitado. Consultar el método<br>consultarTiposCuenta().|Rechaza|
|<formaPago>/<br><codigo>/<br><numeroCuenta>|723|Si el código de forma de pago<br>hace referencia a Transferencia<br>Bancaria, informar un n° de<br>cuenta válido.|Rechaza|
|<formaPago>/<br><codigo>/<br><swiftCode>/<br><codigoRelacionEmisorReceptor>|724|Si el código de forma de pago<br>hace referencia a Transferencia<br>Bancaria e informa un código<br>Swift, el mismo debe<br>corresponder a un  código Swift<br>de Argentina cuando<br><codigoRelacionEmisorReceptor><br>es 2 o 6.<br>Y del exterior cuando|Rechaza|



42 de 144 

|**Campo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||<codigoRelacionEmisorReceptor><br>es 1,3,4 o 5.||
|<formaPago>/<br><codigo>/<br><tipoTarjeta>/||Si el código de forma de pago<br>hace referencia a Cuenta<br>Corriente no informar los tags<br><tipoTarjeta>||
|<numeroTarjeta>/<br><swiftCode>/<br><tipoCuenta>/<br><numeroCuenta>|730|<numeroTarjeta><br><swiftCode><br><tipoCuenta><br><numeroCuenta>|Rechaza|
|<formaPago>/<br><codigo>|731|Si el código de forma de pago<br>hace referencia a Cuenta<br>Corriente, solo puede informarse<br>una sola vez en el array.|Rechaza|
|<formaPago>/<br><codigo>/<br><codigoRelacionEmisorReceptor>|732|Si el código de forma de pago<br>hace referencia a Cuenta<br>Corriente,<br><codigoRelacionEmisorReceptor><br>debe ser 2 o 6|Rechaza|



###### **<arrayComprobantesAsociados>…</arrayComprobantesAsociados>** 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||Si el tipo de comprobante es||
|||195 – Factura T, no asociar<br>comprobantes.||
|<comprobanteRequest>/<br><codigoTipoComprobante>|800|Si el tipo de comprobante a<br>autorizar es 196 - Nota de Débito<br>T o 197 - Nota de Crédito T es<br>obligatorio informar<br>comprobantes asociados.|Rechaza|
|<comprobanteAsociado>/|801|Al momento de asociar un|Rechaza|



43 de 144 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|<codigoTipoComprobante>||comprobante, el tipo de<br>comprobante asociado debe ser<br>alguno de los habilitados.<br>Consultar método<br>consultarTiposComprobantes().||
|<comprobanteAsociado>/<br><codigoTipoComprobante>/<br><numeroPuntoVenta>/<br><numeroComprobante>|803|El comprobante asociado debe<br>pertenecer a un comprobante<br>registrado y autorizado en las<br>bases de esta administración<br>donde los emisores de ambos<br>sean iguales. De ser electrónicos<br>deberían ser iguales los<br>receptores.|Rechaza|
|<comprobanteAsociado>/<br><codigoTipoComprobante>/<br><numeroPuntoVenta>/<br><numeroComprobante>|804|No se permite informar<br>comprobantes asociados<br>repetidos.|Rechaza|
|<fechaEmision> /<br><comprobanteAsociado>|805|La fecha de emisión del<br>comprobante a autorizar debe ser<br>mayor o igual a la fecha del<br>comprobante asociado|Rechaza|
|<comprobanteAsociado>/<br><codigoTipoDocumento>/<br><numeroDocumento>|806|El receptor del comprobante a<br>autorizar debe coincidir con el<br>receptor del comprobante<br>asociado|Rechaza|
|<codigoTipoComprobante>/<br><importeTotal>|807|Cuando se requiere autorizar un<br>comprobante de Tipo Nota de<br>Crédito, y el importe de la<br>misma, supera el monto del o los<br>comprobante/s asociado/s que<br>esta ajustando.|Observa|



###### **<arrayDatosAdicionales>…</arrayDatosAdicionales>** 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|<tipoDatoAdicional>/|900|Si informa datos adicionales,|Rechaza|



44 de 144 

||**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|---|
||||verificar que sea uno de los datos||
|<t>|||habilitados. Consultar método||
||||consultarTiposDatosAdicionales()||



45 de 144 

#### **Consultar un comprobante autorizado (consultarComprobanteTipoPVentaNro)** 

Este método permite consultar los datos de un comprobante previamente autorizado. 

En la solicitud se enviará el tipo de comprobante, punto de venta y número de comprobante que se desea consultar. De ser estos datos válidos se devolverán todos los datos asociados a ese comprobante, caso contrario retornará el error asociado. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0046-05.png)



![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0046-06.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> <soapenv:Header/> <soapenv:Body> <cts:consultarComprobanteTipoPVentaNroRequest> <authRequest> 

46 de 144 

<token> **string** </token> <sign> **string** </sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> 

<codigoTipoComprobante> **short** </codigoTipoComprobante> 

<numeroPuntoVenta> **NumeroPuntoVentaSimpleType** </numeroPuntoVenta> <numeroComprobante> **NumeroComprobanteSimpleType** </numeroComprobante> 

</cts:consultarComprobanteTipoPVentaNroRequest> </soapenv:Body> </soapenv:Envelope> 

Dónde: 

**<consultarComprobanteTipoPVentaNroRequest>** es del tipo **ConsultarComprobanteTipoPVentaNroRequestType.** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|
|codigoTipoComprobante|Tipo de comprobante por<br>el cual se va a consultar.|S|short|3|
|numeroPuntoVenta|Número de punto de venta<br>por el cual se va a<br>consultar.|S|**NumeroPuntoVen**<br>**taSimpleType**|--|
|numeroComprobante|Número de comprobante<br>que se va a consultar|S|**NumeroComproba**<br>**nteSimpleType**|8|



47 de 144 

##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0048-02.png)



![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0048-03.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> <soapenv:Header/> <soapenv:Body> <cts:consultarComprobanteTipoPVentaNroResponse> <consultarComprobanteReturn> <comprobante> <codigoTipoComprobante> **`short`** </codigoTipoComprobante> 

<numeroPuntoVenta>NumeroPuntoVentaSimpleType</numeroPuntoVenta> 

<numeroComprobante>NumeroComprobanteSimpleType</numeroComprobante> 

<fechaEmision> **`date`** </fechaEmision> <codigoTipoAutorizacion>CodigoTipoAutorizacionSimpleType</codigoTipoAutorizaci on> <codigoAutorizacion> **`long`** </codigoAutorizacion> <fechaVencimiento> **`date`** </fechaVencimiento> <codigoTipoDocumento> **`short`** </codigoTipoDocumento> <numeroDocumento> **`string`** </numeroDocumento> 

<idImpositivo> **`string`** </idImpositivo> <codigoPais> **`short`** </codigoPais> 

48 de 144 

<domicilioReceptor> **`string`** </domicilioReceptor> <codigoRelacionEmisorReceptor> **`short`** </codigoRelacionEmisorReceptor> <importeGravado> **`ImporteNoNegativoSimpleType`** </importeGravado> <importeNoGravado> **`ImporteNoNegativoSimpleType`** </importeNoGravado> <importeExento> **`ImporteNoNegativoSimpleType`** </importeExento> <importeOtrosTributos> **`ImporteNoNegativoSimpleType`** </importeOtrosTributos> <importeReintegro> **`ImporteSimpleType`** </importeReintegro> <importeTotal> **`ImporteNoNegativoSimpleType`** </importeTotal> <codigoMoneda> **`string`** </codigoMoneda> <cotizacionMoneda> **`decimal`** </cotizacionMoneda> 

<cancelaEnMismaMonedaExtranjera> 

```
SiNoSimpleType
```

</cancelaEnMismaMonedaExtranjera> 

<observaciones> **`string`** </observaciones> 

<arrayItems> 

<item> 

<tipo> **`short`** </tipo> 

<codigoTurismo> **`short`** </codigoTurismo> 

<codigo> **`Texto50SimpleType`** </codigo> 

<descripcion> **`Texto4000SimpleType`** </descripcion> 

<codigoCondicionIVA> **`short`** </codigoCondicionIVA> 

<importeIVA> **`ImporteSimpleType`** </importeIVA> 

<importeItem> **`ImporteSimpleType`** </importeItem> 

</item> </arrayItems> 

<arrayComprobantesAsociados> 

<comprobanteAsociado> 

<codigoTipoComprobante> **`short`** </codigoTipoComprobante> 

49 de 144 

<numeroPuntoVenta> **`NumeroPuntoVentaSimpleType`** </numeroPuntoVenta> <numeroComprobante> **`NumeroComprobanteSimpleType`** </numeroComprobante> </comprobanteAsociado> </arrayComprobantesAsociados> <arrayOtrosTributos> <otroTributo> <codigo> **`short`** </codigo> <descripcion> **`Texto50SimpleType`** </descripcion> <baseImponible> **`ImporteSimpleType`** </baseImponible> <importe> **`ImporteSimpleType`** </importe> </otroTributo> </arrayOtrosTributos> <arraySubtotalesIVA> <subtotalIVA> <codigo> **`short`** </codigo> <importe> **`ImporteSimpleType`** </importe> </subtotalIVA> </arraySubtotalesIVA> <arrayDatosAdicionales> <tipoDatoAdicional> <t> **`short`** </t> <c1> **`string`** </c1> <c2> **`string`** </c2> <c3> **`string`** </c3> <c4> **`string`** </c4> <c5> **`string`** </c5> <c6> **`string`** </c6> </tipoDatoAdicional> </arrayDatosAdicionales> <arrayFormasPago> <formaPago> 

50 de 144 

<codigo> **`short`** </codigo> <swiftCode>SwiftCodeSimpleType</swiftCode> <tipoCuenta>TipoCuentaSimpleType</tipoCuenta> <numeroCuenta>NumeroCuentaSimpleType</numeroCuenta> <numeroTarjeta>NumeroTarjetaSeisPrimerosSympleType </numeroTarjeta> <importe>ImporteSimpleType</importe> </formaPago> </arrayFormasPago> </consultarComprobanteReturn> </cts:consultarComprobanteTipoPVentaNroResponse> </soapenv:Body> </soapenv:Envelope> 

51 de 144 

Dónde: 

###### **<consultarComprobanteReturn>** es del tipo **ConsultarComprobanteReturnType** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|comprobante|Ultimo número de<br>comprobante registrado<br>para la combinación<br>Cuit, Punto de venta y<br>Tipo de comprobante|N|**ComprobanteTyp**<br>**e**|--|
|arrayObservaciones|Si el negocio requiere<br>identificar validaciones,<br>el resultado de las no<br>superadas quedan<br>identificadas en el sig.<br>array.|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErrores|Si la información enviada<br>no supera las<br>validaciones de negocio,<br>en este array se detallan<br>los errores detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



##### **Validaciones del Negocio** 

**<mark><consultarUltimoComprobanteAutorizadoRequest>…</mark>** 

**</consultarUltimoComprobanteAutorizadoRequest>** 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|<codigoTipoComprobante>|2000|Evaluar que el tipo de|Rechaza|



52 de 144 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||comprobante que se está<br>consultando sea uno habilitado a<br>usar en el ws actual. Consultar el<br>método<br>consultarTiposComprobantes()<br>.||
|<numeroPuntoVenta>|2001|Evaluar si el punto de venta se<br>encuentra habilitado a utilizar en<br>el servicio en cuestión.|Rechaza|
|cuitRepresentada /<br>numeroPuntoVenta /<br>codigoTipoComprobante|2002|Debe tener al menos un<br>comprobante emitido para la<br>combinación CUIT, punto de venta<br>y tipo de comprobante|Rechaza|



53 de 144 

#### **Consultar último comprobante autorizado (consultarUltimoComprobanteAutorizado)** 

El método en cuestión permite consultar el último comprobante que fue autorizado para la combinación CUIT, punto de venta y tipo de comprobante. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0054-04.png)



![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0054-05.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> 

<soapenv:Body> 

<cts:consultarUltimoComprobanteAutorizadoRequest> 

<authRequest> 

<token> **string** </token> 

<sign> **string** </sign> 

<cuitRepresentada> **CuitSimpleType** </cuitRepresentada> 

</authRequest> 

<codigoTipoComprobante> **short** </codigoTipoComprobante> 

54 de 144 

<numeroPuntoVenta> **NumeroPuntoVentaSimpleType** </numeroPuntoVenta> </cts:consultarUltimoComprobanteAutorizadoRequest> </soapenv:Body> </soapenv:Envelope> 

Dónde: 

**<consultarUltimoComprobanteAutorizadoRequest>** es del tipo **ConsultarUltimoComprobanteAutorizadoRequestType.** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|
|codigoTipoComprobante|Tipo de comprobante por<br>el cual se va a consultar.|S|short|3|
|numeroPuntoVenta|Número de punto de venta<br>por el cual se va a<br>consultar.|S|**NumeroPuntoVen**<br>**taSimpleType**|--|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0055-06.png)



![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0055-07.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

55 de 144 

<soapenv:Header/> <soapenv:Body> <cts:consultarUltimoComprobanteAutorizadoResponse> <consultarUltimoComprobanteAutorizadoReturn> <numeroComprobante> **<u>NumeroComprobanteSimpleType</u>** </numeroComprobante> <fechaEmision> **date** </fechaEmision> <arrayErrores> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarUltimoComprobanteAutorizadoReturn> </cts:consultarUltimoComprobanteAutorizadoResponse> </soapenv:Body> </soapenv:Envelope> 

56 de 144 

Dónde: 

###### **<consultarUltimoComprobanteAutorizadoReturn>** es del tipo **ConsultarUltimoComprobanteAutorizadoReturnType** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|numeroComprobante|Ultimo número de<br>comprobante registrado<br>para la combinación<br>Cuit, Punto de venta y<br>Tipo de comprobante|N|**NumeroComprob**<br>**anteSimpleType**|--|
|fechaEmision|Fecha de emisión del<br>último comprobante<br>registrado para la<br>combinación Cuit, Punto<br>de venta y Tipo de<br>comprobante.|N|Date|--|
|arrayErrores|Si la información enviada<br>no supera las<br>validaciones de negocio,<br>en este array se detallan<br>los errores detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



##### **Validaciones del Negocio** 

**<mark><consultarUltimoComprobanteAutorizadoRequest>…</mark> </consultarUltimoComprobanteAutorizadoRequest>** 

###### **Validaciones Excluyentes** 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|<codigoTipoComprobante>|1000|Evaluar que el tipo de<br>comprobante que se está|Rechaza|



57 de 144 

|**Campo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||consultando sea uno habilitado a<br>usar en el ws actual. Consultar el<br>método<br>consultarTiposComprobantes()<br>.||
|<numeroPuntoVenta>|1001|Evaluar si el punto de venta se<br>encuentra habilitado a utilizar en<br>el servicio en cuestión.|Rechaza|
|cuitRepresentada /<br>numeroPuntoVenta /<br>codigoTipoComprobante|1002|Debe tener al menos un<br>comprobante emitido para la<br>combinación CUIT, punto de venta<br>y tipo de comprobante|Rechaza|



58 de 144 

#### **Consultar puntos de venta (consultarPuntosVenta)** 

Mediante este método se podrá consultar los puntos de venta que tienen habilitados para utilizar con el servicio. 

##### **Mensaje de Solicitud** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0059-03.png)



![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0059-04.png)


###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> <soapenv:Body> <cts:consultarPuntosVentaRequest> <authRequest> <token> **string** </token> 

<sign> **string** </sign> 

<cuitRepresentada> **CuitSimpleType** </cuitRepresentada> </authRequest> 

</cts:consultarPuntosVentaRequest> 

</soapenv:Body> </soapenv:Envelope> 

59 de 144 

Dónde: 

###### **<consultarPuntosVentaRequest>** es del tipo **ConsultarPuntosVentaRequestType.** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0060-02.png)


<!-- Start of picture text -->
Longitud<br>Campo / Grupo Descripción Oblig. Tipo<br>(máx)<br>Información de<br>authRequest autenticación del emisor  S AuthRequestType --<br>del request<br><!-- End of picture text -->

##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0060-05.png)



![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0060-06.png)



![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0060-07.png)


<!-- Start of picture text -->
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"<br>xmlns:cts="http://ar.gob.afip.wsct/CTService/"><br>   <soapenv:Header/><br>   <soapenv:Body><br>      <cts:consultarPuntosVentaResponse><br>         <consultarPuntosVentaReturn><br>            <arrayPuntosVenta><br>               <puntoVenta><br><numeroPuntoVenta> NumeroPuntoVentaSimpleType </numeroPuntoVenta><br>               <bloqueado> SiNoSimpleType </bloqueado><br><!-- End of picture text -->

60 de 144 

<fechaBaja> **date** </fechaBaja> </puntoVenta> </arrayPuntosVenta> 

<arrayErrores> 

<codigoDescripcion> 

<codigo> **short** </codigo> 

<descripcion> **string** </descripcion> 

</codigoDescripcion> 

</arrayErrores> 

<arrayErroresFormato> 

<codigoDescripcionString> 

<codigo> **string** </codigo> 

<descripcion> **string** </descripcion> 

</codigoDescripcionString> 

</arrayErroresFormato 

</consultarPuntosVentaReturn> 

</cts:consultarPuntosVentaResponse> 

- </soapenv:Body> 

</soapenv:Envelope> 

Dónde: 

###### **<consultarPuntosVentaReturn>** es del tipo **ConsultarPuntosVentaReturnType** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayPuntosVenta|Listado con los puntos de<br>venta habilitados a<br>interactuar con el ws en<br>cuestión.|N|ArrayPuntoVentaTyp<br>e|--|



61 de 144 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayErrores|Si la información enviada<br>no supera las<br>validaciones de negocio,<br>en este array se detallan<br>los errores detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



**<arrayPuntosVenta>** es del tipo **ArrayPuntosVentaType,** que es un array de **<puntoVenta>** del tipo **NumeroPuntoVentaSimpleType** 

De corresponder, se detallan el o los puntos de venta existentes.  Está compuesto por los siguientes campos: 

###### **<puntoVenta>** 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Long**<br>**(máx**<br>**)**|
|---|---|---|---|---|
|numeroPuntoVenta|Número de punto de venta|S|NumeroPun<br>toVentaSim<br>pleType|5|
|bloqueado|Indica si el punto de venta<br>se encuentra o no<br>bloqueado. ‘Si’: Bloqueado,<br>‘No’: No Bloqueado.|S|SiNoSimple<br>Type|1|
|fechaBaja|Fecha en la que se dio de<br>baja el punto de venta.<br>Formato AAAA-MM-DD.|N|date|--|



##### **Validaciones del Negocio** 

**<mark>< consultarPuntosVentaRequest>…</mark>** 

**</ consultarPuntosVentaRequest>** 

62 de 144 

###### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|cuitRepresentada|1106|Deberá contener al menos un<br>punto de venta habilitado a<br>utilizar con el presente ws|Rechaza|



63 de 144 

#### **Consulta códigos de ítem de turismo (consultarCodigosItemTurismo)** 

Mediante este método se podrá consultar los códigos correspondientes a los ítems de Turismo 

##### **Mensaje de Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> 

<soapenv:Body> 

<cts:consultarCodigosItemTurismoRequest> 

<authRequest> 

<token> **string** </token> 

<sign> **string** </sign> 

<cuitRepresentada> **CuitSimpleType** </cuitRepresentada> 

</authRequest> 

</cts:consultarCodigosItemTurismoRequest> </soapenv:Body> </soapenv:Envelope> 

Dónde: 

**<consultarCodigosItemTurismoRequest>** es del tipo **ConsultarCodigosItemTurismoRequestType.** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de|S|AuthRequestType|--|



64 de 144 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
||autenticación del emisor<br>del request||||



##### **Mensaje de Respuesta** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header> 

<info xmlns="https://ar.gob.afip.wsct/CTService/"> 

<ambiente> **string** </ambiente> 

<fecha> **date** </fecha> 

</info> </soapenv:Header> 

<soapenv:Body> 

<cts:consultarCodigosItemTurismoResponse> 

<consultarCodigosItemTurismoReturn> <arrayCodigosItem> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayCodigosItem> <arrayErrores> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> 

65 de 144 

</arrayErrores> <arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarCodigosItemTurismoReturn> </cts:consultarCodigosItemTurismoResponse> </soapenv:Body> </soapenv:Envelope> 

Dónde: 

**<consultarCodigosItemTurismoReturn>** es del tipo **ConsultarCodigosItemTurismoReturnType** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayCodigosItem|Listado de códigos de<br>ítems habilitados a<br>informar en el detalle del<br>comprobante|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErrores|Si la información enviada<br>no supera las<br>validaciones de negocio,<br>en este array se detallan<br>los errores detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



66 de 144 

#### **Consulta los tipos de comprobantes habilitados (consultarTiposComprobantes)** 

Mediante este método se podrá consultar los tipos de comprobantes habilitados interactuar con el presente web service. 

##### **Mensaje de Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> 

<soapenv:Body> 

- <cts:consultarTiposComprobantesRequest> 

<authRequest> 

<token> **string** </token> 

<sign> **string** </sign> 

<cuitRepresentada> **CuitSimpleType** </cuitRepresentada> 

</authRequest> 

- </cts:consultarTiposComprobantesRequest> 

- </soapenv:Body> 

</soapenv:Envelope> 

Dónde: 

**<consultarTiposComprobantesRequest>** es del tipo **ConsultarTiposComprobantesRequestType.** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|



67 de 144 

##### **Mensaje de Respuesta** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header> 

<info xmlns="https://ar.gob.afip.wsct/CTService/"> 

<ambiente> **string** </ambiente> 

<fecha> **date** </fecha> 

</info> 

</soapenv:Header> 

<soapenv:Body> 

<cts:consultarTiposComprobantesResponse> 

<consultarTiposComprobantesReturn> 

<arrayTiposComprobantes> 

<codigoDescripcion> 

<codigo> **short** </codigo> 

<descripcion> **string** </descripcion> 

</codigoDescripcion> 

</arrayTiposComprobantes> 

</arrayCodigosItem> 

<arrayErrores> 

<codigoDescripcion> 

<codigo> **short** </codigo> 

<descripcion> **string** </descripcion> 

</codigoDescripcion> 

</arrayErrores> 

<arrayErroresFormato> 

<codigoDescripcionString> 

68 de 144 

<codigo> **string** </codigo> 

<descripcion> **string** </descripcion> </codigoDescripcionString> 

</arrayErroresFormato> 

</consultarTiposComprobantesReturn> 

</cts:consultarTiposComprobantesResponse> 

</soapenv:Body> 

</soapenv:Envelope> 

Dónde: 

**<consultarTiposComprobantesReturn>** es del tipo **ConsultarTiposComprobantesResponseType** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayTiposComprobantes|Listado con los tipos<br>de comprobantes|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErrores|Si la información<br>enviada no supera las<br>validaciones de<br>negocio, en este array<br>se detallan los errores<br>detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



69 de 144 

#### **Consulta los tipos de documentos habilitados (consultarTiposDocumento)** 

Mediante este método se podrá consultar los tipos de documentos de receptores de comprobantes habilitados a ser informados en el presente ws. 

##### **Mensaje de Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> 

<soapenv:Body> 

<cts: consultarTiposDocumentoRequest> 

<authRequest> 

<token> **string** </token> 

<sign> **string** </sign> 

<cuitRepresentada> **CuitSimpleType** </cuitRepresentada> 

</authRequest> 

</cts: consultarTiposDocumentoRequest> 

</soapenv:Body> 

</soapenv:Envelope> 

Dónde: 

**<consultarTiposDocumentoRequest>** es del tipo **ConsultarTiposDocumentoRequestType.** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de|S|AuthRequestType|--|



70 de 144 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
||autenticación del emisor<br>del request||||



##### **Mensaje de Respuesta** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header> 

<info xmlns="https://ar.gob.afip.wsct/CTService/"> 

<ambiente> **string** </ambiente> 

<fecha> **date** </fecha> 

</info> </soapenv:Header> <soapenv:Body> <cts:consultarTiposDocumentoResponse> <consultarTiposDocumentoReturn> <arrayTiposDocumento> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayTiposDocumento> <arrayErrores> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> 

71 de 144 

<arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarTiposDocumentoReturn> </cts:consultarTiposDocumentoResponse> </soapenv:Body> </soapenv:Envelope> 

72 de 144 

Dónde: 

###### **<consultarTiposDocumentoReturn>** es del tipo **ConsultarTiposDocumentoReturnType** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayTiposDocumento|Listado con los tipos<br>de documentos<br>habilitados a informar<br>sobre el receptor del<br>comprobante|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErrores|Si la información<br>enviada no supera las<br>validaciones de<br>negocio, en este array<br>se detallan los errores<br>detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



73 de 144 

#### **Consulta los tipos de ítems (consultarTiposItem)** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> 

<soapenv:Body> 

<cts:consultarTiposItemRequest> 

<authRequest> 

<token> **string** </token> 

<sign> **string** </sign> 

<cuitRepresentada> **CuitSimpleType** </cuitRepresentada> 

</authRequest> 

</cts:consultarTiposItemRequest> </soapenv:Body> </soapenv:Envelope> 

Dónde: 

###### **<consultarTiposItemRequest>** es del tipo **ConsultarTiposItemRequestType.** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|



##### **Mensaje de Respuesta** 

###### **Esquema** 

74 de 144 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header> 

<info xmlns="https://ar.gob.afip.wsct/CTService/"> 

<ambiente> **string** </ambiente> 

<fecha> **date** </fecha> 

</info> </soapenv:Header> <soapenv:Body> <cts:consultarTiposItemResponse> <arrayTiposItem> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayTiposItem> <arrayErrores> <codigoDescripcion> 

<codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <arrayErroresFormato> <codigoDescripcionString> 

<codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </cts:consultarTiposItemResponse> </soapenv:Body> </soapenv:Envelope> 

75 de 144 

###### Dónde: 

###### **<consultarTiposItemReturn>** es del tipo **ConsultarTiposItemReturnType** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayTiposItem|Listado con los tipos<br>de Items habilitados a<br>informar al momento<br>identificar el tipo de<br>ítem del comprobante.|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErrores|Si la información<br>enviada no supera las<br>validaciones de<br>negocio, en este array<br>se detallan los errores<br>detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



76 de 144 

#### **Consulta los tipos de IVA (consultarTiposIVA)** 

Mediante este método se podrá consultar los tipos de IVA habilitados a informar al momento de identificar el detalle del comprobante. 

##### **Mensaje de Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> <soapenv:Body> 

<cts:consultarTiposIVARequest> 

<authRequest> 

<token> **string** </token> 

<sign> **string** </sign> 

<cuitRepresentada> **CuitSimpleType** </cuitRepresentada> 

</authRequest> 

</cts:consultarTiposIVARequest> </soapenv:Body> </soapenv:Envelope> 

Dónde: 

###### **<consultarTiposIVARequest>** es del tipo **ConsultarTiposIVARequestType.** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|



77 de 144 

##### **Mensaje de Respuesta** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header> 

<info xmlns="https://ar.gob.afip.wsct/CTService/"> 

<ambiente> **string** </ambiente> 

<fecha> **date** </fecha> 

</info> 

</soapenv:Header> 

<soapenv:Body> 

<cts:consultarTiposIVAResponse> 

<consultarTiposIVAReturn> 

<arrayTiposIVA> 

<codigoDescripcion> 

<codigo> **short** </codigo> 

<descripcion> **string** </descripcion> 

</codigoDescripcion> 

<porcentaje>?</porcentaje> 

</arrayTiposIVA> <arrayErrores> 

<codigoDescripcion> 

<codigo> **short** </codigo> 

<descripcion> **string** </descripcion> 

</codigoDescripcion> 

</arrayErrores> 

<arrayErroresFormato> 

<codigoDescripcionString> 

78 de 144 

<codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarTiposIVAReturn> </cts:consultarTiposIVAResponse> </soapenv:Body> </soapenv:Envelope> 

Dónde: 

###### **<consultarTiposIVAReturn>** es del tipo **ConsultarTiposIVAReturnType** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayTiposIVA|Listado con los tipos<br>de IVA habilitados a<br>informar al momento<br>de registrar el detalle<br>comprobante.|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErrores|Si la información<br>enviada no supera las<br>validaciones de<br>negocio, en este array<br>se detallan los errores<br>detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



79 de 144 

#### **Consulta los tipos de Tributo (consultarTiposTributo)** 

Mediante este método se podrá consultar los tipos de tributos habilitados a informar al momento de identificar el detalle del comprobante. 

##### **Mensaje de Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> 

<soapenv:Body> 

<cts:consultarTiposTributoRequest> 

<authRequest> 

<token> **string** </token> 

<sign> **string** </sign> 

<cuitRepresentada> **CuitSimpleType** </cuitRepresentada> 

</authRequest> 

</cts:consultarTiposTributoRequest> </soapenv:Body> </soapenv:Envelope> 

Dónde: 

**<consultarTiposTributoRequest>** es del tipo **ConsultarTiposTributosRequestType.** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor|S|AuthRequestType|--|



80 de 144 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
||del request||||



##### **Mensaje de Respuesta** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header> 

<info xmlns="https://ar.gob.afip.wsct/CTService/"> 

<ambiente> **string** </ambiente> 

<fecha> **date** </fecha> 

</info> </soapenv:Header> <soapenv:Body> <cts:consultarTiposTributoResponse> <consultarTiposTributoReturn> <arrayTiposTributo> <codigoDescripcionString> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayTiposTributo> <arrayErrores> <codigoDescripcion> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> 

81 de 144 

<arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarTiposTributoReturn> 

</cts:consultarTiposTributoResponse> 

</soapenv:Body> </soapenv:Envelope> 

Dónde: 

###### **<consultarTiposTributoReturn>** es del tipo **ConsultarTiposTributoReturnType** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayTiposTributo|Listado con los tipos<br>de tributos habilitados<br>a informar al momento<br>de registrar el detalle<br>comprobante.|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErrores|Si la información<br>enviada no supera las<br>validaciones de<br>negocio, en este array<br>se detallan los errores<br>detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



82 de 144 

#### **Consulta relaciones Emisor Receptor (consultarRelacionEmisorReceptor)** 

Mediante este método se podrá consultar diferentes relaciones a informar entre el emisor y el receptor del comprobante. 

##### **Mensaje de Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> 

<soapenv:Body> 

<cts:consultarRelacionEmisorReceptorRequest> 

<authRequest> 

<token> **string** </token> 

<sign> **string** </sign> 

<cuitRepresentada> **CuitSimpleType** </cuitRepresentada> 

</authRequest> 

</cts:consultarRelacionEmisorReceptorRequest> 

</soapenv:Body> 

</soapenv:Envelope> 

Dónde: 

**<consultarRelacionEmisorReceptorRequest>** es del tipo **consultarRelacionEmisorReceptorRequestType.** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
||Información de||||
|authRequest|autenticación del emisor<br>del request|S|AuthRequestType|--|



83 de 144 

##### **Mensaje de Respuesta** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header> 

<info xmlns="https://ar.gob.afip.wsct/CTService/"> 

<ambiente> **string** </ambiente> 

<fecha> **date** </fecha> 

</info> 

</soapenv:Header> 

<soapenv:Body> 

<cts:consultarRelacionEmisorReceptorResponse> 

<consultarRelacionEmisorReceptorReturn> 

<arrayRelacionesEmisorReceptor> 

<codigoDescripcion> 

<codigo> **short** </codigo> 

<descripcion> **string** </descripcion> 

</codigoDescripcion> 

</arrayRelacionesEmisorReceptor> 

<arrayErrores> 

<codigoDescripcion> 

<codigo> **short** </codigo> 

<descripcion> **string** </descripcion> 

</codigoDescripcion> 

</arrayErrores> 

<arrayErroresFormato> 

<codigoDescripcionString> 

<codigo> **string** </codigo> 

84 de 144 

<descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarRelacionEmisorReceptorReturn> </cts:consultarRelacionEmisorReceptorResponse> </soapenv:Body> </soapenv:Envelope> 

85 de 144 

###### Dónde: 

###### **< consultarRelacionEmisorReceptorReturn>** es del tipo **ConsultarRelacionEmisorReceptorReturnType** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayRelacionesEmisorRe<br>ceptor|Listado con los tipos<br>de relaciones<br>habilitadas a informar<br>el comprobante.|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErrores|Si la información<br>enviada no supera las<br>validaciones de<br>negocio, en este array<br>se detallan los errores<br>detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



86 de 144 

#### **Consultar Países (consultarPaises)** 

Mediante este método se podrá consultar diferentes países disponibles a informar al momento de autorizar el comprobante. 

##### **Mensaje de Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> 

<soapenv:Body> 

<cts:consultarPaisesRequest> 

<authRequest> 

<token> **string** </token> 

<sign> **string** </sign> 

<cuitRepresentada> **CuitSimpleType** </cuitRepresentada> 

</authRequest> 

</cts:consultarPaisesRequest> 

</soapenv:Body> 

</soapenv:Envelope> 

Dónde: 

**<consultarPaisesRequest>** es del tipo **ConsultarPaisesRequestType.** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|



87 de 144 

##### **Mensaje de Respuesta** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header> 

<info xmlns="https://ar.gob.afip.wsct/CTService/"> 

<ambiente> **string** </ambiente> 

<fecha> **date** </fecha> 

</info> 

</soapenv:Header> 

<soapenv:Body> 

<cts:consultarPaisesResponse> <consultarPaisesReturn> <arrayPaises> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayPaises> <arrayErrores> <codigoDescripcion> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> 

88 de 144 

</codigoDescripcionString> </arrayErroresFormato> </consultarPaisesReturn> </cts:consultarPaisesResponse> </soapenv:Body> </soapenv:Envelope> 

###### Dónde: 

###### **<consultarPaisesReturn>** es del tipo **ConsultarPaisesReturnType** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayPaises|Listado con los países.|N|ArrayCodigosDescrip<br>cionesStringType|--|
|arrayErrores|Si la información<br>enviada no supera las<br>validaciones de<br>negocio, en este array<br>se detallan los errores<br>detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



89 de 144 

#### **Consultar Monedas (consultarMonedas)** 

Mediante este método se podrá consultar las diferentes monedas disponibles a informar al momento de autorizar el comprobante. 

##### **Mensaje de Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> 

<soapenv:Body> 

<cts:consultarMonedasRequest> 

<authRequest> 

<token> **string** </token> 

<sign> **string** </sign> 

<cuitRepresentada> **CuitSimpleType** </cuitRepresentada> 

</authRequest> 

</cts:consultarMonedasRequest> 

</soapenv:Body> 

</soapenv:Envelope> 

Dónde: 

###### **<consultarMonedasRequest>** es del tipo **ConsultarMonedasRequestType.** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor|S|AuthRequestType|--|



90 de 144 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
||del request||||



##### **Mensaje de Respuesta** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header> 

<info xmlns="https://ar.gob.afip.wsct/CTService/"> 

<ambiente> **string** </ambiente> 

<fecha> **date** </fecha> 

</info> </soapenv:Header> <soapenv:Body> <cts:consultarMonedasResponse> <consultarMonedasReturn> <arrayTiposMoneda> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayTiposMoneda> <arrayErrores> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> 

91 de 144 

<arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarMonedasReturn> </cts:consultarMonedasResponse> </soapenv:Body> </soapenv:Envelope> 

92 de 144 

###### Dónde: 

###### **<consultarMonedasReturn>** es del tipo **ConsultarMonedasReturnType** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayTiposMoneda|Listado con las<br>monedas habilitadas.|N|ArrayCodigosDescrip<br>cionesStringType|--|
|arrayErrores|Si la información<br>enviada no supera las<br>validaciones de<br>negocio, en este array<br>se detallan los errores<br>detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



93 de 144 

#### **Consultar formas de pago (consultarFormasPago)** 

Mediante este método se podrá consultar las diferentes formas de pago disponibles a informar al momento de autorizar el comprobante. 

##### **Mensaje de Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> 

<soapenv:Body> 

<cts:consultarFormasPagoRequest> 

<authRequest> 

<token> **string** </token> 

<sign> **string** </sign> 

<cuitRepresentada> **CuitSimpleType** </cuitRepresentada> 

</authRequest> 

</cts:consultarFormasPagoRequest> 

</soapenv:Body> 

</soapenv:Envelope> 

Dónde: 

###### **<consultarFormasPagoRequest>** es del tipo **ConsultarFormasPagoRequestType.** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor|S|AuthRequestType|--|



94 de 144 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
||del request||||



##### **Mensaje de Respuesta** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header> <info xmlns="https://ar.gob.afip.wsct/CTService/"> 

<ambiente> **string** </ambiente> 

<fecha> **date** </fecha> 

</info> </soapenv:Header> <soapenv:Body> <cts:consultarFormasPagoResponse> <consultarFormasPagoReturn> <arrayFormasPago> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayFormasPago> <arrayErrores> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> 

95 de 144 

<arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarFormasPagoReturn> </cts:consultarFormasPagoResponse> </soapenv:Body> </soapenv:Envelope> 

96 de 144 

###### Dónde: 

###### **<consultarFormasPagoReturn>** es del tipo **ConsultarFormasPagoReturnType** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayFormasPago|Listado con las<br>diferentes formas de<br>pago habilitadas a<br>informar sobre el<br>comprobante.|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErrores|Si la información<br>enviada no supera las<br>validaciones de<br>negocio, en este array<br>se detallan los errores<br>detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



97 de 144 

#### **Consultar condiciones de IVA (consultarCondicionesIVA)** 

Mediante este método se podrá consultar las diferentes condiciones de IVA disponibles a informar al momento de autorizar el comprobante. 

##### **Mensaje de Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> 

<soapenv:Body> 

<cts:consultarCondicionesIVARequest> 

<authRequest> 

<token> **string** </token> 

<sign> **string** </sign> 

<cuitRepresentada> **CuitSimpleType** </cuitRepresentada> 

</authRequest> 

</cts:consultarCondicionesIVARequest> 

</soapenv:Body> 

</soapenv:Envelope> 

Dónde: 

**<consultarCondicionesIVARequest>** es del tipo **ConsultarCondicionesIVARequestType.** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|



98 de 144 

##### **Mensaje de Respuesta** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header> 

<info xmlns="https://ar.gob.afip.wsct/CTService/"> 

<ambiente> **string** </ambiente> 

<fecha> **date** </fecha> 

</info> 

</soapenv:Header> 

<soapenv:Body> 

<cts:consultarCondicionesIVAResponse> 

<consultarCondicionesIVAReturn> 

<arrayCondicionesIVA> 

<codigoDescripcionString> 

<codigo> **string** </codigo> 

<descripcion> **string** </descripcion> 

</codigoDescripcionString> 

</arrayCondicionesIVA> 

<arrayErrores> 

<codigoDescripcion> 

<codigo> **short** </codigo> 

<descripcion> **string** </descripcion> 

</codigoDescripcion> 

</arrayErrores> 

<arrayErroresFormato> 

<codigoDescripcionString> 

<codigo> **string** </codigo> 

99 de 144 

<descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarCondicionesIVAReturn> </cts:consultarCondicionesIVAResponse> </soapenv:Body> </soapenv:Envelope> 

100 de 144 

Dónde: 

###### **<consultarCondicionesIVAReturn>** es del tipo **ConsultarCondicionesIVAReturnType** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayCondicionesIVA|Listado con las<br>diferentes condiciones<br>de IVA habilitadas a<br>informar sobre el<br>comprobante.|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErrores|Si la información<br>enviada no supera las<br>validaciones de<br>negocio, en este array<br>se detallan los errores<br>detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



101 de 144 

#### **Consultar CUIT Países (consultarCUITsPaises)** 

Mediante este método se podrá consultar los diferentes CUIT de países habilitados a  informar al momento de autorizar el comprobante. 

##### **Mensaje de Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> 

<soapenv:Body> 

<cts:consultarCUITsPaisesRequest> 

<authRequest> 

<token> **string** </token> 

<sign> **string** </sign> 

<cuitRepresentada> **CuitSimpleType** </cuitRepresentada> 

</authRequest> 

</cts:consultarCUITsPaisesRequest> </soapenv:Body> </soapenv:Envelope> 

Dónde: 

###### **<consultarCUITsPaisesRequest>** es del tipo **ConsultarCUITsPaisesRequestType.** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|



102 de 144 

##### **Mensaje de Respuesta** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header> 

<info xmlns="https://ar.gob.afip.wsct/CTService/"> 

<ambiente> **string** </ambiente> 

<fecha> **date** </fecha> 

</info> 

</soapenv:Header> 

<soapenv:Body> 

<cts:consultarCUITsPaisesResponse> 

<consultarCUITsPaisesReturn> 

<arrayCuitPaises> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayCuitPaises> <arrayErrores> 

<codigoDescripcion> 

<codigo> **short** </codigo> 

<descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> 

103 de 144 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0104-00.png)


<!-- Start of picture text -->
               </codigoDescripcionString><br>            </arrayErroresFormato><br>         </consultarCUITsPaisesReturn><br>      </cts:consultarCUITsPaisesResponse><br>   </soapenv:Body><br></soapenv:Envelope><br><!-- End of picture text -->

Dónde: 

###### **<consultarCUITsPaisesReturn>** es del tipo **ConsultarCUITsPaisesReturnType** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayCuitPaises|Listado con los<br>diferentes CUIT país<br>habilitados a informar<br>sobre el comprobante.|N|ArrayCodigosDescrip<br>cionesStringType|--|
|arrayErrores|Si la información<br>enviada no supera las<br>validaciones de<br>negocio, en este array<br>se detallan los errores<br>detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



104 de 144 

#### **Consultar Cotización de la moneda (consultarCotizacion)** 

Mediante este método se podrá consultar la cotización de la moneda al momento de invocar al método público. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0105-04.png)



![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0105-05.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> 

<soapenv:Body> 

<cts:consultarCotizacionRequest> 

<authRequest> 

<token> **string** </token> 

<sign> **string** </sign> 

<cuitRepresentada> **CuitSimpleType** </cuitRepresentada> 

</authRequest> 

<codigoMoneda>?</codigoMoneda> 

</cts:consultarCotizacionRequest> 

</soapenv:Body> 

</soapenv:Envelope> 

105 de 144 

Dónde: 

###### **<consultarCotizacionRequest>** es del tipo **ConsultarCotizacionRequestType.** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|
|codigoMoneda|Código de la Moneda por<br>la cual se intenta<br>consultar la última<br>cotización disponible.|S|String|3|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0106-05.png)



![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0106-06.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header> 

<info xmlns="https://ar.gob.afip.wsct/CTService/"> 

<ambiente> **string** </ambiente> 

<fecha> **date** </fecha> 

</info> </soapenv:Header> <soapenv:Body> <cts:consultarCotizacionResponse> 

<consultarCotizacionReturn> 

106 de 144 

<cotizacionMoneda> **decimal** </cotizacionMoneda> <cancelaEnMismaMonedaExtranjera> 

###### **SiNoSimpleType** 

</cancelaEnMismaMonedaExtranjera> 

<arrayErrores> <codigoDescripcion> 

<codigo> **short** </codigo> 

<descripcion> **string** </descripcion> 

</codigoDescripcion> 

</arrayErrores> 

<arrayErroresFormato> 

<codigoDescripcionString> <codigo> **string** </codigo> 

<descripcion> **string** </descripcion> 

</codigoDescripcionString> 

</arrayErroresFormato> 

</consultarCotizacionReturn> 

</cts:consultarCotizacionResponse> </soapenv:Body> </soapenv:Envelope> 

Dónde: 

###### **<consultarCotizacionReturn>** es del tipo **ConsultarCotizacionReturnType** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|cotizacionMoneda|Cotización<br>correspondiente al tipo<br>de moneda enviado en<br>el request sobre el<br>campo<br><codigoMoneda>|N|decimal|--|



107 de 144 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayErrores|Si la información<br>enviada no supera las<br>validaciones de<br>negocio, en este array<br>se detallan los errores<br>detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



##### **Validaciones del Negocio** 

###### **<consultarCotizacionRequest>…</consultarCotizacionRequest>** 

###### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|codigoMoneda|210|Deberá coincidir con alguno<br>de los códigos de moneda<br>disponibles. Consultar método<br>_consultarMonedas_|Rechaza|



#### **Consultar Novedades (consultarNovedades)** 

Mediante este método se podrá consultar todas las notificaciones referentes al servicio en cuestión. 

##### **Mensaje de Solicitud** 

###### **Esquema** 

108 de 144 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0109-00.png)



![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0109-01.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> <soapenv:Body> 

<cts:consultarNovedadesRequest> 

<authRequest> 

<token> **string** </token> 

<sign> **string** </sign> <cuitRepresentada> **CuitSimpleType** </cuitRepresentada> 

</authRequest> 

</cts:consultarNovedadesRequest> 

</soapenv:Body> </soapenv:Envelope> 

Dónde: 

###### **<consultarNovedadesRequest>** es del tipo **ConsultarNovedadesRequestType.** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
||Información de||||
|authRequest|autenticación del emisor<br>del request|S|AuthRequestType|--|



109 de 144 

##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0110-02.png)



![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0110-03.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header> <info xmlns="https://ar.gob.afip.wsct/CTService/"> <ambiente> **string** </ambiente> <fecha> **date** </fecha> </info> </soapenv:Header> <soapenv:Body> <cts:consultarNovedadesResponse> <ConsultarNovedadesReturn> <arrayNovedades> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayNovedades> <arrayErrores> <codigoDescripcion> <codigo> **short** </codigo> 

110 de 144 

<descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </ConsultarNovedadesReturn> </cts:consultarNovedadesResponse> </soapenv:Body> </soapenv:Envelope> 

Dónde: 

###### **<ConsultarNovedadesReturn>** es del tipo **ConsultarNovedadesReturnType** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayNovedades|Listado de Novedades|N|ArrayCodigosDescrip<br>cionesStringType|--|
|arrayErrores|Si la información<br>enviada no supera las<br>validaciones de<br>negocio, en este array<br>se detallan los errores<br>detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



111 de 144 

#### **Consultar tipos de tarjetas (consultarTiposTarjeta)** 

Mediante este método se podrá consultar las diferentes tipos de tarjetas a utilizar al momento de autorizar un comprobante dependiendo de su forma de pago. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0112-04.png)



![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0112-05.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> <soapenv:Body> <cts:consultarTiposTarjetaRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> 

<cuitRepresentada> **CuitSimpleType** </cuitRepresentada> </authRequest> 

<formaPago> **short** </formaPago> 

</cts:consultarTiposTarjetaRequest> 

</soapenv:Body> 

</soapenv:Envelope> 

112 de 144 

Dónde: 

###### **<consultarTiposTarjetaRequest>** es del tipo **ConsultarTiposTarjetaRequestType.** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|
|formaPago|Forma de pago por la cual<br>se quieren consultar los<br>tipos de tarjetas<br>habilitadas.|S|short|3|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0113-05.png)



![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0113-06.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header> 

<info xmlns="https://ar.gob.afip.wsct/CTService/"> 

<ambiente> **string** </ambiente> 

<fecha> **date** </fecha> 

</info> 

</soapenv:Header> 

113 de 144 

<soapenv:Body> <cts:consultarTiposTarjetaResponse> <consultarTiposTarjetaReturn> <arrayTiposTarjeta> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayTiposTarjeta> <arrayErrores> codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarTiposTarjetaReturn> </cts:consultarTiposTarjetaResponse> </soapenv:Body> </soapenv:Envelope> 

Dónde: 

**<consultarTiposTarjetaReturn>** es del tipo **ConsultarTiposTarjetaReturnType** 

114 de 144 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayTiposTarjeta|Listado con los tipos<br>de tarjetas habilitadas<br>a informar sobre el<br>comprobante.|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErrores|Si la información<br>enviada no supera las<br>validaciones de<br>negocio, en este array<br>se detallan los errores<br>detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



##### **Validaciones del Negocio** 

###### **<consultarTiposTarjetaRequest>…</consultarTiposTarjetaRequest>** 

###### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|formaPago|1200|Deberá coincidir con las formas<br>de pago posibles 1 - debito, 2 -<br>crédito. Consultar método<br>_consultarFormasPago_|Rechaza|



#### **Consultar tipos de cuenta (consultarTiposCuenta)** 

Mediante este método se podrá consultar las diferentes tipos de cuenta a utilizar al momento de autorizar el comprobante. 

115 de 144 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0116-02.png)



![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0116-03.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> <soapenv:Body> <cts:consultarTiposCuentaRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> 

<cuitRepresentada> **CuitSimpleType** </cuitRepresentada> </authRequest> 

</cts:consultarTiposCuentaRequest> </soapenv:Body> </soapenv:Envelope> 

Dónde: 

**<consultarTiposCuentaRequest>** es del tipo **ConsultarTiposCuentaRequestType.** 

116 de 144 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0117-03.png)



![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0117-04.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> <soapenv:Header> <info xmlns="https://ar.gob.afip.wsct/CTService/"> <ambiente> **string** </ambiente> <fecha> **date** </fecha> </info> </soapenv:Header> <soapenv:Body> <cts:consultarTiposCuentaResponse> <consultarTiposCuentaReturn> <arrayTiposCuenta> codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayTiposCuenta> 

117 de 144 

<arrayErrores> codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarTiposCuentaReturn> </cts:consultarTiposCuentaResponse> </soapenv:Body> </soapenv:Envelope> 

Dónde: 

###### **<consultarTiposCuentaReturn>** es del tipo **ConsultarTiposCuentaReturnType** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayTiposCuenta|Listado con los tipos<br>de cuenta habilitadas<br>a informar sobre el<br>comprobante.|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErrores|Si la información<br>enviada no supera las<br>validaciones de<br>negocio, en este array<br>se detallan los errores<br>detectados|N|ArrayCodigosDescrip<br>cionesType|--|



118 de 144 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



119 de 144 

#### **Consultar tipos de datos adicionales (consultarTiposDatosAdicionales)** 

Mediante este método se podrá consultar todos los datos adicionales a informar sobre un comprobante según RG. 

##### **Mensaje de Solicitud** 

###### **Esquema** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0120-04.png)



![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0120-05.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header/> 

<soapenv:Body> 

<cts:consultarTiposDatosAdicionalesRequest> 

<authRequest> 

<token> **string** </token> 

<sign> **string** </sign> 

<cuitRepresentada> **CuitSimpleType** </cuitRepresentada> 

</authRequest> 

</cts:consultarTiposDatosAdicionalesRequest> 

</soapenv:Body> 

</soapenv:Envelope> 

Dónde: 

120 de 144 

###### **<consultarTiposDatosAdicionalesRequest>** es del tipo **ConsultarTiposDatosAdicionalesRequest.** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|



##### **Mensaje de Respuesta** 

###### **Esquema** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0121-04.png)



![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0121-05.png)


<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Header> 

<info xmlns="https://ar.gob.afip.wsct/CTService/"> 

<ambiente> **string** </ambiente> 

<fecha> **date** </fecha> 

</info> </soapenv:Header> <soapenv:Body> 

<cts:consultarTiposDatosAdicionalesResponse> <consultarTiposDatosAdicionalesReturn> <arrayTiposDatosAdicionales> <codigoDescripcionString> 

<codigo> **short** </codigo> 

121 de 144 

<descripcion> **string** </descripcion> </codigoDescripcionString> </arrayTiposDatosAdicionales> 

<arrayErrores> 

<codigoDescripcion> 

<codigo> **short** </codigo> 

<descripcion> **string** </descripcion> 

</codigoDescripcion> 

</arrayErrores> 

<arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> 

<descripcion> **string** </descripcion> 

</codigoDescripcionString> 

</arrayErroresFormato> 

</consultarTiposDatosAdicionalesReturn> 

</cts:consultarTiposDatosAdicionalesResponse> 

</soapenv:Body> 

</soapenv:Envelope> 

Dónde: 

###### **<consultarTiposDatosAdicionalesReturn>** es del tipo **ConsultarTiposDatosAdicionalesReturnType** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayTiposDatosAdicional<br>es|Listado de Datos<br>Adicionales|N|ArrayCodigosDescrip<br>cionesType|--|



122 de 144 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayErrores|Si la información<br>enviada no supera las<br>validaciones de<br>negocio, en este array<br>se detallan los errores<br>detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



##### **Ejemplo para consultar datos adicionales.** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> 

<soapenv:Body> <cts:consultarTiposDatosAdicionalesRequest> <authRequest> <token> `Un string` </token> <sign> `Un string` </sign> <cuitRepresentada> `un cuit` </cuitRepresentada> </authRequest> </cts:consultarTiposDatosAdicionalesRequest> </soapenv:Body> </soapenv:Envelope> 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <soapenv:Header> <info xmlns="https://ar.gob.afip.wsct/CTService/"> <ambiente> **string** </ambiente> <fecha> **date** </fecha> </info> </soapenv:Header> 

123 de 144 

<S:Body> <ns2:consultarTiposDatosAdicionalesResponse xmlns:ns2="http://ar.gob.afip.wsct/CTService/"> <consultarTiposDatosAdicionalesReturn> <arrayTiposDatosAdicionales> <codigoDescripcionString> <codigo>1</codigo> <descripcion> CAMPO PARA RG ….</descripcion> </codigoDescripcionString> </arrayTiposDatosAdicionales> </consultarTiposDatosAdicionalesReturn> </ns2:consultarTiposDatosAdicionalesResponse> </S:Body> </S:Envelope> 

124 de 144 

#### **Dummy** 

Permite verificar el funcionamiento del presente WS. 

##### **Mensaje de Solicitud** 

###### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"> <soapenv:Header/> <soapenv:Body/> </soapenv:Envelope> 

##### **Mensaje de Respuesta** 

Retorna el resultado de la verificación de los elementos principales de infraestructura del  servicio. 

###### **Esquema** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> 

<S:Header> <info xmlns="https://ar.gob.afip.wsct/CTService/"> <ambiente> **string** </ambiente> <fecha> **date** </fecha> </info> </S:Header> <S:Body> <ns2:dummyResponse xmlns:ns2="http://ar.gob.afip.wsct/WSCTService/"> <dummyReturn> <appserver>string</appserver> <authserver>string</authserver> 

125 de 144 

<dbserver>string</dbserver> 

</dummyReturn> 

</ns2:dummyResponse> 

</S:Body> 

</S:Envelope> 

Dónde: 

**<dummyResponse>** detalla el resultado de la validación, contiene los siguientes campos: 

###### **<dummyReturn>** 

|**Campo/Grupo**|**Detalle**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|appserver|Servidor de aplicaciones|S|string|
|authserver|Servidor de autenticación|S|string|
|Dbserver|Servidor de base de datos|S|string|



##### **Ejemplo** 

Request: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"> <soapenv:Header/> <soapenv:Body/> 

</soapenv:Envelope> 

126 de 144 

Response: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:cts="http://ar.gob.afip.wsct/CTService/"> <soapenv:Header/> <info xmlns="https://ar.gob.afip.wsct/CTService/"> <ambiente> **Testing - vii** </ambiente> <fecha> **2017-06-22T17:49:06.970-03:00** </fecha> </info> </soapenv:Header> <soapenv:Body> <cts:dummyResponse> <dummyReturn> <appserver> **OK** </appserver> <authserver> **OK** </authserver> <dbserver> **OK** </dbserver> </dummyReturn> </cts:dummyResponse> </soapenv:Body> </soapenv:Envelope> 

127 de 144 

## **Definición de tipos de datos** 

### **_Simple Types_** 

|**Type**|**Tipo de**<br>**dato**<br>**primitivo**|**Restricción**|
|---|---|---|
|CodigoTipoAutorizacionSimpleType|string|Conjunto de valores permitidos:<br>{ 'A', 'E' }|
|CuitSimpleType|long|Valor numérico con un total de 11<br>dígitos.|
|NumeroComprobanteSimpleType|long|Valores comprendidos en el intervalo<br>desde 1 hasta 99999999|
|ImporteSimpleType|decimal|Total de dígitos 15 (13 enteros y 2<br>decimales). Valores comprendidos en<br>el intervalo desde<br>-9999999999999.99 hasta<br>9999999999999.99|
|ImporteNoNegativoSimpleType|Decimal|Total de dígitos 15 (13 enteros y 2<br>decimales). Valores comprendidos en<br>el intervalo desde 0 hasta<br>9999999999999.99|
|NumeroCuentaSimpleType|decimal|Valor numérico de 20 dígitos|
|NumeroPuntoVentaSimpleType|short|Valores comprendidos en el intervalo<br>desde 1 a 9999|
|NumeroTarjetaSeisPrimerosSimpleType|long|Valor numérico de 6 dígitos.|
|ResultadoSimpleType|string|Conjunto de valores permitidos:<br>{ 'A', 'O', 'R' }|
|SiNoSimpleType|string|Conjunto de valores permitidos:<br>{ 'S', 'N'}|
|SwiftCodeSimpleType|string|Alfanumérico de 8 a 11 caracteres.|
|TipoCuentaSimpleType|short|Valores comprendidos entre 0 y 99|
|TipoTarjetaSimpleType|short|Valores comprendidos entre 0 y 99|
|Texto50SimpleType|String|Alfanumérico hasta 50 caracteres.|
|Texto4000SimpleType|String|Alfanumérico hasta 4000 caracteres.|



128 de 144 

### **_Complex Types (genéricos)_** 

**AuthRequestType** contiene la información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT de la Entidad<br>Representada|S|CuitSimpleType|11|



**ArrayCodigosDescripcionesType** es un Array de <codigoDescripcion> del tipo CodigoDescripcionType 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0129-04.png)


###### **CodigoDescripcionType** 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|codigo|Código|S|short|5|
|descripción|Descripción|S|string|2000|



###### **ArrayCodigosDescripcionesStringType** es un Array de 

<codigoDescripcionString> que es del tipo CodigoDescripcionStringType 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0129-09.png)


###### **CodigoDescripcionStringType** 

129 de 144 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|codigo|Código|S|string|100|
|descripción|Descripción|S|string|2000|



ComprobanteType contiene los datos de un comprobante. 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0130-02.png)


###### **ComprobanteType** 

|**Campo / Grupo**|**Descripción**|**Obli**<br>**g**|**Tipo**|**Long**|
|---|---|---|---|---|
|codigoTipoComprobante|Tipo de comprobante. Para<br>consultar los posibles valores<br>ver método:<br>consultarTiposComprobantes|S|short|4|
|numeroPuntoVenta|Número del punto de venta por<br>el cual se emite el<br>comprobante|S|NumeroPunto<br>VentaSimpleT<br>ype|4|
|numeroComprobante|Número del comprobante|S|NumeroComp<br>robanteSimpl<br>eType|8|
|fechaEmision|Fecha de emisión del|N|date|--|



130 de 144 

|**Campo / Grupo**|**Descripción**|**Obli**<br>**g**|**Tipo**|**Long**|
|---|---|---|---|---|
||comprobante||||
|codigoTipoAutorizacion|Indica el tipo del código de<br>autorización. Ej.<br>E: CAE (Código de Autorización<br>Electrónico) A: CAEA (Código<br>de Autorización Electrónico<br>Anticipado)<br>Aclaración: CAEA no autorizado<br>en esta versión.|N|CodigoTipoAu<br>torizacionSim<br>pleType|1|
|codigoAutorizacion|Código de autorización|N|long|14|
|fechaVencimiento|Fecha de vencimiento del<br>código de autorización|N|date|--|
|codigoTipoDocumento|Código de documento del<br>receptor del comprobante. Los<br>posibles valores pueden ser<br>consultados en el método<br>_consultarTiposDocumento_|S|short|2|
|numeroDocumento|Número de documento del<br>receptor del comprobante.|S|long|11|
|importeGravado|Importe neto total de<br>conceptos gravados|N|ImporteSimple<br>Type|15.2|
|importeNoGravado|Importe total de conceptos no<br>gravados.|N|ImporteSimple<br>Type|15.2|
|importeExento|Importe total de conceptos<br>exentos|N|ImporteSimple<br>Type|15.2|
|importeOtrosTributos|Importe total de Otros Tributos|N|ImporteSimple<br>Type|15.2|
|importeTotal|Importe total del comprobante|S|ImporteSimple<br>Type|15.2|
|codigoMoneda|Código de la moneda en que se<br>emite el comprobante.|S|string|3|
|cotizacionMoneda|Tipo de cambio<br>Total de dígitos 10 (4 enteros y<br>6 decimales)<br>Mayor a cero.<br>Máximo permitido:<br>9999.999999|S|decimal|10.6|
|cancelaEnMismaMoneda<br>Extranjera|Indicador que denota que el<br>pago de la factura (no<br>habilitado para Notas de|N|string|1<br>(máx)|



131 de 144 

|**Campo / Grupo**|**Descripción**|**Obli**<br>**g**|**Tipo**|**Long**|
|---|---|---|---|---|
||Crédito y Débito) se realizara<br>en la misma moneda<br>extranjera que esta misma.<br>Puede ser S, N o Vacío. Para<br>mas detalle sobre este campo<br>consultar elAnexo Monedas<br>BNA||||
|observaciones|Observaciones comerciales<br>(Importante: NO es necesario<br>completar con espacios)|N|string|2000<br>(máx)|
|arrayComprobantesAsoci<br>ados|Array.  Detalle de los<br>comprobantes asociados al<br>comprobante que se solicita<br>autorizar.|N|ArrayCompro<br>bantesAsocia<br>dosType|--|
|arrayOtrosTributos|Array. Detalle de los tributos<br>alistados en el comprobante.|N|ArrayOtrosTri<br>butosType|--|
|arrayItems|Array. Detalle de los ítems que<br>componen el comprobante.|S|ArrayItemsTy<br>pe|--|
|arraySubtotalesIVA|Array. Detalle de las Alícuotas<br>de IVA e importes de IVA<br>liquidados en  el comprobante|N|ArraySubtotal<br>esIVAType|--|
|arrayDatosAdicionales|Array. Detalle de los datos<br>adicionales incluidos en el<br>comprobante con sus<br>respectivos valores|N|ArrayTiposDa<br>tosAdicionale<br>sType|--|
|arrayFormasPago|Array. Detalle de las formas de<br>pago incluidas en el<br>comprobante|N|ArrayFormas<br>PagoType|--|



**ArrayComprobantesAsociadosType** contiene los datos de los comprobantes asociados que se van a asociar al comprobante a autorizar. 

**<arrayComprobantesAsociados>** Es del tipo **ArrayComprobantesAsociadosType** que es un array de **<comprobanteAsociado>** del tipo **ComprobanteAsociadoType.** 

132 de 144 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0133-00.png)


Está compuesto por los sig. campos: 

###### **<comprobanteAsociado>** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|codigoTipoCompr<br>obante|Codigo que identifica los<br>posibles comprobantes a<br>asociar. Consultar el<br>método<br>consultarTiposComprobant<br>es|S|short|3|
|numeroPuntoVen<br>ta|Punto de venta del<br>comprobante asociado|S|NumeroPuntoVentaSi<br>mpleType|4|
|numeroComproba<br>nte|Número de comprobante<br>del comprobante asociado|S|NumeroComprobante<br>SimpleType|8|



###### **ArrayOtrosTributosType** contiene otros tributos 

###### **<arrayOtrosTributos>** Es del tipo **ArrayOtrosTributosType** que es un array de **<otroTributo>** del tipo **OtroTributoType.** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0133-06.png)


133 de 144 

Está compuesto por los sig. campos: 

###### **<otroTributo>** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|codigo|Codigo de otro tributo. Ver<br>método<br>consultarTiposTributos|S|Short|2|
|descripcion|Descripcion adicional del<br>tributo|N|Texto50SimpleType|50|
|baseImponible|Base imponible por el cual<br>se calcula el tributo|N|ImporteSimpleType|--|
|importe|Importe total del tributo|S|ImporteSimpleType|--|



**ArrayItemsType** contiene los ítems del comprobante 

**<arrayItems>** Es del tipo **ArrayItemsType** que es un array de **<item>** del tipo **ItemType.** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0134-05.png)


134 de 144 

###### Está compuesto por los sig. campos: 

###### **<item>** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|tipo|Campo que identifica el<br>tipo de ítem. Ver método<br>consultarTiposItem para<br>tomar los ítems<br>habilitados.|S|short|3|
|codigoTurismo|Ver método<br>consultarCodigosItemTuris<br>mo para consultar los<br>códigos habilitados.|S|short|3|
|codigo|Código interno asignado<br>por el emisor.<br>(Importante: NO es<br>necesario completar con<br>espacios)|N|Texto50SimpleType|50|
|descripción|Descripción del ítem|S|Texto4000SimpleTyp<br>e|4000|
|codigoAlicuotaIVA|Codigo que identifica el<br>tipo de IVA. Ver método<br>consultarTiposIVA|S|Short|2|
|importeIVA|Importe de IVA|S|ImporteSimpleType|--|
|importeItem|Importe total del Item|S|ImporteSimpleType|--|



135 de 144 

**ArraySubtotalesIVAType** contiene los subtotales de IVA 

**<arraySubtotalesIVA>** Es del tipo **ArraySubtotalesIVAType** que es un array de **<subtotalIVA>** del tipo **SubtotalesIVAType.** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0136-02.png)


De corresponder se detallan los subtotales de IVA. Está compuesto por los sig. campos: 

###### **<subtotalIVA>** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|codigo|Codigo que identifica el<br>tipo de IVA. Ver método<br>consultarTiposIVA|S|short|3|
|importe|Campo multipropósito|S|ImporteSi<br>mpleType|--|



**ArrayTiposDatosAdicionalesType** contiene los datos adicionales según RG. 

###### **<arrayDatosAdicionales>** Es del tipo **ArrayTiposDatosAdicionalesType** que es un array de **<tipoDatoAdicional>** del tipo **TipoDatoAdicionalType.** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0136-08.png)


De corresponder se detallan los datos adicionales no soportados por la estructura original del servicio. Está compuesto por los sig. campos: 

136 de 144 

###### **<tipoDatoAdicional>** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|t|Codigo que representa el tipo de<br>dato adicional según RG. Ver<br>método<br>consultarTiposDatosAdicionales|S|short|3|
|c1|Campo multipropósito|N|String|50 (máx)|
|c2|Campo multipropósito|N|String|50 (máx)|
|c3|Campo multipropósito|N|String|50 (máx)|
|c4|Campo multipropósito|N|String|50 (máx)|
|c5|Campo multipropósito|N|String|50 (máx)|
|c6|Campo multipropósito|N|String|50 (máx)|



**ArrayFormasPagoType** contiene las distintas formas de pago. 

**<mark><arrayFormasPago></mark>** <mark>Es del tipo</mark> **<mark>ArrayFormasPagoType</mark>** <mark>, que es un array de</mark> **<formaPago>** del tipo **FormaPagoType.** 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0137-04.png)


137 de 144 

###### Está compuesto por los siguientes campos: 

###### **<formaPago>** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|**Long**|
|---|---|---|---|---|
|codigo|Codigo correspondiente|N|short|3|
|tipoTarjeta|Tipo de Tarjeta. Ver método<br>consultarTiposTarjeta.|N|TipoTarjetaSi<br>mpleType|2|
|numeroTarjeta|Número de tarjeta. Solo los<br>primeros 6 digitos.|N|NumeroTarjet<br>aSeisPrimero<br>sSimpleType|6|
|swiftCode|Swift Code.|N|SwiftCodeSim<br>pleType|11|
|tipoCuenta|Tipo de cuenta. Ver método<br>consultarTiposCuenta|N|TipoCuentaSi<br>mpleType|2|
|numeroCuenta|Corresponde al número de<br>cuenta|N|NumeroCuent<br>aSimpleType|20|



138 de 144 

## **Anexo** 

### **_Cotización Monedas del Banco de la Nación Argentina_** 

De acuerdo con el manejo de la cotización en los casos en que se indique que el pago de la factura se realizará en la misma moneda extranjera en la que está expresada, conforme a lo dispuesto por la Resolución General N° 5616/2024, se pone a disposición una tabla de monedas con las cotizaciones del Banco de la Nación Argentina. Para estas monedas, al indicar el campo 

"cancelaEnMismaMonedaExtranjera" al momento de informar o autorizar la factura (CAE o CAEA), se podrá obtener automáticamente la cotización correspondiente sin necesidad de especificarla a través del campo "cotizacionMoneda". Si se incluye este último campo, se ha especificado también 

"cancelaEnMismaMonedaExtranjera", si se trata de alguna de las monedas incluidas en la tabla y existe una cotización de dicha moneda en las bases de ARCA, la cotización informada deberá coincidir exactamente con la registrada en el campo "cotizacionMoneda". Monedas del Banco de la Nación Argentina para las que se puede obtener una cotización automática: 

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

139 de 144 

- Si la fecha de emisión de la factura es menor a la fecha actual, se toma como base la fecha de emisión del comprobante y se obtiene el día hábil anterior a la misma. 

En cualquier caso para acceder a esta funcionalidad de calculo automático de cotización se debe enviar el campo "cancelaEnMismaMonedaExtranjera", la moneda especificada debe pertenecer a la tabla y adicionalmente debe haber cotización para la fecha calculada mas arriba. 

140 de 144 

### **_Histórico de Modificaciones_** 

|Versión|Fecha|Descripción|
|---|---|---|
|V1.0|10/05/2017|Versión inicial del documento|
|V1.1|23/06/2017|Se dan de alta los sig. códigos 312,315,<br>730,731,732, 805, 806, 1200<br>Se modifica el código de validación 300 sobre el<br>método de "consultarCotizacion" por el código 210.<br>Se agrega estructura general opcional en los<br>mensajes de respuesta.Ver punto 1.3|
|V1.2|29/12/2022|Se modifica la validación correspondiente<br>al código 306 (cotización de moneda).<br>No podrá ser superior en un 200% ni inferior en un<br>20% del que<br>suministra ARCA como orientativo de<br>acuerdo a la cotización oficial|
|V1.3|29/11/23|Se modifica la validación correspondiente<br>al código 306 (cotización de moneda).<br>No podrá ser superior en un 400% ni inferior en un<br>20% del que<br>suministra ARCA como orientativo de<br>acuerdo a la cotización oficial|
|V1.4|20/12/2023|Se modifica la validación correspondiente<br>al código 306 (cotización de moneda).<br>No podrá ser superior en un 400% ni inferior en un<br>2% del que<br>suministra ARCA como orientativo de<br>acuerdo a la cotización oficial|
|V1.5|25/12/2023|Se agrega código de observación 807 para casos en<br>los cuales se requiere autorizar un comprobante de<br>Tipo Nota de Crédito, y el importe de la misma,<br>supera el monto del o los comprobante/s<br>asociado/s que esta ajustando.|
|V1.6.4|17/01/2025|Versión correspondiente al Pago en Moneda|



141 de 144 

|Extranjera - Resolución General N° 5616/2024|
|---|
|Modificaciones:|
|a) Se modifico el metodo<br>consultarCotizacionMoneda<br>para agregar el<br>campo obligatorio fechaCotizacion indicando<br>la fecha para la cual se quiere obtener la<br>misma|
|b) Se agrega el campo optativo<br>cancelaEnMismaMonedaExtranjera y se<br>vuelve optativo el campo cotizacionMoneda<br>para los métodos autorizarComprobante y<br>consultarComprobante. Ver los errores<br>asociados a cada:|
|1.<br>codigoMoneda, cotizacionMoneda,<br>cancelaEnMismaMonedaExtranjera:|
|<br>Errores: 317, 318, 319, 320, 321,<br>322|



142 de 144 

### **_Aclaraciones y Definiciones_** 

- 1 No se especifica la longitud del atributo token y del atributo sign porque es variable y depende de la respuesta del WSAA 

- 2 Formato para el tipo de dato _date_ es: AAAA-MM-DD, sin uso horario 

- 3 Formato para el tipo de dato _dateTime_ es: 

###### AAAA-MM-DDThh:mm:ss[Z|(+|-)hh:mm] 

_Aclaración: entre corchetes “[]” indica que es opcional._ 

- 4 El separador de decimales es el punto “ **.** ” 

- 5 Cuando un elemento es opcional y no se desea enviar ningún valor para este, no deberá enviarse el tag. 

- 6 Para las columnas con título Oblig. u Obligatorio, el valor de la celda N significa que el atributo no es obligatorio a nivel estructura y S que el atributo es obligatorio 

- 7 Los campos y métodos deprecados son aquellos que temporariamente siguen siendo funcionales, pero serán eliminados en próximas actualizaciones. 

- 8 El método de redondeo a utilizar es Round Half Even. 

- 9 Error Absoluto y Error Relativo 


![](images/documentacion__manuales__Manual_Desarrollador_WSCT_v1.6.4.pdf-0143-12.png)


Error Absoluto _eabs_ : Es la diferencia entre el valor medido (calculado) y el valor real 

Error Relativo _erel_ : Es el cociente entre el valor error absoluto y el valor real. 

En ambos casos se tomará el valor absoluto, es decir el signo resultante de la operación no se considerará. 

143 de 144 

### **_Abreviaturas_** 

- WSCT: Web Service Comprobante T. 

- WS: Web Services. 

- WSDL: Web Services Description Language. 

- WSAA: WebService de Autenticación y Autorización. 

144 de 144 

