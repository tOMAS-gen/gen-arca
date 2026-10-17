---
source_pdf: WSCDCV1__WSCDC_manual_desarrollador_v.3.pdf
pages: 27
---

> **Fuente original:** [WSCDCV1__WSCDC_manual_desarrollador_v.3.pdf](../../assets/pdf/WSCDCV1__WSCDC_manual_desarrollador_v.3.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.

**Especificaciones técnicas de Servicios Web –WSCDC** 

# **Constatación de Com** **<mark>p</mark> robantes** 

**Manuales para el desarrollador** 

**Revisión correspondiente al 20 de Agosto de 2025** 

**Agencia de Recaudación y Control Aduanero Subdirección General de Sistemas y Telecomunicaciones** 

#### **ARCA-SDG SIT** 

**Especificaciones técnicas de Servicios Web –WSCDC** 

### **Historial de modificaciones** 

|**Ver**|**Fecha**|**Edición**|**Descripción**|
|---|---|---|---|
|0.1|25-09-2013|SDG SIT/DIF|Versión inicial del documento|
|0.2|01-12-2019|SDG SIT/DIF|Soporte a Comprobantes de Turismo / Comprobantes<br>MiPyme.|
|0.3|20-08-2025|SDG SIT/DIF|Adecuación de nuevos topes de facturación al<br>identificar al receptor.|



**Especificaciones técnicas de Servicios Web –WSCDC** 

### **Contenido** 

|**1**<br>**IN**|**TRODUCCIÓN ............................................................................................................................................ 4**|
|---|---|
|1.1|OBJETIVO...................................................................................................................................................... 4|
|1.2|ALCANCE....................................................................................................................................................... 4|
|1.3<br>|TRATAMIENTO DE ERRORES EN ELWS ............................................................................................................ 4<br>|
|1.4<br>|TRATAMIENTO DE EVENTOS............................................................................................................................. 5<br>|
|1.5|DIRECCIÓNURL ............................................................................................................................................ 5|
|**2**<br>**W**|**S DE NEGOCIO .......................................................................................................................................... 6**|
|2.1|OPERACIONES............................................................................................................................................... 6|
|2.2|MÉTODO  DECONSTATACIÓN DECOMPROBANTES(COMPROBANTECONSTATAR) ............................................... 6|
|**2.2.1**<br>|**DIRECCIÓNURL (HOMOLOGACIÓN)**............................................................................................................ 6<br>|
|**2.2.2**|**MENSAJE DE SOLICITUD**.............................................................................................................................. 6|
|**2.2.3**|**MENSAJE DE RESPUESTA**............................................................................................................................ 8|
|**2.2.4**<br>|**VALIDACIONES Y ERRORES**........................................................................................................................ 11<br>|
|**2.2.5**|**OPERATORIA ANTE ERRORES**.................................................................................................................... 14|
|**2.2.6**<br>|**EJEMPLOS**................................................................................................................................................ 15<br>|
|COMP|ROBANTE DE MODALIDADCAECONSTATADO CORRECTAMENTE. .................................................................... 15|
|2.3|RECUPERADOR DE MODALIDADES  DE AUTORIZACIÓN DE COMPROBANTES|
|(COM<br>|PROBANTESMODALIDADCONSULTAR) ............................................................................................................ 19<br>|
|**2.3.1**|**DIRECCIÓNURL (HOMOLOGACIÓN)**.......................................................................................................... 19|
|**2.3.2**|**MENSAJE DE SOLICITUD**............................................................................................................................ 19|
|**2.3.3**|**MENSAJE DE RESPUESTA**.......................................................................................................................... 19<br>|
|2.4|RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DETIPOS DE COMPROBANTE|
|(COM<br>|PROBANTESTIPOCONSULTAR) ....................................................................................................................... 20<br>|
|**2.4.1**|**DIRECCIÓNURL (HOMOLOGACIÓN)**.......................................................................................................... 20|
|**2.4.2**|**MENSAJE DE SOLICITUD**............................................................................................................................ 20|
|**2.4.3**|**MENSAJE DE RESPUESTA**.......................................................................................................................... 21<br>|
|2.5<br>|RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DETIPOS DEDOCUMENTOS<br>|
|(DOC|UMENTOSTIPOCONSULTAR) ........................................................................................................................... 22|
|**2.5.1**|**DIRECCIÓNURL (HOMOLOGACIÓN)**.......................................................................................................... 22|
|**2.5.2**|**MENSAJE DE SOLICITUD**............................................................................................................................ 22|
|**2.5.3**|**MENSAJE DE RESPUESTA**.......................................................................................................................... 23|
|2.6|RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DETIPOS DE DATOSOPCIONALES|
|(OPCI<br>|ONALESTIPOCONSULTAR) ............................................................................................................................. 24<br>|
|**2.6.1**|**DIRECCIÓNURL (HOMOLOGACIÓN)**.......................................................................................................... 24|
|**2.6.2**|**MENSAJE DE SOLICITUD**............................................................................................................................ 24|
|**2.6.3**|**MENSAJE DE RESPUESTA**.......................................................................................................................... 24|
|2.7|MÉTODODUMMY PARA VERIFICACIÓN DE FUNCIONAMIENTO DE INFRAESTRUCTURA(COMPROBANTEDUMMY) .... 26|
|**2.7.1**|**DIRECCIÓNURL (HOMOLOGACIÓN)**.......................................................................................................... 26|
|**2.7.2**|**MENSAJE DE SOLICITUD**............................................................................................................................ 26|
|**2.7.3**|**MENSAJE DE RESPUESTA**.......................................................................................................................... 26|
|2.8|MARGEN DE ERROR MEDIANTE(ERRORABSOLUTO YERRORRELATIVO) ........................................................ 27|



**Especificaciones técnicas de Servicios Web –WSCDC** 

## **1 Introducción** 

##### **1.1  Objetivo** 

Este documento esta dirigido a quienes tengan que desarrollar el software cliente consumidor de los WebServices correspondientes al servicio de Constatación de Comprobantes. 

##### **1.2  Alcance** 

Este documento brinda las especificaciones técnicas para desarrollar el cliente de WebServices para usar el WSCDC. Debe complementarse con los documentos relativos a: “Servicio de Autenticación y Autorización y Establecimiento del canal de comunicación”. 

##### **1.3  Tratamiento de errores en el WS** 

El tratamiento de errores en todos los servicios se realizará de la siguiente manera: 


![](images/WSCDCV1__WSCDC_manual_desarrollador_v.3.pdf-0004-08.png)


<!-- Start of picture text -->
  <Errors><br>        <Err><br>          <Code> int </Code><br>          <Msg> string </Msg><br>        </Err><br>        <Err><br>          <Code> int </Code><br>          <Msg> string </Msg><br>                </Err><br>  </Errors><br><!-- End of picture text -->

###### Donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Errors|Array de objeto. Err Información correspondiente a<br>errores|N|
|Code|Código de error|S|
|Msg|Mensaje descriptivo del   error|S|



Para errores internos de infraestructura, los errores se devuelven en la misma estructura (Errors). Los códigos de error son: 

|**Código de error**|**Causa**|
|---|---|
|**500**|Error interno de aplicación.|
|**501**|Error interno de base de datos.|
|**502**|Transacción Activa|
|**503**|No existen datos en nuestros registros.|



**Especificaciones técnicas de Servicios Web –WSCDC** 

##### **1.4  Tratamiento de eventos** 

El tratamiento de eventos en todos los servicios se realizará de la siguiente manera: 

```
  <Events>
        <Evt>
          <Code>int</Code>
          <Msg>string</Msg>
        </Evt>
        <Evt>
          <Code>int</Code>
          <Msg>string</Msg>
                </Evt>
  </Events>
```

Donde: 

|**Campo **|**Detalle**|**Obligatorio**|
|---|---|---|
|Events|Array de objeto. Evt Información correspondiente al<br>mensaje|N|
|Code|Código de evento|S|
|Msg|Detalla el evento que se desea comunicar|S|



##### **1.5  Dirección URL** 

Este servicio se llama en Homologación desde: 

<u>https://wswhomo.afip.gob.ar/WSCDC/service.asmx</u> 

Para visualizar el WSDL en Homologación: 

<u>https://wswhomo.afip.gob.ar/WSCDC/service.asmx?WSDL</u> 

Este servicio se llama en Producción desde: 

<u>https://servicios1.arca.gob.ar/WSCDC/service.asmx</u> 

Para visualizar el WSDL en Producción: 

<u>https://servicios1.arca.gob.ar/WSCDC/service.asmx?WSDL</u> 

**Especificaciones técnicas de Servicios Web –WSCDC** 

## **2 WS de Negocio** 

##### **2.1  Operaciones** 

2.4.1 Operaciones a realizar según la RG de aplicación. 

- Método  de Constatación de Comprobantes (ComprobanteConstatar). 

- Método que determina las distintas modalidades por las que puede ser autorizado un comprobante (ComprobantesModalidadConsultar). 

- Recuperador de valores referenciales de códigos de Tipos de comprobante (ComprobantesTipoConsultar) 

- Método Dummy para verificación de funcionamiento de infraestructura (ComprobanteDummy) 

- Recuperador de valores referenciales de códigos de Tipos de Documentos (DocumentosTipoConsultar) 

- Recuperador de valores referenciales de códigos de Tipos de datos Opcionales (OpcionalesTipoConsultar) 

##### **2.2  Método  de Constatación de Comprobantes (ComprobanteConstatar)** 

El cliente ws envía la información del comprobante que desea constatar mediante un requerimiento el cual es atendido por WSCDC pudiendo producirse las siguientes situaciones: 

- Supere todas las validaciones, se constata que el comprobante se encuentra registrado y autorizado, o si aun no fue rendido. 

- No supere alguna de las validaciones de formato o funcionales, la constatación es rechazada. 

Aclaración: Los comprobantes pueden ser constatados por el emisor, por el receptor, o por cualquiera que tenga acceso al ws e invoque el método de constatación enviando en el request los datos mínimos e indispensables que lo identifican de forma. 

###### **2.2.1 Dirección URL (Homologación)** 

Este servicio se llama desde: 

<u>https://wswhomo.afip.gob.ar/WSCDC/service.asmx?op=ComprobanteConstatar</u> 

###### **2.2.2  Mensaje de solicitud** 

Recibe la información de un comprobante. 

```
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <ComprobanteConstatar>
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
```

**Especificaciones técnicas de Servicios Web –WSCDC** 

```
      <CmpReq>
        <CbteModo>string</CbteModo>
        <CuitEmisor>long</CuitEmisor>
        <PtoVta>int</PtoVta>
        <CbteTipo>int</CbteTipo>
        <CbteNro>long</CbteNro>
        <CbteFch>string</CbteFch>
        <ImpTotal>double</ImpTotal>
        <CodAutorizacion>string</CodAutorizacion>
        <DocTipoReceptor>string</DocTipoReceptor>
        <DocNroReceptor>string</DocNroReceptor>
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
      </CmpReq>
    </ComprobanteConstatar>
  </soap:Body>
</soap:Envelope>
```

Donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de<br>Token, Sign y Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente|S|



|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|CmpReq|Información del comprobante a constatar.|S|



**CmpReq** : La estructura del comprobante de entrada está compuesta por los siguientes campos: 

|**Campo **|**Tipo **|**Detalle**|**Obligatorio**|
|---|---|---|---|
|CbteModo|String (4)|Modalidad por la cual fue autorizado<br>el comprobante.|S|
|CuitEmisor|Long (11)|Cuit del emisor del comprobante a<br>constatar.|S|
|PtoVta|Int (5)|Punto de Venta del comprobante<br>que se está constatando.|S|
|CbteTipo|Int (3)|Tipo  de comprobante|S|
|CbteNro|Long (8)|Número de comprobante|S|
|CbteFch|String (8)|Fecha del comprobante.|S|
|ImpTotal|Double (13+2)|Importe total del comprobante|S|



**Especificaciones técnicas de Servicios Web –WSCDC** 

|CodAutorizacion|String (14)|Codigo de autorización|S|
|---|---|---|---|
|DocTipoReceptor|String (2)|Tipo de documento del receptor del<br>comprobante|N|
|DocNroReceptor|String (20)|N° de documento del receptor del<br>comprobante|N|
|Opcionales|Array|Array de campos auxiliares.<br>Reservado usos futuros <Opcional>.|N|



**Opcionales:** Campos auxiliares (array). 

Campo reservado para usos futuros. El listado de tipos de datos opcionales se puede consultar con el método OpcionalesTipoConsultar. 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|String(4)|Código  de Opcional, consultar método<br>OpcionalesTipoConsultar|S|
|Valor|String (250)|Valor|S|



###### **2.2.3  Mensaje de respuesta** 

Retorna los datos del comprobante ingresados con la constatación correspondiente. 

Superadas las validaciones Excluyentes se retorna el tag <Resultado>A</Resultado>, en caso de no superar alguna de las validaciones NO excluyentes además devuelve un array de observaciones. 

De no superar las validaciones Excluyentes (Formato) se retorna el tag <Resultado>R</Resultado>, y un array de errores. 

De no superar las validaciones Excluyentes (Funcionales) se retorna el tag <Resultado>R</Resultado>,  y un array de observaciones. 

Cabe aclarar que las validaciones excluyentes son aquellas que en el caso de no ser superadas provocan un rechazo y las validaciones no excluyentes aprueban la solicitud pero con observaciones. 

```
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <ComprobanteConstatarResponse>
      <ComprobanteConstatarResult>
        <CmpResp>
          <CbteModo>string</CbteModo>
          <CuitEmisor>long</CuitEmisor>
          <PtoVta>int</PtoVta>
          <CbteTipo>int</CbteTipo>
          <CbteNro>long</CbteNro>
          <CbteFch>string</CbteFch>
          <ImpTotal>double</ImpTotal>
          <CodAutorizacion>string</CodAutorizacion>
          <DocTipoReceptor>string</DocTipoReceptor>
          <DocNroReceptor>string</DocNroReceptor>
          <Opcionales>
           <Opcional>
            <Id>string</Id>
```

**Especificaciones técnicas de Servicios Web –WSCDC** 

```
            <Valor>string</Valor>
           </Opcional>
           <Opcional>
            <Id>string</Id>
            <Valor>string</Valor>
           </Opcional>
          </Opcionales>
        </CmpResp>
        <Resultado>string</Resultado>
        <Observaciones>
          <Obs>
            <Code>int</Code>
            <Msg>string</Msg>
          </Obs>
          <Obs>
            <Code>int</Code>
            <Msg>string</Msg>
          </Obs>
        </Observaciones>
        <FchProceso>string</FchProceso>
        <Events>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
        </Events>
        <Errors>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
        </Errors>
      </ComprobanteConstatarResult>
    </ComprobanteConstatarResponse>
  </soap:Body>
</soap:Envelope>
```

###### Donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|ComprobanteConstat<br>arResult|Contiene los datos del comprobante constatado +<br>respuesta. De corresponder, contiene errores y<br>observaciones.|S|
|CmpResp|Contiene los datos del comprobante enviado a<br>constatar|S|
|Resultado|Resultado de la constatación del comprobante. A =<br>“Autorizado”, R=”Rechazado”.|S|
|FchProceso|Fecha en la que se realizo la constatación.|S|
|Observaciones|Información de observaciones detectadas|N|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



**Especificaciones técnicas de Servicios Web –WSCDC** 

**CmpResp** : La estructura del comprobante de salida está compuesta por los siguientes campos: 

|**Campo **|**Tipo **|**Detalle**|**Obligatorio**|
|---|---|---|---|
|CbteModo|String (4)|Modalidad por la cual fue autorizado<br>el comprobante.|S|
|CuitEmisor|Long (11)|Cuit del emisor del comprobante a<br>constatar.|S|
|PtoVta|Int (4)|Punto de Venta del comprobante que<br>se está constatando.|S|
|CbteTipo|Int (3)|Tipo  de comprobante|S|
|CbteNro|Long (8)|Número de comprobante|S|
|CbteFch|String (8)|Fecha del comprobante.|S|
|ImpTotal|Double (13+2)|Importe total del comprobante|S|
|CodAutorizacion|String (14)|Código de autorización|S|
|DocTipoReceptor|String (2)|Tipo de documento del receptor del<br>comprobante|N|
|DocNroReceptor|String (20)|N° de documento del receptor del<br>comprobante|N|
|Opcionales|Array|Array de campos auxiliares.<br>Reservado usos futuros <Opcional>.|N|



###### **Opcionales:** Campos auxiliares (array).  Adicionales por R.G. 

Campo reservado para usos futuros. El listado de tipos de datos opcionales se puede consultar con el método OpcionalesTipoConsultar. 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|String(4)|Código  de Opcional, consultar método<br>OpcionalesTipoConsultar|S|
|Valor|String (250)|Valor|S|



**Observaciones** : La estructura de datos Obs muestra el  detalle de observaciones para un comprobante determinado;   estará compuesta por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Code|Int (5)|Código  de observación|S|
|Msg|String (255)|Mensaje|S|



**Especificaciones técnicas de Servicios Web –WSCDC** 

###### **2.2.4  Validaciones y errores** 

###### **Controles aplicados al objeto <Auth>** 

###### **Validaciones Excluyentes** 

|**Campo /**<br>**Grupo**|**Código de**<br>**error**|**Descripción de la validación**|
|---|---|---|
|<Cuit>|600|No se corresponden  token y firma. Usuario no autorizado  a realizar<br>esta operación|
|<Cuit>|601|CUIT  representada no incluida en  token.|
|<Cuit>|602|CUIT  representada no se encuentre activa y vigente.|



###### **Controles aplicados al objeto <CmpReq>** 

###### **Validaciones Excluyentes (Formato)** 

|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|<CbteModo>|1|El modo indicado debe ser alfanumérico de 4<br>caracteres como máximo y debe ser alguno de los<br>devueltos<br>por<br>el<br>método<br>ComprobantesModalidadConsultar()|
|<CuitEmisor>|2|La cuit del emisor indicado debe ser numérica de 11<br>dígitos y debe ser valida.|
|<PtoVta>|3|Campo <PtoVta> debe ser numérico de 5 dígitos<br>como máximo y debe estar comprendido  entre 1 y<br>99998.|
|<CbteTipo>|4|El tipo de comprobante debe ser numérico de 3<br>dígitos como máximo y debe ser alguno de los<br>definidos<br>en<br>el<br>método<br>ComprobantesTipoConsultar()|
|<CbteNro>|5|Campo correspondiente al N° de comprobante,<br>debe ser numérico de 8 dígitos como máximo y se<br>debe encontrar entre 1 y 99999999.|
|<CbteFch>|6|Campo correspondiente a la fecha del comprobante,<br>debe tener el siguiente formato yyyymmdd|
|<ImpTotal>|7|Campo<br>correspondiente<br>al<br>importe<br>total<br>del<br>comprobante. Debe ser numérico mayor o igual a 0<br>de 13 enteros y 2 decimales.|
|<DocTipoReceptor>|8|El tipo de documento del receptor debe ser<br>numérico de 2 dígitos y debe ser alguno de los<br>devueltos<br>por<br>el<br>método<br>DocumentosTipoConsultar().|
|<DocNroReceptor>|9|El número de documento del receptor, debe<br>contener un valor numérico de 11 caracteres. Si el<br>número<br>del<br>doucumento<br>contiene<br>letras<br>no<br>informarlas, solamente informar los caracteres<br>numéricos.|
|<CodAutorizacion>|10|Código de autorización del comprobante, debe ser<br>de 14 caracteres numéricos.|



**Especificaciones técnicas de Servicios Web –WSCDC** 

###### **Validaciones Excluyentes (Funcionales)** 

|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|<CodAutorizacion>|100|Verificar que el CAE/CAI/CAEA<br>exista registrado y autorizado<br>en las bases del organismo.|
|<CbteFch>|101|La fecha del comprobante<br><CbteFch> no podrá ser<br>anterior a  20130101.|
|<CodAutorizacion>/<CuitEmisor>|102|Verifica que la CUIT del emisor<br>informada se corresponda con<br>la cuit registrada bajo el código<br>de<br>autorización<br><CodAutorizacion>.|
|<CodAutorizacion>/<CbteTipo>|103|Verifica<br>que<br>el<br>tipo<br>de<br>comprobante <CbteTipo> se<br>corresponda con el registrado<br>bajo el código de autorización<br>informado <CodAutorizacion>|
|<CodAutorizacion>/<PtoVta>|104|Verifica que el punto de venta<br><PtoVta> se corresponda con<br>el punto de venta registrado<br>bajo el código de autorización<br>informado <CodAutorizacion>|
|<CodAutorizacion>/<CbteNro>|105|Verifica<br>que<br>el<br>Nº<br>de<br>comprobante<br><CbteNro><br>se<br>corresponda con el Nº de<br>comprobante registrado bajo el<br>código<br>de<br>autorización<br>informado <CodAutorizacion>|
|<CbteModo>/<br><CodAutorizacion>/|106|Para modo <CbteModo> =<br>“CAEA” , en caso de no<br>encontrar<br>el<br>comprobante<br>rendido,<br>verifica<br>que<br>se<br>encuentre vigente la rendición<br>del mismo.|
|<CbteModo>/<br><CodAutorizacion>/<br><CbteFch>|107|Para modo <CbteModo> =<br>“CAE”<br>o<br><CbteModo><br>=<br>“CAEA”, verifica que la fecha<br>del comprobante <CbteFch> se<br>corresponda con el código de<br>autorización<br>informado<br><CodAutorizacion>|
|<CbteModo>/<br><CodAutorizacion>/<br><CbteFch>|108|Para modo <CbteModo> =<br>“CAI” verifica que la fecha del<br>comprobante<br><CbteFch><br>se<br>encuentre dentro del rango<br>habilitado para el código de<br>autorización<br>informado<br><CodAutorizacion>|



**Especificaciones técnicas de Servicios Web –WSCDC** 

|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|<CbteModo>/<br><CodAutorizacion>/<br><PtoVta>|109|Para modo <CbteModo> =<br>“CAEA”, verifica que el punto<br>de venta sea un punto de venta<br>habilitado<br>para<br>emitir<br>comprobantes.|
|||Verificar que el importe de la<br>operación<br>informado<br>se<br>corresponda con lo registrado<br>en las bases del organismo.|
|<CbteModo>/<br><CodAutorizacion>/<br><ImpTotal>|110|Para los tipos de comprobantes<br>sin ImpTotal se debe informar<br>el campo en cero.<br>Margen de error:<br>Error relativo porcentual deberá<br>ser <= 0.01% o el error<br>absoluto <=1.|
|<CodAutorizacion>/<DocTipoReceptor>|111|Verifica<br>que<br>el<br>tipo<br>de<br>documento<br>del<br>receptor<br><DocTipoReceptor><br>se<br>corresponda con el registrado<br>bajo el código de autorización<br>informado <CodAutorizacion>|
|||Verifica que el número de<br>documento<br>del<br>receptor|
|<CodAutorizacion>/<DocNroReceptor>|112|<DocNroReceptor><br>se<br>corresponda con el registrado<br>bajo el código de autorización<br>informado <CodAutorizacion>|
|||Para comprobantes tipo A, M o<br>MiPyme el tipo de documento|
|<CbteTipo><DocTipoReceptor>|113|<br>del<br>receptor<br>es<br>obligatorio<br>informarlo y debe ser CUIT<br>(CbteTipo = 80).|
|<CbteTipo<DocNroReceptor>|114|Para comprobantes tipo A o<br>tipo M, el Nº de documento del<br>receptor<br>es<br>obligatorio<br>informarlo.|
|<CbteTipo><DocTipoReceptor>|115|Para comprobantes tipo B, C ,<br>R, 31, 30, 37, 38, 41 y 4_9_el<br>tipo de documento del receptor<br>solo es obligatorio informarlo<br>cuando el importe es superior a<br>10.000.000 pesos.|
|<CbteTipo><DocNroReceptor>|116|Para comprobantes tipo B, C ,<br>R, 31, 30, 37, 38, 41 y 4_9_, el<br>número<br>de<br>documento<br>del<br>receptor solo es obligatorio<br>informarlo cuando el importe es<br>superior a 10.000.000 pesos.|
|<CbteTipo><DocTipoReceptor>><DocNroReceptor>|117|Si informa <DocTipoReceptor><br>o<br><DocNroReceptor><br>es|



**Especificaciones técnicas de Servicios Web –WSCDC** 

|**Campo / Grupo**|**Código**<br>**de error**|**Descripción de la validación**|
|---|---|---|
|||obligatorio informar ambos.|
|<CbteTipo><DocTipoReceptor>|118|Si informa comprobante del<br>tipo T (195, 196, 197), los tipos<br>de documento válido son 80,<br>91, 94, 96.|
|<Opcionales>|150|Si<br>envía<br><Opcionales>,<br><Opcional> es obligatorio.|
|<Opcional>|151|El<br>campo<br><Id><br>en<br><Opcionales> es obligatorio  y<br>debe<br>ser<br>alguno<br>de<br>los<br>devueltos por  el  método<br>OpcionalesTipoConsultar.|
|<Opcional>|152|El<br>campo<br><Id><br>en<br><Opcionales> es obligatorio  y<br>no debe repetirse."|
|<Opcional>|153|El<br>campo<br><Valor><br>en<br>Opcionales es obligatorio|



###### **Validaciones NO Excluyentes (Funcionales)** 

|**Campo / Grupo**|**Código**<br>**de error**|**Descripc**|**ión de la validación**|
|---|---|---|---|
|<CodAutorizacion>|200|Para<br>mo<br>“CAEA”<br>,<br>encontrar<br>rendido,<br>encuentre<br>del mismo<br>vigencia el<br>observado<br>rendido.|do<br><CbteModo><br>=<br> <br>en<br>caso<br>de<br>no<br>el<br>comprobante<br>verifica<br>que<br>se<br>vigente la rendición<br>. Si se encuentra en<br>comprobante queda<br>por no encontrarse|



###### **2.2.5  Operatoria ante errores** 

Para la  operatoria del  método ComprobanteConstatar se describe la metodología sugerida ante rechazos. 

Los rechazos por formato devolverán en el tag Errors todas las causas involucradas. 

Los rechazos por validaciones funcionales se devolverán en el tag Observaciones todas las causas involucradas. 

Operatoria con errores de comunicación: 

En el diseño del WSCDC se ha previsto que -dada la complejidad actual de las comunicacionespueden ocurrir interrupciones en la comunicación entre el cliente y el WSCDC básicamente, el problema podría resumirse al siguiente escenario: el cliente envía una solicitud de constatación al WSCDC y se queda esperando una respuesta que no llega, hasta que transcurrido algún tiempo, se produce una condición de time-out. 

**Especificaciones técnicas de Servicios Web –WSCDC** 

En ese caso, el usuario no sabrá si la solicitud llegó al WSCDC, y la falla de comunicación se produjo durante el retorno de la información, o bien si la falla ocurrió durante el envío de la solicitud y simplemente WSCDC nunca la recibió. 

En  ambos casos con simplemente enviar la misma solicitud todo quedaría resuelto. 

###### **2.2.6  Ejemplos** 

Comprobante de modalidad CAE constatado correctamente. 

###### **REQUEST** 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsf="http://servicios1.afip.gob.ar/wscdc/">
   <soapenv:Header/>
   <soapenv:Body>
      <ComprobanteConstatar>
         <Auth>
            <Token>111</Token>
            <Sign>11111111</Sign>
            <Cuit>300000000007</Cuit>
         </Auth>
         <CmpReq>
            <CbteModo>CAE</CbteModo>
            <CuitEmisor>20000000001</CuitEmisor>
            <PtoVta>1</PtoVta>
            <CbteTipo>1</CbteTipo>
            <CbteNro>2</CbteNro>
            <CbteFch>20101014</CbteFch>
            <ImpTotal>300.8</ImpTotal>
            <CodAutorizacion>60428000005029</CodAutorizacion>
            <DocTipoReceptor>80</DocTipoReceptor>
            <DocNroReceptor>300000000007</DocNroReceptor>
         </CmpReq>
      </ComprobanteConstatar>
   </soapenv:Body>
</soapenv:Envelope>
```

###### **RESPONSE** 

```
<soap:Envelope
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema">
   <soap:Body>
      <ComprobanteConstatarResponse>
         <ComprobanteConstatarResult>
            <CmpResp>
               <CbteModo>CAE</CbteModo>
               <CuitEmisor>20000000001</CuitEmisor>
               <PtoVta>1</PtoVta>
               <CbteTipo>1</CbteTipo>
               <CbteNro>2</CbteNro>
               <CbteFch>20101014</CbteFch>
               <ImpTotal>300.8</ImpTotal>
               <CodAutorizacion>60428000005029</CodAutorizacion>
               <DocTipoReceptor>80</DocTipoReceptor>
               <DocNroReceptor>30000000007</DocNroReceptor>
            </CmpResp>
            <Resultado>A</Resultado>
            <FchProceso>20130729204436</FchProceso>
```

**Especificaciones técnicas de Servicios Web –WSCDC** 

```
         </ComprobanteConstatarResult>
      </ComprobanteConstatarResponse>
   </soap:Body>
</soap:Envelope>
```

Comprobante de modalidad CAEA aun no informado, dentro de la fecha de vigencia de tope para informar. Devuelve una observación  en el array de observaciones, pero no Rechaza. 

###### **REQUEST** 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsf="http://servicios1.afip.gob.ar/wscdc/">
   <soapenv:Header/>
   <soapenv:Body>
      <ComprobanteConstatar>
         <Auth>
            <Token>111</Token>
            <Sign>11111111</Sign>
            <Cuit>30000000007</Cuit>
         </Auth>
         <CmpReq>
            <CbteModo>CAEA</CbteModo>
            <CuitEmisor>30000000007</CuitEmisor>
            <PtoVta>1112</PtoVta>
            <CbteTipo>6</CbteTipo>
            <CbteNro>7</CbteNro>
            <CbteFch>20110315</CbteFch>
            <ImpTotal>2600</ImpTotal>
            <CodAutorizacion>21088621021111</CodAutorizacion>
            <DocTipoReceptor>80</DocTipoReceptor>
            <DocNroReceptor>20000000001</DocNroReceptor>
         </CmpReq>
      </ComprobanteConstatar>
   </soapenv:Body>
</soapenv:Envelope>
```

###### **RESPONSE** 

```
<soap:Envelope
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema">
   <soap:Body>
      <ComprobanteConstatarResponse>
         <ComprobanteConstatarResult>
            <CmpResp>
               <CbteModo>CAEA</CbteModo>
               <CuitEmisor>30000000007</CuitEmisor>
               <PtoVta>1112</PtoVta>
               <CbteTipo>6</CbteTipo>
               <CbteNro>7</CbteNro>
               <CbteFch>20110315</CbteFch>
               <ImpTotal>2600</ImpTotal>
               <CodAutorizacion>21088621021111</CodAutorizacion>
               <DocTipoReceptor>80</DocTipoReceptor>
               <DocNroReceptor>20000000001</DocNroReceptor>
            </CmpResp>
            <Resultado>A</Resultado>
            <Observaciones>
               <Obs>
                  <Code>200</Code>
                  <Msg>Existe CAEA, no fue rendido o no coincide
con los datos registrados.</Msg>
```

**Especificaciones técnicas de Servicios Web –WSCDC** 

```
               </Obs>
            </Observaciones>
            <FchProceso>20130724113214</FchProceso>
         </ComprobanteConstatarResult>
      </ComprobanteConstatarResponse>
   </soap:Body>
</soap:Envelope>
```

Comprobante de modalidad CAE con errores de validaciones de formato devuelto en el array de Errors. 

###### **REQUEST** 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsf="http://servicios1.afip.gob.ar/wscdc/">
   <soapenv:Header/>
   <soapenv:Body>
      <ComprobanteConstatar>
         <Auth>
            <Token>111</Token>
            <Sign>11111111</Sign>
            <Cuit>300000000007</Cuit>
         </Auth>
         <CmpReq>
            <CbteModo>CAE</CbteModo>
            <CuitEmisor>222222222222</CuitEmisor>
            <PtoVta>1</PtoVta>
            <CbteTipo>1</CbteTipo>
            <CbteNro>2</CbteNro>
            <CbteFch>20101014</CbteFch>
            <ImpTotal>300.8</ImpTotal>
            <CodAutorizacion>60428000005029</CodAutorizacion>
            <DocTipoReceptor>80</DocTipoReceptor>
            <DocNroReceptor>20000000001</DocNroReceptor>
         </CmpReq>
      </ComprobanteConstatar>
   </soapenv:Body>
</soapenv:Envelope>
```

###### **RESPONSE** 

```
<soap:Envelope
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema">
   <soap:Body>
      <ComprobanteConstatarResponse>
         <ComprobanteConstatarResult>
            <CmpResp>
               <CbteModo>CAE</CbteModo>
               <CuitEmisor>222222222222</CuitEmisor>
               <PtoVta>1</PtoVta>
               <CbteTipo>1</CbteTipo>
               <CbteNro>2</CbteNro>
               <CbteFch>20101014</CbteFch>
               <ImpTotal>300.8</ImpTotal>
               <CodAutorizacion>60428000005029</CodAutorizacion>
               <DocTipoReceptor>80</DocTipoReceptor>
               <DocNroReceptor>20000000001</DocNroReceptor>
            </CmpResp>
            <Resultado>R</Resultado>
            <FchProceso>20130729205502</FchProceso>
            <Errors>
               <Err>
```

**Especificaciones técnicas de Servicios Web –WSCDC** 

```
                  <Code>2</Code>
                  <Msg>El campo  CuitEmisor es invalido.</Msg>
               </Err>
            </Errors>
         </ComprobanteConstatarResult>
      </ComprobanteConstatarResponse>
   </soap:Body>
</soap:Envelope>
```

Comprobante de modalidad CAI con errores de validaciones de negocio devuelto en el array de Observaciones. 

###### **REQUEST** 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsf="http://servicios1.afip.gob.ar/wscdc/">
   <soapenv:Header/>
   <soapenv:Body>
      <ComprobanteConstatar>
         <Auth>
            <Token>111</Token>
            <Sign>11111111</Sign>
            <Cuit>300000000007</Cuit>
         </Auth>
            <CbteModo>CAI</CbteModo>
            <CuitEmisor>30000000007</CuitEmisor>
            <PtoVta>63</PtoVta>
            <CbteTipo>4</CbteTipo>
            <CbteNro>20</CbteNro>
            <CbteFch>20130801</CbteFch>
            <ImpTotal>150.88</ImpTotal>
            <CodAutorizacion>12345678901235</CodAutorizacion>
            <DocTipoReceptor>80</DocTipoReceptor>
            <DocNroReceptor>30000000007</DocNroReceptor>
</ComprobanteConstatar>
   </soapenv:Body>
</soapenv:Envelope>
```

###### **RESPONSE** 

```
<soap:Envelope
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema">
   <soap:Body>
      <ComprobanteConstatarResponse>
         <ComprobanteConstatarResult>
            <CmpResp>
               <CbteModo>CAI</CbteModo>
               <CuitEmisor>30000000007</CuitEmisor>
               <PtoVta>63</PtoVta>
               <CbteTipo>4</CbteTipo>
               <CbteNro>20</CbteNro>
               <CbteFch>20130801</CbteFch>
               <ImpTotal>150.88</ImpTotal>
               <CodAutorizacion>12345678901235</CodAutorizacion>
               <DocTipoReceptor>80</DocTipoReceptor>
               <DocNroReceptor>30000000007</DocNroReceptor>
            </CmpResp>
            <Resultado>R</Resultado>
            <Observaciones>
               <Obs>
                  <Code>108</Code>
                  <Msg>La fecha consignada no se encuentra dentro
```

**Especificaciones técnicas de Servicios Web –WSCDC** 

```
del rango de fechas habilitadas para el CAI ingresado</Msg>
               </Obs>
            </Observaciones>
            <FchProceso>20130912110834</FchProceso>
</ComprobanteConstatarResult>
      </ComprobanteConstatarResponse>
   </soap:Body>
</soap:Envelope>
```

##### **2.3  Recuperador de modalidades  de autorización de comprobantes (ComprobantesModalidadConsultar)** 

Este método permite obtener las distintas modalidades de autorización que se encuentran habilitadas a consultar. 

###### **2.3.1  Dirección URL (Homologación)** 

Este servicio se llama desde: 

```
https://wswhomo.afip.gob.ar/WSCDC/service.asmx?op=ComprobantesModalidadConsultar
```

###### **2.3.2  Mensaje de solicitud** 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <ComprobantesModalidadConsultar>
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
    </ComprobantesModalidadConsultar>
  </soap:Body>
</soap:Envelope>
```

Donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente|S|



###### **2.3.3  Mensaje de respuesta** 

Retorna el  universo  de modalidades válidas. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
```

**Especificaciones técnicas de Servicios Web –WSCDC** 

```
    <ComprobantesModalidadConsultarResponse>
      <ComprobantesModalidadConsultarResult>
        <ResultGet>
          <FacModTipo>
            <Cod>string</Cod>
            <Desc>string</Desc>
          </FacModTipo>
        </ResultGet>
        <Errors>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
        </Errors>
        <Events>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
        </Events>
      </ComprobantesModalidadConsultarResult>
    </ComprobantesModalidadConsultarResponse>
  </soap:Body>
</soap:Envelope>
```

Donde: 

###### **ComprobantesModalidadConsultarResult:** 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|ResultGet|Información de los diferentes modos permitidos.|N|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



**ResultGet:** Detalle de los modos de autorización;  esta compuesto por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Cod|String (4)|Código  de autorización|S|
|Desc|String (250)|Descripción de autorización|S|



##### **2.4  Recuperador de valores referenciales de códigos de Tipos de comprobante (ComprobantesTipoConsultar)** 

Este método permite consultar los tipos de comprobantes habilitados en este WS. 

###### **2.4.1  Dirección URL (Homologación)** 

Este servicio se llama desde: 

```
https://wswhomo.afip.gob.ar/WSCDC/service.asmx?op=ComprobantesTipoConsultar
```

###### **2.4.2  Mensaje de solicitud** 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <ComprobantesTipoConsultar>
```

**Especificaciones técnicas de Servicios Web –WSCDC** 

```
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
    </ComprobantesTipoConsultar>
  </soap:Body>
</soap:Envelope>
```

Donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente|S|



###### **2.4.3  Mensaje de respuesta** 

Retorna el  universo  de tipos de comprobante validos. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <ComprobantesTipoConsultarResponse>
      <ComprobantesTipoConsultarResult>
        <ResultGet>
          <CbteTipo>
            <Id>int</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
          </CbteTipo>
          <CbteTipo>
            <Id>int</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
          </CbteTipo>
        </ResultGet>
        <Errors>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
        </Errors>
        <Events>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
        </Events>
```

**Especificaciones técnicas de Servicios Web –WSCDC** 

```
      </ComprobantesTipoConsultarResult>
    </ComprobantesTipoConsultarResponse>
  </soap:Body>
</soap:Envelope>
```

Donde: 

**ComprobantesTipoConsultarResult:** 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|ResultGet|Información de los diferentes tipos de comprobantes<br>permitidos.|N|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



**ResultGet:** Detalle de los tipos de comprobantes;  esta compuesto por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Int (3)|Código  de comprobante|S|
|Desc|String (250)|Descripción|S|
|FchDesde|String (8)|Fecha de vigencia desde|S|
|FchHasta|String (8)|Fecha de vigencia hasta|N|



##### **2.5  Recuperador de valores referenciales de códigos de Tipos de Documentos (DocumentosTipoConsultar)** 

Este método retorna el universo de tipos de documentos disponibles en el presente WS. 

###### **2.5.1  Dirección URL (Homologación)** 

Este servicio se llama desde: 

```
https://wswhomo.afip.gob.ar/WSCDC/service.asmx?op=DocumentosTipoConsultar
```

###### **2.5.2  Mensaje de solicitud** 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <DocumentosTipoConsultar>
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
    </DocumentosTipoConsultar>
  </soap:Body>
</soap:Envelope>
```

Donde: 

**Especificaciones técnicas de Servicios Web –WSCDC** 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente|S|



###### **2.5.3  Mensaje de respuesta** 

```
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <DocumentosTipoConsultarResponse>
      <DocumentosTipoConsultarResult>
        <ResultGet>
          <DocTipo>
            <Id>int</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
          </DocTipo>
          <DocTipo>
            <Id>int</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
          </DocTipo>
        </ResultGet>
        <Errors>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
        </Errors>
        <Events>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
        </Events>
      </DocumentosTipoConsultarResult>
    </DocumentosTipoConsultarResponse>
  </soap:Body>
</soap:Envelope>
```

###### Donde: 

###### **DocumentosTipoConsultarResult:** 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|ResultGet|Información sobre los tipos de documento aceptados.|N|
|Errors|Información de errores detectados|N|



**Especificaciones técnicas de Servicios Web –WSCDC** 

Información de eventos 

Events 

N 

###### **ResultGet:** 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Int (2)|Código  de tipo  de documento|S|
|Desc|String (250)|Descripción|S|
|FchDesde|String(8)|Fecha de vigencia desde|S|
|FchHasta|String (8)|Fecha de vigencia hasta|N|



##### **2.6  Recuperador de valores referenciales de códigos de Tipos de datos Opcionales (OpcionalesTipoConsultar)** 

Este método permite consultar los códigos y descripciones de los tipos de datos Opcionales que se encuentran habilitados para ser usados en el WS. 

###### **2.6.1  Dirección URL (Homologación)** 

Este servicio se llama desde: 

<u>`https://wswhomo.afip.gob.ar/WSCDC/service.asmx?op=` OpcionalesTipoConsultar</u> 

###### **2.6.2  Mensaje de solicitud** 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <OpcionalesTipoConsultar>
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
    </OpcionalesTipoConsultar>
  </soap:Body>
</soap:Envelope>
```

Donde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los<br>datos de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente|S|



###### **2.6.3  Mensaje de respuesta** 

```
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
```

**Especificaciones técnicas de Servicios Web –WSCDC** 

```
  <soap:Body>
    <OpcionalesTipoConsultarResponse>
      <OpcionalesTipoConsultarResult>
        <ResultGet>
          <OpcionalTipo>
            <Id>string</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
          </OpcionalTipo>
          <OpcionalTipo>
            <Id>string</Id>
            <Desc>string</Desc>
            <FchDesde>string</FchDesde>
            <FchHasta>string</FchHasta>
          </OpcionalTipo>
        </ResultGet>
        <Errors>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
          <Err>
            <Code>int</Code>
            <Msg>string</Msg>
          </Err>
        </Errors>
        <Events>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
          <Evt>
            <Code>int</Code>
            <Msg>string</Msg>
          </Evt>
        </Events>
      </OpcionalesTipoConsultarResult>
    </OpcionalesTipoConsultarResponse>
  </soap:Body>
</soap:Envelope>
```

###### Donde: 

###### **OpcionalesTipoConsultarResult** **_:_** 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|ResultGet|Información de los tipos de datos opcionales|N|
|Errors|Información de errores detectados|N|
|Events|Información de eventos|N|



**ResultGet:** Detalle de los tipos de datos opcionales; esta compuesto por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|String (4)|Identificador de campo  opcional|S|
|Desc|String (250)|Descripción|S|
|FchDesde|String (8)|Fecha de vigencia desde|S|
|FchHasta|String (8)|Fecha de vigencia hasta|N|



**Especificaciones técnicas de Servicios Web –WSCDC** 

##### **2.7  Método Dummy para verificación de funcionamiento de infraestructura (ComprobanteDummy)** 

##### **2.7.1  Dirección URL (Homologación)** 

Este servicio se llama desde: 

```
https://wswhomo.afip.gob.ar/WSCDC/service.asmx?op=ComprobanteDummy
```

##### **2.7.2  Mensaje de solicitud** 

El método no posee parámetros de ingreso 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
   <soapenv:Header/>
   <soapenv:Body>
      <wsc:ComprobanteDummy/>
   </soapenv:Body>
</soapenv:Envelope>
```

##### **2.7.3  Mensaje de respuesta** 

Retorna  la comprobación vía “ping” de los elementos principales de infraestructura del  servicio. 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
   <soapenv:Header/>
   <soapenv:Body>
      <ComprobanteDummyResponse>
         <ComprobanteDummyResult>
            <AppServer>string</AppServer>
            <DbServer>string</DbServer>
            <AuthServer>string</AuthServer>
         </ComprobanteDummyResult>
      </ComprobanteDummyResponse>
   </soapenv:Body>
</soapenv:Envelope>
```

Donde: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|AppServer|String (2)|Servidor de aplicaciones|S|
|DbServer|String (2)|Servidor de base de datos|S|
|AuthServer|String (2)|Servidor de autenticación|S|



**Especificaciones técnicas de Servicios Web –WSCDC** 

- **2.8  Margen de error mediante (Error Absoluto y Error Relativo)** 


![](images/WSCDCV1__WSCDC_manual_desarrollador_v.3.pdf-0027-02.png)


Error Absoluto _eabs_ : Es la diferencia entre el valor medido informado y el valor real 

Error Relativo _erel_ : Es el cociente entre el valor error absoluto y el valor real. 

En ambos casos se tomará el valor absoluto, es decir el signo resultante de la operación no se considerará. 

El criterio de redondeo que utilizamos en este servicio es Round Half Even. 

