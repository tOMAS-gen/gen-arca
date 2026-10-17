---
source_pdf: USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf
pages: 60
---

> **Fuente original:** [USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf](../../assets/pdf/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf-0001-00.png)


**WebService WutiGOPDeclaraciones** 

Nuevo esquema Manual para el usuario 

Revisión correspondiente a Junio del 2025. 


![](images/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf-0001-04.png)



![](images/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf-0001-05.png)


||||**Histor**|**ial de modificaciones**|
|---|---|---|---|---|
|**Ver**|**Fecha**|**Escribió**|**Revisó**|**Descripción**|
|1.0|14/02/12|Masferrer A.||Versión inicial del documento|
|1.0.1|11/03/2017|Masferrer A||Se agrega el nro de error 30286 a la lista de errores del negocio.|



Página 2 de 60 

|**Contenido** **ANTECEDENTES ..............................................................................................**¡Error! Marcador no definido.|
|---|
|**INTRODUCCIÓN ......................................................................................................................................................................... 5**|
|OBJETIVO YALCANCE................................................................................................................................................................. 5|
|PRERREQUISITOS.......................................................................................................................................................................... 5|
|CONTROLES................................................................................................................................................................................. 5|
|**WS DE NEGOCIO ........................................................................................................................................................................ 6**|
|ESPECIFICACIONES DELSERVICIO................................................................................................................................................ 6|
|WEBMETHODS............................................................................................................................................................................. 9|
|_PndListaGOPDetallada_.............................................................................................................................................................. 9|
|Estructura del Mensaje de Entrada ..................................................................................................................................................... 9|
|Parametros de entrada.................................................................................................................................................................... 9<br>|
|Clase Authenticacion ..................................................................................................................................................................... 9<br>|
|Clase InPndListaGOPDetallada .................................................................................................................................................. 10|
|Estructura del Mensaje de Salida ...................................................................................................................................................... 10|
|Clase RptaPndListaGOPDetallada .............................................................................................................................................. 10|
|<br>Clase Recibo ................................................................................................................................................................................ 11|
|Clase Pendiente ........................................................................................................................................................................... 11|
|_ListaGOPCaratDeta ............................................................................................................................................................ 11_|
|Estructura del Mensaje de Entrada ................................................................................................................................................... 11|
|Parametros de entrada.................................................................................................................................................................. 12<br>|
|Clase Authenticacion ................................................................................................................................................................... 12|
|Clase InListaGOPCaratDeta ........................................................................................................................................................ 12|
|Estructura del Mensaje de Salida ...................................................................................................................................................... 12|
|Clase RptaListaGOPCaratDeta......................................................................................................................................................18|
|Clase Recibo.................................................................................................................................................................................18|
|Clase Declaracion..........................................................................................................................................................................18|
|Clase Tercero................................................................................................................................................................................20|
|Clase DatoComplementario...........................................................................................................................................................20|
|Clase Embarque.............................................................................................................................................................................20|
|Clase Documento..........................................................................................................................................................................21<br>|
|Clase Reintegro.............................................................................................................................................................................21|
|Clase Bulto....................................................................................................................................................................................21|
|Clase Beneficio..............................................................................................................................................................................21<br>|
|_ListaGOPItemsDeta...............................................................................................................................................................22_|
|Estructura del Mensaje de Entrada......................................................................................................................................................22|
|Parametros de entrada....................................................................................................................................................................22<br>|
|Clase Authenticacion.....................................................................................................................................................................23|
|Clase InListaGOPItemsDeta..........................................................................................................................................................23<br>|
|Estructura del Mensaje de Salida........................................................................................................................................................23<br>Cl RLiGOPID26|
|ase ptastatemseta......................................................................................................................................................|
|Clase Recibo.................................................................................................................................................................................26<br>|
|Clase Items....................................................................................................................................................................................26|
|Clase Item.....................................................................................................................................................................................27|
|Clase DatoComplementarioItem....................................................................................................................................................28|
|<br>Clase DocumentoItem...................................................................................................................................................................29|
|Clase BeneficioItem.......................................................................................................................................................................29|
|<br>Clase SubItem...............................................................................................................................................................................29|
|Clase LiquidacionItem...................................................................................................................................................................29|
|Clase VentajaItem.........................................................................................................................................................................30|
|_ListaGOPLiquiDeta................................................................................................................................................................31_|
|Estructura del Mensaje de Entrada......................................................................................................................................................31|
|Parametros de entrada31|
|....................................................................................................................................................................<br>Clase Authenticacion.....................................................................................................................................................................32|
|Clase InListaGOPLiquiDeta..........................................................................................................................................................32|
|Estructura del Mensaje de Salida........................................................................................................................................................32|
|<br>Clase RptaListaGOPLiquiDeta......................................................................................................................................................34|



Página 3 de 60 

|Clase Recibo.................................................................................................................................................................................34<br>Cl Liidi34|
|---|
|ase quacones.......................................................................................................................................................................<br>Clase Liquidacion..........................................................................................................................................................................34|
|Clase LiqCarLinea.........................................................................................................................................................................35<br>|
|Clase PagLinea..............................................................................................................................................................................35|
|Clase GarantiaLinea......................................................................................................................................................................35|
|_ListaGOPItemsCancelados....................................................................................................................................................36_<br>|
|Estructura del Mensaje de Entrada......................................................................................................................................................36<br>|
|Parametros de entrada....................................................................................................................................................................36|
|Clase Authenticacion.....................................................................................................................................................................37|
|Clase InListaGOPItemsCancelados................................................................................................................................................37|
|Estructura del Mensaje de Salida........................................................................................................................................................37|
|Clase Rpta ListaGOPItemsCancelados...........................................................................................................................................38|
|Clase Recibo.................................................................................................................................................................................38|
|Clase CancelacionesPor.................................................................................................................................................................38|
|Clase CanceladaPor.......................................................................................................................................................................39|
|Clase DeclaCancel.........................................................................................................................................................................39|
|_ListaGOPCancelaA................................................................................................................................................................40_|
|Estructura del Mensaje de Entrada......................................................................................................................................................40|
|Parametros de entrada....................................................................................................................................................................40|
|Clase Authenticacion.....................................................................................................................................................................41|
|Clase InListaGOPCancelaA...........................................................................................................................................................41|
|Estructura del Mensaje de Salida........................................................................................................................................................41|
|Clase RptaListaGOPCancelaA.......................................................................................................................................................42|
|Clase Recibo.................................................................................................................................................................................42|
|Clase CancelacionesA....................................................................................................................................................................42|
|Clase CancelaA.............................................................................................................................................................................43|
|_PndListaGOPEstados.............................................................................................................................................................44_|
|Estructura del Mensaje de Entrada......................................................................................................................................................44|
|<br>Parametros de entrada....................................................................................................................................................................44|
|Clase Authenticacion.....................................................................................................................................................................45|
|Clase InPndListaGOPEstados........................................................................................................................................................45<br>|
|Estructura del Mensaje de Salida........................................................................................................................................................45<br>|
|Clase RptaPndListaGOPEstados....................................................................................................................................................46|
|Clase Recibo.................................................................................................................................................................................46|
|Clase Pendiente.............................................................................................................................................................................46|
|_ListaGOPEstados...................................................................................................................................................................47_|
|Estructura del Mensaje de Entrada......................................................................................................................................................47|
|Parametros de entrada....................................................................................................................................................................47|
|Clase Authenticacion.....................................................................................................................................................................48|
|<br>Clase InListaGOPEstados..............................................................................................................................................................48|
|Estructura del Mensaje de Salida........................................................................................................................................................48|
|Clase RptaListaGOPEstados..........................................................................................................................................................49<br>|
|Clase Recibo.................................................................................................................................................................................49|
|Clase EstadosDeclaracion..............................................................................................................................................................49|
|_ListaBloqueos.........................................................................................................................................................................51_|
|Estructura del Mensaje de Entrada......................................................................................................................................................51<br>|
|Parametros de entrada....................................................................................................................................................................51|
|Cl Athtii52|
|ase uencacon.....................................................................................................................................................................<br>Clase InListaBloqueos52|
|...................................................................................................................................................................<br>Estructura del Mensaje de Salida........................................................................................................................................................52|
|Clase RptaListaBloqueos...............................................................................................................................................................53|
|Clase Recibo.................................................................................................................................................................................53|
|Clase Bloqueos..............................................................................................................................................................................53|
|<br>Clase Bloqueo...............................................................................................................................................................................53|
|_Metodo Dummy......................................................................................................................................................................58_|
|Estructura de los Parámetros...............................................................................................................................................................58<br>Resultado de Salida.......................................................................................................................................................................58|



Página 4 de 60 

**<mark>ANTECEDENTES</mark>** 

Web Service WutiGOPDeclaraciones bajo el viejo Esquema. 

# **<mark>INTRODUCCIÓN</mark>** 

## **<u>OBJETIVO Y  ALCANCE</u>** 

El  Web  Service  tiene  como  objetivo  cumplir  con  los  nuevos  estándares  de  desarrollo  que  se utilizan actualmente en el desarrollo de los nuevos Web Service. 

El alcance, no se va modificar las reglas del negocio. 

## **<u>PRERREQUISITOS</u>** 

Para poder invocar al WS del negocio, previamente deberá gestionar el ticket de Conexión de acuerdo a lo especificado en el documento:  WS   AA -  Manual   del   desarrollador -  rev   4a.do c 

## **<u>CONTROLES</u>** 

Se realizara los mismos controles para todos los Métodos Web. 

- Aduana y Lugar  Operativo informado, pertenezcan al usuario de conexión. 

- Usuario de conexión habilitado. 

Página 5 de 60 

# **<mark>WS DE NEGOCIO</mark>** 

## **ESPECIFICACIONES DEL SERVICIO** 

|Nombre|WutiGOPDeclaraciones.a|smx||||
|---|---|---|---|---|---|
|NameSpace|ar.gov.afip.dia.serviciosW|eb.WutiGOPD|eclaraciones|||
|Ubicación|Testing|https:/testdia.af<br>aciones.asm|ip.gov.arr/Dia/Ws/wut<br>x|iGopDeclaracio|nes/wutiGopDeclar|
||Producción|https://servici<br>wutiGopDecl|os3.arca.gob.ar /Di<br>araciones/wutiGopD|a/Ws/<br>eclaraciones.|asmx|
|||Descripción|Metodo Dummy p|ara verificación|de funcionamiento.|
||Dummy|Resultado<br>de Salido|Estructura WsDum|myResponse||
|||Descripción|Lista de Destinaci<br>pendientes de tra|ones Detallada<br>nsmitir|s oficializadas|
||||Parámetro|Descripción|Tipo|
||||argAutentica||Autenticacion|
|||Parámetros<br>de Entrada|argPndListaGOP<br>Detallada||InPndListaGOPDetallad<br>a|
||PndListaGOPDetallada|Resultado<br>de Salida|RptaPndListaGOP|Detallada||
|||Descripción|Lista la Carátula d|e la Destinació|n Detallada.|
||||Parámetro|Descripción|Tipo|
||||argAutentica||Autenticacion|
|||Parámetros<br>de Entrada|argListaGOPCar<br>atDeta||InListaGOPCaratDeta|
||ListaGOPCaratDeta|Resultado<br>de Salida|RptaListaGOPCar|atDeta||
|WebMethods|ListaGOPItemsDeta|Descripcion|Lista los Ítems de|la Destinación|Detallada|



Página 6 de 60 


![](images/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf-0007-00.png)


||Parámetros<br>de Entrada|Parámetro|Descripción|Tipo|
|---|---|---|---|---|
|||argAutentica||Autenticacion|
|||argInListaGOPIte<br>msDeta||InListaGOPItemsDeta|
||Resultado<br>de Salida|RptaListaGOPItem|sDeta||
|ListaGOPLiquiDeta|Descripcion|Lista la Liquidació<br>Detallada|n a nivel Gral d|e una Destinación|
||Parámetros|Parámetro|Descripción|Tipo|
||de Entrada|argAutentica||Autenticacion|
|||argInListaGOPLi<br>quiDeta||InListaGOPLiquiDeta|
||Resultado<br>de Salida|RptaListaGOPLiq|uiDeta||
|ListaGOPItemsCancelad<br>os|Descripción|Muestra todas las<br>Destinación-Item i|Destinaciones<br>ngresado.|que cancelaron la|
||Parámetros<br>|Parámetro|Descripción|Tipo|
||de Entrada|argAutentica||Autenticación|
|||argInListaGOPIte<br>msCancelados||InListaGOPItemsCancel<br>ados|
||Resultado<br>de Salida|RptaListaGOPItem|sCancelados||
|ListaGOPCancelaA|Descripción|Muestra todas las<br>Destinación-Item i|Destinaciones<br>ngresado.|a las que cancelada la|
||Parámetros<br>|Parámetro|Descripción|Tipo|
||de Entrada|argAutentica||Autenticación|
|||argInListaGOPC<br>ancelaA||InListaGOPCancelaA|
||Resultado<br>de Salida|RptaCancelacione|sA||
||Descripción|Lista las Destinaci<br>de estado|ones Detallad|as que han tenido cambio|
|||Parámetro|Descripción|Tipo|
|PndListaGOPEstados|Parámetros<br>de Entrada|argAutentica||Autenticacion|



Página 7 de 60 


![](images/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf-0008-00.png)


||argInPndLista<br>PEstados|GO|InPndListaGOPEstados|
|---|---|---|---|
|Resultado<br>de Salida|RptaPndLista|GOPEstados||
|ListaGOPEstados<br>Descripción|<sup>Lista  la fech</sup><br>de<br>una D|<sup>a</sup><br>de<br>ec.Detallada|los distintos<br>estados|
|Parámetros<br>de Entrada|Parámetro|Descripci|ón<br>Tipo|
||argAutentica||Autenticación|
|Resultado<br>de Salida|argInListaGOP<br>tados<br>RptaListaGOP|Es<br>Estados|InListaGOPEstados|
|ListaBloqueos<br>Descripción|Lista de Bloqu|eos por Destin|acion.|
|Parámetros||||
|de Entrada|Parámetro|Descripción|Tipo|
||argAutentica||Autenticación|
||argInListaBlo<br>queos||InListaBloqueos|
|Resultado<br>de Salida|RptaListaBloqu|eos||



Página 8 de 60 

**<u>WEBMETHODS</u>** 

### **PNDLISTAGOPDETALLADA** 

```
 <WebMethod(Description:="   Lista    de  Destinaciones
Detalladas   oficializadas pendientes de transmitir.")> _
```

```
Public Function PndListaGOPDetallada (ByVal argAutentica As Autenticacion,
```

```
ByVal argPndListaGOPDetallada As _
```

```
InPndListaGOPDetallada) As _
RtaConsultarMic
```

#### **Estructura del Mensaje de Entrada** 

- `<?xml version="1.0" encoding="utf-8"?>` 

```
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
```

   - `<soap:Body>` 

      - `<PndListaGOPDetallada xmlns="http://tempuri.org/">` 

         - `<argAutentica>` 

            - `<Cuit>` **`string`** `</Cuit>` 

            - `<TipoAgente>` **`string`** `</TipoAgente>` 

            - `<UsuRol>` **`string`** `</UsuRol>` 

            - `<Token>` **`string`** `</Token>` 

            - `<Sign>` **`string`** `</Sign>` 

         - `</argAutentica>` 

         - `<argPndListaGOPDetallada>` 

            - `<Aduana>` **`string`** `</Aduana>` 

            - `<LugarOperativo>` **`string`** `</LugarOperativo>` 

         - `</argPndListaGOPDetallada>` 

      - `</ PndListaGOPDetallada>` 

   - `</soap:Body>` 

- `</soap:Envelope>` 

##### **Parametros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argAutentica|Información para la conexión.|Autenticacion|
|argPndListaGOPDetallada|Contiene los parámetros de<br>Entrada|InPndListaGOPDetallada|



##### **Clase Authenticacion** 

|**PROPIEDAD**|**DESCRIPCION**|**TIPO**|**VALOR**|**OBLIG.**|
|---|---|---|---|---|
|Cuit|Cuit del Agente|C(11)|Cuit de la empresa de Conexión|S|



Página 9 de 60 

|TipoAgente|Tipo de Agente|C(4)|DEPO|S|
|---|---|---|---|---|
|UsuRol|Rol|C(14)|EXTE|S|
|Token|Token|-|Token devuelto por el  WsAA|S|
|Sign|Firma|-|Firma devuelto por el WsAA|S|



##### **Clase InPndListaGOPDetallada** 

|**PROPIEDAD**|**DESCRIPCION**|**TIPO**|**VALOR**|**OBLIG.**|
|---|---|---|---|---|
|Aduana|Código de Aduana|C(3)|Codigo de Aduana|S|
|LugarOperativo|Código de Lugar<br>Operativo|C(5)|Codigo de Lugar Operativo|S|



#### **Estructura del Mensaje de Salida** 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
```

```
<soap:Body>
```

```
<PndListaGOPDetalladaResponse xmlns="http://tempuri.org/">
```

```
<PndListaGOPDetalladaResult>
<Recibo>
<CodErr>int</CodErr>
<DescErr>string</DescErr>
<DescAdicErr>string</DescAdicErr>
</Recibo>
<Pendientes>
<IdDecla>string</IdDecla>
<IdDecla>string</IdDecla>
...
...
```

```
<IdDecla>string</IdDecla>
</Pendientes>
```

```
</PndListaGOPDetalladaResult>
</PndListaGOPDetalladaResponse>
```

```
</soap:Body>
```

```
</soap:Envelope>
```

##### **Clase RptaPndListaGOPDetallada** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|Recibo|Informacion del Recibo|Recibo|



Página 10 de 60 

|Pendientes|Lista de Pendiente|Pendiente||
|---|---|---|---|
|**Clase Reci**|**bo**|||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO Y LONGITUD**||
|CodErr|Código de Error|N(4)||
|DescErr|Descripción del Error|C(255)||
|DescAdicErr|Descripción adicional|C(255)||
|**Clase Pend**|**iente**|||
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|**VALORES**<br>**POSIBLES**|
|IdDecla|Identificador de la Destinacion|String(16)||



### **LISTAGOPCARATDETA** 

```
 <WebMethod(Description:="   Lista    la  Carátula    de   la
```

```
Destinación   Detallada.")> _
```

```
Public Function ListaGOPCaratDeta (ByVal argAutentica As Autenticacion, _
```

```
ByVal argListaGOPCaratDeta As _
InListaGOPCaratDeta) As _
```

```
RtaListaGOPCaratDeta
```

#### **Estructura del Mensaje de Entrada** 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
```

```
<soap:Body>
<ListaGOPCaratDeta xmlns="http://tempuri.org/">
<argAutentica>
<Cuit>string</Cuit>
<TipoAgente>string</TipoAgente>
<UsuRol>string</UsuRol>
<Token>string</Token>
<Sign>string</Sign>
```

```
</argAutentica>
<argListaGOPCaratDeta>
<Aduana>string</Aduana>
```

```
<LugarOperativo>string</LugarOperativo>
<IdDecla>string</IdDecla>
</argListaGOPCaratDeta>
</ListaGOPCaratDeta>
</soap:Body>
</soap:Envelope>
```

Página 11 de 60 

##### **Parametros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argAutentica|Información para la conexión.|Autenticacion|
|argListaGOPCaratDeta|Contiene los parámetros de<br>Entrada|InListaGOPCaratDeta|



##### **Clase Authenticacion** 

|**PROPIEDAD**|**DESCRIPCION**|**TIPO**|**VALOR**|**OBLIG.**|
|---|---|---|---|---|
|Cuit|Cuit del Agente|C(11)|Cuit de la empresa de Conexión|S|
|TipoAgente|Tipo de Agente|C(4)|DEPO|S|
|UsuRol|Rol|C(14)|EXTE|S|
|Token|Token|-|Token devuelto por el  WsAA|S|
|Sign|Firma|-|Firma devuelto por el WsAA|S|



##### **Clase InListaGOPCaratDeta** 

|**PROPIEDAD**|**DESCRIPCION**|**TIPO**|**VALOR**|**OBLIG.**|
|---|---|---|---|---|
|Aduana|Código de Aduana|C(3)|Codigo de Aduana|S|
|LugarOperativo|Código de Lugar<br>Operativo|C(5)|Codigo de Lugar Operativo|S|
|IdDecla|Identificador de la<br>Destinacion|C(16)|Identificador de la Destinacion|S|



#### **Estructura del Mensaje de Salida** 

<mark><?xml version="1.0" encoding="utf-8"?> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"</mark> <u><mark>xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"></mark></u> <mark><soap:Body> <ListaGOPCaratDetaResponse xmlns="http://tempuri.org/"> <ListaGOPCaratDetaResult> <Recibo> <CodErr></mark> **<mark>int</mark>** <mark></CodErr> <DescErr></mark> **<mark>string</mark>** <mark></DescErr> <DescAdicErr></mark> **<mark>string</mark>** <mark></DescAdicErr> </Recibo> <Declaracion></mark> 

Página 12 de 60 

<mark><IdDecla></mark> **<mark>string</mark>** <mark></IdDecla> <CodAduReg></mark> **<mark>string</mark>** <mark></CodAduReg> <CodTipDecla></mark> **<mark>string</mark>** <mark></CodTipDecla> <CodImpoExpo></mark> **<mark>string</mark>** <mark></CodImpoExpo> <NomImpoExpo></mark> **<mark>string</mark>** <mark></NomImpoExpo> <CuitImpoExpo></mark> **<mark>string</mark>** <mark></CuitImpoExpo> <CuitDesp></mark> **<mark>string</mark>** <mark></CuitDesp> <CuitTransp></mark> **<mark>string</mark>** <mark></CuitTransp></mark> 

Página 13 de 60 


![](images/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf-0014-00.png)


`<NomProvDest>` **`string`** `</NomProvDest` Página 13 `>` de 53 

```
<CodViaMedTransp>string</CodViaMedTransp>
<IdDecSumaria>string</IdDecSumaria>
<IdDepoAlmac>string</IdDepoAlmac>
<CodAduOrigDest>string</CodAduOrigDest>
<CodPaisOrigDest>string<CodPaisOrigDest>
<CodDivisaSeg>string</CodDivisaSeg>
<CodDivisaFle>string</CodDivisaFle>
<CodDivisaFob>string</CodDivisaFob>
<FacilidadPago>string</FacilidadPago>
<FechCierreVta>Date</FechCierreVta>
<FechOfic>Date</FechOfic>
<FechCump>Date</FechCump>
<MotAnulac>string</MotAnulac>
<CodCondVta>string</CodCondVta>
<MontoFobTotDol>double</MontoFobTotDol>
<MontoFob>double</MontoFob>
<MontoSeg>double</MontoSeg>
<MontoFlete>double</MontoFlete>
<CodCondInsIva>string</CodCondInsIva>
<MotDestSusp>string</MotDestSusp>
<CantDiasAutDestSusp>int</CantDiasAutDestSusp>
<CantDiasProrrDestSusp>int</CantDiasProrrDestSusp>
<FechVencDestSusp>Date</FechVencDestSusp>
<CantBultos>int</CantBultos>
<PesoBrutoBultos>double</PesoBrutoBultos>
<CodDeposito>string</CodDeposito>
<MatMedTransp>string</MatMedTransp>
<CodPaisMedTransp>string</CodPaisMedTransp>
<CodPuertoCompAerea>string</CodPuertoCompAerea>
<NroGuia>string</NroGuia>
<FechLlegMedTransp>Date</FechLlegMedTransp>
<CodEstDecla>string</CodEstDecla>
<MontoBaseImponible>double</MontoBaseImponible>
<IndFaltaSob>string</IndFaltaSob>
<IndAfecTran>string</IndAfecTran>
<CodTipProc>string</CodTipProc>
<CotizDivisa>double </CotizDivisa>
<IdPreDespacho>string </IdPreDespacho>
<Embarques>
<Embarque>
< IdDocTransp>string</IdDocTransp >
< IdVehiculo>string</ IdVehiculo>
< FechEmb>string</FechEmb >
</Embarque>
<Embarque>
< IdDocTransp>string</IdDocTransp >
< IdVehiculo>string</ IdVehiculo>
< FechEmb>string</FechEmb
> </Embarque>...
...
```

Página 15 de 60 

Página 14 de 53 


![](images/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf-0016-01.png)


```
<Embarque>
```

```
< IdDocTransp>string</IdDocTransp >
```

```
< IdVehiculo>string</ IdVehiculo>
```

```
< FechEmb>string</FechEmb >
```

```
</Embarque>
```


![](images/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf-0017-00.png)



![](images/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf-0017-01.png)


<!-- Start of picture text -->
Página 16 de 53<br></Embarques><br><!-- End of picture text -->

Página 17 de 60 

```
<MarcasYNumeros>
<Bulto>
<NroLinea>int</NroLinea>
<CodEmbalaje>string</CodEmbalaje>
<CodTipEmbalaje>string</CodTipEmbalaje>
<NroBultos>string</NroBultos>
<CantDecla>int</CantDecla><CantCump>int</CantCump>
<CantDispo>int</CantDispo>
<PesoCump>double</PesoCump>
<CodUniMedida>string</CodUniMedida>
</Bulto>
<Bulto>
<NroLinea>int</NroLinea>
<CodEmbalaje>string</CodEmbalaje>
<CodTipEmbalaje>string</CodTipEmbalaje>
<NroBultos>string</NroBultos>
<CantDecla>int</CantDecla><CantCump>int</CantCump>
<CantDispo>int</CantDispo>
<PesoCump>double</PesoCump>
<CodUniMedida>string</CodUniMedida>
</Bulto>...
...
...
<Bulto>
<NroLinea>int</NroLinea>
<CodEmbalaje>string</CodEmbalaje>
<CodTipEmbalaje>string</CodTipEmbalaje>
<NroBultos>string</NroBultos>
<CantDecla>int</CantDecla><CantCump>int</CantCump>
<CantDispo>int</CantDispo>
<PesoCump>double</PesoCump>
<CodUniMedida>string</CodUniMedida> </Bulto>
</MarcasYNumeros>
<Documentos>
<Documento>
<CodDoc>string</CodDoc>
<PresDocPresenta>string</PresDocPresenta>
<RefDoc>string</RefDoc>
</Documento>
<Documento>
<CodDoc>string</CodDoc>
<PresDocPresenta>string</PresDocPresenta>
<RefDoc>string</RefDoc>
</Documento>...
...
```


![](images/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf-0018-01.png)


```
<Documento>
```

```
<CodDoc>string</CodDoc>
```

```
<PresDocPresenta>string</PresDocPresenta>
<RefDoc>string</RefDoc>
```


![](images/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf-0019-03.png)


Página 19 de 60 

```
    </Documento>
</Documentos>
<DatosComplementarios>
<DatoComplementario>
<CodDato>string</CodDato >
<SufValDatoComp>string</SufValDatoComp>
<Valor>string</Valor>
</DatoComplementario>
<DatoComplementario>
<CodDato>string</CodDato >
<SufValDatoComp>string</SufValDatoComp>
<Valor>string</Valor>
</DatoComplementario>...
...
...
<DatoComplementario>
<CodDato>string</CodDato >
<SufValDatoComp>string</SufValDatoComp>
<Valor>string</Valor>
</DatoComplementario>
</DatosComplementarios>
<Terceros>
<Tercero>
<CodTipDoc>string</CodTipDoc>
<NroDoc>string</NroDoc>
<Nombre>string</Nombre>
<Domicilio>string</Domicilio>
</Tercero>
<Tercero>
<CodTipDoc>string</CodTipDoc>
<NroDoc>string</NroDoc>
<Nombre>string</Nombre>
<Domicilio>string</Domicilio>
</Tercero>...
...
...
<Tercero>
<CodTipDoc>string</CodTipDoc>
<NroDoc>string</NroDoc>
<Nombre>string</Nombre>
<Domicilio>string</Domicilio>
</Tercero>
</Terceros>
<Beneficios>
<Beneficio>
<CodConcep>string</CodConcep>
<MontoBenef>double</MontoBenef>
<AutPago>string</AutPago>
```

Página 20 de 60 

```
</Beneficio>
</Beneficios>
```

Página 21 de 60 


![](images/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf-0022-00.png)


###### `<Reintegros>` 

```
<Reintegro>
```

```
<IdDevo>string</IdDevo>
```

```
<NroCompDevo>int</NroCompDevo>
```

```
<CodTipCompDevo>string</CodTipCompDevo>
```

Página 22 de 60 


![](images/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf-0023-00.png)


Página 23 de 60 

```
<CodClasDevo>string</CodClasDevo>
<CodMotDevo>string</CodMotDevo >
<FechCrea>date</FechCrea>
<FechEstado>date</FechEstado>
<CodDivisa>string</CodDivisa>
<ImpDevo>double</ImpDevo>
</Reintegro>
<Reintegro>
<IdDevo>string</IdDevo>
<NroCompDevo>int</NroCompDevo>
<CodTipCompDevo>string</CodTipCompDevo>
<CodClasDevo>string</CodClasDevo>
<CodMotDevo>string</CodMotDevo >
<FechCrea>date</FechCrea>
<FechEstado>date</FechEstado>
<CodDivisa>string</CodDivisa>
<ImpDevo>double</ImpDevo>
</Reintegro> ...
...
...
<Reintegro>
<IdDevo>string</IdDevo>
<NroCompDevo>int</NroCompDevo>
<CodTipCompDevo>string</CodTipCompDevo>
<CodClasDevo>string</CodClasDevo>
<CodMotDevo>string</CodMotDevo >
<FechCrea>date</FechCrea>
<FechEstado>date</FechEstado>
<CodDivisa>string</CodDivisa>
<ImpDevo>double</ImpDevo>
</Reintegro>
</Reintegros>
</Declaracion>
</ListaGOPCaratDetaResult>
</ ListaGOPCaratDetaResponse>
</soap:Body>
</soap:Envelope>
```

##### **Clase RptaListaGOPCaratDeta** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|Recibo|Informacion del Recibo|Recibo|
|Declaracion|Lista de Pendiente|Declaracion|
|**Clase Reci**|**bo**||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO Y LONGITUD**|



Página 24 de 

60 

|CodErr|Código de Error|N(4)|
|---|---|---|
|DescErr|Descripción del Error|C(255)|
|DescAdicErr|Descripción adicional|C(255)|



##### **Clase Declaracion** 

|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|---|---|---|
|Beneficios|Lista Beneficio.|Beneficio|
|CantBultos|Total de Bultos.|N(9)|
|CantDiasAutDest<br>Susp|Cantidad de Días Autorizados<br>Destinación Suspensiva .|N(4)|
|CantDiasProrrDes<br>tSusp|Cantidad de Días de prorroga de la<br>destinación suspensiva.|N(4)|
|CodAduOrigDest|Código de Aduana de Origen / Destino.|C(3)|
|CodAduReg|Código de Aduana de Registro.|C(3)|
|CodCondInsIva|Condición de Inscripción en IVA.|C(1)|
|CodCondVta|Condición de Venta.|C(4)|
|CodDeposito|Código de Deposito.|C(5)|
|CodDivisaFle|Divisa Flete.|C(3)|
|CodDivisaFob|Divisa FOB.|C(3)|
|CodDivisaSeg|Divisa Seguro.|C(3)|
|CodEstDecla|Código de Estado de la Declaración.|C(4)|
|CodImpoExpo|Indicador de Importación / Exportación.<br>(I/E)|C(1)|
|CodPaisMedTran<br>sp|País del medio de transporte.|C(3)|
|CodPaisOrigDest|Código de País de Origen / Destino.|C(3)|
|CodPuertoCompA<br>erea|Puerto /Compañía Aérea.|C(5)|
|CodTipDecla|Tipo de Declaración.|C(4)|



Página 25 de 

60 

|CodTipProc|Código de Tipo de Procedimiento.|C(3)|
|---|---|---|
|CodViaMedTrans<br>p<br>|Vía de Transporte.|C(1)|
|CotizDivisa|||
||Cotización|N(12,6)|
|CuitDesp|Cuit Despachante.|C(11)|
|CuitImpoExpo|Cuit Importador/Exportador.|C(11)|
|CuitTransp|Cuit Agente de Transporte.|C(11)|
|DatosComplemen<br>tarios|Lista de DatosComplementario.|DatosComplementario.|
|Documentos|Lista de  Documento.|Documento|
|Embarques|Lista de Embarque.|Embarque.|
|FacilidadPago|Facilidad de Pago (S/N).|C(1)|
|FechCierreVta|Fecha de Cierre de Venta.|Date|
|FechCump|Fecha de Cumplido.|Date|
|FechLlegMedTran<br>sp|Fecha de llegada del medio de<br>transporte.|Date|
|FechOfic|Fecha de Oficialización.|Date|
|FechVencDestSu<br>sp|Fecha de vencimiento de la destinación<br>suspensiva.|Date|
|IdDecla|Identificación de la Declaración.|C(16)|
|IdDecSumaria|Identificador de la Declaración Sumaria.|C(16)|
|IdDepoAlmac|Identificación del depósito de<br>Almacenamiento.|C(16)|
|IdPreDespacho|Identificador externo para interfases.|C(20)|
|IndAfecTran|Indicador de Afectación de<br>transacciones.|C(1)|
|IndFaltaSob|Indicador Faltante / Sobrante.|C(1)|
|MarcasYNumeros|<br>Lista de Bulto|Bulto|
|MatMedTransp|Matricula del medio de transporte.|C(20)|



Página 26 de 

60 

|MontoBaseImponi <br>ble|Monto Base Imponible.||N(18,2)|
|---|---|---|---|
|MontoFlete|Valor Flete Total.||N(18,2)|
|MontoFob|Valor Fob Total.||N(18,2)|
|MontoFobTotDol|Valor Fob total en Dolares.||N(18,2)|
|MontoSeg|Valor Seguro Total.||N(18,2)|
|MotAnulac|Motivo de Anulación.||C(40)|
|MotDestSusp|Motivo Destinación Suspensiva.||C(11)|
|NomImpoExpo|Nombre Importador/Exportador.||C(30)|
|NomProvDest|Proveedor / Destinatario.||C(50)|
|NroGuia|Numero de Guía / Nro del Titulo.||C(18)|
|PesoBrutoBultos|Peso Bruto Total.||N(12,3)|
|Reintegros|Lista de Reintegro||Reintegro|
|Terceros|Lista de Tercero||Tercero|
|**Clase Terce**|**ro**<br>|||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO Y**|**LONGITUD**|
|CodTipDoc|Tipo de Documento.|C(4)||
|Domicilio|Domicilio.|C(50)||
|Nombre|Nombre.|C(30)||
|NroDoc|Numero de Documento.|C(11)||
|**Clase DatoC**|**omplementario**|||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO Y**|**LONGITUD**|
|CodDato|Código Dato.|C(16)||
|SufValDatoComp|Sufijo Dato Complementario.|C(1)||
|Valor|Valor del Dato.|C(40)||
|CodDato|Código Dato.|C(16)||
|**Clase Emba**|**rque**<br>|||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO Y**|**LONGITUD**|
|FechEmb|Fecha de Embarque.|Date||



Página 27 de 

60 

|IdDocTransp <br>IdVehiculo|Documento de Transporte.<br>Identificación del Vehiculo.|C(39)<br>C(20)|
|---|---|---|
|**Clase Docu**|**mento**||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO Y LONGITUD**|
|CodDoc|Documento.|C(16)|
|PresDocPresenta|Presencia.|C(1)|
|RefDoc|Referencia.|C(39)|
|**Clase Reint**|**egro**||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO Y LONGITUD**|
|CodClasDevo|Clase de Devolución.|C(3)|
|CodDivisa|Código de Moneda.|C(3)|
|CodMotDevo|Motivo de la devolución.|C(3)|
|**Clase Bulto**|||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO Y LONGITUD**|
|CantCump|Cantidad de Bultos Cumplidos.|N(9)|
|CantDecla|Cantidad de Bultos Declarados.|N(9)|
|CantDispo|Cantidad de Bultos Disponibles.|N(9)|
|CodEmbalaje|Código de Embalaje.|C(2)|
|CodTipEmbalaje|Tipo de Embalaje.|C(1)|
|CodUniMedida|Unidad de Medida.|C(2)|
|NroBultos|Marcas y Números de los Bultos.|C(100)|
|NroLinea|Nro de Linea.|N(3)|
|PesoCump|Peso de los Bultos / Peso Cumplido.|N(12,3)|
|PesoPrecum <br>**Clase Benef**|Peso de los Bultos Precumplido.<br>**icio**|N(12,3)|



### **LISTAGOPITEMSDETA** 

Página 28 de 

60 

```
 <WebMethod(Description:="   Lista     los Ítems     de   la
```

```
Destinación   Detallada.")> _
```

```
Public Function ListaGOPItemsDeta (ByVal argAutentica As Autenticacion, _
```

```
ByVal argListaGOPItemsDeta As _
```

```
InListaGOPItemsDeta) As _
```

```
RtaListaGOPItemsDeta
```

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO Y LONGITUD**|
|---|---|---|
|AutPago|Autorización de Pago.|C(1)|
|CodConcep|Código de Concepto.|C(3)|
|MontoBenef|Monto Beneficio.|N(18,2)|



#### **Estructura del Mensaje de Entrada** 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
```

```
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
```

- `<soap:Body>` 

   - `<ListaGOPItemsDeta xmlns="http://tempuri.org/">` 

      - `<argAutentica>` 

         - `<Cuit>` **`string`** `</Cuit>` 

         - `<TipoAgente>` **`string`** `</TipoAgente>` 

         - `<UsuRol>` **`string`** `</UsuRol> <Token>` **`string`** `</Token> <Sign>` **`string`** `</Sign>` 

      - `</argAutentica>` 

      - `<argListaGOPItemsDeta>` 

         - `<Aduana>` **`string`** `</Aduana>` 

         - `<LugarOperativo>` **`string`** `</LugarOperativo>` 

```
<IdDecla>string</IdDecla>
```

```
<NroLote>string</NroLote>
```

- `</argListaGOPItemsDeta>` 

```
</ListaGOPItemsDeta>
</soap:Body>
</soap:Envelope>
```

##### **Parametros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argAutentica|Información para la conexión.|Autenticacion|
|argListaGOPItemsDeta|Contiene los parámetros de<br>Entrada|InListaGOPItemsDeta|
|**Clase Authenticacio**|**n**||
|**PROPIEDAD**<br>**DESCRIPCION**|**TIPO**<br>**VALOR**|**OBLIG.**|



Página 29 de 

60 

|Cuit|Cuit del Agente|C(11)|Cuit de la empresa de Conexión|S|
|---|---|---|---|---|
|TipoAgente|Tipo de Agente|C(4)|DEPO|S|
|UsuRol|Rol|C(14)|EXTE|S|
|Token|Token|-|Token devuelto por el  WsAA|S|
|Sign|Firma|-|Firma devuelto por el WsAA|S|
|**Clase I**|**nListaGOPItemsD**|**eta**|||
|**PROPIEDAD**|**DESCRIPCION**|**TIPO**|**VALOR**|**OBLIG.**|
|Aduana|Código de Aduana|C(3)|Codigo de Aduana|S|
|LugarOperativo|Código de Lugar<br>Operativo|C(5)|Codigo de Lugar Operativo|S|
|IdDecla|Identificador de la<br>Destinacion|C(16)|Identificador de la Destinacion|S|
|NroLote|Nro de Lote a<br>trasmitir|N(3)|Nro de lote a trasmitir|S|



#### **Estructura del Mensaje de Salida** 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
```

```
<soap:Body>
< ListaGOPItemsDetaResponse xmlns="http://tempuri.org/">
< ListaGOPItemsDetaResult>
<Recibo>
<CodErr>int</CodErr>
<DescErr>string</DescErr>
<DescAdicErr>string</DescAdicErr>
</Recibo>
<Items>
<IdDecla>string</IdDecla>
<NroLote>int</NroLote>
<IndUltLote>string</IndUltLote>
<Items>
<Item>
<NroItem>int</NroItem>
<PosArancelaria>string</PosArancelaria>
<CodUniDecla>string</CodUniDecla>
```

Página 30 de 

60 

```
<CantUniDecla>double</CantUniDecla>
<MontoFobDivisa>double</MontoFobDivisa>
<MontoFobDol>double</MontoFobDol>
<PrecioUnitario>double</PrecioUnitario>
<PesoNetoKilos>double</PesoNetoKilos>
<CodPaisOrigDest>string</CodPaisOrigDest>
<CodPaisProc>string</CodPaisProc>
<CodEstMercad>string</CodEstMercad>
<PosArancGattNaladisa>string</PosArancGattNaladisa>
<Acuerdo>string</Acuerdo>
<MontoFleteDivisa>double</MontoFleteDivisa>
<MontoSeguroDivisa>double</MontoSeguroDivisa>
<MontoAjusteIncluirDol>double</MontoAjusteIncluirDol>
<MontoAjusteDeducirDol>double</MontoAjusteDeducirDol>
<CodUniEstad>string</CodUniEstad>
<MontoBaseImpDol>double</MontoBaseImpDol>
<CantUniDerechoEspecif>double</CantUniDerechoEspecif>
<CantEstadistica>double</CantEstadistica>
<CodUniDerechoEspecif>string</CodUniDerechoEspecif>
<InsumosImpTemp>double</InsumosImpTemp>
<InsumosImpAConsumo>double</InsumosImpAConsumo>
<CoefExpo>double</CoefExpo>
<IndCalidadDistStand>string</IndCalidadDistStand>
<IndPagoRegalias>string</IndPagoRegalias>
<CodTipItem>string</CodTipItem>
<CodProducto>string</CodProducto>
<NroItemCancel>int</ NroItemCancel>
<DeclaCancel>string</DeclaCancel>
<PosArancCancel>string</PosArancCancel>
<FechMomImp>date</FechMomImp>
<CantCancel>double</CantCancel>
<BaseImponibleDivisa>double</BaseImponibleDivisa>
<PrecioOficialDol>double</PrecioOficialDol>
<CodUniPrecioOficial>string</CodUniPrecioOficial>
<MontoDispoACancelar>double</MontoDispoACancelar>
<DocumentosItem>
<DocumentoItem>
<CodDoc>string</CodDoc>
<PresDocPresenta>string</PresDocPresenta>
<RefDoc>string</RefDoc>
</DocumentoItem>...
...
...
<DocumentoItem>
<CodDoc>string</CodDoc>
<PresDocPresenta>string</PresDocPresenta>
<RefDoc>string</RefDoc>
</DocumentoItem>
</DocumentosItem>
<DatosComplementariosItem>
```

Página 31 de 60 

```
<DatoComplementarioItem>
```

```
<CodDato>string</CodDato>
```

- `<SufValDatoComp>` **`string`** `</SufValDatoComp>` 

```
<Valor>string</Valor>
```

- `</DatoComplementarioItem> ...` 

Página 32 de 

60 

```
...
...
<DatoComplementarioItem>
<CodDato>string</CodDato>
<SufValDatoComp>string</SufValDatoComp>
<Valor>string</Valor>
</DatoComplementarioItem>
</DatosComplementariosItem>
<BeneficiosItem>
<BeneficioItem>
<CodConcep>string</CodConcep>
<MontoBenef>double</MontoBenef>
<AutPago>string</AutPago> </BeneficioItem>...
...
...
<BeneficioItem>
<CodConcep>string</CodConcep>
<MontoBenef>double</MontoBenef>
<AutPago>string</AutPago>
</BeneficioItem>
</BeneficiosItem>
<LiquidacionesItem>
<LiquidacionItem>
<CodConcep>string</CodConcep>
<CodTipOblig>string</CodTipOblig>
<CodMotGar>string</CodMotGar>
<BaseImpConc>double</BaseImpConc>
<CoefConcep>decimal</CoefConcep>
<MontoConcep>double</MontoConcep>
</LiquidacionItem>...
...
...
<LiquidacionItem>
<CodConcep>string</CodConcep>
<CodTipOblig>string</CodTipOblig>
<CodMotGar>string</CodMotGar>
<BaseImpConc>double</BaseImpConc>
<CoefConcep>decimal</CoefConcep>
<MontoConcep>double</MontoConcep></LiquidacionItem>
</LiquidacionesItem>
<VentajasItem>
<VentajaItem>
<CodVen>string</CodVen>
</VentajaItem>...
...
...
<VentajaItem>
<CodVen>string</CodVen>
</VentajaItem>
```

Página 33 de 

60 

- `</VentajasItem> <SubItems> <Subitem>` 

Página 34 de 

60 

```
<NroSubitem>int</NroSubitem>
<MontoFob>double</MontoFob>
<CantDecla>double</CantDecla>
<PrecUniDol>double</PrecUniDol>
<SufijosVal>string</SufijosVal>
<CantUniDereEspecif>string</CantUniDereEspecif>
<CodProducto>string</CodProducto>
<SubitemRef>int</SubitemRef >
<MontoFobDol>double</MontoFobDol>
<CantEstadistica>double</CantEstadistica>
<MarcaModVer>string</MarcaModVer>
</Subitem>
</SubItems>
</Item>
</Items>
...
...
</Items>
</ListaGOPItemsDetaResult>
</ListaGOPItemsDetaResponse>
</soap:Body>
</soap:Envelope>
```

##### **Clase RptaListaGOPItemsDeta** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|Recibo|Informacion del Recibo|Recibo|
|Items|Informacion de los Items|Items|



##### **Clase Recibo** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO Y LONGITUD**|
|---|---|---|
|CodErr|Código de Error|N(4)|
|DescErr|Descripción del Error|C(255)|
|DescAdicErr|Descripción adicional|C(255)|



|**Clase Item**|**s**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|IdDecla|Identificador de la Destinacion|String(16)|
|IndUltLote|Indicativo de ultimo lote (S/N)|C(1)|
|Items|Lista de Item|Item|
|NroLote|Nro de Lote|N(3)|



|**Clase Item**|||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|Acuerdo|Acuerdo.|C(16)|
|BaseImponibleDiv<br>isa|Monto Base Imponible Divisas.|N(18,2)|
|BeneficiosItem|Lista de BeneficioItem|BeneficioItem|



Página 35 de 

60 

|CantCancel|Cantidad de Unidad Cancelada.|N(18,2)|
|---|---|---|
|CantEstadistica|Cantidad Unidad Estadística.|N(18,2)|
|CantUniDecla|Cantidad Declarada.|N(18,2)|
|CantUniDerechoE<br>specif|Cantidad Unidad de Derecho<br>Específico.|N(18,2)|
|CodEstMercad|Estado de la mercadería.|C(1)|
|CodPaisOrigDest|País Origen / Destino.|C(3)|
|CodPaisProc|País de Procedencia.|C(3)|
|CodProducto|Código EAN.|C(14)|
|CodTipItem|Tipo de Item.|C(1)|
|CodUniDecla|Código de Unidad Declarada.|C(2)|
|CodUniDerechoE<br>specif|Unidad de Derecho Específico.|C(2)|
|CodUniEstad|Unidad Estadística.|C(2)|
|CodUniPrecioOfic <br>ial|Unidad Precio Oficial.|C(2)|
|CoefExpo|Coeficiente Exportación.|N(12,6)|
|DatosComplemen<br>tariosItem|Lista de DatoComplementarioItem|DatoComplement<br>arioItem|
|DeclaCancel|Declaración Cancelada.|C(16)|
|DocumentosItem|Lista de DocumentoItem|DocumentoItem|
|FechMomImp|Fecha Momento Imponible.|Date|
|IndCalidadDistSta<br>nd|Calidad Distinta a la Standard.|C(1)|
|IndPagoRegalias|Pago Canones / Regalías.|C(1)|
|InsumosImpACon<br>sumo|Insumos Importados a consumo.|N(18,2)|
|InsumosImpTemp|Insumos Importados temporales.|N(18,2)|



Página 36 de 

60 

|LiquidacionesItem|Lista de LiquidacionItem|LiquidacionItem|
|---|---|---|
|MontoAjusteDedu<br>cirDol|Valor Ajuste a Deducir.|N(18,2)|
|MontoAjusteInclui<br>rDol|Valor Ajuste a Incluir.|N(18,2)|
|MontoBaseImpDo<br>l<br>MontoDispoACan|Monto Base Imponible en dólares.|N(18,2)|
|<br>celar|Monto Disponible a Cancelar.|N(18,2)|
|MontoFleteDivisa|Valor Flete.|N(18,2)|
|MontoFobDivisa|Valor Fob del Item.|N(18,2)|
|MontoFobDol|Valor Fob del Item en dólares.|N(18,2)|
|MontoSeguroDivi <br>sa|Valor Seguro.|N(18,2)|
|NroItem|Nro de Item.|N(4)|
|NroItemCancel|Item Cancelado.|N(4)|
|PesoNetoKilos|Peso Neto.|N(12,3)|
|PosArancCancel|Posición Arancelaria Cancelada.|C(16)|
|PosArancelaria|Código de Posición Arancelaria.|C(16)|
|PosArancGattNal<br>adisa|Posición Naladi/Naladisa.|C(16)|
|PrecioOficialDol|Precio Oficial Dólares.|N(18,2)|
|PrecioUnitario|Precio Unitario.|N(21,5)|
|SubItems|Lista de SubItem|SubItem|
|VentajasItem|Lista de VentajaItem|VentajaItem|
|**Clase DatoC**<br>**ATRIBUTO**|**omplementarioItem**<br>**DESCRIPCION**|**TIPO Y LONGITUD**|



Página 37 de 60 

|CodDato|Código Dato.|C(16)|
|---|---|---|
|SufValDatoComp|Sufijo Dato Complementario.|C(1)|
|Valor|Valor del Dato.|C(40)|
|**Clase Docu**|**mentoItem**||
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|CodDoc|Documento.|C(16)|
|PresDocPresenta|Presencia.|C(1)|
|RefDoc|Referencia.|C(39)|
|**Clase Benef**|**icioItem**||
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|AutPago|Autorización de Pago.|C(1)|
|CodConcep|Código de Concepto.|C(3)|
|MontoBenef|Monto Beneficio.|N(18,2)|
|**Clase SubIte**|**m**||
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|CantDecla|Cantidad Unidad Declarada.|N(18,2)|
|CantEstadistica|Cantidad de Unidades Estadística.|N(18,2)|
|CantUniDereEspe<br>cif|Cantidad de Unidades Derecho<br>Específico.|C(40)|
|CodProducto|Código EAN.|C(20)|
|MarcaModVer|Marca, Modelo y Versión.|C(40)|
|MontoFob|Monto Fob.|N(18,2)|
|MontoFobDol|Monto Fob en Dólares.|N(18,2)|
|NroSubitem|Nro de SubItem.|N(4)|
|PrecUniDol|Precio Unitario.|N(21,5)|
|SubitemRef|Subitem de referencia.|N(4)|
|SufijosVal|Sufijo de Valor.|C(250)|



##### **Clase LiquidacionItem** 

|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|---|---|---|
|BaseImpConc|Base Imponible del Concepto.|N(18,2)|
|CodConcep|Tipo de Tributo (Código de Concepto).|C(3)|
|CodMotGar|Motivo de la Garantía.|C(4)|
|CodTipOblig|Modalidad de Liquidación / Tipo de|C(1)|
||Obligación.||
|CoefConcep|Alícuota Base Aplicada / Coeficiente del<br>Concepto.|N(9,6)|
|MontoConcep|Importe Tributo / Monto Concepto.|N(18,2)|



**Clase VentajaItem** 

Página 38 de 60 

|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|---|---|---|
|CodVen|Código de Ventaja.|C(16)|



### **LISTAGOPLIQUIDETA** 

```
 <WebMethod(Description:="   Lista    la  Liquidación   a  nivel
Gral    de una Destinación Detallada.")> _
```

```
Public Function ListaGOPLiquiDeta (ByVal argAutentica As Autenticacion, _
```

```
ByVal argListaGOPLiquiDeta As _
InListaGOPLiquiDeta) As _
RtaListaGOPLiquiDeta
```

#### **Estructura del Mensaje de Entrada** 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
```

- `<soap:Body>` 

   - `<ListaGOPLiquiDeta xmlns="http://tempuri.org/">` 

      - `<argAutentica>` 

         - `<Cuit>` **`string`** `</Cuit>` 

         - `<TipoAgente>` **`string`** `</TipoAgente> <UsuRol>` **`string`** `</UsuRol> <Token>` **`string`** `</Token>` 

         - `<Sign>` **`string`** `</Sign>` 

      - `</argAutentica>` 

```
<argListaGOPLiquiDeta>
```

- `<Aduana>` **`string`** `</Aduana>` 

- `<LugarOperativo>` **`string`** `</LugarOperativo>` 

```
<IdDecla>string</IdDecla>
```

         - `</argListaGOPLiquiDeta>` 

      - `</ListaGOPLiquiDeta>` 

   - `</soap:Body>` 

- `</soap:Envelope>` 

##### **Parametros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argAutentica|Información para la conexión.|Autenticacion|
|argListaGOPLiquiDeta|Contiene los parámetros de<br>Entrada|InListaGOPLiquiDeta|



##### **Clase Authenticacion** 

|**PROPIEDAD**|**DESCRIPCION**|**TIPO**|**VALOR**|**OBLIG.**|
|---|---|---|---|---|
|Cuit|Cuit del Agente|C(11)|Cuit de la empresa de Conexión|S|
|TipoAgente|Tipo de Agente|C(4)|DEPO|S|



Página 39 de 60 


![](images/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf-0040-00.png)


<!-- Start of picture text -->
UsuRol  Rol C(14) EXTE S<br>Token Token - Token devuelto por el  WsAA S<br>Sign Firma - Firma devuelto por el WsAA S<br>Clase InListaGOPLiquiDeta<br>PROPIEDAD DESCRIPCION TIPO VALOR OBLIG.<br>Aduana Código de Aduana C(3) Codigo de Aduana S<br>LugarOperativo C(5) Codigo de Lugar Operativo S<br>Código de Lugar<br>Operativo<br>IdDecla C(16) Identificador de la Destinacion S<br>Identificador de la<br>Destinacion<br><!-- End of picture text -->

#### **Estructura del Mensaje de Salida** 

<mark><?xml version="1.0" encoding="utf-8"?> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"</mark> <u><mark>xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"></mark></u> <mark><soap:Body> <ListaGOPLiquiDetaResponse xmlns="http://tempuri.org/"> <ListaGOPLiquiDetaResult> <Recibo> <CodErr></mark> **<mark>int</mark>** <mark></CodErr> <DescErr></mark> **<mark>string</mark>** <mark></DescErr> <DescAdicErr></mark> **<mark>string</mark>** <mark></DescAdicErr> </Recibo> <Liquidaciones> <IdDecla></mark> **<mark>string</mark>** <mark></IdDecla> <Liquidaciones> <Liquidacion> <NroLiq></mark> **<mark>string</mark>** <mark></NroLiq> <MontoPagar></mark> **<mark>Decimal</mark>** <mark></MontoPagar> <MontoGaran></mark> **<mark>Decimal</mark>** <mark></MontoGaran> <CodDivisa></mark> **<mark>string</mark>** <mark></CodDivisa> <CodEstado></mark> **<mark>string</mark>** <mark></CodEstado> <LiqCarLineas> <LiqCarLinea> <CodConcep></mark> **<mark>string</mark>** <mark></CodConcep></mark> 

Página 40 de 60 

```
<CodTipOblig>string</CodTipOblig>
<CodMotGar>string</CodMotGar>
<MontoConcep>decimal</MontoConcep>
<PagLineas>
<PagLinea>
<CodTipSubcuenta>string</CodTipSubcuenta>
<CodMedDepo>string</CodMedDepo>
<NroMedDepo>string</NroMedDepo>
<ImpDepo>decimal</ImpDepo >
</PagLinea>...
...
...
</PagLineas>
<GarantiaLineas>
<GarantiaLinea>
<IdGar>string</IdGar>
<CodMotGar>string</CodMotGar>
<ImpAfect>double</ImpAfect>
</GarantiaLinea>...
```

```
...
</GarantiaLineas>
</LiqCarLinea>...
...
...
</LiqCarLineas>
</Liquidacion>...
...
...
</Liquidaciones>...
...
</Liquidaciones>
</ListaGOPLiquiDetaResult>
```

- `</ListaGOPLiquiDetaResponse>` 

- `</soap:Body>` 

```
</soap:Envelope>
```

##### **Clase RptaListaGOPLiquiDeta** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|Recibo|Informacion del Recibo|Recibo|
|Liquidaciones|Informacion de las liquidaciones|Liquidaciones|
|**Clase Recib**|**o**||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO Y LONGITUD**|
|CodErr|Código de Error|N(4)|
|DescErr|Descripción del Error|C(255)|



Página 41 de 60 

|DescAdicErr|Descripción adicional|C(255)|
|---|---|---|
|**Clase Liqui**|**daciones**||
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|IdDecla|Identificador de la Destinacion|String(16)|
|Liquidaciones|Lista de Liquidacion|Liquidacion|
|**Clase Liqui**|**dacion**||
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|CodDivisa|Código de Moneda.|C(3)|
|CodEstado|Estado.|C(3)|
|MontoGaran|Total a Garantizar.|N(18,2)|
|MontoPagar|Total Tributo / Monto a Pagar.|N(18,2)|
|NroLiq|Documento de Referencia.|C(16)|
|LiqCarLineas|Lista de LiqCarLinea|LiqCarLinea|
|**Clase LiqC**|**arLinea**||
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|CodConcep|Concepto.|C(3)|
|CodMotGar|Motivo de la Garantía.|C(4)|
|CodTipOblig|Tipo de Obligación.|C(1)|
|MontoConcep|Monto del Concepto.|N(18,2)|
|PagLineas|Lista de PagLinea|PagLinea|
|GarantiaLineas|Lista de GarantiaLinea|GarantaLinea|
|**Clase PagL**|**inea**||
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|CodMedDepo|Medio de Pago.|C(2)|
|CodTipSubcuenta|<br>Tipo de Subcuenta.|C(3)|
|ImpDepo|Importe Depositado.|N(18,2)|
|NroMedDepo|Numero de Medio de Deposito.|C(9)|
|**Clase Gara**|**ntiaLinea**||
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|CodMotGar|Motivo de Garantía.|C(4)|
|IdGar|Identificador de la Garantía.|C(12)|
|ImpAfect|Importe.|N(18,2)|



**LISTAGOPITEMSCANCELADOS** 

Página 42 de 60 

```
 <WebMethod(Description:="   Muestra   todas     las
Destinaciones     que  cancelaron la Destinación-Item
ingresado.")> _
Public Function ListaGOPItemsCancelados(ByVal argAutentica As
Autenticacion,_
```

```
ByVal argListaGOPItemsCancelados As _
InListaGOPItemsCancelados) As _
RtaListaGOPItemsCancelados
```

#### **Estructura del Mensaje de Entrada** 

- `<?xml version="1.0" encoding="utf-8"?>` 

```
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
```

   - `<soap:Body>` 

      - `< ListaGOPItemsCancelados xmlns="http://tempuri.org/">` 

         - `<argAutentica>` 

            - `<Cuit>` **`string`** `</Cuit>` 

            - `<TipoAgente>` **`string`** `</TipoAgente>` 

            - `<UsuRol>` **`string`** `</UsuRol> <Token>` **`string`** `</Token>` 

            - `<Sign>` **`string`** `</Sign>` 

         - `</argAutentica>` 

         - `<argListaGOPItemsCancelados>` 

            - `<Aduana>` **`string`** `</Aduana>` 

            - `<LugarOperativo>` **`string`** `</LugarOperativo>` 

            - `<IdDecla>` **`string`** `</IdDecla>` 

            - `<NroItem>` **`int`** `</NroItem>` 

         - `</argListaGOPItemsCancelados>` 

      - `</ListaGOPItemsCancelados>` 

   - `</soap:Body>` 

- `</soap:Envelope>` 

##### **Parametros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argAutentica|Información para la conexión.|Autenticacion|
|arg<br>ListaGOPItemsCancelados|Contiene los parámetros de<br>Entrada|InListaGOPItemsCancelados|



##### **Clase Authenticacion** 

|**PROPIEDAD**|**DESCRIPCION**|**TIPO**|**VALOR**|**OBLIG.**|
|---|---|---|---|---|
|Cuit|Cuit del Agente|C(11)|Cuit de la empresa de Conexión|S|
|TipoAgente|Tipo de Agente|C(4)|DEPO|S|
|UsuRol|Rol|C(14)|EXTE|S|
|Token|Token|-|Token devuelto por el  WsAA|S|



Página 43 de 60 

|Sign<br>Firma|-<br>Firma devuelto por el WsAA<br>S|
|---|---|



##### **Clase InListaGOPItemsCancelados** 

|**PROPIEDAD**|**DESCRIPCION**|**TIPO**|**VALOR**|**OBLIG.**|
|---|---|---|---|---|
|Aduana|Código de Aduana|C(3)|Codigo de Aduana|S|
|LugarOperativo|Código de Lugar<br>Operativo|C(5)|Codigo de Lugar Operativo|S|
|IdDecla|Identificador de la<br>Destinacion|C(16)|Identificador de la Destinacion|S|
|NroItem|Numero de Item|N|Numero de Item|S|



#### **Estructura del Mensaje de Salida** 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
```

```
<soap:Body>
<ListaGOPItemsCanceladosResponse xmlns="http://tempuri.org/">
<ListaGOPItemsCanceladosResult>
<Recibo>
<CodErr>int</CodErr>
<DescErr>string</DescErr>
<DescAdicErr>string</DescAdicErr>
</Recibo>
<CancelacionesPor>
<IdDecla>string</IdDecla>
<NroItem>int</NroItem>
<CanceladaPor>
<CanceladaPor>
<NroSubitemCancel>int</NroSubitemCancel>
<Declaracion>
<IdDecla>string</IdDecla>
<NroItemCancel>int</NroItemCancel>
<PosAranCancel>string</PosAranCancel>
```

Página 44 de 60 

```
<CantCancel>double</CantCancel>
<FechEstCancel>date</FechEstCancel>
<Expediente>string</Expediente>
<NroOrden>string</NroOrden>
<NroResol></NroResol>
</Declaracion>
</CanceladaPor>...
...
...
</CanceladaPor>
</CancelacionesPor>
</ListaGOPItemsCanceladosResult>
</ListaGOPItemsCanceladosResponse>
</soap:Body>
</soap:Envelope>
```

##### **Clase Rpta ListaGOPItemsCancelados** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|Recibo|Informacion del Recibo|Recibo|
|CancelacionesPor|Informacion de las Cancelaciones|CancelacionesPor|
|**Clase Recib**|**o**||



|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO Y LONGITUD**|
|---|---|---|
|CodErr|Código de Error|N(4)|
|DescErr|Descripción del Error|C(255)|
|DescAdicErr|Descripción adicional|C(255)|
|**Clase Canc**|**elacionesPor**||
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|CanceladaPor|Lista CanceladaPor|CanceladaPor|
|IdDecla|Identificación de la Declaración|C(16)|
|NroItem|Nro de Item|N(4)|
|**Clase Canc**|**eladaPor**||
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|NroSubitem|Nro de SubItem Cancelado.|N(4)|
|Declaracion|Del tipo DeclaCancel|DeclaCancel|
|**Clase Decl**|**aCancel**||
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|CantCancel|Cantidad Unidad Cancelada.|N(24,6)|
|CodEstCancel|Estado de la Cancelación.|C(3)|
|Expediente|Expediente.|C(14)|
|NroResol|Numero de Resolución.|C(10)|



Página 45 de 60 

|FechEstCancel|Fecha de Estado de la Cancelación.|Date|
|---|---|---|
|IdDecla|Identificador Externo de la Declaración<br>Cancelada.|C(16)|
|NroItemCancel|Nro de Item Cancelado.|N(4)|
|NroOrden|Nro de Orden.|N(2)|
|PosAranCancel|Posición Arancelaria Cancelada.|C(16)|



### **LISTAGOPCANCELAA** 

```
 <WebMethod(Description:="   Muestra   todas     las
Destinaciones   a    lasque cancelada la Destinación-Item
ingresado.")> _
```

```
Public Function ListaGOPCancelaA (ByVal argAutentica As Autenticacion,_
```

```
ByVal argListaGOPCancelaA As _
```

```
InListaGOPCancelaA) As _
```

```
RtaListaGOPCancelaA
```

#### **Estructura del Mensaje de Entrada** 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
```

- `<soap:Body>` 

```
<ListaGOPCancelaA xmlns="http://tempuri.org/">
```

```
<argAutentica>
```

```
<Cuit>string</Cuit>
```

   - `<TipoAgente>` **`string`** `</TipoAgente> <UsuRol>` **`string`** `</UsuRol>` 

   - `<Token>` **`string`** `</Token>` 

   - `<Sign>` **`string`** `</Sign>` 

- `</argAutentica>` 

- `<argListaGOPCancelaA>` 

   - `<Aduana>` **`string`** `</Aduana>` 

   - `<LugarOperativo>` **`string`** `</LugarOperativo>` 

```
<IdDecla>string</IdDecla>
```

```
<NroItem>int</NroItem>
```

   - `</argListaGOPCancelaA>` 

- `</ListaGOPCancelaA>` 

```
</soap:Body>
```

```
</soap:Envelope>
```

**Parametros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argAutentica|Información para la conexión.|Autenticacion|



Página 46 de 60 


![](images/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf-0047-00.png)


<!-- Start of picture text -->
Contiene los parámetros de<br>InListaGOPCancelaA<br>Entrada<br>ArgListaGOPCancelaA<br>Clase Authenticacion<br>PROPIEDAD DESCRIPCION TIPO VALOR OBLIG.<br>Cuit Cuit del Agente C(11) Cuit de la empresa de Conexión S<br>TipoAgente  Tipo de Agente C(4) DEPO S<br>UsuRol  Rol C(14) EXTE S<br>Token Token - Token devuelto por el  WsAA S<br>Sign Firma - Firma devuelto por el WsAA S<br>Clase InListaGOPCancelaA<br>PROPIEDAD DESCRIPCION TIPO VALOR OBLIG.<br>Aduana Código de Aduana C(3) Codigo de Aduana S<br>LugarOperativo C(5) Codigo de Lugar Operativo S<br>Código de Lugar<br>Operativo<br>IdDecla C(16) Identificador de la Destinacion S<br>Identificador de la<br>Destinacion<br>NroItem Numero de Item N Numero de Item S<br><!-- End of picture text -->

**Estructura del Mensaje de Salida** 

Página 47 de 60 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
<ListaGOPCancelaAResponse xmlns="http://tempuri.org/">
<ListaGOPCancelaAResult>
<Recibo>
<CodErr>int</CodErr>
<DescErr>string</DescErr>
<DescAdicErr>string</DescAdicErr>
</Recibo>
<CancelacionesA>
<IdDecla>string</IdDecla>
<NroItem>int</NroItem>
<CancelaA>
<IdDecla>string</IdDecla>
<NroItemCancel>int</NroItemCancel>
<PosAranCancel>string</PosAranCancel>
<CantCancel>double</CantCancel>
<CodEstCancel>string</CodEstCancel>
<FechEstCancel>date</FechEstCancel>
<Expediente>string</Expediente>
<NroOrden>int</NroOrden>
<NroResol>string</NroResol>
< NroSubitemCancel
>int</NroSubitemCancel> </CancelaA>...
...
...
</CancelacionesA>
</ListaGOPCancelaAResult>
</ListaGOPCancelaAResponse>
</soap:Body>
</soap:Envelope>
```

##### **Clase RptaListaGOPCancelaA** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|Recibo|Informacion del Recibo|Recibo|
|CancelacionesA|Informacion de las Cancelaciones|CancelacionesA|



##### **Clase Recibo** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO Y LONGITUD**|
|---|---|---|
|CodErr|Código de Error|N(4)|
|DescErr|Descripción del Error|C(255)|



Página 48 de 60 

|DescAdicErr|Descripción adicional|C(255)|
|---|---|---|
|**Clase Canc**|**elacionesA**||
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|CancelaA|Lista de  CancelaA|CancelaA|
|IdDecla|Identificación de la Declaración|C(16)|
|NroItem|Nro de Item|N(4)|
|**Clase Cance**|**laA**||
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|CantCancel|Cantidad Unidad Cancelada.|N(24,6)|
|CodEstCancel|Estado de la Cancelación.|C(3)|
|Expediente|Expediente.|C(14)|
|NroResol|Numero de Resolución.|C(10)|
|FechEstCancel|Fecha de Estado de la Cancelación.|Date|
|IdDecla|Identificador Externo de la Declaración<br>Cancelada.|C(16)|
|NroItemCancel|Nro de Item Cancelado.|N(4)|
|NroSubitemCanc<br>el|Nro de SubItem Cancelado.|N(4)|
|NroOrden|Nro de Orden.|N(2)|
|PosAranCancel|Posicion Arancelaria Cancelada.|C(16)|



### **PNDLISTAGOPESTADOS** 

```
 <WebMethod(Description:="   Lista     las Destinaciones
Detalladas     que han tenido cambio de estado.")> _
```

```
Public Function PndListaGOPEstados (ByVal argAutentica As Autenticacion,_
```

```
ByVal argPndListaGOPEstados As _
InPndListaGOPEstados) As _
RtaPndListaGOPEstados
```

**Estructura del Mensaje de Entrada** 

Página 49 de 60 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
```

- `<soap:Body>` 

   - `< PndListaGOPEstados xmlns="http://tempuri.org/">` 

      - `<argAutentica>` 

         - `<Cuit>` **`string`** `</Cuit>` 

         - `<TipoAgente>` **`string`** `</TipoAgente>` 

         - `<UsuRol>` **`string`** `</UsuRol>` 

         - `<Token>` **`string`** `</Token>` 

         - `<Sign>` **`string`** `</Sign>` 

      - `</argAutentica>` 

      - `<argPndListaGOPEstados>` 

         - `<Aduana>` **`string`** `</Aduana>` 

         - `<LugarOperativo>` **`string`** `</LugarOperativo>` 

   - `</argPndListaGOPEstados>` 

   - `</PndListaGOPEstados>` 

- `</soap:Body>` 

```
</soap:Envelope>
```

##### **Parametros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argAutentica|Información para la conexión.|Autenticacion|
||Contiene los parámetros de<br>Entrada|InPndListaGOPEstados|



###### ArgPndListaGOPEstados 

##### **Clase Authenticacion** 

|**PROPIEDAD**|**DESCRIPCION**|**TIPO**|**VALOR**|**OBLIG.**|
|---|---|---|---|---|
|Cuit|Cuit del Agente|C(11)|Cuit de la empresa de Conexión|S|
|TipoAgente|Tipo de Agente|C(4)|DEPO|S|
|UsuRol|Rol|C(14)|EXTE|S|
|Token|Token|-|Token devuelto por el  WsAA|S|
|Sign|Firma|-|Firma devuelto por el WsAA|S|



##### **Clase InPndListaGOPEstados** 

|**PROPIEDAD**|**DESCRIPCION**|**TIPO**|**VALOR**|**OBLIG.**|
|---|---|---|---|---|
|Aduana|Código de Aduana|C(3)|Codigo de Aduana|S|
|LugarOperativo|Código de Lugar<br>Operativo|C(5)|Codigo de Lugar Operativo|S|



#### **Estructura del Mensaje de Salida** 

Página 50 de 60 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
```

```
<soap:Body>
< PndListaGOPEstadosResponse xmlns="http://tempuri.org/">
<PndListaGOPEstadosResult>
<Recibo>
<CodErr>int</CodErr>
<DescErr>string</DescErr>
<DescAdicErr>string</DescAdicErr>
</Recibo>
<Pendientes>
<Pendiente>
<IdDecla>string</IdDecla>
<Pendiente>
...
...
...
</Pendientes>
</PndListaGOPEstadosResult>
</PndListaGOPEstadosResponse>
</soap:Body>
</soap:Envelope>
```

##### **Clase RptaPndListaGOPEstados** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|Recibo|Informacion del Recibo|Recibo|
|Pendientes|Lista de Pendiente|Pendiente|
|**Clase Reci**|**bo**||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO Y LONGITUD**|
|CodErr|Código de Error|N(4)|
|DescErr|Descripción del Error|C(255)|
|DescAdicErr|Descripción adicional|C(255)|
|**Clase Pend**|**iente**||
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|IdDecla|Identificación de la Declaración|C(16)|



### **LISTAGOPESTADOS** 

Página 51 de 60 

- <u>`<WebMethod(Description:="   Lista    la  fecha    de    los`</u> 

- ~~`distintos estados de una Dec.Detallada.`~~ `"` ~~`)> _`~~ 

```
Public Function ListaGOPEstados (ByVal argAutentica As Autenticacion,_
```

```
ByVal argListaGOPEstados As _
InListaGOPEstados) As _
RtaListaGOPEstados
```

#### **Estructura del Mensaje de Entrada** 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
```

```
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
```

   - `<soap:Body>` 

      - `<ListaGOPEstados xmlns="http://tempuri.org/">` 

         - `<argAutentica>` 

            - `<Cuit>` **`string`** `</Cuit>` 

            - `<TipoAgente>` **`string`** `</TipoAgente>` 

            - `<UsuRol>` **`string`** `</UsuRol>` 

            - `<Token>` **`string`** `</Token>` 

            - `<Sign>` **`string`** `</Sign>` 

         - `</argAutentica>` 

         - `<argListaGOPEstados>` 

            - `<Aduana>` **`string`** `</Aduana>` 

            - `<LugarOperativo>` **`string`** `</LugarOperativo>` 

            - `<IdDecla>` **`string`** `</IdDecla>` 

         - `</argListaGOPEstados>` 

      - `</ListaGOPEstados>` 

   - `</soap:Body>` 

- `</soap:Envelope>` 

##### **Parametros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argAutentica|Información para la conexión.|Autenticacion|
|ArgListaGOPEstados|Contiene los parámetros de<br>Entrada|InListaGOPEstados|



Página 52 de 60 

**Clase Authenticacion** 

|**PROPIEDAD**|**DESCRIPCION**|**TIPO**|**VALOR**|**OBLIG.**|
|---|---|---|---|---|
|Cuit|Cuit del Agente|C(11)|Cuit de la empresa de Conexión|S|
|TipoAgente|Tipo de Agente|C(4)|DEPO|S|
|UsuRol|Rol|C(14)|EXTE|S|
|Token|Token|-|Token devuelto por el  WsAA|S|
|Sign|Firma|-|Firma devuelto por el WsAA|S|



##### **Clase InListaGOPEstados** 

|**PROPIEDAD**|**DESCRIPCION**|**TIPO**|**VALOR**|**OBLIG.**|
|---|---|---|---|---|
|Aduana|Código de Aduana|C(3)|Codigo de Aduana|S|
|LugarOperativo|Código de Lugar<br>Operativo|C(5)|Codigo de Lugar Operativo|S|



#### **Estructura del Mensaje de Salida** 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
```

```
<soap:Body>
<ListaGOPEstadosResponse xmlns="http://tempuri.org/">
<ListaGOPEstadosResult>
<Recibo>
<CodErr>int</CodErr>
<DescErr>string</DescErr>
<DescAdicErr>string</DescAdicErr>
</Recibo>
<EstadosDeclaracion>
<IdDecla>string</IdDecla>
<CuitImpoExpo>string</CuitImpoExpo>
<CodEstDecla>string</CodEstDecla>
<CodCanal>string</CodCanal>
<FechOfic>date</FechOfic>
<FechPresen>date</FechPresen>
<FechObtAutoriza>date</FechObtAutoriza>
<FechCancel>date</FechCancel>
<FechCump>date</FechCump>
<FechSal>date</FechSal>
<FechEmb>date</FechEmb>
<IndPagRein>date</IndPagRein>
<FechPrecum>date</FechPrecum>
< EstadosDeclaracion>
```

```
</ListaGOPEstadosResult>
```

Página 53 de 60 

```
</ListaGOPEstadosResponse>
</soap:Body>
</soap:Envelope>
```

##### **Clase RptaListaGOPEstados** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|Recibo|Informacion del Recibo|Recibo|
|EstadosDeclaraci<br>on|Informacion de Fechas|EstadosDeclaracion|
|**Clase Recib**|**o**||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO Y LONGITUD**|
|CodErr|Código de Error|N(4)|
|DescErr|Descripción del Error|C(255)|
|DescAdicErr|Descripción adicional|C(255)|
|**Clase Estad**|**osDeclaracion**||
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|CodCanal|Canal de Selección.|C(1)|
|CodEstDecla|Código de Estado de la Declaración.|C(4)|
|CuitImpoExpo|Cuit Importador/Exportador.|C(11)|



|FechCancel|Fecha de Cancelación.|Date|
|---|---|---|
|FechCump|Fecha de Cumplido.|Date|
|FechEmb|Fecha de Embarque.|Date|
|FechObtAutoriza|Fecha de Autorización de Reintegro.|Date|
|FechOfic|Fecha de Oficialización.|Date|
|FechPrecum|Fecha de Precumplido.|Date|
|FechPresen|Fecha de Presentación.|Date|
|FechSal|Fecha de Salida.|Date|
|IdDecla|Identificación de la Declaración.|C(16)|
|IndPagRein|Indicador para el pago de Reintegros.|C(1)|



Página 50 de 

57 

### **LISTABLOQUEOS** 

|<br>`<`<br>`WebMethod(Description:=`|`"   Li`|`sta`|`de  Bloqueos`|`por `|
|---|---|---|---|---|
|`Destinacion.")>  `<br>|||||
|`_`<br>|||||
|`Public Function`<br>`ListaBloqueos`|`(`<br>`ByVal`|<br>`argAut`|`entica`<br>`As`<br>`Autenti`|`cacion,_`|
|||`ByVal`|<br>`argListaBloqueos`|<br>`As`<br>`_`|
|||`InLis`|`taBloqueos`<br>`)`<br>`As`<br>`_`||
|||`RtaLi`|`staBloqueos`||



#### **Estructura del Mensaje de Entrada** 

Página 55 de 60 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
```

```
<soap:Body>
```

```
<ListaBloqueos xmlns="http://tempuri.org/">
<argAutentica>
<Cuit>string</Cuit>
<TipoAgente>string</TipoAgente>
<UsuRol>string</UsuRol>
<Token>string</Token>
<Sign>string</Sign>
```

```
</argAutentica>
<argListaBloqueos>
<Aduana>string</Aduana>
<LugarOperativo>string</LugarOperativo>
<IdDecla>string</IdDecla>
</argListaBloqueos>
</ListaBloqueos>
```

```
</soap:Body>
</soap:Envelope>
```

##### **Parametros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argAutentica|Información para la conexión.|Autenticacion|
||Contiene los parámetros de<br>Entrada|InListaBloqueos|



###### ArgListaBloqueos 

##### **Clase Authenticacion** 

|**PROPIEDAD**|**DESCRIPCION**|**TIPO**|**VALOR**|**OBLIG.**|
|---|---|---|---|---|
|Cuit|Cuit del Agente|C(11)|Cuit de la empresa de Conexión|S|
|TipoAgente|Tipo de Agente|C(4)|DEPO|S|
|UsuRol|Rol|C(14)|EXTE|S|
|Token|Token|-|Token devuelto por el  WsAA|S|
|Sign|Firma|-|Firma devuelto por el WsAA|S|



**Clase InListaBloqueos** 

|**PROPIEDAD**|**DESCRIPCION**|**TIPO**|**VALOR**|**OBLIG.**|
|---|---|---|---|---|
|Aduana|Código de Aduana|C(3)|Codigo de Aduana|S|
|LugarOperativo|Código de Lugar<br>Operativo|C(5)|Codigo de Lugar Operativo|S|
|IdDecla|Identificador de la<br>Declaracion|C(16)|Indentificador de la Declaracion|S|



#### **Estructura del Mensaje de Salida** 

<?xml version="1.0" encoding="utf-8"?> <soap:Envelope <u>xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"></u> <soap:Body> <ListaBloqueosResponse xmlns="http://tempuri.org/"> <ListaBloqueosResult> <Recibo> <CodErr> **int** </CodErr> <DescErr> **string** </DescErr> <DescAdicErr> **string** </DescAdicErr> </Recibo> <Bloqueos> <Destinacion> **string** </Destinacion> <ListaBloqueos> <Bloqueo> <CuitImportador> **string** </CuitImportador> <CuitDespachante> **string** </CuitDespachante> <CodigoBloqueo> **string** </CodigoBloqueo> <FechaBloqueo> **string** </FechaBloqueo> <FechaDesbloqueo> **string** </FechaDesbloqueo> <Observaciones> **string** </Observaciones> <FechaDenegacion> **string** </FechaDenegacion> <CausaDenegacion> **string** </CausaDenegacion> `</Bloqueo> ... ... ... </ListaBloqueos> <Bloqueos> </ListaBloqueos> </ListaBloqueosResponse> </soap:Body> </soap:Envelope>` 

##### **Clase RptaListaBloqueos** 

Página 57 de 60 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|Recibo|Informacion del Recibo|Recibo|
|Bloqueos|Informacion de Bloqueos|Bloqueos|
|**Clase Recib**|**o**||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO Y LONGITUD**|
|CodErr|Código de Error|N(4)|
|DescErr|Descripción del Error|C(255)|
|DescAdicErr|Descripción adicional|C(255)|
|**Clase Bloqu**|**eos**||
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|Destinacion|Identificación de la Declaración|C(16)|
|ListaBloqueos|Lista de Bloqueo|Bloqueo|
|**Clase Bloqu**|**eo**||
|**ATRIBUTO**|**DESCRIPCION**|**TIPO Y LONGITUD**|
|CuitImportador|Cuit del Importador|C(11)|
|CuitDespachante|Cuit del Despachante|C(11)|
|CodigoBloqueo|Codigo del Bloqueo|C(4)|
|FechaBloqueo|Fecha en que se incicio el Bloqueo. Con<br>formato DD/MM/YYYY hh:mm:ss|C(19|
|FechaDesbloqueo|<sup>Fecha  del Desbloqueo.  Con  formato</sup><br>DD/MM/YYYY hh:mm:ss|C(19)|
|Observacion|Observaciones|C(75)|
|FechaDenegacion|Fecha de la Denegacion|C(19)|
|CausaDenegacio<br>n|Causa de la Denegacion|C(500)|



Errores / Descripción en el control de la  Autenticacion del Usuario Los siguientes códigos de error y descripción son los siguientes: 


![](images/USAduaneros__documentos__WutiGOPDeclaraciones_NuevoEsquema_Manual-Usuario_.pdf-0058-02.png)


<!-- Start of picture text -->
MENSAJE DE ERROR<br><!-- End of picture text -->

|**ID VALIDACIÓN**|**NRO ERROR**|**MENSAJE DE ERROR**|
|---|---|---|
|Operación|7004|Error Interno.|
|Usuario|7005|Token vencido|
|Usuario|7006|Debe ingresar la firma|



Página 58 de 60 

|Usuario|7007|Debe ingresar el token|
|---|---|---|
|Usuario|7008|Token Inválido|
|Usuario|7013|El Servicio no se corresponde con el informado en el Token|
|Usuario|7014|Cuit con el que desea operar no informado|
|Usuario|6005|CUIT,CUIL y/o tipo de agente invalido para el servicio|
|Usuario|6006|Rol invalido para el tipo de agente y el servicio solicitado|
|Usuario|6003|Validación de conexión no coincide con opciones seleccionadas|



**Códigos de error y su descripción en la validación del negocio** 

<u>Tabla   de   Códigos   de   Error   de   validaciones     :</u> 

|**CONTROL**|**CODIGO**|**MENSAJE DE ERROR**|
|---|---|---|
|OK Procesado|0|OK Procesado|
|Nro. de Mic es un dato obligatorio|42034|Falta el dato obligatorio  IdMicDta.|
|Nro. de Mic con longitud diferente a 11 caracteres|10566|Campo IdMicDta, longitud invalida|
|Nro. de Mic inexistente.|10708|Identificador MIC-DTA inexistente|
|El Mic no se genero en nuestro País ( AR)|10743|El MIC-DTA solicitado no fue generado en<br>Argentina|
|La Aduana de salida del País del Mic debe ser igual a<br>la Aduana de Conexión|10744|Aduana de Salida del MIC-DTA difiere de la<br>Aduana de conexión.|
|El lugar Operativo de salida del país del  Mic debe<br>ser igual al Lugar Operativo de Conexión|10728|Lugar Operativo Salida MIC-DTA difiere de Lugar<br>Operativo conexión|
|La consulta que se quiere utilizar no tiene datos<br>para mostrar según los parámetros de la misma.|30286|No hay datos para los criterios ingresados|



### **METODO DUMMY** 

Método Dummy para verificación de funcionamiento 

[Visual Basic] Public Function Dummy() As WsDummyResponse 

Página 59 de 60 

A través del WebMethod _Dummy_ se accede a la verificación del funcionamiento de la infraestructura con respecto a : 

- Servidor de Aplicación. 

- Servidor de Ticket. 

- Servidor de Base de Datos. 

El WebMethod devolverá en cada caso un “OK” si es correcto o un “NO” en caso contrario. 

#### **Estructura de los Parámetros** 

```
<?xml version="1.0" encoding="utf-8"?>
```

```
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
```

```
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
```

   - `<soap:Body>` 

      - `<DummyResponse xmlns="ar.gov.afip.dia.serviciosweb.wDigDepFiel">` 

         - `<DummyResult>` 

            - `<appserver>` **`string`** `</appserver>` 

            - `<dbserver>` **`string`** `</dbserver>` 

            - `<authserver>` **`string`** `</authserver>` 

         - `</DummyResult>` 

      - `</DummyResponse>` 

   - `</soap:Body>` 

- `</soap:Envelope>` 

###### **Resultado de Salida** 

|**ATRIBUTO**|**DESCRIPCION**|**TIPO**|
|---|---|---|
|Appserver|Resp. Servidor de Aplicación.|C(2)|
|Dbserver|Resp. Servidor de Base de Datos.|C(2)|
|Authserver|Resp. Servidor de Tiket|C(2)|



Página 60 de 60 

