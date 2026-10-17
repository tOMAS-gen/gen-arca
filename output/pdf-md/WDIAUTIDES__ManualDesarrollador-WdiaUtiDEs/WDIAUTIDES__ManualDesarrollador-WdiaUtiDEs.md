---
source_pdf: WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf
pages: 38
---

> **Fuente original:** [WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf](../../assets/pdf/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0001-00.png)


Manual del desarrollador 

**AFIP-SDG SIT  -  DI INAD** 

# **WebService WDiaUtiDES** 

Actualización y Consulta Prestador PEMA 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0001-05.png)


Revisión correspondiente al 11/12/2019 

|||**His**|**torial de modificaciones**|
|---|---|---|---|
|**Ver**|**Fecha**|**Edición**|**Descripción**|
|1.0|17/12/2009|agimenez|Versión inicial del documento|
|1.1|03/01/2011|jrojas|Modificado por inclusión carga suelta|
|1.2|09/08/2013|jrojas|Actualizacion de códigos y mensajes de error|
|1.3|17/07/2015|rbenveniste|Se incorpora WebMethod ConsultaDatosATA|
|1.4|06/08/2015|rbenveniste|Se incorpora el listado de Códigos de estado del ATA|
|1.5|22/07/2019|jrojas|Métodos NovedadDispositivo y ConsultaPemaPadron|
|1.5.1|27/11/2019|jrojas|Actualización de descripciones y mensajes de error|
|1,5,2|11/12/2019|Jrojas|Actualización de mensajes de error|



## **CONTENIDO** 

|**INTRODUCCIÓN ........................................................................................................................................................... 5**|
|---|
|OBJETIVO Y ALCANCE ...................................................................................................................................................... 5|
|PRERREQUISITOS ............................................................................................................................................................. 5|
|**WS DE NEGOCIO .......................................................................................................................................................... 5**|
|ESPECIFICACIONES DEL SERVICIO ................................................................................................................................... 5<br>|
|ESTRUCTURAS ................................................................................................................................................................. 8|
|PROPIEDADES DE LA ESTRUCTURA AUTENTICACION ................................................................................................... 11|
|ERRORES / DESCRIPCION,  AUTENTICACION DEL USUARIO .......................................................................................... 11|
|FUNCIONALIDAD ........................................................................................................................................................... 12|
|SECUENCIA DE EVENTOS ASOCIADOS ........................................................................................................................... 12<br>|
|INTERACCIÓN PRESTADOR-SIM .................................................................................................................................... 13<br>|
|Prestador de Dispositivo PEMA ................................................................................................................................ 13<br>Instalación del dispositivo [Prestador PEMA] .......................................................................................................... 13|
|Consulta Estado de la Destinación y respuesta al SIM [Prestador PEMA] ............................................................... 13|
|Arribo a Zona Georeferencial de Arribo (Destino) [Prestador PEMA] ...................................................................... 13|
|Desactivación / Retiro del dispositivo [Prestador PEMA] ........................................................................................ 13|
|Anomalías en el Dispositivo ..................................................................................................................................... 14|
|Anulación de Autorización de Egreso de Zona Primaria .......................................................................................... 14|
|Desafectacion del dispositivo en zona georeferencial de salida [Prestador PEMA] ................................................ 14<br>|
|Diagrama de Eventos................................................................................................................................................ 15|
|WEBMETHODS .............................................................................................................................................................. 15|
|ActualizacionDispositivo ........................................................................................................................................... 15<br>|
|Estructura de los Parámetros de Entrada ............................................................................................................ 16|
|Estructura del Resultado de Salida ...................................................................................................................... 16|
|Parametros de Entrada ........................................................................................................................................ 16|
|Resultado de Salida ............................................................................................................................................. 17|
|Estructura Recibo ............................................................................................................................................ 17|
|Códigos de Error .................................................................................................................................................. 17|
|ConsultaContenedor ................................................................................................................................................ 19|
|Estructura de los Parámetros de Entrada ............................................................................................................ 19|
|Estructura del Resultado de Salida ...................................................................................................................... 19|
|Parámetros de Entrada ........................................................................................................................................ 20|
|Resultado de Salida ............................................................................................................................................. 21|
|Estructura RtaConsultaContenedor ................................................................................................................ 21|
|Estructura Recibo ............................................................................................................................................ 21|
|Estructura Contenedor ................................................................................................................................... 21|
|Códigos de Error .................................................................................................................................................. 22<br>|
|ConsultaDispositivo .................................................................................................................................................. 23|
|Estructura de los Parámetros de Entrada ............................................................................................................ 23|
|Estructura del Resultado de Salida ...................................................................................................................... 23|
|Parámetros de Entrada ........................................................................................................................................ 24|
|Resultado de Salida ............................................................................................................................................. 24|
|Estructura RtaConsultaDispositivo ................................................................................................................. 24|
|Estructura Recibo ............................................................................................................................................ 24<br>|
|Estructura Dispositivo ..................................................................................................................................... 24<br>Códigos de Error .................................................................................................................................................. 25|
|<br>InicioCargaSuelta ...................................................................................................................................................... 26|
|Estructura de los Parámetros de Entrada ............................................................................................................ 26|
|Estructura del Resultado de Salida ...................................................................................................................... 26|
|Parametros de Entrada ........................................................................................................................................ 27|
|Resultado de Salida ............................................................................................................................................. 27|
|Estructura Recibo ............................................................................................................................................ 27|
|Códigos de Error .................................................................................................................................................. 27|
|ConsultaDatosATA .................................................................................................................................................... 29|
|Estructura de los Parámetros de Entrada ............................................................................................................ 29|
|Estructura del Resultado de Salida ...................................................................................................................... 29|



|Parámetros de Entrada ........................................................................................................................................ 30|
|---|
|Resultado de Salida ............................................................................................................................................. 30|
|Estructura RtaConsultaDatosATA ................................................................................................................... 30|
|Estructura Recibo ............................................................................................................................................ 30|
|Estructura DatosATA ....................................................................................................................................... 30|
|Códigos de Error .................................................................................................................................................. 30|
|Tabla de Códigos de Estado del ATA.................................................................................................................... 31|
|NovedadDispositivo ................................................................................................................................................. 32|
|Estructura de los Parámetros de Entrada ............................................................................................................ 32|
|Estructura del Resultado de Salida ...................................................................................................................... 32|
|Parámetros de Entrada ........................................................................................................................................ 33|
|Estructura InNovedadDispositivo ................................................................................................................... 33|
|Resultado de Salida ............................................................................................................................................. 34|
|Estructura Recibo ............................................................................................................................................ 34|
|Códigos de Error .................................................................................................................................................. 34|
|ConsultaPemaPadron ............................................................................................................................................... 35|
|Estructura de los Parámetros de Entrada ............................................................................................................ 35|
|Estructura del Resultado de Salida ...................................................................................................................... 35|
|Parámetros de Entrada ........................................................................................................................................ 36|
|Estructura InConsultaPemaPadron ................................................................................................................. 36|
|Resultado de Salida ............................................................................................................................................. 36|
|Estructura RtaConsultaPemaPadron .............................................................................................................. 36|
|Estructura Recibo ............................................................................................................................................ 36|
|Estructura Pema ............................................................................................................................................. 37|
|Códigos de Error .................................................................................................................................................. 37|
|Dummy ..................................................................................................................................................................... 38|
|Método Dummy para verificación de funcionamiento ....................................................................................... 38|
|Resultado de Salida ............................................................................................................................................. 38|
|Estructura WsDummyResponse (Resultado de llamada al WebMethod) ........................................................... 38|



**WebService - Actualización y Consulta Prestador PEMA** Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0005-01.png)


## **<mark>INTRODUCCIÓN</mark>** 

## **OBJETIVO Y ALCANCE** 

Presentar los lineamientos para el consumo del WS “WDiaUtiDES” por parte del Prestador PEMA permitiendo a través de este medio: 

1. Actualización del estado del dispositivo. 

2. Consultar los dispositivos y contenedores asociados. 

3. Consultar datos del ATA. 

4. Informar las novedades sobre el padrón de dispositivos PEMA (altas, bajas, modificaciones) 

5. Consultar el padrón de dispositivos 

## **PRERREQUISITOS** 

Para poder invocar al WS, AFIP cuenta con otro WS de autenticación donde previamente deberá gestionar el ticket de Conexión con el cual será validado el ingreso al WS de negocio. 

La información de cómo gestionar el ticket y los certificados correspondientes se encuentran en los siguientes link: 

6. Consideraciones Generales:  http://www.afip.gob.ar/ws/#wes 

7. WSAA - WebService de Autenticación y Autorización: http://www.afip.gob.ar/ws/#WSAA 

Por cualquier consulta referida al proceso de Autenticación y Autorización de WS en el ambiente de homologación dirigir mail a la siguiente dirección de correo: webservices@afip.gob.ar 

## **<mark>WS DE NEGOCIO</mark>** 

## **ESPECIFICACIONES DEL SERVICIO** 

|Nombre|WDiaUtiDES.asmx||
|---|---|---|
|NameSpace|ar.gov.afip.dia.servicio|sWeb.WDiaUtiDES|
|Ubicación|Testing<br>Producción|https://testdia.afip.gov.ar/dia/ws/WDiaUtiDES/WDiaUtiDES.asmx<br>https://servicios3.arca.gob.ar/Dia/Ws/WDiaUtiDES/WDiaUtiDES.asmx|



Página **5** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** 

###### Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0006-02.png)


||Descripción|Actualización de un dispositiv|o PEMA||
|---|---|---|---|---|
|||Parámetro|Descripción|Tipo|
|ActualizaDispositivo|Parámetros de<br>Entrada|argAutentica|Autenticación|Autenticación|
|||argDispositivo|Parametros.Ing|InActualizaDispositivo|
||Resultado de<br>Salida|Estructura Recibo|||
||Descripción|Consulta de Medios Transpor|tadores asociados||
|||Parámetro|Descripción|Tipo|
|ConsultaContenedor|Parámetros de<br>Entrada|argAutentica|Autenticación|Autenticación|
|||argContenedor|Parametros.Ing.|InContenedor|
||Resultado de<br>Salida|Estructura RtaConsultaConte|nedor||
||Descripción|Consulta de un dispositivo as|ociado||
|||Parámetro|Descripción|Tipo|
|ConsultaDispositivo|Parámetros de<br>Entrada|argAutentica|Autenticación|Autenticación|
|<br>||argIdentificadorDispositivo|Identificador del<br>Dispositivo|String|
|WebMethods|||||
||Resultado de<br>Salida|Estructura RtaConsultaDispos|itivo||
||Descripción<br>|Actualiza el dispositivo en ZG<br>Parámetro|SA para carga suelta<br>Descripción|<br>Tipo|
|InicioCargaSuelta|Parámetros de<br>Entrada|argAutentica|Autenticación|Autenticación|
|||argInicioCargaSuelta|Parámetros Ing.|InInicioCargaSuelta|
||Resultado de<br>Salida|Estructura Recibo|||
||Descripción|Actualiza el dispositivo en ZG|SA para carga suelta||
|||Parámetro|Descripción|Tipo|
|ConsultaDatosATA|Parámetros de<br>Entrada|argAutentica|Autenticación|Autenticación|
|||argCuitATA|CUIT ATA|String|
||Resultado de<br>Salida|Estructura RtaConsultaDatos|ATA||
||Descripción|Altas Bajas Modificaciones a|dispositivos en padró|n PEMA|
|NovedadDispositivo|Parámetros de|Parámetro|Descripción|Tipo|
||Entrada|argAutentica|Autenticación|Autenticación|



Página **6** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** 

###### Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0007-02.png)


|||argNovedadDispositivo|Parámetros Ing.|InNovedadDispositivo|
|---|---|---|---|---|
||Resultado de<br>Salida|Estructura Recibo|||
||Descripción|Consulta de lo registrado en|el padrón PEMA||
|||Parámetro|Descripción|Tipo|
|ConsultaPemaPadron|Parámetros de<br>Entrada|argAutentica|Autenticación|Autenticación|
|||argConsultaPemaPadron|Parámetros Ing.|InConsultaPemaPadron|
||Resultado de<br>Salida|Estructura RtaConsultaPem|aPadron||
||Descripción|Devuelve el Datos del Agent|e de Transporte||
|Dummy|Resultado de<br>Salida|Estructura WSDummyRespo|nse||



Página **7** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** 

Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0008-02.png)


## **ESTRUCTURAS** 

|**Nombre :**|Autenticacion||
|---|---|---|
|**WebMethod Rel.**|(Todos)||
|**Propiedad**|**Descripción**|**Tipo**|
|Cuit|Cuit del Agente de Conexión|String|
|TipoAgente|Tipo de Agente|String|
|Rol|Rol del Agente|String|
|Token|Token|String|
|Sign|Firma|String|



|**Nombre :**|InActualizaDispositivo||
|---|---|---|
|**WebMethod Rel.**|ActualizacionDispositivo||
|**Propiedad**|**Descripción**|**Tipo**|
|IdentificadorDispositivo|Identificador Dispositivo|String|
|IdentificadorDestinacion|Identificador Destinación|String|
|Contenedor|Identificador Contenedor o País+Patente (*)|String|
|Estado|Estado del Contenedor|String|
|FechaEstado|Fecha de Estado|String|



|**Nombre :**|Recibo||
|---|---|---|
|**WebMethod Rel.**|ActualizacionDispositivo / NovedadDispositivo||
|**Propiedad**|**Descripción**|**Tipo**|
|CodErr|Código de Error|Integer|
|DesError|Descripción del Error|String|
|DescAdicErr|Descripción Adic. del Error|String|



|**Nombre :**|InContenedor||
|---|---|---|
|**WebMethod Rel.**|ConsultaContenedor||
|**Propiedad**|**Descripción**|**Tipo**|
|IdentificadorDestinacion|Identificador Destinación|String|
|IdetificadorDispositivo|Identificador Dispositivo|String|
|IdentificadorContenedor|Identificador Contenedor o País+Patente (*)|String|
|EstadoOperacion|Estado de la Operación|String|
|AduanaOrigen|Aduana de Origen|String|



|**Nombre :**|RtaConsultaContenedor||
|---|---|---|
|**WebMethod Rel.**|ConsultaContenedor||
|**Propiedad**|**Descripción**|**Tipo**|
|Recibo|Recibo|Recibo|
|Contenedores|Array de Contenedores|Contenedor|
|**Nombre :**|Contenedor||
|**WebMethod Rel.**|ConsultaContenedor||
|**Propiedad**|**Descripción**|**Tipo**|



Página **8** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** 

###### Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0009-02.png)


|IdentificadorDestinacion|Identificador Destinación|String|
|---|---|---|
|IdentificadorDispositivo|Identificador Dispositivo|String|
|IdentificadorContenedor|Identificador Contenedor o País+Patente (*)|String|
|EstadoContenedor|Estado Medio Transportador|String|
|IdentificadorSalida|Identificador de Salida|String|
|IdentificadorAduana|Identificador de Aduana|String|
|IndUsaDES|Indicador si usa PEMA|String|
|CUITPrestador|CUIT del Prestador|String|
|EstadoOperacion|Estado de la Operación|String|
|FechaEstadoOperacion|Fecha de Estado de la Operación|String|
|FechaEstadoContenedor|Fecha de Estado del Medio Transportador|String|
|**Nombre :**|RtaConsultaDispositivo||
|**WebMethod Rel.**|ConsultaDispositivo||
|**Propiedad**|**Descripción**|**Tipo**|
|Recibo|Recibo|Recibo|
|Dispositivos|Array de Dispositivos|Dispositivo|



|**Nombre :**|Dispositivo||
|---|---|---|
|**WebMethod Rel.**|ConsultaDispositivo||
|**Propiedad**|**Descripción**|**Tipo**|
|CuitPrestador|CUIT del Prestador|String|
|IdentificadorDispositivo|Identificador Dispositivo|String|
|EstadoOperacion|Estado de la Operación|String|
|FechaEstadoOperacion|Fecha de Estado de la Operación|String|
|IdentificadorDestinacion|Identificador Destinación|String|
|IdentificadorContenedor|Identificador Contenedor o País+Patente (*)|String|
|IdentificadorAduana|Identificador Aduana|String|
|IdentificadorSalida|Identificador de Salida|String|



|**Nombre :**|InInicioCargaSuelta||
|---|---|---|
|**WebMethod Rel.**|InicioCargaSuelta||
|**Propiedad**|**Descripción**|**Tipo**|
|IdentificadorDispositivo|Identificador Dispositivo|String|
|IdentificadorDestinacion|Identificador Destinación|String|
|PaisPatente|País+Patente (*)|String|
|Fecha|Fecha de Inicio del circuito (corresponde a estado<br>ZGSA)|String|



|**Nombre :**|DatosATA||
|---|---|---|
|**WebMethod Rel.**|ConsultaDatosATA||
|**Propiedad**|**Descripción**|**Tipo**|
|CuitATA|CUIT del ATA|String|
|CodigoEstado|Código de Estado del Agente de Transporte|String|
|RazonSocial|Razón Social del ATA|String|



Página **9** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** 

###### Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0010-02.png)


|**Nombre :**|InNovedadDispositivo||
|---|---|---|
|**WebMethod Rel.**|NovedadDispositivo||
|**Propiedad**|**Descripción**|**Tipo**|
|IdentificadorDispositivo|Identificador Dispositivo|String(8)|
||Formato esperado: 3 caracteres prefijo de empresa<br>+ 5 caracteres alfanuméricos en mayúsculas.||
|TipoDispositivo|Código de tipo de dispositivo.<br>Según tabla de referencia TIPPEMA_DESC|String(1)|
|IdentificadorDispositivoInterno|Identificador interno del dispositivo.|String(30)|
|ModeloDispositivo|Identificador del modelo del dispositivo<br>Formato esperado: 3 caracteres prefijo de empresa<br>+ 5 caracteres alfanuméricos en mayúsculas.|String(8)|
|Novedad|“A” para Alta, “B” para Baja, “M” para Modificación|String(1)|



|**Nombre :**|InConsultaPemaPadron||
|---|---|---|
|**WebMethod Rel.**|ConsultaPemaPadron||
|**Propiedad**|**Descripción**|**Tipo**|
|IdentificadorDispositivo|Identificador Dispositivo|String(8)|
|EstadoDispositivo|Código de estado del dispositivo.|String(4)|
||Según tabla de referencia ETAPEMA_DESC||
|TipoDispositivo|Código de tipo de dispositivo.|String(1)|
||Según tabla de referencia TIPPEMA_DESC||



|**Nombre :**|RtaConsultaPemaPadron||
|---|---|---|
|**WebMethod Rel.**|ConsultaPemaPadron||
|**Propiedad**|**Descripción**|**Tipo**|
|Recibo|Objeto con el código y descripción del error por la<br>ejecución del método.<br>El código de error 0 (cero) indica ejecución ok.|Recibo|
|DispositivosPema|Array con el conjunto de los dispositivos que<br>cumplen con los parámetros indicados en la<br>ejecución del método|Array de Pema|



|Nombre :|Pema||
|---|---|---|
|WebMethod Rel.|ConsultaPemaPadron||
|Propiedad|Descripción|Tipo|
|Identificador|Identificador del Dispositivo|String(8)|
|Tipo|Código de tipo de dispositivo.<br>Según tabla de referencia TIPPEMA_DESC|String(1)|
|Estado|Código de estado actual del dispositivo.<br>Según tabla de referencia ETAPEMA_DESC|String(4)|
|FechaEstado|Fecha en la que el dispositivo asume el estado<br>actual|DateTime|
|IdentificadorInterno|Identificador interno del dispositivo|String(30)|
|FechaAlta|Fecha de alta del dispositivo en el padrón|DateTime|
|Observaciones|Texto con observaciones|String(50)|



Página **10** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** 

Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0011-02.png)


(*) En todos los casos donde se plantea País+Patente (carga suelta) se informará el código de país ISO 3166 alfa-2 concatenado con la patente del vehículo transportador. Por ejemplo: “ARXYZ123”. 

## **PROPIEDADES DE LA ESTRUCTURA AUTENTICACION** 

|**PROPIEDAD**|**DESCRIPCION**|**TIPO**|**VALOR**|**OBLIGATORIEDAD**|
|---|---|---|---|---|
|Cuit|Cuit del Agente|C(11)|Cuit del Agente de Conexión|S|
|TipoAgente|Tipo de Agente|C(4)|OTEN|S|
|UsuRol|Rol|C(4)|EXTE|S|
|Token|Token|-|Token devueltopor el  WsAA|S|
|Sign|Firma|-|Firma devueltopor el WsAA|S|



## **ERRORES / DESCRIPCION,  AUTENTICACION DEL USUARIO** 

Ante cualquier anomalía se retornará uno de los siguientes códigos de error 

|**ID VALIDACIÓN**|**NRO. ERROR**|**MENSAJE DE ERROR**|
|---|---|---|
|Operación|7004|Error Interno.|
|Usuario|7005|Token vencido|
|Usuario|7006|Debe ingresar la firma|
|Usuario|7007|Debe ingresar el token|
|Usuario|7008|Token Inválido|
|Usuario|7013|El Servicio no se corresponde con el informado en el Token|
|Usuario|7014|Cuit con elque desea operar no informado|
|Usuario|6005|CUIT,CUILy/o tipo de agente invalidopara el servicio|
|Usuario|6006|Rol invalidopara el tipo de agenteyel servicio solicitado|
|Usuario|6003|Validación de conexión no coincide con opciones seleccionadas|



Página **11** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0012-01.png)


## **FUNCIONALIDAD** 

La operatoria se basará en los siguientes conceptos: 

1. Los aplicativos de AFIP no accederán a ningún servidor externo para obtener o actualizar información. 

2. Los aplicativos de entidades externas actualizarán u obtendrán datos en las bases de datos de AFIP a través del uso de Web Services. 

3. Las rutas entre origen y destino se definen en forma única y centralizada. 

## **SECUENCIA DE EVENTOS ASOCIADOS** 

**1. Prestador** Colocará el dispositivo PEMA en el medio transportador y registrará el dato en su servidor. 

**2. Prestador** Actualizará la información en el servidor del SIM, consumiendo el Web  Service del SIM. Si es: **Contenedor** informa el Identificador de Contenedor utilizando el método del Web Service **_ActualizaDispositivo,_** estado dispositivo = “ZGSA”. 

**Carga suelta (Transitos)** debe utilizar el método del Web Service **_InicioCargaSuelta_** donde se informa 

PaísPatenteVehículo (código ISO 2 posiciones) + PatenteVehículo. 

Se entiende por Vehículo aquél medio de transporte donde se encuentra la Carga+Dispositivo por ejemplo: 

SemiRemolque      (1 dispositivo) Camión+Acoplado (2 dispositivos) El método InicioCargaSuelta inicializa el dispositivo en estado ZGSA. 

**3. SIM** - El Depositario de Origen realizará la Autorización de Egreso de Zona Primaria usando las transacciones SIM Forms o el Web Service de Salida de Zona Primaria. 

**4. Prestador** Actualizará los datos relativos a la Salida en su servidor, consumiendo el Web Service del SIM **_ConsultaDispositivo_** y actualizará el estado de la operación en el SIM (estado PDS = “PASA”) con el Web Service del SIM **_ActualizaDispositivo_** . 

**5. SIM** - Aduana realizará la Confirmación de Salida. 

**6. Prestador** Actualizará los datos relativos a la Salida en su servidor, consumiendo un Web Service del SIM **_ConsultaDispositivo_** . 

**7. Prestador** Actualizará la información en el servidor del SIM, consumiendo un Web Service del SIM **_ActualizaDispositivo_** estado dispositivo = “ZGAR”. 

**8. SIM** - Aduana ingresará el Arribo del Medio transportador a destino. 

**9. SIM** – **Traslados:** El Depositario de Destino realizará el Ingreso a Depósito. 

**Tránsitos:** El aduanero realizará la recuperación del Manifiesto. 

10. **Prestador** Procederá a desactivar el dispositivo PEMA y a desinstalarlo del medio transportador previa autorización por parte del CUMA. 

Actualizará su sistema y mediante el Web Service del SIM **_ActualizaDispositivo_** actualizará el estado del PEMA en el SIM. 

En resumen: 

- Para **contenedores** : El prestador deberá utilizar siempre el método **_ActualizaDispositivo_** . 

- Para **carga suelta** : El prestador asignará estado ZGSA al dispositivo mediante el método **_InicioCargaSuelta_** . Las posteriores actualizaciones del estado del dispositivo se harán con el método **_ActualizaDispositivo_** informando en forma concatenada [Código de País de Patente]+[Patente del vehículo] en el parámetro correspondiente al Contenedor (ej. “ARXYZ123”). 

Página **12** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** 

Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0013-02.png)


 

## **INTERACCIÓN PRESTADOR-SIM** 

El Prestador interactuará con el SIM a través de Web Services. 

A partir de la colocación del dispositivo y la actualización del estado (“ZGSA”) en el SIM, el Prestador deberá consultar al SIM los sucesivos cambios de estado del medio transportador y dispositivo a través del uso del Web Service **_ConsultaDispositivo_** . 

|**Web Service**|**Método**||
|---|---|---|
|**WDiaUtiDES**|Consulta Dispositivo|Consulta del Dispositivo asociado al Prestador|
||ConsultaContenedor|Consulta de Medios transportadores asociados al Prestador|
||ActualizaDispositivo|Actualización estado del dispositivo del Prestador|
||InicioCargaSuelta|Inicia circuito para carga suelta.|
|||Actualiza estado del dispositivo en ZGSA.|



### **Prestador de Dispositivo PEMA** 

Deberá desarrollar los clientes de WS para buscar los datos en el SIM y actualizar su sistema. 

### **Instalación del dispositivo [Prestador PEMA]** 

El **prestador** procederá a: 

- Instalar el dispositivo PEMA en el medio transportador 

- Activarlo 

- Actualizar la relación y estado Destinación+Medio transportador+PEMA en el SIM (vía WS). El estado del dispositivo será “ZGSA”. 

En el Web Service si es: 

**Contenedor** utiliza el método **_ActualizaDispositivo_** informando el Identificador de Contenedor 

**Carga suelta** utiliza el método **_InicioCargaSuelta_** donde debe informar PaísPatenteVehículo+PatenteVehículo concatenados. 

El PaísPatenteVehículo es el código ISO del país de 2 posiciones. 

Se entiende por Vehículo aquél medio de transporte donde se encuentra la Carga+Dispositivo por ejemplo: SemiRemolque      (1 dispositivo) 

Camión+Acoplado (2 dispositivos) 

### **Consulta Estado de la Destinación y respuesta al SIM [Prestador PEMA]** 

El prestador procederá a consultar el estado de la operación. 

Cuando se haya realizado la Salida de Zona Primaria (Autorización de Retiro), con estado = “SALI” tomará el dato consumiendo el Web Service **_ConsultaDispositivo_** para actualizar sus servidores y actualizará, consumiendo el Web Service del SIM **_ActualizaDispositivo,_** el estado del dispositivo en el SIM a “PASA”. 

### **Arribo a Zona Georeferencial de Arribo (Destino) [Prestador PEMA]** 

Al arribo a destino de la destinación, el prestador actualizará el estado del dispositivo vía Web Service **_ActualizaDispositivo_** (estado = “ZGAR”) si cuente con este dato. 

### **Desactivación / Retiro del dispositivo [Prestador PEMA]** 

El **prestador** procederá a: 

**1.** Verificar el estado de la asignación Destinación+Medio transportador+PEMA (WS) 

Página **13** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0014-01.png)


2. **SI [Estados correctos = “ARRI” / “INGR”]** 

   - **Y [CUMA autoriza liberación de dispositivo]** 

   - Desactiva dispositivo 

   - Retira dispositivo 

   - **SI NO** 

   - Espera decisión del área correspondiente 

   - **FIN SI.** 

3. Actualiza en el SIM (vía Web-Service) la relación y estado Destinación+Medio transportador+PEMA El estado del dispositivo será [“DISP”].si se retiró. 

### **Anomalías en el Dispositivo** 

Ante cualquier anomalía del Dispositivo que imposibilite su seguimiento, el prestador podrá actualizar el estado del mismo a “PFER” (erróneo) para detener cualquier operatoria posterior. 

### **Anulación de Autorización de Egreso de Zona Primaria** 

Cuando se anula una Salida de Zona Primaria, el SIM coloca a la operación en estado “ANUL”. 

El prestador deberá: 

1. Solicitar autorización a CUMA para poner el dispositivo en estado ”DISP” 

2. Poner el dispositivo en estado “DISP” 

3. Recomenzar la operación, es decir poner nuevamente en estado “ZGSA” al dispositivo. 

### **Desafectacion del dispositivo en zona georeferencial de salida [Prestador PEMA]** 

Cuando un dispositivo se encuentra en estado “ZGSA” se puede desafectar pasándolo a estado “DISP”. 

Página **14** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0015-01.png)


### **Diagrama de Eventos** 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0015-03.png)


## **WEBMETHODS** 

### **ActualizacionDispositivo** 

Actualización del Estado del dispositivo. 

```
<WebMethodAttribute(Description := "Actualizacion de un dispositivo DES.")>
Public Function ActualizaDispositivo( _
   ByVal argAutentica As Autenticacion,  _
   ByVal argDispositivo As InActualizaDispositivo _
) As Recibo
```

Página **15** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** 

Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0016-02.png)


###### **Estructura de los Parámetros de Entrada** 

```
POST /WDiaUtiDES.asmx HTTP/1.1
Host: localhost
Content-Type: application/soap+xml; charset=utf-8
Content-Length: length
```

```
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <ActualizaDispositivo xmlns="ar.gov.afip.dia.serviciosWeb.WDiaUtiDES">
      <argAutentica>
        <Cuit>string</Cuit>
        <TipoAgente>string</TipoAgente>
        <Rol>string</Rol>
        <Token>string</Token>
        <Sign>string</Sign>
      </argAutentica>
      <argDispositivo>
        <IdentificadorDispositivo>string</IdentificadorDispositivo>
        <IdentificadorDestinacion>string</IdentificadorDestinacion>
        <Contenedor>string</Contenedor>
        <Estado>string</Estado>
        <FechaEstado>string</FechaEstado>
      </argDispositivo>
    </ActualizaDispositivo>
  </soap12:Body>
</soap12:Envelope>
```

###### **Estructura del Resultado de Salida** 

```
HTTP/1.1 200 OK
Content-Type: application/soap+xml; charset=utf-8
Content-Length: length
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <ActualizaDispositivoResponse xmlns="ar.gov.afip.dia.serviciosWeb.WDiaUtiDES">
      <ActualizaDispositivoResult>
        <CodErr>int</CodErr>
        <DesError>string</DesError>
        <DescAdicErr>string</DescAdicErr>
      </ActualizaDispositivoResult>
    </ActualizaDispositivoResponse>
  </soap12:Body>
</soap12:Envelope>
```

###### **Parametros de Entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|**OBLIGATORIO**|**OBSERVACIONES**|
|---|---|---|---|---|
|IdentificadorDispositivo|Identificador|C(8)|S||



Página **16** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** 

Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0017-02.png)


||Dispositivo||||
|---|---|---|---|---|
|IdentificadorDestinacion|Identificador<br>Destinación|C(16)|S||
|Contenedor|Identificador<br>Contenedor|C(11)|S|Contenedor -> Id del contenedor<br>Carga Suelta -><br>CódigoPaísPatente+Patente<br>Código de país: ISO 3166 alfa-2|
|Estado|Estado del<br>Contenedor|C(4)|S|DISP (Disponible)<br>PASA (Prest.Conf)<br>PFER (Prest.Fuerza.Error)<br>ZGAR (Zona GeoRef.Arribo)<br>ZGSA (Zona GeoRef.Salida)|
|FechaEstado|Fecha de Estado|C(8)|S|dd/mm/aaaa|



###### **Resultado de Salida** 

##### **Estructura Recibo** 

|**PROPIEDAD**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|CodError|Código de Error|N(4)|
|DesError|Descripción del Error|C(255)|
|DescAdicErr|Descripción Adicional del Error|C(255)|



#### **Códigos de Error** 

|**NRO. ERROR**|**MENSAJE DE ERROR**|
|---|---|
|22|Campo obligatorio|
|6008|Lugar Operativo invalido para el CUIT y la aduana informados.|
|10007|Estado de la declaración sumaria no valido|
|10012|Deposito inexistente o inhabilitado para la aduana de conexión|
|10015|Código de aduana no valido o inexistente|
|10021|Código país no valido|
|10065|Ese identificador no corresponde a ninguna declaración|
|10238|Formato fecha inválido.|
|10558|Ya no hay mercaderia autorizada a egresar.|
|10566|Campo {Parámetro} longitud invalida.|
|10689|Estado de la declaracion detallada no valido.|
|10729|Numero de Salida inexistente o en estado invalido.|
|10775|Patente invalida|
|10780|El contenedor se encuentra afectado.|
|11048|Contenedor inexistente para la declaración|
|11899|CUIT $1 no registrado como prestador|
|11900|CUIT $1 no habilitado como prestador|
|12325|El dispositivo informado se encuentra activado|



Página **17** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** 

###### Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0018-02.png)


|12403|El dispositivo está en estado incorrecto debe ser :|
|---|---|
|12404|Dispositivo INEXISTENTE|
|12408|Ruta $1 INEXISTENTE o FUERA DE VIGENCIA|
|12409|El dispositivo se encuentra asignado.|
|12475|El vehiculo xxxx ya se encuentra afectado|
|12540|Contenedor xxxx no asociado a Declaracion xxxx|
|12562|Estado no permitido. Existen dispositivos con estado xxxx|
|12563|Existen dispositivos con estado distinto xxxx|
|12591|Dispositivo NO HABILITADO para su uso.|
|12592|PEMA tipo xxxx incorrecto para esta operacion|
|12623|Dispositivo asignado a otro Medio Transportador|
|20150|Destinación Inexistente.|
|20304|Procedimiento terminado OK.|
|30163|Codigo de aduana inexistente o no vigente|
|31167|Operacion prohibida, xxxx|
|31353|El campo $1 tiene un formato erroneo. Debe ser $2|
|42034|Falta dato obligatorio {Parámetro}|



Página **18** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** 

Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0019-02.png)


### **ConsultaContenedor** 

Consulta de contenedores Asociados. 

```
<WebMethodAttribute(Description := "Consulta de un Contenedor.")>
Public Function ConsultaContenedor( _
   ByVal argAutentica As Autenticacion,  _
   ByVal argContenedor As InContenedor _
) As RtaConsultaContenedor
```

###### **Estructura de los Parámetros de Entrada** 

```
POST /WDiaUtiDES.asmx HTTP/1.1
Host: localhost
Content-Type: application/soap+xml; charset=utf-8
Content-Length: length
```

```
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <ConsultaContenedor xmlns="ar.gov.afip.dia.serviciosWeb.WDiaUtiDES">
      <argAutentica>
        <Cuit>string</Cuit>
        <TipoAgente>string</TipoAgente>
        <Rol>string</Rol>
        <Token>string</Token>
        <Sign>string</Sign>
      </argAutentica>
      <argContenedor>
        <IdentificadorDestinacion>string</IdentificadorDestinacion>
        <IdentificadorDispositivo>string</IdentificadorDispositivo>
        <IdentificadorContenedor>string</IdentificadorContenedor>
        <EstadoOperacion>string</EstadoOperacion>
        <AduanaOrigen>string</AduanaOrigen>
      </argContenedor>
    </ConsultaContenedor>
  </soap12:Body>
</soap12:Envelope>
```

###### **Estructura del Resultado de Salida** 

```
HTTP/1.1 200 OK
Content-Type: application/soap+xml; charset=utf-8
Content-Length: length
```

```
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <ConsultaContenedorResponse xmlns="ar.gov.afip.dia.serviciosWeb.WDiaUtiDES">
      <ConsultaContenedorResult>
        <Recibo>
          <CodErr>int</CodErr>
          <DesError>string</DesError>
          <DescAdicErr>string</DescAdicErr>
```

Página **19** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0020-01.png)


```
        </Recibo>
        <Contenedores>
          <Contenedor>
            <IdentificadorDestinacion>string</IdentificadorDestinacion>
            <IdentificadorDispositivo>string</IdentificadorDispositivo>
            <IdentificadorContenedor>string</IdentificadorContenedor>
            <EstadoContenedor>string</EstadoContenedor>
            <IdentificadorSalida>string</IdentificadorSalida>
            <IdentificadorAduana>string</IdentificadorAduana>
            <IndUsaDES>string</IndUsaDES>
            <CUITPrestador>string</CUITPrestador>
            <EstadoOperacion>string</EstadoOperacion>
            <FechaEstadoOperacion>string</FechaEstadoOperacion>
            <FechaEstadoContenedor>string</FechaEstadoContenedor>
          </Contenedor>
          <Contenedor>
            <IdentificadorDestinacion>string</IdentificadorDestinacion>
            <IdentificadorDispositivo>string</IdentificadorDispositivo>
            <IdentificadorContenedor>string</IdentificadorContenedor>
            <EstadoContenedor>string</EstadoContenedor>
            <IdentificadorSalida>string</IdentificadorSalida>
            <IdentificadorAduana>string</IdentificadorAduana>
            <IndUsaDES>string</IndUsaDES>
            <CUITPrestador>string</CUITPrestador>
            <EstadoOperacion>string</EstadoOperacion>
            <FechaEstadoOperacion>string</FechaEstadoOperacion>
            <FechaEstadoContenedor>string</FechaEstadoContenedor>
          </Contenedor>
        </Contenedores>
      </ConsultaContenedorResult>
    </ConsultaContenedorResponse>
  </soap12:Body>
</soap12:Envelope>
```

###### **Parámetros de Entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|**OBLIGATORIO**|**OBSERVACIONES**|
|---|---|---|---|---|
|IdentificadorDestinacion|Identificador<br>Destinación|C(16)|N||
|IdentificadorDispositivo|Identificador<br>Dispositivo|C(8)|N||
|||||Contenedor -> Id del contenedor|
|IdentificadorContenedor|Identificador<br>Contenedor|C(11)|N|Carga Suelta -><br>CódigoPaísPatente+Patente<br>Código de país: ISO 3166 alfa-2|
|EstadoOperacion|Estado de la<br>Operación|C(4)|N||
|AduanaOrigen|Aduana de Origen|C(3)|N||



###### **SI [no se ingresa ningún parámetro]** 

Lista TODOS los contenedores relacionados al Prestador con su estado actual. 

###### **SI [Se ingresa IdentificadorDestinacion]** 

Lista TODOS los contenedores relacionados al Prestador para esa destinación. 

**SI [Se ingresa IdentificadorDestinacion + IdentificadorDispositivo]** 

Página **20** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** 

Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0021-02.png)


Lista TODOS los contenedores relacionados al Prestador para esa destinación+dispositivo. 

###### **SI [Se ingresa IdentificadorDestinacion + EstadoOperacion]** 

Lista TODOS los contenedores relacionados al Prestador para esa destinación + estado. 

Y así sucesivamente 

###### **Resultado de Salida** 

##### **Estructura RtaConsultaContenedor** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|Recibo|Recibo|Recibo|
|Contenedores|Array de Contenedores|Contenedor|



##### **Estructura Recibo** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|CodError|Código de Error|N(4)|
|DesError|Descripción del Error|C(255)|
|DescAdicErr|Descripción Adicional del Error|C(255)|



##### **Estructura Contenedor** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBSERVACIONES**|
|---|---|---|---|
|IdentificadorDestinacion|Identificador Destinación|C(16)||
|IdentificadorDispositivo|Identificador Dispositivo|C(8)||
|IdentificadorContenedor|Identificador Contenedor|C(11)|Contenedor -> Id del contenedor<br>Carga Suelta -><br>CódigoPaísPatente+Patente<br>Código de país: ISO 3166 alfa-2|
|EstadoContenedor|Estado del Contenedor|C(4)||
|IdentificadorSalida|Identificador de Salida|C(13)||
|IdentificadorAduana|Identificador de Aduana|C(3)||
|IndUsaDES|Indicador si usa PEMA|C(1)|S-> Si<br>N-> No|
|CUITPrestador|CUIT del Prestador|C(11)||
||||DISP (Disponible)<br>PASA (Prest.Conf)<br>PFER (Prest.Fuerza.Error)|
|EstadoOperacion|Estado de la Operación|C(4)|ZGAR (Zona GeoRef.Arribo)<br>ZGSA (Zona GeoRef.Salida)<br>SALI (Salida Autorizada)<br>SACO (Salida Confirmada)|



Página **21** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0022-01.png)


||||INGR (Ingresado)|
|---|---|---|---|
||||ARRI (Arribado)|
|FechaEstadoOperacion|Fecha de Estado de la Operación|C(8)|Formato : dd/mm/aaaa|
|FechaEstadoContenedor|Fecha de Estado del Contenedor|C(8)|Formato : dd/mm/aaaa|



#### **Códigos de Error** 

|NRO. ERROR|MENSAJE DE ERROR|
|---|---|
|10121|No hay datos para los criterios ingresados.|
|10566|Campo {Parámetro} longitud invalida.|



Página **22** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** 

Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0023-02.png)


### **ConsultaDispositivo** 

Consulta de un Dispositivo Asociado. 

```
<WebMethodAttribute(Description := "Consulta de un dispositivo DES.")>
Public Function ConsultaDispositivo( _
   ByVal argAutentica As Autenticacion,  _
   ByVal argIdentificadorDispositivo As String_
) As RtaConsultaDispositivo
```

#### **Estructura de los Parámetros de Entrada** 

```
POST /WDiaUtiDES.asmx HTTP/1.1
Host: localhost
Content-Type: application/soap+xml; charset=utf-8
Content-Length: length
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <ConsultaDispositivo xmlns="ar.gov.afip.dia.serviciosWeb.WDiaUtiDES">
      <argAutentica>
        <Cuit>string</Cuit>
        <TipoAgente>string</TipoAgente>
        <Rol>string</Rol>
        <Token>string</Token>
        <Sign>string</Sign>
      </argAutentica>
      <argIdentificadorDispositivo>string</argIdentificadorDispositivo>
    </ConsultaDispositivo>
  </soap12:Body>
</soap12:Envelope>
```

#### **Estructura del Resultado de Salida** 

```
HTTP/1.1 200 OK
Content-Type: application/soap+xml; charset=utf-8
Content-Length: length
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <ConsultaDispositivoResponse xmlns="ar.gov.afip.dia.serviciosWeb.WDiaUtiDES">
      <ConsultaDispositivoResult>
        <Recibo>
          <CodErr>int</CodErr>
          <DesError>string</DesError>
          <DescAdicErr>string</DescAdicErr>
        </Recibo>
        <Dispositivos>
          <Dispositivo>
            <CuitPrestador>string</CuitPrestador>
            <IdentificadorDispositivo>string</IdentificadorDispositivo>
```

Página **23** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0024-01.png)


```
            <EstadoOperacion>string</EstadoOperacion>
            <FechaEstadoOperacion>string</FechaEstadoOperacion>
            <IdentificadorDestinacion>string</IdentificadorDestinacion>
            <IdentificadorContenedor>string</IdentificadorContenedor>
            <IdentificadorAduana>string</IdentificadorAduana>
            <IdentificadorSalida>string</IdentificadorSalida>
          </Dispositivo>
          <Dispositivo>
            <CuitPrestador>string</CuitPrestador>
            <IdentificadorDispositivo>string</IdentificadorDispositivo>
            <EstadoOperacion>string</EstadoOperacion>
            <FechaEstadoOperacion>string</FechaEstadoOperacion>
            <IdentificadorDestinacion>string</IdentificadorDestinacion>
            <IdentificadorContenedor>string</IdentificadorContenedor>
            <IdentificadorAduana>string</IdentificadorAduana>
            <IdentificadorSalida>string</IdentificadorSalida>
          </Dispositivo>
        </Dispositivos>
      </ConsultaDispositivoResult>
    </ConsultaDispositivoResponse>
  </soap12:Body>
</soap12:Envelope>
```

###### **Parámetros de Entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|**OBLIGATORIO**|**OBSERVACIONES**|
|---|---|---|---|---|
|argIdentificadorDispositivo|Identificador del dispositivo|C(8)|S||



###### **Resultado de Salida** 

##### **Estructura RtaConsultaDispositivo** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|Recibo|Recibo|Recibo|
|Dispositivos|Array de Dispositivos|Dispositivo|



##### **Estructura Recibo** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|CodError|Código de Error|N(4)|
|DesError|Descripción del Error|C(255)|
|DescAdicErr|Descripcion Adicional del Error|C(255)|



##### **Estructura Dispositivo** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBSERVACIONES**|
|---|---|---|---|
|CuitPrestador|CUIT del Prestador|C(11)||



Página **24** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0025-01.png)


|IdentificadorDispositivo|Identificador Dispositivo|C(8)||
|---|---|---|---|
|EstadoOperacion|Estado de la Operación|C(4)|DISP (Disponible)<br>PASA (Prest.Conf)<br>PFER (Prest.Fuerza.Error)<br>ZGAR (Zona GeoRef.Arribo)<br>ZGSA (Zona GeoRef.Salida)<br>SALI (Salida Autorizada)<br>SACO (Salida Confirmada)<br>INGR (Ingresado)<br>ARRI (Arribado)|
|FechaEstadoOperacion|Fecha de Estado de la<br>Operación|C(8)|Formato : dd/mm/aaaa|
|IdentificadorDestinacion|Identificador Destinación|C(16)||
|IdentificadorContenedor|Identificador del Contenedor|C(11)|Contenedor -> Id del contenedor<br>Carga Suelta -><br>CódigoPaísPatente+Patente<br>Código de país: ISO 3166 alfa-2|
|IdentificadorAduana|Identificador Aduana|C(3)||
|IdentificadorSalida|Identificador de Salida|C(13)|Numero de Salida|



#### **Códigos de Error** 

|NRO. ERROR|MENSAJE DE ERROR|
|---|---|
|10121|No hay datos para los criterios ingresados.|
|20304|Procedimiento terminado OK.|
|42034|Falta dato obligatorio {Parámetro}|
|10566|Campo {Parámetro} longitud invalida.|



Página **25** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** 

Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0026-02.png)


### **InicioCargaSuelta** 

Inicio del circuito para Carga Suelta. Inicializa el Estado del dispositivo en ZGSA. 

```
<WebMethodAttribute(Description := "Inicializacion des circuito Carga
Suelta.")>
Public Function InicioCargaSuelta( _
   ByVal argAutentica As Autenticacion,  _
   ByVal argInicioCargaSuelta As InInicioCargaSuelta _
) As Recibo
```

###### **Estructura de los Parámetros de Entrada** 

```
POST /WDiaUtiDES.asmx HTTP/1.1
Host: localhost
Content-Type: application/soap+xml; charset=utf-8
Content-Length: length
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <InicioCargaSuelta xmlns="ar.gov.afip.dia.serviciosWeb.WDiaUtiDES">
      <argAutentica>
        <Cuit>string</Cuit>
        <TipoAgente>string</TipoAgente>
        <Rol>string</Rol>
        <Token>string</Token>
        <Sign>string</Sign>
      </argAutentica>
      <argInicioCargaSuelta>
        <IdentificadorDispositivo>string</IdentificadorDispositivo>
        <IdentificadorDestinacion>string</IdentificadorDestinacion>
        <PaisPatente>string</PaisPatente>
        <Fecha>string</Fecha>
      </argInicioCargaSuelta>
    </InicioCargaSuelta>
  </soap12:Body>
</soap12:Envelope>
```

###### **Estructura del Resultado de Salida** 

```
HTTP/1.1 200 OK
Content-Type: application/soap+xml; charset=utf-8
Content-Length: length
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <InicioCargaSueltaResponse xmlns="ar.gov.afip.dia.serviciosWeb.WDiaUtiDES">
      <InicioCargaSueltaResult>
        <CodErr>int</CodErr>
        <DesError>string</DesError>
        <DescAdicErr>string</DescAdicErr>
```

Página **26** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0027-01.png)


```
      </InicioCargaSueltaResult>
    </InicioCargaSueltaResponse>
  </soap12:Body>
</soap12:Envelope>
```

###### **Parametros de Entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|**OBLIGATORIO**|**OBSERVACIONES**|
|---|---|---|---|---|
|IdentificadorDispositivo|Identificador Dispositivo|C(8)|S||
|IdentificadorDestinacion|Identificador Destinación|C(16)|S||
|||||Se informan concatenados el código de|
|PaisPatente|País de la patente + Patente|C(11)|S|<br>país de la patente (ISO de 2 posiciones)<br>+ la patente del vehículo.|
|Fecha|Fecha (corresponde a la<br>fecha del estado ZGSA)|C(8)|S|dd/mm/aaaa|



###### **Resultado de Salida** 

##### **Estructura Recibo** 

|**PROPIEDAD**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|CodError|Código de Error|N(4)|
|DesError|Descripción del Error|C(255)|
|DescAdicErr|Descripción Adicional del Error|C(255)|



#### **Códigos de Error** 

|**NRO. ERROR**|**MENSAJE DE ERROR**|
|---|---|
|36|Valor Invalido|
|6008|Lugar Operativo invalido para el CUIT y la aduana informados.|
|10007|Estado de la declaración sumaria no valido|
|10012|Deposito inexistente o inhabilitado para la aduana de conexión|
|10015|Código de aduana no valido o inexistente|
|10021|Código país no valido|
|10065|Ese identificador no corresponde a ninguna declaración|
|10238|Formato fecha inválido.|
|10558|Ya no hay mercaderia autorizada a egresar.|
|10566|Campo {Parámetro} longitud invalida.|
|10689|Estado de la declaracion detallada no valido.|
|10729|Numero de Salida inexistente o en estado invalido.|
|10775|Patente invalida|
|10780|El contenedor se encuentra afectado.|
|11048|Contenedor inexistente para la declaración|



Página **27** de **38** 

#### **WebService - Actualización y Consulta Prestador PEMA** 

###### Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0028-02.png)


|11899|CUIT $1 no registrado como prestador|
|---|---|
|11900|CUIT $1 no habilitado como prestador|
|12325|El dispositivo informado se encuentra activado|
|12403|El dispositivo está en estado incorrecto debe ser :|
|12404|Dispositivo INEXISTENTE|
|12408|Ruta $1 INEXISTENTE o FUERA DE VIGENCIA|
|12409|El dispositivo se encuentra asignado.|
|12475|El vehiculo xxxx ya se encuentra afectado|
|12482|La Declaracion informada no contiene mercaderia suelta|
|12540|Contenedor xxxx no asociado a Declaracion xxxx|
|12562|Estado no permitido. Existen dispositivos con estado xxxx|
|12563|Existen dispositivos con estado distinto xxxx|
|12591|Dispositivo NO HABILITADO para su uso|
|12592|PEMA tipo xxxx incorrecto para esta operacion|
|12623|Dispositivo asignado a otro Medio Transportador|
|20150|Destinación Inexistente.|
|20304|Procedimiento terminado OK.|
|30163|Codigo de aduana inexistente o no vigente|
|31167|Operacion prohibida, xxxx|
|42034|Falta dato obligatorio {Parámetro}|



Página **28** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** 

Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0029-02.png)


### **ConsultaDatosATA** 

Consulta de Datos de Agentes de Transporte Aduanero (ATA). 

[Visual Basic] 

<u><WebMethodAttribute(Description := "Consulta de Datos de Agentes de Transporte Aduanero (ATA)")></u> Public Function ConsultaDatosATA( _ ByVal argAutentica As **Autenticacion** ,  _ ByVal argCuitATA As String _ ) As **RtaConsultaDatosATA** 

#### **Estructura de los Parámetros de Entrada** 

```
POST /Net2.0/WS/WDiaUtiDES/WDiaUtiDES/WDiaUtiDES.asmx HTTP/1.1
Host: localhost
Content-Type: text/xml; charset=utf-8
Content-Length: length
SOAPAction: "ar.gov.afip.dia.serviciosWeb.WDiaUtiDES/ConsultaDatosATA"
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <ConsultaDatosATA xmlns="ar.gov.afip.dia.serviciosWeb.WDiaUtiDES">
      <argAutentica>
        <Cuit>string</Cuit>
        <TipoAgente>string</TipoAgente>
        <Rol>string</Rol>
      </argAutentica>
      <argCuitATA>string</argCuitATA>
    </ConsultaDatosATA>
  </soap:Body>
</soap:Envelope>
```

#### **Estructura del Resultado de Salida** 

```
HTTP/1.1 200 OK
Content-Type: text/xml; charset=utf-8
Content-Length: length
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <ConsultaDatosATAResponse xmlns="ar.gov.afip.dia.serviciosWeb.WDiaUtiDES">
      <ConsultaDatosATAResult>
        <Recibo>
          <CodErr>int</CodErr>
          <DesError>string</DesError>
          <DescAdicErr>string</DescAdicErr>
        </Recibo>
        <DatosATA>
          <CuitATA>string</CuitATA>
          <CodigoEstado>string</CodigoEstado>
```

Página **29** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0030-01.png)


```
          <RazonSocial>string</RazonSocial>
        </DatosATA>
      </ConsultaDatosATAResult>
    </ConsultaDatosATAResponse>
  </soap:Body>
</soap:Envelope>
```

###### **Parámetros de Entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|**OBLIGATORIO**|**OBSERVACIONES**|
|---|---|---|---|---|
|argCuitATA|CUIT del Agente de<br>Transporte|C(11)|S||



###### **Resultado de Salida** 

##### **Estructura RtaConsultaDatosATA** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|Recibo|Recibo|Recibo|
|DatosATA|Datos del Agente de Ttransporte|DatosATA|



##### **Estructura Recibo** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|CodError|Código de Error|N(4)|
|DesError|Descripción del Error|C(255)|
|DescAdicErr|Descripcion Adicional del Error|C(255)|



##### **Estructura DatosATA** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBSERVACIONES**|
|---|---|---|---|
|CuitATA|CUIT del Agente de<br>Ttransporte|C(11)||
|CodigoEstado|Código de Estado del Agente<br>de Transporte|C(4)||
|RazonSocial|Razón Social del Agente de<br>Transporte|C(55)||



#### **Códigos de Error** 

|**NRO. ERROR**|**MENSAJE DE ERROR**|
|---|---|
|10121|No hay datos para los criterios ingresados|



Página **30** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** 

Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0031-02.png)


|20304|Procedimiento terminado OK.|
|---|---|
|20714|El CUIT ingresado es inválido|
|27045|Formato de CUIT Invalido|
|42034|Falta dato obligatorio {Parámetro}|



#### **Tabla de Códigos de Estado del ATA** 

|**NROERROR**|**MENSAJE DE ERROR**|
|---|---|
|HABI|Habilitado|
|SUSP|Suspendida|
|BAJA|Baja|
|BASU|Baja suspendida|
|FAGA|Falta Garantia de Actuacion|
|PROV|Alta Provisoria|



Página **31** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0032-01.png)


### **NovedadDispositivo** 

Informa las altas, bajas y modificaciones al padrón de dispositivos. 

Con respecto a la obligatoriedad de los parámetros: 

- IdentificadorDispositivo y Novedad son siempre obligatorios. 

- Los demás parámetros (TipoDispositivo, IdentificadorDispositivoInterno y ModeloDispositivo) son obligatorios para las altas y para las modificaciones; para las bajas son ignorados. 

Los modelos de dispositivos se encuentran registrados para cada empresa prestadora y ese registro es mantenido por la Dirección de Reingeniería de Procesos Aduaneros o el CUMA (a definir al momento de escribir este documento) de acuerdo a la informado por cada empresa. 

[Visual Basic] <WebMethod(Description:="Altas, Bajas y Modificaciones de Dispositivos")> _ 

Public Function NovedadDispositivo (ByVal argAutentica As Autenticacion, ByVal argNovedadDispositivo As InNovedadDispositivo) As Recibo 

#### **Estructura de los Parámetros de Entrada** 

```
POST /Net2.0/WS/WDiaUtiDES/WDiaUtiDES/WDiaUtiDES.asmx HTTP/1.1
Host: localhost
Content-Type: text/xml; charset=utf-8
Content-Length: length
SOAPAction: "ar.gov.afip.dia.serviciosWeb.WDiaUtiDES/NovedadDispositivo"
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <NovedadDispositivo xmlns="ar.gov.afip.dia.serviciosWeb.WDiaUtiDES">
      <argAutentica>
        <Cuit>string</Cuit>
        <TipoAgente>string</TipoAgente>
        <Rol>string</Rol>
      </argAutentica>
      <argNovedadDispositivo>
        <IdentificadorDispositivo>string</IdentificadorDispositivo>
        <TipoDispositivo>string</TipoDispositivo>
        <IdentificadorDispositivoInterno>string</IdentificadorDispositivoInterno>
        <ModeloDispositivo>string</ModeloDispositivo>
        <Novedad>string</Novedad>
      </argNovedadDispositivo>
    </NovedadDispositivo>
  </soap:Body>
</soap:Envelope>
```

#### **Estructura del Resultado de Salida** 

```
HTTP/1.1 200 OK
Content-Type: text/xml; charset=utf-8
Content-Length: length
```

Página **32** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0033-01.png)


```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <NovedadDispositivoResponse xmlns="ar.gov.afip.dia.serviciosWeb.WDiaUtiDES">
      <NovedadDispositivoResult>
        <CodErr>int</CodErr>
        <DesError>string</DesError>
        <DescAdicErr>string</DescAdicErr>
      </NovedadDispositivoResult>
    </NovedadDispositivoResponse>
  </soap:Body>
</soap:Envelope>
```

###### **Parámetros de Entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argAutentica|Autenticación del usuario|Autenticacion|
|argNovedadDispositivo|Información requerida para el método|InNovedadDispositivo|



##### **Estructura InNovedadDispositivo** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBSERVACIONES**|
|---|---|---|---|
|IdentificadorDispositivo|Identificador del dispositivo|C(8)|Siempre se espsran 8 caracteres.<br>El formato esperado es:<br>- Los 3 primeros dígitos del prefijo de la<br>empresa<br>- Los siguientes 5 alfanuméricos en<br>mayúsculas<br>Ejemplo: SIF1234A|
|TipoDispositivo|Código de tipo de dispositivo.|C(1)|Según tabla de referencia<br>TIPPEMA_DESC|
|IdentificadorDispositivoInterno|Identificador interno del dispositivo|C(30)||
|ModeloDispositivo|Identificador del modelo del<br>dispositivo|C(8)|Siempre se espsran 8 caracteres.<br>El formato esperado es:<br>- Los 3 primeros dígitos del prefijo de la<br>empresa<br>- Los siguientes 5 alfanuméricos en<br>mayúsculas<br>Ejemplo: SIF123M1<br>Debe estar registrado previamente<br>como modelo asociado a la empresa de<br>conexión.|
|Novedad|Indicador de la novedad|C(1)|“A” para Alta, “B” para Baja, “M” para<br>Modificación|



_Las tablas de referencia se consultan con el webservice wgestabref_ 

Página **33** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** 

Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0034-02.png)


###### **Resultado de Salida** 

##### **Estructura Recibo** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|CodError|Código de Error|N(4)|
|DesError|Descripción del Error|C(255)|
|DescAdicErr|Descripcion Adicional del Error|C(255)|



#### **Códigos de Error** 

|**NRO. ERROR**|**MENSAJE DE ERROR**|
|---|---|
|0|Procedimiento terminado OK|
|53|Tabla de orientacion xxx con codigo nacional xxx inexistente|
|10566|Campo xxx, longitud invalida|
|11891|El identificador PEMA no corresponde a la empresa de conexion|
|11892|Tipo de dispositivo informado invalido|
|11893|Modelo de dispositivo no registrado para la empresa de conexion|
|11894|Modelo de dispositivo no habilitado|
|11895|Numero interno de dispositivo ya informado|
|11896|Dispositivo xxx no pertenece al CUIT xxx|
|11897|Modelo de dispositivo xxx no pertenece al CUIT xxx|
|11898|Prefijo inexistente para la empresa de conexión|
|12404|Dispositivo INEXISTENTE|
|30838|El dispositivo se encuentra en estado xxx|
|30839|ERROR - Dispositivo informado mas de una vez|
|31353|El campo $1 tiene un formato erroneo. Debe ser $2|
|31721|CUIT Prestador no registrado como ISTA|
|31722|CUIT Prestador no habilitado como ISTA|
|42034|Falta dato obligatorio {Parámetro}|



Página **34** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** 

Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0035-02.png)


### **ConsultaPemaPadron** 

Retorna listado con la información de los dispositivos que se encuentran registrados en el padrón para el CUIT del prestador que realiza la consulta. 

Todos los parámetros son optativos. 

[Visual Basic] 

<WebMethod(Description:="Consulta del padron de PEMAs")> _ 

Public Function ConsultaPemaPadron(ByVal argAutentica As Autenticacion, ByVal argConsultaPemaPadron As InConsultaPemaPadron) As RtaConsultaPemaPadron 

#### **Estructura de los Parámetros de Entrada** 

```
POST /Net2.0/WS/WDiaUtiDES/WDiaUtiDES/WDiaUtiDES.asmx HTTP/1.1
Host: localhost
Content-Type: text/xml; charset=utf-8
Content-Length: length
SOAPAction: "ar.gov.afip.dia.serviciosWeb.WDiaUtiDES/ConsultaPemaPadron"
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <ConsultaPemaPadron xmlns="ar.gov.afip.dia.serviciosWeb.WDiaUtiDES">
      <argAutentica>
        <Cuit>string</Cuit>
        <TipoAgente>string</TipoAgente>
        <Rol>string</Rol>
      </argAutentica>
      <argConsultaPemaPadron>
        <IdentificadorDispositivo>string</IdentificadorDispositivo>
        <EstadoDispositivo>string</EstadoDispositivo>
        <TipoDispositivo>string</TipoDispositivo>
      </argConsultaPemaPadron>
    </ConsultaPemaPadron>
  </soap:Body>
</soap:Envelope>
```

#### **Estructura del Resultado de Salida** 

```
HTTP/1.1 200 OK
Content-Type: text/xml; charset=utf-8
Content-Length: length
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <ConsultaPemaPadronResponse xmlns="ar.gov.afip.dia.serviciosWeb.WDiaUtiDES">
      <ConsultaPemaPadronResult>
        <Recibo>
          <CodErr>int</CodErr>
```

Página **35** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0036-01.png)


```
          <DesError>string</DesError>
          <DescAdicErr>string</DescAdicErr>
        </Recibo>
        <DispositivosPema> (Array de Pema)
          <Pema>
            <Identificador>string</Identificador>
            <Tipo>string</Tipo>
            <Estado>string</Estado>
            <FechaEstado>dateTime</FechaEstado>
            <IdentificadorInterno>string</IdentificadorInterno>
            <IdentificadorModelo>string</IdentificadorModelo>
            <FechaAlta>dateTime</FechaAlta>
            <Observaciones>string</Observaciones>
          </Pema>
        </DispositivosPema>
      </ConsultaPemaPadronResult>
    </ConsultaPemaPadronResponse>
  </soap:Body>
</soap:Envelope>
```

###### **Parámetros de Entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argAutentica|Autenticación del usuario|Autenticacion|
|argConsultaPemaPadron|Información requerida para el método|InConsultaPemaPadron|



##### **Estructura InConsultaPemaPadron** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBSERVACIONES**|
|---|---|---|---|
|IdentificadorDispositivo|Identificador del dispositivo|C(8)||
|EstadoDispositivo|Código de estado del dispositivo|C(4)|Según tabla de referencia<br>ETAPEMA_DESC|
|TipoDispositivo|Código de tipo del dispositivo.|C(1)|Según tabla de referencia<br>TIPPEMA_DESC|



_Las tablas de referencia se consultan con el webservice wgestabref_ 

###### **Resultado de Salida** 

##### **Estructura RtaConsultaPemaPadron** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|Recibo|Código y descripción del error.|Recibo|
|DispositivosPema|Listado de dispositivos consultados|Array de tipo Pema|



##### **Estructura Recibo** 

**ATRIBUTO DESCRIPCIÓN TIPO** 

Página **36** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** 

Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0037-02.png)


|CodError|Código de Error|N(4)|
|---|---|---|
|DesError|Descripción del Error|C(255)|
|DescAdicErr|Descripcion Adicional del Error|C(255)|



##### **Estructura Pema** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|Identificador|Identificador del dispositivo|C(8)|
|Tipo|Código de tipo de dispositivo.<br>Según tabla de referencia TIPPEMA_DESC|C(1)|
|Estado|Código de estado actual del dispositivo.<br>Según tabla de referencia ETAPEMA_DESC|C(4)|
|FechaEstado|Fecha en la que el dispositivo asume el estado actual|DateTime|
|IdentificadorInterno|Identificador interno del dispositivo|C(30)|
|FechaAlta|Fecha de alta del dispositivo en el padrón|DateTime|
|Observaciones|Texto con observaciones|C(50)|



_Las tablas de referencia se consultan con el webservice wgestabref_ 

#### **Códigos de Error** 

|**NRO. ERROR**|**MENSAJE DE ERROR**|
|---|---|
|0|Procedimiento terminado OK|
|10121|No hay datos para los criterios ingresados|



Página **37** de **38** 

**WebService - Actualización y Consulta Prestador PEMA** Manual del desarrollador 


![](images/WDIAUTIDES__ManualDesarrollador-WdiaUtiDEs.pdf-0038-01.png)


### **Dummy** 

Validación de Estructura 

[Visual Basic] Public Function Dummy() As WsDummyResponse 

###### **Método Dummy para verificación de funcionamiento** 

A través del WebMethod _Dummy_ se accede a la verificación del funcionamiento de la infraestructura con respecto a : 

- Servidor de Aplicación. 

- Servidor de Tiket. 

- Servidor de Base de Datos. 

El WebMethod devolverá en cada caso un “OK” si es correcto o un “NO” en caso contrario. 

###### **Resultado de Salida** 

```
HTTP/1.1 200 OK
Content-Type: application/soap+xml; charset=utf-8
Content-Length: length
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <DummyResponse xmlns="ar.gov.afip.dia.serviciosWeb.WDiaUtiDES">
      <DummyResult>
        <appserver>string</appserver>
        <dbserver>string</dbserver>
        <authserver>string</authserver>
      </DummyResult>
    </DummyResponse>
  </soap12:Body>
</soap12:Envelope>
```

###### **Estructura WsDummyResponse (Resultado de llamada al WebMethod)** 

|**ATRIBUTO**|**DESCRIPCION**|**TIPO**|
|---|---|---|
|Appserver|Resp. Servidor de Aplicación.|C(2)|
|Dbserver|Resp. Servidor de Base de Datos.|C(2)|
|Authserver|Resp. Servidor de Tiket|C(2)|



Página **38** de **38** 

