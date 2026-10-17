---
source_pdf: documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf
pages: 40
---

> **Fuente original:** [documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf](../../assets/pdf/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0001-00.png)


Manuales para el desarrollador **Facturación Electrónica Emisión de Bonos Fiscales Electrónicos v3.0** R.G. N° 5427/2023 Y R.G. N° 2.861 

**Agencia de Recaudación y Control Aduanero Subdirección General de Sistemas y Telecomunicaciones** ARCA-SDG SIT Revisión correspondiente al 17 de Marzo de 2025 


![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0002-00.png)


## **Historial de modificaciones** 

|**Ver**|**Fecha**|**Edición**|**Descripción**|
|---|---|---|---|
|1.1|21-03-2011|SDG SIT/DIF|Versión inicial del documento|
|2.0|01-09-2018|SDG SIT/DIF|Alta de Comprobantes Asociados, se modifica validación 1014<br>El campo fecha_cbte (yyyymmdd) puede ser hasta 5 días an-<br>teriores o posteriores respecto de la fecha de generación. La<br>misma no podrá exceder el mes de presentación.|
|2.1|01-10-2018|SDG SIT/DIF|Se amplía el campo punto de venta de numérico de 4 a numé-<br>rico de 5.|
||||Se modifica la estructura general de los mensajes de<br>respuesta incluyendo información adicional al header del<br>response (ver punto 1.4).|
||||Se modifica validación 1032|
||||Se modifica validación 1014. El tipo de cambio no podrá ser<br>inferior al 20% ni superior en un 100% del que suministra<br>ARCA como orientativo de acuerdo a la cotización oficial.|
|2.2 Beta 1|28-12-2018|SDG SIT/DIF|Se agrega funcionalidad para soportar comprobantes de Fac-<br>tura de Crédito (MiPyMEs)<br>Se agregan los sig. tags<br><Cmp><Fecha_vto_pago><br><Cmp><CbtesAsoc><CbteAsoc><Cuit><br><Cmp><CbtesAsoc><CbteAsoc><Cuit><Fecha_cbte><br>Se modifican los siguientes códigos para modalidad de autori-<br>zación CAE: 1035<br>Se dan de alta los siguientes códigos para modalidad de auto-<br>rización CAE: 4880, 4881, 4882, 4886, 4887, 4888, 4889,<br>4890, 4891, 4892, 4893, 4894, 4895, 4896, 4897, 4898, 4900,<br>4901, 4902, 4903, 4905, 4906, 4907, 4908, 4909, 4910, 4911,<br>4912, 4913, 4914, 4915, 4916, 4917|
|2.2 Beta 2|16-01-2019|SDG SIT/DIF|<br>Se modifican los códigos 4883,4884<br>Se dan de baja los códigos 4899, 4903, 4904<br>Se dan de alta los códigos del 4918 al 4930|
|2.2|11-03-2019|SDG SIT/DIF|Se modifican los códigos 4881|
||||Se agregan los códigos 4916, 4931, 4932, 4933, 4934|
|2.3|01-05-2019|SDG SIT/DIF|<br>Se agregan los siguientes códigos de validación: 4945. 4946,<br>4947, 4948, 4949, 4950, 4951<br>Se modifican los siguientes códigos:`4891, 4903`|
|2.4|01-11-2019|SDG SIT/DIF|Se agrega a modo observación el código 21 en la estructura<br>BFEResultAuth del método Autorizador (BFEAuthorize)|
|2.5|10-08-2020|SDG SIT/DIF|<br>Adecuación para que el campo opcional 23 – Referencia Co-<br>mercial, deje de ser exclusivo para Facturas de Crédito.|
||||Se modifica validación del código  4916, 4931|




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0003-00.png)


|2.6|29-01-2021|SDG SIT/DIF|Se adaptan los métodos públicos con el fin de incorporar me-<br>diante códigos Opcionales y solo para las facturas de crédito<br>el identificar que representa si se transfiere al sistema de cir-<br>culación abierta o al agente de depósito colectivo.<br>Se modifican los códigos 4910, 4916<br>Se dan de alta los códigos 4952, 4953 y 4954|
|---|---|---|---|
|2.7|01-06-2021|SDG SIT/DIF|ADECUACIONES LEY 27.618 “REGIMEN DE SOSTENI-<br>MIENTO E INCLUSIÓN FISCAL PARA PEQUEÑOS COTRI-<br>BUYENTES”|
||||Se agrega a modo de observación el código 22 en la estructu-<br>ra BFEResultAuth del método Autorizador (BFEAuthorize)|
|2.8|13-09-2021|SDG SIT/DIF|Se modifica observación del código 22 en la estructura BFE-<br>ResultAuth del método Autorizador (BFEAuthorize)|
|2.9|17-02-2022|SDG SIT/DIF|Se agrega validación 4955 para dar soporte a las facturas de<br>crédito|
|2.10|01-04-2022|SDG SIT/DIF|Se agrega validación 4956 para evitar asociar comprobantes<br>que fueron autorizados con puntos de venta que pertenecen a<br>distintos regímenes de facturación.|
|2.11|01-01-2023|SDG SIT/DIF|Se modifica validación 1014. El tipo de cambio no podrá ser<br>inferior al 20% ni superior en un 200% del que suministra<br>ARCA como orientativo de acuerdo a la cotización oficial.|
|2.12|01-01-2024|SDG SIT/DIF|ADECUACIONES de Monitoreo<br>Se agrega a modo de observación los códigos 23, 24 y 25 en<br>la estructura BFEResultAuth del método Autorizador (BFEAu-<br>thorize)|




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0004-00.png)


|3.0<br>17-03-2025|SDG SIT/DIF|Modificación de los siguientes métodos:<br>BFEAuthorize<br>BFEGetCMP<br>Agregando los siguientes campos:<br><_CondicionIVAReceptorId_><br>_<CanMisMonExt>_<br>en las siguientes estructuras:<br><BFEAuthorize> / <Cmp><br><BFEGetCMPResponse> / <BFEResultGet><br>Si se indica que el pago del comprobante se realiza en la<br>misma moneda extranjera que la factura, la cotización de la<br>moneda provista debe coincidir exactamente con la registrada<br>en las bases de ARCA para el día hábil anterior a la fecha de<br>emisión del comprobante, si esta es anterior a la fecha actual,<br>o bien con la registrada para el día hábil anterior a la fecha<br>actual, si la fecha de emisión es posterior a esta. En caso<br>contrario, se puede omitir el campo de Cotización de Moneda.<br>Se agregan los siguientes métodos nuevos:<br>**- BFEGetPARAM_CondicionIvaReceptor**para recuperar los<br>valores de referencia de los códigos correspondientes a la<br>condición de IVA del receptor.<br>-**BFEGetCotizacion**para recuperar la cotización de una<br>moneda determinada a un fecha.<br>Ademas se agregan  los siguientes códigos de rechazo 4957,<br>4958, 4959, 4960, 4961 y 4962, 4963 y de observación el<br>codigo 26 en la estructura BFEResultAuth del método<br>Autorizador (BFEAuthorize).<br>También se agregan los códigos 4963 en validaciones del<br>métodos<br>BFEGetPARAM_CondicionIvaReceptor<br>y los<br>códigos 4964, 4965 y 4966 en validaciones del método<br>BFEGetCotizacion respectivametne.<br>A partir del 6 de abril de 2025 podrá enviarse de forma<br>opcional el campo Condición Frente al IVA del receptor, hasta<br>tanto entre en vigencia su obligatoriedad reglamentada por la<br>Resolución General N°5616, en cuyo momento pasará a<br>rechazar la emisión de comprobantes sin este dato.|
|---|---|---|




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0005-00.png)


## **Contenido** 

|**1**<br>**IN**<br>1.1<br>|**TRODUCCIÓN..............................................................................................................................7**<br>OBJETIVO........................................................................................................................................7|
|---|---|
|1.2<br>|ALCANCE........................................................................................................................................7|
|1.3<br>|AUTENTICACIÓN...............................................................................................................................7|
|1.4<br>|ESTRUCTURA GENERAL DEL MENSAJE DERESPUESTA(RESPONSE)....................................................7|
|1.5<br><br><br>|TRATAMIENTO DE ERRORES EN ELWS..............................................................................................8<br>|
|1.6<br><br>17<br>|TRATAMIENTO DE EVENTOS EN ELWS..............................................................................................9<br>ÓURL9|
|.<br><br>1.8<br>|IRECCIN..............................................................................................................................<br>CANALES DEATENCIÓN..................................................................................................................10|
|1.9<br>|SITIOS DECONSULTA.....................................................................................................................10|
|**2**<br>**W**|**S DE NEGOCIO..........................................................................................................................10**|
|2.1<br>|AUTORIZADOR(BFEAUTHORIZE)....................................................................................................10|
|2.1.1|<br>DIRECCIÓNURL.........................................................................................................................10|
|2.1.2|MENSAJE DE SOLICITUD..............................................................................................................11|
|2.1.3|MENSAJE DE RESPUESTA............................................................................................................14|
|2.1.4|VALIDACIONES DE ESTRUCTURA Y ERRORES................................................................................16|
|2.1.5|VALIDACIONES DE CABECERA Y ERRORES....................................................................................16|
|2.1.6<br>|VALIDACIONES DE NEGOCIO Y ERRORES......................................................................................16<br>|
|2.1.7|OTROS ERRORES........................................................................................................................17|
|VALID|ACIONESNOEXCLUYENTES:..........................................................................................................22|
|2.2<br>|RECUPERADOR DE COMPROBANTE(BFEGETCMP).........................................................................22|
|2.2.1|DIRECCIÓNURL.........................................................................................................................22|
|2.2.2|MENSAJE DE SOLICITUD..............................................................................................................22|
|2.2.3|MENSAJE DE RESPUESTA............................................................................................................23|
|2.2.4|ERRORES...................................................................................................................................25|
|2.3<br>|RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DEMONEDA(BFEGETPARAM_MON)....25|
|2.3.1|DIRECCIÓNURL.........................................................................................................................25|
|2.3.2|MENSAJE DE SOLICITUD..............................................................................................................25|
|2.3.3|MENSAJE DE RESPUESTA............................................................................................................26|
|234|VALIDACIONESACCIONESYERRORES26|
|..<br>2.4<br>|,  .........................................................................................<br>RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DE PRODUCTOS(BFEGETPARAM_NCM)|
||<br>27|
|2.4.1|DIRECCIÓNURL.........................................................................................................................27|
|2.4.2|MENSAJE DE SOLICITUD..............................................................................................................27|
|243|MENSAJEDERESPUESTA27|
|..<br>2.4.4|............................................................................................................<br>VALIDACIONES,ACCIONES Y ERRORES.........................................................................................28|
|2.5<br><br>|RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DETIPOS DE COMPROBANTE<br>|
|(BFE|ETPARAMTIPOCBTE)..............................................................................................................28|
|2.5.1|__<br>DIRECCIÓNURL.........................................................................................................................28|
|2.5.2|MENSAJE DE SOLICITUD..............................................................................................................28|
|2.5.3|MENSAJE DE RESPUESTA............................................................................................................29|
|2.5.4<br><br>|VALIDACIONES,ACCIONES Y ERRORES.........................................................................................30<br>|
|2.6<br>|RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS ALÍCUOTAS DEIVA|
|(BFE|GETPARAM_TIPO_IVA)..................................................................................................................30|
|2.6.1|DIRECCIÓNURL.........................................................................................................................30|
|2.6.2|MENSAJE DE SOLICITUD..............................................................................................................30|
|2.6.3<br>|MENSAJE DE RESPUESTA............................................................................................................30<br>|
|2.6.4|VALIDACIONES,ACCIONES Y ERRORES.........................................................................................31|
|2.7<br>|RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DE ZONA(BFEGETPARAM_ZONAS).......32|
|2.7.1|DIRECCIÓNURL.........................................................................................................................32|
|2.7.2|MENSAJE DE SOLICITUD..............................................................................................................32|
|273|MENSAJEDERESPUESTA32|
|..<br>2.7.4|............................................................................................................<br>VALIDACIONES,ACCIONES Y ERRORES.........................................................................................33|
|2.8<br><br>|RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DE OPCIONALES<br>|
|(BFE<br>|ETPARAM_TIPO_OPC)...............................................................................................................34<br>|
|2.8.1<br>282|DIRECCIÓNURL.........................................................................................................................34<br>MENSAJEDESOLICITUD34|
|..<br>2.8.3|..............................................................................................................<br>MENSAJE DE RESPUESTA............................................................................................................34|
|284|VALIDACIONESACCIONESYERRORES35|
|..<br>2.9<br><br>|,  .........................................................................................<br>RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DECONDICIÓN DEIVADEL RECEPTOR<br>|
|(BFE<br>2.9.1|ETPARAM_CONDICIONIVARECEPTOR).........................................................................................35<br>DIRECCIÓNURL.........................................................................................................................35|




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0006-00.png)


|2.9.2|MENSAJE DE SOLICITUD..............................................................................................................35|
|---|---|
|2.9.3|MENSAJE DE RESPUESTA............................................................................................................36|
|2.9.4|VALIDACIONES,ACCIONES Y ERRORES.........................................................................................37|
|2.10|RECUPERADOR DE COTIZACIONES REGISTRADAS EN EL ORGANISMO(BFEGETCOTIZACION)............37|
|2.10.1|DIRECCIÓNURL.......................................................................................................................37|
|2.10.2|MENSAJE DE SOLICITUD............................................................................................................37|
|2.10.3|MENSAJE DE RESPUESTA..........................................................................................................38|
|2.10.4|VALIDACIONES,ACCIONES Y ERRORES.......................................................................................39|
|**3**<br>**AN**|**EXOS........................................................................................................................................39**|
|3.1  C|ONDICIÓN FRENTE ALIVADEL RECEPTOR.......................................................................................39|




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0007-00.png)


# **1 Introducción** 

### **1.1 Objetivo** 

Este documento está dirigido a quienes tengan que desarrollar el cliente consumidor de los WebServices correspondientes al servicio de Facturación Electrónica - Bonos Fiscales electrónicos (WSBFEv1). 

### **1.2 Alcance** 

Este documento brinda las especificaciones técnicas para desarrollar el cliente de WebServices para usar el WSBFEv1. Debe complementarse con los documentos relativos a: Servicio de Autenticación y Autorización y Establecimiento del canal de comunicación. 

### **1.3 Autenticación** 

Para utilizar cualquiera de los métodos disponibles en el presente WS es necesario un Ticket de Acceso provisto por el WS de Autenticación y Autorización (WSAA). 

Recordar que para consumir el WS de Autenticación y Autorización WSAA es necesario obtener previamente un certificado digital desde clave fiscal y asociarlo al ws de negocio **"Bonos Fiscales Electrónicos - BFE"** . 

Al momento de solicitar un Ticket de Acceso por medio del WS de Autenticación y Autorización WSAA tener en cuenta que debe enviar el tag service con el valor "wsbfe" y que la duración del mismo es de 12 hs. 

Para más información deberá redirigirse a los manuales www.afip.gob.ar/ws. 

### **1.4 Estructura general del mensaje de Respuesta (response)** 

Los mensajes de respuesta que se transmiten tienen implementado el subelemento FEHeaderInfo contenido en el elemento opcional Header, que se contempla en la estructura SOAP. En este webservice se utiliza para brindar información contextual relacionada con el proceso del mensaje. El procesamiento de dicha información no es obligatoria en los respectivos clientes, pero contribuye con información contextual de procesamiento que es de utilidad ante posibles eventualidades. 

Ejemplo de mensaje de respuesta en el ambiente de Testing 

<u>xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"</u> 

<soap:Envelope 


![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0008-00.png)


xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"> 

**<soap:Header> <FEHeaderInfo xmlns="http://ar.gov.afip.dif.bfev1/"> <ambiente>Desarrollo - Clo</ambiente> <fecha>2018-09-27T13:02:06.2033495-03:00</fecha> <id>1.0.3.0</id> </FEHeaderInfo> </soap:Header>** <soap:Body> </soap:Body> </soap:Envelope> 

Ejemplo de mensaje de respuesta en el ambiente de Producción 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"> 

**<soap:Header> <FEHeaderInfo xmlns="http://ar.gov.afip.dif.bfev1/"> <ambiente>Produccion - Pto</ambiente> <fecha>2018-09-27T13:02:06.2033495-03:00</fecha> <id>1.0.3.0</id> </FEHeaderInfo> </soap:Header>** <soap:Body> </soap:Body> </soap:Envelope> 

### **1.5 Tratamiento de errores en el WS** 

El tratamiento de errores en todos los servicios se realizará de la siguiente manera: 

|<s:element minOccurs=”0” maxOccurs=”1”<br>name=”BFEErr” type=”tns:ClsBFEErr” />|
|---|
|…<br><s:sequence><br><s:element minOccurs=”1” maxOccurs=”1”<br>name=”errcode” type=”s:int” /><br><s:element minOccurs=”0” maxOccurs=”1”<br>name=”errmsg” type=”s:string” /><br> </s:sequence>|



Dónde: 


![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0009-00.png)


|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|`BFEErr`|Información correspondiente al error. Contiene los datos de<br>`errcode`y`errmsg`|S|
|`Errcode`|Código de error|S|
|`Errmsg`|Mensaje de error|S|



Para errores internos de infraestructura, los errores se devuelven en la misma estructura ( `BFEerror` ) . Los códigos de error son: 

|**Código de error**|**Mensaje de error**|
|---|---|
|500|Error interno de aplicación.|
|501|Error interno de base de datos.|
|502|Error interno – Autorizador  - Transacción Activa|



### **1.6 Tratamiento de eventos en el WS** 

Todos los métodos del Web service cuentan con una sección para la comunicación de eventos de ARCA para los clientes, los mismos tienes dos campos   eventcode y eventmsg, en el primero contiene el  Identificador de mensaje y el  segundo, es el mensaje propiamente dicho. Ejemplo  eventid=1 eventmsg=” Por razones de mantenimiento  este ws  estará fuera de línea el 1 de enero del 2020” 

<s:element minOccurs=” **0** ” maxOccurs=” **1** ” name=” **BFEEvents** ” type=” **tns:ClsBFEEvents** ” /> … <s:sequence> <s:element minOccurs=”1” maxOccurs=”1” name=”eventcode” type=”s:int” /> <s:element minOccurs=”0” maxOccurs=”1” name=”eventmsg” type=”s:string” /> </s:sequence> 

Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|`BFEEvents`|Información correspondiente a eventos.|S|
|`Eventcode`|Código de evento (9tem9  e irrepetible)|S|
|`Eventmsg`|Mensaje|S|



### **1.7 Dirección URL** 

Este servicio se llama en Homologación desde: 

https://wswhomo.afip.gov.ar/wsbfev1/service.asmx 

Para visualizar el WSDL en Homologación: 

https://wswhomo.afip.gov.ar/wsbfev1/service.asmx?WSDL 

Este servicio se llama en Producción desde: 


![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0010-00.png)


https://servicios1.afip.gov.ar/wsbfev1/service.asmx 

Para visualizar el WSDL en Producción: 

https://servicios1.afip.gov.ar/wsbfev1/service.asmx?WSDL 

### **1.8 Canales de Atención** 

Consultas sobre el ambiente de **homologación** : 

- Acerca de certificados y accesos, consultar sitio http://www.afip.gob.ar/ws/ 

Consultas sobre el ambiente de **producción** : 

- sri@arca.gov.ar 

Consultas sobre normativa: 

- facturaelectronica@arca.gov.ar 

### **1.9 Sitios de Consulta** 

#### <u>Biblioteca Electrónica</u> 

ABC – Consultas y Respuestas Frecuentes sobre: 

   - <u>Funcionalidades del WS</u> 

   - <u>Normativa, Aplicativos y Sistemas. Opción Facturación y Registración</u> 

- <u>Documentación de Ayuda</u> 

   - <u>http://www.afip.gob.ar/fe/ayuda.asp.</u> 


![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0011-00.png)


# **2 WS de Negocio** 

### **2.1 Autorizador (BFEAuthorize)** 

#### 2.1.1 Dirección URL 

Este servicio se llama desde (entorno de homologación): 

```
http://wswhomo.afip.gov.ar/wsbfev1/service.asmx
```

Service.asmx es el  webservice global cada uno de sus métodos es invocado  con esta url mas el parámetro op con el nombre del método 

#### <u>Ejemplo</u> 

```
http://wswhomo.afip.gov.ar/wsbfev1/service.asmx?op=BFEAuthorize
```

#### 2.1.2 Mensaje de solicitud 

Recibe la información de factura/lote de ingreso. 

```
<?xml version=”1.0” encoding=”utf-8”?>
<soap:Envelope xmlns:xsi=”http://www.w3.org/2001/XMLSchema-in-
stance” xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap=”http://schemas.xmlsoap.org/soap/envelope/”>
  <soap:Body>
    <BFEAuthorize xmlns=”http://ar.gov.afip.dif.bfev1/”>
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
      <Cmp>
        <Id>long</Id>
        <Tipo_doc>short</Tipo_doc>
        <Nro_doc>long</Nro_doc>
        <Zona>short</Zona>
        <Tipo_cbte>short</Tipo_cbte>
        <Punto_vta>int</Punto_vta>
        <Cbte_nro>long</Cbte_nro>
        <Imp_total>double</Imp_total>
        <Imp_tot_conc>double</Imp_tot_conc>
        <Imp_neto>11tem11o</Imp_neto>
        <Impto_liq>double</Impto_liq>
        <Impto_liq_rni>double</Impto_liq_rni>
        <Imp_op_ex>double</Imp_op_ex>
        <Imp_perc>double</Imp_perc>
        <Imp_iibb>double</Imp_iibb>
        <Imp_perc_mun>double</Imp_perc_mun>
        <Imp_internos>double</Imp_internos>
        <Imp_moneda_Id>string</Imp_moneda_Id>
        <Imp_moneda_ctz>double</Imp_moneda_ctz>
```


![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0012-00.png)


```
        <Fecha_cbte>string</Fecha_cbte>
        <Fecha_vto_pago>string</Fecha_vto_pago>
<CondicionIVAReceptorId>int</CondicionIVAReceptorId>
        <CanMisMonExt>string</CanMisMonExt>
<Opcionales>
          <Opcional>
            <Id>string</Id>
            <Valor>string</Valor>
          </Opcional>
          <Opcional>
            <Id>string</Id>
            <Valor>string</Valor>
          </Opcional>
        </Opcionales>
        <Items>
          <Item>
            <Pro_codigo_ncm>string</Pro_codigo_ncm>
            <Pro_codigo_sec>string</Pro_codigo_sec>
            <Pro_ds>string</Pro_ds>
            <Pro_qty>double</Pro_qty>
            <Pro_umed>int</Pro_umed>
            <Pro_precio_uni>double</Pro_precio_uni>
            <Imp_bonif>double</Imp_bonif>
            <Imp_total>double</Imp_total>
            <Iva_id>short</Iva_id>
          </Item>
          <Item>
            <Pro_codigo_ncm>string</Pro_codigo_ncm>
            <Pro_codigo_sec>string</Pro_codigo_sec>
            <Pro_ds>string</Pro_ds>
            <Pro_qty>double</Pro_qty>
            <Pro_umed>int</Pro_umed>
            <Pro_precio_uni>double</Pro_precio_uni>
            <Imp_bonif>double</Imp_bonif>
            <Imp_total>double</Imp_total>
            <Iva_id>short</Iva_id>
          </Item>
        </Items>
 <CbtesAsoc>
<CbteAsoc>
<Tipo_cbte>short</Tipo_cbte>
<Punto_vta>int</Punto_vta>
<Cbte_nro>long</Cbte_nro>
<Cuit>string</Cuit>
<Fecha_cbte>string</Fecha_cbte>
  </CbteAsoc>
<CbteAsoc>
</CbtesAsoc>
      </Cmp>
    </BFEAuthorize>
  </soap:Body>
</soap:Envelope>
```

#### Dónde: 

||**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|`Auth`||Información de la autenticación. Contiene los datos de Token,|S|
|||Sign , Cuit  e Id||




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0013-00.png)


|`Token`|Tokendevuelto porel  WSAA|S|
|---|---|---|
|`Sign `|Signdevuelto porel  WSAA|S|
|`Cuit`|Cuit contribuyente (representado oEmisora)|S|



|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|`Cmp`|Información de la factura de ingreso. Contiene los datos de la<br>cabecera del  comprobante y sus ítems|S|
|`Items`|Información de los ítems que componen el  documento  a au-<br>torizar|S|
|`CbtesAsoc`|Información de los comprobantes asociados al comprobante<br>que se está por autorizar|N|



**Cmp** : La cabecera del comprobante está compuesta por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|`Id`|Long|Identificadordel  requerimiento||
|`Tipo_doc`|Int|Código de documento delcomprador|S|
|`Nro_doc`|Long|Nro.  Deidentificacióndelcomprador|S|
|`Zona`|Short|Código dezona|S|
|`tipo_cbte`|Int|Tipo de comprobante<br>(BFEGetPARAM_Tipo_Cbte)|S|
|`Punto_vta`|Int|Punto deventa|S|
|`Cbt_nro`|Long|Nro. De comprobante|S|
|`imp_total`|Double|Importe totaldela operación|S|
|`imp_tot_conc`|Double|Importe total de conceptos que no integran el<br>precio neto gravado|S|
|`imp_neto`|Double|Importeneto gravado|S|
|`impto_liq`|Double|Importeliquidado|S|
|`impto_liq_rni`|Double|Impuesto liquidado a RNI o percepción a no ca-<br>tegorizados|S|
|`imp_op_ex`|Double|Importe de operaciones exentas|S|
|`Imp_perc`|Double|Importe de percepciones|S|
|`Imp_internos`|Double|Importe deimpuestosinternos|S|
|`Imp_moneda_Id`|Double|Código demoneda(BFEGetPARAM_MON)|S|
|`Imp_moneda_ctz`|Double|Cotización de moneda. De informar el campo,<br>el mismo no puede quedar vacío.|N|
|`Fecha_cbte`|String|Fecha de comprobante (yyyymmdd)|S|
|`Fecha_vto_pago`|String|Fecha de comprobante (yyyymmdd)|N|
|`CondicionIVARe-`<br>`ceptorId`|Int|Identificador de la condición frente al IVA del<br>receptor. De informarse debe corresponder a la<br>tabla “Condición frente al IVA del receptor”. Ver<br>Anexo|N|
|`CanMisMonExt`|String|Marca que identifica si el comprobante se<br>cancela en misma moneda del comprobante<br>(moneda extranjera). Valores posibles S o N.|N|
|`Items`|Item|Detalle deítem|S|
|`Opcionales`|Opcional|Detalle de opcionales|N|
|`CbtesAsoc`|CbteAsoc|Detalle de ComprobantesAsociados|N|



**Opcionales** : sección para informar campos opcionales: 

||**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|---|
|`Id`||String|Código del tipo  de opcional. Los id aceptados<br>se obtienen del 13tem13o<br>BFEGetPARAM_Tipo_Opc|S|
|`Valor`||String|Valoraregistrar|S|



**Items** : el  detalle de los ítems del comprobante está compuesto por los siguientes campos: 

**<u><mark>Campo Tipo Detalle Obligatorio</mark></u>** 


![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0014-00.png)


|`Pro_codigo_ncm`|String|Código de producto (nomenclador14 del  MER-<br>COSUR)|S|
|---|---|---|---|
|`Pro_codigo_sec`|String|Código de producto segúnSecretaria|N|
|`Pro_ds`|String|Descripcióndelproducto|S|
|`Pro_qty`|Double|Cantidad|S|
|`Pro_umed`|Int|Código de unidad de medida<br>(BFEGetPARAM_Umed)|S|
|`Pro_precio_uni`|Double|Precio unitario|S|
|`Imp_bonif`|Double|Importe bonificación|S|
|`Imp_total`|Double|Importe total|S|
|`Iva_id`|Int|Código deIVA(BFEGetPARAM_Tipo_IVA)|S|



**CbtesAsoc** : detalle de campos de los comprobantes asociados 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|`Tipo_cbte`|Short|Tipo de comprobante que se puede asociar|S|
|`Punto_vta`|int|Punto deventa|S|
|`Cbte_nro`|Long|Nro.de comprobante|S|
|`Cuit`|String|Cuit emisordelcomprobanteAsociado|N|
|`Fecha_cbte`|String|Fecha emisióndelcomprobanteAsociado|N|



#### **Aclaración** 

Si se envía una Factura a autorizar (cbte tipo 01 o 06), solo puede asociarse el tipo de cbte = 91 remito. 

Si se envía una Nota de débito o crédito a autorizar (cbte tipo 02 o 03), solo puede asociarse el tipo de cbte = 01 factura A, 02 Nota de débito A , 03 Nota de crédito A o 91 remito. 

Si se envía una Nota de débito o crédito a autorizar (cbte tipo 07 o 08), solo puede asociarse el tipo de cbte = 06 factura B, 07 Nota de débito B , 08 Nota de crédito B o 91 remito. 

#### 2.1.3 Mensaje de respuesta 

Retorna la información del comprobante de ingreso agregándole el CAE otorgado. Ante cualquier anomalía se retorna un  código de error cancelando la ejecución del  WS. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi=”http://www.w3.org/2001/XMLSchema-in-
stance” xmlns:xsd=”http://www.w3.org/2001/XMLSchema”
xmlns:soap=”http://schemas.xmlsoap.org/soap/envelope/”>
  <soap:Body>
    <BFEAuthorizeResponse xmlns=”http://ar.gov.afip.dif.bfev1/”>
      <BFEAuthorizeResult>
        <BFEResultAuth>
          <Id>long</Id>
          <Cuit>long</Cuit>
          <Cae>string</Cae>
          <Fch_venc_Cae>string</Fch_venc_Cae>
          <Fch_cbte>string</Fch_cbte>
          <Resultado>string</Resultado>
          <Reproceso>string</Reproceso>
          <Obs>string</Obs>
        </BFEResultAuth>
        <BFEErr>
          <ErrCode>int</ErrCode>
          <Errmsg>string</Errmsg>
        </BFEErr>
```


![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0015-00.png)


```
        <BFEEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </BFEEvents>
      </BFEAuthorizeResult>
    </BFEAuthorizeResponse>
  </soap:Body>
</soap:Envelope>
```

#### Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|`BFEAuthorizeResult`|Información del  comprobante de ingreso, conteniendo el<br>CAE otorgado. Contiene los datos de`BFEResultAuth ,`<br>`BFEErry BFEEvents`|S|
|`BFEResultAuth`|Informacióndel resultado delproceso de autorización|S|
|`BFEErr`|Informacióndelerrorproducido (0–OK)|S|
|`BFEEvents`|Información de eventos programados (mantenimiento, etc)<br>(0–OK )|S|



**BFEResultAuth** : el resultado del  proceso del pedido  de autorización tiene los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|`Id`|long|Identificadordel requerimiento|S|
|`Cuit`|long|Cuit delcontribuyente|S|
|`Cae`|string|CAE|S|
|`Fch_venc_Cae`|string|Fecha de vencimiento del  CAE|S|
|`Fch_cbte`|String|Fecha de comprobante|S|
|`Resultado`|string|Resultado|S|
|`Reproceso`|string|Indica sies un reproceso“S”o“N”|S|
|`Obs`|string|Observaciones, motivo de rechazo según tabla de moti-<br>vos.<br>Para Facturas de Crédito las validaciones especificas<br>son:<br>-<br>15 LA CUIT INFORMADA DEL EMISOR NO<br>CUMPLE LAS CONDICIONES SEGÚN EL<br>RÉGIMEN FCE<br>-<br>16 LA CUIT INFORMADA DEL EMISOR NO<br>TIENE ACTIVO EL DOMICILIO FISCAL<br>ELECTRONICO<br>-<br>17 SI EL TIPO DE COMPROBANTE QUE ES-<br>TÁ AUTORIZANDO ES MIPYMES (FCE), EL<br>RECEPTOR DEL COMPROBANTE INFOR-<br>MADO EN DOCTIPO Y DOCNRO DEBE CO-<br>RRESPONDER A UN CONTRIBUYENTE CA-<br>RACTERIZADO COMO GRANDE O PYME<br>QUE OPTÓ.<br>-<br>18 SI EL TIPO DE COMPROBANTE QUE ES-<br>TÁ AUTORIZANDO ES MIPYMES (FCE), EL<br>RECEPTOR DEL COMPROBANTE DEBE TE-<br>NER HABILITADO EL DOMICILIO FISCAL<br>ELECTRÓNICO|S|
|||-<br>22 SI EL TIPO DE COMPROBANTE QUE<br>ESTÁ AUTORIZANDO ES MIPYMES (FCE)||




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0016-00.png)


|CLASE "B", EL RECEPTOR DEL COMPRO-<br>BANTE INFORMADO EN DOCTIPO Y DOCN-<br>RO DEBE ENCONTRARSE REGISTRADOS<br>DE FORMA ACTIVA EN EL IMPUESTO IVA,<br>MONOTIBUTO o EXENTO.|
|---|
|Para todos los comprobantes donde el receptor se en-<br>cuentra identificado como APOCRIFO, salimos con la<br>sig. observación:<br>-<br>21 LA CUIT RECEPTORA SE ENCUENTRA<br>INACTIVA POR HABER SIDO INCLUÍDA EN<br>LA CONSULTA DE FACTURAS APÓCRIFAS.<br>NO PODRÁ COMPUTARSE EL CRÉDITO<br>FISCAL|
|Para los comprobantes del tipo A:<br>-<br>23 DETECTAMOS QUE TENES PENDIENTE<br>DE PRESENTACIÓN EL FORMULARIO DE<br>HABILITACIÓN  DE COMPROBANTES, O SU<br>FECHA DE PRESENTACIÓN ES ANTERIOR<br>A TU ALTA EN IVA. Para el caso de<br>facturas/Notas de Débito, tenés que proceder<br>a anular la operación emitida, mediante una<br>Nota de Crédito.|
|Para todos los comprobantes:<br>-<br>24 LA CUIT RECEPTORA QUE INGRESAS-<br>TE NO EXISTE. Para el caso de facturas/No-<br>tas de Débito, tenés que emitir una Nota de<br>Crédito o anular la operación, según corres-<br>ponda.|
|Para comprobantes Notas de Crédito:<br>-<br>25 El importe de la nota de crédito supera el<br>monto del comprobante asociado que estás<br>ajustando. Verificá los montos ingresados y de<br>tratarse de un error, tenés que efectuar el<br>ajuste o anulación de la operación según co-<br>rresponda.|
|Para Condicion IVA receptor :<br>-<br>26 El campo Condición Frente al IVA del re-<br>ceptor resultara obligatorio conforme lo regla-<br>mentado por la Resolución General Nro 5616.<br>Para mas informacion consular método BFE-<br>GetPARAM_CondicionIvaReceptor.|



#### 2.1.4 Validaciones de estructura y errores 

Los siguientes controles se realizan en el WS. 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Tipo de dato y longitud de cada|1014||
|campo|||




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0017-00.png)


#### 2.1.5 Validaciones de cabecera y errores 

Los siguientes controles se realizan en el WS. 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|
|Identificador del requerimiento sea<br>mayor que 0.|1014||



#### 2.1.6 Validaciones de negocio y errores 

Los siguientes controles se realizan en el WS. 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Campo`punto_vta`se encuentre entre<br>1 y 99998 y que sea único para el<br>requerimiento.|1014||
|Campo`tipo_cbte`sea:|1014|Tipo de comprobante inválido.|
|Campo`cbte_nro`esté entre 1 y<br>99999999.|1014||
|Para comprobantes clase A el campo<br>`tipo_doc`tenga valor 80 (CUIT)|1014|El tipo de documento debe ser igual a 80<br>(CUIT) en comprobantes tipo A.|
|El campo fecha_cbte (yyyymmdd) pue-<br>de ser hasta 5 días<br>anteriores o posteriores respecto de la<br>fecha de generación. La misma no po-<br>drá exceder el mes de presentación.<br>Si no se envía la fecha del comproban-<br>te se asignará la<br>fecha de proceso|1014|No es una fecha valida. Debe ser numérico<br>de 8 con formato (yyyymmdd).<br>No podrá exceder el mes de la fecha de<br>envío del pedido de autorización.<br>La fecha debe estar incluida en el periodo<br>+- 5 días de la fecha de presentación.|
|IMPORTE DE OPERACIONES<br>EXENTAS<br>IMPORTE DE PERCEPCIONES O<br>PAGOS A CUENTA DE IMPUESTOS<br>NACIONALES<br>IMPORTE DE PERCEPCION DE<br>INGRESOS BRUTOS<br>IMPORTE DE PERCEPCION DE<br>IMPUESTOS MUNICIPALES<br>IMPORTE DE IMPUESTOS<br>INTERNOS<br>sean menores o iguales al<br>IMPORTE TOTAL DE LA OPERACIÓN<br>/ IMPORTE TOTAL POR LOTE|**1014**|Se valida que la suma de importes de los<br>ítems sea menor igual  a los importes<br>totales del comprobante.|
|IMPORTE DE OPERACIONES<br>EXENTAS|**1014**|Se valida que el importe de operaciones<br>exentas sea mayor a 0 en los casos donde<br>exista alguna 17ítem de factura con Iva<br>exento|




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0018-00.png)


<Imp_moneda_Id>/<Imp_moneda_ctz> 

1014 

El tipo de cambio no podrá ser inferior al 2% ni superior en un 400% del que suministra ARCA como orientativo de acuerdo a la cotización oficial. 

#### 2.1.7 Otros errores 

Los mensajes de error que aún no están contemplados salen por código 1014 incluyendo un texto que explica la causa exacta del error. 

|**Código de error**|**Mensaje de error**|
|---|---|
|1014|Valor inválido en campo (a este código se le agregará una descripción<br>detallada del origen del error_(nombre de campo y causa)_)|
|1015|Opcionales ->Opcional : de informar <Opcionales> debe informar de<br>forma completa la estructura <Opcionales><Opcional><Id>|
|1016|El valor ingresado en <Id> debe ser alguno permitido. Consultar método<br>BFEGetPARAM_Tipo_Opc.|
|1017|El campo  <Id> en <Opcionales> es obligatorio  y no debe repetirse.|
|1018|El campo  <Valor> en Opcionales es obligatorio|
|1019|<Opcionales><Id><Valor>. Si selecciona Id = 2 el valor ingresado debe<br>ser un numérico de 8 (ocho) dígitos mayor o igual a 0 (cero).|
|1020|Si Id = 2 y el comprobante corresponde a una actividad alcanzada por<br>el beneficio de Promoción Industrial en el campo <Valor> se deberá<br>informar el número identificatorio del proyecto (el mismo deberá<br>corresponder a la cuit emisora del comprobante), si no corresponde a<br>una actividad alcanzada por el beneficio el campo <Valor> deberá ser 0<br>(cero).|
|1030|Si envía CbtesAsoc, CbteAsoc es obligatorio y no puede estar vacío|
|1031|De enviarse el tag CbteAsoc debe enviarse <CbteAsoc><Tipo>mayor a<br>0|
|1032|De enviarse el tag CbteAsoc debe enviarse mayor a 0 y menor a 99998.|
|1033|De enviarse el tag CbteAsoc debe enviarse <CbteAsoc><Nro> > a 0 y <<br>a 99999999.|
|1034|De enviarse el tag CbteAsoc, los comprobantes no deben repetirse.|
|1035|De enviarse el tag <CbtesAsoc>, entonces el campo tipo de compro-<br>bante <Cmp><Tipo_cbte> a autorizar tiene que ser 01, 02, 03, 06, 07,<br>08, 91, 201, 202, 203, 206, 207, 208|
|1036|Para <Cmp><Tipo_cbte>01 o 06 solo puede asociarse el tipo de<br>comprobante  <CbtesAsoc><Tipo_cbte> 91.|
|1037|Para <Cmp><Tipo_cbte> 02 o 03 pueden asociarse los tipos de<br>comprobante  <CbtesAsoc><Tipo_cbte> 01, 02, 03, 91.|
|1038|Para <Cmp><Tipo_cbte>  07 u 08 pueden asociarse los tipos de<br>comprobante  <CbtesAsoc><Tipo_cbte>  06, 07, 08, 91.|
|1039|Si el punto de venta del comprobante asociado (CbtesAsoc.Punto_vta)<br>es electrónico y del tipo Bonos, el número de comprobante debe obrar<br>en las bases del organismo para el punto de venta y tipo de<br>comprobante informado.|
|4880|Si el punto de venta del comprobante asociado (campo < Punto_vta ><br>de <CbteAsoc>) es electrónico, el número de comprobante debe obrar<br>en las bases del organismo para el punto de venta y tipo de<br>comprobante informado.|
|4881|Si el tipo de comprobante que está autorizando es MiPyMEs (FCE) y<br>corresponde a un comprobante de débito o crédito, tener en cuenta<br>que:<br>- sí y el comprobante asociado se encuentra rechazado por el<br>comprador hay que informar el código de anulación correspondiente<br>sobre el campo"Adicionales por RG", códigos 22-Anulación. Valor“S”|




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0019-00.png)


||(<CbteAsoc><Tipo_cbte><Punto_vta><Cbte_nro><Cuit>)<br>- sí y el comprobante asociado se encuentra aceptado por el comprador<br>hay que informar el código de no anulación correspondiente sobre el<br>campo "Adicionales por RG", códigos 22 - Anulación. Valor “N”<br>(<CbteAsoc><Tipo_cbte><Punto_vta><Cbte_nro><Cuit>)|
|---|---|
|4882|Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), Dé-<br>bito o Crédito, el comprobante debe existir autorizado en las bases de<br>esta Administración con la misma fecha informada en el asociado (<Cb-<br>teAsoc><Tipo_cbte><Punto_vta><Cbte_nro><Cuit><Fecha_cbte>)|
|4883|Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), es<br>débito o crédito, deben coincidir emisores y receptores.|
|4884|<br>Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), y<br>es crédito y coinciden emisores y receptores el monto del comprobante<br>a autorizar no puede ser mayor o igual al saldo actual de la cuenta co-<br>rriente. Ver micro sitio factura de crédito|
|4886|Si el tipo de comprobante que está autorizando es MiPyMEs (FCE) y<br>corresponde a un comprobante de débito o crédito, es obligatorio infor-<br>mar comprobantes asociados. (<BFEAuthorize><Cmp><Tipo_cbte>/<br><BFEAuthorize><Cmp>/<CbtesAsoc>)|
|4887|Si informa Cuit en comprobantes asociados, no informar en blanco, el<br>mismo debe ser un valor de 11 caracteres numéricos.<br>Para comprobante del tipo MiPyMEs (FCE) del tipo débito o crédito es<br>obligatorio informar el campo (campo<CbteAsoc><Cuit>)|
|4888|<br>De enviarse el tag <CbtesAsoc>, para <Tipo_cbte> comprobantes MiP-<br>yMEs (FCE) 201 o 206, solo puede asociarse comprobante 91.|
|4889|<br>Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), Dé-<br>bito o Crédito tipo A sin código de Anulación, siempre debe asociar 1 y<br>solo 1 comprobante tipo factura A (201). No puede haber dos o más<br>comprobantes tipo factura A (201) asociados a un comprobante a auto-<br>rizar.|
|4890|Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), Dé-<br>bito o Crédito tipo A, sin código de Anulación, solo puede asociar:<br>Para comprobantes A, asociar 201 o  91<br>(<BFEAuthorize><Cmp><Tipo_cbte >/ <BFEAuthorize><Cmp><CbteA-<br>soc><Tipo>)|
|4891|Para comprobante de anulación, campo CbtesAsoc con tipo invalido.<br>Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), Dé-<br>bito o Crédito tipo A y el comprobante es de anulación, el campo Cbtes-<br>Asoc debe contener uno de los siguientes valores:  201, 202, 203<br>(<CbtesAsoc> / <Tipo_cbte>). De forma complementaria se puede aso-<br>ciar el código 91|
|4892|.<br>Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), Dé-<br>bito o Crédito tipo B sin código de Anulación, siempre debe asociar 1 y<br>solo 1 comprobante tipo factura B (206). No puede haber dos o más<br>comprobantes tipo factura B (206) asociados a un comprobante a auto-<br>rizar De forma comlementaria se uede asociar el códio 91|
|4893|.   p  p   g .<br>Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), Dé-<br>bito o Crédito tipo B, sin código de Anulación, solo puede asociar:<br>Para comprobantes B, asociar 206 (<BFEAuthorize><Cmp><Tipo_cbte<br>>/ <BFEAuthorize><Cmp><CbteAsoc><Tipo>) . De forma complemen-<br>taria se puede asociar el código 91.|
|4894|<br>Para comprobante de anulación, campo CbtesAsoc con tipo invalido.<br>Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), Dé-<br>bito o Crédito tipo B y el comprobante es de anulación, el campo Cbtes-<br>Asoc debe contener uno de los siguientes valores:  206, 207, 208.<br><CbtesAsoc>/<Tipocbte>|
|4895|_<br>De informar el campo Fecha del Comprobante Asociado <Fecha_cbte>,<br>la fecha del comprobante asociado tiene que ser igual o menor a la fe-<br>cha del comprobante que se está autorizando|
|4896|<br>Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), Dé-<br>bito o Crédito, es obligatorio informar la fecha del comprobante asocia-<br>d|
|4897|o<br>Para comprobantes MiPyMEs(FCE),el campo <Fecha_cbte>podrá es-|




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0020-00.png)


||tar comprendido en el rango N-5 y N+1 siendo N la fecha de envío del<br>pedido de autorización. (<Cbte_nro>/<Fecha_cbte>/<Cmp>/<br><Fechacbte>)|
|---|---|
|4898|_<br>Si informa fecha de comprobante <Fecha_cbte> para comprobante del<br>tipo MiPyMEs (FCE) con fecha superior a la fecha de envío de autoriza-<br>ción, el mes de la fecha del comprobante <Fecha_cbte> debe coincidir<br>con el mes de la fecha de envío de autorización.|
|4900|Si el tipo de comprobante que está autorizando es MiPyMEs (FCE),<br>Tipo 201 - FACTURA DE CREDITO ELECTRONICA MiPyMEs (FCE)<br>A / 206 - FACTURA DE CREDITO ELECTRONICA MiPyMEs (FCE) B ,<br>bliti if l  Fht<Fht>|
|4901|es ogaoro normar e campo eca_vo_pago (eca_vo_pago)<br>Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), la<br>fecha de vencimiento de pago  <Fecha_vto_pago> debe ser posterior o<br>igual a la fecha de emisión (CbteFch) o fecha de presentación (fecha<br>actual), la que sea posterior (<Fecha_vto_pago>)|
|4902|<br>Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), el<br>campo “fecha de vencimiento para el pago” <Fecha_vto_pago> no debe<br>informarse si NO es Factura de Crédito (Cbte_tipo 201 / 206). En el<br>caso de ser Nota de Débito o Crédito, solo puede informarse si es de<br>Anulación. (<Fechavtopago>)|
|4903|__<br>Si el tipo de comprobante que está autorizando es MiPyMEs (FCE),<br>Nota Débito o Nota Crédito, la moneda del comprobante a autorizar<br>debe ser igual a la moneda del comprobante asociado o Pesos para<br>ajuste en las diferencias de cambio (post aceptación/rechazo).|
|4905|<br>Si el tipo de comprobante que está autorizando es MiPyMEs (FCE),<br>Tipo 201 - FACTURA DE CREDITO ELECTRONICA MiPyMEs (FCE)<br>A / 206 - FACTURA DE CREDITO ELECTRONICA MiPyMEs (FCE) B,<br>es obligatorio informar<Opcionales>|
|4906|<br>Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), in-<br>forma opcionales, el valor correcto para el código 2101 es un CBU nu-<br>mérico de 22 caracteres. (<Opcionales><Id><Valor>)|
|4907|<br>Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), in-<br>forma opcionales, el valor correcto para el código 2102 es un ALIAS al-<br>fanumérico de 6 a 20 caracteres. (<Opcionales><Id><Valor>)|
|4908|<br>Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), in-<br>forma opcionales, el valor correcto para el código 22 es “S” o “N”:<br>S = Es de Anulación<br>N = No es de Anulación<br><Opcionales><Id><Valor>|
|4909|Opcionales. No informar identificadores de resoluciones distintas en un<br>mismo comprobante.|
|4910|<br>Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), es<br>obligatorio informar al menos uno de los siguientes códigos 2101, 2102,<br>22, 27.<br>(<Opcionales><Id><Valor>)|
|4911|Si el tipo de comprobante que está autorizando es Factura (201, 206)<br>del tipo MiPyMEs (FCE), informa opcionales, es obligatorio informar<br>CBU.<br>(<Opcionales><Id><Valor>)|
|4912|Si el tipo de comprobante que está autorizando es MiPyMEs<br>(FCE), Factura (201 o 206), no informar Código de Anulación.<br>(<Opcionales><Id><Valor>)|
|4913|Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), in-<br>forma CBU o Alias, el mismo debe estar registrado en las bases de esta<br>administración, vigente y pertenecer al emisor del comprobante.<br>(<Opcionales><Id><Valor>)|
|4914|Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), De-<br>bito (202, 207) o Crédito (203, 208) No informar CBU o ALIAS. Solo se<br>permite informar Código de Anulación.<br>(<Opcionales><Id><Valor>)|
|4915|Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), De-<br>bito (202, 207) o Crédito (203, 208) informar Código de Anulación.<br>(<Opcionales><Id><Valor>)|




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0021-00.png)


|4916|Si el tipo de comprobante que está autorizando NO es MiPyMEs (FCE),<br>no informar los códigos 2101, 2102, 22, 27.<br>(<Opcionales><Id><Valor>)|
|---|---|
|4917|Si informa el campo CbtesAsoc, el Cuit debe informarlo como numérico<br>de 11 caracteres.|
|4918|Para comprobantes MIPYMEs (FECRED), tipo cmp. N. Débito o N. Cré-<br>dito A de ANULACION, no se puede informar más de una ND/NC A<br>como Cmp. Asociado (202/203)<br>|
|4919|.<br>Para comprobantes MIPYMEs (FECRED), tipo Nota de Debito A (202)<br>de ANULACION, no se puede informar Factura A (201) ni Nota de Debi-<br>to A (202) como CMP. Asociado|
|4920|Para comprobantes MIPYMEs (FECRED), tipo Nota de Credito A (203)<br>de ANULACION, no se puede informar una Nota de Credito A (203)<br>como CMP. Asociado|
|4921|Para comprobantes MIPYMEs (FECRED), tipo cmp. N. Débito o N. Cre-<br>dito B de ANULACION, no se puede informar más de una ND/NC B<br>como Cmp Asociado (207/208)|
|4922|.<br>Para comprobantes MIPYMEs (FECRED), tipo Nota de Debito B (207)<br>de ANULACION, no se puede informar Factura B (206) ni Nota de Debi-<br>to B (207) como CMP. Asociado|
|4923|<br>Para comprobantes MIPYMEs (FECRED), tipo Nota de Credito B (208)<br>de ANULACION, no se puede informar una Nota de Credito B (208)<br>como CMP Asociado|
|4924|.<br>Para comprobantes MIPYMEs (FECRED), tipo Nota de Debito/Credito<br>A (202/203) No de ANULACION, debe informarse una y solo una Factu-<br>ra A (201) obligatoriamente|
|4925|.<br>Para comprobantes MIPYMEs (FECRED), tipo Nota de Debito/Credito<br>B (207/208) No de ANULACION, debe informarse una y solo una Factu-<br>ra B (206) obligatoriamente|
|4926|.<br>Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), es<br>crédito el monto del comprobante a autorizar no puede ser mayor o<br>igual al saldo actual de la cuenta corriente. Ver micrositio factura de cré-<br>dito|
|4927|Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), es<br>crédito o débito, el comprobante asociado debe estar aceptado o recha-<br>zado por el sistema de gestión de créditos. Ver micrositio factura de<br>crédito|
|4928|Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), es<br>crédito o débito A, de anulación, solo se encuentra habilitado asociar un<br>comprobante de crédito A|
|4929|.<br>Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), es<br>crédito o débito B, de anulación, solo se encuentra habilitado asociar un<br>comprobante de crédito B|
|4931|.<br>Puede identificar una o varias Referencias Comerciales según corres-<br>ponda. Informar bajo el código 23. Campo alfanumérico de 50 caracte-<br>res como máximo|
|4932|.<br>Si informa opcionales con más de un identificador 23 – Referencia Co-<br>mercial no repetir el valor|
|4933|,    .<br>El importe Total de la Factura de Crédito (código tipo comprobante 201,<br>206) debe ser mayor o igual al tope establecido para emisión de factura<br>de crédito Ver micrositio|
|4944|.  .<br>Según la categorización de las CUITs emisora y receptora y el monto<br>facturado debe realizar una factura  de crédito electrónica MiPyMEs<br>(FCE) Ver micrositio|
|4945|.  .<br>El comprobante electrónico asociado se encuentra autorizado pero los<br>receptores no coinciden. Si está autorizando un comprobante MiPyMEs<br>(FCE), el receptor del comprobante asociado debe ser el mismo que el<br>receptor del comprobante que está intentando autorizar.|
|4946|<br>Para Notas de Debito / Crédito del tipo MiPMEs (FCE), es obligatorio in-<br>formar Opcionales - Marca de Anulación (S/N). Ver método FEParam-<br>GetTiposOpcional() para mayor información.|




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0022-00.png)


|4947<br>4948|Comprobante asociado no existe en los registros del organismo.<br>Para comprobante MiPyMEs (FCE), del tipo Nota de Crédito, el monto<br>del comprobante a autorizar no puede ser mayor o igual al saldo actual<br>de la cuenta corriente.|
|---|---|
|4949|Comprobante electrónico asociado autorizado. No es válida la marca de<br>anulación para el estado actual del comprobante.|
|4950|Tipo de comprobante asociado invalido para comprobantes MiPyMEs<br>(FCE) de anulación.|
||Para comprobante MiPyMEs (FCE), del tipo Nota de Debito A con Anu-<br>lación, solo informar 1 comprobante Asociado 203.|
||Para comprobante MiPyMEs (FCE), del tipo Nota de Crédito A con Anu-<br>lación, solo informar 1 comprobante Asociado 201 o 202.|
|4951|Tipo de comprobante asociado invalido para comprobantes MiPyMEs<br>(FCE) de anulación.|
||Para comprobante MiPyMEs (FCE), del tipo Nota de Debito B con Anu-<br>lación, solo informar 1 comprobante Asociado 208.|
||Para comprobante MiPyMEs (FCE), del tipo Nota de Crédito B con Anu-<br>lación, solo informar 1 comprobante Asociado 206 o 207.|
|4952|Si el tipo de comprobante que está autorizando es MiPyMEs (FCE), in-<br>forma opcionales, el tipo de dato correcto para el código 27 es un alfa-<br>numérico de 3 caracteres.|
|4953|Si el tipo de comprobante que está autorizando es MiPyMEs (FCE),<br>informa opcionales y el código es 27, los valores posibles son:<br>SCA = "TRANSFERENCIA AL SISTEMA DE CIRCULACION ABIERTA"<br>ADC="AGENTE DE DEPOSITO COLECTIVO"|
|4954|<br>Si el tipo de comprobante que está autorizando es Factura del tipo<br>MiPyMEs (201, 206, 211),  es obligatorio informar <Opcionales> con id<br>= 27. Los valores posibles son SCA o ADC.|
|4955|Si el tipo de comprobante que está autorizando es Factura del tipo<br>MiPyMEs (201, 202, 203, 206, 207, 208),  el campo <Cmp>.<Imp_total><br>(Importe total de la operación) deber ser igual o mayor a 0 (cero).|
|4956|Al momento de autorizar un comprobante del tipo débito o crédito, al<br>asociar sus comprobantes, tener en cuenta que los puntos de venta<br>deben pertenecer al mismo régimen de facturación.|
|4957|El campo Imp_moneda_ctz es obligatorio si no informa el campo<br>CanMisMonExt con valor S o si la moneda del comprobante no tiene<br>cotización en Banco Nación o el comprobante no es del tipo factura. El<br>mismo debe ser mayor a 0.|
|4958|Si informa Imp_moneda_Id = PES, el campo CanMisMonExt NO debe<br>informarse (o informarse con el valor N)|
|4959|Si informa el campo CanMisMonExt, los valores posibles son S o N y no<br>debe quedar vacío.|
|4960|Si informa el campo Imp_moneda_ctz, el mismo no podra superar en 1<br>a la cotización oficial. Ver Método BFEGetCotizacion.|
|4961|El campo Condición IVA receptor no es un valor permitido. Consular<br>método BFEGetPARAM_CondicionIvaReceptor.|
|4962|El campo Condición IVA receptor no es valido para la clase de<br>comprobante informado.<br>Consular método BFEGetPARAM_CondicionIvaReceptor.|
|4963|Campo Condición Frente al IVA del receptor es obligatorio conforme a<br>lo reglamentado por la Resolución General N° 5616. Para mas<br>información consular método BFEGetPARAM_CondicionIvaReceptor|




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0023-00.png)


### **Validaciones NO excluyentes:** 

4930 Si el tipo de comprobante que está autorizando es 1 – Factura A o 6 - Factura B, por la categorización de las cuits emisora y receptora, se de- <u>bería realizar una factura de crédito electrónica.</u> 

### **2.2 Recuperador de comprobante (BFEGetCMP)** 

#### 2.2.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsbfev1/service.asmx?op=BFEGetCMP
```

### 2.2.2 Mensaje de solicitud 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-in-
stance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <BFEGetCMP xmlns="http://ar.gov.afip.dif.bfev1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
      <Cmp>
        <Tipo_cbte>short</Tipo_cbte>
        <Punto_vta>int</Punto_vta>
        <Cbte_nro>long</Cbte_nro>
      </Cmp>
    </BFEGetCMP>
  </soap:Body>
</soap:Envelope>
```

#### 2.2.3 Mensaje de respuesta 

Retorna los detalles de un comprobante ya enviado  y autorizado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-in-
stance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <BFEGetCMPResponse xmlns="http://ar.gov.afip.dif.bfev1/">
      <BFEGetCMPResult>
        <BFEResultGet>
          <Id>long</Id>
          <Cuit>long</Cuit>
          <Tipo_doc>short</Tipo_doc>
          <Nro_doc>long</Nro_doc>
          <Tipo_cbte>short</Tipo_cbte>
          <Punto_vta>int</Punto_vta>
          <Cbte_nro>long</Cbte_nro>
          <Imp_total>double</Imp_total>
          <Imp_tot_conc>double</Imp_tot_conc>
          <Imp_neto>double</Imp_neto>
```


![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0024-00.png)


```
          <Impto_liq>double</Impto_liq>
          <Impto_liq_rni>double</Impto_liq_rni>
          <Imp_op_ex>double</Imp_op_ex>
          <Imp_perc>double</Imp_perc>
          <Imp_iibb>double</Imp_iibb>
          <Imp_perc_mun>double</Imp_perc_mun>
          <Imp_internos>double</Imp_internos>
          <Imp_moneda_Id>string</Imp_moneda_Id>
          <Imp_moneda_ctz>double</Imp_moneda_ctz>
          <Fecha_cbte_orig>string</Fecha_cbte_orig>
          <Fecha_cbte_cae>string</Fecha_cbte_cae>
          <Fecha_vto_pago>string</Fecha_vto_pago>
          <Cae>string</Cae>
          <Resultado>string</Resultado>
          <Obs>string</Obs>
          <CondicionIVAReceptorId>int</CondicionIVAReceptorId>
          <CanMisMonExt>string</CanMisMonExt>
          <Opcionales>
            <Opcional xsi:nil="true" />
          </Opcionales>
          <Items>
            <Item xsi:nil="true" />
          </Items>
<CbtesAsoc>
<CbteAsoc>
<Tipo_cbte>short</Tipo_cbte>
<Punto_vta>int</Punto_vta>
<Cbte_nro>long</Cbte_nro>
<Cuit>string</Cuit>
<Fecha_cbte>string</Fecha_cbte>
  </CbteAsoc>
<CbteAsoc>
 </CbtesAsoc>
        </BFEResultGet>
        <BFEErr>
          <ErrCode>int</ErrCode>
          <Errmsg>string</Errmsg>
        </BFEErr>
        <BFEEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </BFEEvents>
      </BFEGetCMPResult>
    </BFEGetCMPResponse>
  </soap:Body>
</soap:Envelope>
```

#### Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|`BFEResultGet`<br>|Informacióncompleta delcomprobante autorizado|S|
|`Ítems`|Informacióndelosítems que componeneldocumento|S|



**BFEResultGet** : La cabecera del comprobante está compuesta por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|`Tipo_doc`|int|Código de documento delcomprador|S|
|`Nro_doc`|long|Nro.deidentificacióndelcomprador|S|
|`Zona`|Short|Código dezona|S|
|`tipo_cbte`|int|Tipo de comprobante (veranexoA)|S|
|`Punto_vta`|int|Punto deventa|S|
|`Cbt_nro`|long|Nro.de comprobante|S|




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0025-00.png)


|`Imp_total`|double|Importe totaldela operación|S|
|---|---|---|---|
|`Imp_tot_conc`|double|Importe total de conceptos que no integran el<br>precio neto gravado|S|
|`Imp_neto`|double|Importeneto gravado|S|
|`Impto_liq`|double|Importeliquidado|S|
|`Impto_liq_rni`|double|Impuesto liquidado a RNI o percepción a no<br>categorizados|S|
|`imp_op_ex`|double|Importe de operaciones exentas|S|
|`Imp_perc`|double|Importe de percepciones|S|
|`Imp_internos`|double|Importe deimpuestosinternos|S|
|`Imp_moneda_Id`|double|Código demoneda(veranexoA)|S|
|`Imp_moneda_ctz`|double|Cotizacióndemoneda|S|
|`Fecha_cbte_orig`|string|Fecha de comprobanteingreso (yyyymmdd)|N|
|`Fecha_cbte_cae`|string|Fecha de comprobante otorgado en caso  de<br>omitirla en la presentación (yyyymmdd)|S|
|`Fecha_vto_pago`|String|Fecha de vencimiento de pago. Solo para<br>Factura de Crédito MiPyme (yyyymmdd)|N|
|`Fecha_cae`|string|Fecha de autorización(yyyymmdd)|S|
|`CondicionIVARe-`<br>`ceptorId`|int|Condicion frente al IVA del receptor|N|
|`CanMisMonExt`|String|Marca que identifica si el comprobante se<br>cancela en misma moneda del comprobante<br>(moneda extranjera). Valores posibles S o N.|N|
|`Items`|Item|<br>Detalle deítem|S|
|`Opcionales`|Opcional|Detalle de opcionales|N|
|`CbtesAsoc`|CbteAsoc|Detalle de ComprobantesAsociados|N|



**Opcionales** : sección para informar campos opcionales: 

||**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|---|
|`Id`||String|Código deltipo de opcional.|S|
|`Valor`||String|Valoraregistrado.|S|



**Items** : el  detalle de los ítems del comprobante está compuesto por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|`Pro_codigo_ncm`|string|Código de producto (nomenclador común del<br>MERCOSUR)|S|
|`Pro_codigo_sec`|String|Código de producto segúnSecretaria|N|
|`Pro_ds`|String|Descripcióndelproducto|S|
|`Pro_qty`|Double|Cantidad|S|
|`Pro_umed`|int|Código de unidad demedida|S|
|`Pro_precio_uni`|Double|Precio unitario|S|
|`Imp_bonif`|double|Importe bonificación|S|
|`Imp_total`|Double|Importe total|S|
|`Iva_id`|Int|Código deIVA|S|



### 2.2.4 Errores 

|**Código de error**|**Mensaje de error**|
|---|---|
|1020|Comprobante inexistente|




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0026-00.png)


### **2.3 Recuperador de valores referenciales de códigos de Moneda (BFEGetPARAM_MON)** 

#### 2.3.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsbfev1/service.asmx?op=BFEGetPARAM_MON
```

#### 2.3.2 Mensaje de solicitud 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-in-
stance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <BFEGetPARAM_MON xmlns="http://ar.gov.afip.dif.bfev1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
    </BFEGetPARAM_MON>
  </soap:Body>
</soap:Envelope>
```

#### Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|`Auth`|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|`Token`|Tokendevuelto porel  WSAA|S|
|`Sign `|Signdevuelto porel  WSAA|S|
|`Cuit`|Cuit contribuyente (representado oEmisora)|S|



#### 2.3.3 Mensaje de respuesta 

Retorna el  total de monedas válidas. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-in-
stance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <BFEGetPARAM_MONResponse xmlns="http://ar.gov.afip.dif.bfev1/">
      <BFEGetPARAM_MONResult>
        <BFEResultGet>
          <ClsBFEResponse_Mon>
            <Mon_Id>string</Mon_Id>
            <Mon_Ds>string</Mon_Ds>
            <Mon_vig_desde>string</Mon_vig_desde>
            <Mon_vig_hasta>string</Mon_vig_hasta>
          </ClsBFEResponse_Mon>
          <ClsBFEResponse_Mon>
            <Mon_Id>string</Mon_Id>
            <Mon_Ds>string</Mon_Ds>
            <Mon_vig_desde>string</Mon_vig_desde>
            <Mon_vig_hasta>string</Mon_vig_hasta>
          </ClsBFEResponse_Mon>
```


![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0027-00.png)


```
        </BFEResultGet>
        <BFEErr>
          <ErrCode>int</ErrCode>
          <Errmsg>string</Errmsg>
        </BFEErr>
        <BFEEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </BFEEvents>
      </BFEGetPARAM_MONResult>
    </BFEGetPARAM_MONResponse>
  </soap:Body>
</soap:Envelope>
```

Dónde: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|`Mon_id`|String|Código  de moneda|S|
|`Mon_ds`|String|Descripción de moneda|S|
|`Mon_vig_desde`|String|Fecha de vigencia desde|S|
|`Mon_vig_hasta`|String|Fecha de vigencia hasta|N|



#### 2.3.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|



### **2.4 Recuperador de valores referenciales de códigos de productos (BFEGetPARAM_NCM)** 

#### 2.4.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsbfev1/service.asmx?op=BFEGetPARAM_NCM
```

#### 2.4.2 Mensaje de solicitud 

Retorna el  total de productos aceptados. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-in-
stance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <BFEGetPARAM_NCM xmlns="http://ar.gov.afip.dif.bfev1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>string</Cuit>
      </Auth>
```


![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0028-00.png)


```
    </BFEGetPARAM_NCM>
  </soap:Body>
</soap:Envelope>
```

Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|`Auth`|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|`Token`|Tokendevuelto porel  WSAA|S|
|`Sign `|Signdevuelto porel  WSAA|S|
|`Cuit`|Cuit contribuyente (representado oEmisora)|S|



#### 2.4.3 Mensaje de respuesta 

Retorna el listado  completo  de código de productos autorizados. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-in-
stance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <BFEGetPARAM_NCMResponse xmlns="http://ar.gov.afip.dif.bfev1/">
      <BFEGetPARAM_NCMResult>
        <BFEResultGet>
          <ClsBFEResponse_NCM>
            <NCM_Codigo>string</NCM_Codigo>
            <NCM_Ds>string</NCM_Ds>
            <NCM_Nota>string</NCM_Nota>
            <NCM_vig_desde>string</NCM_vig_desde>
            <NCM_vig_hasta>string</NCM_vig_hasta>
          </ClsBFEResponse_NCM>
          <ClsBFEResponse_NCM>
            <NCM_Codigo>string</NCM_Codigo>
            <NCM_Ds>string</NCM_Ds>
            <NCM_Nota>string</NCM_Nota>
            <NCM_vig_desde>string</NCM_vig_desde>
            <NCM_vig_hasta>string</NCM_vig_hasta>
          </ClsBFEResponse_NCM>
        </BFEResultGet>
        <BFEErr>
          <errcode>int</errcode>
          <errmsg>string</errmsg>
        </BFEErr>
        <BFEEvents>
          <eventcode>int</eventcode>
          <eventmsg>string</eventmsg>
        </BFEEvents>
      </BFEGetPARAM_NCMResult>
    </BFEGetPARAM_NCMResponse>
  </soap:Body></soap:Envelope>
```

#### Dónde: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|`Ncm_codigo`|String|Código  de producto|S|
|`Ncm_Ds`|String|Descripción de producto|S|
|`Ncm_Nota`|String|Nota|S|
|`Ncm_vig_desde`|String|Fecha de vigencia desde|S|




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0029-00.png)


|`Ncm_vig_hasta`|String|Fecha de vigencia hasta<br>N|
|---|---|---|



#### 2.4.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|



### **2.5 Recuperador de valores referenciales de códigos de Tipos de comprobante (BFEGetPARAM_Tipo_cbte)** 

#### 2.5.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsbfev1/service.asmx?op=BFEGetPARAM_Tipo_cbte
```

#### 2.5.2 Mensaje de solicitud 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-in-
stance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <BFEGetPARAM_Tipo_Cbte xmlns="http://ar.gov.afip.dif.bfev1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>string</Cuit>
      </Auth>
    </BFEGetPARAM_Tipo_Cbte>
  </soap:Body></soap:Envelope>
```

Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|`Auth`|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|`Token`|Tokendevuelto porel  WSAA|S|
|`Sign `|Signdevuelto porel  WSAA|S|
|`Cuit`|Cuit contribuyente (representado oEmisora)|S|



#### 2.5.3 Mensaje de respuesta 

Retorna el  universo  de tipos de comprobante válidos. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-in-
stance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <BFEGetPARAM_Tipo_CbteResponse xmlns="http://ar.gov-
.afip.dif.bfev1/">
      <BFEGetPARAM_Tipo_CbteResult>
        <BFEResultGet>
```


![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0030-00.png)


```
          <ClsBFEResponse_Tipo_Cbte>
            <Cbte_Id>short</Cbte_Id>
            <Cbte_Ds>string</Cbte_Ds>
            <Cbte_vig_desde>string</Cbte_vig_desde>
            <Cbte_vig_hasta>string</Cbte_vig_hasta>
          </ClsBFEResponse_Tipo_Cbte>
          <ClsBFEResponse_Tipo_Cbte>
            <Cbte_Id>short</Cbte_Id>
            <Cbte_Ds>string</Cbte_Ds>
            <Cbte_vig_desde>string</Cbte_vig_desde>
            <Cbte_vig_hasta>string</Cbte_vig_hasta>
          </ClsBFEResponse_Tipo_Cbte>
        </BFEResultGet>
        <BFEErr>
          <ErrCode>int</ErrCode>
          <Errmsg>string</Errmsg>
        </BFEErr>
        <BFEEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </BFEEvents>
      </BFEGetPARAM_Tipo_CbteResult>
    </BFEGetPARAM_Tipo_CbteResponse>
  </soap:Body>
</soap:Envelope>
```

Dónde: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|`Cbte_id`|Short|Código  de comprobante|S|
|`Cbte_ds`|String|Descripción|S|
|`Cbte_vig_desde`|String|Fecha de vigencia desde|S|
|`Cbte_vig_hasta`|String|Fecha de vigencia hasta|N|



#### 2.5.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|



### **2.6 Recuperador de valores referenciales de códigos alícuotas de IVA (BFEGetPARAM_Tipo_iva)** 

#### 2.6.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsbfev1/service.asmx?op=BFEGetPARAM_Tipo_iva
```

#### 2.6.2 Mensaje de solicitud 

Recibe las credenciales de autenticación y la cuit del usuario representado. 


![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0031-00.png)


```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-in-
stance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <BFEGetPARAM_Tipo_Iva xmlns="http://ar.gov.afip.dif.bfev1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>string</Cuit>
      </Auth>
    </BFEGetPARAM_Tipo_Iva>
  </soap:Body></soap:Envelope>
```

#### Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|`Auth`|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|`Token`|Tokendevuelto porel  WSAA|S|
|`Sign `|Signdevuelto porel  WSAA|S|
|`Cuit`|Cuit contribuyente (representado oEmisora)|S|



#### 2.6.3 Mensaje de respuesta 

Retorna el  universo  de tipos de comprobante válidos. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-in-
stance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <BFEGetPARAM_Tipo_CbteResponse xmlns="http://ar.gov-
.afip.dif.bfev1/">
      <BFEGetPARAM_Tipo_CbteResult>
        <BFEResultGet>
          <ClsBFEResponse_Tipo_Iva>
            <Iva_Id>string</Iva_Id>
            <Iva_Ds>string</Iva_Ds>
            <Iva_vig_desde>string</Iva_vig_desde>
            <Iva_vig_hasta>string</Iva_vig_hasta>
          </ClsBFEResponse_Tipo_Iva>
          <ClsBFEResponse_Tipo_Iva>
            <Iva_Id>string</Iva_Id>
            <Iva_Ds>string</Iva_Ds>
            <Iva_vig_desde>string</Iva_vig_desde>
            <Iva_vig_hasta>string</Iva_vig_hasta>
          </ClsBFEResponse_Tipo_Iva>
        </BFEResultGet>
        <BFEErr>
          <errcode>int</errcode>
          <errmsg>string</errmsg>
        </BFEErr>
        <BFEEvents>
          <eventcode>int</eventcode>
          <eventmsg>string</eventmsg>
        </BFEEvents>
      </BFEGetPARAM_Tipo_IvaResult>
    </BFEGetPARAM_Tipo_IvaResponse>
  </soap:Body></soap:Envelope>
```


![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0032-00.png)


Dónde: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|`Iva_id`|Short|Código  de IVA|S|
|`IVA_ds`|String|Descripción|S|
|`IVA_vig_desde`|String|Fecha de vigencia desde|S|
|`IVA_vig_hasta`|String|Fecha de vigencia hasta|N|



#### 2.6.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|



### **2.7 Recuperador de valores referenciales de códigos de zona (BFEGetPARAM_Zonas)** 

#### 2.7.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsbfev1/service.asmx?op=BFEGetPARAM_Zonas
```

#### 2.7.2 Mensaje de solicitud 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-in-
stance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <BFEGetPARAM_Zonas xmlns="http://ar.gov.afip.dif.bfev1/">
      <auth>
        <Token>string</Token>
        <Sign> string</Sign>
        <Cuit> string</Cuit>
      </Auth>
    </BFEGetPARAM_Zonas>
  </soap:Body>
</soap:Envelope>
```

#### Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|`Auth`|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit  e Id|S|
|`Token`|Tokendevuelto porel  WSAA|S|
|`Sign `|Signdevuelto porel  WSAA|S|
|`Cuit`|Cuit contribuyente (representado oEmisora)|S|




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0033-00.png)


#### 2.7.3 Mensaje de respuesta 

Retorna el  total de zonas válidas. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-in-
stance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <BFEGetPARAM_ZonasResponse xmlns="http://ar.gov-
.afip.dif.bfev1/">
      <BFEGetPARAM_ZonasResult>
        <BFEResultGet>
          <ClsBFEResponse_Zon>
            <Zon_Id>string</Zon_Id>
            <Zon_Ds>string</Zon_Ds>
            <Zon_vig_desde>string</Zon_vig_desde>
            <Zon_vig_hasta>string</Zon_vig_hasta>
          </ClsBFEResponse_Zon>
          <ClsBFEResponse_Zon>
            <Zon_Id>string</Zon_Id>
            <Zon_Ds>string</Zon_Ds>
            <Zon_vig_desde>string</Zon_vig_desde>
            <Zon_vig_hasta>string</Zon_vig_hasta>
          </ClsBFEResponse_Zon>
        </BFEResultGet>
        <BFEErr>
          <errcode>int</errcode>
          <errmsg>string</errmsg>
        </BFEErr>
        <BFEEvents>
          <eventcode>int</eventcode>
          <eventmsg>string</eventmsg>
        </BFEEvents>
      </BFEGetPARAM_ZonasResult>
    </BFEGetPARAM_ZonasResponse>
  </soap:Body>
</soap:Envelope>
```

Dónde: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|`Zon_id`|Int|Código  de zona|S|
|`Zon_ds`|String|Descripción de zona|S|
|`Zon_vig_desde`|String|Fecha de vigencia desde|S|
|`Zon_vig_hasta`|String|Fecha de vigencia hasta|N|



#### 2.7.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta|




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0034-00.png)


|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|||operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|



### **2.8 Recuperador de valores referenciales de códigos de opcionales (BFEGetPARAM_Tipo_Opc)** 

#### 2.8.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsbfev1/service.asmx?op=BFEGetPARAM_Tipo_Opc
```

#### 2.8.2 Mensaje de solicitud 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-in-
stance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <BFEGetPARAM_Tipo_Opc xmlns="http://ar.gov.afip.dif.bfev1/">
      <auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </auth>
    </BFEGetPARAM_Tipo_Opc>
  </soap:Body>
</soap:Envelope>
```

Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|`Auth`|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit  e Id|S|
|`Token`|Tokendevuelto porel  WSAA|S|
|`Sign `|Signdevuelto porel  WSAA|S|
|`Cuit`|Cuit contribuyente (representado oEmisora)|S|



#### 2.8.3 Mensaje de respuesta 

Retorna el  total de opcionales válidos. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-in-
stance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <BFEGetPARAM_Tipo_OpcResponse xmlns="http://ar.gov-
.afip.dif.bfe/">
      <BFEGetPARAM_Tipo_OpcResult>
        <BFEResultGet>
          <ClsBFEResponse_Opc>
            <Opc_Id>short</Opc_Id>
            <Opc_Ds>string</Opc_Ds>
            <Opc_vig_desde>string</Opc_vig_desde>
            <Opc_vig_hasta>string</Opc_vig_hasta>
```


![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0035-00.png)


```
          </ClsBFEResponse_Opc>
          <ClsBFEResponse_Opc>
            <Opc_Id>short</Opc_Id>
            <Opc_Ds>string</Opc_Ds>
            <Opc_vig_desde>string</Opc_vig_desde>
            <Opc_vig_hasta>string</Opc_vig_hasta>
          </ClsBFEResponse_Opc>
        </BFEResultGet>
        <BFEErr>
          <ErrCode>int</ErrCode>
          <ErrMsg>string</ErrMsg>
        </BFEErr>
        <BFEEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </BFEEvents>
      </BFEGetPARAM_Tipo_OpcResult>
    </BFEGetPARAM_Tipo_OpcResponse>
  </soap:Body>
</soap:Envelope>
```

Dónde: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|`Opc_id`|String|Código  de “opcional”|S|
|`Opc_ds`|String|Descripcion|S|
|`Opc_vig_desde`|String|Fecha de vigencia desde|S|
|`Opc_vig_hasta`|String|Fecha de vigencia hasta|N|



#### 2.8.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|



### **2.9 Recuperador de valores referenciales de códigos de Condición de IVA del receptor (BFEGetPARAM_CondicionIvaReceptor)** 

#### 2.9.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsbfev1/service.asmx?op=
BFEGetPARAM_CondicionIvaReceptor
```

#### 2.9.2 Mensaje de solicitud 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-in-
```


![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0036-00.png)


```
stance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <BFEGetPARAM_CondicionIvaReceptor xmlns="http://ar.gov-
.afip.dif.bfev1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
      <ClaseCmp>string</ClaseCmp>
    </BFEGetPARAM_CondicionIvaReceptor>
  </soap:Body>
</soap:Envelope>
```

Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|`Auth`|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|`Token`|<br>Tokendevuelto porel  WSAA|S|
|`Sign `|Signdevuelto porel  WSAA|S|
|`Cuit`|Cuit contribuyente (representado oEmisora)|S|
|`ClaseCmp`|Clase de comprobante. Valor opcional. De informarlo<br>debe ser A o B o C|N|



#### 2.9.3 Mensaje de respuesta 

Retorna el listado de identificadores de IVA del receptor. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-in-
stance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <BFEGetPARAM_CondicionIvaReceptorResponse xmlns="http://ar.gov-
.afip.dif.bfev1/">
      <BFEGetPARAM_CondicionIvaReceptorResult>
        <BFEResultGet>
          <ClsBFEResponse_CondicionIvaReceptor>
            <Id>int</Id>
            <Desc>string</Desc>
            <Cmp_Clase>string</Cmp_Clase>
          </ClsBFEResponse_CondicionIvaReceptor>
          <ClsBFEResponse_CondicionIvaReceptor>
            <Id>int</Id>
            <Desc>string</Desc>
            <Cmp_Clase>string</Cmp_Clase>
          </ClsBFEResponse_CondicionIvaReceptor>
        </BFEResultGet>
        <BFEErr>
          <ErrCode>int</ErrCode>
          <Errmsg>string</Errmsg>
        </BFEErr>
        <BFEEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </BFEEvents>
      </BFEGetPARAM_CondicionIvaReceptorResult>
```


![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0037-00.png)


```
    </BFEGetPARAM_CondicionIvaReceptorResponse>
  </soap:Body>
</soap:Envelope>
```

Dónde: 

||**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|---|
|`Id`||Short(N2)|Código deIVA|S|
|`Desc`||String(C250)|Descripción|S|
|`Cmp_Clase`||String(C1)|Clase de Comprobante|S|



#### 2.9.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|
|Validacion de Cmp_Clase|4963|El valor ingresado para la clase de<br>comprobante no es valido. La clase de<br>Comprobante es opcional, de ingresar un<br>valor solo puede ser A o B|



### **2.10 Recuperador de cotizaciones registradas en el organismo (BFEGetCotizacion)** 

#### 2.10.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsbfev1/service.asmx?op=BFEGetCotizacion
```

#### 2.10.2 Mensaje de solicitud 

Recibe las credenciales de autenticación y la cuit del usuario representado. Aparte debe indicar la moneda y fecha (opcional) que desea consultar. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-in-
stance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <BFEGetCotizacion xmlns="http://ar.gov.afip.dif.bfev1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
      <MonId>string<MonId>
      <FchCotiz>string</FchCotiz>
    </BFEGetPARAM_CondicionIvaReceptor>
  </soap:Body>
```


![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0038-00.png)


```
</soap:Envelope>
```

#### Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|`Auth`|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|`Token`|Tokendevuelto porel  WSAA|S|
|`Sign `|Signdevuelto porel  WSAA|S|
|`Cuit`|Cuit contribuyente (representado oEmisora)|S|
|`MonId`|Identificador de la moneda por la cual desea consul-<br>tar la cotización. Para ver detalle de las monedas<br>permitidas consultar el método`BFEGetPARAM_MON.`|S|
|`FchCotiz`|Fecha a la cual desea consultar la cotización registra-<br>da en el organismo. El formato de la fecha a consul-<br>tar debe ser YYYYMMDD (donde YYYY corresponde<br>al año, MM al mes y DD al día de la fecha a consul-<br>tar). Este campo es opcional, de no informarse, se to-<br>mara la fecha del día como default.|N|



#### 2.10.3 Mensaje de respuesta 

Retorna el valor de la cotización de la moneda consultada a la fecha indicada (si no especifico fecha se tomara la del día actual). 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-in-
stance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <BFEGetCotizacionResponse xmlns="http://
ar.gov.afip.dif.bfev1/">
      <BFEGetCotizacionResult>
        <BFEResultGet>
            <MonId>string</MonId>
            <MonCotiz>double</MonCotiz>
            <FchCotiz>string</FchCotiz>
         </BFEResultGet>
         <BFEErr>
            <ErrCode>0</ErrCode>
            <ErrMsg>OK</ErrMsg>
         </BFEErr>
      </BFEGetCotizacionResult>
    </BFEGetCotizacionResponse>
  </soap:Body>
</soap:Envelope>
```

#### Dónde: 

||**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|---|
|`MonId`||String|Identificador de la moneda por la<br>cual desea consultar la<br>cotización. Para ver detalle de<br>las monedas permitidas<br>consultar el método<br>`BFEGetPARAM_MON.`|S|




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0039-00.png)


|`MonCotiz`|Double|Valor de la cotización registrada<br>en el organismo.|S|
|---|---|---|---|
|`FchCotiz`|String(C8)|Fecha a la cual fue consultada la<br>cotización de la moneda|S|



#### 2.10.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|
|Sin resultados|4964|Sin Resultados. A la fecha consultada no se<br>registran valores de cotización para la<br>moneda indicada|
|Identificador de moneda invalido|4965|El identificador de moneda (MonId)<br>ingresado es invalido. Este campo es<br>obligatorio y no puede quedar vacío.<br>Verificar los códigos mediante el metodo<br>BFEGetPARAM_MON.|
|Fecha de cotización invalido|4966|Campo FchCotiz no corresponde a una<br>fecha valida con formato YYYYMMDD. Este<br>campo es opcional, de informarlo la fecha<br>debe tener el formato YYYYMMDD donde<br>YYYY corresponde al año, MM al mes y DD<br>al día solicitado. De no informarlo se tomara<br>la fecha del día actual como valor por<br>default.|



# **3 ANEXOS** 

### **3.1  Condición frente al IVA del receptor** 

#### **CONDICION FRENTE AL IVA** 

||**C**|**OMPROB**|**ANTES CLASE**|
|---|---|---|---|
|**Código**|**Descripción**|**A**|**B**|
|1|**IVA Responsable Inscripto**|X||
|4|**IVA Sujeto Exento**||X|
|5|**Consumidor Final**||X|




![](images/documentacion__manuales__WSBFEV1-ManualParaElDesarrollador_ARCA_V3_0.pdf-0040-00.png)


|6|**Responsable Monotributo**|X||
|---|---|---|---|
|7|**Sujeto No Categorizado**||X|
|8|**Proveedor del Exterior**||X|
|9|**Cliente del Exterior**||X|
|10|**IVA Liberado – Ley N° 19.640**||X|
|13|**Monotributista Social**|X||
|15|**IVA No Alcanzado**||X|
|16|**Monotributo Trabajador**<br>**Independiente Promovido**|X||



