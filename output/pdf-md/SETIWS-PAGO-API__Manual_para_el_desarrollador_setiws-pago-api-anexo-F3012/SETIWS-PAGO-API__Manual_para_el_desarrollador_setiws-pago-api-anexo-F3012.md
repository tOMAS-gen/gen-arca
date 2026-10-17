---
source_pdf: SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf
pages: 8
---

> **Fuente original:** [SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf](../../assets/pdf/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.

## SETIWS-SETIPAGO-API 

# Anexo 

VEP F3012 

An�cipo para el Pago de Tributos Aduaneros 

Versión 1.0.0 

se�ws-pago-api – Anexo vep F3012 


![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0002-01.png)


### **Historial de modificaciones** 

|**Ver**|**Fecha**|**Edición**|**Descripción**|
|---|---|---|---|
|1.0,0|25/06/2026|SDG SIT/DI SIRE|Versión inicial del<br>documento|



2 

se�ws-pago-api – Anexo vep F3012 

### **Contenido** 


![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0003-02.png)


|Historial de modificaciones................................................................................................................................2|
|---|
|Contenido...........................................................................................................................................................3|
|1. Introducción y Obje�vo............................................................................................................................3|
|2. Diccionario de Datos y Atributos del VEP.................................................................................................3|
|3. Tipos Complejos y Listas...........................................................................................................................5|
|3.1. Obligaciones......................................................................................................................................5|
|3.2. Detalles.............................................................................................................................................5|
|4. Consideraciones Funcionales para la Integración.....................................................................................6|
|5. Ejemplo del JSON VEP para enviar en el body del request.......................................................................7|
|6. Ejemplo del JSON VEP al consultarlo mediante getVEP, se ob�ene el siguiente response.....................8|



#### **1. Introducción y Obje�vo** 

Este documento está dirigido al equipo de desarrollo de organismos que deban generar el vep F3012 An�cipo para el Pago de Tributos Aduaneros. Su obje�vo es brindar el detalle funcional y las reglas de negocio de los atributos necesarios para generar un Volante Electrónico de Pago (VEP) mediante la integración con la API REST se�ws-se�pago-api. 

#### **2. Diccionario de Datos y Atributos del VEP** 

A con�nuación se detallan los campos que componen la estructura JSON del VEP, su significado funcional heredado de las reglas de negocio de recaudación y el valor esperado según el caso  que corresponda. 

|Atributo JSON|Obligatorio|Significado Funcional y<br>Reglas de Negocio|Valor|
|---|---|---|---|
|ownerCuit|SI|CUIT del organismo<br>propietario del VEP. Es<br>requerido para<br>en�dades externas<br>que construyen VEPs y<br>los envían a ARCA<br>para ser procesados.<br>Iden�fica al organismo<br>que origina el cobro.|33715676929<br>(ejemplo)|



3 


![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-00.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-01.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-02.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-03.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-04.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-05.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-06.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-07.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-08.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-09.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-10.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-11.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-12.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-13.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-14.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-15.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-16.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-17.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-18.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-19.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-20.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-21.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-22.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0004-23.png)


4 


![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0005-00.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0005-01.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0005-02.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0005-03.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0005-04.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0005-05.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0005-06.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0005-07.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0005-08.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0005-09.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0005-10.png)



![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0005-11.png)


#### **3. Tipos Complejos y Listas** 

##### **3.1. Obligaciones** 

Un VEP puede contener el cobro de una o más obligaciones imposi�vas. En el JSON se representa mediante la lista obligaciones. 

|Atributo|Significado Funcional|Valor|
|---|---|---|
|impuesto|Código de Impuesto a cobrar.|2555|
|importe|Importe específico<br>correspondiente a esa<br>obligación/impuesto. La<br>sumatoria de estos importes<br>debe coincidir con el importe<br>total del VEP.|9001.00<br>(ejemplo)|



5 

se�ws-pago-api – Anexo vep F3012 


![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0006-01.png)


##### **3.2. Detalles** 

Permite incluir información adicional o metadatos requeridos por ciertos �pos de pago par�culares. En el JSON se representa mediante la lista detalles. 

|Atributo|Significado Funcional|Vaor|
|---|---|---|
|campo|Iden�ficador numérico del<br>campo de detalle.|2|
|campoTipo|Tipo de valor del campo. Puede<br>ser "N" (Numérico) o "C"<br>(Caracteres).|N|
|contenido|Valor específico del campo<br>(para el campo 2 es el valor del<br>CUIT DESPACHANTE).|20040410024|



#### **4. Consideraciones Funcionales para la Integración** 

- **Codificaciones Par�culares:** Ante cada nuevo �po de pago que se requiera implementar en el futuro, el organismo deberá solicitar las parametrizaciones exactas (Formulario, Impuesto, Concepto, SubConcepto) al grupo funcional Osiris (osiris_gf@afip.gob.ar). 

- **Tolerancia a Fallos:** Gracias a los campos ownerCuit y ownerTransac�onId, la API garan�za la idempotencia. Si ocurre un �meout en la red, el organismo debe reintentar el POST enviando exactamente el mismo JSON. Si el VEP ya se había creado internamente, la API devolverá el número previamente generado. 

6 

se�ws-pago-api – Anexo vep F3012 


![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0007-01.png)


#### **5. Ejemplo del JSON VEP para enviar en el body del request** 

{ 

"ownerCuit": "33715676929", "ownerTransac�onId": "123456789125", "nroFormulario": "3012", "codTipoPago": "932", "contribuyenteCUIT": "20040410024", 

"establecimiento": 0, "concepto": 800, "subConcepto": 800, "an�cipoCuota": 0, "importe": "9004", "obligaciones": [ { "impuesto": "2555", "importe": "9004" 

} ], "detalles": [ { "campo": 2, "campoTipo": "N", "contenido": "20040410024" } 

] 

} 

7 

se�ws-pago-api – Anexo vep F3012 


![](images/SETIWS-PAGO-API__Manual_para_el_desarrollador_setiws-pago-api-anexo-F3012.pdf-0008-01.png)


#### **6. Ejemplo del JSON VEP al consultarlo mediante getVEP, se ob�ene el siguiente response** 

{ "VEP": { "nroVEP": 55495968, "fechaHoraCreacion": "2026-05-21 11:57:15", "fechaExpiracion": "2026-06-15", "nroFormulario": 3012, "orgRecaudDesc": "ARCA - ADUANA", "codTipoPago": 932, "pagoDesc": "An�cipo para el Pago de Tributos Aduaneros", "pagoDescExtracto": "ANTIC", "usuarioCUIT": 20368174220, "contribuyenteCUIT": 20040410024, "establecimiento": 0, "concepto": 800, "conceptoDesc": "PAGO ADUANERO", "subConcepto": 800, "subConceptoDesc": "PAGO ADUANERO", "an�cipoCuota": 0, "importe": 9004, "ownerCuit": 33715676929, "ownerTransac�onId": 123456789125, "obligaciones": [ { "importe": 9004, "impuesto": 2555, "impuestoDesc": "ANTIC. PAGO TRIBUTOS ADUANEROS" } ], "detalles": [ { "campo": 2, "campoDesc": "CUIT DESPACHANTE", "campoTipo": "N", "contenido": "20040410024", "contenidoDesc": "MARTINEZ SOFIA" } ] } } 

8 

