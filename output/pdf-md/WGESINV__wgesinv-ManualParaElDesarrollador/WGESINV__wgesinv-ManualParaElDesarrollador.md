---
source_pdf: WGESINV__wgesinv-ManualParaElDesarrollador.pdf
pages: 45
---

> **Fuente original:** [WGESINV__wgesinv-ManualParaElDesarrollador.pdf](../../assets/pdf/WGESINV__wgesinv-ManualParaElDesarrollador.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.

**WebService MANUAL DEL DESARROLLADOR Consulta y Desbloqueo de Despachos (WGesINV)** 

**AFIP-SDG SIT DI INAD** 

**WebService WGesINV** 

MANUAL DEL DESARROLLADOR 

Consulta y Desbloqueo de Despachos 

Revisión correspondiente al 11 de Diciembre de 2020 

|||**His**|**torial de modificaciones**|
|---|---|---|---|
|**Ver**|**Fecha**|**Edición**|**Descripción**|
|1.0|16/06/2010|R.Benveniste|Versión inicial del documento|
|1.1|14/10/2010|R.Benveniste|Se incorpora la estructura Reversiones en ConsultaDespachosPendientes|
|1.2|01/11/2010|R.Benveniste|Se incorpora la estructura Rectificaciones en ConsultaDespachosPendientes|
|1.3|09/12/2010|R.Benveniste|Se modificó la longitud de varios elementos para soportar el valor<br>“NO_VALIDA”|
|1.4|11/01/2011|R.Benveniste|Se eliminó invDatoTercero por solicitud del INV|
|1.5|23/02/2011|R.Benveniste|Se incorporó la estructura RectificacionesPaisDestino en<br>ConsultaDespachosPendientes|
|1.6|20/07/2015|J. Rojas|Modificación de tipo de datos en ConsultaDespachosPendientes|
|1.7|28/10/2016|R.Benveniste|Se incorporan los métodos relativos a VUCEA.<br>Se corrige el formato de algunos datos|
|1.8|04/11/2016|R.Benveniste|Modificación tipo de dato del atributo Estado|



Página 1 de 45 

###### **WebService** 

||||**MANUAL DEL DESARROLLADOR**<br>**Consulta y Desbloqueo de Despachos (WGesINV)**|
|---|---|---|---|
|1.9|10/11/2016|R.Benveniste|Modificación de los atributos NroTramite y IdDestinacion del método<br>AsignarEstadoVUCEA|
||11/12/20|A. C. Mendoza|Se incorpora el metodo ConsultaIdTransaccionDespacho|



Página 2 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0003-00.png)


###### **WebService** 

###### **MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

## **Contenido** 

|**ANTECEDENTES..........................................................................................................................................................................4**|
|---|
|**INTRODUCCIÓN..........................................................................................................................................................................4**|
|OBJETIVO YALCANCE|
|....................................................................................................................................................................4|
|PRERREQUISITOS:<br>...........................................................................................................................................................................4|
|**WS DE NEGOCIO.........................................................................................................................................................................5**|
|ESPECIFICACIONES DEL<br>|
|SERVICIO....................................................................................................................................................5|
|ESTRUCTURAS................................................................................................................................................................................7|
|PROPIEDADES DE LA ESTRUCTURA<br>|
|AUTENTICACION.......................................................................................................................15|
|ERRORES/ DESCRIPCION,  AUTENTICACION DEL|
|USUARIO.............................................................................................................15|
|FUNCIONALIDAD<br>|
|...........................................................................................................................................................................16_Secuencia_|
|_de Eventos asociados...........................................................................................................................................16_|
|_Interacción INV-SIM.............................................................................................................................................................16_|
|_Resumen................................................................................................................................................................................16_|
|INV.................................................................................................................................................................................................... 16|
|WebMethods...................................................................................................................................................................................... 17|
|_AprobarDespacho.................................................................................................................................................................17_|
|Estructura de los Parámetros de Entrada............................................................................................................................................17<br>|
|Estructura del Resultado de Salida.....................................................................................................................................................17|
|Parámetros de Entrada..................................................................................................................................................................18|
|Resultado de Salida.......................................................................................................................................................................18|
|_DenegarDespacho.................................................................................................................................................................20_|
|Estructura de los Parámetros de Entrada............................................................................................................................................20|
|Estructura del Resultado de Salida.....................................................................................................................................................20|
|Parámetros de Entrada..................................................................................................................................................................21|
|Resultado de Salida.......................................................................................................................................................................21|
|_ConsultaDespachosPendientes.............................................................................................................................................23_|
|Estructura de los Parámetros de Entrada............................................................................................................................................23|
|Parámetros de Entrada.......................................................................................................................................................................23|
|Estructura del Resultado de Salida.....................................................................................................................................................23|
|Resultado de Salida.......................................................................................................................................................................26|
|_ConsultaVUCEAPendientes..................................................................................................................................................31_|
|Estructura de los Parámetros de Entrada............................................................................................................................................31|
|Parámetros de Entrada.......................................................................................................................................................................31|
|Estructura del Resultado de Salida.....................................................................................................................................................32|
|Resultado de Salida.......................................................................................................................................................................33|
|_AsignarEstadoVUCEA..........................................................................................................................................................35_|
|Estructura de los Parámetros de Entrada............................................................................................................................................35<br>|
|Parámetros de Entrada..................................................................................................................................................................36<br>|
|Resultado de Salida.......................................................................................................................................................................38|
|_ConsultaIdTransaccionDespacho...............................................................................................................................................................39_|
|Estructura de los Parámetros de Entrada............................................................................................................................................40|
|Parámetros de Entrada..................................................................................................................................................................40|
|Resultado de Salida.......................................................................................................................................................................41|
|_Metodo Dummy.....................................................................................................................................................................42_|
|_Tablas de Referencia.............................................................................................................................................................44_<br>Idtifid C44|
|encaor ampo..........................................................................................................................................................................<br>Identificador Rubro............................................................................................................................................................................45|



Página 3 de 45 

**WebService MANUAL DEL DESARROLLADOR** 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0004-01.png)


**Consulta y Desbloqueo de Despachos (WGesINV)** 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0004-03.png)


# **<mark>ANTECEDENTES</mark>** 

Documento **funcional INV6** generado por la Div. Desarrollo de Sistemas del Arancel Aduanero. 

# **<mark>INTRODUCCIÓN</mark>** 

## **<u>OBJETIVO Y ALCANCE</u>** 

Presentar los lineamientos para el consumo del WS “WGesINV” por parte del INV (Instituto Nacional de Vitivinicultura) permitiendo a través de este medio: 

1. Consultar despachos pendientes de recepción de la aprobación de su desbloqueo. 

2. Consulta de Formularios pendientes de aprobación o rechazo cargados en la VUCEA. 3. 

   - Aprobación o rechazo de Formularios cargados en la VUCEA 

4. Aprobación del desbloqueo del despacho. 

5. Denegación del desbloqueo del despacho 

6. Consultar Id de Transacción de Despacho 

## **<u>PRERREQUISITOS:</u>** 

Para poder invocar al WS, AFIP cuenta con otro WS de autenticación donde previamente deberá gestionar el ticket de Conexión con el cual será validado el ingreso al WS de negocio. 

La información de cómo gestionar el ticket y los certificados correspondientes se encuentran en los siguientes link: 

- Consideraciones Generales: http://www.afip.gob.ar/ws/#wes 

- WSAA - WebService de Autenticación y Autorización: http://www.afip.gob.ar/ws/#WSAA 

Por cualquier consulta referida al proceso de Autenticación y Autorización de WS en el ambiente de homologación dirigir mail a la siguiente dirección de correo: webservices@afip.gob.ar 

Página 4 de 45 

**WebService MANUAL DEL DESARROLLADOR** 

**Consulta y Desbloqueo de Despachos (WGesINV)** 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0005-02.png)


# **<mark>WS DE NEGOCIO</mark>** 

## **ESPECIFICACIONES DEL SERVICIO** 

|Nombre<br>NameSpace|WGesINV.asmx<br>ar.gov.afip.dia.serviciosWeb.W|GesINV||||
|---|---|---|---|---|---|
||Testing|https://testdi|a.homo.afip.gob.a|r/Dia/Ws/WGesI|NV/WGesINV.asmx|
|Ubicación|Producción|https://servic|ios3.arca.gob.ar/|Dia/Ws/WGesINV|/WGesINV.asmx|
|WebMethods||Descripción|Aprobación del des|bloqueo del despach|o|
||||Parámetro|Descripción|Tipo|
||||argAutentica|Autenticación|Autenticacion|
|||Parámetros<br>de Entrada|argAprobarDespach|o<br>Parametros.Ing|InAprobarDespacho|
||AprobarDespacho|Resultado de<br>Salida|Estructura RtaApro|barDespacho||
||DenegarDespacho|Descripción|Denegación del des|bloqueo del despac|ho|
||||Parámetro|Descripción|Tipo|
||||argAutentica|Autenticación|Autenticacion|
|||Parámetros<br>de Entrada|argDenegarDespac|ho Parametros.Ing|InDenegarDespacho|
|||Resultado de<br>Salida|Estructura Recibo|||
||ConsultaDespachosPendient<br>es|Descripción|Consulta despacho|spendientes||
||||Parámetro|Descripción<br>T|ipo|
||||argAutentica|Autenticación<br>A|utenticacion|
|||Parámetros<br>de Entrada|argIdTransaccion|Identificador<br>Transacción<br>L|ong|
|||Resultado de<br>Salida|RtaDespachosPend|ientes||
||ConsultaVUCEAPendientes|Descripción|Consulta de Formul|arios VUCEA Pendi|entes|
||||Parámetro|Descripción|Tipo|
|||Parámetros||||
|||de Entrada|argAutentica|Autenticación|Autenticacion|



Página 5 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0006-00.png)


###### **WebService** 

###### **MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0006-04.png)


|||argIdTransaccion|Identificador<br>Transacción|Long|
|---|---|---|---|---|
||Resultado de<br>Salida|RtaDespachosPendi|entes||
|AsignarEstadoVUCEA|Parámetros<br>de Entrada|Parámetro|Descripción|Tipo|
|||argAutentica|Autenticación|Autenticacion|
|||ArgAsignarEstadoV<br>UCEA|Parametros Ing.|InAsignarEstadoVU<br>CEA|
||Resultado<br>de Salida||||
|Dummy|Descripción|Devuelve el Estado d|e Estructura||
||Resultado<br>de Salida|Estructura WSDumm|yResponse||
|ConsultaIdTransaccionDesp<br>acho|Descripción|Devuelve el Id de Tra|nsaccion||
||Parámetros<br>de Entrada|Parámetro|Descripción|Tipo|
|||argAutentica|Autenticación|Autenticacion|
|||argIdDespacho|Identificador<br>Despacho|Long|
||Resultado<br>de Salida|RtaIdTransaccion|||



Página 6 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0007-00.png)


###### **WebService MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

## **ESTRUCTURAS** 

|Nombre :|Autenticacion||
|---|---|---|
|WebMethod Rel.|(Todos)||
|Propiedad|Descripción|Tipo|
|Cuit|Cuit del Agente de Conexión|C(11)|
|TipoAgente|Tipo de Agente|C(4)|
|Rol|Rol del Agente|C(4)|
|Token|Token|C(1000)|
|Sign|Firma|C(1000)|



|Nombre :|InAprobarDespacho||
|---|---|---|
|WebMethod Rel.|AprobarDespacho||
|Propiedad|Descripción|Tipo|
|Aduana|Identificador Aduana|C(3)|
|IdDestinacion|Identificador Destinación|C(16)|
|IdAutorizacionINV|Identificador Autorización INV|N(10)|
|IdUsuarioDesbloqueo|Identificador del Usuario Responsable del Desbloqueo|C(11)|
|Nombre :|InDenegarDespacho||
|WebMethod Rel.|DenegarDespacho||
|Propiedad|Descripción|Tipo|
|Aduana|Identificador Aduana|C(3)|
|IdDestinacion|Identificador Destinación|C(16)|
|IdUsuarioDenegacion|Identificador del Usuario Responsable de la Denegación|C(11)|
|MotivoDenegacion|Motivo de Denegación|C(500)|
|Nombre :|RtaAprobarDespacho||



WebMethod Rel. AprobarDespacho 

Página 7 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0008-00.png)


###### **WebService MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

|Propiedad|Descripción|Tipo|
|---|---|---|
|Recibo||Recibo|
|NroSecuencia|Número de Secuencia|N(9)|
|Nombre :|Recibo||
|WebMethod Rel.|Todos||
|Propiedad|Descripción|Tipo|
|CodErr|Código de Error|N(5)|
|DesError|Descripción del Error|C(70)|
|DescAdicErr|Descripción Adic. del Error|C(200)|
|Nombre :|RtaDespachosPendientes||
|WebMethod Rel.|ConsultaDespachosPendientes||
|Propiedad|Descripción|Tipo|
|Recibo||Recibo|
|Oficializaciones|Array de Despachos Oficializados|Oficializacion ()|
|SinDiferencias|Array de Destinaciones Sin Diferencias|SinDiferencia ()|
|PostEmbarques|Array de PostEmbarques|PostEmbarque ()|
|Reversiones|Reversiones Cumplido y Conforme|Reversion ()|
|RectificacionesPaisDestino|Rectificaciones Pais Destino|RectificacionPaisDestino ()|
|Anulaciones|Array de Anulaciones|Anulacion ()|
|Nombre :|Oficializacion||
|WebMethod Rel.|ConsultaDespachosPendientes||
|Propiedad|Descripción|Tipo|
|AduanaSalida|Aduana de Salida|C(3)|
|IdDestinacion|Identificador de la Destinación|C(16)|



Página 8 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0009-00.png)


###### **WebService** 

###### **MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

|FechaOficializacion|Fecha de Registro|DateTime|
|---|---|---|
|InvTransacExpo|Dato adicional INV-TRANSACEXPO|C(40)|
|CuitExportador|CUIT del Exportador|N(11)|
|RazonExportador|Razón Social del Exportador|C(30)|
|Items|Datos de Ítem|Item ()|
|Terceros|Datos de Terceros|Tercero ()|
|Nombre:|Tercero||
|WebMethod Rel.|ConsultaDespachosPendientes||
|Propiedad|Descripción|Tipo|
|TipoDocumento|Tipo de Documento|C(4)|
|NroDocumento|Número de Documento|C(11)|
|RazonSocial|Razón Social|C(30)|
|Domicilio|Domicilio|C(50)|
|Nombre:|Item||
|WebMethod Rel.|ConsultaDespachosPendientes||
|Propiedad|Descripción|Tipo|
|Item|Número de Ítem|N(3)|
|PosicionArancelaria|Posición Arancelaria|C(15)|
|CodigoUnidadMedidaDeclar<br>ada|Unidad de Medida Declarada|C(2)|
|CantidadUnidadDeclarada|Cantidad de Unidades de Medida Declaradas|N(19)|
|CodigoUnidadEstadistica|Código de Unidad Estadística|C(2)|
|CantidadUnidadEstadistica|Cantidad de Unidades de Medida Estadística|N(19)|
|Peso|Peso en kilogramos|N(19)|
|CodigoOrigenMercaderia|Código de origen de la Mercadería|C(3)|



|CodigoPaisDestinoMercader<br>ia|Código de País de Destino de la Mercadería|C(3)|
|---|---|---|



Página 9 de 45 

**WebService** 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0010-01.png)


###### **MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

|CodigoMedioTransporte|Código Medio de Transporte|C(1)|
|---|---|---|
|CondicionVenta|Condición de Venta|C(4)|
|Divisa|Divisa|C(3)|
|FobDivisa|FOB en divisa del Item|N(19)|
|FobDolares|FOB en dólares del Item|N(19)|
|CantidadMosto|Cantidad en Litros de Mosto|N(19)|
|InvBodegaOpc|Opción elegida para la lista  INV-BODEGA-OPC|C(9)|
|InvVarietalOpc|Opción elegida para la lista  INV-VARIETAL-OPC|C(9)|
|InvDengeogOpc|Opción elegida para la lista  INV-DENGEOG-OPC|C(9)|
|InvCodProdOpc|Opción elegida para la lista  INV-CODPROD-OPC|C(9)|
|InvEnvasesOpc|Opción elegida para la lista  INV-ENVASES-OPC|C(9)|
|InvCuitMovin|Opción elegida para la lista   INV-CUIT-MOVIN|C(9)|
|InvCuitAlco|Opción elegida para la lista    INV-CUIT-ALCO|C(9)|
|InvPaisDestino|Opción elegida para la lista    INV-PAIS-DESTINO|C(9)|
|InvNroAnalisis|Valor ingresado para el dato complementario INV-<br>NROANALISIS|C(40)|
|InvOtrosCertExt|Valor ingresado para el dato complementario INV-<br>OTROSCERTEXT|C(40)|
|InvCantEmbSecu|Valor ingresado para el dato complementario INV-CANT-<br>EMBSECU|C(40)|
|InvVolumenAbs|Valor ingresado para el dato complementario INV-<br>VOLUMEN-ABS|C(40)|
|ExpoNoTitOnero|Ventaja EXPONOTITONERO|C(16)|
|MuestraExpo|Ventaja MUESTRAEXPO|C(16)|
|SustituExp|Ventaja SUSTITUEXP|C(16)|
|SubItems<br>Nombre:|Array de Subítems<br>SubItem|SubItem ()|



WebMethod Rel. 

ConsultaDespachosPendientes 

Página 10 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0011-00.png)


###### **WebService** 

###### **MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

|Propiedad|Descripción|Tipo|
|---|---|---|
|SubItem|Número de Subítem|N(3)|
|CodigoUnidadMedidaDeclar<br>ada|Unidad de Medida Declarada|C(2)|
|CantidadUnidadDeclarada|Cantidad de Unidades de Medida Declaradas|N(19)|
|CodigoUnidadEstadistica|Código de Unidad Estadística|C(2)|
|CantidadUnidadEstadistica|Cantidad de Unidades de Medida Estadística|N(19)|
|FobDivisa|FOB en divisa del Subítem|N(19)|
|FobDolares|FOB en dólares del Subítem|N(19)|
|SufijosValor|Sufijos de Valor|C(250)|
|Nombre:|DespachoSinDiferencia||
|WebMethod Rel.|ConsultaDespachosPendientes||
|Propiedad|Descripción|Tipo|
|IdDestinacion|Identificador de la Destinación|C(16)|
|FechaEmbarque|Fecha de Embarque|DateTime|
|Nombre:|PostEmbarque||
|WebMethod Rel.|ConsultaDespachosPendientes||
|Propiedad|Descripción|Tipo|
|Aduana|Aduana|C(3)|
|IdDestinacion|Identificador de la Destinación|C(16)|
|FechaOficializacionOriginal|Fecha de Oficialización Original|DateTime|
|FechaOficializacionPostEmb<br>arque|Fecha de Oficialización Post Embarque|DateTime|
|FechaPresentacionPostEmb<br>arque|Fecha de Presentación Post Embarque|DateTime|
|FechaCumplido|Fecha de Cumplido|DateTime|
|Items|Datos de Ítem|Item()|



Página 11 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0012-00.png)


###### **WebService MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

|Terceros|Datos de Terceros|Tercero ()|
|---|---|---|
|Nombre:|Reversion||
|WebMethod Rel.|ConsultaDespachosPendientes||
|Propiedad|Descripción|Tipo|
|IdDestinacion|Identificador de la Destinación|C(16)|
|FechaAnulacion|Fecha de Reversión|DateTime|



|Nombre:|RectificacionPaisDestino||
|---|---|---|
|WebMethod Rel.|ConsultaDespachosPendientes||
|Propiedad|Descripción|Tipo|
|IdDestinacion|Identificador de la Destinación|C(16)|
|Item|Número de Ítem|N(3)|
|CodigoPais|Código de País de Destino|C(3)|
|FechaRectificacion|Fecha de Rectificacion|DateTime|
|Nombre:|Anulacion||
|WebMethod Rel.|ConsultaDespachosPendientes||
|Propiedad|Descripción|Tipo|
|IdDestinacion|Identificador de la Destinación|C(16)|
|FechaAnulacion|Fecha de Anulacion|DateTime|



|Nombre:|InAsignarEstadoVUCEA||
|---|---|---|
|WebMethod Rel.|AsignarEstadoVUCEA||
|Propiedad|Descripción|Tipo|
|NroTramite|Numero de Tramite|N(16)|
|IdTransaccionTramite|Identificador único de la transacción cargada en VUCEA|N(16)|



Página 12 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0013-00.png)


###### **WebService** 

###### **MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

|IdDestinacion|Identificador de la Destinacion|C(16)|
|---|---|---|
|Estado|Estado : A -> Aprobado, R-> Rechazado|C(1)|
|ErroresCabeceraVUCEA|Errores de Cabecera|ErrorCabeceraVUCEA()|
|ErroresItemsVUCEA|Errores de Items|ErrorItemVUCEA()|



Página 13 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0014-00.png)


###### **WebService MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

|Nombre:|ErrorCabeceraVUCEA||
|---|---|---|
|WebMethod Rel.|AsignarEstadoVUCEA||
|Propiedad|Descripción|Tipo|
|CodErr|Codigo de Error|N(5)|
|DesError|Descripcion del Error|C(255)|
|IdCampo|Identificador del Campo|N(8)|
|Valor|Valor del Campo|C(350)|



|Nombre:|ErrorItemVUCEA||
|---|---|---|
|WebMethod Rel.|AsignarEstadoVUCEA||
|Propiedad|Descripción|Tipo|
|CodErr|Codigo de Error|N(5)|
|DesError|Descripcion del Error|C(255)|
|NroItem|Numero de Item|N(4)|
|IdCampo|Identificador del Campo|N(8)|
|Valor|Valor del Campo|C(350)|



|Nombre:|RtaVUCEAPendiente||
|---|---|---|
|WebMethod Rel.|ConsultaVUCEAPendientes||
|Propiedad|Descripción|Tipo|
|Recibo|Acuse de Recibo|Recibo|
|FormulariosVUCEA|Formularios VUCEA|FormularioVUCEA()|



|Nombre:|FormularioVUCEA||
|---|---|---|
|WebMethod Rel.|ConsultaVUCEAPendientes||
|Propiedad|Descripción|Tipo|
|CuitRegistro|Cuit del Declarante del Formulario|C(11)|



Página 14 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0015-00.png)


###### **WebService** 

###### **MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

|FechaRegistro|Fecha de Registro|DateTime|
|---|---|---|
|NroTramite|Numero de Tramite|N(16)|
|IdTransaccionTramite|Identificador único de la transacción cargada en VUCEA|N(16)|
|IdDestinacion|Identificador de la Destinacion|C(11)|
|Campos|Nombres de Campo y valores declarados|Campo()|
|ItemsVUCEA|Items Declarados|ItemVUCEA()|
|Nombre:|Campo||
|WebMethod Rel.|ConsultaVUCEAPendientes||
|Propiedad|Descripción|Tipo|
|IdCampo|Identificador del Campo|N(8)|
|Valor|Valor del Campo|C(350)|



|Nombre:|ItemVUCEA||
|---|---|---|
|WebMethod Rel.|ConsultaVUCEAPendientes||
|Propiedad|Descripción|Tipo|
|NroItem|Numero de Item|N(4)|
|Campos|Nombres de Campo y Valores declarados|Campo()|



## **PROPIEDADES DE LA ESTRUCTURA AUTENTICACION** 

|**PROPIEDAD**|**DESCRIPCION**|**TIPO**|<br>**VALOR**|**OBLIGATORIEDAD**|
|---|---|---|---|---|
|Cuit|Cuit del Agente|C(11)|Cuit del Agente de Conexión|S|
|TipoAgente|Tipo de Agente|C(4)|OTEN|S|
|UsuRol|Rol|C(4)|EXTE|S|
|Token|Token|-|Token devueltopor el  WsAA|S|
|Sign|Firma|-|Firma devueltopor el WsAA|S|



## **ERRORES / DESCRIPCION,  AUTENTICACION DEL USUARIO** 

Ante cualquier anomalía se retornara uno de los siguientes códigos de error 

|**ID Validación**|**Código**<br>**de**<br>**error**||**Mensaje de error**|
|---|---|---|---|
|Operación|7004|Error Interno.||



Página 15 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0016-00.png)


###### **WebService** 

###### **MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

|Usuario|7005|Token vencido|
|---|---|---|
|Usuario|7006|Debe ingresar la firma|
|Usuario|7007|Debe ingresar el token|
|Usuario|7008|Token Inválido|
|Usuario|7013|El Servicio no se corresponde con el informado en el Token|
|Usuario|7014|Cuit con elque desea operar no informado|
|Usuario|6005|CUIT,CUILy/o tipo de agente invalidopara el servicio|
|Usuario|6006|Rol invalidopara el tipo de agenteyel servicio solicitado|
|Usuario|6003|Validación de conexión no coincide con opciones<br>seleccionadas|



## **<u>FUNCIONALIDAD</u>** 

La nueva operatoria se basará en los siguientes conceptos: 

**1.** Los aplicativos de AFIP no accederán a ningún servidor externo para obtener o actualizar información. 

**2.** Los aplicativos de entidades externas actualizarán u obtendrán datos en las bases de datos de AFIP a través del uso de Web Services. 

### **SECUENCIA DE EVENTOS ASOCIADOS** 

1. **INV** Consultará las novedades (despachos oficializados, sin diferencia, post embarques y anulaciones). 

2. **INV** Consultara los Formularios pendientes de Aprobacion o Rechazo de la VUCEA. 

3. **INV** Aprobara o Rechazara los Formularios consultados en el pto 2. En el caso de ser rechazado informara los errores tanto a nivel Cabecera y/o Items de la Declaracion. 

4. **INV** Enviará la aprobación o denegación del desbloqueo de cada despacho de exportación de vinos, basándose en las novedades consultadas. 

### **INTERACCIÓN INV-SIM** 

El **INV** (Instituto Nacional de Vitivinicultura) interactuará con el SIM a través de Web Services. 

El **INV** deberá consultar al SIM las novedades de despachos a través del uso de WebServices. 

El **INV** deberá consultar al SIM las novedades de Formularios cargados en la VUCEA a través del uso de WebService. 

El **INV** deberá informar al SIM si aprueba o rechaza cada uno de los Formularios cargados en la VUCEA. 

El **INV** deberá informar al SIM si aprueba / deniega el desbloqueo de cada despacho de exportación de vinos. 

|**Web Service**|**Método**||
|---|---|---|
|**WGesINV**|AprobarDespacho|Aprobación del desbloqueo del despacho|
||DenegarDespacho|Denegación del desbloqueo del despacho|
||ConsultaDespachosPendientes|Consulta despachospendientes|
||ConsultaVUCEAPendientes|Consulta de Formularios VUCEApendientes.|



Página 16 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0017-00.png)


###### **WebService** 

###### **MANUAL DEL DESARROLLADOR** 

**Consulta y Desbloqueo de Despachos (WGesINV)** 

AsignarEstadoVUCEA Asignar estado del Formulario VUCEA. 

**RESUMEN** 

#### **INV** 

Deberá desarrollar los clientes de WS para buscar los datos en el SIM, actualizar su sistema y enviar la información resultante del procesamiento de dichos datos. 

#### **<u>WebMethods</u>** 

### **APROBARDESPACHO** 

Aprobación del desbloqueo del despacho. 

```
<WebMethodAttribute(Description := "Aprobación del desbloqueo del
despacho.")>
Public Function AprobarDespacho ( _
   ByVal argAutentica As Autenticacion,  _
   ByVal argAprobarDespacho As InAprobarDespacho _
) As RtaAprobarDespacho
```

#### **Estructura de los Parámetros de Entrada** 

```
POST /Dia/Ws/wGesINV/wGesINV.asmx HTTP/1.1
Host: testdia.afip.gov.ar
Content-Type: application/soap+xml; charset=utf-8 Content-
Length: length
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <AprobarDespacho xmlns="ar.gov.afip.dia.serviciosweb.WGesINV">
      <argAutentica>
        <Cuit>string</Cuit>
        <TipoAgente>string</TipoAgente>
        <Rol>string</Rol>
      </argAutentica>
      <argAprobarDespacho>
        <Aduana>string</Aduana>
        <IdDestinacion>string</IdDestinacion>
        <IdAutorizacionINV>long</IdAutorizacionINV>
        <IdUsuarioDesbloqueo>string</IdUsuarioDesbloqueo>
      </argAprobarDespacho>
    </AprobarDespacho>
  </soap12:Body>
</soap12:Envelope>
```

#### **Estructura del Resultado de Salida** 

```
HTTP/1.1 200 OK
Content-Length: length
```

```
Content-Type: application/soap+xml; charset=utf-8
```

```
<?xml version="1.0" encoding="utf-8"?>
```

Página 17 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0018-00.png)


###### **WebService** 

###### **MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

```
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <AprobarDespachoResponse xmlns="ar.gov.afip.dia.serviciosweb.WGesINV">
      <AprobarDespachoResult>
        <Recibo>
          <CodErr>int</CodErr>
          <DesError>string</DesError>
          <DescAdicErr>string</DescAdicErr>
        </Recibo>
        <NroSecuencia>long</NroSecuencia>
      </AprobarDespachoResult>
    </AprobarDespachoResponse>
  </soap12:Body>
</soap12:Envelope>
```

##### **Parámetros de Entrada** 

|**PARAMETRO**|**Descripción**|**TIPO**|**Obligat.**|**Observaciones**|
|---|---|---|---|---|
|Aduana|Identificador Aduana|C(3)|S|Verificar existencia.|
|IdDestinacion|Identificador<br>Destinación|C(16)|S|Verificar existencia.|
|IdAutorizacionINV|Identificador<br>autorización INV|N(10)|S|Si ya fue procesada, recuperar mensaje y<br>responderlo nuevamente(sinprocesar).|
|IdUsuarioDesbloqueo|Usuario Responsable<br>del desbloqueo|C(11)|S||



##### **Resultado de Salida** 

###### <u>Estructura RtaAprobarDespacho</u> 

|**Propiedad**|**Descripción**|**TIPO**|
|---|---|---|
|Recibo|Recibo||
|NroSecuencia|Número de Secuencia|N(9)|
|Recibo<br>**Propiedad**|**Descripción**|**TIPO**|
|CodError|Código de Error|N(5)|
|DesError|Descripción del Error|C(255)|
|DescAdicErr<br>Tabla de Códigos de E|Descripción Adicional del Error<br>rror de validación de formatos y consistencia:|C(255)|



|**NroError**|**Mensaje de Error**|
|---|---|
|20304|Procedimiento terminado OK.|
|42034|Falta dato obligatorio{Parámetro}|
|10566|Campo{Parámetro}longitud invalida.|
|Tabla de Códigos de|Error de validación de lógica de negocio:|



Página 18 de 45 

||**WebService**<br>**MANUAL DEL DESARROLLADOR**<br>**Consulta y Desbloqueo de Despachos (WGesINV)**|
|---|---|
|**NroError**|**Mensaje de Error**|
|10065|Ese identificador no corresponde a ninguna declaración|
|10015|Código de aduana no valido o inexistente|
|20150|Destinación Inexistente.|
|30330|Destinación no tiene el motivo de desbloqueopendiente de desbloquear|



Página 19 de 45 

**WebService MANUAL DEL DESARROLLADOR** 

**Consulta y Desbloqueo de Despachos (WGesINV)** 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0020-02.png)


### **DENEGARDESPACHO** 

Denegación del desbloqueo del despacho. 

```
<WebMethodAttribute(Description := "Denegación del desbloqueo del
despacho.")>
Public Function DenegarDespacho ( _
   ByVal argAutentica As Autenticacion,  _
   ByVal argDenegarDespacho As InDenegarDespacho _
) As Recibo
```

#### **Estructura de los Parámetros de Entrada** 

```
POST /Dia/Ws/wGesINV/wGesINV.asmx HTTP/1.1
Host: testdia.afip.gov.ar
Content-Type: application/soap+xml; charset=utf-8 Content-
Length: length
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <DenegarDespacho xmlns="ar.gov.afip.dia.serviciosweb.WGesINV">
      <argAutentica>
        <Cuit>string</Cuit>
        <TipoAgente>string</TipoAgente>
        <Rol>string</Rol>
      </argAutentica>
      <argDenegarDespacho>
        <Aduana>string</Aduana>
        <IdDestinacion>string</IdDestinacion>
        <IdUsuarioDenegacion>string</IdUsuarioDenegacion>
        <MotivoDenegacion>string</MotivoDenegacion>
      </argDenegarDespacho>
    </DenegarDespacho>
  </soap12:Body>
</soap12:Envelope>
```

#### **Estructura del Resultado de Salida** 

```
HTTP/1.1 200 OK
Content-Type: application/soap+xml; charset=utf-8 Content-
Length: length
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <DenegarDespachoResponse xmlns="ar.gov.afip.dia.serviciosweb.WGesINV">
<DenegarDespachoResult>
        <CodErr>int</CodErr>
        <DesError>string</DesError>
        <DescAdicErr>string</DescAdicErr>
      </DenegarDespachoResult>
    </DenegarDespachoResponse>
  </soap12:Body>
</soap12:Envelope>
```

Página 20 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0021-00.png)


###### **WebService** 

###### **MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

##### **Parámetros de Entrada** 

|**PARAMETRO**|**Descripción**|**TIPO**|**Obligat.**|**Observaciones**|
|---|---|---|---|---|
|Aduana|Identificador Aduana|C(3)|S|Verificar existencia.|
|IdDestinacion|Identificador<br>Destinación|C(16)|S|Verificar existencia.|
|IdUsuarioDenegacion|Usuario Responsable<br>de la denegación|C(11)|S||
|MotivoDenegacion|Motivo de la<br>Denegación|C(500)|S||



##### **Resultado de Salida** 

###### <u>Estructura Recibo</u> 

|**Atributo**|**Descripción**|**TIPO**|
|---|---|---|
|CodError|Código de Error|N(5)|
|DesError|Descripción del Error|C(255)|
|DescAdicErr|Descripción Adicional del Error|C(255)|



<u>Tabla de Códigos de Error de validación de formatos y consistencia:</u> 

|**NroError**||**Mensaje de Error**|
|---|---|---|
|20304|Procedimiento terminado OK.||
|42034|Falta dato obligatorio{Parámetro}||
|10566|Campo{Parámetro}longitud invalida.||



###### <u>Tabla de Códigos de Error de validación de lógica de negocio:</u> 

|**NroError**|**Mensaje de Error**|
|---|---|
|10065|Ese identificador no corresponde a ninguna declaración|
|10015|Código de aduana no valido o inexistente|
|20150|Destinación Inexistente.|
|30687|Desbloqueo ya registrado {Parámetro}|
|30688|Denegacion de desbloqueo ya registrado {Parámetro}|



Página 21 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0022-00.png)


###### **WebService MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

### **CONSULTADESPACHOSPENDIENTES** 

Consulta de despachos pendientes que sean relativos a vitivinicultura sobre  los cuales se registró al menos un evento (cambio de estado) que queda como pendiente de transmitir. 

Lo que devuelve es la foto actual registrada de cada despacho que registró al menos un nuevo evento. 

```
<WebMethodAttribute(Description := "Consulta de despachos pendientes.")>
Public Function ConsultaDespachosPendientes ( _
   ByVal argAutentica As Autenticacion,  _
   ByVal argIdTransaccion As long _
) As RtaDespachosPendientes
```

#### **Estructura de los Parámetros de Entrada** 

```
POST /Dia/Ws/wGesINV/wGesINV.asmx HTTP/1.1
Host: testdia.afip.gov.ar
Content-Type: application/soap+xml; charset=utf-8 Content-
Length: length
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <ConsultaDespachosPendientes xmlns="ar.gov.afip.dia.serviciosweb.WGesINV">
<argAutentica>
        <Cuit>string</Cuit>
        <TipoAgente>string</TipoAgente>
        <Rol>string</Rol>
      </argAutentica>
      <argIdTransaccion>long</argIdTransaccion>
    </ConsultaDespachosPendientes>
  </soap12:Body>
</soap12:Envelope>
```

#### **Parámetros de Entrada** 

|**PARAMETRO**|**Descripción**|**TIPO**|**Obligatoriedad**|**Observaciones**|
|---|---|---|---|---|
|argIdTransaccion|Identificador de la transacción|N(16)|S||



#### **Estructura del Resultado de Salida** 

```
HTTP/1.1 200 OK
```

Página 22 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0023-00.png)


###### **WebService MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

```
Content-Type: application/soap+xml; charset=utf-8 Content-
Length: length
```

```
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <ConsultaDespachosPendientesResponse
xmlns="ar.gov.afip.dia.serviciosweb.WGesINV">
      <ConsultaDespachosPendientesResult>
        <Recibo>
          <CodErr>int</CodErr>
          <DesError>string</DesError>
          <DescAdicErr>string</DescAdicErr>
        </Recibo>
        <Oficializaciones>
          <Oficializacion>
            <AduanaSalida>string</AduanaSalida>
            <IdDestinacion>string</IdDestinacion>
            <FechaOficializacion>dateTime</FechaOficializacion>
            <CuitExportador>string</CuitExportador>
            <RazonSocial>string</RazonSocial>
            <InvTransacExpo>string</InvTransacExpo>
            <Items xsi:nil="true" />
            <Terceros xsi:nil="true" />
          </Oficializacion>
          <Oficializacion>
            <AduanaSalida>string</AduanaSalida>
            <IdDestinacion>string</IdDestinacion>
            <FechaOficializacion>dateTime</FechaOficializacion>
            <CuitExportador>string</CuitExportador>
            <RazonSocial>string</RazonSocial>
            <InvTransacExpo>string</InvTransacExpo>
            <Items xsi:nil="true" />
            <Terceros xsi:nil="true" />
          </Oficializacion>
        </Oficializaciones>
        <SinDiferencias>
          <DespachoSinDiferencia>
            <IdDestinacion>string</IdDestinacion>
            <FechaEmbarque>dateTime</FechaEmbarque>
          </DespachoSinDiferencia>
          <DespachoSinDiferencia>
            <IdDestinacion>string</IdDestinacion>
            <FechaEmbarque>dateTime</FechaEmbarque>
          </DespachoSinDiferencia>
        </SinDiferencias>
        <PostEmbarques>
          <PostEmbarque>
            <Aduana>string</Aduana>
            <IdDestinacion>string</IdDestinacion>
            <FechaOficializacionOriginal>dateTime</FechaOficializacionOriginal>
<FechaOficializacionPostEmbarque>dateTime</FechaOficializacionPostEmbarque>
```

Página 23 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0024-00.png)


###### **WebService** 

###### **MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

```
<FechaPresentacionPostEmabarque>dateTime</FechaPresentacionPostEmabarque>
            <FechaCumplido>dateTime</FechaCumplido>
            <Items xsi:nil="true" />
            <Terceros xsi:nil="true" />
          </PostEmbarque>
          <PostEmbarque>
            <Aduana>string</Aduana>
            <IdDestinacion>string</IdDestinacion>
            <FechaOficializacionOriginal>dateTime</FechaOficializacionOriginal>
<FechaOficializacionPostEmbarque>dateTime</FechaOficializacionPostEmbarque>
<FechaPresentacionPostEmabarque>dateTime</FechaPresentacionPostEmabarque>
            <FechaCumplido>dateTime</FechaCumplido>
            <Items xsi:nil="true" />
            <Terceros xsi:nil="true" />
          </PostEmbarque>
        </PostEmbarques>
        <Reversiones>
          <Reversion>
            <IdDestinacion>string</IdDestinacion>
            <FechaReversion>dateTime</FechaReversion>
          </Reversion>
          <Reversion>
            <IdDestinacion>string</IdDestinacion>
            <FechaReversion>dateTime</FechaReversion>
          </Reversion>
        </Reversiones>
        <Anulaciones>
          <Anulacion>
            <IdDestinacion>string</IdDestinacion>
            <FechaAnulacion>dateTime</FechaAnulacion>
          </Anulacion>
          <Anulacion>
            <IdDestinacion>string</IdDestinacion>
            <FechaAnulacion>dateTime</FechaAnulacion>
          </Anulacion>
        </Anulaciones>
        <Rectificaciones>
          <Rectificacion />
          <Rectificacion />
        </Rectificaciones>
        <RectificacionesPaisDestino>
          <RectificacionPaisDestino>
            <IdDestinacion>string</IdDestinacion>
            <Item>int</Item>
            <CodigoPais>string</CodigoPais>
            <FechaRectificacion>dateTime</FechaRectificacion>
          </RectificacionPaisDestino>
          <RectificacionPaisDestino>
            <IdDestinacion>string</IdDestinacion>
            <Item>int</Item>
            <CodigoPais>string</CodigoPais>
```

Página 24 de 45 

**WebService MANUAL DEL DESARROLLADOR** 

**Consulta y Desbloqueo de Despachos (WGesINV)** 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0025-02.png)


```
            <FechaRectificacion>dateTime</FechaRectificacion>
</RectificacionPaisDestino>
```

```
        </RectificacionesPaisDestino>
```

Página 25 de 45 

**WebService MANUAL DEL DESARROLLADOR** 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0026-01.png)


###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

```
      </ConsultaDespachosPendientesResult>
    </ConsultaDespachosPendientesResponse>
  </soap12:Body>
</soap12:Envelope>
```

##### **Resultado de Salida** 

RtaDespachosPendientes 

|**Atributo**|**Descripción**|**Tipo**|**Observaciones**|
|---|---|---|---|
|Recibo|Acuse de Recibo|Recibo||
|Oficializaciones|Array de Despachos<br>Oficializados|Oficializacion ()||
|Rectificaciones|Array de Despachos<br>Rectificados|Rectificacion ()||
|SinDiferencias|Array de Destinaciones Sin<br>Diferencias|SinDiferencia ()||
|PostEmbarques|Arrayde PostEmbarques|PostEmbarque()||
|Reversiones|Arrayde Reversiones|Reversion()||
|RectificacionesPaisDestino|Array de Rectificaciones de<br>País de Destino|RectificacionPaisDestino ()||
|Anulaciones|Arrayde Anulaciones|Anulacion()||
|Recibo||||
|**Atributo**|**Descripción**|**TIPO**|**Observaciones**|
|CodError|Código de Error|N(4)||
|DesError|Descripción del Error|C(255)||
||Descripcion Adicional del|C(255)||
|DescAdicErr|Error|||
|Oficializacion||||
|**Atributo**|**Descripción**|**Tipo**|**Observaciones**|
|AduanaSalida|Aduana de Salida|C(3)||
|IdDestinacion|Identificador de la<br>Destinación|C(16)||
|FechaOficializacion|Fecha de Registro|DateTime|Formato dd/mm/yyyy<br>HH24:MI:SS|
|InvTransacExpo|Dato Adicional INV-GUIA|C(40)|El MARIA permite texto<br>libre, la norma lo<br>reglamenta|
|CuitExportador|CUIT del Exportador|N(11)||
|RazonExportador|Razón Social del Exportador|C(30)||



Página 26 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0027-00.png)


###### **WebService** 

###### **MANUAL DEL DESARROLLADOR** 

**Consulta y Desbloqueo de Despachos (WGesINV)** 

|Items|Datos de Ítem|Item()||
|---|---|---|---|
|Terceros|Datos de Terceros|Tercero()||
|Rectificacion||||
|**Atributo**|**Descripción**|**Tipo**|**Observaciones**|
|AduanaSalida|Aduana de Salida|C(3)||
|IdDestinacion|Identificador de la<br>Destinación|C(16)||
|FechaOficializacion|Fecha de Registro|DateTime|Formato dd/mm/yyyy<br>HH24:MI:SS|
|InvTransacExpo|Dato Adicional INV-GUIA|C(40)|El MARIA permite texto<br>libre, la norma lo<br>reglamenta|
|CuitExportador|CUIT del Exportador|N(11)||
|RazonExportador|Razón Social del Exportador|C(30)||
|Items|Datos de Ítem|Item()||
|Terceros|Datos de Terceros|Tercero()||
|Tercero||||
|**Atributo**|**Descripción**|**Tipo**|**Observaciones**|
|TipoDocumento|Tipo de Documento|C(4)||
|NroDocumento|Número de Documento|C(11)||
|RazonSocial|Razón Social|C(30)||
|Domicilio|Domicilio|C(50)||
|Item||||
|**Atributo**|**Descripción**|**Tipo**|**Observaciones**|
|Item|Número de Ítem|N(3)||
|PosicionArancelaria|Posición Arancelaria|C(15)||
|CodigoUnidadMedidaDecla<br>rada|Unidad de Medida Declarada|C(2)||
|CantidadUnidadDeclarada|Cantidad de Unidades de<br>Medida Declaradas|N(19)|16E.2D|
|CodigoUnidadEstadistica|Código de Unidad Estadística|C(2)||
|CantidadUnidadEstadistica|Cantidad de Unidades de<br>Medida Estadística|N(19)|16E.2D|
|Peso|Peso en kilogramos|N(19)|16E.2D|



Página 27 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0028-00.png)


###### **WebService** 

###### **MANUAL DEL DESARROLLADOR Consulta y Desbloqueo de Despachos (WGesINV)** 

|CodigoOrigenMercaderia|Código de origen de la<br>Mercadería|C(3)|En general código de<br>Provincia, tambien puede<br>ser código depaís|
|---|---|---|---|
|CodigoPaisDestinoMercad<br>eria|Código de País de Destino de<br>la Mercadería|C(3)||
|CodigoMedioTransporte|Código Medio de Transporte|C(1)||



Página 28 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0029-00.png)


###### **WebService MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

|CondicionVenta|Condición de Venta|C(4)|Según nomenclatura<br>Incoterms|
|---|---|---|---|
|Divisa|Divisa|C(3)|Según tabla de monedas<br>SIM|
|FobDivisa|FOB en divisa del Item|N(19)|16E.2D|
|FobDolares|FOB en dólares del Item|N(19)|16E.2D|
|CantidadMosto|Cantidad en Litros de Mosto|N(19)||
|InvBodegaOpc|Opción elegida para la lista<br>INV-BODEGA-OPC|C(9)||
|InvVarietalOpc|Opción elegida para la lista<br>INV-VARIETAL-OPC|C(9)||
|InvDengeogOpc|Opción elegida para la lista<br>INV-DENGEOG-OPC|C(9)||
|InvCodProdOpc|Opción elegida para la lista<br>INV-CODPROD-OPC|C(9)||
|InvEnvasesOpc|Opción elegida para la lista<br>INV-ENVASES-OPC|C(9)||
|InvCuitMovin|Opción elegida para la lista<br>INV-CUIT-F1848|C(9)||
|InvCuitAlco|Opción elegida para la lista<br>INV-CUIT-1070/1|C(9)||
|InvPaisDestino|Opción elegida para la lista<br>INV-PAIS-DESTINO|C(9)||
|InvNroAnalisis|Valor ingresado para el dato<br>complementario<br>INVNROANALISIS|C(40)||
|InvOtrosCertExt|Valor ingresado para el dato<br>complementario INV-<br>OTROSCERTEXT|C(40)||
|InvCantEmbSecu|Valor ingresado para el dato<br>complementario INV-CANT-<br>EMBSECU|C(40)||
|InvVolumenAbs|Valor ingresado para el dato<br>complementario INV-<br>VOLUMEN-ABS|C(40)||
|ExpoNoTitOnero|Ventaja EXPONOTITONERO|C(16)|Si no se eligió, queda en<br>blanco|
|MuestraExpo|Ventaja MUESTRAEXPO|C(16)|Si no se eligió, queda en<br>blanco|
|SustituExp|Ventaja SUSTITUEXP|C(16)|Si no se eligió, queda en<br>blanco|
|SubItems|Arrayde Subítems|SubItem()||



SubItem 

Página 29 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0030-00.png)


###### **WebService MANUAL DEL DESARROLLADOR** 

**Consulta y Desbloqueo de Despachos (WGesINV)** 

|**Atributo**<br>SubItem|**Descripción**<br>Número de Subítem|**Tipo**<br>N(3)|**Observaciones**|
|---|---|---|---|
|CodigoUnidadMedidaDecla<br>rada|Unidad de Medida Declarada|C(2)||
|CantidadUnidadDeclarada|Cantidad de Unidades de<br>Medida Declaradas|N(19)|16E.2D|
|CodigoUnidadEstadistica|Código de Unidad Estadística|C(2)||
|CantidadUnidadEstadistica|Cantidad de Unidades de<br>Medida Estadística|N(19)|16E.2D|
|FobDivisa|FOB en divisa del Subítem|N(19)|16E.2D|
|FobDolares|FOB en dólares del Subítem|N(19)|16E.2D|
|SufijosValor|Sufijos de Valor|C(250)||
|DespachoSinDiferencia||||
|**Atributo**|**Descripción**|**Tipo**|**Observaciones**|
|IdDestinacion|Identificador de la<br>Destinación|C(16)||
|FechaEmbarque|Fecha de Embarque|DateTime|Formato dd/mm/yyyy<br>HH24:MI:SS|
|PostEmbarque||||
|**Atributo**|**Descripción**|**Tipo**|**Observaciones**|
|Aduana|Aduana|C(3)||
|IdDestinacion|Identificador de la<br>Destinación|C(16)||
|FechaOficializacionOriginal|Fecha de Oficialización<br>Original|DateTime|Formato dd/mm/yyyy<br>HH24:MI:SS|
|FechaOficializacionPostEm<br>barque|Fecha de Oficialización Post<br>Embarque|DateTime|Formato dd/mm/yyyy<br>HH24:MI:SS|
|FechaPresentacionPostEm<br>barque|Fecha de Presentación Post<br>Embarque|DateTime|Formato dd/mm/yyyy<br>HH24:MI:SS|
|FechaCumplido|Fecha de Cumplido|DateTime|Formato dd/mm/yyyy<br>HH24:MI:SS|
|Items|Datos de Ítem|Item()||
|Terceros|Datos de Terceros|Tercero()||
|Reversion||||
|**Atributo**|**Descripción**|**Tipo**|**Observaciones**|
|IdDestinacion|Identificador de la Destinación|C(16)||
|FechaReversion<br>RectificacionPaisDestin|Fecha de Reversión<br>o|DateTime|Formato dd/mm/yyyy<br>HH24:MI:SS|



Página 30 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0031-00.png)


###### **WebService** 

###### **MANUAL DEL DESARROLLADOR** 

**Consulta y Desbloqueo de Despachos (WGesINV)** 

|**Atributo**|**Descripción**|**Tipo**|**Observaciones**|
|---|---|---|---|
|IdDestinacion|Identificador de la<br>Destinación|C(16)||
|Item|Número de Ítem|N(3)||
|CodigoPais|Código de País de Destino|C(3)||
|FechaRectificacion|Fecha de Rectificación del<br>País de Destino|DateTime|Formato dd/mm/yyyy<br>HH24:MI:SS|
|Anulacion||||
|**Atributo**|**Descripción**|**Tipo**|**Observaciones**|
|IdDestinacion|Identificador de la Destinación|C(16)||
|FechaAnulacion|Fecha de Anulacion|DateTime|Formato dd/mm/yyyy<br>HH24:MI:SS|



###### <u>Tabla de Códigos de Error de validación de formatos y consistencia:</u> 

|**NroError**|**Mensaje de Error**|
|---|---|
|20304|Procedimiento terminado OK.|
|42034|Falta dato obligatorio{Parámetro}|
|10566|Campo{Parámetro}longitud invalida.|
|Tabla de Códigos de|Error de validación de lógica de negocio:|



|**NroError**|**Mensaje de Error**|
|---|---|
|10121|No haydatospara los criterios ingresados.|



### **CONSULTAVUCEAPENDIENTES** 

Consulta de Formularios VUCEA pendientes que sean relativos a vitivinicultura sobre  los cuales se registró al menos un evento (cambio de estado) que queda como pendiente de transmitir. 

Lo que devuelve es la foto actual registrada de cada formularios VUCEA que registró al menos un nuevo evento. 

```
<WebMethodAttribute(Description := "Consulta de Formularios VUCEA
Pendientes.")>
Public Function ConsultaVUCEAPendientes ( _
   ByVal argAutentica As Autenticacion,  _
   ByVal argIdTransaccion As long _
) As RtaVUCEAPendientes
```

Página 31 de 45 

**WebService MANUAL DEL DESARROLLADOR** 

**Consulta y Desbloqueo de Despachos (WGesINV)** 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0032-02.png)


#### **Estructura de los Parámetros de Entrada** 

`POST /WGesINV.asmx HTTP/1.1 Host: localhost Content-Type: application/soap+xml; charset=utf-8 ContentLength:` **`length`** `<?xml version="1.0" encoding="utf-8"?> <soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap12="http://www.w3.org/2003/05/soap-envelope"> <soap12:Body> <ConsultaVUCEAPendientes xmlns="ar.gov.afip.dia.serviciosweb.WGesINV"> <argAutentica> <Cuit>` **`string`** `</Cuit> <TipoAgente>` **`string`** `</TipoAgente> <Rol>` **`string`** `</Rol> </argAutentica> <argIdTransaccion>` **`long`** `</argIdTransaccion> </ConsultaVUCEAPendientes> </soap12:Body>` </soap12:Envelope> 

#### **Parámetros de Entrada** 

|**PARAMETRO**|**Descripción**|**TIPO**|**Obligatoriedad**|**Observaciones**|
|---|---|---|---|---|
|argIdTransaccion|Identificador de la transacción|N(16)|S||



Página 32 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0033-00.png)


###### **WebService** 

###### **MANUAL DEL DESARROLLADOR** 

**Consulta y Desbloqueo de Despachos (WGesINV)** 

#### **Estructura del Resultado de Salida** 

```
HTTP/1.1 200 OK
Content-Type: application/soap+xml; charset=utf-8 Content-
Length: length
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <ConsultaVUCEAPendientesResponse xmlns="ar.gov.afip.dia.serviciosweb.WGesINV">
      <ConsultaVUCEAPendientesResult>
        <Recibo>
          <CodErr>int</CodErr>
          <DesError>string</DesError>
          <DescAdicErr>string</DescAdicErr>
        </Recibo>
        <FormulariosVUCEA>
          <FormularioVUCEA>
            <CuitRegistro>string</CuitRegistro>
            <FechaRegistro>dateTime</FechaRegistro>
            <NroTramite>int</NroTramite>
            <IdTransaccionTramite>long</IdTransaccionTramite>
            <IdDestinacion>string</IdDestinacion>
            <Campos xsi:nil="true" />
            <ItemsVUCEA xsi:nil="true" />
          </FormularioVUCEA>
          <FormularioVUCEA>
            <CuitRegistro>string</CuitRegistro>
            <FechaRegistro>dateTime</FechaRegistro>
            <NroTramite>int</NroTramite>
            <IdTransaccionTramite>long</IdTransaccionTramite>
            <IdDestinacion>string</IdDestinacion>
            <Campos xsi:nil="true" />
            <ItemsVUCEA xsi:nil="true" />
          </FormularioVUCEA>
        </FormulariosVUCEA>
      </ConsultaVUCEAPendientesResult>
    </ConsultaVUCEAPendientesResponse>
  </soap12:Body>
</soap12:Envelope>
```

##### **Resultado de Salida** 

RtaVUCEAPendientes 

|**Atributo**|**Descripción**|**Tipo**|**Observaciones**|
|---|---|---|---|
|Recibo|Acuse de Recibo|Recibo||
|FormulariosVUCEA|Arrayde Formularios VUCEA|FormularioVUCEA()||



Recibo 

Página 33 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0034-00.png)


###### **WebService MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

|**Atributo**<br>CodError|**Descripción**<br>Código de Error|**TIPO**<br>N(4)|**Observaciones**|
|---|---|---|---|
|DesError|Descripción del Error|C(255)||
||Descripcion Adicional del<br>|C(255)||
|DescAdicErr<br>|Error|||
|FormularioVUCEA||||
|**Atributo**|**Descripción**|**TIPO**|**Observaciones**|
|CuitRegistro|Cuit del Declarante del<br>Formulario|C(11)||
|FechaRegistro|Fecha de Registro|DateTime||
|NroTramite|Numero de Tramite|N(16)||
|IdTransaccionTramite|Identificador único de la<br>transacción cargada en<br>VUCEA|N(16)||
|IdDestinacion|Identificador de la<br>Destinacion|C(11)||
|Campos|Array de Nombres de Campo<br>y valores declarados|Campo()||
|ItemsVUCEA|Array de Items Declarados|ItemVUCEA()||
|Campo||||
|**Atributo**|**Descripción**|**TIPO**|**Observaciones**|
|IdRubro|Identificador del Rubro|N(8)|Ver Tablas Referencia|
|Valor|Valor del Campo|C(350)||
|IdCampo|Identificador del Campo|N(8)|Ver Tablas Referencia|
|ItemVUCEA||||
|**Atributo**|**Descripción**|**TIPO**|**Observaciones**|
|NroItem|Numero de Item|N(4)||
|Campos|Nombres de Campo y<br>Valores declarados|Campo()||



<u>Tabla de Códigos de Error de validación de formatos y consistencia:</u> 

Página 34 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0035-00.png)


###### **WebService MANUAL DEL DESARROLLADOR Consulta y Desbloqueo de Despachos (WGesINV)** 

|**NroError**|**Mensaje de Error**|
|---|---|
|20304|Procedimiento terminado OK.|
|42034|Falta dato obligatorio{Parámetro}|
|10566|Campo{Parámetro}longitud invalida.|
|Tabla de Códigos de|Error de validación de lógica de negocio:|



|**NroError**|**Mensaje de Error**|
|---|---|
|10121|No haydatospara los criterios ingresados.|



Página 35 de 45 

**WebService MANUAL DEL DESARROLLADOR** 

**Consulta y Desbloqueo de Despachos (WGesINV)** 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0036-02.png)


### **ASIGNARESTADOVUCEA** 

Asignar estado del Formulario VUCEA 

```
<WebMethodAttribute(Description := "Asignar estado del Formulario
VUCEA.")>
Public Function AsignarEstadoVUCEA ( _
   ByVal argAutentica As Autenticacion,  _
   ByVal argAsignarEstadoVUCEA As InAsignarEstadoVUCEA _
) As Recibo
```

#### **Estructura de los Parámetros de Entrada** 

```
POST /WGesINV.asmx HTTP/1.1
Host: localhost
Content-Type: application/soap+xml; charset=utf-8 Content-
Length: length
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <AsignarEstadoVUCEA xmlns="ar.gov.afip.dia.serviciosweb.WGesINV">
      <argAutentica>
        <Cuit>string</Cuit>
        <TipoAgente>string</TipoAgente>
        <Rol>string</Rol>
      </argAutentica>
      <argAsignarEstadoVUCEA>
        <NroTramite>long</NroTramite>
        <IdTransaccionTramite>long</IdTransaccionTramite>
        <IdDestinacion>string</IdDestinacion>
        <Estado>string</Estado>
        <ErroresCabeceraVUCEA>
          <ErrorCabeceraVUCEA>
            <CodErr>int</CodErr>
            <DesError>string</DesError>
            <IdRubro>int</IdRubro>
            <IdCampo>int</IdCampo>
            <Valor>string</Valor>
          </ErrorCabeceraVUCEA>
          <ErrorCabeceraVUCEA>
            <CodErr>int</CodErr>
            <DesError>string</DesError>
            <IdRubro>int</IdRubro>
            <IdCampo>int</IdCampo>
            <Valor>string</Valor>
          </ErrorCabeceraVUCEA>
        </ErroresCabeceraVUCEA>
        <ErroresItemsVUCEA>
          <ErrorItemVUCEA>
            <CodErr>int</CodErr>
            <DesError>string</DesError>
```

Página 36 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0037-00.png)


###### **WebService MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

```
            <NroItem>int</NroItem>
            <IdRubro>int</IdRubro>
            <IdCampo>int</IdCampo>
            <Valor>string</Valor>
          </ErrorItemVUCEA>
          <ErrorItemVUCEA>
            <CodErr>int</CodErr>
            <DesError>string</DesError>
            <NroItem>int</NroItem>
            <IdRubro>int</IdRubro>
            <IdCampo>int</IdCampo>
            <Valor>string</Valor>
          </ErrorItemVUCEA>
        </ErroresItemsVUCEA>
      </argAsignarEstadoVUCEA>
    </AsignarEstadoVUCEA>
  </soap12:Body>
</soap12:Envelope>
```

##### **Parámetros de Entrada** 

|**PARAMETRO**|**Descripción**|**TIPO**|**Obligatorie**<br>**dad**|**Observaciones**|
|---|---|---|---|---|
|NroTramite|Numero de Tramite|N(16)|S||
|IdTransaccionTramite|Identificador único de<br>la transacción<br>cargada en VUCEA|N(16)|S||
|IdDestinacion|Identificador de la<br>Destinacion|C(16)|S||
|Estado|Estado : A -><br>Aprobado, R-><br>Rechazado|C(1)|S||
|ErroresCabeceraVUCEA|Errores de Cabecera|ErrorCabeceraVUCEA()|Condicional|S-> Si el Estado = ‘R’ y<br>posee errores<br>de<br>Cabecera|
|ErroresItemsVUCEA<br>ErrorCabeceraVUCEA|Errores de Items|ErrorItemVUCEA()|Condicional|S-> Si el Estado = ‘R’ y<br>posee errores de Item|



|**PARAMETRO**|**Descripción**|**TIPO**|**Obligatorie**<br>**dad**|**Observaciones**|
|---|---|---|---|---|
|CodErr|Codigo de Error|N(5)|S||



Página 37 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0038-00.png)


###### **WebService MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

|DesError|Descripcion del Error|C(255)|S||
|---|---|---|---|---|
|IdRubro|Identificador de Rubro|N(8)|N|Ver Tablas Referencia|
|IdCampo|Identificador del Campo|N(8)|N|Ver Tablas Referencia|
|Valor|Valor del Campo|C(350)|N||



###### ErrorDetalleVUCEA 

|**PARAMETRO**|**Descripción**|**TIPO**|**Obligatorie**<br>**dad**|**Observaciones**|
|---|---|---|---|---|
|CodErr|Codigo de Error|N(5)|S||
|DesError|Descripcion del Error|C(255)|S||
|NroItem|Numero de Item|N(4)|S||
|IdRubro|Identificador del Rubro|N(8)|N|Ver Tablas Referencia|
|IdCampo|Identificador del Campo|N(8)|N|Ver Tablas Referencia|
|Valor|Valor del Campo|C(350)|N||



##### **Resultado de Salida** 

###### <u>Estructura Recibo</u> 

|**Atributo**|**Descripción**|**TIPO**|
|---|---|---|
|CodError|Código de Error|N(5)|
|DesError|Descripción del Error|C(255)|
|DescAdicErr|Descripción Adicional del Error|C(255)|



###### <u>Tabla de Códigos de Error de validación de formatos y consistencia:</u> 

|**NroError**|**Mensaje de Error**|
|---|---|
|20304|Procedimiento terminado OK.|
|Tabla de Códigos de|Error de validación de lógica de negocio:|



|**NroError**||**Mensaje de Error**|
|---|---|---|
|411|Código$1$2 inexistente||
|30349|Estado inválido||



Página 38 de 45 

**WebService MANUAL DEL DESARROLLADOR** 

**Consulta y Desbloqueo de Despachos (WGesINV)** 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0039-02.png)


### **CONSULTAIDTRANSACCIONDESPACHO** 

Consultar Id de Transaccion de la Despacho 

```
<WebMethodAttribute(Description := "Consultar el ID de Transaccion del
Despacho")>
Public Function ConsultaIdTransaccionDespacho ( _
   ByVal argAutentica As Autenticacion,  _
   ByVal argConsultaIdTransaccionDespacho As InConsultaIdTransaccionDe
spacho _ ) As Recibo
```

#### **Estructura de los Parámetros de Entrada** 

```
POST /WGesINV.asmx HTTP/1.1
Host: localhost
Content-Type: application/soap+xml; charset=utf-8 Content-
Length: length
```

```
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <ConsultaIdTransaccionDespacho xmlns="ar.gov.afip.dia.serviciosweb.WGesINV">
      <argAutentica>
        <Cuit>string</Cuit>
        <TipoAgente>string</TipoAgente>
        <Rol>string</Rol>
      </argAutentica>
      <argIdDespacho>string</argIdDespacho>
    </ConsultaIdTransaccionDespacho>
  </soap12:Body>
</soap12:Envelope>
```

#### **Parámetros de Entrada** 

|**PARAMETRO**|**Descripción**|**TIPO**|**Obligatorie**<br>**dad**|**Observaciones**|
|---|---|---|---|---|
|IdDespacho|Identificador del<br>Despacho|C(16)|S||



#### **Estructura del Resultado de Salida** 

Página 39 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0040-00.png)


###### **WebService MANUAL DEL DESARROLLADOR** 

###### **Consulta y Desbloqueo de Despachos (WGesINV)** 

```
HTTP/1.1 200 OK
Content-Type: application/soap+xml; charset=utf-8 Content-
Length: length
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <ConsultaIdTransaccionDespachoResponse
xmlns="ar.gov.afip.dia.serviciosweb.WGesINV">
      <ConsultaIdTransaccionDespachoResult>
        <Recibo>
          <CodErr>int</CodErr>
          <DesError>string</DesError>
          <DescAdicErr>string</DescAdicErr>
        </Recibo>
          <IdTransaccion>string</IdTransaccion>
<IdVUCE>string</IdVUCE>
      </ConsultaIdTransaccionDespachoResult>
    </ConsultaIdTransaccionDespachoResponse>
  </soap12:Body>
</soap12:Envelope>
```

##### **Resultado de Salida** 

###### RtaIdTransaccion 

|**Atributo**|**Descripción**|**Tipo**|**Observaciones**|
|---|---|---|---|
|Recibo|Acuse de Recibo|Recibo||
|IdTransaccion|Identificador de la transacción|C(255)||
|IdVUCE|Identificador VUCE|C(255)||



<u>Estructura Recibo</u> 

|**Atributo**|**Descripción**|**TIPO**|
|---|---|---|
|CodError|Código de Error|N(5)|
|DesError|Descripción del Error|C(255)|
|DescAdicErr|Descripción Adicional del Error|C(255)|



###### <u>Tabla de Códigos de Error de validación de formatos y consistencia:</u> 

|**NroError**||**Mensaje de Error**|
|---|---|---|
|20304|Procedimiento terminado OK.||



###### <u>Tabla de Códigos de Error de validación de lógica de negocio:</u> 

**NroError Mensaje de Error** 

Página 40 de 45 

**WebService MANUAL DEL DESARROLLADOR** 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0041-01.png)


**Consulta y Desbloqueo de Despachos (WGesINV)** 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0041-03.png)


<!-- Start of picture text -->
411 Código $1 $2 inexistente<br>30349 Estado inválido<br><!-- End of picture text -->

Página 41 de 45 

**WebService MANUAL DEL DESARROLLADOR** 

**Consulta y Desbloqueo de Despachos (WGesINV)** 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0042-02.png)


### **METODO DUMMY** 

Validación de Estructura 

```
 [Visual Basic]
Public Function Dummy() As WsDummyResponse
```

Método Dummy para verificación de funcionamiento 

A través del WebMethod _Dummy_ se accede a la verificación del funcionamiento de la infraestructura con respecto a: 

- Servidor de Aplicación. 

- Servidor de Ticket. 

- Servidor de Base de Datos. 

El WebMethod devolverá en cada caso un “OK” si es correcto o un “NO” en caso contrario. 

|**ATRIBUTO**|**DESCRIPCION**|**TIPO**|
|---|---|---|
|Appserver|Resp. Servidor de Aplicación.|C(2)|



Página 42 de 45 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0043-00.png)


###### **WebService MANUAL DEL DESARROLLADOR** 

**Consulta y Desbloqueo de Despachos (WGesINV)** 

Dbserver Resp. Servidor de Base de Datos. C(2) 

#### **Resultado de Salida** 

```
HTTP/1.1 200 OK
Content-Type: application/soap+xml; charset=utf-8 Content-
Length: length
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap12="http://www.w3.org/2003/05/soapenvelope">   <soap12:Body>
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

Authserver Resp. Servidor de Tiket C(2) 

Página 43 de 45 

**WebService MANUAL DEL DESARROLLADOR** 

**Consulta y Desbloqueo de Despachos (WGesINV)** 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0044-02.png)


### **TABLAS DE REFERENCIA** 

#### **Identificador Campo** 

|**CODIGO**|**CAMPO**|
|---|---|
|100|EJERCICIO DE REGISTRO|
|101|FECHA DE REGISTRO|
|102|CODIGO DE BODEGA INSCRIPTO ANTEA EL INV|
|103|OBSERVACIONES|
|104|NUMERO DE INSCRIPTO|
|105|RAZON SOCIAL DEL COMPRADOR EN EL EXTERIOR|
|106|DOMICILIO DEL COMPRADOR EN EL EXTERIOR|
|107|MEDIO DE TRANSPORTE|
|108|LUGAR DE DESCARGA|
|109|GRADOS BRIX|
|110|CUIT PROPIETARIO DEL PRODUCTO EXPORTADO|
|111|RAZON SOCIAL PROPIETARIO DEL PRODUCTO EXPORTADO|
|112|CODIGO DE PRODUCTO REGISTRADO EN INV|
|113|VARIEDAD 1|
|114|VARIEDAD 2|
|115|VARIEDAD 3|
|116|ELABORACION|
|117|PROCEDENCIA|
|118|NUMERO FRIGORIFICO|
|119|VALORES POSIBLES PROPIO O TERCEROS|
|120|NUMERO DE ANALISIS|
|121|CANTIDAD CAJAS|
|122|TIPO DE ENVASE|
|123|CAPACIDAD DEL ENVASE|
|124|CANTIDAD DE ENVASES|
|125|IDENTIFICACION GEOGRAFICA|
|126|LOTE|
|127|EXPRESION MANIFESTADA|



Página 44 de 45 

**WebService MANUAL DEL DESARROLLADOR** 

**Consulta y Desbloqueo de Despachos (WGesINV)** 


![](images/WGESINV__wgesinv-ManualParaElDesarrollador.pdf-0045-02.png)


#### **Identificador Rubro** 

|**CODIGO**|**RUBRO**|
|---|---|
|5001|CABECERA DEL TRAMITE|
|5002|RUBRO I - DATOS DEL EXPORTADOR|
|5003|RUBRO II - DATOS DEL IMPORTADOR|
|5004|OTROS CERTIFICADOS|
|5005|PLANILLA DE TERCEROS|
|5006|RUBRO V - DATOS DE LOS PRODUCTOS EXPORTADOS|



Página 45 de 45 

