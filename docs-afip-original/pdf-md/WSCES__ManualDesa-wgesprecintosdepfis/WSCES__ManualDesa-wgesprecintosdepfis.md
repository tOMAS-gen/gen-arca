---
source_pdf: WSCES__ManualDesa-wgesprecintosdepfis.pdf
pages: 23
---

> **Fuente original:** [WSCES__ManualDesa-wgesprecintosdepfis.pdf](../../assets/pdf/WSCES__ManualDesa-wgesprecintosdepfis.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0001-00.png)


Manual del desarrollador 

**AFIP-SDG SIT  -  DI INAD** 

**WebService wgesprecintosdepfis** 

Candado electrónico de depósitos fiscales 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0001-05.png)


Revisión correspondiente al 20/11/2015 

||||**Historial de modificaciones**|
|---|---|---|---|
|**Ver**|**Fecha**|**Edición**|**Descripción**|
|1.0|01/08/2013|jrojas|Versión inicial del documento|
|1.1|08/08/2013|jrojas|Modificaciones por nuevas especificaciones|
|1.2|29/07/14|Masferrer A|Se agrega nuevo web método para actualizar el padrón de los precintos<br>(NovedadPrecinto).|
|1.3|22/07/2015|Masferrer A|Modificacion al método NovedadPrecinto. La Aduana y Lugar Operativo son<br>Obligatorios cunado se quiere dar de Alta o Modificar los mismos.<br>Se agrega un nuevo método web para consultar los precintos que se utilizan en las<br>puertas de los Depositos. “ConsultaCemaPadron”.|
|1.3.1|20/11/2015|Masferrer A.|Se agrega un nuevo mensaje de error, 12592, al método NovedadPrecinto.|
|1.3.2|02/11/16|jrojas|Revisión del documento - Correcciones varias al mismo|



# **CONTENIDO** 

|**INTRODUCCIÓN ........................................................................................................................................................... 4**|
|---|
|OBJETIVO Y ALCANCE ...................................................................................................................................................... 4|
|PRERREQUISITOS ............................................................................................................................................................. 4|
|**WS DE NEGOCIO .......................................................................................................................................................... 5**|
|ESPECIFICACIONES DEL SERVICIO ................................................................................................................................... 5|
|PROPIEDADES DE LA ESTRUCTURA AUTENTICACION ..................................................................................................... 7<br>|
|ERRORES / DESCRIPCIÓN,  AUTENTICACIÓN DEL USUARIO ............................................................................................ 7<br>|
|MÉTODOS WEB ............................................................................................................................................................... 7|
|Dummy ....................................................................................................................................................................... 7|
|Resultado de Salida ............................................................................................................................................... 8|
|Respuesta del método ........................................................................................................................................... 8|
|ConsultarPrecintosPendientes ................................................................................................................................... 8|
|Estructura del método ........................................................................................................................................... 9|
|Parámetros de entrada .......................................................................................................................................... 9|
|Respuesta del método ........................................................................................................................................... 9|
|Códigos de error y su descripción ....................................................................................................................... 10|
|IniciarMonitoreo ...................................................................................................................................................... 10|
|Estructura del método ......................................................................................................................................... 10|
|Parámetros de entrada ........................................................................................................................................ 11|
|Respuesta del método ......................................................................................................................................... 11|
|Códigos de error y su descripción ....................................................................................................................... 11|
|TerminarMonitoreo.................................................................................................................................................. 12|
|Estructura del método ......................................................................................................................................... 12|
|Parámetros de entrada ........................................................................................................................................ 12|
|Respuesta del método ......................................................................................................................................... 13|
|Códigos de error y su descripción ....................................................................................................................... 13|
|InformarEstadoPrecintos ......................................................................................................................................... 13|
|Estructura del método ......................................................................................................................................... 14|
|Parámetros de entrada ........................................................................................................................................ 14|
|Respuesta del método ......................................................................................................................................... 15|
|Códigos de error y su descripción ....................................................................................................................... 15|
|ConsultarPrecintos ................................................................................................................................................... 15|
|Estructura del método ......................................................................................................................................... 16|
|Parámetros de entrada ........................................................................................................................................ 16|
|Respuesta del método ......................................................................................................................................... 17|
|Códigos de error y su descripción ....................................................................................................................... 17|
|NovedadPrecinto ...................................................................................................................................................... 17|
|Estructura del método ......................................................................................................................................... 18|
|Parámetros de entrada ........................................................................................................................................ 18|
|Respuesta del método ......................................................................................................................................... 18|
|<br>Códigos de error y su descripción ....................................................................................................................... 18|
|ConsultaCemaPadron ............................................................................................................................................... 19|
|Estructura del método ......................................................................................................................................... 19|
|Parámetros de entrada ........................................................................................................................................ 20|
|Respuesta del método ......................................................................................................................................... 20|
|Códigos de error y su descripción ....................................................................................................................... 20|
|<br>CLASES DEL SISTEMA ..................................................................................................................................................... 21|



**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0004-01.png)


# **<mark>INTRODUCCIÓN</mark>** 

# **OBJETIVO Y ALCANCE** 

Presentar los lineamientos para el consumo del WS “wgesprecintosdepfis” por parte de los distintos organismos para informar las siguientes acciones: 

- Consulta de los precintos cuyo estado requiere iniciar o terminar el monitoreo 

- Inicio del monitoreo del dispositivo 

- Fiscalización del monitoreo del dispositivo 

- Comunicación del estado de los precintos que están siendo monitoreados. 

- Consulta de información de los precintos del prestador 

- Actualizado del padrón de precintos. 

En forma resumida se expone a continuación el circuito completo: 

- El personal del depósito coloca el dispositivo en la puerta cerrada (estado CIDE). 

- El personal aduanero (guarda) solicita el cierre y activación del dispositivo colocado en la puerta del depósito (estado SOAC). 

- El prestador invoca al método ConsultarPrecintosPendientes en forma regular (inicialmente, cada 5 minutos), donde se informará el precinto a activar. 

- El prestador procederá a activar el dispositivo y a informar ese hecho con el método IniciarMonitoreo (estado ACTI). 

- Mientras el dispositivo se encuentre en estado ACTI, el prestador a intervalos regulares (inicialmente, cada 15 minutos) deberá informar el estado del monitoreo invocando al método InformarEstadoPrecintos. 

- El personal aduanero solicita la apertura y desactivación del dispositivo colocado en la puerta del depósito (estado SODE). 

- Nuevamente será el método ConsultarPrecintosPendientes el que informará el precinto a desactivar. 

- El prestador desactivará entonces el dispositivo e invocará el método TerminarMonitoreo (estado DESA). 

- El prestador mantendrá actualizado el padrón de Precintos informando las novedades de los mismos. 

# **PRERREQUISITOS** 

Para poder invocar al WS, AFIP cuenta con otro WS de autenticación donde previamente deberá gestionar el ticket de Conexión con el cual será validado el ingreso al WS de negocio. 

La información de cómo gestionar el ticket y los certificados correspondientes se encuentran en los siguientes link: 

- Consideraciones Generales: http://www.afip.gob.ar/ws/#wes 

- WSAA - WebService de Autenticación y Autorización: http://www.afip.gob.ar/ws/#WSAA 

Por cualquier consulta referida al proceso de Autenticación y Autorización de WS en el ambiente de homologación dirigir mail a la siguiente dirección de correo: webservices@afip.gob.ar 

Página **4** de **23** 

**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0005-01.png)


# **<mark>WS DE NEGOCIO</mark>** 

# **ESPECIFICACIONES DEL SERVICIO** 

|Nombre|wgesprecintosdepf|is.asmx||
|---|---|---|---|
|NameSpace|ar.gov.afip.dia.serv|iciosWeb.wgesprecintosdepfis||
|URL Testing|https://testdia.afip|.gob.ar/Dia/Ws/wgesprecintosdep|fis/wgesprecintosdepfis.asmx|
|URL Producción|https://servicios3.a|rca.gob.ar/Dia/Ws/wgesprecintos|depfis/wgesprecintosdepfis.asmx|
||Parámetros de|Parámetro|Tipo|
||Entrada|argAutentica|Autenticacion|
|ConsultarPrecintosPendientes|Resultado de Salida|<br>RtaPrecintosPendientes||
||Consulta de los pre|cintos cuyo estado requiere iniciar|o terminar el monitoreo|
|||Parámetro|Tipo|
||~~P~~arámetros de<br>~~E~~ntrada|argAutentica|Autenticacion|
|IniciarMonitoreo||argIniciarMonitoreo|InIniciarMonitoreo|
||Resultado de Salida|<br>Recibo||
||Inicio del monitore<br>|o del dispositivo<br>Parámetro|Tipo|
||Parámetros de<br>Entrada|argAutentica|Autenticacion|
|TerminarMonitoreo||argTerminarMonitoreo|InTerminarMonitoreo|
||Resultado de Salida|<br>Recibo||
||Finalización del mo|nitoreo del dispositivo||
|||Parámetro|Tipo|
||Parámetros de<br>Entrada|argAutentica|Autenticacion|
|InformarEstadoPrecintos||argInformarEstadoPrecintos|InInformarEstadoPrecintos|
||Resultado de Salida<br>Comunicación del e<br>|<br>Recibo<br>stado de los precintos que están s<br>Parámetro|iendo monitoreados.<br>Tipo|
||~~P~~arámetros de<br>Entrada|argAutentica|Autenticacion|
|ConsultarPrecintos||argConsultaPrecintos|InConsultaPrecintos|
||Resultado de Salida|<br>RtaConsultaPrecintos||
||Consulta de inform<br>Parámetros de<br>|ación de los precintos del prestado<br>Parámetro|r<br>Tipo|
||Entrada|argAutentica|Autenticacion|
|NovedadPrecinto||argPrecinto|InPrecinto|
||Resultado de Salida|<br>Recibo||
||Novedad del Precin|to Electronico||
||Parámetros de|Parámetro|Tipo|
|CltCPd|Entrada|argAutentica|Autenticacion|
|onsuaemaaron||ArgConsulta|InConsultaCemaPadron|
||Resultado de Salida|<br>RtaConsultaPadron||



Página **5** de **23** 

**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0006-01.png)


||Consulta el Padron de los Precintos para Puertas de Despositos CEMA|
|---|---|
|Dummy|Resultado de Salida Estructura WSDummyResponse<br>Devuelve el Estado de Estructura|



Página **6** de **23** 

**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0007-01.png)


# **PROPIEDADES DE LA ESTRUCTURA AUTENTICACION** 

Cada método del web service (a excepción del método Dummy) tiene dos parámetros, uno para la autenticación y autorización y otro con la información propia de cada método en particular. 

Con respecto al primero, sus características son siempre las mismas y se detallan a continuación. 

|**Autenticacion**|||||
|---|---|---|---|---|
|**Información p**|**ara la autenticación y autorización.**||||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|**OBSERVACIONES**|
|Cuit|Cuit del agente que se conecta|String(11)|S||
|TipoAgente|Código del tipo de agente que se conecta|String(4)|S|“ISTA” (debe estar registrado como tal)|
|UsuRol|Rol|String(4)|S|“EXTE”|
|Token|Token retornado por el WSAA|-|S||
|Sign|Firma retornada por el WSAA|-|S||



# **ERRORES / DESCRIPCIÓN,  AUTENTICACIÓN DEL USUARIO** 

Ante cualquier anomalía se retornara uno de los siguientes códigos de error 

|**CODIGO DE ERROR**|**MENSAJE DE ERROR**|
|---|---|
|6005|CUIT,CUIL y/o tipo de agente invalido para el servicio solicitado|
|6006|Rol invalido para el tipo de agente y el servicio solicitado|
|7005|Token no vigente o caducado.|
|7006|Debe ingresar la Firma o la Firma es invalida.|
|7007|Debe ingresar el Token y Firma. / Debe ingresar el Token.|
|7008|Token invalido. / El Token no se encuentra en formato base 64.|
|7013|El Servicio no se corresponde con el informado en el Token.|
|7014|Cuit con el que se desea operar no informado./El Cuit con el que se desea operar no se encuentra<br>dentro de los posibles habilitados para el token informado.|



# **MÉTODOS WEB** 

## **Dummy** 

<u>Validación de Estructura</u> 

```
Public Function Dummy() As WsDummyResponse
```

Página **7** de **23** 

**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0008-01.png)


Método Dummy para verificación de funcionamiento. 

A través del WebMethod _Dummy_ se accede a la verificación del funcionamiento de la infraestructura con respecto a : 

- Servidor de Aplicación. 

- 

   - Servidor de Ticket. 

- Servidor de Base de Datos. 

El método no recibe parámetros. 

### **Resultado de Salida** 

```
<WsDummyResponse>
..<appserver>String</appserver>
..<dbserver>String</dbserver>
..<authserver>String</authserver>
</WsDummyResponse>
```

### **Respuesta del método** 

|**WsDummyRespo**|**nse**|||
|---|---|---|---|
|**Información del**|**estado de la conexión**|||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBSERVACIONES**|
|Appserver|Resp. Servidor de Aplicación|String(2)|“OK” correcto, “NO” en caso contrario|
|Dbserver|Resp. Servidor de Base de Datos|String(2)|“OK” correcto, “NO” en caso contrario|
|AuthServer|Resp. Servidor de Ticket|String(2)|“OK” correcto, “NO” en caso contrario|



## **ConsultarPrecintosPendientes** 

Consulta de los precintos cuyo estado requiere iniciar o terminar el monitoreo. 

Retorna la información de los precintos asociados al CUIT del prestador que se encuentran en alguno de estos dos estados: 

- SOAC: Solicitud de Activación 

- SODE: Solicitud de Desactivación 

El prestador deberá entonces activar o desactivar el dispositivo según corresponda e informar esta situación invocando al método IniciarMonitoreo o TerminarMonitoreo respectivamente. 

Siempre se retorna código y descripción completa del error, de acuerdo a lo informado en la tabla de los códigos de error. 

Página **8** de **23** 

**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0009-01.png)


```
<WebMethod(Description:="Consulta de los precintos cuyo estado requiere iniciar o
terminar el monitoreo")> _
PublicFunction ConsultarPrecintosPendientes _
                 (ByVal argAutentica As Autenticacion) _
AsRtaPrecintosPendientes
```

### **Estructura del método** 

```
<ConsultarPrecintosPendientes>
..<argAutentica>
....<Token>String</Token>
....<Sign>String</Sign>
....<Cuit>String</Cuit>
....<TipoAgente>String</TipoAgente>
....<Rol>String</Rol>
..</argAutentica>
</ConsultarPrecintosPendientes>
<RtaPrecintosPendientes>
..<PrecintosPendientes> (Array de PrecintoPendiente)
....<PrecintoPendiente>
......<IdPrecinto>String</IdPrecinto>
......<Estado>String</Estado>
......<FechaEstado>DateTime</FechaEstado>
....</PrecintoPendiente>
..</PrecintosPendientes>
..<Recibo>
....<CodErr>Integer</CodErr>
....<DescErr>String</DescErr>
....<DescAdicErr>String</DescAdicErr>
..</Recibo>
</RtaPrecintosPendientes>
```

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argAutentica<br>**espuesta del método**|Información para la conexión.|Autenticacion|
|**DESCRIPCIÓN**||**TIPO**|
|Lista de precintos pendientes|de iniciar o terminar el monitoreo.|RtaPrecintosPendientes|
|Incluye la información del res|ultado de la ejecución (código y descripción del error)||



### **Respuesta del método** 

Página **9** de **23** 

**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0010-01.png)


### **Códigos de error y su descripción** 

### <u>Validación de lógica de negocio:</u> 

|**Control**|**NroError**|**Mensaje de Error**|
|---|---|---|
|Finalización OK de la ejecución del método.|0|OK|
|Si la consulta no trae datos.|10121|No hay datos para los criterios ingresados|



## **IniciarMonitoreo** 

Inicio del monitoreo del dispositivo. 

Cuando el prestador se anoticia de un dispositivo en estado SOAC mediante el método ConsultaPrecintosPendientes debe activarlo e informar dicha situación con el presente método. 

Esto permitirá poner el dispositivo en estado ACTI, a partir de lo cual se deberá comunicar a intervalos regulares el estado del monitoreo y las alarmas que se pudieran generar invocando el método  InformarEstadoPrecintos. 

La cantidad máxima de precintos aceptados (cantidad máxima de ítems del array) es de 250. 

Siempre se retorna código y descripción completa del error, de acuerdo a lo informado en la tabla de los códigos de error. El precinto que identifica el ítem del array con el error se retorna como información adicional dentro de la misma estructura de Recibo. 

```
<WebMethod(Description:="Inicio del monitoreo del dispositivo")> _
PublicFunction IniciarMonitoreo _
                 (ByVal argAutentica As Autenticacion, _
ByVal argIniciarMonitoreo As InIniciarMonitoreo) _
AsRecibo
```

### **Estructura del método** 

```
<IniciarMonitoreo>
..<argAutentica>
....<Token>String</Token>
....<Sign>String</Sign>
....<Cuit>String</Cuit>
....<TipoAgente>String</TipoAgente>
....<Rol>String</Rol>
..</argAutentica>
..<argIniciarMonitoreo>
....<IdPrecinto> (Array de String)
......<String>String</String>
....</IdPrecinto>
..</argIniciarMonitoreo>
</IniciarMonitoreo>
<Recibo>
..<CodErr>Integer</CodErr>
```

Página **10** de **23** 

**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0011-01.png)


```
..<DescErr>String</DescErr>
..<DescAdicErr>String</DescAdicErr>
</Recibo>
```

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argAutentica|Información para la conexión.|Autenticacion|
|argIniciarMonitoreo|Parámetros específicos del método.|InIniciarMonitoreo|



### **Respuesta del método** 

|**DESCRIPCIÓN**|**TIPO**|
|---|---|
|Estructura con el código y descripción del error|Recibo|



### **Códigos de error y su descripción** 

|**Control**|**NroError**|**Mensaje de Error**|
|---|---|---|
|Finalización OK de la ejecución del método.|0|OK|
|Cuando el tamaño de algún campo supera el tamaño<br>máximo esperado.|10566|Campo xxxxx longitud invalida|
|Cuando el dispositivo informado no existe o no<br>corresponde al CUIT del prestador|12404|Dispositivo INEXISTENTE|
|Si el dispositivo no se encuentra registrado en el padrón<br>como habilitado|12591|CEMA NO HABILITADO para su uso|
|Cuando el tipo del dispositivo no está informado como<br>un dispositivo de puerta de depósito|12592|CEMA tipo XXXX incorrecto para esta operacion|
|Si el dispositivo está registrado de forma repetida.|30839|ERROR - Dispositivo informado mas de una vez|
|El dispositivo debe estar en estado SOAC (Solicitud de<br>Activación) para poder iniciar el monitoreo.|30840|El dispositivo no se encuentra en estado xxxx|
|Si el dispositivo informado no se encuentra registrado<br>como para ser utilizado en una puerta de depósito.|30843|No es un dispositivo para puerta de deposito|
|Si la cantidad informada de precintos es menor a la<br>esperada (array menor a 1)|31361|El array xxxxx no debe tener menos de xxxxx datos|
|Si la cantidad informada de precintos es mayor a la<br>esperada (array superior a 250)|31362|El array xxxxx no debe tener mas de xxxxx datos|
|Si falta algún atributo/Parámetro obligatorio|42034|Falta el dato obligatorio xxxxx|



Página **11** de **23** 

**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0012-01.png)


## **TerminarMonitoreo** 

### Finalización del monitoreo del dispositivo 

Los dispositivos que se encuentran en estado SODE y que son informados al prestador cuando invoca al método ConsultaPrecintosPendientes debe ser desactivados y ese hecho debe informarse con el método TerminarMonitoreo. 

Esto permitirá poner al dispositivo en estado DESA (Desactivado), a partir de lo cual debe cesar la comunicación del estado del monitoreo a intervalos regulares. 

La cantidad máxima de precintos aceptados (cantidad máxima de ítems del array) es de 250. 

Siempre se retorna código y descripción completa del error, de acuerdo a lo informado en la tabla de los códigos de error. El precinto que identifica el ítem del array con el error se retorna como información adicional dentro de la misma estructura de Recibo. 

```
<WebMethod(Description:="Finalizacion del monitoreo del dispositivo")> _
PublicFunction TerminarMonitoreo _
                 (ByVal argAutentica As Autenticacion, _
ByVal argTerminarMonitoreo As InTerminarMonitoreo) _
AsRecibo
```

### **Estructura del método** 

```
<TerminarMonitoreo>
..<argAutentica>
....<Token>String</Token>
....<Sign>String</Sign>
....<Cuit>String</Cuit>
....<TipoAgente>String</TipoAgente>
....<Rol>String</Rol>
..</argAutentica>
..<argTerminarMonitoreo>
....<IdPrecinto> (Array de String)
......<String>String</String>
....</IdPrecinto>
..</argTerminarMonitoreo>
</TerminarMonitoreo>
<Recibo>
..<CodErr>Integer</CodErr>
..<DescErr>String</DescErr>
..<DescAdicErr>String</DescAdicErr>
</Recibo>
```

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argAutentica|Información para la conexión.|Autenticacion|
|argTerminarMonitoreo|Parámetros específicos del método.|InTerminarMonitoreo|



Página **12** de **23** 

**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0013-01.png)


### **Respuesta del método** 

|**DESCRIPCIÓN**|**TIPO**|
|---|---|
|Estructura con el código y descripción del error|Recibo|



### **Códigos de error y su descripción** 

|**Control**|**NroError**|**Mensaje de Error**|
|---|---|---|
|Finalización OK de la ejecución del método.|0|OK|
|Cuando el tamaño de algún campo supera el tamaño<br>máximo esperado.|10566|Campo xxxxx longitud invalida|
|Cuando el dispositivo informado no existe o no<br>corresponde al CUIT del prestador|12404|Dispositivo INEXISTENTE|
|Si el dispositivo no se encuentra registrado en el padrón<br>como habilitado|12591|CEMA NO HABILITADO para su uso|
|Cuando el tipo del dispositivo no está informado como<br>un dispositivo de puerta de depósito|12592|CEMA tipo XXXX incorrecto para esta operacion|
|Si el dispositivo está registrado de forma repetida.|30839|ERROR - Dispositivo informado mas de una vez|
|El dispositivo debe estar en estado SOAC (Solicitud de<br>Activación) para poder iniciar el monitoreo.|30840|El dispositivo no se encuentra en estado xxxx|
|Si el dispositivo informado no se encuentra registrado<br>como para ser utilizado en una puerta de depósito.|30843|No es un dispositivo para puerta de deposito|
|Si la cantidad informada de precintos es menor a la<br>esperada (array menor a 1)|31361|El array xxxxx no debe tener menos de xxxxx datos|
|Si la cantidad informada de precintos es mayor a la<br>esperada (array superior a 250)|31362|El array xxxxx no debe tener mas de xxxxx datos|
|Si falta algún atributo/Parámetro obligatorio|42034|Falta el dato obligatorio xxxxx|



## **InformarEstadoPrecintos** 

Comunicación del estado de los precintos que están siendo monitoreados. 

A intervalos regulares, los prestadores deben informar el estado del monitoreo de los los dispositivos que se encuentran activados (estado ACTI). Esta acción se realiza invocando este método. 

Los códigos de estado y de alarmas están informados en la tabla de referencia ESTMON_DESC. Actualmente están definidos los siguientes códigos: 

- MONI: Monitoreo normal 

- ABIE: Precinto abierto 

- BTBJ: Batería baja 

- COPE: Prestador perdió conexión con el precinto 

En el caso de presentarse más de una alarma en forma conjunta se debe informar cada uno de los códigos separados con un “+” (signo más) como dato en CodAlarma sin espacios intermedios. Por ejemplo: “BTBJ+ABIE”. 

Página **13** de **23** 

**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0014-01.png)


La cantidad máxima de precintos aceptados (cantidad máxima de ítems del array) es de 250. 

Siempre se retorna código y descripción completa del error, de acuerdo a lo informado en la tabla de los códigos de error. El precinto que identifica el ítem del array con el error, así como el código de alarma en caso de corresponder, se retorna como información adicional dentro de la misma estructura de Recibo. 

```
<WebMethod(Description:="Comunicacion del estado de los precintos que estan siendo
monitoreados.")> _
PublicFunction InformarEstadoPrecintos _
                 (ByVal argAutentica As Autenticacion, _
ByVal argInformarEstadoPrecintos As InInformarEstadoPrecintos) _
AsRecibo
```

### **Estructura del método** 

```
<InformarEstadoPrecintos>
..<argAutentica>
....<Token>String</Token>
....<Sign>String</Sign>
....<Cuit>String</Cuit>
....<TipoAgente>String</TipoAgente>
....<Rol>String</Rol>
..</argAutentica>
..<argInformarEstadoPrecintos>
....<EventoPrecintos> (Array de EventoPrecinto)
......<EventoPrecinto>
........<IdPrecinto>String</IdPrecinto>
........<CodAlarma>String</CodAlarma>
........<FechaEvento>DateTime</FechaEvento>
......</EventoPrecinto>
....</EventoPrecintos>
..</argInformarEstadoPrecintos>
</InformarEstadoPrecintos>
<Recibo>
..<CodErr>Integer</CodErr>
..<DescErr>String</DescErr>
..<DescAdicErr>String</DescAdicErr>
</Recibo>
```

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argAutentica|Información para la conexión.|Autenticacion|
|argInformarEstadoPrecintos|Parámetros específicos del método.|InInformarEstadoPrecintos|



Página **14** de **23** 

**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0015-01.png)


### **Respuesta del método** 

|**DESCRIPCIÓN**|**TIPO**|
|---|---|
|Estructura con el código y descripción del error|Recibo|



### **Códigos de error y su descripción** 

|**Control**|**NroError**|**Mensaje de Error**|
|---|---|---|
|Finalización OK de la ejecución del método.|0|OK|
|Si falta algún atributo/Parámetro obligatorio|42034|Falta el dato obligatorio xxxxx|
|Cuando el tamaño de algún campo supera el tamaño<br>máximo esperado.|10566|Campo xxxxx longitud invalida|
|Cuando el dispositivo informado no existe o no<br>corresponde al CUIT del prestador|12404|Dispositivo INEXISTENTE|
|Si el dispositivo no se encuentra registrado en el padrón<br>como habilitado|12591|CEMA NO HABILITADO para su uso|
|Cuando el tipo del dispositivo no está informado como<br>un dispositivo de puerta de depósito|12592|CEMA tipo XXXX incorrecto para esta operacion|
|Si el dispositivo está registrado de forma repetida.|30839|ERROR - Dispositivo informado mas de una vez|
|El dispositivo debe estar en estado ACTI (Activado) para<br>poder efectuar su monitoreo.|30840|El dispositivo no se encuentra en estado xxxx|
|Cuando se informa un código de alarma que no esté en<br>la tabla de referencia|30841|Codigo de alarma xxxx inexistente|
|Si el dispositivo informado no se encuentra registrado<br>como para ser utilizado en una puerta de depósito.|30843|No es un dispositivo para puerta de deposito|
|Si la cantidad informada de precintos es menor a la<br>esperada (array menor a 1)|31361|El array xxxxx no debe tener menos de xxxxx datos|
|Si la cantidad informada de precintos es mayor a la<br>esperada (array superior a 250)|31362|El array xxxxx no debe tener mas de xxxxx datos|



## **ConsultarPrecintos** 

Consulta de información de los precintos del prestador que se encuentran registrados. 

Este método podrá ser utilizado para obtener información de los precintos del prestador, 

Se podrá consultar los precintos a partir de su estado o su identificador, y solamente se presenta la información de los precintos del prestador que invoque el método. 

Se debe informar al menos uno de los dos atributos IdPrecinto o Estado o los dos; no pueden ser ambos nulos ni vacíos. Si no se informa IdPrecinto se retornarán todos los precintos correspondientes al prestador que hace la consulta que se encuentren en el estado solicitado. Cuando no se indique el estado, se retornará la información del precinto solicitado en particular. 

Los códigos de estado y de alarma que se retornan están en las respectivas tablas de referencia ESTCEL_DESC y ESTMON_DESC. 

Siempre se retorna código y descripción completa del error, de acuerdo a lo informado en la tabla de los códigos de error. 

Página **15** de **23** 

**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0016-01.png)


```
<WebMethod(Description:="Consulta de informacion de los precintos del prestador")>
```

```
_
PublicFunction ConsultarPrecintos _
                 (ByVal argAutentica As Autenticacion, _
ByVal argConsultaPrecintos As InConsultaPrecintos) _
AsRtaConsultaPrecintos
```

### **Estructura del método** 

```
<ConsultarPrecintos>
..<argAutentica>
....<Token>String</Token>
....<Sign>String</Sign>
....<Cuit>String</Cuit>
....<TipoAgente>String</TipoAgente>
....<Rol>String</Rol>
..</argAutentica>
..<argConsultaPrecintos>
....<IdPrecinto>String</IdPrecinto>
....<Estado>String</Estado>
..</argConsultaPrecintos>
</ConsultarPrecintos>
<RtaConsultaPrecintos>
..<Precintos> (Array de Precinto)
....<Precinto>
......<IdPrecinto>String</IdPrecinto>
......<Estado>String</Estado>
......<CodAlarma>String</CodAlarma>
......<FUltEstado>DateTime</FUltEstado>
......<FUltEvento>DateTime</FUltEvento>
....</Precinto>
..</Precintos>
..<Recibo>
....<CodErr>Integer</CodErr>
....<DescErr>String</DescErr>
....<DescAdicErr>String</DescAdicErr>
..</Recibo>
</RtaConsultaPrecintos>
```

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argAutentica|Información para la conexión.|Autenticacion|
|argConsultaPrecintos|Parámetros específicos del método.|InConsultaPrecintos|



Página **16** de **23** 

**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0017-01.png)


### **Respuesta del método** 

|**DESCRIPCIÓN**|**TIPO**|
|---|---|
|Array de los precintos que coinciden con los parámetros informados, conjuntamente con la<br>estructura que contiene el código y la descripción del error.|RtaConsultaPrecintos|



### **Códigos de error y su descripción** 

|**Control**|**NroError**|**Mensaje de Error**|
|---|---|---|
|Finalización OK de la ejecución del método.|0|OK|
|Si la consulta no trae datos.|10121|No hay datos para los criterios ingresados|
|Cuando el tamaño de algún campo supera el tamaño<br>máximo esperado.|10566|Campo xxxxx longitud invalida|
|Cuando los parámetros de estado y precinto son nulos.|30842|Debe informarse precinto y/o estado|



## **NovedadPrecinto** 

Actualización del padrón de los precintos Electrónicos. 

Este método se utilizara por parte del prestador para informar la novedad de un precinto. 

Las novedades son : 

1. ALTA – Informa un nuevo precinto. Los campos obligatorios son “IdPrecinto”, “Aduana” y  ”LugarOperativo”. 

2. ACTUALIZACION – Informa nueva Aduna y/o Lugar Operativo para el precinto. Los campos obligatorios son “IdPrecinto”,  “Aduana” y ”LugarOperativo”. 

3. BAJA – Informa la baja del precinto. Campo Obligatorio “IdPrecinto”. Campos prohibidos “Aduana” y “LugarOperativo” 

Para poder actualizar (baja y modificación), el precinto debe estar **desactivado** . No debe estar activo en ninguna puerta de de algún deposito. Además, el mismo no tiene que estar aceptado por el Deposito. Puede estar en estado pendiente o rechazado. 

Siempre se retorna código y descripción completa del error, de acuerdo a lo informado en la tabla de los códigos de error. 

```
<WebMethod(Description:="Novedad del Precinto Electronico")> _
PublicFunction NovedadPrecinto _
                 (ByVal argAutentica As Autenticacion, _
ByVal argPrecinto As InPrecinto) _
AsRecibo
```

Página **17** de **23** 

**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0018-01.png)


### **Estructura del método** 

```
<NovedadPrecinto>
..<argAutentica>
....<Token>String</Token>
....<Sign>String</Sign>
....<Cuit>String</Cuit>
....<TipoAgente>String</TipoAgente>
....<Rol>String</Rol>
..</argAutentica>
..<argPrecinto>
....<IdPrecinto>String</IdPrecinto>
....<Aduana>String</Aduna>
....<LugarOperativo>String</LugarOperativo>
..</argPrecinto>
</NovedadPrecinto>
<Recibo>
..<CodErr>Integer</CodErr>
..<DescErr>String</DescErr>
..<DescAdicErr>String</DescAdicErr>
</Recibo>
```

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argAutentica|Información para la conexión.|Autenticacion|
|argPrecinto|Parámetros específicos del método.|InPrecinto|



### **Respuesta del método** 

|**DESCRIPCIÓN**|**TIPO**|
|---|---|
|Estructura con el código y descripción del error|Recibo|



### **Códigos de error y su descripción** 

|**Control**|**NroError**|**Mensaje de Error**|
|---|---|---|
|Fiscalización OK de la ejecución del método.|0|OK|
|Cuando el Lugar Operativo no existe ó esta fuera de<br>vigencia.|10782|Lugar Operativo INEXISTENTE o Fuera de Vigencia|
|Cuando se quiere utilizar un Dispositivo que ya esta<br>registrado y no es del tipo CEMA.|12592|CEMA tipo $1 incorrecto para esta operacion|
|Cuando el Precinto Electrónico ya fue dado de alta en el<br>padrón.|30846|xxxxx ya fue dada/o de alta|
|Cuando se quiere actualizar (baja ó modificación) el<br>Precinto  Electrónico  y el mismo no esta Desactivado.|30850|Puerta Deposito con dispositivo xxxxx asignado en<br>estado xxxxx.|



Página **18** de **23** 

**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0019-01.png)


|Cuando el CEMA no cumple alguna condición<br>requerida. Con xxx se detalla la condición.|31167|Operación Prohibida xxx|
|---|---|---|
|Cuando los parámetros de estado y precinto son nulos.|42034|Falta el dato obligatorio xxxxx|
|Cuando el tamaño de algún campo supera el tamaño<br>máximo esperado.|42075|Campo xxxxx, longitud invalida. xxxxx|
|Cuando la Aduana no existe ó esta fuera de vigencia.|70222|Aduana INEXISTENTE o fuera de Vigencia|



## **ConsultaCemaPadron** 

Consulta al Padrón de Precintos Electrónicos que se utilizan en la Puerta de los Depósitos. 

Este método se utilizará por parte del prestador para consultar sus propios Precintos Electrónicos. La consulta le brindara toda la información del Padrón: Aduana, Lugar Operativo, Estado del Precinto, Fecha del ultimo estado del precinto y Estado de Aceptación del precinto por parte de Depositario. 

Los códigos de Estado de los precintos son: 

- HABI – Habilitado 

- SUS – Suspendido 

- BAJA – Baja 

Los códigos de Estado de Aceptación son: 

- PEND -  Aceptación Pendiente por parte del Depositario. 

- ACEP – Aceptación Aprobada por parte del Depositario. 

- RECH – Aceptación Rechazada por parte del Depositario. 

Siempre se retorna código y descripción completa del error, de acuerdo a lo informado en la tabla de los códigos de error. 

```
<WebMethod(Description:="Consulta el Padron de los Precintos para Puertas de
Despositos CEMA")> _
PublicFunction ConsultaCemaPadron _
                 (ByVal argAutentica As Autenticacion, _
ByVal argConsulta As InConsultaCemaPadron) _
AsRtaConsultaPadron
```

### **Estructura del método** 

```
<ConsultaCemaPadron>
..<argAutentica>
....<Token>String</Token>
....<Sign>String</Sign>
....<Cuit>String</Cuit>
....<TipoAgente>String</TipoAgente>
....<Rol>String</Rol>
..</argAutentica>
..<argConsulta>
....<IdPrecinto>String</IdPrecinto>
```

Página **19** de **23** 

**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0020-01.png)


```
....<Aduana>String</Aduna>
....<LugarOperativo>String</LugarOperativo>
....<TipoPresinto>String</TipoPresinto>
....<EstadoPrecinto>String</EstadoPrecinto>
....<EstadoAcepDepo>String</EstadoAcepDepo>
..</argConsulta>
</ConsultaCemaPadron>
<RtaConsultaPadron>
..<Recibo>
....<CodErr>Integer</CodErr>
....<DescErr>String</DescErr>
....<DescAdicErr>String</DescAdicErr>
..</Recibo>
..<Dispositivos> (Array de Dispositivo)
....<Dispositivo>
......<IdPrecinto>String</IdPrecinto>
......<Aduana>String</Aduna>
......<LugarOperativo>String</LugarOperativo>
......<TipoPresinto>String</TipoPresinto>
......<EstadoPrecinto>String</EstadoPrecinto>
......<FechaEstado>Date</FechaEstado>
......<EstadoAcepDepo>String</EstadoAcepDepo>
....</Dispositivo>
..</Dispositivos>
</RtaConsultaPadron>
```

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argAutentica|Información para la conexión.|Autenticacion|
|argConsulta<br>**espuesta del método**|Parámetros específicos del método de consulta|InConsultaCemaPadron|
|**DESCRIPCIÓN**||**TIPO**|
|Clase con el código y descr|ipción del error|Recibo|
|Listado  de Dispositivos qu|e cumplen con los parámetros de la consulta|Array Dispositivo|



### **Respuesta del método** 

### **Códigos de error y su descripción** 

|**Control**|**NroError**|**Mensaje de Error**|
|---|---|---|
|Cuando los parámetros de estado y precinto son nulos.|42034|Falta el dato obligatorio xxxxx|
|Cuando el tamaño de algún campo supera el tamaño<br>máximo esperado.|42075|Campo xxxxx, longitud invalida. xxxxx|



Página **20** de **23** 

**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0021-01.png)


# **CLASES DEL SISTEMA** 

|**EventoPrecinto**||||
|---|---|---|---|
|**Evento/Alarma de c**|**ada precinto monitoreado**|||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|IdPrecinto|Identificador del precinto|String(8)|S|
||Código que identifica al estado o alarma que se comunica según<br>tabla de referencia ESTMON_DESC.|||
|CodAlarma|Se pueden informar varios eventos/alarmas en forma conjunta<br>usando el signo “+” como separador.<br>Ej: “BTBJ+ABIE”|String|S|
|FechaEvento|Fecha y hora<br>Ejemplo: 2013-08-26T16:38:16-03:00|DateTime|S|



|**Dispositivo**||||
|---|---|---|---|
|**Información del Prec**|**into registrado en el padrón.**|||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|IdPrecinto|Identificador del Precinto|String(8)|-|
|Aduana|Código de Aduana donde esta empadronado el precinto|String(3)|-|
|LugarOperativo|Código de Lugar Operativo donde esta empadronado el<br>precinto.|String(5)|-|
|EstadoPrecinto|Código de Estado del Precinto|String(4)|-|
|FechaEstado|Fecha en que se registro el estado.<br>Ejemplo: 2013-08-26T16:38:16-03:00|DateTime|-|
|EstadoAcepDepo|Código de Aceptación del Depositario|String(4)|-|



**InConsultaCemaPadron Parámetros de la consulta del Padrón de los Precintos Electrónicos que se utilizan en las Puertas de los Depósitos CEMAS.** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|---|---|---|---|
|IdPrecinto|Identificador del Precinto|String(8)|-|
|Aduana|Código de Aduana donde esta empadronado el precinto|String(3)|-|
|LugarOperativo|Código de Lugar Operativo donde esta empadronado el<br>precinto.|String(5)|-|
|EstadoPrecinto|Código de Estado del Precinto|String(4)|-|
|EstadoAcepDepo|Código de Aceptación del Depositario|String(4)|-|



|**InConsultaPrecintos**||||
|---|---|---|---|
|**Filtros para la consult**|**a de precintos**|||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|IdPrecinto|Identificador del precinto.|String(8)|(*1)|



Página **21** de **23** 

**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0022-01.png)


||(*1) Es obligatorio si no se informa Estado.|||
|---|---|---|---|
|Estado|Código de estado registrado del precinto, según tabla de<br>referencia ESTCEL_DESC.<br>(*2) Es obligatorio si no se informa IdPrecinto.|String(4)|(*2)|
|**InInformarEstadoPre**|**cintos**|||
|**Informacion del esta**|**do de los precintos monitoreados**|||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|EventoPrecintos|Información de los eventos de los precintos.<br>Cantidad máxima de ítems aceptados en el array: 250|Array de<br>EventoPrecinto|N|
|**InIniciarMonitoreo**||||
|**Parametros de entra**|**da para el metodo de inicio del monitoreo**|||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|IdPrecinto|Array de identificadores de precintos.<br>|Array de String(8)|S|
||Cantidad máxima de ítems aceptados en el array: 250|||
|**InTerminarMonitore**|**o**|||
|**Parametros de entra**|**da para el metodo de finalizacion del monitoreo**|||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|IdPrecinto|Array de identificadores de precintos.<br>Cantidad máxima de ítems aceptados en el array: 250|Array de String(8)|S|
|**InPrecinto**||||
|**Parámetros de entra**|**da para el método Novedad de un Precinto**|||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|IdPrecinto|Identificador del Precinto Electrónico|String|S|
|Aduana|Código de Aduana|String|-|
|LugarOperativo|Código de Lugar Operativo.|String|-|



|**Precinto**||||
|---|---|---|---|
|**Precinto electronico**||||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|IdPrecinto|Identificador del precinto|String(8)|-|
|Estado|Código de estado del precinto electrónico según tabla de<br>referencia ESTCEL_DESC|String(4)|-|
|CodAlarma|Código que identifica al estado o alarma que se comunica según<br>tabla de referencia ESTMON_DESC|String|-|
|FUltEstado|Fecha del último cambio de estado registrado.<br>Ejemplo: 2013-08-26T16:38:16-03:00|DateTime|-|
|FUltEvento|Fecha del último cambio de evento registrado.|DateTime|-|



Página **22** de **23** 

**WebService - (wgesprecintosdepfis) Candado electrónico de depósitos fiscales** Manual del desarrollador 


![](images/WSCES__ManualDesa-wgesprecintosdepfis.pdf-0023-01.png)


Ejemplo: 2013-08-26T16:38:16-03:00 

|**PrecintoPendiente**||||
|---|---|---|---|
|**Precinto electronico**||||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|IdPrecinto|Identificador del precinto|String(8)|-|
|Estado|Código de estado del precinto electrónico según tabla de<br>referencia ESTCEL_DESC|String(4)|-|
|FechaEstado|Fecha de cambio de estado<br>Ejemplo: 2013-08-26T16:38:16-03:00|DateTime|-|



|**Recibo**||||
|---|---|---|---|
|**Informacion del re**|**sultado de la ejecucion del web service**|||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|CodErr|Codigo de Error|Integer|-|
|DescErr|Descripcion del Error|String(255)|-|
||Datos adicionales del Error.|||
|DescAdicErr|Cuando se retorna un código de error distinto de cero se incluye<br>aquí la información del servidor que trató el mensaje.|String(255)|-|



|**RtaConsultaPrecin**|**tos**|||
|---|---|---|---|
|**Informacion de lo**|**s precintos solicitados**|||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|Precintos|Información de precintos electrónicos|Array de Precinto|-|
|Recibo|Información del resultado de la ejecución|Recibo|-|



Página **23** de **23** 

