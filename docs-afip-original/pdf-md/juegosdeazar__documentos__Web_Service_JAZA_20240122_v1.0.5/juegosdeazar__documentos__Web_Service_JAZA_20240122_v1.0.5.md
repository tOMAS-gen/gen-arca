---
source_pdf: juegosdeazar__documentos__Web_Service_JAZA_20240122_v1.0.5.pdf
pages: 82
---

> **Fuente original:** [juegosdeazar__documentos__Web_Service_JAZA_20240122_v1.0.5.pdf](../../assets/pdf/juegosdeazar__documentos__Web_Service_JAZA_20240122_v1.0.5.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.

# **Juegos de Azar y Apuestas** 

**WEB SERVICE JAZAService** 

**Versión 1.0.5** 

**Manual para el Desarrollador** 

### **Contenido** 

|1<br>Introducción..................................................................................................................................... 4|
|---|
|1.1<br>Objetivo.................................................................................................................................... 4|
|1.2<br>Alcance..................................................................................................................................... 4|
|1.3<br>Tratamiento de errores Excepcionales en el WS............................................................. 5|
|1.4<br>Tratamiento de errores en el WS por validaciones de formato................................... 6|
|1.5<br>Tratamiento de errores en el WS por validaciones del negocio................................... 7|
|1.6<br>Operatoria................................................................................................................................ 8<br><br>|
|1.6.1<br>Informar Resumen diario por Punto de Explotación.............................................. 8<br><br>|
|1.7<br>Casos de Uso........................................................................................................................... 8<br><br>|
|1.7.1<br>Informar Resumen diario de Máquinas Electrónicas para un Punto de<br>|
|Explotación....................................................................................................................................... 8|
|1.7.2<br>Informar Resumen diario – Otros (Partidas de Bingo, Cajas Consolidadas<br>|
|Bingo y Mesas Vivas) para un Punto de Explotación............................................................ 11<br><br>|
|1.7.3<br>Informar Máquinas Electrónicas por Lote............................................................... 11|
|1.8<br>Manejo transaccional........................................................................................................... 12|
|2<br>Web Services de Negocio............................................................................................................ 13|
|2.1<br>Dirección URL........................................................................................................................ 13|
|2.2<br>Validaciones sobre la Entidad informante....................................................................... 13<br>|
|2.3<br>Autenticación......................................................................................................................... 13|
|2.4<br>Operaciones........................................................................................................................... 15|
|2.4.1<br>Informar Resumen Diario – Máquinas Electrónicas (informarResumenDiaME)|
|15|
|2.4.1.1<br>Mensaje de Solicitud............................................................................................... 15|
|2.4.1.2<br>Mensaje de Respuesta............................................................................................ 17|
|2.4.1.3<br>Validaciones del Negocio....................................................................................... 18<br><br>|
|2.4.1.4<br>Ejemplos.................................................................................................................... 20|
|2.4.2<br>Responder Solicitud – Máquinas Electrónicas (responderSolicitudME)............ 22|
|2.4.2.1<br>Mensaje de Solicitud............................................................................................... 22|
|2.4.2.2<br>Mensaje de Respuesta............................................................................................ 24|
|2.4.2.3<br>Validaciones del Negocio....................................................................................... 25|
|2.4.2.4<br>Ejemplos.................................................................................................................... 25|
|2.4.3<br>Informar Resumen Diario – Otros (informarResumenDiaOtros)....................... 28|
|2.4.3.1<br>Mensaje de Solicitud............................................................................................... 29|
|2.4.3.2<br>Mensaje de Respuesta............................................................................................ 32|
|2.4.3.3<br>Validaciones del Negocio....................................................................................... 33|
|2.4.3.4<br>Ejemplos.................................................................................................................... 36<br>|
|2.4.4<br>Consultar Máquina Electrónica Informada (consultarMEInformada)................ 41|
|2.4.4.1<br>Mensaje de Solicitud............................................................................................... 41|
|2.4.4.2<br>Mensaje de Respuesta............................................................................................ 42|
|2.4.4.3<br>Validaciones del Negocio....................................................................................... 44|
|2.4.5<br>Consultar Ids de Máquinas Electrónicas Informadas|
|(consultarIdsMEInformadas)...................................................................................................... 44|
|2.4.5.1<br>Mensaje de Solicitud............................................................................................... 44|
|2.4.5.2<br>Mensaje de Respuesta............................................................................................ 45|
|<br>2.4.5.3<br>Validaciones del Negocio....................................................................................... 46|
|2.4.6<br>Consultar Ids de Máquinas Electrónicas Pendientes|
|<br>(consultarIdsMEPendientes)....................................................................................................... 47|
|2.4.6.1<br>Mensaje de Solicitud............................................................................................... 47|
|2.4.6.2<br>Mensaje de Respuesta............................................................................................ 48|
|2.4.6.3<br>Validaciones del Negocio....................................................................................... 49|
|2.4.7<br>Consultar Resumen Diario - Otros (consultarResumenDiaOtros)..................... 49|
|2.4.7.1<br>Mensaje de Solicitud............................................................................................... 50|



2 

|2.4.7.2|Mensaje de Respuesta............................................................................................ 50|
|---|---|
|2.4.7.3|Validaciones del Negocio....................................................................................... 54|
|2.4.7.4<br>|Ejemplos.................................................................................................................... 54<br>|
|2.4.8<br>I|nformar Máquinas Electrónicas por Lote (informarLoteME)............................. 58|
|2.4.8.1|Mensaje de Solicitud............................................................................................... 58|
|2.4.8.2|Mensaje de Respuesta............................................................................................ 60|
|2.4.8.3|Validaciones del Negocio....................................................................................... 61|
|2.4.8.4|Ejemplos.................................................................................................................... 61|
|2.4.9<br>|Consultar Lotes de Máquinas Electrónicas (consultarLoteME)........................... 64|
|2.4.9.1|Mensaje de Solicitud............................................................................................... 64|
|2.4.9.2|Mensaje de Respuesta............................................................................................ 65|
|2.4.9.3|Validaciones del Negocio....................................................................................... 66|
|2.4.9.4|Ejemplos.................................................................................................................... 67|
|2.4.10<br>|Dummy.......................................................................................................................... 69|
|2.4.10.1|Mensaje de Solicitud............................................................................................... 69|
|2.4.10.2|Mensaje de Respuesta............................................................................................ 70|
|2.4.10.3|Ejemplo...................................................................................................................... 70|
|3<br>Definición|de tipos de datos....................................................................................................... 72|
|3.1<br>Simp|le Types......................................................................................................................... 72|
|3.2<br>Comp|lex Types (genéricos)................................................................................................ 74|
|Anexo...............|........................................................................................................................................ 79|
|3.3<br>Histó|rico de Modificaciones................................................................................................ 79|
|3.4<br>Form|ato de Archivo de Solicitud de máquina electrónica........................................... 81|
|3.5<br>Aclar|aciones y Definiciones................................................................................................ 81|
|3.6<br>Abrev|iaturas.......................................................................................................................... 81|



3 

## **1 Introducción** 

### **_1.1 Objetivo_** 

Brindar la información necesaria para desarrollar un cliente del Web Service de informe de operaciones en puntos de explotación. 

### **_1.2 Alcance_** 

Comprende desde la definición del WSDL hasta las validaciones de negocio que realizará el servicio. 

El presente WS permite llevar a cabo las siguientes operaciones: 

- Informar el resumen del día por punto de explotación – Máquinas Electrónicas 

- Informar el resumen del día por punto de explotación – Otros 

- Informar el estado de contadores de una Máquina Electrónica - Solicitud Puntual 

- Consultar Ids. de Máquinas Electrónicas Informadas y Pendientes 

- Consultar el detalle de la información enviada - Máquinas Electrónicas 

- Consultar el detalle de la información enviada – Otros (Partidas de Bingo y Cajas Consolidadas) 

- Informar las altas, bajas y modificaciones de máquinas electrónicas por Lote 

- Consultar el resultado de los lotes de máquinas electrónicas enviados (según origen Web o WS) 

- Dummy (verificación del estado del webservice) 

Este documento debe complementarse con los documentos correspondientes al Servicio de Autenticación y Autorización (WSAA), al SERVICIO DE AUTENTICACION DE CONTRIBUYENTES DE AFIP y Resoluciones Generales que norman los proyectos pertinentes. 

4 

### **_1.3 Tratamiento de errores Excepcionales en el WS_** 

Los errores excepcionales serán del tipo descriptivo y tendrán el siguiente tratamiento: 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:Fault xmlns:ns2="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ns3="http://www.w3.org/2003/05/soap-envelope"> <faultcode>ns3: Receiver</faultcode> <faultstring>[wscommon_007] La firma no corresponde al token enviado.</faultstring> </ns2:Fault> </S:Body> </S:Envelope> 

_(ejemplo)_ 

donde: 

**<mark><faultstring></mark>** <mark>es del tipo string</mark> 

Describe al error que se generó al procesar la solicitud. 

Los errores excepcionales incluyen también errores graves de estructura XML (ej: tags sin cerrar). 

5 

### **_1.4 Tratamiento de errores en el WS por validaciones de formato._** 

El tratamiento de errores originados por validaciones de formato (definido en los diferentes tipos de datos), para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> ….. <arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> ….. </soapenv:Envelope> 

Donde: 

**<mark><arrayErroresFormato></mark>** <mark>es del tipo ArrayCodigosDescripcionesStringType que es un array de</mark> **<mark><codigoDescripcionString></mark>** 

**<codigoDescripcionString>** 

|**Campo**|**Descripción**|
|---|---|
|Código|Código de error|
|descripción|Descripción del error|



Cabe aclarar que, de no superar alguna de las validaciones de formato, el WS devolverá el arrayErroresFormato y no continuará con las validaciones de negocio, por lo cual no existirá el elemento arrayErrores.  Son excluyentes. 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> … <arrayErroresFormato> <codigoDescripcionString> <codigo> **cvc-datatype-valid.1.2.1** </codigo> <descripcion> **'?' no es un valor válido para un tipo de dato entero.** </descripcion> 

6 

</codigoDescripcionString> <codigoDescripcionString> <codigo> **cvc-type.3.1.3** </codigo> <descripcion> **El valor '?' en el elemento 'cuitComprador' no es válido.** </descripcion> </codigoDescripcionString> ... <arrayErroresFormato> … </soapenv:Envelope> _(Ejemplo)_ 

### **_1.5 Tratamiento de errores en el WS por validaciones del negocio._** 

El tratamiento de errores originados por validaciones del negocio, para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> ….. <arrayErrores> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </arrayErrores> ….. </soapenv:Envelope> 

Donde: 

**<mark><arrayErrores></mark>** <mark>es del tipo ArrayCodigosDescripcionesType que es un array de</mark> **<mark><codigoDescripcion></mark>** 

##### **<codigoDescripcion>** 

|**Campo**|**Descripción**|
|---|---|
|codigo|Código de error|
|descripcion|Descripción del error|



7 

### **_1.6 Operatoria._** 

#### **1.6.1 Informar Resumen diario por Punto de Explotación** 

Se podrán obtener los siguientes resultados: 

**A** : Aceptado sin inconsistencias. En este caso el response NO va a contener el  arrayErrores ni el arrayErroresFormato. 

**R** : Rechazado. El requerimiento presenta errores que impiden la aceptación. Esto puede suceder ante errores de formato o errores de validaciones de negocio excluyentes (ejemplo máquina no registrada en JAzA). 

Los errores de formato serán indicados mediante el array _arrayErroresFormato_ , mientras que los errores por validaciones del negocio serán detallados mediante el array _arrayErrores_ . 

### **_1.7 Casos de Uso_** 

#### **1.7.1 Informar Resumen diario de Máquinas Electrónicas para un Punto de Explotación** 

El resumen diario de información de máquinas electrónicas se realiza máquina por máquina, debiendo enviarse un resumen por día de la operatoria de cada máquina. 

Antes de poder informar el resumen diario de máquinas electrónicas para un punto de 

explotación dado, se debe: 

- Registrar el Punto de Explotación en la aplicación web JAzA 

- Registrar las máquinas electrónicas de dicho punto de explotación en la aplicación web JAzA. 

Una vez realizados los pasos previos descriptos, desde WSJAZA se podrá proceder a: 

- Invocar el método consultarIdsMEPendientes, indicando como parámetro el número identificador del punto de explotación, para obtener el listado de máquinas cuyos movimientos deben informarse. Este paso es opcional. 

- Por cada máquina, invocar el método informarResumenDiaME. 

##### **Informe aceptado sin inconsistencias** **_:_** 

Se invoca el método para informar el resumen diario. El resultado del requerimiento es A. 

##### **Informe con al menos una inconsistencia de nivel rechazo:** 

Se invoca el método para informar el resumen diario. El resultado del requerimiento es R. 

##### **Presentaciones diarias** 

El envío de información, el cual se realiza por máquina y por día, debe efectuarse siempre de forma secuencial, desde la fecha de inico de operación hasta la fecha actual o hasta la fecha en que dejó de operar (inclusive), según corresponda. 

8 

El sistema no aceptará saltos en las presentaciones dentro de la vigencia de una máquina; así como tampoco aceptará saltos en los contadores entre un día y otro, los mismos deben incrementarse, como consecuencia de la operatoria normal de la máquina; o en su defecto, mantener los mismos valores. 

Sólo se aceptarán diferencias entre los contadores finales y los iniciales del día siguiente, ante la presencia de una secuencia (reseteo o rollover). 

Ejemplo de datos para una máquina con fecha de inicio de operación el 01/01/2015 y fecha <u>de fin de operación 03/01/2015 (vigencia: 01/01/2015 - 03/01/2015):</u> 

|fecha|nro||Denom|Co|ntadore|s Iniciales||Co|ntador|es Finales||
|---|---|---|---|---|---|---|---|---|---|---|---|
|Presentacion|Present|secuen|Contabilidad|juegosJug|coinIn|coinOut|jackpot|juegosJug|coinIn|coinOut|jackpot|
|2015-01-01|1|1|10|0|0|0|0|200|200|200|200|
|2015-01-02|1|1|10|200|200|200|200|300|300|300|300|
|2015-01-03|1|1|10|300|300|300|300|400|400|400|400|



Ejemplo de datos para una máquina que posee dos intervalos de vigencia [01/01/2015 - <u>04/01/2015] y [01/02/2015 – 03/02/2015]:</u> 

|fecha|nro||Denom|Co|ntadore|s Iniciales||C|ontador|es Finales||
|---|---|---|---|---|---|---|---|---|---|---|---|
|Presentacion|Present|secuen|Contabilidad|juegosJug|coinIn|coinOut|jackpot|juegosJug|coinIn|coinOut|jackpot|
|2015-01-01|1|1|10|0|0|0|0|200|200|200|200|
|2015-01-02|1|1|10|200|200|200|200|300|300|300|300|
|2015-01-03|1|1|10|300|300|300|300|400|400|400|400|
|2015-01-04|1|1|10|400|400|400|400|500|500|500|500|
|**2015-02-01**|**1**|**1**|**15**|**0**|**0**|**0**|**0**|**300**|**300**|**300**|**300**|
|**2015-02-02**|**1**|**1**|**15**|**300**|**300**|**300**|**300**|**450**|**450**|**450**|**450**|
|**2015-02-03**|**1**|**1**|**15**|**450**|**450**|**450**|**450**|**600**|**600**|**600**|**600**|



##### **Secuencia** 

Si una máquina tuvo eventos de reseteo o rollover, se deberá realizar una invocación adicional por cada evento, incrementando en cada caso el número de secuencia. Este incremento se realiza por cada reseteo dentro de un mismo día. Comenzado el envío de información para una nueva fecha, se deberá reiniciar la secuencia con el número 1. Es importante respetar el orden en fecha y hora de cada sencuencia al momento de invocar el método. 

En caso de rechazo por parte del sistema WSJAZA para una presentación y secuencia de una máquina, se deberá corregir la causa de dicho rechazo y volver a informar la máquina, con el mismo número de presentación y secuencia. 

##### <u>Ejemplo de datos de secuencia para una máquina:</u> 

|fecha<br>Presentacion|nro<br>Presentacion|secuencia|fechaHora<br>SecuenciaInicio|fechaHora<br>SecuenciaFin|
|---|---|---|---|---|
|2015-01-01|1|1|2015-01-01T06:00:00|2015-01-02T06:00:00|
|**2015-01-02**|**1**|**1**|**2015-01-02T06:00:00**|**2015-01-02T12:00:00**|
|**2015-01-02**|**1**|**2**|**2015-01-02T12:00:00**|**2015-01-02T17:00:00**|
|**2015-01-02**|**1**|**3**|**2015-01-02T17:00:00**|**2015-01-03T06:00:00**|
|2015-01-03|1|1|2015-01-03T06:00:00|2015-01-04T06:00:00|



9 

##### <u>Ejemplo de contadores en una secuencia para una máquina:</u> 

|fh|||C|ontador|es Iniciales|||Contador|es Finales||
|---|---|---|---|---|---|---|---|---|---|---|
|eca<br>Presentacion|nro<br>Presentacion|secuencia|juegos<br>Jugados|coinIn|coinOut|jackpot|juegos<br>Jugados|coinIn|coinOut|jackpot|
|2015-01-01|1|1|100|100|100|100|200|200|200|200|
|**2015-01-02**|**1**|**1**|**200**|**200**|**200**|**200**|**300**|**300**|**300**|**300**|
|**2015-01-02**|**1**|**2**|**0**|**0**|**0**|**0**|**100**|**100**|**100**|**100**|
|**2015-01-02**|**1**|**3**|**0**|**0**|**0**|**0**|**200**|**200**|**200**|**200**|
|2015-01-03|1|1|200|200|200|200|400|400|400|400|



##### **Rectificativa** 

Si la información de una máquina es aceptada por el sistema WSJAZA pero el emisor luego descubre que la información enviada es incorrecta, deberá volver a enviar la misma con los datos correctos, incrementando en 1 el número de la última presentación enviada para dicha máquina. 

Se deberán enviar (con Nro.Presentación incrementado en 1) tantas secuencias como se desee que la información diaria de esa máquina quede registrada, independientemente de cuantas secuencias tenía la presentación original incorrecta. Sólo se toma como válida la última presentación (y sus secuencias) de una máquina para cada fecha de presentación, tomando dicha presentación como Rectificativa de la anterior. 

Las rectificativas pueden realizarse dentro de los 30 días desde la fecha de presentación. La rectificación de una presentación invalida las presentaciones existentes con fecha posterior a la misma, las cuales deberán enviarse nuevamente como presentaciones número 1. El sistema realizará todas las validaciones correspondientes a la secuencia de fechas y de contadores enviados en estas nuevas presentaciones. 

Ejemplo de rectificativa para una máquina: 

Se realizarón los envíos desde el 01/01/2015 hasta el 04/01/2015 con nro de presentación 1. Se quiere rectificar la presentación correspondiente al dia 03/01/2015, con lo cual se realiza el envío para dicha fecha con nro. de presentación 2, quedando las presentaciones subsiguientes inválidas (para este ejemplo presetnacion nro. 1 del 04/01/2015). Luego se realiza el envío de la presenta nro 1 para dicha presentación inválida, quedano esta correctamente registrada. 

|fecha<br>Presentacion|nro<br>Presentacion|<sup>secuencia</sup>|fechaHora<br>SecuenciaInicio|fechaHora<br>SecuenciaFin|Estado|
|---|---|---|---|---|---|
|2015-01-01|1|1|2015-01-01T06:00:00|2015-01-02T06:00:00|Válida|
|2015-01-02|1|1|2015-01-02T06:00:00|2015-01-03T06:00:00|Válida|
|2015-01-03|1|1|2015-01-03T06:00:00|2015-01-04T06:00:00|Rectificada|
|2015-01-04|1|1|2015-01-04T06:00:00|2015-01-05T06:00:00|Inválida|
|2015-01-03|2|1|2015-01-03T06:00:00|2015-01-04T06:00:00|Válida|
|2015-01-04|1|1|2015-01-04T06:00:00|2015-01-05T06:00:00|Válida|



10 

#### **1.7.2 Informar Resumen diario – Otros (Partidas de Bingo, Cajas Consolidadas Bingo y Mesas Vivas) para un Punto de Explotación** 

El resumen diario de información de partidas de bingo y cajas consolidadas de bingo y mesas vivas se realiza de forma conjunta, en una sola invocación, debiendo enviarse un resumen por día. 

Antes de poder informar el resumen diario para un punto de explotación dado, se debe: 

- Registrar el Punto de Explotación en la aplicación web JAzA 

- Registrar, en caso de corresponder, la cantidad de sillas (sala de bingo) y la cantidad y tipos de mesas vivas asociadas a dicho punto de explotación en la aplicación web JAzA 

Una vez realizados los pasos previos descriptos, desde WSJAZA se podrá proceder a: 

- Invocar el método informarResumenDiaOtros, indicando como parámetros mínimos obligatorios el número de punto de explotación y la fecha a la cual corresponde la presentación. En caso de corresponder, se deberá incluir también el detalle de partidas de bingos, la caja consolidada de bingos y las cajas consolidadas de mesas vivas (una por cada tipo de mesa). 

   - En caso de rechazo por parte del sistema WSJAZA para una presentación, se deberá corregir la causa de dicho rechazo y volver a informar el resumen completo, con el mismo número de presentación. 

   - Si la información es aceptada por el sistema WSJAZA pero el emisor luego descubre que la información enviada es incorrecta, deberá volver a enviar la misma con los datos correctos, incrementando el número de presentación en 1. Se deberá enviar toda la información, no solo la parte que fue corregida. 

- Invocar el método consultarResumenDiaOtros, indicando como parámetro el número identificador del punto de explotación y la fecha de la presentación informada, para verificar la información registrada. Este paso es opcional. 

##### **Informe aceptado sin inconsistencias** **_:_** 

Se invoca el método para informar el resumen diario. El resultado del requerimiento es A. 

##### **Informe con al menos una inconsistencia de nivel rechazo:** 

Se invoca el método para informar el resumen diario. El resultado del requerimiento es R. 

#### **1.7.3 Informar Máquinas Electrónicas por Lote** 

El informe de máquinas electrónicas por lote permite el alta, la baja y la modificación de una o más máquinas mediante la invocación del método InformarLoteME. 

A cada invocación del método se le asignará un número de lote, el cual luego podrá ser utilizado para consultar el resultado del proceso del lote, utilizando el método ConsultarLoteME. 

Este proceso realizará un conjunto de validación según cuál sea el tipo de operación que se desea realizar con cada máquina incluida en el lote enviado. 

11 

##### **Alta** : 

- No debe existir una máquina <u>activa</u> para la CUIT y punto de explotación con la misma identificación electrónica. 

- No debe existir una máquina con igual código de marca, código de modelo y número de serie, excepto cuando la máquina existente con estas características sea de tipo multipuesto. 

Una máquina puede tener uno o más periodos de vigencia. Cuando la máquina se da alta por primera vez, sólo se realizan las validaciones mencionadas previamente, pero cuando se desea dar de alta una máquina con uno o más periodos de vigencia anteriores, se realiza una tercera validación: 

- La fecha de inicio de operación de este nuevo periodo de vigencia debe ser mayor a la fecha de fin de operación del último periodo de vigencia informado. 

##### **Baja** : 

- Debe existir una máquina activa para la CUIT y punto de explotación con la misma identificación electrónica. 

- La fecha de fin de operación debe ser igual o mayor a la fecha de inicio de operación. 

- La máquina debe contar con todas las presentaciones desde la fecha de inicio de operación hasta inclusive la fecha de fin de operación de dicha máquina. Si se desea dar de baja una máquina que se dio de alta por error, se deberá enviar como fecha de fin de operación la misma fecha que se le asigno como inicio de operación. Ante estos casos no se validará la existencia de la presentación. 

- La máquina no debe contar con presentaciones posteriores a la fecha de fin de operación enviada. 

##### **Modificación** : 

- Debe existir una máquina activa para la CUIT y punto de explotación con la misma identificación electrónica. 

- Si se desea modificar el código de marca, el código de modelo, número de serie y/o la fecha de inicio de operación, la máquina no debe contar con presentaciones para el periodo de vigencia activo. 

- Si la máquina posee uno o más periodos de vigencia previos y se desea modificar la fecha de inicio de operación (periodo de vigencia activo), la misma debe ser mayor a la fecha de fin de operación del periodo de vigencia inmdiato anterior. 

### **_1.8 Manejo transaccional_** 

Si no se obtiene respuesta luego de la invocación de un método, puede haber ocurrido un error de comunicación (corte de conexión, timeout, etc.) De ser así puede ocurrir que el request no llegue a los servidores de AFIP o que llegue y se emita una respuesta pero la misma no llegue al cliente. 

Si se invoca el método para informar el resumen diario y no se obtiene respuesta, deberá utilizarse el método de consulta individual de máquina electrónicas para verificar si la información ya fue registrada en los servidores AFIP. De no ser así, se deberá reenviar la información. Cabe aclarar que si se reenvía la información sin verificar previamente la no recepción del envío previo, el sistema rechazará el envío en caso de ser un duplicado (misma fecha de presentación, numero de presentación y secuencia para una máquina dada). 

12 

## **2 Web Services de Negocio** 

### **_2.1 Dirección URL_** 

Este servicio se llama en Testing desde: <u>https://fwshomo.afip.gov.ar/wsjaza/JAZAService</u> 

_Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web._ 

Para visualizar el WSDL en Testing: <u>https://fwshomo.afip.gov.ar/wsjaza/JAZAService?wsdl</u> 

Este servicio se llama en Producción desde: <u>https://serviciosjava.afip.gob.ar/wsjaza/JAZAService</u> 

_Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web._ 

Para visualizar el WSDL en Producción: <u>https://serviciosjava.afip.gob.ar/wsjaza/JAZAService?wsdl</u> 

### **_2.2 Validaciones sobre la Entidad informante_** 

|**Campo**|**Validación**|**NO es superada**|
|---|---|---|
|cuitRepresentada|Debe encontrarse activa en el<br>Sistema Registral|Rechaza|
|cuitRepresentada|Debe encontrarse dentro del<br>padrón de JAzA|Rechaza|
||La CUIT emisora deberá figurar en||
|token|la lista de CUITs proveedoras<br>homologadas|Rechaza|



### **_2.3 Autenticación_** 

Para utilizar cualquiera de los métodos disponibles en el presente WS se deberá remitir la información obtenida del WSAA resultante del proceso de autenticación, mediante el siguiente esquema: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> . 

13 

. <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **CuitSimpleType** </cuitRepresentada> </authRequest> . . </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><authRequest</mark>** <mark>> es del tipo</mark> **<mark>AuthRequestType.</mark>** <mark>Contiene la información referente a la autenticación</mark> 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el<br>WSAA|S|String|--|
|sign|Signature devuelta por<br>el WSAA|S|String|--|
|cuitRepresentada|CUIT de la Entidad|S|CuitSimpleType|11|



Se validará en todos los casos que la CUIT informante se encuentre entre sus representados. El Token y el Sign remitidos deberán ser válidos y no estar vencidos. 

De no superarse algunas de las situaciones descriptas anteriormente retornará un error del <u>tipo excepcional.</u> 

14 

### **_2.4 Operaciones_** 

#### **2.4.1 Informar Resumen Diario – Máquinas Electrónicas (informarResumenDiaME)** 

Mediante este método se podrá informar el resumen diario de la operatoria de máquinas electrónicas para cada punto de explotación, indicando para cada máquina el estado inicial y final de sus contadores, reseteos, etc. 

#### **2.4.1.1 Mensaje de Solicitud** 

##### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.jaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:informarResumenDiaMERequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **CuitSimpleType** </cuitRepresentada> </authRequest> <nroPuntoExplotacion> **short** </nroPuntoExplotacion> <fechaPresentacion> **date** </fechaPresentacion> <nroPresentacion> **short** </nroPresentacion> <detalleMaquinaElectronica> <idMaquina> **IdMaquinaElectronicaSimpleType** </idMaquina> <secuencia> **short** </secuencia> <fechaHoraSecuenciaInicio> **dateTime** </fechaHoraSecuenciaInicio> <fechaHoraSecuenciaFin> **dateTime** </fechaHoraSecuenciaFin> <denomContabilidad> **ImporteNoNegativoSimpleType** </denomContabilidad> <contadoresInicial> <juegosJugados> **ContadorSimpleType** </juegosJugados> <coinIn> **ContadorSimpleType** </coinIn> <coinOut> **ContadorSimpleType** </coinOut> <jackpot> **ContadorSimpleType** </jackpot> </contadoresInicial> <contadoresFinal> <juegosJugados> **ContadorSimpleType** </juegosJugados> <coinIn> **ContadorSimpleType** </coinIn> <coinOut> **ContadorSimpleType** </coinOut> <jackpot> **ContadorSimpleType** </jackpot> 

15 

</contadoresFinal> </detalleMaquinaElectronica> </jaz:informarResumenDiaMERequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><informarResumenDiaMERequest></mark>** <mark>es del tipo</mark> **<mark>InformarResumenDiaMERequestType.</mark>** <mark>Contiene el resumen diario para un punto de explotación dado.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|
|nroPuntoExplotacion|Número identificador del<br>Punto de Explotación que<br>se está informando|S|short|5|
|fechaPresentacion|Fecha de lapresentación|S|date|--|
|nroPresentacion|Número de la<br>presentación|S|short|4|
|detalleMaquinaElectronica|Detalle de la máquina<br>electrónica que se está<br>informando|S|DetalleMaquinaElectr<br>onicaType|--|



**<mark><detalleMaquinaElectronica></mark>** <mark>es del tipo</mark> **<mark>DetalleMaquinaElectronicaType</mark>** 

###### **<u>DetalleMaquinaElectronicaType</u>** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|idMaquina|Identificador de la máquina<br>electrónica|S|IdMaquinaElectronicaSimple<br>Type|--|
|secuencia|Número de secuencia. Para<br>un día y una máquina<br>dada, deberá comenzar en<br>1|S|short|4|
|fechaHoraSecuencia<br>Inicio|Fecha y hora de inicio de la<br>secuencia informada|S|dateTime|--|
|fechaHoraSecuencia<br>Fin|Fecha y hora de fin de la<br>secuencia informada|S|dateTime|--|
|denomContabilidad|Denominación de<br>Contabilidad|S|ImporteNoNegativoSimpleTy<br>pe|--|
|contadoresInicial|Grupo con los valores<br>iniciales de los contadores|S|GrupoContadoresMEType|--|
|contadoresFinal|Grupo con los valores<br>finales de los contadores|S|GrupoContadoresMEType|--|



16 

#### **2.4.1.2 Mensaje de Respuesta** 

##### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.jaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:informarResumenDiaMEResponse> <informarResumenDiaMEReturn> <resultado> **ResultadoSimpleType** </resultado> <arrayErrores> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </informarResumenDiaMEReturn> </jaz:informarResumenDiaMEResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

##### **<mark><informarResumenDiaMEReturn> es del tipo InformarResumenDiaMEReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|resultado|Indica si la información<br>provista fue aceptada o<br>presenta errores|S|ResultadoSimpleType|1|
|arrayErrores|Si la información enviada<br>no supera las<br>validaciones de negocio,<br>en este array se detallan<br>los errores detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



17 

#### **2.4.1.3 Validaciones del Negocio** 

##### **<mark><informarResumenDiaMERequest>…</informarResumenDiaMERequest></mark>** 

##### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|cuitRepresentada,<br>nroPuntoExplotacion|1000|El punto de explotación deberá<br>estar dado de alta en el sistema<br>JAzA para la CUIT representada<br>|Rechaza|
|fechaPresentacion|1020|La fecha de presentación no<br>puede ser superior a la fecha<br>actual|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,<br>idMaquina|1001|La máquina electrónica a<br>informar debe estar declarada en<br>JAzA para la CUIT y punto de<br>explotación y fecha indicada|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,<br>idMaquina,<br>fechaPresentacion|1002|La fecha de presentación<br>indicada no debe ser anterior al<br>inicio de operaciones registrado<br>en JAzA para la máquina<br>electrónica|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,<br>idMaquina,<br>fechaPresentacion|1003|Antes de informar los datos de la<br>máquina electrónica para la<br>fecha indicada, debe informarlos<br>para la primer fecha pendiente|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,<br>idMaquina,<br>fechaPresentacion|1004|Sólo se pueden rectificar<br>presentaciones dentro de los 30<br>días|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,<br>idMaquina,<br>fechaPresentacion,<br>nroPresentacion|1005|Para el primer envío de<br>información de una máquina en<br>una fecha dada, se debe<br>informar número de presentación<br>1|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,<br>idMaquina,<br>fechaPresentacion,<br>nroPresentacion,<br>nroSecuencia|1006|Para el primer envío de<br>información de una máquina en<br>una fecha dada, se debe<br>informar secuencia 1|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,<br>idMaquina,<br>fechaPresentacion,<br>nroPresentacion,<br>nroSecuencia|1007|Si se informa una secuencia<br>adicional para una máquina<br>(debido a la existencia de un<br>rollover o reseteo) se debe<br>indicar el mismo número de<br>presentación e incrementar el<br>número de secuencia en uno<br>para dicha máquina|Rechaza|



18 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|cuitRepresentada,<br>nroPuntoExplotacion,<br>idMaquina,<br>fechaPresentacion,<br>nroPresentacion,<br>nroSecuencia|1008|Para el primer envío de<br>información de una máquina en<br>una fecha y número de<br>presentación dada (rectificativa),<br>se debe informar secuencia 1|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,<br>idMaquina,<br>fechaPresentacion,<br>nroPresentacion|1009|Para una máquina, punto de<br>explotación y fecha dada, se<br>debe informar nro de<br>presentación 1 si es el primer<br>envío. Si no es el primer envío,<br>se deberá informar el mismo<br>número de presentación enviado<br>previamente (si es una nueva<br>secuencia) o incrementar el<br>número de presentación en 1 (si<br>es una rectificativa)|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,<br>idMaquina,<br>fechaPresentacion,<br>nroPresentacion,<br>nroSecuencia,<br>fechaHoraSecuenciaInicio,<br>fechaHoraSecuenciaFin|1010|Si se informa una nueva<br>secuencia para una máquina, la<br>fecha-hora de inicio de secuencia<br>debe ser mayor o igual a la<br>fecha-hora de fin de secuencia<br>de la secuencia anterior|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,<br>idMaquina,<br>fechaPresentacion,<br>nroPresentacion,<br>nroSecuencia,<br>contadoresInicial.juegos<br>Jugados,<br>contadoresFinal.juegosJ<br>ugados|1011|Si se informa la primer secuencia<br>de una máquina y existen datos<br>informados el día anterior, el<br>contador inicial de juegos<br>jugados deberá coincidir con el<br>contador final de juegos jugados<br>de la última secuencia informada<br>el día anterior para esa máquina|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,<br>idMaquina,<br>fechaPresentacion,<br>nroPresentacion,<br>nroSecuencia,<br>contadoresInicial.coinIn<br>, contadoresFinal.coinIn|1012|Si se informa la primer secuencia<br>de una máquina y existen datos<br>informados el día anterior, el<br>contador inicial de coin-in deberá<br>coincidir con el contador final de<br>coin-in de la última secuencia<br>informada el día anterior para<br>esa máquina|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,<br>idMaquina,<br>fechaPresentacion,<br>nroPresentacion,<br>nroSecuencia,<br>contadoresInicial.coinO<br>ut,<br>contadoresFinal.coinOut|1013|Si se informa la primer secuencia<br>de una máquina y existen datos<br>informados el día anterior, el<br>contador inicial de coin-out<br>deberá coincidir con el contador<br>final de coin-out de la última<br>secuencia informada el día<br>anterior para esa máquina|Rechaza|



19 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|cuitRepresentada,<br>nroPuntoExplotacion,<br>idMaquina,<br>fechaPresentacion,<br>nroPresentacion,<br>nroSecuencia,<br>contadoresInicial.jackpo<br>t,<br>contadoresFinal.jackpot|1014|Si se informa la primer secuencia<br>de una máquina y existen datos<br>informados el día anterior, el<br>contador inicial de jackpot<br>deberá coincidir con el contador<br>final de jackpot de la última<br>secuencia informada el día<br>anterior para esa máquina|Rechaza|
|contadoresInicial.juegos<br>,<br>contadoresFinal.juegos|1101|El contador final de juegos debe<br>ser mayor o igual al contador<br>inicial|Rechaza|
|contadoresInicial.coinIn<br>, contadoresFinal.coinIn|1102|El contador final de coin-in debe<br>ser mayor o igual al contador<br>inicial|Rechaza|
|contadoresInicial.coinO<br>ut,<br>contadoresFinal.coinOut|1103|El contador final de coin-out<br>debe ser mayor o igual al<br>contador inicial|Rechaza|
|contadoresInicial.jackpo<br>t,<br>contadoresFinal.jackpot|1104|El contador final de jackpot debe<br>ser mayor o igual al contador<br>inicial|Rechaza|
|fechaHoraSecuenciaInic<br>io,<br>fechaHoraSecuenciaFin|1105|La Fecha y Hora de Secuencia<br>Fin no puede ser menor a la<br>Fecha y Hora de Secuencia de<br>inicio|Rechaza|



#### **2.4.1.4 Ejemplos** 

##### **Ejemplo 1: se envía información de la máquina SDFGDFG1 del punto de explotación 1 correspondiente a la fecha 05/10/2014. La misma supera todas las validaciones y es aceptada.** 

##### <u>Request:</u> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:informarResumenDiaMERequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>30000000007</cuitRepresentada> </authRequest> <nroPuntoExplotacion>1</nroPuntoExplotacion> <fechaPresentacion>2014-10-05</fechaPresentacion> <nroPresentacion>1</nroPresentacion> <detalleMaquinaElectronica> <idMaquina>SDFGDFG1</idMaquina> <secuencia>1</secuencia> <fechaHoraSecuenciaInicio>2014-10-05T12:00:00 </fechaHoraSecuenciaInicio> <fechaHoraSecuenciaFin>2014-10-05T13:00:00 </fechaHoraSecuenciaFin> 

20 

<denomContabilidad>3000</denomContabilidad> <contadoresInicial> <juegosJugados>1010</juegosJugados> <coinIn>5010</coinIn> <coinOut>7010</coinOut> <jackpot>9010</jackpot> </contadoresInicial> <contadoresFinal> <juegosJugados>2000</juegosJugados> <coinIn>7000</coinIn> <coinOut>8000</coinOut> <jackpot>10000</jackpot> </contadoresFinal> </detalleMaquinaElectronica> </jaz:informarResumenDiaMERequest> </soapenv:Body> </soapenv:Envelope> 

<u>Response:</u> 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:informarResumenDiaMEResponse xmlns:ns2="http://ar.gob.afip.wsjaza/JAZAService/"> <informarResumenDiaMEReturn> <resultado>A</resultado> </informarResumenDiaMEReturn> </ns2:informarResumenDiaMEResponse> </S:Body> </S:Envelope> 

**Ejemplo 2: se envía información de la máquina SDFGDFG1 del punto de explotación 1 correspondiente a la fecha 20/10/2014. La misma es rechazada porque hay información correspondiente a fechas previas que aún no ha sido informada.** 

<u>Request:</u> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:informarResumenDiaMERequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>30000000007</cuitRepresentada> </authRequest> <nroPuntoExplotacion>1</nroPuntoExplotacion> <fechaPresentacion>2014-10-20</fechaPresentacion> <nroPresentacion>1</nroPresentacion> <detalleMaquinaElectronica> <idMaquina>SDFGDFG1</idMaquina> <secuencia>1</secuencia> <fechaHoraSecuenciaInicio>2014-10-20T12:00:00</fechaHoraSecuenciaInicio> <fechaHoraSecuenciaFin>2014-10-20T13:00:00</fechaHoraSecuenciaFin> <denomContabilidad>3000</denomContabilidad> 

21 

<contadoresInicial> <juegosJugados>1000</juegosJugados> <coinIn>4000</coinIn> <coinOut>6000</coinOut> <jackpot>8000</jackpot> </contadoresInicial> <contadoresFinal> <juegosJugados>2000</juegosJugados> <coinIn>5000</coinIn> <coinOut>7000</coinOut> <jackpot>9000</jackpot> </contadoresFinal> </detalleMaquinaElectronica> </jaz:informarResumenDiaMERequest> </soapenv:Body> </soapenv:Envelope> 

<u>Response:</u> 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:informarResumenDiaMEResponse xmlns:ns2="http://ar.gob.afip.wsjaza/JAZAService/"> <informarResumenDiaMEReturn> <resultado>R</resultado> <arrayErrores> <codigoDescripcion> <codigo>1003</codigo> <descripcion>Antes de informar los datos para la fecha 20/10/2014 debe informar los datos para la fecha 06/10/2014</descripcion> </codigoDescripcion> </arrayErrores> </informarResumenDiaMEReturn> </ns2:informarResumenDiaMEResponse> </S:Body></S:Envelope> 

#### **2.4.2 Responder Solicitud – Máquinas Electrónicas (responderSolicitudME)** 

Mediante este método se podrá responder el requerimiento de una máquina electrónica puntal que se ha solicitado desde ventanilla electrónica. 

#### **2.4.2.1 Mensaje de Solicitud** 

##### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:responderSolicitudMERequest> 

22 

<authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **CuitSimpleType** </cuitRepresentada> </authRequest> <idSolicitud> **long** </idSolicitud> <estado> **string** </estado> <detalleMaquinaElectronica> <idMaquina> **IdMaquinaElectronicaSimpleType** </idMaquina> <secuencia> **short** </secuencia> <fechaHoraSecuenciaInicio> **dateTime** </fechaHoraSecuenciaInicio> <fechaHoraSecuenciaFin> **dateTime** </fechaHoraSecuenciaFin> <denomContabilidad> **ImporteNoNegativoSimpleType** </denomContabilidad> <contadoresInicial> <juegosJugados> **ContadorSimpleType** </juegosJugados> <coinIn> **ContadorSimpleType** </coinIn> <coinOut> **ContadorSimpleType** </coinOut> <jackpot> **ContadorSimpleType** </jackpot> </contadoresInicial> <contadoresFinal> <juegosJugados> **ContadorSimpleType** </juegosJugados> <coinIn> **ContadorSimpleType** </coinIn> <coinOut> **ContadorSimpleType** </coinOut> <jackpot> **ContadorSimpleType** </jackpot> </contadoresFinal> </detalleMaquinaElectronica> </jaz:responderSolicitudMERequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

##### **<mark><responderSolicitudMERequest></mark>** <mark>es del tipo</mark> **<mark>ResponderSolicitudMERequestType.</mark>** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|
|idSolicitud|Número identificador de la<br>solicitud publicada en<br>ventanilla electrónica que<br>se está respondiendo|S|long|12|
|estado|Estado de la máquina|S|EstadoMESimpleType|--|
|detalleMaquinaElectronica|Detalle de la máquina<br>electronica|S|DetalleMaquinaElectro<br>nicaType|--|



23 

###### **<u>DetalleMaquinaElectronicaType</u>** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|idMaquina|Identificador de la máquina<br>electrónica|S|IdMaquinaElectronicaSimple<br>Type|--|
|secuencia|Número de secuencia. Para<br>un día y una máquina<br>dada, deberá comenzar en<br>1|S|short|4|
|fechaHoraSecuencia<br>Inicio|Fecha y hora de inicio de la<br>secuencia informada|S|dateTime|--|
|fechaHoraSecuencia<br>Fin|Fecha y hora de fin de la<br>secuencia informada|S|dateTime|--|
|denomContabilidad|Denominación de<br>Contabilidad|S|ImporteNoNegativoSimpleTy<br>pe|--|
|contadoresInicial|Grupo con los valores<br>iniciales de los contadores|S|GrupoContadoresMEType|--|
|contadoresFinal|Grupo con los valores<br>finales de los contadores|S|GrupoContadoresMEType|--|



#### **2.4.2.2 Mensaje de Respuesta** 

##### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:responderSolicitudMEResponse> <responderSolicitudMEReturn> <resultado> **ResultadoSimpleType** </resultado> <arrayErrores> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </responderSolicitudMEReturn> </jaz:responderSolicitudMEResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

24 

##### **<mark><responderSolicitudMEReturn> es del tipo ResponderSolicitudMEReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|estado|Indica si la información<br>provista fue aceptada o<br>presenta errores|S|ResultadoSimpleType|1|
|arrayErrores|Si la información enviada<br>no supera las<br>validaciones de negocio,<br>en este array se detallan<br>los errores detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



#### **2.4.2.3 Validaciones del Negocio** 

##### **<mark><responderSolicitudMERequest>…</ responderSolicitudMERequest ></mark>** 

##### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|estado,<br>detalleMaquinaElectronica|7000|Si informa un estado de Máquina<br>eletrónica igual a ND (no disponible)<br>o BA (Baja) no debe enviar el detalle<br>de máquina electrónica|Rechaza|
|estado,<br>detalleMaquinaElectronica|7001|Si informa el estado de Máquina<br>eletrónica igual a OK, debe enviar el<br>detalle de máquina electrónica<br>solicitada.|Rechaza|
|cuitRepresentada,<br>idSolicitud, idMaquina|7002|Para la CUIT representada,<br>idSolicitud e idMaquina no se<br>registra una solicitud.|Rechaza|
|idSolicitud|7003|Ya se registra una respuesta para la<br>solicitud indicada|Rechaza|



#### **2.4.2.4 Ejemplos** 

**Ejemplo 1: se envía la información puntual de una máquina electrónica (idMaquina = SDFGDFG1) en respuesta a la solicitud publicada en ventanilla electrónica. La misma es rechazada ya que no se registra una solicictud para la CUIT, idSolicitud e idMaquina indicada.** 

25 

##### <u>Request:</u> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:responderSolicitudMERequest> <authRequest> <token>1</token> <sign>1</sign> <cuitRepresentada>23254262129</cuitRepresentada> </authRequest> <idSolicitud>2</idSolicitud> <estado>OK</estado> <detalleMaquinaElectronica> <idMaquina>SDFGDFG1</idMaquina> <secuencia>2</secuencia> <fechaHoraSecuenciaInicio>2014-11-01T12:46:22</fechaHoraSecuenciaInicio> <fechaHoraSecuenciaFin>2014-11-01T12:46:22</fechaHoraSecuenciaFin> <denomContabilidad>0</denomContabilidad> <contadoresInicial> <juegosJugados>3500</juegosJugados> <coinIn>8500</coinIn> <coinOut>9500</coinOut> <jackpot>11500</jackpot> </contadoresInicial> <contadoresFinal> <juegosJugados>6000</juegosJugados> <coinIn>90000</coinIn> <coinOut>90000</coinOut> <jackpot>105000</jackpot> </contadoresFinal> </detalleMaquinaElectronica> </jaz:responderSolicitudMERequest> </soapenv:Body> </soapenv:Envelope> 

##### <u>Response:</u> 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:responderSolicitudMEResponse xmlns:ns2="http://ar.gob.afip.wsjaza/JAZAService/"> <responderSolicitudMEReturn> <resultado>R</resultado> <arrayErrores> <codigoDescripcion> <codigo>7002</codigo> <descripcion>No registra solicitud de máquina electrónica para el idSolicitud: 2 idMaquina: SDFGDFG1</descripcion> </codigoDescripcion> </arrayErrores> </responderSolicitudMEReturn> </ns2:responderSolicitudMEResponse> </S:Body> </S:Envelope> 

26 

**Ejemplo 2: se envía la información puntual de una máquina electrónica (idMaquina = SDFGDFG1ZZ23) en respuesta a la solicitud publicada en ventanilla electrónica. La misma es Aceptada ya que se registra una solicitud para la CUIT, idSolicitud e idMaquina indicada.** 

##### <u>Request:</u> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:responderSolicitudMERequest> <authRequest> <token>1</token> <sign>1</sign> <cuitRepresentada>30000000001</cuitRepresentada> </authRequest> <idSolicitud>2</idSolicitud> <estado>OK</estado> <detalleMaquinaElectronica> <idMaquina>SDFGDFG1ZZ23</idMaquina> <secuencia>1</secuencia> <fechaHoraSecuenciaInicio>2014-11-01T12:46:22</fechaHoraSecuenciaInicio> <fechaHoraSecuenciaFin>2014-11-01T12:46:22</fechaHoraSecuenciaFin> <denomContabilidad>0</denomContabilidad> <contadoresInicial> <juegosJugados>3500</juegosJugados> <coinIn>8500</coinIn> <coinOut>9500</coinOut> <jackpot>11500</jackpot> </contadoresInicial> <contadoresFinal> <juegosJugados>6000</juegosJugados> <coinIn>90000</coinIn> <coinOut>90000</coinOut> <jackpot>105000</jackpot> </contadoresFinal> </detalleMaquinaElectronica> </jaz:responderSolicitudMERequest> </soapenv:Body> </soapenv:Envelope> 

##### <u>Response:</u> 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:responderSolicitudMEResponse xmlns:ns2="http://ar.gob.afip.wsjaza/JAZAService/"> <responderSolicitudMEReturn> <resultado>A</resultado> </responderSolicitudMEReturn> </ns2:responderSolicitudMEResponse> </S:Body> </S:Envelope> 

27 

**Ejemplo 3: En respuesta a la solicitud de información puntual de la máquina electrónica (idMaquina = SDF4FG1ZZ23) publicada en ventanilla electrónica. Se informa que la misma no se encuentra disponible. La información enviada es aceptada.** 

##### <u>Request:</u> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:responderSolicitudMERequest> <authRequest> <token>xxxxx</token> <sign>xxxxx</sign> <cuitRepresentada>30000000007</cuitRepresentada> </authRequest> <idSolicitud>5</idSolicitud> <estado> **ND** </estado> </jaz:responderSolicitudMERequest> </soapenv:Body> </soapenv:Envelope> 

##### <u>Response:</u> 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:responderSolicitudMEResponse xmlns:ns2="http://ar.gob.afip.wsjaza/JAZAService/"> <responderSolicitudMEReturn> <resultado>A</resultado> </responderSolicitudMEReturn> </ns2:responderSolicitudMEResponse> </S:Body> </S:Envelope> 

#### **2.4.3 Informar Resumen Diario – Otros (informarResumenDiaOtros)** 

Mediante este método se podrá informar el resumen diario para cada punto de explotación en lo que respecta a partidas de bingo, y cajas consolidadas de mesas vivas y bingo, en caso de corresponder. 

Si en una determinada fecha no se registran operaciones de bingo y/o mesas vivas, debe enviarse un requerimiento de informe sin los atributos <arrayDetallePartidasBingo>, <arrayCajasConsolidadaMesasVivas>, <cajaConsolidadaBingos> (ver ejemplo 3). 

28 

#### **2.4.3.1 Mensaje de Solicitud** 

##### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.jaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:informarResumenDiaOtrosRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **CuitSimpleType** </cuitRepresentada> </authRequest> <nroPuntoExplotacion> **short** </nroPuntoExplotacion> <fechaPresentacion> **date** </fechaPresentacion> <nroPresentacion> **short** </nroPresentacion> <arrayDetallePartidasBingo> <detallePartidaBingo> <nroPartida> **EnteroPositivoSimpleType** </nroPartida> <fechaHoraInicio> **dateTime** </fechaHoraInicio> <valorCarton> **ImporteNoNegativoSimpleType** </valorCarton> <nroSerie> **EnteroPositivoSimpleType** </nroSerie> <cantidadCartonesSerie> **EnteroPositivoSimpleType** </cantidadCartonesSerie> <cantidadCartonesVendidos> **EnteroNoNegativoSimpleType** </cantidadCartonesVendidos> <nroPrimerCartonVendido> **EnteroNoNegativoSimpleType** </nroPrimerCartonVendido> <nroUltimoCartonVendido> **EnteroNoNegativoSimpleType** </nroUltimoCartonVendido> <totalPremiosPagados> **ImporteNoNegativoSimpleType** </totalPremiosPagados> </detallePartidaBingo> </arrayDetallePartidasBingo> <arrayCajasConsolidadaMesasVivas> <cajaConsolidadaMesasVivas> <tipoMesa> **short** </tipoMesa> <cantidadMesas> **short** </cantidadMesas> <efectivoApertura> **ImporteNoNegativoSimpleType** </efectivoApertura> <efectivoCierre> **ImporteNoNegativoSimpleType** </efectivoCierre> <importeEqFichasApertura> **ImporteNoNegativoSimpleType** </importeEqFichasApertura> <importeEqFichasCierre> **ImporteNoNegativoSimpleType** </importeEqFichasCierre> 

29 

<totalRetiros> **ImporteNoNegativoSimpleType** </totalRetiros> <totalReposiciones> **ImporteNoNegativoSimpleType** </totalReposiciones> <totalRetirosEqFichas> **ImporteNoNegativoSimpleType** </totalRetirosEqFichas> <totalRetirosEqFichas> **ImporteNoNegativoSimpleType** </totalRetirosEqFichas> <totalVentas> **ImporteNoNegativoSimpleType** </totalVentas> <totalPagos> **ImporteNoNegativoSimpleType** </totalPagos> <diferenciaCaja> **ImporteSimpleType** </diferenciaCaja> <totalEqTicketsFondPromOtorg> **ImporteNoNegativoSimpleType** </totalEqTicketsFondPromOtorg> <totalEqTicketsFondPromRecup> **ImporteNoNegativoSimpleType** </totalEqTicketsFondPromRecup> </cajaConsolidadaMesasVivas> </arrayCajasConsolidadaMesasVivas> <cajaConsolidadaBingos> <efectivoApertura> **ImporteNoNegativoSimpleType** </efectivoApertura> <efectivoCierre> **ImporteNoNegativoSimpleType** </efectivoCierre> <totalVentas> **ImporteNoNegativoSimpleType** </totalVentas> <totalPagos> **ImporteNoNegativoSimpleType** </totalPagos> <diferenciaCaja> **ImporteSimpleType** </diferenciaCaja> </cajaConsolidadaBingos> </jaz:informarResumenDiaOtrosRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><informarResumenDiaOtrosRequest></mark>** <mark>es del tipo</mark> **<mark>InformarResumenDiaOtrosRequestType.</mark>** <mark>Contiene el resumen diario para un punto de explotación dado.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|
|nroPuntoExplotacion|Número identificador del<br>Punto de Explotación que<br>se está informando|S|short|5|
|fechaPresentacion|Fecha de lapresentación|S|date|--|
|nroPresentacion|Número de la<br>presentación|S|short|4|
|arrayDetallePartidasBingo|Lista de detalles de<br>partidas de bingo|N|ArrayDetallePartidas<br>BingoType|--|
|arrayCajasConsolidadaMesasV<br>ivas|Lista de cajas<br>consolidadas de mesas<br>vivas|N|ArrayCajasConsolida<br>daMesasVivasType|--|
|cajaConsolidadaBingos|Caja consolidada de<br>bingos|N|CajaConsolidadaBing<br>osType|--|



30 

**<mark><arrayDetallePartidasBingo></mark>** <mark>es un array de elementos</mark> **<mark><detallePartidaBingo></mark>** <mark>, que son de tipo</mark> **<mark>DetallePartidaBingoType</mark>** 

###### **<u>DetallePartidaBingoType</u>** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|nroPartida|Número departida|S|EnteroPositivoSimpleType|9|
|fechaHoraInicio|Fecha-hora de inicio de la<br>partida|S|dateTime|--|
|valorCarton|Valor del cartón|S|ImporteNoNegativoSimpleType|--|
|nroSerie|Número de serie (se debe<br>informar sólo si hay más<br>de una serie para una<br>misma partida)|N|EnteroPositivoSimpleType|4|
|cantidadCartonesSer<br>ie|Cantidad de cartones en la<br>serie|S|EnteroNoNegativoSimpleType|6|
|cantidadCartonesVe<br>ndidos|Cantidad de cartones<br>vendidos|S|EnteroNoNegativoSimpleType|6|
|nroPrimerCartonVen<br>dido|Número del primer cartón<br>vendido|S|EnteroNoNegativoSimpleType|6|
|nroUltimoCartonVen<br>dido|Número del último cartón<br>vendido|S|EnteroNoNegativoSimpleType|6|
|totalPremiosPagados|Total depremiospagados|S|ImporteNoNegativoSimpleType|--|



**<mark><arrayCajasConsolidadaMesasViva></mark>** <mark>es un array de elementos</mark> **<mark><cajaConsolidadaMesasVivas></mark>** <u><mark>, que son de tipo</mark></u> **<mark>CajaConsolidadaMesasVivasType</mark>** 

###### **<u>CajaConsolidadaMesasVivasType</u>** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|tipoMesa|Código identificador del<br>tipo de mesa|S|short|4|
|cantidadMesas|Cantidad de mesas del tipo<br>indicado|S|short|4|
|efectivoApertura|Efectivo en el momento de<br>apertura|S|ImporteNoNegativoSimpleType|--|
|efectivoCierre|Efectivo en el momento de<br>cierre|S|ImporteNoNegativoSimpleType|--|
|importeEqFichasApe<br>rtura|Importe equivalente fichas<br>apertura|S|ImporteNoNegativoSimpleType|--|
|importeEqFichasCier<br>re|Importe equivalente fichas<br>cierre|S|ImporteNoNegativoSimpleType|--|
|totalRetiros|Total de retiros|S|ImporteNoNegativoSimpleType|--|
|totalReposiciones|Total de reposiciones|S|ImporteNoNegativoSimpleType|--|
|totalRetirosEqFichas|Total de retiros equivalente<br>fichas|S|ImporteNoNegativoSimpleType|--|
|totalReposicionesEq<br>Fichas|Total de reposiciones<br>equivalente fichas|S|ImporteNoNegativoSimpleType|--|
|totalVentas|Total de ventas|S|ImporteNoNegativoSimpleType|--|
|totalPagos|Total depagos|S|ImporteNoNegativoSimpleType|--|
|diferenciaCaja|Diferencia de caja (puede<br>ser positiva o negativa)|S|ImporteSimpleType|--|
|totalEqTicketsFondP<br>romOtorg|Total equivalente tickets<br>fondos promocionales<br>otorgados|S|ImporteNoNegativoSimpleType|--|
|totalEqTicketsFondP<br>romRecup|Total equivalente tickets<br>fondos promocionales<br>recuperados|S|ImporteNoNegativoSimpleType|--|



31 

**<mark><cajaConsolidadaBingos></mark>** <mark>es de tipo</mark> **<mark>CajaConsolidadaBingosType</mark>** 

###### **<u>CajaConsolidadaBingosType</u>** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|efectivoApertura|Efectivo en el momento de<br>apertura|S|ImporteNoNegativoSimpleType|--|
|efectivoCierre|Efectivo en el momento de<br>cierre|S|ImporteNoNegativoSimpleType|--|
|totalVentas|Total de ventas|S|ImporteNoNegativoSimpleType|--|
|totalPagos|Total depagos|S|ImporteNoNegativoSimpleType|--|
|diferenciaCaja|Diferencia de caja (puede<br>ser positiva o negativa)|S|ImporteSimpleType|--|



#### **2.4.3.2 Mensaje de Respuesta** 

##### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.jaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:informarResumenDiaMEResponse> <informarResumenDiaMEReturn> <resultado> **ResultadoSimpleType** </resultado> <arrayErrores> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </informarResumenDiaMEReturn> </jaz:informarResumenDiaMEResponse> </soapenv:Body> </soapenv:Envelope> 

32 

##### Donde: 

##### **<mark><informarResumenDiaOtrosReturn> es del tipo InformarResumenDiaOtrosReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|resultado|Indica si la información<br>provista fue aceptada o<br>presenta errores|S|ResultadoSimpleType|1|
|arrayErrores|Si la información enviada<br>no supera las<br>validaciones de negocio,<br>en este array se detallan<br>los errores detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



#### **2.4.3.3 Validaciones del Negocio** 

##### **<mark><informarResumenDiaOtrosRequest>…</informarResumenDiaOtrosRequest></mark>** 

##### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|cuitRepresentada,<br>nroPuntoExplotacion|2000|El punto de explotación deberá<br>estar dado de alta en el sistema<br>JAzA para la CUIT representada|Rechaza|
|fechaPresentacion|2001|La fecha de presentación no<br>puede ser superior a la fecha<br>actual|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,<br>fechaPresentacion,<br>nroPresentacion|2002|Si se trata de la primer<br>presentación para esa fecha de<br>presentación, CUIT y nro. de<br>punto de explotación, el número<br>de presentación debe ser 1. Si es<br>una presentación correctiva,<br>debe ser igual a 1 + el último<br>número de presentación<br>informado para esa<br>fecha/CUIT/punto de explotación|Rechaza|



33 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|cuitRepresentada,<br>nroPuntoExplotacion,|2003|La fecha de presentación no<br>puede ser posterior a la última<br>fecha informada + 1 (no se|Rechaza|
|fechaPresentacion||puede dejar un día sin informar<br>entre dos presentaciones)||
|cuitRepresentada,<br>nroPuntoExplotacion,|2004|La fecha de presentación no<br>puede ser anterior a la fecha de|Rechaza|
|fechaPresentacion||la última presentación autorizada||



##### **<mark><detallePartidaBingo>…</detallePartidaBingo></mark>** 

##### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|cantidadCartonesVendidos|2101|La cantidad de cartones vendidos<br>no debe superar los seis dígitos|Rechaza|
|cantidadCartonesSerie|2102|La cantidad de cartones de la<br>serie no debe superar los seis<br>dígitos|Rechaza|
|nroPrimerCartonVendido|2103|El número del primer cartón<br>vendido no debe superar los seis<br>dígitos|Rechaza|
|nroUltimoCartonVendido|2104|El número del último cartón<br>vendido no debe superar los seis<br>dígitos|Rechaza|
|cantidadCartonesVendidos,<br>cantidadCartonesSerie|2105|La cantidad de cartones vendidos<br>no puede ser mayor a la cantidad<br>de cartones de la serie|Rechaza|
|cantidadCartonesSerie,<br>nroPrimerCartonVendido,<br>nroUltimoCartonVendido|2106|La cantidad de cartones de la<br>serie no puede ser menor a la<br>cantidad de cartones existente<br>entre el primer número de cartón<br>vendido y el último|Rechaza|
|cantidadCartonesVendidos,<br>nroPrimerCartonVendido,<br>nroUltimoCartonVendido|2107|La cantidad de cartones vendidos<br>no puede ser mayor a la cantidad<br>de cartones existente entre el<br>primer número de cartón<br>vendido y el último|Rechaza|
|cantidadCartonesVendidos,<br>totalPremiosPagados|2108|Si la cantidad de cartones<br>vendidos es 0 (cero), el total de<br>premios pagados debe ser 0<br>(cero)|Rechaza|
|cantidadCartonesVendidos,<br>totalPremiosPagados|2109|Si la cantidad de cartones<br>vendidos es mayor a 0 (cero), el<br>total de premios pagados debe<br>ser mayor a 0 (cero)|Rechaza|
|fechaHoraInicio|2110|La fecha-hora informada no<br>puede ser superior a la actual|Rechaza|



34 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|nroPartida, nroSerie|2111|El número de partida debe ser<br>único para el punto de<br>explotación informado. Si existe<br>más de una serie para una<br>misma partida, el número de<br>partida podrá estar duplicado,<br>pero en cada caso con un<br>número de serie diferente|Rechaza|
|nroSerie|2112|La cantidad de cartones vendidos<br>no debe superar los cuatro<br>dígitos|Rechaza|



##### **<mark><cajaConsolidadaBingos>…</cajaConsolidadaBingos></mark>** 

##### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|efectivoApertura,<br>efectivoCierte, totalVentas,<br>totalPagos, diferenciaCaja|2201|Efectivo de apertura + total de<br>ventas + diferencia de caja -<br>total de pagos debería ser igual<br>al efectivo de cierre|Rechaza|



##### **<mark><cajaConsolidadaMesasVivas>…</cajaConsolidadaMesasVivas></mark>** 

##### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|tipoMesa|2301|El tipo de mesa debe ser uno de<br>los siguientes valores:<br>1 – Ruleta<br>2 – Naipes<br>3 – Dados<br>4 – Torneo<br>99–Otros|Rechaza|
|cantidadMesas|2302|La cantidad de mesas debe ser<br>mayor o igual a 0 (cero)|Rechaza|
|cantidadMesas|2303|La cantidad de mesas debe ser<br>menor o igual a 9999 (cero)|Rechaza|
|tipoMesa|2304|No se debe informar un mismo<br>tipo de mesa más de una vez en<br>una presentación dada (se<br>totaliza por tipo de mesa)|Rechaza|



35 

#### **2.4.3.4 Ejemplos** 

##### **Ejemplo 1: se envía información del punto de explotación 1 correspondiente a la fecha 22/03/2014. La misma supera todas las validaciones y es aceptada.** 

##### <u>Request:</u> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:informarResumenDiaOtrosRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>30000000007</cuitRepresentada> </authRequest> <nroPuntoExplotacion>1</nroPuntoExplotacion> <fechaPresentacion>2014-03-22</fechaPresentacion> <nroPresentacion>2</nroPresentacion> <arrayDetallePartidasBingo> <detallePartidaBingo> <nroPartida>3</nroPartida> <fechaHoraInicio>2014-03-22T12:00:00</fechaHoraInicio> <valorCarton>5</valorCarton> <cantidadCartonesSerie>100</cantidadCartonesSerie> <cantidadCartonesVendidos>10</cantidadCartonesVendidos> <nroPrimerCartonVendido>88</nroPrimerCartonVendido> <nroUltimoCartonVendido>98</nroUltimoCartonVendido> <totalPremiosPagados>1300</totalPremiosPagados> </detallePartidaBingo> <detallePartidaBingo> <nroPartida>4</nroPartida> <fechaHoraInicio>2014-03-22T12:00:00</fechaHoraInicio> <valorCarton>5</valorCarton> <cantidadCartonesSerie>100</cantidadCartonesSerie> <cantidadCartonesVendidos>10</cantidadCartonesVendidos> <nroPrimerCartonVendido>88</nroPrimerCartonVendido> <nroUltimoCartonVendido>98</nroUltimoCartonVendido> <totalPremiosPagados>1300</totalPremiosPagados> </detallePartidaBingo> </arrayDetallePartidasBingo> <arrayCajasConsolidadaMesasVivas> <cajaConsolidadaMesasVivas> <tipoMesa>2</tipoMesa> <cantidadMesas>10</cantidadMesas> <efectivoApertura>1000</efectivoApertura> <efectivoCierre>8000</efectivoCierre> <importeEqFichasApertura>2000</importeEqFichasApertura> <importeEqFichasCierre>9000</importeEqFichasCierre> <totalRetiros>3000</totalRetiros> <totalReposiciones>4000</totalReposiciones> <totalRetirosEqFichas>0</totalRetirosEqFichas> <totalReposicionesEqFichas>7000</totalReposicionesEqFichas> <totalVentas>5000</totalVentas> <totalPagos>6000</totalPagos> <diferenciaCaja>100</diferenciaCaja> 

36 

<totalEqTicketsFondPromOtorg>200</totalEqTicketsFondPromOtorg> <totalEqTicketsFondPromRecup>300</totalEqTicketsFondPromRecup> </cajaConsolidadaMesasVivas> <cajaConsolidadaMesasVivas> <tipoMesa>3</tipoMesa> <cantidadMesas>10</cantidadMesas> <efectivoApertura>1000</efectivoApertura> <efectivoCierre>8000</efectivoCierre> <importeEqFichasApertura>2000</importeEqFichasApertura> <importeEqFichasCierre>9000</importeEqFichasCierre> <totalRetiros>3000</totalRetiros> <totalReposiciones>4000</totalReposiciones> <totalRetirosEqFichas>0</totalRetirosEqFichas> <totalReposicionesEqFichas>7000</totalReposicionesEqFichas> <totalVentas>5000</totalVentas> <totalPagos>6000</totalPagos> <diferenciaCaja>100</diferenciaCaja> <totalEqTicketsFondPromOtorg>200</totalEqTicketsFondPromOtorg> <totalEqTicketsFondPromRecup>300</totalEqTicketsFondPromRecup> </cajaConsolidadaMesasVivas> <cajaConsolidadaMesasVivas> <tipoMesa>1</tipoMesa> <cantidadMesas>10</cantidadMesas> <efectivoApertura>1000</efectivoApertura> <efectivoCierre>8000</efectivoCierre> <importeEqFichasApertura>2000</importeEqFichasApertura> <importeEqFichasCierre>9000</importeEqFichasCierre> <totalRetiros>3000</totalRetiros> <totalReposiciones>4000</totalReposiciones> <totalRetirosEqFichas>0</totalRetirosEqFichas> <totalReposicionesEqFichas>7000</totalReposicionesEqFichas> <totalVentas>5000</totalVentas> <totalPagos>6000</totalPagos> <diferenciaCaja>100</diferenciaCaja> <totalEqTicketsFondPromOtorg>200</totalEqTicketsFondPromOtorg> <totalEqTicketsFondPromRecup>300</totalEqTicketsFondPromRecup> </cajaConsolidadaMesasVivas> </arrayCajasConsolidadaMesasVivas> <cajaConsolidadaBingos> <efectivoApertura>0</efectivoApertura> <efectivoCierre>50</efectivoCierre> <totalVentas>195</totalVentas> <totalPagos>150</totalPagos> <diferenciaCaja>5</diferenciaCaja> </cajaConsolidadaBingos> </jaz:informarResumenDiaOtrosRequest> </soapenv:Body> </soapenv:Envelope> 

<u>Response:</u> 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:informarResumenDiaOtrosResponse xmlns:ns2="http://ar.gob.afip.wsjaza/JAZAService/"> <informarResumenDiaOtrosReturn> <resultado>A</resultado> </informarResumenDiaOtrosReturn> 

37 

</ns2:informarResumenDiaOtrosResponse> </S:Body> </S:Envelope> 

**Ejemplo 2: se envía información del punto de explotación 1 correspondiente a la fecha 23/03/2014. La misma no supera todas las validaciones y es rechazada.** 

<u>Request:</u> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:informarResumenDiaOtrosRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>30000000007</cuitRepresentada> </authRequest> <nroPuntoExplotacion>1</nroPuntoExplotacion> <fechaPresentacion>2014-03-23</fechaPresentacion> <nroPresentacion>1</nroPresentacion> <arrayDetallePartidasBingo> <detallePartidaBingo> <nroPartida>3</nroPartida> <fechaHoraInicio>2014-03-11T12:00:00</fechaHoraInicio> <valorCarton>5</valorCarton> <cantidadCartonesSerie>100</cantidadCartonesSerie> <cantidadCartonesVendidos>10</cantidadCartonesVendidos> <nroPrimerCartonVendido>88</nroPrimerCartonVendido> <nroUltimoCartonVendido>98</nroUltimoCartonVendido> <totalPremiosPagados>1300</totalPremiosPagados> </detallePartidaBingo> <detallePartidaBingo> <nroPartida>3</nroPartida> <fechaHoraInicio>2014-03-11T12:00:00</fechaHoraInicio> <valorCarton>5</valorCarton> <cantidadCartonesSerie>100</cantidadCartonesSerie> <cantidadCartonesVendidos>10</cantidadCartonesVendidos> <nroPrimerCartonVendido>88</nroPrimerCartonVendido> <nroUltimoCartonVendido>98</nroUltimoCartonVendido> <totalPremiosPagados>1300</totalPremiosPagados> </detallePartidaBingo> </arrayDetallePartidasBingo> <arrayCajasConsolidadaMesasVivas> <cajaConsolidadaMesasVivas> <tipoMesa>1</tipoMesa> <cantidadMesas>10</cantidadMesas> <efectivoApertura>1000</efectivoApertura> <efectivoCierre>8000</efectivoCierre> <importeEqFichasApertura>2000</importeEqFichasApertura> <importeEqFichasCierre>9000</importeEqFichasCierre> <totalRetiros>3000</totalRetiros> <totalReposiciones>4000</totalReposiciones> <totalRetirosEqFichas>0</totalRetirosEqFichas> <totalReposicionesEqFichas>7000</totalReposicionesEqFichas> <totalVentas>5000</totalVentas> <totalPagos>6000</totalPagos> 

38 

<diferenciaCaja>100</diferenciaCaja> <totalEqTicketsFondPromOtorg>200</totalEqTicketsFondPromOtorg> <totalEqTicketsFondPromRecup>300</totalEqTicketsFondPromRecup> </cajaConsolidadaMesasVivas> <cajaConsolidadaMesasVivas> <tipoMesa>3</tipoMesa> <cantidadMesas>10</cantidadMesas> <efectivoApertura>1000</efectivoApertura> <efectivoCierre>8000</efectivoCierre> <importeEqFichasApertura>2000</importeEqFichasApertura> <importeEqFichasCierre>9000</importeEqFichasCierre> <totalRetiros>3000</totalRetiros> <totalReposiciones>4000</totalReposiciones> <totalRetirosEqFichas>0</totalRetirosEqFichas> <totalReposicionesEqFichas>7000</totalReposicionesEqFichas> <totalVentas>5000</totalVentas> <totalPagos>6000</totalPagos> <diferenciaCaja>100</diferenciaCaja> <totalEqTicketsFondPromOtorg>200</totalEqTicketsFondPromOtorg> <totalEqTicketsFondPromRecup>300</totalEqTicketsFondPromRecup> </cajaConsolidadaMesasVivas> <cajaConsolidadaMesasVivas> <tipoMesa>1</tipoMesa> <cantidadMesas>30</cantidadMesas> <efectivoApertura>1000</efectivoApertura> <efectivoCierre>8000</efectivoCierre> <importeEqFichasApertura>2000</importeEqFichasApertura> <importeEqFichasCierre>9000</importeEqFichasCierre> <totalRetiros>3000</totalRetiros> <totalReposiciones>4000</totalReposiciones> <totalRetirosEqFichas>0</totalRetirosEqFichas> <totalReposicionesEqFichas>7000</totalReposicionesEqFichas> <totalVentas>5000</totalVentas> <totalPagos>6000</totalPagos> <diferenciaCaja>100</diferenciaCaja> <totalEqTicketsFondPromOtorg>200</totalEqTicketsFondPromOtorg> <totalEqTicketsFondPromRecup>300</totalEqTicketsFondPromRecup> </cajaConsolidadaMesasVivas> </arrayCajasConsolidadaMesasVivas> <cajaConsolidadaBingos> <efectivoApertura>50</efectivoApertura> <efectivoCierre>200</efectivoCierre> <totalVentas>150</totalVentas> <totalPagos>200</totalPagos> <diferenciaCaja>5</diferenciaCaja> </cajaConsolidadaBingos> </jaz:informarResumenDiaOtrosRequest> </soapenv:Body> </soapenv:Envelope> 

##### <u>Response:</u> 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:informarResumenDiaOtrosResponse xmlns:ns2="http://ar.gob.afip.wsjaza/JAZAService/"> <informarResumenDiaOtrosReturn> <resultado>R</resultado> 

39 

<arrayErrores> <codigoDescripcion> <codigo>2111</codigo> <descripcion>Partida de Bingo 3: El número de partida informado (3) está duplicado</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>2201</codigo> <descripcion>Caja Consolidada Bingo: Efectivo de apertura + total de ventas + diferencia de caja - total de pagos debería ser igual al efectivo de cierre. Se informó: 200.00 - Se esperaba: 5.00</descripcion> </codigoDescripcion> <codigoDescripcion> <codigo>2304</codigo> <descripcion>Caja Consolidada Mesa Viva tipo 1: El tipo de mesa informado (1) está duplicado</descripcion> </codigoDescripcion> </arrayErrores> </informarResumenDiaOtrosReturn> </ns2:informarResumenDiaOtrosResponse> </S:Body> </S:Envelope> 

**Ejemplo 3: se envía información del punto de explotación 1 correspondiente a la fecha 22/03/2014. En la misma no se registran operaciones de bingo y/o mesas vivas. La solicitud es aceptada entendiéndose que en el día de la fecha no se produjeron operaciones de bingo y/o mesas vivas.** 

<u>Request:</u> <soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:informarResumenDiaOtrosRequest> <authRequest> <token>xxxxxx</token> <sign>xxxxxx</sign> <cuitRepresentada>30000000001</cuitRepresentada> </authRequest> <nroPuntoExplotacion>1</nroPuntoExplotacion> <fechaPresentacion>2014-03-22</fechaPresentacion> <nroPresentacion>2</nroPresentacion> </jaz:informarResumenDiaOtrosRequest> </soapenv:Body> </soapenv:Envelope> <u>Response:</u> <S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:informarResumenDiaOtrosResponse xmlns:ns2="http://ar.gob.afip.wsjaza/JAZAService/"> <informarResumenDiaOtrosReturn> <resultado>A</resultado> </informarResumenDiaOtrosReturn> </ns2:informarResumenDiaOtrosResponse> </S:Body> </S:Envelope> 

40 

#### **2.4.4 Consultar Máquina Electrónica Informada (consultarMEInformada)** 

Mediante este método se podrá consultar la información enviada de una máquina para una fecha de presentación en particular: estado inicial y final de sus contadores, reseteos, etc. 

#### **2.4.4.1 Mensaje de Solicitud** 

##### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> 

<soapenv:Header/> <soapenv:Body> <jaz:consultarMEInformadaRequest> <authRequest> <token> **string** </token> 

<sign> **string** </sign> 

- <cuitRepresentada> **CuitSimpleType** </cuitRepresentada> 

</authRequest> <nroPuntoExplotacion> **short** </nroPuntoExplotacion> 

<fechaPresentacion> **date** </fechaPresentacion> 

<idMaquina> **IdMaquinaElectronicaSimpleType** </idMaquina> 

</jaz:consultarMEInformadaRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><consultarMEInformadaRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarMEInformadaRequestType.</mark>** <mark>Permite indentificar el punto de explotación, fecha y máquina a consultar.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|
|nroPuntoExplotacion|Número identificador del<br>Punto de Explotación que<br>se está informando|S|short|5|
|fechaPresentacion|Fecha de lapresentación|S|date|--|
|idMaquina|Identificador Electrónico<br>de la máquina|S|short|4|



41 

#### **2.4.4.2 Mensaje de Respuesta** 

##### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Body> <jaz:consultarMEInformadaResponse> <consultarMEInformadaReturn> <arrayDetalleMaquinasElectronicas> <detalleMaquinaElectronica> <idMaquina> **IdMaquinaElectronicaSimpleType** </idMaquina> <secuencia> **short** </secuencia> <fechaHoraSecuenciaInicio> **dateTime** </fechaHoraSecuenciaInicio> <fechaHoraSecuenciaFin> **dateTime** </fechaHoraSecuenciaFin> <denomContabilidad> **ImporteNoNegativoSimpleType** </denomContabilidad> <contadoresInicial> <juegosJugados> **ContadorSimpleType** </juegosJugados> <coinIn> **ContadorSimpleType** </coinIn> <coinOut> **ContadorSimpleType** </coinOut> <jackpot> **ContadorSimpleType** </jackpot> </contadoresInicial> <contadoresFinal> <juegosJugados> **ContadorSimpleType** </juegosJugados> <coinIn> **ContadorSimpleType** </coinIn> <coinOut> **ContadorSimpleType** </coinOut> <jackpot> **ContadorSimpleType** </jackpot> </contadoresFinal> </detalleMaquinaElectronica> </arrayDetalleMaquinasElectronicas> <arrayErrores> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarMEInformadaReturn> </jaz:consultarMEInformadaResponse> 

42 

</soapenv:Body> 

</soapenv:Envelope> 

Donde: 

##### **<mark><consultarMEInformadaReturn> es del tipo ConsultarMEInformadaReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayDetalleMaquinasEle<br>ctronicas|Lista de detalles de<br>máquinas electrónicas|N|ArrayDetalleMaquina<br>sElectronicasType|--|
|arrayErrores|Si la información enviada<br>no supera las<br>validaciones de negocio,<br>en este array se detallan<br>los errores detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



**<mark><arrayDetalleMaquinasElectronicas></mark>** <mark>es un array de elementos</mark> **<mark><detalleMaquinaElectronica></mark>** <mark>,</mark> <u><mark>que son de tipo</mark></u> **<mark>DetalleMaquinaElectronicaType</mark>** 

###### **<u>DetalleMaquinaElectronicaType</u>** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|idMaquina|Identificador de la máquina<br>electrónica|S|IdMaquinaElectronicaSimple<br>Type|--|
|secuencia|Número de secuencia. Para<br>un día y una máquina<br>dada, deberá comenzar en<br>1|S|short|4|
|fechaHoraSecuencia<br>Inicio|Fecha y hora de inicio de la<br>secuencia informada|S|dateTime|--|
|fechaHoraSecuencia<br>Fin|Fecha y hora de fin de la<br>secuencia informada|S|dateTime|--|
|denomContabilidad|Denominación de<br>Contabilidad|S|ImporteNoNegativoSimpleTy<br>pe|--|
|contadoresInicial|Grupo con los valores<br>iniciales de los contadores|S|GrupoContadoresMEType|--|
|contadoresFinal|Grupo con los valores<br>finales de los contadores|S|GrupoContadoresMEType|--|



43 

#### **2.4.4.3 Validaciones del Negocio** 

##### **<mark><consultarMEInformadaRequest>…</consultarMEInformadaRequest></mark>** 

##### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|fechaPresentacion|3001|La fecha de presentación no<br>puede ser superior a la fecha<br>actual|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion|3002|El punto de explotación deberá<br>estar dado de alta en el sistema<br>JAzA para la CUIT representada|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,<br>fechaPresentacion,<br>idMaquina|3003|Deberá existir al menos una<br>presentación para la máquina,<br>punto de explotación y fechas<br>buscadas|Rechaza|



#### **2.4.5 Consultar Ids de Máquinas Electrónicas Informadas (consultarIdsMEInformadas)** 

Mediante este método se podrá consultar el listado de Ids de máquinas electrónicas informadas para una fecha de presentación en particular. 

#### **2.4.5.1 Mensaje de Solicitud** 

##### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:consultarIdsMEInformadasRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **CuitSimpleType** </cuitRepresentada> </authRequest> <nroPuntoExplotacion> **short** </nroPuntoExplotacion> <fechaPresentacion> **date** </fechaPresentacion> </jaz:consultarIdsMEInformadasRequest> </soapenv:Body> </soapenv:Envelope> 

44 

Donde: 

**<mark><consultarIdsMEInformadasRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarIdsMEInformadasRequestType.</mark>** <mark>Permite identificar el punto de explotación y fecha a consultar</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|
|nroPuntoExplotacion|Número identificador del<br>Punto de Explotación que<br>se está consultando|S|short|5|
|fechaPresentacion|Fecha de lapresentación|S|date|--|



#### **2.4.5.2 Mensaje de Respuesta** 

##### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.jaza/JAZAService/"> <soapenv:Envelope> <soapenv:Body> <jaz:consultarIdsMEInformadasResponse> <consultarIdsMEInformadasReturn> <nroPuntoExplotacion> **short** </nroPuntoExplotacion> <fechaPresentacion> **date** </fechaPresentacion> <arrayIdsMaquinasElectronicas> <idMaquina> **IdMaquinaElectronicaSimpleType** </idMaquina> </arrayIdsMaquinasElectronicas> <arrayErrores> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarIdsMEInformadasReturn> </jaz:consultarIdsMEInformadasResponse> </soapenv:Body> </soapenv:Envelope> 

45 

##### Donde: 

##### **<mark><consultarIdsMEInformadasReturn> es del tipo ConsultarIdsMEInformadasReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|nroPuntoExplotacion|Número del Punto de<br>Explotación|N|short|5|
|fechaPresentacion|Fecha de la Presentación|N|date|--|
|arrayIdsMaquinasElectro<br>nicas|Lista de Ids de máquinas<br>electrónicas informadas<br>para el punto de<br>explotación<br>correspondientes a la<br>fecha de presentación<br>indicada|N|ArrayIdsMaquinasEle<br>ctronicasType|--|
|arrayErrores|Si la información enviada<br>no supera las<br>validaciones de negocio,<br>en este array se detallan<br>los errores detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



**<mark><arrayIdsMaquinasElectronicas></mark>** <mark>es del tipo</mark> **<mark>ArrayIdsMaquinasElectronicasType.</mark>** <mark>Es un array de elementos</mark> **<mark>idMaquina</mark>** <u><mark>que son del tipo</mark></u> **<mark>IdMaquinaElectronicaSimpleType</mark>** 

###### **<u>ArrayIdsMaquinasElectronicasType</u>** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|idMaquina|Identificador de la máquina<br>electrónica|S|IdMaquinaElectronicaSimple<br>Type|--|



#### **2.4.5.3 Validaciones del Negocio** 

##### **<mark><consultarIdsMEInformadasRequest>…</consultarIdsMEInformadasRequest></mark>** 

##### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|nroPuntoExplotacion|5001|El punto de explotación deberá<br>estar dado de alta en el sistema<br>JAzA para la CUIT representada|Rechaza|
|fechaPresentacion|5002|Debe ser menor o igual a la<br>fecha actual|Rechaza|



46 

#### **2.4.6 Consultar Ids de Máquinas Electrónicas Pendientes (consultarIdsMEPendientes)** 

Mediante este método se podrá consultar el listado de Ids de máquinas electrónicas pendientes de ser informadas, indicando para cada Id. a partir de qué fecha no figuran datos informados. 

#### **2.4.6.1 Mensaje de Solicitud** 

##### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> 

<soapenv:Header/> <soapenv:Body> <jaz:consultarIdsMEPendientesRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **CuitSimpleType** </cuitRepresentada> </authRequest> <nroPuntoExplotacion> **short** </nroPuntoExplotacion> </jaz:consultarIdsMEPendientesRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><consultarIdsMEPendientesRequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarIdsMEPendientesRequestType.</mark>** <mark>Permite identificar el punto de explotación</mark> <u><mark>que se desea consultar</mark></u> 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|
||Número identificador del||||
|nroPuntoExplotacion|Punto de Explotación que<br>se está consultando|S|short|5|



47 

#### **2.4.6.2 Mensaje de Respuesta** 

##### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.jaza/JAZAService/"> <soapenv:Envelope> <soapenv:Body> <jaz:consultarIdsMEPendientesResponse> <consultarIdsMEPendientesReturn> <nroPuntoExplotacion> **short** </nroPuntoExplotacion> <arrayIdsFechasMaquinasElectronicas> <idMaquina> **IdMaquinaElectronicaSimpleType** </idMaquina> <fecha> **date** </fecha> </arrayIdsMaquinasElectronicas> <arrayErrores> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarIdsMEPendientesReturn> </jaz:consultarIdsMEPendientesResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

##### **<mark><consultarIdsMEPendientesReturn> es del tipo ConsultarIdsMEPendientesReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|nroPuntoExplotacion|Número del Punto de<br>Explotación|N|short|5|
|fechaPresentacion|Fecha de la Presentación|N|date|--|
|arrayIdsMaquinasElectro<br>nicas|Lista de Ids de máquinas<br>electrónicas informadas<br>para el punto de<br>explotación<br>correspondientes a la<br>fecha de presentación<br>indicada|N|ArrayIdsMaquinasEle<br>ctronicasType|--|



48 

|arrayErrores|Si la información enviada<br>no supera las<br>validaciones de negocio,<br>en este array se detallan<br>los errores detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|---|---|---|---|---|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



**<mark><arrayIdsFechasMaquinasElectronicas></mark>** <mark>es un array de elementos</mark> **<mark>idFechaMaquina</mark>** <mark>que son del tipo</mark> **<mark>IdMaquinaElectronicaSimpleType</mark>** 

###### **<u>IdFechaMaquinaType</u>** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|idMaquina|Identificador de la máquina<br>electrónica|S|IdMaquinaElectronicaSimple<br>Type|--|
|fecha|Fecha de la primer<br>presentación aún pendiente<br>de ser informada|S|date|--|



#### **2.4.6.3 Validaciones del Negocio** 

##### **<mark><consultarIdsMEPendientesRequest>…</consultarIdsMEPendientesRequest></mark>** 

##### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|||El punto de explotación deberá||
|nroPuntoExplotacion|6001|estar dado de alta en el sistema|Rechaza|
|||JAzA para la CUIT representada||



#### **2.4.7 Consultar Resumen Diario - Otros (consultarResumenDiaOtros)** 

Mediante este método se podrá consultar la información enviada sobre partidas de bingo y cajas consolidadas de bingo y mesas vivas para una fecha de presentación en particular. Si la fecha de presentación no es enviada en el requeriemiento, el método devolverá el último resumen de información registrada en las bases del organismo. 

49 

#### **2.4.7.1 Mensaje de Solicitud** 

##### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> 

<soapenv:Header/> <soapenv:Body> <jaz:consultarResumenDiaOtrosRequest> <authRequest> <token> **string** </token> <sign> **string** </sign> <cuitRepresentada> **CuitSimpleType** </cuitRepresentada> </authRequest> <nroPuntoExplotacion> **short** </nroPuntoExplotacion> 

<fechaPresentacion> **date** </fechaPresentacion> 

</jaz:consultarResumenDiaOtrosRequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><consultarResumenDiaOtrosRequest></mark>** <mark>es del tipo</mark> 

**<mark>ConsultarResumenDiaOtrosRequestType.</mark>** <mark>Permite indentificar el punto de explotación y fecha a consultar.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del emisor<br>del request|S|AuthRequestType|--|
|nroPuntoExplotacion|Número identificador del<br>Punto de Explotación que<br>se está informando|S|short|5|
|fechaPresentacion|Fecha de lapresentación|N|date|--|



#### **2.4.7.2 Mensaje de Respuesta** 

##### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Body> <jaz:consultarResumenDiaOtrosResponse> <consultarResumenDiaOtrosReturn> <arrayDetallePartidasBingo> <detallePartidaBingo> <nroPartida> **EnteroPositivoSimpleType** </nroPartida> 

50 

<fechaHoraInicio> **dateTime** </fechaHoraInicio> <valorCarton> **ImporteNoNegativoSimpleType** </valorCarton> <nroSerie> **EnteroPositivoSimpleType** </nroSerie> <cantidadCartonesSerie> **EnteroPositivoSimpleType** </cantidadCartonesSerie> <cantidadCartonesVendidos> **EnteroNoNegativoSimpleType** </cantidadCartonesVendidos> <nroPrimerCartonVendido> **EnteroNoNegativoSimpleType** </nroPrimerCartonVendido> <nroUltimoCartonVendido> **EnteroNoNegativoSimpleType** </nroUltimoCartonVendido> <totalPremiosPagados> **ImporteNoNegativoSimpleType** </totalPremiosPagados> </detallePartidaBingo> </arrayDetallePartidasBingo> <arrayCajasConsolidadaMesasVivas> <cajaConsolidadaMesasVivas> <tipoMesa>1</tipoMesa> <cantidadMesas>1</cantidadMesas> <efectivoApertura> **ImporteNoNegativoSimpleType** </efectivoApertura> <efectivoCierre> **ImporteNoNegativoSimpleType** </efectivoCierre> <importeEqFichasApertura> **ImporteNoNegativoSimpleType** </importeEqFichasApertura> <importeEqFichasCierre> **ImporteNoNegativoSimpleType** </importeEqFichasCierre> <totalRetiros> **ImporteNoNegativoSimpleType** </totalRetiros> <totalReposiciones> **ImporteNoNegativoSimpleType** </totalReposiciones> <totalRetirosEqFichas> **ImporteNoNegativoSimpleType** </totalRetirosEqFichas> <totalReposicionesEqFichas> **ImporteNoNegativoSimpleType** </totalReposicionesEqFichas> <totalVentas> **ImporteNoNegativoSimpleType** </totalVentas> <totalPagos> **ImporteNoNegativoSimpleType** </totalPagos> <diferenciaCaja> **ImporteSimpleType** </diferenciaCaja> <totalEqTicketsFondPromOtorg> **ImporteNoNegativoSimpleType** </totalEqTicketsFondPromOtorg> <totalEqTicketsFondPromRecup> **ImporteNoNegativoSimpleType** </totalEqTicketsFondPromRecup> </cajaConsolidadaMesasVivas> </arrayCajasConsolidadaMesasVivas> <cajaConsolidadaBingos> <efectivoApertura> **ImporteNoNegativoSimpleType** </efectivoApertura> 

51 

<efectivoCierre> **ImporteNoNegativoSimpleType** </efectivoCierre> <totalVentas> **ImporteNoNegativoSimpleType** </totalVentas> <totalPagos> **ImporteNoNegativoSimpleType** </totalPagos> <diferenciaCaja> **ImporteSimpleType** </diferenciaCaja> </cajaConsolidadaBingos> <arrayErrores> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarResumenDiaOtrosReturn> </jaz:consultarResumenDiaOtrosResponse> </soapenv:Body> </soapenv:Envelope> 

Donde: 

##### **<mark><consultarResumenDiaOtrosReturn> es del tipo ConsultarResumenDiaOtrosReturnType</mark>** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|arrayDetallePartidasBin<br>go|Lista de detalles de<br>partidas de bingo|N|ArrayDetallePartidas<br>BingoType|--|
|arrayCajasConsolidadaM<br>esasVivas|Lista de detalles de<br>mesas vivas|N|ArrayCajasConsolida<br>daMesasVivasType|--|
|cajaConsolidadaBingos|Caja consolidada de<br>bingo|N|CajaConsolidadaBing<br>oType|--|
|arrayErrores|Si la información enviada<br>no supera las<br>validaciones de negocio,<br>en este array se detallan<br>los errores detectados|N|ArrayCodigosDescrip<br>cionesType|--|
|arrayErroresFormato|Si el request presenta<br>errores de formato (tags<br>inválidos, sin cerrar,<br>datos que no<br>corresponden al tipo de<br>dato del elemento, etc),<br>en este array se detallan<br>dichos errores|N|ArrayCodigosDescrip<br>cionesStringType|--|



**<mark><arrayDetallePartidasBingo></mark>** <mark>es un array de elementos</mark> **<mark><detallePartidaBingo></mark>** <mark>, que son de tipo</mark> **<mark>DetallePartidaBingoType</mark>** 

52 

###### **<u>DetallePartidaBingoType</u>** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|nroPartida|Número departida|S|EnteroPositivoSimpleType|9|
|fechaHoraInicio|Fecha-hora de inicio de la<br>partida|S|dateTime|--|
|valorCarton|Valor del cartón|S|ImporteNoNegativoSimpleType|--|
|nroSerie|Número de serie|N|EnteroPositivoSimpleType|4|
|cantidadCartonesSer<br>ie|Cantidad de cartones en la<br>serie|S|EnteroNoNegativoSimpleType|6|
|cantidadCartonesVe<br>ndidos|Cantidad de cartones<br>vendidos|S|EnteroNoNegativoSimpleType|6|
|nroPrimerCartonVen<br>dido|Número del primer cartón<br>vendido|S|EnteroNoNegativoSimpleType|6|
|nroUltimoCartonVen<br>dido|Número del último cartón<br>vendido|S|EnteroNoNegativoSimpleType|6|
|totalPremiosPagados|Total depremiospagados|S|ImporteNoNegativoSimpleType|--|



###### **<mark><arrayCajasConsolidadaMesasViva></mark>** <mark>es un array de elementos</mark> **<mark><cajaConsolidadaMesasVivas></mark>** <u><mark>, que son de tipo</mark></u> **<mark>CajaConsolidadaMesasVivasType</mark>** 

###### **<u>CajaConsolidadaMesasVivasType</u>** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|tipoMesa|Código identificador del<br>tipo de mesa|S|short|4|
|cantidadMesas|Cantidad de mesas del tipo<br>indicado|S|short|4|
|efectivoApertura|Efectivo en el momento de<br>apertura|S|ImporteNoNegativoSimpleType|--|
|efectivoCierre|Efectivo en el momento de<br>cierre|S|ImporteNoNegativoSimpleType|--|
|importeEqFichasApe<br>rtura|Importe equivalente fichas<br>apertura|S|ImporteNoNegativoSimpleType|--|
|importeEqFichasCier<br>re|Importe equivalente fichas<br>cierre|S|ImporteNoNegativoSimpleType|--|
|totalRetiros|Total de retiros|S|ImporteNoNegativoSimpleType|--|
|totalReposiciones|Total de reposiciones|S|ImporteNoNegativoSimpleType|--|
|totalRetirosEqFichas|Total de retiros equivalente<br>fichas|S|ImporteNoNegativoSimpleType|--|
|totalReposicionesEq<br>Fichas|Total de reposiciones<br>equivalente fichas|S|ImporteNoNegativoSimpleType|--|
|totalVentas|Total de ventas|S|ImporteNoNegativoSimpleType|--|
|totalPagos|Total depagos|S|ImporteNoNegativoSimpleType|--|
|diferenciaCaja|Diferencia de caja (puede<br>ser positiva o negativa)|S|ImporteSimpleType|--|
|totalEqTicketsFondP<br>romOtorg|Total equivalente tickets<br>fondos promocionales<br>otorgados|S|ImporteNoNegativoSimpleType|--|
|totalEqTicketsFondP<br>romRecup|Total equivalente tickets<br>fondos promocionales<br>recuperados|S|ImporteNoNegativoSimpleType|--|



###### **<mark><cajaConsolidadaBingos></mark>** <mark>es de tipo</mark> **<mark>CajaConsolidadaBingosType</mark>** 

53 

###### **<u>CajaConsolidadaBingosType</u>** 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|efectivoApertura|Efectivo en el momento de<br>apertura|S|ImporteNoNegativoSimpleType|--|
|efectivoCierre|Efectivo en el momento de<br>cierre|S|ImporteNoNegativoSimpleType|--|
|totalVentas|Total de ventas|S|ImporteNoNegativoSimpleType|--|
|totalPagos|Total depagos|S|ImporteNoNegativoSimpleType|--|
|diferenciaCaja|Diferencia de caja (puede<br>ser positiva o negativa)|S|ImporteSimpleType|--|



#### **2.4.7.3 Validaciones del Negocio** 

##### **<mark><consultarResumenDiaOtrosRequest>…</consultarResumenDiaOtrosRequest></mark>** 

**Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|fechaPresentacion|4001|La fecha de presentación no<br>puede ser superior a la fecha<br>actual|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion|4002|El punto de explotación deberá<br>estar dado de alta en el sistema<br>JAzA para la CUIT representada|Rechaza|
|cuitRepresentada,<br>nroPuntoExplotacion,|4003|Deberá existir al menos una<br>presentación para el punto de|Rechaza|
|fechaPresentacion||explotación en la fecha buscada||



#### **2.4.7.4 Ejemplos** 

##### **Ejemplo 1: Se realiza una consulta para un determinado punto de explotación y el mismo no registra informes para la fecha indicada.** 

Request: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:consultarResumenDiaOtrosRequest> <authRequest> <token>xxxx</token> <sign>xxxxx</sign> <cuitRepresentada>30000000001</cuitRepresentada> </authRequest> <nroPuntoExplotacion>3</nroPuntoExplotacion> <fechaPresentacion>2014-12-19</fechaPresentacion> </jaz:consultarResumenDiaOtrosRequest> </soapenv:Body> </soapenv:Envelope> 

54 

Response: <S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:consultarResumenDiaOtrosResponse xmlns:ns2="http://ar.gob.afip.wsjaza/JAZAService/"> <consultarResumenDiaOtrosReturn> <arrayErrores> <codigoDescripcion> <codigo>4003</codigo> <descripcion>No hay datos informados para el punto de explotación 3 correspondientes a la fecha 22/12/2014</descripcion> </codigoDescripcion> </arrayErrores> </consultarResumenDiaOtrosReturn> </ns2:consultarResumenDiaOtrosResponse> </s:Body> </s:Envelope> 

**Ejemplo 2: Se realiza una consulta para un determinado punto de explotación y el mismo tiene registrado que no se realizaron operaciones en la fecha indicada. Es decir, para dicha fecha se informó que no existían operaciones de bingo y de mesas vivas.** 

**Se obtiene como respuesta:** <consultarResumenDiaOtrosReturn/> **vacío (sin operaciones)** 

Request: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:consultarResumenDiaOtrosRequest> <authRequest> <token>xxxx</token> <sign>xxxxx</sign> <cuitRepresentada>30000000001</cuitRepresentada> </authRequest> <nroPuntoExplotacion>3</nroPuntoExplotacion> <fechaPresentacion>2014-12-20</fechaPresentacion> </jaz:consultarResumenDiaOtrosRequest> </soapenv:Body> </soapenv:Envelope> 

Response: 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:consultarResumenDiaOtrosResponse xmlns:ns2="http://ar.gob.afip.wsjaza/JAZAService/"> <consultarResumenDiaOtrosReturn/> </ns2:consultarResumenDiaOtrosResponse> </s:Body> </s:Envelope> 

55 

##### **Ejemplo 3: Se realiza una consulta para un determinado punto de explotación y el mismo registra informe de operaciones para bingos y no registra informe de operaciones de mesas vivas.** 

Request: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:consultarResumenDiaOtrosRequest> <authRequest> <token>xxxxx</token> <sign>xxxxxx</sign> <cuitRepresentada>30000000001</cuitRepresentada> </authRequest> <nroPuntoExplotacion>1</nroPuntoExplotacion> <fechaPresentacion>2014-03-23</fechaPresentacion> </jaz:consultarResumenDiaOtrosRequest> </soapenv:Body> </soapenv:Envelope> 

Response: 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:consultarResumenDiaOtrosResponse xmlns:ns2="http://ar.gob.afip.wsjaza/JAZAService/"> <consultarResumenDiaOtrosReturn> <arrayDetallePartidasBingo> <detallePartidaBingo> <nroPartida>3</nroPartida> <fechaHoraInicio>2014-03-11T12:00:00.000-03:00</fechaHoraInicio> <valorCarton>5</valorCarton> <cantidadCartonesSerie>100</cantidadCartonesSerie> <cantidadCartonesVendidos>10</cantidadCartonesVendidos> <nroPrimerCartonVendido>88</nroPrimerCartonVendido> <nroUltimoCartonVendido>98</nroUltimoCartonVendido> <totalPremiosPagados>1300</totalPremiosPagados> </detallePartidaBingo> <detallePartidaBingo> <nroPartida>1</nroPartida> <fechaHoraInicio>2014-03-12T12:00:00.000-03:00</fechaHoraInicio> <valorCarton>5</valorCarton> <cantidadCartonesSerie>100</cantidadCartonesSerie> <cantidadCartonesVendidos>10</cantidadCartonesVendidos> <nroPrimerCartonVendido>88</nroPrimerCartonVendido> <nroUltimoCartonVendido>98</nroUltimoCartonVendido> <totalPremiosPagados>1400</totalPremiosPagados> </detallePartidaBingo> <detallePartidaBingo> <nroPartida>2</nroPartida> <fechaHoraInicio>2014-03-10T12:00:00.000-03:00</fechaHoraInicio> <valorCarton>5</valorCarton> 

56 

<cantidadCartonesSerie>100</cantidadCartonesSerie> <cantidadCartonesVendidos>10</cantidadCartonesVendidos> <nroPrimerCartonVendido>88</nroPrimerCartonVendido> <nroUltimoCartonVendido>98</nroUltimoCartonVendido> <totalPremiosPagados>1200</totalPremiosPagados> </detallePartidaBingo> </arrayDetallePartidasBingo> </consultarResumenDiaOtrosReturn> </ns2:consultarResumenDiaOtrosResponse> </S:Body> </S:Envelope> 

**Ejemplo 4: Se realiza una consulta para un determinado punto de explotación y el mismo registra informe de operaciones para bingos y para mesas vivas.** 

Request: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:consultarResumenDiaOtrosRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>30000000009</cuitRepresentada> </authRequest> <nroPuntoExplotacion>1</nroPuntoExplotacion> <fechaPresentacion>2014-03-29</fechaPresentacion> </jaz:consultarResumenDiaOtrosRequest> </soapenv:Body> </soapenv:Envelope> 

Response: 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:consultarResumenDiaOtrosResponse xmlns:ns2="http://ar.gob.afip.wsjaza/JAZAService/"> <consultarResumenDiaOtrosReturn> <arrayDetallePartidasBingo> <detallePartidaBingo> <nroPartida>12</nroPartida> <fechaHoraInicio>2014-12-10T12:00:00.000-03:00 </fechaHoraInicio> <valorCarton>5</valorCarton> <cantidadCartonesSerie>100</cantidadCartonesSerie> <cantidadCartonesVendidos>10</cantidadCartonesVendidos> <nroPrimerCartonVendido>88</nroPrimerCartonVendido> <nroUltimoCartonVendido>98</nroUltimoCartonVendido> <totalPremiosPagados>100</totalPremiosPagados> </detallePartidaBingo> </arrayDetallePartidasBingo> <arrayCajasConsolidadaMesasVivas> <cajaConsolidadaMesasVivas> 

57 

<tipoMesa>1</tipoMesa> <cantidadMesas>10</cantidadMesas> <efectivoApertura>1000</efectivoApertura> <efectivoCierre>8000</efectivoCierre> <importeEqFichasApertura>2000</importeEqFichasApertura> <importeEqFichasCierre>9000</importeEqFichasCierre> <totalRetiros>3000</totalRetiros> <totalReposiciones>4000</totalReposiciones> <totalRetirosEqFichas>0</totalRetirosEqFichas> <totalReposicionesEqFichas>7000</totalReposicionesEqFichas> <totalVentas>5000</totalVentas> <totalPagos>6000</totalPagos> <diferenciaCaja>100</diferenciaCaja> <totalEqTicketsFondPromOtorg>200 </totalEqTicketsFondPromOtorg> <totalEqTicketsFondPromRecup>300 </totalEqTicketsFondPromRecup> </cajaConsolidadaMesasVivas> </arrayCajasConsolidadaMesasVivas> <cajaConsolidadaBingos> <efectivoApertura>1000</efectivoApertura> <efectivoCierre>1001</efectivoCierre> <totalVentas>2</totalVentas> <totalPagos>1</totalPagos> <diferenciaCaja>0</diferenciaCaja> </cajaConsolidadaBingos> </consultarResumenDiaOtrosReturn> </ns2:consultarResumenDiaOtrosResponse> </S:Body> </S:Envelope> 

#### **2.4.8 Informar Máquinas Electrónicas por Lote (informarLoteME)** 

Mediante este método se podrá enivar un lote de máquinas electróncias para ser agregadas, modificadas o eliminadas de las bases del Organismo. El lote enviado quedará pendiente de procesamiento por parte del Organismo. Para conocer el estado de procesamiento del lote (pendiente de procesamiento, procesado correctamente, procesado con errores de validación) se deberá hacer una consulta empleando el método <u>consultarLoteME</u> de este web service. 

#### **2.4.8.1 Mensaje de Solicitud** 

##### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> 

58 

<jaz:informarLoteMERequest> <authRequest> <token>string</token> <sign>string</sign> <cuitRepresentada>CuitSimpleType</cuitRepresentada> </authRequest> <ptoExplotacion>PuntoExplotacionSimpleType</ptoExplotacion> <arrayME> <me> <oper>Codigo1SimpleType</oper> <uid>Descripcion30SimpleType</uid> <codTipoMaquina>CodTipoMaquinaSimpleType</codTipoMaquina> <codMarca>CodMarcaSimpleType</codMarca> <descTipoMarca>Descripcion50SimpleType</descTipoMarca> <codModelo>Codigo4SimpleType</codModelo> <descModelo>Descripcion50SimpleType</descModelo> <codJuego>Codigo4SimpleType</codJuego> <descJuego>Descripcion50SimpleType</descJuego> <nroSerie>Descripcion20SimpleType</nroSerie> <software>Descripcion50SimpleType</software> <multipuesto>Descripcion50SimpleType</multipuesto> <particOArrend>SiNoSimpleType</particOArrend> <cuitArrend>CuitSimpleType</cuitArrend> <codTipoComision>Codigo1SimpleType</codTipoComision> <porcComision>PorcentajeComisionSimpleType</porcComision> <cannonComision>CannonComisionSimpleType</cannonComision> <observComision>ObservacionSimpleType</observComision> <fecIniOp>date</fecIniOp> <codBaja>CodBajaSimpleType</codBaja> <descBaja>Descripcion30SimpleType</descBaja> <fechaBaja>date</fechaBaja> </me> </arrayME> </jaz:informarLoteMERequest> </soapenv:Body> </soapenv:Envelope> 

Donde: 

**<mark><informarLoteMERequest></mark>** <mark>es del tipo</mark> **<mark>InformarLoteMERequestType.</mark>** <mark>Permite informar un lote de Máquinas Electrónicas, ya sea para alta, baja o modificación de las mismas.</mark> 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
||Información de||||
|authRequest|autenticación del emisor<br>del request|S|AuthRequestType|--|



59 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|ptoExplotacion|Número identificador del<br>Punto de Explotación que<br>se está informando|S|short|5|
|arrayME|Listado de máquinas<br>electrónicas|S|ArrayMEType|--|



#### **2.4.8.2 Mensaje de Respuesta** 

##### **Esquema** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> 

<S:Body> <ns2:infromarLoteMEResponse xmlns:ns2="http://ar.gob.afip.wsjaza/JAZAService/"> <nroLote>long</nroLote> <resultado> ResultadoSimpleType</resultado> <arrayErrores> <codigoDescripcion> <codigo> **short** </codigo> <descripcion> **string** </descripcion> </codigoDescripcion> </arrayErrores> <arrayErroresFormato> <codigoDescripcionString> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </codigoDescripcionString> </arrayErroresFormato> </ns2:infromarLoteMEResponse> </S:Body> </S:Envelope> 

Donde: 

##### **<mark><infromarLoteMEResponse> es del tipo InfromarLoteMEResponseType</mark>** 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|nroLote|Nro. de lote generado|S|long|10|
|resultado|Indica si la<br>información provista<br>fue aceptada<br>(quedando pendiente<br>de procesamiento), o<br>bien presenta errores.|S|ResultadoSimpleTy<br>pe|--|



60 

|arrayErrores|Si la información<br>enviada no supera las<br>validaciones de<br>negocio, en este array<br>se detallan los errores<br>detectados|N|ArrayCodigosDescri<br>pcionesType|--|
|---|---|---|---|---|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescri<br>pcionesStringType|--|



#### **2.4.8.3 Validaciones del Negocio** 

##### **<mark>< informarLoteMERequest >…</ informarLoteMERequest ></mark>** 

**Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|oper|8000|El campo‘oper’es inválido.|Rechaza|
|ptoExplotacion|9998|El punto de explotación no existe<br>para la cuit informada|Rechaza|
|Campos del XML de<br>request, de acuerdo al<br>tipo de operación|8001|Para una operación de<br>[alta/baja/modificación] el<br>campo [nombre del campo] no<br>puede ser nulo.|Rechaza|



#### **2.4.8.4 Ejemplos** 

**Ejemplo 1: Se realiza el alta de una máquina electrónica.** 

Request: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:informarLoteMERequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>30503632094</cuitRepresentada> </authRequest> <ptoExplotacion>1</ptoExplotacion> <arrayME> <me> <oper>1</oper> 

61 

<uid>AM954</uid> <codTipoMaquina>1</codTipoMaquina> <codMarca>999</codMarca> <descTipoMarca>Descrip Tipo Marca</descTipoMarca> <codModelo>9999</codModelo> <descModelo>Descripción Modelo</descModelo> <codJuego>9999</codJuego> <descJuego>Pac Man</descJuego> <nroSerie>1234</nroSerie> <software>Microsoft Windows</software> <multipuesto>N</multipuesto> <particOArrend>N</particOArrend> <fecIniOp>2015-01-02</fecIniOp> </me> </arrayME> </jaz:informarLoteMERequest> </soapenv:Body> </soapenv:Envelope> 

Response: 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:informarLoteMEResponse xmlns:ns2="http://ar.gob.afip.wsjaza/JAZAService/"> <nroLote>922</nroLote> <resultado>A</resultado> </ns2:informarLoteMEResponse> </S:Body> </S:Envelope> 

El alta quedó registrada satisfactoriamente, quedando pendiente de procesamiento. Se generó un lote con el nro. 922. 

##### **Ejemplo 2: Se modifica la máquina electrónica dado de alta en el ejemplo anterior, cambiando el campo codMarca = 2 y el campo codModelo = 3, y eliminando los campos descTipoMarca y descModelo.** 

Request: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:informarLoteMERequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>30503632094</cuitRepresentada> </authRequest> <ptoExplotacion>1</ptoExplotacion> <arrayME> <me> <oper>3</oper> 

62 

<uid>AM954</uid> <codTipoMaquina>1</codTipoMaquina> <codMarca>2</codMarca> <codModelo>3</codModelo> <codJuego>9999</codJuego> <descJuego>Pac Man</descJuego> <nroSerie>1234</nroSerie> <software>Microsoft Windows</software> <multipuesto>N</multipuesto> <particOArrend>N</particOArrend> <fecIniOp>2015-01-02</fecIniOp> </me> </arrayME> </jaz:informarLoteMERequest> </soapenv:Body> </soapenv:Envelope> 

Response: <S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:informarLoteMEResponse xmlns:ns2="http://ar.gob.afip.wsjaza/JAZAService/"> <nroLote>923</nroLote> <resultado>A</resultado> </ns2:informarLoteMEResponse> </S:Body> </S:Envelope> 

La modificación quedó registrada satisfactoriamente, quedando pendiente de procesamiento. Se generó un lote con el nro. 923. 

**Ejemplo 3: Se da de baja la máquina electrónica del ejemplo anterior.** 

Request: <soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:informarLoteMERequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>30503632094</cuitRepresentada> </authRequest> <ptoExplotacion>1</ptoExplotacion> <arrayME> <me> <oper>2</oper> <uid>AM954</uid> <codBaja>2</codBaja> <fechaBaja>2015-01-02</fechaBaja> </me> 

63 

</arrayME> </jaz:informarLoteMERequest> </soapenv:Body> </soapenv:Envelope 

Response: 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:informarLoteMEResponse xmlns:ns2="http://ar.gob.afip.wsjaza/JAZAService/"> <nroLote>925</nroLote> <resultado>A</resultado> </ns2:informarLoteMEResponse> </S:Body> </S:Envelope> 

La baja quedó registrada satisfactoriamente, quedando pendiente de procesamiento. Se generó un lote con el nro. 925. 

#### **2.4.9 Consultar Lotes de Máquinas Electrónicas (consultarLoteME)** 

Mediante este método se podrá consultar lotes de máquinas electrónicas enviados al Organismo. La consulta emplea filtros de búsqueda. 

#### **2.4.9.1 Mensaje de Solicitud** 

##### **Esquema** 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:consultarLoteMERequest> <authRequest> <token>string</token> <sign>string</sign> <cuitRepresentada>CuitSimpleType</cuitRepresentada> </authRequest> <ptoExplotacion>PuntoExplotacionSimpleType</ptoExplotacion> <nroLoteDesde>NumeroLoteSimpleType</nroLoteDesde> <nroLoteHasta>NumeroLoteSimpleType</nroLoteHasta> <fechaDesde>date</fechaDesde> <fechaHasta>date</fechaHasta> </jaz:consultarLoteMERequest> </soapenv:Body> </soapenv:Envelope 

64 

Donde: 

**<mark><consultarLoteMERequest></mark>** <mark>es del tipo</mark> **<mark>ConsultarLoteMEType.</mark>** <mark>Permite filtrar la consulta de lotes.</mark> 

|**Campo / Grupo**|**Descripción**|**Obli**<br>**g.**|**Tipo**|**Longitu**<br>**d**<br>**(máx)**|
|---|---|---|---|---|
|authRequest|Información de<br>autenticación del<br>emisor del request|S|AuthRequestType|--|
|ptoExplotacion|Número identificador<br>del Punto de<br>Explotación que se está<br>informando|S|PuntoExplotacionS<br>impleType|5|
|nroLoteDesde|Nro. de lote desde el<br>cual se quiere consultar|N|NumeroLoteSimpl<br>eType|--|
|nroLoteHasta|Nro. de lote hasta el<br>cual se quiere consultar|N|NumeroLoteSimpl<br>eType|--|
|fechaDesde|Fecha a partir de la<br>cual se enviaron lotes<br>al Organismo.|N|date|---|
|fechaHasta|Fecha hasta la cual se<br>enviaron lotes al<br>Organismo.|N|date|---|



#### **2.4.9.2 Mensaje de Respuesta** 

##### **Esquema** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> 

<S:Body> 

<ns2:consultarLoteMEResponse xmlns:ns2="http://ar.gob.afip.wsjaza/JAZAService/"> 

<resultado>ResultadoSimpleType</resultado> 

<arrayErrores>ArrayCodigosDescripcionesType</arrayErrores> 

<arrayErroresFormato>ArrayCodigosDescripcionesStringType 

</arrayErroresFormato> 

<arrayLotesME>ArrayLotesMEType</arrayLotesME> 

</ns2:consultarLoteMEResponse> </S:Body> </S:Envelope> 

Donde: 

|**<consultarLoteMEResponse > es del tipo ConsultarLoteMEResponseType **|
|---|



|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|resultado|Indica si la<br>información provista<br>fue aceptada o<br>presenta errores|S|ResultadoSimpleTy<br>pe|--|



65 

|arrayErrores|Si la información<br>enviada no supera las<br>validaciones de<br>negocio, en este array<br>se detallan los errores<br>detectados|N|ArrayCodigosDescri<br>pcionesType|--|
|---|---|---|---|---|
|arrayErroresFormato|Si el request presenta<br>errores de formato<br>(tags inválidos, sin<br>cerrar, datos que no<br>corresponden al tipo<br>de dato del elemento,<br>etc), en este array se<br>detallan dichos errores|N|ArrayCodigosDescri<br>pcionesStringType|--|
|arrayLotesME|Array de lotes<br>consultados.|N|ArrayLotesMEType||



**Nota:** el sistema devuelve, como máximo, 20 lotes para el filtro aplicado. 

#### **2.4.9.3 Validaciones del Negocio** 

##### **<mark><consultarLoteMERequest>…</consultarLoteMERequest></mark>** 

##### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación**|**NO es**<br>**superada**|
|---|---|---|---|
|cuitRepresentada,<br>nroPuntoExplotacion|9002|El punto de explotación deberá<br>estar dado de alta en el sistema<br>JAzA para la CUIT representada|Rechaza|
|nroLoteDesde|9009|El valor del campo<br>'nroLoteDesde' no puede ser<br>superior al del campo<br>'nroLoteHasta'|Rechaza|
|fechaDesde|9010|El valor del campo 'fechaDesde'<br>no puede ser superior a la fecha<br>actual|Rechaza|
|fhH|9011|El valor del campo 'fechaHasta'<br>no puede ser superior a la fecha<br>actual|Rechaza|
|ecaasta|9012|El valor del campo 'fechaHasta'<br>no puede ser inferior al del<br>campo'fechaDesde'|Rechaza|
|fechaDesde y fechaHasta|9013|El rango de fechas no puede<br>superar los 30 días|Rechaza|



66 

#### **2.4.9.4 Ejemplos** 

**Ejemplo 1: Se consulta un rango de lotes que va desde el nro. de lote 491 al 493 .** 

Request: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:consultarLoteMERequest> <authRequest> <token>T</token> <sign>S</sign> <cuitRepresentada>30503632094</cuitRepresentada> </authRequest> <ptoExplotacion>1</ptoExplotacion> <nroLoteDesde>491</nroLoteDesde> <nroLoteHasta>493</nroLoteHasta> </jaz:consultarLoteMERequest> </soapenv:Body> </soapenv:Envelope> 

Response: <S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:consultarLoteMEResponse xmlns:ns2="http://ar.gob.afip.wsjaza/JAZAService/"> <resultado>A</resultado> <arrayLotesME> < **loteME** > <nroLote>491</nroLote> <estado>ER</estado> <fechaEnvio>2015-01-05-03:00</fechaEnvio> <origen>OL</origen> <observaciones>No se Registraron operaciones. Cant. operaciones rechazadas: 1</observaciones> <arrayErrores> <errorME> <nroLinea>1</nroLinea> <erroresLinea> <errorLineaME> <codError>130</codError> <descError>Si informó N en el campo que indica si es Máquina en participación o arrendada, no debe enviar los datos relacionados al arrendamiento</descError> </errorLineaME> </erroresLinea> </errorME> </arrayErrores> </loteME> <loteME> <nroLote>492</nroLote> <estado>TE</estado> 

67 

<fechaEnvio>2015-01-05-03:00</fechaEnvio> <origen>OL</origen> <observaciones>Cant. operaciones registradas: 1</observaciones> </loteME> <loteME> <nroLote>493</nroLote> <estado>TE</estado> <fechaEnvio>2015-01-05-03:00</fechaEnvio> <origen>OL</origen> <observaciones>Cant. operaciones registradas: 1</observaciones> </loteME> </arrayLotesME> </ns2:consultarLoteMEResponse> </S:Body> </S:Envelope> 

Como se puede observar: 

- El lote nro. 491 tuvo un error de validación en la línea 1. 

- El lote nro. 492 no tuvo error alguno y fue procesado satisfactoriamente. 

- El lote nro. 493 no tuvo error alguno y fue procesado satisfactoriamente. 

**Ejemplo 2: Se consultan lotes que se enviaron entre los días 10/09/2014 y 16/09/2014, y cuyo nro. de lote es mayor o igual a 921.** 

Request: 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaz="http://ar.gob.afip.wsjaza/JAZAService/"> <soapenv:Header/> <soapenv:Body> <jaz:consultarLoteMERequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>30503632094</cuitRepresentada> </authRequest> <ptoExplotacion>1</ptoExplotacion> <nroLoteDesde>921</nroLoteDesde> <fechaDesde>2014-09-10</fechaDesde> <fechaHasta>2014-09-16</fechaHasta> </jaz:consultarLoteMERequest> </soapenv:Body> </soapenv:Envelope> 

Response: 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:consultarLoteMEResponse xmlns:ns2="http://ar.gob.afip.wsjaza/JAZAService/"> <resultado>A</resultado> <arrayLotesME> <loteME> <nroLote>921</nroLote> 

68 

<estado>ER</estado> <fechaEnvio>2015-06-23-03:00</fechaEnvio> <origen>WS</origen> <observaciones>No se Registraron operaciones. Cant. operaciones rechazadas: 1</observaciones> <arrayErrores> <errorME> <nroLinea>1</nroLinea> <erroresLinea> <errorLineaME> <codError>301</codError> <descError>No existe una maquina informada con el UID que desea modificar</descError> </errorLineaME> </erroresLinea> </errorME> </arrayErrores> </loteME> <loteME> <nroLote>922</nroLote> <estado>TE</estado> <fechaEnvio>2015-06-23-03:00</fechaEnvio> <origen>WS</origen> <observaciones>Cant. operaciones registradas: 1</observaciones> </loteME> <loteME> <nroLote>925</nroLote> <estado>TE</estado> <fechaEnvio>2015-06-23-03:00</fechaEnvio> <origen>WS</origen> <observaciones>Cant. operaciones registradas: 1</observaciones> </loteME> </arrayLotesME> </ns2:consultarLoteMEResponse> </S:Body> </S:Envelope> 

Como se puede observar: 

- El lote nro. 921 tuvo un error de validación en la línea 1. 

- El lote nro. 922 no tuvo error alguno y fue procesado satisfactoriamente. 

- El lote nro. 925 no tuvo error alguno y fue procesado satisfactoriamente. 

#### **2.4.10 Dummy** 

Permite verificar el funcionamiento del presente WS. 

#### **2.4.10.1 Mensaje de Solicitud** 

##### **Esquema** 

69 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"> <soapenv:Header/> <soapenv:Body/> </soapenv:Envelope> 

#### **2.4.10.2  Mensaje de Respuesta** 

Retorna el resultado de la verificación de los elementos principales de infraestructura del servicio. 

##### **Esquema** 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:dummyResponse xmlns:ns2="http://ar.gob.afip.wsjaza/WSJAZAService/"> <dummyReturn> <appserver> **string** </appserver> <authserver> **string** </authserver> <dbserver> **string** </dbserver> </dummyReturn> </ns2:dummyResponse> </S:Body> </S:Envelope> 

Donde: 

**<mark><dummyResponse></mark>** <mark>detalla el resultado de la validación, contiene los siguientes campos:</mark> 

##### **<u><dummyReturn></u>** 

|**Campo/Grupo**|**Detalle**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|appserver|Servidor de aplicaciones|S|string|
|authserver|Servidor de autenticación|S|string|
|Dbserver|Servidor de base de datos|S|string|



#### **2.4.10.3 Ejemplo** 

<u>Request:</u> 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"> <soapenv:Header/> <soapenv:Body/> </soapenv:Envelope> 

Response: 

70 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:jaza="http://ar.gob.afip.wsjaza/WSJAZAService/"> <soapenv:Header/> <soapenv:Body> <jaza:dummyResponse> <dummyReturn> <appserver> **OK** </appserver> <authserver> **OK** </authserver> <dbserver> **OK** </dbserver> </dummyReturn> </jaza:dummyResponse> </soapenv:Body> </soapenv:Envelope> 

71 

## **3 Definición de tipos de datos** 

### **_3.1 Simple Types_** 

|**Type**|**Tipo de dato**<br>**primitivo**|**Restricción**|
|---|---|---|
|EnteroNoNegativoSimpleType|int|Total máximo de dígitos: 9<br>Valor mínimo permitido: 0|
|EnteroPositivoSimpleType|int|Total máximo de dígitos: 9<br>Valor mínimo permitido: 1|
|ContadorSimpleType|long|Total máximo de dígitos: 18<br>Valor mínimo permitido: 0<br>Valor máximo permitido:<br>999999999999999999|
|CuitSimpleType|long|Valor entero con un total de<br>dígitos igual a: 11|
|IdMaquinaElectronicaSimpleType|string|Longitud: 1 a 50 caracteres|
|ImporteSimpleType|decimal|Total máximo de dígitos: 12 (10<br>enteros y 2 decimales).<br>Valor mínimo permitido:<br>-9999999999.99<br>Valor máximo permitido:<br>9999999999.99|
|ImporteNoNegativoSimpleType|decimal|Total máximo de dígitos: 12 (10<br>enteros y 2 decimales).<br>Valor mínimo permitido: 0<br>Valor máximo permitido:<br>9999999999.99|
|ResultadoSimpleType|string|Conjunto de valores permitidos:<br>{ 'A', 'R'}<br>A: Aceptado<br>R: Rechazado|
|SiNoSimpleType|string|Conjunto de valores permitidos:<br>{ 'S, 'N'}<br>S: Sí<br>N: No|
|EstadoMESimpleType|string|Conjunto de valores permitidos:<br>{OK, BA, ND}<br>OK: Máquina en condiciones de<br>responder la solicitud.<br>BA: Máquina dada de baja.<br>ND: Máquina no disponible.|



|**Type**|**Tipo de dato**<br>**primitivo**|**Restricción**|
|---|---|---|
|Codigo1SimpleType|int|Valor mínimo permitido: 1<br>Valor máximo permitido: 9|
|Codigo4SimpleType|int|Valor mínimo permitido: 1<br>Valor máximo permitido: 9999|
|Descripcion30SimpleType|string|Longitud: 1 a 30 caracteres|
|Descripcion50SimpleType|string|Longitud: 1 a 50 caracteres|
|Descripcion20SimpleType|string|Longitud: 1 a 20 caracteres|
|CodMarcaSimpleType|int|Valor mínimo permitido: 1<br>Valor máximo permitido: 999|
|CodTipoMaquinaSimpleType|int|Valor mínimo permitido: 1<br>Valor máximo permitido: 99|
|PorcentajeComisionSimpleType|decimal|Total máximo de dígitos: 5 (3<br>enteros y 2 decimales).<br>Valor mínimo permitido: 0.01<br>Valor máximo permitido: 999.99|
|CannonComisionSimpleType|decimal|Total máximo de dígitos: 5 (8<br>enteros y 2 decimales).<br>Valor mínimo permitido: 0.01<br>Valor máximo permitido:<br>99999999.99|
|ObservacionSimpleType|string|Longitud: 1 a 200 caracteres|



73 

|**Type**|**Tipo de dato**<br>**primitivo**|**Restricción**|
|---|---|---|
|CodBajaSimpleType|int|Valor mínimo permitido: 1<br>Valor máximo permitido: 99|
|CuitSimpleType|long|Valor mínimo: 9999999999<br>Valor máximo: 99999999999|
|NumeroLoteSimpleType|long|Valor mínimo: 0<br>Valor máximo: 999999999999|
|EstadoLoteSimpleType|string|Longitud: 2 caracteres|
|OrigenSimpleType|string|Longitud: 2 caracteres|
|ObservacionesLoteSimpleType|string|Longitud: 0 a 100 caracteres|
|DescripcionErrorMESimpleType|string|Longitud: 1 a 200 caracteres|
|PuntoExplotacionSimpleType|long|Valor mínimo: 1<br>Valor máximo: 999999999999|



### **_3.2 Complex Types (genéricos)_** 

**AuthRequestType** contiene la información referente a la autenticación 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|



74 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|cuitRepresentada|CUIT de la Entidad<br>Representada|S|CuitSimpleType|11|



##### **ArrayCodigosDescripcionesType** es un Array de <codigoDescripcion> del tipo CodigoDescripcionType 


![](images/juegosdeazar__documentos__Web_Service_JAZA_20240122_v1.0.5.pdf-0075-02.png)


##### **<u>CodigoDescripcionType</u>** 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|codigo|Código|S|short|5|
|descripción|Descripción|S|string|2000|



**ArrayCodigosDescripcionesStringType** es un Array de <codigoDescripcionString> que es del tipo CodigoDescripcionStringType 


![](images/juegosdeazar__documentos__Web_Service_JAZA_20240122_v1.0.5.pdf-0075-06.png)


##### **<u>CodigoDescripcionStringType</u>** 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|codigo|Código|S|string|100|
|descripción|Descripción|S|string|2000|



**GrupoContadoresMEType** es un Array de <me> que es del tipo METype 

75 


![](images/juegosdeazar__documentos__Web_Service_JAZA_20240122_v1.0.5.pdf-0076-00.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|juegosJugados|Cantidad de juegos|S|ContadorSimpleType|18|
|coinIn|Contador de coin-in|S|ContadorSimpleType|18|
|coinOut|Contador de coin-out|S|ContadorSimpleType|18|
|jackpot|Contador de jackpot|S|ContadorSimpleType|18|



##### **ArrayMEType** es un Array de <me> que es del tipo METype 


![](images/juegosdeazar__documentos__Web_Service_JAZA_20240122_v1.0.5.pdf-0076-03.png)


76 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|oper|Tipo de<br>operación sobre<br>la máquina<br>electrónica:<br>1- Alta de<br>máquina<br>electrónica:<br>2- Baja de<br>máquina<br>electrónica<br>3- Modificación<br>de máquina<br>electrónica|S|Codigo1SimpleType|
|uid|Identificador de<br>la máquina|S|Descripcion30SimpleType|
|codTipoMaquina|Tipo de<br>máquina|S (si oper = 1, 3)|CodTipoMaquinaSimpleType|
|codMarca|Código de<br>marca|S (si oper = 1, 3)|CodMarcaSimpleType|
|descTipoMarca|Descripción de<br>la marca (si el<br>código de tipo<br>de marca es<br>otro)|S (si oper = 1, 3 y<br>codMarca = 999)|Descripcion50SimpleType|
|codModelo|Código del<br>modelo|S (si oper = 1, 3)|Codigo4SimpleType|
|descModelo|Descripción del<br>modelo (si el<br>código de<br>modelo es otro)|S (si oper = 1, 3 y<br>codModelo =<br>9999)|Descripcion50SimpleType|
|codJuego|Código del<br>juego|S (si oper = 1, 3)|Codigo4SimpleType|
|descJuego|<br>Descripción del<br>juego (si el<br>código del<br>juego es otro)|S (si oper = 1, 3 y<br>codJuego = 9999)|Descripcion50SimpleType|
|nroSerie|Número de<br>serie|S (si oper = 1, 3)|Descripcion20SimpleType|
|software|Software<br>instalado|S (si oper = 1, 3)|Descripcion50SimpleType|
|multipuesto|Multipuesto|S (si oper=1, 3)|Descripcion50SimpleType|
|particOArrend|Participación o<br>arrendamiento|S (si oper = 1, 3)|SiNoSimpleType|
|cuitArrend|CUIT<br>arrendador|S (si oper = 1, 3 y<br>particOArrend =<br>S)|CuitSimpleType|
|codTipoComision|Código del tipo<br>de comisión|<br>S (si oper = 1, 3 y<br>particOArrend =<br>S)|Codigo1SimpleType|
|porcComision|Porcentaje de<br>comisión|<br>S (si oper = 1, 3 y<br>particOArrend =<br>S)|PorcentajeComisionSimpleTyp<br>e|
|cannonComision|Cannon de la<br>comisión|S (si oper = 1, 3 y<br>particOArrend=|CannonComisionSimpleType|



77 

|||S)||
|---|---|---|---|
|observComision|Observaciones<br>de la comisión|S (si oper = 1, 3 y<br>particOArrend =<br>S)|ObservacionSimpleType|
|fecIniOp|Fecha de inicio<br>de operación|S (si oper = 1, 3 y<br>particOArrend =<br>S)|date|
|codBaja|Código de baja|S (si op=2)|CodBajaSimpleType|
|descBaja|Descripción de<br>la baja (|S (si oper = 2 y<br>codBaja=99)|Descripcion30SimpleType|
|fechaBaja|Fecha de la<br>baja|S (si oper = 2)|date|



**ArrayLotesMEType** es un Array de <loteME> que es del tipo LoteMEType y que representa un lote consultado. 


![](images/juegosdeazar__documentos__Web_Service_JAZA_20240122_v1.0.5.pdf-0078-02.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|nroLote|Número de lote|S|NumeroLoteSimpleType|
|estado|Estado del proceso del<br>lote|S|EstadoLoteSimpleType|
|fechaEnvio|Fecha en la que se<br>envío el lote|S|date|
|origen|Canal por cual se<br>envío el lote:<br>- OL: On line<br>-WS: Web Service|S|OrigenSimpleType|
|observaciones|Observaciones<br>generadas como<br>resultado del<br>procesamiento del<br>lote.|S|ObservacionesLoteSimpleType|
|arrayErrores|Errores de validación<br>del lote|S|ArrayErroresMEType|



**ArrayErroresMEType** es un Array de <errorME> que es del tipo ErrorMEType y que representa los errores de invalidez generados como consecuencia del procesamiento de un lote en particular. 

78 


![](images/juegosdeazar__documentos__Web_Service_JAZA_20240122_v1.0.5.pdf-0079-00.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|nroLinea|Número de línea del<br>lote, la cual contiene el<br>error.|S|int|
|erroresLinea|Errores de validación<br>asociados a la línea|S|ErroresLineaMEType|



**ErroresLineaMEType** es un Array de < errorLineaME > que es del tipo ErrorLineaMEType y que representa un error de validación de la línea de un lote en particular. 


![](images/juegosdeazar__documentos__Web_Service_JAZA_20240122_v1.0.5.pdf-0079-03.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|codError|Código de error|S|int|
|descError|Descripción del error|S|DescripcionErrorMESimpleType|



## **Anexo** 

### **_3.3 Histórico de Modificaciones_** 

|Versión|Fecha|Descripción|
|---|---|---|
|V1.0.0|30/11/2014|Versión inicial del documento|
|V1.0.1|31/11/2014|Agregados:<br>a) Se agregó un ejemplo de invocación<br>(request) exitosa al método<br>informarResumenDiaME y su respectivo<br>response<br>b) Se agregó un ejemplo de invocación<br>(request) rechazada al método<br>informarResumenDiaME y su respectivo<br>response<br>c) Se agregó el elemento opcional nroSerie al<br>esquema del método<br>informarResumenDiaOtros<br>d) Se agregó un ejemplo de invocación<br>(request) exitosa al método<br>informarResumenDiaOtros y su respectivo<br>response|



79 

|||e) <br>f) <br>Modific<br>a) <br>b) <br>c) <br>d)|Se agregó un ejemplo de invocación<br>(request) rechazada al método<br>informarResumenDiaOtros y su respectivo<br>response<br>Se agregó la validación 2112 para el<br>elemento opcional nroSerie<br>aciones:<br>Se corrigió el ejemplo del esquema de<br>solicitud del método<br>informarResumenDiaME (campo<br>juegosJugados)<br>Se corrigió la descripción de la validación<br>1011 (campo juegosJugados)<br>Se modificó la validación 2111 del método<br>informarResumenDiaOtros para<br>contemplar los casos donde se informe un<br>elemento nroSerie<br>Se corrigieron las descripciones de las<br>validaciones 2302 a 2304|
|---|---|---|---|
|V1.0.2|04/11/2014|Agrega<br>a)|dos:<br>Se agregó el elemento opcional nroSerie al<br>esquema de la respuesta del método<br>consultarResumenDiaOtros|
|V1.0.3|12/12/2014|Modific<br>a) <br>Agrega<br>b) <br>c)|aciones:<br>Se eliminó validación 2112 para el<br>elemento opcional nroSerie,<br>reemplazándose por una validación de<br>formato<br>dos:<br>Se incorporó el método<br>responderSolicitudME para la respuesta de<br>solicitudes puntuales de información a<br>través de e-ventanilla.<br>Se incorporaron las validaciones 7000,<br>7001, 7002 y 7003 asociadas al método<br>responderSolicitudME.|
|V1.0.4|19/10/2015|Agrega<br>a) <br>b) <br>c) <br>d)|dos:<br>Se agregó la validación 1105 para la<br>validación de fechaHoraSecuenciaInicio y<br>fechaHoraSecuenciaFin.<br>Se Incorporó el método informarLoteME<br>para el ABM de máquinas elctrónicas.<br>Validaciones: 8000,  8001 y  9998.<br>Se incorporó el método consultarLoteME<br>para poder verificar el procesamioento de<br>los lotes de máquinas electrónicas.<br>Validaciones: 9002, 9009, 9011, 9012 y<br>9013.<br>Ejemplos y descripciones de casos de uso.|
|V1.0.5|22/01/2024|Se mo<br>la entr|dificóContadorSimpleType extendiéndose<br>ada de dígitos de 12 a 18.|



80 

### **_3.4 Formato de Archivo de Solicitud de máquina electrónica_** 

La solicitud de una máquina electrónica puntal se llevará a cabo mediante la publicación en ventanilla electrónica de un archivo cuyo formato csv se describe a continuación: 

|**Posición**|**Campo**|**Descripción**|**Tipo**|**Longitud**<br>**(máx)**|
|---|---|---|---|---|
|1|Nro. de Solicitud|Número de solicitud único<br>generado por AFIP.|Numérico|12|
|2|Nro. De Punto de<br>explotación|Punto de explotación en<br>donde se encuentra la<br>máquina electrónica de la cual<br>se solicita información.|Numérico|5|
|3|Id. De Máquina<br>Electrónica|Máquina Electrónica sobre la<br>que se solicita información.|Alfanumérico|50|



- El separador de campos debe ser ; (punto y coma) 

- No es necesario que se completen con ceros a la izquierda los campos numéricos 

Ejemplo de archivo csv solicitando información de una máquina electrónica: 

1233;102;FXW4568WSH 

### **_3.5 Aclaraciones y Definiciones_** 

- (1) No se especifica la longitud del atributo token y del atributo sign porque es variable y depende de la respuesta del WSAA 

- (2) Formato para el tipo de dato _date_ es: AAAA-MM-DD, sin uso horario 

- (3) Formato para el tipo de dato _dateTime_ es: 

AAAA-MM-DDThh:mm:ss[Z|(+|-)hh:mm] _Aclaración: entre corchetes “[]” indica que es opcional._ 

- (4) El separador de decimales es el punto “ **.** ” 

- (5) Cuando un elemento es opcional y no se desea enviar ningún valor para este, no deberá enviarse el tag.  Por ejemplo si no corresponde enviar un valor para fechaPresentacion en un request en el cual dicho elemento sea opcional, no hay que enviar el tag, es decir no debe enviarse: 

<fechaPresentacion></fechaPresentacion > 

- (6) Para las columnas con título Oblig. u Obligatorio, el valor de la celda N significa que el atributo no es obligatorio a nivel estructura y S que el atributo es obligatorio 

- (7) Los campos y métodos deprecados son aquellos que temporariamente siguen siendo funcionales, pero serán eliminados en próximas actualizaciones. 

### **_3.6 Abreviaturas_** 

- (1) JAzA: Juegos de Azar y Apuestas. 

- (2) WS: Web Services. 

81 

- (3) WSDL: Web Services Description Language. 

- (4) WSAA: WebService de Autenticación y Autorización. 

82 

