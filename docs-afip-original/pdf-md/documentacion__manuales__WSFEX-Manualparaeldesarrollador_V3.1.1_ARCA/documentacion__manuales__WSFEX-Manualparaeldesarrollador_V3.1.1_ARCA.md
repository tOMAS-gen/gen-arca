---
source_pdf: documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf
pages: 59
---

> **Fuente original:** [documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf](../../assets/pdf/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0001-00.png)


# **Facturación Electrónica** 

Factura de Exportación Versión 3.1.0 R.G. N° 2.758 Manuales para el desarrollador Versión correspondiente al 18 de Agosto de 2025 

**Agencia de Recaudación y Control Aduanero Subdirección General de Sistemas y Telecomunicaciones ARCA-SDG SIT** 

Página 1 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0002-01.png)


### **Historial de modificaciones** 

|**Ver**|**Fecha**|**Edición**|**Descripción**|
|---|---|---|---|
|0.1|29-11-2010|SDG SIT/DIF|Versión inicial del documento|
|0.1|23-01-2010|SDG SIT/DIF|Versión inicial del documento|
|0.2|26-01-2010|SDG SIT/DIF|Se agregó  Dummy|
|0.3|28-01-2010|SDG SIT/DIF|Se eliminó  el método  FEXGETPARAM_Fpago|
|0.4|01-02-2010|SDG SIT/DIF|Se incorporaron métodos de consulta de cotización de mone-<br>da FEXGetPARAM_Ctz; de estado de puntos de venta habili-<br>tados FEXGetPARAM_PtoVenta y de verificación de existen-<br>cia de Permiso de embarque FEXCheck_Permiso.<br>Se corrigieron especificaciones de campo y sus longitudes.<br>Se cambió la validación de fecha de comprobante, la longitud<br>del campo id_impositivo, y la longitud del pro_codigo.|
|0.5|04-02-2010|SDG SIT/DIF|Se modificó el campo <incoterms>; se incorporó el método de<br>consulta de respectivo FEXGetPARAM_Incoterms.<br>Se modifican parámetros de ingreso método FEXCheck_Per-<br>miso|
|0.6|10-02-2010|SDG SIT/DIF|Modificación de tipos datos en WSDL y  agregado  de campo<br>en métodos FEXAuthorize y FEXGetCmp|
|0.7|25-03-2010|SDG SIT/DIF|Correcciones varias en validaciones|
|0.8|16-04-2010|SDG SIT/DIF|Modificación objeto Response del  método  FEXAuthorize|
|0.9|26-04-2010|SDG SIT/DIF|Modificación control sobre Cmps_asoc en método FEXAutho-<br>rize. Modificación precisión campo Imp_total|
|1.0|01-04-2011|SDG SIT/DIF|Se levanta validación sobre los permisos de embarque para<br>que acepte más de 5 permisos en un mismo request.<br>A nivel de ítem, se amplía la cantidad de decimales para pre-<br>cio unitario y cantidad a 6.<br>Se cambia el formato de algunos campos por el tratamiento de<br>decimales. El formato pasa de  Double a Decimal.<br>Se agrega bonificación a nivel de ítem. (6 decimales)<br>Concepto de señas y bonificación general, a nivel del compro-<br>bante.<br>Los importes totales del ítem y del comprobante se limitan a 2<br>decimales.<br>Se valida el total del ítem y del comprobante con los márgenes<br>de error absoluto y relativo indicados  enMargen de error me<br>-<br>diante (Error Absoluto y Error Relativo)<br>(criterio Round Half<br>Even) a 5 decimales.<br>Acepta total del ítem igual a cero, también se permite que el<br>precio unitario sea 0.<br>Se amplía la longitud máxima del campo <Obs_comerciales><br>a 4000 caracteres.<br>Incoterms, solamente es obligatorio si es una factura (Cbte_Ti-<br>po=19) y concepto igual a productos (Tipo_expo=1)<br>Permite asociar remitos de tabaco.  Esto es solamente para<br>las empresas que exportan tabaco. Se modificó la estructura<br>del array de comprobantes asociados para que pueden infor-<br>mar la CUIT en caso de ser un remito tabaco realizado por un<br>tercero.<br>Se reemplaza el nombre del campo Tipo_cbte por Cbte_Tipo.<br>Se reemplaza el nombre del método FEXGetPARAM_Tipo_-<br>Cbte por FEXGetPARAMCbteTipo|
|1.1|06-01-2014|SDG SIT/DIF|__<br>Se agrega validación sobre la cotización de la moneda extran-<br>jera.|
|1.2|30-12-2014|SDG SIT/DIF|<br>Se agrega validación sobre los emisores de comprobantes de<br>Servicios.|
|1.3|22-09-2017|SDG SIT/DIF|Se agrega estructura de datos opcionales para dar soporte a<br>Exporta-Simple.<br>Se agregan las validaciones del 2000 al 2030 al momento de<br>autorizar el comprobante.|



Página 2 de 59 

###### **<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0003-01.png)


|1.4|01-10-2018|SDG SIT/DIF|Se amplía el campo punto de venta de numérico de 4 a numé-<br>rico de 5.|
|---|---|---|---|
||||Se modifica la estructura general de los mensajes de respues-<br>ta incluyendo información adicional al header del response<br>(ver punto 1.4).<br>Se modifican las validaciones 1510, 1667, 1690|
|1.4.2|26-01-2019|SDG SIT/DIF|Se quita la validación 2033|
||||Se modifica la validación 1500|
|1.5.0|31-01-2019|SDG SIT/DIF|Para las validaciones de Comprobantes de Servicios se reali-<br>zaron los siguientes cambios:|
||||-<br>Se modifica la validación 1590<br>-<br>Se agregan los siguientes 3códigos: 2040 a la 2054|
||||-<br>Se agrega el siguiente método:  FEXGetPARAM_MO-<br>N_CON_COTIZACION, apartado 2.19|
||||También se agregan las siguientes validaciones generales:<br>2031 y 2032|
|1.6.0|23-09-2019|SDG SIT/DIF|<br>Se modifica la validación 1668. Cuando el tipo de exportación<br>es 4 (Tipo_expo=4) no se valida que se encuentre registrado<br>como exportador.<br>Se agrega fecha de pago en autorización y consulta de com-<br>probantes que son del tipo Factura de Servicios u Otros. Vali-<br>daciones 1671, 1672, 1673, 1674. Para dar soporte al requeri-<br>miento se modifican los complexType ClsFEXRequest y<br>ClsFEXGetCMPR. La fecha de pago debe informarse, a partir<br>del**01/11/2019**será obligatorio.|
||||Se agrega el siguiente código de validación  2055|
|1.7.0|20-11-2019|SDG SIT/DIF|<br>Se agrega funcionalidad de exportación simplificada.<br>Se dan de baja los sig. códigos;  2000, 2009, 2014, 2015,<br>2024, 2025, 2030<br>Se modifican los sig. códigos: 2005, 2006, 2007, 2008, 2010,<br>2026, 2027<br>Se dan de alta los sig. códigos: 2056, 2057, 2058, 2059, 2060,<br>2061|
|1.8.0|04-11-2020|SDG SIT/DIF|Se agrega validación funcional al momento de invocar al mé-<br>todo FEXCheck_Permiso bajo el mismo código 1810|
|1.9.0|14-09-2021|SDG SIT/DIF|<br>Se agrega funcionalidad de exportación simplificada version 2|
||||Se dan de baja los sig. códigos;  2000, 2009, 2014, 2015,<br>2024, 2025, 2030<br>Se modifican los sig. códigos: 2005, 2006, 2007, 2008, 2010,<br>2026, 2027|
||||Se dan de alta los sig. códigos: 2056, 2057, 2058, 2059, 2060,<br>2061|
|1.10.0|01-01-2023|SDG SIT/DIF|Se modifica la validación del código 1667|



Página 3 de 59 

###### **<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0004-01.png)


|2.0.0|01-02-2023|SDG SIT/DIF|Según las resoluciones de remitos Harineros RG 5264/2022<br>procedemos a hacer las adecuaciones del servicio mediante<br>las sig. actualizaciones:<br>Se agrega un método público “FEXGetPARAM_Actividades“,<br>que permite determinar todas las actividades vigentes del<br>emisor del comprobante.<br>Se agrega una estructura de actividades vinculadas al<br>comprobante tanto en el método “FEXAuthorize”, como en las<br>consultas de los comprobantes ya autorizados.<br>Se agregan una lista de códigos con validaciones con el<br>objetivo de controlar las actividades y los remitos asociados<br>según correspondan.|
|---|---|---|---|
||||Para FEXAuthorize, se dan de alta los sig. códigos:<br>1821, 1822, 1823, 2100, 2101, 2102, 2103, 2104, 2105, 2106,<br>2107, 2108, 2109, 2110, 2111, 2112,  2113<br>De obtenerse los sig. códigos de validación: 2107, 2108, 2109,<br>2110, 2111, 2112,  2113<br>Si la actividad es Harina y la fecha de emisión se encuentra<br>comprendida entre el 01/02/2023 y el 28/02/2023 los códigos<br>SOLO observan el comprobante. Con fecha igual o posterior<br>al 01/03/2023 los comprobantes pasan a quedar rechazados.<br>Se modifican los sig. códigos: 1755, 1818, 1819, 1667|
|2.0.1|15-03-2023|SDG SIT/DIF|<br>Se extienden las adecuaciones de la versión anterior (2.0.0)<br>para los remitos de Tabaco Acondicionado según lo dispuesto<br>en la RG 5264/2022|
|2.1.0|03-01-2024|SDG SIT/DIF|Se agregan validaciones con observaciones 14, 15, 16 y 17.<br>Ver apartado “Otras Observaciones”.|
|3.0.0|17-03-2025|SDG SIT/DIF|Se agrega el campo <CanMisMonExt> sobre el método<br>público ‘FEXAuthorize’. De informarse, solo corresponde para<br>Facturas  (cod 19) y moneda distinta a pesos Argentinos. No<br>debe informarse si la Factura es en Pesos o el tipo de<br>comprobante es Nota de Débito/Crédito.|
||||Si se indica en la Factura que “El pago se realiza en la misma<br>moneda”, y corresponde a una de las monedas con cotización<br>en Banco Nación, la cotización debe coincidir exactamente<br>con la registrada en las Bases del Organismo para el día  hábil<br>cambiario anterior a la fecha del comprobante, excepto que el<br>comprobante sea generado con una fecha posterior a la fecha<br>actual, en ese caso se tomará la cotización del día hábil<br>cambiario  anterior a la fecha actual.<br>Por otro lado, si se indica en la Factura que “El pago se realiza<br>en la misma moneda” puede omitir el campo de Cotización de<br>Moneda y en este caso se registrará el comprobante con la<br>cotizacion registrada en las bases del Organismo.|
||||Asimismo se agregan los siguientes códigos de errores: 1602,<br>1603, 1604 1605|
||||Se modifica el método "FEXGetPARAM_Ctz", agregando de<br>forma opcional la fecha de la cotización <FchCotiz > a querer<br>consultar. Se agrega el código de error 1003 para validar el<br>nuevo campo.|
||||Se modifica el método de consulta de comprobantes<br>“FEXGetCMP” con el fin de recibir en el response el nuevo<br>campo opcional <CanMisMonExt>.|
|3.1.0|10-08-2025|SDG SIT/DIF|Se agregan validaciones al método de consulta<br>FEXGetLast_CMP. Los nuevos códigos de error son 1606 y<br>1607 para validar los campos Cbte_Tipo y Pto_venta<br>respectivamente|
|3.1.1|18-08-2025|SDG SIT/DIF|.<br>Se agrega el código 21 para FEXAuthorize.|



Página 4 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0005-01.png)


### **Contenido** 

|**1 INTRODUCCIÓN.............................................................................................................................................7**<br>|
|---|
|1.1  OBJETIVO.......................................................................................................................................................7<br>1.2  ALCANCE........................................................................................................................................................7<br>|
|1.3  AUTENTICACIÓN..............................................................................................................................................7|
|1.4  ESTRUCTURA GENERAL DEL MENSAJE DERESPUESTA(RESPONSE)..................................................................7<br>1.5  MANEJO TRANSACCIONAL...............................................................................................................................8|
|1.6  TRATAMIENTO DE ERRORES EN ELWS............................................................................................................9<br>|
|1.7   TRATAMIENTO DE EVENTOS EN ELWS............................................................................................................9|
|1.8  DIRECCIÓNURL..........................................................................................................................................10|
|1.9  CANALES DEATENCIÓN................................................................................................................................10|
|1.10  SITIOS DECONSULTA..................................................................................................................................10|
|**2 WS DE NEGOCIO..........................................................................................................................................11**|
|2.1  AUTORIZADOR(FEXAUTHORIZE)...................................................................................................................11|
|2.1.1  DIRECCIÓNURL.......................................................................................................................................11|
|2.1.2  ESQUEMÁTICO DE ESTRUCTURA DEL REQUERIMIENTO................................................................................11|
|213  MENSAJEDESOLICITUD11|
|..  .............................................................................................................................<br>2.1.4  MENSAJE DE RESPUESTA...........................................................................................................................16|
|2.1.5  VALIDACIONESDECABECERAYERRORES..................................................................................................17|
|<br>2.1.6  VALIDACIONES DE NEGOCIO Y ERRORES.....................................................................................................17|
|2.1.7  OTROS ERRORES......................................................................................................................................26<br>|
|2.1.8  OTRASOBSERVACIONES/RECHAZOS..........................................................................................................26|
|2.1.9  EJEMPLOREQUEST1................................................................................................................................26<br>|
|2.1.10  EJEMPLOREQUEST2 (CON COMPROBANTE ASOCIADO)............................................................................27|
|2.1.11  EJEMPLOREQUEST3 (CON BONIFICACIÓN A NIVEL DE ÍTEM,CAMPOPRO_BONIFICACION).........................28<br>|
|2.1.12  EJEMPLOREQUEST4 (CON BONIFICACIÓN/DESCUENTOGLOBAL)............................................................29|
|<br>2.2  RECUPERADOR DE COMPROBANTE(FEXGETCMP).......................................................................................30<br>|
|2.2.1  DIRECCIÓNURL.......................................................................................................................................30|
|2.2.2  MENSAJE DE SOLICITUD.............................................................................................................................31<br>|
|2.2.3  MENSAJE DE RESPUESTA...........................................................................................................................31<br>2.2.4  ERRORES..................................................................................................................................................34|
|2.3  RECUPERADORDEÚLTIMOVALORDEIDDEREQUERIMIENTO(FEXGETLASTID)...........................................34|
|_<br>2.3.1  DIRECCIÓNURL.......................................................................................................................................34|
|2.3.2  MENSAJE DE SOLICITUD.............................................................................................................................34<br>|
|2.3.3  MENSAJE DE RESPUESTA...........................................................................................................................35|
|234  VALIDACIONESACCIONESYERRORES35|
|..,  .......................................................................................................<br>2.4  RECUPERADOR DEL ÚLTIMOCBTE_NRO AUTORIZADO(FEXGETLAST_CMP)..................................................36|
|<br>2.4.1  DIRECCIÓNURL.......................................................................................................................................36<br>|
|2.4.2  MENSAJE DE SOLICITUD.............................................................................................................................36|
|2.4.3  MENSAJE DE RESPUESTA...........................................................................................................................36<br>|
|2.4.4  VALIDACIONES,ACCIONES Y ERRORES.......................................................................................................37|
|<br>2.5  RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DEMONEDA(FEXGETPARAM_MON)................37<br>|
|2.5.1  DIRECCIÓNURL.......................................................................................................................................37|
|2.5.2  MENSAJE DE SOLICITUD.............................................................................................................................37|
|2.5.3  MENSAJEDERESPUESTA...........................................................................................................................38|
|<br>2.5.4  VALIDACIONES,ACCIONES Y ERRORES.......................................................................................................38|
|2.6  RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DETIPOS DE COMPROBANTE<br>|
|(FEXGETPARAM_CBTE_TIPO)..........................................................................................................................39|
|261  DIRECCIÓNURL39|
|.........................................................................................................................................<br>2.6.2  MENSAJE DE SOLICITUD.............................................................................................................................39|
|2.6.3  MENSAJE DE RESPUESTA...........................................................................................................................39<br>|
|2.6.4  VALIDACIONES,ACCIONES Y ERRORES.......................................................................................................40|
|2.7  RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DETIPO DE EXPORTACIÓN<br>|
|(FEXGETPARAM_TIPO_EXPO)..........................................................................................................................40<br>271  DIRECCIÓNURL40|
|.........................................................................................................................................<br>2.7.2  MENSAJE DE SOLICITUD.............................................................................................................................40|
|2.7.3  MENSAJE DE RESPUESTA...........................................................................................................................41<br>|
|2.7.4  VALIDACIONES,ACCIONES Y ERRORES.......................................................................................................42|
|<br>2.8  RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DEUNIDADES DEMEDIDA(FEXGETPARAM_UMED)<br>|
|...........................................................................................................................................................................42|
|2.8.1  DIRECCIÓNURL.......................................................................................................................................42|
|2.8.2  MENSAJEDESOLICITUD.............................................................................................................................42|
|<br>2.8.3  MENSAJE DE RESPUESTA...........................................................................................................................42<br>284  VALIDACIONES ACCIONESYERRORES43|
|..,  .......................................................................................................<br>2.9  RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DEIDIOMAS(FEXGETPARAM_IDIOMAS).............43|



Página 5 de 59 

###### **<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0006-01.png)


|2.9.1  DIRECCIÓNURL.......................................................................................................................................43<br>2.9.2  MENSAJE DE SOLICITUD.............................................................................................................................44|
|---|
|2.9.3  MENSAJE DE RESPUESTA...........................................................................................................................44|
|2.9.4  VALIDACIONES,ACCIONES Y ERRORES.......................................................................................................45|
|2.10  RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DEPAÍSES(FEXGETPARAM_DST_PAIS)..........45|
|2.10.1  DIRECCIÓNURL.....................................................................................................................................45|
|2.10.2  MENSAJE DE SOLICITUD...........................................................................................................................45<br>|
|2.10.3  MENSAJE DE RESPUESTA.........................................................................................................................46|
|2.10.4  VALIDACIONES,ACCIONES Y ERRORES.....................................................................................................46|
|2.11  RECUPERADOR DE VALORES REFERENCIALES DEINCOTERMS(FEXGETPARAM_INCOTERMS).....................46|
|2.11.1  DIRECCIÓNURL.....................................................................................................................................46|
|2.11.2  MENSAJE DE SOLICITUD...........................................................................................................................47|
|2.11.3  MENSAJE DE RESPUESTA.........................................................................................................................47|
|2.11.4  VALIDACIONES,ACCIONES Y ERRORES.....................................................................................................48|
|2.12  RECUPERADOR DE VALORES REFERENCIALES DECUITS DEPAÍSES(FEXGETPARAM_DST_CUIT)...........48|
|2.12.1  DIRECCIÓNURL.....................................................................................................................................48|
|2.12.2  MENSAJE DE SOLICITUD...........................................................................................................................48|
|2.12.3  MENSAJE DE RESPUESTA.........................................................................................................................49|
|2.12.4  VALIDACIONES,ACCIONES Y ERRORES.....................................................................................................49|
|2.13  RECUPERADOR DE COTIZACIÓN DE MONEDA(FEXGETPARAM_CTZ)..........................................................49|
|2.13.1  DIRECCIÓNURL.....................................................................................................................................49|
|2.13.2  MENSAJE DE SOLICITUD...........................................................................................................................50|
|2.13.3  MENSAJE DE RESPUESTA.........................................................................................................................50|
|2.13.4  VALIDACIONES,ACCIONES Y ERRORES.....................................................................................................51|
|2.14  RECUPERADOR DE LOS PUNTOS DE VENTA ASIGNADOS AFACTURACIÓN ELECTRÓNICA DE COMPROBANTES DE|
|EXPORTACIÓN VÍAWEBSERVICES(FEXGETPARAM_PTOVENTA).......................................................................51<br>|
|2.14.1  DIRECCIÓNURL.....................................................................................................................................51|
|2.14.2  MENSAJE DE SOLICITUD...........................................................................................................................51|
|2.14.3  MENSAJE DE RESPUESTA.........................................................................................................................51|
|2.14.4  VALIDACIONES,ACCIONES Y ERRORES.....................................................................................................52|
|2.15  RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DETIPOS DE DATOSOPCIONALES|
|(FEXGETPARAM_OPCIONALES).........................................................................................................................52<br>|
|2.15.1  DIRECCIÓNURL.....................................................................................................................................52<br>2.15.2  MENSAJE DE SOLICITUD...........................................................................................................................52|
|2.15.3  MENSAJE DE RESPUESTA.........................................................................................................................53|
|2.15.4  VALIDACIONES,ACCIONES Y ERRORES.....................................................................................................54<br>|
|2.16  VERIFICADOR DE EXISTENCIA DEPERMISO/PAÍS DE DESTINACIÓN EN BASES DE DATOS ADUANERAS|
|(FEXCHECK_PERMISO).......................................................................................................................................54|
|2.16.1  DIRECCIÓNURL.....................................................................................................................................54|
|<br>2.16.2  MENSAJE DE SOLICITUD...........................................................................................................................54|
|2.16.3  MENSAJE DE RESPUESTA.........................................................................................................................54|
|2.16.4  VALIDACIONES,ACCIONES Y ERRORES.....................................................................................................55<br>|
|2.17  MÉTODODUMMY PARA VERIFICACIÓN DE FUNCIONAMIENTO DE INFRAESTRUCTURA(FEXDUMMY).................55|
|<br>2.17.1  DIRECCIÓNURL.....................................................................................................................................55|
|2.17.2  MENSAJE DE SOLICITUD...........................................................................................................................55|
|2.17.3  MENSAJE DE RESPUESTA.........................................................................................................................56|
|2.18  MARGEN DE ERROR MEDIANTE(ERRORABSOLUTO YERRORRELATIVO)......................................................56|
|<br>2.19  RECUPERADOR DE VALORES REFERENCIALES DE CÓDIGOS DEMONEDA|
|(FEXGETPARAMMONCONCOTIZACION).................................................................................................57|
|___<br>2.19.1  DIRECCIÓNURL.....................................................................................................................................57|
|2.19.2  MENSAJE DE SOLICITUD...........................................................................................................................57|
|2.19.3  MENSAJEDERESPUESTA.........................................................................................................................57|
|<br>2.19.4  VALIDACIONES,ACCIONES Y ERRORES.....................................................................................................58|
|220  RECUPERAELLISTADODELASDIFERENTESACTIVIDADESHABILITADASPARAELEMISOR|
|.          <br>(FEXGETPARAMACTIVIDADES)58|
|_........................................................................................................................<br>2.20.1  DIRECCIÓNURL.....................................................................................................................................58|
|2.20.2  MENSAJE DE SOLICITUD...........................................................................................................................58|
|2203  MENSAJEDERESPUESTA59|
|..  .........................................................................................................................<br>2.20.4  VALIDACIONES,ACCIONES Y ERRORES.....................................................................................................59|



Página 6 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0007-01.png)


## **1 Introducción** 

#### **1.1 Objetivo** 

Este documento está dirigido a quienes tengan que desarrollar el cliente consumidor de los WebServices correspondientes al servicio de Facturación Electrónica - Factura de exportación (WSFEXV1). 

#### **1.2 Alcance** 

Este documento brinda las especificaciones técnicas para desarrollar el cliente de WebServices para usar el WSFEXV1. Debe complementarse con los documentos relativos a: Servicio de Autenticación y Autorización y Establecimiento del canal de comunicación. 

#### **1.3 Autenticación** 

Para utilizar cualquiera de los métodos disponibles en el presente WS es necesario un Ticket de Acceso provisto por el WS de Autenticación y Autorización (WSAA). 

Recordar que para consumir el WS de Autenticación y Autorización WSAA es necesario obtener previamente un certificado digital desde clave fiscal y asociarlo al ws de negocio **"Factura Electrónica de exportación"** . 

Al momento de solicitar un Ticket de Acceso por medio del WS de Autenticación y Autorización WSAA tener en cuenta que debe enviar el tag service con el valor "wsfex" y que la duración del mismo es de 12 hs. 

Para más información deberá redirigirse a los manuales www.arca.gob.ar/ws. 

#### **1.4 Estructura general del mensaje de Respuesta (response)** 

Los mensajes de respuesta que se transmiten tienen implementado el subelemento FEHeaderInfo contenido en el elemento opcional Header, que se contempla en la estructura SOAP. En este webservice se utiliza para brindar información contextual relacionada con el proceso del mensaje. El procesamiento de dicha información no es obligatoria en los respectivos clientes, pero contribuye con información contextual de procesamiento que es de utilidad ante posibles eventualidades. 

Ejemplo de mensaje de respuesta en el ambiente de Testing 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"> 

**<soap:Header> <FEHeaderInfo xmlns="http://ar.gov.afip.dif.fexv1/"> <ambiente>Homologacion - Clo</ambiente> <fecha>2018-09-26T12:57:46.2466835-03:00</fecha>** 

Página 7 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0008-01.png)


**<id>1.0.3.0</id> </FEHeaderInfo> </soap:Header>** <soap:Body> </soap:Body> </soap:Envelope> 

Ejemplo de mensaje de respuesta en el ambiente de Producción 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"> 

**<soap:Header> <FEHeaderInfo xmlns="http://ar.gov.afip.dif.fexv1/"> <ambiente>Produccion - Pto</ambiente> <fecha>2018-09-26T12:57:46.2466835-03:00</fecha> <id>1.0.3.0</id> </FEHeaderInfo> </soap:Header>** <soap:Body> </soap:Body> </soap:Envelope> 

#### **1.5 Manejo transaccional** 

Es común que se produzcan interrupciones en la comunicación entre el cliente y el servicio web. WSFEXV1 ha sido diseñado para tener en cuenta este tipo de situaciones. A continuación se describen los problemas y su correspondiente solución: 

a) Se corta la comunicación cuando el usuario envía la solicitud de CAE hacia WSFEXV1 

Solución: El usuario simplemente vuelve a enviar la misma solicitud de CAE (igual Cmp.Id) a WSFEXV1, a efectos de que este la procese. WSFEXV1 devuelve FEXResultAuth con el campo <Reproceso> = "N". 

- b) Se corta la comunicación cuando WSFEXV1 envía la respuesta hacia el cliente (error de time-out) 

WSFEXV1 almacena en su base de datos todas las solicitudes de CAE que fueron aprobadas. 

Solución: En este caso el usuario simplemente debe volver a enviar la misma solicitud de CAE (igual Cmp.Id)  a WSFEXV1. El sistema busca la solicitud recibida en su base de datos y, si la encuentra, retorna la respuesta con el campo <Reproceso> = "S". Si no la encuentra, la procesa normalmente, generando una respuesta con el campo <Reproceso>="N". 

De esta descripción surgen algunas conclusiones importantes: 

● Es fundamental asegurarse de no repetir accidentalmente el <Id>. A estos efectos, se puede utilizar, por ejemplo, algún elemento tipo sequence generado por el motor de base de datos en uso, o alguna representación numérica de la fecha/hora. 

Página 8 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0009-01.png)


● Debe archivarse el <Id> de cada solicitud puesto que va a ser el único modo de recuperar en caso de error en la comunicación de retorno de la información. 

- En el caso de olvido o confusión respecto de alguno de estos datos, WSFEXV1 provee los siguientes métodos: 

   - FEXGetLast_ID: Este método devuelve el último <Id> (el máximo) recibido por WSFEXV1. 

   - FEXGetLast_CMP: Este método devuelve el último comprobante recibido y aprobado por WSFEXV1, para un tipo de comprobante y punto de venta dados. 

#### **1.6 Tratamiento de errores en el WS** 

El tratamiento de errores en todos los servicios se realizará de la siguiente manera: 

<s:element minOccurs="0" maxOccurs="1" name="FEXErr" type="tns:ClsFEXErr" /> ... <s:complexType name="ClsFEXErr"> <s:sequence> <s:element minOccurs="1" maxOccurs="1" name="ErrCode" type="s:int" /> <s:element minOccurs="0" maxOccurs="1" name="ErrMsg" type="s:string" /> </s:sequence> </s:complexType> 

Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|FEXErr|Información correspondiente al error. Contiene los datos de<br>ErrCode y ErrMsg|S|
|ErrCode|Código de error|S|
|ErrMsg|Mensaje de error|S|



Para errores internos de infraestructura, los errores se devuelven en la misma estructura (FEXErr) Los códigos de error son: 

|**Código de error**|**Mensaje de error**|
|---|---|
|500|Error interno de aplicación.|
|501|Error interno de base de datos.|
|502/505|Error interno – Autorizador  - Transacción Activa|



#### **1.7 Tratamiento de eventos en el WS** 

Todos los métodos del Web service cuentan con una sección para la comunicación de eventos de ARCA para los clientes, los mismos tienen dos campos: EventCode y EventMsg, el primero contiene el Identificador de mensaje y el segundo, es el mensaje propiamente dicho. 

Ejemplo: 

EventCode =1 

EventMsg=”Por razones de mantenimiento este servicio estará fuera de línea el 1 de enero del 2020 de 17 a 19 hs.” 

<s:element minOccurs="0" <u>maxOccurs="1" name="FEXEvents" t ype="tns:ClsFEXEvents" /></u> ... <s:complexType name="ClsFEXEvents"> <s:sequence> <s:element minOccurs="1" maxOccurs="1" name="EventCode" type="s:int" /> <s:element minOccurs="0" maxOccurs="1" name="EventMsg" type="s:string" /> </s:sequence> </s:complexType> 

Página 9 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0010-01.png)


Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|FEXEvents|Información correspondiente a eventos. Contiene los datos de<br>EventCode y EventMsg|S|
|EventCode|Código de evento (único  e irrepetible)|S|
|EventMsg|Mensaje|S|



#### **1.8 Dirección URL** 

Este servicio se llama en Homologación desde: 

https://wswhomo.afip.gov.ar/wsfexv1/service.asmx 

Para visualizar el WSDL en Homologación: 

https://wswhomo.afip.gov.ar/wsfexv1/service.asmx?WSDL 

Este servicio se llama en Producción desde: 

https://servicios1.afip.gov.ar/wsfexv1/service.asmx 

Para visualizar el WSDL en Producción: 

<u>https://servicios1.afip.gov.ar/wsfexv1/service.asmx?WSDL</u> 

#### **1.9 Canales de Atención** 

Consultas sobre el ambiente de **homologación** : 

- Acerca de certificados y accesos, consultar sitio http://www.arca.gob.ar/ws/ 

Consultas sobre el ambiente de **producción** : 

- sri@arca.gov.ar 

Consultas sobre normativa: 

- facturaelectronica@arca.gov.ar 

#### **1.10 Sitios de Consulta** 

##### <u>Biblioteca Electrónica</u> 

ABC – Consultas y Respuestas Frecuentes sobre: 

   - <u>Funcionalidades del WS</u> 

   - <u>Normativa, Aplicativos y Sistemas. Opción Facturación y Registración</u> 

- <u>Documentación de Ayuda</u> 

Página 10 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0011-01.png)


- <u>http://www.afip.gob.ar/fe/ayuda.asp.</u> 

## **2 WS de Negocio** 

#### **2.1 Autorizador (FEXAuthorize)** 

##### 2.1.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsfexv1/service.asmx
```

Service.asmx es el  webservice global cada uno de sus métodos es invocado  con esta url mas el parámetro “op” con el nombre del método 

<u>Ejemplo:</u> `http://wswhomo.afip.gov.ar/wsfexv1/service.asmx?op=FEXAuthorize` 

- 2.1.2 Esquemático de estructura del requerimiento 

#### **_<u>Comprobante y estructura WS</u>_** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0011-12.png)


<!-- Start of picture text -->
Emisor Tipo  y  Numeración<br>Cliente<br> Doc. Aduaneros  Doc. Asociados<br>……. …….<br>……. …….<br>Items<br> …….<br>…….<br> …….<br>Totales<br><!-- End of picture text -->


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0011-13.png)


<!-- Start of picture text -->
<Cmps_asoc><br><Permisos><br><Cmps><br><Items><br><!-- End of picture text -->

##### 2.1.3 Mensaje de solicitud 

Recibe la información del comprobante a autorizar. 

Página 11 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0012-01.png)


```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXAuthorize xmlns="http://ar.gov.afip.dif.fexv1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
      <Cmp>
        <Id>long</Id>
        <Fecha_cbte>string</Fecha_cbte>
        <Cbte_Tipo>short</Cbte_Tipo>
        <Punto_vta>int</Punto_vta>
        <Cbte_nro>long</Cbte_nro>
        <Tipo_expo>short</Tipo_expo>
        <Permiso_existente>string</Permiso_existente>
        <Permisos>
          <Permiso>
            <Id_permiso>string</Id_permiso>
            <Dst_merc>int</Dst_merc>
          </Permiso>
          <Permiso>
            <Id_permiso>string</Id_permiso>
            <Dst_merc>int</Dst_merc>
          </Permiso>
        </Permisos>
        <Dst_cmp>short</Dst_cmp>
        <Cliente>string</Cliente>
        <Cuit_pais_cliente>long</Cuit_pais_cliente>
        <Domicilio_cliente>string</Domicilio_cliente>
        <Id_impositivo>string</Id_impositivo>
        <Moneda_Id>string</Moneda_Id>
        <Moneda_ctz>decimal</Moneda_ctz>
        <CanMisMonExt>string</CanMisMonExt>
        <Obs_comerciales>string</Obs_comerciales>
        <Imp_total>decimal</Imp_total>
        <Obs>string</Obs>
        <Cmps_asoc>
          <Cmp_asoc>
            <Cbte_tipo>short</Cbte_tipo>
            <Cbte_punto_vta>int</Cbte_punto_vta>
            <Cbte_nro>long</Cbte_nro>
            <Cbte_cuit>long</Cbte_cuit>
          </Cmp_asoc>
          <Cmp_asoc>
            <Cbte_tipo>short</Cbte_tipo>
            <Cbte_punto_vta>int</Cbte_punto_vta>
            <Cbte_nro>long</Cbte_nro>
            <Cbte_cuit>long</Cbte_cuit>
          </Cmp_asoc>
        </Cmps_asoc>
        <Forma_pago>string</Forma_pago>
        <Incoterms>string</Incoterms>
        <Incoterms_Ds>string</Incoterms_Ds>
        <Idioma_cbte>short</Idioma_cbte>
        <Items>
          <Item>
            <Pro_codigo>string</Pro_codigo>
            <Pro_ds>string</Pro_ds>
            <Pro_qty>decimal</Pro_qty>
            <Pro_umed>int</Pro_umed>
            <Pro_precio_uni>decimal</Pro_precio_uni>
            <Pro_bonificacion>decimal</Pro_bonificacion>
```

Página 12 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0013-01.png)


```
            <Pro_total_item>decimal</Pro_total_item>
          </Item>
          <Item>
            <Pro_codigo>string</Pro_codigo>
            <Pro_ds>string</Pro_ds>
            <Pro_qty>decimal</Pro_qty>
            <Pro_umed>int</Pro_umed>
            <Pro_precio_uni>decimal</Pro_precio_uni>
            <Pro_bonificacion>decimal</Pro_bonificacion>
            <Pro_total_item>decimal</Pro_total_item>
          </Item>
        </Items>
        <Opcionales>
           <Opcional>
<Id>string</Id>
<Valor>string</Valor>
           </Opcional>
        </Opcionales>
        <Fecha_pago>string</Fecha_pago>
        <Actividades>
           <Actividad>
<Id>Long</Id>
           </Actividad>
        </Actividades>
      </Cmp>
    </FEXAuthorize>
  </soap:Body>
</soap:Envelope>
```

Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos de Token,<br>Sign , Cuit  e Id|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (Representado o Emisora)|S|



|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Cmp|Información de la factura de ingreso. Contiene los datos de la<br>cabecera del  comprobante,  ítems ( Items), permisos de em-<br>barque (Permisos) y comprobantes asociados (Cmps_asoc)|S|
|Permisos|Información de documentos aduaneros relacionados|N|
|Cmps_asoc|Información de comprobantes de facturación asociados al<br>comprobante solicitado (Factura o Nota de débito contra Nota<br>de crédito solicitada o Remito)|N|
|Items|Información de los ítems que componen el  documento  a au-<br>torizar|S|



**Cmp** : La cabecera del comprobante está compuesta por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Long (N15)|Identificador del  requerimiento|S|
|Cbte_Tipo|Short(N2)|Tipo  de comprobante. Consultar método<br>FEXGetPARAM_Cbte_Tipo<br>Valores permitidos  19,20,21|S|
|Fecha_cbte|String(C8)|Fecha de comprobante (yyyymmdd)|N|
|Punto_vta|Int (N5)|Punto de venta del tipo “Comprobantes de<br>Exportación - Web Services” (Código<br>FEEWS)<br>Consultar Método<br>FEXGetPARAM_PtoVenta.<br>Valores permitidos: desde 00001 hasta|S|



Página 13 de 59 

###### **<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0014-01.png)


|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Cbte_nro|Long (N8)|99998<br>Número del comprobante que se solicita au-<br>torización.<br>Valores permitidos: desde 00000001 hasta<br>99999999|S|
|Tipo_expo|Int (N1)|Tipo  de exportación . Consultar método<br>FEXGetPARAM_Tipo_Expo<br>Valores permitidos: 1,2, 4<br>1= Exportación definitiva de bienes<br>2= Servicios<br>4=Otros|S|
|Permiso_existente|String(C1)|Indica si se posee documento aduanero de<br>exportación (permiso de embarque). Posi-<br>bles Valores: S, N, NULL (vacío)|S|
|Dst_cmp|Double(N3)|País de destino  del  comprobante.  Consul-<br>tar método FEXGetPARAM_DST_pais para<br>código de países.|S|
|Cliente|String (C200)|<br>Apellido y Nombre o Razón Social del  com-<br>prador|S|
|Cuit_pais_cliente|Long (N11)|.<br>CUIT del  país destino/Contribuyente. Con-<br>sultar método FEXGetPARAM_DST_CUIT<br>para valores de cuit de países.<br>No es obligatorio si se ingresó valor en el<br>campo ID_impositivo|<br>N|
|Domicilio_cliente|String<br>(C300)|Domicilio  comercial  cliente.|S|
|ID_impositivo|String<br>(C50)|Clave de identificación tributaria del compra-<br>dor .  No es obligatorio si se ingresó valor en<br>el campo  Cuitpaiscliente|N|
|Moneda_ID|String(C3)|__<br>Código  de moneda. Consultar método FEX-<br>GetPARAMMON para valores permitidos.|S|
|Moneda_Ctz|Decimal(N4,6<br>)|_<br>Cotización  moneda. De informar el campo,<br>el mismo no puede quedar vacío.<br>Consultar método FEXGetPARAM_Ctz.|N|
|CanMisMonExt|String (1)|Marca que identifica si el comprobante se<br>cancela en misma moneda del comprobante<br>(moneda extranjera). Valores posibles S o<br>N|N|
|Obs_comerciales<br>|String(C4000)<br>|.<br>Observaciones comerciales<br>|N<br>|
|Imp_total|Decimal(N13,<br>2)|Importe total|S|
|Obs|String(C1000)|Observaciones|N|
|Formapago|String(C50)|Descripción de forma de pago|N|
|_<br>Incoterms|String(C3)|<br>Incoterms – Cláusula de Venta. Consultar<br>método FEXGetPARAMIncoterms.|N|
|Incoterms_Ds|String(C20)|_<br>Información complementaria del incoterm|N|
|Idioma_cbte|String(C1)|Se deberá indicar en que idioma se hará el<br>documento. Consultar Método FEXGET_-<br>PARAM_IDIOMAS.<br>Valores posibles: 1,2,3<br>1:Español<br>2: Inglés<br>3: Portuués|S|
|Permisos|Permiso|g<br>Detalle de permisos de embarque y destinos<br>de la mercadería.<br>Se puede validar mediante el método:<br>FEXCheck_Permiso|N|
|Cmps_asoc|Cmp_asoc|Detalles de comprobantes asociados.|N|
|Items|Item|Detalle de los ítems del comprobante|S|
|Opcionales<br>|Opcional<br>|Detalle de los datos opcionales<br>|N<br>|
|Fecha_pago<br>Actividades|String(C8)<br>Actividad|Fecha de pago (yyyymmdd)<br>Array para informar las actividades|N<br>N|



Página 14 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 

**Campo Tipo Detalle Obligatorio** asociadas a un comprobante. 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0015-02.png)


**Permisos** : detalle de los permisos de embarque y destinos de las mercaderías: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id_permisos|String (C16)|Código  de despacho – Permiso de Em-<br>barque|N|
|Dst_merc|Int(N3)|País de destino de la mercadería. Ver mé-<br>todo FEXGetPARAM_DST_pais para valo-<br>res posibles|N|



**Cmps_asoc:** detalle de los comprobantes relacionados con el comprobante que se solicita autorizar. 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Cbte_tipo|Short(N3)|Código  de tipo de comprobante. Consultar<br>método  FEXGetPARAM_Cbte_Tipo|N|
|Cbte_punto_vta|Int(N5)|Punto  de venta|N|
|Cbte_nro|Long(N8)|Número de comprobante|N|
|Cbte_cuit|Long(N11)|CUIT que generó el comprobante|N|



**Items:** el detalle de los ítems del comprobante está compuesto por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Pro_codigo|String (C50)|Código  de producto|N|
|Pro_ds|String<br>(C4000)|Descripción de producto|S|
|Pro_qty|Decimal<br>(N12,6)|Cantidad|N|
|Pro_umed|Int(N2)|Unidad de medida. Consultar método<br>FEXGetPARAM_UMed para valores per-<br>mitidos|S|
|Pro_precio_uni|Decimal<br>(N12,6)|Precio unitario|N|
|Pro_bonificacion|Decimal<br>(N12,6)|Bonificación sobre el ítem|N|
|Pro_total_item|Decimal<br>(N13,2)|Importe total ítem|S|



##### **Opcionales:** Campos auxiliares (array).  Adicionales por R.G. 

Si el comprobante que intenta autorizar corresponde a un comprobante de exportación simple según **Resolución General Conjunta 4458/2019** deberá incluir un array de opcionales con registros como el siguiente ejemplo: 

<ar:Opcionales> 

<ar:Opcional> 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0015-13.png)


<ar:Valor>99999999999</ar:Valor>  Documento de exportación 

Simplificada 

</ar:Opcional> 

<ar:Opcional> 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0015-18.png)


<ar:Valor>9999999999999.99</ar:Valor>  Monto FOB 

</ar:Opcional> 

Página 15 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0016-01.png)


##### </ar:Opcionales> 

Importante: Recuerde que si emite notas de crédito o débito con monto FOB en 0 (cero) la cuenta corriente del titular de la mercadería no se ve afectada. 

**Opcional:** datos opcionales del comprobante. Está compuesto por los siguientes campos: 

||**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|---|
|Id||String (4)|Identificador de dato opcional|S|
|Valor||String (250)|Valor que acompaña al identificador.|S|



**Actividad** : Detalle de la actividad relacionada con las actividades (array) que se indican en el <u>comprobante a autorizar.</u> 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Long (6)|Código<br>actividad según método<br>FEXGetPARAM_Actividades|S|



##### 2.1.4 Mensaje de respuesta 

Retorna la información del comprobante de ingreso agregándole el CAE otorgado. Ante cualquier anomalía se retorna un  código de error cancelando la ejecución del  WS. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXAuthorizeResponse xmlns="http://ar.gov.afip.dif.fexv1/">
      <FEXAuthorizeResult>
        <FEXResultAuth>
          <Id>long</Id>
          <Cuit>long</Cuit>
          <Cae>string</Cae>
          <Cbte_Tipo>short</Cbte_Tipo>
          <Punto_vta>int</Punto_vta>
          <Cbte_nro>long</Cbte_nro>
          <Fch_venc_Cae>string</Fch_venc_Cae>
          <Fch_cbte>string</Fch_cbte>
          <Resultado>string</Resultado>
          <Reproceso>string</Reproceso>
          <Motivos_Obs>string</Motivos_Obs>
        </FEXResultAuth>
        <FEXErr>
          <ErrCode>int</ErrCode>
          <ErrMsg>string</ErrMsg>
        </FEXErr>
        <FEXEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </FEXEvents>
      </FEXAuthorizeResult>
    </FEXAuthorizeResponse>
</soap:Body> </soap:Envelope>
```

##### Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|FEXAuthorizeResult|Información del comprobante de ingreso, conteniendo el<br>CAE otorgado. Contiene los datos de FEXResultAuth ,<br>FEXErr y FEXEvents|S|
|FEXResultAuth|Información del resultado  del  proceso de autorización|S|
|FEXErr|Información del error producido (0–OK )|S|



Página 16 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0017-01.png)


|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|FEXEvents|Información de eventos programados (mantenimiento, etc)<br>(0–OK )|S|



**FEXResultAuth** : el resultado del proceso del pedido de autorización tiene los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Long|Identificador del requerimiento|S|
|Cuit|Long(N11)|Cuit del contribuyente|S|
|Cbte_Tipo|Short(N2)|Tipo  de comprobante|S|
|Punto_vta|Int (N5)|Punto de venta|S|
|Cbte_nro|Long (N8)|Número del comprobante que se solicita autoriza-<br>ción.|S|
|Cae|String(C14)|CAE|S|
|Fch_venc_Cae|String(C8)|Fecha de vencimiento del  CAE|S|
|Fch_cbte|String(C8)|Fecha de comprobante|S|
|Resultado|String(C1)|Resultado|S|
|Reproceso|String(C1)|Indica si es un reproceso“S”o“N”|S|
|Motivos_Obs|String(C40)|Observaciones, motivo de rechazo según tabla de<br>motivos|S|



##### 2.1.5 Validaciones de cabecera y errores 

Los siguientes controles se realizan en el WS. 

|**Descripción de la validación**|**Código**<br>**de error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|
|Cuit solicitante sea valida|1002|Debe ser un valor numerico mayor a 0.|
|Identificador del requerimiento sea<br>válido.|1014|Debe ser un valor numerico mayor o igual a 0.|



##### 2.1.6 Validaciones de negocio y errores 

Los siguientes controles se realizan en el WS. 

<u>Validaciones a realizar en la cabecera del comprobante. <Cmp>…</Cmp></u> 

|**Campo/s**|**Código**<br>**de**<br>**Error**|**Descripción de la validación**|
|---|---|---|
|Fecha_cbte|1500|Nulo, o comprendido entre N-5 y N+5 siendo N la Fecha de envío.|
|||Para el caso de comprobantes de servicios de exportación, la fecha de<br>emisión del comprobante no puede ser posterior al mes en curso según<br>normativa vigente|
|Punto_vta|1510|Valor comprendido  entre 1 – 99998 y dado de alta como  punto  de<br>venta “Comprobantes de Exportación - Web Services” (Código FEEWS)<br>Consultar método:  FEXGetPARAM_PtoVenta|
|Cbte_nro|1520|Comprendido entre 1 y 99999999.|
|Cbte_Tipo|1530|Los posibles tipo de comprobantes son: 19, 20, 21<br>19 – Factura de Exportación “E”<br>20 – Nota de Débito por operaciones con el Exterior<br>21 – Nota de Crédito por operaciones con el Exterior<br>Ver método FEXGetPARAM_Cbte_Tipo|
|Fecha_cbte|1535|Verifica que el comprobante ingresado corresponde en secuencia al|



Página 17 de 59 

###### **<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0018-01.png)


|**Campo/s**|**Código**<br>**de**<br>**Error**|**Descripción de la validación**|
|---|---|---|
|Punto_vta<br>||próximo inmediato a autorizar.|
|Cbte_nro<br>CbteTipo|||
|_<br>Tipo_expo|1540|Deberá ser algunos de los valores permitidos.<br>Valores Permitidos: 1, 2, 4<br>1= Exportación definitiva de bienes<br>2= Servicios<br>4= Otros<br>Ver método FEXGetPARAMTioExo|
|Permiso_existente|1550|_p_p<br>Valores posibles: S, N o  “vacío”<br>“S” si ya se dispone del despacho de exportación.<br>“N” si aún no se dispone del despacho de exportación.<br>“vacío” si el campo Cbte_Tipo es 20 ó 21 o si Cbte_Tipo es igual a 19 y<br>el campo Tipo_expo es igual a 2 ó 4.|
|Dst_cmp|1560|Obligatorio. Deberá ser algunos de los valores permitidos. Ver método<br>FEXGetPARAMDSTpais|
|Cuit_pais_cliente|1570|__<br>Deberá ser algunos de los valores permitidos. Ver método FEXGetPA-<br>RAMDSTCUIT|
|ID_impositivo / Cuit_-<br>paiscliente|1580|__<br>Se deberá consignar al menos un campo.|
|_<br>Moneda_id|1590|Deberá ser algunos de los valores permitidos. Ver método FEXGetPA-<br>RAM_MON.<br>Para el caso de estar autorizando comprobantes de Servicio (Tipo_ex-<br>po=2) se deben informar solo monedas que tengan cotización al cierre<br>del día hábil anterior (Para este caso ver método FEXGetPARAM_MO-<br>NCONCOTIZACION)|
|Monedactz|1600|__.<br>Deberá ser mayor a 0, hasta 4 enteros y 6 decimales|
|_<br>Moneda_Id<br>/Moneda_ctz|1601|<br>Moneda_ctz deberá ser igual a 1 cuando de indique Moneda_Id = PES|
|Moneda_ctz|1602|El campo Moneda_ctz es obligatorio si no informa el campo<br>CanMisMonExt con el valor S, y debe ser mayor a 0|
|CanMisMonExt|1603|Si informa el campo CanMisMonExt, los valores posibles son S o N y no<br>debe quedar vacío.|
|Moneda_Id<br>/Moneda_ctz|1604|Si informa el campo MonCotiz, el mismo no podrá superar en 1 a la<br>cotización oficial. Ver Método FEXGetPARAM_Ctz|
|Moneda_Id /<br>CanMisMonExt|1605|Si informa Tipo Cbte 19 y MonID = PES, o Tipo Cbte 20 y 21 el campo<br>CanMisMonExt no debe informarse|
|Imp_total|1610|Deberá ser mayor igual a cero e igual a la suma de los campos<br>Item.Pro_total_item<br>Error relativo porcentual deberá ser <= 0.01% o el error absoluto <=0.01<br>* cantidad de ítems ingresados|
|Forma_pago|1620|Obligatorio  si  el  tipo de comprobantes es 19|
|Idioma_cbte|1630|Obligatorio.  Deberá ser algunos de los valores permitidos.<br>Valores posibles: 1, 2, 3<br>1: Español<br>2: Inglés<br>3: Portugués|
|Incoterms|1640|Ver método FEXGetPARAM_Idiomas<br>Obligatorio en el caso que el tipo de comprobante sea igual a 19 y tipo<br>de operación sea igual a 1 (Productos). Para el resto de los casos es<br>opcional.|
|||Para obtener los valores permitidos consultar el método FEXGetPARA-<br>MIncoterms|
|Incoterms_Ds|1641|_<br>Si se ingresó un valor, el campo Incoterms no puede estar vacío.|
|Incoterms_Ds|1642|Longitud máxima es de 20 caracteres.|
|Cliente<br>Clit|1650<br>1651|Campo Obligatorio, no podrá estar vacío.<br>Litd ái  d 200 t|
|ene<br>Domicilio_cliente|1660|ongu mxma es e  caraceres<br>Campo Obligatorio, no podrá estar vacío|



Página 18 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0019-01.png)


|**Campo/s**|**Código**<br>**de**<br>**Error**|**Descripción de la validación**|
|---|---|---|
|Domicilio_cliente|1661|Longitud máxima es de 300 caracteres|
|Obs/Obs_comerciales|1665|Opcionales. El campo Obs la longitud máxima es 1000 y para el campo<br>Obs_comerciales la longitud máxima es 4000|
|Moneda_Id /Mone-<br>da_ctz|1667|Si Moneda_Id <> PES, el campo Moneda_ctz  no puede ser superior en<br>un 400% ni inferior al 2% de la cotización oficial (ver método FEXGetPA-<br>RAM_Ctz)|
|<Auth><Cuit><br><Cmp><Tipo_expo>|1668|Si el tipo de exportación corresponde al concepto (Tipo_expo=1) Expor-<br>tación definitiva de bienes.  Deberá estar registrado como exportador.|
|Moneda_ctz / Mone-<br>da_ctz|2053|Para el caso de Factura, si está autorizando un comprobante de Servi-<br>cio (Tipo_expo=2) y la moneda es diferente de PES, la cotización debe<br>ser la del día hábil anterior (divisa vendedor) de la fecha de emisión de<br>la factura. En caso que la solicitud sea con fecha anterior a la de la fac-<br>tura, deberá ser igual a la del día hábil anterior de la solicitud.<br>Para el caso de Nota de Débito o Nota de Crédito de Servicio (Tipo_ex-<br>po=2), la cotización informada debe ser la misma que la del comproban-<br>te asociado.|
|<Cmp><Fecha_pago>|1671|Si informa fecha de pago <Cmp><Fecha_pago> debe tener formato váli-<br>do YYYYMMDD.|
|<Cmp><Cbte_Tipo>/<br><Cmp><Tipo_expo>/<br><Cmp><Fecha_pago>|1672|Para comprobantes del tipo “19 - Facturas de Exportación” donde el tipo<br>de exportación es “2 – Servicios / 4 - Otros” la fecha de pago<br><Cmp><Fecha_pago>es obligatoria.|
|<Cmp><Cbte_Tipo>/<br><Cmp><Tipo_expo>/<br><Cmp><Fecha_pago>|1673|Para comprobantes que no son tipo “19 - Facturas de Exportación” la fe-<br>cha de pago <Cmp><Fecha_pago> no debe informarse.|
|<Cmp><Cbte_Tipo>/<br><Cmp><Tipo_expo>/<br><Cmp><Fecha_pago>/<br><Cmp><Fecha_cbte>|1674|Para comprobantes del tipo “19 - Facturas de Exportación” donde el tipo<br>de exportación es “2 – Servicios / 4 - Otros”, la fecha de pago debe ser<br>igual o posterior a la fecha de emisión del comprobante.|



##### <u>Validaciones a realizar en los comprobantes asociados <Cmps_asoc>…</ Cmps_asoc ></u> 

Se deberá informar el/los comprobante/s asociados solamente si el comprobante que se está autorizando corresponde a una Nota de Débito o Nota de Crédito por operaciones con el exterior E, es decir que el campo  Cmp.Cbte_Tipo sea igual a 20 ó 21 o bien, si el comprobante es una Factura de exportación  Cmp.Cbte_Tipo igual a 19 y se informan remitos de Tabaco como comprobantes asociados Cmp_asoc .Cbte_tipo igual a 89, 88, 91, 993, 994. 

La presente grilla identifica las cantidades de comprobantes que se pueden asociar según el tipo de comprobante a autorizar 

|**Cmp.Cbte_Tipo**<br>**(tipo de comprobante**<br>**que se está autorizan-**<br>**do)**|**Cmp_asoc.Cbte_tipo**<br>**(tipos de compro-**<br>**bantes que se pue-**<br>**den asociar)**|**Cantidad**<br>**máxima**|**Validación**|
|---|---|---|---|
|20 ó 21|19, 20 ó 21|1|Que exista el comprobante (solo si el<br>punto de venta es electrónico para<br>Tipo_expo = 1 o 4) Para los casos<br>que Tipo_expo =2 debe existir y ser<br>electrónico.|
|19, 20 ó 21|89, 88, 91, 993, 994|sin tope|Que exista el remito en los registros<br>delaAdministración.|



De informarse deberá cumplir las siguientes validaciones: 

Página 19 de 59 

###### **<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0020-01.png)


|**Campo/s**|**Código**<br>**de**<br>**Error**|**Descripción de la validación**|
|---|---|---|
|Cbte_tipo /Cbte_pun-<br>to_vta / Cbte_nro|1670|Si alguno de estos campos no está vació entonces ninguno de estos<br>debe estar vacío.  Es decir si se informó el tipo de comprobante<br>(Cbte_tipo) entonces se deben informar los campos punto de venta y<br>número de comprobante (Cbte_punto_vta / Cbte_nro)|
|Cbte_tipo|1680|Los posibles tipo de comprobantes son: 19, 20, 21, 88, 89<br>19 – Factura de Exportación “E”<br>20 – Nota de Débito por operaciones con el Exterior<br>21 – Nota de Crédito por operaciones con el Exterior<br>88 -Remito Electrónico de Tabaco Acondicionado<br>89 - Resumen de Datos de Exportación de Tabaco Acondicionado<br>91 - Remito R<br>993 - Remito Electrónico Harinero - Automotor<br>994 - Remito Electrónico Harinero – Ferroviario<br>Ver método FEXGetPARAM_Cbte_Tipo|
|Cbte_punto_vta|1690|De informarse deberá estar comprendido entre 1 – 99998.|
|Cbte_nro|1700|De informarse podrá tomar los valores desde 1 hasta 999999999|
|Cbte_tipo /Cbte_pun-<br>to_vta<br>/ Cbte_nro|1749|Si el tipo de comprobante asociado (Cbte_tipo) es igual a 19, 20 o 21 y<br>el punto de venta informado es electrónico, el punto de venta deberá<br>corresponder a alguno de los tipos de puntos de venta habilitados para<br>Comprobantes de Exportación. Si se cumple, el tipo y número de<br>comprobante informado deberá estar autorizado.|
|Cmps_asoc|1754|No se puede informar más de 1 comprobante asociado, excepto que los<br>mismos sean 88 u 89.|
|Cmps_asoc|1755|No se pueden informar comprobantes asociados cuando  el tipo de<br>comprobante a autorizar es 19 (Factura E), excepto que los mismos<br>sean del tipo 89, 88, 91, 993, 994|
|Cmps_asoc|1818|Si el tipo de comprobante asociado Cbte_tipo es igual 89, 88, 993, o<br>994, entonces éste deberá estar registrado.|
|Cmps_asoc|1819|Si el tipo de comprobante asociado Cbte_tipo es igual a`89, 88, 993,`<br>`o 994,`y el emisor (Cbte_cuit) es distinto al emisor del comprobante<br>que se solicita autorización (<Cuit>) entonces, el comprobante asociado<br>deberá estar registrado como confirmado.|
|Cmps_asoc|1820|Si envía Cmps_asoc, Cmp_asoc es obligatorio|
|Cmps_asoc|1821|Si informa comprobante asociado y sus códigos (Cbte_tipo) son 89, 88,<br>993, o 994, entonces el receptor del comprobante a autorizar debe ser<br>igual al receptor del comprobante asociado.|
|Cmps_asoc|1822|Si informa comprobante asociados y sus códigos (Cbte_tipo)<br>corresponden a 89, 88, 993, o 994, los mismos no deben encontrarse<br>asociado a otro comprobante.|
|Cmps_asoc|1823|Si informa comprobante asociados y sus códigos (Cbte_tipo)<br>corresponden a 89, 88, 993, o 994, tanto el comprobante a autorizar<br>como el comprobante asociado deben corresponder a comprobantes del<br>tipo exportación.|
|Cmps_asoc|2040|Si esta autorizando una N.D. de Servicio (Tipo_expo=2), no se puede<br>asociar mas de una Factura como comprobante asociado<br>(Cmp.Cmps_asoc).|
|Cmps_asoc|2041|Si esta autorizando una N.D. de Servicio (Tipo_expo=2), el comprobante<br>asociado no puede ser del tipo Nota de Debito (Cmp.Cmps_asoc).|
|Cmps_asoc|2042|Si esta autorizando una N.D. de Servicio (Tipo_expo=2), el comprobante<br>asociado no puede ser del tipo Nota de Credito (Cmp.Cmpsasoc).|
|Cmps_asoc|2043|_<br>Si esta autorizando una N.C. de Servicio (Tipo_expo=2), no se puede<br>asociar mas de una Factura como comprobante asociado<br>(Cmp.Cmpsasoc).|
|Cmps_asoc|2044|_<br>Si esta autorizando una N.C. de Servicio (Tipo_expo=2), no se puede<br>asociar mas de una Nota de Debito como comprobante asociado<br>(Cmp.Cmps_asoc).|
|Cmps_asoc|2045|Si esta autorizando una N.C. de Servicio (Tipo_expo=2), el comprobante<br>asociado no puede ser del tipo Nota de Credito (Cmp.Cmps_asoc).|



Página 20 de 59 

###### **<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0021-01.png)


|**Campo/s**|**Código**<br>**de**<br>**Error**|**Descripción de la validación**|
|---|---|---|
|Cmps_asoc|2046|Si esta autorizando una N.C. de Servicio (Tipo_expo=2), no puede<br>ingresar como comprobantes asociados una Factura mas una Nota de<br>Debito (Cmp.Cmps_asoc). Ingrese uno y solo uno de los tipos de<br>comprobantes.|
|Cmps_asoc|2047|Si esta autorizando una N.D. o N.C. comprobante de Servicio (Tipo=2),<br>el campo Cmp.Cmps_asoc es de caracter obligatorio.|
|Cmps_asoc|2048|Si esta autorizando un comprobante de Servicio (Tipo_expo=2), el<br>comprobante asociado debe ser electrónico y existir en las bases del<br>organismo (ARCA).|
|Cmps_asoc|2049|Si esta autorizando un comprobante de Servicio (Tipo_expo=2), el<br>comprobante asociado tambien debe ser de Servicio.|
|Cmps_asoc|2050|Si esta autorizando un comprobante de Servicio (Tipo_expo=2), el pais<br>de destino debe ser el mismo que el comprobante asociado.|
|Cmps_asoc|2051|Si esta autorizando un comprobante de Servicio (Tipo_expo=2), la<br>moneda debe ser la misma que el comprobante asociado o emitirse en<br>PESOS.|
|Cmps_asoc|2052|Si esta autorizando un comprobante de Servicio (Tipo_expo=2), la fecha<br>del comprobante debe ser igual o posterior a la fecha del comprobante<br>asociado.|
|Cmps_asoc|2055|Para comprobante de Servicio (Tipo_expo=2), la Nota de Debito asocia-<br>da que informa debe tener una FACTURA (Cbte_tipo=19) de servicio<br>(Tipo_expo=2) asociada.|



##### <u>Validaciones sobre el permiso de embarque <Permisos>…</Permisos></u> 

Los datos correspondientes a permiso deberán ser informados o no según la siguiente tabla: 

|**Tipo_expo**|**Cbte_Tipo**|**Permiso_existente**|**<Permisos>**<br>**Id_permiso / Dest_-**<br>**merc**|
|---|---|---|---|
|1|19|No|Vacío|
|1|19|Si|Obligatorio|
|1|20|Vacío|Opcional|
|1|21|Vacío|Opcional|
|2 ó 4|19|Vacío|Vacío|
|2 ó 4|20|Vacío|Vacío|
|2 ó 4|21|Vacío|Vacío|



Los errores de validación del cuadro anterior se informaran como error 1720 con su texto descriptivo. 

|**Campo/s**|**Código de**<br>**Error**|**Descripción de la validación**|
|---|---|---|
|||- Obligatorio para Tipo_expo = 1 Cmp.Cbte_Tipo = 19 y<br>Cmp.Permiso_existente = “S”|
|Permisos /<br>Id_permiso|1720|- Enviado. El mismo no debe enviarse cuando  Cmp.Permiso_existente =<br>“N"<br>- Obligatorio (tag Permisos), Si envía <Permisos>, <Permiso> es<br>obligatorio.|



Página 21 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0022-01.png)


De informarse deberá cumplir las siguientes validaciones: 

|**Campo/s**|**Código**<br>**de**<br>**Error**|**Descripción de la validación**|
|---|---|---|
|Id_permiso / Dst_merc|1730|Si se informó el campo Id_permiso deberá informase el campo<br>Dst_merc, como así también si se informó el campo Dst_merc deberá<br>informarse el campo Id_permiso.|
|Tipo_expo / Permisos|1736|No es posible informar estos campos con tipo_expo = 2 ó 4.|
|Id_permiso|1740|Deberá ser un permiso válido, formato 99999AAXX999999A (donde XX<br>podrán ser números o letras).<br>Ver método FEXCHECK_PERMISO.<br>Importante: la combinación Id_permiso y Dst_merc  no pueden repetirse<br>dentro del array de <Permisos>.|
|Dst_merc|1750|Para los posibles valores consultar método FEXGetPARAM_DST_pais.<br>El destino de la mercadería debe corresponder a un país del permiso de<br>embarque (código despacho) asignado al campo Id_permiso.<br>Se puede validar la existencia de un permiso de embarque / destino de<br>la mercadería mediante el método: FEXCHECK_PERMISO|



Validaciones sobre los Ítems del comprobante <Ítems>… </Ítems> 

|**Campo/s**|**Código**<br>**de**<br>**Error**|**Descripción de la validación**|
|---|---|---|
|Pro_codigo|1760|No podrá superar longitud de 50 caracteres|
|Pro_ds|1770|Campo obligatorio. No podrá exceder los 4000 caracteres de longitud.|
|Pro_qty/ Pro_umed/<br>Pro_precio_uni/<br>Pro_bonificacion|1775|Si Pro_umed es igual a 0, 97 ó 99  deberán informar Item.Pro_qty,<br>Item.Pro_precio_uni y Pro_bonificacion igual a 0 ó no informarse.|
|Pro_qty|1780|Es obligatorio si se informa el precio unitario (Pro_precio_uni) o si<br>Pro_umed es distinto a 0, 97 y 99.<br>De ingresarse valor deberá ser mayor a cero.|
|Pro_qty|1813|Valor máximo permitido 12 enteros y 6 decimales.|
|Pro_umed|1790|Valores posible Ver Método FEXGetPARAM_UMed|
|Pro_precio_uni|1800|Es obligatorio si se informa la cantidad (Pro_qty) o si Pro_umed es<br>distinto a 0, 97 y 99.<br>De ingresarse valor deberá ser mayor o igual a cero.|
|Pro_precio_uni|1814|Valor máximo permitido 12 enteros y 6 decimales.|
|Pro_total_item|1810|Obligatorio.<br>Si Pro_umed es distinto a 97 y 99, el valor deber ser mayor o igual a 0.<br>Si Pro_umed = 97, sin restricción, el valor puede ser menor, igual o<br>mayor a cero.<br>Si Pro_umed = 99, el valor debe ser menor a 0.|
|Pro_total_item|1815|Si Pro_umed es distinto a 0, 97 ó  99 deberá ser igual a<br><Pro_precio_uni> * <Pro_qty> - Pro_bonificacion<br>Error relativo porcentual deberá ser <= 0.01% o el error absoluto <=0.01|
|Pro_total_item|1816|Valor máximo permitido 13 enteros y 2 decimales.|
|Pro_bonificacion|1811|Si Pro_umed es distinto de  97, 99 y 0, entonces el valor informado para<br>Pro_bonificacion debe ser mayor o igual a 0|
|Pro_bonificacion|1812|Si es mayor a 0 debe ser menor o igual a Pro_precio_uni * Pro_qty.|
|Pro_bonificacion|1817|Valor máximo permitido 12 enteros y 6 decimales.|
|Items|1666|La estructura <Items> es inválida, ya sea porque no se ingresó, o bien<br>porque posee 0 ítems, o bien porque supera los 9999 ítems.|



Página 22 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0023-01.png)


##### <u>Validaciones sobre los Opcionales del comprobante <Opcionales>… </Opcionales></u> 

|**Campo/s**|**Código**<br>**de**<br>**Error**|**Descripción de la validación**|
|---|---|---|
|<Opcionales>/<Opcional>|2001|Si envía opcionales, opcional es obligatorio informarlo.|
|<Opcionales>/<Opcional>|2002|Si envía opcionales, opcional es obligatorio y no debe estar vacío.|
|<Opcionales>/<br><Opcional><Id>|2003|El campo Id en Opcionales es obligatorio  y debe ser alguno de los<br>devueltos por el método FEXGetPARAM_Opcionales.|
|<Opcionales>/<br><Opcional><Id>|2004|El campo Id en Opcionales es obligatorio y no debe repetirse.|
|<Opcionales>/<br><Opcional><Id><br><Opcional><Valor>|2005|Si envía opcionales con el identificador 2401, el campo valor es<br>obligatorio informarlo.|
|<Opcionales>/<br><Opcional><Id><br><Opcional><Valor>|2006|Si envía opcionales con el identificador 2401, el campo valor debe<br>contener el documento de exportación. Alfanumérico de 11<br>caracteres|
|<Opcionales>/<br><Opcional><Id><br><Opcional><Valor>|2007|Si envía opcionales con el identificador 2402, el campo valor es<br>obligatorio informarlo.|
|<Opcionales>/<br><Opcional><Id><br><Opcional><Valor>|2008|Si envía opcionales con el identificador 2402, el campo valor debe<br>representar al monto FOB. Se espera un numérico de 13 valores<br>enteros y 2 decimales. Separador de decimales usar el punto.|
|<Cbte_Tipo>/<br><Opcionales>/<br><Opcional>|2010|Si informa opcionales para el régimen de exportación simplificada es<br>obligatorio informar:<br>-<br>para “19 – Facturas” el documento de exportación simplificada y<br>el monto FOB con valor mayor o igual a 0.<br>-<br>para “20 - Nota de Débito” y “21 – Nota de Crédito” solo informar<br>el monto FOB.|
|<Tipo_expo>/<br><Opcionales>|2011|Si informa opcionales para el régimen de exportación simplificada,<br>solo se encuentra habilitada para el tipo de exportación 1 –<br>PRODUCTO.|
|<Opcionales>/<br><Moneda_Id>|2016|Si envía opcionales para el régimen de exportación simplificada, solo<br>se permite moneda en DOLARES, Moneda_Id = DOL.|
|<Opcionales><br><Opcional><Id><br><Opcional><Valor>|2020|Si envía opcionales para el régimen de exportación simplificada e<br>informa el monto FOB, el mismo no puede superar el monto máximo<br>habilitado a informar por comprobante.|
|<Opcionales><br><Opcional><Id><br><Opcional><Valor>/<br><Cmp><Imptotal>|2021|Si envía opcionales para el régimen de exportación simplificada e<br>informa el monto FOB, el mismo no puede superar el monto total del<br>comprobante.|
|_<br><Opcionales><br><Opcional><Id><br><Opcional><Valor>/<br><Cmp><Cbte_Tipo>|2022|Si envía opcionales para el régimen de exportación simplificada e<br>informa el monto FOB y el tipo de comprobante es Factura, el valor<br>informado debe ser igual al monto FOB del Permiso de Embarque.|
|<Opcionales><br><Opcional><Id><br><Opcional><Valor>/<br><Cmp><Cbte_Tipo>|2023|Si envía opcionales para el régimen de exportación simplificada,<br>informa el monto FOB y el tipo de comprobante es Nota de Crédito o<br>Débito, el valor informado debe ser menor o igual al monto FOB<br>original informado junto al Permiso de Embarque.|
|<Opcionales><br><Opcional><Id><br><Opcional><Valor>/<br><Cmp><Fecha_cbte>|2026|Si envía opcionales para el régimen de exportación simplificada,<br>evaluar que el**exportador**tenga saldo disponible acorde con el tipo<br>de operación para el periodo identificado en la fecha del<br>comprobante.|
|<Auth><Cuit>|2027|Si el comprobante es del tipo exportación simplificada, el emisor del<br>comprobante debe encontrarse habilitado.|



Página 23 de 59 

###### **<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0024-01.png)


|**Campo/s**|**Código**<br>**de**<br>**Error**|**Descripción de la validación**|
|---|---|---|
|<Auth><Cuit>/<br><Cmp><Cbte_Tipo>/|2028|Si el comprobante es Nota de Crédito o Débito, de exportación<br>simple, es obligatorio informar comprobantes asociados.|
|<Opcionales><br><Opcional><Id><br><Opcional><Valor>/|||
|<Cmpsasoc>|||
|_<br><Auth><Cuit>/<br><Cmp><Cbte_Tipo>/|2029|Si el comprobante es Nota de Crédito o Débito, de exportación<br>simple, el comprobante asociado debe ser un comprobante de<br>exportación simplificada Autorizado perteneciente al emisor.|
|<Opcionales><br><Opcional><Id><br><Opcional><Valor>/|||
|<Cmps_asoc>|||
|<Auth><Cuit><br><Cmp_asoc><Cbte_tipo><br><Cmp_asoc><Cbte_cuit>|2031|Si el tipo de comprobante asociado Cbte_tipo es distinto a 88 u 89 e<br>informa el cuit del emisor del comprobante asociado (Cbte_cuit), no<br>puede ser distinto al emisor del comprobante que se solicita<br>autorización (<Cuit>).|
|<Cmp><Cbte_Tipo>/<br><Cmp_asoc><br><Opcionales>|2032|Si el comprobante es 20 - Nota de Débito o 21 - Nota de Crédito e<br>intenta autorizar un comprobante del tipo exportación simplificada es<br>obligatorio informar comprobante asociado del tipo exportación<br>simplificada y datos opcionales del tipo exportación simplificada.|
|<Opcionales><br><Opcional><Id><br><Opcional><Valor>/<br><Permisos><Permiso>|2056|Si envía opcionales para el régimen de exportación simplificada no<br>informar <Permios><Permiso>|
|<Cmp><Cbte_Tipo>/<br><Opcionales><br><Opcional><Id><br><Opcional><Valor>|2057|Si el comprobante es 20 - Nota de Débito o 21 - Nota de Crédito e<br>intenta autorizar un comprobante del tipo exportación simplificada no<br>informar el documento de exportación simplificada|
|<Cmp><Cbte_Tipo>/<br><Opcionales><br><Opcional><Id><br><Opcional><Valor>|2058|Si el comprobante es 20 - Nota de Débito o 21 - Nota de Crédito e<br>intenta autorizar un comprobante del tipo exportación simplificada es<br>obligatorio informar el monto FOB.|
|<Opcionales><br><Opcional><Id><br><Opcional><Valor>|2059|El documento de exportación simplificado informado no se encuentra<br>registrado o tiene diferencias con el registrado.|
|<Opcionales><br><Opcional><Id><br><Opcional><Valor>|2060|El documento de exportación simplificado informado no se encuentra<br>registrado o tiene diferencias en el monto FOB.|
|<Auth><Cuit>/<br><Cmp_asoc>/<br><Opcionales>/<br><Opcional><Id><br><Opcional><Valor>|2061|Según los datos del comprobante asociado, no se puede autorizar el<br>comprobante actual, el saldo FOB es inferior a 0 o superior al<br>disponible por comprobante.|



<u>Validaciones sobre las actividades asociadas al comprobante <Actividades>… </Actividades></u> 

|**Campo/s**|**Códig**<br>**o de**<br>**Error**|**Descripción de la validación**|
|---|---|---|
|<Actividades><Actividad>|2100|Si envía estructura de Actividades, Actividad es obligatorio|



Página 24 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0025-01.png)


|**Campo/s**|**Códig**<br>**o de**<br>**Error**|**Descripción de la validación**|
|---|---|---|
|||enviarlo.|
|<Actividades><Actividad><br><Id>|2101|Si envía estructura de Actividades, Actividad es obligatorio<br>enviarlo y no debe estar vacío.|
|<Actividades><Actividad><br><Id>|2102|El identificador de actividad informado tiene que ser una de<br>las<br>actividades<br>habilitadas.<br>Consultar<br>método<br>FEXGetPARAM_Actividades.|
|<Actividades><Actividad><br><Id>|2103|De enviarse el tag Actividades, las actividades no deben<br>repetirse.|
|<Actividades><Actividad><br><Id>|2104|De enviarse actividades, las mismas no deben corresponder<br>a distintos grupos según RG. Es decir, si informa<br>actividades de Harina, no pueden estar combinadas con<br>actividades de Tabaco, etc.|
|<Actividades><Actividad><br><Id>|2105|De enviarse actividades, las mismas deben encontrarse<br>activas para el emisor del comprobante. Ver método<br>FEXGetPARAM_Actividades.|
|<Actividades><Actividad><br><Id> / <Concepto>|2106|De enviarse actividades pertenecientes al grupo de<br>actividades Harineras/Tabaco, las mismas deben enviarse<br>con comprobantes con Concepto del tipo Producto o<br>Productos y Servicios.|
|<Actividades><Actividad><br><Id><br>/|2108|Si las actividades informadas corresponden a actividades<br>Harinas, informar remito asociado 993 - Remito Electronico<br>Harinero - Automotor o|
|<CbtesAsoc><CbteAsoc><br><Tipo>||994 - Remito Electronico Harinero - Ferroviario.|
|<Actividades><Actividad><br><Id><br>|2109|Si las actividades informadas corresponden a actividades<br>Tabaco Acondicionado, informar remito asociado 88 -<br>Remito Electrónico de Tabaco Acondicionado o 89 -|
|/<br><CbtesAsoc><CbteAsoc><br><Tipo>||Resumen de Datos de Exportación de Tabaco<br>Acondicionado|
|<Actividades><Actividad><br><Id>|2111|Si informa remito 993 - Remito Electronico Harinero -<br>Automotor o|
|/<br><CbtesAsoc><CbteAsoc><br><Tipo>||994 - Remito Electronico Harinero – Ferroviario, es<br>obligatgorio informar una actividad Harinera.|
|<Actividades><Actividad><br><Id><br>/<br><CbtesAsoc><CbteAsoc><br><Tipo>|2112|Si informa remito 88 - Remito Electrónico de Tabaco<br>Acondicionado o 89 - Resumen de Datos de Exportación de<br>Tabaco Acondicionado, es obligatorio informar una actividad<br>correspondiente a Tabaco Acondicionado.|
|<Actividades><Actividad><br><Id><br>/<CbtesAsoc><CbteAsoc|2113|Si informa actividades indicadas en la RG, es obligatorio<br>informar comprobantes asociados.|



Página 25 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0026-01.png)


##### 2.1.7 Otros errores 

Los mensajes de error no contemplados en este documento salen por código 1014 incluyendo un texto que explica la causa exacta del error. 

#### 2.1.8 Otras Observaciones/Rechazos 

Estos errores de observación/rechazo salen en la estructura Motivos_Obs. 

|**Campo/s**|**Código**<br>**de**<br>**Observa**<br>**ción**|**Descripción de la validación**|
|---|---|---|
|<Cuit> / <Cbte_Tipo> /<br><Imp_total> /<br><Moneda_ctz>|14|Si el emisor es monotributista, e informa una factura o nota<br>de débito, se valida que el importe total en pesos no exceda<br>el importe límite establecido para la categoría máxima de<br>Monotributo.<br>Por tal motivo, quedarías excluido automáticamente<br>teniendo que solicitar el alta de los tributos (impositivos y de<br>los recursos de la seguridad social) en el régimen general<br>de acuerdo con la actividad.|
|<Cuit> / <Cbte_Tipo> /<br><Imp_total> /<br><Moneda_ctz>|15|Si el emisor es monotributista, e informa una factura o nota<br>de crédito, se valida que el importe total en pesos no<br>exceda el importe límite establecido para la categoría de<br>Monotributo.<br>Tenerlo en cuenta para la próxima recategorización.|
|<Cuit> /  Punto_vta /<br>Dst_cmp|16|Si el comprobante fue emitido a un destino del tipo  Zona<br>Franca, es necesario que exista el receptor en los padrones<br>de ARCA|
|<Cuit> / <Cbte_Tipo> /<br><Imp_total> /<br><Moneda_ctz>|17|El importe de la nota de crédito supera el monto del<br>comprobante asociado que estás ajustando. Verificá los<br>montos ingresados y de tratarse de un error, tenés que<br>efectuar el ajuste o anulación de la operación según<br>corresponda.|



|**Campo/s**|**Código**<br>**de**<br>**Rechazo**|**Descripción de la validación**|
|---|---|---|
|<Cuit>|21|La CUIT receptora se encuentra inactiva por haber sido<br>incluida en la consulta de facturas apócrifas.|



Los mensajes de error no contemplados en este documento salen por código 1014 incluyendo un texto que explica la causa exacta del error. 

##### 2.1.9 Ejemplo Request 1 

> `<?xml version="1.0" encoding="utf-8"?>` 

> `<ClsFEXRequest xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema">` 

> `<Id >1</Id>` 

Página 26 de 59 

###### **<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0027-01.png)


```
  <Fecha_cbte >20100118</Fecha_cbte>
  <Cbte_Tipo >19</Cbte_Tipo>
  <Punto_vta >2</Punto_vta>
  <Cbte_nro >1</Cbte_nro>
  <Tipo_expo >1</Tipo_expo>
  <Permiso_existente >S</Permiso_existente>
  <Permisos >
    <Permiso>
      <Id_permiso>09052EC01006154G</Id_permiso>
      <Dst_merc>203</Dst_merc>
    </Permiso>
    <Permiso>
      <Id_permiso>09052EC01006154G</Id_permiso>
      <Dst_merc>202</Dst_merc>
    </Permiso>
  </Permisos>
  <Dst_cmp >203</Dst_cmp>
  <Cliente >Joao Da Silva</Cliente>
  <Cuit_pais_cliente >50000000016</Cuit_pais_cliente>
  <Domicilio_cliente >Rua 76 km 34.5 Alagoas</Domicilio_cliente>
  <Id_impositivo >PJ54482221-l</Id_impositivo>
  <Moneda_Id >012</Moneda_Id>
  <Moneda_ctz >0.51</Moneda_ctz>
  <Obs_comerciales>Sin observaciones</Obs_comerciales>
  <Imp_total >500</Imp_total>
  <Obs></Obs>
  <Forma_pago >Contado</Forma_pago>
  <Incoterms>CIF</Incoterms>
  <Incoterms_Ds>Texto dic.</Incoterms_Ds>
  <Idioma_cbte>1</Idioma_cbte>
  <Items >
    <Item>
      <Pro_codigo>PRO1</Pro_codigo>
      <Pro_ds>Producto Tipo 1 Exportacion MERCOSUR ISO 9001</Pro_ds>
      <Pro_qty>2</Pro_qty>
      <Pro_umed>7</Pro_umed>
      <Pro_precio_uni>250</Pro_precio_uni>
      <Pro_total_item>500</Pro_total_item>
    </Item>
  </Items>
</ClsFEXRequest>
```

##### `2.1.10` Ejemplo Request 2  (con comprobante asociado) 

```
<?xml version="1.0" encoding="utf-8"?>
<ClsFEXRequest xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema">
  <Id >1</Id>
  <Fecha_cbte >20100118</Fecha_cbte>
  <Cbte_Tipo >21</Cbte_Tipo>
  <Punto_vta >2</Punto_vta>
```

Página 27 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0028-01.png)


```
  <Cbte_nro >1</Cbte_nro>
  <Tipo_expo >1</Tipo_expo>
  <Permiso_existente >S</Permiso_existente>
  <Permisos >
    <Permiso>
      <Id_permiso></Id_permiso>
      <Dst_merc></Dst_merc>
    </Permiso>
  </Permisos>
  <Dst_cmp >203</Dst_cmp>
  <Cliente >Joao Da Silva</Cliente>
  <Cuit_pais_cliente >50000000016</Cuit_pais_cliente>
  <Domicilio_cliente >Rua 76 km 34.5 Alagoas</Domicilio_cliente>
  <Id_impositivo >PJ54482221-l</Id_impositivo>
  <Moneda_Id >012</Moneda_Id>
  <Moneda_ctz >0.51</Moneda_ctz>
  <Obs_comerciales>Sin observaciones</Obs_comerciales>
  <Imp_total >250</Imp_total>
  <Obs></Obs>
      <Cmps_asoc>
          <Cmp_asoc>
            <Cbte_tipo>19</Cbte_tipo>
            <Cbte_punto_vta>2</Cbte_punto_vta>
            <Cbte_nro>1</Cbte_nro>
            <Cbte_cuit>33500606989</Cbte_cuit>
          </Cmp_asoc>
       </Cmps_asoc>
  <Forma_pago >30 dias</Forma_pago>
  <Incoterms>/Incoterms>
  <Incoterms_Ds></Incoterms_Ds>
  <Idioma_cbte>1</Idioma_cbte>
  <Items >
    <Item>
      <Pro_codigo>PRO1</Pro_codigo>
      <Pro_ds>Producto Tipo 1 Exportacion MERCOSUR ISO 9001</Pro_ds>
      <Pro_qty>1</Pro_qty>
      <Pro_umed>7</Pro_umed>
      <Pro_precio_uni>250</Pro_precio_uni>
      <Pro_total_item>250</Pro_total_item>
    </Item>
  </Items>
</ClsFEXRequest>
```

`2.1.11` Ejemplo Request 3 (con bonificación a nivel de ítem, campo Pro_bonificacion) 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.fexv1/">
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FEXAuthorize>
         <ar:Auth>
```

Página 28 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0029-01.png)


```
            <ar:Token>Un String</ar:Token>
            <ar:Sign>Un String</ar:Sign>
            <ar:Cuit>66666666666</ar:Cuit>
         </ar:Auth>
         <ar:Cmp>
            <ar:Id>4502</ar:Id>
            <ar:Fecha_cbte>20110102</ar:Fecha_cbte>
            <ar:Cbte_Tipo>19</ar:Cbte_Tipo>
            <ar:Punto_vta>99998</ar:Punto_vta>
            <ar:Cbte_nro>2</ar:Cbte_nro>
            <ar:Tipo_expo>1</ar:Tipo_expo>
            <ar:Permiso_existente>N</ar:Permiso_existente>
            <ar:Dst_cmp>220</ar:Dst_cmp>
            <ar:Cliente>Denominacion del Cliente</ar:Cliente>
            <ar:Cuit_pais_cliente>55000000050</ar:Cuit_pais_cliente>
            <ar:Domicilio_cliente>Domicilio del Cliente</ar:Domicilio_cliente>
            <ar:Id_impositivo>Id9999/99</ar:Id_impositivo>
            <ar:Moneda_Id>PES</ar:Moneda_Id>
            <ar:Moneda_ctz>1</ar:Moneda_ctz>
            <ar:Obs_comerciales>Texto libre 1</ar:Obs_comerciales>
            <ar:Imp_total>1209.08</ar:Imp_total>
            <ar:Obs>Texto libre 2</ar:Obs>
            <ar:Forma_pago>Efectivo</ar:Forma_pago>
            <ar:Incoterms>FOB</ar:Incoterms>
            <ar:Incoterms_Ds>Descripción Incoter</ar:Incoterms_Ds>
            <ar:Idioma_cbte>1</ar:Idioma_cbte>
             <ar:Items>
               <ar:Item>
                  <ar:Pro_codigo>Cod0001</ar:Pro_codigo>
                  <ar:Pro_ds>Descripcion del Producto</ar:Pro_ds>
                  <ar:Pro_qty>100.555444</ar:Pro_qty>
                  <ar:Pro_umed>7</ar:Pro_umed>
                  <ar:Pro_precio_uni>12.123456</ar:Pro_precio_uni>
                  <ar:Pro_bonificacion>10</ar:Pro_bonificacion>
                  <ar:Pro_total_item>1209.08</ar:Pro_total_item>
               </ar:Item>
            </ar:Items>
         </ar:Cmp>
      </ar:FEXAuthorize>
   </soapenv:Body>
</soapenv:Envelope>
```

##### 2.1.12 Ejemplo Request  4 (con bonificación / descuento Global) 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:ar="http://ar.gov.afip.dif.fexv1/">
```

```
   <soapenv:Header/>
   <soapenv:Body>
      <ar:FEXAuthorize>
         <ar:Auth>
```

```
            <ar:Token>Un String</ar:Token>
```

Página 29 de 59 

###### **<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0030-01.png)


```
            <ar:Sign>Un String</ar:Sign>
            <ar:Cuit>66666666666</ar:Cuit>
         </ar:Auth>
         <ar:Cmp>
            <ar:Id>4503</ar:Id>
            <ar:Fecha_cbte>20110102</ar:Fecha_cbte>
            <ar:Cbte_Tipo>19</ar:Cbte_Tipo>
            <ar:Punto_vta>99998</ar:Punto_vta>
            <ar:Cbte_nro>3</ar:Cbte_nro>
            <ar:Tipo_expo>1</ar:Tipo_expo>
            <ar:Permiso_existente>N</ar:Permiso_existente>
            <ar:Dst_cmp>220</ar:Dst_cmp>
            <ar:Cliente>Denominacion del Cliente</ar:Cliente>
            <ar:Cuit_pais_cliente>55000000050</ar:Cuit_pais_cliente>
            <ar:Domicilio_cliente>Domicilio del Cliente</ar:Domicilio_cliente>
            <ar:Id_impositivo>Id9999/99</ar:Id_impositivo>
            <ar:Moneda_Id>PES</ar:Moneda_Id>
            <ar:Moneda_ctz>1</ar:Moneda_ctz>
            <ar:Obs_comerciales>Texto libre 1</ar:Obs_comerciales>
            <ar:Imp_total>1196.99</ar:Imp_total>
            <ar:Obs>Texto libre 2</ar:Obs>
            <ar:Forma_pago>Efectivo</ar:Forma_pago>
            <ar:Incoterms>FOB</ar:Incoterms>
            <ar:Incoterms_Ds>Descripción Incoter</ar:Incoterms_Ds>
            <ar:Idioma_cbte>1</ar:Idioma_cbte>
            <ar:Items>
               <ar:Item>
                  <ar:Pro_codigo>Cod0001</ar:Pro_codigo>
                  <ar:Pro_ds>Descripcion del Producto</ar:Pro_ds>
                  <ar:Pro_qty>100.555444</ar:Pro_qty>
                  <ar:Pro_umed>7</ar:Pro_umed>
                  <ar:Pro_precio_uni>12.123456</ar:Pro_precio_uni>
                  <ar:Pro_bonificacion>10</ar:Pro_bonificacion>
                  <ar:Pro_total_item>1209.08</ar:Pro_total_item>
               </ar:Item>
               <ar:Item>
                  <ar:Pro_codigo>Cod0001</ar:Pro_codigo>
                  <ar:Pro_ds>Descuento</ar:Pro_ds>
                  <ar:Pro_umed>99</ar:Pro_umed>
                  <ar:Pro_total_item>-12.09</ar:Pro_total_item>
               </ar:Item>
            </ar:Items>
         </ar:Cmp>
      </ar:FEXAuthorize>
   </soapenv:Body>
</soapenv:Envelope>
```

Página 30 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0031-01.png)


#### **2.2 Recuperador de comprobante (FEXGetCMP)** 

##### 2.2.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsfexv1/service.asmx?op=FEXGetCMP
```

#### `2.2.2` Mensaje de solicitud 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetCMP xmlns="http://ar.gov.afip.dif.fexv1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
      <Cmp>
        <Cbte_Tipo>short</Cbte_Tipo>
        <Punto_vta>int</Punto_vta>
        <Cbte_nro>long</Cbte_nro>
      </Cmp>
    </FEXGetCMP>
  </soap:Body>
</soap:Envelope>
```

##### dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Cbte_Tipo|Short(N3)|Código de tipo de comprobante.|S|
|Punto_vta|Int(N5)|Número de punto de venta del compro-<br>bante|S|
|Cbte_nro|Long(N8)|Número de comprobante|S|



##### 2.2.3 Mensaje de respuesta 

Retorna los detalles de un comprobante ya enviado y autorizado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetCMPResponse xmlns="http://ar.gov.afip.dif.fexv1/">
      <FEXGetCMPResult>
        <FEXResultGet>
          <Id>long</Id>
          <Fecha_cbte>string</Fecha_cbte>
          <Cbte_Tipo>short</Cbte_Tipo>
          <Punto_vta>int</Punto_vta>
          <Cbte_nro>long</Cbte_nro>
```

Página 31 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0032-01.png)


```
          <Tipo_expo>int</Tipo_expo>
          <Permiso_existente>string</Permiso_existente>
          <Permisos>
            <Permiso xsi:nil="true" />
            <Permiso xsi:nil="true" />
          </Permisos>
          <Dst_cmp>double</Dst_cmp>
          <Cliente>string</Cliente>
          <Cuit_pais_cliente>long</Cuit_pais_cliente>
          <Domicilio_cliente>string</Domicilio_cliente>
          <Id_impositivo>string</Id_impositivo>
          <Moneda_Id>string</Moneda_Id>
          <Moneda_ctz>decimal</Moneda_ctz>
          <CanMisMonExt>string</CanMisMonExt>
          <Obs_comerciales>string</Obs_comerciales>
          <Imp_total>decimal</Imp_total>
          <Obs>string</Obs>
          <Cmps_asoc>
            <Cmp_asoc xsi:nil="true" />
            <Cmp_asoc xsi:nil="true" />
          </Cmps_asoc>
          <Forma_pago>string</Forma_pago>
          <Incoterms>string</Incoterms>
          <Incoterms_Ds>string</Incoterms_Ds>
          <Idioma_cbte>string</Idioma_cbte>
          <Items>
           <Item>
              <Pro_codigo>string</Pro_codigo>
              <Pro_ds>string</Pro_ds>
              <Pro_qty>decimal</Pro_qty>
              <Pro_umed>int</Pro_umed>
              <Pro_precio_uni>decimal</Pro_precio_uni>
              <Pro_bonificacion>decimal</Pro_bonificacion>
               <Pro_total_item>decimal</Pro_total_item>
            </Item>
          </Items>
<Opcionales>
            <Opcional>
             <Id>string</Id>
             <Valor>string</Valor>
            </Opcional>
          </Opcionales>
          <Fecha_cbte_cae>string</Fecha_cbte_cae>
          <Fch_venc_Cae>string</Fch_venc_Cae>
          <Cae>string</Cae>
          <Resultado>string</Resultado>
          <Motivos_Obs>string</Motivos_Obs>
          <Fecha_pago>string</Fecha_pago>
<Actividades>
            <Actividad>
             <Id>Long</Id>
            </Actividad>
          </Actividades>
        </FEXResultGet>
        <FEXErr>
          <ErrCode>int</ErrCode>
          <ErrMsg>string</ErrMsg>
        </FEXErr>
        <FEXEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </FEXEvents>
      </FEXGetCMPResult>
    </FEXGetCMPResponse>
  </soap:Body></soap:Envelope>
```

Página 32 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0033-01.png)


##### Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|FEXResultGet|Información completa del  comprobante autorizado|S|
|Ítems|Información de los ítems que componen el  documento|S|



##### **FEXResultGet** : La cabecera del comprobante está compuesta por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Long (N15)|Identificador del  requerimiento|S|
|Fecha_cbte|<br>String|<br>Fecha de comprobante (yyyymmdd)|N|
|Puntovta|Int (N5)|Punto de venta|S|
|_<br>Cbte_tipo|<br>Short (N2)|Tipo  de comprobante|S|
|Cbt_nro|Long (N8)|Nro. de comprobante|S|
|Tipo_expo|<br>Short(N1)|<br>Tipo  de exportación . Consultar método FEX-<br>GetPARAM_Tipo_Expo<br>Valores posibles|S|
|||1= Exportación definitiva de bienes<br>2= Servicios<br>4=Otros||
|Permiso_existente|String (C1)|Indica si  se posee documento  aduanero  de<br>exportación. Valores: S,N|S|
|Dst_cmp|Double|<br>País de destino  del  comprobante.  Consultar<br>método FEXGetPARAM_DST_pais para códi-<br>go de países.|S|
|Cliente|String<br>(C200)|<br>Apellido  y nombre del  comprador|S|
|Cuit_pais_cliente|Long (N11)|CUIT del  país destino/Contribuyente. Consul-<br>tar método FEXGetPARAM_DST_CUIT para<br>valores de cuit de países.|N|
|Domicilio_cliente|String<br>(C300)|Domicilio  comercial  cliente.|S|
|ID_impositivo|String<br>(C20)|Clave de identificación tributaria|N|
|Moneda_ID|String(C4)|Código  de moneda. Consultar método FEX-<br>GetPARAM_MON para valores permitidos.|S|
|Moneda_Ctz|Decimal(N4,<br>6)|Cotización  moneda. Consultar método FEX-<br>GetPARAMCtz.|S|
|CanMisMonExt|String(c1)|_<br>Marca que identifica si el comprobante se<br>cancela en misma moneda del comprobante<br>(moneda extranjera). Valores posibles S o N.|N|
|Obs_comerciales|String(c4000<br>)|<br>Observaciones comerciales|N|
|Imp_total|Decimal(n13<br>,2)|Importe total|S|
|Obs|String(c1000<br>)|Observaciones|N|
|Forma_pago|String(C50)|Forma de pago.|N|
|Incoterms|String(C3)|Incoterms|N|
|Incoterms_Ds|String(C20)|Información adicional  Incoterms|N|
|Idioma_cbte|String(C1)|Código  de idioma. Consultar método FEXGe-<br>tPARAM_Idiomas para valores permitidos.|S|
|Cae|String(C14)|CAE||
|Fch_venc_Cae|String(C8)|Fecha de vencimiento del  CAE||
|Resultado|String|Resultado||
|Motivos_Obs|String(C40)|Observaciones, motivo de rechazo según ta-<br>bla de motivos||
|Permisos|Permiso|Detalle de permisos de embarque y destinos|N|
|Cmpsasoc|Cmpasoc|Detalles de comprobantes asociados|N|
|_<br>Ítems|_<br>Item|<br>Detalle de ítem|S|
|Opcionales|Opcional|Detalle de datos Opcionales|N|
|Fecha_pago|String(C8)|Fecha de comprobante (yyyymmdd)|N|
|Actividades|Actividad|Array para informar las actividades asociadas<br>a un comprobante|N|



Página 33 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0034-01.png)


Permisos: detalle de los permisos de embarque y destinos de las mercaderías: 

|**Campo**|**Tipo**||**Detalle**|**Obligatorio**|
|---|---|---|---|---|
|Id_permisos|String (C16)|Código  de<br>Embarque|despacho – Permiso de|N|
|Dst_merc|Int(N3)|País de destino|de la mercadería.|N|



Cmps_asoc: detalle de los comprobantes relacionados con el comprobante que se solicita autorizar. 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Cbte_tipo|Short(N3)|Código  de tipo de comprobante.|N|
|Cbte_punto_vta|Int(N5)|Punto  de venta|N|
|Cbte_nro|Long(N8)|Número de comprobante|N|
|Cbte_cuit|Long(N11)|CUIT que generó el comprobante|N|



Items: el detalle de los ítems del comprobante está compuesto por los siguientes campos: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Pro_codigo|String (C50)|Código de producto|N|
|Pro_ds|String<br>(C4000)|Descripción de producto|S|
|Pro_qty|Decimal<br>(N12,6)|Cantidad|N|
|Pro_umed|Int(N2)|Unidad de medida.|S|
|Pro_precio_uni|Decimal<br>(N12,6)|Precio unitario|N|
|Pro_bonificacion|Decimal<br>(N12,6)|Bonificación sobre el ítem|N|
|Pro_total_item|Decimal<br>(N13,2)|Importe total ítem|S|



**Opcional:** datos opcionales del comprobante. Está compuesto por los siguientes campos: 

||**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|---|
|Id||String (4)|Identificador de dato opcional|S|
|Valor||String (250)|Valor que acompaña al identificador.|S|



**Actividad** : Detalle de la actividad relacionada con las actividades (array) que se indican en el <u>comprobante a autorizar.</u> 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Long (6)|Código<br>actividad según método<br>FEXGetPARAM_Actividades|S|



#### **2.2.4** Errores 

|**Código de error**<br>1020|**Mensaje de error**<br>Comprobante inexistente|
|---|---|



#### **2.3 Recuperador de último valor de Id de requerimiento (FEXGetLast_ID)** 

##### 2.3.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsfexv1/service.asmx?op=FEXGetLastID
```

Página 34 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0035-01.png)


##### 2.3.2 Mensaje de solicitud 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetLast_ID xmlns="http://ar.gov.afip.dif.fexv1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
    </FEXGetLast_ID>
  </soap:Body>
</soap:Envelope>
```

##### Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



##### 2.3.3 Mensaje de respuesta 

Retorna el último id de requerimiento para la cuit enviada. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
    <FEXGetLast_IDResponse xmlns="http://ar.gov.afip.dif.fexv1/">
      <FEXGetLast_IDResult>
        <FEXResultGet>
          <Id>long</Id>
        </FEXResultGet>
        <FEXErr>
          <ErrCode>int</ErrCode>
          <ErrMsg>string</ErrMsg>
        </FEXErr>
        <FEXEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </FEXEvents>
      </FEXGetLast_IDResult>
    </FEXGetLast_IDResponse>
  </soap:Body>
</soap:Envelope>
```

##### Dónde: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|Long|Id de requerimiento|S|



##### 2.3.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

Página 35 de 59 

###### **<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0036-01.png)


|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|



#### **2.4 Recuperador del último Cbte_nro autorizado (FEXGetLast_CMP)** 

##### 2.4.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsfexv1/service.asmx?op=FEXGetLast_CMP
```

##### 2.4.2 Mensaje de solicitud 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
    <FEXGetLast_CMP xmlns="http://ar.gov.afip.dif.fexv1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
        <Pto_venta>short</Pto_venta>
        <Cbte_Tipo>short</Cbte_Tipo>
      </Auth>
    </FEXGetLast_CMP>
  </soap:Body>
</soap:Envelope>
```

dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|
|Pto_venta|Punto  de venta|S|
|Cbte_Tipo|Tipo de comprobante|S|



##### 2.4.3 Mensaje de respuesta 

Retorna el  último número de comprobante autorizado para el punto de venta y tipo de comprobante enviado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
    <FEXGetLast_CMPResponse xmlns="http://ar.gov.afip.dif.fexv1/">
      <FEXGetLast_CMPResult>
        <FEXResult_LastCMP>
          <Cbte_nro>long</Cbte_nro>
          <Cbte_fecha>string</Cbte_fecha>
        </FEXResult_LastCMP>
        <FEXErr>
          <ErrCode>int</ErrCode>
```

Página 36 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0037-01.png)


```
          <ErrMsg>string</ErrMsg>
        </FEXErr>
        <FEXEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </FEXEvents>
      </FEXGetLast_CMPResult>
    </FEXGetLast_CMPResponse>
  </soap:Body>
</soap:Envelope>
```

Dónde: 

||**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|---|
|Cbte_nro||Long(N8)|Número de comprobante|S|
|Cbte_fecha||String(C8)|Fecha (yyyymmdd)|S|



##### 2.4.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|
|Verificación del campo Cbte_Tipo|1606|Campo Cbte_Tipo no se corresponde con<br>alguno de los comprobantes habilitados.<br>Recuerde que los valores son 19, 20 o 21|
|Verificación del campo Pto_venta|1607|Campo Pto_venta no es valido o no esta<br>dado de alta como punto de venta de<br>'Comprobantes de Exportación - Web<br>Services'|



#### **2.5 Recuperador de valores referenciales de códigos de Moneda (FEXGetPARAM_MON)** 

##### 2.5.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsfexv1/service.asmx?op=FEXGetPARAM_MON
```

##### 2.5.2 Mensaje de solicitud 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<?xml version="1.0" encoding="utf-8"?><soap:Envelope
xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetPARAM_MON xmlns="http://ar.gov.afip.dif.fexv1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
    </FEXGetPARAM_MON>
```

Página 37 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0038-01.png)


```
  </soap:Body></soap:Envelope>
```

##### Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



##### 2.5.3 Mensaje de respuesta 

Retorna el  total de monedas válidas. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetPARAM_MONResponse xmlns="http://ar.gov.afip.dif.fexv1/">
      <FEXGetPARAM_MONResult>
        <FEXResultGet>
          <ClsFEXResponse_Mon>
            <Mon_Id>string</Mon_Id>
            <Mon_Ds>string</Mon_Ds>
            <Mon_vig_desde>string</Mon_vig_desde>
            <Mon_vig_hasta>string</Mon_vig_hasta>
          </ClsFEXResponse_Mon>
          <ClsFEXResponse_Mon>
            <Mon_Id>string</Mon_Id>
            <Mon_Ds>string</Mon_Ds>
            <Mon_vig_desde>string</Mon_vig_desde>
            <Mon_vig_hasta>string</Mon_vig_hasta>
          </ClsFEXResponse_Mon>
        </FEXResultGet>
        <FEXErr>
          <ErrCode>int</ErrCode>
          <Errmsg>string</Errmsg>
        </FEXErr>
        <FEXEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </FEXEvents>
      </FEXGetPARAM_MONResult>
    </FEXGetPARAM_MONResponse>
  </soap:Body></soap:Envelope>
```

##### Dónde: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Mon_id|String(C3)|Código  de moneda|S|
|Mon_ds|String(C250)|Descripción de moneda|S|
|Mon_vig_desde|String(C8)|Fecha de vigencia desde|S|
|Mon_vig_hasta|String(C8)|Fecha de vigencia hasta|N|



##### 2.5.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

Página 38 de 59 

###### **<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0039-01.png)


|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|



#### **2.6 Recuperador de valores referenciales de códigos de Tipos de comprobante (FEXGetPARAM_Cbte_Tipo)** 

##### 2.6.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsfexv1/service.asmx?op=FEXGetPARAM_Cbte_Tipo
```

##### 2.6.2 Mensaje de solicitud 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetPARAM_Cbte_Tipo xmlns="http://ar.gov.afip.dif.fexv1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>string</Cuit>
      </Auth>
    </FEXGetPARAM_Cbte_Tipo>
</soap:Body>
</soap:Envelope>
```

##### Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



##### 2.6.3 Mensaje de respuesta 

Retorna el  universo  de tipos de comprobante válidos. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetPARAM_Cbte_TipoResponse
xmlns="http://ar.gov.afip.dif.fexv1/">
      <FEXGetPARAM_Cbte_TipoResult>
        <FEXResultGet>
          <ClsFEXResponse_Cbte_Tipo>
            <Cbte_Id>short</Cbte_Id>
            <Cbte_Ds>string</Cbte_Ds>
            <Cbte_vig_desde>string</Cbte_vig_desde>
            <Cbte_vig_hasta>string</Cbte_vig_hasta>
          </ClsFEXResponse_Cbte_Tipo>
          <ClsFEXResponse_Cbte_Tipo>
            <Cbte_Id>short</Cbte_Id>
```

Página 39 de 59 

###### **<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0040-01.png)


```
            <Cbte_Ds>string</Cbte_Ds>
            <Cbte_vig_desde>string</Cbte_vig_desde>
            <Cbte_vig_hasta>string</Cbte_vig_hasta>
          </ClsFEXResponse_Cbte_Tipo>
        </FEXResultGet>
        <FEXErr>
          <ErrCode>int</ErrCode>
          <Errmsg>string</Errmsg>
        </FEXErr>
        <FEXEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </FEXEvents>
      </FEXGetPARAM_Cbte_TipoResult>
    </FEXGetPARAM_Cbte_TipoResponse>
  </soap:Body></soap:Envelope>
```

Dónde: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Cbte_id|Short(N2)|Código  de comprobante|S|
|Cbte_ds|String(C250)|Descripción|S|
|Cbte_vig_desde|String(C8)|Fecha de vigencia desde|S|
|Cbte_vig_hasta|String(C8)|Fecha de vigencia hasta|N|



##### 2.6.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|



#### **2.7 Recuperador de valores referenciales de códigos de Tipo de exportación (FEXGetPARAM_Tipo_Expo)** 

##### 2.7.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsfexv1/service.asmx?op=FEXGetPARAM_Tipo_Expo
```

##### 2.7.2 Mensaje de solicitud 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetPARAM_Tipo_Expo xmlns="http://ar.gov.afip.dif.fexv1/">
      <Auth>
```

Página 40 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0041-01.png)


```
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>string</Cuit>
      </Auth>
    </FEXGetPARAM_Tipo_Expo>
</soap:Body> </soap:Envelope>
```

##### Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



##### 2.7.3 Mensaje de respuesta 

##### Retorna el universo de tipos de exportación válidos. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetPARAM_Tipo_ExpoResponse
xmlns="http://ar.gov.afip.dif.fexv1/">
      <FEXGetPARAM_Tipo_ExpoResult>
        <FEXResultGet>
          <ClsFEXResponse_Tex>
            <Tex_Id>short</Tex_Id>
            <Tex_Ds>string</Tex_Ds>
            <Tex_vig_desde>string</Tex_vig_desde>
            <Tex_vig_hasta>string</Tex_vig_hasta>
          </ClsFEXResponse_Tex>
          <ClsFEXResponse_Tex>
            <Tex_Id>short</Tex_Id>
            <Tex_Ds>string</Tex_Ds>
            <Tex_vig_desde>string</Tex_vig_desde>
            <Tex_vig_hasta>string</Tex_vig_hasta>
          </ClsFEXResponse_Tex>
        </FEXResultGet>
        <FEXErr>
          <ErrCode>int</ErrCode>
          <ErrMsg>string</ErrMsg>
        </FEXErr>
        <FEXEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </FEXEvents>
      </FEXGetPARAM_Tipo_ExpoResult>
    </FEXGetPARAM_Tipo_ExpoResponse>
  </soap:Body>
</soap:Envelope>
```

##### Dónde: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Tex_id|Short(N2)|Código de Tipo de exportación.|S|
|Tex_ds|String(C250)|Descripción|S|
|Tex_vig_desde|String(C8)|Fecha de vigencia desde|S|



Página 41 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 

String(C8) Fecha de vigencia hasta 

Tex_vig_hasta 

N 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0042-04.png)


##### 2.7.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|



#### **2.8 Recuperador de valores referenciales de códigos de Unidades de Medida (FEXGetPARAM_Umed)** 

##### 2.8.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsfexv1/service.asmx?op=FEXGetPARAM_Umed
```

##### 2.8.2 Mensaje de solicitud 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetPARAM_Umed xmlns="http://ar.gov.afip.dif.fexv1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>string</Cuit>
      </Auth>
    </FEXGetPARAM_Umed>
  </soap:Body>
</soap:Envelope>
```

Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|`Auth`|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|`Token`|Tokendevuelto porel  WSAA|S|
|`Sign `|Signdevuelto porel  WSAA|S|
|`Cuit`|Cuitcontribuyente (representado oEmisora)|S|



##### 2.8.3 Mensaje de respuesta 

Retorna el  universo  de unidades de medida válidos. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
```

Página 42 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0043-01.png)


```
<soap:Body>
    <FEXGetPARAM_UMedResponse
xmlns="http://ar.gov.afip.dif.fexv1/">
      <FEXGetPARAM_UMedResult>
        <FEXResultGet>
          <ClsFEXResponse_UMed>
            <Umed_Id>short</Umed_Id>
            <Umed_Ds>string</Umed_Ds>
            <Umed_vig_desde>string</Umed_vig_desde>
            <Umed_vig_hasta>string</Umed_vig_hasta>
          </ClsFEXResponse_UMed>
          <ClsFEXResponse_UMed>
            <Umed_Id>short</Umed_Id>
            <Umed_Ds>string</Umed_Ds>
            <Umed_vig_desde>string</Umed_vig_desde>
            <Umed_vig_hasta>string</Umed_vig_hasta>
          </ClsFEXResponse_UMed>
        </FEXResultGet>
        <FEXErr>
          <ErrCode>int</ErrCode>
          <ErrMsg>string</ErrMsg>
        </FEXErr>
        <FEXEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </FEXEvents>
      </FEXGetPARAM_UMedResult>
    </FEXGetPARAM_UMedResponse>
  </soap:Body>
</soap:Envelope>
```

Dónde: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Umed_id|Short(N2)|Código  de unidad de medida|S|
|Umed_ds|String(C250)|Descripción|S|
|Umed_vig_desde|String(C8)|Fecha de vigencia desde|S|
|Umed_vig_hasta|String(C8)|Fecha de vigencia hasta|N|



##### 2.8.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|



#### **2.9 Recuperador de valores referenciales de códigos de Idiomas (FEXGetPARAM_Idiomas)** 

##### 2.9.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsfexv1/service.asmx?op=FEXGetPARAM_Idiomas
```

Página 43 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0044-01.png)


##### 2.9.2 Mensaje de solicitud 

Recibe las credenciales de autenticación y la CUIT del usuario representado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetPARAM_Idiomas xmlns="http://ar.gov.afip.dif.fexv1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>string</Cuit>
      </Auth>
    </FEXGetPARAM_Idiomas >
  </soap:Body>
</soap:Envelope>
```

##### Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



##### 2.9.3 Mensaje de respuesta 

##### Retorna el universo de Idiomas válidos. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
    <FEXGetPARAM_IdiomasResponse
xmlns="http://ar.gov.afip.dif.fexv1/">
      <FEXGetPARAM_IdiomasResult>
        <FEXResultGet>
          <ClsFEXResponse_Idi>
            <Idi_Id>short</Idi_Id>
            <idi_Ds>string</idi_Ds>
            <idi_vig_desde>string</idi_vig_desde>
            <idi_vig_hasta>string</idi_vig_hasta>
          </ClsFEXResponse_Idi>
          <ClsFEXResponse_Idi>
            <Idi_Id>short</Idi_Id>
            <idi_Ds>string</idi_Ds>
            <idi_vig_desde>string</idi_vig_desde>
            <idi_vig_hasta>string</idi_vig_hasta>
          </ClsFEXResponse_Idi>
        </FEXResultGet>
        <FEXErr>
          <ErrCode>int</ErrCode>
          <ErrMsg>string</ErrMsg>
        </FEXErr>
        <FEXEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </FEXEvents>
      </FEXGetPARAM_IdiomasResult>
    </FEXGetPARAM_IdiomasResponse>
  </soap:Body>
```

Página 44 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 

```
</soap:Envelope>
```


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0045-02.png)


##### Dónde: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Idi_id|Short(N2)|Código  de idioma|S|
|Idi_ds|String(C250)|Descripción|S|
|Idi_vig_desde|String(C8)|Fecha de vigencia desde|S|
|Idi_vig_hasta|String(C8)|Fecha de vigencia hasta|N|



##### 2.9.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|



#### **2.10 Recuperador de valores referenciales de códigos de Países (FEXGetPARAM_DST_pais)** 

##### 2.10.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsfexv1/service.asmx?op=FEXGetPARAM_DST_Pais
```

##### 2.10.2 Mensaje de solicitud 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetPARAM_DST_Pais xmlns="http://ar.gov.afip.dif.fexv1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>string</Cuit>
      </Auth>
    </FEXGetPARAM_DST_Pais>
  </soap:Body>
</soap:Envelope>
```

##### Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos|S|
||de Token, Sign , Cuit||



Página 45 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0046-01.png)


|Token|Token devuelto  por  el  WSAA|S|
|---|---|---|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



##### 2.10.3 Mensaje de respuesta 

Retorna el universo de países válidos. 

```
<?xml versión=”1.0” encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
    <FEXGetPARAM_DST_paisResponse
xmlns="http://ar.gov.afip.dif.fexv1/">
      <FEXGetPARAM_DST_paisResult>
        <FEXResultGet>
          <ClsFEXResponse_DST_pais>
            <DST_Codigo>string</DST_Codigo>
            <DST_Ds>string</DST_Ds>
          </ClsFEXResponse_DST_pais>
          <ClsFEXResponse_DST_pais>
            <DST_Codigo>string</DST_Codigo>
            <DST_Ds>string</DST_Ds>
          </ClsFEXResponse_DST_pais>
        </FEXResultGet>
        <FEXErr>
          <ErrCode>int</ErrCode>
          <ErrMsg>string</ErrMsg>
        </FEXErr>
        <FEXEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </FEXEvents>
      </FEXGetPARAM_DST_paisResult>
    </FEXGetPARAM_DST_paisResponse>
  </soap:Body>
</soap:Envelope>
```

##### Dónde: 

||**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|---|
|DST_Codigo||String(C3)|Código  de País|S|
|DST_Ds||String(C250)|Descripción|S|



##### 2.10.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|



#### **2.11 Recuperador de valores referenciales de Incoterms (FEXGetPARAM_Incoterms)** 

##### 2.11.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsfexv1/service.asmx?op=FEXGetPARAM_Incoterms
```

Página 46 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0047-01.png)


##### 2.11.2 Mensaje de solicitud 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetPARAM_Incoterms xmlns="http://ar.gov.afip.dif.fexv1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
    </FEXGetPARAM_Incoterms>
</soap:Body>
</soap:Envelope>
```

##### Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



##### 2.11.3 Mensaje de respuesta 

Retorna el universo códigos válidos. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
  <FEXGetPARAM_IncotermsResponse
xmlns="http://ar.gov.afip.dif.fexv1/">
      <FEXGetPARAM_IncotermsResult>
        <FEXResultGet>
          <ClsFEXResponse_Inc>
            <Inc_Id>short</Inc_Id>
            <Inc_Ds>string</Inc_Ds>
            <Inc_vig_desde>string</Inc_vig_desde>
            <Inc_vig_hasta>string</Inc_vig_hasta>
          </ClsFEXResponse_Inc>
          <ClsFEXResponse_Inc>
            <Inc_Id>short</Inc_Id>
            <Inc_Ds>string</Inc_Ds>
            <Inc_vig_desde>string</Inc_vig_desde>
            <Inc_vig_hasta>string</Inc_vig_hasta>
          </ClsFEXResponse_Inc>
        </FEXResultGet>
        <FEXErr>
          <ErrCode>int</ErrCode>
          <ErrMsg>string</ErrMsg>
        </FEXErr>
        <FEXEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </FEXEvents>
      </FEXGetPARAM_IncotermsResult>
    </FEXGetPARAM_IncotermsResponse>
  </soap:Body>
```

Página 47 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 

```
</soap:Envelope>
```


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0048-02.png)


##### Dónde: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Inc_Id|String(C3)|Código de incoterm|S|
|Inc_Ds|String(C250)|Descripción|S|
|Inc_vig_desde|String(C8)|Fecha de vigencia desde|S|
|Inc_vig_hasta|String(C8)|Fecha de vigencia hasta|N|



##### 2.11.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|



#### **2.12 Recuperador de valores referenciales de CUITs  de Países (FEXGetPARAM_DST_CUIT)** 

##### 2.12.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsfexv1/service.asmx?op=FEXGetPARAM_DST_CUIT
```

##### 2.12.2 Mensaje de solicitud 

Recibe las credenciales de autenticación y la cuit del usuario representado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetPARAM_DST_CUIT xmlns="http://ar.gov.afip.dif.fexv1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>string</Cuit>
      </Auth>
    </FEXGetPARAM_DST_CUIT>
  </soap:Body>
 </soap:Envelope>
```

##### Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|



Página 48 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 

<u>Cuit</u> 

<u>Cuit contribuyente (representado o Emisora)</u> 

<u>S</u> 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0049-04.png)


##### 2.12.3 Mensaje de respuesta 

Retorna el  universo  CUITs de países válidos. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
    <FEXGetPARAM_DST_CUITResponse
xmlns="http://ar.gov.afip.dif.fexv1/">
      <FEXGetPARAM_DST_CUITResult>
        <FEXResultGet>
          <ClsFEXResponse_DST_cuit>
            <DST_CUIT>string</DST_CUIT>
            <DST_Ds>string</DST_Ds>
          </ClsFEXResponse_DST_cuit>
          <ClsFEXResponse_DST_cuit>
            <DST_CUIT>string</DST_CUIT>
            <DST_Ds>string</DST_Ds>
          </ClsFEXResponse_DST_cuit>
        </FEXResultGet>
        <FEXErr>
          <ErrCode>int</ErrCode>
          <ErrMsg>string</ErrMsg>
        </FEXErr>
        <FEXEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </FEXEvents>
      </FEXGetPARAM_DST_CUITResult>
    </FEXGetPARAM_DST_CUITResponse>
  </soap:Body>
</soap:Envelope>
```

Dónde: 

||**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|---|
|DST_CUIT||String(C11)|CUIT  de País|S|
|DST_Ds||String(C250)|Descripción|S|



##### 2.12.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|



#### **2.13 Recuperador de cotización de moneda (FEXGetPARAM_Ctz)** 

##### 2.13.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsfexv1/service.asmx?op=FEXGetPARAM_Ctz
```

Página 49 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0050-01.png)


##### 2.13.2 Mensaje de solicitud 

Recibe las credenciales de autenticación, cuit del usuario representado y  el código  de moneda. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetPARAM_Ctz xmlns="http://ar.gov.afip.dif.fexv1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
      <Mon_id>string</Mon_id>
      <FchCotiz>string</FchCotiz>
    </FEXGetPARAM_Ctz>
  </soap:Body>
</soap:Envelope>
```

##### Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Mon_id|Código de moneda de la que se solicita cotización.|S|
|FchCotiz|Fecha a la cual se consulta la cotización de la mone-<br>da ingresada|N|



##### 2.13.3 Mensaje de respuesta 

Retorna la última cotización de la base de datos aduanera de la moneda ingresada. Este valor es orientativo. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
<FEXGetPARAM_CtzResponse xmlns="http://ar.gov.afip.dif.fexv1/">
      <FEXGetPARAM_CtzResult>
        <FEXResultGet>
          <Mon_ctz>decimal</Mon_ctz>
          <Mon_fecha>string</Mon_fecha>
        </FEXResultGet>
        <FEXErr>
          <ErrCode>int</ErrCode>
          <ErrMsg>string</ErrMsg>
        </FEXErr>
        <FEXEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </FEXEvents>
      </FEXGetPARAM_CtzResult>
    </FEXGetPARAM_CtzResponse>
  </soap:Body>
</soap:Envelope>
```

Dónde: 

Página 50 de 59 

###### **<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0051-01.png)


||**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|---|
|Mon_ctz||Decimal<br>(N12,6)|Cotización de la moneda|S|
|Mon_fecha||String(C8)|Fecha de la cotización|S|



##### 2.13.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|
|FchCotiz|1003|De informar el campo, el mismo debe tener<br>el sig. formato YYYY-MM-DD|



#### **2.14 Recuperador de los puntos de venta asignados a Facturación electrónica de comprobantes de Exportación vía Web Services (FEXGetPARAM_PtoVenta)** 

##### 2.14.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsfexv1/service.asmx?op=FEXGetPARAM_PtoVenta
```

##### 2.14.2 Mensaje de solicitud 

Recibe las credenciales de autenticación, cuit del usuario representado. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetPARAM_PtoVenta xmlns="http://ar.gov.afip.dif.fexv1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
    </FEXGetPARAM_PtoVenta>
  </soap:Body>
</soap:Envelope>
```

Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



##### 2.14.3 Mensaje de respuesta 

Retorna el listado de los puntos de venta registrados para la operación de comprobantes electrónicos para exportación vía web services. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
```

Página 51 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0052-01.png)


```
   <FEXGetPARAM_PtoVentaResponse
xmlns="http://ar.gov.afip.dif.fexv1/">
      <FEXGetPARAM_PtoVentaResult>
        <FEXResultGet>
          <ClsFEXResponse_PtoVenta>
            <Pve_Nro>int</Pve_Nro>
            <Pve_Bloqueado>string</Pve_Bloqueado>
            <Pve_FchBaja>string</Pve_FchBaja>
          </ClsFEXResponse_PtoVenta>
          <ClsFEXResponse_PtoVenta>
            <Pve_Nro>int</Pve_Nro>
            <Pve_Bloqueado>string</Pve_Bloqueado>
            <Pve_FchBaja>string</Pve_FchBaja>
          </ClsFEXResponse_PtoVenta>
        </FEXResultGet>
        <FEXErr>
          <ErrCode>int</ErrCode>
          <ErrMsg>string</ErrMsg>
        </FEXErr>
        <FEXEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </FEXEvents>
      </FEXGetPARAM_PtoVentaResult>
    </FEXGetPARAM_PtoVentaResponse>
  </soap:Body>
</soap:Envelope>
```

##### Dónde: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Pve_Nro|Integer(N4)|Punto de venta|S|
|Pve_Bloqueado|String(C1)|Indica si el punto de venta está<br>bloqueado. De darse esta si-<br>tuación se deberá ingresar al<br>ABM de puntos de venta a re-<br>gularizar la situación. Valores<br>S o N|S|
|Pve_FchBaja|String(C8)|Indica la fecha de baja en caso<br>de estarlo|S|



##### 2.14.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|



#### **2.15 Recuperador de valores referenciales de códigos de Tipos de datos Opcionales (FEXGetPARAM_Opcionales)** 

##### 2.15.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsfexv1/service.asmx?op=FEXGetPARAM_Opcionales
```

##### 2.15.2 Mensaje de solicitud 

Recibe las credenciales de autenticación, cuit del usuario representado. 

Página 52 de 59 

###### **<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0053-01.png)


```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetPARAM_Opcionales xmlns="http://ar.gov.afip.dif.fexv1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
    </FEXGetPARAM_Opcionales>
  </soap:Body>
</soap:Envelope>
```

##### Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



##### 2.15.3 Mensaje de respuesta 

Retorna el listado de los datos opcionales que se pueden enviar en el presente web services. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
   <FEXGetPARAM_OpcionalesResponse
xmlns="http://ar.gov.afip.dif.fexv1/">
      <FEXGetPARAM_OpcionalesResult>
        <FEXResultGet>
          <ClsFEXResponse_Opc>
                  <Opc_Id>string</Opc_Id>
                  <Opc_Ds>string</Opc_Ds>
                  <Opc_vig_desde>string</Opc_vig_desde>
                  <Opc_vig_hasta>string</Opc_vig_hasta>
          </ClsFEXResponse_Opc>
        </FEXResultGet>
        <FEXErr>
          <ErrCode>int</ErrCode>
          <ErrMsg>string</ErrMsg>
        </FEXErr>
        <FEXEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </FEXEvents>
      </FEXGetPARAM_OpcionalesResult>
    </FEXGetPARAM_OpcionalesResponse>
  </soap:Body>
</soap:Envelope>
```

##### Dónde: 

|**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|
|Id|String (4)|Identificador de campo<br>opcional|S|
|Desc|String<br>(250)|Descripción|S|
|FchDesde|String (8)|Fecha de vigencia desde|S|



Página 53 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 

String (8) Fecha de vigencia hasta 

FchHasta 

N 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0054-04.png)


##### 2.15.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|



#### **2.16 Verificador de existencia de Permiso/País de destinación en bases de datos aduaneras (FEXCheck_Permiso)** 

##### 2.16.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsfexv1/service.asmx?op=FEXCheck_Permiso
```

##### 2.16.2 Mensaje de solicitud 

Recibe las credenciales de autenticación, cuit del usuario representado, código  de despacho  y país de destino y verifica la existencia en la base de datos aduanera. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
    <FEXCheck_Permiso xmlns="http://ar.gov.afip.dif.fexv1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
      <ID_Permiso>string</ID_Permiso>
      <Dst_merc>int</Dst_merc>
    </FEXCheck_Permiso>
</soap:Body>
</soap:Envelope>
```

Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Id_Permiso|Código de permiso de embarque.|S|
|Dst_merc|País de destino de la mercadería|S|



##### 2.16.3 Mensaje de respuesta 

Retorna como status OK si la información de la relación permiso de embarque/País de destinación está registrada en la base de datos aduanera. 

Página 54 de 59 

###### **<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0055-01.png)


```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
<FEXCheck_PermisoResponse xmlns="http://ar.gov.afip.dif.fexv1/">
      <FEXCheck_PermisoResult>
        <FEXResultGet>
          <Status>string</Status>
        </FEXResultGet>
        <FEXErr>
          <ErrCode>int</ErrCode>
          <ErrMsg>string</ErrMsg>
        </FEXErr>
        <FEXEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </FEXEvents>
      </FEXCheck_PermisoResult>
    </FEXCheck_PermisoResponse>
  </soap:Body>
</soap:Envelope>
```

Dónde: 

||**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|---|
|Status||String(C2)|De verificar existencia retorna-<br>ra“OK”caso contrario“NO”|S|



##### 2.16.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|
|Campo mandatario + Relación<br>Permiso/Pais|1810|En caso  de omisión de alguno de los<br>campos de ingreso.|
|||En caso de no existir el país registrado en<br>nuestras bases.|



#### **2.17 Método Dummy para verificación de funcionamiento de infraestructura (FEXDummy)** 

##### 2.17.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsfexv1/service.asmx?op=FEXDummy
```

##### 2.17.2 Mensaje de solicitud 

El método no posee parámetros de ingreso 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
```

Página 55 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0056-01.png)


```
    <FEXDummy xmlns="http://ar.gov.afip.dif.fexv1/" />
  </soap:Body>
</soap:Envelope>
```

##### 2.17.3 Mensaje de respuesta 

Retorna la comprobación vía “ping” de los elementos principales de infraestructura del servicio. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-
instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body>
    <FEXDummyResponse xmlns="http://ar.gov.afip.dif.fexv1/">
      <FEXDummyResult>
        <AppServer>string</AppServer>
        <DbServer>string</DbServer>
        <AuthServer>string</AuthServer>
      </FEXDummyResult>
    </FEXDummyResponse>
  </soap:Body>
</soap:Envelope>
```


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0056-06.png)


Dónde: 

||**Campo**|**Tipo**|**Detalle**|**Obligatorio**|
|---|---|---|---|---|
|AppServer||String(C2)|Servidor de aplicaciones|S|
|DbServer||String(C2)|Servidor de base de datos|S|
|AuthServer||String(C2)|Servidor de autenticación|S|



#### **2.18 Margen de error mediante (Error Absoluto y Error Relativo)** 

Error Absoluto _eabs_ : Es la diferencia entre el valor medido (calculado) y el valor real 

Error Relativo _erel_ : Es el cociente entre el valor error absoluto y el valor real. 

En ambos casos se tomará el valor absoluto, es decir el signo resultante de la operación no se considerará. 

El criterio de redondeo que utilizamos en este servicio es Round Half Even. 

Página 56 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0057-01.png)


#### **2.19 Recuperador de valores referenciales de códigos de Moneda (FEXGetPARAM_MON_CON_COTIZACION)** 

##### 2.19.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsfexv1/service.asmx?op=
```

```
FEXGetPARAM_MON_CON_COTIZACION
```

##### 2.19.2 Mensaje de solicitud 

Recibe las credenciales de autenticación y la cuit del usuario representado y la fecha a consultar las cotizaciones aduaneras. 

```
<?xml version="1.0" encoding="utf-8"?><soap:Envelope
xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetPARAM_MON_CON_COTIZACION xmlns="http://ar.gov.afip.dif.fexv1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
      <Fecha>string</Fecha>
    </FEXGetPARAM_MON_CON_COTIZACION>
  </soap:Body></soap:Envelope>
```

##### Dónde: 

|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|
|Fecha|Fecha día hábil a la cual se consulta las monedas<br>disponibles y sus cotizaciones (yyyymmdd)|S|



##### 2.19.3 Mensaje de respuesta 

Retorna la cotización a la fecha consultada de la base de datos aduanera de todas las monedas que posean cotización a la fecha indicada. 

```
<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetPARAM_MON_CON_COTIZACIONResponse
xmlns="http://ar.gov.afip.dif.fexv1/">
      <FEXGetPARAM_MON_CON_COTIZACIONResult>
        <FEXResultGet>
          <ClsFEXResponse_Mon_CON_Cotizacion>
            <Mon_Id>string</Mon_Id>
            <Mon_ctz>decimal</Mon_ctz>
            <Mon_fecha>string</Mon_fecha>
          </ClsFEXResponse_Mon_CON_Cotizacion>
        </FEXResultGet>
        <FEXErr>
          <ErrCode>int</ErrCode>
          <Errmsg>string</Errmsg>
```

Página 57 de 59 

**<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0058-01.png)


```
        </FEXErr>
        <FEXEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </FEXEvents>
      </FEXGetPARAM_MON_CON_COTIZACIONResult>
    </FEXGetPARAM_MON_CON_COTIZACIONResponse>
  </soap:Body></soap:Envelope>
```

##### Dónde: 

||**Campo**|**Tipo**|**Detalle**|
|---|---|---|---|
|Mon_id||String(C3)|Código  de moneda|
|Mon_ctz||Decimal<br>(N12,6)|Cotización de la moneda|
|Fecha_ctz||String(C8)|Fecha de la cotización|



##### 2.19.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|
|Verificacion del campo Fecha_CTZ|2054|El campo Fecha_CTZ es de integración<br>obligatoria y debe tener el siguiente formato:<br>YYYYMMDD|



#### **2.20 Recupera el listado de las diferentes actividades habilitadas para el emisor (FEXGetPARAM_Actividades)** 

##### 2.20.1 Dirección URL 

Este servicio se llama desde: 

```
http://wswhomo.afip.gov.ar/wsfexv1/service.asmx?op=FEXGetPARAM_Actividades
```

##### 2.20.2 Mensaje de solicitud 

Recibe las credenciales de autenticación y la cuit del usuario representado con el fin de obtener sus actividades. 

```
<?xml version="1.0" encoding="utf-8"?><soap:Envelope
xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetPARAM_Actividades xmlns="http://ar.gov.afip.dif.fexv1/">
      <Auth>
        <Token>string</Token>
        <Sign>string</Sign>
        <Cuit>long</Cuit>
      </Auth>
    </FEXGetPARAM_Actividades>
  </soap:Body></soap:Envelope>
```

Dónde: 

Página 58 de 59 

###### **<u>Especificaciones técnicas de Servicios Web -WSFEXV1</u>** 


![](images/documentacion__manuales__WSFEX-Manualparaeldesarrollador_V3.1.1_ARCA.pdf-0059-01.png)


|**Campo**|**Detalle**|**Obligatorio**|
|---|---|---|
|Auth|Información de la autenticación. Contiene los datos<br>de Token, Sign , Cuit|S|
|Token|Token devuelto  por  el  WSAA|S|
|Sign|Sign devuelto  por  el  WSAA|S|
|Cuit|Cuit contribuyente (representado o Emisora)|S|



##### 2.20.3 Mensaje de respuesta 

Retorna las actividades del emisor a la fecha consultada 

```
<?xml versión=”1.0” encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
xmlns:xsd="http://www.w3.org/2001/XMLSchema"
xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <FEXGetPARAM_ActividadesResponse xmlns="http://ar.gov.afip.dif.fexv1/">
      <FEXGetPARAM_ActividadesResult>
        <FEXResultGet>
          <ClsFEXResponse_ActividadTipo>
            <Id>string</Id>
            <Orden>decimal</Orden>
            <Desc>string</Desc>
          </ClsFEXResponse_ActividadTipo>
        </FEXResultGet>
        <FEXErr>
          <ErrCode>int</ErrCode>
          <Errmsg>string</Errmsg>
        </FEXErr>
        <FEXEvents>
          <EventCode>int</EventCode>
          <EventMsg>string</EventMsg>
        </FEXEvents>
      </FEXGetPARAM_ActividadesResult>
    </FEXGetPARAM_ActividadesResponse>
  </soap:Body></soap:Envelope>
```

##### Dónde: 

||**Campo**|**Tipo**|**Detalle**|
|---|---|---|---|
|Id||Long|Identificador de la actividad|
|Orden||Short|Orden de la actividad|
|Desc||String(180)|Descripción de la actividad|



##### 2.20.4 Validaciones, acciones y errores 

Este servicio devuelve el siguiente código de error: 

|**Descripción de la validación**|**Código de**<br>**error**|**Mensaje de error**|
|---|---|---|
|Verificación de Token y Firma|1000|Usuario no autorizado  a realizar esta<br>operación|
|Cuit solicitante se encuentra entre sus<br>representados|1001|Cuit solicitante no se encuentra entre sus<br>representados|



Página 59 de 59 

