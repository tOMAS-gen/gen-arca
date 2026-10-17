---
source_pdf: documentos__Manual-Desarrollador-wConsDepFiel.pdf
pages: 20
---

> **Fuente original:** [documentos__Manual-Desarrollador-wConsDepFiel.pdf](../../assets/pdf/documentos__Manual-Desarrollador-wConsDepFiel.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0001-00.png)


Manual del desarrollador 

**AFIP-SDG SIT  -  DI INAD** 

# **WebService wConsDepFiel** 

Consultas Depositario Fiel 


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0001-05.png)


Revisión correspondiente al 12 de marzo de 2014 

|||**Hist**|**orial de modificaciones**|
|---|---|---|---|
|**Ver**|**Fecha**|**Edición**|**Descripción**|
|1.0|08/11/2010|jrojas|Versión inicial del documento|
|1.1|26/11/2010|jrojas|Se elimina el CUIT del PSAD de los parámetros de entrada|
|1.2|29/11/2010|jrojas|Se agrega parámetro Ticket en método  ListaEstado|
|1,3|27/06/2011|jrojas|Se agregan las descripciones de los agentes involucrados.|
|1.4|11/07/2011|jrojas|Incorporación del campo de  SIGEA|
|1.5|28/12/2011|jrojas|Incorporación del campo indicador del cambio de vía    S/N|
|1.6|10/01/2012|jrojas|Se incorpora nuevo método ListaPedidoLegajo|
|1,7|14/02/2014|jrojas|Modificaciones por información  anticipada|



## **CONTENIDO** 

|**ANTECEDENTES............................................................................................................................................................ 4**|
|---|
|**INTRODUCCIÓN ........................................................................................................................................................... 4**|
|OBJETIVO Y  ALCANCE ..................................................................................................................................................... 4|
|PRERREQUISITOS ............................................................................................................................................................. 4|
|**WS DE NEGOCIO .......................................................................................................................................................... 5**|
|ESPECIFICACIONESDEL SERVICIO .................................................................................................................................... 5|
|DIAGRAMA DE CLASES .................................................................................................................................................... 6|
|PROPIEDADESDE  LA ESTRUCTURAAUTENTICACION ...................................................................................................... 7<br>|
|ERRORES / DESCRIPCIÓN, AUTENTICACIÓNDEL  USUARIO ............................................................................................. 7|
|WEBMETHODS ................................................................................................................................................................ 8|
|PNDLISTAENDO .......................................................................................................................................................... 8|
|Estructura de los Parámetros...................................................................................................................... 8|
|Parámetros de entrada................................................................................................................................. 9|
|Resultado de Salida....................................................................................................................................... 10|
|LISTAESTADO ............................................................................................................................................................ 11|
|Estructura de los Parámetros .............................................................................................................................. 11|
|Parámetros de entrada ........................................................................................................................................ 12|
|Resultado de Salida ............................................................................................................................................. 13|
|LISTAPEDIDOLEGAJO ................................................................................................................................................ 16|
|Estructura de los Parámetros.................................................................................................................... 16|
|Parámetros de entrada............................................................................................................................... 17|
|Resultado de Salida....................................................................................................................................... 18|
|METODO  DUMMY ................................................................................................................................................... 19|
|Validación  de Estructura ..................................................................................................................................... 19|
|Resultado de Salida....................................................................................................................................... 20|



**WebService - (wConsDepFiel) Consultas Depositario Fiel** Manual del desarrollador 


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0004-01.png)


## **<mark>ANTECEDENTES</mark>** 

## **<mark>INTRODUCCIÓN</mark>** 

## **OBJETIVO Y  ALCANCE** 

Presentar los lineamientos para el consumo del WS “wConsDepFiel” por parte del PSAD o Despachantes para informar las siguientes instancias  : 

1. Consulta de lista de legajos en estado ENDO entre dos fechas. 

2. Consulta del estado de un legajo. 

3. Consulta de legajos que se encuentran con pedido de documentación, recepción de documentación por parte de la aduana o con pedido de restitución. 

## **PRERREQUISITOS** 

Para poder invocar al WS, AFIP cuenta con otro WS de autenticación donde previamente deberá gestionar el ticket de Conexión con el cual será validado el ingreso al WS de  negocio. 

La información de cómo gestionar el ticket y los certificados correspondientes se encuentran en los siguientes link: 

- Consideraciones Generales: http://www.afip.gob.ar/ws/#wes 

- WSAA - WebService de Autenticación y Autorización: <u>http://www.afip.gob.ar/ws/#WSAA</u> 

Por cualquier consulta referida al proceso de Autenticación y Autorización de WS en el ambiente de homologación dirigir mail a la siguiente dirección de correo: <u>webservices@afip.gob.ar</u> 

Las tablas de referencia DFCOD_DESC, DFEST_DESC y DFPEDDOC_DESC se encuentran disponibles al usuario en el web service wGesTabRef, método ListaDescripcion. 

| 

Página **4** de **20** 

**WebService - (wConsDepFiel) Consultas Depositario Fiel** Manual del desarrollador 


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0005-01.png)


## **<mark>WS DE NEGOCIO</mark>** 

## **ESPECIFICACIONESDEL SERVICIO** 

|**Nombre**|wConsDepFiel.asm|x||||
|---|---|---|---|---|---|
|**NameSpace**<br>|ar.gov.afip.dia.servi<br>**Testing**|ciosWeb.wCons<br>https://testdia|DepFiel<br>.afip.gov.ar/Dia/Ws/wCon|sDepFiel/wConsD|epFiel.asmx|
|**Ubicación**|**Producción**|https://servicio|s3.arca.gob.ar/Dia/Ws/w|ConsDepFiel/wCo|nsDepFiel.asmx|
|||**Descripción**|Lista de Legajos en esta<br>que pasaron a ENDO e|do ENDO corresp<br>ntre dos fechas in|ondientes al PSAD y<br>g. por  parámetro|
||||**Parámetro**|**Descripción**|**Tipo**|
||PdLitEd|**Parámetros**<br>|argAutentica|Autenticación|Autenticacion|
||nsano|**de Entrada**|argInPndListaEndo||InPndListaEndo|
|||**Resultado**<br>**de Salida**|Estructura RtaPndLista|Endo||
|||**Descripción**|Devuelve el estado del|legajo ingresado|porparámetro|
||||**Parámetro**|**Descripción**|**Tipo**|
|||**Parámetros**<br>|argAutentica|Autenticación|Autenticacion|
||ListaEstado|**de Entrada**|argInListaEstado||InListaEstado|
|**Web**<br>||**Resultado**<br>**de Salida**|Estructura RtaListaEsta|do||
|**Methods**||**Descripción**|Retorna información so<br>de documentación o p|bre legajos con p<br>edido de restituci|edido o recepción<br>ón.|
||||**Parámetro**|**Descripción**|**Tipo**|
|||**Parámetros**|argAutentica|Autenticación|Autenticacion|
||ListaPedidoLegajo|**de Entrada**|argInListaPedidoLegajo||InListaPedidoLegajo|
|||**Resultado**<br>**de Salida**|Estructura RtaListaPedi|doLegajo||
||Dummy|**Descripción**|Devuelve el Estado de|Estructura||
|||**Resultado**<br>**de Salida**|Estructura WSDummyR|esponse||



| 

Página **5** de **20** 

**WebService - (wConsDepFiel) Consultas Depositario Fiel** Manual del desarrollador 


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0006-01.png)


## **DIAGRAMA DE CLASES** 


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0006-03.png)


| 

Página **6** de **20** 

**WebService - (wConsDepFiel) Consultas Depositario Fiel** Manual del desarrollador 


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0007-01.png)


## **PROPIEDADESDE  LA ESTRUCTURAAUTENTICACION** 

|PROPIEDAD|DESCRIPCION|TIPO|VALOR|OBLIGATORIEDAD|
|---|---|---|---|---|
|Cuit|Cuit del Agente|C(11)|Cuit del Agente de  Conexión|S|
|TipoAgente|Tipo de Agente|C(4)|DESP o PSAD según corresponda|S|
|UsuRol|Rol|C(14)|EXTE|S|
|Token|Token|-|Token devueltopor el  WsAA|S|
|Sign|Firma|-|Firma devueltopor el WsAA|S|



## **ERRORES / DESCRIPCIÓN, AUTENTICACIÓNDEL  USUARIO** 

Ante cualquier anomalía se retornara uno de los siguientes códigos de error 

|ID Validación|Código de error|Mensaje de error|
|---|---|---|
|Operación|7004|Error Interno.|
|Usuario|7005|Token vencido|
|Usuario|7006|Debe ingresar la firma|
|Usuario|7007|Debe ingresar el token|
|Usuario|7008|Token Inválido|
|Usuario|7013|El Servicio no se corresponde con el informado en el Token|
|Usuario|7014|Cuit con el que desea operar no informado|
|Usuario|6005|CUIT,CUIL y/o tipo de agente invalido para el  servicio|
|Usuario|6006|Rol invalido para el tipo de agente y el servicio   solicitado|
|Usuario|6003|Validación de conexión no coincide con opciones seleccionadas|



| 

Página **7** de **20** 

**WebService - (wConsDepFiel) Consultas Depositario Fiel** Manual del desarrollador 


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0008-01.png)


## **WEBMETHODS** 

### **PNDLISTAENDO** 

Retorna un listado de Legajos en estado ENDO correspondientes al PSAD y que pasaron a ENDO entre dos fechas ingresadas por  parámetro. 

```
<WebMethod(Description:="ListadelegajosENDOentredosfechas.")>_
PublicFunctionPndListaEndo(ByValargAutenticaAsAutenticacion,_
```

```
ByValargInPndListaEndoAsInPndListaEndo)_
```

```
AsRtaPndListaEndo
```

##### **Estructura de los Parámetros** 

```
<?xmlversion="1.0"encoding="utf-8"?>
<soap:Envelopexmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
<PndListaEndoxmlns="ar.gov.afip.dia.serviciosWeb.wConsDepFiel">
<argAutentica>
<Cuit>string</Cuit>
<TipoAgente>string</TipoAgente>
<Rol>string</Rol>
<Token>string</Token>
<Sign>string</Sign>
</argAutentica>
<argInPndListaEndo>
<cuitDeclarante>string</cuitDeclarante>
<codigoCarpeta>string</codigoCarpeta>
<fechaDesde>dateTime</fechaDesde>
<fechaHasta>dateTime</fechaHasta>
</argInPndListaEndo>
</PndListaEndo>
</soap:Body>
</soap:Envelope>
```

```
<?xmlversion="1.0"encoding="utf-8"?>
<soap:Envelopexmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
<PndListaEndoResponsexmlns="ar.gov.afip.dia.ServiciosWeb.wConsDepFiel">
<PndListaEndoResult>
<Recibo>
<CodErr>int</CodErr>
<DescErr>string</DescErr>
<DescAdicErr>string</DescAdicErr>
</Recibo>
<Legajos>
<Legajo>
```

| 

Página **8** de **20** 

**WebService - (wConsDepFiel) Consultas Depositario Fiel** Manual del desarrollador 


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0009-01.png)


```
<CuitDeclarante>string</CuitDeclarante>
<DescDeclarante>string</DescDeclarante>
<CuitIE>string</CuitIE>
<DescIE>string</DescIE>
<NroLegajo>string</NroLegajo>
<Codigo>string</Codigo>
<Ticket>string</Ticket>
<ImporteLiq>decimal</ImporteLiq>
<FechaOfic>dateTime</FechaOfic>
<FechaEndo>dateTime</FechaEndo>
<Sigea>string</Sigea>
<OptoCambioVia>string</OptoCambioVia>
<NroReferencia>string</NroReferencia>
</Legajo>
<Legajo>
<CuitDeclarante>string</CuitDeclarante>
<DescDeclarante>string</DescDeclarante>
<CuitIE>string</CuitIE>
<DescIE>string</DescIE>
<NroLegajo>string</NroLegajo>
<Codigo>string</Codigo>
<Ticket>string</Ticket>
<ImporteLiq>decimal</ImporteLiq>
<FechaOfic>dateTime</FechaOfic>
<FechaEndo>dateTime</FechaEndo>
<Sigea>string</Sigea>
<OptoCambioVia>string</OptoCambioVia>
<NroReferencia>string</NroReferencia>
</Legajo>
</Legajos>
</PndListaEndoResult>
</PndListaEndoResponse>
</soap:Body>
</soap:Envelope>
```

##### **Parámetros de entrada** 

|PARAMETRO|DESCRIPCIÓN|TIPO|
|---|---|---|
|argAutentica|Informaciónpara la  conexión.|Autenticacion|
|argInPndListaEndo|Parámetros específicos del método.|InPndListaEndo|



|||InPndList|aEndo||
|---|---|---|---|---|
|ATRIBUTO|DESCRIPCIÓN|TIPO<br>O|BLIGATORIEDAD|OBSERVACIONES|
|CuitDeclarante|CUIT del Declarante|C(11)|S||
|CódigoCarpeta|Código de carpeta|C(3)|S|“000” (Carpeta Completa)<br>“001”  (Documentación  Adicional)<br>“002” (Rectificativa B Total) “003”|
|||||(Rectificativa B Parcial) “004”|
|||||(Post-Libramiento)|
|||||“101” (Manifiesto general de|



| 

Página **9** de **20** 

Manual del desarrollador 

#### **WebService - (wConsDepFiel) Consultas Depositario Fiel** 


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0010-02.png)


|||||carga de importación)|
|---|---|---|---|---|
|FechaDesde|Fecha y Hora inicio de<br>consulta|DateTime|S||
|FechaHasta|Fecha y Hora fin de<br>consulta|DateTime|S||



##### **Resultado de Salida** 

||RtaPndListaEndo||
|---|---|---|
|ATRIBUTO|DESCRIPCIÓN|TIPO|
|Recibo||Recibo|
|Legajos|Arrayde legajos|Legajo()|



||Recibo||
|---|---|---|
|ATRIBUTO|DESCRIPCIÓN|TIPO|
|CodErr|Código de Error|N(4)|
|DescErr|Descripción del Error|C(255)|
|DescAdicErr|Descripción adicional|C(255)|



||Legajo||
|---|---|---|
|ATRIBUTO|DESCRIPCIÓN|TIPO|
|CuitDeclarante|CUIT del declarante|C(11)|
|DescDeclarante|Razón social del declarante|C(55)|
|CuitIE|CUIT del I/E|C(11)|
|DescIE|Razón  social  del importador/exportador|C(55)|
|NroLegajo|Id del Legajo|C(16)|
|Codigo|Código de carpeta, según tabla de<br>referencia DFCOD_DESC|C(3)|
|Ticket|Nro Ticket de Entrega|C(24)|
|ImporteLiq|Importe del codigo  520|N(18,2)|
|FechaOfic|Fecha de Oficialización|Datetime|
|FechaEndo|Fecha deEntrega|Datetime|
|Sigea|Número de SIGEA|C(36)|
|OptoCambioVia|“S” si fue seleccionado por el declarante por medio<br>del aplicativo de cambio de vía.<br>“N” si fue seleccionado automáticamente por<br>el sistema  de  Depositario Fiel.|C(1)|
|NroReferencia|Número de referencia|C(16)|



| 

Página **10** de **20** 

**WebService - (wConsDepFiel) Consultas Depositario Fiel** 

Manual del desarrollador 


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0011-02.png)


###### <u>Tabla  de Códigos de Error de validación de formatos y consistencia:</u> 

|Control|NroError|Mensaje de Error|
|---|---|---|
|OK Procesado|0|OK Procesado|
|Si falta algún atributo/Parametro  obligatorio|2|Error Atributo/Parametro: “xxxxx” Obligatorio|
|Si<br>no<br>corresponde<br>el<br>formato<br>del<br>atributo/Parametro|3|Error Atributo/Parametro: “xxxxx” Formato<br>Incorrecto|
|Valores posibles para el Parametro Código:<br>000 y 001|4|Error Parametro: “codigo” Valor incorrecto|
|Fecha desde debe ser menor o igual al día<br>de la fecha (sysdate)|5|Error Fecha Desde mayor a fecha del dia|
|Fecha hasta debe ser menor o igual al día<br>de la fecha (sysdate)|6|Error Fecha Hasta mayor a fecha del dia|
|Fecha Desde debe ser menor o igual a<br>Fecha Hasta|7|Error Fecha Desde mayor a Fecha Hasta.|



###### <u>Tabla  de Códigos de Error de validación de lógica denegocio:</u> 

|Control|NroError|Mensaje de Error|
|---|---|---|
|No existen legajos en estado ENDO entre las<br>fechas solicitadas (respuesta 1 de la|101|No existen legajos en estado ENDO entre las fechas<br>solicitadas|



### **LISTAESTADO** 

Retorna el estado del legajo ingresado por parámetro por el  usuario. 

```
<WebMethod(Description:="Devuelveelestadodellegajo.")>_
PublicFunctionListaEstado(ByValautenticaAsAutenticacion,_
```

```
ByValargInListaEstadoAsInListaEstado)_
```

```
AsRtaListaEstado
```

###### **Estructura de los Parámetros** 

```
<?xmlversion="1.0"encoding="utf-8"?>
<soap:Envelopexmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
```

```
<soap:Body>
```

```
<ListaEstadoxmlns="ar.gov.afip.dia.serviciosWeb.wConsDepFiel">
<argAutentica>
<Cuit>string</Cuit>
<TipoAgente>string</TipoAgente>
```

| 

Página **11** de **20** 

**WebService - (wConsDepFiel) Consultas Depositario Fiel** Manual del desarrollador 


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0012-01.png)


```
<Rol>string</Rol>
<Token>string</Token>
<Sign>string</Sign>
</argAutentica>
</argInListaEstado>
<codigoCarpeta>string</codigoCarpeta>
<nroLegajo>string</nroLegajo>
<Ticket>string</Ticket>
<Sigea>string</Sigea>
</argInListaEstado>
</ListaEstado>
</soap:Body>
</soap:Envelope>
```

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelopexmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
<ListaEstadoResponse xmlns="ar.gov.afip.dia.ServiciosWeb.wConsDepFiel">
<ListaEstadoResult>
<Recibo>
<CodErr>int</CodErr>
<DescErr>string</DescErr>
<DescAdicErr>string</DescAdicErr>
</Recibo>
<LegajoEstado>
<NroLegajo>string</NroLegajo>
<Codigo>string</Codigo>
<Estado>string</Estado>
<FechaVtoPSAD>dateTime</FechaVtoPSAD>
<FechaVtoDIGI>dateTime</FechaVtoDIGI>
<CuitIE>string</CuitIE>
<DescIE>string</DescIE>
```

```
<CuitDesp>string</CuitDesp>
<DescDesp>string</DescDesp>
<Sigea>string</Sigea>
</LegajoEstado>
</ListaEstadoResult>
</ListaEstadoResponse>
</soap:Body>
</soap:Envelope>
```

###### **Parámetros de entrada** 

|PARAMETRO|DESCRIPCIÓN|TIPO|
|---|---|---|
|argAutentica|Informaciónpara la conexión.|Autenticacion|
|argInListaEstado|Parámetros específicos del método.|InListaEstado|



| 

Página **12** de **20** 

**WebService - (wConsDepFiel) Consultas Depositario Fiel** Manual del desarrollador 


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0013-01.png)


||||InListaEstado||
|---|---|---|---|---|
|ATRIBUTO|DESCRIPCIÓN|TIPO|OBLIGATORIEDAD|OBSERVACIONES|
|codigoCarpeta|Codigo de carpeta|C(3)|S|“000” (Carpeta Completa)<br>“001”  (Documentación  Adicional)<br>“002” (Rectificativa B Total) “003”<br>(Rectificativa  B  Parcial) “004”<br>(Post-Libramiento)|
|nroLegajo|Id. del legajo|C(16)|S||
|Ticket|Nro del ticket|C(24)|Si<br>codigoCarpeta<>”000”<br>-> obligatorio<br>Si codigoCarpeta=”000”<br>-> optativo||
|Sigea|Número de SIGEA|C(36)|Si  codigoCarpeta<br>es “000” o “001” -><br>prohibido<br>Si codigoCarpeta es<br>“002”, “003” o “004” -><br>obligatorio|El tamaño del dato debe ser de 31<br>o 36, y tiene el siguiente formato:<br>-Cuando el código es de 31:<br>9999999999-999999999999999-9999<br>-Cuando el código es de 36:<br>9999999999-999999999999999-<br>9999/9999|



###### **Resultado de Salida** 

||RtaListaEstado||
|---|---|---|
|ATRIBUTO|Descripción|TIPO|
|Recibo||Recibo|
|LegajoEstado|Estado  del legajo|LegajoEstado|



||Recibo||
|---|---|---|
|ATRIBUTO|Descripción|TIPO|
|CodErr|Código de Error|N(4)|
|DescErr|Descripción del Error|C(255)|
|DescAdicErr|Descripción Adicional|C(255)|



| 

Página **13** de **20** 

**WebService - (wConsDepFiel) Consultas Depositario Fiel** 

Manual del desarrollador 


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0014-02.png)


||LegajoEstado||
|---|---|---|
|ATRIBUTO|Descripción|TIPO|
|NroLegajo|Id del Legajo|C(16)|
|Codigo|Código de carpeta, según tabla de<br>referencia DFCOD_DESC|C(3)|
|Estado|Código de estado|C(4)|
|FechaVtoPSAD|Fecha topepara el aviso del PSAD|Datetime|
|FechaVtoDIGI|Fecha topepara digitalizar|Datetime|
|CuitIE|CUIT del importador/exportador|C(11)|
|DescIE|Razón  social  del importador/exportador|C(55)|
|CuitDesp|CUIT del despachante|C(11)|
|DescDesp|Razón social del despachante|C(55)|
|Sigea|Número de SIGEA|C(36)|



###### <u>Tabla  de Códigos de Error de validación de formatos y consistencia:</u> 

|Control|NroError|Mensaje de Error|
|---|---|---|
|OK Procesado|0|OK Procesado|
|Si falta algún atributo/Parametro obligatorio|2|Error Atributo/Parametro: “xxxxx” Obligatorio|
|Si no corresponde el formato del|3|Error Atributo/Parametro: “xxxxx” Formato|
|atributo/Parametro||Incorrecto|
|Valores posibles para el Parametro Código:<br>000 y 001|4|Error Parametro: “codigo” Valor incorrecto|
|Si no informa ticket cuando el código de<br>carpeta es distinto a 000|5|Debe informar Ticket si el codigo de carpeta es<br>“xxxxx”|



###### <u>Tabla  de Códigos de Error de validación de lógica denegocio:</u> 

|Control|NroError|Mensaje de Error|
|---|---|---|
|Legajo  solicitado inexistente|101|Legajo  inexistente|
|Incongruencia entre PSADynro de legajo|102|Usted no es depositario fiel del legajo   informado|
|Incongruencia entre TicketySIGEA|103|Ticket no encontradopara sigea|



| 

Página **14** de **20** 

**WebService - (wConsDepFiel) Consultas Depositario Fiel** Manual del desarrollador 


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0015-01.png)


|||El SIGEA tiene un largo demasiado<br>extenso. El SIGEA tiene caracteres<br>prohibidos.<br>Debe exisitr al menos una "/" en el numero de<br>Sigea ingresado<br>Debe exisitr al menos dos "-" en el numero de<br>Sigea ingresado<br>No pueden existir dos o mas "/" en el numero<br>de Sigea ingresado|
|---|---|---|
|Validaciones de formato del  SIGEA|104|No pueden existir tres o mas "-" en el numero<br>de Sigea ingresado<br>Los separadores no estan ubicados correctamente<br>El area del Alcance no debe superar los<br>10 caracteres.|
|||El numero no debe superar los 10<br>caracteres. El anio no debe superar los 4<br>caracteres.<br>El anio ingresado no es valido.|
|||El alcance no debe superar los 4 caracteres.<br>~~Error en la conversion del numero de~~|
|Validación  del código de carpeta|105|Tipo de código de carpeta nopermitido|



| 

Página **15** de **20** 

**WebService - (wConsDepFiel) Consultas Depositario Fiel** Manual del desarrollador 


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0016-01.png)


### **LISTAPEDIDOLEGAJO** 

Retorna un listado con la información sobre aquellos legajos que se encuentren  con: 

- Pedido de documentación 

- Recepción de documentación (por parte de la aduana) 

- Pedido de Restitución 

```
<WebMethod(Description:="ListadelegajosestadoPELEyDELEentredosfechas.")>_
PublicFunctionListaPedidoLegajo(ByValargAutenticaAsAutenticacion,_
ByValargInListaPedidoLegajoAsInListaPedidoLegajo)_
```

```
AsRtaListaPedidoLegajo
```

La consulta se realizará por una de estas dos combinaciones: 

- <u>CUIT Declarante</u> 

Se mostrarán todos los legajos que posean Pedido de documentación, Recepción de Documentación o Pedido de Restitución en estado vigente para la combinación PSAD- Declarante. 

- <u>Fecha de pedido (Desde y Hasta)</u> 

Se mostrarán todos los legajos que posean Pedido de documentación, Recepción de documentación o Pedido de Restitución en estado vigente con fecha de estado dentro del periodo comprendido entre las fechas desde y hasta ingresadas por    parámetro. 

Si se informa el CUIT del Declarante no se deberá informar el rango de fechas y viceversa. 

##### **Estructura de los Parámetros** 

```
<?xmlversion="1.0"encoding="utf-8"?>
<soap:Envelopexmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
<ListaPedidoLegajoxmlns="ar.gov.afip.dia.serviciosWeb.wConsDepFiel">
<argAutentica>
<Cuit>string</Cuit>
<TipoAgente>string</TipoAgente>
<Rol>string</Rol>
<Token>string</Token>
<Sign>string</Sign>
</argAutentica>
<argInListaPedidoLegajo>
<CuitDeclarante>string</CuitDeclarante>
<FechaDesde>dateTime</FechaDesde>
<FechaHasta>dateTime</FechaHasta>
</argInListaPedidoLegajo>
</ListaPedidoLegajo>
</soap:Body>
</soap:Envelope>
```

| 

Página **16** de **20** 

**WebService - (wConsDepFiel) Consultas Depositario Fiel** Manual del desarrollador 


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0017-01.png)


```
<?xmlversion="1.0"encoding="utf-8"?>
<soap:Envelopexmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
<ListaPedidoLegajoResponsexmlns="ar.gov.afip.dia.ServiciosWeb.wConsDepFiel">
<ListaPedidoLegajoResult>
<Recibo>
<CodErr>int</CodErr>
<DescErr>string</DescErr>
<DescAdicErr>string</DescAdicErr>
</Recibo>
<LegajosEstadoDoc>
<LegajoEstadoDoc>
<CuitDeclarante>string</CuitDeclarante>
<CuitIE>string</CuitIE>
<NroLegajo>string</NroLegajo>
<Codigo>string</Codigo>
<EstadoLegajo>string</EstadoLegajo>
<Ticket>string</Ticket>
<EstadoPedido>string</EstadoPedido>
</LegajoEstadoDoc>
<LegajoEstadoDoc>
<CuitDeclarante>string</CuitDeclarante>
<CuitIE>string</CuitIE>
<NroLegajo>string</NroLegajo>
<Codigo>string</Codigo>
<EstadoLegajo>string</EstadoLegajo>
<Ticket>string</Ticket>
<EstadoPedido>string</EstadoPedido>
</LegajoEstadoDoc>
</LegajosEstadoDoc>
</ListaPedidoLegajoResult>
</ListaPedidoLegajoResponse>
</soap:Body>
</soap:Envelope>
```

##### **Parámetros de entrada** 

|PARAMETRO|DESCRIPCIÓN|TIPO|
|---|---|---|
|argAutentica|Informaciónpara la  conexión.|Autenticacion|
|argInListaPedidoLegajo|Parámetros específicos del método.|InListaPedidoLegajo|



|ATRIBUTO|DESCRIPCIÓN|InListaPedidoLegajo<br>TIPO<br>OBLIG.|OBSERVACIONES|
|---|---|---|---|
|CuitDeclarante|Cuit  del Declarante|C(11)<br>N|Obligatorio si no se informan<br>FechaDesde  y FechaHasta.<br>Prohibido en caso contrario.|



| 

Página **17** de **20** 

**WebService - (wConsDepFiel) Consultas Depositario Fiel** Manual del desarrollador 


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0018-01.png)


|FechaDesde|Fecha y Hora inicio de<br>consulta|DateTime|N|Obligatorio si no se informa<br>CuitDeclarante.<br>Prohibido en caso contrario.|
|---|---|---|---|---|
|FechaHasta|Fecha y Hora fin de<br>consulta|DateTime|N|Obligatorio si no se informa<br>CuitDeclarante.<br>Prohibido en caso contrario.|



##### **Resultado de Salida** 

||RtaPndListaEndo||
|---|---|---|
|ATRIBUTO|DESCRIPCIÓN|TIPO|
|Recibo||Recibo|
|LegajosEstadoDoc|Arrayde legajos|LegajoEstadoDoc()|



||Recibo||
|---|---|---|
|ATRIBUTO|DESCRIPCIÓN|TIPO|
|CodErr|Código de Error|N(4)|
|DescErr|Descripción del Error|C(255)|
|DescAdicErr|Descripción adicional|C(255)|



||LegajoEstadoDoc||
|---|---|---|
|ATRIBUTO|DESCRIPCIÓN|TIPO|
|CuitDeclarante|CUIT del declarante|C(11)|
|CuitIE|CUIT del Importador/Exportador|C(11)|
|NroLegajo|Id del Legajo|C(16)|
|Codigo|Según tabla de referencia DFCOD_DESC|C(3)|
|EstadoLegajo|Código de estado del legajo, según tabla de<br>referencia DFEST_DESC|C(4)|
|Ticket|Nro Ticket de Entrega|C(24)|
|EstadoPedido|Código de estado del pedido, según tabla de<br>referencia  DFPEDDOC_DESC|C(2)|



###### <u>Tabla  de Códigos de Error de validación de formatos y consistencia:</u> 

|Control|NroError|Mensaje de Error|
|---|---|---|
|OK Procesado|0|OK Procesado|
|Si falta algún atributo/Parámetro  obligatorio|2|Error Atributo/Parametro: “xxxxx” Obligatorio|



Página **18** de **20** 

**WebService - (wConsDepFiel) Consultas Depositario Fiel** Manual del desarrollador 


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0019-01.png)


|Si no corresponde el formato del<br>atributo/Parámetro|3|Error Atributo/Parametro: “xxxxx” Formato<br>Incorrecto|
|---|---|---|
|Fecha desde debe ser menor o igual al día de<br>la fecha (sysdate)|4|Error Fecha Desde mayor a fecha del dia|
|Fecha hasta debe ser menor o igual al día de<br>la fecha(sysdate)|5|Error Fecha Hasta mayor a fecha del dia|
|Fecha Desde debe ser menor o igual a Fecha<br>Hasta|6|Error Fecha Desde mayor a Fecha Hasta.|
|Ingreso del Cuit Declarante ó un Rango de<br>Fechas.|7|Debe ingresar el CUIT del Declarante ó un<br>Rango de Fecha.|



###### <u>Tabla  de Códigos de Error de validación de lógica denegocio:</u> 

|Control|NroError|Mensaje de Error|
|---|---|---|
|No existen registros para los|101|No existen registros para los|
|parámetros informados.||parámetros informados.|



### **METODO  DUMMY** 

###### **Validación  de Estructura** 

- `[Visual Basic]` 

- `Public Function Dummy() As` <u>`WsDummyResponse`</u> 

Método Dummy para verificación de   funcionamiento. 

A través del WebMethod Dummy se accede a la verificación del funcionamiento de la infraestructura con respecto a : 

- Servidor de Aplicación. 

- Servidor de Ticket. 

- Servidor de Base de Datos. 

El WebMethod devolverá en cada caso un “OK” si es correcto o un “NO” en caso contrario. 

Página **19** de **20** 

**WebService - (wConsDepFiel) Consultas Depositario Fiel** Manual del desarrollador 


![](images/documentos__Manual-Desarrollador-wConsDepFiel.pdf-0020-01.png)


##### **Resultado de Salida** 

```
<?xmlversion="1.0"encoding="utf-8"?>
<soap:Envelopexmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
<DummyResponsexmlns="ar.gov.afip.dia.serviciosweb.wConsDepFiel">
<DummyResult>
<appserver>string</appserver>
<dbserver>string</dbserver>
<authserver>string</authserver>
</DummyResult>
</DummyResponse>
</soap:Body>
</soap:Envelope>
```

Estructura WsDummyResponse (Resultado de llamada al WebMethod) 

|ATRIBUTO|DESCRIPCION|TIPO|
|---|---|---|
|Appserver|Resp. Servidor de Aplicación.|C(2)|
|Dbserver|Resp. Servidor de Base de Datos.|C(2)|
|Authserver|Resp. Servidor de Ticket|C(2)|



Página **20** de **20** 

