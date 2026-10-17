---
source_pdf: juegosdeazar__documentos__WebServiceJAZA.pdf
pages: 81
---

> **Fuente original:** [juegosdeazar__documentos__WebServiceJAZA.pdf](../../assets/pdf/juegosdeazar__documentos__WebServiceJAZA.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0001-00.png)


**Juegos de Azar y Apuestas** 

# WEB SERVICE JAZAService 

Versión 1.0.4 

Manual para el Desarrollador 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0002-00.png)


## Contenido 

|1 Introducción ............................................................................................................................... 5|
|---|
|1.1 Objetivo ................................................................................................................................... 5|
|1.2 Alcance .................................................................................................................................... 5|
|1.3 Tratamiento de errores Excepcionales en el WS .................................................................... 6|
|1.4 Tratamiento de errores en el WS por validaciones de formato.............................................. 7|
|1.5 Tratamiento de errores en el WS por validaciones del negocio ............................................. 8|
|1.6 Operatoria ............................................................................................................................... 9|
|**1.6.1 Informar Resumen diario por Punto de Explotación**..................................................... 9|
|1.7 Casos de Uso ........................................................................................................................... 9|
|**1.7.1 Informar Resumen diario de Máquinas Electrónicas para un Punto de Explotación**... 9|
|**1.7.2 Informar Resumen diario – Otros (Partidas de Bingo, Cajas Consolidadas Bingo y**<br>**Mesas Vivas) para un Punto de Explotación**......................................................................... 12|
|**1.7.3 Informar Máquinas Electrónicas por Lote**.................................................................... 12|
|1.8 Manejo transaccional ............................................................................................................ 14|
|2 Web Services de Negocio ......................................................................................................... 15|
|2.1 Dirección URL ........................................................................................................................ 15|
|2.2 Validaciones sobre la Entidad informante ............................................................................ 15|
|2.3 Autenticación ........................................................................................................................ 15|
|2.4 Operaciones .......................................................................................................................... 17|
|**2.4.1 Informar Resumen Diario – Máquinas Electrónicas (informarResumenDiaME)**......... 17|
|**2.4.1.1 Mensaje de Solicitud**.................................................................................................. 17|
|**2.4.1.2 Mensaje de Respuesta**............................................................................................... 19|
|**2.4.1.3 Validaciones del Negocio**........................................................................................... 20|
|**2.4.1.4 Ejemplos**..................................................................................................................... 22|
|**2.4.2 Responder Solicitud – Máquinas Electrónicas (responderSolicitudME)**...................... 24|
|**2.4.2.1 Mensaje de Solicitud**.................................................................................................. 24|
|**2.4.2.2 Mensaje de Respuesta**............................................................................................... 26|
|**2.4.2.3 Validaciones del Negocio**........................................................................................... 27|
|**2.4.2.4 Ejemplos**..................................................................................................................... 28|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0003-00.png)


|**2.4.3 Informar Resumen Diario – Otros (informarResumenDiaOtros)**................................. 30|
|---|
|**2.4.3.1 Mensaje de Solicitud**.................................................................................................. 31|
|**2.4.3.2 Mensaje de Respuesta**............................................................................................... 34|
|**2.4.3.3 Validaciones del Negocio**........................................................................................... 35|
|**2.4.3.4 Ejemplos**..................................................................................................................... 38|
|**2.4.4 Consultar Máquina Electrónica Informada (consultarMEInformada)**......................... 43|
|**2.4.4.1 Mensaje de Solicitud**.................................................................................................. 43|
|**2.4.4.2 Mensaje de Respuesta**............................................................................................... 44|
|**2.4.4.3 Validaciones del Negocio**........................................................................................... 46|
|**2.4.5 Consultar Ids de Máquinas Electrónicas Informadas (consultarIdsMEInformadas)**... 46|
|**2.4.5.1 Mensaje de Solicitud**.................................................................................................. 46|
|**2.4.5.2 Mensaje de Respuesta**............................................................................................... 47|
|**2.4.5.3 Validaciones del Negocio**........................................................................................... 48|
|**2.4.6 Consultar Ids de Máquinas Electrónicas Pendientes (consultarIdsMEPendientes)**.... 49|
|**2.4.6.1 Mensaje de Solicitud**.................................................................................................. 49|
|**2.4.6.2 Mensaje de Respuesta**............................................................................................... 50|
|**2.4.6.3 Validaciones del Negocio**........................................................................................... 51|
|**2.4.7 Consultar Resumen Diario - Otros (consultarResumenDiaOtros)**............................... 51|
|**2.4.7.1 Mensaje de Solicitud**.................................................................................................. 51|
|**2.4.7.2 Mensaje de Respuesta**............................................................................................... 52|
|**2.4.7.3 Validaciones del Negocio**........................................................................................... 57|
|**2.4.7.4 Ejemplos**..................................................................................................................... 57|
|**2.4.8 Informar Máquinas Electrónicas por Lote (informarLoteME)**...................................... 61|
|**2.4.8.1 Mensaje de Solicitud**.................................................................................................. 61|
|**2.4.8.2 Mensaje de Respuesta**............................................................................................... 63|
|**2.4.8.3 Validaciones del Negocio**........................................................................................... 64|
|**2.4.8.4 Ejemplos**..................................................................................................................... 64|
|**2.4.9 Consultar Lotes de Máquinas Electrónicas (consultarLoteME)**................................... 67|
|**2.4.9.1 Mensaje de Solicitud**.................................................................................................. 67|
|**2.4.9.2 Mensaje de Respuesta**............................................................................................... 68|
|**2.4.9.3 Validaciones del Negocio**........................................................................................... 69|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0004-00.png)


|**2.4.9.4 Ejemplos**..................................................................................................................... 69|
|---|
|**2.4.10 Dummy**......................................................................................................................... 72|
|**2.4.10.1Mensaje de Solicitud**................................................................................................. 72|
|**2.4.10.2 Mensaje de Respuesta**............................................................................................. 73|
|**2.4.10.3 Ejemplo**..................................................................................................................... 73|
|3 Definición de tipos de datos ..................................................................................................... 74|
|3.1 Simple Types.......................................................................................................................... 74|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0005-00.png)


## 1 Introducción 

## 1.1 Objetivo 

Brindar la información necesaria para desarrollar un cliente del Web Service de informe de operaciones en puntos de explotación. 

## 1.2 Alcance 

Comprende desde la definición del WSDL hasta las validaciones de negocio que realizará el servicio. 

El presente WS permite llevar a cabo las siguientes operaciones: 

- Informar el resumen del día por punto de explotación – Máquinas Electrónicas 

- Informar el resumen del día por punto de explotación – Otros 

- Informar el estado de contadores de una Máquina Electrónica - Solicitud Puntual 

- Consultar Ids. de Máquinas Electrónicas Informadas y Pendientes 

- Consultar el detalle de la información enviada - Máquinas Electrónicas 

- Consultar el detalle de la información enviada – Otros (Partidas de Bingo y Cajas 

- Consolidadas) 

- Informar las altas, bajas y modificaciones de máquinas electrónicas por Lote 

- Consultar el resultado de los lotes de máquinas electrónicas enviados (según origen 

- Web o WS) 

- Dummy (verificación del estado del webservice) 

Este documento debe complementarse con los documentos correspondientes al Servicio de Autenticación y Autorización (WSAA), al SERVICIO DE AUTENTICACION DE CONTRIBUYENTES DE ARCA y Resoluciones Generales que norman los proyectos pertinentes. 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0006-00.png)


## 1.3 Tratamiento de errores Excepcionales en el WS 

Los errores excepcionales serán del tipo descriptivo y tendrán el siguiente tratamiento: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0006-03.png)


_(Ejemplo)_ 

donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0006-06.png)


Describe al error que se generó al procesar la solicitud. 

Los errores excepcionales incluyen también errores graves de estructura XML (ej: tags sin cerrar). 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0007-00.png)


## 1.4 Tratamiento de errores en el WS por validaciones de formato 

El tratamiento de errores originados por validaciones de formato (definido en los diferentes tipos de datos), para todos los métodos, tendrá el siguiente esquema: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0007-03.png)


Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0007-05.png)


Cabe aclarar que, de no superar alguna de las validaciones de formato, el WS devolverá el arrayErroresFormato y no continuará con las validaciones de negocio, por lo cual no existirá el elemento arrayErrores. Son excluyentes. 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0007-07.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0008-00.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0008-01.png)


## 1.5 Tratamiento de errores en el WS por validaciones del negocio 

El tratamiento de errores originados por validaciones del negocio, para todos los métodos, tendrá el siguiente esquema: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0008-04.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0008-05.png)


Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0008-07.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0009-00.png)


## 1.6 Operatoria 

### 1.6.1 Informar Resumen diario por Punto de Explotación 

Se podrán obtener los siguientes resultados: 

**A** : Aceptado sin inconsistencias. En este caso el response NO va a contener el arrayErrores ni el arrayErroresFormato. 

**R** : Rechazado. El requerimiento presenta errores que impiden la aceptación. Esto puede suceder ante errores de formato o errores de validaciones de negocio excluyentes (ejemplo máquina no registrada en JAzA). 

Los errores de formato serán indicados mediante el array arrayErroresFormato, mientras que los errores por validaciones del negocio serán detallados mediante el array arrayErrores. 

## 1.7 Casos de Uso 

### 1.7.1 Informar Resumen diario de Máquinas Electrónicas para un Punto de Explotación 

El resumen diario de información de máquinas electrónicas se realiza máquina por máquina, debiendo enviarse un resumen por día de la operatoria de cada máquina. 

Antes de poder informar el resumen diario de máquinas electrónicas para un punto de explotación dado, se debe: 

- Registrar el Punto de Explotación en la aplicación web JAzA 

- Registrar las máquinas electrónicas de dicho punto de explotación en la aplicación web JAzA. 

Una vez realizados los pasos previos descriptos, desde WSJAZA se podrá proceder a: 

- Invocar el método consultarIdsMEPendientes, indicando como parámetro el número identificador del punto de explotación, para obtener el listado de máquinas cuyos movimientos deben informarse. Este paso es opcional. 

- Por cada máquina, invocar el método informarResumenDiaME. 

### **Informe aceptado sin inconsistencias:** 

Se invoca el método para informar el resumen diario. El resultado del requerimiento es A. 

**Informe con al menos una inconsistencia de nivel rechazo:** 

Se invoca el método para informar el resumen diario. El resultado del requerimiento es R. 

### **Presentaciones diarias** 

El envío de información, el cual se realiza por máquina y por día, debe efectuarse siempre de forma secuencial, desde la fecha de inico de operación hasta la fecha actual o hasta la fecha en que dejó de operar (inclusive), según corresponda. 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0010-00.png)


El sistema no aceptará saltos en las presentaciones dentro de la vigencia de una máquina; así como tampoco aceptará saltos en los contadores entre un día y otro, los mismos deben incrementarse, como consecuencia de la operatoria normal de la máquina; o en su defecto, mantener los mismos valores. Sólo se aceptarán diferencias entre los contadores finales y los iniciales del día siguiente, ante la presencia de una secuencia (reseteo o rollover). 

Ejemplo de datos para una máquina con fecha de inicio de operación el 01/01/2015 y fecha de fin de operación 03/01/2015 (vigencia: 01/01/2015 - 03/01/2015): 

|fecha<br>Presentacion|nro<br>Present|secuen|Denom<br>Contabilidad|Co|ntadore|s Iniciales||C|ontador|es Finales||
|---|---|---|---|---|---|---|---|---|---|---|---|
|||||juegosJug|coinIn|coinOut|jackpot|juegosJug|coinIn|coinOut|jackpot|
|2015-01-01|1|1|10|0|0|0|0|200|200|200|200|
|2015-01-02|1|1|10|200|200|200|200|300|300|300|300|
|2015-01-03|1|1|10|300|300|300|300|400|400|400|400|



Ejemplo de datos para una máquina que posee dos intervalos de vigencia [01/01/2015 - 04/01/2015] y [01/02/2015 – 03/02/2015]: 

|fecha<br>Presentacion|nro<br>Present|secuen|Denom<br>Contabilidad|C|ontadore|s Iniciales||C|ontador|es Finales||
|---|---|---|---|---|---|---|---|---|---|---|---|
|||||juegosJug|coinIn|coinOut|jackpot|juegosJug|coinIn|coinOut|jackpot|
|2015-01-01|1|1|10|0|0|0|0|200|200|200|200|
|2015-01-02|1|1|10|200|200|200|200|300|300|300|300|
|2015-01-03|1|1|10|300|300|300|300|400|400|400|400|
|2015-01-04|1|1|10|400|400|400|400|500|500|500|500|
|2015-02-01|1|1|15|0|0|0|0|300|300|300|300|
|2015-02-02|1|1|15|300|300|300|300|450|450|450|450|
|2015-02-03|1|1|15|450|450|450|450|600|600|600|600|



### **Secuencia** 

Si una máquina tuvo eventos de reseteo o rollover, se deberá realizar una invocación adicional por cada evento, incrementando en cada caso el número de secuencia. Este incremento se realiza por cada reseteo dentro de un mismo día. Comenzado el envío de información para una nueva fecha, se deberá reiniciar la secuencia con el número 1. Es importante respetar el orden en fecha y hora de cada secuencia al momento de invocar el método. 

En caso de rechazo por parte del sistema WSJAZA para una presentación y secuencia de una máquina, se deberá corregir la causa de dicho rechazo y volver a informar la máquina, con el mismo número de presentación y secuencia. 

Ejemplo de datos de secuencia para una máquina: 

|fecha Presentacion|nro Presentacion|secuencia|fechaHora SecuenciaInicio|fechaHora SecuenciaFin|
|---|---|---|---|---|
|2015-01-01|1|1|2015-01-01T06:00:00|2015-01-02T06:00:00|
|2015-01-02|1|1|2015-01-02T06:00:00|2015-01-02T12:00:00|
|2015-01-02|1|2|2015-01-02T12:00:00|2015-01-02T17:00:00|
|2015-01-02|1|3|2015-01-02T17:00:00|2015-01-03T06:00:00|
|2015-01-03|1|1|2015-01-03T06:00:00|2015-01-04T06:00:00|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0011-00.png)


### Ejemplo de contadores en una secuencia para una máquina: 

|fecha<br>Presentacion|nro<br>Present|secuen|Co|ntadore|s Iniciales||C|ontador|es Finales||
|---|---|---|---|---|---|---|---|---|---|---|
||||juegosJug|coinIn|coinOut|jackpot|juegosJug|coinIn|coinOut|jackpot|
|2015-01-01|1|1|100|100|100|100|200|200|200|200|
|2015-01-02|1|1|200|200|200|200|300|300|300|300|
|2015-01-02|1|2|0|0|0|0|100|100|100|100|
|2015-01-02|1|3|0|0|0|0|200|200|200|200|
|2015-01-03|1|1|200|200|200|200|400|400|400|400|



### **Rectificativa** 

Si la información de una máquina es aceptada por el sistema WSJAZA pero el emisor luego descubre que la información enviada es incorrecta, deberá volver a enviar la misma con los datos correctos, incrementando en 1 el número de la última presentación enviada para dicha máquina. 

Se deberán enviar (con Nro.Presentación incrementado en 1) tantas secuencias como se desee que la información diaria de esa máquina quede registrada, independientemente de cuantas secuencias tenía la presentación original incorrecta. Sólo se toma como válida la última presentación (y sus secuencias) de una máquina para cada fecha de presentación, tomando dicha presentación como Rectificativa de la anterior. 

Las rectificativas pueden realizarse dentro de los 30 días desde la fecha de presentación. La rectificación de una presentación invalida las presentaciones existentes con fecha posterior a la misma, las cuales deberán enviarse nuevamente como presentaciones número 1. El sistema realizará todas las validaciones correspondientes a la secuencia de fechas y de contadores enviados en estas nuevas presentaciones. 

Ejemplo de rectificativa para una máquina: 

Se realizaron los envíos desde el 01/01/2015 hasta el 04/01/2015 con nro de presentación 1. Se quiere rectificar la presentación correspondiente al día 03/01/2015, con lo cual se realiza el envío para dicha fecha con nro. de presentación 2, quedando las presentaciones subsiguientes inválidas (para este ejemplo presentación nro. 1 del 04/01/2015). Luego se realiza el envío de la presenta nro 1 para dicha presentación inválida, quedando está correctamente registrada. 

|fecha|Nro|secuencia|fechaHora|fechaHora|Estado|
|---|---|---|---|---|---|
|Presentacion|Presentacion||SecuenciaInicio|SecuenciaFin||
|2015-01-01|1|1|2015-01-01T06:00:00|2015-01-02T06:00:00|Válida|
|2015-01-02|1|1|2015-01-02T06:00:00|2015-01-03T06:00:00|Válida|
|2015-01-03|1|1|2015-01-03T06:00:00|2015-01-04T06:00:00|Rectificada|
|2015-01-04|1|1|2015-01-04T06:00:00|2015-01-05T06:00:00|Inválida|
|2015-01-03|2|1|2015-01-03T06:00:00|2015-01-04T06:00:00|Válida|
|2015-01-04|1|1|2015-01-04T06:00:00|2015-01-05T06:00:00|Válida|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0012-00.png)


1.7.2 Informar Resumen diario – Otros (Partidas de Bingo, Cajas Consolidadas Bingo y Mesas Vivas) para un Punto de Explotación 

El resumen diario de información de partidas de bingo y cajas consolidadas de bingo y mesas vivas se realiza de forma conjunta, en una sola invocación, debiendo enviarse un resumen por día. 

Antes de poder informar el resumen diario para un punto de explotación dado, se debe: 

 Registrar el Punto de Explotación en la aplicación web JAzA 

 Registrar, en caso de corresponder, la cantidad de sillas (sala de bingo) y la cantidad y tipos de mesas vivas asociadas a dicho punto de explotación en la aplicación web JAzA 

Una vez realizados los pasos previos descriptos, desde WSJAZA se podrá proceder a: 

 Invocar el método informarResumenDiaOtros, indicando como parámetros mínimos obligatorios el número de punto de explotación y la fecha a la cual corresponde la presentación. En caso de corresponder, se deberá incluir también el detalle de partidas de bingos, la caja consolidada de bingos y las cajas consolidadas de mesas vivas (una por cada tipo de mesa). 

o En caso de rechazo por parte del sistema WSJAZA para una presentación, se deberá corregir la causa de dicho rechazo y volver a informar el resumen completo, con el mismo número de presentación. 

o Si la información es aceptada por el sistema WSJAZA pero el emisor luego descubre que la información enviada es incorrecta, deberá volver a enviar la misma con los datos correctos, incrementando el número de presentación en 1. Se deberá enviar toda la información, no solo la parte que fue corregida. 

 Invocar el método consultarResumenDiaOtros, indicando como parámetro el número identificador del punto de explotación y la fecha de la presentación informada, para verificar la información registrada. Este paso es opcional. 

### **Informe aceptado sin inconsistencias:** 

Se invoca el método para informar el resumen diario. El resultado del requerimiento es A. 

### **Informe con al menos una inconsistencia de nivel rechazo:** 

Se invoca el método para informar el resumen diario. El resultado del requerimiento es R. 

### 1.7.3 Informar Máquinas Electrónicas por Lote 

El informe de máquinas electrónicas por lote permite el alta, la baja y la modificación de una o más máquinas mediante la invocación del método InformarLoteME. A cada invocación del método se le asignará un número de lote, el cual luego podrá ser utilizado para consultar el resultado del proceso del lote, utilizando el método ConsultarLoteME. 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0013-00.png)


Este proceso realizará un conjunto de validación según cuál sea el tipo de operación que se desea realizar con cada máquina incluida en el lote enviado. 

**Alta** : 

- No debe existir una máquina activa para la CUIT y punto de explotación con la misma identificación electrónica. 

- No debe existir una máquina con igual código de marca, código de modelo y número de serie, excepto cuando la máquina existente con estas características sea de tipo multipuesto. Una máquina puede tener uno o más periodos de vigencia. Cuando la máquina se da alta por primera vez, sólo se realizan las validaciones mencionadas previamente, pero cuando se desea dar de alta una máquina con uno o más periodos de vigencia anteriores, se realiza una tercera validación: 

- La fecha de inicio de operación de este nuevo periodo de vigencia debe ser mayor a la fecha de fin de operación del último periodo de vigencia informado. 

### **Baja** : 

- Debe existir una máquina activa para la CUIT y punto de explotación con la misma identificación electrónica. 

 La fecha de fin de operación debe ser igual o mayor a la fecha de inicio de operación. 

- La máquina debe contar con todas las presentaciones desde la fecha de inicio de operación hasta inclusive la fecha de fin de operación de dicha máquina. Si se desea dar de baja una máquina que se dio de alta por error, se deberá enviar como fecha de fin de operación la misma fecha que se le asigno como inicio de operación. Ante estos casos no se validará la existencia de la presentación. 

 La máquina no debe contar con presentaciones posteriores a la fecha de fin de operación enviada. 

**Modificación** : 

- Debe existir una máquina activa para la CUIT y punto de explotación con la misma identificación electrónica. 

- Si se desea modificar el código de marca, el código de modelo, número de serie y/o la fecha de inicio de operación, la máquina no debe contar con presentaciones para el periodo de vigencia activo. 

- Si la máquina posee uno o más periodos de vigencia previos y se desea modificar la fecha de inicio de operación (periodo de vigencia activo), la misma debe ser mayor a la fecha de fin de operación del periodo de vigencia inmediato anterior. 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0014-00.png)


## 1.8 Manejo transaccional 

Si no se obtiene respuesta luego de la invocación de un método, puede haber ocurrido un error de comunicación (corte de conexión, timeout, etc.) De ser así puede ocurrir que el request no llegue a los servidores de ARCA o que llegue y se emita una respuesta pero la misma no llegue al cliente. 

Si se invoca el método para informar el resumen diario y no se obtiene respuesta, deberá utilizarse el método de consulta individual de máquina electrónicas para verificar si la información ya fue registrada en los servidores ARCA. De no ser así, se deberá reenviar la información. Cabe aclarar que si se reenvía la información sin verificar previamente la no recepción del envío previo, el sistema rechazará el envío en caso de ser un duplicado (misma fecha de presentación, numero de presentación y secuencia para una máquina dada). 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0015-00.png)


## 2 Web Services de Negocio 

## 2.1 Dirección URL 

Este servicio se llama en Testing desde: 

<u>https://fwshomo.afip.gov.ar/wsjaza/JAZAService</u> 

Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web. 

Para visualizar el WSDL en Testing: 

<u>https://fwshomo.afip.gov.ar/wsjaza/JAZAService?wsdl</u> 

Este servicio se llama en Producción desde: 

<u>https://serviciosjava.afip.gob.ar/wsjaza/JAZAService</u> 

Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web. Para visualizar el WSDL en Producción: https://serviciosjava.afip.gob.ar/wsjaza/JAZAService?wsdl 

## 2.2 Validaciones sobre la Entidad informante 

|**Campo**|**Validación**|**NO es superada**|
|---|---|---|
|cuitRepresentada|Debe encontrarse activa en el<br>Sistema Registral|Rechaza|
|cuitRepresentada|Debe encontrarse dentro del<br>padrón de JAzA|Rechaza|
|token|La CUIT emisora deberá<br>figurar en la lista de CUITs<br>proveedoras homologadas|Rechaza|



## 2.3 Autenticación 

Para utilizar cualquiera de los métodos disponibles en el presente WS se deberá remitir la información obtenida del WSAA resultante del proceso de autenticación, mediante el siguiente esquema: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0015-15.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0016-00.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0016-01.png)


### Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0016-03.png)


|**Campo / Grupo **|**Descripción**|**Obligatorio**|**Tipo **|**Longitud**|
|---|---|---|---|---|
|token|Token devueltopor el WSAA|S|String|--|
|sign|Signature devuelta por el WSAA|S|String|--|
|cuitRepresentada|CUIT de la Entidad|S|CuitSimpleType|11|



Se validará en todos los casos que la CUIT informante se encuentre entre sus representados. El Token y el Sign remitidos deberán ser válidos y no estar vencidos. 

De no superarse algunas de las situaciones descriptas anteriormente retornará un error del tipo <u>excepcional.</u> 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0017-00.png)


## 2.4 Operaciones 

### 2.4.1 Informar Resumen Diario – Máquinas Electrónicas (informarResumenDiaME) 

Mediante este método se podrá informar el resumen diario de la operatoria de máquinas electrónicas para cada punto de explotación, indicando para cada máquina el estado inicial y final de sus contadores, reseteos, etc. 

### 2.4.1.1 Mensaje de Solicitud 

### **Esquema** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0017-06.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0017-07.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0018-00.png)


#### Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0018-02.png)


|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor del<br>request|S|AuthRequestType|--|
|nroPuntoExplotacion|Número identificador del<br>Punto de Explotación que<br>se está informando|S|short|5|
|fechaPresentacion|Fecha de lapresentación|S|date|--|
|nroPresentacion|Número de lapresentación|S|short|4|
|detalleMaquinaElectronica|Detalle de la máquina<br>electrónica que se está<br>informando|S|DetalleMaquinaElect r<br>onicaType|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0018-04.png)


### **DetalleMaquinaElectronicaType** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|idMaquina|Identificador de la máquina<br>electrónica|S|IdMaquinaElectronicaSimple<br>Type|--|
|secuencia|Número de secuencia. Para<br>un día y una máquina dada,<br>deberá comenzar en 1|S|short|4|
|fechaHoraSecuenci a Inicio|Fecha y hora de inicio de la<br>secuencia informada|S|dateTime|--|
|fechaHoraSecuenci a Fin|Fecha y hora de fin de la<br>secuencia informada|S|dateTime|--|
|denomContabilidad|Denominación de<br>Contabilidad|S|ImporteNoNegativoSimpleTy<br>pe|--|
|contadoresInicial|Grupo con los valores<br>iniciales de los contadores|S|GrupoContadoresMEType|--|
|contadoresFinal|Grupo con los valores<br>finales de los contadores|S|GrupoContadoresMEType|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0019-00.png)


### 2.4.1.2 Mensaje de Respuesta 

### **Esquema** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0019-03.png)


### **Donde:** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0019-05.png)


|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|resultado|Indica si la información provista fue aceptada<br>opresenta errores|S|ResultadoSimpleType|1|
|arrayErrores|Si la información enviada no supera las<br>validaciones de negocio, en este array se<br>detallan los errores detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta errores de formato<br>(tags inválidos, sin cerrar, datos que no<br>corresponden al tipo de dato del<br>elemento, etc), en este array se detallan<br>dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0020-00.png)


### 2.4.1.3 Validaciones del Negocio 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0020-02.png)


#### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|cuitRepresentada, nroPuntoExplotacion|1000|El punto de explotación deberá estar dado de<br>alta en el sistema JAzA para la CUIT<br>representada|Rechaza|
|fechaPresentacion|1020|La fecha de presentación no puede ser superior<br>a la fecha actual|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion, idMaquina|1001|La máquina electrónica a informar debe estar<br>declarada en JAzA para la CUIT y punto de<br>explotaciónyfecha indicada|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion, idMaquina,<br>fechaPresentacion|1002|La fecha de presentación indicada no debe ser<br>anterior al inicio de operaciones registrado en<br>JAzApara la máquina electrónica|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion, idMaquina,<br>fechaPresentacion|1003|Antes de informar los datos de la máquina<br>electrónica para la fecha indicada, debe<br>informarlospara laprimer fechapendiente|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion, idMaquina,<br>fechaPresentacion|1004|Sólo se pueden rectificar presentaciones<br>dentro de los 30 días|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion, idMaquina,<br>fechaPresentacion,nroPresentacion|1005|Para el primer envío de información de una<br>máquina en una fecha dada, se debe informar<br>número depresentación 1|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion, idMaquina,<br>fechaPresentacion, nroPresentacion,<br>nroSecuencia|1006|Para el primer envío de información de una<br>máquina en una fecha dada, se debe informar<br>secuencia 1|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion, idMaquina,<br>fechaPresentacion, nroPresentacion,<br>nroSecuencia|1007|Si se informa una secuencia adicional para una<br>máquina (debido a la existencia de un rollover<br>o reseteo) se debe indicar el mismo número de<br>presentación e incrementar el número de<br>secuencia en unopara dicha máquina|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion, idMaquina,<br>fechaPresentacion, nroPresentacion,<br>nroSecuencia|1008|Para el primer envío de información de una<br>máquina en una fecha y número de<br>presentación dada (rectificativa), se debe<br>informar secuencia 1|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion, idMaquina,<br>fechaPresentacion, nroPresentacion|1009|Para una máquina, punto de explotación y<br>fecha dada, se debe informar nro de<br>presentación 1 si es el primer envío. Si no es el<br>primer envío, se deberá informar el mismo<br>número depresentación enviadopreviamente|Rechaza|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0021-00.png)


|||(si es una nueva secuencia) o incrementar el<br>número de presentación en 1 (si es una<br>rectificativa)||
|---|---|---|---|
|cuitRepresentada,<br>nroPuntoExplotacion, idMaquina,<br>fechaPresentacion, nroPresentacion,<br>nroSecuencia,<br>fechaHoraSecuenciaInicio,<br>fechaHoraSecuenciaFin|1010|Si se informa una nueva secuencia para una<br>máquina, la fecha-hora de inicio de secuencia<br>debe ser mayor o igual a la fecha-hora de fin de<br>secuencia de la secuencia anterior|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion, idMaquina,<br>fechaPresentacion, nroPresentacion,<br>nroSecuencia, contadoresInicial.juegos<br>Jugados, contadoresFinal.juegosJ<br>ugados|1011|Si se informa la primer secuencia de una<br>máquina y existen datos informados el día<br>anterior, el contador inicial de juegos jugados<br>deberá coincidir con el contador final de juegos<br>jugados de la última secuencia informada el día<br>anteriorpara esa máquina|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion, idMaquina,<br>fechaPresentacion, nroPresentacion,<br>nroSecuencia, contadoresInicial.coinIn ,<br>contadoresFinal.coinIn|1012|Si se informa la primer secuencia de una<br>máquina y existen datos informados el día<br>anterior, el contador inicial de coin-in deberá<br>coincidir con el contador final de coin-in de la<br>última secuencia informada el día anterior para<br>esa máquina|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion, idMaquina,<br>fechaPresentacion, nroPresentacion,<br>nroSecuencia, contadoresInicial.coinO<br>ut, contadoresFinal.coinOut|1013|Si se informa la primer secuencia de una<br>máquina y existen datos informados el día<br>anterior, el contador inicial de coin-out deberá<br>coincidir con el contador final de coin-out de la<br>última secuencia informada el día anterior para<br>esa máquina|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion, idMaquina,<br>fechaPresentacion, nroPresentacion,<br>nroSecuencia, contadoresInicial.jackp o<br>t, contadoresFinal.jackpot|1014|Si se informa la primer secuencia de una<br>máquina y existen datos informados el día<br>anterior, el contador inicial de jackpot deberá<br>coincidir con el contador final de jackpot de la<br>última secuencia informada el día anterior para<br>esa máquina|Rechaza|
|contadoresInicial.juegos ,<br>contadoresFinal.juegos|1101|El contador final de juegos debe ser mayor o<br>igual al contador inicial|Rechaza|
|contadoresInicial.coinIn ,<br>contadoresFinal.coinIn|1102|El contador final de coin-in debe ser mayor o<br>igual al contador inicial|Rechaza|
|contadoresInicial.coinO ut,<br>contadoresFinal.coinOut|1103|El contador final de coin-out debe ser mayor o<br>igual al contador inicial|Rechaza|
|contadoresInicial.jackpo t,<br>contadoresFinal.jackpo t|1104|El contador final de jackpot debe ser mayor o<br>igual al contador inicial|Rechaza|
|fechaHoraSecuenciaInic io,<br>fechaHoraSecuenciaFin|1105|La Fecha y Hora de Secuencia Fin no puede ser<br>menor a la FechayHora de Secuencia de inicio|Rechaza|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0022-00.png)


### 2.4.1.4 Ejemplos 

**Ejemplo 1: se envía información de la máquina SDFGDFG1 del punto de explotación 1 correspondiente a la fecha 05/10/2014. La misma supera todas las validaciones y es aceptada.** 

Request: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0022-04.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0022-05.png)


Response: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0022-07.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0023-00.png)


### **Ejemplo 2: se envía información de la máquina SDFGDFG1 del punto de explotación 1 correspondiente a la fecha 20/10/2014. La misma es rechazada porque hay información correspondiente a fechas previas que aún no ha sido informada.** 

Request: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0023-03.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0023-04.png)


Response: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0023-06.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0024-00.png)


### 2.4.2 Responder Solicitud – Máquinas Electrónicas (responderSolicitudME) 

Mediante este método se podrá responder el requerimiento de una máquina electrónica puntal que se ha solicitado desde ventanilla electrónica. 

### 2.4.2.1 Mensaje de Solicitud 

Esquema 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0024-05.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0024-06.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0025-00.png)


#### Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0025-02.png)


|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(max)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|
|idSolicitud|Número identificador de<br>la solicitud publicada en<br>ventanilla electrónica que<br>se está respondiendo|S|long|12|
|estado|Estado de la máquina|S|EstadoMESimpleType|--|
|detalleMaquinaElectronica|Detalle de la máquina<br>electronica|S|DetalleMaquinaElectr o<br>nicaType|--|



### **DetalleMaquinaElectronicaType** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(max)**|
|---|---|---|---|---|
|idMaquina|Identificador de la máquina<br>electrónica|S|IdMaquinaElectronicaSimple<br>Type|--|
|secuencia|Número de secuencia. Para un día<br>y una máquina dada, deberá<br>comenzar en 1|S|short|4|
|fechaHoraSecuenci<br>a Inicio|Fecha y hora de inicio de la<br>secuencia informada|S|dateTime|--|
|fechaHoraSecuenci<br>a Fin|Fecha y hora de fin de la secuencia<br>informada|S|dateTime|--|
|denomContabilidad|Denominación de Contabilidad|S|ImporteNoNegativoSimpleTy<br>pe|--|
|contadoresInicial|Grupo con los valores iniciales de<br>los contadores|S|GrupoContadoresMEType|--|
|contadoresFinal|Grupo con los valores finales de<br>los contadores|S|GrupoContadoresMEType|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0026-00.png)


### 2.4.2.2 Mensaje de Respuesta 

#### **Esquema** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0026-03.png)


Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0026-05.png)


|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|estado|Indica si la información provista fue<br>aceptada o presenta errores|S|ResultadoSimpleType|1|
|arrayErrores|Si la información enviada no supera<br>las validaciones de negocio, en este<br>array se detallan los errores<br>detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta errores de<br>formato (tags inválidos, sin cerrar,<br>datos que no corresponden al tipo<br>de dato del elemento, etc), en este<br>array se detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0027-00.png)


### 2.4.2.3 Validaciones del Negocio 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0027-02.png)


#### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|estado,<br>detalleMaquinaElectronic a|7000|Si informa un estado de Máquina electrónica igual a<br>ND (no disponible) o BA (Baja) no debe enviar el<br>detalle de máquina electrónica|Rechaza|
|estado,<br>detalleMaquinaElectronic a|7001|Si informa el estado de Máquina electrónica igual a<br>OK, debe enviar el detalle de máquina electrónica<br>solicitada.|Rechaza|
|cuitRepresentada,<br>idSolicitud, idMaquina|7002|Para la CUIT representada, idSolicitud e idMaquina<br>no se registra una solicitud.|Rechaza|
|idSolicitud|7003|Ya se registra una respuesta para la solicitud<br>indicada|Rechaza|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0028-00.png)


### **2.4.2.4 Ejemplos** 

**Ejemplo 1: se envía la información puntual de una máquina electrónica (idMaquina = SDFGDFG1) en respuesta a la solicitud publicada en ventanilla electrónica. La misma es rechazada ya que no se registra una solicictud para la CUIT, idSolicitud e idMaquina indicada.** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0028-03.png)


Response: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0028-05.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0029-00.png)


**Ejemplo 2: se envía la información puntual de una máquina electrónica (idMaquina = SDFGDFG1ZZ23) en respuesta a la solicitud publicada en ventanilla electrónica. La misma es Aceptada ya que se registra una solicitud para la CUIT, idSolicitud e idMaquina indicada.** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0029-02.png)


Response: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0029-04.png)


**Ejemplo 3: En respuesta a la solicitud de información puntual de la máquina electrónica (idMaquina = SDF4FG1ZZ23) publicada en ventanilla electrónica. Se informa que la misma no se encuentra disponible. La información enviada es aceptada.** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0030-00.png)


Request: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0030-02.png)


Response: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0030-04.png)


### 2.4.3 Informar Resumen Diario – Otros (informarResumenDiaOtros) 

Mediante este método se podrá informar el resumen diario para cada punto de explotación en lo que respecta a partidas de bingo, y cajas consolidadas de mesas vivas y bingo, en caso de corresponder. 

Si en una determinada fecha no se registran operaciones de bingo y/o mesas vivas, debe enviarse un requerimiento de informe sin los atributos , 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0030-08.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0030-09.png)


(ver ejemplo 3). 

, 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0031-00.png)


### **2.4.3.1 Mensaje de Solicitud** 

Esquema 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0031-03.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0032-00.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0032-01.png)


Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0032-03.png)


|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de autenticación<br>del emisor del request|S|AuthRequestType|--|
|nroPuntoExplotacion|Número identificador del<br>Punto de Explotación que se<br>está informando|S|short|5|
|fechaPresentacion|Fecha de lapresentación|S|date|--|
|nroPresentacion|Número de lapresentación|S|short|4|
|arrayDetallePartidasBingo|Lista de detalles de partidas<br>de bingo|N|ArrayDetallePartidas<br>BingoType|--|
|arrayCajasConsolidadaMesasV<br>ivas|Lista de cajas consolidadas de<br>mesas vivas|N|ArrayCajasConsolida<br>daMesasVivasType|--|
|cajaConsolidadaBingos|Caja consolidada de bingos|N|CajaConsolidadaBing<br>osType|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0032-05.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0033-00.png)


#### **DetallePartidaBingoType** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|nroPartida|Número departida|S|EnteroPositivoSimpleType|9|
|fechaHoraInicio|Fecha-hora de inicio de<br>lapartida|S|dateTime|--|
|valorCarton|Valor del cartón|S|ImporteNoNegativoSimpleType|--|
|nroSerie|Número de serie (se<br>debe informar sólo si<br>hay más de una serie<br>para una mismapartida)|N|EnteroPositivoSimpleType|4|
|cantidadCartonesSer ie|Cantidad de cartones en<br>la serie|S|EnteroNoNegativoSimpleType|6|
|cantidadCartonesVe<br>ndidos|Cantidad de cartones<br>vendidos|S|EnteroNoNegativoSimpleType|6|
|nroPrimerCartonVen<br>dido|Número del primer<br>cartón vendido|S|EnteroNoNegativoSimpleType|6|
|nroUltimoCartonVen<br>dido|Número del último<br>cartón vendido|S|EnteroNoNegativoSimpleType|6|
|totalPremiosPagados|Total de premios<br>pagados|S|ImporteNoNegativoSimpleType|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0033-03.png)


#### **CajaConsolidadaMesasVivasType** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|tipoMesa|Código identificador del tipo<br>de mesa|S|short|4|
|cantidadMesas|Cantidad de mesas del tipo<br>indicado|S|short|4|
|efectivoApertura|Efectivo en el momento de<br>apertura|S|ImporteNoNegativoSimpleType|--|
|efectivoCierre|Efectivo en el momento de<br>cierre|S|ImporteNoNegativoSimpleType|--|
|importeEqFichasAp e<br>rtura|Importe equivalente fichas<br>apertura|S|ImporteNoNegativoSimpleType|--|
|importeEqFichasCier<br>re|Importe equivalente fichas<br>cierre|S|ImporteNoNegativoSimpleType|--|
|totalRetiros|Total de retiros|S|ImporteNoNegativoSimpleType|--|
|totalReposiciones|Total de reposiciones|S|ImporteNoNegativoSimpleType|--|
|totalRetirosEqFichas|Total de retiros equivalente<br>fichas|S|ImporteNoNegativoSimpleType|--|
|totalReposicionesEq<br>Fichas|Total de reposiciones<br>equivalente fichas|S|ImporteNoNegativoSimpleType|--|
|totalVentas|Total de ventas|S|ImporteNoNegativoSimpleType|--|
|totalPagos|Total depagos|S|ImporteNoNegativoSimpleType|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0034-00.png)


|diferenciaCaja|Diferencia de caja (puede<br>serpositiva o negativa)|S|ImporteSimpleType|--|
|---|---|---|---|---|
|totalEqTicketsFondP<br>romOtorg|Total equivalente tickets<br>fondos promocionales<br>otorgados|S|ImporteNoNegativoSimpleType|--|
|totalEqTicketsFondP<br>romRecup|Total equivalente tickets<br>fondos promocionales<br>recuperados|S|ImporteNoNegativoSimpleType|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0034-02.png)


#### **CajaConsolidadaBingosType** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|efectivoApertura|Efectivo en el momento de<br>apertura|S|ImporteNoNegativoSimpleType|--|
|efectivoCierre|Efectivo en el momento de<br>cierre|S|ImporteNoNegativoSimpleType|--|
|totalVentas|Total de ventas|S|ImporteNoNegativoSimpleType|--|
|totalPagos|Total depagos|S|ImporteNoNegativoSimpleType|--|
|diferenciaCaja|Diferencia de caja (puede ser<br>positiva o negativa)|S|ImporteSimpleType|--|



#### **2.4.3.2 Mensaje de Respuesta** 

Esquema 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0034-07.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0035-00.png)


Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0035-02.png)


|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|resultado|Indica si la información provista<br>fue aceptada opresenta errores|S|ResultadoSimpleType|1|
|arrayErrores|Si la información enviada no<br>supera las validaciones de<br>negocio, en este array se<br>detallan los errores detectados|N|ArrayCodigosDescrip cionesType|--|
|arrayErroresFormato|Si el request presenta errores<br>de formato (tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo de dato<br>del elemento, etc), en este<br>arrayse detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



#### **2.4.3.3 Validaciones del Negocio** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0035-05.png)


#### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|cuitRepresentada,<br>nroPuntoExplotacion|2000|El punto de explotación deberá estar dado de alta<br>en el sistema JAzApara la CUIT representada|Rechaza|
|fechaPresentacion|2001|La fecha de presentación no puede ser superior a<br>la fecha actual|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,<br>fechaPresentacion,<br>nroPresentacion|2002|Si se trata de la primer presentación para esa fecha<br>de presentación, CUIT y nro. de punto de<br>explotación, el número de presentación debe ser 1.<br>Si es una presentación correctiva, debe ser igual a<br>1 + el último número de presentación informado<br>para esa fecha/CUIT/punto de explotación|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,<br>fechaPresentacion|2003|La fecha de presentación no puede ser posterior a<br>la última fecha informada + 1 (no se puede dejar<br>un día sin informar entre dospresentaciones)|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,<br>fechaPresentacion|2004|La fecha de presentación no puede ser anterior a la<br>fecha de la última presentación autorizada|Rechaza|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0036-00.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0036-01.png)


#### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|cantidadCartonesVendidos|2101|La cantidad de cartones vendidos no debe superar<br>los seis dígitos|Rechaza|
|cantidadCartonesSerie|2102|La cantidad de cartones de la serie no debe superar<br>los seis dígitos|Rechaza|
|nroPrimerCartonVendido|2103|El número del primer cartón vendido no debe<br>superar los seis dígitos|Rechaza|
|nroUltimoCartonVendido|2104|El número del último cartón vendido no debe<br>superar los seis dígitos|Rechaza|
|cantidadCartonesVendidos,<br>cantidadCartonesSerie|2105|La cantidad de cartones vendidos no puede ser<br>mayor a la cantidad de cartones de la serie|Rechaza|
|cantidadCartonesSerie,<br>nroPrimerCartonVendido,<br>nroUltimoCartonVendido|2106|La cantidad de cartones de la serie no puede ser<br>menor a la cantidad de cartones existente entre el<br>primer número de cartón vendidoyel último|Rechaza|
|cantidadCartonesVendidos,<br>nroPrimerCartonVendido,<br>nroUltimoCartonVendido|2107|La cantidad de cartones vendidos no puede ser<br>mayor a la cantidad de cartones existente entre el<br>primer número de cartón vendidoyel último|Rechaza|
|cantidadCartonesVendidos,<br>totalPremiosPagados|2108|Si la cantidad de cartones vendidos es 0 (cero), el<br>total depremiospagados debe ser 0(cero)|Rechaza|
|cantidadCartonesVendidos,<br>totalPremiosPagados|2109|Si la cantidad de cartones vendidos es mayor a 0<br>(cero), el total de premios pagados debe ser mayor a<br>0(cero)|Rechaza|
|fechaHoraInicio|2110|La fecha-hora informada no puede ser superior a la<br>actual|Rechaza|
|nroPartida, nroSerie|2111|El número de partida debe ser único para el punto de<br>explotación informado. Si existe más de una serie<br>para una misma partida, el número de partida podrá<br>estar duplicado, pero en cada caso con un número<br>de serie diferente|Rechaza|
|nroSerie|2112|La cantidad de cartones vendidos no debe superar<br>los cuatro dígitos|Rechaza|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0036-04.png)


#### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|efectivoApertura,|2201|Efectivo de apertura + total de ventas +|Rechaza|
|efectivoCierte, totalVentas,||diferencia de caja - total de pagos debería ser||
|totalPagos,diferenciaCaja||igual al efectivo de cierre||




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0036-07.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0037-00.png)


#### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|tipoMesa|2301|El tipo de mesa debe ser uno de los siguientes valores: 1 –<br>Ruleta<br>2 – Naipes<br>3 – Dados<br>4 – Torneo<br>99 – Otros|Rechaza|
|cantidadMesas|2302|La cantidad de mesas debe ser mayor o igual a 0(cero)|Rechaza|
|cantidadMesas|2303|La cantidad de mesas debe ser menor o igual a 9999(cero)|Rechaza|
|tipoMesa|2304|No se debe informar un mismo tipo de mesa más de una vez<br>en unapresentación dada(se totalizapor tipo de mesa)|Rechaza|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0038-00.png)


#### **2.4.3.4 Ejemplos** 

#### **Ejemplo 1: se envía información del punto de explotación 1 correspondiente a la fecha 22/03/2014. La misma supera todas las validaciones y es aceptada.** 

Request: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0038-04.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0039-00.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0039-01.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0039-02.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0039-03.png)


Response: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0040-00.png)


**Ejemplo 2: se envía información del punto de explotación 1 correspondiente a la fecha 23/03/2014. La misma no supera todas las validaciones y es rechazada.** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0040-02.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0041-00.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0041-01.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0041-02.png)


Response: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0042-00.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0042-01.png)


**Ejemplo 3: se envía información del punto de explotación 1 correspondiente a la fecha 22/03/2014. En la misma no se registran operaciones de bingo y/o mesas vivas. La solicitud es aceptada entendiéndose que en el día de la fecha no se produjeron operaciones de bingo y/o mesas vivas.** 

Request: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0042-04.png)


Response: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0042-06.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0043-00.png)


### 2.4.4 Consultar Máquina Electrónica Informada (consultarMEInformada) 

Mediante este método se podrá consultar la información enviada de una máquina para una fecha de presentación en particular: estado inicial y final de sus contadores, reseteos, etc. 

#### **2.4.4.1 Mensaje de Solicitud** 

#### **Esquema** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0043-05.png)


Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0043-07.png)


|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor del<br>request|S|AuthRequestType|--|
|nroPuntoExplotacion|Número identificador del<br>Punto de Explotación que se<br>está informando|S|short|5|
|fechaPresentacion|Fecha de lapresentación|S|date|--|
|idMaquina|Identificador Electrónico de<br>la máquina|S|short|4|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0044-00.png)


### **2.4.4.2 Mensaje de Respuesta** 

### **Esquema** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0044-03.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0044-04.png)


Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0044-06.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0045-00.png)


|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayDetalleMaquinasEl<br>e ctronicas|Lista de detalles de<br>máquinas electrónicas|N|ArrayDetalleMaquina<br>sElectronicasType|--|
|arrayErrores|Si la información enviada no<br>supera las validaciones de<br>negocio, en este array se<br>detallan los errores<br>detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar, datos<br>que no corresponden al tipo<br>de dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0045-02.png)


|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|idMaquina|Identificador de la<br>máquina electrónica|S|IdMaquinaElectronicaSimple<br>Type|--|
|secuencia|Número de secuencia.<br>Para un día y una máquina<br>dada, deberá comenzar en<br>1|S|short|4|
|fechaHoraSecuenci a<br>Inicio|Fecha y hora de inicio de<br>la secuencia informada|S|dateTime|--|
|fechaHoraSecuencia<br>Fin|Fecha y hora de fin de la<br>secuencia informada|S|dateTime|--|
|denomContabilidad|Denominación de<br>Contabilidad|S|ImporteNoNegativoSimpleTy<br>pe|--|
|contadoresInicial|Grupo con los valores<br>iniciales de los contadores|S|GrupoContadoresMEType|--|
|contadoresFinal|Grupo con los valores<br>finales de los contadores|S|GrupoContadoresMEType|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0046-00.png)


### 2.4.4.3 Validaciones del Negocio 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0046-02.png)


#### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|fechaPresentacion|3001|La fecha de presentación no puede ser<br>superior a la fecha actual|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion|3002|El punto de explotación deberá estar dado<br>de alta en el sistema JAzA para la CUIT<br>representada|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,|3003|Deberá existir al menos una presentación<br>para la máquina, punto de explotación y|Rechaza|
|fechaPresentacion,idMaquina||fechas buscadas||



### 2.4.5 Consultar Ids de Máquinas Electrónicas Informadas (consultarIdsMEInformadas) 

Mediante este método se podrá consultar el listado de Ids de máquinas electrónicas informadas para una fecha de presentación en particular. 

### 2.4.5.1 Mensaje de Solicitud 

#### **Esquema** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0046-09.png)


Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0046-11.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0047-00.png)


|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor del<br>request|S|AuthRequestType|--|
|nroPuntoExplotacion|Número identificador del<br>Punto de Explotación que se<br>está consultando|S|short|5|
|fechaPresentacion|Fecha de lapresentación|S|date|--|



### 2.4.5.2 Mensaje de Respuesta 

#### **Esquema** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0047-04.png)


Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0047-06.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0048-00.png)


|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|nroPuntoExplotacion|Número del Punto de Explotación|N|short|5|
|fechaPresentacion|Fecha de la Presentación|N|date|--|
|arrayIdsMaquinasElectro<br>nicas|Lista de Ids de máquinas<br>electrónicas informadas para el<br>punto de explotación<br>correspondientes a la fecha de<br>presentación indicada|N|ArrayIdsMaquinasEle<br>ctronicasType|--|
|arrayErrores|Si la información enviada no<br>supera las validaciones de<br>negocio, en este array se detallan<br>los errores detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta errores de<br>formato (tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo de dato del<br>elemento, etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0048-02.png)


|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|idMaquina|Identificador de la máquina|S|IdMaquinaElectronicaSimple|--|
||electrónica||Type||



2.4.5.3 Validaciones del Negocio 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0048-05.png)


#### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|nroPuntoExplotacion|5001|El punto de explotación deberá estar dado de alta|Rechaza|
|||en el sistema JAzApara la CUIT representada||
|fechaPresentacion|5002|Debe ser menor o igual a la fecha actual|Rechaza|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0049-00.png)


### 2.4.6 Consultar Ids de Máquinas Electrónicas Pendientes (consultarIdsMEPendientes) 

Mediante este método se podrá consultar el listado de Ids de máquinas electrónicas pendientes de ser informadas, indicando para cada Id. a partir de qué fecha no figuran datos informados. 

### 2.4.6.1 Mensaje de Solicitud 

### **Esquema** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0049-05.png)


Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0049-07.png)


|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de autenticación del<br>emisor del request|S|AuthRequestType|--|
|nroPuntoExplotacion|Número identificador del Punto<br>de Explotación que se está<br>consultando|S|short|5|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0050-00.png)


### 2.4.6.2 Mensaje de Respuesta 

### **Esquema** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0050-03.png)


#### Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0050-05.png)


|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|nroPuntoExplotacion|Número del Punto de Explotación|N|short|5|
|fechaPresentacion|Fecha de la Presentación|N|date|--|
|arrayIdsMaquinasElec<br>tro nicas|Lista de Ids de máquinas<br>electrónicas informadas para el<br>punto de explotación<br>correspondientes a la fecha de<br>presentación indicada|N|ArrayIdsMaquinasEle<br>ctronicasType|--|
|arrayErrores|Si la información enviada no supera<br>las validaciones de negocio, en este<br>array se detallan los errores<br>detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta errores de<br>formato (tags inválidos, sin cerrar,<br>datos que no corresponden al tipo<br>de dato del elemento, etc), en este<br>arrayse detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0051-00.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0051-01.png)


|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|idMaquina|Identificador de la máquina|S|IdMaquinaElectronic|--|
||electrónica||aSimple Type||
|fecha|Fecha de la primer presentación<br>aúnpendiente de ser informada|S|date|--|



### 2.4.6.3 Validaciones del Negocio 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0051-04.png)


### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**|**Validación**|**NO es**|
|---|---|---|---|
||**Error**||**superada**|
|nroPuntoExplotacion|6001|El punto de explotación deberá estar dado de alta|Rechaza|
|||en el sistema JAzApara la CUIT representada||



### 2.4.7 Consultar Resumen Diario - Otros (consultarResumenDiaOtros) 

Mediante este método se podrá consultar la información enviada sobre partidas de bingo y cajas consolidadas de bingo y mesas vivas para una fecha de presentación en particular. Si la fecha de presentación no es enviada en el requeriemiento, el método devolverá el último resumen de información registrada en las bases del organismo. 

### 2.4.7.1 Mensaje de Solicitud 

#### **Esquema** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0051-11.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0052-00.png)


Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0052-02.png)


|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de autenticación del|S|AuthRequestType|--|
||emisor del request||||
|nroPuntoExplotacion|Número identificador del Punto de|S|short|5|
||Explotaciónque se está informando||||
|fechaPresentacion|Fecha de lapresentación|N|date|--|



### 2.4.7.2 Mensaje de Respuesta 

#### **Esquema** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0052-06.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0053-00.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0053-01.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0054-00.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0054-01.png)


#### Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0054-03.png)


|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayDetallePartidasBin<br>go|Lista de detalles de partidas de<br>bingo|N|ArrayDetallePartidas<br>BingoType|--|
|arrayCajasConsolidada<br>M esasVivas|Lista de detalles de mesas vivas|N|ArrayCajasConsolida<br>daMesasVivasType|--|
|cajaConsolidadaBingos|Caja consolidada de bingo|N|CajaConsolidadaBing<br>oType|--|
|arrayErrores|Si la información enviada no<br>supera las validaciones de<br>negocio, en este array se detallan<br>los errores detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta errores de<br>formato (tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo de dato del<br>elemento, etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0054-05.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0055-00.png)


|**DetallePartidaBingoTy**|**pe**||||
|---|---|---|---|---|
|**Campo /Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|nroPartida|Número de partida|S|EnteroPositivoSimpleT<br>ype|9|
|fechaHoraInicio|Fecha-hora de inicio de lapartida|S|dateTime|--|
|valorCarton|Valor del cartón|S|ImporteNoNegativoSi<br>mpleType|--|
|nroSerie|Número de serie|N|EnteroPositivoSimpleT<br>ype|4|
|cantidadCartonesSer ie|Cantidad de cartones en la serie|S|EnteroNoNegativoSim<br>pleType|6|
|cantidadCartonesV e<br>ndidos|Cantidad de cartones vendidos|S|EnteroNoNegativoSim<br>pleType|6|
|nroPrimerCartonVen<br>dido|Número del primer cartón<br>vendido|S|EnteroNoNegativoSim<br>pleType|6|
|nroUltimoCartonVen<br>dido|Número del último cartón<br>vendido|S|EnteroNoNegativoSim<br>pleType|6|
|totalPremiosPagados|Total de premios pagados|S|ImporteNoNegativoSi<br>mpleType|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0055-02.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0056-00.png)


|**CajaConsolidadaMe**|**sasVivasType **||||
|---|---|---|---|---|
|**Campo /Grupo**|**Descripción**|**Oblig**<br>**.**|**Tipo**|**Longitud**<br>**(máx)**|
|tipoMesa|Código identificador del tipo de<br>mesa|S|short|4|
|cantidadMesas|Cantidad de mesas del tipo<br>indicado|S|short|4|
|efectivoApertura|Efectivo en el momento de<br>apertura|S|ImporteNoNegativoSimpleTy<br>pe|--|
|efectivoCierre|Efectivo en el momento de cierre|S|ImporteNoNegativoSimpleTy<br>pe|--|
|importeEqFichasAp e|Importe equivalente fichas|S|ImporteNoNegativoSimpleTy|--|
|rtura|apertura||pe||
|importeEqFichasCier re|Importe equivalente fichas cierre|S|ImporteNoNegativoSimpleTy<br>pe|--|
|totalRetiros|Total de retiros|S|ImporteNoNegativoSimpleTy<br>pe|--|
|totalReposiciones|Total de reposiciones|S|ImporteNoNegativoSimpleTy<br>pe|--|
|totalRetirosEqFichas|Total de retiros equivalente fichas|S|ImporteNoNegativoSimpleTy<br>pe|--|
|totalReposicionesEq<br>Fichas|Total de reposiciones equivalente<br>fichas|S|ImporteNoNegativoSimpleTy<br>pe|--|
|totalVentas|Total de ventas|S|ImporteNoNegativoSimpleTy<br>pe|--|
|totalPagos|Total de pagos|S|ImporteNoNegativoSimpleTy<br>pe|--|
|diferenciaCaja|Diferencia de caja (puede ser<br>positiva o negativa)|S|ImporteSimpleType|--|
|totalEqTicketsFondP<br>romOtorg|Total equivalente tickets fondos<br>promocionales otorgados|S|ImporteNoNegativoSimpleTy<br>pe|--|
|totalEqTicketsFondP<br>romRecup|Total equivalente tickets fondos<br>promocionales recuperados|S|ImporteNoNegativoSimpleTy<br>pe|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0056-02.png)


#### **CajaConsolidadaBingosType** 

|**Campo /Grupo**|**Descripción**|**Oblig**<br>**.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|efectivoApertura|Efectivo en el momento de<br>apertura|S|ImporteNoNegativoSimpleType|--|
|efectivoCierre|Efectivo en el momento de cierre|S|ImporteNoNegativoSimpleType|--|
|totalVentas|Total de ventas|S|ImporteNoNegativoSimpleType|--|
|totalPagos|Total depagos|S|ImporteNoNegativoSimpleType|--|
|diferenciaCaja|Diferencia de caja (puede ser<br>positiva o negativa)|S|ImporteSimpleType|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0057-00.png)


### 2.4.7.3 Validaciones del Negocio 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0057-02.png)


#### **Validaciones Excluyentes** 

|**Campo / Grupo **|**Código de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|fechaPresentacion|4001|La fecha de presentación no puede ser<br>superior a la fecha actual|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion|4002|El punto de explotación deberá estar dado de<br>alta en el sistema JAzA para la CUIT<br>representada|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,|4003|Deberá existir al menos una presentación para<br>el punto de explotación en la fecha buscada|Rechaza|
|fechaPresentacion||||



### 2.4.7.4 Ejemplos 

#### **Ejemplo 1: Se realiza una consulta para un determinado punto de explotación y el mismo no registra informes para la fecha indicada.** 

Request: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0057-08.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0058-00.png)


Response: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0058-02.png)


**Ejemplo 2: Se realiza una consulta para un determinado punto de explotación y el mismo tiene registrado que no se realizaron operaciones en la fecha indicada. Es decir, para dicha fecha se informó que no existían operaciones de bingo y de mesas vivas. Se obtiene como respuesta: vacío (sin operaciones)** 

Request: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0058-05.png)


Response: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0058-07.png)


**Ejemplo 3: Se realiza una consulta para un determinado punto de explotación y el mismo registra informe de operaciones para bingos y no registra informe de operaciones de mesas vivas.** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0059-00.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0059-01.png)


Request: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0060-00.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0060-01.png)


#### **Ejemplo 4: Se realiza una consulta para un determinado punto de explotación y el mismo registra** 

#### **informe de operaciones para bingos y para mesas vivas.** 

Request: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0060-05.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0061-00.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0061-01.png)


### 2.4.8 Informar Máquinas Electrónicas por Lote (informarLoteME) 

Mediante este método se podrá enivar un lote de máquinas electróncias para ser agregadas, modificadas o eliminadas de las bases del Organismo. El lote enviado quedará pendiente de procesamiento por parte del Organismo. Para conocer el estado de procesamiento del lote (pendiente de procesamiento, procesado correctamente, procesado con errores de validación) se deberá hacer una consulta empleando el método consultarLoteME de este web service. 

2.4.8.1 Mensaje de Solicitud 

#### **Esquema** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0061-06.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0062-00.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0062-01.png)


#### Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0062-03.png)


|**Campo /Grupo**|**Descripción**|**Oblig**<br>**.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de autenticación del<br>emisor del request|S|AuthRequestType|--|
|ptoExplotacion|Número identificador del Punto de<br>Explotación que se está<br>informando|S|short|5|
|arrayME|Listado de máquinas electrónicas|S|ArrayMEType|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0063-00.png)


### 2.4.8.2 Mensaje de Respuesta 

#### **Esquema** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0063-03.png)


Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0063-05.png)


|**Campo**|**Descripción**|**Oblig**<br>**.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|nroLote|Nro. de lotegenerado|S|long|10|
|resultado|Indica si la información provista<br>fue aceptada (quedando<br>pendiente de procesamiento), o<br>bienpresenta errores.|S|ResultadoSimpleTy pe|--|
|arrayErrores|Si la información enviada no<br>supera las validaciones de<br>negocio, en este array se detallan<br>los errores detectados|N|ArrayCodigosDescri<br>pcionesType|--|
|arrayErroresFormato|Si el request presenta errores de<br>formato (tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo de dato del<br>elemento, etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescri<br>pcionesStringType|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0064-00.png)


### 2.4.8.3 Validaciones del Negocio 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0064-02.png)


#### **Validaciones Excluyentes** 

|**Campo / Grupo **|**Código de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|oper|8000|El campo„oper‟ es inválido.|Rechaza|
|ptoExplotacion|9998|El punto de explotación no existe para la cuit<br>informada|Rechaza|
|Campos del XML de|8001|Para una operación de|Rechaza|
|request, de acuerdo||[alta/baja/modificación] el campo [nombre||
|al tipo de operación||del campo]nopuede ser nulo.||



### 2.4.8.4 Ejemplos 

**Ejemplo 1: Se realiza el alta de una máquina electrónica.** 

Request: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0064-08.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0064-09.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0065-00.png)


Response: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0065-02.png)


El alta quedó registrada satisfactoriamente, quedando pendiente de procesamiento. Se generó un lote con el nro. 922. 

**Ejemplo 2: Se modifica la máquina electrónica dado de alta en el ejemplo anterior, cambiando el campo codMarca = 2 y el campo codModelo = 3, y eliminando los campos descTipoMarca y descModelo.** 

Request: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0065-06.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0065-07.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0066-00.png)


Response: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0066-02.png)


La modificación quedó registrada satisfactoriamente, quedando pendiente de procesamiento. Se generó un lote con el nro. 923. 

**Ejemplo 3: Se da de baja la máquina electrónica del ejemplo anterior.** 

Request: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0066-06.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0066-07.png)


Response: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0066-09.png)


La baja quedó registrada satisfactoriamente, quedando pendiente de procesamiento. Se generó un lote con el nro. 925. 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0067-00.png)


### 2.4.9 Consultar Lotes de Máquinas Electrónicas (consultarLoteME) 

Mediante este método se podrá consultar lotes de máquinas electrónicas enviados al Organismo. La consulta emplea filtros de búsqueda. 

### 2.4.9.1 Mensaje de Solicitud 

Esquema 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0067-05.png)


Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0067-07.png)


|**Campo / Grupo**|**Descripción**|**Oblig**<br>**.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de autenticación del emisor<br>del request|S|AuthRequestType|--|
|ptoExplotacion|Número identificador del Punto de<br>Explotaciónque se está informando|S|PuntoExplotacionS<br>impleType|5|
|nroLoteDesde|Nro. de lote desde el cual se quiere<br>consultar|N|NumeroLoteSimpl eType|--|
|nroLoteHasta|Nro. de lote hasta el cual se quiere<br>consultar|N|NumeroLoteSimpl eType|--|
|fechaDesde|Fecha a partir de la cual se enviaron lotes<br>al Organismo.|N|date|--|
|fechaHasta|Fecha hasta la cual se enviaron lotes|N|date|--|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0068-00.png)


### 2.4.9.2 Mensaje de Respuesta 

#### **Esquema** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0068-03.png)


Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0068-05.png)


|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|resultado|Indica si la información provista fue<br>aceptada opresenta errores|S|ResultadoSimpleTy pe|--|
|arrayErrores|Si la información enviada no supera<br>las validaciones de negocio, en este<br>array se detallan los errores<br>detectados|N|ArrayCodigosDescri<br>pcionesType|--|
|arrayErroresFormato|Si el request presenta errores de<br>formato (tags inválidos, sin cerrar,<br>datos que no corresponden al tipo de<br>dato del elemento, etc), en este array<br>se detallan dichos errores|N|ArrayCodigosDescri<br>pcionesStringType|--|
|arrayLotesME|Arrayde lotes consultados.|N|ArrayLotesMEType||



**Nota** : el sistema devuelve, como máximo, 20 lotes para el filtro aplicado. 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0069-00.png)


### 2.4.9.3 Validaciones del Negocio 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0069-02.png)


#### **Validaciones Excluyentes** 

|**Campo / Grupo **|**Código de Error**|**Validación**|**NO es superada**|
|---|---|---|---|
|cuitRepresentada,<br>nroPuntoExplotacion|9002|El punto de explotación deberá estar dado de<br>alta en el sistema JAzA para la CUIT<br>representada|Rechaza|
|nroLoteDesde|9009|El valor del campo 'nroLoteDesde' no puede<br>ser superior al del campo 'nroLoteHasta'|Rechaza|
|fechaDesde|9010|El valor del campo 'fechaDesde' no puede ser<br>superior a la fecha actual|Rechaza|
|fechaHasta|9011|El valor del campo 'fechaHasta' no puede ser<br>superior a la fecha actual|Rechaza|
||9012|El valor del campo 'fechaHasta' no puede ser<br>inferior al del campo 'fechaDesde'|Rechaza|
|fechaDesde y<br>fechaHasta|9013|El rango de fechas no puede superar los 30<br>días|Rechaza|



### 2.4.9.4 Ejemplos 

**Ejemplo 1: Se consulta un rango de lotes que va desde el nro. de lote 491 al 493.** 

Request: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0069-08.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0070-00.png)


Response: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0070-02.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0070-03.png)


Como se puede observar: 

- El lote nro. 491 tuvo un error de validación en la línea 1. 

- El lote nro. 492 no tuvo error alguno y fue procesado satisfactoriamente. 

- El lote nro. 493 no tuvo error alguno y fue procesado satisfactoriamente. 

**Ejemplo 2: Se consultan lotes que se enviaron entre los días 10/09/2014 y 16/09/2014, y cuyo nro. de lote es mayor o igual a 921.** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0071-00.png)


Request: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0071-02.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0071-03.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0072-00.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0072-01.png)


Como se puede observar: 

- El lote nro. 921 tuvo un error de validación en la línea 1. 

- El lote nro. 922 no tuvo error alguno y fue procesado satisfactoriamente. 

- El lote nro. 925 no tuvo error alguno y fue procesado satisfactoriamente. 

### 2.4.10 Dummy 

Permite verificar el funcionamiento del presente WS. 

### 2.4.10.1Mensaje de Solicitud 

#### **Esquema** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0072-10.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0073-00.png)


### 2.4.10.2 Mensaje de Respuesta 

Retorna el resultado de la verificación de los elementos principales de infraestructura del servicio. 

#### **Esquema** 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0073-04.png)


Donde: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0073-06.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0073-07.png)


### 2.4.10.3 Ejemplo 

Request: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0073-10.png)


Response: 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0073-12.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0074-00.png)


## 3 Definición de tipos de datos 

## 3.1 Simple Types 

|**Type**|**Tipo de dato primitivo**|**Restricción**|
|---|---|---|
|EnteroNoNegativoSimpleType|int|Total máximo de dígitos: 9<br>Valor mínimopermitido: 0|
|EnteroPositivoSimpleType|int|Total máximo de dígitos: 9<br>Valor mínimopermitido: 1|
|ContadorSimpleType|long|Total máximo de dígitos: 12<br>Valor mínimo permitido: 0<br>Valor máximopermitido: 999999999999|
|CuitSimpleType|long|Valor entero con un total de dígitos igual<br>a: 11|
|IdMaquinaElectronicaSimpleType|string|Longitud: 1 a 50 caracteres|
|ImporteSimpleType|decimal|Total máximo de dígitos: 12 (10 enteros y<br>2 decimales).<br>Valor mínimo permitido: -9999999999.99<br>Valor máximopermitido: 9999999999.99|
|ImporteNoNegativoSimpleType|decimal|Total máximo de dígitos: 12 (10 enteros y<br>2 decimales).<br>Valor mínimo permitido: 0<br>Valor máximopermitido: 9999999999.99|
|ResultadoSimpleType|string|Conjunto de valores permitidos: { 'A', 'R'}<br>A: Aceptado<br>R: Rechazado|
|SiNoSimpleType|string|Conjunto de valores permitidos: { 'S, 'N'}<br>S: Sí<br>N: No|
|EstadoMESimpleType|string|Conjunto de valores permitidos: {OK, BA,<br>ND}<br>OK: Máquina en condiciones de<br>responder la solicitud.<br>BA: Máquina dada de baja.<br>ND: Máquina no disponible.|
|Codigo1SimpleType|int|Valor mínimo permitido: 1<br>Valor máximopermitido: 9|
|Codigo4SimpleType|int|Valor mínimo permitido: 1<br>Valor máximopermitido: 9999|
|Descripcion30SimpleType|string|Longitud: 1 a 30 caracteres|
|Descripcion50SimpleType|string|Longitud: 1 a 50 caracteres|
|Descripcion20SimpleType|string|Longitud: 1 a 20 caracteres|
|CodMarcaSimpleType|int|Valor mínimo permitido: 1<br>Valor máximopermitido: 999|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0075-00.png)


|CodTipoMaquinaSimpleType|int|Valor mínimo permitido: 1<br>Valor máximopermitido: 99|
|---|---|---|
|PorcentajeComisionSimpleType|decimal|Total máximo de dígitos: 5 (3 enteros y 2<br>decimales).<br>Valor mínimo permitido: 0.01<br>Valor máximopermitido: 999.99|
|CannonComisionSimpleType|decimal|Total máximo de dígitos: 5 (8 enteros y 2<br>decimales).<br>Valor mínimo permitido: 0.01<br>Valor máximopermitido: 99999999.99|
|ObservacionSimpleType|string|Longitud: 1 a 200 caracteres|
|CodBajaSimpleType|int|Valor mínimo permitido: 1<br>Valor máximopermitido: 99|
|CuitSimpleType|long|Valor mínimo: 9999999999<br>Valor máximo: 99999999999|
|NumeroLoteSimpleType|long|Valor mínimo: 0<br>Valor máximo: 999999999999|
|EstadoLoteSimpleType|string|Longitud: 2 caracteres|
|OrigenSimpleType|string|Longitud: 2 caracteres|
|ObservacionesLoteSimpleType|string|Longitud: 0 a 100 caracteres|
|DescripcionErrorMESimpleType|string|Longitud: 1 a 200 caracteres|
|PuntoExplotacionSimpleType|long|Valor mínimo: 1<br>Valor máximo: 999999999999|



## 3.2 Complex Types (genéricos) 

**AuthRequestType** contiene la información referente a la autenticación 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0075-04.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0075-05.png)


**ArrayCodigosDescripcionesType** es un Array de del tipo CodigoDescripcionType 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0075-07.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0075-08.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0076-00.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0076-01.png)


que es del 

**ArrayCodigosDescripcionesStringType** es un Array de tipo CodigoDescripcionStringType 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0076-04.png)


**GrupoContadoresMEType** es un Array de <me> que es del tipo METype 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0076-06.png)


**ArrayMEType** es un Array de <me> que es del tipo METype 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0077-00.png)



![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0077-01.png)


|**Campo **|**Descripción**|**Obligatorio**|**Tipo **|
|---|---|---|---|
|oper|Tipo de operación sobre la<br>máquina electrónica:<br>1- Alta de máquina<br>electrónica:<br>2- Baja de máquina<br>electrónica<br>3- Modificación de<br>máquina electrónica|S|Codigo1SimpleType|
|uid|Identificador de la máquina|S|Descripcion30SimpleType|
|codTipoMaquina|Tipo de máquina|S(si oper = 1,3)|CodTipoMaquinaSimpleType|
|codMarca|Código de marca|S(si oper = 1,3)|CodMarcaSimpleType|
|descTipoMarca|Descripción de la marca (si el<br>código de tipo de marca es otro)|S (si oper = 1, 3 y<br>codMarca = 999)|Descripcion50SimpleType|
|codModelo|Código del modelo|S(si oper = 1,3)|Codigo4SimpleType|
|descModelo|Descripción del modelo (si el<br>código de modelo es otro)|S (si oper = 1, 3 y<br>codModelo =<br>9999)|Descripcion50SimpleType|
|codJuego|Código deljuego|S(si oper = 1,3)|Codigo4SimpleType|
|descJuego|Descripción del juego (si el<br>código deljuego es otro)|S (si oper = 1, 3 y<br>codJuego = 9999)|Descripcion50SimpleType|
|nroSerie|Número de serie|S(si oper = 1,3)|Descripcion20SimpleType|
|software|Software instalado|S(si oper = 1,3)|Descripcion50SimpleType|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0078-00.png)


|multipuesto|Multipuesto|S(si oper = 1,3)|Descripcion50SimpleType|
|---|---|---|---|
|particOArrend|Participación o arrendamiento|S(si oper = 1,3)|SiNoSimpleType|
|cuitArrend|CUIT arrendador|S (si oper = 1, 3 y<br>particOArrend =<br>S)|CuitSimpleType|
|codTipoComision|Código del tipo de comisión|S (si oper = 1, 3 y<br>particOArrend =<br>S)|Codigo1SimpleType|
|porcComision|Porcentaje de comisión|S (si oper = 1, 3 y<br>particOArrend =<br>S)|PorcentajeComisionSimpleTy<br>p e|
|cannonComision|Cannon de la comisión|S (si oper = 1, 3 y<br>particOArrend =<br>S)|CannonComisionSimpleType|
|observComision|Observaciones de la comisión|S (si oper = 1, 3 y<br>particOArrend =<br>S)|ObservacionSimpleType|
|fecIniOp|Fecha de inicio de operación|S (si oper = 1, 3 y<br>particOArrend =<br>S)|date|
|codBaja|Código de baja|S(si op= 2)|CodBajaSimpleType|
|descBaja|Descripción de la baja (|S (si oper = 2 y<br>codBaja = 99)|Descripcion30SimpleType|
|fechaBaja|Fecha de la baja|S(si oper = 2)|date|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0078-02.png)


|**Campo **|**Descripción**|**Obligatorio**|**Tipo **|
|---|---|---|---|
|nroLote|Número de lote|S|NumeroLoteSimpleType|
|estado|Estado delproceso del lote|S|EstadoLoteSimpleType|
|fechaEnvio|Fecha en laque se envío el lote|S|date|
|origen|Canal por cual se envío el lote:<br>- OL: On line<br>- WS: Web Service|S|OrigenSimpleType|
|observaciones|Observaciones generadas como<br>resultado delprocesamiento del lote.|S|ObservacionesLoteSimpleType|
|arrayErrores|Errores de validación del lote|S|ArrayErroresMEType|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0079-00.png)


**ArrayErroresMEType** es un Array de <errorME> que es del tipo ErrorMEType y que representa los errores de invalidez generados como consecuencia del procesamiento de un lote en particular. 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0079-02.png)


ErroresLineaMEType es un Array de < errorLineaME > que es del tipo ErrorLineaMEType y que representa un error de validación de la línea de un lote en particular. 


![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0079-04.png)


## **Anexo** 

## 3.3 Histórico de Modificaciones 

|Versión|Fecha|Descripción|
|---|---|---|
|V1.0.0|30/11/2014|Versión inicial del documento|
|V1.0.1|31/11/2014|Agregados:<br>a) Se agregó un ejemplo de invocación (request) exitosa al<br>método informarResumenDiaME y su respectivo response<br>b) Se agregó un ejemplo de invocación (request) rechazada al<br>método informarResumenDiaME y su respectivo response<br>c) Se agregó el elemento opcional nroSerie al esquema del<br>método informarResumenDiaOtros<br>d) Se agregó un ejemplo de invocación (request) exitosa al<br>método informarResumenDiaOtros y su respectivo response<br>e) Se agregó un ejemplo de invocación (request) rechazada al<br>método informarResumenDiaOtros y su respectivo response<br>f)Se agregó la validación 2112para el elemento opcional|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0080-00.png)


|||nroSerie<br>Modificaciones:<br>a) Se corrigió el ejemplo del esquema de solicitud del método<br>informarResumenDiaME (campo juegosJugados)<br>b) Se corrigió la descripción de la validación 1011 (campo<br>juegosJugados)<br>c) Se modificó la validación 2111 del método<br>informarResumenDiaOtros para contemplar los casos donde se<br>informe un elemento nroSerie<br>d) Se corrigieron las descripciones de las validaciones 2302 a<br>2304|
|---|---|---|
|V1.0.2|04/11/2014|Agregados:<br>a) Se agregó el elemento opcional nroSerie al esquema de la<br>respuesta del método consultarResumenDiaOtros|
|V1.0.3|12/12/2014|Modificaciones:<br>a) Se eliminó validación 2112 para el elemento opcional<br>nroSerie, reemplazándose por una validación de formato<br>Agregados:<br>b) Se incorporó el método responderSolicitudME para la<br>respuesta de solicitudes puntuales de información a través de e-<br>ventanilla.<br>c) Se incorporaron las validaciones 7000, 7001, 7002 y 7003<br>asociadas al método responderSolicitudME.|
|V1.0.4|19/10/2015|Agregados:<br>a) Se agregó la validación 1105 para la validación de<br>fechaHoraSecuenciaInicio y fechaHoraSecuenciaFin.<br>b) Se Incorporó el método informarLoteME para el ABM de<br>máquinas elctrónicas. Validaciones: 8000, 8001 y 9998.<br>c) Se incorporó el método consultarLoteME para poder verificar<br>el procesamioento de los lotes de máquinas electrónicas.<br>Validaciones: 9002, 9009, 9011, 9012 y 9013.<br>d)Ejemplosydescripciones de casos de uso.|



## 3.4 Formato de Archivo de Solicitud de máquina electrónica 

La solicitud de una máquina electrónica puntal se llevará a cabo mediante la publicación en ventanilla electrónica de un archivo cuyo formato csv se describe a continuación: 

|**Posición**|**Campo **|**Descripción**|**Tipo **|**Longitud(máx)**|
|---|---|---|---|---|
|1|Nro. de<br>Solicitud|Número de solicitud único generado por<br>ARCA.|Numérico|12|
|2|Nro. De Punto<br>de explotación|Punto de explotación en donde se encuentra<br>la máquina electrónica de la cual se solicita<br>información|Numérico|5|
|3|Id. De Máquina<br>Electrónica|Máquina Electrónica sobre la que se solicita<br>información|Alfanumérico|50|




![](images/juegosdeazar__documentos__WebServiceJAZA.pdf-0081-00.png)


 El separador de campos debe ser ; (punto y coma) 

 No es necesario que se completen con ceros a la izquierda los campos numéricos Ejemplo de archivo csv solicitando información de una máquina electrónica: 1233;102;FXW4568WSH 

## 3.5 Aclaraciones y Definiciones 

(1) No se especifica la longitud del atributo token y del atributo sign porque es variable y depende de la respuesta del WSAA 

(2) Formato para el tipo de dato date es: AAAA-MM-DD, sin uso horario 

(3) Formato para el tipo de dato dateTime es: AAAA-MM-DDThh:mm:ss[Z|(+|-)hh:mm] Aclaración: entre corchetes “[]” indica que es opcional. 

(4) El separador de decimales es el punto “.” 

(5) Cuando un elemento es opcional y no se desea enviar ningún valor para este, no deberá enviarse el tag. Por ejemplo si no corresponde enviar un valor para fechaPresentacion en un request en el cual dicho elemento sea opcional, no hay que enviar el tag, es decir no debe enviarse: 

<fechaPresentacion></fechaPresentacion> 

(6) Para las columnas con título Oblig. u Obligatorio, el valor de la celda N significa que el atributo no es obligatorio a nivel estructura y S que el atributo es obligatorio 

(7) Los campos y métodos deprecados son aquellos que temporariamente siguen siendo funcionales, pero serán eliminados en próximas actualizaciones. 

## 3.6 Abreviaturas 

(1) JAzA: Juegos de Azar y Apuestas. 

- (2) WS: Web Services. 

- (3) WSDL: Web Services Description Language. 

- (4) WSAA: WebService de Autenticación y Autorización. 

