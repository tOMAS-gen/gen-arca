---
source_pdf: fe__qr__documentos__QRespecificaciones.pdf
pages: 2
---

> **Fuente original:** [fe__qr__documentos__QRespecificaciones.pdf](../../assets/pdf/fe__qr__documentos__QRespecificaciones.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/fe__qr__documentos__QRespecificaciones.pdf-0001-00.png)


# **Especificaciones del QR incluido en las facturas electrónicas** 

EI QR codificará la siguiente información del comprobante: 

- Fecha de emisión 

- CUIT del emisor 

- Punto de venta 

- Tipo de Comprobantes 

- Número de Comprobante 

- Importe total 

- Moneda 

- Cotización 

- Tipo Documento Receptor (de corresponder) 

- Número de Documento de Receptor (de corresponder) 

- Código del Tipo de Autorización 

- Código de Autorización 

Cuando la solicitud de autorización de emisión del comprobante electrónico se realice mediante el servicio "Comprobantes en línea" y/o la aplicación "Facturador Móvil", el propio sistema de este Organismo incorporará el código "QR" al comprobante autorizado. 

## **Especificación técnica:** 

El código QR deberá codificar el siguiente texto: 

**{URL}?p={DATOS** **<u>CMPBASE64}</u>** 

## **Donde:** 

{URL}=https://www.arca.gob.ar/fe/qr/ 

{DATOS  CMPBASE64}=JSON con datos del comprobante codificado en Base64 

## **La especificación del JSON con los datos del comprobante es la siguiente (versión 1):** 

|**Campo**|**Tipo**|**Descripción**|**Valor ejemplo**|
|---|---|---|---|
|ver|Numérico 1 digito|OBLIGATORIO – versión del formato<br>de los datos del comprobante|1|
|fecha|full-date(RFC3339<br>)|OBLIGATORIO – Fecha de emisión<br>del comprobante|"2020-10-13"|
|cuit|Numérico 11 dígitos|OBLIGATORIO – Cuit del Emisor del<br>comprobante|30000000007|
|ptoVta|Numérico hasta 5 dígitos|OBLIGATORIO – Punto de venta<br>utilizado para emitir el<br>comprobante|10|
|tipoCmp|Numérico hasta 3 dígitos|OBLIGATORIO – tipo de<br>comprobante (según Tablas del<br>sistema<br> )|1|
|nroCmp|Numérico hasta 8 dígitos|OBLIGATORIO – Número del<br>comprobante|94|




![](images/fe__qr__documentos__QRespecificaciones.pdf-0002-00.png)


|**Campo**|**Tipo**|**Descripción**|**Valor ejemplo**|
|---|---|---|---|
|importe|Decimal hasta 13<br>enteros y 2 decimales|OBLIGATORIO – Importe Total del<br>comprobante (en la moneda en la<br>que fue emitido)|12100|
|moneda|3 caracteres|OBLIGATORIO – Moneda del<br>comprobante (segúnTablas del<br>sistema<br> )|"DOL"|
|ctz|Decimal hasta 13<br>enteros y 6 decimales|OBLIGATORIO – Cotización en pesos<br>argentinos de la moneda utilizada<br>(1 cuando la moneda sea pesos)|65|
|tipoDocRec|Numérico hasta 2 dígitos|DE CORRESPONDER – Código del<br>Tipo de documento del receptor<br>(según Tablas del sistema<br> )|80|
|nroDocRec|Numérico hasta 20<br>dígitos|DE CORRESPONDER – Número de<br>documento del receptor<br>correspondiente al tipo de<br>documento indicado|20000000001|
|tipoCodAut|string|OBLIGATORIO – “A” para<br>comprobante autorizado por CAEA,<br>“E” para comprobante autorizado<br>por CAE|"E"|
|codAut|Numérico 14 dígitos|OBLIGATORIO – Código de<br>autorización otorgado por ARCA<br>para el comprobante|70417054367476|



Pie del PDF del comprobante: 


![](images/fe__qr__documentos__QRespecificaciones.pdf-0002-03.png)


## **Texto codificado en el QR:** 

https://www.afip.gob.ar/fe/qr/?p=eyJ2ZXIiOjEsImZlY2hhIjoiMjAyMC0xMC0xMyIsImN1 aXQiOjMwMDAwMDAwMDA3LCJwdG9WdGEiOjEwLCJ0aXBvQ21wIjoxLCJucm9DbXAiO jk0LCJpbXBvcnRlIjoxMjEwMCwibW9uZWRhIjoiRE9MIiwiY3R6Ijo2NSwidGlwb0RvY1JlYyI 6ODAsIm5yb0RvY1JlYyI6MjAwMDAwMDAwMDEsInRpcG9Db2RBdXQiOiJFIiwiY29kQXV 0Ijo3MDQxNzA1NDM2NzQ3Nn0= 

## **JSON con datos del comprobante:** 

{"ver":1,"fecha":"2020-1013","cuit":30000000007,"ptoVta":10,"tipoCmp":1,"nroCmp":94,"importe":12100,"mon eda":"DOL","ctz":65,"tipoDocRec":80,"nroDocRec":20000000001,"tipoCodAut":"E","co dAut":70417054367476} 

