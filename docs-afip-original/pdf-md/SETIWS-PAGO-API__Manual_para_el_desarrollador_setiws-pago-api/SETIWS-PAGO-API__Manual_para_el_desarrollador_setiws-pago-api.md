---
source_pdf: SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api.pdf
pages: 13
---

> **Fuente original:** [SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api.pdf](../../assets/pdf/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.

## SETIWS-PAGO-API 

# Manual del desarrollador 

Versión 1.1.1 

**se�ws-pago-api - Manual del desarrollador** 


![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api.pdf-0002-01.png)


### **Historial de modificaciones** 

|**Ver**|**Fecha**|**Edición**|**Descripción**|
|---|---|---|---|
|1.0|2026-05-19|DI SIRE|Versión inicial del documento|
|1.0.1|2026-06-05|DI SIRE|Cambio en el endpoint dummy|
|1.0.2|2026-06-22|DI SIRE|El servicio es de uso exclusivo para<br>organismos que tengan un<br>convenio con ARCA|
|1.1.0|2026-07-21|DI SIRE|Incorporación del parámetro with-<br>qr, obtención de código QR<br>(qrBase64) yen�dadDePagoUrl|
|1.1.1|2026-08-25|DI SIRE|Se agrega la fecha de expiración del<br>vep en la respuesta de la creación<br>del vep|



2 

##### **se�ws-pago-api - Manual del desarrollador** 


![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api.pdf-0003-01.png)


### **Contenido** 

|Historial de modificaciones................................................................................................................................2|
|---|
|Contenido...........................................................................................................................................................3|
|Introducción.......................................................................................................................................................4|
|Objetivo.........................................................................................................................................................4|
|Alcance..........................................................................................................................................................4<br>i|
|Definiciones, Siglas y Abreviaturas................................................................................................................4<br>i|
|Especificaciones del Servicio..............................................................................................................................4|
|Soporte Técnico.............................................................................................................................................4|
|Acceso al Servicio..........................................................................................................................................4|
|ID del Servicio................................................................................................................................................5|
|URLs del Servicio...........................................................................................................................................5|
|Documentación OpenAPI (Swagger).............................................................................................................5|
|Caso de uso principal.....................................................................................................................................5|
|Condiciones para mostrar qrBase64 y en�dadDePagoUrl............................................................................5|
|Endpoints............................................................................................................................................................6|
|GET /dummy..................................................................................................................................................6|
|Respuesta.................................................................................................................................................6|
|Ejemplo de invocación.............................................................................................................................6|
|POST /api/v1/veps.........................................................................................................................................6|
|Parámetros (Query).................................................................................................................................6|
|Parámetros (Body)...................................................................................................................................6|
|Idempotencia...........................................................................................................................................6|
|Respuesta.................................................................................................................................................6|
|Ejemplo de invocación con Content-type applica�on/json.....................................................................7|
|Ejemplo de invocación con Content-type applica�on/json y with-qr=true............................................7|
|Ejemplo de invocación con Content-type applica�on/xml......................................................................7|
|GET /api/v1/veps...........................................................................................................................................8|
|Parámetros (Query).................................................................................................................................8|
|Respuesta.................................................................................................................................................8|
|Ejemplo de invocación con Accept applica�on/json...............................................................................8|
|Tipos de datos....................................................................................................................................................9|
|Tipos simples.................................................................................................................................................9|
|Tipos complejos.............................................................................................................................................9|
|VEP...........................................................................................................................................................9|
|VEP.obligación........................................................................................................................................10|
|VEP.detalle.............................................................................................................................................10|
|CP...........................................................................................................................................................10|
|Tablas................................................................................................................................................................11|
|Tabla EDP.....................................................................................................................................................11|
|Tabla TIPO_SUCURSAL.................................................................................................................................11|
|Tabla FORMA_PAGO...................................................................................................................................11|
|Manejo de errores............................................................................................................................................13|



3 

**se�ws-pago-api - Manual del desarrollador** 


![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api.pdf-0004-01.png)


### **Introducción** 

#### **Objetivo** 

Este documento está dirigido a los Organismos Externos que deban desarrollar un cliente de la API REST **se�ws-pagoapi,** independientemente de la plataforma de programación que u�licen, para generar VEPs de manera automá�ca, enviarlos a una EDP y consultar su estado. 

**Para consumir los endpoints expuestos del servicio, es condición mandataria que el organismo solicitante posea un convenio de intercambio de información vigente.** 

#### **Alcance** 

Este documento brinda las especificaciones técnicas para desarrollar un cliente consumidor de la API REST **se�wspago-api,** . 

Debe complementarse con el documento rela�vo al servicio WSAUTH (API REST de Auten�cación y Autorización). 

Ante cada nuevo �po de pago que se requiera implementar, el desarrollador deberá contactarse con el grupo funcional del sistema Osiris (osiris_gf@arca.gob.ar) para obtener las especificaciones par�culares del formulario VEP. 

#### **Definiciones, Siglas y Abreviaturas** 

|**Sigla**|**Descripción**|
|---|---|
|WSAUTH|API REST de Auten�caciónyAutorización.|
|VEP|Volante Electrónico de Pago.|
|CP|Comprobante del Pago de un VEP.|
|EDP|En�dad de Pago (Ej: Link, Banelco, Interbankig). Son los des�natarios del VEP, resuelven|
||supago e informan el correspondiente CP a ARCA.|



### **Especificaciones del Servicio** 

#### **Soporte Técnico** 

Las consultas sobre aspectos técnicos del servicio deberán ser remi�das a la cuenta sri@arca.gob.ar. Para su mejor tratamiento, se solicita detallar en el asunto la denominación del servicio y ambiente de que se trate (Homologación o Producción), como así también adjuntar request y response. 

#### **Acceso al Servicio** 

A excepción del endpoint **GET dummy** , todas las invocaciones requieren los siguientes headers HTTP: 

|**Header**|**Valor**|**Descripción**|
|---|---|---|
|Authorization|Bearer <JWT>|JWT emi�do por WSAUTH|
|||Consultar el manual del WSAUTH.|
|WSAA-AUTH-PROXY-REPRESENTADO|<CUIT>|CUIT del organismo representado.|
|||Debe coincidir con alguna de las relaciones incluidas en|



4 

##### **se�ws-pago-api - Manual del desarrollador** 


![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api.pdf-0005-01.png)


el JWT. Esto permite la delegación del servicio. Si el servicio no esta delegado debe informarse la CUIT del propio organismo. 

#### **ID del Servicio** 

El ID del servicio es **se�-se�pago-api** . 

#### **URLs del Servicio** 

|**Ambiente**|**Protocoloy dominio**|
|---|---|
|Homologación|https://seti-setipago-api-qaext.arca.gob.ar/|
|Producción|https://setiws-pago-api.arca.gob.ar/|



#### **Documentación OpenAPI (Swagger)** 

La documentación interac�va de la API está disponible en: h�ps://se�-se�pago-api-qaext.arca.gob.ar/swagger-ui/index.html (interfaz web) h�ps://se�-se�pago-api-qaext.arca.gob.ar/v3/api-docs (JSON) 

#### **Caso de uso principal** 

1. la aplicación cliente de un organismo invoca el endpoint **POST /api/v1/veps** para crear un VEP y enviarlo hacia una EDP, como respuesta recibe el nroVEP asignado al VEP creado (opcionalmente solicitando URL de EDP y/o código QR). 2. el contribuyente ingresa al si�o de la EDP (o escanea el QR generado) y realiza el correspondiente pago 

3. la EDP enviá el CP a ARCA 

4. la aplicación cliente del organismo invoca el endpoint **GET /api/v1/veps** pasando como parámetro el nroVEP y ob�ene el VEP y su CP (en caso que estuviese pagado). 

#### **Condiciones para mostrar qrBase64 y entidadDePagoUrl** 

Es posible obtener el QR del VEP solo si el estado del VEP es pendiente de pago. El parámetro opcional es "with-qr" y por defecto es false. Para pedir expresamente que se muestre en el response, se debe invocar con with-qr=true. Esto va a mostrar en el JSON respuesta el atributo qrBase64. Por otra parte, si además la en�dad de pago es mayor a cero, en el response también se va a mostrar en el JSON el atributo en�dadDePagoUrl. 

|**#**|**entidadDePago**|**with-qr**|**Estado depago**|**Resultado mostrado**|
|---|---|---|---|---|
|1|= 0|ausente o false|Pendiente o nopendiente|Nada|
|2|= 0|true|Pendiente depago|SoloqrBase64|
|3|= 0|true|Nopendiente depago|Nada|
|4|> 0|ausente o false|Pendiente depago|Solo entidadDePagoUrl|
|5|> 0|ausente o false|Nopendiente depago|Nada|
|6|> 0|true|Pendiente depago|trueqrBase64yentidadDePagoUrl|
|7|> 0|true|Nopendiente depago|Nada|



5 

##### **se�ws-pago-api - Manual del desarrollador** 


![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api.pdf-0006-01.png)


### **Endpoints** 

#### **GET /dummy** 

Permite verificar el estado y la disponibilidad del servicio. No requiere auten�cación. No requiere parámetros. 

##### **Respuesta** 

```
HTTP status code: 200 OK
```

- `{ "appserver": "OK", "dbserver": "OK"` 

- `}` 

Los valores de las key pueden ser "OK" o "ERROR". 

##### **Ejemplo de invocación** 

```
curl-XGET"https://{dominio}/dummy"
```

#### **POST /api/v1/veps** 

Permite crear un VEP y enviarlo a una EDP. 

##### **Parámetros (Query)** 

|**Miembro**|**Tipo**|**Obligatorio**|**Descripción**|
|---|---|---|---|
|with-qr|Boolean|NO|Permite solicitar expresamente que se genere el|
||||código QR en base64. Por defecto es false.|



##### **Parámetros (Body)** 

Según el header Content-type, acepta contenido json (default) o xml. 

El body del request debe contener un objeto con dos miembros: 

|**Miembro**|**Tipo**|**Obligatorio**|**Descripción**<br>i|
|---|---|---|---|
|entidadDePago|Integer|SI|Iden�ficador de la EDP des�no. Ver Tabla EDP.|
|vep|VEP|SI|VEP agenerar|



##### **Idempotencia** 

Para garan�zar la idempotencia, el sistema verifica la existencia previa de un VEP asociado al mismo vep.ownerCuit y vep.ownerTransac�onId. Si se detecta un registro coincidente, se retornará el número de VEP existente en lugar de generar uno nuevo, evitando así la duplicación. Esto permite que ante la ocurrencia de un �meout, el cliente pueda reintentar sin modificar el contenido del mensaje. 

##### **Respuesta** 

Responde con json que con�ene el nroVEP del VEP creado. 

6 

##### **se�ws-pago-api - Manual del desarrollador** 


![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api.pdf-0007-01.png)


##### **Ejemplo de invocación con Content-type application/json** 

```
curl -s -X POST \
"https://{dominio}/api/v1/veps" \
-H "Content-Type: application/json" \
-H "Authorization: Bearer <JWT>" \
-H "WSAA-AUTH-PROXY-REPRESENTADO: <CUIT>" \
-d '{
"entidadDePago": 1002,
"vep": {
"ownerCuit": "33715676929",
"ownerTransactionId": "123456789123",
"nroFormulario": "1931",
"codTipoPago": "13",
"contribuyenteCUIT": "20086076374",
"periodoFiscal": "200908",
"importe": "1446.00",
"obligaciones": [
{ "impuesto": "351", "importe": "1446.00" }
]
}
}'
```

###### **Respuesta** 

```
HTTP status code: 201 Created
{ "nroVEP": 55495965, "fechaExpiracion": "2026-09-30" }
```

##### **Ejemplo de invocación con Content-type applica�on/json y with-qr=true** 

```
curl -s -X POST \
"https://{dominio}/api/v1/veps=with-qr=true" \
-H "Content-Type: application/json" \
-H "Authorization: Bearer <JWT>" \
-H "WSAA-AUTH-PROXY-REPRESENTADO: <CUIT>" \
-d '{
"entidadDePago": 1002,
"vep": {
"ownerCuit": "33715676929",
"ownerTransactionId": "123456789123",
"nroFormulario": "1931",
"codTipoPago": "13",
"contribuyenteCUIT": "20086076374",
"periodoFiscal": "200908",
"importe": "1446.00",
"obligaciones": [
{ "impuesto": "351", "importe": "1446.00" }
]
}
}'
```

###### **Respuesta** 

```
HTTP status code: 201 Created
{ "nroVEP": 55495965,
"fechaExpiracion": "2026-09-30",
"qrBase64": “data:image/jpeg;base64,/9j/4AAQSkZJRgABAQAAAQABAAD/2wBDAAgGBgcGBQgHBwcJCQ…”,
"entidadDePagoUrl": "https://..."
}
```

##### **Ejemplo de invocación con Content-type application/xml** 

```
curl -s -X POST \
"https://{dominio}/api/v1/veps" \
-H "Content-Type: application/xml" \
-H "Authorization: Bearer <JWT>" \
-H "WSAA-AUTH-PROXY-REPRESENTADO: <CUIT>" \
```

7 

##### **se�ws-pago-api - Manual del desarrollador** 


![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api.pdf-0008-01.png)


```
-d '<?xml version="1.0" encoding="UTF-8"?>
```

```
<createVEP>
```

```
<entidadDePago>1002</entidadDePago>
<VEP ownerCuit="33715676929"
ownerTransactionId="123456789123"
nroFormulario="1931"
codTipoPago="13"
contribuyenteCUIT="20086076374"
periodoFiscal="200908"
importe="1446.00">
```

```
<Obligaciones impuesto="351" importe="1446.00"/>
</VEP>
```

```
</createVEP>'
```

###### **Respuesta** 

```
HTTP status code: 201 Created
```

```
{ "nroVEP": 55495965, "fechaExpiracion": "2026-09-30" }
```

#### **GET /api/v1/veps** 

Permite consultar un VEP y obtener su respec�vo CP en caso que haya sido pagado. 

Según el header Accept responde con contenido json (default) o xml. 

###### **Parámetros (Query)** 

|**Parámetro**|**Tipo**|**Obligatorio**|**Descripción**|
|---|---|---|---|
|nro-vep|Integer|No|Número de VEP a consultar.<br>i|
|owner-transaction-id|Integer|No|Número iden�ficador asignadopor el organismo externo.|
|owner-cuit|Integer|SI|CUIT del organismo externo.|
|with-qr|Boolean|No|Permite solicitar expresamente que se devuelva el atributo<br>qrBase64(default: false).|



Alterna�vamente puede realizarse la búsqueda por nro-vep o owner-transaccion-id. 

##### **Respuesta** 

Retorna un objeto que con�ene un VEP y opcionalmente un CP. 

##### **Ejemplo de invocación con Accept application/json** 

```
curl -s -X GET \
"https://{dominio}/api/v1/veps?nro-vep=3936611&owner-cuit=20131507969"\
-H "Accept: application/json" \
-H "Authorization: Bearer <JWT>" \
-H "WSAA-AUTH-PROXY-REPRESENTADO: <CUIT>"
```

###### **Respuesta** 

```
HTTP status code: 200 OK
{
"VEP": {
"nroVEP": 3936611,
"fechaHoraCreacion": "2026-09-28 10:08:57",
"fechaExpiracion": "2026-09-30",
"nroFormulario": 6041,
"orgRecaudDesc": "MINISTERIO DE AGRICULTURA, GANADERIA Y PESCA",
"codTipoPago": 951,
```

8 

##### **se�ws-pago-api - Manual del desarrollador** 


![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api.pdf-0009-01.png)


```
"pagoDescExtracto": "PONCAA",
"usuarioCUIT": 27555555550,
"contribuyenteCUIT": 20246634360,
"importe": 602.0,
"ownerCuit": 20131507969,
"ownerTransactionId": 41,
"obligaciones": [
{ "impuesto": 6041, "importe": 602.0 }
],
"detalles": [
{ "campo": 2, "campoTipo": "C", "campoDesc": "TRAMITE", "contenido": "mm78" }
]
},
"CP": {
"cpId": 12345678,
"nroVEP": 3936611,
"contribuyenteCUIT": 20246634360,
"importe": 602.0,
"bancoPagador": 7,
"entidadDePago": 1001,
"nroTransaccion": 987654321,
"fechaHoraPago": "2012-05-04 14:30:00",
"fechaPosting": "2012-05-04"
}
```

```
}
```

### **Tipos de datos** 

#### **Tipos simples** 

|**Tipo**|**Descripción**|**Ejemplo**|
|---|---|---|
|Integer|Entero|1931|
|Decimal|Importe con 2 dígitos decimales<br>Mínimo: 0.01<br>Máximo: 9999999999.99|1446.00|
|String|Cadena de caracteres|"ARCA"|
|Date|Fecha<br>Formato “YYYY-MM-DD”|"2025-04-29"|
|DateTime|Fecha y Hora<br>Formato “YYYY-MM-DD HH:MI:SS” GMT-3|"2025-04-29 23:10:56"|
|Boolean|Booleano(true / false)|true|



#### **Tipos complejos** 

##### **VEP** 

|**Miembro**|**Tipo**|**Obligatorio**|**Descripción**|
|---|---|---|---|
|nroVEP|Integer(12)|No|Númeroque iden�fica al VEP.|
|ownerCuit|Integer(11)|SI|CUIT del organismos representado.|
|ownerTransactionId|Integer(12)|SI|Nro de transacción informado por el owner. En<br>conjunto con ownerCuit iden�fica unívocamente al<br>VEP.|
|nroFormulario|Integer(4)|SI|Número de formulario.|
|codTipoPago|Integer(4)|SI|Código del �po depago.|
|contribuyenteCUIT|Integer(11)|SI|CUIT del Contribuyente.|
|periodoFiscal|Integer(6)|SI|Período depago con formato YYYYMM.|



9 

##### **se�ws-pago-api - Manual del desarrollador** 


![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api.pdf-0010-01.png)


||||MM entre 00(Período Fiscales Anuales) y12.|
|---|---|---|---|
|importe|Decimal|SI|Importe total del VEP.|
|obligaciones|Lista|SI|Lista de obligaciones del VEP(al menos una).|
|fechaExpiracion|Date|NO|Fecha hasta la cual la en�dad de pago debe<br>publicar este VEP. Default: hoy+ 25 días.|
|orgRecaudDesc|String(60)|NO|Descripción del organismo recaudador. Default:<br>"ARCA".|
|usuarioCUIT|Integer(11)|NO|CUIT del usuario que generó el VEP. Si se informa,<br>se valida que exista en el padrón. Si no se informa,<br>se u�liza el valor obtenido desde el token.|
|establecimiento|Integer(2)|NO|Establecimiento. Default: 0.|
|concepto|Integer(3)|NO|Código de concepto. Default: 19.|
|subConcepto|Integer(3)|NO|Código de subconcepto. Default: 19.|
|anticipoCuota|Integer(3)|NO|An�cipo/Cuota. Default: 0.|
|detalles|Lista|NO|Lista de detalles adicionales.|
|pagadorCuit|Integer(11)|NO|CUIT delpagador.|
|origenPago|String(60)|NO|Origen delpago.|



##### **VEP.obligación** 

|**Key**|**Tipo**|**Obligatorio**|**Descripción**|
|---|---|---|---|
|impuesto|Integer(4)|SI|Código de Impuesto. Rango: 1-9999.|
|importe|Decimal|SI|Importe de la obligación.|



##### **VEP.detalle** 

|**Key**|**Tipo**|**Obligatorio**|**Descripción**<br>i|
|---|---|---|---|
|campo|Integer(2)|SI|Iden�ficador del campo.|
|campoTipo|String(1)|NO|Tipo de valor del campo:|
||||- "N": numérico (default)|
||||- "C": caracteres|
|contenido|String(60)|SI|Valor del campo.|



##### **CP** 

|**Key**|**Tipo**|**Obligatorio**|**Descripción**|
|---|---|---|---|
|cpId|Integer(12)|SI|Iden�ficador único del CP.|
|nroVEP|Integer(12)|SI|Número de VEP alque corresponde elpago.|
|contribuyenteCUIT|Integer(11)|SI|CUIT del contribuyente.|
|importe|Decimal|SI|Importepagado.|
|sucursal|Integer(4)|NO|Sucursal del bancopagador.|
|tipoSucursal|Integer(2)|SI|Ver tabla TIPO_SUCURSAL.|
|terminal|String(11)|NO|Terminal.|
|Operador|String(11)|NO|Operador.|
|formaPago|Integer(2)|SI|Ver tabla FORMA_PAGO|
|moneda|Integer(1)|SI|Moneda. 1: Pesos(default)o 4: USD.|
|bancoPagador|Integer(3)|SI|Código del bancopagador.|
|entidadDePago|Integer(4)|SI|Ver tabla EDP.|
|nroTransaccion|Integer(12)|SI|Número de transacción depago.|
|fechaHoraPago|DateTime|SI|Fechayhora delpago.|
|fechaAnulacion|Date|NO|Fecha de anulación.|
|fechaPosting|Date|SI|Fecha deposting.|



10 

**se�ws-pago-api - Manual del desarrollador** 


![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api.pdf-0011-01.png)


### **Tablas** 

#### **Tabla EDP** 

|**Identificador**|**Nombre**|
|---|---|
|0|No se enviá a ninguna EDP. Queda disponibleparapago QR.|
|1001|RED LINK|
|1002|BANELCO|
|1003|INTERBANKING|



#### **Tabla TIPO_SUCURSAL** 

|**Identificador**|**Nombre**|
|---|---|
|3|Sucursal Bancaria|
|6|Debito Directo|
|7|Cajero Automatico|
|8|HomeBanking|
|9|Pago Telefonico|
|11|Terminal POS Aduana|
|13|Sucursal Bancaria SEPSA - Pago Facil|
|15|Internet Bancos Pagos|
|16|HomeBankingSETI VISA|
|17|Sucursal Bancaria - Pagos SETI|
|18|Sucursal Banelsip18 - Punta de Caja|
|19|Sucursal Banelsip19 - Punta de Caja|
|20|Sucursal Banelsip20 - Punta de Caja|
|21|Home BankingSETI Master|
|22|Transferencia Bancaria del Exterior|
|23|Sucursal Bapro Pagos 23 - Punta de Caja|
|24|PRESTADOR POR CUENTA Y ORDEN - PAGO EFECTIVO|
|25|Efec�vo Dolar|
|30|Caja - Pago Electrónico|
|31|Punta de Caja 31 Pago Electronico Banelsip18|
|32|Punta de Caja 32 Pago Electronico Banelsip19|
|33|Punta de Caja 33 Pago Electronico Banelsip20|
|34|Pago Facil 34 Pago Electronico SEPSA|
|35|Punta de Caja 35 Pago Electronico Bapro Pagos|
|36|PRESTADOR POR CUENTA Y ORDEN - PAGO ELECTRONICO|
|37|Aplicaciones Móviles|
|38|QR - Aplicaciones Móviles|
|39|VEP Carga Manual - Aplicaciones Móviles|
|40|VEP disponibilizados en Aplicaciones Móviles|



#### **Tabla FORMA_PAGO** 

|**Identificador**|**Nombre**|
|---|---|
|1|EFECTIVO|
|2|CHEQUE 24 HS|
|3|CHEQUE 48 HS|



11 

##### **se�ws-pago-api - Manual del desarrollador** 


![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api.pdf-0012-01.png)


|4|CHEQUE 72 HS|
|---|---|
|5|EFECTIVO USD|
|41|ORD.ENT.24HS.S-2000|
|42|ORD.ENT.48HS.S-2000|
|43|ORD.ENT.72HS.S-2000|
|62|ORD.ENTREGA 24 HS|
|63|ORD.ENTREGA 48 HS|
|64|ORD.ENTREGA 72 HS|
|68|TARJETA DE CREDITO|
|69|TARJETA DE DEBITO|
|91|DINERO EN CUENTA|



12 

##### **se�ws-pago-api - Manual del desarrollador** 


![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api.pdf-0013-01.png)


### **Manejo de errores** 

Ante la ocurrencia de un error el servicio retorna HTTP status code 4xx o 555 y una respuesta JSON con la siguiente estructura: 

```
{
"id": "UUID del error",
"timestamp": "2026-04-01T10:30:00",
"message": "Descripción del error",
"url": "URL invocada",
“method”: “GET”
"status": 400,
"type": "Nombre de la excepción"
}
```

```
"timestamp": "2026-04-01T10:30:00",
```

```
"message": "Descripción del error",
```

|**status**|**type**|**Descripción**|
|---|---|---|
|400|VepCreationException|Formulario no permi�do para EDP 0(cero).|
|400|InvalidContribuyenteException|CUIT del contribuyente inválida o inexistente.|
|400|ValidationException|- EDP invalida.<br>- VEP no informado.<br>- EDP no acepta el �po de pago del VEP.<br>- VEP sin owner/ownerTransaction.<br>- ownerCuit informado en el VEP no coincide con la<br>CUIT del sistema de auten�cación.<br>- Formulario inexistente.<br>- Impuesto, conceptoy/o subconcepto inválido.|
|400|InputFormularioException|Falta un dato del VEP o el dato es inválido para el<br>formulario.|
|400|MethodArgumentNotValidException|Los datos del request no pasaron las validaciones del<br>modelo.|
|400|UnsatisfiedServletRequestParameterException|Los datos del request no pasaron las validaciones del<br>modelo.|
|400|HttpMediaTypeNotSupportedException|El cliente envió datos en un formato (Media Type /<br>Content-Type) que la API no entiende|
|400|HttpRequestMethodNotSupportedException|El cliente intentó usar un método HTTP que no está<br>definidopara esa URL específica.|
|400|MethodArgumentTypeMismatchException|El �po de dato enviado no coincide con el esperado.|
|400|MissingServletRequestParameterException|Falta unparámetro requerido.|
|400|HttpMessageNotReadableException|Formatojson incorrecto.|
|403|ForbiddenException|ownerCuit no autorizada a generar VEPs del<br>formulario informado.|
|404|VepNotFoundException|VEP inexistente.|
|404|OwnerCuitException|VEPpertenece a otro ownerCuit|
|555|InternalSeverError|Error atribuible al servicio de ARCA.|



13 

