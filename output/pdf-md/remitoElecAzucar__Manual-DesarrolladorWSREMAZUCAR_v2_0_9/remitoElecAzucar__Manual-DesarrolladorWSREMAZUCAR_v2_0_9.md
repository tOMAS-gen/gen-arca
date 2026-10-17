---
source_pdf: remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR v2_0_9.pdf
pages: 98
---

> **Fuente original:** [remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR v2_0_9.pdf](../../assets/pdf/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR%20v2_0_9.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0001-00.png)


Remito electrónico azúcar y derivados 

WEB SERVICE RemAzucarService 

Remito electrónico Retro de Azúcar y Derivados 

Manual para el Desarrollador 

Versión 2.0.9 (Versión Borrador). 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0001-06.png)


# Historial de Modificaciones 

|**Versión**|**Fecha**|**Descripción**|
|---|---|---|
|1.0.0|25-04-2019|Versión Inicial del Documento|
|2.0.0|22-07-2019|Se elimina la autorización del receptor para la emisión|
|2.0.1|23-07-2019|Revisión de datos|
|2.0.2|07-08-2019|Versión con numeración de páginas|
|2.0.3|13-08-2019|Revisión del párrafo Operatoria|
|2.0.4|28-08-2019|Revisión de datos generales<br>i|
|2.0.5|27-11-2019|Ajustes por nuevas definiciones|
|2.0.6|03-12-2019|Ajustes por homologación<br>i|
|2.0.7|19-12-2019|Se agrega tag número de despacho en confirmar<br>exportación mercadería<br>i|
|2<br>.0.8|18-02-2019|Se corrigen los request que fueron modificados|
|2<br>.0.9|12-08-2021|Se agrega validación 7111 faltante|



# Contenido 

|REMITOELECTRÓNICOAZÚCARYDERIVADOS....................................................................................1|
|---|
|WEBSERVICERemAzucarService.......................................................................................................1|
|RemitoelectrónicoRetirodeAzúcaryDerivados..................................................................................1|
|ManualparaelDesarrollador..............................................................................................................1<br>i|
|HistorialdeModificaciones.................................................................................................................2|
|Introducción.....................................................................................................................................5|
|1. Objetivo.......................................................................................................................................5|
|2. Funcionalidad...............................................................................................................................5|
|3. EstructurageneraldelmensajedeRespuesta(response).................................................................5|
|4. Tratamientodeerrores..................................................................................................................6|
|5. Tratamientodeerroresexcepcionales............................................................................................6|
|6. Tratamientodeerroresporvalidacionesdeformato.........................................................................7|
|7. Tratamientodeerroresporvalidacionesdelnegocio........................................................................8|
|8. Tratamientodevalidacionesdelnegocio.........................................................................................8|
|9. Tratamientodeeventos.................................................................................................................9|
|10. Operatoria..................................................................................................................................9|
|11. Manejotransaccional................................................................................................................10|
|12. DirecciónURL...........................................................................................................................10|
|13. Sitiodeconsultaycanaldeatención.............................................................................................10|
|14. ErroresGenerales.....................................................................................................................11|
|15. Autenticación...........................................................................................................................11|
|16. Operaciones.............................................................................................................................12|
|1. generarRemito.....................................................................................................................13|
|2. emitirRemito........................................................................................................................22|
|3. autorizarRemitoTitular.........................................................................................................25<br>i|
|4. confirmarRecepcionMercaderia............................................................................................27|
|5. modificarConductor..............................................................................................................31|
|6. informarContingencia...........................................................................................................33|
|7. consultarRemito...................................................................................................................37|
|8. consultarTiposComprobante................................................................................................41|



2 

|9. consultarTiposEmbalaje.......................................................................................................42<br>|
|---|
|10. consultarCodigosDomicilio.................................................................................................44|
|<br>11. consultarPaises..................................................................................................................46|
|12. consultarPuntosEmision.....................................................................................................48<br>|
|13. consultarTiposEstado.........................................................................................................50|
|14. convalidarEmisor...............................................................................................................52|
|15. consultarUnidadesMedida..................................................................................................54|
|16. consultarTiposMercaderia..................................................................................................56<br>|
|17. consultarRemitosEmisor.....................................................................................................58<br>|
|18. consultarRemitosTitular.....................................................................................................61|
|19. consultarRemitosReceptor.................................................................................................65|
|20. consultarTiposContingencia...............................................................................................68|
|21. consultarTipostitular..........................................................................................................70<br>|
|22. consultarEstadosRemito.....................................................................................................72<br>|
|23. corregirConvalidacionEmisor..............................................................................................74<br>i|
|24. confirmarExportacionMercaderia........................................................................................76|
|25. consultarAduanas..............................................................................................................79|
|26. consultarRedesOperativasTrenes.......................................................................................81|
|27. Dummy..............................................................................................................................83<br>i|
|17. Definicióndetiposdedatos.........................................................................................................85|
|a. SimpleTypes..............................................................................................................................85|
|a. ComplexType.............................................................................................................................85<br>|
|i. AuthRequestType..................................................................................................................85|
|ii. EmitirRemitoType.................................................................................................................86|
|iii. RemitoReturnType..............................................................................................................86|
|iv. RemitoBaseType.................................................................................................................87|
|v. RemitoOutPutType...............................................................................................................87|
|vi. ReceptorComplexType........................................................................................................92|
|vii. ReceptorNacionalComplexType..........................................................................................93|
|viii. ReceptorExtranjeroComplexType.......................................................................................93|
|ix. ViajeType............................................................................................................................94|
|x. TramoComplexType.............................................................................................................94|
|xi. ArrayMercaderiaAltaType....................................................................................................94|
|xii. FerroviarioType..................................................................................................................95|
|xiii. AutomotorType..................................................................................................................95|
|xiv. TransporteNacionalComplexType......................................................................................95|
|xv. TransporteExtranjeroComplexType....................................................................................96|
|xvi. ArrayPaisesType................................................................................................................96|
|xvii. PaisType...........................................................................................................................96<br>|
|xviii. AutorizarRemitoTitularType.............................................................................................97|
|xix. AutorizarRemitoType.........................................................................................................97|
|xx. ArrayCodigoDescripcionesType..........................................................................................97|
|xxi. ArrayCodigoDescripcionStringType....................................................................................97|
|<br>xxii. ArrayCodigosDescripcionesStringType............................................................................100|
|xxiii. MercaderiaOrdenCantidadType......................................................................................101|
|xxiv. ArrayItemsRemitoType..................................................................................................101<br>|
|xxv. ArrayHistorialRemitoType...............................................................................................101|
|<br>xxvi. modificarConductorType................................................................................................101|
|i<br>xxvii. ConductorRequestType.................................................................................................101|
|xxviii. ConductorNacionalRequestType..................................................................................101|
|xxix. ConductorExtranjeroRequestType..................................................................................102|
|xxx. ConvalidaRechazoReceptorType.....................................................................................102|
|xxxi. informarContingenciaType.............................................................................................102<br>|
|18. Anexo.....................................................................................................................................102|
|a. AclaracionesyDefiniciones........................................................................................................102|



3 

b. Abreviaturas.............................................................................................................................102 

4 

# **Introducción** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0005-01.png)


# 1. Objetivo 

Brindar la información necesaria para desarrollar un cliente del Webservice para Remitos de Azúcar. 

# 2. Funcionalidad 

Comprende desde la definición del WSDL hasta las validaciones de negocio que realizará cada servicio. 

El presente WS permite llevar a cabo las siguientes operaciones: 

- Generar Remitos 

- Autorizar/Rechazar el Remito por el Titular o el Depositario de la mercadería 

- Anular Remito no Emitido 

- Emitir Remitos 

- Registrar la Recepción de la Mercadería (Confirmar/Rechazar) 

- Informar Contingencia 

- Modificar Viaje 

- Consultar: 

   - Remito 

   - Remitos Emisor 

   - Remitos Autorizador 

   - Remitos Receptor 

   - Estados de un Remito 

   - Códigos de domicilio 

   - Puntos de emisión 

   - Tipos de comprobante 

   - Tipos de estado 

   - Tipos de contingencia 

   - Tipos Categoría Emisor 

   - Tipos Categoría Receptor 

   - Tipos Mercadería 

   - Redes Operativas Trenes 

   - Aduanas 

####  dummy 

Este documento debe complementarse con el documento relativo al SERVICIO DE AUTENTICACION DE CONTRIBUYENTES DE AFIP y Resoluciones Generales que norman los proyectos pertinentes. 

# 3. Estructura general del mensaje de Respuesta (response) 

Los mensajes de respuesta que se transmiten tienen implementado el sub elemento opcional <Header>, que se contempla en la estructura SOAP. En este webservice se utiliza para brindar información contextual relacionada con el proceso del mensaje. El procesamiento de dicha 

5 

información no es obligatoria en los respectivos clientes, pero contribuye con información contextual de procesamiento que es de utilidad ante posibles eventualidades. 

Ejemplo de mensaje de respuesta en el ambiente de Homologación. 

<?xmlversion='1.0'encoding='UTF-8'?> <S:Envelopexmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <infoxmlns="https://ar.gob.afip.wsremazucar/RemAzucarService/"> <ambiente>Testing-vii</ambiente> <fecha>2017-06-22T17:49:06.970-03:00</fecha> </info> </S:Header> </S:Body> . . . </S:Body> </S:Envelope> 

Ejemplo de mensaje de respuesta en el ambiente de Producción. 

<?xmlversion='1.0'encoding='UTF-8'?> <S:Envelopexmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <infoxmlns="https://ar.gob.afip.wsremazucar/RemAzucarService/"> <ambiente>Produccion-bus</ambiente> <fecha>2017-06-22T17:49:06.970-03:00</fecha> </info> </S:Header> </S:Body> . . . </S:Body> </S:Envelope> 

# 4. Tratamiento de errores 

En este WS existen tres tipos de errores que hacen que se genere un rechazo a los requerimientos del cliente, los mismos son: Errores Excepcionales, Errores de Formato y Errores de negocio. 

# 5. Tratamiento de errores excepcionales 

Los errores excepcionales serán del tipo descriptivo y tendrán el siguiente tratamiento: 

<S:Envelopexmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:Faultxmlns:ns2="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:ns3="http://www.w3.org/2003/05/soap-envelope"> <faultcode>ns3:Receiver</faultcode> <faultstring>[wscommon_007]Lafirmanocorrespondealtokenenviado.</faultstring> </ns2:Fault> </S:Body> </S:Envelope> 

6 

donde: 

faultstring><sup>esdeltipostring</sup> 

< 

Describe al error que se generó al procesar la solicitud. 

Los errores excepcionales incluyen también errores de estructura (ej: tags sin cerrar, con nombres incorrectos o en orden incorrecto) y de tipos de datos. 

# 6. Tratamiento de errores por validaciones de formato 

El tratamiento de errores originados por validaciones de formato (definido en los diferentes tipos de datos), para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> ….. <arrayErroresFormato> <codigoDescripcionString> <codigo>string</codigo> <descripcion>string</descripcion> </codigoDescripcionString> </arrayErroresFormato> .. 

Donde: 

<arrayErroresFormato>esdeltipoArrayCodigosDescripcionesStringTypequeesunarrayde<codigoDescripcionString> **<codigoDescripcionString> Campo Descripción** Código Código de error descripción Descripción del error 

Cabe aclarar que, de no superar alguna de las validaciones de formato, el WS devolverá el arrayErroresFormato y no continuará con las validaciones de negocio, por lo cual no existirá el elemento arrayErrores. Son excluyentes. 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> … <arrayErroresFormato> <codigoDescripcionString> <codigo>cvc-datatype-valid.1.2.1</codigo> <descripcion>'?'noesunvalorválidoparaun tipo de dato entero.</descripcion> /codigoDescripcionString> codigoDescripcionString> codigo>cvc-type.3.1.3</codigo> descripcion>Elvalor'?'enelelemento </codigoDescripcionString> ... <arrayErroresFormato> … </soapenv:Envelope> 

7 

# 7. Tratamiento de errores por validaciones del negocio. 

El tratamiento de errores originados por validaciones del negocio, para todos los métodos, tendrá el siguiente esquema: 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"xmlns:ser=“http:// ar.gob.afip.wsremazucar/RemAzucarService/”> <soapenv:Header/> <soapenv:Body> 

… </soapenv:Body> </soapenv:Envelope> 

#### Donde: 

<errores>esdeltipoArrayCodigosDescripcionesTypequeesunarrayde<codigoDescripcion> 

|**Campo**|**Descripción**|
|---|---|
|codigo|Código de error|
|descripcion|Descripción del error|



# 8. Tratamiento de validaciones del negocio. 

Las observaciones tendrán lugar cuando alguna validación del negocio no sea superada y esta no implique el rechazo de la operación, es decir la misma será aprobada con observaciones. 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"xmlns:ser=“http:// ar.gob.afip.wsremazucar/RemAzucarService/”> <soapenv:Header/> <soapenv:Body> … <observaciones> <codigoDescripcion> <codigo>string</codigo> <descripcion>string</descripcion> </codigoDescripcion> </observaciones> 

#### Donde: 

<observaciones>esdeltipoArrayCodigosDescripcionesTypequeesunarrayde<codigoDescripcion> 

|**Campo**|**Descripción**|
|---|---|
|codigo|Código de error|
|descripcion|Descripción del error|



8 

# 9. Tratamiento de eventos 

Los eventos programados se informarán en respuesta a los diferentes métodos disponibles en el presente WS y tendrán el siguiente esquema: 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"xmlns:ser=“http:// ar.gob.afip.wsremazucar/RemAzucarService/”> <soapenv:Header/> <soapenv:Body> 

… </soapenv:Body> </soapenv:Envelope> 

donde: 

**Campo Descripción** codigo Código de error descripcion Descripción del error 

<eventos>esdeltipoCodigoDescripcionType 

# 10. Operatoria 

El Web Service para Remitos Electrónicos de Azúcar permite administrar los comprobantes para el traslado automotor de Azúcar y subproductos derivados de la faena de bovinos y porcinos. Para poder generar remitos electrónicos se deberán declarar previamente los puntos de emisión correspondientes, a través del servicio denominado “Administración de Puntos de Venta y Domicilios”, en la opción “ABM Puntos de Venta/Emisión”. Los nuevos puntos de emisión se deberán dar de alta para el sistema “Remito Electrónico Webservices” y elegir un domicilio de entre los domicilios comerciales declarados en el “Sistema Registral”. 

Los depósitos a utilizar en la operatoria serán aquellos domicilios que se encuentren previamente declarados en el Sistema Registral como domicilio de tipo comercial. Los perfiles que intervienen en el Remito Electrónico de azúcar son: 

Emisor: Es quien confecciona y emite un remito. Es propietario (Titular) de la mercadería que se va a remitir (desde un depósito propio o de un tercero); o bien es quien posee en un depósito propio la mercadería de un tercero que se va a trasladar. Titular: Es el propietario de la mercadería que se va a transportar. Puede ser que el emisor del remito sea también el titular de la mercadería. Solamente cuando el emisor no sea el titular, este último debe acceder al sistema para autorizar el remito que se va a emitir. 

Receptor: Es el destinatario de la mercadería. Una vez emitido el remito, debe Registrar la recepción de la mercadería indicando la Aceptación Total, Parcial o el Rechazo de la mercadería del remito recibido. 

9 

Se establecen distintos tipos de titularidad de la mercadería: 

Propia: para el traslado de mercadería propia a un receptor determinado. 

Producto por contrato de maquila: para el traslado de mercadería cuando se posee un contrato de maquila o de depósito de maquila, cuando el productor agropecuario se obligue a suministrar, al procesador o industrial, materia prima con el derecho de participar sobre él o los productos finales resultantes. Tercero por servicio de fasón: sujeto que adquiere la mercadería, la manda a procesar a una planta de terceros (mediante un sistema de fasón). 

# 11. Manejo transaccional 

Si no se obtiene respuesta luego de la invocación de un método, puede haber ocurrido un error de comunicación (corte de conexión, timeout, etc.) De ser así puede ocurrir que el request no llegue a los servidores de AFIP o que llegue y se emita una respuesta, pero la misma no llegue al cliente. Si se invoca a un método para solicitar la Generación de un Remito y no se obtiene respuesta, puede volver a enviar el mismo remito con el mismo <idReq> o puede utilizar los métodos de consulta de Remito para verificar si se ha Generado/Emitido. Si se invocan otros métodos que implican cambios de datos en el remito y no se obtiene respuesta, deberá utilizarse los métodos de consultas previstos 

# 12. Dirección URL 

Este servicio se llama en entorno de homologación desde: <u>https://fwshomo.afp.gov.ar/wsremazucar/RemAzucarServicei</u> 

Para visualizar el WSDL en entorno de homologación: <u>https://fwshomo.afp.gov.ar/wsremazucar/RemAzucarService?wsdli</u> 

Este servicio se llama en entorno de producción desde: <u>https://serviciosjava.afp.gob.ar/wsremazucar/RemAzucarServici</u> <u><mark>e</mark></u> 

_Nota: el URL precedente es al cual se conectará la aplicación cliente, no es una URL para ser ingresado en un navegador Web._ 

# 13. Sitio de consulta y canal de atención 

Para consultas acerca de la arquitectura de Web Services, autenticación y autorización dirigirse a http://www.afip.gob.ar/ws 

10 

Las consultas sobre aspectos técnicos del WS deberán ser remitidas a la cuenta sri@afip.gob.ar. Para su mejor tratamiento, se solicita detallar en el asunto la denominación del WS y ambiente de que se trate (Producción y Homologación), como así también adjuntar request y response. Para consultas propias del negocio o normativas, contactarse mediante el sitio: https://serviciosweb.afip.gob.ar/consultas 

# 14. Errores Generales 

|Código de Error|Validación|Aplica a|
|---|---|---|
|3070|Operación no permitda|VIOLACION DE ACCESO A<br>OPERACIÓN|
|500|Error [nro. tcket]: si el<br>problema persiste<br>consulte con el<br>administrador o<br>reintente más tarde|Error general en la<br>aplicación|



# 15. Autenticación 

Para utilizar cualquiera de los métodos disponibles en el presente WS se deberá remitir la información obtenida del WS de Autenticación y Autorización (WSAA) resultante del proceso de autenticación, mediante el siguiente esquema: 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"xmlns:ser=“http:// ar.gob.afip.wsremazucar/RemAzucarService/”> <soapenv:Header/> <soapenv:Body> <...Request> <authRequest> <token>string</token> <sign>string</sign> <cuitRepresentada>long</cuitRepresentada> </authRequest> . 

. </...Request> </soapenv:Body> </soapenv:Envelope> 

<authRequest>esdeltipoAuthRequestType.Contienelainformaciónreferentealaautenticación 

|**Campo / Grupo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto<br>por el WSAA||String||
|sign|Signature<br>devuelta por el<br>WSAA||String||



11 

|cuitRepresentada|CUIT de la|Long|11|
|---|---|---|---|
||Contribuyente<br>representada<br>o emisora|||



Se validará en todos los casos que la CUIT solicitante se encuentre entre sus representados. El Token y el Sign remitidos deberán ser válidos y no estar vencidos. 

De no superarse algunas de las situaciones descriptas anteriormente retornará un error del tipo excepcional. 

Recordar que para poder consumir el WSAA es necesario obtener un certificado digital desde clave fiscal, y asociarlo al ws “Web Service de azúcar”. Al momento de solicitar un Ticket de Acceso por medio del WSAA tener en cuenta que debe enviar el tag service con el valor "wsremazucar". 

Para más información deberá redirigirse a los manuales www.afip.gob.ar/ws. 

# 16. Operaciones 

Se aplican los siguientes métodos: 

- Generar Remitos (generarRemito) 

- Emitir Remitos (emitirRemito) 

- Autorizar remito titular (autorizarRemitoTitular) 

- Confirmar recepción mercadería(confrmarRecepcionMercaderiai <u>)</u> 

- Modificar conductor(modifcarConductori ) 

- Informar contingencias (informarContingencia) 

- Consultar remitos (consultarRemito) 

- Consultar tipos de comprobante (ConsultarTiposComprobante) 

- Consulta tipos de Embalaje (consutlarTiposEmbalaje) 

- Consultar códigos de domicilio (consultarCodigosDomicilio) 

- Consultar Países (consultarPaises) 

- Consultar Puntos de Emisión (consultarPuntosEmision) 

- Consultar Tipos de estados (consultarTiposEstado) 

- Convalidar Emisor (convalidarEmision) 

- Consultar Unidades de medida (consultarUnidadesMedida) 

- Consultar remitos Rol emisor (consultarRemitosEmisor) 

- Consultar remitos Rol titular (consultarRemitosTitular) 

- Consultar Remitos Rol Receptor (consultarRemitosReceptor) 

- Consultar Tipos de Contingencia (consultarTiposContingencia) 

- Consultar Tipos de Titular(consultarTipostitular) 

- Consultar Estados Remito (consultarEstadosRemito) 

- Corregir Convalidación Rol Emisor (corregirConvalidacionEmisor) 

- Confirmar Exportación de Mercadería (confrmarExportacionMercaderiai ) 

- Consultar Redes Operativas de Trenes (consultarRedesOperativasTrenes) 

- Consultar Tipos de Mercadería (consultarTiposMercaderia) 

- Consultar Aduanas (consultarAduanas) 

- dummy (dummy) 

12 

### 1. generarRemito 

Mediante este método se podrán informar los datos necesarios para la generación de un remito nuevo. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se genera el remito según los datos informados. Si el Emisor no es el Titular de la Mercadería el remito quedará Pendiente de Autorizar por el Titular. Si el Emisor es el Titular y la mercadería se remite desde un depósito de un tercero el remito quedará Pendiente de Autorizar. Si el Emisor es Titular de la Mercadería y se remite desde un depósito propio el remito será Emitido. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la generación. 

Mensaje de Solicitud 

#### **Esquema** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0013-07.png)


#### **Donde:** 

##### <generarRemitoRequest>esdeltipo<GenerarRemitoRequestType> 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0013-10.png)


Contiene la información de autenticación y datos para la generación del Remito **.** 

13 

|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|authRequest|Contiene información referida a la<br>autenticación<br>i|**S**|AuthRequestType|**--**|
|idReqCliente|Número que utiliza el cliente para identificar de<br>manera única el pedido de generación del<br>remito, el mismo debe ser único por Punto de<br>Emisión. Su principal uso es evitar la<br>generación repetida ante un envío por error del<br>mismo comprobante.|**S**|IdReqSimpleType|**--**|
|remito|Contiene los datos necesarios para iniciar la<br>generación del Remito|**S**|RemitoBaseType|**--**|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <idReqCliente>?</idReqCliente> <remito> <!--Optional:--> <esEntregaMostrador>?</esEntregaMostrador> <puntoEmision>?</puntoEmision> <!--Optional:--> <cuitTitularMercaderia>?</cuitTitularMercaderia> <tipoTitularMercaderia>?</tipoTitularMercaderia> <!--Optional:--> <numeroMaquila>?</numeroMaquila> <!--Optional:--> <cuitAutorizadoRetirar>?</cuitAutorizadoRetirar> <receptor> <cuitPaisReceptor>?</cuitPaisReceptor> <!--YouhaveaCHOICEofthenext2itemsatthislevel--> <receptorNacional> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <codDomReceptor>?</codDomReceptor> </receptorNacional> <receptorExtranjero> <denominacionReceptor>?</denominacionReceptor> <domicilioReceptor>?</domicilioReceptor> <cuitDespachante>?</cuitDespachante> <codigoAduana>?</codigoAduana> <!--Optional:--> <numeroFactura>?</numeroFactura> </receptorExtranjero> </receptor> <!--Optional:--> <viaje> <fechaInicioViaje>?</fechaInicioViaje> <!--Optional:--> <kmDistancia>?</kmDistancia> <!--1ormorerepetitions:--> <tramo> 

14 

<!--YouhaveaCHOICEofthenext3itemsatthislevel--> <ferroviario> <redOperativa>?</redOperativa> <cuitOperador>?</cuitOperador> <numeroLocomotora>?</numeroLocomotora> </ferroviario> <automotor> <codPaisTransportista>?</codPaisTransportista> <!--YouhaveaCHOICEofthenext2itemsatthislevel--> <transporteNacional> <cuitTransportista>?</cuitTransportista> <cuitConductor>?</cuitConductor> </transporteNacional> <transporteExtranjero> <denomTransportista>?</denomTransportista> <idImpositivo>?</idImpositivo> <cedulaConductor>?</cedulaConductor> <nombreConductor>?</nombreConductor> <apellidoConductor>?</apellidoConductor> </transporteExtranjero> <dominioVehiculo>?</dominioVehiculo> <!--Optional:--> <dominioAcoplado>?</dominioAcoplado> </automotor> <ducto>?</ducto> </tramo> </viaje> <arrayMercaderias> <!--1ormorerepetitions:--> <mercaderia> <orden>?</orden> <anioZafra>?</anioZafra> <cantidad>?</cantidad> <tipoProducto>?</tipoProducto> <unidadMedida>?</unidadMedida> <tipoEmbalaje>?</tipoEmbalaje> </mercaderia> </arrayMercaderias> <!--Optional:--> <importeCot>?</importeCot> <!--Optional:--> <comentarios>?</comentarios> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

#### Mensaje de Respuesta 

#### **Esquema** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0015-03.png)


15 

<generarRemitoResponse>esdeltipo<GenerarRemitoResponseType>quecontieneelelementogenerarRemitoReturn del tipo RemitoReturnType 

|**Campo**|**Descripción**|**Oblig.**|**Tipo**|**Long**|
|---|---|---|---|---|
|generarRemitoReturn|Resultado de la solicitud|S|RemitoReturnType|**--**|



#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoResponse> <generarRemitoReturn> <resultado>?</resultado> <!--Optional:--> <remitoDatosAutorizacion> <!--Optional:--> <codigoRemito>?</codigoRemito> <!--Optional:--> <nroComprobante>?</nroComprobante> <idTipoComprobante>?</idTipoComprobante> <!--Optional:--> <codigoAutorizacion>?</codigoAutorizacion> <!--Optional:--> <fechaEmision>?</fechaEmision> <fechaVencimiento>?</fechaVencimiento> <estado>?</estado> </remitoDatosAutorizacion> <!--Optional:--> <arrayObservaciones> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayObservaciones> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> codigo>?</codigo> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </generarRemitoReturn> </rem:generarRemitoResponse> </soapenv:Body> </soapenv:Envelope> 

16 

#### **_Validaciones_** 

|||**Request**||
|---|---|---|---|
|**Campo /**<br>**concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|Mercadería|7100|La unidad de medida debe ser Kg.|Rechaza|
|Mercadería|7101|La unidad de medida debe ser Lt.|Rechaza|
|Mercadería|7102|El año no puede ser posterior al actual, ni<br>anterior a 10 años|Rechaza|
|Mercadería|7104|Solo se permite una sola combinación 'Año<br>zafra' - 'Tipo producto' - 'Tipo embalaje' por<br>mercadería de remito|Rechaza|
|Mercadería|7111|El año zafra informado no corresponde<br>con el año de la maquila|Rechaza|
|CUIT EMISOR|7000|La CUIT ingresada está limitada|Rechaza|
|CUIT EMISOR|7001|Registra problemas con el domicilio fiscal|Rechaza|
|CUIT EMISOR|7002|No posee declarada actvidad de<br>Elaboración de Azúcar|Rechaza|
|CUIT EMISOR|7006|No se encuentra Actvo en Ganancias/IVA o<br>Monotributo|Rechaza|
|CUIT EMISOR|7013|La CUIT ingresada no posee declarado<br>domicilio fiscal electrónico|Rechaza|
|CATEGORIA DEL<br>TITULAR|7015|Valor informado inválido|Rechaza|
|CUIT TITULAR|7000|La CUIT ingresada está limitada|Rechaza|
|CUIT TITULAR|7001|Registra problemas con el domicilio fiscal|Rechaza|
|CUIT TITULAR|7006|No se encuentra Actvo en Ganancias/IVA o<br>Monotributo|Rechaza|
|CUIT TITULAR|7013|La CUIT ingresada no posee declarado<br>domicilio fiscal electrónico|Rechaza|
|CUIT AUTORIZADO<br>(tpo ttular =<br>productor)|7000|La CUIT ingresada está limitada|Rechaza|
|CUIT AUTORIZADO<br>(tpo ttular =<br>productor)|7001|Registra problemas con el domicilio fiscal|Rechaza|



17 

|CUIT AUTORIZADO<br>(tpo ttular =<br>productor)|7013|La CUIT ingresada no posee declarado<br>domicilio fiscal electrónico|Rechaza|
|---|---|---|---|
|CUIT PAIS DESTINO|7015|Valor informado inválido|Rechaza|
|CUIT RECEPTOR|7000|La CUIT ingresada está limitada|Rechaza|
|CUIT RECEPTOR|7001|Registra problemas con el domicilio fiscal|Rechaza|
|CUIT RECEPTOR|7005|El receptor tene remitos electrónicos<br>emitdos con su CUIT, pendientes de<br>aceptación|Rechaza|
|CUIT RECEPTOR|7006|No se encuentra Actvo en Ganancias/IVA o<br>Monotributo|Rechaza|
|CUIT RECEPTOR|7013|La CUIT ingresada no posee declarado<br>domicilio fiscal electrónico|Rechaza|
|CUIT RECEPTOR|7014|Usted posee remitos electrónicos<br>pendientes de convalidación o "No<br>convalidados" con el receptor de la<br>mercadería|Rechaza|
|CUIT DESPACHANTE|7000|La CUIT ingresada está limitada|Rechaza|
|CUIT<br>TRANSPORTISTA<br>(mercado interno)|7000|La CUIT ingresada está limitada|Rechaza|
|CUIT<br>TRANSPORTISTA<br>(mercado interno)|7001|Registra problemas con el domicilio fiscal|Rechaza|
|CUIT<br>TRANSPORTISTA<br>(mercado interno)|7004|No posee declaradas actvidades válidas<br>para ser empresa transportsta|Rechaza|
|CUIT<br>TRANSPORTISTA<br>(mercado interno)|7013|La CUIT ingresada no posee declarado<br>domicilio fiscal electrónico|Rechaza|
|CUIT CHOFER<br>(mercado interno)|7000|La CUIT ingresada está limitada|Rechaza|
|PUNTO EMISION|7016|Punto de emisión inexistente o inválido|Rechaza|



18 

|DOMICILIO<br>RECEPTOR|7019|No se han encontrado datos del domicilio<br>del receptor|Rechaza|
|---|---|---|---|
|ID. REQUEST|151|El ID de request [id. Request] ya existe para<br>el punto de emisión [nro. punto emisión]|Rechaza|
|FECHA INICIO DE<br>VIAJE|140|La fecha de inicio del viaje no puede ser<br>anterior a hoy|Rechaza|
|FECHA INICIO DE<br>VIAJE|141|La fecha de inicio del viaje no puede ser<br>posterior a la fecha de entrega|Rechaza|
|EMISIÓN DEL<br>REMITO|120|Se encuentra otra transacción actva<br>operando sobre los datos informados|Rechaza|
|EMISIÓN DEL<br>REMITO|130|La fecha del comprobante no se<br>corresponde con la del próximo a autorizar|Rechaza|
|CÓDIGO DE<br>ADUANA|7015|Valor informado inválido|Rechaza|
|NÚMERO DE<br>MAQUILA|7008|El contrato ingresado no concuerda con un<br>contrato registrado en AFIP|Rechaza|



#### **_Ejemplos_** 

Ejemplo de request y response para un remito genérico 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:generarRemitoRequest> <authRequest> <token……</token> <sign>….</sign> <cuitRepresentada>20287531894</cuitRepresentada> </authRequest> <idReqCliente>434343333</idReqCliente> <remito> <esEntregaMostrador>N</esEntregaMostrador> <puntoEmision>1</puntoEmision> <cuitTitularMercaderia>20287531894</cuitTitularMercaderia> <tipoTitularMercaderia>1</tipoTitularMercaderia> <!--Optional:--> <numeroMaquila>23233323232</numeroMaquila> <cuitProductorContrato>20287531894</cuitProductorContrato> <cuitAutorizadoRetirar>20287531894</cuitAutorizadoRetirar> <receptor> <cuitPaisReceptor>55000002002</cuitPaisReceptor> <!--YouhaveaCHOICEofthenext2itemsatthislevel--> <receptorNacional> <cuitReceptor20111111112</cuitReceptor> <!--Optional:--> <codDomReceptor>1</codDomReceptor> </receptorNacional> </receptor> <!--Optional:--> 

19 

20 

<viaje> <fechaInicioViaje2019-11-27</fechaInicioViaje> <!--Optional:--> <kmDistancia>100</kmDistancia> <!--1ormorerepetitions:--> <tramo> <automotor> <codPaisTransportista>200</codPaisTransportista> <transporteNacional> <cuitTransportista>20222222223</cuitTransportista> <cuitConductor>20333333334</cuitConductor> </transporteNacional> <dominioVehiculo>AAAAAAA</dominioVehiculo> <dominioAcoplado>AAAAAAB</dominioAcoplado> </automotor> </tramo> </viaje> <arrayMercaderias> <!--1ormorerepetitions:--> <mercaderia> <anioZafra>2018</anioZafra> <cantidad>10</cantidad> <tipoProducto>1</tipoProducto> <unidadMedida>1</unidadMedida> <tipoEmbalaje>1</tipoEmbalaje> </mercaderia> </arrayMercaderias> <!--Optional:--> <importeCot>115.55</importeCot> <!--Optional:--> <comentarios>?</comentarios> </remito> </rem:generarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

Response retornado: <S:Envelopexmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Header> <infoxmlns="https://ar.gob.afip.wsremazucar/RemAzucarService/"> <ambiente>Testing-SS6-VersiónBETAsujetaamodificaciones</ambiente> <fecha>2019-11-2717:31:28</fecha> </info> </S:Header> <S:Body> <ns2:generarRemitoResponsexmlns:ns2="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <generarRemitoReturn> <resultado>A</resultado> <remitoDatosAutorizacion> <codigoRemito>8732</codigoRemito> <nroComprobante>69</nroComprobante> <idTipoComprobante>997</idTipoComprobante> <codigoAutorizacion>39484000071322</codigoAutorizacion> <fechaEmision>2019-11-27-03:00</fechaEmision> <fechaVencimiento>2019-12-01-03:00</fechaVencimiento> <estado>EMI</estado> </remitoDatosAutorizacion> </generarRemitoReturn> </ns2:generarRemitoResponse> </S:Body> </S:Envelope> 

21 

### 2. emitirRemito 

Mediante este método se podrán emitir Remitos que se encuentren en estado Pendiente de Emitir. 

Al momento de emitir se pueden actualizar los datos del viaje: Cuit del Transportista, Cuit del Conductor, datos del vehículo, fecha de inicio de viaje y cantidad de km. de distancia. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se emite el Remito solicitado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se realiza la emisión. 

#### **_Mensaje de Solicitud_** 

#### **Esquema** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0022-08.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0022-09.png)


#### Donde: 

**<emitirRemitoRequest>** esdeltipo **EmitirRemitoRequestType.** Contienelosdatosnecesariosparalaemisióndelremito. 

|**Campo/Grupo**|**Descripción**|**Oblig.**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|emitirRemito|Codigo de remito generado por AFIP,<br>que se quiere emitir|S|EmitirRemitoType|



22 

#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:emitirRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <emitirRemito> <codigoRemito>?</codigoRemito> <!--Optional:--> <transporte> <conductor> <!--YouhaveaCHOICEofthenext2itemsatthislevel--> <conductorNacional> <cuitConductor>?</cuitConductor> </conductorNacional> <conductorExtranjero> <cedulaConductor>?</cedulaConductor> <nombreConductor>?</nombreConductor> <apellidoConductor>?</apellidoConductor> </conductorExtranjero> </conductor> <dominioVehiculo>?</dominioVehiculo> <!--Optional:--> <dominioAcoplado>?</dominioAcoplado> </transporte> <!--Optional:--> <fechaInicioViaje>?</fechaInicioViaje> </emitirRemito> </rem:emitirRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 

Esquema 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0023-04.png)


<emitirRemitoResponse>esdeltipo<emitirRemitoResponseType>quecontieneelelementoemitirRemitoReturn del tipo RemitoReturnType 

23 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0024-00.png)


#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:emitirRemitoResponse> <emitirRemitoReturn> <resultado>?</resultado> <!--Optional:--> <remitoDatosAutorizacion> <!--Optional:--> <codigoRemito>?</codigoRemito> <!--Optional:--> <nroComprobante>?</nroComprobante> <idTipoComprobante>?</idTipoComprobante> <!--Optional:--> <codigoAutorizacion>?</codigoAutorizacion> <!--Optional:--> <fechaEmision>?</fechaEmision> <fechaVencimiento>?</fechaVencimiento> <estado>?</estado> </remitoDatosAutorizacion> <!--Optional:--> <arrayObservaciones> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayObservaciones> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </emitirRemitoReturn> </rem:emitirRemitoResponse> </soapenv:Body> </soapenv:Envelope> 

24 

#### **_Validaciones_** 

|||**Request**||
|---|---|---|---|
|**Campo /**<br>**concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|FECHA INICIO DE<br>VIAJE|140|La fecha de inicio del viaje no puede ser<br>anterior a hoy|Rechaza|
|FECHA INICIO DE<br>VIAJE|141|La fecha de inicio del viaje no puede ser<br>posterior a la fecha de entrega|Rechaza|
|EMISIÓN DEL<br>REMITO|120|Se encuentra otra transacción actva<br>operando sobre los datos informados|Rechaza|
|EMISIÓN DEL<br>REMITO|130|La fecha del comprobante no se<br>corresponde con la del próximo a autorizar|Rechaza|
|CUIT CHOFER<br>(mercado interno)|7000|La CUIT ingresada está limitada|Rechaza|



**<autorizarRemitoTitularRequest>** esdeltipo **AutorizarRemitoTitularRequestType** 

### 3. autorizarRemitoTitular 

Mediante este método se puede Autorizar/Denegar la emisión de un remito que haya sido generado y se encuentre en estado “Pendiente de Autorizar por el Titular” (el dueño de la mercadería) o en estado “Pendiente de Autorizar por el Depositario” (quien tiene la mercadería en su depósito y no es quien emite el remito). 

Si el remito es Autorizado, queda Pendiente de Emisión por parte del Emisor del remito. De lo contrario quedará en estado Denegado, y ya no podrá ser modificado. 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, Si el estado informado indica autorizar queda pendiente de emitir. Si el estado informado indica denegar, el remito queda en ese estado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la autorización. 

#### **_Mensaje de Solicitud_** 

25 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0026-00.png)


Donde: 

##### **<autorizarRemitoTitularRequest>** esdeltipo **AutorizarRemitoTitularRequestType** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0026-03.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|authRequest|Contiene información referida<br>a la autenticación|S|AuthRequestType|**--**|
|autorizarRemitoTitular|Contiene los datos necesarios<br>para iniciar la autorización<br>del Remito|S|AutorizarRemitoTitularType|**--**|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoTitularRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <autorizarRemitoTitular> <codigoRemito>?</codigoRemito> <autorizar>?</autorizar> </autorizarRemitoTitular> </rem:autorizarRemitoTitularRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 

26 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0027-00.png)


<autorizarRemitoTitularResponse>esdeltipo<AutorizarRemitoTitularResponseType>quecontieneelelemento autorizarRemitoReturn del tipo AutorizarRemitoReturnType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0027-02.png)


#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:autorizarRemitoTitularResponse> <autorizarRemitoReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </autorizarRemitoReturn> </rem:autorizarRemitoTitularResponse> </soapenv:Body> </soapenv:Envelope> 

#### **_Validaciones_** 

4. confirmarRecepcionMercaderia 

Mediante este método el Receptor debe registrar la recepción del remito, indicando uno de tres posibles estados de recepción: 

<u>Importante: La recepción se podrá realizar para los remitos que se encuentren emitidos.</u> 

- aceptación de la totalidad de la mercadería del remito 

- aceptación de la mercadería en forma parcial 

27 

#### no aceptación (rechazo) 

Si se aceptan o se rechazan todos los ítems del remito, no es necesario enviar el array con el detalle de los ítems. 

Solamente cuando se realice una aceptación parcial del remito, se debe enviar la totalidad de los ítems con el detalle de las cantidades de mercadería aceptada. (Si de algún ítem no se recibe nada de lo remitido, la cantidad debe informarse en cero para ese ítem) 

Pueden producirse las siguientes situaciones: 

- Supera todas las validaciones, se registra la recepción y el remito queda en el estado indicado de Aceptación Total, Parcial o No Aceptado. 

- No supera alguna de las validaciones excluyentes, la operación no es aprobada y no se completa la actualización, el remito sigue en estado emitido con la recepción pendiente de ser registrada. 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0028-07.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0028-08.png)


Donde: 

<confirmarRecepcionMercaderiaRequest>esdeltipoConfirmarRecepcionMercaderiaRequestType 

|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la autenticación|S|AuthRequestType|
|codigoRemito|Codigo de remito|S|Long|
|arrayMercaderiaRecibida|Mercadería Recibida|N|MercaderiaOrdenCantidadType|
|**Campo / Grupo**|**Descripción**|**Oblig.**|**Tipo**|



28 

aceptaRecepcion Indicador si acepta recepción S SiNoSimpleType Observación Observación N Texto250SimpleType 

#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:confirmarRecepcionMercaderiaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codigoRemito>?</codigoRemito> <!--Optional:--> <arrayMercaderiaRecibida> <!--1ormorerepetitions:--> <mercaderia> <orden>?</orden> <cantidad>?</cantidad> </mercaderia> </arrayMercaderiaRecibida> <aceptaRecepcion>?</aceptaRecepcion> <!--Optional:--> <observacion>?</observacion> </rem:confirmarRecepcionMercaderiaRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 

|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S|ResultadoSimpleType|**--**|
|arrayErrores|Contiene los Errores<br>y su descripción|S|ArrayCodigoDescripcionStringType|**--**|
|arrayErroresFormato|Contiene errores de<br>Formato|S|ArrayCodigosDescripcionesStringType|**--**|



Response Completo 

29 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:confirmarExportacionMercaderiaResponse> <confirmarRecepcionMercaderiaReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> codigo>?</codigo> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </confirmarRecepcionMercaderiaReturn> </rem:confirmarExportacionMercaderiaResponse> </soapenv:Body> </soapenv:Envelope> 

#### Validaciones 

|||**Request**||
|---|---|---|---|
|**Campo /**<br>**concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|ACEPTACIÓN DE<br>RECEPCIÓN:<br>mercadería no<br>informada|1000|Debe informar este valor|Rechaza|
|ACEPTACIÓN DE<br>RECEPCIÓN: remito<br>sin existencias<br>(contngencia con<br>pérdida de<br>mercadería)|7106|No existe mercadería para recibir|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>INFORMADA|7107|El valor debe ser mayor a 0|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>INFORMADA|7108|El valor no debe superar [cantdad emitda]|Rechaza|
|MERCADERIA -><br>ORDEN|7015|Valor informado inválido|Rechaza|



30 

|7022<br>MERCADERIA ->|Valor informado repetdo|Rechaza|
|---|---|---|
|ORDEN|||



### 5. modificarConductor 

Este método permite la modificación de los datos relacionados al viaje por cambios imprevistos en el transportista, conductor o vehículo, que pueden presentarse tras la emisión del remito. Esta modificación podrá realizarse dentro de las 24hs desde la emisión del remito siempre que el mismo no haya sido ya recepcionado. 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0031-04.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0031-05.png)


Donde: 

<modificarConductorRequest>esdeltipomodificarConductorRequestType 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest<br>i|Contiene información referente a la<br>autenticación<br>i|S|AuthRequestType<br>i|
|modificarConductor|Datos a modificar del conductor|S|modificarConductorType|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:modificarConductorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <modificarConductor> <codRemito>?</codRemito> <conductor> <!--YouhaveaCHOICEofthenext2itemsatthislevel--> 

31 

<conductorNacional> <cuitConductor>?</cuitConductor> </conductorNacional> <conductorExtranjero> <cedulaConductor>?</cedulaConductor> <nombreConductor>?</nombreConductor> <apellidoConductor>?</apellidoConductor> </conductorExtranjero> </conductor> <!--Optional:--> <dominioVehiculo>?</dominioVehiculo> <!--Optional:--> <dominioAcoplado>?</dominioAcoplado> </modificarConductor> </rem:modificarConductorRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 

|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S|ResultadoSimpleType|**--**|
|arrayObservaciones|Observaciones|S|ArrayCodigoDescripcionesType||
|arrayErrores|Contiene los Errores<br>y su descripción|S|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores de<br>Formato|S|ArrayCodigosDescripcionesStringType|**--**|



#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:modificarConductorResponse> <modificarConductorReturn> <resultado>?</resultado> <!--Optional:--> <arrayObservaciones> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayObservaciones> <!--Optional:--> 

32 

<arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </modificarConductorReturn> </rem:modificarConductorResponse> </soapenv:Body> </soapenv:Envelope> 

|||**_1.1.1.1.1_**<br>Validaciones||
|---|---|---|---|
|**Campo /**<br>**concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|CUIT CHOFER<br>(mercado interno)|7000|La CUIT ingresada está limitada|Rechaza|
|EL CONTRIBUYENTE|7023|Debe informar algún dato del chofer,|Rechaza|
|NO INGRESA DATOS||vehículo o acoplado||



### 6. informarContingencia 

Este método permite reportar una contingencia que impide el envío de la mercadería y realiza la anulación del remito. 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0033-05.png)


33 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0034-00.png)


#### Donde: 

#### **<informarContingenciaRequest>** esdeltipo **informarContingenciaRequestType** 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a<br>la autenticación|S|AuthRequestType|
|informarContigencia|Datos de la contingencia<br>sucedida|S|informarContingenciaType|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:informarContingenciaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <informarContingencia> <codigoRemito>?</codigoRemito> <tipoContingencia>?</tipoContingencia> <!--Optional:--> <arrayMercaderiaPerdida> <!--1ormorerepetitions:--> <mercaderia> <orden>?</orden> <cantidad>?</cantidad> </mercaderia> </arrayMercaderiaPerdida> <observaciones>?</observaciones> </informarContingencia> </rem:informarContingenciaRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0034-07.png)


34 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0035-00.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S|ResultadoSimpleType|**--**|
|arrayErrores|Contiene los Errores<br>y su descripción|S|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores de<br>Formato|S|ArrayCodigosDescripcionesStringType|**--**|



35 

Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:informarContingenciaResponse> <informarContingenciaReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </informarContingenciaReturn> </rem:informarContingenciaResponse> </soapenv:Body> </soapenv:Envelope> 

#### **_Validaciones_** 

|||**Request**||
|---|---|---|---|
|**Campo /**<br>**concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|MERCADERIA -><br>CANTIDAD<br>(rectficación de<br>contngencia)|7109|El valor no debe superar los [cantdad<br>perdida de mercadería]|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>(contngencia)|7110|El valor no debe superar los [cantdad<br>remanente de mercadería]|Rechaza|
|MERCADERIA -><br>ORDEN|7015|Valor informado inválido|Rechaza|
|MERCADERÍA NO<br>INFORMADA|7016|Debe informar la mercadería|Rechaza|
|MERCADERIA -><br>ORDEN|7022|Valor informado repetdo|Rechaza|



36 

### 7. consultarRemito 

Este método permite obtener los datos de un remito generado. La consulta se puede realizar por una de las tres maneras siguientes: 

- Por el código informado por AFIP al generar el remito (codRemito) 

- Por el número enviado por el cliente al generar el remito (idReq) dado un Punto de Emisión 

- Por los datos del comprobante emitido: CUIT del emisor, tipo de comprobante, punto de emisión y número de comprobante 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0037-05.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0037-06.png)


Donde: 

<consultarRemito>esdeltipoconsultarRemitoRequestType 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitoRequest> 

37 

<authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <!--Optional:--> <codRemito>?</codRemito> <!--Optional:--> <idReqCliente>?</idReqCliente> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <puntoEmision>?</puntoEmision> <!--Optional:--> <nroComprobante>?</nroComprobante> <!--Optional:--> <cuitEmisor>?</cuitEmisor> </rem:consultarRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 

|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Contiene<br>información<br>resultante de la<br>llamada|S|ResultadoSimpleType|**--**|
|Remito|Información de<br>remitos<br>encontrados|N|||
|arrayErrores|Contiene los Errores<br>y su descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores de<br>Formato|N|ArrayCodigosDescripcionesStringType|**--**|



#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitoResponse> <consultarRemitoReturn> <resultado>?</resultado> <!--Optional:--> <remito> <codRemito>?</codRemito> <!--Optional:--> 

38 

<idRequest>?</idRequest> <estado>?</estado> <cuitEmisor>?</cuitEmisor> <!--Optional:--> <esEntregaMostrador>?</esEntregaMostrador> <puntoEmision>?</puntoEmision> <!--Optional:--> <cuitTitularMercaderia>?</cuitTitularMercaderia> <tipoTitularMercaderia>?</tipoTitularMercaderia> <!--Optional:--> <numeroMaquila>?</numeroMaquila> <!--Optional:--> <cuitProductorContrato>?</cuitProductorContrato> <!--Optional:--> <cuitAutorizadoRetirar>?</cuitAutorizadoRetirar> <receptor> <cuitPaisReceptor>?</cuitPaisReceptor> <!--You have a CHOICE of the next 2 items at this level--> <receptorNacional> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <codDomReceptor>?</codDomReceptor> </receptorNacional> <receptorExtranjero> <denominacionReceptor>?</denominacionReceptor> <domicilioReceptor>?</domicilioReceptor> <cuitDespachante>?</cuitDespachante> <codigoAduana>?</codigoAduana> <!--Optional:--> <numeroFactura>?</numeroFactura> </receptorExtranjero> </receptor> <!--Optional:--> <viaje> <fechaInicioViaje>?</fechaInicioViaje> <!--Optional:--> <kmDistancia>?</kmDistancia> <!--1 or more repetitions:--> <tramo> <!--You have a CHOICE of the next 3 items at this level--> <ferroviario> <redOperativa>?</redOperativa> <cuitOperador>?</cuitOperador> <numeroLocomotora>?</numeroLocomotora> </ferroviario> <automotor> <codPaisTransportista>?</codPaisTransportista> <!--You have a CHOICE of the next 2 items at this level--> <transporteNacional> <cuitTransportista>?</cuitTransportista> <cuitConductor>?</cuitConductor> </transporteNacional> <transporteExtranjero> <denomTransportista>?</denomTransportista> <idImpositivo>?</idImpositivo> <cedulaConductor>?</cedulaConductor> <nombreConductor>?</nombreConductor> <apellidoConductor>?</apellidoConductor> </transporteExtranjero> <dominioVehiculo>?</dominioVehiculo> <!--Optional:--> <dominioAcoplado>?</dominioAcoplado> </automotor> <ducto>?</ducto> </tramo> </viaje> < 

39 

<mercaderia> <!--Optional:--> <orden>?</orden> <anioZafra>?</anioZafra> <cantidadEnviada>?</cantidadEnviada> <!--Optional:--> <cantidadRecibida>?</cantidadRecibida> <!--Optional:--> <cantidadPerdida>?</cantidadPerdida> <tipoProducto>?</tipoProducto> <unidadMedida>?</unidadMedida> <tipoEmbalaje>?</tipoEmbalaje> </mercaderia> </arrayMercaderias> <!--Optional:--> <arrayContingencias> <!--1 or more repetitions:--> <contingencia> <tipoContingencia>?</tipoContingencia> <!--Zero or more repetitions:--> <arrayMercaderiaPerdida> <orden>?</orden> <cantidad>?</cantidad> </arrayMercaderiaPerdida> <observaciones>?</observaciones> </contingencia> </arrayContingencias> <!--Optional:--> <datosAutorizacion> <!--Optional:--> <nroComprobante>?</nroComprobante> <idTipoComprobante>?</idTipoComprobante> <!--Optional:--> <codigoAutorizacion>?</codigoAutorizacion> <!--Optional:--> <fechaEmision>?</fechaEmision> <fechaVencimiento>?</fechaVencimiento> </datosAutorizacion> <!--Optional:--> <importeCot>?</importeCot> <!--Optional:--> <comentarios>?</comentarios> </remito> <!--Optional:--> <arrayErrores> <!--Zero or more repetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1 or more repetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarRemitoReturn> </rem:consultarRemitoResponse> </soapenv:Body> </soapenv:Envelope> 

#### **_Validaciones_** 

40 

### 8. consultarTiposComprobante 

Este método permite obtener los códigos y la descripción para cada tipo de comprobante. 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0041-03.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0041-04.png)


Donde: 

#### **<ConsultarTiposComprobanteRequest>** esdeltipo **ConsultarTiposComprobanteRequestReq uestType** 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposComprobanteRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposComprobanteRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0041-11.png)


<!-- Start of picture text -->
Campo Descripción Obl  Tipo Long<br><!-- End of picture text -->

41 

|arrayTiposComprobante|Contiene<br>información<br>resultante de la<br>llamada|N|ArrayCodigoDescripcionesType|**--**|
|---|---|---|---|---|
|arrayErrores|Contiene<br>los<br>Errores<br>y<br>su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene<br>errores de<br>Formato|N|ArrayCodigosDescripcionesStringType|**--**|



#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposComprobanteResponse> <consultarTiposComprobanteReturn> <!--Optional:--> <arrayTiposComprobante> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayTiposComprobante> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarTiposComprobanteReturn> </rem:consultarTiposComprobanteResponse> </soapenv:Body> </soapenv:Envelope> 

### 9. consultarTiposEmbalaje 

Este método permite obtener los códigos y la descripción para cada tipo de embalaje. 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0042-06.png)


42 

43 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0044-00.png)


#### Donde: 

<consultarTiposEmbalajeRequest>esdeltipoConsultarCodigoDescripcionRequestType 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEmbalajeRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposEmbalajeRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0044-07.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0044-08.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0044-09.png)


<!-- Start of picture text -->
Campo Descripción Obl  Tipo Long<br>arrayCodigoDescripcion  Contiene N ArrayCodigoDescripcionesType --<br>información<br>resultante de la<br>llamada<br>arrayErroresFormato Contiene errores N ArrayCodigoDescripcionesType --<br>de Formato<br>arrayErrores Contiene N ArrayCodigoDescripcionesType --<br>los  Errores<br><!-- End of picture text -->

44 

y su descripción 

#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEmbalajeResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </codigoDescripcionReturn> </rem:consultarTiposEmbalajeResponse> </soapenv:Body> </soapenv:Envelope> 

### 10. consultarCodigosDomicilio 

Este método permite obtener los códigos para identificar los domicilios registrados ante esta Administración que posee la CUIT. 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0045-06.png)


45 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0046-00.png)


Donde: 

<ConsultarCodigosDomicilioRequest>esdeltipoConsultarCodigosDomicilioRequestType 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|cuitTitularDomicilio|Cuit del titular|S|CuitSimpleType|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarCodigosDomicilioRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <cuitTitularDomicilio>?</cuitTitularDomicilio> </rem:consultarCodigosDomicilioRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0046-07.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0046-08.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayDomicilios|Contiene<br>información<br>resultante de la<br>llamada|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene<br>los<br>Errores<br>y<br>su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|



46 

arrayErroresFormato Contiene errores N ArrayCodigoDescripcionesStringType **--** de Formato 

#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarCodigosDomicilioResponse> <consultarCodigosDomicilioReturn> <!--Optional:--> <arrayDomicilios> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayDomicilios> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarCodigosDomicilioReturn> </rem:consultarCodigosDomicilioResponse> </soapenv:Body> </soapenv:Envelope> 

### 11. consultarPaises 

Este método permite obtener los códigos y la descripción para todos los países indentificados por esta administración. 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0047-06.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0047-07.png)


47 

#### Donde: 

##### <consultarPaisesRequest>esdeltipoconsultarPaisesRequestType 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPaisesRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarPaisesRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0048-06.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0048-07.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayPaises|Contiene<br>información<br>resultante de la<br>llamada|N|ArrayPaisesType|**--**|
|arrayErrores|Contiene<br>los Errores<br>y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesStringType|**--**|



Response Completo 

48 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPaisesResponse> <consultarCodigosPaisReturn> <!--Optional:--> <arrayPaises> <!--1ormorerepetitions:--> <pais> <codigo>?</codigo> <cuit>?</cuit> <nombre>?</nombre> <tipoSujeto>?</tipoSujeto> </pais> </arrayPaises> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> codigo>?</codigo> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarCodigosPaisReturn> </rem:consultarPaisesResponse> </soapenv:Body> </soapenv:Envelope> 

#### **_Validaciones_** 

12. consultarPuntosEmision 

Este método permite obtener los Puntos de Emisión que posee la CUIT representada. 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0049-05.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0049-06.png)


Donde: 

<consultarPuntosEmisionRequest>esdeltipoConsultarPuntosEmisionRequestType 

49 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPuntosEmisionRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarPuntosEmisionRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 

|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayPuntosEmision|Contiene<br>información<br>resultante de la<br>llamada|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene<br>los Errores<br>y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesStringType|**--**|



#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarPuntosEmisionResponse> <consultarPuntosEmisionReturn> <!--Optional:--> <arrayPuntosEmision> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> 

50 

</codigoDescripcion> </arrayPuntosEmision> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarPuntosEmisionReturn> </rem:consultarPuntosEmisionResponse> </soapenv:Body> </soapenv:Envelope> 

### 13. consultarTiposEstado 

Este método permite obtener los códigos y la descripción de los estados posibles en los que puede estar un remito. 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0051-04.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0051-05.png)


Donde: 

<consultarTiposEstadoRequest>esdeltipoConsultarTiposEstadoRequestType 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### **Request Completo** 

51 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEstadoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposEstadoRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0052-02.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0052-03.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayTiposEstado|Contiene<br>información<br>resultante de la<br>llamada|N|ArrayCodigoDescripcionesStringType|**--**|
|arrayErrores|Contiene<br>los Errores<br>y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesStringType|**--**|



#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposEstadoResponse> <!--Optional:--> <consultarTiposEstadoReturn> <!--Optional:--> <arrayTiposEstado> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayTiposEstado> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> 

52 

</codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </consultarTiposEstadoReturn> </rem:consultarTiposEstadoResponse> </soapenv:Body> </soapenv:Envelope> 

### 14. convalidarEmisor 

Mediante este método el emisor puede convalidar remitos que se encuentren en estado Aceptado Parcialmente (ACP) y No aceptado (NAC). Tanto para el caso de Aceptado Parcialmente (ACP) como para el caso de No Aceptado (NAC), los remitos deberán ser convalidados por el emisor. Para el caso de que un remito sea No Convalidado (NCO), se podrá corregir su convalidación, con lo cual su estado posterior pasará a Convalidado (Ver Método: corregirConvalidacionEmisor). 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0053-04.png)


Donde: 

<convalidarEmisorRequest>esdeltipoconvalidarEmisorRequestType 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene<br>información<br>referente a la<br>autenticación|S|AuthRequestType|
|convalidaRechazoRecepto<br>r|Datos para la<br>convalidación del rechazo<br>del receptor|S|ConvalidaRechazoReceptorTyp<br>e|



53 

#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:convalidarEmisorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <convalidaRechazoReceptor> <codigoRemito>?</codigoRemito> <convalida>?</convalida> <!--Optional:--> <observaciones>?</observaciones> </convalidaRechazoReceptor> </rem:convalidarEmisorRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0054-03.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0054-04.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0054-05.png)


<!-- Start of picture text -->
Campo Descripción Obl  Tipo Long<br>Resultado Contiene S ResultadoSimpleType --<br>información<br>resultante de la<br>llamada<br>arrayErrores Contiene N ArrayCodigoDescripcionesType --<br>los Errores<br>y su<br>descripción<br>arrayErroresFormato Contiene errores N ArrayCodigoDescripcionesStringType --<br>de Formato<br><!-- End of picture text -->

#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:convalidarEmisorResponse> <convalidarEmisorReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> 

54 

<codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </convalidarEmisorReturn> </rem:convalidarEmisorResponse> </soapenv:Body> </soapenv:Envelope> 

### 15. consultarUnidadesMedida 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0055-03.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0055-04.png)


Donde: 

<consultartunidadesMedidaRequest>esdeltipoConsultartunidadesMedidaRequestType 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarUnidadesMedidaRequest> <authRequest> <token>?</token> 

55 

<sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarUnidadesMedidaRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0056-02.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0056-03.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayCodigoDescripcion|Contiene<br>información<br>resultante de la<br>llamada|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene<br>los Errores<br>y su<br>descripción|N|ArrayCodigoDescripcionesStringType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|



#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarUnidadesMedidaResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> 

56 

<codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </codigoDescripcionReturn> </rem:consultarUnidadesMedidaResponse> </soapenv:Body> </soapenv:Envelope> 

### 16. consultarTiposMercaderia 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0057-03.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0057-04.png)


Donde: 

<consultarTiposMercaderiaRequest>esdeltipoConsultarTiposMercaderiaRequestType 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposMercaderiaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposMercaderiaRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 

57 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0058-00.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0058-01.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayCodigoDescripcion|Contiene<br>información<br>resultante de la<br>llamada|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene<br>los<br>Errores<br>y<br>su<br>descripción|N|ArrayCodigoDescripcionesStringType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|



#### **Response Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposMercaderiaResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </codigoDescripcionReturn> </rem:consultarTiposMercaderiaResponse> </soapenv:Body> </soapenv:Envelope> 

58 

### 17. consultarRemitosEmisor 

Este método permite obtener los remitos generados en el rol de emisor de la CUIT autenticada. La consulta debe realizarse indicando un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Además la consulta puede especificar opcionalmente los filtros siguientes: 

- Tipo de Comprobante: 997 y 998 (Exp) 

- Estado de un remito: devolverá los remitos actualmente en ese estado. 

- Cuit titular de la mercadería. 

- Cuit del receptor del remito. 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n- ésima página repitiendo los mismos parámetros de búsqueda. 

De existir datos para los filtros especificados, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. 

La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método consultarRemito. 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0059-10.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0059-11.png)


Donde: 

#### **<consultarRemitosEmisorRequest>** esdeltipo **consultarRemitosEmisorRequestType** 

59 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Fechadesde|Fecha Desde|S|Date|
|FechaHasta|Fecha Hasta|S|Date|
|Estado|Estado|N|String|
|cuitTitular|Cuit Del titular|N|CuitSimpleType|
|Cuitreceptor|Cuit del Receptor|N|CuitSimpleType|
|tipoComprobante|Tipo del comprobante|N|Short|
|Numeropagina|Numero de Pagina|N|short|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosEmisorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <fechaDesde>?</fechaDesde> <fechaHasta>?</fechaHasta> <!--Optional:--> <estado>?</estado> <!--Optional:--> <cuitTitular>?</cuitTitular> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <numeroPagina>?</numeroPagina> </rem:consultarRemitosEmisorRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0060-04.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0060-05.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0060-06.png)


<!-- Start of picture text -->
Campo Descripción Obl  Tipo Long<br>Resultado Resultado S  ResultadoSimpleType --<br><!-- End of picture text -->

60 

|arrayErrores|Contiene<br>los Errores<br>y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|---|---|---|---|---|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesStringType|**--**|
|arrayRemitos|Remitos|N|ArrayItemsRemitoType|**--**|
|numeroPagina|Numero de<br>Pagina|S|Short|**--**|
|maxpaginas|Cantidad maxima<br>de paginas|S|Short|**--**|
|maxRegistros|Cantidad maxima<br>de registros|S|Long|**--**|



#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosEmisorResponse> <consultarRemitosEmisorReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> codigo>?</codigo> </codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayRemitos> <!--1ormorerepetitions:--> <remito> <codigoRemito>?</codigoRemito> <estadoRemito>?</estadoRemito> <puntoEmision>?</puntoEmision> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <cuitTitularMercaderia>?</cuitTitularMercaderia> <idTipoComprobante>?</idTipoComprobante> </remito> </arrayRemitos> <numeroPagina>?</numeroPagina> <maxPaginas>?</maxPaginas> <maxRegistros>?</maxRegistros> </consultarRemitosEmisorReturn> </rem:consultarRemitosEmisorResponse> </soapenv:Body> </soapenv:Envelope> 

61 

62 

#### **_Validaciones_** 

|**Campo /**<br>**concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|---|---|---|---|
|Fecha desde|7017|Si informa fecha desde también debe<br>informar fecha hasta|Rechaza|
|Fecha desde|7018|La fecha desde debe ser menor o igual a la<br>fecha hasta|Rechaza|
|Fecha desde/hasta|7019|La fecha desde debe ser, como máximo, 31<br>días menor a la fecha hasta|Rechaza|
|Fecha desde/hasta|7020|La fecha desde y hasta deben pertenecer al<br>mismo año|Rechaza|
|Dependiente del<br>parametro|7021|No se han encontrado remitos que<br>coincidan con los parámetros de búsqueda|Rechaza|



### 18. consultarRemitosTitular 

Este método permite obtener los datos de un remito generado por un titular. La consulta se puede realizar aplicando los siguientes filtros e indicando un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia: 

- Tipo de Comprobante: 997 y 998 (Exp) 

- Estado de un remito: devolverá los remitos actualmente en ese estado. 

- Cuit emisor del remito. 

- Cuit del receptor del remito. 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n- ésima página repitiendo los mismos parámetros de búsqueda. 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0063-10.png)


63 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0064-00.png)


Donde: 

<consultarRemitosTitularRequest>esdeltipoConsultarRemitosTitularRequestType 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Fechadesde|Fecha Desde|S|Date|
|FechaHasta|Fecha Hasta|S|Date|
|Estado|Estado del remito|N|String|
|cuitEmisor|Cuit Del emisor|N|CuitSimpleType|
|Cuitreceptor|Cuit del Receptor|N|CuitSimpleType|
|tipoComprobante|Tipo del comprobante|N|Short|
|Numeropagina|Numero de Pagina|N|short|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosTitularRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <fechaDesde>?</fechaDesde> <fechaHasta>?</fechaHasta> <!--Optional:--> <estado>?</estado> <!--Optional:--> <cuitEmisor>?</cuitEmisor> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <tipoComprobante>?</tipoComprobante> <!--Optional:--> <numeroPagina>?</numeroPagina> </rem:consultarRemitosTitularRequest> </soapenv:Body> </soapenv:Envelope> 

64 

#### **_Mensaje de Respuesta_** 

|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|Resultado|S|ResultadoSimpleType|**--**|
|arrayErrores|Contiene<br>los<br>Errores<br>y<br>su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesStringType|**--**|
|arrayRemitos|Remitos|N|ArrayItemsRemitoType|**--**|
|numeroPagina|Numero de<br>Pagina|S|Short|**--**|
|maxpaginas|Cantidad maxima<br>de paginas|S|Short|**--**|
|maxRegistros|Cantidad maxima<br>de registros|S|Long|**--**|



#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosTitularResponse> <consultarRemitosTitularReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> codigo>?</codigo> 

</codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> 

65 

</codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayRemitos> <!--1ormorerepetitions:--> <remito> <codigoRemito>?</codigoRemito> <estadoRemito>?</estadoRemito> <puntoEmision>?</puntoEmision> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <cuitTitularMercaderia>?</cuitTitularMercaderia> <idTipoComprobante>?</idTipoComprobante> </remito> </arrayRemitos> <numeroPagina>?</numeroPagina> <maxPaginas>?</maxPaginas> <maxRegistros>?</maxRegistros> </consultarRemitosTitularReturn> </rem:consultarRemitosTitularResponse> </soapenv:Body> </soapenv:Envelope> 

#### **_Validaciones_** 

|**Campo /**<br>**concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|---|---|---|---|
|Fecha desde|7017|Si informa fecha desde también debe<br>informar fecha hasta|Rechaza|
|Fecha desde|7018|La fecha desde debe ser menor o igual a la<br>fecha hasta|Rechaza|
|Fecha desde/hasta|7019|La fecha desde debe ser, como máximo, 31<br>días menor a la fecha hasta|Rechaza|
|Fecha desde/hasta|7020|La fecha desde y hasta deben pertenecer al<br>mismo año|Rechaza|
|Dependiente del<br>parámetro|7021|No se han encontrado remitos que<br>coincidan con los parámetros de búsqueda|Rechaza|



### 19. consultarRemitosReceptor 

Este método permite obtener los remitos generados donde la CUIT autenticada figura como Receptor del mismo. La consulta debe indicar el estado de la recepción por el cual se consulta: pendiente de registrar la recepción, aceptado totalmente, aceptado parcialmente o no aceptado. Además, la consulta puede especificar opcionalmente los filtros siguientes: 

- Cuit Emisor: permite filtrar por la CUIT del ciudadano que figure como emisor del remito. 

- Rango de fechas: permite indicar un rango de fechas dentro de un mismo año calendario y como máximo de 31 días de diferencia. Este dato sólo se toma para filtrar aquellos remitos ya recibidos (aceptados o rechazados) considerando la fecha de recepción informada. 

66 

- Número de Página: Este método devuelve hasta 2000 resultados por consulta (paginando la respuesta), en caso de haber más resultados y de desearlos se deberá solicitar la n- ésima página repitiendo los mismos parámetros de búsqueda. 

De existir datos para los filtros especificados, la consulta devolverá un arreglo con información de aquellos remitos que coincidan con los parámetros de la búsqueda con un máximo de 2000 coincidencias ordenados por orden de generación. De existir más remitos, deberá utilizarse el nro de página de la consulta, incrementándolo ascendentemente y manteniendo los mismos parámetros de la búsqueda. 

La información devuelta en el arreglo permitirá identificar a cada remito unívocamente. La cual servirá para consultar todos sus detalles mediante el método consultarRemito. 

#### **_a. Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0067-04.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0067-05.png)


#### Donde: 

<ConsultarRemitosReceptorRequest>esdeltipoConsultarRemitosReceptorRequestType 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Fechadesde|Fecha Desde|S|Date|
|Fechahasta|Fecha Hasta|S|Date|
|Estado|Estado|N|EstadoRemReceptorSimpleType|
|Cuitemisor|Cuit del emisor|N|CuitSimpleType|
|tipoComprobante|Tipo del comprobante|N|Short|
|Numeropagina|Numero de Pagina|N|short|



67 

#### **Request Completo** 

|<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/<br>envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"><br><<br><<br>soapenv:Header/><br>soapenv:Body><br><rem:consultarRemitosReceptorRequest><br><authRequest>|
|---|
|<<br><<br><<br>token>?</token><br>sign>?</sign><br>cuitRepresentada>?</cuitRepresentada><br><<br><<br><<br><<br>/authRequest><br>fechaDesde>?</fechaDesde><br>fechaHasta>?</fechaHasta><br>!--Optional:-->|
|<<br><<br><<br><<br><<br><<br>estado>?</estado><br>!--Optional:--><br>cuitEmisor>?</cuitEmisor><br>!--Optional:--><br>tipoComprobante>?</tipoComprobante><br>!--Optional:-->|
|<<br>numeroPagina>?</numeroPagina><br></rem:consultarRemitosReceptorRequest><br></soapenv:Body>|
|</soapenv:Envelope>|



#### **_Mensaje de Respuesta_** 

|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|resultado|Resultado|S|ResultadoSimpleType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesStringType|**--**|
|arrayRemitos|Remitos|N|ArrayItemsRemitoType|**--**|
|numeroPagina|Numero de<br>Pagina|S|Short|**--**|
|maxpaginas|Cantidad maxima<br>de paginas|S|Short|**--**|
|maxRegistros|Cantidad maxima<br>de registros|S|Long|**--**|



68 

Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRemitosReceptorResponse> <consultarRemitosReceptorReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayRemitos> <!--1ormorerepetitions:--> <remito> <codigoRemito>?</codigoRemito> <estadoRemito>?</estadoRemito> <puntoEmision>?</puntoEmision> <!--Optional:--> <cuitReceptor>?</cuitReceptor> <!--Optional:--> <cuitTitularMercaderia>?</cuitTitularMercaderia> <idTipoComprobante>?</idTipoComprobante> </remito> </arrayRemitos> <numeroPagina>?</numeroPagina> <maxPaginas>?</maxPaginas> <maxRegistros>?</maxRegistros> </consultarRemitosReceptorReturn> </rem:consultarRemitosReceptorResponse> </soapenv:Body> </soapenv:Envelope> 

#### **_Validaciones_** 

|**Campo /**<br>**concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|---|---|---|---|
|Fecha desde|7017|Si informa fecha desde también debe<br>informar fecha hasta|Rechaza|
|Fecha desde|7018|La fecha desde debe ser menor o igual a la<br>fecha hasta|Rechaza|
|Fecha desde/hasta|7019|La fecha desde debe ser, como máximo, 31<br>días menor a la fecha hasta|Rechaza|



69 

|Fecha desde/hasta|7020|La fecha desde y hasta deben pertenecer al<br>mismo año|Rechaza|
|---|---|---|---|
|Dependiente del|021<br>7|No se han encontrado remitos que|Rechaza|
|parametro||coincidan con los parámetros de búsqueda||



### 20. consultarTiposContingencia 

Este método permite obtener los códigos y la descripción para cada tipo de contingencia que puede reportar. 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0070-04.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0070-05.png)


#### Donde: 

<consultarTiposContingenciaRequest>esdeltipoConsultarTiposContingenciaRequestType 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposContingenciaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> </rem:consultarTiposContingenciaRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 

70 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0071-00.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayCodigoDescripcion|Resultado|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesStringType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|



#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposContingenciaResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </codigoDescripcionReturn> </rem:consultarTiposContingenciaResponse> </soapenv:Body> </soapenv:Envelope> 

71 

### 21. consultarTipostitular 

Este método permite obtener los códigos y la descripción para cada tipo de de titular posible para operar. 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0072-03.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0072-04.png)


#### Donde: 

<consultarTipostitularRequest>esdeltipoConsultarTipostitularRequestType 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> 

<soapenv:Header/> <soapenv:Body> 

<rem:consultarTiposTitularRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </rem:consultarTiposTitularRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0072-13.png)


72 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0073-00.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayCodigoDescripcion|Resultado|N|ArrayCodigoDescripcionesType|**--**|
|arrayErrores|Contiene<br>los<br>Errores<br>y<br>su<br>descripción|N|ArrayCodigoDescripcionesStringType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|



#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarTiposTitularResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </codigoDescripcionReturn> </rem:consultarTiposTitularResponse> </soapenv:Body> </soapenv:Envelope> 

### 22. consultarEstadosRemito 

Este método permite obtener los estados por los cuales pasó un remito generado. La consulta se puede realizar por el código del remito. 

73 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0074-01.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0074-02.png)


Donde: 

<consultarEstadosRemitoRequest>esdeltipoConsultarEstadosRemitoRequestType 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|codRemito|Codigo de remito a consultar|S|long|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarEstadosRemitoRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codRemito>?</codRemito> </rem:consultarEstadosRemitoRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0074-09.png)


<!-- Start of picture text -->
Campo Descripción Obl  Tipo Long<br>arrayEstadosRemito Resultado S ArrayHistorialRemitoType --<br>arrayErrores Contiene N ArrayCodigoDescripcionesStringType --<br>los  Errores<br><!-- End of picture text -->

74 

||y<br>su<br>descripción||||
|---|---|---|---|---|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesType|**--**|



#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarEstadosRemitoResponse> <consultarEstadosRemitoReturn> <arrayEstadosRemito> <!--Zeroormorerepetitions:--> <historialAcciones> <fecha>?</fecha> <estado>?</estado> <activo>?</activo> </historialAcciones> </arrayEstadosRemito> <!--Optional:--> < <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </consultarEstadosRemitoReturn> </rem:consultarEstadosRemitoResponse> </soapenv:Body> </soapenv:Envelope> 

### 23. corregirConvalidacionEmisor 

Para el caso de que un remito en estado No Convalidado (NCO), se podrá corregir su convalidación, con lo cual su estado posterior pasará a Convalidado. 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0075-06.png)


75 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0076-00.png)


Donde: 

<corregirConvalidacionEmisorRequest>esdeltipoCorregirConvalidacionEmisorRequestType 

|**Campo /**<br>**Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|
|Códigoremito|Codigo de remito a consultar|S|long|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:CorregirConvalidacionEmisorRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codRemito>?</codRemito> </rem:CorregirConvalidacionEmisorRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0076-07.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0076-08.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Resultado|N|ResultadoSimpleType|**--**|
|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesStringType|**--**|



Response Completo 

76 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0077-00.png)


<!-- Start of picture text -->
<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/<br>envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"><br><soapenv:Header/><br><soapenv:Body><br><rem:corregirConvalidacionEmisorResponse><br><convalidarEmisorReturn><br><resultado>?</resultado><br><!--Optional:--><br><arrayErrores><br><!--Zeroormorerepetitions:--><br><codigoDescripcion><br><codigo>?</codigo><br><descripcion>?</descripcion><br></codigoDescripcion><br></arrayErrores><br><!--Optional:--><br><arrayErroresFormato><br><!--1ormorerepetitions:--><br><codigoDescripcionString><br><codigo>?</codigo><br><descripcion>?</descripcion><br></codigoDescripcionString><br></arrayErroresFormato><br></convalidarEmisorReturn><br></rem:corregirConvalidacionEmisorResponse><br></soapenv:Body><br></soapenv:Envelope><br><!-- End of picture text -->

24. confirmarExportacionMercaderia Método similar a recepción de mercadería que solo puede ser utilizado cuando el receptor no es del país. Dicha confirmación solo puede realizarla el emisor. 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0077-03.png)


77 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0078-00.png)


#### Donde: 

<confirmarExportacionMercaderiaRequest>esdeltipoConfirmarExportacionMercaderiaRequestType 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|authRequest|Contiene información<br>referente a la autenticación|S|AuthRequestType|
|codRemito|Codigo de remito|S|Long|
|arraymercaderiaRecibida|Array de mercadeira recibida|N|mercaderiaOrdenCantidadType|
|AceptaRecepcion|Indicador si acepto|S|SiNoSimpleType|
|numeroDespacho|Número de despacho de<br>aduana|N|String16SimpleType|
|Observación|Observación|N|Texto250SimpleType|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:confirmarExportacionMercaderiaRequest> <authRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </authRequest> <codigoRemito>?</codigoRemito> <!--Optional:--> <arrayMercaderiaRecibida> <!--1ormorerepetitions:--> <mercaderia> <orden>?</orden> <cantidad>?</cantidad> </mercaderia> </arrayMercaderiaRecibida> <aceptaRecepcion>?</aceptaRecepcion> <!--Optional:--> <numeroDespacho>?</numeroDespacho> <!--Optional:--> <observacion>?</observacion> 

78 

</rem:confirmarExportacionMercaderiaRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0079-02.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0079-03.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|Resultado|Resultado|N|ResultadoSimpleType|**--**|
|arrayErrores|Contiene<br>los<br>Errores<br>y<br>su<br>descripción|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene errores<br>de Formato|N|ArrayCodigoDescripcionesStringType|**--**|



#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:confirmarExportacionMercaderiaResponse> <confirmarRecepcionMercaderiaReturn> <resultado>?</resultado> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> codigo>?</codigo> </codigoDescripcion> </arrayErrores> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> </confirmarRecepcionMercaderiaReturn> </rem:confirmarExportacionMercaderiaResponse> </soapenv:Body> </soapenv:Envelope> 

79 

#### **_Validaciones_** 

|||**Request**||
|---|---|---|---|
|**Campo /**<br>**concepto**|**Código**<br>**de**<br>**Error**|**Validación**|**No es superada**|
|ACEPTACIÓN DE<br>RECEPCIÓN:<br>mercadería no<br>informada|1000|Debe informar este valor|Rechaza|
|ACEPTACIÓN DE<br>RECEPCIÓN: remito<br>sin existencias<br>(contngencia con<br>pérdida de<br>mercadería)|7106|No existe mercadería para recibir|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>INFORMADA|7107|El valor debe ser mayor a 0|Rechaza|
|MERCADERIA -><br>CANTIDAD<br>INFORMADA|108<br>7|El valor no debe superar [cantdad emitda]|Rechaza|
|MERCADERIA -><br>ORDEN|7015|Valor informado inválido|Rechaza|
|MERCADERIA -><br>ORDEN|022<br>7|Valor informado repetdo|Rechaza|



### 25. consultarAduanas 

Permite consultar las aduanas registradas en esta administración federal. 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0080-05.png)


80 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0081-00.png)


#### Donde: 

#### **<consultarAduanasRequest>** esdeltipo **ConsultarAduanasRequestType** 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarAduanasRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </rem:consultarAduanasRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0081-07.png)


|**Campo**|**Descripción**|**Obl**|**Tipo**|**Long**|
|---|---|---|---|---|
|arrayCodigoDescripcion|Resultado|N|ArrayCodigoDescripcionesType|**--**|
|arrayErroresFormato|Contiene<br>errores de<br>Formato|N|ArrayCodigoDescripcionesStringType|**--**|



81 

|arrayErrores|Contiene los<br>Errores y su<br>descripción|N|ArrayCodigoDescripcionesType|
|---|---|---|---|



#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarAduanasResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> codigo>?</codigo> </codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </codigoDescripcionReturn> </rem:consultarAduanasResponse> </soapenv:Body> </soapenv:Envelope> 

### 26. consultarRedesOperativasTrenes 

Permite consultar las redes operativas de trenes. 

#### **_Mensaje de Solicitud_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0082-06.png)


82 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0083-00.png)


#### Donde: 

<consultarRedesOperativasTrenesRequest>esdeltipoConsultarRedesOperativasTrenesRequestType 

|**Campo /**|**Descripción**|**Oblig**|**Tipo**|
|---|---|---|---|
|**Grupo**||||
|authRequest|Contiene información referente a la<br>autenticación|S|AuthRequestType|



#### **Request Completo** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRedesOperativasTrenesRequest> <token>?</token> <sign>?</sign> <cuitRepresentada>?</cuitRepresentada> </rem:consultarRedesOperativasTrenesRequest> </soapenv:Body> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0083-07.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0083-08.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0083-09.png)


<!-- Start of picture text -->
Campo Descripción Obl  Tipo Long<br>arrayCodigoDescripcion  Resultado N  ArrayCodigoDescripcionesStringType  --<br><!-- End of picture text -->

83 

|arrayErroresFormato|Contiene<br>errores de<br>Formato|N|ArrayCodigoDescripcionesStringType<br>**--**|
|---|---|---|---|
|arrayErrores|Contiene<br>los<br>Errores<br>y<br>su<br>descripción|N|ArrayCodigoDescripcionesType<br>**--**|



#### Response Completo 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:rem="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <rem:consultarRedesOperativasTrenesResponse> <codigoDescripcionReturn> <!--Optional:--> <arrayCodigoDescripcion> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayCodigoDescripcion> <!--Optional:--> <arrayErroresFormato> <!--1ormorerepetitions:--> <codigoDescripcionString> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcionString> </arrayErroresFormato> <!--Optional:--> <arrayErrores> <!--Zeroormorerepetitions:--> <codigoDescripcion> <codigo>?</codigo> <descripcion>?</descripcion> </codigoDescripcion> </arrayErrores> </codigoDescripcionReturn> </rem:consultarRedesOperativasTrenesResponse> </soapenv:Body> </soapenv:Envelope> 

### 27. Dummy 

Permite verificar el funcionamiento del presente WS. 

#### **_Mensaje de Solicitud_** 

#### **Esquema** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"> <soapenv:Header/> <soapenv:Body/> </soapenv:Envelope> 

#### **_Mensaje de Respuesta_** 

84 

85 

Retorna el resultado de la verificación de los elementos principales de infraestructura del servicio. 

#### Esquema 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0086-02.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0086-03.png)


<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:tab="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <tab:dummyResponse> <return> <appserver>string</appserver> <authserver>string</authserver> <dbserver>string</dbserver> </return> </tab:dummyResponse> </soapenv:Body> </soapenv:Envelope> 

#### Donde: 

#### **<dummyResponse>** detallaelresultadodelavalidación,contienelossiguientescampos: 

#### **<dummyResponse>** 

|**Campo/Grupo**|**Detalle**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|appserver|Servidor de aplicaciones|S|string|
|authserver|Servidor de base de datos|S|string|
|dbserver|Servidor de autenticacion|S|string|



#### **_Ejemplos_** 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"> <soapenv:Header/> <soapenv:Body/> </soapenv:Envelope> 

<soapenv:Envelopexmlns:soapenv="http://schemas.xmlsoap.org/soap/ envelope/"xmlns:ser="http://ar.gob.afip.wsremazucar/RemAzucarService/"> <soapenv:Header/> <soapenv:Body> <ser:dummyResponse> <appserver>OK</appserver> <authserver>OK</authserver> <dbserver>OK</dbserver> </ser:dummyResponse> 

86 

</soapenv:Body> </soapenv:Envelope> 

# 17. Definición de tipos de datos a. Simple Types 

|**Type**|**Tipo de dato**<br>**primitivo**|Restricción|
|---|---|---|
|AutorizacionSimpleType|string|**A**= aprueba el remito.<br>**D**= deniega el remito**.**|
|CuitSimpleType|long|Longitud 11.|
|EstadoRecepcionSimpleType|string|**ACE**= remito aceptado totalmente (se acepta<br>toda la mercadería remitida)<br>**ACP**= remito aceptado parcialmente (se<br>acepta parte de la mercadería remitida)<br>**NAC**= remito no aceptado (no se acepta nada<br>de la mercadería remitida)|
|EstadoRemitoSimpleType|string|Puede tomar valores de 3 caracteres. Se<br>obtienen con la consulta de Tipos Estado<br>Remito|
|IdReqSimpleType|long|Valor mínimo permitido 1<br>Valor máx. permitido 999999999999999|
|CantidadSimpleType|decimal|<br>Valor mínimo permitido 0<br>Valor máx. permitido 999999.99|
|NumeroRemitoSimpleType|long|Puede tomar los valores comprendidos en el<br>intervalo desde 1 hasta 99999999|
|OrdenSimpleType|int|Valor mínimo permitido 1<br>Valor máx. permitido 9999|
|PuntoEmisionSimpleType|short|Puede tomar los valores comprendidos en el<br>intervalo desde 1 hasta 99999|
|ResultadoSimpleType|string|**A**: Aprobado,<br>**O**: Observado,<br>**R**: Rechazado|
|RolAutorizadorSimpleType|string|Roles posibles para un autorizador<br>**TIT**= Titular<br>**DEP**= Depositario|
|Texto250SimpleType|string|Texto hasta 250 caracteres.|
|String16SimpleType|string|Texto hasta 16 caracteres.|
|SiNoSimpleType|string|**S**: Si,<br>**N**: No|
|NumeroMaquilaSimpleType|int|Puede tomar los valores comprendidos en el<br>intervalo<br>desde<br>1<br>hasta<br>99999999999999999999|



# a. Complex Type 

### i. AuthRequestType 

Contiene la información referente a la autenticación 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0087-06.png)


|**Campo / Grupo**|**Descripción**|**Obl**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token<br>devuelto por el|S|string|--|



87 

||WSAA||||
|---|---|---|---|---|
|Sign|Signature<br>devuelta por el<br>WSAA|S|string|--|
|cuitRepresentada|CUIT del<br>Contribuyente<br>representado|S|CuitSimpleType|11|



### ii. EmitirRemitoType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0088-02.png)


|**Campo / Grupo**|**Descripción**|**Obl**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|codigoRemito||S|long|15|
|Transporte||N|TransporteType||
|fechaInicioViaje||N|Date||



iii. RemitoReturnType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0088-05.png)


|**Campo / Grupo**|**Descripción**|**Obl**|**Tipo**|
|---|---|---|---|
|Resultado||S|ResultadoSimpleType|
|remitoDatosAutorizacion||N|RemitoDatosAutorizacionType|
|arrayObservaciones||N|ArrayCodigoDescripcionesType|
|arrayErrores||N|ArrayCodigoDescripcionesType|
|arrayerroresFormato||N|ArraycodigosDescripcionesStringType|



88 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0089-00.png)


<!-- Start of picture text -->
iv. RemitoBaseType<br><!-- End of picture text -->

89 

### v. RemitoOutPutType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0090-01.png)


### vi. ReceptorComplexType 

90 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0091-00.png)


vii. ReceptorNacionalComplexType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0091-02.png)


viii. ReceptorExtranjeroComplexType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0091-04.png)


91 

### ix. ViajeType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0092-01.png)


x. TramoComplexType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0092-03.png)


### xi. ArrayMercaderiaAltaType 

92 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0093-00.png)


xii. FerroviarioType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0093-02.png)


xiii. AutomotorType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0093-04.png)


xiv. TransporteNacionalComplexType 

93 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0094-00.png)


xv. TransporteExtranjeroComplexType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0094-02.png)


xvi. ArrayPaisesType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0094-04.png)


xvii. PaisType 

94 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0095-00.png)


xviii. AutorizarRemitoTitularType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0095-02.png)


xix. AutorizarRemitoType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0095-04.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0095-05.png)


<!-- Start of picture text -->
xx. ArrayCodigoDescripcionesType<br><!-- End of picture text -->


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0095-06.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0095-07.png)


<!-- Start of picture text -->
xxi. ArrayCodigoDescripcionStringType<br><!-- End of picture text -->


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0095-08.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0095-09.png)


<!-- Start of picture text -->
xxii. ArrayCodigosDescripcionesStringType<br><!-- End of picture text -->


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0095-10.png)


95 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0096-00.png)


<!-- Start of picture text -->
xxiii. MercaderiaOrdenCantidadType<br>xxiv.ArrayItemsRemitoType<br><!-- End of picture text -->


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0096-01.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0096-02.png)


<!-- Start of picture text -->
xxv. ArrayHistorialRemitoType<br><!-- End of picture text -->


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0096-03.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0096-04.png)


<!-- Start of picture text -->
xxvi.modificarConductorType<br><!-- End of picture text -->


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0096-05.png)



![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0096-06.png)


<!-- Start of picture text -->
xxvii.ConductorRequestType<br><!-- End of picture text -->

96 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0097-00.png)


<!-- Start of picture text -->
xxviii.ConductorNacionalRequestType<br><!-- End of picture text -->


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0097-01.png)


<!-- Start of picture text -->
xxix.ConductorExtranjeroRequestType<br><!-- End of picture text -->

### xxx.ConvalidaRechazoReceptorType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0097-03.png)


### xxxi.informarContingenciaType 


![](images/remitoElecAzucar__Manual-DesarrolladorWSREMAZUCAR_v2_0_9.pdf-0097-05.png)


# 18. Anexo 

- a. Aclaraciones y Definiciones 

(1) No se especifica la longitud del atributo token y del atributo sign porque es variable y depende de la respuesta del WSAA. 

- (2) Formato para el tipo de dato _date_ es: AAAA-MM-DD, sin uso horario. 

97 

- (3) El separador de decimales es el punto “ **.** ” 

- (4) El método de redondeo a utilizar es Round Half Even. 

## b. Abreviaturas 

- (1) WSDL: Web Services Description Language. 

- (2) WS: WebServices. 

- (3) WSREMAZUCAR: Webservice para remitos de Azúcar 

98 

