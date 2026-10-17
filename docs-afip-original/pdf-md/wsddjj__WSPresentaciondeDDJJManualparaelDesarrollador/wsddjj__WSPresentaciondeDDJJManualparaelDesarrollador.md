---
source_pdf: wsddjj__WSPresentaciondeDDJJManualparaelDesarrollador.pdf
pages: 15
---

> **Fuente original:** [wsddjj__WSPresentaciondeDDJJManualparaelDesarrollador.pdf](../../assets/pdf/wsddjj__WSPresentaciondeDDJJManualparaelDesarrollador.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/wsddjj__WSPresentaciondeDDJJManualparaelDesarrollador.pdf-0001-00.png)



![](images/wsddjj__WSPresentaciondeDDJJManualparaelDesarrollador.pdf-0001-01.png)


# **WebService Presentación de** 

# **DDJJ** 

Perfil Organismo: presentacionprocessor Perfil Contribuyente: djprocessorcontribuyente 

Perfil Contribuyente Controlador Fiscal: 

djprocessorcontribuyente_cf Manual para el desarrollador 

Revisión correspondiente al 24/11/2016 


![](images/wsddjj__WSPresentaciondeDDJJManualparaelDesarrollador.pdf-0002-00.png)


## **Revisión Histórica** 

|Fecha|Descripción|
|---|---|
|11/08/10|Creación|
|19/08/10|Actualización de URLs de doc adicional|
|19/04/13|Se ajusta el doc a estándares de ws de ARCA|
|24/04/13|Descripción de casos de uso|
|29/04/13|Observaciones de Tecnología:<br>-<br>-<br>-<br>Actualización URL de producción<br>Actualización operación dummy<br>Actualización nombres de campos y descripciones del upload request|
|1<br>8/07/13|Mejor explicación del parámetro representadoCUIT|
|0<br>9/01/14|Nuevo perfil djproccesorcontribuyente permite que los contribuyentes presenten sus<br>propias DDJJ.|
|2<br>2/09/2014|Se agrega la operación de consulta|
|0<br>2/10/2014|Se ajusta formato de fecha de presentación para la operación consulta|
|2<br>3/10/2014|Se especifica el tipo de formato del parámetro fileName para archivos planos.<br>Se agrega la descripción del error 413 Request Entity Too Large|
|4/11/2014<br>1|Se modifica el punto 2.3.3. Consulta:<br>Se agrega un mensaje en un soapFault en caso de no encontrar ocurrencia y un<br>ejemplo de Request y Response de un caso de éxito.|
|24/11/2016|Se agrega el perfil contribuyente_cf (djprocessorcontribuyente_cf) para presentacion<br>de DDJJ por Controladores Fiscales|




![](images/wsddjj__WSPresentaciondeDDJJManualparaelDesarrollador.pdf-0003-00.png)


## **Contenido** 

|**1**<br>**.**<br>**INTR**|**ODUCCIÓN......................................................................**|**...................................................4**|
|---|---|---|
|1<br>.1.|Objetivo|4|
|1<br>.2.|Alcance|4|
|1<br>.3.|Precondiciones|4|
|1<br>.4.|Caso de Uso|4|
|**2**<br>**.**<br>**ESP**|**ECIFICACIÓN DEL WS...................................................**|**...................................................5**|
|2<br>.1.|URLs del WSDL|5|
|2<br>.2.|ID de Servicios|5|
|2<br>.3.|Operaciones:|5|
|2<br>.3 1.|dummy|5|
|2<br>.3 2.|upload|6|
|2<br>.3.3.|consulta|8|
|2<br>.4.|Timeout|10|
|2<br>.5.|Tratamiento de errores|10|
|**3.**<br>**EJEM**|**PLOS DE CLIENTES....................................................**|**.................................................11**|
|3.1.|Java|11|
|3.2.|Visual Basic .NET|12|
|3.3.|SoapUI:|14|



Página 3 de 14 

24/11/2016 

ws Presentación de DDJJ – Manual para el Desarrollador 

### **1. Introducción** 

### **1.1. Objetivo** 

Este objetivo del ws es permitir que los Organismos y los Contribuyentes puedan presentar DDJJ en ARCA en forma automática sin intervención humana. 

### **1.2. Alcance** 

Este documento brinda las especificaciones técnicas del ws Presentación de DDJJ, proporciona ejemplos de uso y código de programación del cliente del ws en lenguaje java y .net. 

### **1.3. Precondiciones** 

El contenido de este documento debe complementarse con la documentación de la arquitectura de ws de ARCA disponible en <u>www.arca.gob.ar/ws</u> y con la documentación de los protocolos estándares utilizados en este ws: https, SOAP y MTOM. 

### **1.4. Caso de Uso** 

Casos de uso en los que se usará este ws: 

### <u>Perfil Organismo:</u> 

- El contribuyente ingresa a una aplicación web de un Organismo (ej. AGIP) 

- El contribuyente selecciona la opción [Crear una nueva DJ] 

- El contribuyente completa una DJ y da clic en la opción [Presentar la DJ] 

- La aplicación envía la DJ a la ARCA mediante el ws perfil Organismo 

- El ws responde con el número único de transacción 

- La aplicación del Organismo registra y muestra el número único de transacción al 

- contribuyente. 

### <u>Perfil Contribuyente:</u> 

- El contribuyente confecciona con una aplicación propia la DJ y la presenta en la ARCA mediante el ws perfil Contribuyente, obteniendo como respuesta un numero único de presentación. La DJ se registrará como perteneciente al contribuyente que la presenta o a quien éste declare como representado en la presentación. 

Página 4 de 14 

SDG SIT – DI INTR 24/11/2016 

ws Presentación de DDJJ – Manual para el Desarrollador 

### <u>Perfil Contribuyente Controlador Fiscal:</u> 

- Permite sólo presentar DDJJ de formularios asociados a Controladores Fiscales. El contribuyente confecciona con una aplicación propia la DJ y la presenta en la ARCA mediante el ws perfil Contribuyente_cf, obteniendo como respuesta un numero único de presentación. La DJ se registrará como perteneciente al contribuyente que la presenta o a quien éste declare como representado en la presentación. 

### **2. Especificación del ws** 

### **2.1. URLs del WSDL** 

Entorno Dirección Testing https://awshomo.arca.gov.ar/setiws/webservices/uploadPresentacionService?wsdl Producción https://aws.arca.gov.ar/setiws/webservices/uploadPresentacionService?wsdl 

### **2.2. ID de Servicios** 

Perfil ID del servicio Organismo presentacionprocessor Contribuyente djprocessorcontribuyente Contribuyente_cf djprocessorcontribuyente_cf 

### **2.3. Operaciones:** 

### **2.3.1. dummy** 

Operación para verificar la disponibilidad del ws. 

<!-- Request dummy: --> <soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:dom="http://domain.presentacion.seti.osiris.arca.gov/"> <soapenv:Header/> <soapenv:Body> <dom:dummy/> </soapenv:Body> </soapenv:Envelope> 

No recibe parámetros. No requiere autenticación ni autorización. 

Página 5 de 14 

### SDG SIT – DI INTR 

ws Presentación de DDJJ – Manual para el Desarrollador 24/11/2016 


![](images/wsddjj__WSPresentaciondeDDJJManualparaelDesarrollador.pdf-0006-02.png)


<!-- Start of picture text -->
<!-- Response dummy: --><br><soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><br><soap:Body><br><ns2:dummyResponse xmlns:ns2="http://domain.presentacion.seti.osiris.arca.gov/"><br><return><br><appserver>OK</appserver><br><authserver>OK</authserver><br><dbserver>OK</dbserver><br></return><br></ns2:dummyResponse><br></soap:Body><br></soap:Envelope><br><!-- End of picture text -->

Responde con status OK en appserver, dbserver y authserver 

### **2.3.2. upload** 

Operación que permite realizar la presentación de la DJ. 

Parámetros: 

|Nombre|Descripción|
|---|---|
|token|Obtenido desde el WSAA|
|sign|Obtenido desde el WSAA|
|representadoCuit|Cuit del contribuyente representado<br>Permite implementar la delegación de servicio<br>soportada por la arquitectura de ws de ARCA. Los<br>perfiles (Organismo, Contribuyente y Contribuyente_cf)<br>permiten tercerizar la operación del cliente del ws<br>mediante un prestador de servicios.<br>Si el servicio es**djprocessorcontribuyente**o<br>**djprocessorcontribuyente_cf**, entonces debe coincidir<br>con la CUIT del contribuyente informada en la DJ.<br>Si el servicio es**djprocessorcontribuyente**o<br>**djprocessorcontribuyente_cf**, entonces<br>representadoCuit debe estar contenido en la lista<br>relations del token.|
|fileName|Nombre del archivo de presentación, debe tener<br>formato especificado en el documento técnico de<br>interfaz del formulario correspondiente a la DJ que se<br>está presentando.|



Página 6 de 14 

||SDG SIT – DI INTR|
|---|---|
|ws Presentación de DDJJ|24/11/2016<br>– Manual para el Desarrollador|
||Para archivos planos se recomienda comprimirlos con<br>gzip y utilizar el tipo de formato con valor md5 del<br>archivo gz, es decir FXXXX.MD5.gz<br>**Ejemplo:**<br>F5862. eb618f3d0369b3ff2eb971e7811f0c0f.gz|
|presentacionDataHandler|Referencia al archivo adjunto optimizado con MTOM<br>xsd:base64Binary<br>xmlmime:expectedContentType="application/octet-<br>stream"<br>Es importante advertir que en este parámetro se debe<br>agregar la referencia al adjunto MTOM y no el<br>contenido del archivo. La mala práctica de agregar en<br>este campo el contenido del archivo puede funcionar<br>con archivos pequeños, con archivos grandes se pierde<br>la eficiencia del protocolo MTOM y puede provocar<br>errores.<br>Para archivos txt o xml se recomienda que el archivo<br>que se adjunta se comprima con gzip, esta compresión<br>no es necesaria para archivos pdf.|



Responde con el número único de transacción asignado por Seti a la presentación de la DJ o con un SOAP Fault en caso de error. 

### **Request** 

Página 7 de 14 

### SDG SIT – DI INTR 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:dom="http://domain.presentacion.seti.osiris.arca.gov/"> <soapenv:Header/> <soapenv:Body> <dom:upload> <token>PD94bWwgdmVyc2lvbj0iMS4wIiBlbmNvZGluZz0iVVRGLTgiPz4NCjxzc28gdmVyc2lvbj0iMi4wIj4NCjxpZCBzc mM9ImNuPW9zaXJpc3Rlc3QsIG91PVNER1NZVCwgbz1BRklQLCBjPUFSIiANCiAgICBkc3Q9ImNuPUF1dGhzZXJ2Z XIsIG91PURFU0VJTiwgbz1BRklQLCBjPUFSIiB1bmlxdWVfaWQ9IjgzNTg5NTA5NSIgZ2VuX3RpbWU9IjExNTMyNDY 4ODIiIGV4cF90aW1lPSIxMTUzMjQ3NDgyIi8+DQo8b3BlcmF0aW9uIHR5cGU9ImxvZ2luIiB2YWx1ZT0iZ3JhbnRlZCI+ DQo8bG9naW4gZW50aXR5PSIzMzY5MzQ1MDIzOSIgc3lzdGVtPSJzZXRpZGoiIHVpZD0iMjAyNDY2MzQzNjAiIGF1d GhtZXRob2Q9InBhc3NwaHJhc2UiIHJlZ21ldGhvZD0iMSI+DQo8cmVsYXRpb25zPg0KPHJlbGF0aW9uIGtleT0iMjcyMjI wMDYyMDciIHJlbHR5cGU9IjAxIi8+DQo8cmVsYXRpb24ga2V5PSIyMDA4NjA3NjM3NCIgcmVsdHlwZT0iMDEiLz4NCj xyZWxhdGlvbiBrZXk9IjMwOTk5OTk5OTk1IiByZWx0eXBlPSIwMSIvPg0KPHJlbGF0aW9uIGtleT0iMzA1NDY2ODk5Nz kiIHJlbHR5cGU9IjAxIi8+DQo8cmVsYXRpb24ga2V5PSIzMDYxNTkxNTU0NCIgcmVsdHlwZT0iMDEiLz4NCjwvcmVsY XRpb25zPg0KPC9sb2dpbj4NCjwvb3BlcmF0aW9uPg0KPC9zc28+DQoNCg==</token> <sign>mEESSK7yxOJnEYMAEQwVgZ0SmFUzcydV0an4h1HP/83Pg0goN5cLM34bPQovjhQTo8vxWdI9fw/u29iUl4+G YS8GHwUC1Pd6Nu4JXOHAWMWl5ZzoW3uhzNNbaJh2ZTBYM+K771NH+sosEdDPkYp+vufzddDP8pJ46wqL6Dq/cv 

Página 8 de 14 

E=</sign> <representadoCuit>27222006207</representadoCuit> <presentacion> <presentacionDataHandler>cid:F5129.ac7bbcdfcb3cb65a4977eaff593795d6.zip</presentacionDataHandler> <fileName>F5129.ac7bbcdfcb3cb65a4977eaff593795d6.zip</fileName> </presentacion> </dom:upload> </soapenv:Body> </soapenv:Envelope> 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <soap:Body> <ns2:uploadResponse xmlns:ns2="http://domain.presentacion.seti.osiris.arca.gov/"> <return>62372464</return> </ns2:uploadResponse> </soap:Body> </soap:Envelope> 

### **Response** 

### **2.3.3. Consulta** 

Operación que permite saber si una DJ que se intento presentar fue procesada correctamente. 

|Nombre|Descripción|
|---|---|
|token|obtenido desde el WSAA|
|Sign|obtenido desde el WSAA|
|representadoCuit|Cuit del contribuyente representado|
||Permite implementar la delegación de servicio<br>soportada por la arquitectura de ws de ARCA. Los<br>perfiles (Organismo, Contribuyente y Contribuyente_cf)<br>permiten tercerizar la operación del cliente del ws<br>mediante un prestador de servicios.<br>Si el servicio es**djprocessorcontribuyente o**<br>**djprocessorcontribuyente_cf**, entonces<br>representadoCuit debe estar contenido en la lista<br>_relations_del token.|
|FileName|Nombre del archivo presentado|
|Formulario|Número de formulario presentado|
|contribuyenteCuit|Cuit asociada a la DJ que se presentó|



Página 9 de 14 

- **fileName** : El mismo recibido por parámetro 

- **formulario** : El mismo recibido por parámetro 

- **contribuyenteCuit** : El mismo recibido por parámetro 

- **md5** : El mismo recibido por parámetro 

- **numeroTransaccion** : El numero de transaccion asignado si se presento correctamente o no viaja el tag si la DJ aun no fue presentada 

- **fechaHoraPresentacion** : La fecha de presentación con el siguiente formato: (yyyy-mm-dd hh24:mi:ss) o no viaja el tag si la DJ aun no fue presentada 

Si no se encontró alguna ocurrencia responde un SOAP Fault de tipo CLIENT con el siguiente mensaje: "Archivo inexistente. Parámetros: contribuyenteCuit [atributo contribuyenteCuit del Request] fileName [atributo fileName del Request] formulario [atributo formulario del Request] md5 [atributo md5 del Request]" 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:dom="http://domain.presentacion.seti.osiris.arca.gov/"> <soapenv:Header/> <soapenv:Body> <dom:consulta> 

<token>Vyc2lvbj0iMS4wIiBlbmNvZGluZz0iVVRGLTgiIHN0YW5kYWxvbmU9InllcyI/Pgo8c3NvIHZlcnNpb249IjIuMCI+Ci AgICA8aWQgdW5pcXVlX2lkPSIzMjQ1MDQxODkzIiBzcmM9IkNOPXdzYWFob21vLCBPPUFGSVAsIEM9QVIsIFNFUk lBTE5VTUJFUj1DVUlUIDMzNjkzNDUwMjM5IiBnZW5fdGltZT0iMTM2NjIyNTQwNCIgZXhwX3RpbWU9IjEzNjYyNjg2Nj QiLz4KICAgIDxvcGVyYXRpb24gdmFsdWU9ImdyYW50ZWQiIHR5cGU9ImxvZ2luIj4KICAgICAgICA8bG9naW4gdWlk PSJDPWFyLCBPPWFmaXAsIFNFUklBTE5VTUJFUj1DVUlUIDIwMjY3MzM1NTY4LCBDTj1wcmVzZW50YWNpb25wc m9jZXNzb3IiIHNlcnZpY2U9InByZXNlbnRhY2lvbnByb2Nlc3NvciIgcmVnbWV0aG9kPSIyMiIgZW50aXR5PSIzMzY5Mz Q1MDIzOSIgYXV0aG1ldGhvZD0iY21zIj4KICAgICAgICAgICAgPHJlbGF0aW9ucz4KICAgICAgICAgICAgICAgIDxyZWx hdGlvbiByZWx0eXBlPSI0IiBrZXk9IjIwMjY3MzM1NTY4Ii8+CiAgICAgICAgICAgIDwvcmVsYXRpb25zPgogICAgICAgID wvbG9naW4+CiAgICA8L29wZXJhdGlvbj4KPC9zc28+Cgo=</token><sign>8+YMARjipdh29IgkLNv6pqndV9fecW2R30 c6TDPdqetJNhTVBoIPKJNQgCdN2EHMGlepzDCG6blB7bJtHhVGYCbE2Uejq0d8FiH+NFXk1cHhcFTVo0sODlMLthS Lf0Vn3+/g5RsDEvVbVqTd1UDzfNwNg=</sign> 

<representadoCuit>20267335568</representadoCuit> <fileName>727385F0181.811aa80332aa35923584f2b98ebe480e.b64</fileName> <formulario>181</formulario> <contribuyenteCuit>20267335568</contribuyenteCuit> <md5>811aa80332aa35923584f2b98ebe480e</md5> </dom:consulta> </soapenv:Body> </soapenv:Envelope> 

### **Request** 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <soap:Body> <ns2:consultaResponse xmlns:ns2="http://domain.presentacion.seti.osiris.arca.gov/"> 

### **Response** 

Página 10 de 

- <return> <contribuyenteCuit>20267335568</contribuyenteCuit> <fechaHoraPresentacion>2014-05-29 11:02:15</fechaHoraPresentacion> <fileName>727385F0181.811aa80332aa35923584f2b98ebe480e.b64</fileName> <formulario>181</formulario> <md5>811aa80332aa35923584f2b98ebe480e</md5> <numeroTransaccion>6057682</numeroTransaccion> 

- </return> 

- </ns2:consultaResponse> 

- </soap:Body> 

- </soap:Envelope> 

### **2.4. Timeout** 

Se recomienda configurar el timeout del cliente https según al tamaño del archivo que se intenta presentar. Para archivos menores que 1MB se recomienda un timeout de por lo menos 60 segundos. Para archivos mayores que 1MB se recomienda un timeout de por lo menos 5 minutos. 

Ante un timeout se debe reintentar presentar la misma DJ con los mismos parámetros. Si el ws detecta que la DJ ya fue presentada retorna el número único de transacción asignado a la presentación original o bien puede utilizar la consulta que se aporta en el punto 2.3.3 

### **2.5. Tratamiento de errores** 

La operación **upload** devuelve un soap:fault en caso de error. 

Clasificación de errores: 

|FaultCode|FaultString|
|---|---|
|Client.contentError<br>ó<br>User.businessError|El cliente debe corregir el dato o el sistema y volver a<br>intentar.<br>Ej:<br>-<br>-<br>-<br>-<br>CUIT contribuyente inválida<br>El período fiscal no corresponde<br>Archivo adjunto inválido<br>413 Request Entity Too Large: ocurre cuando en lugar<br>de usar MTOM envían el contenido de la DJ completo<br>en el request<br>-<br>Archivo Inexistente|
|Server.processError|El cliente debe reintentar hasta que ARCA resuelva el<br>problema.|



Página 10 de 14 

- Error accediendo a base de datos 

<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <soap:Body> <soap:Fault> 

<faultcode>soap:User.businessError</faultcode> <faultstring>El nombre del archivo [F05680.txt] no corresponde con ningún formato válido</faultstring> <detail> <server>1</server> </detail> </soap:Fault> </soap:Body></soap:Envelope> 

Ejemplo de soap:fault: 

### **3. Ejemplos de Clientes** 

package gov.arca.osiris.seti.presentacion.domain; import gov.arca.osiris.seti.presentacion.domain.service.implementation.ws.Upload; import java.io.File; import java.net.URI; import java.net.URL; import javax.activation.DataHandler; import javax.activation.FileDataSource; import javax.xml.namespace.QName; import javax.xml.ws.BindingProvider; import javax.xml.ws.soap.SOAPBinding; public final class PresentacionProcessorMTOMService_PresentacionProcessorMTOMImplPort_Client { private static final QName SERVICE_NAME = new QName("http://ws.implementation.service.domain.presentacion.seti.osiris.arca.gov/", "upload"); private PresentacionProcessorMTOMService_PresentacionProcessorMTOMImplPort_Client() {} public static void main(String args[]) throws java.lang.Exception { URL wsdlURL = PresentacionProcessorMTOMService_PresentacionProcessorMTOMImplPort_Client.class.getResource( "up loadPresentacionService.wsdl" ); PresentacionProcessorMTOMService port = (new Upload(wsdlURL, SERVICE_NAME)).getPresentacionProcessorMTOMImplPort(); ((SOAPBinding)((BindingProvider)port).getBinding()).setMTOMEnabled(true); File aFile = new File(new URI((PresentacionProcessorMTOMService_PresentacionProcessorMTOMImplPort_Client.class.getResource( "951616F0159.dat" )).toString())); 

### **3.1. Java** 

Página 11 de 14 

#### System.out.println("Invoking upload..."); 

String _upload_token = "PD94bWwgdmVyc2lvbj0iMS4wIiBlbmNvZGluZz0iVVRGLTgiIHN0YW5kYWxvbmU9I nllcyI/Pgo8c3NvIHZlcnNpb249IjIuMCI+CiAgICA8aWQgdW5pcXVlX2lkPSIzMjQ1MDQxODkzIiBzc mM9IkNOPXdzYWFob21vLCBPPUFGSVAsIEM9QVIsIFNFUklBTE5VTUJFUj1DVUlUIDMzNjkzNDUwMjM5I iBnZW5fdGltZT0iMTM2NjIyNTQwNCIgZXhwX3RpbWU9IjEzNjYyNjg2NjQiLz4KICAgIDxvcGVyYXRpb 24gdmFsdWU9ImdyYW50ZWQiIHR5cGU9ImxvZ2luIj4KICAgICAgICA8bG9naW4gdWlkPSJDPWFyLCBPP WFmaXAsIFNFUklBTE5VTUJFUj1DVUlUIDIwMjY3MzM1NTY4LCBDTj1wcmVzZW50YWNpb25wcm9jZXNzb 

3IiIHNlcnZpY2U9InByZXNlbnRhY2lvbnByb2Nlc3NvciIgcmVnbWV0aG9kPSIyMiIgZW50aXR5PSIzM zY5MzQ1MDIzOSIgYXV0aG1ldGhvZD0iY21zIj4KICAgICAgICAgICAgPHJlbGF0aW9ucz4KICAgICAgI CAgICAgICAgIDxyZWxhdGlvbiByZWx0eXBlPSI0IiBrZXk9IjIwMjY3MzM1NTY4Ii8+CiAgICAgICAgI CAgIDwvcmVsYXRpb25zPgogICAgICAgIDwvbG9naW4+CiAgICA8L29wZXJhdGlvbj4KPC9zc28+Cgo="; 

String _upload_sign = "fw08JYAXZezAKpPjk58+YMARjipdh29IgkLNv6pqndV9fecW2R30c6TDPdqetJNhTV 

- BoIPKJNQgCdN2EHMGlepzDCG6blB7bJtHhVGYCbE2Uejq0d8FiH+NFXk1cHhcFTVo0sODlMLthSLf0Vn 3+/g5RsDEvVbVqTd1UDzfNwNg="; String _upload_representadoCuit = "20267335568"; 

PresentacionFileB2B _upload_presentacion = new PresentacionFileB2B(); 

- _upload_presentacion.setPresentacionDataHandler( new DataHandler( new FileDataSource(aFile) ) ); 

- _upload_presentacion.setFileName("951616F0159.dat"); 

#### try { 

long _uploa <mark>d r</mark> eturn = port.upload(_upload_token, _upload_sign, _upload_representadoCuit, 

upload_presentacion); 

System.out.println("upload.result[" + _uploa <mark>d r</mark> eturn + "]"); 

- } catch (Exception_Exception e) { System.out.println("Expected exception: Exception has occurred."); System.out.println(e.toString()); 

- } 

System.out.println("Invoking dummy..."); 

#### try { 

gov.arca.osiris.seti.presentacion.domain.DummyReturn _dumm <mark>y</mark> return = port.dummy(); System.out.println("dummy.result[appserver=" + _dumm <mark>y r</mark> eturn.getAppserver() + ", authserver=" + 

_dumm <mark>y r</mark> eturn.getAuthserver() + ", dbserver=" + _dumm <mark>y r</mark> eturn.getDbserver() ); 

- } catch (Exception_Exception e) { 

System.out.println("Expected exception: Exception has occurred."); System.out.println(e.toString()); } 

System.exit(0); 

} 

} 

#### Module Module1 Sub Main() 

Dim ws As New ConsoleApplication1.presentacionService.PresentacionProcessorMTOMServiceClient Dim dummyReturn As New ConsoleApplication1.presentacionService.dummyReturn Dim presentacion As New ConsoleApplication1.presentacionService.presentacionFileB2B Dim nroTx As New Long Dim token As String Dim sign As String dummyReturn = ws.dummy() 

### **3.2. Visual Basic .NET** 

Página 12 de 14 

Console.WriteLine("dummy response[" + dummyReturn.appserver.ToString + "]") Console.ReadKey() 

token = " PD94bWwgdmVyc2lvbj0iMS4wIiBlbmNvZGluZz0iVVRGLTgiIHN0YW5kYWxvbmU9I nllcyI/Pgo8c3NvIHZlcnNpb249IjIuMCI+CiAgICA8aWQgdW5pcXVlX2lkPSIzMjQ1MDQxODkzIiBzc mM9IkNOPXdzYWFob21vLCBPPUFGSVAsIEM9QVIsIFNFUklBTE5VTUJFUj1DVUlUIDMzNjkzNDUwMjM5I iBnZW5fdGltZT0iMTM2NjIyNTQwNCIgZXhwX3RpbWU9IjEzNjYyNjg2NjQiLz4KICAgIDxvcGVyYXRpb 24gdmFsdWU9ImdyYW50ZWQiIHR5cGU9ImxvZ2luIj4KICAgICAgICA8bG9naW4gdWlkPSJDPWFyLCBPP WFmaXAsIFNFUklBTE5VTUJFUj1DVUlUIDIwMjY3MzM1NTY4LCBDTj1wcmVzZW50YWNpb25wcm9jZXNzb 3IiIHNlcnZpY2U9InByZXNlbnRhY2lvbnByb2Nlc3NvciIgcmVnbWV0aG9kPSIyMiIgZW50aXR5PSIzM zY5MzQ1MDIzOSIgYXV0aG1ldGhvZD0iY21zIj4KICAgICAgICAgICAgPHJlbGF0aW9ucz4KICAgICAgI CAgICAgICAgIDxyZWxhdGlvbiByZWx0eXBlPSI0IiBrZXk9IjIwMjY3MzM1NTY4Ii8+CiAgICAgICAgI CAgIDwvcmVsYXRpb25zPgogICAgICAgIDwvbG9naW4+CiAgICA8L29wZXJhdGlvbj4KPC9zc28+Cgo=" 

sign = " fw08JYAXZezAKpPjk58+YMARjipdh29IgkLNv6pqndV9fecW2R30c6TDPdqetJNhTV BoIPKJNQgCdN2EHMGlepzDCG6blB7bJtHhVGYCbE2Uejq0d8FiH+NFXk1cHhcFTVo0sODlMLthSLf0Vn 3+/g5RsDEvVbVqTd1UDzfNwNg=" 

presentacion.fileName = "215983F0713.0cbf6f2f45d83adf11cd9d72b3992bdb.b64" presentacion.presentacionDataHandler = FileToByteArray("c:\Temp\cxf\215983F0713.0cbf6f2f45d83adf11cd9d72b3992bdb.b64") nroTx = ws.upload(token, sign, "20267335568", presentacion) Console.WriteLine("nroTx[" + nroTx.ToString + "]") Console.ReadKey() End Sub Public Function FileToByteArray(ByVal _FileName As String) As Byte() Dim _Buffer() As Byte = Nothing Try ' Open file for reading Dim _FileStream As New System.IO.FileStream(_FileName, System.IO.FileMode.Open, System.IO.FileAccess.Read) ' attach filestream to binary reader Dim _BinaryReader As New System.IO.BinaryReader(_FileStream) ' get total byte length of the file Dim _TotalBytes As Long = New System.IO.FileInfo(_FileName).Length ' read entire file into buffer _Buffer = _BinaryReader.ReadBytes(CInt(Fix(_TotalBytes))) ' close file reader _FileStream.Close() _FileStream.Dispose() _BinaryReader.Close() Catch _Exception As Exception ' Error Console.WriteLine("Exception caught in process: {0}", _Exception.ToString()) End Try Return _Buffer End Function End Module 

Página 13 de 14 

### **3.3. SoapUI:** 

### Configurar en true las siguientes Request Properties - Enable MTOM: true 

<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:dom="http://domain.presentacion.seti.osiris.arca.gov/"> <soapenv:Header/> <soapenv:Body> <dom:upload> <token>PD94bWwgdmVyc2lvbj0iMS4wIiBlbmNvZGluZz0iVVRGLTgiIHN0YW5kYWxvbmU9I nllcyI/Pgo8c3NvIHZlcnNpb249IjIuMCI+CiAgICA8aWQgdW5pcXVlX2lkPSIzMjQ1MDQxODkzIiBzc mM9IkNOPXdzYWFob21vLCBPPUFGSVAsIEM9QVIsIFNFUklBTE5VTUJFUj1DVUlUIDMzNjkzNDUwMjM5I iBnZW5fdGltZT0iMTM2NjIyNTQwNCIgZXhwX3RpbWU9IjEzNjYyNjg2NjQiLz4KICAgIDxvcGVyYXRpb 24gdmFsdWU9ImdyYW50ZWQiIHR5cGU9ImxvZ2luIj4KICAgICAgICA8bG9naW4gdWlkPSJDPWFyLCBPP WFmaXAsIFNFUklBTE5VTUJFUj1DVUlUIDIwMjY3MzM1NTY4LCBDTj1wcmVzZW50YWNpb25wcm9jZXNzb 3IiIHNlcnZpY2U9InByZXNlbnRhY2lvbnByb2Nlc3NvciIgcmVnbWV0aG9kPSIyMiIgZW50aXR5PSIzM zY5MzQ1MDIzOSIgYXV0aG1ldGhvZD0iY21zIj4KICAgICAgICAgICAgPHJlbGF0aW9ucz4KICAgICAgI CAgICAgICAgIDxyZWxhdGlvbiByZWx0eXBlPSI0IiBrZXk9IjIwMjY3MzM1NTY4Ii8+CiAgICAgICAgI CAgIDwvcmVsYXRpb25zPgogICAgICAgIDwvbG9naW4+CiAgICA8L29wZXJhdGlvbj4KPC9zc28+Cgo= </token> <sign>fw08JYAXZezAKpPjk58+YMARjipdh29IgkLNv6pqndV9fecW2R30c6TDPdqetJNhTV BoIPKJNQgCdN2EHMGlepzDCG6blB7bJtHhVGYCbE2Uejq0d8FiH+NFXk1cHhcFTVo0sODlMLthSLf0Vn 3+/g5RsDEvVbVqTd1UDzfNwNg=</sign> <representadoCuit>20267335568</representadoCuit> <presentacion> <presentacionDataHandler>cid:215983F0713.0cbf6f2f45d83adf11cd9d72b3992bdb.b64</presentacionDataHandler> <fileName>215983F0713.0cbf6f2f45d83adf11cd9d72b3992bdb.b64</fileName> </presentacion> </dom:upload> </soapenv:Body> </soapenv:Envelope> 

- Force MTOM: true 

- Expand MTOM Attachments: true 

Adjuntar archivo valido: Ej: 215983F0713.0cbf6f2f45d83adf11cd9d72b3992bdb.b64 

Request: 

Página 14 de 14 

