---
source_pdf: documentos__ManualDesaDigDepFiel.pdf
pages: 20
---

> **Fuente original:** [documentos__ManualDesaDigDepFiel.pdf](../../assets/pdf/documentos__ManualDesaDigDepFiel.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/documentos__ManualDesaDigDepFiel.pdf-0001-00.png)


**Manual del Desarrollador Webservice wDigDepFiel** 

## **Historial de modificaciones** 

|**Ver**|**Fecha**|**Edición**|**Descripción**|
|---|---|---|---|
|1.0|17/12/2009|agimenez|Versión inicial del documento|
|1.1|11/07/2011|jrojas|Incorporación del campo de SIGEA|
|1.2|21/09/2011|jrojas|Modificaciones por Depositario Fiel Tercera Etapa|
|1.3|03/12/2013|jrojas|Nuevos parámetros AvisoRecepAcept|
|1.4|19/12/2013|jrojas|Actualización de información de plazo Aviso Digitalización|
|1,5|14/02/2014|jrojas|Modificaciones por información anticipada|
|1.6|01/07/2014|jrojas|Agregado del código 100|



## **Contenido** 

|**ANTECEDENTES**..........................................................................................................................................................................**4**|
|---|
|**INTRODUCCIÓN**...........................................................................................................................................................................**4**|
|OBJETIVOYALCANCE.......................................................................................................................................................................................................................................................4|
|PRERREQUISITOS..................................................................................................................................................................................................................................................................4|
|**WSDE NEGOCIO**...........................................................................................................................................................................**5**|
|ESPECIFICACIONESDELSERVICIO.....................................................................................................................................................................................................................5|
|DIAGRAMADECLASES....................................................................................................................................................................................................................................................7|
|PROPIEDADESDELAESTRUCTURAAUTENTICACION.................................................................................................................................................................7|
|ERRORES/ DESCRIPCION, AUTENTICACIONDELUSUARIO...............................................................................................................................................7|
|FUNCIONALIDAD...................................................................................................................................................................................................................................................................8|
|WEBMETHODS.......................................................................................................................................................................................................................................................................11|
|_AvisoRecepAcept_...................................................................................................................................................................._11_|
|Estructura delos Parámetros................................................................................................................................................................11|
|ParametrosdeEntrada.....................................................................................................................................................................12|
|ResultadodeSalida.........................................................................................................................................................................13|
|_AvisoDigit_.............................................................................................................................................................................._15_|
|Estructura delos Parámetros................................................................................................................................................................15|
|ParametrosdeEntrada.....................................................................................................................................................................16|
|EstructuraFamilia...........................................................................................................................................................................17|
|ResultadodeSalida.........................................................................................................................................................................17|
|_Dummy_..................................................................................................................................................................................._20_|



# **<mark>ANTECEDENTES</mark>** 

Resolución General Nro. 2.570 

# **<mark>INTRODUCCIÓN</mark>** 

## **<u>OBJETIVO Y  ALCANCE</u>** 

Presentar los lineamientos para el consumo del WS “wDigDepFiel” por parte del PSAD o Despachantes para informar las siguientes instancias : 

1. Aviso de recepción y aceptación de digitalización de Documentos (Solo para PSAD) 

2. Aviso de digitalización. 

## **<u>PRERREQUISITOS:</u>** 

Para poder invocar al WS, AFIP cuenta con otro WS de autenticación donde previamente deberá gestionar el ticket de Conexión con el cual será validado el ingreso al WS de negocio. 

La información de cómo gestionar el ticket y los certificados correspondientes se encuentran en los siguientes link: 

- Consideraciones Generales: http://www.afip.gob.ar/ws/#wes 

- WSAA - WebService de Autenticación y Autorización: http://www.afip.gob.ar/ws/#WSAA 

Por cualquier consulta referida al proceso de Autenticación y Autorización de WS en el ambiente de homologación dirigir mail a la siguiente dirección de correo: webservices@afip.gob.ar 

# **<mark>WS DE NEGOCIO</mark>** 

## **ESPECIFICACIONES DEL SERVICIO** 

|Nombre|wDigDepFiel.asmx|||||
|---|---|---|---|---|---|
|NameSpace|ar.gov.afip.dia.serv|iciosWeb.wDig|DepFiel|||
||Testing<br>|<sup>https://testdia.</sup>|<sup>afip.gov.ar/Dia/Ws/</sup>|<sup>wDigDepFiel/wDigDepFiel.asmx</sup>||
|Ubiió||||||
|cacn|Producción<br>|<sup>https://servicio</sup>|<sup>s3.arca.gob.ar/Dia</sup>|<sup>/Ws/wDigDepFiel/wDigDepFiel.asmx</sup>||
|WebMethods||Descripción|Aviso de Recepci|ón y Aceptación de digitalización de la|documentacion|
||AvisoRecepAcep|Parámetros|Parámetro|Descripción|Tipo|
||t|<br>de Entrada|Autentica|Autenticación|Autenticación|




![](images/documentos__ManualDesaDigDepFiel.pdf-0005-00.png)


||nroLegajo|Nro. de Legajo|String|
|---|---|---|---|
||cuitDeclarante|Cuit del Declarante|String|
||cuitPSAD|Cuit del PSAD|String|
||cuitIE|Cuit IE|String|
||codigo|codigo|String|
||fechaHoraAcept|Fecha y Hora de Aceptación|DateTime|
||ticket|Ticket|String|
||sigea|Identificador SIGEA|String|
||nroGuia|Número de guía|String|
||fechaGeneracion|Fecha de Generación|DateTime|
||indLugarFisico|Indicador de lugar físico|String|
||idEnvio|Nro. de identificación del envío|String|
||fechaDespacho|Fecha de despacho|DateTime|
||cantFojas|Cantidad de Fojas|Integer|
||NroReferencia|Número de referencia|String|
||hashing|Hashing|String|
|Resultado de<br>Salida|Estructura Recibo|||
|AvisoDigit<br>Descripción|Aviso de Digitalizaci|ón culminada.||
||Parámetro|Descripción|Tipo|
||autentica|Autenticación|Autenticación|
||nroLegajo|Nro. de Legajo|String|
||cuitDeclarante|Cuit del Declarante|String|
||cuitPSAD|Cuit del PSAD|String|
||cuitIE|Cuit Importador / Exportador|String|
||cuitATA|Cuit ATA|String|
||codigo|Código|String|
||url|Url de Ubicación|String|
||familias|Grupo de Familias|Familia|
||ticket|Ticket|String|
||hashing|Hashing|String|
||cantidadTotal|Cantidad Total|Integer|
|Parámetros|sigea|Identificador SIGEA|String|
|<br>de Entrada|NroReferencia|Número de Referencia|String|
|Resultado de|Estructura Recibo|||
|Salida||||
|Dummy<br>Descripción|Devuelve el Estado d|e Estructura||
|Resultado de<br>Salida|Estructura WSDumm|yResponse||



## **DIAGRAMA DE CLASES** 


![](images/documentos__ManualDesaDigDepFiel.pdf-0006-01.png)


## **PROPIEDADES DE LA ESTRUCTURA AUTENTICACION** 

|**PROPIEDAD**|**DESCRIPCION**|**TIPO**|**VALOR**|**OBLIGATORIEDAD**|
|---|---|---|---|---|
|Cuit|Cuit del Agente|C(11)|Cuit del Agente de Conexión|S|
|TipoAgente|Tipo de Agente|C(4)|DESP o PSAD según corresponda|S|
|UsuRol|Rol|C(4)|EXTE|S|
|Token|Token|-|Token devueltopor el WsAA|S|
|Sign|Firma|-|Firma devueltopor el WsAA|S|



## **ERRORES / DESCRIPCION, AUTENTICACION DEL USUARIO** 

Ante cualquier anomalía se retornara uno de los siguientes códigos de error 

|**ID Validación**|**Código**<br>**de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Operación|7004|Error Interno.|
|Usuario|7005|Token vencido|
|Usuario|7006|Debe ingresar la firma|
|Usuario|7007|Debe ingresar el token|
|Usuario|7008|Token Inválido|
|Usuario|7013|El Servicio no se corresponde con el informado en el Token|
|Usuario|7014|Cuit con el que desea operar no informado|
|Usuario|6005|CUIT,CUIL y/o tipo de agente invalido para el servicio|
|Usuario|6006|Rol invalido para el tipo de agente y el servicio solicitado|
|Usuario|6003|Validacion de conexion no coincide con opciones seleccionadas|



## **<u>FUNCIONALIDAD</u>** 

#### **Aviso de recepción y aceptación por parte del PSAD** 

Una vez retirado el legajo de la declaración, el declarante podrá entregarla al “PSAD” para su digitalización. El “PSAD” contratado deberá informar a este Organismo que ha recibido la documentación, a tales efectos la aplicación “Cliente” accede al WebMethod AVISORECEPACEPT informando que recibió y acepta digitalizar la documentación recibida. 

La aplicación cliente invocará los siguientes parámetros: 

- nroLegajo que corresponderá a un nro. de declaración detallada o un número de referencia 

   - Formato de la declaración detallada: AABBBCCCCDDDDDDE (Año-AduanaSubrégimenNro.secuencial-Dig.verificador) 

   - Formato del número de referencia: AAAABBCCCCCCCCCD (Año-Vía-Nro.SecuencialDíg.verificador) 

- cuitPSAD que corresponderá al nro. de cuit del PSAD que acepta digitalizar; 

- cuitDeclarante que corresponderá al nro. de CUIT del declarante del legajo o del ATA MT; • 

      - cuitIE que corresponderá al nro. de cuit del Importador/Exportador del legajo; 

- Código donde se indicará: 

   - 000: para carpeta completa, 

   - 001: para documentación adicional, 

   - 002: para rectificativa B total, 

   - 003: para rectificativa B parcial, 

   - 004: para post-libramiento, 

   - 100: para manifiesto general de carga de importación (archivo PDF), 

   - 101: para manifiesto general de carga de importación (físico); 

- fechaHoraAcept que será la fecha y hora de aceptación del legajo/documentación adicional; 

- Ticket que corresponderá al nro de ticket con el que se hizo entrega la documentación adicional, éste último no se informará en el caso de carpeta completa, las rectificativas y el post-libramiento, tampoco se informará para el manifiesto general de caga de importación; 

- sigea que corresponde al número del documento , que no se informará para los códigos 000, 001, 100 y 101. El tamaño de este dato es de 31 o 36 caracteres, siendo su formato elsiguiente: 

   - 9999999999-999999999999999-9999 (31 posiciones) 

   - 9999999999-999999999999999-9999/9999 (36 posiciones) 

- nroGuia que corresponde al número que la aplicación propia de cada prestador le haya asignado a la solicitud de digitalización que el declarante efectúa; 

- fechaGeneracion corresponde a la fecha de generación de la guía; 

- indLugarFisico es el lugar físico donde se produjo la recepción/archivo. 

   - Si es un aviso de recepción se ha previsto la siguiente codificación: 

   - R1: Retirado en el domicilio del declarante por el PSAD, 

   - R2: Retirado en el domicilio del declarante por el proveedor de traslado de documentación, 

   - R3: Recibido en la sucursal del proveedor de traslado de la 

- documentación, ▪ R4: Recibido en la oficina del PSAD ◦ Si es un aviso de 

archivo: 

   - A1: Archivado en el domicilio declarado en el Sistema Registral como “Archivo de Documentación Aduanera” 

- idEnvio que será informado cuando hubo intervención de un proveedor de traslado de documentación; 

- 

   - fechaDespacho que será informado cuando se informe identificador de envío; 

- cantFojas es en general optativo, sólo es obligatorio cuando se trate de un aviso de recepción de un Manifiesto General de carga de importación y en otros documentos a determinar en próximas etapas; 

- nroReferencia en esta primera etapa solo admite nulos, este parámetro tendrá relevancia en etapas posteriores; 

- hashing por la totalidad de la información digitalizada, obligatorio para el código 100 y prohibido para los demás. 

#### **Aviso de digitalización** 

Una vez retirado el legajo de la declaración, el declarante -dentro del plazo de CINCO (5) días hábiles siguientes al de su recepción- procederá a digitalizar la documentación en caso de auto-archivo o entregarla al “PSAD” cuando haya informado tal situación a la oficialización. En este último supuesto, el “PSAD” contratado deberá digitalizarla dentro del plazo de CINCO (5) días hábiles posteriores al del aviso de recepción y aceptación. Este plazo puede diferir de acuerdo al tipo de documento a digitalizar. 

La aplicación “Cliente” accede al WebMethod AvisoDigit informando que digitalizó la documentación previamente aceptada. Invocará los siguientes parámetros: 

- nroLegajo que corresponderá a un nro. de declaración detallada o un número de referencia 

   - Formato de la declaración detallada: AABBBCCCCDDDDDDE (Año-AduanaSubrégimenNro.Secuencial-Dig.Verificador) 

   - Formato del número de referencia: AAAABBCCCCCCCCCD (Año-Vía-Nro.SecuencialDig.Verificador) 

- cuitDeclarante que corresponderá a un nro. de CUIT del declarante del legajo o del ATA MT; 

- cuitPSAD que corresponderá al nro. de CUIT del PSAD que está digitalizando; 

- cuitIE que corresponderá al nro. de CUIT del Importador/Exportador; 

- cuitATA que corresponderá al nro. de CUIT del ATA sólo de existir; 

- Código donde se indicará: 

   - 000: para carpeta completa, 

◦ 001: para documentación adicional, 

**WebService MANUAL DEL DESARROLLADOR** 

**Digitalizacion Depositario Fiel (wDigDepFiel)** 


![](images/documentos__ManualDesaDigDepFiel.pdf-0010-02.png)


   - 002: para rectificativa B total, 

   - 003: para rectificativa B parcial, 

   - 004: para post-libramiento, 

   - 100: para manifiesto general de carga de importación (archivo PDF), 

   - 101: para manifiesto general de carga de importación (físico); 

- url de Ubicación del Documento; 

- 

   - Familias, con estas consideraciones: 

   - para los códigos 000 / 002 / 003 debe informar cada una de las Familias (01,02,03,04,05), 

   - para el código 001 se informará solamente una Familia, 

   - para los códigos 004 / 100 no corresponde informar Familias, 

   - para el código 101 solo se pueden informar las Familias 01 y 02; 

- ticket con el que se hizo entrega la documentación adicional; 

- 

- 

   - hashing por la totalidad de la información digitalizada; 

   - cantidad total que será el total de digitalizaciones para el legajo-código; 

- sigea que corresponde al número del documento SIGEA, que no se informará para los códigos 000 y 001. El tamaño de este dato es de 31 o 36 caracteres, siendo su formato el siguiente: 

- 

- 

- 

- 9999999999-999999999999999-9999 (31 posiciones) 

- 9999999999-999999999999999-9999/9999 (36 posiciones) 

- nroReferencia en esta primera etapa solo admite nulos; tendrá relevancia en etapas posteriores. 

Una vez invocado este método, la documentación pasará a estado DIGItalizado y se enviará al declarante un mensaje por e-ventanilla informando esta situación. 

No se pueden hacer avisos de digitalización en envíos parciales. La digitalización debe ser por la totalidad del paquete a digitalizar. 

Posteriormente a la digitalización de la carpeta completa, se podrán recibir digitalizaciones de documentación adicional (código 001) indicando el ticket de entrega que la identifica. 

## **<u>WEBMETHODS</u>** 

### **AVISORECEPACEPT** 

Recibe los datos inherentes a la recepción y aceptación del Legajo de documentación por parte del PSAD 

Página 10 de 

**MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesaDigDepFiel.pdf-0011-01.png)


###### **WebService** 

###### **Digitalizacion Depositario Fiel (wDigDepFiel)** 

```
<WebMethodAttribute(Description := "Aviso de recepcion y aceptacion.")>
Public Function AvisoRecepAcept(ByVal autentica As Autenticacion, _
ByVal nroLegajo As String, _
ByVal cuitDeclarante As String,
_ ByVal cuitPSAD As String, _
ByVal cuitIE As String, _
ByVal codigo As String, _
ByVal fechaHoraAcept As Date, _
ByVal codigo As String, _
ByVal sigea As String, _
ByVal nroGuia As String, _
ByVal fechaGeneracion As Date, _
ByVal indLugarFisico As String,
_ ByVal idEnvio As String, _
ByVal fechaDespacho As Date, _
ByVal cantFojas As Integer, _
ByVal nroReferencia As String, _
ByVal hashing As String)
As Recibo
```

#### **Estructura de los Parámetros** 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
<AvisoRecepAcept xmlns="ar.gov.afip.dia.serviciosweb.wDigDepFiel">
<autentica>
<Cuit>string</Cuit>
<TipoAgente>string</TipoAgente>
<Rol>string</Rol>
<Token>string</Token>
<Sign>string</Sign>
</autentica>
<nroLegajo>string</nroLegajo>
<cuitDeclarante>string</cuitDeclarante>
<cuitPSAD>string</cuitPSAD>
<cuitIE>string</cuitIE>
<codigo>string</codigo>
<fechaHoraAcept>dateTime</fechaHoraAcept>
<ticket>string</ticket>
<sigea>string</sigea>
<nroGuia>string</nroGuia>
<fechaGeneracion>dateTime</fechaGeneracion>
<indLugarFisico>string</indLugarFisico>
<idEnvio>string</idEnvio>
<fechaDespacho>dateTime</fechaDespacho>
<cantFojas>integer</cantFojas>
<nroReferencia>string</nroReferencia>
<hashing>string</hashing>
</AvisoRecepAcept>
</soap:Body>
</soap:Envelope>
```

#### **Parametros de Entrada** 

**PARAMETRO DESCRIPCIÓN TIPO OBLIGATORIO OBSERVACIONES** 

Página 11 de 


![](images/documentos__ManualDesaDigDepFiel.pdf-0012-00.png)


###### **WebService MANUAL DEL DESARROLLADOR** 

###### **Digitalizacion Depositario Fiel (wDigDepFiel)** 

|nroLegajo|Nro de Legajo|C(16)|S|Siempre de 16 caracteres y<br>representa un nro de Declaración<br>detallada o un nro de Referencia.|
|---|---|---|---|---|
|cuitDeclarante|CUIT del Declarante o<br>del ATA MT|C(11)|S||
|cuitPSAD|Cuit del PSAD|C(11)|S||
|cuitIE|Cuit del<br>Importador/Exportador|C(11)|Prohibido<br>para los<br>códigos 100,<br>101;<br>obligatorio<br>para los<br>demás||
|Código|Codigo|C(3)|S|“000” (Carpeta Completa)<br>“001” (Documentación Adicional)<br>“002” (Rectificación B Total) “003”<br>(Rectificación B Parcial) “004”<br>(Post-Libramiento)<br>“100” (Manifiesto general de carga de<br>importación PDF)<br>“101” (Manifiesto general de carga de<br>importación físico)|
|fechaHoraAcept|Fecha y Hora de<br>Aceptación del Legajo<br>Informado|DateTime|S|La fecha debe ser mayor al<br>02/08/2009|
|Ticket|Numero de ticket|C(24)|Obligatorio<br>para el<br>código 001;<br>prohibido<br>para los<br>demás.|Las primeras 4 posiciones<br>corresponden al año y las siguientes<br>al número de secuencia. El año debe<br>ser mayor o igual al “2009” y el<br>número de secuencia debe ser<br>completados con ceros a la izquierda|
|sigea|Número de SIGEA|C(36)|Obligatorio,<br>excepto para<br>los códigos<br>000, 001,<br>100, 101<br>donde es<br>prohibido.|El tamaño del dato debe ser de 31 o<br>36, y tiene el siguiente formato:<br>-Cuando el código es de 31:<br>_9999999999-999999999999999-9999_-<br>Cuando el código es de 36:<br>_9999999999-_<br>_9999999999999999999/9999_|
|nroGuia|Número de Guía|C(30)|S||
|fechaGeneracion|Fecha de Generación|DateTime|S||
|indLugarFisico|Indicador de Lugar|C(2)|S|“R1”(Retirado en domicilio del|



Página 12 de 


![](images/documentos__ManualDesaDigDepFiel.pdf-0013-00.png)


###### **WebService MANUAL DEL DESARROLLADOR** 

###### **Digitalizacion Depositario Fiel (wDigDepFiel)** 

||Físico|||declarante por el PSAD)<br>“R2” (Retirado en domicilio decla. por<br>el proveedor)<br>“R3” (Recibido en suc. del proveedor<br>de traslado)<br>“R4” (Recibido en la oficina del<br>PSAD)<br>“A1” (Archivado en domicilio del<br>Sistema Registral)|
|---|---|---|---|---|
|idEnvio|Número de<br>identificación del envío|C(30)|N||
|fechaDespacho|Fecha de despacho|DateTime|N|Se entiende fecha nula cuando sea<br>igual a la fecha mínima 01/01/01<br>00:00|
|cantFojas|Cantidad de Fojas|N(4)|Obligatorio<br>para los<br>códigos 100,<br>101|Valores posibles: 0 a 9999|
|nroReferencia|Número de Referencia|C(16)|Prohibido|Dato incorporado para futuras etapas|
|hashing|Hashing|C(40)|Obligatorio<br>para el<br>código 100 y<br>prohibido<br>para los<br>demás|Hashing<br>por<br>la<br>totalidad<br>de<br>la<br>información digitalizada.<br>Se deberá utilizar para el cálculo del<br>hash, el algoritmo SHA-1 (160 bits),<br>que generará una suma control de 40<br>dígitos alfanuméricos.<br>Se podrán utilizar herramientas<br>licenciadas, de desarrollo propio, o<br>del tipo Open Source, como por<br>ejemplo:<br>- MD5/SHA1 Checker<br>- FsumFronend<br>(http://fsumfe.sourceforge.net/)<br>Estas herramientas permiten<br>seleccionar un archivo o texto<br>específico, generando la suma<br>control como archivo o texto de<br>salida.|



#### **Resultado de Salida** 

|**ATRIBUTO**|**`Descripción`**|**TIPO**||
|---|---|---|---|
|codError|Código de Error|N(4)||
|descError|Descripción del Error|C(255)||
|Tabla   de Códigos|de Error   de validación|de formatos   y c|onsistencia:|
||**`Control`**|**`NroError`**|**`Mensaje de Error`**|
|OK Procesado||0|OK Procesado|
|El cuit del PSAD in<br>mismo que está inv|formado, debe ser el<br>ocando el WSE.|1|PSAD incorrecto|
|Si falta algún atribu|to/Parametro obligatorio|2|Error Atributo/Parametro: “xxxxx” Obligatorio|



Página 13 de 


![](images/documentos__ManualDesaDigDepFiel.pdf-0014-00.png)


###### **WebService** 

###### **MANUAL DEL DESARROLLADOR** 

###### **Digitalizacion Depositario Fiel (wDigDepFiel)** 

|Si no corresponde el formato del<br>atributo/Parametro|3|Error Atributo/Parametro: “xxxxx” Formato<br>Incorrecto|
|---|---|---|
|Valores posibles para el Parametro Código:<br>000, 001, 002, 003, 004|4|Error Parametro: “codigo” Valor incorrecto|
|Si el codigo es “001” el ticket no debe ser<br>nulo.<br>Si el codigo es distinto a “001” el ticket no<br>debe informarse|5|Error Parametro: “ticket” Valor incorrecto|
|Si se informa algún atributo/Parámetro<br>prohibido|6|Error Atributo/Parametro: “xxxxx” Prohibido|
|Si se informa algún valor fuera del rango<br>permitido|7|Error Atributo/Parametro “xxxxx”: rango entre<br>“xxxx” y “xxxx”|
|Tabla   de Códigos   de Error   de validación   de|lógica   de n|egocio:|
|**`Control`**|**`NroError`**|**`Mensaje de Error`**|
|Nro de Legajo existente|101|Nro de Legajo:”xxxxxxxxxxxxxxxx” inválido|
|Si el codigo es 000 el Legajo debe estar en<br>estado ENDO|102|Estado del Legajo:”xxxxxxxxxxxxxxxx” inválido|
|Que el Legajo se archive por PSAD|103|Transmisión no autorizada por esta VIA.<br>Legajo:”xxxxxxxxxxxxxxxx”|
|Si el Código es 001, el legajo asociado con<br>el código 000 (la carpeta completa), debe<br>existir en estado ENDO o superior.|104|Transmisión no autorizada.<br>Legajo:”xxxxxxxxxxxxxxxx” no digitalizado|
|Si el Código es 001, el ticket informado debe<br>existir en estado ENDO y el numero de ticket<br>debe estar asociado al legajo|105|Documento inexistente o en estado inválido para<br>Legajo:”xxxxxxxxxxxxxxxx”|
|El CUIT del declarante debe ser el declarante<br>del Legajo|106|Declarante inválido para<br>Legajo:”xxxxxxxxxxxxxxxx”|
|Si no es un legajo correspondiente al lote del<br>03/08/09 al 06/02/2010 inclusive, El Legajo<br>debe tener el PSAD informado asociado.|107|Declarante PSAD inválido<br>Legajo:”xxxxxxxxxxxxxxxx”|
|El CUIT del I/E debe ser el I/E del Legajo|108|El Legajo:”xxxxxxxxxxxxxxxx” no se corresponde<br>con el importador/exportador informado|
|Legajo/Ticket deben existir y estar asociados|109|TICKET (Dupla Legajo-Ticket inexistente).|
|Legajo Duplicado|111|“XXXXXXX” Legajo Duplicado.|
|Error no contemplado|112|Si existe un error no contemplado. Lo informa y<br>muestra mensaje para su posible seguimiento.|
|Legajo/Ticket duplicado|113|Legajo y Ticket existen duplicados para un<br>registro valido igual a “S”|



### **AVISODIGIT** 

Recibe los datos inherentes a la Digitalización del Legajo de documentación por parte del PSAD o Despachante. 

Página 14 de 

**MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesaDigDepFiel.pdf-0015-01.png)


###### **WebService** 

###### **Digitalizacion Depositario Fiel (wDigDepFiel)** 

```
<WebMethodAttribute(Description := "Aviso de digitalizacion.")> Public Function
AvisoDigit(ByVal autentica As Autenticacion, _
ByVal nroLegajo As String, _ ByVal cuitDeclarante As String, _ ByVal cuitPSAD
As String, _ ByVal cuitIE As String, _
ByVal cuitATA As String, _ ByVal codigo As String, _ ByVal url As String, _
ByVal familias As Familia(), _ ByVal ticket As String, _ ByVal hashing As
String, _
ByVal cantidadTotal As Integer, _ ByVal sigea As String, _
ByVal nroReferencia As String)
As Recibo
```

#### **Estructura de los Parámetros** 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
<AvisoDigit xmlns="ar.gov.afip.dia.serviciosweb.wDigDepFiel">
<autentica>
<Cuit>string</Cuit>
<TipoAgente>string</TipoAgente>
<Rol>string</Rol>
<Token>string</Token>
<Sign>string</Sign>
</autentica>
<nroLegajo>string</nroLegajo>
<cuitDeclarante>string</cuitDeclarante>
<cuitPSAD>string</cuitPSAD>
<cuitIE>string</cuitIE>
<cuitATA>string</cuitATA>
<codigo>string</codigo>
<url>string</url>
<familias>
<Familia>
<codigo>string</codigo>
<cantidad>int</cantidad>
</Familia>
<Familia>
<codigo>string</codigo>
<cantidad>int</cantidad>
</Familia>
</familias>
<ticket>string</ticket>
<hashing>string</hashing>
<cantidadTotal>int</cantidadTotal>
<sigea>string</sigea>
<nroReferencia>string</nroReferencia>
</AvisoDigit>
</soap:Body>
</soap:Envelope>
```

Página 15 de 


![](images/documentos__ManualDesaDigDepFiel.pdf-0016-00.png)


###### **WebService MANUAL DEL DESARROLLADOR** 

###### **Digitalizacion Depositario Fiel (wDigDepFiel)** 

#### **Parametros de Entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|**OBLIGATORIEDAD**|**OBSERVACIONES**|
|---|---|---|---|---|
|nroLegajo|Nro de Legajo|C(16)|S|Siempre de 16 caracteres y<br>representa un nro de Declaración<br>detallada o un nro de Referencia|
|cuitDeclarante|Cuit del Declarante o<br>del ATA MT|C(11)|S||
|cuitPSAD|Cuit del PSAD|C(11)|N →para tipo de<br>Agente DESP<br>S →para tipo de<br>Agente PSAD|Cuando el tipo de Agente informado<br>es DESP el cuitPSAD no debe ser<br>informado.|
|cuitIE|Cuit del<br>Importador/Exportador|C(11)|Prohibido para<br>los códigos 100,<br>101; obligatorio<br>en caso<br>contrario||
|cuitATA|Cuit del ATA|C(11)|Prohibido para<br>los códigos 100,<br>101||
|codigo|Código|C(3)|S|“000” (Carpeta Completa)<br>“001” (Documentación Adicional)<br>“002” (Rectificación B Total) “003”<br>(Rectificación B Parcial) “004”<br>(Post-Libramiento)<br>“100” (Manifiesto general de carga de<br>importación PDF)<br>“101” (Manifiesto general de carga de<br>importación físico)|
|url|Url de Ubicación del<br>Documento|C(1000)|S||
|familias|Array de Familia|Familia|Obligatorio,<br>excepto para los<br>códigos 004 y<br>100 donde es<br>prohibido.|Si el parámetro codigo es “000”,<br>“002” o “003” debe informar cada<br>una de las Familias<br>Si el parámetro código es “001” se<br>informara solamente una Familia.<br>Para el código “101” solo puede<br>informar familias “01” y “02”|
|ticket|Numero de ticket|C(24)|Obligatorio para<br>el código 001|las primeras 4 posiciones<br>corresponden al año y las siguientes<br>al número de secuencia. El año debe<br>ser mayor o igual al “2009” ” y el<br>número de secuencia debe ser<br>completados con ceros a la izquierda|



Página 16 de 


![](images/documentos__ManualDesaDigDepFiel.pdf-0017-00.png)


###### **WebService MANUAL DEL DESARROLLADOR** 

###### **Digitalizacion Depositario Fiel (wDigDepFiel)** 

|hashing|Hashing|C(40)|S|Hashing<br>por<br>la<br>totalidad<br>de<br>la<br>información digitalizada.<br>Se deberá utilizar para el cálculo del<br>hash, el algoritmo SHA-1 (160 bits),<br>que generará una suma control de 40<br>dígitos alfanuméricos.<br>Se podrán utilizar herramientas<br>licenciadas, de desarrollo propio, o<br>del tipo Open Source, como por<br>ejemplo:<br>- MD5/SHA1 Checker<br>- FsumFronend<br>(http://fsumfe.sourceforge.net/)<br>Estas herramientas permiten<br>seleccionar un archivo o texto<br>específico, generando la suma<br>control como archivo o texto de<br>salida.|
|---|---|---|---|---|
|cantidadTotal|Cantidad total|N(6)|S|Cantidad total de digitalizaciones<br>para el legajo-codigo. Debe ser<br>mayor a cero|
|sigea|Número de SIGEA|C(36)|Obligatorio,<br>excepto para los<br>códigos 000,<br>001, 100, 101<br>donde es<br>prohibido.|El tamaño del dato debe ser de 31 o<br>36, y tiene el siguiente formato:<br>-Cuando el código es de 31:<br>9999999999-999999999999999-<br>9999<br>-Cuando el código es de 36:<br>9999999999-<br>9999999999999999999/9999|
|nroReferencia|Número de Referencia|S(16)|Prohibido|Dato incorporado para futuras etapas|



|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|CodError|Código de Error|N(4)|



Página 17 de 


![](images/documentos__ManualDesaDigDepFiel.pdf-0018-00.png)


###### **WebService** 

###### **MANUAL DEL DESARROLLADOR** 

###### **Digitalizacion Depositario Fiel (wDigDepFiel)** 

|descError|Descripción del Error|C(255)||||
|---|---|---|---|---|---|
|**Estruct**|**ura  Familia**|||||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBLIGATORIEDAD**||**OBSERVACIONES**|
|codigo|Código de Familia|C(2)|S|Valor<br>**01**<br>Conte<br>**02**<br>FORM<br>**03**<br>EMBA<br>**04**<br>**05**<br>docum|es posibles :<br>OM- Declaración y Sobre<br>nedor<br>FACTURA COMERCIAL /<br>ULARIO DE VALOR<br>CONOCIMIENTO DE<br>RQUE<br>CERTIFICADOS DE ORIGEN<br>3ros. ORGANISMOS y demás<br>entos + OTROS|
|cantidad|Cantidad|N(6)|S|Valor|mayor o igual a cero|



#### **Resultado de Salida** 

##### <u>Tabla   de Códigos   de Error   de validación   de formatos   y consistencia:</u> 

|**`Control`**|**`NroError`**|**`Mensaje de Error`**|
|---|---|---|
|OK procesado|0|OK procesado|
|El cuit del declarante debiera ser el de conexión,<br>si el atributo PSAD es nulo|1|Declarante incorrecto|
|Si falta algún atributo/Parametro obligatorio|2|Error Atributo/Parametro: “xxxxx”<br>Obligatorio|
|El cuit del PSAD debiera ser el de conexión, si el<br>atributo PSAD no es nulo|3|PSAD incorrecto|
|Si no corresponde el formato del<br>atributo/Parametro|4|Error Atributo/Parametro: “xxxxx” Formato<br>Incorrecto|
|Valores posibles para cada atributo/Parametro|5|Error Atributo/Parametro: “xxxxxxxx” Valor<br>incorrecto|
|Id legajo válido (Formato de declaracion detallada<br>o sumaria)|6|Legajo incorrecto|
|CUIT I/E válido|7|CUIT I/E Incorrecto|
|CUIT ATA válido|8|CUIT ATA Incorrecto|
|Si el código es “001”, el ticket debe ser<br>obligatorio.|9|Error Parametro: “xxxxx” Obligatorio|
|Si el codigo es “004” la familia no se debe<br>informar|10|Error Parametro: “familia” no debe<br>informarse|
|Si se informa algún atributo/Parámetro prohibido|11|Error Atributo/Parametro: “xxxxx” Prohibido|



##### <u>Tabla   de Códigos   de Error   de validación   de lógica   de negocio:</u> 

|**`Control`**|**`NroError`**|**`Mensaje de Error`**|
|---|---|---|
|Nro de Legajo existente|101|Nro de Legajo:”xxxxxxxxxxxxxxxx” inválido|
|Nro de Legajo en estado ENDO o PSAD asociado<br>al código 000 (carpeta completa)|102|Estado del Legajo:”xxxxxxxxxxxxxxxx”<br>inválido|
|Que el Legajo se archive por PSAD o por declarante<br>que haya optado por utilizar WSE.|103|Transmisión no autorizada por esta VIA.<br>Legajo:”xxxxxxxxxxxxxxxx”|



Página 18 de 


![](images/documentos__ManualDesaDigDepFiel.pdf-0019-00.png)


###### **WebService** 

###### **MANUAL DEL DESARROLLADOR** 

###### **Digitalizacion Depositario Fiel (wDigDepFiel)** 

|Si el Código es 001, el legajo asociado con el<br>código 000 (carpeta completa), debe existir en<br>estado DIGI|104|Transmisión no autorizada.<br>Legajo:”xxxxxxxxxxxxxxxx” no digitalizado|
|---|---|---|
|Si el Código es 001, el ticket informado, debe existir<br>en estado ENDO o PSAD.|105|Documento inexistente para<br>Legajo:”xxxxxxxxxxxxxxxx”|
|El CUIT del declarante debe ser el declarante del<br>Legajo|106|Declarante inválido para<br>Legajo:”xxxxxxxxxxxxxxxx”|
|Si es por PSAD, el Legajo debe tener el PSAD<br>informado asociado.|107|PSAD inválido Legajo:”xxxxxxxxxxxxxxxx”|
|El CUIT del I/E debe ser el I/E del Legajo|108|El Legajo:”xxxxxxxxxxxxxxxx” no se<br>corresponde con el importador/exportador<br>informado|
|El CUIT del declarante/PSAD debiera estar<br>autorizado para utilizar WSE|109|Transmisión no autorizada por esta VIA.<br>Legajo:”xxxxxxxxxxxxxxxx”|
|Legajo Duplicado|111|Legajo XXXXXXXX Duplicado.|
|Error no contemplado|112|Informa error no contemplado, para un<br>posible seguimiento|
|Si Legajo/Ticket son informados|113|Dupla Legajo(XXX)-Ticket(XXX)<br>inexistente|



Página 19 de 

**WebService MANUAL DEL DESARROLLADOR** 

**Digitalizacion Depositario Fiel (wDigDepFiel)** 


![](images/documentos__ManualDesaDigDepFiel.pdf-0020-02.png)


### **DUMMY** 

Método Dummy para verificación de funcionamiento 

```
Public Function Dummy() As WsDummyResponse
```

A través del WebMethod _Dummy_ se accede a la verificación del funcionamiento de la infraestructura con respecto a : 

Servidor de Aplicación. 

Servidor de Ticket. 

Servidor de Base de Datos. 

El WebMethod devolverá en cada caso un “OK” si es correcto o un “NO” en caso contrario. 

#### **Resultado de Salida** 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
<DummyResponse xmlns="ar.gov.afip.dia.serviciosweb.wDigDepFiel">
<DummyResult>
<appserver>string</appserver>
<dbserver>string</dbserver>
<authserver>string</authserver>
</DummyResult>
</DummyResponse>
</soap:Body>
</soap:Envelope>
```

**Estructura WsDummyResponse (Resultado de llamada al WebMethod)** 

|**ATRIBUTO**|**DESCRIPCION**|**TIPO**|
|---|---|---|
|Appserver|Resp. Servidor de Aplicación.|C(2)|
|Dbserver|Resp. Servidor de Base de Datos.|C(2)|
|Authserver|Resp. Servidor de Tiket|C(2)|



Página 20 de 

