---
source_pdf: WSLiquiGranos__manual-wslpg.pdf
pages: 321
---

> **Fuente original:** [WSLiquiGranos__manual-wslpg.pdf](../../assets/pdf/WSLiquiGranos__manual-wslpg.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.

# **Certificación y Liquidación de Granos** 

## **WEB SERVICE LpgService** 

**Versión 1.25** 

**25/09/2026** 

**Manual para el Desarrollador** 

###### Índice de contenidos 

|1 Introducción ................................................................................................................................. 8|
|---|
|1.1 Objetivo ................................................................................................................................ 8|
|1.2 Alcance ................................................................................................................................. 8|
|1.3 Datos de Prueba.................................................................................................................... 9<br>|
|1.4 Tratamiento de errores Excepcionales en el WS ................................................................ 10<br>|
|1.5 Tratamiento de errores en el WS por validaciones de formato........................................... 11|
|1.6 Tratamiento de errores en el WS por validaciones del negocio. ........................................ 11|
|1.7 Tratamiento de errores en el WS por problemas de infraestructura o datos inexistentes ... 12|
|1.8 Tratamiento de eventos ...................................................................................................... 12|
|1.9 Operatoria ........................................................................................................................... 13|
|1.9.1 Tratamiento del Punto de Emisión y Número de Orden. ............................................ 13|
|1.9.2 Autorizar Liquidación Primaria de Granos (liquidacionAutorizar) ............................ 14|
|1.9.3 Ajustar Liquidación Primaria de Granos (liquidacionAjustarUnificado) .................... 14|
|1.9.4 Anular una Liquidación Primaria de Granos (liquidacionAnular). ............................. 14|
|1.9.5 Casos de Uso .............................................................................................................. 15|
|1.10 Manejo transaccional ........................................................................................................ 16|
|2 Web Services de Negocio .......................................................................................................... 17|
|2.1 Sitio y Canal de Consulta ................................................................................................... 17|
|2.2 Dirección URL ................................................................................................................... 17|
|2.3 Autenticación ...................................................................................................................... 17|
|2.4 Operaciones ........................................................................................................................ 19<br>|
|2.4.1 Dummy ....................................................................................................................... 19|
|2.4.1.1 Mensaje de Solicitud ........................................................................................... 19|
|2.4.1.2 Mensaje de Respuesta ......................................................................................... 19|
|2.4.1.3 Ejemplo para “Dummy” ..................................................................................... 19|
|2.4.2 Autorizar Liquidación (liquidacionAutorizar) ............................................................ 20|
|2.4.2.1 Mensaje de Solicitud ........................................................................................... 20|
|2.4.2.2 Mensaje de Respuesta ......................................................................................... 22|
|<br>2.4.2.3 Validaciones del Negocio .................................................................................... 24|
|2.4.2.4 Ejemplos ............................................................................................................. 35|
|2.4.3 Ajustar Liquidación (liquidacionAjustarUnificado) ................................................... 54|
|2.4.3.1 Mensaje de Solicitud ........................................................................................... 54|
|2.4.3.2 Mensaje de Respuesta ......................................................................................... 57|
|2.4.3.3 Validaciones del Negocio .................................................................................... 60|
|2.4.3.4 Ejemplo ............................................................................................................... 63|
|2.4.4 Ajustar Contrato (liquidacionAjustarContrato) ........................................................... 74<br>|
|2.4.4.1 Mensaje de Solicitud ........................................................................................... 74|
|2.4.4.2 Mensaje de Respuesta ......................................................................................... 77|
|2.4.4.3 Validaciones del Negocio .................................................................................... 80|
|2.4.4.4 Ejemplo ............................................................................................................... 82|
|2.4.5 Asociar liquidaciones a un contrato (asociarLiquidacionAContrato) ......................... 89|
|2.4.5.1 Mensaje de Solicitud ........................................................................................... 89|
|<br>2.4.5.2 Mensaje de Respuesta ......................................................................................... 90|
|<br>2.4.5.3 Validaciones del Negocio .................................................................................... 93|
|2.4.5.4 Ejemplo ............................................................................................................... 93|
|2.4.6 Anular Liquidación (liquidacionAnular) .................................................................... 95|
|2.4.6.1 Mensaje de Solicitud ........................................................................................... 95|
|2.4.6.2 Mensaje de Respuesta ......................................................................................... 96|



2 

|2.4.6.3 Validaciones del Negocio .................................................................................... 98<br>|
|---|
|2.4.6.4 Ejemplo ............................................................................................................... 98|
|<br>2.4.7 Consultar una liquidación por Nº de orden (liquidacionXNroOrdenConsultar) ......... 99|
|2.4.7.1 Mensaje de Solicitud ........................................................................................... 99|
|<br>2.4.7.2 Mensaje de Respuesta ....................................................................................... 100|
|2.4.7.3 Validaciones del Negocio .................................................................................. 103|
|2.4.7.4 Ejemplo para “liquidacionXNroOrdenConsultar”............................................. 103<br>|
|2.4.8 Consulta una liquidación por COE (liquidacionXCoeConsultar) ............................. 105|
|2.4.8.1 Mensaje de Solicitud ......................................................................................... 105<br>|
|2.4.8.2 Mensaje de Respuesta ....................................................................................... 106|
|2.4.8.3 Validaciones del Negocio .................................................................................. 109|
|<br>2.4.8.4 Ejemplo para “liquidacionXCoeConsultar” ...................................................... 109|
|2.4.9 Consultar un ajuste por número de COE (ajusteXCoeConsultar) ............................. 111|
|2.4.9.1 Mensaje de Solicitud ......................................................................................... 111|
|2.4.9.2 Mensaje de Respuesta ....................................................................................... 112|
|2.4.9.3 Validaciones del Negocio .................................................................................. 115|
|2.4.9.4 Ejemplo ............................................................................................................. 116|
|2.4.10 Consultar un ajuste por número de contrato (ajustePorContratoConsultar) ........... 117|
|2.4.10.1 Mensaje de Solicitud ....................................................................................... 118|
|<br>2.4.10.2 Mensaje de Respuesta ..................................................................................... 118|
|<br>2.4.10.3 Validaciones del Negocio ................................................................................ 121|
|<br>2.4.10.4 Ejemplos ......................................................................................................... 121|
|<br>2.4.11 Consultar un ajuste por punto de emisión y número de orden|
|(ajusteXNroOrdenConsultar) ............................................................................................. 126|
|2.4.11.1 Mensaje de Solicitud ....................................................................................... 126|
|2.4.11.2 Mensaje de Respuesta ..................................................................................... 127|
|2.4.11.3 Validaciones del Negocio ................................................................................ 129|
|2.4.11.4 Ejemplo ........................................................................................................... 130|
|2.4.12 Consultar liquidaciones asociadas a un contrato (liquidacionPorContratoConsultar)|
|<br>. .......................................................................................................................................... 132|
|2.4.12.1 Mensaje de Solicitud ....................................................................................... 132|
|2.4.12.2 Mensaje de Respuesta ..................................................................................... 133|
|2.4.12.3 Validaciones del Negocio ................................................................................ 135|
|2.4.12.4 Ejemplo ........................................................................................................... 135|
|2.4.13 Consulta el último Nº de orden registrado (liquidacionUltimoNroOrdenConsultar)|
|. .......................................................................................................................................... 136|
|2.4.13.1 Mensaje de Solicitud ....................................................................................... 136|
|<br>2.4.13.2 Mensaje de Respuesta ..................................................................................... 136|
|2.4.13.3 Ejemplo para “liquidacionUltimoNroOrdenConsultar” .................................. 138|
|2.4.14 Consulta de Campañas disponibles (campaniasConsultar) ..................................... 139|
|2.4.14.1 Mensaje de Solicitud ....................................................................................... 139|
|<br>2.4.14.2 Mensaje de Respuesta ..................................................................................... 139|
|2.4.14.3 Ejemplo para “campaniasConsultar” .............................................................. 140|
|2.4.15 Consulta de tipos de Granos (tipoGranoConsultar) ................................................ 141|
|2.4.15.1 Mensaje de Solicitud ....................................................................................... 141|
|<br>2.4.15.2 Mensaje de Respuesta ..................................................................................... 142|
|<br>2.4.15.3 Ejemplo para “tipoGranoConsultar” ............................................................... 143|
|2.4.16 Consulta de Grados según Grano. (codigoGradoReferenciaConsultar) .................. 144|
|2.4.16.1 Mensaje de Solicitud ....................................................................................... 144|
|2.4.16.2 Mensaje de Respuesta ..................................................................................... 144|
|2.4.16.3 Ejemplo para “codigoGradoReferenciaConsultar” ......................................... 146|



3 

|2.4.17 Consulta de Grado y Valor según Grano Entregado.<br>|
|---|
|(codigoGradoEntregadoXTipoGranoConsultar) ................................................................ 147|
|<br>2.4.17.1 Mensaje de Solicitud ....................................................................................... 147|
|<br>2.4.17.2 Mensaje de Respuesta ..................................................................................... 147|
|2.4.17.3 Ejemplo para “codigoGradoEntregadoXTipoGranoConsultar” ...................... 149|
|2.4.18 Consulta de tipos de Certificados de Depósito. (tipoCertificadoDepositoConsultar)|
|. .......................................................................................................................................... 150|
|2.4.18.1 Mensaje de Solicitud ....................................................................................... 151<br>|
|2.4.18.2 Mensaje de Respuesta ..................................................................................... 151<br>|
|2.4.18.3 Ejemplo para “tipoCertificadoDepositoConsultar” ......................................... 152|
|2.4.19 Consulta de tipos de Deducciones. (tipoDeduccionConsultar) ............................... 153|
|2.4.19.1 Mensaje de Solicitud ....................................................................................... 153|
|2.4.19.2 Mensaje de Respuesta ..................................................................................... 154|
|<br>2.4.19.3 Ejemplo para “tipoDeduccionConsultar” ........................................................ 155|
|2.4.20 Consulta de tipos de Retenciones. (tipoRetencionConsultar) ................................. 156|
|2.4.20.1 Mensaje de Solicitud ....................................................................................... 156|
|2.4.20.2 Mensaje de Respuesta ..................................................................................... 156|
|2.4.20.3 Ejemplo para “tipoRetencionConsultar” ......................................................... 158|
|2.4.21 Consulta de Puertos habilitados. (puertoConsultar)................................................ 158|
|<br>2.4.21.1 Mensaje de Solicitud ....................................................................................... 158|
|<br>2.4.21.2 Mensaje de Respuesta ..................................................................................... 159|
|<br>2.4.21.3 Ejemplo para “puertoConsultar” ..................................................................... 160|
|<br>2.4.22 Consulta de Tipos de Actividad. (tipoActividadConsultar) .................................... 161|
|2.4.22.1 Mensaje de Solicitud ....................................................................................... 161|
|2.4.22.2 Mensaje de Respuesta ..................................................................................... 162|
|2.4.22.3 Ejemplo para “tipoActividadConsultar” ......................................................... 163|
|2.4.23 Consulta de Tipos de Actividades del emisor/representado.|
|(tipoActividadRepresentadoConsultar) .............................................................................. 164|
|2.4.23.1 Mensaje de Solicitud ....................................................................................... 164|
|2.4.23.2 Mensaje de Respuesta ..................................................................................... 164|
|2.4.23.3 Ejemplo para “tipoActividadRepresentadoConsultar” .................................... 166|
|2.4.24 Consulta las provincias habilitadas. (provinciasConsultar) .................................... 167|
|2.4.24.1 Mensaje de Solicitud ....................................................................................... 167|
|2.4.24.2 Mensaje de Respuesta ..................................................................................... 167|
|2.4.24.3 Ejemplo para “provinciaConsultar” ................................................................ 169|
|2.4.25 Consulta de localidades por provincia. (localidadXProvinciaConsultar) ............... 169|
|2.4.25.1 Mensaje de Solicitud ....................................................................................... 169|
|2.4.25.2 Mensaje de Respuesta ..................................................................................... 170|
|2.4.25.3 Ejemplo para “localidadesConsultar” ............................................................. 171|
|2.4.26 Consulta tipo de Operación por Actividad. (tipoOperacionXActividadConsultar)<br>|
|. .......................................................................................................................................... 172|
|2.4.26.1 Mensaje de Solicitud ....................................................................................... 172|
|2.4.26.2 Mensaje de Respuesta ..................................................................................... 173|
|<br>2.4.26.3 Ejemplo para “tipoOperacionXActividadConsultar” ...................................... 174|
|2.4.27 Autorizar Liquidación Secundaria (lsgAutorizar) ................................................... 175|
|<br>2.4.27.1 Mensaje de solicitud ....................................................................................... 175|
|2.4.27.2 Mensaje de respuesta ...................................................................................... 177|
|2.4.27.3 Validaciones .................................................................................................... 178|
|Ejemplo 1: Liquidación secundaria, donde no actúa corredor ...................................... 178|
|2.4.28 Consultar Liquidación Secundaria por COE (lsgConsultarXCoe) ......................... 180|
|2.4.28.1 Mensaje de solicitud ....................................................................................... 180|



4 

|2.4.28.2 Mensaje de respuesta ...................................................................................... 181<br>|
|---|
|2.4.28.3 Validaciones de negocio .................................................................................. 184|
|<br>2.4.28.4 Ejemplo ........................................................................................................... 184|
|2.4.29 Consultar una Liquidación Secundaria por N° de Orden (lsgConsultarXNroOrden)|
|. .......................................................................................................................................... 185|
|2.4.29.1 Mensaje de solicitud ....................................................................................... 186|
|2.4.29.2 Mensaje de respuesta ...................................................................................... 186|
|2.4.29.3 Validaciones de negocio .................................................................................. 186<br>|
|2.4.29.4 Ejemplo ........................................................................................................... 187<br>|
|2.4.30 Consultar el último número de orden registrado de una Liquidación Secundaria<br>|
|(lsgConsultarUltimoNroOrden) ......................................................................................... 188|
|2.4.30.1 Mensaje de solicitud ....................................................................................... 188|
|2.4.30.2 Mensaje de respuesta ...................................................................................... 188|
|<br>2.4.30.3 Ejemplo ........................................................................................................... 188|
|2.4.31 Anular Liquidación Secundaria (lsgAnular) ........................................................... 189|
|2.4.31.1 Mensaje de solicitud ....................................................................................... 189|
|2.4.31.2 Mensaje de respuesta ...................................................................................... 189|
|2.4.31.3 Validaciones de negocio .................................................................................. 189|
|2.4.31.4 Ejemplo 1: anulación de una LSG ................................................................. 189|
|2.4.31.5 Ejemplo 2: Anula liquidación previamente anulada ....................................... 190|
|2.4.32 Ajustar Liquidación Secundaria por Número de COE (lsgAjustarXCoe) .............. 191|
|<br>2.4.32.1 Mensaje de solicitud ....................................................................................... 191|
|<br>2.4.32.2 Mensaje de respuesta ...................................................................................... 193|
|2.4.32.3 Validaciones de negocio .................................................................................. 195|
|2.4.32.4 Ejemplo ........................................................................................................... 195|
|2.4.33 Ajustar Liquidación Secundaria por Contrato (lsgAjustarXContrato) .................... 197|
|2.4.33.1 Mensaje de solicitud ....................................................................................... 197|
|2.4.33.2 Mensaje de respuesta ...................................................................................... 199|
|2.4.33.3 Validaciones de negocio .................................................................................. 199|
|2.4.33.4 Ejemplo ........................................................................................................... 199|
|2.4.34 Asociar Liquidación Secundaria a un Contrato (lsgAsociarAContrato) ................. 202|
|2.4.34.1 Mensaje de solicitud ....................................................................................... 202|
|2.4.34.2 Mensaje de respuesta ...................................................................................... 202|
|2.4.34.3 Validaciones de negocio .................................................................................. 202|
|2.4.34.4 Ejemplo ........................................................................................................... 203|
|2.4.35 Consultar Liquidaciones Secundarias asociadas a un Contrato|
|(lsgConsultarXContrato) .................................................................................................... 204|
|<br>2.4.35.1 Mensaje de solicitud ....................................................................................... 204|
|2.4.35.2 Mensaje de respuesta ...................................................................................... 204|
|<br>2.4.35.3 Validaciones de negocio .................................................................................. 204|
|2.4.35.4 Ejemplo ........................................................................................................... 204|
|2.4.36 Autorizar Certificado de Granos (cgAutorizar) ...................................................... 205|
|2.4.36.1 Mensaje de solicitud ....................................................................................... 205|
|2.4.36.2 Mensaje de respuesta ...................................................................................... 208|
|2.4.36.3 Validaciones de negocio .................................................................................. 210|
|<br>2.4.36.4 Ejemplo ........................................................................................................... 215|
|<br>2.4.37 Buscar CTG a certificar (cgBuscarCtg) .................................................................. 217|
|<br>2.4.37.1 Mensaje de solicitud ....................................................................................... 217|
|<br>2.4.37.2 Mensaje de respuesta ...................................................................................... 218|
|2.4.37.3 Validaciones .................................................................................................... 219|
|2.4.37.4 Ejemplo ........................................................................................................... 220|



5 

|2.4.38 Buscar certificados con saldo disponible (cgBuscarCertConSaldoDisponible) ...... 221|
|---|
|2.4.38.1 Mensaje de solicitud ....................................................................................... 221|
|<br>2.4.38.2 Mensaje de respuesta ...................................................................................... 222|
|2.4.38.3 Validaciones .................................................................................................... 223|
|2.4.38.4 Ejemplo ........................................................................................................... 223|
|2.4.39 Consultar el último número de orden registrado de una certificación|
|(cgConsultarUltimoNroOrden) .......................................................................................... 224|
|2.4.39.1 Mensaje de solicitud ....................................................................................... 224|
|2.4.39.2 Mensaje de respuesta ...................................................................................... 224|
|2.4.39.3 Ejemplo ........................................................................................................... 224<br>|
|2.4.40 Solicitar anulación de certificado (cgSolicitarAnulacion) ...................................... 225<br>|
|2.4.40.1 Mensaje de solicitud ....................................................................................... 225|
|2.4.40.2 Mensaje de respuesta ...................................................................................... 225|
|2.4.40.3 Validaciones .................................................................................................... 226|
|2.4.40.4 Ejemplo ........................................................................................................... 227|
|2.4.41 Confirmar anulación de certificado (cgConfirmarAnulacion) ................................ 227|
|2.4.41.1 Mensaje de solicitud ....................................................................................... 227|
|2.4.41.2 Mensaje de respuesta ...................................................................................... 228|
|2.4.41.3 Validaciones .................................................................................................... 228|
|2.4.42 Consultar certificado por número de COE (cgConsultarXCoe) ............................. 228|
|2.4.42.1 Mensaje de solicitud ....................................................................................... 228|
|2.4.42.2 Mensaje de respuesta ...................................................................................... 228|
|2.4.42.3 Validaciones .................................................................................................... 232|
|2.4.42.4 Ejemplo ........................................................................................................... 232|
|2.4.43 Consultar certificado por número de orden (cgConsultarXNroOrden)................... 234|
|2.4.43.1 Mensaje de solicitud ....................................................................................... 234|
|2.4.43.2 Mensaje de respuesta ...................................................................................... 234|
|2.4.43.3 Ejemplo ........................................................................................................... 234|
|2.4.44 Informar Calidad de un Certificado (cgInformarCalidad) ...................................... 235|
|2.4.44.1 Mensaje de solicitud ....................................................................................... 235|
|2.4.44.2 Mensaje de respuesta ...................................................................................... 236|
|2.4.44.3 Validaciones .................................................................................................... 236|
|2.4.44.4 Ejemplo ........................................................................................................... 236|
|2.4.45 Autorizar Anticipo de una Liquidación Primaria (lpgAutorizarAnticipo) .............. 238|
|2.4.45.1 Mensaje de solicitud ....................................................................................... 238|
|2.4.45.2 Mensaje de respuesta ...................................................................................... 240|
|2.4.45.3 Validaciones .................................................................................................... 240|
|2.4.45.4 Ejemplo ........................................................................................................... 241|
|2.4.46 Cancelar el Anticipo de una Liquidación Primaria (lpgCancelarAnticipo) ............ 246|
|2.4.46.1 Mensaje de solicitud ....................................................................................... 246|
|2.4.46.2 Mensaje de respuesta ...................................................................................... 246|
|2.4.46.3 Validaciones .................................................................................................... 247|
|2.4.46.4 Ejemplo ........................................................................................................... 247|
|<br>2.4.47 Anular Liquidación por Contra Documento (lpgAnularContraDocumento) .......... 248|
|2.4.47.1 Mensaje de Solicitud ....................................................................................... 248|
|<br>2.4.47.2 Mensaje de Respuesta ..................................................................................... 249|
|2.4.47.3 Validaciones del Negocio ................................................................................ 249|
|3 Definición de tipos de datos ..................................................................................................... 250|
|3.1 Simple Types .................................................................................................................... 250|
|3.2 Complex Types (genéricos) .............................................................................................. 254|
|<br>4 Anexo ....................................................................................................................................... 311|



6 

|4.1 Histórico de Modificaciones ............................................................................................ 311|
|---|
|4.2 Aclaraciones y Definiciones ............................................................................................. 319|
|4.3 Abreviaturas ..................................................................................................................... 321|



7 

### **1 Introducción** 

#### **1.1 Objetivo** 

Brindar información necesaria para desarrollar un cliente del Web Services de Liquidación Primaria Electrónica de Granos. 

#### **1.2 Alcance** 

Comprende desde la definición del WSDL hasta las validaciones de negocio que realizará cada servicio. 

El presente WS permite llevar a cabo las siguientes operaciones: 

- Autorizar Liquidación Primaria de Granos para la obtención del Código de Operación Electrónico (COE). 

- Ajustar una Liquidación Primaria de Granos - COE. 

- Ajustar un Contrato. 

- Asociar una Liquidación Primaria de Granos original a un Contrato. 

- Anular una Liquidación Primaria de Granos con COE otorgado. 

- Autorizar Liquidación Secundaria de Granos para la obtención del COE. 

- Ajustar una Liquidación Secundaria de Granos. 

- Asociar una Liquidación Secundaria de Granos a un Contrato - COE. 

- Anular una Liquidación Secundaria de Granos con COE otorgado. 

- Autorizar un Certificado de Depósito de Granos. 

- Autorizar un Certificado de Retiro o Transferencia de Granos. 

- Autorizar un Certificado Preexistente de Granos. 

- Consultar: 

   - Liquidaciones autorizadas por COE. 

   - Liquidaciones autorizadas por punto de emisión y  número de orden. 

   - Ajustes autorizados por contrato. 

   - Ajustes autorizados por número de COE. 

   - Ajustes autorizados por punto de emisión y número de orden. 

   - Liquidaciones asociadas a un contrato. 

   - Identificador (número de orden) de la última liquidación autorizada. 

   - Campañas. 

   - Código de grado de referencia. 

   - Código y valor de grado entregado según el tipo de grano. 

   - Puertos habilitados. 

   - Universo de Actividades 

   - Actividades activas del liquidador. 

   - Provincias. 

   - Localidades según provincia. 

   - Tipo de Grano. 

   - Tipo de Certificados. 

   - Tipo de Deducciones. 

   - Tipo de Retenciones. 

   - Tipo de Operación según actividad. 

   - Liquidaciones 

   - Tipos de Titularidad de Granos. 

   - Modos de Certificación de Depósito. 

 dummy. 

Este documento debe complementarse con los documentos correspondientes al Servicio de Autenticación y Autorización (WSAA), al SERVICIO DE AUTENTICACION DE CONTRIBUYENTES DE AFIP y Resoluciones Generales que norman los proyectos pertinentes. 

8 

#### **1.3 Datos de Prueba** 

###### **Solicitud de datos de prueba para el ambiente de homologación** 

Dado que en el ambiente de homologación no se dispone de datos productivos, se debe solicitar la adecuación de la CUIT que actúa como emisora de la liquidación y/o certificado a la  cuenta  de  correo <u>wslpg@afip.gob.ar.  Adicionalmente,  dependiendo  del  método  y/o</u> documento que se trate, se deben enviar los siguientes datos: 

- Certificación, LPG y LSG: 

   - CUIT solicitante: 

- Para solicitar Contratos: 

   - Indicar si es para LPG o LSG 

   - CUIT solicitante: 

   - CUIT Vendedor: 

   - CUIT Comprador: 

   - CUIT corredor: (si correspondiere) 

   - Grano: 

Para  los  diferentes  roles  (excepto  para  el  que  liquida/certifica),  se  pueden  utilizar  las siguientes CUIT’s genéricas: 

###### Vendedor: 

|CUIT|RFOG|IVA/ Monotributo / Gan|
|---|---|---|
|23000000000|Activo RFOG|IVA y Gan|
|23000000019|NO Incluido / Excluido<br>de RFOG|IVA y Gan|
|23000000027|---|Monotributo|
|23000000035|---|Monotributo|
|33000000006|Activo RFOG|IVA Exento|



###### Comprador: 

|CUIT|IVA/Monotributo|RUOCA|
|---|---|---|
|27000000014|IVA|28 - Acondicionador|
|20400000000|IVA|40 – Exportador|



Corredor: 

|CUIT|IVA/ Monotributo|RUOCA|
|---|---|---|
|20200000006|IVA|36 - Corredor|



_Ejemplo_ : Asignación de los datos de prueba generados para certificado para cada elemento del request según documento solicitado: 

|Dato enviado|TAG a completar.|
|---|---|
|Carta de porte: 530306310|<nroCartaDePorte>530306310</nroCartaDePorte>|



9 

|CTG: 892|<nroCTG>892</nroCTG>|
|---|---|
|Especie: 23|<codGrano>23</codGrano>|
|Cosecha: 1314|<campania>1314</campania>|
|CUIT Solicitante/Depositante:<br>20111111112|<cuitDepositante>20111111112</cuitDepositante>|
|CUIT Destinatario/Depositario:<br>20xxxxxxxx3|CUIT Ingresante|



#### **1.4 Tratamiento de errores Excepcionales en el WS** 

Los errores excepcionales serán del tipo descriptivo y tendrán el siguiente tratamiento: 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> 

<S:Body> 

<ns2:Fault xmlns:ns2="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ns3="http://www.w3.org/2003/05/soap-envelope"> 

<faultcode>ns3: Receiver</faultcode> <faultstring>[wscommon_007] La firma no corresponde al token enviado.</faultstring> </ns2:Fault> </S:Body> </S:Envelope> 

_(ejemplo)_ 

donde: 

**<mark><faultstring></mark>** <mark>es del tipo string</mark> 

Describe al error que se generó al procesar la liquidación. Los errores excepcionales incluyen también errores de estructura (ej: tags sin cerrar, con nombres incorrectos). 

10 

#### **1.5 Tratamiento de errores en el WS por validaciones de formato.** 

El tratamiento de errores originados por validaciones de formato (definido en los diferentes tipos de datos) o desorden en los elementos del request, para todos los métodos, tendrá el siguiente esquema: 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> … <erroresFormato> <error> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </error> </erroresFormato> … </S:Body> </S:Envelope> 

Donde: 

**<erroresFormato>** es del tipo **<u>LpgArrErrorType</u>** que es un array de **<u><LpgCodigoDescripcionType></u>** 

Cabe aclarar que, de no superar alguna de las validaciones de formato, el WS devolverá erroresFormato y no continuará con las validaciones de negocio. 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> ... <erroresFormato> <error> <codigo>cvc-complex-type.2.4.a</codigo> <descripcion>Invalid content was found starting with element 'x'. One of '{x}' is expected.</descripcion> </error> </erroresFormato> ... </S:Body> </S:Envelope> 

#### **1.6 Tratamiento de errores en el WS por validaciones del negocio.** 

El tratamiento de errores originados por validaciones del negocio, para todos los métodos, tendrá el siguiente esquema: 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> 

11 

... <errores> <error> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </error> </errores> ... </S:Body> </S:Envelope> 

Donde: 

**<errores>** es del tipo **<u>LpgArrErrorType</u>** que es un array de **<LpgCodigoDescripcionType >** 

#### **1.7 Tratamiento de errores en el WS por problemas de infraestructura o datos inexistentes.** 

El tratamiento de errores originados por problemas de infraestructura o para los casos donde no se encuentren registros, para todos los métodos se informarán en el array <errores>. 

**<errores>** es del tipo **<u>LpgArrErrorType</u>** que es un array de **<u><LpgCodigoDescripcionType></u>** 

Los errores posibles son: 

|**Código de Error**|**Causa**|
|---|---|
|500|Error General de Aplicación|
|501|Error General de Aplicación|
|600|No existen datos en las bases de la<br>Administración según los parámetros de<br>búsqueda informados.|
|700|Error de sincronismo.|
|800|Servicio no disponible|



#### **1.8 Tratamiento de eventos.** 

Los eventos programados se informarán en respuesta a los diferentes métodos disponibles en el presente WS y tendrán el siguiente esquema: 

<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> ... <eventos> <evento> <codigo> **string** </codigo> <descripcion> **string** </descripcion> </evento> </eventos> ... </S:Body> 

12 

<mark></S:Envelope></mark> 

donde: 

**<eventos>** es del tipo **<u>LpgArrEventoType</u>** que es un array de **<u><LpgCodigoDescripcionType></u>** 

#### **1.9 Operatoria** 

##### **<mark>1.9.1 Tratamiento del Punto de Emisión y Número de Orden.</mark>** 

El Punto de Emisión <ptoEmision> y Número de Orden <nroOrden> identifica de forma única a una solicitud de COE autorizada. 

El punto de emisión permite que cada cliente del webservice, identifique los puestos por los que emitirá solicitudes de autorización. Estos pueden ser o no correlativos. 

El número de orden es un número secuencial ascendente en uno por CUIT y punto de emisión. 

Tanto el punto de emisión como el número de orden deben ser informados y administrados por cliente del webservices. Asimismo se recomienda llevar registro del punto de emisión y número de orden utilizado en cada requerimiento. 

Cuando se envía la primera liquidación a autorizar para un punto de emisión, por ejemplo el número 2, el número de orden deberá ser igual a 1. Si el requerimiento resulta autorizado, es decir que se otorga COE, cuando se envíe el próximo requerimiento se deberá enviar el valor 2 para número de orden y así sucesivamente… 3, 4, 5, 6, etc, siempre que se mantenga el mismo punto de emisión, en este caso el número 2. 

En el caso que se requiera enviar una solicitud desde otro punto de emisión, por ejemplo el número  4,  el  número  de  orden  deberá  ser  igual  a  1,  si  resulta  aprobado  el  próximo requerimiento el número de orden deberá ser igual a 2, el procedimiento es el mismo que el indicado en el párrafo precedente. 

En el caso que se envíe la solicitud con número de orden 2 y esta fuera rechazada, el número de orden a utilizar para el mismo punto de emisión en la próxima solicitud de autorización deberá ser el mismo (es decir el número 2) dado que la solicitud no fue autorizada. 

El  punto  de  emisión  más  el  número  de  orden  sirve  para  recuperar  los  datos  de  una liquidación. Por ejemplo: envió el requerimiento con punto de emisión 2 y número de orden 2 y al cliente no le llegó una respuesta, puede ser que el requerimiento: 

- esté autorizado. Los datos de la liquidación autorizada podrán ser consultados mediante 

- el método liquidacionXNroOrdenConsultar indicando en el requerimiento el punto de emisión más el número de orden indicado en la solicitud (en este caso punto de emisión 2  y número de orden 2) 

- no esté autorizado por no haber llegado la solicitud al servicio o por no haber cumplido con 

- alguna de las validaciones. Es este caso el método liquidacionXNroOrdenConsultar devolverá el error 600 por no existir una liquidación aprobado con ese punto de emisión y número de orden.  O bien, puede consultar el método liquidacionUltimoNroOrdenConsultar, indicando el punto  de  emisión  (en  este  caso  el  número  2)  el  cual  devolverá  el  valor  1,  dado  que  el requerimiento con punto de emisión 2 y número de orden 2 no fue aprobado. 

13 

El  contador  para  número  de  orden  por  punto  de  emisión,  es  el  mismo  para  el  método liquidacionAutorizar que para el método liquidacionAjustar. 

De enviarse un número de orden que no sea correlativo al último registrado para el punto de emisión indicado, la solicitud será rechazada bajo el código de  error 1508. 

Cabe aclarar que el número de punto de emisión y número de orden no le da validez fiscal a la liquidación. Solamente el número de COE indica que la liquidación fue aprobada y tiene validez fiscal. 

##### **1.9.2 Autorizar Liquidación Primaria de Granos (liquidacionAutorizar)** 

Se considera una liquidación autorizada cuando la misma se encuentra registrada y aprobada en las bases del organismo. La respuesta contendrá datos de la liquidación más  el COE otorgado, sin los array **<erroresFormato>** y **<errores>** . 

Se considera una liquidación rechazada cuando la misma presenta errores que impiden la autorización. Esto puede suceder ante errores que surgen por validaciones de formato,  de negocio o de aplicación. Ante esta situación la liquidación no queda registrada en las bases del organismo. 

Los errores de formato serán indicados mediante el array **<erroresFormato>** . Los errores de negocio o de aplicación se identificaran sobre el array **<errores>** . 

Siempre que existan errores en una liquidación, la respuesta del método estará compuesta solo por el array de **<erroresFormato>** o el array de **<errores>** . 

Cuando se identifican errores en la liquidación, esta es rechazada. Para continuar con el procesamiento se debe corregir el error y enviar nuevamente. 

Se recomienda utilizar el método **liquidacionUltimoNroOrdenConsultar** para obtener la última liquidación autorizada para un determinado punto de emisión. El número de orden de la próxima liquidación debe ser el número de orden que retorna el método + 1. 

##### **1.9.3 Ajustar Liquidación Primaria de Granos (liquidacionAjustarUnificado)** 

La operatoria de ajuste es la misma que la indicada para autorizar liquidación. En el ajuste se debe identificar el COE de la liquidación que se quiere ajustar más los datos propios del método de ajuste. 

##### **1.9.4 Anular una Liquidación Primaria de Granos (liquidacionAnular).** 

Se podrán obtener los siguientes resultados: 

A: Aprobado, se aprobó la anulación de la liquidación. 

R: Rechazado, el requerimiento presenta errores que impiden anular la liquidación indicada. Ejemplo: COE inexistente, COE generado por otra CUIT. 

Al igual que en el punto anterior los errores pueden originarse por errores de formato o errores de validaciones de negocio. Los errores de formato serán indicados en el array **<erroresFormato>** y los de negocio o aplicación mediante el array **<errores>.** 

14 

Al momento de anular una liquidación la misma debe estar activa (<estado> AC), una vez anulada el nuevo estado es anulada (<estado> AN). 

##### **<mark>1.9.5 Casos de Uso</mark>** 

Al momento de invocar al método de autorizar liquidación se debe tener identificado que rol cumple el contribuyente dentro de la operación, si es corredor o comprador. Dependiendo del rol, pueden darse las siguientes situaciones: 

- Liquida corredor, observar caso de uso “Liquida Corredor” 

- Liquida comprador: 

   - Con  propia  producción,  observar  caso  de  uso  “Liquida  Comprador propia producción” 

   - Sin propia producción con actuación de corredor, observar caso de uso “Liquida Comprador sin propia producción y con actuación de Corredor” 

   - ▪ Sin propia producción sin actuación de corredor, observar caso de uso “Liquida Comprador sin propia producción y sin actuación de Corredor” 

###### <u>Liquida Corredor</u> 

Si quien liquida es el corredor <liquidaCorredor> = “S”, informar de forma obligatoria los datos del corredor y del comprador. El corredor debe ser igual al representado (<auth><cuit>). 

El elemento <esLiquidacionPropia> puede no enviarse o enviarse en “N”. El elemento <actuaCorredor> puede no enviares o enviarse en “S”. 

###### <u>Liquida Comprador propia producción.</u> 

Si  liquida  el  comprador  <liquidaCorredor>  =  “N”,  informar  de  forma  obligatoria  si  es liquidación propia <esLiquidacionPropia> = “S”. El elemento <actuaCorredor> puede no enviarse o enviarse en “N”. El comprador debe ser igual al representado (<auth><cuit>). Los  datos  del  comprador  deben  ser  iguales  a  los  del  vendedor.  No  enviar  los  datos  del corredor. 

###### <u>Liquida Comprador sin propia producción y con actuación de Corredor</u> 

Si  liquida  el  comprador  <liquidaCorredor>  =  “N”,  informar  de  forma  obligatoria <esLiquidacionPropia>  =  “N”  y  <actuaCorredor> =  “S”.  El  comprador  debe  ser  igual  al representado  (<auth><cuit>),  distinto  al  vendedor.  Ingresar  de  forma  obligatoria  la comisión del corredor <comisionCorredor>. No enviar Ingresos Brutos correspondiente al corredor. 

###### <u>Liquida Comprador sin propia producción y sin actuación de Corredor</u> 

Si  liquida  el  comprador  <liquidaCorredor>  =  “N”,  informar  de  forma  obligatoria <esLiquidacionPropia> = “N” y <actuaCorredor > = “N”.  No enviar los datos del corredor. Los datos del vendedor deben ser distintos a los datos del comprador. 

Para todas las modalidades posibles de liquidación los datos del comprador y del vendedor son obligatorios. 

15 

###### Datos del Comprador: 

Los datos necesarios para identificar a un comprador son los siguientes: 

<cuitComprador> <nroActComprador> <nroIngBrutoComprador> 

Datos del Corredor: 

Los datos que identifican a un corredor son los siguientes: 

<cuitCorredor> <comisionCorredor> <nroIngBrutoCorredor> 

Datos del Vendedor: 

Los datos que identifican a un vendedor son los siguientes: 

<cuitVendedor> 

<nroIngBrutoVendedor> 

###### **Liquidación aceptada:** 

Se invoca la autorización de la solicitud. El resultado del requerimiento contendrá los datos de  la  autorización,  código  de  operación  electrónico  COE,  fecha  de  proceso,  importes correspondientes a la liquidación. 

###### **Liquidación con errores de negocio:** 

Se invoca la autorización de la solicitud. El resultado del requerimiento contendrá el detalle del error por el cual no se autorizó la liquidación y no se otorgó COE, mediante el array **<errores>** , no se obtendrá COE. 

###### **Liquidación con errores de formato:** 

Se invoca la autorización de la solicitud. El resultado del requerimiento contendrá el detalle del  o  los  errores  que  impidieron  la  autorización  de  la  liquidación,  mediante  el  array **<erroresFormato>** , no se obtendrá COE. 

#### **1.10 Manejo transaccional** 

Si  no  se  obtiene  respuesta  luego  de  la  invocación  de  un  método,  puede  haber  ocurrido  un error  de comunicación (corte de conexión, timeout, etc.) De ser así puede ocurrir que el  request no llegue a los servidores de AFIP o que llegue y se emita una respuesta pero la misma no llegue al cliente. 

Si se invoca el método liquidación autorizar y no se obtiene respuesta consultar cual fue la última liquidación informada y aprobada. La última liquidación se determina por medio del último número de orden registrado en las bases para un determinado punto de emisión. 

16 

### **2  Web Services de Negocio** 

### **2.1 Sitio y Canal de Consulta** 

Para  consultas  acerca  de  la  arquitctura  de  Web  Services,  autenticación  y  autorización dirigirse a http://www.afip.gob.ar/ws/. 

Las consultas sobre aspectos técnicos del WS deberán ser remitidas a la cuenta sri@afip.gob.ar. Para su mejor tratamiento, se solicita detallar en el asunto la denominación del WS y ambiente de que se trate (Producción y Homologación), como así también adjuntar request y response. 

#### **2.2 Dirección URL** 

Este servicio se llama en Testing desde: <u>https://fwshomo.afip.gov.ar/wslpg/LpgService</u> 

_Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web._ 

Para visualizar el WSDL en Testing: <u>https://fwshomo.afip.gov.ar/wslpg/LpgService?wsdl</u> 

Este servicio se llama en Producción desde: <u>https://serviciosjava.afip.gob.ar/wslpg/LpgService</u> _Nota: el URL precedente es al cual se conectará la aplicación cliente, no es un URL para ser ingresado en un navegador Web._ 

Para visualizar el WSDL en Producción: <u>https://serviciosjava.afip.gob.ar/wslpg/LpgService?wsdl</u> 

#### **2.3 Autenticación** 

Para utilizar cualquiera de los métodos disponibles en el presente WS se deberá remitir la información  obtenida  del  WSAA  resultante  del  proceso  de  autenticación,  mediante  el siguiente esquema: 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
...
<auth>
<token>string</token>
<sign>string </sign>
<cuit>LpgCuitType</cuit>
</auth>
...
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

17 

###### **<mark><auth></mark>** <mark>es del tipo</mark> **<mark>LpgAuthType.</mark>** <mark>Contiene información referente a la autenticación</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0018-01.png)


|**Campo /**<br>**Grupo **|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el<br>WSAA|S|string|--|
|sign|Signature devuelta por el<br>WSAA|S|string|--|
|cuit|CUIT de la contribuyente<br>emisora o representada de<br>la Liquidación Primaria de<br>Granos|S|LpgCuitType|11|



Se validará en todos los casos que la CUIT emisora se encuentre entre sus representados. El Token y el Sign remitidos deberán ser válidos y no estar vencidos. 

De no superarse algunas de las situaciones descriptas anteriormente retornará un error del <u>tipo excepcional.</u> 

18 

#### **2.4 Operaciones** 

##### **<mark>2.4.1 Dummy</mark>** 

Permite verificar el funcionamiento del presente WS. 

###### **2.4.1.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
<soapenv:Header/>
<soapenv:Body/>
</soapenv:Envelope>
```

###### **2.4.1.2 Mensaje de Respuesta** 

Retorna el resultado de la verificación de los elementos principales de infraestructura del servicio. 

###### **Esquema** 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:dummyResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<return>
<appserver>string</appserver>
<authserver>string</authserver>
<dbserver>string</dbserver>
</return>
</ns2:dummyResp>
</S:Body>
</S:Envelope>
```

Donde: 

###### **<mark><dummyResp></mark>** <mark>detalla el resultado de la validación, contiene los siguientes campos:</mark> 

###### **<dummyResp>** 

|**Campo/Grupo **|**Detalle**|**Obligatorio**|**Tipo **|
|---|---|---|---|
|appserver|Servidor de aplicaciones|S|string|
|authserver|Servidor de autenticación|S|string|
|observer|Servidor de base de datos|S|string|



###### **2.4.1.3 Ejemplo para “Dummy”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
<soapenv:Header/>
<soapenv:Body/>
</soapenv:Envelope>
```

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:dummyResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<return>
<appserver>OK</appserver>
<authserver>OK</authserver>
<dbserver>OK</dbserver>
```

19 

```
</return>
</ns2:dummyResp>
</S:Body>
</S:Envelope>
```

##### **<mark>2.4.2 Autorizar Liquidación (liquidacionAutorizar)</mark>** 

Mediante este método se podrá solicitar el código de operación electrónico (COE). 

###### **2.4.2.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liquidacionReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<liquidacion>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<numeroContrato>LpgNumeroContratoType</numeroContrato>
<cuitComprador>LpgCuitType</cuitComprador>
<cuitComprador>LpgCuitType</cuitComprador>
<nroActComprador>LpgActividadType</nroActComprador>
<nroIngBrutoComprador>LpgIbType</nroIngBrutoComprador>
<codTipoOperacion>LpgCodTipoOperacionType</codTipoOperacion>
<esLiquidacionPropia>LpgSiNoType</esLiquidacionPropia>
<esCanje>LpgEsCanjeType</esCanje>
<codPuerto>LpgCodPuertoType</codPuerto>
<desPuertoLocalidad>LpgDesPuertoLocalidadType</desPuertoLocalidad>
<codGrano>LpgCodigoGranoType</codGrano>
<pesoNetoSinCertificado>LpgPesoNetoType</pesoNetoSinCertificado>
<codLocalidadProcedenciaSinCertificado> LpgCodLocProcedenciaType
</codLocalidadProcedenciaSinCertificado>
<codProvProcedenciaSinCertificado> LpgCodProvProcedenciaType
</codProvProcedenciaSinCertificado>
<cuitVendedor>LpgCuitType</cuitVendedor>
<nroIngBrutoVendedor>LpgIbType</nroIngBrutoVendedor>
<actuaCorredor>LpgSiNoType</actuaCorredor>
<liquidaCorredor>LpgSiNoType</liquidaCorredor>
<cuitCorredor>LpgCuitType</cuitCorredor>
<comisionCorredor>LpgPorcType</comisionCorredor>
<nroIngBrutoCorredor>LpgIbType</nroIngBrutoCorredor>
<fechaPrecioOperacion>date</fechaPrecioOperacion>
<precioRefTn>LpgPrecioRefTnType</precioRefTn>
<codGradoRef>LpgGradoCodigoType</codGradoRef>
<codGradoEnt>LpgGradoCodigoType</codGradoEnt>
<valGradoEnt>LpgGradoValorType</valGradoEnt>
<factorEnt>LpgFactorEntType</factorEnt>
<precioFleteTn>LpgPrecioFleteTnType</precioFleteTn>
<contProteico>LpgContProteicoType</contProteico>
<alicIvaOperacion>LpgAlicuotaType</alicIvaOperacion>
<campaniaPPal>LpgCampaniaType</campaniaPPal>
<codLocalidadProcedencia>LpgCodLocProcedenciaType</codLocalidadProcedencia>
<codProvProcedencia>LpgCodProvProcedenciaType</codProvProcedencia>
<datosAdicionales>LpgDatosAdicionalesType</datosAdicionales>
<certificados>
<certificado>
<tipoCertificadoDeposito>LpgTipoCertificadoDepType</tipoCertificadoDeposito>
<nroCertificadoDeposito>LpgNroCertDepType </nroCertificadoDeposito>
<pesoNeto>LpgPesoNetoType</pesoNeto>
<codLocalidadProcedencia>LpgCodLocProcedenciaType </codLocalidadProcedencia>
<codProvProcedencia>LpgCodProvProcedenciaType </codProvProcedencia>
<campania>LpgCampaniaType</campania>
<fechaCierre>date</fechaCierre>
</certificado>
</certificados>
```

20 

```
<opcionales>
<opcional>
<codigo>string</codigo>
<descripcion>string</descripcion>
</opcional>
</opcionales>
</liquidacion>
<deducciones>
<!--1 or more repetitions:-->
<deduccion>
<codigoConcepto>LpgCodConceptoType</codigoConcepto>
<detalleAclaratorio>LpgDetalleDeduccionType </detalleAclaratorio>
<diasAlmacenaje>LpgDiasAlmacenajeType</diasAlmacenaje>
<precioPKGdiario>LpgPrecioKgDiarioType</precioPKGdiario>
<comisionGastosAdm>LpgComisionGastosAdmType</comisionGastosAdm>
<baseCalculo>LpgBaseCalculoType</baseCalculo>
<alicuotaIva>LpgAlicuotaType</alicuotaIva>
</deduccion>
</deducciones>
<retenciones>
<!--1 or more repetitions:-->
<retencion>
<codigoConcepto>LpgCodConceptoType</codigoConcepto>
<detalleAclaratorio>LpgDetalleRetencionType</detalleAclaratorio>
<baseCalculo>LpgBaseCalculoType</baseCalculo>
<alicuota>LpgAlicuotaType</alicuota>
<nroCertificadoRetencion>LpgNroCertRetType</nroCertificadoRetencion>
<fechaCertificadoRetencion>date</fechaCertificadoRetencion>
<importeCertificadoRetencion>LpgImporte_17_2_Type</importeCertificadoRetencion>
</retencion>
</retenciones>
<percepciones>
<!--1 or more repetitions:-->
<percepcion>
<descripcion>String_50_Type</descripcion>
<importeFinal> LpgImporte </importeFinal>
</percepcion>
</percepciones>
</wsl:liquidacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Donde: 

**<liquidacionReq>** es del tipo **<LpgLiqReqType>.** Contiene información referente a la liquidación a autorizar. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0021-03.png)


|**Campo /**<br>**Grupo **|**Descripción**|**Oblig**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Contiene información<br>referente a la autenticación|S|LpgAuthType|--|
|liquidacion|Contiene información<br>referente a la liquidación|S|LpgLiquidacionBaseType|--|
|deducciones|Contiene información<br>referente a las deducciones<br>de la liquidación.|N|LpgArrDeduccionType|--|



21 

|**Campo /**<br>**Grupo **|**Descripción**|**Oblig**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|retenciones|Contiene información<br>referente a las retenciones de<br>la liquidación|N|LpgArrRetencionType|--|
|percepciones|Información referente a las<br>percepciones.|N|LpgArrPercepcionType|–|



###### **2.4.2.2 Mensaje de Respuesta** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liquidacionResp>
<liqReturn>
<autorizacion>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<codTipoOperacion>LpgCodTipoOperacionType</codTipoOperacion>
<nroOpComercial> LpgNroOpComercialType </nroOpComercial>
<fechaLiquidacion>date</fechaLiquidacion>
<precioOperacion>LpgImporte_17_3_Type</precioOperacion>
<subTotal>LpgImporte_17_2_Type</subTotal>
<importeIva>LpgImporte_17_2_Type</importeIva>
<operacionConIva>LpgImporte_17_2_Type</operacionConIva>
<totalPesoNeto>LpgTotalPesoNetoType</totalPesoNeto>
<percepciones>
<percepcion>
<deduccion>
<descripcion>string</descripcion>
<baseCalculo>float</baseCalculo>
<alicuota>float</alicuota>
<importeFinal>LpgImporte_17_2_Type</importeFinal>
</deduccion>
<importeIva>LpgImporte_17_2_Type</importeIva>
<importeDeduccion>LpgImporte_17_2_Type </importeDeduccion>
</percepcion>
</percepciones>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>LpgCodConceptoType</codigoConcepto>
<detalleAclaratorio>LpgDetalleDeduccionType </detalleAclaratorio>
<diasAlmacenaje>LpgDiasAlmacenajeType </diasAlmacenaje>
<precioPKGdiario>LpgPrecioKgDiarioType </precioPKGdiario>
<comisionGastosAdm>LpgComisionGastosAdmType </comisionGastosAdm>
<baseCalculo>LpgBaseCalculoType</baseCalculo>
<alicuotaIva>LpgAlicuotaType</alicuotaIva>
</deduccion>
<importeIva>LpgImporte_17_2_Type</importeIva>
<importeDeduccion>LpgImporte_17_2_Type </importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>LpgImporte_17_2_Type</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>LpgCodConceptoType</codigoConcepto>
<detalleAclaratorio>LpgDetalleRetencionType </detalleAclaratorio>
<baseCalculo>LpgBaseCalculoType</baseCalculo>
<alicuota>LpgAlicuotaType</alicuota>
<nroCertificadoRetencion>LpgNroCertRetType</nroCertificadoRetencion>
<fechaCertificadoRetencion>date</fechaCertificadoRetencion>
<importeCertificadoRetencion>LpgImporte_17_2_Type
</importeCertificadoRetencion>
</retencion>
<importeRetencion>LpgImporte_17_2_Type </importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>LpgImporte_17_2_Type</totalRetencion>
<totalRetencionAfip>LpgImporte_17_2_Type</totalRetencionAfip>
```

22 

```
<totalOtrasRetenciones>LpgImporte_17_2_Type </totalOtrasRetenciones>
<totalNetoAPagar>LpgImporte_17_2_Type</totalNetoAPagar>
<totalIvaRg4310_18>LpgImporte_17_2_Type</totalIvaRg4310_18>
<totalPagoSegunCondicion>LpgImporte_17_2_Type</totalPagoSegunCondicion>
<coe>long</coe>
<coeAjustado>long</coeAjustado>
<numeroContrato>LpgNumeroContratoType</numeroContrato>
<estado>string</estado>
</autorizacion>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>string</codigo>
<descripcion>string</descripcion>
</evento>
</eventos>
</liqReturn>
</wsl:liquidacionResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0023-02.png)


<!-- Start of picture text -->
<liquidacionResp>  es del tipo  LpgLiqRespType<br>Campo  Descripción  Oblig Tipo  Long<br>Resultado del<br>liqReturn  S  LpgLiqReturnType  --<br>requerimiento<br><liqReturn>  es del tipo  LpgLiqReturnType.  Contiene todos los tags resultantes del<br>procesamiento.<br><!-- End of picture text -->


![](images/WSLiquiGranos__manual-wslpg.pdf-0023-03.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|autorizacion|Tag contenedor<br>de todos los<br>datos<br>necesarios para<br>identificar que<br>la liquidación<br>fue aceptada y<br>registrada.|N|LpgLiquidacionRespType|--|



23 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|errores|Errores<br>resultantes del<br>procesamiento<br>de la<br>liquidación.<br>Pueden ser<br>propios del<br>negocio o de<br>aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de<br>formato de la<br>liquidación.|N|LpgArrErrorType|--|
|eventos|Posibles<br>eventos a<br>futuro<br>notificados<br>mediante este<br>tag. Ej, bajada<br>de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.2.3 Validaciones del Negocio** 

###### **Validaciones Excluyentes** 

###### **<mark><liquidacion>…</liquidacion></mark>** 

24 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<codTipoOperacion><br><auth><cuit>|1000|El tipo de operación no se<br>corresponde con la actividad que<br>registra la CUITque liquida.|Rechaza|
|<codGradoRef>|1002|El código del grado de referencia<br>no es válido.<br>|Rechaza|
|<cuitComprador>|1004|El comprador no tiene Razón Social<br>asignada.|Rechaza|
|<cuitComprador>|1005|El comprador no tiene domicilio<br>asignado.|Rechaza|
|<codPuerto>|1007|Elpuerto ingresado no es válido.|Rechaza|
|<codGrano>|1008|El código de grano ingresado no es<br>válido. Ver método<br>tipoGranoConsultar.|Rechaza|
|<auth><cuit>|1013|La CUIT no se encuentra activa.|Rechaza|
|<precioRefTn>|1500|El precio de referencia de la<br>operación puede ser 0 solamente<br>cuando la liquidación sea propia<br>producción (<esLiquidacionPropia><br>“S”)|Rechaza|
|<contProteico>|1502|Se debe informar contidoproteico.<br>|Rechaza|
|<alicIvaOperacion>|1503|No se informó la alícuota de IVA de<br>la operación|Rechaza|
|<alicIvaOperacion>|1504|La alícuota de IVA informada no<br>corresponde con la situación fiscal<br>del vendedor|Rechaza|
|<ptoEmision><br><nroOrden>|1508|El nro de orden, no es consecutivo<br>al último utilizado para el punto de<br>emisión indicado.|Rechaza|
|<liquidación>|1509|Error algenerar el nro de COE.<br>|Rechaza|
|<fechaPrecioOperacion>|1512|La fecha fijación de la operación,<br>no puede ser anterior a tres año<br>desde la fecha deproceso.|Rechaza|
|<fechaPrecioOperacion>|1518|La fecha fijación de la operación,<br>no puede ser posterior a la fecha<br>deproceso.|Rechaza|
|<nroIngBrutoComprador><br><nroIngBrutoVendedor><br><nroIngBrutoCorredor>|1520|El número de Ingresos Brutos debe<br>ser único e irrepetible para cada<br>CUIT informada, excepto cuando<br>este sea 0(cero).|Rechaza|
|precioOperacion|1521|El precio por Kg. de la operacion<br>nopuede ser negativo.|Rechaza|
|<cuitVendedor><br><deduccion><alicuotaIva>|1522|Si el vendedor se encuentra<br>inscripto como MONOTRIBUTISTA<br>la alícuota de IVA de la deducción<br>debe ser igual al 21%.|Rechaza|
|<cuitVendedor><br><alicIvaOperacion>|1523|Si el vendedor se encuentra<br>inscripto como MONOTRIBUTISTA<br>la alícuota de IVA de la operación<br>no debe informarse, para el resto<br>de los casos es obligatorio<br>informarla.|Rechaza|
|totalNetoAPagar|1524|El importe neto a pagar no puede<br>ser negativo|Rechaza|
|<codLocalidadProcedencia><br><codProvProcedencia>|1525|La combinación entre Provincia y<br>Localidad es inválida.|Rechaza|



25 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<totalIvaRg4310_18>|1526|El importe IVA RG 4310/2018 no<br>puede ser negativo.|Rechaza|
|<totalPagoSegunCondicion>|1528|El importe total del Pago según<br>Condicion nopuede ser negativo|Rechaza|
|<codLocalidadProcedenciaSi<br>nCertificado><br><codProvProcedenciaSinCer<br>tificado>|1529|La combinación entre Provincia y<br>Localidad es inválida.|Rechaza|
|<liquidaCorredor><br><cuitCorredor>|1600|Si liquida corredor<br>(<liquidaCorredor> = “S”),<br>informar la CUIT del corredor.|Rechaza|
|<liquidaCorredor><br><cuitCorredor><br><auth><cuit>|1601|Si liquida corredor, CUIT corredor<br>debe ser igual al CUIT del<br>representado.|Rechaza|
|<liquidaCorredor><br><comisionCorredor>|1604|Si liquida corredor, debe informar<br>comisión del corredor.|Rechaza|
|<liquidaCorredor><br><nroIngBrutoCorredor>|1605|Si liquida corredor, debe informar<br>ingreso bruto del corredor.<br>|Rechaza|
|<liquidaCorredor><br><esLiquidacionPropia>|1607|Si liquida corredor,<br><esLiquidacionPropia> no informar<br>o informar en N.|Rechaza|
|<liquidaCorredor><br><actuaCorredor>|1608|Si liquida corredor,<br><actuaCorredor> no informar o<br>informar en S.|Rechaza|
|<esLiquidacionPropia><br><codTipoOperacion>|1609|Si liquida comprador y tipo de<br>operación es 01 – Compra Venta<br>de granos, informar si es<br>liquidación propia<br>(<esLiquidacionPropia>= “S”) o de<br>terceros (<esLiquidacionPropia>=<br>“N”).|Rechaza|
|<esLiquidacionPropia><br><actuaCorredor>|1610|Si liquida comprador y es propia<br>producción, <actuaCorredor> no<br>informar o informar en N.|Rechaza|
|<cuitComprador><br><auth><cuit>|1611|Si liquida comprador  la CUIT del<br>comprador debe ser igual a la<br>CUIT del representado.|Rechaza|
|<esLiquidacionPropia><br><cuitCorredor>|1612|Si liquida comprador y es propia<br>producción, no informar CUIT<br>corredor.|Rechaza|
|<esLiquidacionPropia><br><comisionCorredor>|1613|Si liquida comprador y es propia<br>producción, no informar comisión<br>corredor.|Rechaza|
|<esLiquidacionPropia><br><nroIngBrutoCorredor>|1614|Si liquida comprador y es propia<br>producción, no informar ingreso<br>bruto del corredor.|Rechaza|
|<esLiquidacionPropia><br><cuitComprador><br><cuitVendedor>|1615|Si liquida comprador y es propia<br>producción, la CUIT del comprador<br>debe ser igual a la del vendedor.|Rechaza|
|<esLiquidacionPropia><br><actuaCorredor>|1617|Si liquida comprador y no es<br>propia producción, informar si<br>actúa corredor. Si actúa corredor<br>enviar <actuaCorredor> en “S”, si<br>no actúa corredor enviar<br><actuaCorredor> en “N”.|Rechaza|



26 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<esLiquidacionPropia><br><actuaCorredor><br><cuitCorredor>|1618|Si liquida comprador, no es propia<br>producción y actúa corredor, debe<br>informar la CUIT del corredor.|Rechaza|
|<esLiquidacionPropia><br><actuaCorredor><br><comisionCorredor>|1622|Si liquida comprador, no es propia<br>producción y actúa corredor, debe<br>informar comisión del corredor.|Rechaza|
|<esLiquidacionPropia><br><actuaCorredor><br><nroIngBrutoCorredor>|1623|Si liquida comprador, no es propia<br>producción y actúa corredor, no<br>informar el ingreso bruto del<br>corredor.|Rechaza|
|<esLiquidacionPropia><br><actuaCorredor><br><cuitCorredor>|1624|Si liquida comprador, no es propia<br>producción y no actúa corredor, no<br>informar la CUIT del corredor.|Rechaza|
|<esLiquidacionPropia><br><actuaCorredor><br><comisionCorredor>|1625|Si liquida comprador, no es propia<br>producción y no actúa corredor, no<br>informar la comisión del corredor.|Rechaza|
|<esLiquidacionPropia><br><actuaCorredor><br><nroIngBrutoCorredor>|1626|Si liquida comprador, no es propia<br>producción y no actúa corredor, no<br>informar ingreso bruto del<br>corredor.|Rechaza|
|<codPuerto><br><desPuertoLocalidad>|1630|No puede ingresar datos que<br>identifiquen otro puerto si el<br>código no es 14 - Otros.<br>Solamente se puede informar<br><desPuertoLocalidad> si<br><codPuerto> es igual a 14|Rechaza|
|<codGradoEnt><br><factorEnt>|1631|No informó el código de grado<br>entregado o factor del grado<br>entregado. Se debe informar al<br>menos uno de ellos o ambos.|Rechaza|
|<codGrano><br><codGradoEnt><br><valGradoEnt>|1632|Valor del grado entregado<br>incorrecto. Ver método<br>codigoGradoEntregadoXTipoGrano<br>Consultar.|Rechaza|
|<codGrano><br><codGradoEnt><br><valGradoEnt>|1633|Si el grado entregado esta en el<br>rango de los fuera de grado,<br>informar <valGradoEnt>. Ver<br>método<br>codigoGradoEntregadoXTipoGrano<br>Consultar.|Rechaza|
|<codGradoEnt><br><valGradoEnt>|1634|Si informa valor de grado debe<br>informar código degrado|Rechaza|
|<codGradoEnt>|1635|Código del grado entregado<br>incorrecto. Ver método<br>codigoGradoEntregadoXTipoGrano<br>Consultar.|Rechaza|
|<campaniaPPal><br><certificado><br><campania>|1636|La campaña principal informada<br>debe ser igual a la campaña del<br>certificado, solamente cuando se<br>informa el certificado.|Rechaza|



27 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<liquidaCorredor><br><codTipoOperacion><br><esLiquidacionPropia>|1637|Si liquida comprador y tipo<br>operación es 02 - Consignación de<br>granos, la liquidación no puede ser<br>propia producción por lo tanto no<br>informar o informar en "N" el<br>elemento <esLiquidacionPropia>|Rechaza|
|<liquidaCorredor><br><codTipoOperacion><br><esLiquidacionPropia><br><esCanje>|1639|Si liquida comprador,  es<br>producción propia y tipo de<br>operación es 01 -  Compra Venta<br>de Granos, el elemento <esCanje><br>puede no enviarse o  enviarse en<br>“N”.|Rechaza|
|<liquidaCorredor><br><esCanje>|1641|Si liquida corredor el elemento<br><esCanje> debe informarse,<br>valores posible “T”, “P” y “N”.|Rechaza|
|<liquidaCorredor><br><codTipoOperacion><br><esLiquidacionPropia><br><esCanje>|1642|Si liquida comprador y tipo de<br>operación es 01- Compra Venta de<br>Granos y NO es propia producción<br>ó el tipo de operación es 02 –<br>Consignación de Granos,  el<br>elemento <esCanje> debe<br>informarse, valores posible “T”, “P”<br>y“N”.|Rechaza|
|<alicIvaOperacion>|1643|Si corresponde informar, los<br>valores posibles para<br><alicIvaOperacion> son 0, 10.5 o<br>21.|Rechaza|
|<pesoNetoSinCertificado>|1644|Solamente debe informarse<br>cuando no se envía el array de<br>certificados <certificados>. Si se<br>informa el certificado no enviar el<br>campo <pesoNetoSinCertificado>|Rechaza|
|<codLocalidadProcedenciaSi<br>nCertificado><br><codProvProcedenciaSinCer<br>tificado>|1646|Solamente debe informarse<br>cuando no se envía el array de<br>certificados <certificados>. Si se<br>informa el certificado no enviar los<br>campos<br><codLocalidadProcedenciaSinCertif<br>icado> y<br><codProvProcedenciaSinCertificado<br>>|Rechaza|
|<campaniaPPal><br><certificado><br><campania>|1517|La campaña principal<br><campaniaPPal> debe coincidir al<br>menos con una de las campañas<br>informadas en uno de los<br>certificados F1116 <certificado><br><campania>.|Rechaza|



28 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<nroContrato><br><cuitComprador><br><cuitVendedor><br><cuitCorredor><br><codGrano>|2100|El contrato informado debe estar<br>registrado bajo el régimen de<br>Registración de Contratos.  Los<br>datos informados en la liquidación<br>para cuitComprador, cuitVendedor,<br>cuitCorredor y codGrano deben<br>coincidir con los registrados para el<br>contrato indicado.|Rechaza|
|<nroContrato>|2103|Los kilos registrados en el contrato<br>no se corresponden con la suma<br>de los kilos liquidados, margen de<br>tolerancia más un 5%.|Rechaza|
|<nroContrato>|2105|No puede relacionar la liquidacion<br>con el contrato, porque el contrato<br>tiene un Ajuste activo.|Rechaza|
|<cuitComprador><br><cuitLiquida><br><cuitCorredor>|1423|Uno de los certificados deposito<br>electronicos no puede ser liquidado<br>por el cuit conectado.|Rechaza|
||4000|Error accediendo a SISA. Por favor,<br>reintente.|Rechaza|
||1850|La alícuota ingresada para la<br>retención de {0} no se<br>corresponde con la situación fiscal<br>del vendedor o del corredor.|Rechaza|
||4006|La CUIT ingresada no posee un<br>estado válido para emitir el<br>comprobante ó no se encuentra<br>inscripta en SISA.|Rechaza|
||4100|La CUIT emisor no posee una<br>categoría válida o no se encuentra<br>inscripta en SISA.|Rechaza|
||4102|La CUIT Depositante no posee una<br>categoría válida o no se encuentra<br>inscripta en SISA.|Rechaza|
||4103|La CUIT receptor no posee una<br>categoría válida o no se encuentra<br>inscripta en SISA.|Rechaza|



###### **Validaciones del Comprador** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<cuitComprador>|1102|El comprador presenta<br>inconvenientes en el Domicilio<br>Fiscal|Rechaza|
|<cuitComprador>|1104|El comprador debe tener una<br>CUIT asignada.|Rechaza|
|<cuitComprador>|1106|La actividad seleccionada no se<br>corresponde con la del<br>comprador|Rechaza|
|<cuitComprador>|1111|La CUIT del comprador es<br>inexistente o inactiva.|Rechaza|
|<nroActComprador>|1112|La actividad del comprador debe<br>ser distinta a Corredor|Rechaza|



29 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<cuitComprador>|4002|La CUIT COMPRADOR no posee<br>una categoría válida o no se<br>encuentra inscripta en SISA.|Rechaza|
|<cuitComprador>|4201|La CUIT Comprador no se<br>encuentra inscripta en SISA.|Rechaza|



###### **Validaciones del Vendedor** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<cuitVendedor>|1201|El vendedor es inexistente o se<br>encuentra inactivo, en el Sistema<br>Registral.|Rechaza|
|<cuitVendedor>|1202|El vendedor presenta<br>inconvenientes en el Domicilio<br>Fiscal.|Rechaza|
|<cuitVendedor>|1205|El vendedor debe tener una CUIT<br>asignada.|Rechaza|
|<cuitVendedor><br><codGrano>|1206|El productor no cuenta con<br>existencias para realizar la<br>liquidación degranos indicada|Rechaza|
|<cuitVendedor>|1207|Incumplimiento RG3342: La<br>CUIT del Vendedor ingresado no<br>cumplió con la RG 3342|Rechaza|
||4003|Falta información de SISA para el<br>vendedor.|Rechaza|
|<cuitVendedor>|4008|La CUIT VENDEDOR no posee<br>una categoría válida en SISA.|Rechaza|
|<cuitVendedor>|4200|La CUIT VENDEDOR no se<br>encuentra inscripta en SISA.|Rechaza|



###### **<u>Validaciones del Corredor</u>** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<cuitCorredor>|1303|El corredor debe tener una CUIT<br>asignada|Rechaza|
|<cuitCorredor>|1304|El corredor no esta registrado<br>como corredor o registra<br>inconvenientes(RUCA)|Rechaza|
|<nroIngBrutoCorredor>|1305|Si liquida corredor, el corredor<br>debe tener asignado el nro de<br>ingresos brutos.|Rechaza|
|<cuitCorredor><br><cuitComprador>|1307|La CUIT del corredor no puede<br>ser igual a la del comprador.|Rechaza|
|<cuitCorredor>|1309|Cuando liquida corredor, el<br>mismo, debe estar Activo en<br>RFOG.|Rechaza|
|<cuitCorredor>|1310|El corredor es inexistente o se<br>encuentra inactivo en el Sistema<br>Registral.|Rechaza|
||4001|La CUIT corredor no se<br>encuentra inscripta en SISA.|Rechaza|



30 

###### **Validaciones del Certificado** 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<tipoCertificadoDeposito>|1400|El tipo de certificado ingresado<br>no es válido. Ver método<br>tipoCertificadoDepositoConsultar|Rechaza|
|<nroCertificadoDeposito>|1401|El número ingresado no se<br>corresponde con un Certificado<br>de Depósito Intransferible (F<br>1116/A) y/o Retiro y<br>Transferencias de Granos<br>Certificados y No comercializados<br>(F 1116 RT)con CAC otorgado.|Rechaza|
|<tipoCertificadoDeposito><br><nroCertificadoDeposito>|1404|El certificado de depósito ya fue<br>liquidado anteriormente con otro<br>grano.|Rechaza|
|<codLocalidadProcedencia><br><codProvProcedencia>|1407|La combinación entre Provincia y<br>Localidad del certificado es<br>inválida.|Rechaza|
|<fechaCierre>|1408|La fecha de emisión debe ser<br>mayor o igual a la fecha de<br>otorgamiento del certificado de<br>depósito.|Rechaza|
|<fechaCierre>|1409|La fecha de emisión debe ser<br>menor o igual a la fecha de<br>vencimiento del certificado de<br>depósito.|Rechaza|
|<certificado>|1411|El certificado de depósito ya fue<br>liquidado anteriormente por otra<br>CUIT|Rechaza|
|<tipoCertificadoDeposito><br><nroCertificadoDeposito><br><codLocalidadProcedencia><br><codProvProcedencia>|1412|El certificado de depósito ya fue<br>liquidado anteriormente con otra<br>procedencia.|Rechaza|
|<tipoCertificadoDeposito><br><nroCertificadoDeposito><br><fechaCierre>|1413|El certificado de depósito ya fue<br>liquidado anteriormente con otra<br>fecha de cierre.|Rechaza|
|<tipoCertificadoDeposito><br><nroCertificadoDeposito><br><campania>|1414|El certificado de depósito ya fue<br>liquidado anteriormente con otra<br>campaña.|Rechaza|
|<campania>|1415|La campaña ingresada no<br>corresponde a las últimas diez<br>campañas. Ver método<br>campaniasConsultar.|Rechaza|
|<fechaCierre>|1417|La fecha ingresada para<br><fechaCierre> debe ser mayor o<br>igual a la fecha de inicio de la<br>campaña.|Rechaza|
|<tipoCertificadoDeposito><br><nroCertificadoDeposito>|1419|Igual tipo y número de<br>certificado no puede ingresarse<br>más de una vez en una misma<br>liquidación.|Rechaza|
|<fechaCierre>|1420|La fecha de emisión<br><fechaCierre> no debe ser<br>posterior a la fecha de<br>liquidación(fecha deproceso).|Rechaza|



31 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<pesoNetoTotalCertificado>|1647|En la solicitud de autorización de<br>COE (liquidación original) no<br>debe enviarse el elemento<br><pesoNetoTotalCertificado>|Rechaza|
|<tipoCertificadoDeposito>|1651|No se pueden enviar certificados<br>electrónicos y de papel en una<br>misma liquidación.|Rechaza|
||1719|El peso neto que se quiere<br>liquidar no puede superar el peso<br>neto total del certificado.|Rechaza|
||1720|El peso neto que se quiere<br>liquidar sumado a las<br>liquidaciones anteriores ya<br>realizadas no puede superar el<br>peso neto total del certificado.|Rechaza|
|<nroCertificadoDeposito>|1726|Uno de los certificados de<br>depósito es inexistente. COE:<br><nroCertificadoDeposito>|Rechaza|



###### **<mark><deducciones>…</deducciones></mark>** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<deduccion><br><codigoConcepto>|1700|El concepto informado es<br>inválido. Ver método<br>tipoDeduccionConsultar.|Rechaza|
|<codTipoOperacion><br><comisionGastosAdm>|1701|Informar comisionGastosAdm<br>solamente cuando el tipo de<br>operación es tipo 02 -<br>Consignación degranos|Rechaza|
|<deduccion><br><codigoConcepto><br><detalleAclaratorio>|1702|Si código de concepto es CO<br>“Comisión o Gastos<br>Administrativos”, informar detalle<br><detalleAclaratorio>.|Rechaza|
|<deduccion><br><codigoConcepto><br><detalleAclaratorio>|1704|Si código de concepto es AL<br>“Almacenaje”, informar detalle<br>aclaratorio <detalleAclaratorio>|Rechaza|
|<deduccion><br><codigoConcepto><br><baseCalculo>|1705|Si código de concepto es AL<br>“Almacenaje”, no Informar base<br>calculo <baseCalculo>|Rechaza|
|<deduccion><br><alicuotaIva>|1706|Alícuota inválida, valores posibles<br>0,21 o 10,5|Rechaza|
|<deduccion><br><codigoConcepto><br><diasAlmacenaje>|1707|Informar días de almacenaje solo<br>cuando es deducción del tipo<br>Almacenaje|Rechaza|
|<deduccion><br><codigoConcepto><br><precioPKGdiario>|1708|Informar Precio Kg. diario solo<br>cuando es deducción del tipo<br>Almacenaje|Rechaza|
|<deduccion><br><codigoConcepto><br><detalleAclaratorio>|1709|Cuando el tipo de deducción es<br>OD “Otras deducciones”,<br>informar detalle.|Rechaza|
|<deduccion><br><codigoConcepto><br><baseCalculo>|1710|Cuando el tipo de deducción es<br>OD “Otras deducciones”,<br>informar Base Calculo|Rechaza|



32 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<deduccion><br><codigoConcepto>|1711|Cuando el tipo de operación es<br>02 - Consignación de granos, se<br>deberá informar una deducción<br>con el concepto CO "Comisión o<br>Gastos Administrativos".  Para<br>tipo de operación 01 – Compra<br>Venta de Granos no corresponde<br>informar este tipo de deducción.|Rechaza|
|<deduccion><br><codigoConcepto>|1712|Se puede ingresar mas de una<br>deducción para el concepto OD -<br>"Otras Deducciones", para el<br>resto de los conceptos se debe<br>ingresar solo una deducción|Rechaza|
|<deduccion><br><codigoConcepto><br><alicuotaIva>|1713|Alicuota de IVA <alicuotaIva><br>podrá ser 0, solamente cuando el<br>tipo de deducción es OD “Otras<br>deducciones” ” o el vendedor es<br>Responsable Monotributo o IVA<br>Exento|Rechaza|



###### **<mark><retenciones>…</retenciones></mark>** 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de**<br>**Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<retencion><br><codigoConcepto>|1800|El concepto informado es<br>inválido. Ver método<br>tipoRetencionConsultar().|Rechaza|
|<retencion><br><codigoConcepto><br><esCanje><br><baseCalculo>|1804|Retención (Concepto – IVA) se<br>debe informar base de cálculo<br><baseCalculo>|Rechaza|
|<retencion><br><codigoConcepto><br><alícuota>|1806|Retención (Concepto – IVA)<br>alícuota inválida. Valores<br>posibles para alícuota<br><alícuota>: 0, 8, 10.5, 18 ó<br>21.|Rechaza|
|<retencion><br><codigoConcepto><br><baseCalculo>|1809|Retención (Concepto -<br>IMPUESTO GANANCIAS) se<br>debe informar importe para la<br>base del cálculo<br><baseCalculo>.|Rechaza|
|<retencion><br><codigoConcepto><br><alicuota>|1810|Retención (Concepto -<br>IMPUESTO GANANCIAS)<br>alícuota inválida. Valores<br>posibles para alícuota<br><alicuota>: 0,2,15 ó 35.|Rechaza|
|<retencion><br><codigoConcepto><br><baseCalculo>|1812|Retención (Concepto – ING.<br>BRUTOS) se debe informar la<br>base de calculo<br><baseCalculo>.|Rechaza|



33 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de**<br>**Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<retencion><br><codigoConcepto><br><baseCalculo>|1815|Retención (Concepto – OTRO<br>GRAVAMEN) se debe informar<br>la base de calculo<br><baseCalculo>.|Rechaza|
|<retencion><br><codigoConcepto>|1818|Se puede ingresar mas de una<br>retención para el concepto OG<br>- " Otros Gravámenes", para el<br>resto de los conceptos se debe<br>ingresar solo una retención|Rechaza|
|<retenciones>|1819|No se debe informar<br>retenciones cuando es canje<br>total <esCanje>=”T”|Rechaza|
|<retencion><alicuota>|1850|La alícuota ingresada para la<br>retención de (IVA/Impuesto a<br>las Ganancias) no se<br>corresponde con la situación<br>fiscal del vendedor.|Rechaza|
|<retencion>|1851|La liquidación no tiene<br>retenciones de IVA.|Rechaza|
|<retencion>|1852|La liquidación no tiene<br>retenciones de Ganancias.|Rechaza|
|<cuitVendedor><br><retenciones>|1854|No debe informar retenciones<br>con concepto IVA o Impuesto<br>a las Ganancias:<br>- Si el vendedor no se<br>encuentra INSCRIPTO EN I.V.A<br>y se encuentra ACTIVO en el<br>Padrón de Productores de<br>Granos Monotributistas<br>(PPGM) no debe informar<br>retenciones.<br>- o si el vendedor se encuentra<br>inscripto como<br>MONOTRIBUTISTA.|Rechaza|
|<nroCertificadoRetencion><br><importeCertificadoRetencion><br><fechaCertificadoRetencion>|1855|Si se informa uno de estos<br>elementos deberán informarse<br>el resto.|Rechaza|
|<nroCertificadoRetencion><br><importeCertificadoRetencion><br><fechaCertificadoRetencion><br><alicuota>|1856|Si se informan los elementos<br>correspondientes al certificado<br>de retención<br><nroCertificadoRetencion><br><importeCertificadoRetencion<br>><fechaCertificadoRetencion><br>la alícuota <alicuota> debe ser<br>igual a 0.|Rechaza|
|<codigoConcepto><br><nroCertificadoRetencion><br><importeCertificadoRetencion><br><fechaCertificadoRetencion>|1857|Si el concepto de la retención<br>es IVA o Ganancias, solamente<br>podrán informarse datos del<br>Certificado de Retención<br>cuando: liquide el corredor o la<br>actividad del comprador sea<br>Exportador.|Rechaza|



34 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de**<br>**Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<retenciones><br><subTotal>|1858|La base de calculo de las<br>retenciones no puede ser<br>mayor al subtotal de la<br>operación, excepto si el<br>concepto de la retención es<br>Ganancias u Otros<br>Gravámenes.|Rechaza|
|<retenciones><br><subTotal>|1859|La base de calculo de otras<br>retenciones no puede ser<br>mayor al total de la operacion<br>con IVA.|Rechaza|
|<retenciones><br><codigoConcepto>|1860|Si el vendedor es Exento en<br>IVA el concepto de la retención<br>nopuede ser igual a ‘RI’(IVA)|Rechaza|
|<retenciones><br><codigoConcepto>|1862|Si el vendedor es Exento en<br>Ganancias el concepto de la<br>retención no puede ser igual a<br>‘RG’(Ganancias)|Rechaza|
||4004<br>4005<br>4007|Error al determinar retención.|Rechaza|



###### **2.4.2.4 Ejemplos** 

###### **Ejemplo 1: Se envía una liquidación para su autorización, del tipo compra-venta de granos, donde el que liquida es el corredor.** 

###### <u>Request</u> 

```
< soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
```

```
<soapenv:Header/>
<soapenv:Body>
<wsl:liquidacionReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>99999999999</cuit>
</auth>
<liquidacion>
<ptoEmision>1</ptoEmision>
<nroOrden>7</nroOrden>
<cuitComprador>23000000000</cuitComprador>
<nroActComprador>50</nroActComprador>
<nroIngBrutoComprador>23000000000</nroIngBrutoComprador>
<codTipoOperacion>1</codTipoOperacion>
<esLiquidacionPropia>N</esLiquidacionPropia>
<esCanje>N</esCanje>
<codPuerto>14</codPuerto>
<desPuertoLocalidad>DETALLE PUERTO</desPuertoLocalidad>
<codGrano>31</codGrano>
<cuitVendedor>30000000007</cuitVendedor>
<nroIngBrutoVendedor>30000000007</nroIngBrutoVendedor>
<actuaCorredor>S</actuaCorredor>
<liquidaCorredor>S</liquidaCorredor>
<cuitCorredor>99999999999</cuitCorredor>
<comisionCorredor>1</comisionCorredor>
<nroIngBrutoCorredor>99999999999</nroIngBrutoCorredor>
```

35 

`<fechaPrecioOperacion>2013-02-07</fechaPrecioOperacion> <precioRefTn>2000</precioRefTn> <codGradoRef>G1</codGradoRef> <codGradoEnt>G1</codGradoEnt> <factorEnt>98</factorEnt> <precioFleteTn>10</precioFleteTn> <contProteico>20</contProteico> <alicIvaOperacion>10.5</alicIvaOperacion> <campaniaPPal>1213</campaniaPPal> <codLocalidadProcedencia>3</codLocalidadProcedencia> <codProvProcedencia>1</codProvProcedencia> <datosAdicionales>DATOS ADICIONALES</datosAdicionales> <certificados> <certificado> <tipoCertificadoDeposito>5</tipoCertificadoDeposito> <nroCertificadoDeposito>101200604</nroCertificadoDeposito> <pesoNeto>1000</pesoNeto> <codLocalidadProcedencia>3</codLocalidadProcedencia> <codProvProcedencia>1</codProvProcedencia> <campania>1213</campania> <fechaCierre>2013-01-13</fechaCierre> </certificado> </certificados> </liquidacion> <retenciones> <retencion> <codigoConcepto>RI</codigoConcepto> <detalleAclaratorio>DETALLE DE IVA</detalleAclaratorio> <baseCalculo>1970</baseCalculo> <alicuota>8</alicuota> </retencion> <retencion> <codigoConcepto>RG</codigoConcepto> <detalleAclaratorio>DETALLE DE GANANCIAS</detalleAclaratorio> <baseCalculo>100</baseCalculo> <alicuota>2</alicuota> </retencion> </retenciones> </wsl:liquidacionReq> </soapenv:Body> </soapenv:Envelope>` Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:liquidacionResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<liqReturn>
<autorizacion>
<ptoEmision>1</ptoEmision>
<nroOrden>7</nroOrden>
<codTipoOperacion>1</codTipoOperacion>
<nroOpComercial>0</nroOpComercial>
<fechaLiquidacion>2013-02-07</fechaLiquidacion>
<precioOperacion>1.970</precioOperacion>
<subTotal>1970.00</subTotal>
<importeIva>206.85</importeIva>
<operacionConIva>2176.85</operacionConIva>
<totalPesoNeto>1000</totalPesoNeto>
<totalDeduccion>0</totalDeduccion>
<retenciones>
```

36 

```
<retencionReturn>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>DETALLE DE
GANANCIAS</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>2</alicuota>
<nroCertificadoRetencion>0</nroCertificadoRetencion>
<importeCertificadoRetencion>0</importeCertificadoRetencion>
</retencion>
<importeRetencion>2</importeRetencion>
</retencionReturn>
<retencionReturn>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>DETALLE DE
IVA</detalleAclaratorio>
<baseCalculo>1970.00</baseCalculo>
<alicuota>8</alicuota>
<nroCertificadoRetencion>0</nroCertificadoRetencion>
<importeCertificadoRetencion>0</importeCertificadoRetencion>
</retencion>
<importeRetencion>157.60</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>159.60</totalRetencion>
<totalRetencionAfip>159.60</totalRetencionAfip>
<totalOtrasRetenciones>0</totalOtrasRetenciones>
<totalNetoAPagar>2017.25</totalNetoAPagar>
<totalIvaRg4310_18>49.25</totalIvaRg4310_18>
<totalPagoSegunCondicion>1968.00</totalPagoSegunCondicion>
<coe>330100000357</coe>
<estado>AC</estado>
</autorizacion>
</liqReturn>
</ns2:liquidacionResp>
</S:Body>
</S:Envelope>
```

###### **Ejemplo 2: Se envía una liquidación para su autorización, del tipo compra-venta de granos, donde el que liquida es el comprador y es propia producción.** 

Observar  que  por  tratarse  de  una  liquidación  de  producción  propia, comprador y del vendedor son iguales y no interviene corredor. 

los  datos  del 

###### Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liquidacionReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>23000000000</cuit>
</auth>
<liquidacion>
<ptoEmision>1</ptoEmision>
```

37 

```
<nroOrden>8</nroOrden>
<cuitComprador>23000000000</cuitComprador>
<nroActComprador>50</nroActComprador>
<nroIngBrutoComprador>23000000000</nroIngBrutoComprador>
<codTipoOperacion>1</codTipoOperacion>
<esLiquidacionPropia>S</esLiquidacionPropia>
<esCanje>N</esCanje>
<codPuerto>1</codPuerto>
<codGrano>31</codGrano>
<cuitVendedor>23000000000</cuitVendedor>
<nroIngBrutoVendedor>23000000000</nroIngBrutoVendedor>
<actuaCorredor>N</actuaCorredor>
<liquidaCorredor>N</liquidaCorredor>
<fechaPrecioOperacion>2013-02-08</fechaPrecioOperacion>
<precioRefTn>2000</precioRefTn>
<codGradoRef>G1</codGradoRef>
<codGradoEnt>G1</codGradoEnt>
<factorEnt>98</factorEnt>
<precioFleteTn>10</precioFleteTn>
<contProteico>20</contProteico>
<alicIvaOperacion>10.5</alicIvaOperacion>
<campaniaPPal>1213</campaniaPPal>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<datosAdicionales>DATOS ADICIONALES</datosAdicionales>
<certificados>
<certificado>
<tipoCertificadoDeposito>5</tipoCertificadoDeposito>
<nroCertificadoDeposito>101200604</nroCertificadoDeposito>
<pesoNeto>1000</pesoNeto>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<campania>1213</campania>
<fechaCierre>2013-01-13</fechaCierre>
</certificado>
</certificados>
</liquidacion>
<retenciones>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>DETALLE DE IVA</detalleAclaratorio>
<baseCalculo>1970</baseCalculo>
<alicuota>8</alicuota>
</retencion>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>DETALLE DE GANANCIAS</detalleAclaratorio>
<baseCalculo>2100</baseCalculo>
<alicuota>2</alicuota>
</retencion>
</retenciones>
</wsl:liquidacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:liquidacionResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<liqReturn>
```

38 

```
<autorizacion>
<ptoEmision>1</ptoEmision>
<nroOrden>8</nroOrden>
<codTipoOperacion>1</codTipoOperacion>
<nroOpComercial>0</nroOpComercial>
<fechaLiquidacion>2013-02-08</fechaLiquidacion>
<precioOperacion>1.970</precioOperacion>
<subTotal>1970.00</subTotal>
<importeIva>206.85</importeIva>
<operacionConIva>2176.85</operacionConIva>
<totalPesoNeto>1000</totalPesoNeto>
<totalDeduccion>0</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>DETALLE DE
GANANCIAS</detalleAclaratorio>
<baseCalculo>2100</baseCalculo>
<alicuota>2</alicuota>
</retencion>
<importeRetencion>42</importeRetencion>
</retencionReturn>
<retencionReturn>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>DETALLE DE
IVA</detalleAclaratorio>
<baseCalculo>1970</baseCalculo>
<alicuota>8</alicuota>
</retencion>
<importeRetencion>157.60</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>199.60</totalRetencion>
<totalRetencionAfip>199.60</totalRetencionAfip>
<totalOtrasRetenciones>0</totalOtrasRetenciones>
<totalNetoAPagar>1977.25</totalNetoAPagar>
<totalIvaRg4310_18>49.25</totalIvaRg4310_18>
<totalPagoSegunCondicion>1928.00</totalPagoSegunCondicion>
<coe>330100000360</coe>
<estado>AC</estado>
</autorizacion>
</liqReturn>
</ns2:liquidacionResp>
</S:Body>
</S:Envelope>
```

###### **Ejemplo 3: Se envía una liquidación para su autorización, del tipo compra-venta de granos donde: quien liquida es el comprador,  no es propia producción y actúa corredor en la operación** 

Observar que en este caso, se envían los datos del comprador, vendedor y  corredor. Con respecto a los del corredor no debe enviarse el número de Ingresos Brutos, el resto de los datos son obligatorios.  Asimismo los datos del comprador son diferentes a los del vendedor y del corredor. 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
```

39 

```
<soapenv:Body>
<wsl:liquidacionReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>23000000000</cuit>
</auth>
<liquidacion>
<ptoEmision>1</ptoEmision>
<nroOrden>12</nroOrden>
<cuitComprador>23000000000</cuitComprador>
<nroActComprador>50</nroActComprador>
<nroIngBrutoComprador>23000000000</nroIngBrutoComprador>
<codTipoOperacion>1</codTipoOperacion>
<esLiquidacionPropia>N</esLiquidacionPropia>
<esCanje>N</esCanje>
<codPuerto>14</codPuerto>
<desPuertoLocalidad>DETALLE PUERTO</desPuertoLocalidad>
<codGrano>31</codGrano>
<cuitVendedor>30000000007</cuitVendedor>
<nroIngBrutoVendedor>30000000007</nroIngBrutoVendedor>
<actuaCorredor>S</actuaCorredor>
<liquidaCorredor>N</liquidaCorredor>
<cuitCorredor>99999999999</cuitCorredor>
<comisionCorredor>1</comisionCorredor>
<fechaPrecioOperacion>2013-02-07</fechaPrecioOperacion>
<precioRefTn>2000</precioRefTn>
<codGradoRef>G1</codGradoRef>
<codGradoEnt>G1</codGradoEnt>
<factorEnt>100</factorEnt>
<precioFleteTn>10</precioFleteTn>
<contProteico>20</contProteico>
<alicIvaOperacion>10.5</alicIvaOperacion>
<campaniaPPal>1213</campaniaPPal>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<datosAdicionales>DATOS ADICIONALES</datosAdicionales>
<certificados>
<certificado>
<tipoCertificadoDeposito>5</tipoCertificadoDeposito>
<nroCertificadoDeposito>101200604</nroCertificadoDeposito>
<pesoNeto>1000</pesoNeto>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<campania>1213</campania>
<fechaCierre>2013-01-13</fechaCierre>
</certificado>
</certificados>
</liquidacion>
<retenciones>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>DETALLE DE IVA</detalleAclaratorio>
<baseCalculo>1970</baseCalculo>
<alicuota>8</alicuota>
</retencion>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>DETALLE DE GANANCIAS</detalleAclaratorio>
<baseCalculo>1970</baseCalculo>
<alicuota>2</alicuota>
</retencion>
```

40 

```
</retenciones>
</wsl:liquidacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **Ejemplo 4: Se envía una liquidación para su autorización, del tipo compra-venta de granos donde: quien liquida es el comprador,  no es propia producción y no actúa corredor en la operación** 

Observar que en este caso, se envían los datos del comprador y del vendedor siendo estos diferentes entre si. Como no actúa corredor, no se envían los datos referentes al corredor. 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liquidacionReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>23000000000</cuit>
</auth>
<liquidacion>
<ptoEmision>1</ptoEmision>
<nroOrden>11</nroOrden>
<cuitComprador>23000000000</cuitComprador>
<nroActComprador>50</nroActComprador>
<nroIngBrutoComprador>23000000000</nroIngBrutoComprador>
<codTipoOperacion>1</codTipoOperacion>
<esLiquidacionPropia>N</esLiquidacionPropia>
<esCanje>N</esCanje>
<codPuerto>14</codPuerto>
<desPuertoLocalidad>DETALLE PUERTO</desPuertoLocalidad>
<codGrano>31</codGrano>
<cuitVendedor>30000000007</cuitVendedor>
<nroIngBrutoVendedor>30000000007</nroIngBrutoVendedor>
<actuaCorredor>N</actuaCorredor>
<liquidaCorredor>N</liquidaCorredor>
<fechaPrecioOperacion>2013-02-07</fechaPrecioOperacion>
<precioRefTn>2000</precioRefTn>
<codGradoRef>G1</codGradoRef>
<codGradoEnt>G1</codGradoEnt>
<factorEnt>100</factorEnt>
<precioFleteTn>10</precioFleteTn>
<contProteico>20</contProteico>
<alicIvaOperacion>10.5</alicIvaOperacion>
<campaniaPPal>1213</campaniaPPal>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<datosAdicionales>DATOS ADICIONALES</datosAdicionales>
<certificados>
<certificado>
<tipoCertificadoDeposito>5</tipoCertificadoDeposito>
<nroCertificadoDeposito>101200604</nroCertificadoDeposito>
<pesoNeto>1000</pesoNeto>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<campania>1213</campania>
<fechaCierre>2013-01-13</fechaCierre>
</certificado>
```

41 

```
</certificados>
</liquidacion>
<retenciones>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>DETALLE DE IVA</detalleAclaratorio>
<baseCalculo>2100</baseCalculo>
<alicuota>8</alicuota>
</retencion>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>DETALLE DE GANANCIAS</detalleAclaratorio>
<baseCalculo>2100</baseCalculo>
<alicuota>2</alicuota>
</retencion>
</retenciones>
</wsl:liquidacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

<u>Response</u> `<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:liquidacionResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/"> <liqReturn> <autorizacion> <ptoEmision>1</ptoEmision> <nroOrden>11</nroOrden> <codTipoOperacion>1</codTipoOperacion> <nroOpComercial>0</nroOpComercial> <fechaLiquidacion>2013-02-08</fechaLiquidacion> <precioOperacion>2.010</precioOperacion> <subTotal>2010.00</subTotal> <importeIva>211.05</importeIva> <operacionConIva>2221.05</operacionConIva> <totalPesoNeto>1000</totalPesoNeto> <totalDeduccion>0</totalDeduccion> <retenciones> <retencionReturn> <retencion> <codigoConcepto>RI</codigoConcepto> <detalleAclaratorio>DETALLE DE IVA</detalleAclaratorio> <baseCalculo>2010.00</baseCalculo> <alicuota>8</alicuota> </retencion> <importeRetencion>160.80</importeRetencion> </retencionReturn> <retencionReturn> <retencion> <codigoConcepto>RG</codigoConcepto> <detalleAclaratorio>DETALLE DE GANANCIAS</detalleAclaratorio> <baseCalculo>2100</baseCalculo> <alicuota>2</alicuota> </retencion> <importeRetencion>42</importeRetencion> </retencionReturn> </retenciones> <totalRetencion>202.80</totalRetencion>` 

42 

```
<totalRetencionAfip>202.80</totalRetencionAfip>
<totalOtrasRetenciones>0</totalOtrasRetenciones>
<totalNetoAPagar>2018.25</totalNetoAPagar>
<totalIvaRg4310_18>50.25</totalIvaRg4310_18>
<totalPagoSegunCondicion>1968.00</totalPagoSegunCondicion>
<coe>330100000363</coe>
<estado>AC</estado>
</autorizacion>
</liqReturn>
</ns2:liquidacionResp>
</S:Body>
</S:Envelope>
```

###### **Ejemplo 5: Se envía una liquidación para su autorización, del tipo compra – venta de granos donde: quien liquida es el comprador,  no es propia producción, no actúa corredor y es de canje total.** 

Observar  que  por  tratarse  de  una  operación  de  canje  total,  no  corresponde  enviar  el elemento retenciones 

<u>Request</u> 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liquidacionReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>23000000000</cuit>
</auth>
<liquidacion>
<ptoEmision>1</ptoEmision>
<nroOrden>12</nroOrden>
<cuitComprador>23000000000</cuitComprador>
<nroActComprador>90</nroActComprador>
<nroIngBrutoComprador>23000000000</nroIngBrutoComprador>
<codTipoOperacion>1</codTipoOperacion>
<esLiquidacionPropia>N</esLiquidacionPropia>
<esCanje>T</esCanje>
<codPuerto>14</codPuerto>
<desPuertoLocalidad>DETALLE PUERTO</desPuertoLocalidad>
<codGrano>31</codGrano>
<cuitVendedor>30000000007</cuitVendedor>
<nroIngBrutoVendedor>30000000007</nroIngBrutoVendedor>
<actuaCorredor>N</actuaCorredor>
<liquidaCorredor>N</liquidaCorredor>
<fechaPrecioOperacion>2013-02-07</fechaPrecioOperacion>
<precioRefTn>2000</precioRefTn>
<codGradoRef>G1</codGradoRef>
<codGradoEnt>G1</codGradoEnt>
<factorEnt>100</factorEnt>
<precioFleteTn>10</precioFleteTn>
<contProteico>20</contProteico>
<alicIvaOperacion>10.5</alicIvaOperacion>
<campaniaPPal>1213</campaniaPPal>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<datosAdicionales>DATOS ADICIONALES</datosAdicionales>
<certificados>
```

43 

```
<certificado>
<tipoCertificadoDeposito>5</tipoCertificadoDeposito>
<nroCertificadoDeposito>101200604</nroCertificadoDeposito>
<pesoNeto>1000</pesoNeto>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<campania>1213</campania>
<fechaCierre>2013-01-13</fechaCierre>
</certificado>
</certificados>
</liquidacion>
</wsl:liquidacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **Ejemplo 6: Se envía una liquidación para su autorización, del tipo compra – venta de granos, con errores de formato.** 

Observar que en este caso la solicitud no es aprobada por contener errores de formato (no se  envió  el  elemento  certificados),  no  se  otorga  COE  y  devuelve  el  array  de  errores  de formato indicando cual fue el error. 

<u>Request</u> 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liquidacionReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>23000000000</cuit>
</auth>
<liquidacion>
<ptoEmision>1</ptoEmision>
<nroOrden>12</nroOrden>
<cuitComprador>23000000000</cuitComprador>
<nroActComprador>50</nroActComprador>
<nroIngBrutoComprador>23000000000</nroIngBrutoComprador>
<codTipoOperacion>1</codTipoOperacion>
<esLiquidacionPropia>N</esLiquidacionPropia>
<esCanje>T</esCanje>
<codPuerto>14</codPuerto>
<desPuertoLocalidad>DETALLE PUERTO</desPuertoLocalidad>
<codGrano>31</codGrano>
<cuitVendedor>30000000007</cuitVendedor>
<nroIngBrutoVendedor>30000000007</nroIngBrutoVendedor>
<actuaCorredor>N</actuaCorredor>
<liquidaCorredor>N</liquidaCorredor>
<fechaPrecioOperacion>2013-02-07</fechaPrecioOperacion>
<precioRefTn>2000</precioRefTn>
<codGradoRef>G1</codGradoRef>
<codGradoEnt>G1</codGradoEnt>
<factorEnt>100</factorEnt>
<precioFleteTn>10</precioFleteTn>
<contProteico>20</contProteico>
<alicIvaOperacion>10.5</alicIvaOperacion>
<campaniaPPal>1213</campaniaPPal>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
```

44 

```
<datosAdicionales>DATOS ADICIONALES</datosAdicionales>
</liquidacion>
</wsl:liquidacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response `<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:liquidacionResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/"> <liqReturn> <erroresFormato> <error> <codigo>cvc-complex-type.2.4.b</codigo> <descripcion>El contenido del elemento 'liquidacion' no es completo. Se espera '{certificados}'.</descripcion> </error> </erroresFormato> </liqReturn> </ns2:liquidacionResp> </S:Body> </S:Envelope>` 

###### **Ejemplo 7: Se envía una liquidación para su autorización, del tipo compra – venta de granos, donde no se supera la totalidad de las validaciones del negocio.** 

Observar que en este caso se indica que actúa corredor pero no se informan los datos del corredor, como resultado no se autoriza la liquidación, no se otorga COE y se detalla el error en el array de errores. 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liquidacionReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>23000000000</cuit>
</auth>
<liquidacion>
<ptoEmision>1</ptoEmision>
<nroOrden>7</nroOrden>
<cuitComprador>23000000000</cuitComprador>
<nroActComprador>57</nroActComprador>
<nroIngBrutoComprador>23000000000</nroIngBrutoComprador>
<codTipoOperacion>1</codTipoOperacion>
<esLiquidacionPropia>N</esLiquidacionPropia>
<esCanje>N</esCanje>
<codPuerto>14</codPuerto>
<desPuertoLocalidad>DETALLE PUERTO</desPuertoLocalidad>
<codGrano>31</codGrano>
<cuitVendedor>30000000007</cuitVendedor>
<nroIngBrutoVendedor>30000000007</nroIngBrutoVendedor>
<actuaCorredor>S</actuaCorredor>
<liquidaCorredor>N</liquidaCorredor>
<fechaPrecioOperacion>2013-02-07</fechaPrecioOperacion>
<precioRefTn>2000</precioRefTn>
```

45 

```
<codGradoRef>G1</codGradoRef>
<codGradoEnt>G1</codGradoEnt>
<factorEnt>98</factorEnt>
<precioFleteTn>10</precioFleteTn>
<contProteico>20</contProteico>
<alicIvaOperacion>10.5</alicIvaOperacion>
<campaniaPPal>1213</campaniaPPal>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<datosAdicionales>DATOS ADICIONALES</datosAdicionales>
<certificados>
<certificado>
<tipoCertificadoDeposito>5</tipoCertificadoDeposito>
<nroCertificadoDeposito>101200604</nroCertificadoDeposito>
<pesoNeto>1000</pesoNeto>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<campania>1213</campania>
<fechaCierre>2013-01-13</fechaCierre>
</certificado>
</certificados>
</liquidacion>
<retenciones>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>DETALLE DE IVA</detalleAclaratorio>
<alicuota>8</alicuota>
</retencion>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>DETALLE DE GANANCIAS</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>2</alicuota>
</retencion>
</retenciones>
</wsl:liquidacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response `<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:liquidacionResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/"> <liqReturn> <errores> <error> <codigo>1618</codigo> <descripcion>Si no es propia produccion y actua corredor, debe informar el cuit del corredor.</descripcion> </error> </errores> </liqReturn> </ns2:liquidacionResp> </S:Body> </S:Envelope>` 

###### **Ejemplo 8: Se envía una liquidación para su autorización del tipo de operación 2 - Consignación** 

Request 

46 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
<soapenv:Header/>
<soapenv:Body>
<wsl:liquidacionReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>27000000014</cuit>
</auth>
<liquidacion>
<ptoEmision>2</ptoEmision>
<nroOrden>3</nroOrden>
<cuitComprador>27000000014</cuitComprador>
<nroActComprador>41</nroActComprador>
<nroIngBrutoComprador>27000000014</nroIngBrutoComprador>
<codTipoOperacion>2</codTipoOperacion>
<esLiquidacionPropia>N</esLiquidacionPropia>
<esCanje>T</esCanje>
<codPuerto>14</codPuerto>
<desPuertoLocalidad>DETALLE PUERTO</desPuertoLocalidad>
<codGrano>31</codGrano>
<cuitVendedor>30000000007</cuitVendedor>
<nroIngBrutoVendedor>30000000007</nroIngBrutoVendedor>
<actuaCorredor>N</actuaCorredor>
<liquidaCorredor>N</liquidaCorredor>
<fechaPrecioOperacion>2013-02-07</fechaPrecioOperacion>
<precioRefTn>2000</precioRefTn>
<codGradoRef>G1</codGradoRef>
<codGradoEnt>G1</codGradoEnt>
<factorEnt>98</factorEnt>
<precioFleteTn>10</precioFleteTn>
<contProteico>20</contProteico>
<alicIvaOperacion>10.5</alicIvaOperacion>
<campaniaPPal>1213</campaniaPPal>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<datosAdicionales>DATOS ADICIONALES</datosAdicionales>
<certificados>
<certificado>
<tipoCertificadoDeposito>5</tipoCertificadoDeposito>
<nroCertificadoDeposito>101200604</nroCertificadoDeposito>
<pesoNeto>1000</pesoNeto>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<campania>1213</campania>
<fechaCierre>2013-01-13</fechaCierre>
</certificado>
</certificados>
</liquidacion>
<deducciones>
<deduccion>
<codigoConcepto>CO</codigoConcepto>
<detalleAclaratorio>COMISION ALM</detalleAclaratorio>
<comisionGastosAdm>27.5</comisionGastosAdm>
<alicuotaIva>10.5</alicuotaIva>
</deduccion>
</deducciones>
</wsl:liquidacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

47 

###### <u>Response</u> 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:liquidacionResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<liqReturn>
<autorizacion>
<ptoEmision>2</ptoEmision>
<nroOrden>3</nroOrden>
<codTipoOperacion>2</codTipoOperacion>
<nroOpComercial>0</nroOpComercial>
<fechaLiquidacion>2013-03-27</fechaLiquidacion>
<precioOperacion>1.970</precioOperacion>
<subTotal>1969.60</subTotal>
<importeIva>206.81</importeIva>
<operacionConIva>2176.41</operacionConIva>
<totalPesoNeto>1000</totalPesoNeto>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>CO</codigoConcepto>
<detalleAclaratorio>COMISION ALM</detalleAclaratorio>
<comisionGastosAdm>27.5</comisionGastosAdm>
<baseCalculo>541.64</baseCalculo>
<alicuotaIva>10.5</alicuotaIva>
</deduccion>
<importeIva>56.87</importeIva>
<importeDeduccion>598.51</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>598.51</totalDeduccion>
<totalRetencion>0.00</totalRetencion>
<totalRetencionAfip>0.00</totalRetencionAfip>
<totalOtrasRetenciones>0.00</totalOtrasRetenciones>
<totalNetoAPagar>1577.90</totalNetoAPagar>
<totalIvaRg4310_18>206.81</totalIvaRg4310_18>
<totalPagoSegunCondicion>1371.09</totalPagoSegunCondicion>
<coe>330200005725</coe>
<estado>AC</estado>
</autorizacion>
</liqReturn>
</ns2:liquidacionResp>
</S:Body>
</S:Envelope>
```

###### **Ejemplo 9: Se envía una liquidación para su autorización, donde liquida el corredor y no se  informa el Certificado F1116 A o RT** 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liquidacionReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>99999999999</cuit>
</auth>
<liquidacion>
<ptoEmision>12</ptoEmision>
```

48 

```
<nroOrden>3</nroOrden>
<cuitComprador>27000000014</cuitComprador>
<nroActComprador>28</nroActComprador>
<nroIngBrutoComprador>27000000014</nroIngBrutoComprador>
<codTipoOperacion>1</codTipoOperacion>
<esLiquidacionPropia>N</esLiquidacionPropia>
<esCanje>N</esCanje>
<codPuerto>14</codPuerto>
<desPuertoLocalidad>DETALLE PUERTO</desPuertoLocalidad>
<codGrano>31</codGrano>
<pesoNetoSinCertificado>10000</pesoNetoSinCertificado>
<codLocalidadProcedenciaSinCertificado>3</codLocalidadProcedenciaSinCertificado>
<codProvProcedenciaSinCertificado>1</codProvProcedenciaSinCertificado>
<cuitVendedor>23000000000</cuitVendedor>
<nroIngBrutoVendedor>23000000000</nroIngBrutoVendedor>
<actuaCorredor>S</actuaCorredor>
<liquidaCorredor>S</liquidaCorredor>
<cuitCorredor>99999999999</cuitCorredor>
<comisionCorredor>1</comisionCorredor>
<nroIngBrutoCorredor>99999999999</nroIngBrutoCorredor>
<fechaPrecioOperacion>2013-03-05</fechaPrecioOperacion>
<precioRefTn>2000</precioRefTn>
<codGradoRef>G1</codGradoRef>
<codGradoEnt>G1</codGradoEnt>
<factorEnt>98</factorEnt>
<precioFleteTn>11</precioFleteTn>
<contProteico>20</contProteico>
<alicIvaOperacion>10.5</alicIvaOperacion>
<campaniaPPal>1213</campaniaPPal>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<datosAdicionales>DATOS ADICIONALES</datosAdicionales>
</liquidacion>
<retenciones>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>DETALLE DE IVA</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>8</alicuota>
</retencion>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>DETALLE DE S</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>2</alicuota>
</retencion>
</retenciones>
</wsl:liquidacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:liquidacionResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<liqReturn>
<autorizacion>
<ptoEmision>12</ptoEmision>
<nroOrden>3</nroOrden>
<codTipoOperacion>1</codTipoOperacion>
```

49 

```
<nroOpComercial>0</nroOpComercial>
<fechaLiquidacion>2013-03-15</fechaLiquidacion>
<precioOperacion>1.9686</precioOperacion>
<subTotal>19686.00</subTotal>
<importeIva>2067.03</importeIva>
<operacionConIva>21753.03</operacionConIva>
<totalPesoNeto>10000</totalPesoNeto>
<totalDeduccion>0</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>DETALLE DE
IVA</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>8</alicuota>
</retencion>
<importeRetencion>8.00</importeRetencion>
</retencionReturn>
<retencionReturn>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>DETALLE DE S</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>2</alicuota>
</retencion>
<importeRetencion>2.00</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>10.00</totalRetencion>
<totalRetencionAfip>10.00</totalRetencionAfip>
<totalOtrasRetenciones>0.00</totalOtrasRetenciones>
<totalNetoAPagar>21743.03</totalNetoAPagar>
<totalIvaRg4310_18>2059.03</totalIvaRg4310_18>
<totalPagoSegunCondicion>19684.00</totalPagoSegunCondicion>
<coe>330100001664</coe>
<estado>AC</estado>
</autorizacion>
</liqReturn>
</ns2:liquidacionResp>
</S:Body>
</S:Envelope>
```

###### **Ejemplo 10: Se envía una liquidación para su autorización con número de contrato** 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liquidacionReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>99999999999</cuit>
</auth>
<liquidacion>
<ptoEmision>2</ptoEmision>
<nroOrden>15</nroOrden>
<numeroContrato>100001005</numeroContrato>
<cuitComprador>99999999999</cuitComprador>
```

50 

```
<nroActComprador>41</nroActComprador>
<nroIngBrutoComprador>99999999999</nroIngBrutoComprador>
<codTipoOperacion>1</codTipoOperacion>
<esLiquidacionPropia>N</esLiquidacionPropia>
<esCanje>N</esCanje>
<codPuerto>14</codPuerto>
<desPuertoLocalidad>DETALLE PUERTO</desPuertoLocalidad>
<codGrano>31</codGrano>
<cuitVendedor>30000000007</cuitVendedor>
<nroIngBrutoVendedor>30000000007</nroIngBrutoVendedor>
<actuaCorredor>N</actuaCorredor>
<liquidaCorredor>N</liquidaCorredor>
<fechaPrecioOperacion>2013-03-05</fechaPrecioOperacion>
<precioRefTn>1200</precioRefTn>
<codGradoRef>G2</codGradoRef>
<codGradoEnt>G2</codGradoEnt>
<factorEnt>100</factorEnt>
<precioFleteTn>0</precioFleteTn>
<contProteico>20</contProteico>
<alicIvaOperacion>10.5</alicIvaOperacion>
<campaniaPPal>1213</campaniaPPal>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<datosAdicionales>DATOS ADICIONALES</datosAdicionales>
<certificados>
<certificado>
<tipoCertificadoDeposito>5</tipoCertificadoDeposito>
<nroCertificadoDeposito>4800009992</nroCertificadoDeposito>
<pesoNeto>1000</pesoNeto>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<campania>1213</campania>
<fechaCierre>2013-01-13</fechaCierre>
</certificado>
</certificados>
</liquidacion>
<retenciones>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>DETALLE DE IVA</detalleAclaratorio>
<baseCalculo>1200</baseCalculo>
<alicuota>8</alicuota>
</retencion>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>DETALLE DE GAN</detalleAclaratorio>
<baseCalculo>1200</baseCalculo>
<alicuota>2</alicuota>
</retencion>
</retenciones>
</wsl:liquidacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:liquidacionResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<liqReturn>
<autorizacion>
```

51 

```
<ptoEmision>2</ptoEmision>
<nroOrden>15</nroOrden>
<codTipoOperacion>1</codTipoOperacion>
<nroOpComercial>0</nroOpComercial>
<fechaLiquidacion>2013-07-22-03:00</fechaLiquidacion>
<precioOperacion>1.200</precioOperacion>
<subTotal>1200.00</subTotal>
<importeIva>126.00</importeIva>
<operacionConIva>1326.00</operacionConIva>
<totalPesoNeto>1000</totalPesoNeto>
<totalDeduccion>0</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>DETALLE DE
GAN</detalleAclaratorio>
<baseCalculo>1200</baseCalculo>
<alicuota>2</alicuota>
</retencion>
<importeRetencion>24.00</importeRetencion>
</retencionReturn>
<retencionReturn>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>DETALLE DE
IVA</detalleAclaratorio>
<baseCalculo>1200</baseCalculo>
<alicuota>8</alicuota>
</retencion>
<importeRetencion>96.00</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>120.00</totalRetencion>
<totalRetencionAfip>120.00</totalRetencionAfip>
<totalOtrasRetenciones>0.00</totalOtrasRetenciones>
<totalNetoAPagar>1206.00</totalNetoAPagar>
<totalIvaRg4310_18>30.00</totalIvaRg4310_18>
<totalPagoSegunCondicion>1176.00</totalPagoSegunCondicion>
<coe>330100006726</coe>
<numeroContrato>100001005</numeroContrato>
<estado>AC</estado>
</autorizacion>
</liqReturn>
</ns2:liquidacionResp>
</S:Body>
</S:Envelope>
```

###### **Ejemplo 11: Se envía una liquidación para su autorización con número de contrato inválido. No coincide algunos de los datos indicados en la liquidación (Corredor, Comprador, Vendedor o Código de Grano) con la información obrante en el Régimen Registración de Contratos.** 

###### Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liquidacionReq>
<auth>
<token>string</token>
```

52 

```
<sign>string</sign>
<cuit>99999999999</cuit>
</auth>
<liquidacion>
<ptoEmision>2</ptoEmision>
<nroOrden>15</nroOrden>
<numeroContrato>100001005</numeroContrato>
<cuitComprador>99999999999</cuitComprador>
<nroActComprador>41</nroActComprador>
<nroIngBrutoComprador>99999999999</nroIngBrutoComprador>
<codTipoOperacion>1</codTipoOperacion>
<esLiquidacionPropia>N</esLiquidacionPropia>
<esCanje>N</esCanje>
<codPuerto>14</codPuerto>
<desPuertoLocalidad>DETALLE PUERTO</desPuertoLocalidad>
<codGrano>15</codGrano>
<cuitVendedor>30000000007</cuitVendedor>
<nroIngBrutoVendedor>30000000007</nroIngBrutoVendedor>
<actuaCorredor>N</actuaCorredor>
<liquidaCorredor>N</liquidaCorredor>
<fechaPrecioOperacion>2013-03-05</fechaPrecioOperacion>
<precioRefTn>1200</precioRefTn>
<codGradoRef>G2</codGradoRef>
<codGradoEnt>G2</codGradoEnt>
<factorEnt>100</factorEnt>
<precioFleteTn>0</precioFleteTn>
<contProteico>20</contProteico>
<alicIvaOperacion>10.5</alicIvaOperacion>
<campaniaPPal>1213</campaniaPPal>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<datosAdicionales>DATOS ADICIONALES</datosAdicionales>
<certificados>
<certificado>
<tipoCertificadoDeposito>5</tipoCertificadoDeposito>
<nroCertificadoDeposito>4800009992</nroCertificadoDeposito>
<pesoNeto>1000</pesoNeto>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<campania>1213</campania>
<fechaCierre>2013-01-13</fechaCierre>
</certificado>
</certificados>
</liquidacion>
<retenciones>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>DETALLE DE IVA</detalleAclaratorio>
<baseCalculo>1200</baseCalculo>
<alicuota>8</alicuota>
</retencion>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>DETALLE DE GAN</detalleAclaratorio>
<baseCalculo>1200</baseCalculo>
<alicuota>2</alicuota>
</retencion>
</retenciones>
</wsl:liquidacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

53 

Response `<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:liquidacionResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/"> <liqReturn> <errores> <error> <codigo>2100</codigo> <descripcion>El contrato ingresado no se encuentra registrado.</descripcion> </error> </errores> </liqReturn> </ns2:liquidacionResp> </S:Body> </S:Envelope>` 

##### **<mark>2.4.3 Ajustar Liquidación (liquidacionAjustarUnificado)</mark>** 

Por medio del método liquidacionAjustarUnificado se podrá ajustar una liquidación activa, que no tenga un ajuste relacionado activo. 

Al momento de ajustar una liquidación la misma debe estar activa (<estado> AC). 

###### **2.4.3.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:ajustarUnificadoReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>?</cuit>
</auth>
<ajusteBase>
<ptoEmision>?</ptoEmision>
<nroOrden>?</nroOrden>
<coeAjustado>?</coeAjustado>
<certificados>
<certificado>
<tipoCertificadoDeposito>?</tipoCertificadoDeposito>
<nroCertificadoDeposito>?</nroCertificadoDeposito>
<pesoNeto>?</pesoNeto>
<pesoNetoTotalCertificado>?</pesoNetoTotalCertificado>
<codLocalidadProcedencia>?</codLocalidadProcedencia>
<codProvProcedencia>?</codProvProcedencia>
<campania>?</campania>
<fechaCierre>?</fechaCierre>
</certificado>
</certificados>
<codLocalidad>?</codLocalidad>
<codProv>?</codProv>
<!--Optional:-->
<fusion>
<nroIngBrutos>?</nroIngBrutos>
<nroActividad>?</nroActividad>
```

54 

```
</fusion>
</ajusteBase>
<ajusteCredito>
<!--Optional:-->
<certificados>
<!--1 or more repetitions:-->
<certificado>
<coe>?</coe>
<pesoAjustado>?</pesoAjustado>
</certificado>
</certificados>
<diferenciaPesoNeto>?</diferenciaPesoNeto>
<diferenciaPrecioOperacion>?</diferenciaPrecioOperacion>
<codGrado>?</codGrado>
<valGrado>?</valGrado>
<factor>?</factor>
<diferenciaPrecioFleteTn>?</diferenciaPrecioFleteTn>
<datosAdicionales>?</datosAdicionales>
<opcionales>
<opcional>
<codigo>?</codigo>
<descripcion>?</descripcion>
</opcional>
</opcionales>
<conceptoImporteIva0>?</conceptoImporteIva0>
<importeAjustarIva0>?</importeAjustarIva0>
<conceptoImporteIva105>?</conceptoImporteIva105>
<importeAjustarIva105>?</importeAjustarIva105>
<conceptoImporteIva21>?</conceptoImporteIva21>
<importeAjustarIva21>?</importeAjustarIva21>
<deducciones>
<deduccion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<diasAlmacenaje>?</diasAlmacenaje>
<precioPKGdiario>?</precioPKGdiario>
<comisionGastosAdm>?</comisionGastosAdm>
<baseCalculo>?</baseCalculo>
<alicuotaIva>?</alicuotaIva>
</deduccion>
</deducciones>
<retenciones>
<retencion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<baseCalculo>?</baseCalculo>
<alicuota>?</alicuota>
<nroCertificadoRetencion>?</nroCertificadoRetencion>
<fechaCertificadoRetencion>?</fechaCertificadoRetencion>
<importeCertificadoRetencion>?</importeCertificadoRetencion>
</retencion>
</retenciones>
</ajusteCredito>
<ajusteDebito>
<!--Optional:-->
<certificados>
<!--1 or more repetitions:-->
<certificado>
<coe>?</coe>
<pesoAjustado>?</pesoAjustado>
</certificado>
</certificados>
```

55 

```
<diferenciaPesoNeto>?</diferenciaPesoNeto>
<diferenciaPrecioOperacion>?</diferenciaPrecioOperacion>
<codGrado>?</codGrado>
<valGrado>?</valGrado>
<factor>?</factor>
<diferenciaPrecioFleteTn>?</diferenciaPrecioFleteTn>
<datosAdicionales>?</datosAdicionales>
<opcionales>
<opcional>
<codigo>?</codigo>
<descripcion>?</descripcion>
</opcional>
</opcionales>
<conceptoImporteIva0>?</conceptoImporteIva0>
<importeAjustarIva0>?</importeAjustarIva0>
<conceptoImporteIva105>?</conceptoImporteIva105>
<importeAjustarIva105>?</importeAjustarIva105>
<conceptoImporteIva21>?</conceptoImporteIva21>
<importeAjustarIva21>?</importeAjustarIva21>
<deducciones>
<deduccion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<diasAlmacenaje>?</diasAlmacenaje>
<precioPKGdiario>?</precioPKGdiario>
<comisionGastosAdm>?</comisionGastosAdm>
<baseCalculo>?</baseCalculo>
<alicuotaIva>?</alicuotaIva>
</deduccion>
</deducciones>
<retenciones>
<retencion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<baseCalculo>?</baseCalculo>
<alicuota>?</alicuota>
<nroCertificadoRetencion>?</nroCertificadoRetencion>
<fechaCertificadoRetencion>?</fechaCertificadoRetencion>
<importeCertificadoRetencion>?</importeCertificadoRetencion>
</retencion>
</retenciones>
</ajusteDebito>
</wsl:ajustarUnificadoReq>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<ajustarUnificadoReq>** es del tipo **<LpgAjusteUnificadoReqType>.** Contiene información referente al ajuste. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0056-03.png)


56 

|**Campo /**<br>**Grupo **|**Descripción**|**Oblig**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Contiene información<br>referente a la autenticación|S|LpgAuthType|--|
|ajusteBase|Contiene información<br>referente al ajuste.|S|LpgAjusteUnifBaseType|--|
|ajusteCredito|Contiene información<br>referente al ajuste de<br>credito|N|LpgAjusteCreditoType|--|
|ajusteDebito|Contiene información<br>referente al ajuste de debito|N|LpgAjusteDebitoType|--|



###### **2.4.3.2  Mensaje de Respuesta** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:ajustarUnificadoResp>
<ajusteUnifReturn>
<ajusteUnificado>
<ptoEmision>?</ptoEmision>
<nroOrden>?</nroOrden>
<nroContrato>?</nroContrato>
<coeAjustado>?</coeAjustado>
<codTipoOperacion>?</codTipoOperacion>
<ajusteCredito>
<nroOpComercial>?</nroOpComercial>
<fechaLiquidacion>?</fechaLiquidacion>
<precioOperacion>?</precioOperacion>
<subTotal>?</subTotal>
<importeIva>?</importeIva>
<operacionConIva>?</operacionConIva>
<totalPesoNeto>?</totalPesoNeto>
<importes>
<importeReturn>
<importe>?</importe>
<concepto>?</concepto>
<alicuota>?</alicuota>
<ivaCalculado>?</ivaCalculado>
</importeReturn>
</importes>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<diasAlmacenaje>?</diasAlmacenaje>
<precioPKGdiario>?</precioPKGdiario>
<comisionGastosAdm>?</comisionGastosAdm>
<baseCalculo>?</baseCalculo>
<alicuotaIva>?</alicuotaIva>
</deduccion>
<importeIva>?</importeIva>
<importeDeduccion>?</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>?</totalDeduccion>
```

57 

```
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<baseCalculo>?</baseCalculo>
<alicuota>?</alicuota>
<nroCertificadoRetencion>?</nroCertificadoRetencion>
<fechaCertificadoRetencion>?</fechaCertificadoRetencion>
<importeCertificadoRetencion>?</importeCertificadoRetencion>
</retencion>
<importeRetencion>?</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>?</totalRetencion>
<totalRetencionAfip>?</totalRetencionAfip>
<totalOtrasRetenciones>?</totalOtrasRetenciones>
<totalNetoAPagar>?</totalNetoAPagar>
<totalIvaRg4310_18>?</totalIvaRg4310_18>
<totalPagoSegunCondicion>?</totalPagoSegunCondicion>
</ajusteCredito>
<ajusteDebito>
<nroOpComercial>?</nroOpComercial>
<fechaLiquidacion>?</fechaLiquidacion>
<precioOperacion>?</precioOperacion>
<subTotal>?</subTotal>
<importeIva>?</importeIva>
<operacionConIva>?</operacionConIva>
<totalPesoNeto>?</totalPesoNeto>
<importes>
<importeReturn>
<importe>?</importe>
<concepto>?</concepto>
<alicuota>?</alicuota>
<ivaCalculado>?</ivaCalculado>
</importeReturn>
</importes>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<diasAlmacenaje>?</diasAlmacenaje>
<precioPKGdiario>?</precioPKGdiario>
<comisionGastosAdm>?</comisionGastosAdm>
<baseCalculo>?</baseCalculo>
<alicuotaIva>?</alicuotaIva>
</deduccion>
<importeIva>?</importeIva>
<importeDeduccion>?</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>?</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<baseCalculo>?</baseCalculo>
<alicuota>?</alicuota>
<nroCertificadoRetencion>?</nroCertificadoRetencion>
<fechaCertificadoRetencion>?</fechaCertificadoRetencion>
```

58 

```
<importeCertificadoRetencion>?</importeCertificadoRetencion>
</retencion>
<importeRetencion>?</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>?</totalRetencion>
<totalRetencionAfip>?</totalRetencionAfip>
<totalOtrasRetenciones>?</totalOtrasRetenciones>
<totalNetoAPagar>?</totalNetoAPagar>
<totalIvaRg4310_18>?</totalIvaRg4310_18>
<totalPagoSegunCondicion>?</totalPagoSegunCondicion>
</ajusteDebito>
<totalesUnificados>
<subTotalDebCred>?</subTotalDebCred>
<totalBaseDeducciones>?</totalBaseDeducciones>
<subTotalGeneral>?</subTotalGeneral>
<ivaDeducciones>?</ivaDeducciones>
<iva105>?</iva105>
<iva21>?</iva21>
<retencionesGanancias>?</retencionesGanancias>
<retencionesIVA>?</retencionesIVA>
<importeOtrasRetenciones>?</importeOtrasRetenciones>
<importeNeto>?</importeNeto>
<ivaRG4310_18>?</ivaRG4310_18>
<pagoSCondicion>?</pagoSCondicion>
</totalesUnificados>
<coe>?</coe>
<estado>?</estado>
</ajusteUnificado>
<errores>
<error>
<codigo>?</codigo>
<descripcion>?</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>?</codigo>
<descripcion>?</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>?</codigo>
<descripcion>?</descripcion>
</evento>
</eventos>
</ajusteUnifReturn>
</wsl:ajustarUnificadoResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<mark><ajustarUnificadoResp></mark>** <mark>es del tipo</mark> **<mark>LpgAjustarUnificadoRespType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0059-03.png)


59 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|ajustarUnificadoRe<br>sp|Resultado del<br>requerimiento|S|LpgAjustarUnificadoReturnType|--|



**<ajusteUnifReturn>** es del tipo **LpgAjustarUnificadoReturnType.** Contiene todos los tags resultantes del procesamiento. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0060-02.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|ajusteUnificado|Tag contenedor<br>de todos los<br>datos<br>necesarios para<br>identificar que<br>el ajuste fue<br>aceptado y<br>registrado.|N|LpgAjusteUnificadoRespType|--|
|errores|Errores<br>resultantes del<br>procesamiento<br>de la<br>liquidación.<br>Pueden ser<br>propios del<br>negocio o de<br>aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de<br>formato de la<br>liquidación.|N|LpgArrErrorType|--|
|eventos|Posibles<br>eventos a<br>futuro<br>notificados<br>mediante este<br>tag. Ej, bajada<br>de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.3.3 Validaciones del Negocio** 

###### **Validaciones Excluyentes** 

Las validaciones implementadas sobre el ajuste son las mismas que se utilizan en el alta de una liquidación (liquidacionAutorizar). Las propias del método de ajuste son las siguientes: 

**<mark><ajusteBase>…</ajusteBase></mark>** 

60 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<coeAjustado>|1908|El COE informado <coeAjustado><br>debe estar asociado a una liquidación<br>previamente autorizada.|Rechaza|
|<coeAjustado>|1909|El COE informado <coeAjustado> no<br>debe tener un ajuste asociado activo|Rechaza|
|<coeAjustado>|1910|El COE informado <coeAjustado> no<br>puede corresponder a una liquidación<br>de Ajuste, es decir no pudo haber<br>sido generado por alguno de los<br>métodos de ajustes existentes.|Rechaza|
|<importeAjustar105><br><importeAjustar21>|1911|Si el vendedor es IVA Exento o<br>Responsable Monotributo no puede<br>enviar importe de ajuste con alícuota<br>al 10.5% ni 21%.|Rechaza|
|<coeAjustado><br><auth><cuit>|1510|El COE informado <coeAjustado><br>debe haber sido liquidado por la<br>misma CUIT que solicita el ajuste<br><auth><cuit>.|Rechaza|
|||El COE informado <coeAjustado>||
|<coeAjustado>|2115|está relacionado con un contrato que<br>ya fue ajustado.|Rechaza|
||1916|No es posible detallar certificados en<br>el ajuste si ya fueron<br>incluidos en la liquidaciónprimaria.|Rechaza|
|<coeAjustado>|1723|El coe no pertenece a una liquidación<br>primaria.|Rechaza|



###### **<mark><retenciones>…</retenciones></mark>** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<retenciones><br><coeAjustado>|1907|El ajuste de Credito no puede<br>ingresar retenciones por haber<br>finalizado el mes calendario de la<br>liquidacion.|Rechaza|
|<retenciones>|1853|Si la operación es Canje Total<br>solamente podrá informar<br>retenciones con concepto IB u<br>OG|Rechaza|



###### **<mark><certificados>…</certificados></mark>** 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<pesoNetoTotalCertificado>|1648|Se debe informar el peso neto<br>total del certificado.<br><pesoNetoTotalCertificado>|Rechaza|
|<coeAjustado><br><certificados>|2002|Si la liquidación original (COE<br>que se está ajustando) no tiene<br>certificados F1116 A o RT<br>asociados, estos deben ser<br>informados en el ajuste.|Rechaza|



61 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
||1719|El peso neto que se quiere<br>liquidar no puede superar el peso<br>neto total del certificado.|Rechaza|
||1720|El peso neto que se quiere<br>liquidar sumado a las<br>liquidaciones anteriores ya<br>realizadas no puede superar el<br>peso neto total del certificado.|Rechaza|
|<nroCertificadoDeposito>|1427|No se puede liquidar un<br>certificado de deposito de Retiro.|Rechaza|



|**Campo / Grupo**|**Código de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
||1918|Los kilos de los certificados<br>sumados deben coincidir con el<br>valor del campopeso neto a ajustar|Rechaza|
||1919|Es obligatorio cargar la misma o<br>menor cantidad de kilos para el<br>ceritificado de ajuste|Rechaza|
||1920|Alguno de los parámetros del<br>certificado(grano, campaña, cuits,<br>provincia, localidad) no coinciden<br>con los datos de la liquidación a la<br>cual se lo estaqueriendo asociar|Rechaza|
||1921|El certificado que esta en un ajuste<br>de crédito no puede estar en uno<br>de débitoyviceversa|Rechaza|
||1922|Los kilos disponibles del certificado<br>{0}son insuficientes.|Rechaza|
||1923|Uno de los certificados que intenta<br>ajustar, no pertenece a la<br>liquidacion que se esta ajustando o<br>no se asoció al ajuste.|Rechaza|
||1924|En el ajuste de crédito, los kilos a<br>ajustar no pueden ser superiores a<br>los kilos liquidados originalmente.<br>certificado|Rechaza|
||1925|No puede incluir nuevos certificados<br>ya que la liquidación que intenta<br>ajustar ya tiene certificados<br>asociados|Rechaza|
||1926|Debe informar los certificados ya<br>que la liquidación que intenta<br>ajustar no tiene certificados<br>asociados|Rechaza|
||1927|Si informa diferencia de peso neto,<br>debe informar el detalle de<br>certificados.|Rechaza|
||1928|Los kilos sumados de los<br>certificados que intenta asociar<br>debe ser igual a los kilos de la<br>liquidación original|Rechaza|



62 

|**Campo / Grupo**|**Código de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
||1929|Si la diferencia de peso neto es<br>mayor a cero debe enviar el detalle<br>de ajustepor certificado.|Rechaza|
||1930|Todos los certificados asociados<br>deben tener la misma campaña. El<br>siguiente certificado no tiene la<br>misma campaña que otro de los<br>certificados asociados|Rechaza|
||1931|El certificado asociado no puede ser<br>de retiro|Rechaza|
||1932|El certificado asociado no es válido,<br>sólo se permite certificados<br>electrónicos|Rechaza|
||1933|El certificado tiene una cuit de un<br>corredor que no se corresponde con<br>la liquidaciónque intenta realizar|Rechaza|
||1934|Los kilos sumados de los<br>certificados asociados a liquidación<br>de ajuste de débito, mas los kilos<br>de la liquidación de ajuste de<br>crédito deben ser iguales a los kilos<br>declarados en la liquidación<br>anticipada original.|Rechaza|
||3404|La CUIT ingresada como receptor<br>no esta registrado en RUCA y no es<br>productor, además la CUIT<br>ingresada como<br>receptor/depositante no registra<br>presentacion de Capacidad<br>productiva o no registra un contrato<br>de Aparcería.|Rechaza|
||4300|Debe informar al menos un<br>concepto para realizar un ajuste<br>monetario.|Rechaza|



###### **2.4.3.4 Ejemplo** 

###### **Ejemplo 1: Se envía una solicitud de ajuste a una liquidación que ya fue ajustada, es decir el COE indicado en coeAjustado ya fue ajustado.** 

###### Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:ajustarUnificadoReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>99999999999</cuit>
</auth>
<ajusteBase>
<ptoEmision>55</ptoEmision>
<nroOrden>1</nroOrden>
<coeAjustado>330100006706</coeAjustado>
```

63 

```
<certificados>
<certificado>
<tipoCertificadoDeposito>1</tipoCertificadoDeposito>
<nroCertificadoDeposito>100000009</nroCertificadoDeposito>
<pesoNeto>10000</pesoNeto>
<pesoNetoTotalCertificado>10000</pesoNetoTotalCertificado>
<codLocalidadProcedencia>1</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<campania>1213</campania>
<fechaCierre>2013-04-15</fechaCierre>
</certificado>
</certificados>
</ajusteBase>
<ajusteCredito>
<diferenciaPesoNeto>1000</diferenciaPesoNeto>
<diferenciaPrecioOperacion>100</diferenciaPrecioOperacion>
<codGrado>G2</codGrado>
<valGrado>1.0</valGrado>
<factor>100</factor>
<diferenciaPrecioFleteTn>10</diferenciaPrecioFleteTn>
<datosAdicionales>'AJUSTE CRED UNIF'</datosAdicionales>
<conceptoImporteIva0>'Alicuota Cero'</conceptoImporteIva0>
<importeAjustarIva0>900</importeAjustarIva0>
<conceptoImporteIva105>'Alic Diez'</conceptoImporteIva105>
<importeAjustarIva105>800</importeAjustarIva105>
<conceptoImporteIva21>'Alic Veintiuno'</conceptoImporteIva21>
<importeAjustarIva21>700</importeAjustarIva21>
<deducciones>
<deduccion>
<codigoConcepto>AL</codigoConcepto>
<detalleAclaratorio>'Deduc Alm'</detalleAclaratorio>
<diasAlmacenaje>1</diasAlmacenaje>
<precioPKGdiario>0.01</precioPKGdiario>
<comisionGastosAdm>1.0</comisionGastosAdm>
<baseCalculo>1000</baseCalculo>
<alicuotaIva>10.5</alicuotaIva>
</deduccion>
</deducciones>
<retenciones>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>'Ret IVA'</detalleAclaratorio>
<baseCalculo>1000</baseCalculo>
<alicuota>8</alicuota>
</retencion>
</retenciones>
</ajusteCredito>
<ajusteDebito>
<diferenciaPesoNeto>500</diferenciaPesoNeto>
<diferenciaPrecioOperacion>100</diferenciaPrecioOperacion>
<codGrado>G2</codGrado>
<valGrado>1.0</valGrado>
<factor>100</factor>
<diferenciaPrecioFleteTn>0.01</diferenciaPrecioFleteTn>
<datosAdicionales>'AJUSTE DEB UNIFICADO</datosAdicionales>
<conceptoImporteIva0>'Alic 0'</conceptoImporteIva0>
<importeAjustarIva0>250</importeAjustarIva0>
<conceptoImporteIva105>'Alic 10.5'</conceptoImporteIva105>
<importeAjustarIva105>200</importeAjustarIva105>
<conceptoImporteIva21>'Alic 21'</conceptoImporteIva21>
<importeAjustarIva21>50</importeAjustarIva21>
<deducciones>
```

64 

```
<deduccion>
<codigoConcepto>AL</codigoConcepto>
<detalleAclaratorio>'Deduc Alm'</detalleAclaratorio>
<diasAlmacenaje>1</diasAlmacenaje>
<precioPKGdiario>0.01</precioPKGdiario>
<comisionGastosAdm>1.0</comisionGastosAdm>
<baseCalculo>500</baseCalculo>
<alicuotaIva>10.5</alicuotaIva>
</deduccion>
</deducciones>
<retenciones>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>'Ret IVA'</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>8</alicuota>
</retencion>
</retenciones>
</ajusteDebito>
</wsl:ajustarUnificadoReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:ajustarUnificadoResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<ajusteUnifReturn>
<errores>
<error>
<codigo>1909</codigo>
<descripcion>El coe ya registra un ajuste
activo.</descripcion>
</error>
</errores>
</ajusteUnifReturn>
</ns2:ajustarUnificadoResp>
</S:Body>
</S:Envelope>
```

###### **Ejemplo 2: Se envía una solicitud de ajuste a la siguiente liquidación primaria de granos** 

Resultado de la consulta liquidacionXCoeConsultar, del COE que se quiere Ajustar: 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:liqConsXCoeResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<liqConsReturn>
<liquidacion>
<ptoEmision>2</ptoEmision>
<nroOrden>18</nroOrden>
<cuitComprador>99999999999</cuitComprador>
<nroActComprador>41</nroActComprador>
<nroIngBrutoComprador>99999999999</nroIngBrutoComprador>
<codTipoOperacion>1</codTipoOperacion>
<esLiquidacionPropia>N</esLiquidacionPropia>
<esCanje>N</esCanje>
```

65 

```
<codPuerto>14</codPuerto>
<desPuertoLocalidad>DETALLE PUERTO</desPuertoLocalidad>
<codGrano>31</codGrano>
<cuitVendedor>30000000007</cuitVendedor>
<nroIngBrutoVendedor>30000000007</nroIngBrutoVendedor>
<actuaCorredor>N</actuaCorredor>
<liquidaCorredor>N</liquidaCorredor>
<fechaPrecioOperacion>2013-03-05-03:00</fechaPrecioOperacion>
<precioRefTn>1000</precioRefTn>
<codGradoRef>G2</codGradoRef>
<codGradoEnt>G2</codGradoEnt>
<valGradoEnt>1</valGradoEnt>
<factorEnt>100</factorEnt>
<precioFleteTn>1</precioFleteTn>
<contProteico>20</contProteico>
<alicIvaOperacion>10.5</alicIvaOperacion>
<campaniaPPal>1213</campaniaPPal>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<datosAdicionales>DATOS ADICIONALES</datosAdicionales>
<certificados>
<certificado>
<tipoCertificadoDeposito>5</tipoCertificadoDeposito>
<nroCertificadoDeposito>4800009970</nroCertificadoDeposito>
<pesoNeto>10000</pesoNeto>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<campania>1213</campania>
<fechaCierre>2013-01-13-03:00</fechaCierre>
</certificado>
</certificados>
</liquidacion>
<autorizacion>
<ptoEmision>2</ptoEmision>
<nroOrden>18</nroOrden>
<codTipoOperacion>1</codTipoOperacion>
<nroOpComercial>0</nroOpComercial>
<fechaLiquidacion>2013-07-23-03:00</fechaLiquidacion>
<precioOperacion>0.999</precioOperacion>
<subTotal>9990</subTotal>
<importeIva>1048.95</importeIva>
<operacionConIva>11038.95</operacionConIva>
<totalPesoNeto>10000</totalPesoNeto>
<totalDeduccion>0</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>DETALLE DE
GANANCIAS</detalleAclaratorio>
<baseCalculo>0</baseCalculo>
<alicuota>2</alicuota>
</retencion>
<importeRetencion>0.00</importeRetencion>
</retencionReturn>
<retencionReturn>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>DETALLE DE
IVA</detalleAclaratorio>
```

66 

```
<baseCalculo>1000</baseCalculo>
<alicuota>8</alicuota>
</retencion>
<importeRetencion>80.00</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>80</totalRetencion>
<totalRetencionAfip>80</totalRetencionAfip>
<totalOtrasRetenciones>0</totalOtrasRetenciones>
<totalNetoAPagar>10958.95</totalNetoAPagar>
<totalIvaRg4310_18>968.95</totalIvaRg4310_18>
<totalPagoSegunCondicion>9990</totalPagoSegunCondicion>
<coe>330100006737</coe>
<estado>AC</estado>
</autorizacion>
</liqConsReturn>
</ns2:liqConsXCoeResp>
</S:Body>
</S:Envelope>
```

El ajuste de crédito consiste en: 

La diferencia del Peso Neto es 100, del precio de referencia es 100 y del precio del flete es 0.1. El Factor es 90 y el grado 1.01 

No se ajusta el importe subtotal 

El ajuste de débito consiste en: 

La diferencia del Peso Neto es 1000. El precio de referencia y del flete no se ajustan. factor es 100 y el valor del grado es 1, es decir se mantienen igual que la original. 

El 

Se ajusta el importe subtotal por 1000 con alícuota de IVA 0% y por 1000 con alícuota al 10.5% 

También  se  ajustan  las  retenciones  de  IVA  con  una  base  de  cálculo  de  100  y  las deducciones con base de cálculo 100 y alícuota al 10.5% 

El request para el ajuste unificado sería: 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:ajustarUnificadoReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>99999999999</cuit>
</auth>
<ajusteBase>
<ptoEmision>44</ptoEmision>
<nroOrden>3</nroOrden>
<coeAjustado>330100006737</coeAjustado>
</ajusteBase>
<ajusteCredito>
<diferenciaPesoNeto>100</diferenciaPesoNeto>
<diferenciaPrecioOperacion>100</diferenciaPrecioOperacion>
<codGrado>G1</codGrado>
<valGrado>1.01</valGrado>
```

67 

```
<factor>90</factor>
<diferenciaPrecioFleteTn>0.1</diferenciaPrecioFleteTn>
</ajusteCredito>
<ajusteDebito>
<diferenciaPesoNeto>1000</diferenciaPesoNeto>
<diferenciaPrecioOperacion>0</diferenciaPrecioOperacion>
<codGrado>G2</codGrado>
<valGrado>1</valGrado>
<factor>100</factor>
<diferenciaPrecioFleteTn>0.</diferenciaPrecioFleteTn>
<importeAjustarIva0>1000</importeAjustarIva0>
<importeAjustarIva105>1000</importeAjustarIva105>
<deducciones>
<deduccion>
<codigoConcepto>OD</codigoConcepto>
<detalleAclaratorio>'Otras
Deducciones'</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuotaIva>10.5</alicuotaIva>
</deduccion>
</deducciones>
<retenciones>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>'Ret IVA'</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>8</alicuota>
</retencion>
</retenciones>
</ajusteDebito>
</wsl:ajustarUnificadoReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response `<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:ajustarUnificadoResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/"> <ajusteUnifReturn> <ajusteUnificado> <ptoEmision>44</ptoEmision> <nroOrden>3</nroOrden> <coeAjustado>330100006737</coeAjustado> <codTipoOperacion>1</codTipoOperacion> <ajusteCredito> <nroOpComercial>0</nroOpComercial> <fechaLiquidacion>2013-07-23-03:00</fechaLiquidacion> <precioOperacion>0.817</precioOperacion> <subTotal>1899.72</subTotal> <importeIva>199.47</importeIva> <operacionConIva>2099.19</operacionConIva> <totalPesoNeto>100</totalPesoNeto> <importes/> <deducciones/> <totalDeduccion>0</totalDeduccion> <retenciones/> <totalRetencion>0.00</totalRetencion> <totalRetencionAfip>0.00</totalRetencionAfip> <totalOtrasRetenciones>0.00</totalOtrasRetenciones> <totalNetoAPagar>2099.19</totalNetoAPagar>` 

68 

```
<totalIvaRg4310_18>199.47</totalIvaRg4310_18>
<totalPagoSegunCondicion>1899.72</totalPagoSegunCondicion>
</ajusteCredito>
<ajusteDebito>
<nroOpComercial>0</nroOpComercial>
<fechaLiquidacion>2013-07-23-03:00</fechaLiquidacion>
<precioOperacion>0.999</precioOperacion>
<subTotal>2999.00</subTotal>
<importeIva>209.90</importeIva>
<operacionConIva>3208.90</operacionConIva>
<totalPesoNeto>1000</totalPesoNeto>
<importes>
<importeReturn>
<importe>1000</importe>
<alicuota>0</alicuota>
<ivaCalculado>0.00</ivaCalculado>
</importeReturn>
<importeReturn>
<importe>1000</importe>
<alicuota>10.5</alicuota>
<ivaCalculado>105.00</ivaCalculado>
</importeReturn>
</importes>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>OD</codigoConcepto>
<detalleAclaratorio>'Otras
Deducciones'</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuotaIva>10.5</alicuotaIva>
</deduccion>
<importeIva>10.50</importeIva>
<importeDeduccion>110.50</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>110.50</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>'Ret IVA'</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>8</alicuota>
</retencion>
<importeRetencion>8.00</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>8.00</totalRetencion>
<totalRetencionAfip>8.00</totalRetencionAfip>
<totalOtrasRetenciones>0.00</totalOtrasRetenciones>
<totalNetoAPagar>3090.40</totalNetoAPagar>
<totalIvaRg4310_18>201.90</totalIvaRg4310_18>
<totalPagoSegunCondicion>2888.50</totalPagoSegunCondicion>
</ajusteDebito>
<totalesUnificados>
<subTotalDebCred>1099.28</subTotalDebCred>
<totalBaseDeducciones>100</totalBaseDeducciones>
<subTotalGeneral>999.28</subTotalGeneral>
<ivaDeducciones>10.50</ivaDeducciones>
<iva105>10.43</iva105>
<iva21>0</iva21>
```

69 

```
<retencionesGanancias>0</retencionesGanancias>
<retencionesIVA>8.00</retencionesIVA>
<importeOtrasRetenciones>0</importeOtrasRetenciones>
<importeNeto>991.21</importeNeto>
<ivaRG4310_18>2.43</ivaRG4310_18>
<pagoSCondicion>988.78</pagoSCondicion>
</totalesUnificados>
<coe>330100007000</coe>
<estado>AC</estado>
</ajusteUnificado>
<errores/>
</ajusteUnifReturn>
</ns2:ajustarUnificadoResp>
</S:Body>
</S:Envelope>
```

###### **<u>Ajuste de crédito <ajusteCredito>:</u>** 

Para determinar el ajuste de la operación primero se calculan los importes ajustados, siendo estos la diferencia entre los valores indicados en la liquidación original menos los valores ingresados en el ajuste. 

Peso (kgr) ajustado  = Peso Neto de la liquidación Original menos la Diferencia Peso Neto indicada en el ajuste.  <totalPesoNeto> - <diferenciaPesoNeto>. 

10000 – 100 = 9900 

_Nota:  En  caso  que  los  kilogramos  a  ajustar  sean  0,  los  cálculos  donde  intervengan  los kilogramos para la liquidación de ajuste se tomarán de los ya declarados en la Liquidación Primaria de Granos Original que se está ajustando._ 

Precio de referencia ajustado =  Precio de referencia de la Original menos la Diferencia de Precio informada en el ajuste. <precioRefTn> - <diferenciaPrecioOperacion> 

1000 – 100 = 900 

El grado y factor es el indicado en el Ajuste, 1.01 y 90 respectivamente. 

Precio de flete ajustado = Precio del flete indicado en la original menos la diferencia del Precio del Flete indicado en el ajuste. <precioFleteTn> -<diferenciaPrecioFleteTn> 

1 – 0.1 = 0.9 

Con los valores obtenidos se determina el precio de la operación ajustada,  que resulta del precio de referencia ajustado por el grado por el factor/100 menos el flete ajustado todo dividido por 1000. 

[(900 * 90/100 * 1.01) – 0.9] / 1000 = 0.817 

El subtotal ajustado es el precio de la operación ajustado por el peso ajustado. 

0.817 * 9900 = 8090.28 

Obtenido el subtotal ajustado, se determinan los importes del ajuste. Siendo: 

El **subtotal  del  ajuste** <subTotal>  es  el  subtotal  de  la  liquidación  original  menos  el 

70 

subtotal ajustado. 

Subtotal del Ajuste es:  9990.00 – 8090.28 = 1899.72 

La alícuota de IVA de la operación es la alícuota indicada en la liquidación original. 

En este caso no se ingresaron ajustes por importe: <importeAjustarIva0>, <importeAjustarIva105> ni <importeAjustarIva21>. 

El **importe  de  IVA** <importeIva>,  es el  subtotal del  Ajuste  por  alícuota  de  IVA  de  la operación dividido 100. <subTotal> * 10.5 / 100 

1899.72 * 10.5 /100 = 199.47 

La **operación  con  IVA** <operacionConIva>  resulta  de  sumar  el  subtotal  y  el  IVA  del ajuste. <subTotal> + <importeIva> 

1899.72 + 199.47 = 2099.19 

El  resto  de  las  variables  (deducciones,  retenciones,  importe  neto,  IVA  RG  2300  y  pago según condiciones) se calculan del mismo modo que en la liquidación primaria original. 

Las deducciones y retenciones tiene valor cero dado que no fueron ajustadas. 

El **importe neto a pagar** <totalNetoAPagar> es el importe de la operación con IVA menos el total de las deducciones menos el importe total de las retenciones. 

2099.19 - 0 – 0 = 2099.19 

El **importe de IVA RG 4310** <ivaRG4310_18> es el importe de IVA menos importe de las retenciones de IVA. 

199.47 – 0 = 199.47 

**Pago según condiciones** <pagoSCondicion> es el importe neto a pagar menos el importe de IVA RG 2300. 

2099.19 – 199.47 = 1899.72 

###### **<u>Ajuste de débito <ajusteDebito>:</u>** 

Se efectúa el mismo procedimiento que en ajuste de crédito pero con las siguientes diferencias: 

- los importes ajustados se determinan sumando las diferencias ingresadas en el ajuste con los valores ingresados en la liquidación original. 

- el importe subtotal del ajuste se determina restando el subtotal ajustado menos el subtotal de la liquidación primaria original 

Entonces según lo indicado los valores son: 

Peso ajustado  es: 10000 + 1000 = 11000 Precio ajustado es: 1000 + 0 = 1000 Factor y Grado son 100 y 1 respectivamente no se modificaron Flete ajustado es: 1 + 0 = 1 

El precio de la operación ajustado es: [(1000 * 100/100 * 1) – 1] / 1000 = 0.999 

71 

El subtotal ajustado es: 0.999 * 11000 = 10989.00 

El subtotal del ajuste es el subtotal ajustado – el subtotal de la liquidación original, 10989.00 – 9990.00 = 999.00 

Sobre este subtotal se aplica la alícuota de IVA de la operación (10.5%), siendo el importe de IVA calculado 104.9- 

En el ajuste de débito se ingresaron ajustes por importe subtotal con alícuota de IVA al 0% <importeAjustarIva0>  y  al  10.5%  <importeAjustarIva105>.  Entonces el  subtotal  y  el importe de IVA son: 

**Subtotal del ajuste** <subTotal>,  999.00 + 1000 + 1000 = 2999.00 

El **importe de IVA** <importeIva> es igual a la sumatoria de los importes de IVA calculados para cada una de las alícuotas. 104.9 + 105.00 (es el importe de IVA al 10.5% de 1000 ingresado en importeAjustarIva105) = 209.9 

**Operación con IVA** , <subTotal> + <importeIva>, 2999.00 + 209.9 = 3208.90 

En este caso se ingresaron retenciones y deducciones, las mismas se calculan al igual que en la liquidación primaria original. 

El **importe neto a pagar** <totalNetoAPagar> es el importe de la operación con IVA menos el total de las deducciones menos el importe total de las retenciones, 3208.90 – 110.5 – 8 = 3090.40 

El **importe de IVA RG 4310** <ivaRG4310_18> es el importe de IVA menos importe de las retenciones de IVA, 209.9 – 8  = 201.90 

**Pago según condiciones** <pagoSCondicion> es el importe neto a pagar menos el importe de IVA RG 2300,  3090.40 – 201.90 = 2888.5 

###### **<u>Totales Unificados  <totalesUnificados></u>** 

**Subtotal <subTotalDebCred>** es el Subtotal del Ajuste de Débito menos el Subtotal del Ajuste de Crédito. [<ajusteDebito> <subTotal> - <ajusteCredito> <subTotal>]. 

2999.90 – 1899.72 = 1099.28 

**Total Base Deducciones  (deducciones sin IVA) <totalBaseDeducciones>** es la Sumatoria de las bases de cálculo de las deducciones de débito menos la sumatoria de las bases de cálculo deducciones Crédito. [∑<ajusteDebito> <deduccion><baseCalculo> - ∑<ajusteCredito><deduccion><baseCalculo>] 

100 – 0 = 100 

**Subtotal Gral  <subTotalGeneral>** es el subtotal menos el total de las deducciones sin IVA.  [<subTotalDebCred> - <totalBaseDeducciones>] 

1099.28 – 100 = 999.28 

**IVA de las Deducciones <ivaDeducciones>** es la Sumatoria del IVA de las deducciones 

72 

del ajuste de Debito menos Sumatoria del IVA de las deducciones del ajuste de Crédito. [∑<ajusteDebito><deduccionReturn> <importeIva> - ∑<ajusteCredito><deduccionReturn><importeIva>] 

10.5 – 0 = 10.5 

**IVA  10.5%  <iva105>** es la  Sumatoria de los importes de IVA al 10.5% del ajuste de débito menos sumatoria de los importes de IVA al 10.5% del ajuste de crédito, solamente cuando la alícuota es al 10.5 %. 

104.90 + 105.00 – (199.47 + 0) =  10.43 

**IVA  21%  <iva21>** es la  Sumatoria de los importes de IVA al 21% del ajuste de débito menos sumatoria de los importes de IVA al 21% del ajuste de crédito, solamente cuando la alícuota es al 21 

0 + 0 – (0 + 0) =  0 

**Retenciones GCIAS <retencionesGanancias>** es el mporte de las retenciones de Ganancias del ajuste de  débito menos el importe de las retenciones de Ganancias del ajuste de crédito. [<ajusteDebito><retencionReturn> <importeRetencion> - <ajusteCredito><retencionReturn> <importeRetencion>] *Solo cuando <codigoConcepto>=RG 

0 – 0 = 0 

**Retenciones IVA <retencionesIVA>** es el Importe de las retenciones de IVA del ajuste de débito menos el importe de las retenciones de IVA del ajuste de crédito. [<ajusteDebito><retencionReturn><importeRetencion> - <ajusteCredito><retencionReturn><importeRetencion>] *Solo cuando <codigoConcepto>=RI 

8 – 0 = 8 

**Otras Retenciones <importeOtrasRetenciones>** es el importe de las retenciones (que no sean de IVA ni de Ganancias) del ajuste de  débito menos el importe de las retenciones (que no sean de IVA ni de Ganancias) del ajuste de crédito. [<ajusteDebito><retencionReturn><importeRetencion> - <ajusteCredito><retencionReturn><importeRetencion>] *Solo cuando <codigoConcepto> es distinto a RI y RG 

0 – 0 = 0 

**Importe Neto <importeNeto>** es el Subtotal General más IVA 10.5% más IVA 21% menos IVA de las Deducciones menos Retención de Ganancias menos Retención de IVA menos Otras Retenciones. [<subTotalGeneral> + <iva105> + <iva21> - <ivaDeducciones> - <retencionesGanancias> - <retencionesIVA> - <importeOtrasRetenciones>] 

999.28 + 10.43 + 0 – 10.5 – 0 – 8 – 0 = 991.21 

**IVA 4310/2018 <ivaRG4310_18>:** es el importe de IVA 10.5% más el importe de IVA 21 menos el importe de Retención de IVA [<iva105> + <iva21> -<retencionesIVA>] 

73 

10.43 + 0 – 8 =  2.43 

**Pago según condiciones <pagoSCondicion** > es el pago según condiciones del ajuste de débito menos el pago según condiciones del ajuste de crédito [<ajusteDebito> <totalPagoSegunCondicion> - <ajusteCredito> <totalPagoSegunCondicion>] 

2888.50 – 1899.72 = 988.78 

##### **<mark>2.4.4 Ajustar Contrato  (liquidacionAjustarContrato)</mark>** 

Por medio del método liquidacionAjustarContrato se podrá realizar un ajuste único para todas las liquidaciones activas  relacionadas a un contrato, que no tenga un ajuste relacionado activo. 

Si una liquidación asociada a un determinado  contrato fue ajustada  mediante el método liquidacionAjustarUnificado,  ese  contrato  no  podrá  ser  ajustado mediante el  método liquidacionAjustarContrato, se deberán ajustar individualmente cada una de las liquidaciones originales de corresponder y viceversa, es decir si se ajustó un contrato luego no podrán ajustarse las liquidaciones individualmente. 

###### **2.4.4.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:ajustarContratoReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>?</cuit>
</auth>
<ajusteBase>
<ptoEmision>?</ptoEmision>
<nroOrden>?</nroOrden>
<nroContrato>?</nroContrato>
<certificados>
<certificado>
<tipoCertificadoDeposito>?</tipoCertificadoDeposito>
<nroCertificadoDeposito>?</nroCertificadoDeposito>
<pesoNeto>?</pesoNeto>
<pesoNetoTotalCertificado>?</pesoNetoTotalCertificado>
<codLocalidadProcedencia>?</codLocalidadProcedencia>
<codProvProcedencia>?</codProvProcedencia>
<campania>?</campania>
<fechaCierre>?</fechaCierre>
</certificado>
</certificados>
<actividad>?</actividad>
<codGrano>?</codGrano>
<cuitVendedor>?</cuitVendedor>
<cuitCorredor>?</cuitCorredor>
<cuitComprador>?</cuitComprador>
<precioRefTn>?</precioRefTn>
<codGradoEnt>?</codGradoEnt>
<valGradoEnt>?</valGradoEnt>
<precioFleteTn>?</precioFleteTn>
<codPuerto>?</codPuerto>
```

74 

```
<desPuertoLocalidad>?</desPuertoLocalidad>
<codLocalidad>?</codLocalidad>
<codProv>?</codProv>
</ajusteBase>
<ajusteCredito>
<!--Optional:-->
<certificados>
<!--1 or more repetitions:-->
<certificado>
<coe>?</coe>
<pesoAjustado>?</pesoAjustado>
</certificado>
</certificados>
<datosAdicionales>?</datosAdicionales>
<opcionales>
<opcional>
<codigo>?</codigo>
<descripcion>?</descripcion>
</opcional>
</opcionales>
<conceptoImporteIva0>?</conceptoImporteIva0>
<importeAjustarIva0>?</importeAjustarIva0>
<conceptoImporteIva105>?</conceptoImporteIva105>
<importeAjustarIva105>?</importeAjustarIva105>
<conceptoImporteIva21>?</conceptoImporteIva21>
<importeAjustarIva21>?</importeAjustarIva21>
<deducciones>
<deduccion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<diasAlmacenaje>?</diasAlmacenaje>
<precioPKGdiario>?</precioPKGdiario>
<comisionGastosAdm>?</comisionGastosAdm>
<baseCalculo>?</baseCalculo>
<alicuotaIva>?</alicuotaIva>
</deduccion>
</deducciones>
<retenciones>
<retencion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<baseCalculo>?</baseCalculo>
<alicuota>?</alicuota>
<nroCertificadoRetencion>?</nroCertificadoRetencion>
<fechaCertificadoRetencion>?</fechaCertificadoRetencion>
<importeCertificadoRetencion>?</importeCertificadoRetencion>
</retencion>
</retenciones>
</ajusteCredito>
<ajusteDebito>
<!--Optional:-->
<certificados>
<!--1 or more repetitions:-->
<certificado>
<coe>?</coe>
<pesoAjustado>?</pesoAjustado>
</certificado>
</certificados>
<datosAdicionales>?</datosAdicionales>
<opcionales>
<opcional>
<codigo>?</codigo>
```

75 

```
<descripcion>?</descripcion>
</opcional>
</opcionales>
<conceptoImporteIva0>?</conceptoImporteIva0>
<importeAjustarIva0>?</importeAjustarIva0>
<conceptoImporteIva105>?</conceptoImporteIva105>
<importeAjustarIva105>?</importeAjustarIva105>
<conceptoImporteIva21>?</conceptoImporteIva21>
<importeAjustarIva21>?</importeAjustarIva21>
<deducciones>
<deduccion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<diasAlmacenaje>?</diasAlmacenaje>
<precioPKGdiario>?</precioPKGdiario>
<comisionGastosAdm>?</comisionGastosAdm>
<baseCalculo>?</baseCalculo>
<alicuotaIva>?</alicuotaIva>
</deduccion>
</deducciones>
<retenciones>
<retencion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<baseCalculo>?</baseCalculo>
<alicuota>?</alicuota>
<nroCertificadoRetencion>?</nroCertificadoRetencion>
<fechaCertificadoRetencion>?</fechaCertificadoRetencion>
<importeCertificadoRetencion>?</importeCertificadoRetencion>
</retencion>
</retenciones>
</ajusteDebito>
</wsl:ajustarContratoReq>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<ajustarContratoReq>** es del tipo **<LpgAjusteContratoReqType>.** Contiene información referente al ajuste del contrato. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0076-03.png)


|**Campo /**<br>**Grupo **|**Descripción**|**Oblig**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Contiene información<br>referente a la<br>autenticación|S|LpgAuthType|--|
|ajusteBase|Contiene información<br>referente al contrato a<br>ajustar.|S|LpgAjusteContratoBaseType|--|
|ajusteCredito|Contiene información<br>referente al ajuste de|N|LpgAjustePorImporteType|--|



76 

|**Campo /**<br>**Grupo **|**Descripción**|**Oblig**|**Tipo**|**Longitud**|
|---|---|---|---|---|
||crédito||||
||Contiene información||||
|ajusteDebito|referente al ajuste de<br>débito|N|LpgAjustePorImporteType|--|



###### **2.4.4.2  Mensaje de Respuesta** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:ajustarContratoResp>
<ajusteContratoReturn>
<ajusteContrato>
<ptoEmision>?</ptoEmision>
<nroOrden>?</nroOrden>
<nroContrato>?</nroContrato>
<coeAjustado>?</coeAjustado>
<codTipoOperacion>?</codTipoOperacion>
<ajusteCredito>
<nroOpComercial>?</nroOpComercial>
<fechaLiquidacion>?</fechaLiquidacion>
<precioOperacion>?</precioOperacion>
<subTotal>?</subTotal>
<importeIva>?</importeIva>
<operacionConIva>?</operacionConIva>
<totalPesoNeto>?</totalPesoNeto>
<importes>
<importeReturn>
<importe>?</importe>
<concepto>?</concepto>
<alicuota>?</alicuota>
<ivaCalculado>?</ivaCalculado>
</importeReturn>
</importes>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<diasAlmacenaje>?</diasAlmacenaje>
<precioPKGdiario>?</precioPKGdiario>
<comisionGastosAdm>?</comisionGastosAdm>
<baseCalculo>?</baseCalculo>
<alicuotaIva>?</alicuotaIva>
</deduccion>
<importeIva>?</importeIva>
<importeDeduccion>?</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>?</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<baseCalculo>?</baseCalculo>
<alicuota>?</alicuota>
```

77 

```
<nroCertificadoRetencion>?</nroCertificadoRetencion>
<fechaCertificadoRetencion>?</fechaCertificadoRetencion>
<importeCertificadoRetencion>?</importeCertificadoRetencion>
</retencion>
<importeRetencion>?</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>?</totalRetencion>
<totalRetencionAfip>?</totalRetencionAfip>
<totalOtrasRetenciones>?</totalOtrasRetenciones>
<totalNetoAPagar>?</totalNetoAPagar>
<totalIvaRg4310_18>?</totalIvaRg4310_18>
<totalPagoSegunCondicion>?</totalPagoSegunCondicion>
</ajusteCredito>
<ajusteDebito>
<nroOpComercial>?</nroOpComercial>
<fechaLiquidacion>?</fechaLiquidacion>
<precioOperacion>?</precioOperacion>
<subTotal>?</subTotal>
<importeIva>?</importeIva>
<operacionConIva>?</operacionConIva>
<totalPesoNeto>?</totalPesoNeto>
<importes>
<importeReturn>
<importe>?</importe>
<concepto>?</concepto>
<alicuota>?</alicuota>
<ivaCalculado>?</ivaCalculado>
</importeReturn>
</importes>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<diasAlmacenaje>?</diasAlmacenaje>
<precioPKGdiario>?</precioPKGdiario>
<comisionGastosAdm>?</comisionGastosAdm>
<baseCalculo>?</baseCalculo>
<alicuotaIva>?</alicuotaIva>
</deduccion>
<importeIva>?</importeIva>
<importeDeduccion>?</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>?</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<baseCalculo>?</baseCalculo>
<alicuota>?</alicuota>
<nroCertificadoRetencion>?</nroCertificadoRetencion>
<fechaCertificadoRetencion>?</fechaCertificadoRetencion>
<importeCertificadoRetencion>?</importeCertificadoRetencion>
</retencion>
<importeRetencion>?</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>?</totalRetencion>
<totalRetencionAfip>?</totalRetencionAfip>
```

78 

```
<totalOtrasRetenciones>?</totalOtrasRetenciones>
<totalNetoAPagar>?</totalNetoAPagar>
<totalIvaRg4310_18>?</totalIvaRg4310_18>
<totalPagoSegunCondicion>?</totalPagoSegunCondicion>
</ajusteDebito>
<totalesUnificados>
<subTotalDebCred>?</subTotalDebCred>
<totalBaseDeducciones>?</totalBaseDeducciones>
<subTotalGeneral>?</subTotalGeneral>
<ivaDeducciones>?</ivaDeducciones>
<iva105>?</iva105>
<iva21>?</iva21>
<retencionesGanancias>?</retencionesGanancias>
<retencionesIVA>?</retencionesIVA>
<importeOtrasRetenciones>?</importeOtrasRetenciones>
<importeNeto>?</importeNeto>
<ivaRG4310_18>?</ivaRG4310_18>
<pagoSCondicion>?</pagoSCondicion>
</totalesUnificados>
<coe>?</coe>
<estado>?</estado>
</ajusteContrato>
<errores>
<error>
<codigo>?</codigo>
<descripcion>?</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>?</codigo>
<descripcion>?</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>?</codigo>
<descripcion>?</descripcion>
</evento>
</eventos>
</ajusteContratoReturn>
</wsl:ajustarContratoResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<mark><ajustarContratoResp></mark>** <mark>es del tipo</mark> **<mark>LpgAjustarContratoRespType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0079-03.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|AjustarContratoRe<br>sp|Resultado del<br>requerimiento|S|LpgAjustarContratoRespType|--|



**<ajusteContratoReturn>** es del tipo **LpgAjusteContratoReturnType.** Contiene todos los tags resultantes del procesamiento. 

79 


![](images/WSLiquiGranos__manual-wslpg.pdf-0080-00.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|ajusteContrato|Tag contenedor<br>de todos los<br>datos<br>necesarios para<br>identificar que<br>el ajuste fue<br>aceptado y<br>registrado.|N|LpgAjusteUnificadoRespType|--|
|errores|Errores<br>resultantes del<br>procesamiento<br>de la<br>liquidación.<br>Pueden ser<br>propios del<br>negocio o de<br>aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de<br>formato de la<br>liquidación.|N|LpgArrErrorType|--|
|eventos|Posibles<br>eventos a<br>futuro<br>notificados<br>mediante este<br>tag. Ej, bajada<br>de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.4.3 Validaciones del Negocio** 

###### **Validaciones Excluyentes** 

Las validaciones implementadas sobre el ajuste son las mismas que se utilizan en el alta de una liquidación (liquidacionAutorizar). Las propias del método de ajuste son las siguientes: 

###### **<mark><ajusteBase>…</ajusteBase></mark>** 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<nroContrato><br><cuitComprador><br><cuitVendedor><br><cuitCorredor><br><codGrano>|2100|El contrato informado debe estar<br>registrado bajo el régimen de<br>Registración de Contratos.  Los datos<br>informados en la liquidación para<br>cuitComprador, cuitVendedor,<br>cuitCorredor y codGrano deben<br>coincidir con los registrados para el<br>contrato indicado.|Rechaza|



80 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<nroContrato>|2102|Para ajustar un contrato este debe<br>tener liquidaciones(COE)asociados.|Rechaza|
|<nroContrato>|2104|Para ajustar un contrato este no<br>debe tener un ajuste asociado.|Rechaza|
|<nroContrato>|2106|No puede ajustar el contrato, porque<br>tiene liquidaciones relacionadas con<br>ajuste.  Por lo menos una de las<br>liquidaciones originales asociadas al<br>contratoya fue ajustada|Rechaza|
|<importeAjustar105><br><importeAjustar21>|1911|Si el vendedor es IVA Exento o<br>Responsable Monotributo no puede<br>enviar importe de ajuste con alícuota<br>al 10.5% ni 21%.|Rechaza|
|<nroContrato><br><codGrano>|2110|La liquidacion a asociar tiene un<br>grano distintoque el Contrato.|Rechaza|
|<nroContrato>|2114|No puede ajustar el contrato, porque<br>no tiene certificados declarados.|Rechaza|



###### **<mark><retenciones>…</retenciones></mark>** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|retenciones<br><coeAjustado><br><codTipoAjuste>|1907|El ajuste de Credito no puede<br>ingresar retenciones por haber<br>finalizado el mes calendario de la<br>liquidacion.|Rechaza|
|<retenciones>|1853|Si la operación es Canje Total<br>solamente podrá informar<br>retenciones con concepto IB u<br>OG|Rechaza|



###### **<mark><certificados>…</certificados></mark>** 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<pesoNetoTotalCertificado>|1648|Se debe informar el peso neto<br>total del certificado.<br><pesoNetoTotalCertificado>|Rechaza|
||1719|El peso neto que se quiere<br>liquidar no puede superar el peso<br>neto total del certificado.|Rechaza|
||1720|El peso neto que se quiere<br>liquidar sumado a las<br>liquidaciones anteriores ya<br>realizadas no puede superar el<br>peso neto total del certificado.|Rechaza|
||1950|Las liquidaciones asociadas al<br>contrato tienen menos kilos<br>declarados de los kilos asociados<br>en los certificados.|Rechazada|



81 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
||1951|Los kilos de los certificados<br>seleccionados recientemente,<br>sumados a los kilos de los<br>certificados asociados a las<br>liquidaciones del contrato deben<br>coincidir con el total de los kilos<br>declarados de las liquidaciones<br>pertenecientes al contrato.|Rechazada|



###### **<mark><ajusteCredito>…</ajusteCredito>,  <ajusteDebito>…</ajusteDebito></mark>** 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<pesoNetoTotalCertificado>|1950|ERROR. Las liquidaciones<br>asociadas al contrato tienen<br>menos kilos declarados de los<br>kilos asociados en los<br>certificados.|Rechaza|
||1951|Los kilos de los certificados<br>seleccionados recientemente,<br>sumados a los kilos de los<br>certificados asociados a las<br>liquidaciones del contrato deben<br>coincidir con el total de los kilos<br>declarados de las liquidaciones<br>pertenecientes al contrato.|Rechaza|



|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
||2118|Los datos que ingresó son<br>incorrectos. Los datos de la<br>liquidación y del contrato no<br>coinciden.|Rechaza|
||1429|No se encontró el certificado de<br>depósito.|Rechaza|
||1430|La liquidación no puede tener<br>certificados que no sean<br>electrónicos. Debe generar un<br>certificado electrónico.||



###### **2.4.4.4 Ejemplo** 

###### **Ejemplo  1:  Se  envía  un  ajuste  por  contrato  donde  el  número  de  contrato ingresado no se encuentra registrado en el servicio Registración de Contratos** 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:ajustarContratoReq>
```

82 

```
<auth>
<token>?</token>
<sign>?</sign>
<cuit>99999999999</cuit>
</auth>
<ajusteBase>
<ptoEmision>55</ptoEmision>
<nroOrden>1</nroOrden>
<nroContrato>100001005</nroContrato>
<actividad>41</actividad>
<codGrano>31</codGrano>
<cuitVendedor>30000000007</cuitVendedor>
<cuitComprador>99999999999</cuitComprador>
<precioRefTn>100</precioRefTn>
<codGradoEnt>G1</codGradoEnt>
<valGradoEnt>1.01</valGradoEnt>
<precioFleteTn>1000</precioFleteTn>
<codPuerto>14</codPuerto>
<desPuertoLocalidad>Desc Puerto</desPuertoLocalidad>
</ajusteBase>
<ajusteCredito>
<conceptoImporteIva0>Ajus IVA al 0%</conceptoImporteIva0>
<importeAjustarIva0>100</importeAjustarIva0>
</ajusteCredito>
<ajusteDebito>
<conceptoImporteIva105>A IVA 10.5%</conceptoImporteIva105>
<importeAjustarIva105>100</importeAjustarIva105>
<deducciones>
<deduccion>
<codigoConcepto>OD</codigoConcepto>
<detalleAclaratorio>Otras Deduc</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuotaIva>10.5</alicuotaIva>
</deduccion>
</deducciones>
</ajusteDebito>
</wsl:ajustarContratoReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response `<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:ajustarContratoResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/"> <ajusteContratoReturn> <errores> <error> <codigo>2100</codigo> <descripcion>El contrato ingresado no se encuentra registrado.</descripcion> </error> </errores> </ajusteContratoReturn> </ns2:ajustarContratoResp> </S:Body> </S:Envelope>` 

**Ejemplo 2: Se envía un ajuste por contrato, indicando ajuste de crédito y débito. Todas las validaciones de negocio son superadas.** 

83 

Ajuste de crédito consiste en ajustar los siguientes importes según cada alícuota: 

Importe con IVA al 0% = 900 Importe con IVA al 10.5% = 1000 Importe con IVA al 21%  = 1000 

el ajuste de débito en 

Importe con IVA al 0% = 100 Importe con IVA al 10.5% = 1105 Importe con IVA al 21%  = 1210 

###### <u>Request</u> 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:ajustarContratoReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>99999999999</cuit>
</auth>
<ajusteBase>
<ptoEmision>40</ptoEmision>
<nroOrden>24</nroOrden>
<nroContrato>100001053</nroContrato>
<actividad>47</actividad>
<codGrano>31</codGrano>
<cuitVendedor>30000000007</cuitVendedor>
<cuitComprador>99999999999</cuitComprador>
<precioRefTn>1</precioRefTn>
<codGradoEnt>G1</codGradoEnt>
<valGradoEnt>1.01</valGradoEnt>
<precioFleteTn>0</precioFleteTn>
<codPuerto>14</codPuerto>
<desPuertoLocalidad>descripcion</desPuertoLocalidad>
</ajusteBase>
<ajusteCredito>
<conceptoImporteIva0> c concepto 0</conceptoImporteIva0>
<importeAjustarIva0>900</importeAjustarIva0>
<conceptoImporteIva105> c concepto 105</conceptoImporteIva105>
<importeAjustarIva105>1000</importeAjustarIva105>
<conceptoImporteIva21> c concepto 21</conceptoImporteIva21>
<importeAjustarIva21>1000</importeAjustarIva21>
</ajusteCredito>
<ajusteDebito>
<conceptoImporteIva0> c concepto 0</conceptoImporteIva0>
<importeAjustarIva0>1000</importeAjustarIva0>
<conceptoImporteIva105> c concepto 105</conceptoImporteIva105>
<importeAjustarIva105>1105</importeAjustarIva105>
<conceptoImporteIva21> c concepto 21</conceptoImporteIva21>
<importeAjustarIva21>1210</importeAjustarIva21>
</ajusteDebito>
</wsl:ajustarContratoReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
```

84 

```
<S:Body>
<ns2:ajustarContratoResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<ajusteContratoReturn>
<ajusteContrato>
<ptoEmision>40</ptoEmision>
<nroOrden>24</nroOrden>
<coeAjustado>0</coeAjustado>
<codTipoOperacion>1</codTipoOperacion>
<ajusteCredito>
<nroOpComercial>0</nroOpComercial>
<fechaLiquidacion>2013-08-19-03:00</fechaLiquidacion>
<precioOperacion>0.000</precioOperacion>
<subTotal>2900</subTotal>
<importeIva>315.00</importeIva>
<operacionConIva>3215.00</operacionConIva>
<totalPesoNeto>0</totalPesoNeto>
<importes>
<importeReturn>
<importe>900</importe>
<concepto/>
<alicuota>0</alicuota>
<ivaCalculado>0.00</ivaCalculado>
</importeReturn>
<importeReturn>
<importe>1000</importe>
<concepto/>
<alicuota>10.5</alicuota>
<ivaCalculado>105.00</ivaCalculado>
</importeReturn>
<importeReturn>
<importe>1000</importe>
<concepto/>
<alicuota>21</alicuota>
<ivaCalculado>210.00</ivaCalculado>
</importeReturn>
</importes>
<deducciones/>
<totalDeduccion>0</totalDeduccion>
<retenciones/>
<totalRetencion>0.00</totalRetencion>
<totalRetencionAfip>0.00</totalRetencionAfip>
<totalOtrasRetenciones>0.00</totalOtrasRetenciones>
<totalNetoAPagar>3215.00</totalNetoAPagar>
<totalIvaRg4310_18>315.00</totalIvaRg4310_18>
<totalPagoSegunCondicion>2900.00</totalPagoSegunCondicion>
</ajusteCredito>
<ajusteDebito>
<nroOpComercial>0</nroOpComercial>
<fechaLiquidacion>2013-08-19-03:00</fechaLiquidacion>
<precioOperacion>0.000</precioOperacion>
<subTotal>3315</subTotal>
<importeIva>370.12</importeIva>
<operacionConIva>3685.12</operacionConIva>
<totalPesoNeto>0</totalPesoNeto>
<importes>
<importeReturn>
<importe>1000</importe>
<concepto/>
<alicuota>0</alicuota>
<ivaCalculado>0.00</ivaCalculado>
</importeReturn>
```

85 

```
<importeReturn>
<importe>1105</importe>
<concepto/>
<alicuota>10.5</alicuota>
<ivaCalculado>116.02</ivaCalculado>
</importeReturn>
<importeReturn>
<importe>1210</importe>
<concepto/>
<alicuota>21</alicuota>
<ivaCalculado>254.10</ivaCalculado>
</importeReturn>
</importes>
<deducciones/>
<totalDeduccion>0</totalDeduccion>
<retenciones/>
<totalRetencion>0.00</totalRetencion>
<totalRetencionAfip>0.00</totalRetencionAfip>
<totalOtrasRetenciones>0.00</totalOtrasRetenciones>
<totalNetoAPagar>3685.12</totalNetoAPagar>
<totalIvaRg4310_18>370.12</totalIvaRg4310_18>
<totalPagoSegunCondicion>3315.00</totalPagoSegunCondicion>
</ajusteDebito>
<totalesUnificados>
<subTotalDebCred>415</subTotalDebCred>
<totalBaseDeducciones>0</totalBaseDeducciones>
<subTotalGeneral>415</subTotalGeneral>
<ivaDeducciones>0</ivaDeducciones>
<iva105>11.02</iva105>
<iva21>44.10</iva21>
<retencionesGanancias>0</retencionesGanancias>
<retencionesIVA>0</retencionesIVA>
<importeNeto>470.12</importeNeto>
<ivaRG4310_18>55.12</ivaRG4310_18>
<pagoSCondicion>415.00</pagoSCondicion>
</totalesUnificados>
<coe>330100007085</coe>
<estado>AC</estado>
</ajusteContrato>
<errores/>
</ajusteContratoReturn>
</ns2:ajustarContratoResp>
</S:Body>
</S:Envelope>
```

###### **<u>Ajuste de crédito <ajusteCredito>:</u>** 

El **subtotal del ajuste de crédito** <subTotal> es igual a la sumatoria de los importe a ajustar ingresados para todas las alícuotas, <importeAjustarIva0> + <importeAjustarIva105> + <importeAjustarIva21> 

Subtotal es:  900 + 1000 + 1000 = 2900 

El **importe de IVA** <importeIva> es igual a la sumatoria de los importes de IVA calculado para cada un de los importes ajustados. El detalle del IVA calculado por alícuota se indica en <importeReturn> <alicuota> <ivaCalculado> 

El importe de IVA es igual a  0 + 105 + 210 = 315 

86 

La **operación  con  IVA** <operacionConIva>  resulta  de  sumar  el  subtotal  y  el  IVA  del ajuste. <subTotal> + <importeIva> 

2900 + 315 = 3215 

El  resto  de  las  variables  (deducciones,  retenciones,  importe  neto,  IVA  RG  2300  y  pago según condiciones) se calculan del mismo modo que en la liquidación primaria original. 

Las deducciones y retenciones tiene valor cero dado que no fueron ajustadas. 

El **importe neto a pagar** <totalNetoAPagar> es el importe de la operación con IVA menos el total de las deducciones menos el importe total de las retenciones. 

3215 - 0 – 0 = 3215 

El **importe de IVA RG 4310** <ivaRG4310_18> es el importe de IVA menos importe de las retenciones de IVA. 

315 – 0 = 315 

**Pago según condiciones** <pagoSCondicion> es el importe neto a pagar menos el importe de IVA RG 2300. 

3215 – 315 = 2900 

###### **<u>Ajuste de débito <ajusteDebito>:</u>** 

El **subtotal del ajuste de débito** <subTotal> es igual a la sumatoria de los importe a ajustar ingresados para todas las alícuotas, <importeAjustarIva0> + <importeAjustarIva105> + <importeAjustarIva21> 

Subtotal es:  1000 + 1105 + 1210 = 3315 

El **importe de IVA** <importeIva> es igual a la sumatoria de los importes de IVA calculado para cada un de los importes ajustados. El detalle del IVA calculado por alícuota se indica en <importeReturn> <alicuota> <ivaCalculado> 

El importe de IVA es igual a  0 + 116.02 + 254.10 = 370.12 

La **operación con IVA** <operacionConIva> resulta de sumar el subtotal y el IVA del ajuste. <subTotal> + <importeIva> 

3315 + 370.12 = 3685.12 

El resto de las variables (deducciones, retenciones, importe neto, IVA RG 2300 y pago según condiciones) se calculan del mismo modo que en la liquidación primaria original. 

Las deducciones y retenciones tiene valor cero dado que no fueron ajustadas. 

El **importe neto a pagar** <totalNetoAPagar> es el importe de la operación con IVA menos el total de las deducciones menos el importe total de las retenciones. 

3685.12 - 0 – 0 = 3685.12 

El **importe de IVA RG 4310** <ivaRG4310_18> es el importe de IVA menos importe de las retenciones de IVA. 

87 

370.12 – 0 = 370.12 

**Pago según condiciones** <pagoSCondicion> es el importe neto a pagar menos el importe de IVA RG 2300. 

3685.12 – 370.12 = 3315 

###### **<u>Totales Unificados <totalesUnificados></u>** 

**Subtotal <subTotalDebCred>** es el Subtotal del Ajuste de Débito menos el Subtotal del Ajuste de Crédito. [<ajusteDebito> <subTotal> - <ajusteCredito> <subTotal>]. 

3315 – 2900 = 415 

**Total Base Deducciones  (deducciones sin IVA) <totalBaseDeducciones>** es la Sumatoria de las bases de cálculo de las deducciones de débito menos la sumatoria de las bases de cálculo deducciones Crédito. [∑<ajusteDebito> <deduccion><baseCalculo> - ∑<ajusteCredito><deduccion><baseCalculo>] 

0 – 0 = 0 

**Subtotal Gral  <subTotalGeneral>** es el subtotal menos el total de las deducciones sin IVA.  [<subTotalDebCred> - <totalBaseDeducciones>] 

415 – 0 = 0 

**IVA de las Deducciones <ivaDeducciones>** es la Sumatoria del IVA de las deducciones del ajuste de Debito menos Sumatoria del IVA de las deducciones del ajuste de Crédito. [∑<ajusteDebito><deduccionReturn> <importeIva> - ∑<ajusteCredito><deduccionReturn><importeIva>] 

0 – 0 = 0 

**IVA  10.5%  <iva105>** es la  Sumatoria de los importes de IVA al 10.5% del ajuste de débito menos sumatoria de los importes de IVA al 10.5% del ajuste de crédito, solamente cuando la alícuota es al 10.5 %. 

116.02 – 105.00 =  11.02 

**IVA  21%  <iva21>** es la  Sumatoria de los importes de IVA al 21% del ajuste de débito menos sumatoria de los importes de IVA al 21% del ajuste de crédito, solamente cuando la alícuota es al 21%. 

254.10 - 210 =  44.1 

**Retenciones GCIAS <retencionesGanancias>** es el mporte de las retenciones de Ganancias del ajuste de  débito menos el importe de las retenciones de Ganancias del ajuste de crédito. [<ajusteDebito><retencionReturn> <importeRetencion> - <ajusteCredito><retencionReturn> <importeRetencion>] *Solo cuando <codigoConcepto>=RG 

0 – 0 = 0 

88 

**Retenciones IVA <retencionesIVA>** es el Importe de las retenciones de IVA del ajuste de débito menos el importe de las retenciones de IVA del ajuste de crédito. [<ajusteDebito><retencionReturn><importeRetencion> - <ajusteCredito><retencionReturn><importeRetencion>] *Solo cuando <codigoConcepto>=RI 

0 – 0 = 0 

**Otras Retenciones <importeOtrasRetenciones>** es el importe de las retenciones (que no sean de IVA ni de Ganancias) del ajuste de  débito menos el importe de las retenciones (que no sean de IVA ni de Ganancias) del ajuste de crédito. [<ajusteDebito><retencionReturn><importeRetencion> - <ajusteCredito><retencionReturn><importeRetencion>] *Solo cuando <codigoConcepto> es distinto a RI y RG 

0 – 0 = 0 

**Importe Neto <importeNeto>** es el Subtotal General más IVA 10.5% más IVA 21% menos IVA de las Deducciones menos Retención de Ganancias menos Retención de IVA menos Otras Retenciones. [<subTotalGeneral> + <iva105> + <iva21> - <ivaDeducciones> - <retencionesGanancias> - <retencionesIVA> - <importeOtrasRetenciones>] 

415 + 11.02 + 44.10 – 0 – 0 – 0 – 0 = 470.12 

**IVA 4310/2018 <ivaRG4310_18>:** es el importe de IVA 10.5% más el importe de IVA 21 menos el importe de Retención de IVA [<iva105> + <iva21> -<retencionesIVA>] 

11.02 + 44.10 – 0 =  55.12 

**Pago según condiciones <pagoSCondicion** > es el pago según condiciones del ajuste de débito menos el pago según condiciones del ajuste de crédito [<ajusteDebito> <totalPagoSegunCondicion> - <ajusteCredito> <totalPagoSegunCondicion>] 

3315 – 2900 = 415.00 

##### **2.4.5 Asociar liquidaciones a un contrato (asociarLiquidacionAContrato)** 

Método que permite asociar una liquidación original (COE) a un contrato válido enviando como parámetro número de COE, número de contrato, CUIT del: comprador, vendedor y corredor y código de grano. 

###### **2.4.5.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:asociarLiqAContratoReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<coe>long</coe>
```

89 

```
<nroContrato>LpgNumeroContratoType</nroContrato>
<cuitComprador>LpgCuitType</cuitComprador>
<cuitVendedor>LpgCuitType </cuitVendedor>
<cuitCorredor>LpgCuitType</cuitCorredor>
<codGrano> LpgCodigoGranoType </codGrano>
</wsl:asociarLiqAContratoReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **<mark>< asociarLiqAContratoReq ></mark>** <mark>es del tipo</mark> **<mark>LpgAsociarLiqAContratoReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0090-02.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|auth|Contiene<br>información<br>referente a la<br>autenticación|S|LpgAuthType|--|
|coe|Código de operación<br>electrónico de la<br>liquidación que se le<br>asocia el contrato|S|long|12|
|nroContrato|Número de contrato<br>que se requiere<br>asociar a la<br>liquidación|S|LpgNumeroContratoType|12|
|cuitComprador|CUIT del comprador|S|LpgCuitType|11|
|cuitVendedor|CUIT del vendedor|S|LpgCuitType|11|
|cuitCorredor|CUIT del corredor|N|LpgCuitType|11|
|codGrano|Código de Grano|S|LpgCodigoGranoType|3|



###### **2.4.5.2 Mensaje de Respuesta** 

Retorna los datos de la liquidación 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:asociarLiqAContratoResp>
<liquidacion>
<liquidacion>
<ptoEmision>?</ptoEmision>
```

90 

```
<nroOrden>?</nroOrden>
<numeroContrato>?</numeroContrato>
<cuitComprador>?</cuitComprador>
<nroActComprador>?</nroActComprador>
<nroIngBrutoComprador>?</nroIngBrutoComprador>
<codTipoOperacion>?</codTipoOperacion>
<esLiquidacionPropia>?</esLiquidacionPropia>
<esCanje>?</esCanje>
<codPuerto>?</codPuerto>
<desPuertoLocalidad>?</desPuertoLocalidad>
<codGrano>?</codGrano>
<pesoNetoSinCertificado>?</pesoNetoSinCertificado>
<codLocalidadProcedenciaSinCertificado>?</codLocalidadProcedenciaSinCertificado>
<codProvProcedenciaSinCertificado>?</codProvProcedenciaSinCertificado>
<cuitVendedor>?</cuitVendedor>
<nroIngBrutoVendedor>?</nroIngBrutoVendedor>
<actuaCorredor>?</actuaCorredor>
<liquidaCorredor>?</liquidaCorredor>
<cuitCorredor>?</cuitCorredor>
<comisionCorredor>?</comisionCorredor>
<nroIngBrutoCorredor>?</nroIngBrutoCorredor>
<fechaPrecioOperacion>?</fechaPrecioOperacion>
<precioRefTn>?</precioRefTn>
<codGradoRef>?</codGradoRef>
<codGradoEnt>?</codGradoEnt>
<valGradoEnt>?</valGradoEnt>
<factorEnt>?</factorEnt>
<precioFleteTn>?</precioFleteTn>
<contProteico>?</contProteico>
<alicIvaOperacion>?</alicIvaOperacion>
<campaniaPPal>?</campaniaPPal>
<codLocalidadProcedencia>?</codLocalidadProcedencia>
<codProvProcedencia>?</codProvProcedencia>
<datosAdicionales>?</datosAdicionales>
<certificados>
<certificado>
<tipoCertificadoDeposito>?</tipoCertificadoDeposito>
<nroCertificadoDeposito>?</nroCertificadoDeposito>
<pesoNeto>?</pesoNeto>
<pesoNetoTotalCertificado>?</pesoNetoTotalCertificado>
<codLocalidadProcedencia>?</codLocalidadProcedencia>
<codProvProcedencia>?</codProvProcedencia>
<campania>?</campania>
<fechaCierre>?</fechaCierre>
</certificado>
</certificados>
<opcionales>
<opcional>
<codigo>?</codigo>
<descripcion>?</descripcion>
</opcional>
</opcionales>
</liquidacion>
<autorizacion>
<ptoEmision>?</ptoEmision>
<nroOrden>?</nroOrden>
<codTipoOperacion>?</codTipoOperacion>
<codTipoAjuste>?</codTipoAjuste>
<nroOpComercial>?</nroOpComercial>
<fechaLiquidacion>?</fechaLiquidacion>
<precioOperacion>?</precioOperacion>
<subTotal>?</subTotal>
<importeIva>?</importeIva>
<operacionConIva>?</operacionConIva>
<totalPesoNeto>?</totalPesoNeto>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<diasAlmacenaje>?</diasAlmacenaje>
<precioPKGdiario>?</precioPKGdiario>
<comisionGastosAdm>?</comisionGastosAdm>
<baseCalculo>?</baseCalculo>
<alicuotaIva>?</alicuotaIva>
</deduccion>
<importeIva>?</importeIva>
```

91 

```
<importeDeduccion>?</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>?</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<baseCalculo>?</baseCalculo>
<alicuota>?</alicuota>
<nroCertificadoRetencion>?</nroCertificadoRetencion>
<fechaCertificadoRetencion>?</fechaCertificadoRetencion>
<importeCertificadoRetencion>?</importeCertificadoRetencion>
</retencion>
<importeRetencion>?</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>?</totalRetencion>
<totalRetencionAfip>?</totalRetencionAfip>
<totalOtrasRetenciones>?</totalOtrasRetenciones>
<totalNetoAPagar>?</totalNetoAPagar>
<totalIvaRg4310_18>?</totalIvaRg4310_18>
<totalPagoSegunCondicion>?</totalPagoSegunCondicion>
<coe>?</coe>
<coeAjustado>?</coeAjustado>
<numeroContrato>?</numeroContrato>
<estado>?</estado>
</autorizacion>
<errores>
<error>
<codigo>?</codigo>
<descripcion>?</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>?</codigo>
<descripcion>?</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>?</codigo>
<descripcion>?</descripcion>
</evento>
</eventos>
</liquidacion>
</wsl:asociarLiqAContratoResp>
</soapenv:Body>
</soapenv:Envelope>
```

###### Donde: 

###### **<mark>< asociarLiqAContratoResp></mark>** <mark>es del tipo</mark> **<mark>asociarLiqAContratoRespType.</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0092-03.png)


92 

|**Campo/Grupo**|**Detalle**|**Obliga**<br>**torio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|liquidacion|Datos de la liquidación<br>base con los datos<br>informados por el<br>contribuyente.|N|LpgLiquidacionBaseType|--|
|autorizacion|Datos enviados al<br>contribuyente al<br>momento de autorizar<br>el comprobante|N|LpgLiquidacionRespType|--|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Posibles eventos a<br>futuro notificados<br>mediante este tag. Ej.<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.5.3 Validaciones del Negocio** 

###### **Validaciones Excluyentes** 

Aplican a este método las validaciones de negocio indicadas en los métodos liquidacionAutorizar y liquidacionAjustarContrato en lo referente al contrato más las que a continuación se detallan: 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|coe|2107|COE al cual se quiere asociar el<br>contrato.  Este  debe<br>corresponder a una liquidación<br>original, no se pueden asociar<br>contratos a liquidaciones del tipo<br>ajuste.|Rechaza|
|nroContrato|2111|No se puede asociar un contrato<br>a una liquidación que tenga un<br>contrato asociado y que este<br>último registre un ajuste activo.|Rechaza|
|coe<br>nroContrato|2112|La liquidacion ya esta<br>relacionada al contrato, es decir<br>el COE tiene asociado el numero<br>de contrato indicado en<br>nroContrato.|Rechaza|
|coe<br>nroContrato|2113|La liquidacion a asociar, tiene un<br>ajuste vigente.  No se puede<br>asociar un contrato a una<br>liquidación si esta ya está<br>ajustada.|Rechaza|
|cuit|1510|El contrato indicado corresponde<br>a otra CUIT.|Rechaza|



###### **2.4.5.4 Ejemplo** 

**Ejemplo 1: se asocia el contrato número 100001078 a la liquidación primaria de granos con COE 330200007290** 

Request 

93 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:asociarLiqAContratoReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>99999999999</cuit>
</auth>
<coe>330200007290</coe>
<nroContrato>100001078</nroContrato>
<cuitComprador>99999999999</cuitComprador>
<cuitVendedor>30000000007</cuitVendedor>
<cuitCorredor>33000000006</cuitCorredor>
<codGrano>31</codGrano>
</wsl:asociarLiqAContratoReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response `<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:asociarLiqAContratoResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/"> <liquidacion> <liquidacion> <ptoEmision>240</ptoEmision> <nroOrden>3</nroOrden> <numeroContrato>100001078</numeroContrato> <cuitComprador>99999999999</cuitComprador> <nroActComprador>47</nroActComprador> <nroIngBrutoComprador>99999999999</nroIngBrutoComprador> <codTipoOperacion>2</codTipoOperacion> <codPuerto>14</codPuerto> <desPuertoLocalidad>DETALLE PUERTO</desPuertoLocalidad> <codGrano>31</codGrano> <pesoNetoSinCertificado>100</pesoNetoSinCertificado> <cuitVendedor>30000000007</cuitVendedor> <nroIngBrutoVendedor>30000000007</nroIngBrutoVendedor> <actuaCorredor>S</actuaCorredor> <liquidaCorredor>N</liquidaCorredor> <cuitCorredor>33000000006</cuitCorredor> <comisionCorredor>15</comisionCorredor> <nroIngBrutoCorredor>0</nroIngBrutoCorredor> <fechaPrecioOperacion>2013-03-05</fechaPrecioOperacion> <precioRefTn>1200</precioRefTn> <codGradoRef>G1</codGradoRef> <codGradoEnt>G2</codGradoEnt> <valGradoEnt>1</valGradoEnt> <factorEnt>90</factorEnt> <precioFleteTn>0</precioFleteTn> <contProteico>20</contProteico> <alicIvaOperacion>10.5</alicIvaOperacion> <campaniaPPal>1213</campaniaPPal> <codLocalidadProcedencia>15240</codLocalidadProcedencia> <codProvProcedencia>11</codProvProcedencia> <datosAdicionales>DATOS ADICIONALES</datosAdicionales> </liquidacion> <autorizacion> <ptoEmision>240</ptoEmision> <nroOrden>3</nroOrden>` 

94 

```
<codTipoOperacion>2</codTipoOperacion>
<nroOpComercial>0</nroOpComercial>
<fechaLiquidacion>2013-08-31</fechaLiquidacion>
<precioOperacion>1.08</precioOperacion>
<subTotal>108</subTotal>
<importeIva>11.34</importeIva>
<operacionConIva>119.34</operacionConIva>
<totalPesoNeto>100</totalPesoNeto>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>CO</codigoConcepto>
<detalleAclaratorio>COMISION</detalleAclaratorio>
<baseCalculo>0.99</baseCalculo>
<alicuotaIva>10.5</alicuotaIva>
</deduccion>
<importeIva>0.10</importeIva>
<importeDeduccion>1.09</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>1.09</totalDeduccion>
<totalRetencion>0</totalRetencion>
<totalRetencionAfip>0</totalRetencionAfip>
<totalOtrasRetenciones>0</totalOtrasRetenciones>
<totalNetoAPagar>118.25</totalNetoAPagar>
<totalIvaRg4310_18>0</totalIvaRg4310_18>
<totalPagoSegunCondicion>118.25</totalPagoSegunCondicion>
<coe>330200007290</coe>
<estado>AC</estado>
</autorizacion>
<errores/>
</liquidacion>
</ns2:asociarLiqAContratoResp>
</S:Body>
</S:Envelope>
```

##### **<mark>2.4.6 Anular Liquidación (liquidacionAnular)</mark>** 

Por medio del método liquidacionAnular se podrá anular una liquidación activa. Al momento de anular una liquidación la misma debe estar activa (<estado> AC), una vez anulada el nuevo estado es anulada (<estado> AN). 

###### **2.4.6.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:anulacionReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<coe>long</coe>
</wsl:anulacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<mark><anulacionReq></mark>** <mark>es del tipo</mark> **<mark><LpgAnulacionReqType>.</mark>** <mark>Contiene información referente</mark> 

95 

<mark>a la liquidacion que se va a anular.</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0096-01.png)


|**Campo /**<br>**Grupo **|**Descripción**|**Oblig**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Contiene información<br>referente a la autenticación|S|LpgAuthType|--|
|coe|Código de Operación<br>Electrónico de la liquidación<br>que sequiere anular.|S|long|12|



###### **2.4.6.2  Mensaje de Respuesta** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:anulacionResp>
<anulacionReturn>
<coe>long<coe>
<resultado>string</resultado>
<coeAnulacion>long<coeAnulacion>
<estadoAnulacion>string</estadoAnulacion>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>string</codigo>
<descripcion>string</descripcion>
</evento>
</eventos>
</anulacionReturn>
</wsl:anulacionResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<mark><anulacionResp></mark>** <mark>es del tipo</mark> **<mark>LpgAnulacionRespType</mark>** 

96 


![](images/WSLiquiGranos__manual-wslpg.pdf-0097-00.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|anulacionReturn|Resultado del<br>requerimiento|S|LpgAnulacionReturnType|--|



**<anulacionReturn>** es del tipo **LpgAnulacionReturnType.** Contiene todos los tags resultantes del procesamiento. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0097-03.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|coe|Código enviado a anular.|N|long|12|
|resultado|Resultado del<br>procesamiento de la<br>anulación. Si el valor<br>obtenido es A, la<br>anulación fue<br>APROBADA. Si el valor<br>obtenido es R, la<br>anulación fue<br>RECHAZADA|N|string|1|
|coeAnulación|Código generado<br>correspondiente a la<br>nueva liquidación.|N|long|12|
|estadoAnulacio<br>n|El estado inicial de la<br>anulación por<br>contradocumento es “PA”<br>(Pendiente de<br>Aceptación).<br>Posteriormente, el<br>vendedor debe ingresar<br>mediante sistema web<br>para aceptar y confirmar<br>la anulación.|N|string|1|
|errores|Errores resultantes del<br>procesamiento de la<br>anulación de la<br>liquidación. Pueden ser<br>propios del negocio o de<br>aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato de la<br>anulación de la<br>liquidación.|N|LpgArrErrorType|--|



97 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|eventos|Posibles eventos a futuro<br>notificados mediante<br>este tag. Ej, bajada de<br>servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.6.3 Validaciones del Negocio** 

###### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<auth><cuit><br><coe>|1510|Solo se pueden anular<br>liquidaciones emitidas por la<br>CUIT representada.|Rechaza|
|<coe>|1519|La liquidación no se puede anular<br>cuando:<br>- la fecha de proceso de la<br>anulación exceda el día 15 del<br>mes posterior de la fecha que se<br>autorizó la liquidación primaria<br>de granos que se intenta anular<br>- tenga un ajuste asociado con<br>estado activo.|Rechaza|
|<coe>|1527|No se puede anular una<br>liquidación si ya fue anulada con<br>anterioridad, es decir ya posee el<br>estado AN(anulada).|Rechaza|
|<coe>|2108|No se puede anular una<br>liquidación si está relacionada<br>con un contrato que tiene un<br>ajuste activo.|Rechaza|
|<coe>|4301|No se puede ajustar una lpg en<br>proceso de anulación por contra<br>documento.|Rechaza|



###### **2.4.6.4 Ejemplo** 

Se  envia  la  solicitud  de  anulación  de  la  liquidación  con  COE  330100000330,  la  cual  es aprobada, se obtiene como resultado A (aprobado) 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:anulacionReq>
<auth>
<token>123</token>
<sign>456</sign>
<cuit>11111111111</cuit>
</auth>
<coe>330100000330</coe>
</wsl:anulacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

98 

Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:anulacionResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<anulacionReturn>
<coe>330100000330</coe>
<resultado>A</resultado>
<coeAnulacion>330100000338</coeAnulacion>
<estadoAnulacion>PA</estadoAnulacion>
</anulacionReturn>
</ns2:anulacionResp>
</S:Body>
</S:Envelope>
```

##### **2.4.7 Consultar una liquidación por Nº de orden (liquidacionXNroOrdenConsultar)** 

Método que retorna una liquidación autorizada, enviando como parámetros el punto de emisión y el número de orden asociado a la liquidación solicitada. 

###### **2.4.7.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liqConsXNroOrdenReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
</wsl:liqConsXNroOrdenReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **<mark>< liqConsXNroOrdenReq></mark>** <mark>es del tipo</mark> **<mark>LpgLiqConsXNroOrdenReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0099-08.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|auth|Contiene<br>información<br>referente a la<br>autenticación|S|LpgAuthType|--|



99 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|ptoEmision|Punto de<br>Emisión<br>asociado a la<br>liquidación que<br>se quiere<br>consultar.|S|LpgPtoEmision|4|
|nroOrden|Nº de orden<br>asociado a la<br>liquidación que<br>se quiere<br>consultar.|S|long|18|



###### **2.4.7.2 Mensaje de Respuesta** 

Retorna la liquidación solicitada. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liqConsXNroOrdenResp>
<liqConsReturn>
<liquidacion>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<cuitComprador>LpgCuitType</cuitComprador>
<nroActComprador>LpgActividadType</nroActComprador>
<nroIngBrutoComprador>LpgIbType</nroIngBrutoComprador>
<codTipoOperacion>LpgCodTipoOperacionType</codTipoOperacion>
<codTipoAjuste>LpgCodTipoAjusteType</codTipoAjuste>
<nroOpComercial>LpgNroOpComercialType</nroOpComercial>
<esLiquidacionPropia>LpgSiNoType</esLiquidacionPropia>
<esCanje>LpgEsCanjeType</esCanje>
<codPuerto>LpgCodPuertoType</codPuerto>
<desPuertoLocalidad>LpgDesPuertoLocalidadType</desPuertoLocalidad>
<codGrano>LpgCodigoGranoType</codGrano>
<cuitVendedor>LpgCuitType</cuitVendedor>
<nroIngBrutoVendedor>LpgIbType</nroIngBrutoVendedor>
<actuaCorredor>LpgSiNoType</actuaCorredor>
<liquidaCorredor>LpgSiNoType</liquidaCorredor>
<cuitCorredor>LpgCuitType</cuitCorredor>
<comisionCorredor>LpgPorcType</comisionCorredor>
<nroIngBrutoCorredor>LpgIbType</nroIngBrutoCorredor>
<fechaPrecioOperacion>date</fechaPrecioOperacion>
<precioRefTn>LpgPrecioRefTnType</precioRefTn>
<codGradoRef>LpgGradoCodigoType</codGradoRef>
<codGradoEnt>LpgGradoCodigoType</codGradoEnt>
<valGradoEnt>LpgGradoValorType</valGradoEnt>
<factorEnt>LpgFactorEntType</factorEnt>
<precioFleteTn>LpgPrecioFleteTnType</precioFleteTn>
<contProteico>LpgContProteicoType</contProteico>
<alicIvaOperacion>LpgAlicuotaType</alicIvaOperacion>
<campaniaPPal>LpgCampaniaType</campaniaPPal>
<codLocalidadProcedencia>LpgCodLocProcedenciaType</codLocalidadProcedencia>
<codProvProcedencia>LpgCodProvProcedenciaType</codProvProcedencia>
<datosAdicionales>LpgDatosAdicionalesType</datosAdicionales>
<certificados>
<certificado>
<tipoCertificadoDeposito>LpgTipoCertificadoDepType</tipoCertificadoDeposito>
<nroCertificadoDeposito>LpgNroCertDepType</nroCertificadoDeposito>
<pesoNeto>LpgPesoNetoType</pesoNeto>
<codLocalidadProcedencia>LpgCodLocProcedenciaType</codLocalidadProcedencia>
<codProvProcedencia>LpgCodProvProcedenciaType</codProvProcedencia>
<campania>LpgCampaniaType</campania>
<fechaCierre>date</fechaCierre>
</certificado>
</certificados>
<opcionales>
```

100 

```
<opcional>
<codigo>string</codigo>
<descripcion>string</descripcion>
</opcional>
</opcionales>
</liquidacion>
<autorizacion>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<codTipoOperacion>LpgCodTipoOperacionType</codTipoOperacion>
<codTipoAjuste>LpgCodTipoAjusteType</codTipoAjuste>
<nroOpComercial>LpgNroOpComercialType</nroOpComercial>
<fechaLiquidacion>date</fechaLiquidacion>
<precioOperacion>LpgImporte_17_3_Type</precioOperacion>
<subTotal>LpgImporte_17_2_Type</subTotal>
<importeIva>LpgImporte_17_2_Type</importeIva>
<operacionConIva>LpgImporte_17_2_Type</operacionConIva>
<totalPesoNeto>LpgTotalPesoNetoType</totalPesoNeto>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>LpgCodConceptoType</codigoConcepto>
<detalleAclaratorio>LpgDetalleDeduccionType</detalleAclaratorio>
<diasAlmacenaje>LpgDiasAlmacenajeType</diasAlmacenaje>
<precioPKGdiario>LpgPrecioKgDiarioType</precioPKGdiario>
<comisionGastosAdm>LpgComisionGastosAdmType</comisionGastosAdm>
<baseCalculo>LpgBaseCalculoType</baseCalculo>
<alicuotaIva>LpgAlicuotaType</alicuotaIva>
</deduccion>
<importeIva>LpgImporte_17_2_Type</importeIva>
<importeDeduccion>LpgImporte_17_2_Type</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>LpgImporte_17_2_Type</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>LpgCodConceptoType</codigoConcepto>
<detalleAclaratorio>LpgDetalleRetencionType</detalleAclaratorio>
<baseCalculo>LpgBaseCalculoType</baseCalculo>
<alicuota>LpgAlicuotaType</alicuota>
<nroCertificadoRetencion>LpgNroCertRetType</nroCertificadoRetencion>
<fechaCertificadoRetencion>date</fechaCertificadoRetencion>
<importeCertificadoRetencion>LpgImporte_17_2_Type</importeCertificadoRetencion>
</retencion>
<importeRetencion>LpgImporte_17_2_Type</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>LpgImporte_17_2_Type</totalRetencion>
<totalRetencionAfip>LpgImporte_17_2_Type</totalRetencionAfip>
<totalOtrasRetenciones>LpgImporte_17_2_Type</totalOtrasRetenciones>
<totalNetoAPagar>LpgImporte_17_2_Type</totalNetoAPagar>
<totalIvaRg4310_18>LpgImporte_17_2_Type</totalIvaRg4310_18>
<totalPagoSegunCondicion>LpgImporte_17_2_Type</totalPagoSegunCondicion>
<coe>long</coe>
<coeAjustado>long</coeAjustado>
<estado>string</estado>
</autorizacion>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>string</codigo>
<descripcion>string</descripcion>
</evento>
</eventos>
</liqConsReturn>
```

101 

```
</wsl:liqConsXNroOrdenResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

###### **<mark>< liqConsXNroOrdenResp></mark>** <mark>es del tipo</mark> **<mark>LpgLiqConsRespType.</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0102-03.png)


|**Campo/Grupo**|**Detalle**|**Oblig**<br>**atorio**|**Tipo**|
|---|---|---|---|
|liqConsReturn|Resultado del<br>requerimiento.|S|LpgLiqConsReturnType|



###### **<mark><</mark> liqConsReturn** **<mark>></mark>** Es del tipo **LpgLiqConsReturnType** y contiene los siguientes campos: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0102-06.png)


|**Campo/Grupo**|**Detalle**|**Obliga**<br>**torio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|liquidacion|Datos de la liquidación<br>base con los datos<br>informados por el<br>contribuyente.|N|LpgLiquidacionBaseType|--|
|autorizacion|Datos enviados al<br>contribuyente al<br>momento de autorizar<br>el comprobante|N|LpgLiquidacionRespType|--|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Posibles eventos a<br>futuro notificados<br>mediante este tag. Ej.<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



102 

###### **2.4.7.3 Validaciones del Negocio** 

###### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<auth><cuit><br><coe>|1510|Solo se pueden consultar<br>liquidaciones emitidas por la<br>CUIT representada.|Rechaza|



###### **2.4.7.4 Ejemplo para “liquidacionXNroOrdenConsultar”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liqConsXNroOrdenReq>
<auth>
<token>123</token>
<sign>456</sign>
<cuit>11111111111</cuit>
</auth>
<ptoEmision>2</ptoEmision>
<nroOrden>1</nroOrden>
</wsl:liqConsXNroOrdenReq>
</soapenv:Body>
</soapenv:Envelope>
```

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:liqConsXCoeResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<liqConsReturn>
<liquidacion>
<ptoEmision>2</ptoEmision>
<nroOrden>1</nroOrden>
<cuitComprador>11111111111</cuitComprador>
<nroActComprador>45</nroActComprador>
<nroIngBrutoComprador>11111111111</nroIngBrutoComprador>
<codTipoOperacion>1</codTipoOperacion>
<esLiquidacionPropia>N</esLiquidacionPropia>
<esCanje>N</esCanje>
<codPuerto>1</codPuerto>
<codGrano>33</codGrano>
<cuitVendedor>88888888888</cuitVendedor>
<nroIngBrutoVendedor>88888888888</nroIngBrutoVendedor>
<actuaCorredor>N</actuaCorredor>
<liquidaCorredor>N</liquidaCorredor>
<fechaPrecioOperacion>2013-01-10</fechaPrecioOperacion>
<precioRefTn>2000</precioRefTn>
<codGradoRef>G1</codGradoRef>
<codGradoEnt>G2</codGradoEnt>
<valGradoEnt>0</valGradoEnt>
<factorEnt>1</factorEnt>
<precioFleteTn>10</precioFleteTn>
```

103 

```
<contProteico>1</contProteico>
<alicIvaOperacion>21</alicIvaOperacion>
<campaniaPPal>1213</campaniaPPal>
<codLocalidadProcedencia>2343</codLocalidadProcedencia>
<codProvProcedencia>13</codProvProcedencia>
<datosAdicionales>3434</datosAdicionales>
<certificados>
<certificado>
<tipoCertificadoDeposito>1</tipoCertificadoDeposito>
<nroCertificadoDeposito>155509778</nroCertificadoDeposito>
<pesoNeto>23432</pesoNeto>
<codLocalidadProcedencia>5783</codLocalidadProcedencia>
<codProvProcedencia>24</codProvProcedencia>
<campania>1213</campania>
<fechaCierre>2013-01-10</fechaCierre>
</certificado>
</certificados>
</liquidacion>
<autorizacion>
<ptoEmision>2</ptoEmision>
<nroOrden>1</nroOrden>
<codTipoOperacion>1</codTipoOperacion>
<fechaLiquidacion>2013-01-10</fechaLiquidacion>
<totalPesoNeto>23432</totalPesoNeto>
<totalDeduccion>0</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>RA</codigoConcepto>
<detalleAclaratorio>Ganancias</detalleAclaratorio>
<baseCalculo>1000</baseCalculo>
<alicuota>2</alicuota>
<nroCertificadoRetencion>10</nroCertificadoRetencion>
</retencion>
<importeRetencion>20</importeRetencion>
</retencionReturn>
<retencionReturn>
<retencion>
<codigoConcepto>RA</codigoConcepto>
<detalleAclaratorio>DET.ACLARA</detalleAclaratorio>
<baseCalculo>10000</baseCalculo>
<alicuota>8</alicuota>
<nroCertificadoRetencion>10</nroCertificadoRetencion>
</retencion>
<importeRetencion>800</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>820</totalRetencion>
<totalRetencionAfip>820</totalRetencionAfip>
<totalOtrasRetenciones>0</totalOtrasRetenciones>
<totalPagoSegunCondicion>55601.913</totalPagoSegunCondicion>
<coe>330100000000</coe>
<estado>AC</estado>
</autorizacion>
```

104 

```
</liqConsReturn>
</ns2:liqConsXCoeResp>
</S:Body>
</S:Envelope>
```

##### **2.4.8 Consulta una liquidación por COE (liquidacionXCoeConsultar)** 

Método que retorna una liquidación autorizada enviando como parámetro el código de operación electrónico asignado en la instancia de autorización. 

###### **2.4.8.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liqConsXCoeReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<coe>long</coe>
<pdf>LpgSiNoType</pdf>
</wsl:liqConsXCoeReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **<mark>< liqConsXCoeReq></mark>** <mark>es del tipo</mark> **<mark>LpgLiqConsXCoeReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0105-07.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|auth|Contiene<br>información<br>referente a la<br>autenticación|S|LpgAuthType|--|
|coe|Código de<br>Operación<br>electrónico.|S|long|12|
|pdf|Solicitar archivo<br>pdf en el<br>reponse.|N|LpgSiNoType|1|



105 

###### **2.4.8.2 Mensaje de Respuesta** 

Retorna la liquidación solicitada. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liqConsXCoeResp>
<liqConsReturn>
<liquidacion>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<cuitComprador>LpgCuitType</cuitComprador>
<nroActComprador>LpgActividadType</nroActComprador>
<nroIngBrutoComprador>LpgIbType</nroIngBrutoComprador>
<codTipoOperacion>LpgCodTipoOperacionType</codTipoOperacion>
<nroOpComercial>LpgNroOpComercialType</nroOpComercial>
<esLiquidacionPropia>LpgSiNoType</esLiquidacionPropia>
<esCanje>LpgEsCanjeType</esCanje>
<codPuerto>LpgCodPuertoType</codPuerto>
<desPuertoLocalidad>LpgDesPuertoLocalidadType</desPuertoLocalidad>
<codGrano>LpgCodigoGranoType</codGrano>
<cuitVendedor>LpgCuitType</cuitVendedor>
<nroIngBrutoVendedor>LpgIbType</nroIngBrutoVendedor>
<actuaCorredor>LpgSiNoType</actuaCorredor>
<liquidaCorredor>LpgSiNoType</liquidaCorredor>
<cuitCorredor>LpgCuitType</cuitCorredor>
<comisionCorredor>LpgPorcType</comisionCorredor>
<nroIngBrutoCorredor>LpgIbType</nroIngBrutoCorredor>
<fechaPrecioOperacion>date</fechaPrecioOperacion>
<precioRefTn>LpgPrecioRefTnType</precioRefTn>
<codGradoRef>LpgGradoCodigoType</codGradoRef>
<codGradoEnt>LpgGradoCodigoType</codGradoEnt>
<valGradoEnt>LpgGradoValorType</valGradoEnt>
<factorEnt>LpgFactorEntType</factorEnt>
<precioFleteTn>LpgPrecioFleteTnType</precioFleteTn>
<contProteico>LpgContProteicoType</contProteico>
<alicIvaOperacion>LpgAlicuotaType</alicIvaOperacion>
<campaniaPPal>LpgCampaniaType</campaniaPPal>
<codLocalidadProcedencia>LpgCodLocProcedenciaType</codLocalidadProcedencia>
<codProvProcedencia>LpgCodProvProcedenciaType</codProvProcedencia>
<datosAdicionales>LpgDatosAdicionalesType</datosAdicionales>
<certificados>
<certificado>
<tipoCertificadoDeposito>
LpgTipoCertificadoDepType
</tipoCertificadoDeposito>
<nroCertificadoDeposito>LpgNroCertDepType</nroCertificadoDeposito>
<pesoNeto>LpgPesoNetoType</pesoNeto>
<codLocalidadProcedencia>LpgCodLocProcedenciaType</codLocalidadProcedencia>
<codProvProcedencia>LpgCodProvProcedenciaType</codProvProcedencia>
<campania>LpgCampaniaType</campania>
<fechaCierre>date</fechaCierre>
</certificado>
</certificados>
<opcionales>
<opcional>
<codigo>string</codigo>
<descripcion>string</descripcion>
</opcional>
</opcionales>
</liquidacion>
<autorizacion>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<codTipoOperacion>LpgCodTipoOperacionType</codTipoOperacion>
<codTipoAjuste>LpgCodTipoAjusteType</codTipoAjuste>
<nroOpComercial>LpgNroOpComercialType</nroOpComercial>
<fechaLiquidacion>date</fechaLiquidacion>
<precioOperacion>LpgImporte_17_3_Type</precioOperacion>
<subTotal>LpgImporte_17_2_Type</subTotal>
<importeIva>LpgImporte_17_2_Type</importeIva>
<operacionConIva>LpgImporte_17_2_Type</operacionConIva>
<totalPesoNeto>LpgTotalPesoNetoType</totalPesoNeto>
```

106 

```
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>LpgCodConceptoType</codigoConcepto>
<detalleAclaratorio>LpgDetalleDeduccionType</detalleAclaratorio>
<diasAlmacenaje>LpgDiasAlmacenajeType</diasAlmacenaje>
<precioPKGdiario>LpgPrecioKgDiarioType</precioPKGdiario>
<comisionGastosAdm>LpgComisionGastosAdmType</comisionGastosAdm>
<baseCalculo>LpgBaseCalculoType</baseCalculo>
<alicuotaIva>LpgAlicuotaType</alicuotaIva>
</deduccion>
<importeIva>LpgImporte_17_2_Type</importeIva>
<importeDeduccion>LpgImporte_17_2_Type</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>LpgImporte_17_2_Type</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>LpgCodConceptoType</codigoConcepto>
<detalleAclaratorio>LpgDetalleRetencionType</detalleAclaratorio>
<baseCalculo>LpgBaseCalculoType</baseCalculo>
<alicuota>LpgAlicuotaType</alicuota>
<nroCertificadoRetencion>LpgNroCertRetType</nroCertificadoRetencion>
<fechaCertificadoRetencion>date</fechaCertificadoRetencion>
<importeCertificadoRetencion>LpgImporte_17_2_Type</importeCertificadoRetencion>
</retencion>
<importeRetencion>LpgImporte_17_2_Type</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>LpgImporte_17_2_Type</totalRetencion>
<totalRetencionAfip>LpgImporte_17_2_Type</totalRetencionAfip>
<totalOtrasRetenciones>LpgImporte_17_2_Type</totalOtrasRetenciones>
<totalNetoAPagar>LpgImporte_17_2_Type</totalNetoAPagar>
<totalIvaRg4310_18>LpgImporte_17_2_Type</totalIvaRg4310_18>
<totalPagoSegunCondicion>LpgImporte_17_2_Type</totalPagoSegunCondicion>
<coe>long</coe>
<coeAjustado>long</coeAjustado>
<estado>string</estado>
</autorizacion>
<pdf>base64Binary</pdf>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>string</codigo>
<descripcion>string</descripcion>
</evento>
</eventos>
</liqConsReturn>
</wsl:liqConsXCoeResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<mark><liqConsXCoeResp></mark>** <mark>es del tipo</mark> **<mark>LpgLiqConsRespType.</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0107-03.png)


107 

|**Campo/Grupo **|**Detalle**|**Oblig. **|**Tipo **|
|---|---|---|---|
|liqConsReturn|Resultado del<br>requerimiento.|S|LpgLiqConsReturnType|



- **<mark><</mark> liqConsReturn** **<mark>></mark>** Es del tipo **LpgLiqConsReturnType** y contiene los siguientes campos: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0108-02.png)


|**Campo/Grupo**|**Detalle**|**Obligatorio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|liquidacion|Datos de la liquidación<br>base con los datos<br>informados por el<br>contribuyente.|N|LpgLiquidacionBas<br>eType|--|
|autorizacion|Datos enviados al<br>contribuyente al<br>momento de autorizar<br>el comprobante|N|LpgLiquidacionRes<br>pType|--|
|pdf|Datos binarios del<br>archivo pdf con los<br>detalles de la<br>liquidación.|N|base64Binary|--|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Posibles eventos a<br>futuro notificados<br>mediante este tag. Ej.<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **Archivo pdf** 

En el campo <pdf> se retorna un archivo de formato pdf con la información de la liquidación, la misma que se imprime por la aplicación web en una consulta para un COE en particular. 

_Ejemplo_ :  El  siguiente  caso  muestra  como  llamar  al  método _liquidacionXCoeConsultar_ ,  obtener  la respuesta, leer el campo pdf y su posterior almacenamiento en disco, para un cliente programado en Java1: 

```
LpgPortType p = new LpgServiceLocator().getLpgEndPoint();
LpgLiqConsXCoeReqType req = new LpgLiqConsXCoeReqType(); // request
req.setAuth(new LpgAuthType(“token”, “sign”, 22222222222l));
req.setCoe(332000000233l);
```

```
req.setPdf(LpgSiNoType.S); // solicitar pdf
```

- 1 El campo <pdf> contiene información en formato binario base 64: Caracteres de A hasta Z (minúscula y mayúscula, los signos (“+”), (“/”), (“=”) y espacios en blanco. En Java este tipo de datos se representa por un arreglo de bytes, byte[]. 

108 

```
LpgLiqConsRespType resp = p.liquidacionXCoeConsultar(req); // llamada
LpgLiqConsReturnType ret = resp.getLiqConsReturn();
// lectura y almacenamiento
byte[] pdf = ret.getPdf();
FileOutputStream out = new FileOutputStream("/directorio/liquidacion.pdf");
out.write(pdf);
out.close();
```

###### **Tratamiento de errores de generación de archivos pdf** 

Los errores, por motivos de infraestructura, producidos en la generación de archivos pdf son informados a través del siguiente error: 

|**Código de**<br>**Error**|**Causa**|**Estado operación**|
|---|---|---|
|1021|Error al generar el archivo<br>pdf.|Aceptada|



Al menos que se indique lo contrario, estos errores no afectan la aceptación de la operación realizada. Como consecuencia, se generará la respuesta esperada pero sin el campo <pdf></pdf> y además, en el campo <errores></errores> se informará el citado error. Dicho tratamiento aplica a todos los métodos que acepten la solicitud y respuesta de archivos pdf. 

###### **2.4.8.3 Validaciones del Negocio** 

###### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<coe>|1861|El COE indicado debe<br>corresponder a una liquidación<br>original.  Mediante este método<br>no se pueden consultar<br>liquidaciones de ajuste.|Rechaza|
|<coe>|1723|El coe no pertenece a una<br>liquidaciónprimaria.|Rechaza|



###### **2.4.8.4 Ejemplo para “liquidacionXCoeConsultar”** 

###### Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
```

```
<soapenv:Header/>
<soapenv:Body>
<wsl:liqConsXCoeReq>
<auth>
<token>123</token>
<sign>456</sign>
<cuit>23000000000</cuit>
</auth>
<coe>330100000360</coe>
</wsl:liqConsXCoeReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response 

109 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:liqConsXCoeResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<liqConsReturn>
<liquidacion>
<ptoEmision>1</ptoEmision>
<nroOrden>8</nroOrden>
<cuitComprador>23000000000</cuitComprador>
<nroActComprador>90</nroActComprador>
<nroIngBrutoComprador>30688099044</nroIngBrutoComprador>
<codTipoOperacion>1</codTipoOperacion>
<esLiquidacionPropia>N</esLiquidacionPropia>
<esCanje>N</esCanje>
<codPuerto>1</codPuerto>
<codGrano>31</codGrano>
<cuitVendedor>30688099044</cuitVendedor>
<nroIngBrutoVendedor>30688099044</nroIngBrutoVendedor>
<actuaCorredor>N</actuaCorredor>
<liquidaCorredor>N</liquidaCorredor>
<fechaPrecioOperacion>2013-02-08</fechaPrecioOperacion>
<precioRefTn>2000</precioRefTn>
<codGradoRef>G1</codGradoRef>
<codGradoEnt>G1</codGradoEnt>
<valGradoEnt>1.01</valGradoEnt>
<factorEnt>98</factorEnt>
<precioFleteTn>10</precioFleteTn>
<contProteico>20</contProteico>
<alicIvaOperacion>10.5</alicIvaOperacion>
<campaniaPPal>1213</campaniaPPal>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<datosAdicionales>DATOS ADICIONALES</datosAdicionales>
<certificados>
<certificado>
<tipoCertificadoDeposito>5</tipoCertificadoDeposito>
<nroCertificadoDeposito>101200604</nroCertificadoDeposito>
<pesoNeto>1000</pesoNeto>
<codLocalidadProcedencia>3</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<campania>1213</campania>
<fechaCierre>2013-01-13</fechaCierre>
</certificado>
</certificados>
</liquidacion>
<autorizacion>
<ptoEmision>1</ptoEmision>
<nroOrden>8</nroOrden>
<codTipoOperacion>1</codTipoOperacion>
<nroOpComercial>0</nroOpComercial>
<fechaLiquidacion>2013-02-08</fechaLiquidacion>
<precioOperacion>1.97</precioOperacion>
<subTotal>1970</subTotal>
```

110 

```
<importeIva>206.85</importeIva>
<operacionConIva>2176.85</operacionConIva>
<totalPesoNeto>1000</totalPesoNeto>
<totalDeduccion>0</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>DETALLE DE
IVA</detalleAclaratorio>
<baseCalculo>1970</baseCalculo>
<alicuota>8</alicuota>
</retencion>
<importeRetencion>157.6</importeRetencion>
</retencionReturn>
<retencionReturn>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>DETALLE DE
GANANCIAS</detalleAclaratorio>
<baseCalculo>2100</baseCalculo>
<alicuota>2</alicuota>
</retencion>
<importeRetencion>42</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>199.6</totalRetencion>
<totalRetencionAfip>199.6</totalRetencionAfip>
<totalOtrasRetenciones>0</totalOtrasRetenciones>
<totalNetoAPagar>1977.25</totalNetoAPagar>
<totalIvaRg4310_18>49.25</totalIvaRg4310_18>
<totalPagoSegunCondicion>1928</totalPagoSegunCondicion>
<coe>330100000360</coe>
<estado>AC</estado>
</autorizacion>
</liqConsReturn>
</ns2:liqConsXCoeResp>
</S:Body>
</S:Envelope>
```

##### **2.4.9 Consultar un ajuste por número de COE (ajusteXCoeConsultar)** 

Método que retorna los datos de un ajuste autorizado enviando como parámetro el código de operación electrónico asignado en la instancia de autorización.  Solamente se pueden consultar liquidaciones del tipo ajuste, no se puede consultar mediante este método liquidaciones originales. 

###### **2.4.9.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
```

111 

```
<soapenv:Body>
<wsl:ajusteXCoeConsReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<coe>long</coe>
<pdf>LpgSiNoType</pdf>
</wsl:ajusteXCoeConsReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **<mark><ajusteXCoeConsReq></mark>** <mark>es del tipo</mark> **<mark>LpgAjusteXcoeConsReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0112-02.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|auth|Contiene<br>información<br>referente a la<br>autenticación|S|LpgAuthType|--|
|coe|Código de<br>Operación<br>electrónico.<br>Número de COE<br>del ajuste que<br>se quiere<br>consultar.|S|long|12|
|pdf|Solicitar archivo<br>pdf en el<br>reponse.|N|LpgSiNoType|1|



###### **2.4.9.2 Mensaje de Respuesta** 

Retorna los datos del ajuste solicitado. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:ajusteXcoeConsResp>
<ajusteConsReturn>
<ajusteUnificado>
<ptoEmision>?</ptoEmision>
<nroOrden>?</nroOrden>
<nroContrato>?</nroContrato>
<coeAjustado>?</coeAjustado>
```

112 

```
<codTipoOperacion>?</codTipoOperacion>
<ajusteCredito>
<nroOpComercial>?</nroOpComercial>
<fechaLiquidacion>?</fechaLiquidacion>
<precioOperacion>?</precioOperacion>
<subTotal>?</subTotal>
<importeIva>?</importeIva>
<operacionConIva>?</operacionConIva>
<totalPesoNeto>?</totalPesoNeto>
<importes>
<importeReturn>
<importe>?</importe>
<concepto>?</concepto>
<alicuota>?</alicuota>
<ivaCalculado>?</ivaCalculado>
</importeReturn>
</importes>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<diasAlmacenaje>?</diasAlmacenaje>
<precioPKGdiario>?</precioPKGdiario>
<comisionGastosAdm>?</comisionGastosAdm>
<baseCalculo>?</baseCalculo>
<alicuotaIva>?</alicuotaIva>
</deduccion>
<importeIva>?</importeIva>
<importeDeduccion>?</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>?</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<baseCalculo>?</baseCalculo>
<alicuota>?</alicuota>
<nroCertificadoRetencion>?</nroCertificadoRetencion>
<fechaCertificadoRetencion>?</fechaCertificadoRetencion>
<importeCertificadoRetencion>?</importeCertificadoRetencion>
</retencion>
<importeRetencion>?</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>?</totalRetencion>
<totalRetencionAfip>?</totalRetencionAfip>
<totalOtrasRetenciones>?</totalOtrasRetenciones>
<totalNetoAPagar>?</totalNetoAPagar>
<totalIvaRg4310_18>?</totalIvaRg4310_18>
<totalPagoSegunCondicion>?</totalPagoSegunCondicion>
</ajusteCredito>
<ajusteDebito>
<nroOpComercial>?</nroOpComercial>
<fechaLiquidacion>?</fechaLiquidacion>
<precioOperacion>?</precioOperacion>
<subTotal>?</subTotal>
<importeIva>?</importeIva>
<operacionConIva>?</operacionConIva>
<totalPesoNeto>?</totalPesoNeto>
<importes>
<importeReturn>
<importe>?</importe>
<concepto>?</concepto>
<alicuota>?</alicuota>
<ivaCalculado>?</ivaCalculado>
</importeReturn>
</importes>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<diasAlmacenaje>?</diasAlmacenaje>
<precioPKGdiario>?</precioPKGdiario>
```

113 

```
<comisionGastosAdm>?</comisionGastosAdm>
<baseCalculo>?</baseCalculo>
<alicuotaIva>?</alicuotaIva>
</deduccion>
<importeIva>?</importeIva>
<importeDeduccion>?</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>?</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<baseCalculo>?</baseCalculo>
<alicuota>?</alicuota>
<nroCertificadoRetencion>?</nroCertificadoRetencion>
<fechaCertificadoRetencion>?</fechaCertificadoRetencion>
<importeCertificadoRetencion>?</importeCertificadoRetencion>
</retencion>
<importeRetencion>?</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>?</totalRetencion>
<totalRetencionAfip>?</totalRetencionAfip>
<totalOtrasRetenciones>?</totalOtrasRetenciones>
<totalNetoAPagar>?</totalNetoAPagar>
<totalIvaRg4310_18>?</totalIvaRg4310_18>
<totalPagoSegunCondicion>?</totalPagoSegunCondicion>
</ajusteDebito>
<totalesUnificados>
<subTotalDebCred>?</subTotalDebCred>
<totalBaseDeducciones>?</totalBaseDeducciones>
<subTotalGeneral>?</subTotalGeneral>
<ivaDeducciones>?</ivaDeducciones>
<iva105>?</iva105>
<iva21>?</iva21>
<retencionesGanancias>?</retencionesGanancias>
<retencionesIVA>?</retencionesIVA>
<importeOtrasRetenciones>?</importeOtrasRetenciones>
<importeNeto>?</importeNeto>
<ivaRG4310_18>?</ivaRG4310_18>
<pagoSCondicion>?</pagoSCondicion>
</totalesUnificados>
<coe>?</coe>
<estado>?</estado>
</ajusteUnificado>
<pdf>?</pdf>
<errores>
<error>
<codigo>?</codigo>
<descripcion>?</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>?</codigo>
<descripcion>?</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>?</codigo>
<descripcion>?</descripcion>
</evento>
</eventos>
</ajusteConsReturn>
</wsl:ajusteXcoeConsResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<mark><ajusteXcoeConsResp></mark>** <mark>es del tipo</mark> **<mark>LpgAjusteXcoeConsRespType.</mark>** 

114 


![](images/WSLiquiGranos__manual-wslpg.pdf-0115-00.png)


|**Campo/Grupo **|**Detalle**|**Oblig. **|**Tipo **|
|---|---|---|---|
|ajusteConsReturn|Resultado del<br>requerimiento.|S|LpgAjusteConsReturnType|



**< ajusteConsReturn >** Es del tipo **LpgAjusteConsReturnType** y contiene los siguientes campos: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0115-03.png)


|**Campo/Grupo**|**Detalle**|**Obligatorio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|ajusteUnificado|Datos enviados en la<br>respuesta al momento<br>de realizar el ajuste.|N|LpgAjusteUnificad<br>oRespType|--|
|pdf|Datos binarios del<br>archivo pdf con los<br>detalles de la<br>liquidación.|N|base64Binary|--|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Posibles eventos a<br>futuro notificados<br>mediante este tag. Ej.<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.9.3 Validaciones del Negocio** 

###### **Validaciones Excluyentes** 

Aplican a este método las validaciones de negocio comunes con el resto de los métodos, más las que se detallan a continuación: 

115 

|**Campo /**<br>**Grupo **|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|coe|1649|El COE consultado debe corresponder a un<br>ajuste.|Rechaza|
|cuit|1510|La liquidación consultada, corresponde a otra<br>CUIT.|Rechaza|



###### **2.4.9.4 Ejemplo** 

###### **Ejemplo 1: Se consulta un ajuste por número de COE. Este ajuste fue generado mediante la opción ajuste por contrato, por tal motivo en el response el elemento coeAjustado tiene valor cero.  Si el ajuste que se está consultando es originado por la opción ajuste unificado por COE el elemento coeAjustado contendrá el valor del COE original, es decir el COE ajustado.** 

###### Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:ajusteXCoeConsReq>
<auth>
<token>123</token>
<sign>456</sign>
<cuit>23000000000</cuit>
</auth>
<coe>330100007082</coe>
</wsl:ajusteXCoeConsReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:ajusteXcoeConsResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<ajusteConsReturn>
<ajusteUnificado>
<ptoEmision>40</ptoEmision>
<nroOrden>21</nroOrden>
<nroContrato>100001052</nroContrato>
<coeAjustado>0</coeAjustado>
<codTipoOperacion>1</codTipoOperacion>
<ajusteCredito>
<nroOpComercial>0</nroOpComercial>
<fechaLiquidacion>2013-08-19</fechaLiquidacion>
<precioOperacion>0</precioOperacion>
<subTotal>3315</subTotal>
<importeIva>370.12</importeIva>
<operacionConIva>3685.12</operacionConIva>
<totalPesoNeto>0</totalPesoNeto>
<importes/>
<deducciones/>
<totalDeduccion>0</totalDeduccion>
<retenciones/>
<totalRetencion>0</totalRetencion>
```

116 

```
<totalRetencionAfip>0</totalRetencionAfip>
<totalOtrasRetenciones>0</totalOtrasRetenciones>
<totalNetoAPagar>3685.12</totalNetoAPagar>
<totalIvaRg4310_18>370.12</totalIvaRg4310_18>
<totalPagoSegunCondicion>3315</totalPagoSegunCondicion>
</ajusteCredito>
<ajusteDebito>
<nroOpComercial>0</nroOpComercial>
<fechaLiquidacion>2013-08-19</fechaLiquidacion>
<precioOperacion>0</precioOperacion>
<subTotal>3315</subTotal>
<importeIva>370.12</importeIva>
<operacionConIva>3685.12</operacionConIva>
<totalPesoNeto>0</totalPesoNeto>
<importes/>
<deducciones/>
<totalDeduccion>0</totalDeduccion>
<retenciones/>
<totalRetencion>0</totalRetencion>
<totalRetencionAfip>0</totalRetencionAfip>
<totalOtrasRetenciones>0</totalOtrasRetenciones>
<totalNetoAPagar>3685.12</totalNetoAPagar>
<totalIvaRg4310_18>370.12</totalIvaRg4310_18>
<totalPagoSegunCondicion>3315</totalPagoSegunCondicion>
</ajusteDebito>
<totalesUnificados>
<subTotalDebCred>0</subTotalDebCred>
<totalBaseDeducciones>0</totalBaseDeducciones>
<subTotalGeneral>0</subTotalGeneral>
<ivaDeducciones>0</ivaDeducciones>
<iva105>0</iva105>
<iva21>0</iva21>
<retencionesGanancias>0</retencionesGanancias>
<retencionesIVA>0</retencionesIVA>
<importeOtrasRetenciones>0</importeOtrasRetenciones>
<importeNeto>0</importeNeto>
<ivaRG4310_18>0</ivaRG4310_18>
<pagoSCondicion>0</pagoSCondicion>
</totalesUnificados>
<coe>330100007082</coe>
<estado>AC</estado>
</ajusteUnificado>
<errores/>
</ajusteConsReturn>
</ns2:ajusteXcoeConsResp>
</S:Body>
</S:Envelope>
```

##### **2.4.10 Consultar un ajuste por número de contrato (ajustePorContratoConsultar)** 

Método que retorna los datos de un ajuste autorizado enviando como parámetro el número de  contrato  por  el  cual  se  realizó  el  ajuste. Mediante  este  método  solamente  se  podrá consultar  ajustes  realizados  bajo  la  funcionalidad  de  ajuste  por  contrato,  no  se  podrá 

117 

consultar una liquidación original ni un ajuste realizado por ajuste único por COE.  El ajuste deberá tener estado activo. 

###### **2.4.10.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:ajustePorContratoConsultarReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<nroContrato>LpgNumeroContratoType </nroContrato>
</wsl:ajustePorContratoConsultarReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **<mark><ajustePorContratoConsultarReq></mark>** <mark>es del tipo</mark> **<mark>LpgAjustePorContratoReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0118-05.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|auth|Contiene información<br>referente a la<br>autenticación|S|LpgAuthType|--|
|nroContrato|Número de contrato<br>ajustado que se quiere<br>consultar|S|LpgNumeroContratoType|12|



###### **2.4.10.2 Mensaje de Respuesta** 

Retorna los datos del ajuste solicitado. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:ajustePorContratoConsultarResp>
<ajusteContratoReturn>
<ajusteUnificado>
<ptoEmision>?</ptoEmision>
<nroOrden>?</nroOrden>
<nroContrato>?</nroContrato>
<coeAjustado>?</coeAjustado>
<codTipoOperacion>?</codTipoOperacion>
<ajusteCredito>
<nroOpComercial>?</nroOpComercial>
<fechaLiquidacion>?</fechaLiquidacion>
```

118 

```
<precioOperacion>?</precioOperacion>
<subTotal>?</subTotal>
<importeIva>?</importeIva>
<operacionConIva>?</operacionConIva>
<totalPesoNeto>?</totalPesoNeto>
<importes>
<importeReturn>
<importe>?</importe>
<concepto>?</concepto>
<alicuota>?</alicuota>
<ivaCalculado>?</ivaCalculado>
</importeReturn>
</importes>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<diasAlmacenaje>?</diasAlmacenaje>
<precioPKGdiario>?</precioPKGdiario>
<comisionGastosAdm>?</comisionGastosAdm>
<baseCalculo>?</baseCalculo>
<alicuotaIva>?</alicuotaIva>
</deduccion>
<importeIva>?</importeIva>
<importeDeduccion>?</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>?</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<baseCalculo>?</baseCalculo>
<alicuota>?</alicuota>
<nroCertificadoRetencion>?</nroCertificadoRetencion>
<fechaCertificadoRetencion>?</fechaCertificadoRetencion>
<importeCertificadoRetencion>?</importeCertificadoRetencion>
</retencion>
<importeRetencion>?</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>?</totalRetencion>
<totalRetencionAfip>?</totalRetencionAfip>
<totalOtrasRetenciones>?</totalOtrasRetenciones>
<totalNetoAPagar>?</totalNetoAPagar>
<totalIvaRg4310_18>?</totalIvaRg4310_18>
<totalPagoSegunCondicion>?</totalPagoSegunCondicion>
</ajusteCredito>
<ajusteDebito>
<nroOpComercial>?</nroOpComercial>
<fechaLiquidacion>?</fechaLiquidacion>
<precioOperacion>?</precioOperacion>
<subTotal>?</subTotal>
<importeIva>?</importeIva>
<operacionConIva>?</operacionConIva>
<totalPesoNeto>?</totalPesoNeto>
<importes>
<importeReturn>
<importe>?</importe>
<concepto>?</concepto>
<alicuota>?</alicuota>
<ivaCalculado>?</ivaCalculado>
</importeReturn>
</importes>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<diasAlmacenaje>?</diasAlmacenaje>
<precioPKGdiario>?</precioPKGdiario>
<comisionGastosAdm>?</comisionGastosAdm>
<baseCalculo>?</baseCalculo>
<alicuotaIva>?</alicuotaIva>
</deduccion>
```

119 

```
<importeIva>?</importeIva>
<importeDeduccion>?</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>?</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<baseCalculo>?</baseCalculo>
<alicuota>?</alicuota>
<nroCertificadoRetencion>?</nroCertificadoRetencion>
<fechaCertificadoRetencion>?</fechaCertificadoRetencion>
<importeCertificadoRetencion>?</importeCertificadoRetencion>
</retencion>
<importeRetencion>?</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>?</totalRetencion>
<totalRetencionAfip>?</totalRetencionAfip>
<totalOtrasRetenciones>?</totalOtrasRetenciones>
<totalNetoAPagar>?</totalNetoAPagar>
<totalIvaRg4310_18>?</totalIvaRg4310_18>
<totalPagoSegunCondicion>?</totalPagoSegunCondicion>
</ajusteDebito>
<totalesUnificados>
<subTotalDebCred>?</subTotalDebCred>
<totalBaseDeducciones>?</totalBaseDeducciones>
<subTotalGeneral>?</subTotalGeneral>
<ivaDeducciones>?</ivaDeducciones>
<iva105>?</iva105>
<iva21>?</iva21>
<retencionesGanancias>?</retencionesGanancias>
<retencionesIVA>?</retencionesIVA>
<importeOtrasRetenciones>?</importeOtrasRetenciones>
<importeNeto>?</importeNeto>
<ivaRG4310_18>?</ivaRG4310_18>
<pagoSCondicion>?</pagoSCondicion>
</totalesUnificados>
<coe>?</coe>
<estado>?</estado>
</ajusteUnificado>
<errores>
<error>
<codigo>?</codigo>
<descripcion>?</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>?</codigo>
<descripcion>?</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>?</codigo>
<descripcion>?</descripcion>
</evento>
</eventos>
</ajusteContratoReturn>
</wsl:ajustePorContratoConsultarResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<ajustePorContratoConsultarResp>** es del tipo **LpgAjustePorContratoConsultarRespType.** 

120 


![](images/WSLiquiGranos__manual-wslpg.pdf-0121-00.png)


|**Campo/Grupo **|**Detalle**|**Oblig. **|**Tipo **|
|---|---|---|---|
|ajusteContratoReturn|Resultado del<br>requerimiento.|S|LpgAjusteConsReturnType|



**< ajusteContratoReturn >** Es del tipo **LpgAjusteConsReturnType** y contiene los siguientes campos: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0121-03.png)


|**Campo/Grupo**|**Detalle**|**Obligatorio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|ajusteUnificado|Datos enviados en la<br>respuesta al momento<br>de realizar el ajuste.|S|LpgAjusteUnificad<br>oRespType|--|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Posibles eventos a<br>futuro notificados<br>mediante este tag. Ej.<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.10.3 Validaciones del Negocio** 

###### **Validaciones Excluyentes** 

Aplican a este método las validaciones de negocio comunes con el resto de los métodos más las que se detallan a continuación: 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|nroContrato|2109|El contrato indicado no registra<br>un ajuste vigente.|Rechaza|
|cuit|1510|El contrato indicado corresponde<br>a otra CUIT.|Rechaza|



###### **2.4.10.4 Ejemplos** 

**Ejemplo 1: Se consulta los datos referentes al ajuste de un contrato válido.** 

121 

Request `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/"> <soapenv:Header/> <soapenv:Body> <wsl:ajustePorContratoConsultarReq> <auth> <token>?</token> <sign>?</sign> <cuit>99999999999</cuit> </auth> <nroContrato>100001072</nroContrato> </wsl:ajustePorContratoConsultarReq> </soapenv:Body> </soapenv:Envelope>` 

###### Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:ajustePorContratoConsultarResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<ajusteContratoReturn>
<ajusteUnificado>
<ptoEmision>142</ptoEmision>
<nroOrden>8</nroOrden>
<nroContrato>100001072</nroContrato>
<coeAjustado>0</coeAjustado>
<codTipoOperacion>2</codTipoOperacion>
<ajusteCredito>
<nroOpComercial>0</nroOpComercial>
<fechaLiquidacion>2013-08-31</fechaLiquidacion>
<precioOperacion>0</precioOperacion>
<subTotal>3315</subTotal>
<importeIva>370.12</importeIva>
<operacionConIva>3685.12</operacionConIva>
<totalPesoNeto>0</totalPesoNeto>
<importes/>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>OD</codigoConcepto>
<detalleAclaratorio>otras</detalleAclaratorio>
<baseCalculo>1000</baseCalculo>
<alicuotaIva>21</alicuotaIva>
</deduccion>
<importeIva>210.00</importeIva>
<importeDeduccion>1210.00</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>1210</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>RI</codigoConcepto>
```

122 

```
<detalleAclaratorio>DETALLE DE IVA</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>10.5</alicuota>
</retencion>
<importeRetencion>10.50</importeRetencion>
</retencionReturn>
<retencionReturn>
<retencion>
<codigoConcepto>OG</codigoConcepto>
<detalleAclaratorio>DETALLE DE
GANANCIAS</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>21</alicuota>
</retencion>
<importeRetencion>21.00</importeRetencion>
</retencionReturn>
<retencionReturn>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>DETALLE DE
GANANCIAS</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>35</alicuota>
</retencion>
<importeRetencion>35.00</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>66.5</totalRetencion>
<totalRetencionAfip>45.5</totalRetencionAfip>
<totalOtrasRetenciones>21</totalOtrasRetenciones>
<totalNetoAPagar>2408.62</totalNetoAPagar>
<totalIvaRg4310_18>359.62</totalIvaRg4310_18>
<totalPagoSegunCondicion>2049</totalPagoSegunCondicion>
</ajusteCredito>
<ajusteDebito>
<nroOpComercial>0</nroOpComercial>
<fechaLiquidacion>2013-08-31</fechaLiquidacion>
<precioOperacion>0</precioOperacion>
<subTotal>6315</subTotal>
<importeIva>685.12</importeIva>
<operacionConIva>7000.12</operacionConIva>
<totalPesoNeto>0</totalPesoNeto>
<importes/>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>AL</codigoConcepto>
<detalleAclaratorio>almacenaje</detalleAclaratorio>
<diasAlmacenaje>10</diasAlmacenaje>
<precioPKGdiario>0.001</precioPKGdiario>
<baseCalculo>0</baseCalculo>
<alicuotaIva>10.5</alicuotaIva>
</deduccion>
<importeIva>0.00</importeIva>
```

123 

```
<importeDeduccion>0.00</importeDeduccion>
</deduccionReturn>
<deduccionReturn>
<deduccion>
<codigoConcepto>OD</codigoConcepto>
<detalleAclaratorio>otras</detalleAclaratorio>
<baseCalculo>1100</baseCalculo>
<alicuotaIva>21</alicuotaIva>
</deduccion>
<importeIva>231.00</importeIva>
<importeDeduccion>1331.00</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>1331</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>DETALLE DE
GANANCIAS</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>35</alicuota>
</retencion>
<importeRetencion>35.00</importeRetencion>
</retencionReturn>
<retencionReturn>
<retencion>
<codigoConcepto>OG</codigoConcepto>
<detalleAclaratorio>DETALLE DE
GANANCIAS</detalleAclaratorio>
<baseCalculo>1000</baseCalculo>
<alicuota>21</alicuota>
</retencion>
<importeRetencion>210.00</importeRetencion>
</retencionReturn>
<retencionReturn>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>DETALLE DE IVA</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>10.5</alicuota>
</retencion>
<importeRetencion>10.50</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>255.5</totalRetencion>
<totalRetencionAfip>45.5</totalRetencionAfip>
<totalOtrasRetenciones>210</totalOtrasRetenciones>
<totalNetoAPagar>5413.62</totalNetoAPagar>
<totalIvaRg4310_18>674.62</totalIvaRg4310_18>
<totalPagoSegunCondicion>4739</totalPagoSegunCondicion>
</ajusteDebito>
<totalesUnificados>
<subTotalDebCred>3000</subTotalDebCred>
```

124 

```
<totalBaseDeducciones>100</totalBaseDeducciones>
<subTotalGeneral>2900</subTotalGeneral>
<ivaDeducciones>21</ivaDeducciones>
<iva105>105</iva105>
<iva21>210</iva21>
<retencionesGanancias>0</retencionesGanancias>
<retencionesIVA>0</retencionesIVA>
<importeOtrasRetenciones>189</importeOtrasRetenciones>
<importeNeto>3005</importeNeto>
<ivaRG4310_18>315</ivaRG4310_18>
<pagoSCondicion>2690</pagoSCondicion>
</totalesUnificados>
<coe>330200007292</coe>
<estado>AC</estado>
</ajusteUnificado>
<errores/>
</ajusteContratoReturn>
</ns2:ajustePorContratoConsultarResp>
</S:Body>
</S:Envelope>
```

###### **Ejemplo 2: Se consulta un ajuste por contrato que fue anulado.** 

###### Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:ajustePorContratoConsultarReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>99999999999</cuit>
</auth>
<nroContrato>100001074</nroContrato>
</wsl:ajustePorContratoConsultarReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:ajustePorContratoConsultarResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<ajusteContratoReturn>
<errores>
<error>
<codigo>2109</codigo>
<descripcion>El Contrato no tiene un ajuste vigente.</descripcion>
</error>
</errores>
</ajusteContratoReturn>
</ns2:ajustePorContratoConsultarResp>
```

125 

```
</S:Body>
</S:Envelope>
```

##### **2.4.11 Consultar un ajuste por punto de emisión y número de orden (ajusteXNroOrdenConsultar)** 

Método que retorna los datos de un ajuste autorizado enviando como parámetro el número de orden y punto de emisión asignado cuando se efectivizó el ajuste. 

###### **2.4.11.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:ajusteXNroOrdenConsReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
</wsl:ajusteXNroOrdenConsReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **<mark><ajusteXNroOrdenConsReq></mark>** <mark>es del tipo</mark> **<mark>LpgAjusteXNroOrdenConsReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0126-07.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|auth|Contiene<br>información<br>referente a la<br>autenticación|S|LpgAuthType|--|
|ptoEmision|Punto de<br>Emisión<br>asociado a la<br>liquidación de<br>ajuste que se<br>quiere<br>consultar.|S|LpgPtoEmision|4|
|nroOrden|Nº de orden<br>asociado a la<br>liquidación de<br>ajuste que se<br>quiere<br>consultar.|S|long|18|



126 

###### **2.4.11.2 Mensaje de Respuesta** 

Retorna los datos del ajuste solicitado. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:ajusteXNroOrdenConsResp>
<ajusteXNroOrdenConsReturn>
<ajusteUnificado>
<ptoEmision>?</ptoEmision>
<nroOrden>?</nroOrden>
<nroContrato>?</nroContrato>
<coeAjustado>?</coeAjustado>
<codTipoOperacion>?</codTipoOperacion>
<ajusteCredito>
<nroOpComercial>?</nroOpComercial>
<fechaLiquidacion>?</fechaLiquidacion>
<precioOperacion>?</precioOperacion>
<subTotal>?</subTotal>
<importeIva>?</importeIva>
<operacionConIva>?</operacionConIva>
<totalPesoNeto>?</totalPesoNeto>
<importes>
<importeReturn>
<importe>?</importe>
<concepto>?</concepto>
<alicuota>?</alicuota>
<ivaCalculado>?</ivaCalculado>
</importeReturn>
</importes>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<diasAlmacenaje>?</diasAlmacenaje>
<precioPKGdiario>?</precioPKGdiario>
<comisionGastosAdm>?</comisionGastosAdm>
<baseCalculo>?</baseCalculo>
<alicuotaIva>?</alicuotaIva>
</deduccion>
<importeIva>?</importeIva>
<importeDeduccion>?</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>?</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<baseCalculo>?</baseCalculo>
<alicuota>?</alicuota>
<nroCertificadoRetencion>?</nroCertificadoRetencion>
<fechaCertificadoRetencion>?</fechaCertificadoRetencion>
<importeCertificadoRetencion>?</importeCertificadoRetencion>
</retencion>
<importeRetencion>?</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>?</totalRetencion>
<totalRetencionAfip>?</totalRetencionAfip>
<totalOtrasRetenciones>?</totalOtrasRetenciones>
<totalNetoAPagar>?</totalNetoAPagar>
<totalIvaRg4310_18>?</totalIvaRg4310_18>
<totalPagoSegunCondicion>?</totalPagoSegunCondicion>
</ajusteCredito>
<ajusteDebito>
<nroOpComercial>?</nroOpComercial>
<fechaLiquidacion>?</fechaLiquidacion>
<precioOperacion>?</precioOperacion>
<subTotal>?</subTotal>
<importeIva>?</importeIva>
```

127 

```
<operacionConIva>?</operacionConIva>
<totalPesoNeto>?</totalPesoNeto>
<importes>
<importeReturn>
<importe>?</importe>
<concepto>?</concepto>
<alicuota>?</alicuota>
<ivaCalculado>?</ivaCalculado>
</importeReturn>
</importes>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<diasAlmacenaje>?</diasAlmacenaje>
<precioPKGdiario>?</precioPKGdiario>
<comisionGastosAdm>?</comisionGastosAdm>
<baseCalculo>?</baseCalculo>
<alicuotaIva>?</alicuotaIva>
</deduccion>
<importeIva>?</importeIva>
<importeDeduccion>?</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>?</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>?</codigoConcepto>
<detalleAclaratorio>?</detalleAclaratorio>
<baseCalculo>?</baseCalculo>
<alicuota>?</alicuota>
<nroCertificadoRetencion>?</nroCertificadoRetencion>
<fechaCertificadoRetencion>?</fechaCertificadoRetencion>
<importeCertificadoRetencion>?</importeCertificadoRetencion>
</retencion>
<importeRetencion>?</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>?</totalRetencion>
<totalRetencionAfip>?</totalRetencionAfip>
<totalOtrasRetenciones>?</totalOtrasRetenciones>
<totalNetoAPagar>?</totalNetoAPagar>
<totalIvaRg4310_18>?</totalIvaRg4310_18>
<totalPagoSegunCondicion>?</totalPagoSegunCondicion>
</ajusteDebito>
<totalesUnificados>
<subTotalDebCred>?</subTotalDebCred>
<totalBaseDeducciones>?</totalBaseDeducciones>
<subTotalGeneral>?</subTotalGeneral>
<ivaDeducciones>?</ivaDeducciones>
<iva105>?</iva105>
<iva21>?</iva21>
<retencionesGanancias>?</retencionesGanancias>
<retencionesIVA>?</retencionesIVA>
<importeOtrasRetenciones>?</importeOtrasRetenciones>
<importeNeto>?</importeNeto>
<ivaRG4310_18>?</ivaRG4310_18>
<pagoSCondicion>?</pagoSCondicion>
</totalesUnificados>
<coe>?</coe>
<estado>?</estado>
</ajusteUnificado>
<errores>
<error>
<codigo>?</codigo>
<descripcion>?</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>?</codigo>
<descripcion>?</descripcion>
</error>
</erroresFormato>
<eventos>
```

128 

```
<evento>
<codigo>?</codigo>
<descripcion>?</descripcion>
</evento>
</eventos>
</ajusteXNroOrdenConsReturn>
</wsl:ajusteXNroOrdenConsResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

###### **<mark>< ajusteXNroOrdenConsResp></mark>** <mark>es del tipo</mark> **<mark>LpgAjusteXNroOrdenRespType.</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0129-03.png)


|**Campo/Grupo **|**Detalle**|**Oblig. **|**Tipo **|
|---|---|---|---|
|ajusteXNroOrdenCon<br>sReturn|Resultado del<br>requerimiento.|S|LpgAjusteConsReturnType|



**< ajusteXNroOrdenConsReturn >** Es del tipo **LpgAjusteConsReturnType** y contiene los siguientes campos: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0129-06.png)


|**Campo/Grupo**|**Detalle**|**Obligatorio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|ajusteUnificado|Datos enviados en la<br>respuesta al momento<br>de realizar el ajuste.|S|LpgAjusteUnificad<br>oRespType|--|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Posibles eventos a<br>futuro notificados<br>mediante este tag. Ej.<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.11.3 Validaciones del Negocio** 

###### **Validaciones Excluyentes** 

Aplican a este método las validaciones de negocio comunes con el resto de los métodos 

129 

###### **2.4.11.4 Ejemplo** 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:ajusteXNroOrdenConsReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>99999999999</cuit>
</auth>
<ptoEmision>142</ptoEmision>
<nroOrden>8</nroOrden>
</wsl:ajusteXNroOrdenConsReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:ajusteXNroOrdenConsResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<ajusteXNroOrdenConsReturn>
<ajusteUnificado>
<ptoEmision>142</ptoEmision>
<nroOrden>8</nroOrden>
<nroContrato>100001072</nroContrato>
<coeAjustado>0</coeAjustado>
<codTipoOperacion>2</codTipoOperacion>
<ajusteCredito>
<nroOpComercial>0</nroOpComercial>
<fechaLiquidacion>2013-08-31</fechaLiquidacion>
<precioOperacion>0</precioOperacion>
<subTotal>3315</subTotal>
<importeIva>370.12</importeIva>
<operacionConIva>3685.12</operacionConIva>
<totalPesoNeto>0</totalPesoNeto>
<importes/>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>OD</codigoConcepto>
<detalleAclaratorio>otras</detalleAclaratorio>
<baseCalculo>1000</baseCalculo>
<alicuotaIva>21</alicuotaIva>
</deduccion>
<importeIva>210.00</importeIva>
<importeDeduccion>1210.00</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>1210</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>DETALLE DE
GANANCIAS</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>35</alicuota>
</retencion>
<importeRetencion>35.00</importeRetencion>
```

130 

```
</retencionReturn>
<retencionReturn>
<retencion>
<codigoConcepto>OG</codigoConcepto>
<detalleAclaratorio>DETALLE DE
GANANCIAS</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>21</alicuota>
</retencion>
<importeRetencion>21.00</importeRetencion>
</retencionReturn>
<retencionReturn>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>DETALLE DE IVA</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>10.5</alicuota>
</retencion>
<importeRetencion>10.50</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>66.5</totalRetencion>
<totalRetencionAfip>45.5</totalRetencionAfip>
<totalOtrasRetenciones>21</totalOtrasRetenciones>
<totalNetoAPagar>2408.62</totalNetoAPagar>
<totalIvaRg4310_18>359.62</totalIvaRg4310_18>
<totalPagoSegunCondicion>2049</totalPagoSegunCondicion>
</ajusteCredito>
<ajusteDebito>
<nroOpComercial>0</nroOpComercial>
<fechaLiquidacion>2013-08-31</fechaLiquidacion>
<precioOperacion>0</precioOperacion>
<subTotal>6315</subTotal>
<importeIva>685.12</importeIva>
<operacionConIva>7000.12</operacionConIva>
<totalPesoNeto>0</totalPesoNeto>
<importes/>
<deducciones>
<deduccionReturn>
<deduccion>
<codigoConcepto>OD</codigoConcepto>
<detalleAclaratorio>otras</detalleAclaratorio>
<baseCalculo>1100</baseCalculo>
<alicuotaIva>21</alicuotaIva>
</deduccion>
<importeIva>231.00</importeIva>
<importeDeduccion>1331.00</importeDeduccion>
</deduccionReturn>
<deduccionReturn>
<deduccion>
<codigoConcepto>AL</codigoConcepto>
<detalleAclaratorio>almacenaje</detalleAclaratorio>
<diasAlmacenaje>10</diasAlmacenaje>
<precioPKGdiario>0.001</precioPKGdiario>
<baseCalculo>0</baseCalculo>
<alicuotaIva>10.5</alicuotaIva>
</deduccion>
<importeIva>0.00</importeIva>
<importeDeduccion>0.00</importeDeduccion>
</deduccionReturn>
</deducciones>
<totalDeduccion>1331</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>DETALLE DE
GANANCIAS</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
```

131 

```
<alicuota>35</alicuota>
</retencion>
<importeRetencion>35.00</importeRetencion>
</retencionReturn>
<retencionReturn>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>DETALLE DE IVA</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>10.5</alicuota>
</retencion>
<importeRetencion>10.50</importeRetencion>
</retencionReturn>
<retencionReturn>
<retencion>
<codigoConcepto>OG</codigoConcepto>
<detalleAclaratorio>DETALLE DE
GANANCIAS</detalleAclaratorio>
<baseCalculo>1000</baseCalculo>
<alicuota>21</alicuota>
</retencion>
<importeRetencion>210.00</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>255.5</totalRetencion>
<totalRetencionAfip>45.5</totalRetencionAfip>
<totalOtrasRetenciones>210</totalOtrasRetenciones>
<totalNetoAPagar>5413.62</totalNetoAPagar>
<totalIvaRg4310_18>674.62</totalIvaRg4310_18>
<totalPagoSegunCondicion>4739</totalPagoSegunCondicion>
</ajusteDebito>
<totalesUnificados>
<subTotalDebCred>3000</subTotalDebCred>
<totalBaseDeducciones>100</totalBaseDeducciones>
<subTotalGeneral>2900</subTotalGeneral>
<ivaDeducciones>21</ivaDeducciones>
<iva105>105</iva105>
<iva21>210</iva21>
<retencionesGanancias>0</retencionesGanancias>
<retencionesIVA>0</retencionesIVA>
<importeOtrasRetenciones>189</importeOtrasRetenciones>
<importeNeto>3005</importeNeto>
<ivaRG4310_18>315</ivaRG4310_18>
<pagoSCondicion>2690</pagoSCondicion>
</totalesUnificados>
<coe>330200007292</coe>
<estado>AC</estado>
</ajusteUnificado>
<errores/>
</ajusteXNroOrdenConsReturn>
</ns2:ajusteXNroOrdenConsResp>
</S:Body>
</S:Envelope>
```

##### **2.4.12 Consultar liquidaciones asociadas a un contrato (liquidacionPorContratoConsultar)** 

Método  que  retorna  las  liquidaciones  (COE)  asociadas  a  un  contrato  enviando  como parámetro el número de contrato. 

###### **2.4.12.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
```

132 

```
<soapenv:Header/>
<soapenv:Body>
<wsl:liquidacionPorContratoConsultarReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<nroContrato>LpgNumeroContratoType </nroContrato>
<cuitComprador>LpgCuitType</cuitComprador>
<cuitVendedor>LpgCuitType</cuitVendedor>
<cuitCorredor>LpgCuitType</cuitCorredor>
<codGrano>LpgCodigoGranoType</codGrano>
</wsl:liquidacionPorContratoConsultarReq>
</soapenv:Body>
</soapenv:Envelope>
```

Donde 

###### **< liquidacionPorContratoConsultarReq >** es del tipo **LpgLiqPorContratoConsReqType** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0133-03.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|auth|Contiene información<br>referente a la<br>autenticación|S|LpgAuthType|--|
|nroContrato|Número de contrato<br>que sequiere consultar|S|LpgNumeroContratoType|12|
|cuitComprador|CUIT del comprador|S|LpgCuitType|11|
|cuitVendedor|CUIT del vendedor|S|LpgCuitType|11|
|cuitCorredor|CUIT del corredor|N|LpgCuitType|11|
|codGrano|Código de Grano|S|LpgCodigoGranoType|3|



###### **2.4.12.2 Mensaje de Respuesta** 

Retorna las liquidaciones (COE) relacionadas con el contrato. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liquidacionPorContratoConsultarResp>
<liqPorContratoCons>
<errores>
<error>
<codigo>?</codigo>
<descripcion>?</descripcion>
</error>
</errores>
```

133 


![](images/WSLiquiGranos__manual-wslpg.pdf-0134-00.png)


<!-- Start of picture text -->
<erroresFormato><br><error><br><codigo>?</codigo><br><descripcion>?</descripcion><br></error><br></erroresFormato><br><eventos><br><evento><br><codigo>?</codigo><br><descripcion>?</descripcion><br></evento><br></eventos><br><coeRelacionados><br><coe>?</coe><br></coeRelacionados><br></liqPorContratoCons><br></wsl:liquidacionPorContratoConsultarResp><br></soapenv:Body><br></soapenv:Envelope><br><!-- End of picture text -->

Donde: 

###### **< liquidacionPorContratoConsultarResp >** es del tipo **LpgLiqPorContratoConsRespType.** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0134-03.png)



![](images/WSLiquiGranos__manual-wslpg.pdf-0134-04.png)


<!-- Start of picture text -->
Campo/Grupo  Detalle  Oblig.  Tipo<br>Resultado del  LpgLiqPorContratoConsRetur<br>liqPorContratoCons  S<br>requerimiento.  nType<br><!-- End of picture text -->


![](images/WSLiquiGranos__manual-wslpg.pdf-0134-05.png)


<!-- Start of picture text -->
<liqPorContratoCons > Es del tipo  LpgLiqPorContratoConsReturnType  y contiene los<br>siguientes campos:<br><!-- End of picture text -->


![](images/WSLiquiGranos__manual-wslpg.pdf-0134-06.png)


|**Campo/Grupo**|**Detalle**|**Obligatorio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Posibles eventos a<br>futuro notificados<br>mediante este tag. Ej.<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



134 

|**Campo/Grupo**|**Detalle**|**Obligatorio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
||Lista de COE||||
|coeRelacionados|relacionados con el<br>contrato|N|LpgArrCoeType|--|



**<mark>LpgArrCoeType</mark>** <mark>es un Array de <coe> del tipo long</mark> 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|coe|Es un elemento del array<br>coeRelacionados.|S|long|12|



###### **2.4.12.3 Validaciones del Negocio** 

###### **Validaciones Excluyentes** 

Aplican a este método las validaciones de negocio comunes con el resto de los métodos. 

###### **2.4.12.4 Ejemplo** 

**Ejemplo 1: Se consultan los COE asociados  al contrato número 100001072.  Debe indicarse  en  el  requerimiento  el  número  de  contrato,  el  CUIT  del  Comprador, Vendedor y código de grano del  contrato.  En este caso el contrato 100001072 no tiene corredor por tal motivo no se envía el CUIT del corredor.** 

###### Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liquidacionPorContratoConsultarReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>99999999999</cuit>
</auth>
<nroContrato>100001072</nroContrato>
<cuitComprador>99999999999</cuitComprador>
<cuitVendedor>30000000007</cuitVendedor>
<codGrano>31</codGrano>
</wsl:liquidacionPorContratoConsultarReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:liquidacionPorContratoConsultarResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<liqPorContratoCons>
<errores/>
<coeRelacionados>
<coe>330200007289</coe>
<coe>330200007290</coe>
<coe>330200007291</coe>
```

135 

```
<coe>330200007292</coe>
</coeRelacionados>
</liqPorContratoCons>
</ns2:liquidacionPorContratoConsultarResp>
</S:Body>
</S:Envelope>
```

##### **2.4.13 Consulta el último Nº de orden registrado (liquidacionUltimoNroOrdenConsultar)** 

Método  que  retorna  el  identificador  (Nº  de  Orden)  de  la  última  liquidación  enviada  y autorizada para la CUIT (<auth><cuit>) y el punto de emisión indicado en el requerimiento. 

###### **2.4.13.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liqUltNroOrdenReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<ptoEmision>LpgPtoEmision</ptoEmision>
</wsl:liqUltNroOrdenReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **<mark>< liqUltNroOrdenReq ></mark>** <mark>es del tipo</mark> **<mark>LpgLiqUltNroOrdenReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0136-07.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|auth|Contiene<br>información<br>referente a la<br>autenticación|S|LpgAuthType|--|
|ptoEmision|Punto de<br>emisión|S|LpgPtoEmision|4|



###### **2.4.13.2 Mensaje de Respuesta** 

Retorna  el  último  número  de  orden  registrado  para  el  punto  de  emisión  indicado,  sobre  las liquidaciones informadas por la CUIT representada (<auth><cuit>). 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liqUltNroOrdenResp>
<liqUltNroOrdenReturn>
```

136 

```
<nroOrden>long</nroOrden>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>string</codigo>
<descripcion>string</descripcion>
</evento>
</eventos>
</liqUltNroOrdenReturn>
</wsl:liqUltNroOrdenResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<mark>< liqUltNroOrdenResp ></mark>** <mark>es del tipo</mark> **<mark>LpgLiqUltNroOrdenRespType.</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0137-03.png)


|**Campo/Grupo **|**Detalle**|**Oblig. **|**Tipo **|
|---|---|---|---|
|liqUltNroOrdenReturn|Resultado del<br>requerimiento.|S|LpgLiqUltNroOrdenReturnType|



**< liqUltNroOrdenReturn >** Es del tipo **LpgLiqUltNroOrdenReturnType** y contiene los siguientes campos: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0137-06.png)


137 

|**Campo/Grupo**|**Detalle**|**Obligatorio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|nroOrden|Último número de<br>orden registrado para<br>para el punto de<br>emisión indicado de<br>las liquidaciones<br>autorizadas del<br>emisor. De no existir<br>liquidaciones<br>aprobadas, se<br>devolverá 0 (cero)<br>para el elemento<br>nroOrden.|N|long|18|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Posibles eventos a<br>futuro notificados<br>mediante este tag. Ej.<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.13.3 Ejemplo para “liquidacionUltimoNroOrdenConsultar”** 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:liqUltNroOrdenReq>
<auth>
<token>1</token>
<sign>2</sign>
<cuit>11111111111</cuit>
</auth>
<ptoEmision>1</ptoEmision>
</wsl:liqUltNroOrdenReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:liqUltNroOrdenResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<liqUltNroOrdenReturn>
<nroOrden>6</nroOrden>
</liqUltNroOrdenReturn>
</ns2:liqUltNroOrdenResp>
</S:Body>
</S:Envelope>
```

138 

##### **2.4.14 Consulta de Campañas disponibles (campaniasConsultar)** 

Permite listar las campañas habilitadas a informar en una liquidación. 

###### **2.4.14.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:campaniaReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
</wsl:campaniaReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **<mark><campaniaReq></mark>** <mark>es del tipo</mark> **<mark>LpgCampaniaReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0139-06.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|Auth|Contiene<br>información<br>referente a la<br>autenticación|S|LpgAuthType|--|



###### **2.4.14.2 Mensaje de Respuesta** 

Retorna las campañas habilitadas a informar en una liquidación. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:campaniaResp>
<campaniaReturn>
<campanias>
<codigoDescripcion>
<codigo>string</codigo>
<descripcion>string</descripcion>
</codigoDescripcion>
</campanias>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
```

139 

```
<descripcion>string</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>string</codigo>
<descripcion>string</descripcion>
</evento>
</eventos>
</campaniaReturn>
</wsl:campaniaResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<mark>< campaniaResp></mark>** <mark>es del tipo</mark> **<mark>LpgCampaniaRespType.</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0140-03.png)


|**Campo/Grupo**|**Detalle**|**Obligato**<br>**rio**|**Tipo**|
|---|---|---|---|
|campaniaReturn|Resultado del<br>requerimiento.|S|LpgCampaniaReturnType|



- **< campaniaReturn >** Es del tipo **LpgCampaniaReturnType** y contiene los siguientes 

- campos: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0140-06.png)


|**Campo/Grupo**|**Detalle**|**Oblig.**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|campanias|Array con las<br>campañas|N|LpgArrCodigoDescripcio<br>nType|--|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Posibles eventos a<br>futuro notificados<br>mediante este tag. Ej.<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.14.3 Ejemplo para “campaniasConsultar”** 

###### Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
```

140 

```
<wsl:campaniaReq>
<auth>
<token>1</token>
<sign>2</sign>
<cuit>11111111111</cuit>
</auth>
</wsl:campaniaReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response `<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:campaniaResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/"> <campaniaReturn> <campanias> <codigoDescripcion> <codigo>708</codigo> <descripcion>2007/2008</descripcion> </codigoDescripcion> ... </campanias> </campaniaReturn> </ns2:campaniaResp> </S:Body> </S:Envelope>` 

##### **<mark>2.4.15 Consulta de tipos de Granos (tipoGranoConsultar)</mark>** 

Permite consultar los posibles tipos de granos a informar en una liquidación. 

###### **2.4.15.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoGranoReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
</wsl:tipoGranoReq>
</soapenv:Body>
</soapenv:Envelope>
```

**<mark><tipoGranoReq></mark>** <mark>es del tipo</mark> **<mark>LpgTipoGranoReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0141-08.png)


141 

||**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|---|
|auth||Contiene<br>información<br>referente a la<br>autenticación|S|LpgAuthType|--|



###### **2.4.15.2 Mensaje de Respuesta** 

Retorna los tipos de granos habilitados a informar en una liquidación. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoGranoResp>
<tipoGranoReturn>
<granos>
<grano>
<codigo>string</codigo>
<detalle>string</detalle>
</grano>
</granos>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>string</codigo>
<descripcion>string</descripcion>
</evento>
</eventos>
</tipoGranoReturn>
</wsl:tipoGranoResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0142-06.png)


<!-- Start of picture text -->
< tipoGranoResp >  es del tipo  LpgTipoGranoRespType.<br>Obligat<br>Campo/Grupo  Detalle  Tipo<br>orio<br>Resultado del<br>tipoGranoReturn  S  LpgTipoGranoReturnType<br>requerimiento.<br><!-- End of picture text -->

**<mark><</mark> tipoGranoReturn** **<mark>></mark>** Es del tipo **LpgTipoGranoReturnType** y contiene los sig. campo: 

142 


![](images/WSLiquiGranos__manual-wslpg.pdf-0143-00.png)


|**Campo/Grupo**|**Detalle**|**Obligatorio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|granos|Detalle de granos<br>habilitados.|N|LpgArrCodigoDesc<br>ripcionType|--|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Posibles eventos a<br>futuro notificados<br>mediante este tag. Ej.<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.15.3 Ejemplo para “tipoGranoConsultar”** 

###### Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoGranoReq>
<auth>
<token>1</token>
<sign>2</sign>
<cuit>11111111111</cuit>
</auth>
</wsl:tipoGranoReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:tipoGranoResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<tipoGranoReturn>
<granos>
<grano>
<codigo>1</codigo>
<detalle>LINO</detalle>
<factor>O</factor>
</grano>
...
</granos>
</tipoGranoReturn>
</ns2:tipoGranoResp>
</S:Body>
</S:Envelope>
```

143 

##### **2.4.16 Consulta de Grados según Grano. (codigoGradoReferenciaConsultar)** 

Este método permite consultar los posibles grados a utilizar en una liquidación. 

###### **2.4.16.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:gradoReferenciaReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
</wsl:gradoReferenciaReq>
</soapenv:Body>
</soapenv:Envelope>
```

**<mark><gradoReferenciaReq></mark>** <mark>es del tipo</mark> **<mark>LpgGradoRefReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0144-06.png)


||**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|---|
|auth||Contiene<br>información<br>referente a la<br>autenticación|S|LpgAuthType|--|



###### **2.4.16.2 Mensaje de Respuesta** 

Retorna la lista de grados posibles que se pueden informar como grado de referencia o entregado del grano que se liquida. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:gradoReferenciaResp>
<gradoRefReturn>
<gradosRef>
<codigoDescripcion>
<codigo>string</codigo>
<descripcion>string</descripcion>
</codigoDescripcion>
</gradosRef>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
```

144 

```
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>string</codigo>
<descripcion>string</descripcion>
</evento>
</eventos>
</gradoRefReturn>
</wsl:gradoReferenciaResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

###### **<mark><gradoRefResp></mark>** <mark>es del tipo</mark> **<mark>LpgGradoRefRespType.</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0145-03.png)



![](images/WSLiquiGranos__manual-wslpg.pdf-0145-04.png)


<!-- Start of picture text -->
Campo/Grupo  Detalle  Obligatorio  Tipo<br>Resultado del<br>gradoRefReturn  S  LpgGradoRefReturnType<br>requerimiento.<br><!-- End of picture text -->

###### **<gradoRefReturn >** Es del tipo **LpgGradoRefReturnType** y contiene los siguientes campos: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0145-06.png)


|**Campo/Grupo**|**Detalle**|**Obligat**<br>**orio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|gradosRef|Array con los grados<br>de referencia.|N|LpgArrGradoRefType|--|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Posibles eventos a<br>futuro notificados<br>mediante este tag. Ej.<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



**<LpgArrGradoRefType>** Es un array que contiene **<gradoRef>** del tipo **LpgArrCodigoDescripcionType** : 

145 


![](images/WSLiquiGranos__manual-wslpg.pdf-0146-00.png)


|**Campo/Grupo**|**Detalle**|**Obliga**<br>**torio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|gradoRef|Un grado de<br>referencia|S|LpgCodigoDescripcionType|--|



###### **2.4.16.3 Ejemplo para “codigoGradoReferenciaConsultar”** 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:gradoReferenciaReq>
<auth>
<token>123</token>
<sign>456</sign>
<cuit>11111111111</cuit>
</auth>
</wsl:gradoReferenciaReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:gradoReferenciaResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<gradoRefReturn>
<gradosRef>
<gradoRef>
<codigo>G1</codigo>
<detalle>Grado 1</detalle>
</gradoRef>
<codigoDescripcion>
<codigo>G2</codigo>
<descripcion>Grado 2</descripcion>
</codigoDescripcion>
<codigoDescripcion>
<codigo>G3</codigo>
<descripcion>Grado 3</descripcion>
</codigoDescripcion>
</gradosRef>
</gradoRefReturn>
</ns2:gradoReferenciaResp>
</S:Body>
</S:Envelope>
```

146 

##### **2.4.17 Consulta de Grado y Valor según Grano Entregado. (codigoGradoEntregadoXTipoGranoConsultar)** 

Permite consultar el valor de cada grado para un determinado grano.  Para lo cual se deberá indicar  en  la  solicitud  (request)  el  código  de  grano  <codGrano>  por  el  cual  se  está consultando. 

###### **2.4.17.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:gradoEntregadoReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<codGrano>LpgCodigoGranoType</codGrano>
</wsl:gradoEntregadoReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **<mark>< gradoEntregadoReq></mark>** <mark>es del tipo</mark> **<mark>LpgGradoEntReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0147-06.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|auth|Contiene<br>información<br>referente a la<br>autenticación|S|LpgAuthType|--|
|codGrano|Código de<br>grano del cual<br>se desea<br>conocer el valor<br>para cada<br>grado.|S|LpgCodigoGranoType|--|



###### **2.4.17.2 Mensaje de Respuesta** 

Retorna los grados y valores asociados para el grano indicado en la solicitud. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:gradoEntregadoResp>
<gradoEntReturn>
<gradoEnt>
<gradosEnt>
```

147 

```
<codigoDescripcion>
<codigo>string</codigo>
<descripcion>string</descripcion>
</codigoDescripcion>
<valor>decimal</valor>
</gradosEnt>
</gradoEnt>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>string</codigo>
<descripcion>string</descripcion>
</evento>
</eventos>
</gradoEntReturn>
</wsl:gradoEntregadoResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

- **<mark>< gradoEntregadoResp></mark>** <mark>es del tipo</mark> **<mark>LpgGradoEntRespType.</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0148-03.png)


|**Campo/Grupo **|**Detalle**|**Obligatorio**|**Tipo **|
|---|---|---|---|
|gradoEntReturn|Resultado del<br>requerimiento.|S|LpgGradoEntReturnType|



**<gradoEntReturn >** Es del tipo **LpgGradoEntReturnType** y contiene los siguientes campos: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0148-06.png)



![](images/WSLiquiGranos__manual-wslpg.pdf-0148-07.png)


<!-- Start of picture text -->
Obligat  Longitu<br>Campo/Grupo  Detalle  Tipo<br>orio  d<br><!-- End of picture text -->

148 

|gradoEnt|Array con detalle de<br>grados y valores<br>posibles de informar.|N|LpgArrGradoEntType|--|
|---|---|---|---|---|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Posibles eventos a<br>futuro notificados<br>mediante este tag. Ej.<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **<LpgArrGradoEntType>** Es un array que contiene <gradosEnt> del tipo **LpgGradoEntType** : 


![](images/WSLiquiGranos__manual-wslpg.pdf-0149-02.png)


|**Campo/Grupo**|**Detalle**|**Obligat**<br>**orio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
||Un código de grado||||
|gradoEnt|con la graduación<br>posible a informar.|S|LpgGradoEntType|--|



###### <mark><</mark> **LpgGradoEntType>** contiene los siguientes campos: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0149-05.png)


|**Campo/Grupo**|**Detalle**|**Obligat**<br>**orio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|codigoDescripcion|Código y Detalle<br>delgrado|S|LpgCodigoDescripcionType|--|
|valor|Graduación<br>correspondiente<br>algrado.|S|decimal||



Cuando <valor> es 0 (cero), opciones (FG) -fuera de grado- , significa que en estos casos el valor del grado no está predefinido, es decir que de seleccionar alguna de las opciones fuera de grado, deberá informar el valor que corresponda en <valGradoEnt> excepto el 0 (cero) 

###### **2.4.17.3 Ejemplo para “codigoGradoEntregadoXTipoGranoConsultar”** 

Se desea conocer para el código de grano 1 “Lino” el valor posible a informar para cada grado 

###### Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
```

149 

```
<wsl:gradoEntregadoReq>
<auth>
<token>1</token>
<sign>2</sign>
<cuit>11111111111</cuit>
</auth>
<codGrano>1</codGrano>
</wsl:gradoEntregadoReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response `<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:gradoEntregadoResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/"> <gradoEntReturn> <gradoEnt> <gradoEnt> <codigoDescripcion> <codigo>G1</codigo> <descripcion>Grado 1</descripcion> </codigoDescripcion> <valor>1.01</valor> </gradoEnt> <gradoEnt> <codigoDescripcion> <codigo>G2</codigo> <descripcion>Grado 2</descripcion> </codigoDescripcion> <valor>1.00</valor> </gradoEnt> <gradoEnt> <codigoDescripcion> <codigo>G3</codigo> <descripcion>Grado 3</descripcion> </codigoDescripcion> <valor>0.985</valor> </gradoEnt> ... </gradoEntReturn> </ns2:gradoEntregadoResp> </S:Body> </S:Envelope>` 

##### **2.4.18 Consulta de tipos de Certificados de Depósito. (tipoCertificadoDepositoConsultar)** 

Permite consultar cuales son los certificados de depósito posibles de informar en el array de certificados de una liquidación. 

150 

###### **2.4.18.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoCertificadoDepReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
</wsl:tipoCertificadoDepReq>
</soapenv:Body>
</soapenv:Envelope>
```

**<mark><tipoCertificadoDepReq></mark>** <mark>es del tipo</mark> **<mark>LpgTipoCertDepReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0151-04.png)


||**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|---|
|auth||Contiene<br>información<br>referente a la<br>autenticación|S|LpgAuthType|--|



###### **2.4.18.2 Mensaje de Respuesta** 

Retorna los tipos de certificados de depósito habilitados en este servicio. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoCertificadoDepResp>
<tipoCertDepReturn>
<tiposCertDep>
<codigoDescripcion>
<codigo>string</codigo>
<descripcion>string</descripcion>
</codigoDescripcion>
</tiposCertDep>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
<eventos>
```

151 

```
<evento>
<codigo>string</codigo>
<descripcion>string</descripcion>
</evento>
</eventos>
</tipoCertDepReturn>
</wsl:tipoCertificadoDepResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

###### **<mark>< tipoCertificadoDepResp></mark>** <mark>es del tipo</mark> **<mark>LpgTipoCertDepRespType.</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0152-03.png)



![](images/WSLiquiGranos__manual-wslpg.pdf-0152-04.png)


<!-- Start of picture text -->
Campo/Grupo  Detalle  Obligatorio  Tipo<br>Resultado del<br>tipoCertDepReturn  S  LpgTipoCertDepReturnType<br>requerimiento.<br><!-- End of picture text -->

**<tipoCertDepReturn >** Es del tipo **LpgTipoCertDepReturnType** y contiene los siguientes campos: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0152-06.png)


|**Campo/Grupo**|**Detalle**|**Obligat**<br>**orio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|tiposCertDep|Array que detalla los<br>tipos de certificados<br>habilitados.|N|LpgArrCodigoDescripci<br>onType|--|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Posibles eventos a<br>futuro notificados<br>mediante este tag. Ej.<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.18.3 Ejemplo para “tipoCertificadoDepositoConsultar”** 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
```

```
<soapenv:Header/>
<soapenv:Body>
<wsl:provinciasReq>
```

152 

```
<auth>
<token>1</token>
<sign>2</sign>
<cuit>11111111111</cuit>
</auth>
</wsl:provinciasReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:tipoCertificadoDepResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<tipoCertDepReturn>
<tiposCertDep>
<codigoDescripcion>
<codigo>1</codigo>
<descripcion>F1116/RT</descripcion>
</codigoDescripcion>
...
</tiposCertDep>
</tipoCertDepReturn>
</ns2:tipoCertificadoDepResp>
</S:Body>
</S:Envelope>
```

##### **2.4.19 Consulta de tipos de Deducciones. (tipoDeduccionConsultar)** 

Permite consultar cuales son los tipos de deducciones posibles de informar en el array de deducciones de la liquidación. 

###### **2.4.19.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoDeduccionReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
</wsl:tipoDeduccionReq>
</soapenv:Body>
</soapenv:Envelope>
```

**<mark><tipoDeduccionReq></mark>** <mark>es del tipo</mark> **<mark>LpgTipoDeduccionReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0153-09.png)


153 

||**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|---|
|auth||Contiene<br>información<br>referente a la<br>autenticación|S|LpgAuthType|--|



###### **2.4.19.2 Mensaje de Respuesta** 

Retorna los tipos de deducciones habilitadas en este servicio. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoDeduccionResp>
<tipoDeduccionReturn>
<tiposDeduccion>
<codigoDescripcion>
<codigo>string</codigo>
<descripcion>string</descripcion>
</codigoDescripcion>
</tiposDeduccion>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>string</codigo>
<descripcion>string</descripcion>
</evento>
</eventos>
</tipoDeduccionReturn>
</wsl:tipoDeduccionResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

###### **<mark>< tipoDeduccionResp></mark>** <mark>es del tipo</mark> **<mark>LpgTipoDeduccionRespType.</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0154-07.png)


|**Campo/Grupo **|**Detalle**|**Obligatorio**|**Tipo **|
|---|---|---|---|
|tipoDeduccionReturn|Resultado del<br>requerimiento.|S|LpgTipoDeduccionReturnType|



154 

**<tipoDeduccionReturn >** Es del tipo **LpgTipoDeduccionReturnType** y contiene los siguientes campos: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0155-01.png)


|**Campo/Grupo**|**Detalle**|**Obligat**<br>**orio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|tiposDeduccion|Array que detalla los<br>tipos deducciones<br>habilitadas en este<br>servicio.|N|LpgArrCodigoDescripci<br>onType|--|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Posibles eventos a<br>futuro notificados<br>mediante este tag. Ej,<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.19.3 Ejemplo para “tipoDeduccionConsultar”** 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoDeduccionReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
</wsl:tipoDeduccionReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:tipoDeduccionResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<tipoDeduccionReturn>
<tiposDeduccion>
<codigoDescripcion>
<codigo>CO</codigo>
<descripcion>Comision o Gastos
Administrativos</descripcion>
</codigoDescripcion>
```

155 

```
...
</tipoDeduccionReturn>
</ns2:tipoDeduccionResp>
</S:Body>
</S:Envelope>
```

##### **2.4.20 Consulta de tipos de Retenciones. (tipoRetencionConsultar)** 

Permite consultar cuales son los tipos de retenciones posibles de informar en el array de retenciones de la liquidación. 

###### **2.4.20.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoRetencionReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
</wsl:tipoRetencionReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **<mark>< tipoRetencionReq></mark>** <mark>es del tipo</mark> **<mark>LpgTipoRetencionReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0156-07.png)


||**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|---|
|auth||Contiene<br>información<br>referente a la<br>autenticación|S|LpgAuthType|--|



###### **2.4.20.2 Mensaje de Respuesta** 

Retorna los tipos de retenciones habilitadas en este servicio. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoRetencionResp>
<tipoRetencionReturn>
<tiposRetencion>
<codigoDescripcion>
<codigo>string</codigo>
<descripcion>string</descripcion>
</codigoDescripcion>
```

156 

```
</tiposRetencion>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>string</codigo>
<descripcion>string</descripcion>
</evento>
</eventos>
</tipoRetencionReturn>
</wsl:tipoRetencionResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0157-02.png)


<!-- Start of picture text -->
< tipoRetencionResp>  es del tipo  LpgTipoRetencionRespType.<br>Campo/Grupo  Detalle  Obligatorio  Tipo<br>Resultado del<br>tipoRetencionReturn  S  LpgTipoRetencionReturnType<br>requerimiento.<br>< tipoRetencionReturn >  Es del tipo  LpgTipoRetencionReturnType  y contiene los<br>siguientes campos:<br><!-- End of picture text -->


![](images/WSLiquiGranos__manual-wslpg.pdf-0157-03.png)


|**Campo/Grupo**|**Detalle**|**Obligat**<br>**orio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|tiposRetencion|Array que detalla los<br>tipos de tipos de<br>retenciones<br>habilitadas.<br>|N|LpgArrCodigoDescripci<br>onType|--|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|



157 

|**Campo/Grupo**|**Detalle**|**Obligat**<br>**orio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
||Posibles eventos a<br>futuro notificados||||
|eventos|mediante este tag. Ej.<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.20.3 Ejemplo para “tipoRetencionConsultar”** 

###### Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoRetencionReq>
<auth>
<token>1</token>
<sign>2</sign>
<cuit>11111111111</cuit>
</auth>
</wsl:tipoRetencionReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:tipoRetencionResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<tipoRetencionReturn>
<tiposRetencion>
<codigoDescripcion>
<codigo>RI</codigo>
<descripcion>I.V.A.</descripcion>
</codigoDescripcion>
...
</tiposRetencion>
</tipoRetencionReturn>
</ns2:tipoRetencionResp>
</S:Body>
</S:Envelope>
```

##### **<mark>2.4.21 Consulta de Puertos habilitados. (puertoConsultar)</mark>** 

Permite consultar los puertos posibles de informar en una liquidación. 

###### **2.4.21.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:puertoReq>
```

158 

```
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
</wsl:puertoReq>
</soapenv:Body>
</soapenv:Envelope>
```

**<mark><puertoReq></mark>** <mark>es del tipo</mark> **<mark>LpgPuertoReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0159-02.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|Auth|Contiene<br>información<br>referente a la<br>autenticación|S|LpgAuthType|--|



###### **2.4.21.2 Mensaje de Respuesta** 

Retorna los puertos habilitados en el presente servicio. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:puertoResp>
<puertoReturn>
<puertos>
<codigoDescripcion>
<codigo>string</codigo>
<descripcion>string</descripcion>
</codigoDescripcion>
</puertos>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>string</codigo>
<descripcion>string</descripcion>
</evento>
</eventos>
</puertoReturn>
</wsl:puertoResp>
</soapenv:Body>
```

159 

```
</soapenv:Envelope>
```

Donde: 

###### **<mark><puertoResp></mark>** <mark>es del tipo</mark> **<mark>LpgPuertoRespType.</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0160-03.png)


|**Campo/Grupo **|**Detalle**|**Obligatorio**|**Tipo **|
|---|---|---|---|
|puertoReturn|Resultado del<br>requerimiento.|S|LpgPuertoReturnType|



**<mark><</mark> puertoReturn** **<mark>></mark>** Es del tipo **LpgPuertoReturnType** y contiene los siguientes campos: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0160-06.png)


|**Campo/Grupo**|**Detalle**|**Obligat**<br>**orio**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|puertos|Array con detalle de<br>los puertos habilitados<br>en este servicio.|N|LpgArrCodigoDescripci<br>onType|--|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Posibles eventos a<br>futuro notificados<br>mediante este tag. Ej.<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.21.3 Ejemplo para “puertoConsultar”** 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
```

```
<soapenv:Header/>
<soapenv:Body>
<wsl:puertoReq>
<auth>
<token>123</token>
<sign>456</sign>
<cuit>11111111111</cuit>
</auth>
</wsl:puertoReq>
</soapenv:Body>
</soapenv:Envelope>
```

160 

Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:puertoResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<puertoReturn>
<puertos>
<codigoDescripcion>
<codigo>1</codigo>
<descripcion>SAN LORENZO/SAN MARTIN</descripcion>
</codigoDescripcion>
<codigoDescripcion>
<codigo>2</codigo>
<descripcion>ROSARIO</descripcion>
</codigoDescripcion>
<codigoDescripcion>
<codigo>3</codigo>
<descripcion>BAHIA BLANCA</descripcion>
</codigoDescripcion>
<codigoDescripcion>
<codigo>4</codigo>
<descripcion>NECOCHEA</descripcion>
</codigoDescripcion>
...
</puertoReturn>
</ns2:puertoResp>
</S:Body>
</S:Envelope>
```

##### **<mark>2.4.22 Consulta de Tipos de Actividad.  (tipoActividadConsultar)</mark>** 

Permite consultar la nómina de actividades habilitadas en el presente servicio. 

###### **2.4.22.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoActividadReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
</wsl:tipoActividadReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **<mark>< tipoActividadReq></mark>** <mark>es del tipo</mark> **<mark>LpgTipoActividadReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0161-08.png)


161 

||**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|---|
|auth||Contiene<br>información<br>referente a la<br>autenticación|S|LpgAuthType|--|



###### **2.4.22.2 Mensaje de Respuesta** 

Retorna las actividades habilitadas a utilizar en este servicio. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoActividadResp>
<tipoActividadReturn>
<tiposActividad>
<codigoDescripcion>
<codigo>string</codigo>
<descripcion>string</descripcion>
</codigoDescripcion>
</tiposActividad>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>string</codigo>
<descripcion>string</descripcion>
</evento>
</eventos>
</tipoActividadReturn>
</wsl:tipoActividadResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<mark>< tipoActividadResp></mark>** <mark>es del tipo</mark> **<mark>LpgTipoActividadRespType.</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0162-07.png)


|**Campo/Grupo**|**Detalle**|**Obligat**<br>**orio**|**Tipo**|
|---|---|---|---|
|tipoActividadReturn|Resultado del<br>requerimiento.|S|LpgTipoActividadReturnType|



162 

**<tipoActividadReturn>** Es del tipo **LpgTipoActividadReturnType** y contiene los siguientes campos: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0163-01.png)


|**Campo/Grupo**|**Detalle**|**Oblig**<br>**atori**<br>**o**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|tiposActividad|Array con detalle de<br>las actividades<br>habilitadas.|N|LpgArrCodigoDescripcion<br>Type|--|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Posibles eventos a<br>futuro notificados<br>mediante este tag. Ej.<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.22.3 Ejemplo para “tipoActividadConsultar”** 

###### Response 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoActividadReq>
<auth>
<token>xxx</token>
<sign>x</sign>
<cuit>11111111111</cuit>
</auth>
</wsl:tipoActividadReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:tipoActividadResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<tipoActividadReturn>
<tiposActividad>
<codigoDescripcion>
<codigo>107</codigo>
```

163 

```
<descripcion>FRACCIONADOR</descripcion>
</codigoDescripcion>
<codigoDescripcion>
<codigo>36</codigo>
<descripcion>ACOPIADOR - CONSIGNATARIO</descripcion>
</codigoDescripcion>
...
</tiposActividad>
</tipoActividadReturn>
</ns2:tipoActividadResp>
</S:Body>
</S:Envelope>
```

##### **2.4.23 Consulta de Tipos de Actividades del emisor/representado. (tipoActividadRepresentadoConsultar)** 

Permite consultar cuales son las actividades en las que se encuentra inscripto en RUCA el emisor/representado (<auth><cuit>). 

###### **2.4.23.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoActividadRepresentadoReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
</wsl:tipoActividadRepresentadoReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **<mark><tipoActividadRepresentadoReq></mark>** <mark>es del tipo</mark> **<mark>LpgTipoActividadReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0164-07.png)


||**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|---|
|auth||Contiene<br>información<br>referente a la<br>autenticación|S|LpgAuthType|--|



###### **2.4.23.2 Mensaje de Respuesta** 

Retorna  las  actividades  que  se  encuentran  activas  para  la  CUIT  del  tag  de  autorización <auth><cuit>. En el caso de no tener actividades vinculadas se notifica al contribuyente mediante el array de errores. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
```

164 

```
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoActividadRepresentadoResp>
<tipoActividadReturn>
<tiposActividad>
<codigoDescripcion>
<codigo>string</codigo>
<descripcion>string</descripcion>
</codigoDescripcion>
</tiposActividad>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>string</codigo>
<descripcion>string</descripcion>
</evento>
</eventos>
</tipoActividadReturn>
</wsl:tipoActividadRepresentadoResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<mark>< tipoActividadResp></mark>** <mark>es del tipo</mark> **<mark>LpgTipoActividadRespType.</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0165-03.png)


|**Campo/Grupo**|**Detalle**|**Obligat**<br>**orio**|**Tipo**|
|---|---|---|---|
|tipoActividadReturn|Resultado del<br>requerimiento.|S|LpgTipoActividadReturnType|



**<tipoActividadReturn>** Es del tipo **LpgTipoActividadReturnType** y contiene los siguientes campos: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0165-06.png)


165 

|**Campo/Grupo**|**Detalle**|**Oblig**<br>**atori**<br>**o**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|tiposActividad|Array con detalle de<br>las actividades activas<br>que registra quien<br>realiza la consulta.|N|LpgArrCodigoDescripcion<br>Type|--|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Posibles eventos a<br>futuro notificados<br>mediante este tag. Ej.<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.23.3 Ejemplo para “tipoActividadRepresentadoConsultar”** 

###### Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoActividadRepresentadoReq>
<auth>
<token>XXX</token>
<sign>XXX</sign>
<cuit>11111111111</cuit>
</auth>
</wsl:tipoActividadRepresentadoReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:tipoActividadRepresentadoResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<tipoActividadReturn>
<tiposActividad>
<codigoDescripcion>
<codigo>93</codigo>
<descripcion>MERCADO DE FUTUROS Y OPCIONES O MERCADO A
TERMINO</descripcion>
</codigoDescripcion>
<codigoDescripcion>
<codigo>40</codigo>
<descripcion>EXPORTADOR</descripcion>
</codigoDescripcion>
<codigoDescripcion>
<codigo>38</codigo>
<descripcion>CORREDOR</descripcion>
</codigoDescripcion>
</tiposActividad>
</tipoActividadReturn>
```

166 

```
</ns2:tipoActividadRepresentadoResp>
</S:Body>
</S:Envelope>
```

##### **<mark>2.4.24 Consulta las provincias habilitadas.  (provinciasConsultar)</mark>** 

Permite consultar las provincias habilitadas a informar en una liquidación mediante este servicio. 

###### **2.4.24.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:provinciasReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
</wsl:provinciasReq>
</soapenv:Body>
</soapenv:Envelope>
```

**<mark><provinciasReq></mark>** <mark>es del tipo</mark> **<mark>LpgProvinciasReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0167-07.png)


||**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|---|
|auth||Contiene<br>información<br>referente a la<br>autenticación.|S|LpgAuthType|--|



###### **2.4.24.2 Mensaje de Respuesta** 

Retorna las provincias habilitadas a utilizar en el presente servicio. En el caso de no existir datos se notifica al contribuyente mediante el array de errores. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:provinciasResp>
<provinciasReturn>
<provincias>
<codigoDescripcion>
<codigo>string</codigo>
<descripcion>string</descripcion>
</codigoDescripcion>
```

167 

```
</provincias>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>string</codigo>
<descripcion>string</descripcion>
</evento>
</eventos>
</provinciasReturn>
</wsl:provinciasResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<mark>< provinciasResp></mark>** <mark>es del tipo</mark> **<mark>LpgProvinciasRespType.</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0168-03.png)


|**Campo/Grupo**|**Detalle**|**Obligat**<br>**orio**|**Tipo**|
|---|---|---|---|
|provinciasReturn|Resultado del<br>requerimiento.|S|LpgProvinciasReturnType|



**<provinciasReturn>** Es del tipo **LpgProvinciasReturnType** y contiene los siguientes campos: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0168-06.png)


|**Campo/Grupo**|**Detalle**|**Oblig**<br>**atori**<br>**o**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|provincias|Array con las<br>provincias habilitadas.|N|LpgArrCodigoDescripcion<br>Type|--|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|



168 

||Posibles eventos a<br>futuro notificados||||
|---|---|---|---|---|
|eventos|mediante este tag. Ej,<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.24.3 Ejemplo para “provinciaConsultar”** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:provinciasReq>
<auth>
<token>123</token>
<sign>456</sign>
<cuit>11111111111</cuit>
</auth>
</wsl:provinciasReq>
</soapenv:Body>
</soapenv:Envelope>
```

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:provinciasResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<provinciasReturn>
<provincias>
<codigoDescripcion>
<codigo>1</codigo>
<descripcion>BUENOS AIRES</descripcion>
</codigoDescripcion>
...
</provincias>
</provinciasReturn>
</ns2:provinciasResp>
</S:Body>
</S:Envelope>
```

##### **2.4.25 Consulta de localidades por provincia. (localidadXProvinciaConsultar)** 

Permite consultar cuales son las localidades habilitadas a informar en una liquidación para una provincia determinada.  Para lo cual deberá enviarse en el request el código de provincia por el cual se está consultando. 

###### **2.4.25.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:localidadReq>
<auth>
```

169 

```
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<codProvincia>string</codProvincia>
</wsl:localidadReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### **<mark>< localidadReq></mark>** <mark>es del tipo</mark> **<mark>LpgLocalidadReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0170-02.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|auth|Contiene<br>información<br>referente a la<br>autenticación|S|LpgAuthType|--|
|codProvincia|Código de<br>Provincia para<br>el cual se desea<br>conocer las<br>localidades.|S|string|2|



###### **2.4.25.2 Mensaje de Respuesta** 

Retorna las localidades que se encuentran activas para el presente servicio según el código de provincia indicado en la solicitud. En el caso de no existir localidades a listar se notifica al contribuyente mediante el array de errores. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:localidadResp>
<localidadesReturn>
<localidades>
<codigoDescripcion>
<codigo>string</codigo>
<descripcion>string</descripcion>
</codigoDescripcion>
</localidades>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
```

170 

```
</erroresFormato>
<eventos>
<evento>
<codigo>string</codigo>
<descripcion>string</descripcion>
</evento>
</eventos>
</localidadesReturn>
</wsl:localidadResp>
</soapenv:Body>
</soapenv:Envelope>
```

###### Donde: 

###### **<mark><localidadResp></mark>** <mark>es del tipo</mark> **<mark>LpgLocalidadesRespType.</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0171-03.png)



![](images/WSLiquiGranos__manual-wslpg.pdf-0171-04.png)


<!-- Start of picture text -->
Obligat<br>Campo/Grupo  Detalle  Tipo<br>orio<br>Resultado del<br>localidadesReturn  S  LpgLocalidadesReturnType<br>requerimiento.<br><!-- End of picture text -->

**<localidadesReturn>** Es del tipo **LpgLocalidadesReturnType** y contiene los siguientes campos: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0171-06.png)


|**Campo/Grupo**|**Detalle**|**Oblig**<br>**atori**<br>**o**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|localidades|Array con las<br>localidades habilitadas<br>para la provincia<br>indicada.|N|LpgArrCodigoDescripcion<br>Type|--|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|
|Eventos|Posibles eventos a<br>futuro notificados<br>mediante este tag. Ej.<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.25.3 Ejemplo para “localidadesConsultar”** 

Request 

171 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:localidadReq>
<auth>
<token>123</token>
<sign>456</sign>
<cuit>11111111111</cuit>
</auth>
<codProvincia>1</codProvincia>
</wsl:localidadReq>
</soapenv:Body>
</soapenv:Envelope
```

Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:localidadResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<localidadesReturn>
<localidades>
<codigoDescripcion>
<codigo>3</codigo>
<descripcion>12 DE AGOSTO</descripcion>
</codigoDescripcion>
...
</localidades>
</localidadesReturn>
</ns2:localidadResp>
</S:Body>
</S:Envelope>
```

##### **2.4.26 Consulta tipo de Operación por Actividad. (tipoOperacionXActividadConsultar)** 

Permite consultar los tipos de operación posibles a realizar, dependiendo de la actividad informada en la liquidación. 

###### **2.4.26.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoOperacionReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<nroActLiquida>long</nroActLiquida>
</wsl:tipoOperacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

172 

###### **<mark>< tipoOperacionReq ></mark>** <mark>es del tipo</mark> **<mark>LpgTipoOperacionReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0173-01.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|auth|Contiene  información<br>referente a la autenticación.|S|LpgAuthType|--|
|nroActLiquida|Actividad que se informará<br>en la liquidación. Para la<br>cual se desea conocer los<br>tipos de operación posibles<br>a realizar.|S|long|5|



###### **2.4.26.2 Mensaje de Respuesta** 

Retorna las operaciones que se encuentran disponibles según la actividad indicada en el requerimiento. En el caso de no existir información se indicará mediante el array de  errores. 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoOperacionResp>
<tipoOperacionReturn>
<tiposOperacion>
<codigoDescripcion>
<codigo>string</codigo>
<descripcion>string</descripcion>
</codigoDescripcion>
</tiposOperacion>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>string</codigo>
<descripcion>string</descripcion>
</evento>
</eventos>
</tipoOperacionReturn>
</wsl:tipoOperacionResp>
</soapenv:Body>
</soapenv:Envelope>
```

173 

Donde: 

###### **<mark><tipoOperacionResp></mark>** <mark>es del tipo</mark> **<mark>LpgTipoOperacionRespType.</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0174-02.png)


**Obligat Campo/Grupo Detalle Tipo orio** Resultado del tipoOperacionReturn S LpgTipoOperacionReturnType requerimiento. 

**< tipoOperacionReturn>** Es del tipo **LpgTipoOperacionReturnType** y contiene los siguientes campos: 


![](images/WSLiquiGranos__manual-wslpg.pdf-0174-05.png)


|**Campo/Grupo**|**Detalle**|**Oblig**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|tiposOperacion|Array con los tipos de<br>operaciónpermitidos.|N|LpgArrCodigoDescripcion<br>Type|--|
|errores|Errores de aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato del<br>request.|N|LpgArrErrorType|--|
|Eventos|Posibles eventos a<br>futuro notificados<br>mediante este tag. Ej,<br>bajada de servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.26.3 Ejemplo para “tipoOperacionXActividadConsultar”** 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:tipoOperacionReq>
<auth>
<token>123</token>
<sign>456</sign>
<cuit>11111111111</cuit>
</auth>
<nroActLiquida>36</nroActLiquida>
</wsl:tipoOperacionReq>
</soapenv:Body>
```

174 

```
</soapenv:Envelope>
```

Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:tipoOperacionResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<tipoOperacionReturn>
<tiposOperacion>
<codigoDescripcion>
<codigo>1</codigo>
<descripcion>Compraventa de granos</descripcion>
</codigoDescripcion>
<codigoDescripcion>
<codigo>2</codigo>
<descripcion>Consignación de granos</descripcion>
</codigoDescripcion>
</tiposOperacion>
</tipoOperacionReturn>
</ns2:tipoOperacionResp>
</S:Body>
</S:Envelope>
```

##### **<mark>2.4.27 Autorizar Liquidación Secundaria (lsgAutorizar)</mark>** 

###### **2.4.27.1 Mensaje de solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:lsgAutorizarReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<liqSecundariaBase>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<!--Optional:-->
<numeroContrato>LpgNumeroContratoType</numeroContrato>
<cuitComprador>LpgCuitType</cuitComprador>
<nroIngBrutoComprador>LpgIbType</nroIngBrutoComprador>
<codPuerto>LpgCodPuertoType</codPuerto>
<!--Optional:-->
<desPuertoLocalidad>LpgDesPuertoLocalidadType</desPuertoLocalidad>
<codGrano>LpgCodigoGranoType</codGrano>
<cantidadTn>Numero_8_3_Type</cantidadTn>
<cuitVendedor>LpgCuitType</cuitVendedor>
<nroActVendedor>LpgActividadType</nroActVendedor>
<nroIngBrutoVendedor>LpgIbType</nroIngBrutoVendedor>
<!--Optional:-->
<actuaCorredor>LpgSiNoType</actuaCorredor>
<liquidaCorredor>LpgSiNoType</liquidaCorredor>
<!--Optional:-->
<cuitCorredor>LpgCuitType</cuitCorredor>
```

175 

```
<!--Optional:-->
<nroIngBrutoCorredor>LpgIbType</nroIngBrutoCorredor>
<fechaPrecioOperacion>date</fechaPrecioOperacion>
<precioRefTn>LpgPrecioRefTnType</precioRefTn>
<precioOperacion>LpgPrecioOperacionType</precioOperacion>
<!--Optional:-->
<alicIvaOperacion>LpgAlicuotaType</alicIvaOperacion>
<campaniaPPal>LpgCampaniaType</campaniaPPal>
<codLocalidad>LpgCodLocProcedenciaType</codLocalidad>
<codProvincia>LpgCodProvProcedenciaType</codProvincia>
<!-- 0 o more -->
<deduccion>
<detalleAclaratoria>String_50_Type</detalleAclaratoria>
<baseCalculo>Numero_8_2_Type</baseCalculo>
<alicuotaIVA>LpgAlicuotaType</alicuotaIVA>
</deduccion>
<!-- 0 o more -->
<percepcion>
<detalleAclaratoria>String_50_Type</detalleAclaratoria>
<baseCalculo>Numero_8_2_Type</baseCalculo>
<alicuota>LpgAlicuotaType</alicuotaIVA>
</percepcion>
<!--Optional:-->
<opcionales>
<!--1 or more repetitions:-->
<opcional>
<codigo>string</codigo>
<descripcion>string</descripcion>
</opcional>
</opcionales>
<!--Optional:-->
<datosAdicionales>LpgDatosAdicionalesType</datosAdicionales>
</liqSecundariaBase>
<!--Optional:-->
<facturaPapel>
<nroCAI>Numero_14_0_Type</nroCAI>
<nroFacturaPapel>Numero_12_0_Type</nroFacturaPapel>
<fechaFactura>date</fechaFactura>
<tipoComprobante>LsgTipoComprobanteFacturaType</tipoComprobante>
</facturaPapel>
</wsl:lsgAutorizarReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Donde: 

###### **<mark><lsgAutorizarReq></mark>** <mark>es del tipo</mark> **<mark>LsgLiqReqType</mark>** <mark>:</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0176-03.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Información de<br>autenticación.|S|LpgAuthType|--|
|liqSecundariaB<br>ase|Irfomación de la<br>liquidación secundaria.|S|LsgLiqBaseType|--|
|facturaPapel|Datos de la factura|N|LsgFacturaPapelBa|--|



176 

papel. <u>seType</u> 

###### **2.4.27.2 Mensaje de respuesta** 

###### **Esquema** 

```
<?xml version="1.0" encoding="UTF-8"?>
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:lsgAutorizarResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<oReturn>
<autorizacion>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<fechaLiquidacion>date</fechaLiquidacion>
<codTipoOperacion>LpgCodTipoOperacionType</codTipoOperacion>
<subTotal>LpgImporte_17_2_Type</subTotal>
<importeIva>LpgImporte_17_2_Type</importeIva>
<operacionConIva>LpgImporte_17_2_Type</operacionConIva>
<coe>long</coe>
<totalDeducciones>LpgImporte_17_2_Type</totalDeducciones>
<totalPercepciones>LpgImporte_17_2_Type</totalPercepciones>
</autorizacion>
</oReturn>
</ns2:lsgAutorizarResp>
</S:Body>
</S:Envelope>
```

###### Donde: 

###### **<mark><liqSecundariaResp></mark>** <mark>es del tipo</mark> **<mark>LsgRespType:</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0177-06.png)


###### **<mark><oReturn></mark>** <mark>es del tipo</mark> **<mark>LsgReturnType:</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0177-08.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|autorizacion|Datos enviados al<br>contribuyente al<br>momento de autorizar el<br>comprobante.|N|LsgAutorizacionRespTy<br>pe|--|
|errores|Errores de la aplicación.|N|LpgArrErrorType|--|
|erroresFormato|<sup>Errores del formato del</sup><br>request.|N|LpgArrErrorType|--|
|eventos|Notificación de posibles<br>eventos. Ej. baja del<br>servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



177 

###### **2.4.27.3 Validaciones** 

|**Campo / Grupo**|**Cód**<br>**de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<nroOrden>|**1508**|El nro de orden, no es consecutivo al<br>último utilizado.|Rechazada|
|<nroActVendedor>|**1210**|La actividad del vendedor no puede<br>ser 36 - Corredor.|Rechazada|
|<fechaPrecioOperacion>|**2127**|La fecha de operación no puede ser<br>mayor a la fecha actual.|Rechazada|
|<liquidaCorredor><br><cuitCorredor>|**1600**|Si liquida corredor, informar el cuit del<br>corredor.|Rechazada|
|<liquidaCorredor><br><cuitCorredor>|**1601**|Si liquida corredor, el cuit corredor<br>debe ser igual al cuit representado.|Rechazada|
|<actuaCorredor><br><nroInbBrutoCorredor>|**1605**|Si actúa corredor, debe informar<br>ingreso bruto del corredor.|Rechazada|
|<cuitVendedor>|**1650**|Si liquida vendedor el cuit del<br>vendedor debe ser igual al cuit<br>representado.|Rechazada|
|<codPuerto><br><desPuertoLocalidad>|**1630**|No puede ingresar datos que<br>identifiquen otro puerto si el código no<br>es 14 - Otros. Si es 14-Otros, debe<br>identificar desPuertoLocalidad.|Rechazada|
|<alicIvaOperacion>|**1643**|Si informa la alícuota, los valores<br>posibles son 0, 10.5 o 21.|Rechazada|
||**1520**|El número de Ingresos Brutos debe<br>ser único e irrepetible para cada CUIT<br>informada.|Rechazada|
|<codPuerto>|**1007**|El puerto ingresado no es valido.|Rechazada|
|<precioOperacion>|**1530**|El precio de la operación debe ser<br>mayor a cero.|Rechazada|
|<detalleAclaratoria>|**1212**|El campo detalleAclaratoria no puede<br>estar vacío.|Rechazada|
|<fechaFactura>|**2129**|La fecha de factura papel no puede<br>ser superior a la fecha actual.|Rechazada|
|<nroCAI><br><nroFacturaPapel>|**2133**|Los datos de la factura ingresados son<br>incongruentes.|Rechazada|



###### **Ejemplo 1: Liquidación secundaria, donde no actúa corredor.** 

**Request:** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
```

178 

```
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:lsgAutorizarReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>30000000001</cuit>
</auth>
<liqSecundariaBase>
<ptoEmision>331</ptoEmision>
<nroOrden>49</nroOrden>
<!--Optional:-->
<numeroContrato>100001250</numeroContrato>
<cuitComprador>30000000002</cuitComprador>
<nroIngBrutoComprador>123456789</nroIngBrutoComprador>
<codPuerto>14</codPuerto>
<!--Optional:-->
<desPuertoLocalidad>OtroPuerto</desPuertoLocalidad>
<codGrano>1</codGrano>
<cantidadTn>0.01</cantidadTn>
<cuitVendedor>30000000001</cuitVendedor>
<nroActVendedor>45</nroActVendedor>
<nroIngBrutoVendedor>12311115</nroIngBrutoVendedor>
<!--Optional:-->
<actuaCorredor>N</actuaCorredor>
<liquidaCorredor>N</liquidaCorredor>
<!--Optional:-->
<!--cuitCorredor>?</cuitCorredor-->
<!--Optional:-->
<!--nroIngBrutoCorredor>125</nroIngBrutoCorredor-->
<fechaPrecioOperacion>2014-12-30</fechaPrecioOperacion>
<precioRefTn>35.26</precioRefTn>
<precioOperacion>40.50</precioOperacion>
<!--Optional:-->
<alicIvaOperacion>21</alicIvaOperacion>
<campaniaPPal>1415</campaniaPPal>
<codLocalidad>14</codLocalidad>
<codProvincia>12</codProvincia>
<!--Zero or more repetitions:-->
<deduccion>
<detalleAclaratoria>deduccion 1</detalleAclaratoria>
<baseCalculo>100</baseCalculo>
<alicuotaIVA>21</alicuotaIVA>
</deduccion>
<deduccion>
<detalleAclaratoria>deduccion 2</detalleAclaratoria>
<baseCalculo>100</baseCalculo>
<alicuotaIVA>10.5</alicuotaIVA>
</deduccion>
<!--Zero or more repetitions:-->
<percepcion>
<detalleAclaratoria>percepcion 1</detalleAclaratoria>
<baseCalculo>1000</baseCalculo>
<alicuota>23.1235</alicuota>
</percepcion>
<!--Optional:-->
<opcionales>
<!--1 or more repetitions:-->
<opcional>
<codigo>1</codigo>
<descripcion>previsto para info adicc</descripcion>
</opcional>
</opcionales>
<!--Optional:-->
<datosAdicionales>datos Adicionales</datosAdicionales>
</liqSecundariaBase>
</wsl:lsgAutorizarReq>
</soapenv:Body>
```

179 

```
</soapenv:Envelope>
```

Response: 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:lsgAutorizarResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<oReturn>
<autorizacion>
<ptoEmision>331</ptoEmision>
<nroOrden>49</nroOrden>
<fechaLiquidacion>2015-02-13</fechaLiquidacion>
<subTotal>0.40</subTotal>
<importeIva>0.08</importeIva>
<operacionConIva>0.48</operacionConIva>
<coe>331000000537</coe>
<totalDeducciones>231.50</totalDeducciones>
<totalPercepciones>231.24</totalPercepciones>
</autorizacion>
</oReturn>
</ns2:lsgAutorizarResp>
</S:Body>
</S:Envelope>
```

##### **2.4.28 Consultar Liquidación Secundaria por COE (lsgConsultarXCoe)** 

Método que retorna una liquidación secundaria autorizada enviando como parámetro el código de operación electrónico asignado en la instancia de autorización. 

En caso de tratarse de un ajuste con crédito y débito, el método retorna dos liquidaciones. 

###### **2.4.28.1 Mensaje de solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:lsgConsultarXCoeReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<coe>long</coe>
<pdf>LpgSiNoType</pdf>
</wsl:lsgConsultarXCoeReq>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<mark><lsgConsultarXCoeReq></mark>** <mark>es del tipo</mark> **<mark>LpgLiqConsXCoeReqType</mark>** 

180 


![](images/WSLiquiGranos__manual-wslpg.pdf-0181-00.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Información de<br>autenticación.|S|LpgAuthType|--|
|coe|Código de operación<br>electrónico.|S|long|12|
|pdf|Solicitar archivo pdf en<br>el reponse.|N|LpgSiNoType|1|



###### **2.4.28.2 Mensaje de respuesta** 

Retorna la liquidación secundaria solicitada. 

###### **Esquema** 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:lsgConsultarXCoeResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<oReturn>
<!-- 0 o more -->
<liquidaciones>
<!-- 0 o 1 -->
<liquidacion>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<cuitComprador>LpgCuitType</cuitComprador>
<nroIngBrutoComprador>LpgIbType</nroIngBrutoComprador>
<cuitVendedor>LpgCuitType</cuitVendedor>
<nroActVendedor>LpgActividadType</nroActVendedor>
<nroIngBrutoVendedor>LpgIbType</nroIngBrutoVendedor>
<actuaCorredor>LpgSiNoType</actuaCorredor>
<liquidaCorredor>LpgSiNoType</liquidaCorredor>
<cuitCorredor>LpgCuitType</cuitCorredor>
<nroIngBrutoCurredor>LpgIbType</nroIngBrutoCurredor>
<codGrano>LpgCodigoGranoType</codGrano>
<pesoNetoEnTn>Numero_8_3_Type</pesoNetoEnTn>
<campania>LpgCampaniaType</campania>
<fechaPrecioOperacion>date</fechaPrecioOperacion>
<codPuerto>LpgCodPuertoType</codPuerto>
<descripcionPuertoLocalidad>
LpgDesPuertoLocalidadType
</descripcionPuertoLocalidad>
<otraLocalidad>string</otraLocalidad>
<precioReferenciaTn>LpgPrecioRefTnType</precioReferenciaTn>
<precioOperacionTn>LpgPrecioOperacionTn</precioOperacionTn>
<alicuotaIvaOperacion>LpgAlicuotaType</alicuotaIvaOperacion>
<!-- 0 o more -->
<deduccion>
<detalleAclaratoria>String_50_Type</detalleAclaratoria>
```

181 

```
<baseCalculo>Numero_8_2_Type</baseCalculo>
<alicuotaIVA>LpgAlicuotaType</alicuotaIVA>
</deduccion>
<!-- 0 o more -->
<percepcion>
<detalleAclaratoria>String_50_Type</detalleAclaratoria>
<baseCalculo>Numero_8_2_Type</baseCalculo>
<alicuota>LpgAlicuotaType</alicuotaIVA>
</percepcion>
<codProvinciaOperacion>
LpgCodProvProcedenciaType
</codProvinciaOperacion>
<codLocalidadOperacion>
LpgCodLocProcedeniciaType
</codLocalidadOperacion>
<localidadEmision>string</localidadEmision>
<nroContrato>LpgNumeroContratoType</nroContrato>
<facturaPapel>
<nroCAI>Numero_14_0_Type</nroCAI>
<nroFacturaPapel>Numero_12_0_Type</nroFacturaPapel>
<fechaFactura>date</fechaFactura>
<tipoComprobante>LsgTipoComprobanteFacturaType</tipoComprobante>
</facturaPapel>
<estado>string</estado>
<datosAdicionales>LpgDatosAdicionalesType</datosAdicionales>
</liquidacion>
<!-- 0 o 1 -->
<autorizacion>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<fechaLiquidacion>date</fechaLiquidacion>
<precioOperacion>LpgImporte_17_3_Type</precioOperacion>
<subtotal>LpgImporte_17_3_Type</subtotal>
<importeIva>LpgImporte_17_3_Type</importeIva>
<operacionConIva>LpgImporte_17_3_Type</operacionConIva>
<coe>long</coe>
<coeAjustado>long</coeAjustado>
<codLocalidadOperacion>
LpgCodLocProcedeniciaType
</codLocalidadOperacion>
<codProvinciaOperacion>
LpgCodProvProcedenciaType
</codProvinciaOperacion>
<nroContrato>LpgNumeroContratoType</nroContrato>
</autorizacion>
<!-- 0 o 1 -->
<ajuste>
<tipoAjuste>LpgTipoAjusteType</tipoAjuste>
<req>
<coeAjustado>long</coeAjustado>
<tipoAjuste>LpgTipoAjusteType</tipoAjuste>
<conceptoIVA0>LpgConceptoImporteType</conceptoIVA0>
<importeAjustar0>LpgImporte11_2_Type</importeAjustar0>
<conceptoIVA10>LpgConceptoImporteType</conceptoIVA10>
<importeAjustar10>LpgImporte11_2_Type</importeAjustar10>
<conceptoIVA21>LpgConceptoImporteType</conceptoIVA21>
<importeAjustar21>LpgImporte11_2_Type</importeAjustar21>
<!-- 0 o more -->
<percepcion>
<detalleAclaratoria>String_50_Type</detalleAclaratoria>
<baseCalculo>Numero_8_2_Type</baseCalculo>
<alicuota>LpgAlicuotaType</alicuotaIVA>
</percepcion>
<datosAdicionales>LpgDatosAdicionalesType</datosAdicionales>
</req>
<coeAjustado>long</coeAjustado>
<totalesUnificados>
<subtotalCredDeb>LpgImporte11_2LibreType</subtotalCredDeb>
<subtotalGeneral>LpgImporte11_2LibreType</subtotalGeneral>
```

182 

```
<iva105>LpgImporte11_2LibreType</iva105>
<iva21>LpgImporte11_2LibreType</iva21>
<importeNeto>LpgImporte11_2LibreType</importeNeto>
<pagoSegunCondicion>LpgImporte11_2LibreType</pagoSegunCondicion>
</totalesUnificados>
<estado>string</estado>
</ajuste>
</liquidaciones>
<pdf>base64Binary</pdf>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
<eventos>
<evento>
<codigo>string</codigo>
<descripcion>string</descripcion>
</evento>
</eventos>
</oReturn>
</ns2:lsgConsultarXCoeResp>
</S:Body>
</S:Envelope>
```

Donde: 

###### **<mark><lsgConsultarXCoeResp></mark>** <mark>es del tipo</mark> **<mark>LsgConsultaRespType:</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0183-03.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|oReturn|Resultado del requerimiento|S|LsgConsultaReturnType|



###### **<mark><oReturn></mark>** <mark>es del tipo</mark> **<mark>LsgConsultaReturnType:</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0183-06.png)



![](images/WSLiquiGranos__manual-wslpg.pdf-0183-07.png)


<!-- Start of picture text -->
Campo  Descripción  Obligatorio  Tipo  Longitud<br>Datos de la/s<br>liquidaciones  N  LsgLiquidacionesType --<br>liquidación/es<br><!-- End of picture text -->

183 

||secundaria/s base con<br>los datos informados por<br>el contribuyente.||||
|---|---|---|---|---|
|pdf|Datos binarios del<br>archivo pdf con los<br>detalles de la liquidación.|N|base64Binary|--|
|errores|Errores de la aplicación.|N|LpgArrErrorType|--|
|erroresFormato|<sup>Errores del formato del</sup><br>request.|N|LpgArrErrorType|--|
|eventos|Notificación de posibles<br>eventos. Ej. baja del<br>servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.28.3 Validaciones de negocio** 

###### **Validaciones excluyentes** 

|**Campo / Grupo**|**Cód**<br>**de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<coe>|**600**|No existen datos en las bases de la<br>Administración según los parámetros<br>de búsqueda informados|Rechazada|
|<coe><cuit>|**1510**|La liquidacion consultada, corresponde<br>a otra cuit.|Rechazada|
|<coeAjustado>|**1724**|El coe no pertenece a una liquidación<br>primaria.|Rechazada|



###### **2.4.28.4 Ejemplo** 

Request: 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:lsgConsultarXCoeReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>20111111112</cuit>
</auth>
<coe>331000000642</coe>
</wsl:lsgConsultarXCoeReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response: 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:lsgConsultarXCoeResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<oReturn>
<liquidaciones>
<liquidacion>
<ptoEmision>331</ptoEmision>
```

184 

```
<nroOrden>28</nroOrden>
<cuitComprador>20222222223</cuitComprador>
<nroIngBrutoComprador>123</nroIngBrutoComprador>
<cuitVendedor>20111111112</cuitVendedor>
<nroActVendedor>41</nroActVendedor>
<nroIngBrutoVendedor>1235</nroIngBrutoVendedor>
<actuaCorredor>S</actuaCorredor>
<liquidaCorredor>S</liquidaCorredor>
<cuitCorredor>33707986749</cuitCorredor>
<nroIngBrutoCorredor>125</nroIngBrutoCorredor>
<codGrano>1</codGrano>
<pesoNetoEnTn>0.01</pesoNetoEnTn>
<campania>1415</campania>
<fechaPrecioOperacion>2014-12-30</fechaPrecioOperacion>
<codPuerto>5</codPuerto>
<descripcionPuertoLocalidad>RAMALLO</descripcionPuertoLocalidad>
<precioReferenciaTn>35.26</precioReferenciaTn>
<precioOperacionTn>40.50</precioOperacionTn>
<alicuotaIvaOperacion>21</alicuotaIvaOperacion>
<deduccion>
<detalleAclaratoria>Deduccion SM</detalleAclaratoria>
<baseCalculo>100</baseCalculo>
<alicuotaIVA>21</alicuotaIVA>
</deduccion>
<deduccion>
<detalleAclaratoria>ded</detalleAclaratoria>
<baseCalculo>100</baseCalculo>
<alicuotaIVA>10.5</alicuotaIVA>
</deduccion>
<percepcion>
<detalleAclaratoria>perc</detalleAclaratoria>
<baseCalculo>1000</baseCalculo>
<alicuota>23.1235</alicuota>
</percepcion>
<totalDeducciones>231.50</totalDeducciones>
<todalPercepciones>231.24</todalPercepciones>
<codProvinciaOperacion>12</codProvinciaOperacion>
<codLocalidadOperacion>14</codLocalidadOperacion>
<localidadEmision>22 DE MAYO</localidadEmision>
<nroContrato>100001293</nroContrato>
<estado>AC</estado>
<datosAdicionales>datos Adicionales</datosAdicionales>
</liquidacion>
<autorizacion>
<ptoEmision>331</ptoEmision>
<nroOrden>28</nroOrden>
<fechaLiquidacion>2015-05-14</fechaLiquidacion>
<precioOperacion>40.50</precioOperacion>
<subtotal>0.4</subtotal>
<importeIva>0.08</importeIva>
<operacionConIva>0.48</operacionConIva>
<coe>331000000642</coe>
<coeAjustado>0</coeAjustado>
<datosAdicionales>datos Adicionales</datosAdicionales>
</autorizacion>
</liquidaciones>
</oReturn>
</ns2:lsgConsultarXCoeResp>
</S:Body>
```

```
</S:Envelope>
```

##### **2.4.29 Consultar una Liquidación Secundaria por N° de Orden (lsgConsultarXNroOrden)** 

Método  que  retorna  una  liquidación  secundaria  autorizada,  enviando  como  parámetros  el punto de emisión y el número de orden asociado a la liquidación solicitada. 

185 

En caso de tratarse de un ajuste con crédito y débito, el método retorna dos liquidaciones. 

###### **2.4.29.1 Mensaje de solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:lsgConsultarXNroOrdenReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<nroOrden>long</nroOrden>
</wsl:lsgConsultarXNroOrdenReq>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<mark><lsgConsultarXNroOrdenReq></mark>** <mark>es del tipo</mark> **<mark>LpgLiqConsXNroOrdenReqType</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0186-06.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Información de<br>autenticación.|S|LpgAuthType|--|
|ptoEmision|Punto de emisión asociado<br>a la liquidación secundaria.|S|LpgPtoEmision|4|
|nroOrden|Número de orden asociado<br>a la liquidación secundaria.|S|long|18|



###### **2.4.29.2 Mensaje de respuesta** 

El mensaje retorna el elemento **<lsgConsultarXNroOrdenResp>** del tipo **LsgConsultaRespType** , idéntico al elemento < **lsgConsultarXCoeResp** > en la respuesta  de <u>lsgConsultarXCoe.</u> 

###### **2.4.29.3 Validaciones de negocio** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<auth><cuit><br><coe>|1510|La liquidacion consultada,<br>corresponde a otra cuit.|Rechaza|



186 

###### **2.4.29.4 Ejemplo** 

Request: 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:lsgConsultarXNroOrdenReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>20111111112</cuit>
</auth>
<ptoEmision>331</ptoEmision>
<nroOrden>36</nroOrden>
</wsl:lsgConsultarXNroOrdenReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response: 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:lsgConsultarXNroOrdenResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<oReturn>
<liquidaciones>
<autorizacion>
<ptoEmision>331</ptoEmision>
<nroOrden>36</nroOrden>
<fechaLiquidacion>2015-05-14</fechaLiquidacion>
<precioOperacion>0</precioOperacion>
<subtotal>780.8</subtotal>
<importeIva>79.83</importeIva>
<operacionConIva>860.63</operacionConIva>
<coe>331000000651</coe>
<coeAjustado>0</coeAjustado>
<datosAdicionales>datos adic perc</datosAdicionales>
</autorizacion>
<ajuste>
<tipoAjuste>13</tipoAjuste>
<req>
<conceptoIva0>iva0 DEB</conceptoIva0>
<importeAjustar0>120.5</importeAjustar0>
<conceptoIva10>iva 10 deb</conceptoIva10>
<importeAjustar10>560.3</importeAjustar10>
<conceptoIva21>iva 21 DEB</conceptoIva21>
<importeAjustar21>100</importeAjustar21>
<datosAdicionales>datos adic perc</datosAdicionales>
</req>
<coeAjustado>0</coeAjustado>
<codLocalidad>14</codLocalidad>
<codProvincia>12</codProvincia>
<totalesUnificados>
<subtotalCredDeb>-123456384.62</subtotalCredDeb>
<subtotalGeneral>-123456384.62</subtotalGeneral>
<iva105>46.23</iva105>
<iva21>-32.82</iva21>
<importeNeto>-123456371.19</importeNeto>
<pagoSegunCondicion>-123456371.19</pagoSegunCondicion>
</totalesUnificados>
<estado>AN</estado>
</ajuste>
</liquidaciones>
<liquidaciones>
<autorizacion>
<ptoEmision>331</ptoEmision>
<nroOrden>36</nroOrden>
```

187 

```
<fechaLiquidacion>2015-05-14</fechaLiquidacion>
<precioOperacion>0</precioOperacion>
<subtotal>123457165.42</subtotal>
<importeIva>66.42</importeIva>
<operacionConIva>123457231.84</operacionConIva>
<coe>331000000651</coe>
<coeAjustado>0</coeAjustado>
<datosAdicionales>datos adicionales</datosAdicionales>
</autorizacion>
<ajuste>
<tipoAjuste>14</tipoAjuste>
<req>
<conceptoIva0>iva 0 CRE</conceptoIva0>
<importeAjustar0>123456789.12</importeAjustar0>
<conceptoIva10>iva 10 CRE</conceptoIva10>
<importeAjustar10>120</importeAjustar10>
<conceptoIva21>iva 21 CRE</conceptoIva21>
<importeAjustar21>256.3</importeAjustar21>
<datosAdicionales>datos adicionales</datosAdicionales>
</req>
<coeAjustado>0</coeAjustado>
<codLocalidad>14</codLocalidad>
<codProvincia>12</codProvincia>
<totalesUnificados>
<subtotalCredDeb>-123456384.62</subtotalCredDeb>
<subtotalGeneral>-123456384.62</subtotalGeneral>
<iva105>46.23</iva105>
<iva21>-32.82</iva21>
<importeNeto>-123456371.19</importeNeto>
<pagoSegunCondicion>-123456371.19</pagoSegunCondicion>
</totalesUnificados>
<estado>AN</estado>
</ajuste>
</liquidaciones>
</oReturn>
</ns2:lsgConsultarXNroOrdenResp>
</S:Body>
```

```
</S:Envelope>
```

##### **2.4.30 Consultar el último número de orden registrado de una Liquidación Secundaria (lsgConsultarUltimoNroOrden)** 

Método que retorna el identificador (Nº de Orden) de la última liquidación enviada y autorizada para la CUIT (<auth><cuit>) y el punto de emisión indicado en el requerimiento. 

###### **2.4.30.1 Mensaje de solicitud** 

El mensaje de solicitud requiere el elemento **<lsgConsultarUltimoNroOrdenReq>** del tipo **LpgLiqUltNroOrdenReqType** ,  idéntico  al  elemento **<liqUltNroOrdenReq>** en  la  solicitud  del método <u>liquidacionUltimoNroOrdenConsultar.</u> 

###### **2.4.30.2 Mensaje de respuesta** 

El mensaje retorna el elemento **<lsgConsultarUltimoNroOrdenResp>** del tipo **LpgLiqUltNroOrdenRespType** , idéntico al elemento **<liqUltNroOrdenResp>** en la respuesta del método <u>liquidacionUltimoNroOrdenConsultar.</u> 

###### **2.4.30.3 Ejemplo** 

<u>Request:</u> 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
```

188 

```
<wsl:lsgConsultarUltimoNroOrdenReq>
<auth>
<token>1</token>
<sign>1</sign>
<cuit>20222222223</cuit>
</auth>
<ptoEmision>1</ptoEmision>
</wsl:lsgConsultarUltimoNroOrdenReq>
</soapenv:Body>
</soapenv:Envelope>
```

<u>Response:</u> 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:lsgConsultarUltimoNroOrdenResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<liqUltNroOrdenReturn>
<nroOrden>12</nroOrden>
</liqUltNroOrdenReturn>
</ns2:lsgConsultarUltimoNroOrdenResp>
</S:Body>
</S:Envelope>
```

##### **<mark>2.4.31 Anular Liquidación Secundaria (lsgAnular)</mark>** 

Método para anular una liquidación secundaria activa enviando como parámetro el código de operación electrónico (<coe>). 

Al momento de anular una liquidación la misma debe estar activa (<estado> AC), una vez anulada el nuevo estado es anulada (<estado> AN). 

###### **2.4.31.1 Mensaje de solicitud** 

El mensaje de solicitud requiere el elemento **<lsgAnularReq>** del tipo **LpgLiqConsXCoeReqType** (<auth> y <coe>), idéntico  al elemento **<lsgConsultarXCoeReq>** en la solicitud del método <u>lsgConsultarXCoe.</u> 

###### **2.4.31.2 Mensaje de respuesta** 

El  mensaje  retorna  el  elemento **<lsgAnularResp>** del  tipo **LpgAnulacionRespType** ,  idéntico  al elemento **<anulacionResp>** en la respuesta del método <u>liquidacionAnular.</u> 

###### **2.4.31.3 Validaciones de negocio** 

###### **Validaciones excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<auth><cuit><br><coe>|1510|La liquidacion consultada,<br>corresponde a otra cuit.|Rechaza|
|<coe>|1519|La liquidacion no se puede<br>anular.|Rechaza|
|<coe>|1527|La liquidacion fue anulada con<br>anterioridad.|Rechaza|
|<coe>|2108|No puede anular la liquidación<br>porque está relacionada a un<br>contrato con ajuste vigente.|Rechaza|



###### **2.4.31.4 Ejemplo 1: anulación de una LSG** 

Request: 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
```

189 

```
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:lsgAnularReq>
<auth>
<token>1</token>
<sign>1</sign>
<cuit>20222222223</cuit>
</auth>
<coe>331000000155</coe>
</wsl:lsgAnularReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response: `<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:lsgAnularResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/"> <anulacionReturn> <coe>331000000155</coe> <resultado>A</resultado> </anulacionReturn> </ns2:lsgAnularResp> </S:Body> </S:Envelope>` 

###### **2.4.31.5 Ejemplo 2: Anula liquidación previamente anulada:** 

Request: 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:lsgAnularReq>
<auth>
<token>1</token>
<sign>1</sign>
<cuit>20222222223</cuit>
</auth>
<coe>331000000155</coe>
</wsl:lsgAnularReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response: `<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:lsgAnularResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/"> <anulacionReturn> <coe>331000000155</coe> <resultado>R</resultado> <errores> <error> <codigo>1527</codigo> <descripcion>La liquidacion fue anulada con anterioridad.</descripcion> </error> </errores> </anulacionReturn> </ns2:lsgAnularResp> </S:Body> </S:Envelope>` 

190 

##### **2.4.32 Ajustar Liquidación Secundaria por Número de COE (lsgAjustarXCoe)** 

Método  que  permite  el  ajuste  de  una  liquidación  secundaria  enviando  como  parámetros  el número de COE y los datos correspondientes del ajuste. 

###### **2.4.32.1 Mensaje de solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:lsgAjustarXCoeReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<coe>long</coe>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<codLocalidad>LpgCodLocProcedenciaType</codLocalidad>
<codProvincia>LpgCodProvProcedenciaType</codProvincia>
<!--Optional:-->
<ajusteCredito>
<!--Optional:-->
<conceptoIva0>LpcConceptoImporteType</conceptoIva0>
<!--Optional:-->
<importeAjustar0>LpgImporte11_2Type</importeAjustar0>
<!--Optional:-->
<conceptoIva10>LpcConceptoImporteType</conceptoIva10>
<!--Optional:-->
<importeAjustar10>LpgImporte11_2Type</importeAjustar10>
<!--Optional:-->
<conceptoIva21>LpcConceptoImporteType</conceptoIva21>
<!--Optional:-->
<importeAjustar21>LpgImporte11_2Type</importeAjustar21>
<!--Zero or more repetitions:-->
<percepcion>
<detalleAclaratoria>String_50_Type</detalleAclaratoria>
<baseCalculo>Numero_8_2_Type</baseCalculo>
<alicuota>LpgAlicuotaType</alicuota>
</percepcion>
<!--Optional:-->
<datosAdicionales>LpgDatosAdicionales</datosAdicionales>
</ajusteCredito>
<!--Optional:-->
<ajusteDebito>
<!--Optional:-->
<conceptoIva0>LpcConceptoImporteType</conceptoIva0>
<!--Optional:-->
<importeAjustar0>LpgImporte11_2Type</importeAjustar0>
<!--Optional:-->
<conceptoIva10>LpgConceptoImporteType</conceptoIva10>
<!--Optional:-->
<importeAjustar10>LpgImporte11_2Type</importeAjustar10>
<!--Optional:-->
<conceptoIva21>LpcConceptoImporteType</conceptoIva21>
<!--Optional:-->
<importeAjustar21>LpgImporte11_2Type</importeAjustar21>
<!--Zero or more repetitions:-->
<percepcion>
<detalleAclaratoria>String_50_Type</detalleAclaratoria>
<baseCalculo>Numero_8_2_Type</baseCalculo>
<alicuota>LpgAlicuotaType</alicuota>
```

191 

```
</percepcion>
<!--Optional:-->
<datosAdicionales>LpgDatosAdicionales</datosAdicionales>
</ajusteDebito>
<!--Optional:-->
<fusion>
<nroIngBrutos>?</nroIngBrutos>
<nroActividad>?</nroActividad>
</fusion>
</wsl:lsgAjustarXCoeReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Donde: 

###### <mark><</mark> **<mark>lsgAjustarXCoeReq</mark>** <mark>> es del tipo</mark> **<mark>LsgAjustarXCoeReqType</mark>** <mark>:</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0192-03.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Información de<br>autenticación.|S|LpgAuthType|--|
|coe|Punto de emisión asociado<br>a la liquidación secundaria.|S|coe|11|
|ptoEmision|Punto de emisión.|S|LpgPtoEmision|4|
|nroOrden|Número de orden.|S|long|18|
|codLocalidad|Código localidad de<br>procedencia.|N|LpgCodLocProcede<br>nciaType|6|
|codProvincia|Código provincia de<br>procedencia.|N|LpgCodProvProcede<br>nciaType|2|
|ajusteCredito|Ajuste crédito.|N|LsgAjusteBaseReqT<br>ype|--|
|ajusteDebito|Ajuste débito.|N|LsgAjusteBaseReqT<br>ype|--|
|fusion|Datos de fusión para el<br>ajuste de una liquidación<br>secundaria.|N|LsgFusionType|--|



192 

###### **2.4.32.2 Mensaje de respuesta** 

###### **Esquema** 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:lsgAjustarXCoeResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<oReturn>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<coeAjustado>long</coeAjustado>
<coe>long</coe>
<ajusteCredito>
<fechaLiquidacion>date</fechaLiquidacion>
<precioOperacion>LpgImporte_17_3_Type</precioOperacion>
<subTotal>LpgImporte_17_2_Type</subTotal>
<importeIVA>LpgImporte_17_2_Type</importeIVA>
<totalPesoNeto>LpgTotalPesoNetoType</totalPesoNeto>
<importe>
<importe>LpgImporte_17_2_Type</importe>
<concepto>LpgConceptoImporteType</concepto>
<alicuota>LpgAlicuotaType</alicuota>
<ivaCalculado>LpgImporte_17_2_Type</ivaCalculado>
</importe>
<percepcion>
<detalleAclaratoria>String_50_Type</detalleAclaratoria>
<baseCalculo>Numero_8_2_Type</baseCalculo>
<alicuota>LpgAlicuotaType</alicuota>
</percepcion>
<totalPercepcion>LpgImporte_17_2_Type</totalPercepcion>
<totalNetoAPagar>LpgImporte_17_2_Type</totalNetoAPagar>
<totalPagoSegunCondicion>
LpgImporte_17_2_Type
</totalPagoSegunCondicion>
</ajusteCredito>
<ajusteDebito>
<fechaLiquidacion>date</fechaLiquidacion>
<precioOperacion>LpgImporte_17_3_Type</precioOperacion>
<subTotal>LpgImporte_17_2_Type</subTotal>
<importeIVA>LpgImporte_17_2_Type</importeIVA>
<totalPesoNeto>LpgTotalPesoNetoType</totalPesoNeto>
<importe>
<importe>LpgImporte_17_2_Type</importe>
<concepto>LpgConceptoImporteType</concepto>
<alicuota>LpgAlicuotaType</alicuota>
<ivaCalculado>LpgImporte_17_2_Type</ivaCalculado>
</importe>
<percepcion>
<detalleAclaratoria>String_50_Type</detalleAclaratoria>
<baseCalculo>Numero_8_2_Type</baseCalculo>
<alicuota>LpgAlicuotaType</alicuota>
</percepcion>
<totalPercepcion>LpgImporte_17_2_Type</totalPercepcion>
<totalNetoAPagar>LpgImporte_17_2_Type</totalNetoAPagar>
<totalPagoSegunCondicion>
LpgImporte_17_2_Type
</totalPagoSegunCondicion>
</ajusteDebito>
<totalesUnificados>
<subtotalCredDeb>LpgImporte11_2LibreType</subtotalCredDeb>
<subtotalGeneral>LpgImporte11_2LibreType</subtotalGeneral>
<iva105>LpgImporte11_2LibreType</iva105>
<iva21>LpgImporte11_2LibreType</iva21>
<importeNeto>LpgImporte11_2LibreType</importeNeto>
<pagoSegunCondicion>LpgImporte11_2LibreType</pagoSegunCondicion>
</totalesUnificados>
<estado>string</estado>
</oReturn>
</ns2:lsgAjustarXCoeResp>
```

193 

```
</S:Body>
</S:Envelope>
```

Donde: 

###### <mark><</mark> **<mark>lsgAjustarXCoeResp</mark>** <mark>> es del tipo</mark> **<mark>LsgAjustarXCoeContratoRespType</mark>** <mark>:</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0194-03.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|oReturn|Resultado del requerimiento.|S|LsgAjustarXCoeContrat<br>oReturnType|




![](images/WSLiquiGranos__manual-wslpg.pdf-0194-05.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|errores|Errores.|N|LpgArrErrorType|--|
|erroresFormato|Errores de formato.|N|LpgArrErrorType|--|
|eventos|Eventos.|N|LpgArrEventoType|--|
|ptoEmision|Punto de emisión.|N|LpgPtoEmision|4|
|nroOrden|Número de orden.|N|long|18|
|nroContrato|Número de contrato.|N|LpgNumeroContratoT<br>ype|15|
|coeAjustado|COE ajustado.|N|long|12|
|coe|COE generado.|N|long|12|
|ajusteCredito|Ajuste crédito.|N|LsgAjusteCredDebRe<br>spType|--|
|ajusteDebito|Ajuste débito.|N|LsgAjusteCredDebRe<br>spType|--|
|totalesUnificados|Totales unificados.|N|LsgTotalesUnificados<br>Type|--|
|estado|Estado.|N|string|2|



194 

###### **2.4.32.3 Validaciones de negocio** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
||3010|Debe indicar por lo menos uno<br>de los ajustes(crédito o débito).|Rechaza|
||3012|El tipo de ajuste (campo<br>tipoAjuste) no es el adecuado<br>para el el elemento<br>(ajusteCredito/ajusteDebito)|Rechaza|
||1212|El campo detalleAclaratoria no<br>puede estar vacío.|Rechaza|
||1508|El nro de orden, no es<br>consecutivo al ultimo utilizado.||
||2120|Ingresó un importe Alícuota IVA<br>0%, debe ingresar el concepto<br>del mismo.|Rechaza|
||2121|Ingresó un concepto Alícuota IVA<br>0%, debe ingresar el importe del<br>mismo.|Rechaza|
||2122|Ingresó un importe Alícuota IVA<br>10.5%, debe ingresar el<br>concepto del mismo.|Rechaza|
||2123|Ingresó un concepto Alícuota IVA<br>10.5%, debe ingresar el importe<br>del mismo.|Rechaza|
||2124|Ingresó un importe Alícuota IVA<br>21%, debe ingresar el concepto<br>del mismo.|Rechaza|
||2125|Ingresó un concepto Alícuota IVA<br>21%, debe ingresar el importe<br>del mismo.|Rechaza|
||2126|Debe completar como mínimo un<br>monto, en los campos Concepto<br>e Importe a ajustar.|Rechaza|
||1415|La campaña ingresada no<br>corresponde a las ultimas diez<br>campañas.|Rechaza|
||1501|La liquidacion no tiene fecha de<br>operacion asignado.|Rechaza|



###### **2.4.32.4 Ejemplo** 

Request: 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:lsgAjustarXCoeReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>20111111112</cuit>
</auth>
<coe>331000000641</coe>
<ptoEmision>331</ptoEmision>
<nroOrden>34</nroOrden>
<codLocalidad>14</codLocalidad>
<codProvincia>12</codProvincia>
<!--Optional:-->
```

195 

```
<ajusteCredito>
<!--Optional:-->
<conceptoIva0>iva 0</conceptoIva0>
<!--Optional:-->
<importeAjustar0>100</importeAjustar0>
<!--Optional:-->
<conceptoIva10>iva 10</conceptoIva10>
<!--Optional:-->
<importeAjustar10>100</importeAjustar10>
<!--Optional:-->
<conceptoIva21>iva 21</conceptoIva21>
<!--Optional:-->
<importeAjustar21>100</importeAjustar21>
<!--Zero or more repetitions:-->
<percepcion>
<detalleAclaratoria>per</detalleAclaratoria>
<baseCalculo>100</baseCalculo>
<alicuota>10.3</alicuota>
</percepcion>
<!--Optional:-->
<datosAdicionales>dat adic</datosAdicionales>
</ajusteCredito>
</wsl:lsgAjustarXCoeReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response: `<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:lsgAjustarXCoeResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/"> <oReturn> <ptoEmision>331</ptoEmision> <nroOrden>34</nroOrden> <nroContrato>100001293</nroContrato> <coeAjustado>331000000641</coeAjustado> <coe>331000000649</coe> <ajusteCredito> <fechaLiquidacion>2015-05-14</fechaLiquidacion> <precioOperacion>0</precioOperacion> <subTotal>300</subTotal> <importeIVA>31.5</importeIVA> <totalPesoNeto>0</totalPesoNeto> <importe> <importe>100</importe> <concepto>iva 0</concepto> <alicuota>0</alicuota> <ivaCalculado>0</ivaCalculado> </importe> <importe> <importe>100</importe> <concepto>iva 21</concepto> <alicuota>21</alicuota> <ivaCalculado>21</ivaCalculado> </importe> <importe> <importe>100</importe> <concepto>iva 10</concepto> <alicuota>10.5</alicuota> <ivaCalculado>10.5</ivaCalculado> </importe> <percepcion> <detalleAclaratoria>per</detalleAclaratoria> <baseCalculo>100</baseCalculo> <alicuota>10.3</alicuota> </percepcion> <totalPercepcion>10.3</totalPercepcion> <totalNetoAPagar>341.8</totalNetoAPagar> <totalPagoSegunCondicion>341.8</totalPagoSegunCondicion>` 

196 

```
</ajusteCredito>
<totalesUnificados>
<subtotalCredDeb>-300</subtotalCredDeb>
<subtotalGeneral>-300</subtotalGeneral>
<iva105>-10.5</iva105>
<iva21>-21</iva21>
<importeNeto>-341.8</importeNeto>
<pagoSegunCondicion>-341.8</pagoSegunCondicion>
</totalesUnificados>
<estado>AC</estado>
</oReturn>
</ns2:lsgAjustarXCoeResp>
</S:Body>
</S:Envelope>
```

##### **2.4.33 Ajustar Liquidación Secundaria por Contrato (lsgAjustarXContrato)** 

Método  que  permite  el  ajuste  de  una  liquidación  secundaria  enviando  como  parámetros  información del contrato y los datos correspondientes del ajuste. 

###### **2.4.33.1 Mensaje de solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:lsgAjustarXContratoReq>
<auth>
<token>stirng</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<nroContrato>LpgNumeroContratoType</nroContrato>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<codLocalidad>LpgCodLocProcedenciaType</codLocalidad>
<codProvincia>LpgCodProvProcedenciaType</codProvincia>
<cuitComprador>LpgCuitType</cuitComprador>
<cuitVendedor>LpgCuitType</cuitVendedor>
<!--Optional:-->
<cuitCorredor>LpgCuit0Type</cuitCorredor>
<codGrano>LpgCodigoGranoType</codGrano>
<!--Optional:-->
<ajusteCredito>
<!--Optional:-->
<conceptoIva0>LpcConceptoImporteType</conceptoIva0>
<!--Optional:-->
<importeAjustar0>LpgImporte11_2Type</importeAjustar0>
<!--Optional:-->
<conceptoIva10>LpcConceptoImporteType</conceptoIva10>
<!--Optional:-->
<importeAjustar10>LpgImporte11_2Type</importeAjustar10>
<!--Optional:-->
<conceptoIva21>LpcConceptoImporteType</conceptoIva21>
<!--Optional:-->
<importeAjustar21>LpgImporte11_2Type</importeAjustar21>
<!--Zero or more repetitions:-->
<percepcion>
<detalleAclaratoria>String_50_Type</detalleAclaratoria>
<baseCalculo>Numero_8_2_Type</baseCalculo>
<alicuota>LpgAlicuotaType</alicuota>
</percepcion>
<!--Optional:-->
```

197 

```
<estado>string</estado>
<!--Optional:-->
<coeAjustado>long</coeAjustado>
<!--Optional:-->
<datosAdicionales>LpgDatosAdicionales</datosAdicionales>
</ajusteCredito>
<!--Optional:-->
<ajusteDebito>
<!--Optional:-->
<conceptoIva0>LpcConceptoImporteType</conceptoIva0>
<!--Optional:-->
<importeAjustar0>LpgImporte11_2Type</importeAjustar0>
<!--Optional:-->
<conceptoIva10>LpgConceptoImporteType</conceptoIva10>
<!--Optional:-->
<importeAjustar10>LpgImporte11_2Type</importeAjustar10>
<!--Optional:-->
<conceptoIva21>LpcConceptoImporteType</conceptoIva21>
<!--Optional:-->
<importeAjustar21>LpgImporte11_2Type</importeAjustar21>
<!--Zero or more repetitions:-->
<percepcion>
<detalleAclaratoria>String_50_Type</detalleAclaratoria>
<baseCalculo>Numero_8_2_Type</baseCalculo>
<alicuota>LpgAlicuotaType</alicuota>
</percepcion>
<!--Optional:-->
<datosAdicionales>LpgDatosAdicionales</datosAdicionales>
</ajusteDebito>
</wsl:lsgAjustarXContratoReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Donde: 

###### <mark><</mark> **<mark>lsgAjustarXContratoReq</mark>** <mark>> es del tipo</mark> **<mark>lsgAjustarXContratoReq</mark>** <mark>:</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0198-03.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Información de<br>autenticación.|S|LpgAuthType|--|
|nroContrato|Número de contrato.|S|LpgNumeroContrat|15|



198 

||||oType||
|---|---|---|---|---|
|ptoEmision|Punto de emisión.|S|LpgPtoEmision|4|
|nroOrden|Número de orden.|S|long|18|
|codLocalidad|Código localidad de<br>procedencia.|N|LpgCodLocProcede<br>nciaType|6|
|codProvincia|Código provincia de<br>procedencia.|N|LpgCodProvProcede<br>nciaType|2|
|cuitComprador|CUIT comprador.|S|LpgCuitType|11|
|cuitVendedor|CUIT vendedor.|S|LpgCuitType|11|
|cuitCorredor|CUIT corredor.|N|LpgCuit0Type|11|
|codGrano|Código grano.|S|LpgCodigoGranoTy<br>pe|3|
|ajusteCredito|Ajuste crédito.|N|LsgAjusteBaseReqT<br>ype|--|
|ajusteDebito|Ajuste crédito.|N|LsgAjusteBaseReqT<br>ype|--|



###### **2.4.33.2 Mensaje de respuesta** 

El mensaje retorna el elemento **<lsgAjustarXContratoResp>** del tipo **LsgAjustarXCoeContratoRespType** , idéntico al elemento **<lsgAjustarXCoeResp>** en la respuesta del método <u>lsgAjustarXCoe.</u> 

###### **2.4.33.3 Validaciones de negocio** 

El ajuste por contrato posee las mismas validaciones que el ajuste por COE y las siguientes validaciones extras: 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
||2105|No puede relacionar la<br>liquidacion con el contrato,<br>porque el contrato tiene un<br>Ajuste realizado.|Rechazada|
||2106|No puede ajustar el contrato,<br>porque tiene liquidaciones<br>relacionadas con ajuste.|Rechazada|
||2102|No puede ajustar el contrato,<br>porque no existen coes<br>relacionados.|Rechazada|



###### **2.4.33.4 Ejemplo** 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:lsgAjustarXContratoReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>20111111112</cuit>
</auth>
```

199 

```
<nroContrato>100001294</nroContrato>
<ptoEmision>331</ptoEmision>
<nroOrden>39</nroOrden>
<codLocalidad>14</codLocalidad>
<codProvincia>12</codProvincia>
<cuitComprador>20222222223</cuitComprador>
<cuitVendedor>20111111112</cuitVendedor>
<!--Optional:-->
<cuitCorredor>0</cuitCorredor>
<codGrano>1</codGrano>
<!--Optional:-->
<ajusteCredito>
<!--Optional:-->
<conceptoIva0>iva 0 CRE</conceptoIva0>
<!--Optional:-->
<importeAjustar0>123456789.12</importeAjustar0>
<!--Optional:-->
<conceptoIva10>iva 10 CRE</conceptoIva10>
<!--Optional:-->
<importeAjustar10>120</importeAjustar10>
<!--Optional:-->
<conceptoIva21>iva 21 CRE</conceptoIva21>
<!--Optional:-->
<importeAjustar21>256.30</importeAjustar21>
<!--Zero or more repetitions:-->
<percepcion>
<detalleAclaratoria>perp 1 CRE</detalleAclaratoria>
<baseCalculo>100</baseCalculo>
<alicuota>1.5</alicuota>
</percepcion>
<!--Optional:-->
<datosAdicionales>datos adicionales</datosAdicionales>
</ajusteCredito>
<!--Optional:-->
<ajusteDebito>
<!--Optional:-->
<conceptoIva0>iva0 DEB </conceptoIva0>
<!--Optional:-->
<importeAjustar0>120.50</importeAjustar0>
<!--Optional:-->
<conceptoIva10>iva 10 deb</conceptoIva10>
<!--Optional:-->
<importeAjustar10>560.30</importeAjustar10>
<!--Optional:-->
<conceptoIva21>iva 21 DEB</conceptoIva21>
<!--Optional:-->
<importeAjustar21>100</importeAjustar21>
<!--Zero or more repetitions:-->
<percepcion>
<detalleAclaratoria>perp 1 DEB</detalleAclaratoria>
<baseCalculo>101</baseCalculo>
<alicuota>1.5</alicuota>
</percepcion>
<!--Optional:-->
<datosAdicionales>datos adic perc</datosAdicionales>
</ajusteDebito>
</wsl:lsgAjustarXContratoReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:lsgAjustarXContratoResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<oReturn>
<ptoEmision>331</ptoEmision>
<nroOrden>39</nroOrden>
```

200 

```
<nroContrato>100001294</nroContrato>
<coeAjustado>0</coeAjustado>
<coe>331000000655</coe>
<ajusteCredito>
<fechaLiquidacion>2015-05-14</fechaLiquidacion>
<precioOperacion>0</precioOperacion>
<subTotal>123457165.42</subTotal>
<importeIVA>66.42</importeIVA>
<totalPesoNeto>0</totalPesoNeto>
<importe>
<importe>256.3</importe>
<concepto>iva 21 CRE</concepto>
<alicuota>21</alicuota>
<ivaCalculado>53.82</ivaCalculado>
</importe>
<importe>
<importe>123456789.12</importe>
<concepto>iva 0 CRE</concepto>
<alicuota>0</alicuota>
<ivaCalculado>0</ivaCalculado>
</importe>
<importe>
<importe>120</importe>
<concepto>iva 10 CRE</concepto>
<alicuota>10.5</alicuota>
<ivaCalculado>12.6</ivaCalculado>
</importe>
<percepcion>
<detalleAclaratoria>perp 1 CRE</detalleAclaratoria>
<baseCalculo>100</baseCalculo>
<alicuota>1.5</alicuota>
</percepcion>
<totalPercepcion>1.5</totalPercepcion>
<totalNetoAPagar>123457233.34</totalNetoAPagar>
<totalPagoSegunCondicion>123457233.34</totalPagoSegunCondicion>
</ajusteCredito>
<ajusteDebito>
<fechaLiquidacion>2015-05-14</fechaLiquidacion>
<precioOperacion>0</precioOperacion>
<subTotal>780.8</subTotal>
<importeIVA>79.83</importeIVA>
<totalPesoNeto>0</totalPesoNeto>
<importe>
<importe>120.5</importe>
<concepto>iva0 DEB</concepto>
<alicuota>0</alicuota>
<ivaCalculado>0</ivaCalculado>
</importe>
<importe>
<importe>560.3</importe>
<concepto>iva 10 deb</concepto>
<alicuota>10.5</alicuota>
<ivaCalculado>58.83</ivaCalculado>
</importe>
<importe>
<importe>100</importe>
<concepto>iva 21 DEB</concepto>
<alicuota>21</alicuota>
<ivaCalculado>21</ivaCalculado>
</importe>
<percepcion>
<detalleAclaratoria>perp 1 DEB</detalleAclaratoria>
<baseCalculo>101</baseCalculo>
<alicuota>1.5</alicuota>
</percepcion>
<totalPercepcion>1.52</totalPercepcion>
<totalNetoAPagar>862.15</totalNetoAPagar>
<totalPagoSegunCondicion>862.15</totalPagoSegunCondicion>
</ajusteDebito>
```

201 

```
<totalesUnificados>
<subtotalCredDeb>-123456384.62</subtotalCredDeb>
<subtotalGeneral>-123456384.62</subtotalGeneral>
<iva105>46.23</iva105>
<iva21>-32.82</iva21>
<importeNeto>-123456371.19</importeNeto>
<pagoSegunCondicion>-123456371.19</pagoSegunCondicion>
</totalesUnificados>
<estado>AC</estado>
</oReturn>
</ns2:lsgAjustarXContratoResp>
</S:Body>
</S:Envelope>
```

##### **2.4.34 Asociar Liquidación Secundaria a un Contrato (lsgAsociarAContrato)** 

Método  que  permite  asociar  una  liquidación  secundaria  (COE)  a  un  contrato  válido  enviando  como parámetro número de COE, número de contrato, CUIT del: comprador, vendedor y corredor y código de grano. 

###### **2.4.34.1 Mensaje de solicitud** 

El mensaje de solicitud requiere el elemento **<lsgAsociarAContratoReq>** del tipo **LpgAsociarLiqAContratoReqType** , idéntico  al  elemento **<asociarLiqAContratoReq>** en la solicitud del método <u>asociarLiquidacionAContrato.</u> 

###### **2.4.34.2 Mensaje de respuesta** 

El  mensaje  retorna  el  elemento **<lsgAsociarAContratoResp>** del  tipo **LsgConsultaRespType** , idéntico al elemento < **lsgConsultarXCoeResp** > en la respuesta  de <u>lsgConsultarXCoe.</u> 

###### **2.4.34.3 Validaciones de negocio** 

Aplican  a  este  método  las  validaciones  de  negocio  indicadas  en  los  métodos  liquidacionAutorizar  y liquidacionAjustarContrato en lo referente al contrato más las que a continuación se detallan: 

|**Campo / Grupo**|**Código de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<coe>|2107|COE al cual se quiere asociar el<br>contrato.  Este  debe<br>corresponder a una liquidación<br>original, no se pueden asociar<br>contratos a liquidaciones del tipo<br>ajuste.|Rechaza|
|<nroContrato>|2111|No se puede asociar un contrato<br>a una liquidación que tenga un<br>contrato asociado y que este<br>último registre un ajuste activo.|Rechaza|
|<coe><br><nroContrato>|2112|La liquidacion ya esta<br>relacionada al contrato, es decir<br>el COE tiene asociado el numero<br>de contrato indicado en<br>nroContrato.|Rechaza|
|**Campo / Grupo**|**Código de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|



202 

|<coe><br><nroContrato>|2113|La liquidacion a asociar, tiene un<br>ajuste vigente.  No se puede<br>asociar un contrato a una<br>liquidación si esta ya está<br>ajustada.|Rechaza|
|---|---|---|---|
|<cuit>|1510|El contrato indicado corresponde<br>a otra CUIT.|Rechaza|



###### **2.4.34.4 Ejemplo** 

Request: 

`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/"> <soapenv:Header/> <soapenv:Body> <wsl:lsgAsociarAContratoReq> <auth> <token>?</token> <sign>?</sign> <cuit>3000000002</cuit> </auth> <coe>331000000549</coe> <nroContrato>100001256</nroContrato> <cuitComprador>30000000006</cuitComprador> <cuitVendedor>30000000002</cuitVendedor> <codGrano>1</codGrano> </wsl:lsgAsociarAContratoReq> </soapenv:Body> </soapenv:Envelope>` Response: `<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/"> <S:Body> <ns2:lsgAsociarAContratoResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/"> <oReturn> <liquidaciones> <liquidacion> <ptoEmision>331</ptoEmision> <nroOrden>6</nroOrden> <cuitComprador>3000000006</cuitComprador> <nroIngBrutoComprador>123</nroIngBrutoComprador> <cuitVendedor>3000000002</cuitVendedor> <nroActVendedor>45</nroActVendedor> <nroIngBrutoVendedor>1235</nroIngBrutoVendedor> <codGrano>1</codGrano> <pesoNetoEnTn>10</pesoNetoEnTn> <campania>1415</campania> <fechaPrecioOperacion>2014-12-30</fechaPrecioOperacion> <codPuerto>5</codPuerto> <descripcionPuertoLocalidad>RAMALLO</descripcionPuertoLocalidad> <precioReferenciaTn>35.26</precioReferenciaTn> <precioOperacionTn>0.04</precioOperacionTn> <alicuotaIvaOperacion>21</alicuotaIvaOperacion> <deduccion> <detalleAclaratoria>Deduccion SM</detalleAclaratoria> <baseCalculo>100</baseCalculo> <alicuotaIVA>21</alicuotaIVA> </deduccion> <deduccion> <detalleAclaratoria>Deduccion SM</detalleAclaratoria> <baseCalculo>100</baseCalculo> <alicuotaIVA>10.5</alicuotaIVA> </deduccion> <percepcion>` 

203 

```
<detalleAclaratoria>Percepcion SM</detalleAclaratoria>
<baseCalculo>1000</baseCalculo>
<alicuota>23.1235</alicuota>
</percepcion>
<codProvinciaOperacion>12</codProvinciaOperacion>
<codLocalidadOperacion>14</codLocalidadOperacion>
<localidadEmision>22 DE MAYO</localidadEmision>
<nroContrato>100001256</nroContrato>
<datosAdicionales>datos Adicionales</datosAdicionales>
</liquidacion>
<autorizacion>
<ptoEmision>331</ptoEmision>
<nroOrden>6</nroOrden>
<fechaLiquidacion>2015-02-13</fechaLiquidacion>
<precioOperacion>0.04</precioOperacion>
<subtotal>0.4</subtotal>
<importeIva>0.08</importeIva>
<operacionConIva>0.48</operacionConIva>
<coe>331000000549</coe>
<coeAjustado>0</coeAjustado>
<datosAdicionales>datos Adicionales</datosAdicionales>
</autorizacion>
</liquidaciones>
</oReturn>
</ns2:lsgAsociarAContratoResp>
</S:Body>
</S:Envelope>
```

##### **2.4.35 Consultar Liquidaciones Secundarias asociadas a un Contrato (lsgConsultarXContrato)** 

Método que retorna las liquidaciones  (COE) asociadas a un contrato enviando como parámetro el número de contrato. 

###### **2.4.35.1 Mensaje de solicitud** 

|El  mensaje  de  solicitud  requiere  el  elemento|**<lsgConsult**|**arXContratoReq>**del|tipo|
|---|---|---|---|
|**LpgLiqPorContratoConsReqType**,|idéntico|al|elemento|
|**<liquidacionPorContratoConsultarReq>**|en<br>la|solicitud<br>del|método|
|liquidacionPorContratoConsultar.||||



###### **2.4.35.2 Mensaje de respuesta** 

|El<br>mensaje<br>retorna<br>el<br>elemento|**<lsgConsultarXContratoResp>**|del<br>tipo|
|---|---|---|
|**LpgLiqPorContratoConsRespType**,|idéntico<br>al|elemento|
|**<liquidacionPorContratoConsultarResp>**|en<br>la<br>respuesta|de|
|liquidacionPorContratoConsultar.|||



###### **2.4.35.3 Validaciones de negocio** 

###### **Validaciones Excluyentes** 

Aplican a este método las validaciones de negocio comunes con el resto de los métodos. 

###### **2.4.35.4 Ejemplo** 

Request: 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:lsgConsultarXContratoReq>
<auth>
```

204 

```
<token>?</token>
<sign>?</sign>
<cuit>20222222223</cuit>
</auth>
<nroContrato>100001238</nroContrato>
<cuitComprador>20111111112</cuitComprador>
<cuitVendedor>20222222223</cuitVendedor>
<codGrano>2</codGrano>
</wsl:lsgConsultarXContratoReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response: 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:lsgConsultarXContratoResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<liqPorContratoCons>
<errores/>
<coeRelacionados>
<coe>331000000167</coe>
<coe>331000000154</coe>
</coeRelacionados>
</liqPorContratoCons>
</ns2:lsgConsultarXContratoResp>
</S:Body>
</S:Envelope>
```

##### **<mark>2.4.36 Autorizar Certificado de Granos (cgAutorizar)</mark>** 

El método sirve para autorizar y dar de alta los siguientes certificados: 

- Primaria. 

- Retiro. 

- Transferencia. 

- Preexistente. 

Estos tipos de certificados se representan en el elemento <u>CgTipoCertificadoType. Todos los</u> certificados poseen datos en común, los cuales son establecidos en el elemento _cabecera_ del request <u>(CgCabeceraAutorizarType). Según el tipo de certificado, que se informa en el request, se deben informar</u> los elementos propios del certificado en cuestión. 

###### **2.4.36.1 Mensaje de solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:cgAutorizarReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<cabecera>
<tipoCertificado>CgTipoCertificadoType</tipoCertificado>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<nroIngBrutoDepositario>LpgIbType</nroIngBrutoDepositario>
<titularGrano>CgTipoTitularGranoType</titularGrano>
<!--Optional:-->
<cuitDepositante>LpgCuitType</cuitDepositante>
<!--Optional:-->
```

205 

```
<nroIngBrutoDepositante>LpgIbType</nroIngBrutoDepositante>
<codGrano>LpgCodigoGranoType</codGrano>
<campania>LpgCampaniaType</campania>
<!--Optional:-->
<cuitCorredor>LpgCuit0Type</cuitCorredor>
<!--Optional:-->
<datosAdicionales>LpgDatosAdicionalesType</datosAdicionales>
</cabecera>
<!--Optional:-->
<primaria>
<nroActDepositario>LpgActividadType</nroActDepositario>
<!--Zero or more repetitions:-->
<ctg>
<nroCTG>Numero_12_0_Type</nroCTG>
<nroCartaDePorte>Numero_13_0_Type</nroCartaDePorte>
<pesoNetoConfirmadoDefinitivo>
NumeroZ_8_2_Type
</pesoNetoConfirmadoDefinitivo>
<porcentajeSecadoHumedad>LpgPorcentajeType</porcentajeSecadoHumedad>
<importeSecado>NumeroZ_8_2_Type</importeSecado>
<pesoNetoMermaSecado>NumeroZ_8_2_Type</pesoNetoMermaSecado>
<tarifaSecado>NumeroZ_8_2_Type</tarifaSecado>
<importeZarandeo>NumeroZ_8_2_Type</importeZarandeo>
<pesoNetoMermaZarandeo>NumeroZ_8_2_Type</pesoNetoMermaZarandeo>
<tarifaZarandeo>NumeroZ_8_2_Type</tarifaZarandeo>
</ctg>
<descripcionTipoGrano>String_20_Type</descripcionTipoGrano>
<montoAlmacenaje>NumeroZ_8_2_Type</montoAlmacenaje>
<montoAcarreo>NumeroZ_8_2_Type</montoAcarreo>
<montoGastosGenerales>NumeroZ_8_2_Type</montoGastosGenerales>
<montoZarandeo>NumeroZ_8_2_Type</montoZarandeo>
<porcentajeSecadoDe>LpgPorcentajeType</porcentajeSecadoDe>
<porcentajeSecadoA>LpgPorcentajeType</porcentajeSecadoA>
<montoSecado>NumeroZ_8_2_Type</montoSecado>
<montoPorCadaPuntoExceso>NumeroZ_8_2_Type</montoPorCadaPuntoExceso>
<montoOtros>NumeroZ_8_2_Type</montoOtros>
<calidad>
<analisisMuestra>Numero_10_0_Type</analisisMuestra>
<nroBoletin>Numero_10_0_Type</nroBoletin>
<codGrado>LpgGradoCodigoType</codGrado>
<valorGrado>LsgGradoValorType</valorGrado>
<valorContProteico>Numero_3_2_Type</valorContProteico>
<valorFactor>LpgFactorEntType</valorFactor>
<!--Zero or more repetitions:-->
<detallaMuestraAnalisis>
<descripcionRubro>String_400_Type</descripcionRubro>
<tipoRubro>CgTipoRubroType</tipoRubro>
<porcentaje>LpgPorcentajeType</porcentaje>
<valor>NumeroZ_3_2_Type</valor>
</detallaMuestraAnalisis>
</calidad>
<pesoNetoMermaVolatil>NumeroZ_8_2_Type</pesoNetoMermaVolatil>
<!--Optional:-->
<serviciosFormaDePago>String_20_Type</serviciosFormaDePago>
<!--Optional:-->
<serviciosOtros>NumeroZ_8_2_Type</serviciosOtros>
<!--Optional:-->
<serviciosConceptosNoGravados>
NumeroZ_8_2_Type
</serviciosConceptosNoGravados>
<!--Optional:-->
<serviciosPercepcionesIVA>
NumeroZ_8_2_Type
</serviciosPercepcionesIVA>
<!--Optional:-->
<serviciosOtrasPercepciones>
NumeroZ_8_2_Type
</serviciosOtrasPercepciones>
</primaria>
```

206 

```
<!--Optional:-->
<retiroTransferencia>
<certificadoDeposito>
<coeCertificadoDeposito>long</coeCertificadoDeposito>
<pesoNeto>LpgPesoNetoType</pesoNeto>
</certificadoDeposito>
<nroActDepositario>LpgActividadType</nroActDepositario>
<!--Optional:-->
<cuitReceptor>LpgCuitType</cuitReceptor>
<!--Optional:-->
<nroCartaPorteAUtilizar>Numero_9_0_Type</nroCartaPorteAUtilizar>
<!--Optional:-->
<nroCTG>Numero_12_0_Type</nroCTG>
<descripcionCausaJudicial>String_400_Type
</descripcionCausaJudicial>
</retiroTransferencia>
<!--Optional:-->
<preexistente>
<nroPlanta>Numero_6_0_Type</nroPlanta>
<tipoCertificadoDepositoPreexistente>?
Numero_1_0_Type
</tipoCertificadoDepositoPreexistente>
<nroCertificadoDepositoPreexistente>
Numero_12_0_Type
</nroCertificadoDepositoPreexistente>
<cacCertificadoDepositoPreexistente>
Numero_14_0_Type
</cacCertificadoDepositoPreexistente>
<fechaEmisionCertificadoDepositoPreexistente>
date
</fechaEmisionCertificadoDepositoPreexistente>
<pesoNeto>LpgPesoNetoType</pesoNeto>
</preexistente>
<!--Optional:-->
<preexistente>
<nroPlanta>Numero_6_0_Type</nroPlanta>
<nroCertificadoDepositoPreexistente>
Numero_12_0_Type
</nroCertificadoDepositoPreexistente>
<fechaEmisionCertificadoDepositoPreexistente>
date
</fechaEmisionCertificadoDepositoPreexistente>
<pesoNeto>LpgPesoNetoType</pesoNeto>
</preexistente>
</wsl:cgAutorizarReq>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

<mark><</mark> **<mark>cgAutorizarReq</mark>** <mark>> es del tipo</mark> **<mark>CgAutorizarReqType</mark>** <mark>:</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0207-03.png)


|**Campo**<br>**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|



207 

|auth|Información de<br>autenticación.|S|LpgAuthType|--|
|---|---|---|---|---|
|cabecera|Datos comunes para<br>todos los tipos de<br>certificados.|S|CgCabeceraAutoriza<br>rType|--|
|primaria|Datos propios si el<br>certificado es de tipo P.|N (obligatorio<br>sólo si es<br>certificado<br>tipo P).|CgAutorizarPrimaria<br>Type|--|
|retiroTransferencia|Datos propios si el<br>certificado es de tipo R<br>o T.|N (obligatorio<br>sólo si es<br>certificado<br>tipo R o T).|CgAutorizarRetiroTr<br>ansferenciaType|--|
|preexistente|Datos propios si el<br>certificado es de tipo E.|N (obligatorio<br>sólo si es<br>certificado<br>tipo E y no<br>pertenece a<br>una fusión).|CgAutorizarPreexist<br>enteType|--|
|preexistenteFusion|Datos propios si el<br>certificado es de tipo E<br>y pertenece a un<br>certificado de la CUIT<br>previa de una fusión.|N (obligatorio<br>sólo si es<br>certificado<br>tipo E).|CgAutorizarPreexist<br>enteFusionType|--|



###### **2.4.36.2 Mensaje de respuesta** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:cgAutorizarResp>
<oReturn>
<autorizacion>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<coe>long</coe>
<estado>LpgEstadoCertificadoType</estado>
<fechaCertificacion>date</fechaCertificacion>
<pesosResumen>
<pesoBrutoCertificado>NumeroZ_8_2_Type</pesoBrutoCertificado>
<pesoMermaVolatil>NumeroZ_8_2_Type</pesoMermaVolatil>
<pesoMermaSecado>NumeroZ_8_2_Type</pesoMermaSecado>
<pesoMermaZarandeo>NumeroZ_8_2_Type</pesoMermaZarandeo>
<pesoNetoCertificado>NumeroZ_8_2_Type</pesoNetoCertificado>
</pesosResumen>
<serviciosResumen>
<servicioSecado>NumeroZ_8_2_Type</servicioSecado>
<servicioZarandeo>NumeroZ_8_2_Type</servicioZarandeo>
<servicioOtros>NumeroZ_9_2_Type</servicioOtros>
<serviciosGastosGenerales>
NumeroZ_9_2_Type
</serviciosGastosGenerales>
<importeIVA>NumeroZ_8_2_Type</importeIVA>
<servicioTotal>NumeroZ_8_2_Type</servicioTotal>
</serviciosResumen>
<planta>
<nroPlanta>Numero_6_0_Type</nroPlanta>
```

208 

```
<cuitTitularPlanta>LpgCuitType</cuitTitularPlanta>
<razonSocialTitularPlanta>string</razonSocialTitularPlanta>
</planta>
<autorizacion>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
</oReturn>
</wsl:cgAutorizarResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

###### <mark><</mark> **<mark>cgAutorizarResp</mark>** <mark>> es del tipo</mark> **<mark>CgAutorizarRespType</mark>** <mark>:</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0209-03.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|oReturn|Resultado del requerimiento.|S|CgAutorizarReturnType|



###### **<mark><oReturn></mark>** <mark>es del tipo</mark> **<mark>CgAutorizarReturnType:</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0209-06.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|autorizacion|Datos de la autorizacion|S|CgAutorizacionType|4|
|errores|Errores de la aplicación.|N|LpgArrErrorType|--|
|erroresForma<br>to|<br>Errores del formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Notificación de posibles<br>eventos. Ej. baja del<br>servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



209 

###### **2.4.36.3 Validaciones de negocio** 

###### **Validaciones excluyentes (Comunes en todos los tipos de certificación)** 

|**Campo / Grupo**|**Cód**<br>**de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<nroOrden>|**3002**|El nro de orden, no es consecutivo al<br>último utilizado.|Rechazada|
|<cuitDepositante><br><nroIngBrutoDepositante>|**3003**|La CUIT y número de Ingresos Brutos<br>del depositante es obligatorio si el<br>titular de grano es T (Tercero).|Rechazada|
|<primaria><br><retiroTransferencia><br><preexistente>|**3004**|Request incompleto, debe definir el<br>elemento necesario según el tipo de<br>certificación.|Rechazada|
||**3200**|Error al generar el nro de COE. {0}|Rechazada|
|<nroPlanta>|**3201**|La planta indicada no existe o no<br>posee una actividad válida para la<br>solicitud del certificado.|Rechazada|
|<codigoGrano>|**3202**|El código de grano ingresado no es<br>válido.|Rechazada|
||**3203**|El código del grado de referencia no<br>es válido.|Rechazada|
||**3204**|Error al recuperar las últimas tres<br>campañas.|Rechazada|
|<campania>|**3208**|La campaña ingresada no corresponde<br>a las últimas tres campañas.|Rechazada|
||**3209**|El origen fue utilizado en otro<br>certificado de deposito.|Rechazada|
||**3210**|Los campos Carta de Porte y CEE son<br>Obligatorios.|Rechazada|
||**3211**|Los campos Carta de Porte y CEE no<br>se deben completar.|Rechazada|
||**3212**|No se encontraron los datos del<br>contribuyente, por lo que no se puede<br>mostrar la razon social.|Rechazada|
||**3213**|No es posible recuperar los datos de la<br>planta.|Rechazada|
|<nroActDepositario>|**3214**|La actividad seleccionada para el<br>depositario es inexistente.|Rechazada|
|<nroActDepositario>|**3215**|No se ha seleccionado una actividad<br>para el depositario.|Rechazada|



210 

###### **Validaciones de Depositante** 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<cuitDepositante>|**3250**|El Depositante presenta<br>inconvenientes en el Domicilio Fiscal.|**Rechazada**|
|<cuitDepositante>|**3251**|La actividad seleccionada no<br>corresponde al Depositante.||
||**3252**|La actividad del Depositante no<br>puede ser 36 - Corredor.|Rechazada|
||**3253**|El Depositante no registra planta en<br>el RUCA , actividades con planta.|Rechazada|
|<cuitDepositante>|**3254**|El Depositante no se encuentra<br>inscripto en IVA, ni Monotributo.|Rechazada|
||**3255**|El comprador no registra actividades<br>sin planta.|Rechazada|
|<cuitDepositante>|**3256**|El depositante registra<br>inconsistencias en RUCA.|Rechazada|
|<cuitDepositante>|**3257**|El depositante no tiene ingresos<br>brutos.||
||**3258**|La CUIT ingresada no posee actividad<br>de productor.|Rechazada|
|<cuitDepositante><br><titularGrano>|**3260**|Si el tipo de titular es T (Tercero),<br>debe indicar la CUIT del depositante.|Rechazada|
|<cuit><br><cuitDepositante><br><titularGrano>|**3261**|Si el tipo de titular es P (Propio), la<br>CUIT depositante y depositario deben<br>coincidir.|Rechazada|
|<cuitDepositante>|**3262**|La CUIT del Depositante es<br>inexistente o inactiva.|Rechazada|
|<cuit><br><cuitDepositante><br><titularGrano>|**3263**|Si la CUIT depositante y depositario<br>coinciden, el tipo de titular debe ser<br>P (Propio).|Rechazada|



###### **Validaciones de Depositario** 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<cuit>|**3300**|El Depositario presenta<br>inconvenientes en el Domicilio Fiscal.|Rechazada|
||**3301**|La actividad seleccionada no<br>corresponde al Depositario.|Rechazada|
||**3302**|La actividad del Depositario no puede<br>ser 36 - Corredor.|Rechazada|



211 

|**Campo / Grupo**|**Código**<br>**de Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
||**3303**|El Depositario no registra planta en el<br>RUCA , actividades con planta.|Rechazada|
|<cuit>|**3304**|El Depositario no se encuentra<br>registrado como R.I. en IVA.|Rechazada|
||**3305**|El Depositario no registra actividades<br>sin planta.|Rechazada|
||**3306**|El Depositario debe tener una cuit<br>asignada.|Rechazada|
|<cuit>|**3307**|La CUIT del Depositario es<br>inexistente o inactiva.|Rechazada|
||**3309**|La CUIT ingresada no posee plantas<br>declaradas en el Registro Sistémico<br>de Existencias y Movimientos de<br>Granos.|Rechazada|



###### **Validaciones Primaria** 

Sumado  a  las  validaciones  previas,  la  autorización  de  una  certificación  primaria  posee  las siguientes validaciones. 

|**Campo / Grupo**|**Códig**<br>**o de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<porcentajeSecadoDe><br><porcentajeSecadoA>|**3006**|El porcentaje de secado 'de' tiene que<br>ser mayor al porcentaje de secado 'a'.|Rechazada|
|<titularGrano><br><serviciosOtros><br><serviciosGenerales>|**3007**|Los campos formaDePago,<br>serviciosOtros y<br>serviciosGastosGenerales no deben<br>informarse si titularGrano es P<br>(Propio).|Rechazada|
|<titularGrano><br><serviciosOtros><br><serviciosGenerales>|**3008**|Los campos formaDePago,<br>serviciosOtros y<br>serviciosGastosGenerales son<br>obligatorios si titularGrano es T<br>(Tercero).|Rechazada|
||**3051**|La certificación no tiene alícuota de<br>IVA asignado.|Rechazada|
||**3052**|El valor de la alícuota de IVA de la<br>certificación no es válido.|Rechazada|
||**3053**|El productor no cuenta con existencias<br>para realizar la certificación<br>electrónica de granos indicada.|Rechazada|



212 

|**Campo / Grupo**|**Códig**<br>**o de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
||**3056**|Una de las remesas elegidas por el<br>usuario, no está dentro de las<br>remesas certificables.|Rechazada|
||**3057**|Si el análisis o el número de boletín de<br>la calidad tiene un valor asignado, el<br>resto de los valores relacionados con<br>el detalle de calidad tienen que tener<br>un valor asignado.|Rechazada|
||**3059**|No existen CTG asociadas al<br>certificado que se quiere dar de alta.|Rechazada|
||**3060**|Los kilos disponibles a certificar de la<br>C.T.G. indicada menos las mermas<br>informadas, no pueden tener un saldo<br>menor a cero(0).|Rechazada|
||**3061**|Los parámetros de las remesas<br>elegidas por el usuario no coinciden.|Rechazada|
|<nroCTG><br><pesoNetoConfirmadoDefi<br>nitivo>|**3062**|Los kilos informados para el CTG<br>Nro.x no coincide con los kilos<br>registrados en la Base de datos del<br>organismo.|Rechazada|
||**3063**|No puede liquidar servicios porque el<br>Depositante no es Responsable<br>Inscripto en IVA.|Rechazada|
||**3064**|No puede liquidar servicios por<br>tratarse de grano Propio.|Rechazada|
||**3065**|La planta indicada no esta<br>georeferenciada.|Rechazada|
||**3066**|El COE ingresado es nulo.|Rechazada|
||**3067**|El COE ingresado es inexistente.|Rechazada|
||**3068**|No se encontraron Remesas Para el<br>Criterio de busqueda.|Rechazada|



###### **Validaciones Retiro/Transferencia** 

Sumado  a  las  validaciones  previas,  la  autorización  del  certificado de  Retiro  o Transferencia posse las siguientes validaciones: 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
||**3100**|El productor no cuenta con existencia<br>de los kilos detallados para retirar.|Rechazada|



213 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
||**3101**|El productor no cuenta con existencia<br>de los kilos detallados para transferir.|Rechazada|
||**3102**|El productor no eligió ninguna de las<br>opciones correctas, Transferencia o<br>Retiro de granos.|Rechazada|
|<cuitReceptor>|**3104**|Si es transferencia debe indicar la<br>CUIT de receptor.|Rechazada|
|<certificadoDeposito<br>>|**3105**|No se encontro un certificado de<br>deposito con los parametros ingesados<br>o no tiene saldo de kilos a<br>retirar/transferir.|Rechazada|
||**3106**|La carta de porte a Utilizar no<br>corresponde al CEE informado.|Rechazada|
|<nroCartaPorteAUtiliz<br>ar>|**3107**|La carta de porte tiene que estar<br>asociada a un movimiento de salida<br>en el libro de existencia de granos.|Rechazada|
||**3108**|Los certificados son obligatorios, al<br>menos debe haber un certificado de<br>depósito.|Rechazada|
|<cuit>|**3109**|El depositario, no puede retirar o<br>transferir ya que no tiene una<br>actividad válida para poder retirar o<br>transferir.|Rechazada|
||**3110**|La CUIT ingresada no se encuentra<br>inscripta en RUCA ó no posee plantas<br>declaradas en el Registro Sistémico de<br>Existencias y Movimientos de Granos.|Rechazada|
||**3111**|La CUIT ingresada no se encuentra<br>inscripta en RUCA.|Rechazada|
|<nroCartaPorteAUtiliz<br>ar>|**3112**|La carta de porte informada no puede<br>estar vacia.|Rechazada|
|<nroCartaPorteAUtiliz<br>ar>|**3113**|La carta de porte ya ha sido utilizada<br>en otro certificado de retiro.|Rechazada|
||**3114**|Los datos de origen de la transferencia<br>que se quiere realizar, deben tener la<br>misma planta, el mismo cuit del<br>depositante, el mismo grano, y la<br>misma campaña.|Rechazada|
||**3115**|EL número de CTG informado, no<br>tiene un ingreso en las solicitudes.|Rechazada|



214 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
||**3116**|La cuit receptora de la transferencia<br>no está inscripta en RUCA o no está<br>inscripta como productor.|Rechazada|
||**3117**|El número CTG tiene que estar<br>asociado a un movimiento de salida<br>en el libro de existencia de granos.|Rechazada|
||**3118**|El número de CTG ya ha sido utilizado<br>en otro certificado de retiro.|Rechazada|



###### **Validaciones Preexistente** 

Sumado  a  las  validaciones  previas,  la  autorización de un certificado Preexistente posee las siguientes validaciones: 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
||**3150**|El productor no eligió ninguna de las<br>opciones correctas, F1116_A o<br>F1116_RT.|Rechazada|
||**3151**|El número ingresado no se<br>corresponde con un certificado con un<br>certificado de depósito intransferible<br>y/o retiro y transferencias de granos<br>certificados  y no comercializados con<br>CAC otorgado.|Rechazada|
||**3153**|El CAC informado no corresponde al<br>F1116 preexistente informado.|Rechazada|



###### **2.4.36.4 Ejemplo** 

215 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:cgAutorizarReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>20222222223</cuit>
</auth>
<cabecera>
<tipoCertificado>P</tipoCertificado>
<ptoEmision>21</ptoEmision>
<nroOrden>2</nroOrden>
<nroIngBrutoDepositario>321321</nroIngBrutoDepositario>
<titularGrano>T</titularGrano>
<cuitDepositante>20111111112</cuitDepositante>
<nroIngBrutoDepositante>231231</nroIngBrutoDepositante>
<codGrano>2</codGrano>
<campania>1314</campania>
<datosAdicionales>DATOS ADICIONALES</datosAdicionales>
</cabecera>
<primaria>
<nroActDepositario>29</nroActDepositario>
<!--Zero or more repetitions:-->
<ctg>
<nroCTG>11412338</nroCTG>
<nroCartaDePorte>577751049</nroCartaDePorte>
<pesoNetoConfirmadoDefinitivo>1500</pesoNetoConfirmadoDefinitivo>
<porcentajeSecadoHumedad>0</porcentajeSecadoHumedad>
<importeSecado>0</importeSecado>
```

216 

```
<pesoNetoMermaSecado>0</pesoNetoMermaSecado>
<tarifaSecado>0</tarifaSecado>
<importeZarandeo>0</importeZarandeo>
<pesoNetoMermaZarandeo>0</pesoNetoMermaZarandeo>
<tarifaZarandeo>0</tarifaZarandeo>
</ctg>
<descripcionTipoGrano>Girasol</descripcionTipoGrano>
<montoAlmacenaje>0</montoAlmacenaje>
<montoAcarreo>0</montoAcarreo>
<montoGastosGenerales>0</montoGastosGenerales>
<montoZarandeo>0</montoZarandeo>
<porcentajeSecadoDe>0</porcentajeSecadoDe>
<porcentajeSecadoA>0</porcentajeSecadoA>
<montoSecado>0</montoSecado>
<montoPorCadaPuntoExceso>0</montoPorCadaPuntoExceso>
<montoOtros>0</montoOtros>
<calidad>
<analisisMuestra>110023</analisisMuestra>
<nroBoletin>144563</nroBoletin>
<!--Zero or more repetitions:-->
<detallaMuestraAnalisis>
<descripcionRubro>Rebaja</descripcionRubro>
<tipoRubro>R</tipoRubro>
<porcentaje>1</porcentaje>
<valor>1</valor>
</detallaMuestraAnalisis>
<valorGrado>1.01</valorGrado>
<valorContProteico>0.98</valorContProteico>
<valorFactor>100</valorFactor>
</calidad>
<pesoNetoMermaVolatil>0</pesoNetoMermaVolatil>
<serviciosFormaDePago>Efectivo</serviciosFormaDePago>
</primaria>
</wsl:cgAutorizarReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:cgAutorizarResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<oReturn>
<autorizacion>
<ptoEmision>21</ptoEmision>
<nroOrden>2</nroOrden>
<coe>332000000189</coe>
<estado>AC</estado>
<fechaCertificacion>2015-02-24</fechaCertificacion>
<pesosResumen>
<pesoBrutoCertificado>1500.00</pesoBrutoCertificado>
<pesoMermaVolatil>0.00</pesoMermaVolatil>
<pesoMermaSecado>0.00</pesoMermaSecado>
<pesoMermaZarandeo>0.00</pesoMermaZarandeo>
<pesoNetoCertificado>1500.00</pesoNetoCertificado>
</pesosResumen>
<serviciosResumen>
<servicioSecado>0.00</servicioSecado>
<servicioZarandeo>0.00</servicioZarandeo>
<servicioOtros>0.00</servicioOtros>
<servicioGastosGenerales>0.00</servicioGastosGenerales>
<importeIVA>0.00</importeIVA>
<servicioTotal>0.00</servicioTotal>
</serviciosResumen>
</autorizacion>
</oReturn>
</ns2:cgAutorizarResp>
</S:Body>
</S:Envelope>
```

217 

##### **<mark>2.4.37 Buscar CTG a certificar (cgBuscarCtg)</mark>** 

El método permite la búsqueda de los CTG/Carta de porte que el usuario conectado puede incluir en un certificado. 

###### **2.4.37.1 Mensaje de solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:cgBuscarCtgReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<tipoCertificado>CgTipoCertificadoType</tipoCertificado>
<cuitDepositante>LpgCuitType</cuitDepositante>
<nroPlanta>Numero_6_0_Type</nroPlanta>
<codGrano>LpgCodigoGranoType</codGrano>
<campania>LpgCampaniaType</campania>
<!--Optional:-->
<nroCtg>Numero_12_0_Type</nroCtg>
<!--Optional:-->
<tipoCtg>CgTipoCtgType</tipoCtg>
<!--Optional:-->
<nroCartaPorte>Numero_9_0_Type</nroCartaPorte>
<!--Optional:-->
<fechaConfirmacionCtgDes>date</fechaConfirmacionCtgDes>
<!--Optional:-->
<fechaConfirmacionCtgHas>date</fechaConfirmacionCtgHas>
</wsl:cgBuscarCtgReq>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

###### <mark><</mark> **<mark>cgBuscarCtgReq</mark>** <mark>> es del tipo</mark> **<mark>cgBuscarCtgReqType</mark>** <mark>:</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0218-07.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Información de<br>autenticación.|S|LpgAuthType|--|



218 

|tipoCertificado|Tipo de<br>certificado (P)|S|CgTipoCertificadoTyp<br>e|1|
|---|---|---|---|---|
|cuitDepositante|Cuit<br>depositante.|S|LpgCuitType|11|
|nroPlanta|Número de<br>planta.|N<br>(Obligatorio<br>si<br>tipoCertifica<br>do es P)|Numero_6_0_Type|6|
|codGrano|Código de<br>grano.|S|LpgCodigoGranoType|3|
|campania|Campaña|S|LpgCampaniaType|4|
|nroCtg|Número de CTG.|N|Numero_12_0_Type|12|
|tipoCtg|Tipo de CTG.|N|CgTipoCTGType|--|
|nroCartaPorte|Número de carta<br>porte.|N|Numero_9_0_Type|9|
|fechaConfirmacionCtgDes|Fecha<br>confirmación<br>CTG desde.|N|date|--|
|fechaConfirmacionCtgHas|Fecha<br>confirmación<br>CTG hasta.|N|date|--|



###### **2.4.37.2 Mensaje de respuesta** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:cgBuscarCtgResp>
<oReturn>
<!-- 1 o more:-->
<ctg>
<campania>LpgCampaniaType</campania>
<nroPlanta>Numero_6_0_Type</nroPlanta>
<nroCtg>Numero_12_0_Type</nroCtg>
<tipoCtg>CgTipoCtgType</tipoCtg>
<nroCartaPorte>string</nroCartaPorte>
<kilosConfirmados>LpgPesoNetoType</kilosConfirmados>
<fechaConfirmacionCtg>date</fechaConfirmacionCtg>
<codGrano>LpgCodigoGranoType</codGrano>
<cuitRemitenteComercial>LpgCuitType</cuitRemitenteComercial>
<cuitLiquida>LpgCuitType</cuitLiquida>
<cuitCertifica>LpgCuitType</cuitCertifica>
</ctg>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
```

219 

```
<descripcion>string</descripcion>
</error>
</erroresFormato>
</oReturn>
</wsl:cgBuscarCtgResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

###### <mark><</mark> **<mark>cgBuscarCtgResp</mark>** <mark>> es del tipo</mark> **<mark>CgBuscarCtgRespType</mark>** <mark>:</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0220-03.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|oReturn|Resultado del requerimiento.|S|CgBuscarCtgRespType|



###### <mark><</mark> **<mark>oReturn</mark>** <mark>> es del tipo</mark> **<mark>CgBuscarCtgReturnType</mark>** <mark>:</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0220-06.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|ctg||S|CgCartaDePorteType||
|errores|Errores de la<br>aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores del<br>formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Notificación de<br>posibles<br>eventos. Ej. baja<br>del servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.37.3 Validaciones** 

###### **Validaciones excluyentes** 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
||**600**|No existen datos en las bases de la<br>Administración según los parámetros<br>de búsqueda informados|Rechazada|



220 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
||**3068**|No se encontraron Remesas Para el<br>Criterio de busqueda.|Rechazada|
|<tipoCertificado>|**3009**|El tipo de certificado debe ser<br>P(Primaria).|Rechazada|



###### **2.4.37.4 Ejemplo** 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:cgBuscarCtgReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>20222222223</cuit>
</auth>
<tipoCertificado>P</tipoCertificado>
<cuitDepositante>20111111112</cuitDepositante>
<codGrano>2</codGrano>
<campania>1314</campania>
</wsl:cgBuscarCtgReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:cgBuscarCtgResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<oReturn>
<ctg>
<campania>1314</campania>
<nroPlanta>500001</nroPlanta>
<nroCtg>11521379</nroCtg>
<tipoCtg>CTG</tipoCtg>
<nroCartaPorte>577751051</nroCartaPorte>
<kilosConfirmados>1500</kilosConfirmados>
<fechaConfirmacionCtg>2015-02-13</fechaConfirmacionCtg>
<codGrano>2</codGrano>
<cuitRemitenteComercial>0</cuitRemitenteComercial>
<cuitLiquida>20222222223</cuitLiquida>
<cuitCertifica>20222222223</cuitCertifica>
</ctg>
<ctg>
<campania>1314</campania>
<nroPlanta>500001</nroPlanta>
<nroCtg>81798772</nroCtg>
<tipoCtg>CTG</tipoCtg>
<nroCartaPorte>577751046</nroCartaPorte>
<kilosConfirmados>1500</kilosConfirmados>
<fechaConfirmacionCtg>2015-02-13</fechaConfirmacionCtg>
<codGrano>2</codGrano>
<cuitRemitenteComercial>0</cuitRemitenteComercial>
<cuitLiquida>20222222223</cuitLiquida>
<cuitCertifica>20222222223</cuitCertifica>
</ctg>
</oReturn>
</ns2:cgBuscarCtgResp>
</S:Body>
```

221 

```
</S:Envelope>
```

##### **2.4.38 Buscar certificados con saldo disponible (cgBuscarCertConSaldoDisponible)** 

El método permite la consulta de los certificados de depósito en los que un productor tiene saldo disponible para Liquidar/Retirar/Transferir. 

###### **2.4.38.1 Mensaje de solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:cgBuscarCertConSaldoDisponibleReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<cuitDepositante>LpgCuitType</cuitDepositante>
<codGrano>LpgCodigoGranoType</codGrano>
<campania>LpgCampaniaType</campania>
<coe>long</coe>
<fechaEmisionDes>date</fechaEmisionDes>
<fechaEmisionHas>date</fechaEmisionHas>
</wsl:cgBuscarCertConSaldoDisponibleReq>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

###### < **cgBuscarCertConSaldoDisponibleReq** > es del tipo **CgBuscarCertConSaldoDisponibleReqType** : 


![](images/WSLiquiGranos__manual-wslpg.pdf-0222-08.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Información de<br>autenticación.|S|LpgAuthType|--|
|cuitDepositante|Cuit<br>depositante.|S|LpgCuitType|11|
|codGrano|Código de<br>grano.|S|LpgCodigoGranoType|3|
|campania|campania|S|LpgCampaniaType|4|



222 

|coe|Número de COE.|N|long|12|
|---|---|---|---|---|
|fechaEmisionDes|Fecha de<br>emisión desde.|N|date|--|
|fechaEmision|Fecha de<br>emisión hasta|N|date|--|



###### **2.4.38.2 Mensaje de respuesta** 

###### **Esquema** 

`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/"> <soapenv:Header/> <soapenv:Body> <wsl:cgBuscarCertConSaldoDisponibleResp> <oReturn> <!-- 1 o more:--> <certificado> <coe>` **`long`** `</coe> <tipoCertificado>` **`CgTipoCertificadoType`** `</tipoCertificado> <campania>` **`LpgCampaniaType`** `</campania> <cuitDepositante>` **`LpgCuitType`** `</cuitDepositante> <cuitDepositario>` **`LpgCuitType`** `</cuitDepositario> <nroPlanta>` **`Numero_6_0_Type`** `</nroPlanta> <kilosDisponibles>` **`LpgPesoNetoType`** `</kilosDisponibles> <codGrano>` **`LpgCodigoGranoType`** `</codGrano> </certificado> <errores> <error> <codigo>` **`string`** `</codigo> <descripcion>` **`string`** `</descripcion> </error> </errores> <erroresFormato> <error> <codigo>` **`string`** `</codigo> <descripcion>` **`string`** `</descripcion> </error> </erroresFormato> </oReturn> </wsl:cgBuscarCertConSaldoDisponibleResp> </soapenv:Body> </soapenv:Envelope>` Donde: < **cgBuscarCertConSaldoDisponibleResp** > es del tipo **CgBuscarCertConSaldoDisponibleRespType** : 


![](images/WSLiquiGranos__manual-wslpg.pdf-0223-04.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|oReturn|Resultado del requerimiento.|S|CgBuscarCertConSaldoDisponibl<br>eRespType|



<mark><</mark> **<mark>oReturn</mark>** <mark>> es del tipo</mark> **<mark>CgBuscarCertConSaldoDisponibleReturnType</mark>** <mark>:</mark> 

223 


![](images/WSLiquiGranos__manual-wslpg.pdf-0224-00.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|certificado||S|CgCertificadoType|--|
|errores|Errores de la<br>aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores del<br>formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Notificación de<br>posibles<br>eventos. Ej. baja<br>del servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.38.3 Validaciones** 

###### **Validaciones excluyentes** 

|**Campo / Grupo**|**Código**<br>**de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
||**600**|No existen datos en las bases de la<br>Administración según los parámetros<br>de búsqueda informados|Rechazada|



###### **2.4.38.4 Ejemplo** 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:cgBuscarCertConSaldoDisponibleReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>20111111112</cuit>
</auth>
<cuitDepositante>20111111112</cuitDepositante>
<codGrano>2</codGrano>
<campania>1314</campania>
</wsl:cgBuscarCertConSaldoDisponibleReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:cgBuscarCertConSaldoDisponibleResp
```

224 

```
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<oReturn>
<certificado>
<coe>332000000554</coe>
<tipoCertificado>P</tipoCertificado>
<campania>1314</campania>
<cuitDepositante>20111111112</cuitDepositante>
<cuitDepositario>20111111112</cuitDepositario>
<nroPlanta>22397</nroPlanta>
<kilosDisponibles>70000</kilosDisponibles>
<codGrano>2</codGrano>
</certificado>
</oReturn>
</ns2:cgBuscarCertConSaldoDisponibleResp>
</S:Body>
</S:Envelope>
```

##### **2.4.39 Consultar el último número de orden registrado de una certificación (cgConsultarUltimoNroOrden)** 

Método que retorna el identificador (Nº de Orden) de la última certificación enviada y autorizada para la CUIT (<auth><cuit>) y el punto de emisión indicado en el requerimiento. 

###### **2.4.39.1 Mensaje de solicitud** 

El mensaje de solicitud requiere el elemento **<cgConsultarUltimoNroOrdenReq>** del tipo **LpgLiqUltNroOrdenReqType** ,  idéntico  al  elemento **<liqUltNroOrdenReq>** en  la  solicitud  del método <u>liquidacionUltimoNroOrdenConsultar.</u> 

###### **2.4.39.2 Mensaje de respuesta** 

El mensaje retorna el elemento **<cgConsultarUltimoNroOrdenResp>** del tipo **LpgLiqUltNroOrdenRespType** , idéntico al elemento **<liqUltNroOrdenResp>** en la respuesta del método <u>liquidacionUltimoNroOrdenConsultar.</u> 

###### **2.4.39.3 Ejemplo** 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:cgConsultarUltimoNroOrdenReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>20222222223</cuit>
</auth>
<ptoEmision>3</ptoEmision>
</wsl:cgConsultarUltimoNroOrdenReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:cgConsultarUltimoNroOrdenResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<liqUltNroOrdenReturn>
```

225 

```
<nroOrden>0</nroOrden>
</liqUltNroOrdenReturn>
</ns2:cgConsultarUltimoNroOrdenResp>
</S:Body>
</S:Envelope>
```

##### **2.4.40 Solicitar anulación de certificado (cgSolicitarAnulacion)** 

Método para solicitar la anulación de un certificado de depósito, enviando como parámetro el código de operación electrónico (<coe>). 

###### **Proceso de Anulación** 

Cuando  se  haya  realizado  hasta  las  24  hs.  del  día  15  del  mes  siguiente  a  la  fecha  de  proceso  de  la Certificación,  se  anulará  automáticamente,  sin  necesidad  de  confirmación;  caso contrario,  deberá confirmar el depositante. 

Estados posibles: 

1. AC: “Activo”. 

2. PA: “Pendiente de Anulación” (el Depositario solicitó la anulación y se pasó del día 15 del mes siguiente a la emisión del certificado). 

3. AN: “Anulado” (el Depositario anuló previo al 15 del mes siguiente de la emisión o el Depositante confirmó la anulación iniciada por el depositario). 

###### **2.4.40.1 Mensaje de solicitud** 

El mensaje de solicitud requiere el elemento **<cgSolicitarAnulacionReq>** del tipo **LpgLiqConsXCoeReqType** (<auth>  y  <coe>),  idéntico  al  elemento **<liqConsXCoeReq>** en  la solicitud del método <u>liquidacionXCoeConsultar.</u> 

###### **2.4.40.2 Mensaje de respuesta** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:cgSolicitarAnulacionResp>
<oReturn>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
<estadoCertificado>LpgEstadoCertificadoType</estadoCertificado>
</oReturn>
</wsl:cgSolicitarAnulacionResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

<mark><</mark> **<mark>cgSolicitarAnulacionResp</mark>** <mark>> es del tipo</mark> **<mark>CgSolicitarAnulacionRespType</mark>** <mark>:</mark> 

226 


![](images/WSLiquiGranos__manual-wslpg.pdf-0227-00.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|oReturn|Resultado del requerimiento.|S|CgSolicitarAnulacionReturnType|



###### <mark><</mark> **<mark>oReturn</mark>** <mark>> es del tipo</mark> **<mark>CgSolicitarAnulacionReturnType</mark>** <mark>:</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0227-03.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|errores|Errores de la<br>aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores del<br>formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Notificación de<br>posibles<br>eventos. Ej. baja<br>del servicio por<br>mantenimiento.|N|LpgArrEventoType|--|
|estadoCertificado|Estado del<br>certificado luego<br>de la solicitud.|S|LpgEstadoCertificado<br>Type|2|



###### **2.4.40.3 Validaciones** 

###### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<coe>|**3500**|La certificación seleccionada no es<br>anulable ya que o bien tiene asociado<br>una liquidacion primaria o bien fue<br>utilizado para un retiro o una<br>transferencia.|Rechazado|
|<coe>|**3501**|La certificación seleccionada no es<br>anulable ya que la transición<br>de estados no es la correcta.|Rechazado|



227 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<coe>|**3502**|El certificado no se puede anular, ya<br>que el usuario que intenta efectuar la<br>operacion no tiene los permisos<br>adecuados.|Rechazado|
|<coe>|**3503**|EL número de CTG es inexistente.|Rechazado|
|<coe>|**3504**|El estado del número de CTG<br>informada en el certificado de retino,<br>no es anulado, por lo cual no es<br>posible anular el certificado.|Rechazado|



###### **2.4.40.4 Ejemplo** 

Request 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:cgSolicitarAnulacionReq>
<auth>
<token>123</token>
<sign>456</sign>
<cuit>11111111111</cuit>
</auth>
<coe>332000000696</coe>
</wsl:cgSolicitarAnulacionReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:cgSolicitarAnulacionRespxmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<oReturn>
<estadoCertificado>PA</estadoCertificado>
</oReturn>
</ns2:cgSolicitarAnulacionResp>
</S:Body>
</S:Envelope>
```

##### **2.4.41 Confirmar anulación de certificado (cgConfirmarAnulacion)** 

Método para solicitar la anulación de un certificado de depósito, enviando como parámetro el código de operación electrónico (<coe>). 

El uso de este método es similar a **cgSolicitarAnulacion** . 

###### **2.4.41.1 Mensaje de solicitud** 

El mensaje de solicitud requiere el elemento **<cgConfirmarAnulacionReq>** del tipo **LpgLiqConsXCoeReqType** (<auth>  y  <coe>),  idéntico  al  elemento **<liqConsXCoeReq>** en  la solicitud del método <u>liquidacionXCoeConsultar.</u> 

228 

###### **2.4.41.2 Mensaje de respuesta** 

El mensaje retorna el elemento **<cgConfirmarAnulacionResp>** del tipo **CgSolicitarAnulacionRespType** , idéntico al elemento **<cgSolicitarAnulacionResp>** en la respuesta del método <u>cgSolicitarAnulacion.</u> 

###### **2.4.41.3 Validaciones** 

Ídem a las validaciones en <u>cgSolicitarAnulacion.</u> 

##### **2.4.42 Consultar certificado por número de COE (cgConsultarXCoe)** 

Método que retorna información asociada a un certificado de granos enviando como parámetro el código de operación electrónico asignado en la instancia de autorización. 

###### **2.4.42.1 Mensaje de solicitud** 

El mensaje de solicitud requiere el elemento **<cgConsultarXCoeReq>** del tipo **LpgLiqConsXCoeReqType** (<auth>  y  <coe>),  idéntico  al  elemento **<liqConsXCoeReq>** en  la solicitud del método <u>liquidacionXCoeConsultar.</u> 

###### **2.4.42.2 Mensaje de respuesta** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:cgConsultarXCoeResp>
<oReturn>
<autorizacion>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<coe>long</coe>
<estado>LpgEstadoCertificadoType</estado>
<fechaCertificacion>date</fechaCertificacion>
<pesosResumen>
<pesoBrutoCertificado>NumeroZ_8_2_Type</pesoBrutoCertificado>
<pesoMermaVolatil>NumeroZ_8_2_Type</pesoMermaVolatil>
<pesoMermaSecado>NumeroZ_8_2_Type</pesoMermaSecado>
<pesoMermaZarandeo>NumeroZ_8_2_Type</pesoMermaZarandeo>
<pesoNetoCertificado>NumeroZ_8_2_Type</pesoNetoCertificado>
</pesosResumen>
<serviciosResumen>
<servicioSecado>NumeroZ_8_2_Type</servicioSecado>
<servicioZarandeo>NumeroZ_8_2_Type</servicioZarandeo>
<servicioOtros>NumeroZ_8_2_Type</servicioOtros>
<serviciosGastosGenerales>
NumeroZ_8_2_Type
</serviciosGastosGenerales>
<importeIVA>NumeroZ_8_2_Type</importeIVA>
<servicioTotal>NumeroZ_8_2_Type</servicioTotal>
</serviciosResumen>
<planta>
<nroPlanta>Numero_6_0_Type</planta>
<cuitTitularPlanta>LpgCuitType</cuitTitularPlanta>
<razonSocialTitularPlanta>string</razonSocialTitularPlanta>
</planta>
</autorizacion>
<!--Optional:-->
<cabecera>
<tipoCertificado>CgTipoCertificadoType</tipoCertificado>
```

229 

```
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<nroIngBrutoDepositario>LpgIbType</nroIngBrutoDepositario>
<titularGrano>CgTipoTitularGranoType</titularGrano>
<!--Optional:-->
<cuitDepositante>LpgCuitType</cuitDepositante>
<!--Optional:-->
<nroIngBrutoDepositante>LpgIbType</nroIngBrutoDepositante>
<codGrano>LpgCodigoGranoType</codGrano>
<campania>LpgCampaniaType</campania>
<!--Optional:-->
<cuitCorredor>LpgCuit0Type</cuitCorredor>
<!--Optional:-->
<datosAdicionales>LpgDatosAdicionalesType</datosAdicionales>
</cabecera>
<!--Optional:-->
<primaria>
<nroActDepositario>LpgActividadType</nroActDepositario>
<!--Zero or more repetitions:-->
<ctg>
<nroCTG>Numero_12_0_Type</nroCTG>
<nroCartaDePorte>Numero_13_0_Type</nroCartaDePorte>
<pesoNetoConfirmadoDefinitivo>
NumeroZ_8_2_Type
</pesoNetoConfirmadoDefinitivo>
<porcentajeSecadoHumedad>
LpgPorcentajeType
</porcentajeSecadoHumedad>
<importeSecado>NumeroZ_8_2_Type</importeSecado>
<pesoNetoMermaSecado>NumeroZ_8_2_Type</pesoNetoMermaSecado>
<tarifaSecado>NumeroZ_8_2_Type</tarifaSecado>
<importeZarandeo>NumeroZ_8_2_Type</importeZarandeo>
<pesoNetoMermaZarandeo>NumeroZ_8_2_Type</pesoNetoMermaZarandeo>
<tarifaZarandeo>NumeroZ_8_2_Type</tarifaZarandeo>
</ctg>
<descripcionTipoGrano>String_20_Type</descripcionTipoGrano>
<montoAlmacenaje>NumeroZ_8_2_Type</montoAlmacenaje>
<montoAcarreo>NumeroZ_8_2_Type</montoAcarreo>
<montoGastosGenerales>NumeroZ_8_2_Type</montoGastosGenerales>
<montoZarandeo>NumeroZ_8_2_Type</montoZarandeo>
<porcentajeSecadoDe>LpgPorcentajeType</porcentajeSecadoDe>
<porcentajeSecadoA>LpgPorcentajeType</porcentajeSecadoA>
<montoSecado>NumeroZ_8_2_Type</montoSecado>
<montoPorCadaPuntoExceso>NumeroZ_8_2_Type</montoPorCadaPuntoExceso>
<montoOtros>NumeroZ_8_2_Type</montoOtros>
<!--Optional:-->
<calidad>
<analisisMuestra>Numero_10_0_Type</analisisMuestra>
<nroBoletin>Numero_10_0_Type</nroBoletin>
<codGrado>LpgGradoCodigoType</codGrado>
<!--Optional:-->
<valorGrado>LsgGradoValorType</valorGrado>
<valorContProteico>Numero_3_2_Type</valorContProteico>
<valorFactor>LpgFactorEntType</valorFactor>
<!--Zero or more repetitions:-->
<detalleMuestraAnalisis>
<descripcionRubro>String_400_Type</descripcionRubro>
<tipoRubro>CgTipoRubroType</tipoRubro>
<porcentaje>LpgPorcentajeType</porcentaje>
<valor>Numero_3_2_Type</valor>
</detalleMuestraAnalisis>
</calidad>
<pesoNetoMermaVolatil>NumeroZ_8_2_Type</pesoNetoMermaVolatil>
<!--Optional:-->
<serviciosFormaDePago>String_20_Type</serviciosFormaDePago>
<!--Optional:-->
<serviciosOtros>NumeroZ_4_3_Type</serviciosOtros>
<!--Optional:-->
<serviciosConceptosNoGravados>
```

230 

```
NumeroZ_8_2_Type
</serviciosConceptosNoGravados>
<!--Optional:-->
<serviciosPercepcionesIVA>
NumeroZ_8_2_Type
</serviciosPercepcionesIVA>
<!--Optional:-->
<serviciosOtrasPercepciones>
NumeroZ_8_2_Type
</serviciosOtrasPercepciones>
</primaria>
<!--Optional:-->
<retiroTransferencia>
<!--Zero or more repetitions:-->
<certificadoDeposito>
<coeCertificadoDeposito>long</coeCertificadoDeposito>
<pesoNeto>LpgPesoNetoType</pesoNeto>
</certificadoDeposito>
<nroActDepositario>LpgActividadType</nroActDepositario>
<!--Optional:-->
<cuitReceptor>LpgCuitType</cuitReceptor>
<!--Optional:-->
<nroCartaPorteAUtilizar>Numero_9_0_Type</nroCartaPorteAUtilizar>
</retiroTransferencia>
<!--Optional:-->
<preexistente>
<!--Optional:-->
<nroPlanta>Numero_6_0_Type</nroPlanta>
<tipoCertificadoDepositoPreexistente>?
Numero_1_0_Type
</tipoCertificadoDepositoPreexistente>
<nroCertificadoDepositoPreexistente>
Numero_12_0_Type
</nroCertificadoDepositoPreexistente>
<cacCertificadoDepositoPreexistente>
Numero_14_0_Type
</cacCertificadoDepositoPreexistente>
<fechaEmisionCertificadoDepositoPreexistente>
date
</fechaEmisionCertificadoDepositoPreexistente>
<pesoNeto>LpgPesoNetoType</pesoNeto>
</preexistente>
<nroPlanta>Numero_6_0_Type</nroPlanta>
<cuitDepositario>LpgCuitType</cuitDepositario>
<codLocalidad>LpgCodLocProcedenciaType</codLocalidad>
<codProvincia>LpgCodProvProcedenciaType</codProvincia>
<kilosDisponibles>NumeroZ_8_2_Type</kilosDisponibles>
<pdf>base64Binary</pdf>
<errores>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</errores>
<erroresFormato>
<error>
<codigo>string</codigo>
<descripcion>string</descripcion>
</error>
</erroresFormato>
</oReturn>
</wsl:cgConsultarXCoeResp>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

<mark><</mark> **<mark>cgConsultarXCoeResp</mark>** <mark>> es del tipo</mark> **<mark>cgConsultarRespType</mark>** <mark>:</mark> 

231 


![](images/WSLiquiGranos__manual-wslpg.pdf-0232-00.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|
|---|---|---|---|
|oReturn|Resultado del requerimiento.|S|CgConsultarReturnType|



<mark><</mark> **<mark>oReturn</mark>** <mark>> es del tipo</mark> **<mark>CgConsultarReturnType</mark>** <mark>:</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0232-03.png)


|**Campo**|**Descripción**|**Obligator**|**io**<br>**Tipo**|**Longitud**|
|---|---|---|---|---|
|autorizacion|Información sobre la<br>autorización del<br>certificado.|S|CgAutorizacionType|--|
|cabecera|Información  del<br>certificado (aquella común<br>entre los distintos tipo de<br>certificado)|<br>S|CgCabeceraAutoriza<br>rType|--|
|primaria|Información del<br>certificado si es de tipo en<br>P.|N|CgAutorizarPrimaria<br>Type|--|
|retiroTransferencia|<br>Información del<br>certificado si es de tipo R<br>o T.|N|CgAutorizarRetiroTra<br>nsferenciaType|--|
|preexistente|Información del<br>certificado si es de tipo E.|N|CgAutorizarPreexist<br>enteType|--|
|nroPlanta|Número de planta.|N|Numero_6_0_Type|6|
|cuitDepositario|CUIT depositario.|N|LpgCuitType|11|
|alicuotaIVA|Alicuota IVA.|N|LpgAlicuotaType|3.4|
|cuitRemitenteCom|CUIT remitente comercial.|N|LpgCuitType|11|



232 

|ercial|||||
|---|---|---|---|---|
|codLocalidad|Código localidad de<br>procedencia.|N|LpgCodLocProceden<br>ciaType|6|
|codProvincia|Código provincia de<br>procedencia.|N|LpgCodProvProcede<br>nciaType|2|
|kilosDisponible|Kg de saldo disponible.|N|NumeroZ_8_2_Type|2|
|pdf|Datos binarios del archivo<br>pdf con los detalles de la<br>liquidación.|N|base64Binary|--|
|errores|Errores de la aplicación.|N|LpgArrErrorType|--|
|erroresFormato|Errores del formato del<br>request.|N|LpgArrErrorType|--|
|eventos|Notificación de posibles<br>eventos. Ej. baja del<br>servicio por<br>mantenimiento.|N|LpgArrEventoType|--|



###### **2.4.42.3 Validaciones** 

###### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Cód de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<coeAjustado>|1725|El coe no pertenece a un certificado.|Rechaza|



###### **2.4.42.4 Ejemplo** 

###### Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:cgConsultarXCoeReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>20222222223</cuit>
</auth>
<coe>332000000189</coe>
<pdf>S</pdf>
</wsl:cgConsultarXCoeReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:cgConsultarXCoeResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<oReturn>
<autorizacion>
<ptoEmision>21</ptoEmision>
<nroOrden>2</nroOrden>
<coe>332000000189</coe>
<estado>AC</estado>
<fechaCertificacion>2015-02-24</fechaCertificacion>
<pesosResumen>
```

233 

```
<pesoBrutoCertificado>1500.00</pesoBrutoCertificado>
<pesoMermaVolatil>0.00</pesoMermaVolatil>
<pesoMermaSecado>0.00</pesoMermaSecado>
<pesoMermaZarandeo>0.00</pesoMermaZarandeo>
<pesoNetoCertificado>1500.00</pesoNetoCertificado>
</pesosResumen>
<serviciosResumen>
<servicioSecado>0.00</servicioSecado>
<servicioZarandeo>0.00</servicioZarandeo>
<servicioOtros>0.00</servicioOtros>
<servicioGastosGenerales>0.00</servicioGastosGenerales>
<importeIVA>0.00</importeIVA>
<servicioTotal>0.00</servicioTotal>
</serviciosResumen>
</autorizacion>
<cabecera>
<tipoCertificado>P</tipoCertificado>
<ptoEmision>21</ptoEmision>
<nroOrden>2</nroOrden>
<nroIngBrutoDepositario>321321</nroIngBrutoDepositario>
<titularGrano>T</titularGrano>
<cuitDepositante>20111111112</cuitDepositante>
<nroIngBrutoDepositante>231231</nroIngBrutoDepositante>
<codGrano>2</codGrano>
<campania>1314</campania>
</cabecera>
<primaria>
<nroActDepositario>29</nroActDepositario>
<ctg>
<nroCTG>11412338</nroCTG>
<nroCartaDePorte>577751049</nroCartaDePorte>
<pesoNetoConfirmadoDefinitivo>1500</pesoNetoConfirmadoDefinitivo>
<porcentajeSecadoHumedad>0.0</porcentajeSecadoHumedad>
<importeSecado>0.0</importeSecado>
<pesoNetoMermaSecado>0.0</pesoNetoMermaSecado>
<tarifaSecado>0.0</tarifaSecado>
<importeZarandeo>0.0</importeZarandeo>
<pesoNetoMermaZarandeo>0.0</pesoNetoMermaZarandeo>
<tarifaZarandeo>0.0</tarifaZarandeo>
</ctg>
<descripcionTipoGrano>Girasol</descripcionTipoGrano>
<montoAlmacenaje>0.0</montoAlmacenaje>
<montoAcarreo>0.0</montoAcarreo>
<montoGastosGenerales>0.0</montoGastosGenerales>
<montoZarandeo>0.0</montoZarandeo>
<porcentajeSecadoDe>0.0</porcentajeSecadoDe>
<porcentajeSecadoA>0.0</porcentajeSecadoA>
<montoSecado>0.0</montoSecado>
<montoPorCadaPuntoExceso>0.0</montoPorCadaPuntoExceso>
<montoOtros>0.0</montoOtros>
<pesoNetoMermaVolatil>0.0</pesoNetoMermaVolatil>
<serviciosFormaDePago>Efectivo</serviciosFormaDePago>
<serviciosOtros>0.0</serviciosOtros>
</primaria>
<cuitDepositario>20111111112</cuitDepositario>
<alicuotaIVA>21</alicuotaIVA>
<codLocalidad>3058</codLocalidad>
<codProvincia>0</codProvincia>
<pdf>XMsrsrY62q2qxr9zH12NWyqPX/QOqf+Esj/wAZ1HpGFlfpcS6nJvuoJIZY+p</pdf>
</oReturn>
</ns2:cgConsultarXCoeResp>
</S:Body>
</S:Envelope>
```

234 

##### **2.4.43 Consultar certificado por número de orden (cgConsultarXNroOrden)** 

Método que retorna una certificado de granos, enviando como parámetros el punto de emisión y el número de orden asociado a la liquidación solicitada. 

###### **2.4.43.1 Mensaje de solicitud** 

El mensaje de solicitud requiere el elemento **<cgConsultarXNroOrdenReq>** del tipo **LpgLiqConsXNroOrdenReqType** , idéntico al elemento **<liqConsXNroOrdenReq>** en la solicitud del método <u>liquidacionXNroOrdenConsultar.</u> 

###### **2.4.43.2 Mensaje de respuesta** 

El mensaje retorna el elemento **<cgConsultarXNroOrdenResp>** del tipo **CgConsultarRespType** , idéntico al elemento **<cgConsultarXCoeResp>** en la respuesta del método <u>cgConsultarXCoe.</u> 

###### **2.4.43.3 Ejemplo** 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:CgConsultarXNroOrdenReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>20222222223</cuit>
</auth>
<ptoEmision>20</ptoEmision>
<nroOrden>1</nroOrden>
</wsl:CgConsultarXNroOrdenReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:CgConsultarXNroOrdenResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<oReturn>
<autorizacion>
<ptoEmision>20</ptoEmision>
<nroOrden>1</nroOrden>
<coe>332000000075</coe>
<estado>AC</estado>
<fechaCertificacion>2015-02-12</fechaCertificacion>
</autorizacion>
<cabecera>
<tipoCertificado>T</tipoCertificado>
<ptoEmision>20</ptoEmision>
<nroOrden>1</nroOrden>
<nroIngBrutoDepositario>321321</nroIngBrutoDepositario>
<titularGrano>T</titularGrano>
<cuitDepositante>20111111112</cuitDepositante>
<nroIngBrutoDepositante>321321</nroIngBrutoDepositante>
<codGrano>2</codGrano>
<campania>1314</campania>
</cabecera>
<retiroTransferencia>
<certificadoDeposito>
<coeCertificadoDeposito>332000000062</coeCertificadoDeposito>
```

235 

```
<pesoNeto>100</pesoNeto>
</certificadoDeposito>
<nroActDepositario>0</nroActDepositario>
</retiroTransferencia>
<cuitDepositario>20222222223</cuitDepositario>
<alicuotaIVA>21</alicuotaIVA>
</oReturn>
</ns2:CgConsultarXNroOrdenResp>
</S:Body>
</S:Envelope>
```

##### **2.4.44 Informar Calidad de un Certificado (cgInformarCalidad)** 

###### **2.4.44.1 Mensaje de solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:CgInformarCalidadReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<coe>long</coe>
<calidad>
<analisisMuestra>Numero_10_0_Type</analisisMuestra>
<nroBoletin>Numero_10_0_Type</nroBoletin>
<!--Optional:-->
<codGrado>LpgGradoCodigoType</codGrado>
<!--Optional:-->
<valorGrado>LsgGradoValorType</valorGrado>
<valorContProteico>Numero_3_2_Type</valorContProteico>
<!--Optional:-->
<valorFactor>LpgFactorEntType</valorFactor>
<!--Zero or more repetitions:-->
<detallaMuestraAnalisis>
<descripcionRubro>String_400_Type</descripcionRubro>
<tipoRubro>CgTipoRubroType</tipoRubro>
<porcentaje>LpgPorcentajeType</porcentaje>
<valor>NumeroZ_3_2_Type</valor>
</detallaMuestraAnalisis>
</calidad>
</wsl:CgInformarCalidadReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Donde: 

<mark><</mark> **<mark>CgInformarCalidadReq</mark>** <mark>> es del tipo CgInformarCalidadReqType</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0236-07.png)


236 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|auth|Contiene información<br>referente a la<br>autenticación|S|LpgAuthType|--|
|coe|Código de operación<br>electrónico.|S|l<br>ong|12|
|calidad|Datos de calidad.|S|CgCalidadType|--|



###### **2.4.44.2 Mensaje de respuesta** 

El mensaje retorna el elemento **<cgInformarCalidadResp>** del tipo **CgConsultarRespType** , idéntico al elemento **<cgConsultarXCoeResp>** en la respuesta del método <u>cgConsultarXCoe.</u> 

###### **2.4.44.3 Validaciones** 

###### **Validaciones Excluyentes** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<coe>|**3067**|El Coe que intenta informar no es del<br>tipo Certificación primaria o no está<br>activo.|Rechazada|
|<coe>|**3069**|El COE que intenta informar, cuenta<br>con datos de calidad.|Rechazada|
|<codGrado>|**3013**|El campo grado entregado debe ser<br>uno de los siguientes valores: G1, G2,<br>G3, FG, F1, F2 o F3.|Rechazada|
|<codGrado><br><valorGrado>|**3014**|Si el grado entregado es G1, G2 o G3,<br>no se debe informar el campo valor<br>grado.|Rechazada|
|<codGrado><br><valorGrado>|**3015**|Si el grado entregado es FG, F1, F2 o<br>F3, el campo valor grado es<br>obligatorio.|Rechazada|
|<valorGrado><br><codGrado>|**3017**|Si informa valor grado debe informar<br>el código de grado.|Rechazada|
|<codGrado><br><valorFactor>|**3018**|Debe informar al menos uno de los<br>siguientes campos: codGrado y/o<br>valorFactor.|Rechazada|



###### **2.4.44.4 Ejemplo** 

Request 

```
<soapenv:Envelope
xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:CgInformarCalidadReq>
<auth>
<token>?</token>
<sign>?</sign>
```

237 

```
<cuit>11111111111</cuit>
</auth>
<coe>332000000234</coe>
<calidad>
<analisisMuestra>232</analisisMuestra>
<nroBoletin>234</nroBoletin>
<codGrado>G1</codGrado>
<valorContProteico>2</valorContProteico>
<valorFactor>3</valorFactor>
</calidad>
</wsl:CgInformarCalidadReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:CgInformarCalidadResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<oReturn>
<autorizacion>
<ptoEmision>21</ptoEmision>
<nroOrden>1</nroOrden>
<coe>332000000234</coe>
<estado>AC</estado>
<fechaCertificacion>2015-03-05</fechaCertificacion>
<pesosResumen>
<pesoBrutoCertificado>10000.00</pesoBrutoCertificado>
<pesoMermaVolatil>0.00</pesoMermaVolatil>
<pesoMermaSecado>0.00</pesoMermaSecado>
<pesoMermaZarandeo>0.00</pesoMermaZarandeo>
<pesoNetoCertificado>10000.00</pesoNetoCertificado>
</pesosResumen>
<serviciosResumen>
<servicioSecado>0.00</servicioSecado>
<servicioZarandeo>0.00</servicioZarandeo>
<servicioOtros>0.00</servicioOtros>
<servicioGastosGenerales>0.00</servicioGastosGenerales>
<importeIVA>0.00</importeIVA>
<servicioTotal>0.00</servicioTotal>
</serviciosResumen>
</autorizacion>
<cabecera>
<tipoCertificado>P</tipoCertificado>
<ptoEmision>21</ptoEmision>
<nroOrden>1</nroOrden>
<nroIngBrutoDepositario>321321</nroIngBrutoDepositario>
<titularGrano>T</titularGrano>
<cuitDepositante>22222222222</cuitDepositante>
<nroIngBrutoDepositante>231231</nroIngBrutoDepositante>
<codGrano>2</codGrano>
<campania>1314</campania>
</cabecera>
<primaria>
<nroActDepositario>29</nroActDepositario>
<ctg>
<nroCTG>147</nroCTG>
<nroCartaDePorte>577751195</nroCartaDePorte>
<pesoNetoConfirmadoDefinitivo>10000</pesoNetoConfirmadoDefinitivo>
<porcentajeSecadoHumedad>0.0</porcentajeSecadoHumedad>
<importeSecado>0.0</importeSecado>
<pesoNetoMermaSecado>0.0</pesoNetoMermaSecado>
<tarifaSecado>0.0</tarifaSecado>
<importeZarandeo>0.0</importeZarandeo>
<pesoNetoMermaZarandeo>0.0</pesoNetoMermaZarandeo>
<tarifaZarandeo>0.0</tarifaZarandeo>
</ctg>
<descripcionTipoGrano>Girasol</descripcionTipoGrano>
<montoAlmacenaje>50.0</montoAlmacenaje>
```

238 

```
<montoAcarreo>0.0</montoAcarreo>
<montoGastosGenerales>0.0</montoGastosGenerales>
<montoZarandeo>0.0</montoZarandeo>
<porcentajeSecadoDe>0.0</porcentajeSecadoDe>
<porcentajeSecadoA>0.0</porcentajeSecadoA>
<montoSecado>0.0</montoSecado>
<montoPorCadaPuntoExceso>0.0</montoPorCadaPuntoExceso>
<montoOtros>0.0</montoOtros>
<calidad>
<analisisMuestra>232</analisisMuestra>
<nroBoletin>234</nroBoletin>
<codGrado>G1</codGrado>
<valorGrado>1.01</valorGrado>
<valorContProteico>2</valorContProteico>
<valorFactor>3</valorFactor>
</calidad>
<pesoNetoMermaVolatil>0.0</pesoNetoMermaVolatil>
<serviciosFormaDePago>Efectivo</serviciosFormaDePago>
<serviciosOtros>0.0</serviciosOtros>
</primaria>
<cuitDepositario>11111111111</cuitDepositario>
<alicuotaIVA>21</alicuotaIVA>
<codLocalidad>3058</codLocalidad>
<codProvincia>0</codProvincia>
</oReturn>
</ns2:CgInformarCalidadResp>
</S:Body>
</S:Envelope>
```

##### **2.4.45 Autorizar Anticipo de una Liquidación Primaria (lpgAutorizarAnticipo)** 

###### **2.4.45.1 Mensaje de solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:LpgAutorizarAnticipoReq>
<auth>
<token>string</token>
<sign>string</sign>
<cuit>LpgCuitType</cuit>
</auth>
<anticipo>
<liquidacion>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<cuitComprador>LpgCuitType</cuitComprador>
<nroActComprador>LpgActividadType</nroActComprador>
<nroIngBrutoComprador>LpgIbType</nroIngBrutoComprador>
<codTipoOperacion>LpgCodTipoOperacionType</codTipoOperacion>
<nroContrato>LpgNroContratoType</nroContrato>
<codPuerto>LpgCodPuertoType</codPuerto>
<!--Optional:-->
<descPuertoLocalidad>LpgDesPuertoLocalidadType</descPuertoLocalidad>
<codGrano>LpgCodigoGranoType</codGrano>
<pesoNetoSinCertificado>LpgPesoNetoType</pesoNetoSinCertificado>
<cuitVendedor>LpgCuitType</cuitVendedor>
<nroIngBrutoVendedor>LpgIbType</nroIngBrutoVendedor>
<!--Optional:-->
<actuaCorredor>LpgSiNoType</actuaCorredor>
<liquidaCorredor>LpgSiNoType</liquidaCorredor>
<!--Optional:-->
<cuitCorredor>LpgCuitType</cuitCorredor>
```

239 

```
<!--Optional:-->
<comisionCorredor>LpgPorcType</comisionCorredor>
<!--Optional:-->
<nroIngBrutoCorredor>LpgIbType</nroIngBrutoCorredor>
<fechaPrecioOperacion>date</fechaPrecioOperacion>
<precioRefTn>LpgPrecioRefTnType</precioRefTn>
<!--Optional:-->
<alicIvaOperacion>LpgAlicuotaType</alicIvaOperacion>
<campaniaPpal>LpgCampaniaType</campaniaPpal>
<codLocProcedencia>LpgCodLocProcedenciaType</codLocProcedencia>
<codProvProcedencia>
LpgCodProvProcedenciaType
</codProvProcedencia>
<!--Optional:-->
<datosAdicionales>LpgDatosAdicionalesType</datosAdicionales>
<!--Optional:-->
<opcionales>
<!--1 or more repetitions:-->
<opcional>
<codigo>string</codigo>
<descripcion>string</descripcion>
</opcional>
</opcionales>
</liquidacion>
<!--Optional:-->
<retenciones>
<!--1 or more repetitions:-->
<retencion>
<codigoConcepto>LpgCodConceptoType</codigoConcepto>
<!--Optional:-->
<detalleAclaratorio>LpgDetalleRetencionType</detalleAclaratorio>
<!--Optional:-->
<baseCalculo>LpgBaseCalculoType</baseCalculo>
<alicuota>LpgAlicuotaType</alicuota>
<!--Optional:-->
<nroCertificadoRetencion>
LpgNroCertRetType
</nroCertificadoRetencion>
<!--Optional:-->
<fechaCertificadoRetencion>date</fechaCertificadoRetencion>
<!--Optional:-->
<importeCertificadoRetencion>
LpgImporte_17_2_Type
</importeCertificadoRetencion>
</retencion>
</retenciones>
<!--Optional:-->
<deducciones>
<!--1 or more repetitions:-->
<deduccion>
<codigoConcepto>LpgCodConceptoType</codigoConcepto>
<!--Optional:-->
<detalleAclaratorio>LpgDetalleDeduccionType </detalleAclaratorio>
<!--Optional:-->
<diasAlmacenaje>LpgDiasAlmacenajeType</diasAlmacenaje>
<!--Optional:-->
<precioPKGdiario>LpgPrecioKgDiarioType</precioPKGdiario>
<!--Optional:-->
<comisionGastosAdm>LpgComisionGastosAdmType</comisionGastosAdm>
<!--Optional:-->
<baseCalculo>LpgBaseCalculoType</baseCalculo>
<alicuotaIva>LpgAlicuotaType</alicuotaIva>
</deduccion>
</deducciones>
</anticipo>
</wsl:LpgAutorizarAnticipoReq>
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

240 

###### <mark><</mark> **<mark>LpgAutorizarAnticipoReq</mark>** <mark>> es del tipo LpgAutorizarAnticipoReqType:</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0241-01.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|auth|Contiene información<br>referente a la<br>autenticación|S|LpgAuthType|--|
|anticipo|Datos del anticipo.|S|LpgAutorizarAnticipoType|--|



###### **2.4.45.2 Mensaje de respuesta** 

El  mensaje  retorna  el  elemento **<LpgAutorizarAnticipoResp>** del  tipo **LpgLiqRespType** , idéntico al elemento **<liquidacionResp>** en la respuesta del método <u>liquidacionAutorizar.</u> 

###### **2.4.45.3 Validaciones** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<nroActividadCompra<br>dor>|**1112**|La actividad del comprador no puede<br>ser 36 - Corredor.|Rechazada|
|<liquidaCorredor><br><cuitCorredor>|**1600**|Si liquida corredor, informar el cuit del<br>corredor.|Rechazada|
|<liquidaCorredor><br><cuitCorredor><br><cuit>|**1601**|Si liquida corredor, el cuit corredor<br>debe ser igual al cuit representado.|Rechazada|
|<liquidaCorredor><br><comisionCorredor>|**1604**|Si liquida corredor, debe informar<br>comision del corredor.|Rechazada|
|<actuaCorredor><br><nroIngBrutoCorredo<br>r>|**1605**|Si actúa corredor, debe informar<br>ingreso bruto del corredor.|Rechazada|
|<liquidaCorredor><br><actuaCorredor>|**1608**|Si liquida corredor, <actuaCorredor><br>no informar o informar en S.|Rechazada|
|<cuit><br><cuitComprador>|**1611**|Si liquida comprador el cuit del<br>comprador debe ser igual al cuit<br>representado.|Rechazada|
|<actuaCorredor>|**1617**|Si no es propia producción, informar si<br>actua corredor.|Rechazada|
|<actuaCorredor><br><comisionCorredor>|**1618**|Si no es propia producción y actua<br>corredor, debe informar el cuit del<br>corredor.|Rechazada|



241 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
|<actuaCorredor><br><comisionCorredor>|**1622**|Si no es propia producción y actua<br>corredor, debe informar comisión del<br>corredor.|Rechazada|
|<actuaCorredor><br><nroIngBrutoCorredo<br>r>|**1623**|Si liquida comprador, no es propia<br>producción y actúa corredor, no<br>informar el ingreso bruto del corredor.|Rechazada|
|<actuaCorredor><br><cuitCorredor>|**1624**|Si no es propia produccion, no actúa<br>corredor, no informar el cuit del<br>corredor.|Rechazada|
|<actuaCorredor><br><comisionCorredor>|**1625**|Si no es propia producción, no actúa<br>corredor, no informar la comision del<br>corredor.|Rechazada|
|<actuaCorredor><br><nroIngBrutoCorredo<br>r>|**1626**|Si no es propia producción, no actúa<br>corredor, no informar ingreso bruto<br>del corredor.|Rechazada|
|<codPuerto><br><desPuertoLocalidad<br>>|**1630**|No puede ingresar datos que<br>identifiquen otro puerto si el codigo no<br>es 14 - Otros. Si es 14-Otros, debe<br>identificar desPuertoLocalidad.|Rechazada|
|<alicIvaOperacion>|**1643**|Si informa la alicuota, los valores<br>posibles son 0, 10.5 o 21.|Rechazada|
|<campaniaPpal>|**1424**|La campaña ingresada no corresponde<br>con las campaña actual o una de las<br>dos siguientes.|Rechazada|
|<nroContrato><br><deducciones>|**2117**|La liquidación anticipada, sólo puede<br>tener deducciones cuando tiene un<br>contrato disponible con pago<br>anticipado.|Rechazada|



###### **2.4.45.4 Ejemplo** 

###### **Ejemplo 1** 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:LpgAutorizarAnticipoReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>20111111112</cuit>
</auth>
<anticipo>
<liquidacion>
<ptoEmision>33</ptoEmision>
<nroOrden>6</nroOrden>
<cuitComprador>30000000008</cuitComprador>
<nroActComprador>40</nroActComprador>
```

242 

```
<nroIngBrutoComprador>123</nroIngBrutoComprador>
<codTipoOperacion>2</codTipoOperacion>
<codPuerto>14</codPuerto>
<!--Optional:-->
<descPuertoLocalidad>Otro puerto</descPuertoLocalidad>
<codGrano>1</codGrano>
<pesoNetoSinCertificado>560</pesoNetoSinCertificado>
<cuitVendedor>30000000006</cuitVendedor>
<nroIngBrutoVendedor>1235</nroIngBrutoVendedor>
<!--Optional:-->
<actuaCorredor>S</actuaCorredor>
<liquidaCorredor>S</liquidaCorredor>
<!--Optional:-->
<cuitCorredor>20111111112</cuitCorredor>
<!--Optional:-->
<comisionCorredor>20.6</comisionCorredor>
<!--Optional:-->
<nroIngBrutoCorredor>1236987</nroIngBrutoCorredor>
<fechaPrecioOperacion>2015-03-31</fechaPrecioOperacion>
<precioRefTn>567</precioRefTn>
<!--Optional:-->
<alicIvaOperacion>10.5</alicIvaOperacion>
<campaniaPpal>1415</campaniaPpal>
<!--Optional:-->
<datosAdicionales>Datos Adicionales</datosAdicionales>
<!--Optional:-->
<opcionales>
<!--1 or more repetitions:-->
<opcional>
<codigo>23</codigo>
<descripcion>datos opcionales</descripcion>
</opcional>
</opcionales>
</liquidacion>
<!--Optional:-->
<retenciones>
<!--1 or more repetitions:-->
<retencion>
<codigoConcepto>RI</codigoConcepto>
<!--Optional:-->
<detalleAclaratorio>Retenciones IVA</detalleAclaratorio>
<!--Optional:-->
<baseCalculo>100</baseCalculo>
<alicuota>10.5</alicuota>
<!--Optional:-->
<!--nroCertificadoRetencion>?</nroCertificadoRetencion-->
<!--Optional:-->
<!--fechaCertificadoRetencion>?</fechaCertificadoRetencion-->
<!--Optional:-->
<!--importeCertificadoRetencion>?</importeCertificadoRetencion-->
</retencion>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<!--Optional:-->
<detalleAclaratorio>Retenciones GAN</detalleAclaratorio>
<!--Optional:-->
<baseCalculo>100</baseCalculo>
<alicuota>2</alicuota>
<!--Optional:-->
<!--nroCertificadoRetencion>?</nroCertificadoRetencion-->
<!--Optional:-->
<!--fechaCertificadoRetencion>?</fechaCertificadoRetencion-->
<!--Optional:-->
<!--importeCertificadoRetencion>?</importeCertificadoRetencion-->
</retencion>
</retenciones>
</anticipo>
</wsl:LpgAutorizarAnticipoReq>
</soapenv:Body>
```

243 

```
</soapenv:Envelope>
```

###### Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:LpgAutorizarAnticipoResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<liqReturn>
<autorizacion>
<ptoEmision>33</ptoEmision>
<nroOrden>6</nroOrden>
<codTipoOperacion>2</codTipoOperacion>
<nroOpComercial>0</nroOpComercial>
<fechaLiquidacion>2015-03-31</fechaLiquidacion>
<precioOperacion>0.567</precioOperacion>
<subTotal>317.52</subTotal>
<importeIva>33.34</importeIva>
<operacionConIva>350.86</operacionConIva>
<totalPesoNeto>560</totalPesoNeto>
<totalDeduccion>0</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>Retenciones GAN</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>2</alicuota>
</retencion>
<importeRetencion>2.00</importeRetencion>
</retencionReturn>
<retencionReturn>
<retencion>
<codigoConcepto>RI</codigoConcepto>
<detalleAclaratorio>Retenciones IVA</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>10.5</alicuota>
</retencion>
<importeRetencion>10.50</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>12.50</totalRetencion>
<totalRetencionAfip>12.50</totalRetencionAfip>
<totalOtrasRetenciones>0.00</totalOtrasRetenciones>
<totalNetoAPagar>338.36</totalNetoAPagar>
<totalIvaRg4310_18>22.84</totalIvaRg4310_18>
<totalPagoSegunCondicion>315.52</totalPagoSegunCondicion>
<coe>330200008457</coe>
</autorizacion>
</liqReturn>
</ns2:LpgAutorizarAnticipoResp>
</S:Body>
</S:Envelope>
```

###### **Ejemplo 2: deducciones** 

Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:LpgAutorizarAnticipoReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>20111111112</cuit>
</auth>
<anticipo>
<liquidacion>
<ptoEmision>200</ptoEmision>
```

244 

```
<nroOrden>3</nroOrden>
<cuitComprador>20111111112</cuitComprador>
<nroActComprador>29</nroActComprador>
<nroIngBrutoComprador>1133</nroIngBrutoComprador>
<codTipoOperacion>1</codTipoOperacion>
<!--Optional:-->
<nroContrato>100001306</nroContrato>
<codPuerto>8</codPuerto>
<!--Optional:-->
<!--descPuertoLocalidad>?</descPuertoLocalidad-->
<codGrano>2</codGrano>
<pesoNetoSinCertificado>10000</pesoNetoSinCertificado>
<cuitVendedor>20333333334</cuitVendedor>
<nroIngBrutoVendedor>3355</nroIngBrutoVendedor>
<!--Optional:-->
<actuaCorredor>N</actuaCorredor>
<liquidaCorredor>N</liquidaCorredor>
<!--Optional:-->
<!--cuitCorredor>20200000006</cuitCorredor-->
<!--Optional:-->
<!--comisionCorredor>2</comisionCorredor-->
<!--Optional:-->
<!--nroIngBrutoCorredor>564</nroIngBrutoCorredor-->
<fechaPrecioOperacion>2016-02-01</fechaPrecioOperacion>
<precioRefTn>15600</precioRefTn>
<!--Optional:-->
<alicIvaOperacion>10.5</alicIvaOperacion>
<campaniaPpal>1516</campaniaPpal>
<codLocProcedencia>12699</codLocProcedencia>
<codProvProcedencia>12</codProvProcedencia>
<!--Optional:-->
<datosAdicionales>Prueba anticipo</datosAdicionales>
</liquidacion>
<!--Optional:-->
<retenciones>
<!--1 or more repetitions:-->
<retencion>
<codigoConcepto>RI</codigoConcepto>
<!--Optional:-->
<detalleAclaratorio>Retención IVA</detalleAclaratorio>
<!--Optional:-->
<baseCalculo>1500</baseCalculo>
<alicuota>10.5</alicuota>
</retencion>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>Retención Ganancias</detalleAclaratorio>
<baseCalculo>1500</baseCalculo>
<alicuota>2</alicuota>
</retencion>
</retenciones>
<!--Optional:-->
<deducciones>
<!--1 or more repetitions:-->
<deduccion>
<codigoConcepto>AL</codigoConcepto>
<!--Optional:-->
<detalleAclaratorio>Almacenaje</detalleAclaratorio>
<!--Optional:-->
<diasAlmacenaje>1</diasAlmacenaje>
<!--Optional:-->
<precioPKGdiario>10</precioPKGdiario>
<!--Optional:-->
<comisionGastosAdm>10</comisionGastosAdm>
<!--Optional:-->
<!--baseCalculo>150</baseCalculo-->
<alicuotaIva>10.5</alicuotaIva>
</deduccion>
</deducciones>
```

245 

```
</anticipo>
</wsl:LpgAutorizarAnticipoReq>
</soapenv:Body>
</soapenv:Envelope>
```

Response ~~`<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">`~~ `<S:Body> <ns2:LpgAutorizarAnticipoResp xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/"> <liqReturn> <autorizacion> <ptoEmision>200</ptoEmision> <nroOrden>3</nroOrden> <codTipoOperacion>1</codTipoOperacion> <nroOpComercial>0</nroOpComercial> <fechaLiquidacion>2016-02-01</fechaLiquidacion> <precioOperacion>15.600</precioOperacion> <subTotal>156000.00</subTotal> <importeIva>16380.00</importeIva> <operacionConIva>172380.00</operacionConIva> <totalPesoNeto>10000</totalPesoNeto> <deducciones> <deduccionReturn> <deduccion> <codigoConcepto>AL</codigoConcepto> <detalleAclaratorio>Almacenaje</detalleAclaratorio> <diasAlmacenaje>1</diasAlmacenaje> <precioPKGdiario>10</precioPKGdiario> <baseCalculo>100000.00</baseCalculo> <alicuotaIva>10.5</alicuotaIva> </deduccion> <importeIva>10500.00</importeIva> <importeDeduccion>110500.00</importeDeduccion> </deduccionReturn> </deducciones> <totalDeduccion>110500.00</totalDeduccion> <retenciones> <retencionReturn> <retencion> <codigoConcepto>RI</codigoConcepto> <detalleAclaratorio>Retención IVA</detalleAclaratorio> <baseCalculo>1500</baseCalculo> <alicuota>10.5</alicuota> </retencion> <importeRetencion>157.50</importeRetencion> </retencionReturn> <retencionReturn> <retencion> <codigoConcepto>RG</codigoConcepto> <detalleAclaratorio>Retención Ganancias</detalleAclaratorio> <baseCalculo>1500</baseCalculo> <alicuota>2</alicuota> </retencion> <importeRetencion>30.00</importeRetencion> </retencionReturn> </retenciones> <totalRetencion>187.50</totalRetencion> <totalRetencionAfip>187.50</totalRetencionAfip> <totalOtrasRetenciones>0.00</totalOtrasRetenciones> <totalNetoAPagar>61692.50</totalNetoAPagar> <totalIvaRg4310_18>16222.50</totalIvaRg4310_18> <totalPagoSegunCondicion>45470.00</totalPagoSegunCondicion> <coe>330100008938</coe> <numeroContrato>100001306</numeroContrato> <estado>AC</estado> </autorizacion> <errores/>` 

246 

```
</liqReturn>
</ns2:LpgAutorizarAnticipoResp>
</S:Body>
</S:Envelope>
```

##### **2.4.46 Cancelar el Anticipo de una Liquidación Primaria (lpgCancelarAnticipo)** 

###### **2.4.46.1 Mensaje de solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:LpgCancelarAnticipoReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>LpgCuitType</cuit>
</auth>
<coe>long</coe>
<ptoEmision>LpgPtoEmision</ptoEmision>
<nroOrden>long</nroOrden>
<pdf>LpgSiNoType</pdf>
</wsl:LpgCancelarAnticipoReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Donde: 

###### <mark><</mark> **<mark>lsgCancelarAnticipoReq</mark>** <mark>> es del tipo</mark> **<mark>lsgCancelarAnticipoReqType</mark>** <mark>:</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0247-07.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|auth|Contiene información<br>referente a la<br>autenticación|S|LpgAuthType|--|
|coe|Número de COE.|S|l<br>ong|11|
|ptoEmision|Punto de emisión|S|LpgPtoEmision|4|
|nroOrden|Número de orden|S|long|18|
|pdf|Solicitar pdf|N|LpgSiNoType|1|



###### **2.4.46.2 Mensaje de respuesta** 

El  mensaje  retorna  el  elemento **<LpgCancelarAnticipoResp>** del  tipo **LpgLiqConsRespType** , idéntico al elemento **<liqConsXCoeResp>** en la respuesta del método <u>liquidacionXCoeConsultar.</u> 

247 

###### **2.4.46.3 Validaciones** 

|**Campo / Grupo**|**Código de**<br>**Error**|**Validación/Mensaje de Error**|**NO es**<br>**superada**|
|---|---|---|---|
||**1915**|La liquidacion anticipada seleccionada<br>no se puede cancelar.|Rechazada|



###### **2.4.46.4 Ejemplo** 

###### Request 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:LpgCancelarAnticipoReq>
<auth>
<token>?</token>
<sign>?</sign>
<cuit>12121212121</cuit>
</auth>
<coe>330200008400</coe>
<ptoEmision>2</ptoEmision>
<nroOrden>34</nroOrden>
<pdf>N</pdf>
</wsl:LpgCancelarAnticipoReq>
</soapenv:Body>
</soapenv:Envelope>
```

###### Response 

```
<S:Envelope xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
<S:Body>
<ns2:LpgCancelarAnticipoResp
xmlns:ns2="http://serviciosjava.afip.gob.ar/wslpg/">
<liqConsReturn>
<liquidacion>
<ptoEmision>1</ptoEmision>
<nroOrden>1</nroOrden>
<cuitComprador>30500858628</cuitComprador>
<nroActComprador>40</nroActComprador>
<nroIngBrutoComprador>123</nroIngBrutoComprador>
<codTipoOperacion>2</codTipoOperacion>
<codPuerto>14</codPuerto>
<desPuertoLocalidad>Otro puerto</desPuertoLocalidad>
<codGrano>1</codGrano>
<pesoNetoSinCertificado>560</pesoNetoSinCertificado>
<cuitVendedor>30679488666</cuitVendedor>
<nroIngBrutoVendedor>1235</nroIngBrutoVendedor>
<actuaCorredor>S</actuaCorredor>
<liquidaCorredor>S</liquidaCorredor>
<cuitCorredor>12121212121</cuitCorredor>
<comisionCorredor>20.6</comisionCorredor>
<nroIngBrutoCorredor>1236987</nroIngBrutoCorredor>
<fechaPrecioOperacion>2015-03-15</fechaPrecioOperacion>
<precioRefTn>567</precioRefTn>
<valGradoEnt>0</valGradoEnt>
<factorEnt>0</factorEnt>
<precioFleteTn>0</precioFleteTn>
<contProteico>0</contProteico>
<alicIvaOperacion>10.5</alicIvaOperacion>
<campaniaPPal>1415</campaniaPPal>
<codLocalidadProcedencia>32</codLocalidadProcedencia>
<codProvProcedencia>1</codProvProcedencia>
<datosAdicionales>DAtos Adic</datosAdicionales>
</liquidacion>
```

248 

```
<autorizacion>
<ptoEmision>1</ptoEmision>
<nroOrden>1</nroOrden>
<codTipoOperacion>2</codTipoOperacion>
<nroOpComercial>0</nroOpComercial>
<fechaLiquidacion>2015-03-27</fechaLiquidacion>
<precioOperacion>0.567</precioOperacion>
<subTotal>317.52</subTotal>
<importeIva>33.34</importeIva>
<operacionConIva>350.86</operacionConIva>
<totalPesoNeto>560</totalPesoNeto>
<totalDeduccion>0</totalDeduccion>
<retenciones>
<retencionReturn>
<retencion>
<codigoConcepto>RG</codigoConcepto>
<detalleAclaratorio>Retenciones GAN</detalleAclaratorio>
<baseCalculo>100</baseCalculo>
<alicuota>2</alicuota>
</retencion>
<importeRetencion>2.00</importeRetencion>
</retencionReturn>
</retenciones>
<totalRetencion>2.00</totalRetencion>
<totalRetencionAfip>2.00</totalRetencionAfip>
<totalOtrasRetenciones>0.00</totalOtrasRetenciones>
<totalNetoAPagar>348.86</totalNetoAPagar>
<totalIvaRg4310_18>33.34</totalIvaRg4310_18>
<totalPagoSegunCondicion>315.52</totalPagoSegunCondicion>
<coe>330200008412</coe>
<estado>AC</estado>
</autorizacion>
</liqConsReturn>
</ns2:LpgCancelarAnticipoResp>
</S:Body>
</S:Envelope>
```

##### **2.4.47 Anular Liquidación por Contra Documento (lpgAnularContraDocumento)** 

Método  para  anular  una  liquidación  mediante  la  generación  automática  de  un  contra documento. La nueva luquidación resulta similar a un ajuste de unificado (crédito o débito según corresponda) y contiene la misma información que la liquidación anulada. 

###### **2.4.47.1 Mensaje de Solicitud** 

###### **Esquema** 

```
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:wsl="http://serviciosjava.afip.gob.ar/wslpg/">
<soapenv:Header/>
<soapenv:Body>
<wsl:LpgAnularContraDocumentoReq>
<auth>
<token>String</token>
<sign>String</sign>
<cuit>LpgCuitType</cuit>
</auth>
<anulacionBase>
<puntoEmision>LpgPtoEmision</puntoEmision>
<nroOrden>long</nroOrden>
<coeAnular>long</coeAnular>
</anulacionBase>
</wsl:LpgAnularContraDocumentoReq>
```

249 

```
</soapenv:Body>
</soapenv:Envelope>
```

Donde: 

**<LpgAnularContraDocumentoReq>** es del tipo **<LpgAnularContraDocumentoReqType>.** Contiene información referente a la liquidacion que se va a anular. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0250-03.png)


|**Campo /**<br>**Grupo **|**Descripción**|**Oblig**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|auth|Contiene información<br>referente a la autenticación|S|LpgAuthType|--|
|anulacionBa<br>se|Datos sobre liquidación a<br>anular|S|LpgAnulacionBaseType|12|



###### **2.4.47.2 Mensaje de Respuesta** 

La respuesta es la misma que la del método liquidacionAjustarUnificado. 

###### **2.4.47.3 Validaciones del Negocio** 

Se utilizan validaciones similares al método liquidacionAjustarUnificado. 

250 

### **3  Definición de tipos de datos** 

#### **3.1 Simple Types** 

|**Type**|**Tipo de dato**<br>**primitivo**|**Restricción**|
|---|---|---|
|LpgCuitType|long|Valor entero de un total de  11<br>dígitos.|
|LpgActividadType|long|Valor entero de un total de 5<br>dígitos.<br>Valor mínimo permitido (exclusivo)<br>0. Valor máximo permitido<br>(inclusivo)99999|
|LpgIbType|long|Valor entero de un total de 15<br>dígitos. Valor mínimo permitido<br>(inclusivo) 0. Valor máximo<br>permitido (inclusivo)<br>999999999999999.|
|LpgCodTipoOperacionType|string|Alfanumérico de un total de 2<br>caracteres(máximo).|
|LpgSiNoType|string|Valoresposibles “S”,“N”|
|LpgEsCanjeType|string|Valoresposibles “P”,”T”,“N”|
|LpgPorcType|decimal|Valores posibles desde 0 a 99.99<br>inclusive.|
|LpgCodPuertoType|long|Valor entero de un total de  4<br>dígitos. Valor mínimo permitido<br>(exclusivo) 0 Valor máximo<br>permitido(inclusivo)9999|
|LpgGradoCodigoType|string|Alfanumérico de un total de 2<br>caracteres (máximo). Valores<br>posibles: G1, G2, G3, FG, F1, F2,<br>F3.|
|LpgCodigoGranoType|long|Valor entero de un total de  3<br>dígitos. Valor mínimo permitido<br>(exclusivo) 0 Valor máximo<br>permitido(inclusivo)999|
|LpgGradoValorType|decimal|Valores posibles desde 0.001 a<br>1.999 inclusive|
|LpgFactorEntType|decimal|Valores posibles desde 0.001 a<br>999.999 inclusive|
|LpgPrecioRefTnType|decimal|Valores posibles desde 0.000 a<br>99999.999 inclusive|
|LpgPrecioFleteTnType|decimal|Valores posibles desde 0.00 a<br>9999999.99 inclusive|
|LpgContProteicoType|decimal|Valores posibles desde 0.000 a<br>999.999 inclusive|
|LpgCampaniaType|long|Valor entero comprendido entre 3 y<br>4 dígitos. Valor mínimo permitido<br>(inclusivo) 203 Valor máximo<br>permitido(inclusivo)9999|
|LpgCodLocProcedenciaType|long|Valor entero de un total de  6<br>dígitos. Valor mínimo permitido<br>(exclusivo) 0 Valor máximo<br>permitido(inclusivo)999999|
|LpgCodProvProcedenciaType|short|Valor entero de un total de  2|



251 

|**Type**|**Tipo de dato**<br>**primitivo**|**Restricción**|
|---|---|---|
|||dígitos. Valor mínimo permitido<br>(inclusivo) 0 Valor máximo<br>permitido(inclusivo)99|
|LpgDatosAdicionalesType|string|Alfanumérico de un total de 400<br>caracteres(máximo).|
|LpgNroCertDepType|long|Valor entero comprendido entre<br>100000001 y 999999999999<br>digitos.|
|LpgPesoNetoType|long|Valor entero de un total de  8<br>dígitos. Valor mínimo permitido<br>(exclusivo) 0 Valor máximo<br>permitido(inclusivo)99999999|
|LpgDetalleDeduccionType|string|Alfanumérico de un total de 50<br>caracteres(máximo).|
|LpgDiasAlmacenajeType|long|Valor entero de un total de  4<br>dígitos. Valor mínimo permitido<br>(inclusivo) 0 Valor máximo<br>permitido(inclusivo)9999|
|LpgPrecioKgDiarioType|decimal|Valores posibles desde 0.000 a<br>999.99999999 inclusive|
|LpgComisionGastosAdmType|decimal|Valores posibles desde 0 a 99.99<br>inclusive|
|LpgBaseCalculoType|decimal|Valores posibles desde 0.00 a<br>99999999.99 inclusive|
|LpgDetalleRetencionType|string|Alfanumérico de un total de 50<br>caracteres(máximo).|
|LpgAlicuotaType|decimal|Valores posibles desde 0.0000 a<br>100 inclusive|
|LpgNroOpComercialType|long|Valor entero de un total de  10<br>dígitos. Valor mínimo permitido<br>(inclusivo) 0 Valor máximo<br>permitido(inclusivo)9999999999|
|LpgImporte_17_2_Type|decimal|Valores posibles desde 0.00 a<br>99999999999999999.99 inclusive|
|LpgImporte_17_3_Type|decimal|Valores posibles desde 0.000 a<br>99999999999999999.999 inclusive|
|LpgTotalPesoNetoType|long|Valor entero de un total de  8<br>dígitos.  Valor mínimo permitido<br>(inclusivo) 0 Valor máximo<br>permitido(inclusivo)99999999|
|LpgCodConceptoType|string|Valor alfanumérico de un total de 2<br>caracteres(máximo).|
|LpgCodTipoAjusteType|string|Valor alfanumérico de un total de 2<br>caracteres. Longitud mínima 0,<br>longitud máxima 2.|
|LpgDesPuertoLocalidadType|string|Valor alfanumérico de un total de<br>240 caracteres(máximo).|
|LpgTipoCertificadoDepType|string|Valores permitidos:<br>•<br>“332”: Certificado<br>Electrónico|
|LpgNroCertRetType|long|Valor entero de un total de 14<br>dígitos.  Valor mínimo permitido<br>(inclusivo) 0 Valor máximo<br>permitido (inclusivo)<br>99999999999999|



252 

|**Type**|**Tipo de dato**<br>**primitivo**|**Restricción**|
|---|---|---|
|LpgPtoEmision|long|Valor entero de un total de  4<br>dígitos.  Valor mínimo permitido<br>(inclusivo) 1.  Valor máximo<br>permitido(inclusivo)9999<br>|
|LpgConceptoImporteType|string|Valor alfanumérico de un total de<br>200 caracteres(máximo).|
|LpgImporte_11_2Type|decimal|Valores posibles mayor o igual a<br>0.00ymenor a 99999999999.99|
|LpgNumeroContratoType|decimal|Valor de un total de 15 dígitos.<br>Valor mínimo permitio (exclusivo)<br>0. Valor máximo permitido<br>(inclusivo)999999999999999|
|LpgDiferenciaPesoNetoType|long|Valor entero de un total de  8<br>dígitos. Valor mínimo permitido<br>(inclusivo) 0 Valor máximo<br>permitido(inclusivo)99999999|
|LpgImporte11_2LibreType|decimal|Valores posibles mayor a<br>-99999999999.99 y menor a<br>99999999999.99|
|LpgTipoAjusteType|string|Valor alfanumérico de un máximo 2<br>caracteres.<br>Valores posibles en Liquidación<br>Primaria:<br>•<br>En caso de ajuste por COE:<br>◦ Débito: 7<br>◦ Crédito: 8<br>•<br>En caso de ajuste por<br>contrato:<br>◦ Débito: 9<br>◦ Crédito: 10<br>Valores posibles en Liquidación<br>Secudaria:<br>•<br>En caso de ajuste por COE:<br>◦ Débito: 11<br>◦ Crédito: 12<br>•<br>En caso de ajuste por<br>contrato:<br>◦ Débito: 13<br>◦<br> Crédito: 14|
|String_{N}_Type|string|Valor alfanumérico donde {N} es<br>un valor entero que determina la<br>máxima cantidad de caracteres<br>permitido. Ej. String_20_Type es<br>un string de no más de 20<br>caracteres.|
|Numero_{E}_{D}_Type|long / decimal|Valor numérico positivo de hasta<br>{E} dígitos y {D} decimales. Ej.<br>Numero_4_0_Type es un valor<br>entero entre 0 (exclusivo) y 9999.<br>Numero_3_2_Type es un número<br>decimal de hasta 3 dígitos y 2<br>decimales.|



253 

|**Type**|**Tipo de dato**<br>**primitivo**|**Restricción**|
|---|---|---|
|NumeroZ_{E}_{D}_Type|long / decimal|Valor numérico mayor o igual a<br>cero de hasta {E} dígitos y {D}<br>decimales. Ej. NumeroZ_4_0_Type<br>es un valor entero entre 0<br>(inclusivo) y 9999.<br>NumeroZ_3_2_Type es un número<br>decimal de hasta 3 dígitos y 2<br>decimales.|
|CgTipoCertificadoType|string|Valores posibles:<br>•<br>“P” (Primaria)<br>•<br>“R” (Retiro)<br>•<br>“T” (Transferencia)<br>•<br>“E”(Preexistente)|
|CgTipoTitularGranoType|string|Valores posibles:<br>•<br>“P” (Propio)<br>•<br>“T”(Tercero)|
|CgTipoRubroType|String|Valores posibles:<br>•<br>“B” (Bonificación)<br>•<br>“R”(Rebaja)|
|CgTipoCTGType|string|Valores posibles:<br>•<br>“CTG” (Código de<br>Trazabilidad de Granos)<br>•<br>“FC” (Flete Corto)<br>•<br>“CPE” (Carta de Porte<br>Electrónica).|
|LpgEstadoCertificadoType|string|Valores posibles:<br>•<br>“AC” (Activo).<br>•<br>“PA” (En proceso de<br>Anulación).<br>•<br>“AN”(Anulado).|
|LpgPorcentajeType|decimal|Valor decimal de 0.00 (inclusive) a<br>100.00(inclusive).|
|LsgGradoValorType|Decimal|Valor decimal de 0.00 (exclusivo) a<br>1.99(inclusive).|
|LpgCuit0Type|long|Acepta el valor 0 o un valor entero<br>11 dígitos.|
|LsgTipoComprobanteFacturaType|string|Valores posibles:<br>•<br>“1”: Factura A<br>•<br>“34”: Cbtes. A del Anexo I,<br>Apartado A, inc.f, R.G.Nro.<br>1415.<br>•<br>“39”: Cbtes. A que cumplan<br>con R.G.Nro. 1415.<br>•<br>“51” Factura M<br>•<br>“63”: Liquidación A.|



254 

#### **3.2 Complex Types (genéricos)** 

**LpgAuthType:** Contiene información referente a la autenticación. 

|**Campo / Grupo **|**Descripción**|**Obligatorio**|**Tipo **|**Longitud**|
|---|---|---|---|---|
|token|Token devuelto por el<br>WSAA|S|string|--|
|sign|Signature devuelta<br>por el WSAA|S|string|--|
|cuit|CUIT de la Entidad:<br>Emisor de la solicitud|S|LpgCuitType|11|




![](images/WSLiquiGranos__manual-wslpg.pdf-0255-03.png)


**LpgLiquidacionBaseType:** Contiene información referente a los datos básicos de una liquidación. 

255 


![](images/WSLiquiGranos__manual-wslpg.pdf-0256-00.png)


|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|**Longit**<br>**ud**|
|---|---|---|---|---|
|ptoEmision|Punto de emisión de<br>la solicitud.|S|LpgPtoEmision|4|



256 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|**Longit**<br>**ud**|
|---|---|---|---|---|
|nroOrden|Nº de orden. Junto<br>con el punto de<br>emisión identifica de<br>forma única a una<br>solicitud de COE.<br>Para saber cual es el<br>último orden<br>informado para un<br>punto de emisión<br>consultar el método<br>liquidacionUltimoNro<br>OrdenConsultar.|S|long|18|
|numeroContrato|Número de contrato|N|LpgNumeroContratoType|15|
|cuitComprador|CUIT del<br>contribuyente<br>identificado como<br>comprador|S|LpgCuitType|11|
|nroActComprador|Nº de actividad del<br>contribuyente<br>identificado como<br>comprador|S|LpgActividadType|5|
|nroIngBrutoComprador|Nº de Ingresos<br>Brutos del<br>contribuyente<br>identificado como<br>comprador|S|LpgIbType|15|
|codTipoOperacion|Código del tipo de<br>Operación|S|LpgCodTipoOperacionTyp<br>e|--|
|esLiquidacionPropia|Representa si se auto<br>liquida.|N|LpgSiNoType|1|
|esCanje|Identifica si la<br>liquidación<br>representa un canje.<br>Valores posibles:<br>P: Parcial<br>T: Total|N|LpgEsCanjeType|1|
||N: No es canje||||
|codPuerto|Código depuerto|S|LpgCodPuertoType|4|
|desPuertoLocalidad|Descripción de<br>puerto, se utiliza<br>cuando se ingresó en<br>código de puerto<br>“otropuerto”.|N|LpgDesPuertoLocalidadT<br>ype|240|
|codGrano|Código degrano|S|LpgCodigoGranoType|3|
|pesoNetoSinCertificado|Peso Neto del grano<br>a liquidar.<br>Solamente se deberá<br>informar si no se<br>envía el tag<br><certificados>|N|LpgPesoNetoType|8|
|codLocalidadProcedenci<br>aSinCertificado|Localidad de<br>procedencia.<br>Solamente se deberá<br>informar si no se<br>envía el tag|N|LpgCodLocProcedenciaTy<br>pe|6|



257 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|**Longit**<br>**ud**|
|---|---|---|---|---|
||<certificados>||||
|codProvProcedenciaSin<br>Certificado|Provincia de<br>Procedencia.<br>Solamente se deberá<br>informar si no se<br>envía el tag<br><certificados>|N|LpgCodProvProcedenciaT<br>ype|2|
|cuitVendedor|CUIT del<br>contribuyente<br>identificado como<br>vendedor|S|LpgCuitType|11|
|nroIngBrutoVendedor|Nº de Ingresos<br>Brutos del<br>contribuyente<br>identificado como<br>Vendedor|S|LpgIbType|15|
|actuaCorredor|Identifica si actúa un<br>Corredor en la<br>liquidación.|N|LpgSiNoType|1|
|liquidaCorredor|Identifica si quien<br>liquida es el<br>Corredor.|S|LpgSiNoType|1|
|cuitCorredor|CUIT del corredor|N|LpgCuitType|11|
|comisionCorredor|Comisión del<br>corredor. Si liquida<br>Comprador es la<br>comisión por parte<br>del comprador. Si<br>liquida Corredor es la<br>comisión por parte<br>del comprador y el<br>vendedor.|N|LpgPorcType|3.2|
|nroIngBrutoCorredor|Nº de Ingresos<br>Brutos del<br>contribuyente<br>identificado como<br>Corredor.|N|LpgIbType|15|
|fechaPrecioOpereracion|Fecha de fijación de<br>precio de la<br>operación|S|Date|--|
|precioRefTN|Precio de referencia<br>en Toneladas.|S|LpgPrecioRefTnType|5.3|
|codGradoRef|Código que identifica<br>el grado del grano de<br>referencia entregado.|N|LpgGradoCodigoType|2|
|codGradoEnt|Código que identifica<br>el grado del grano<br>entregado.|N|LpgGradoCodigoType|2|
|valGradoEnt|Valor<br>correspondiente al<br>grado del grano<br>entregado.|N|LpgGradoValorType|1.3|
|factorEnt|Factor<br>correspondiente al<br>Grano entregado|N|LpgFactorEntType|3.3|



258 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|**Longit**<br>**ud**|
|---|---|---|---|---|
|precioFleteTN|Precio del flete por<br>cada tonelada.|S|LpgPrecioFleteTnType|7.2|
|contProteico|Contenido proteico<br>delgrano.|N|LpgContProteicoType|3.3|
|alicIvaOperacion|Alícuota de IVA de la<br>operación|N|LpgAlicuotaType|3.4|
|campaniaPPal|Campaña Principal|S|LpgCampaniaType|4|
|codLocalidadProcedenci<br>a|Localidad donde se<br>emite el documento|S|LpgCodLocProcedenciaTy<br>pe|6|
|codProvProcedencia|Provincia donde se<br>emite el documento|S|LpgCodProvProcedenciaT<br>ype|2|
|datosAdicionales|Datos Adicionales|N|LpgDatosAdicionalesType|400|
|certificados|Certificado vinculado<br>con la liquidación|N|LpgArrCertType|--|
|opcionales|Parámetros<br>opcionales con el fin<br>de ser utilizado en<br>otras versiones.|N|LpgOpcionalType|--|



**LpgLiquidacionRespType:** Contiene información referente a los datos que representan una liquidación autorizada. 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|ptoEmision|Punto de emisión de<br>la solicitud.|S|LpgPtoEmision|4|
|nroOrden|Nº de orden<br>correspondiente al<br>envío de la<br>liquidación.|S|long|18|
|codTipoOperacion|Código del Tipo de<br>Operación|S|LpgCodTipoOperacionType|2|
|codTipoAjuste|Código del tipo de<br>ajuste. Solo se<br>incluye cuando se<br>trata de un Ajuste.|N|LpgCodTipoAjusteType|2|
|nroOpComercial|Nº de Operador<br>Comercial – Se<br>devolverá 0 en todos<br>los casos|N|LpgNroOpComercialType|10|
|fechaLiquidacion|Fecha de la<br>liquidación.|N|date|--|
|precioOperacion|Precio de la<br>Operación|N|LpgImporte_17_3_Type|17.3|
|subTotal|Importe Subtotal.|N|LpgImporte_17_2_Type|17.2|
|importeIva|Importe de IVA.|N|LpgImporte_17_2_Type|17.2|
|operacionConIva|Operación con IVA.|N|LpgImporte_17_2_Type|17.2|
|totalPesoNeto|Peso Neto Total.<br>pesoNeto indicado en<br>el certificado|N|LpgTotalPesoNetoType|8|
|percepciones|Detalle de las<br>percepciones<br>ingresadas.|N|LpgArrPercepcionRespType|--|



259 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|deducciones|Detalle de las<br>Deducciones<br>ingresadas|N|LpgArrDeduccionRespType|--|
|totalDeduccion|Importe total de las<br>deducciones|N|LpgImporte_17_2_Type|17.2|
|retenciones|Detalle de las<br>Retenciones<br>ingresadas|N|LpgArrRetencionRespType|--|
|totalRetencion|Importe total de<br>retenciones|N|LpgImporte_17_2_Type|17.2|
|totalRetencionAfip|Importe total de<br>retenciones AFIP.|N|LpgImporte_17_2_Type|17.2|
|totalOtrasRetencion<br>es|Importe total de<br>otras retenciones.|N|LpgImporte_17_2_Type|17.2|
|totalNetoAPagar|Importe Neto a<br>Pagar.|N|LpgImporte_17_2_Type|17.2|
|totalIvaRg4310_18<br>(*)|Importe IVA R.G.<br>4310/18.|N|LpgImporte_17_2_Type|17.2|
|totalPagoSegunCon<br>dicion|Importe total de<br>pago según<br>condiciones.|N|LpgImporte_17_2_Type|17.2|
|coe|Código de Operación<br>Electrónico.|N|long|12|
||Corresponde<br>solamente si se trata<br>de un ajuste. Código<br>de Operación||||
|coeAjustado|Electrónico Ajustado.<br>Corresponde al<br>código de la<br>operación a la cual se<br>le realiza el ajuste.|N|long|12|
|numeroContrato|Número de Contrato|N|LpgNumeroContratoType|15|
|estado|Estado de la<br>liquidación. Valores<br>posibles:<br>AC: Activa<br>AN: Anulada|N|string|2|



_(*)  Teniendo en cuenta la normativa vigente, cuando se realicen operaciones de consignación de granos, el cálculo del IVA RG 4310/2018 se desprende de la siguiente fórmula:_ 

_IVA de la operación - IVA de las deducciones (solo para aquellas deducciones que tengan la misma alícuota que la operación principal) - Retención IVA._ 

_Deberá tenerse en cuenta que la base de cálculo para la retención de IVA se exteriorizará de la siguiente forma:_ 

_Importe Neto de la Operación - Importe Neto de las Deducciones (solo para aquellas deducciones que tengan la misma alícuota que la operación principal),_ 

_Siendo la fórmula final de retención: Base de cálculo * alícuota de retención._ 

**<mark>LpgAjusteBaseType:</mark>** <mark>Contiene información referente a los datos básicos de un ajuste.</mark> 

260 


![](images/WSLiquiGranos__manual-wslpg.pdf-0261-00.png)


|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|**Longit**<br>**ud**|
|---|---|---|---|---|
|ptoEmision|Punto de emisión de<br>la solicitud.|S|LpgPtoEmision|4|
|nroOrden|Nº de orden. Junto<br>con el punto de<br>emisión identifica de<br>forma única a una<br>solicitud de COE.<br>Para saber cual es el<br>último orden<br>informado para un<br>punto de emisión<br>consultar el método<br>liquidacionUltimoNro<br>OrdenConsultar.|S|long|18|
|coeAjustado|COE de la liquidación<br>que sequiere ajustar.|S|long|12|
|codTipoAjuste|Código del tipo de<br>Ajuste que se va a<br>efectuar|S|LpgCodTipoAjusteType|2|
|codGrano|Código degrano|S|LpgCodigoGranoType|3|
||Peso neto||||
|totalPesoNeto|correspondiente al<br>ajuste.|N|LpgTotalPesoNeto|8|
|precioOperacion|Precio<br>correspondiente a la<br>operación de ajuste|N|LpgImporte_17_2_Type|17.2|
|codGrado|Código que identifica<br>el grado del grano a<br>ajustar|N|LpgGradoCodigoType|2|
|valGrado|Valor<br>correspondiente al<br>grado del grano a<br>ajustar.|N|LpgGradoValorType|1.3|
|factor|Factor delgrano a|N|LpgFactorEntType|3.3|



261 

|**Campo / Grupo**|**Descripción**|**Oblig**|**Tipo**|**Longit**<br>**ud**|
|---|---|---|---|---|
||ajustar||||
|precioFleteTN|Precio ajustado del<br>flete por cada<br>tonelada.|N|LpgPrecioFleteTnType|7.2|
|datosAdicionales|Datos Adicionales|N|LpgDatosAdicionalesTyp<br>e|400|
|certificados|Certificado vinculado<br>con la liquidación|N|LpgArrCertType|--|
|opcionales|Parámetros<br>opcionales con el fin<br>de ser utilizado en<br>otras versiones.|N|LpgOpcionalType|--|



###### **<mark>LpgArrErrorType</mark>** <mark>es un Array de <error> del tipo</mark> **<u><mark>LpgCodigoDescripcionType</mark></u>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0262-02.png)


###### **<mark>LpgArrEventoType</mark>** <mark>es un Array de <evento> del tipo</mark> **<u><mark>LpgCodigoDescripcionType</mark></u>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0262-04.png)



![](images/WSLiquiGranos__manual-wslpg.pdf-0262-05.png)


<!-- Start of picture text -->
Campo  Descripción  Oblig Tipo  Long<br>Es un elemento<br>evento  del array de  N  LpgCodigoDescripcionType --<br>eventos.<br>LpgCodigoDescripcionType<br>Longitud<br>Campo  Descripción  Obligatorio  Tipo<br>(máx)<br>codigo  Código  S  string --<br>descripción  Detalle aclaratorio.  S  string --<br>LpgArrCodigoDescripcionType  Es un array que contiene <codigoDescripcion> del tipo<br>LpgCodigoDescripcionType :<br><!-- End of picture text -->

262 


![](images/WSLiquiGranos__manual-wslpg.pdf-0263-00.png)


|**Campo/Grupo**|**Detalle**|**Oblig**|**Tipo**|**Longitu**<br>**d**|
|---|---|---|---|---|
|codigoDescripcion|Elemento que<br>contiene un<br>código y una<br>descripción|S|LpgCodigoDescripcionType|--|



**LpgArrCertType:** Contiene información referente al certificado/s informado/s en la liquidación. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0263-03.png)



![](images/WSLiquiGranos__manual-wslpg.pdf-0263-04.png)


<!-- Start of picture text -->
Campo / Grupo  Descripción  Obligatorio  Tipo  Longitud<br>Array de<br>certificado  S  LpgCertType --<br>Certificados.<br><!-- End of picture text -->


![](images/WSLiquiGranos__manual-wslpg.pdf-0263-05.png)


<!-- Start of picture text -->
LpgCertType:  Contiene información referente a un certificado del array de certificados.<br><!-- End of picture text -->


![](images/WSLiquiGranos__manual-wslpg.pdf-0263-06.png)


|**Campo / Grupo**|**Descripción**|**Obligato**<br>**rio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|tipoCertificadoDeposito|Tipo de<br>certificado de<br>Depósito|S|LpgTipoCertificadoDepType|2|
||Nº de||||
|nroCertificadoDeposito|certificado de<br>Depósito|S|LpgNroCertDepType|12|
|pesoNeto|Peso Neto|S|LpgPesoNetoType|8|



263 

|**Campo / Grupo**|**Descripción**|**Obligato**<br>**rio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|pesoNetoTotalCertifica<br>do|Total del Peso<br>Neto del<br>Certificado.|N|LpgPesoNetoType|8|
|codLocalidadProcedenc<br>ia|Código de<br>localidad de<br>procedencia|S|LpgCodLocProcedenciaTyp<br>e|6|
|codProvProcedencia|Código de<br>provincia de<br>procedencia|S|LpgCodProvProcedenciaTyp<br>e|2|
|campania|Identificador<br>de Campaña|S|LpgCampaniaType|4|
|fechaCierre|Fecha de<br>Cierre|S|date|--|



**LpgArrDeduccionType:** Contiene información referente a deducción/es informada/s en la liquidación. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0264-02.png)



![](images/WSLiquiGranos__manual-wslpg.pdf-0264-03.png)


<!-- Start of picture text -->
Campo / Grupo  Descripción  Obligatorio  Tipo  Longitud<br>Array de<br>deduccion  S  LpgDeduccionType --<br>Deducciones.<br><!-- End of picture text -->

**LpgDeduccionType:** Contiene información referente a una deducción del array de deducciones. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0264-05.png)


|**Campo / Grupo **|**Descripción**|**Obligatorio**|**Tipo **|**Longitud**|
|---|---|---|---|---|
|codigoConcepto|Código de<br>concepto|S|LpgCodConceptoType|2|
|detalleAclaratorio|Detalle|N|LpgDetalleDeduccionType|50|



264 

|**Campo / Grupo **|**Descripción**|**Obligatorio**|**Tipo **|**Longitud**|
|---|---|---|---|---|
||aclaratorio||||
|diasAlmacenaje|Días de<br>almacenaje|N|LpgDiasAlmacenajeType|4|
|precioPKGdiario|Precio por<br>kilogramo<br>diario|N|LpgPrecioKgDiarioType|3.8|
|comisionGastosAdm|Comisión por<br>gastos<br>administrativos|N|LpgComisionGastosAdmType|2.2|
|baseCalculo|Base de<br>Calculo|N|LpgBaseCalculoType|8.2|
|alicuotaIva|Alícuota de IVA|S|LpgAlicuotaType|3.4|



**LpgArrPercepcionRespType:** Contiene información referente a recepción/es informada/s en la liquidación. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0265-02.png)


|**Campo / Grupo **|**Descripción**|**Obligatorio**|**Tipo **|**Longitud**|
|---|---|---|---|---|
|percepcion|Elemento que<br>incluye los<br>datos<br>informados de<br>percećion.|S|LpgPercepcionReturnTyp<br>e|--|



**LpgPercepcionReturnType:** Contiene información referente a una percepción del array de percepciones. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0265-05.png)


|**Campo / Grupo **|**Descripción**|**Obligatorio**|**Tipo **|**Longitud**|
|---|---|---|---|---|
|descripcion|Descripción|N|string|--|
|baseCalculo|Base de cálculo|N|float|--|
|alicuota|Porcentaje<br>alicuota|N|float|--|
|importeFinal|Importe final|N|LpgImporte_17_2_Type|--|



**LpgArrDeduccionRespType:** Contiene información referente a deducción/s informada/s en la liquidación más el importe de IVA y el importe de la deducción. 

265 


![](images/WSLiquiGranos__manual-wslpg.pdf-0266-00.png)


|**Campo / Grupo **|**Descripción**|**Obligatorio**|**Tipo **|**Longitud**|
|---|---|---|---|---|
|deduccionReturn|Elemento que<br>incluye los<br>datos<br>informados<br>como<br>deducción más<br>el total<br>calculado.|S|LpgDeduccionReturnType|--|



**LpgDeduccionReturnType:** Contiene información referente a una deducción del array de deducciones. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0266-03.png)


|**Campo / Grupo **|**Descripción**|**Obligatorio**|**Tipo **|**Longitud**|
|---|---|---|---|---|
|deduccion|Detalle de la<br>deducción|S|LpgDeduccionType|--|
|importeIva|Importe total de<br>IVA|S|LpgImporte_17_2_Type|--|
|importeDeduccion|Importe de la<br>deducción|S|LpgImporte_17_2_Type|--|



**LpgArrRetencionType:** Contiene información referente a retención/es informada/s en la liquidación. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0266-06.png)


|**Campo / Grupo **|**Descripción**|**Obligatorio**|**Tipo **|**Longitud**|
|---|---|---|---|---|
|retencion|Arrayde|S|LpgRetencionType|--|



266 

|**Campo / Grupo **|**Descripción**|**Obligatorio**|**Tipo **|**Longitud**|
|---|---|---|---|---|
||Retenciones.||||



**LpgRetencionType:** Contiene información referente a una retención del array de retenciones. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0267-02.png)


|**Campo / Grupo **|**Descripción**|**Obligatorio**|**Tipo **|**Longitud**|
|---|---|---|---|---|
|codigoConcepto|Código de<br>concepto|S|LpgCodConceptoType|--|
|detalleAclaratorio|Detalle<br>aclaratorio|N|LpgDetalleRetencionType|50|
|baseCalculo|Base de<br>Calculo|N|LpgBaseCalculoType|8.2|
|Alicuota|Alícuota|S|LpgAlicuotaType|3.4|
|nroCertificadoRetencion|Número de<br>Certificado<br>de Retención|N|LpgNroCertRetType|14|
|fechaCertificadoRetencion|Fecha del<br>Certificado<br>de Retención|N|date|--|
|importeCertificadoRetencion|Importe de<br>la retención|N|LpgImporte_17_2_Type|17.2|




![](images/WSLiquiGranos__manual-wslpg.pdf-0267-04.png)


<!-- Start of picture text -->
LpgArrPercepcionType :  Contiene el detalle de las percepciones informadas.<br>Campo / Grupo  Descripción  Obligatorio  Tipo  Longitud<br>Array de<br>retencionReturn  S  LpgRetencionReturnType --<br>percepciones<br><!-- End of picture text -->

**LpgPercepcionType:** Contiene información referente a una percepción. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0267-06.png)


|**Campo / Grupo **|**Descripción**|**Obligatorio**|**Tipo **|**Longitud**|
|---|---|---|---|---|
|descripcion|Descripción de<br>lapercepción.|S|String_50_Type|50|
|importeFinal|Importe final a<br>informar.|S|LpgImporte_17_2_Type|17.2|



267 

**LpgArrRetencionRespType:** Contiene el detalle de las retenciones informadas en la liquidación más el importe de la retención. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0268-01.png)


|**Campo / Grupo **|**Descripción**|**Obligatorio**|**Tipo **|**Longitud**|
|---|---|---|---|---|
|retencionReturn|Elemento que<br>incluye los datos<br>informados<br>como retención<br>más el total<br>calculado.|S|LpgRetencionReturnType|--|



**LpgRetencionReturnType:** Contiene información referente a una retención informada en la liquidación mas el importe total de la retención. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0268-04.png)


|**Campo / Grupo **|**Descripción**|**Obligatorio**|**Tipo **|**Longitud**|
|---|---|---|---|---|
|retencion|Detalle de la<br>retención.|S|LpgRetencionType|--|
|importeRetencion|Importe total de<br>la retención|S|LpgImporte_17_2_Type|17.2|



**LpgOpcionalType:** Contiene información referente a parámetros opcionales para ser utilizado en versiones posteriores. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0268-07.png)


|**Campo /**<br>**Grupo **|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|opcional|Array de<br>Opcionales.|S|LpgCodigoDescripcionType|--|



**<mark>LpgArrEventoType.</mark>** <mark>Contiene los posibles eventos a notificar al contribuyente.</mark> 

268 


![](images/WSLiquiGranos__manual-wslpg.pdf-0269-00.png)



![](images/WSLiquiGranos__manual-wslpg.pdf-0269-01.png)


<!-- Start of picture text -->
Campo  Descripción  Oblig Tipo  Long<br>Es un elemento<br>evento  del array de  N  LpgCodigoDescripcionType --<br>eventos.<br>LpgAjusteUnifBaseType.  Contiene información referente a los datos básicos de un ajuste<br>unificado.<br><!-- End of picture text -->


![](images/WSLiquiGranos__manual-wslpg.pdf-0269-02.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|ptoEmision|Punto de<br>emision|S|LpgPtoEmision|--|
|nroOrden|Nº de orden.<br>Junto con el<br>punto de<br>emisión<br>identifica de<br>forma única a<br>una solicitud de<br>COE. Para saber<br>cual es el<br>último orden<br>informado para<br>un punto de<br>emisión<br>consultar el<br>método<br>liquidacionUltim<br>oNroOrdenCons<br>ultar.|S|long|--|



269 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|coeAjustado|Número de coe<br>ajustado.<br>Identifica a la<br>liquidación que<br>se requiere<br>ajustar.|S|long|12|
|certificados|Es un elemento<br>de array de<br>certificados|N|LpgArrCertType|--|
|codLocalidad|Localidad donde<br>se emite el<br>documento|S|LpgCodLocProcedenciaType|--|
|codProv|Provincia donde<br>se emite el<br>documento|S|LpgCodProvProcedenciaType|--|
|fusion|Datos de<br>comprador o<br>vendedor según<br>liquidación a<br>ajustar en una<br>fusión.|N|LpgFusionType|--|



**<mark>LpgAjusteCreditoType.</mark>** <mark>Contiene información referente a los datos del ajuste de credito.</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0270-02.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
||Información||||
|certificados|de pesos por<br>certificado.|N|LpgArrCertPesoAjusteType|–|



270 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|diferenciaPesoNeto|Diferencia de<br>peso a ajustar<br>en menos<br>(crédito)<br>sobre la<br>liquidación<br>original|S|LpgDiferenciaPesoNetoType|--|
|diferneciaPrecioOperacion|Diferencia de<br>precio a<br>ajustar en<br>menos<br>(crédito)<br>sobre la<br>liquidación<br>original|S|LpgPrecioRefTnType|--|
|codGrado|Código de<br>grado final del<br>ajuste de<br>crédito|N|LpgGradoCodigoType|--|
|valGrado|Valor del<br>grado final<br>para fuera de<br>grado del<br>ajuste de<br>crédito|N|LpgGradoValorType|--|
|factor|Factor final<br>del ajuste de<br>crédito|N|LpgFactorEntType|--|
|diferenciaPrecioFleteTn|Diferencia del<br>precio del<br>flete por TN a<br>ajustar en<br>menos<br>(crédito)<br>sobre la<br>liquidación<br>original|S|LpgPrecioFleteTnType|--|
|datosAdicionales|Datos<br>adicionales|N|LpgDatosAdicionalesType|--|
|opcionales|Parámetros<br>opcionales<br>con el fin de<br>ser utilizado<br>en otras<br>versiones.|N|LpgOpcionalType|--|
|conceptoImporteIva0|Concepto del<br>importe a<br>ajustar con<br>alícuota de<br>IVA 0%|N|LpgConceptoImporteType|--|
|importeAjustarIva0|Importe a<br>ajustar con<br>alícuota de<br>IVA 0%|N|LpgImporte11_2Type|--|



271 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|conceptoImporteIva105|Concepto del<br>importe a<br>ajustar con<br>alícuota de<br>IVA 10,5%|N|LpgConceptoImporteType|--|
|importeAjustarIva105|Importe a<br>ajustar con<br>alícuota de<br>IVA 10,5%|N|LpgImporte11_2Type|--|
|conceptoImporteIva21|Concepto del<br>importe a<br>ajustar con<br>alícuota de<br>IVA 21%|N|LpgConceptoImporteType|--|
|importeAjustarIva21|Importe a<br>ajustar con<br>alícuota de<br>IVA 21%|N|LpgImporte11_2Type|--|
|deducciones|Detalle de las<br>Deducciones<br>ingresadas|N|LpgArrDeduccionType|--|
|retenciones|Detalle de las<br>Retenciones<br>ingresadas|N|LpgArrRetencionType|--|



###### **<mark>LpgAjusteDebitoType.</mark>** <mark>Contiene información referente a los datos del ajuste de debito</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0272-02.png)


272 

|**Campo **|**Descripción**<br>|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|certificados|Información de<br>pesos por<br>certificado.|N|LpgArrCertPesoAjusteType|–|
|diferenciaPesoNeto|Diferencia de<br>peso a ajustar<br>en menos<br>(crédito) sobre<br>la liquidación<br>original|S|LpgDiferenciaPesoNetoType|--|
|diferneciaPrecioOperacio<br>n|Diferencia de<br>precio a ajustar<br>en más (débito)<br>sobre la<br>liquidación<br>original|S|LpgPrecioRefTnType|--|
|codGrado|Código de grado<br>final del ajuste<br>de crédito|N|LpgGradoCodigoType|--|
|valGrado|Valor del grado<br>final para fuera<br>de grado del<br>ajuste de débito|N|LpgGradoValorType|--|
|factor|Factor final del<br>ajuste de débito|N|LpgFactorEntType|--|
|diferenciaPrecioFleteTn|Diferencia del<br>precio del flete<br>por TN a ajustar<br>en más (dedito)<br>sobre la<br>liquidación<br>original|S|LpgPrecioFleteTnType|--|
|datosAdicionales|Datos<br>adicionales|N|LpgDatosAdicionalesType|--|
|opcionales|Parámetros<br>opcionales con<br>el fin de ser<br>utilizado en<br>otras versiones.|N|LpgOpcionalType|--|
|conceptoImporteIva0|Concepto del<br>importe a<br>ajustar con<br>alicuota de IVA<br>0%|N|LpgConceptoImporteType|--|
|importeAjustarIva0|Importe a<br>ajustar con<br>alicuota de IVA<br>0%|N|LpgImporte11_2Type|--|
|conceptoImporteIva105|Concepto del<br>importe a<br>ajustar con<br>alicuota de IVA<br>10,5%|N|LpgConceptoImporteType|--|
|importeAjustarIva105|Importe a<br>ajustar con<br>alicuota de IVA<br>10,5%|N|LpgImporte11_2Type|--|



273 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|conceptoImporteIva21|Concepto del<br>importe a<br>ajustar con<br>alicuota de IVA<br>21%|N|LpgConceptoImporteType|--|
|importeAjustarIva21|Importe a<br>ajustar con<br>alicuota de IVA<br>21%|N|LpgImporte11_2Type|--|
|deducciones|Detalle de las<br>Deducciones<br>ingresadas|N|LpgArrDeduccionType|--|
|retenciones|Detalle de las<br>Retenciones<br>ingresadas|N|LpgArrRetencionType|--|



**LpgAjusteContratoBaseType.** Contiene información basica referente a los datos del ajuste por contrato 


![](images/WSLiquiGranos__manual-wslpg.pdf-0274-02.png)



![](images/WSLiquiGranos__manual-wslpg.pdf-0274-03.png)


<!-- Start of picture text -->
Campo  Descripción  Oblig Tipo  Long<br>ptoEmision  Punto de emision  S  LpgPtoEmision --<br><!-- End of picture text -->

274 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|nroOrden|Nº de orden.<br>Junto con el<br>punto de emisión<br>identifica de<br>forma única a<br>una solicitud de<br>COE. Para saber<br>cual es el último<br>orden informado<br>para un punto de<br>emisión consultar<br>el método<br>liquidacionUltimo<br>NroOrdenConsult<br>ar.|S|long|--|
|nroContrato|Numero de<br>contrato ajustado|S|LpgNumeroContratoType|15|
|certificados|Es un elemento<br>de array de<br>certificados|N|LpgArrCertType|--|
|actividad|Actividad del<br>emisor|S|LpgActividadType|--|
|codGrano|Codigo del grano<br>con el que se<br>registro el<br>|S|LpgCodigoGranoType|--|
||contrato||||
|cuitVendedor|Cuit del vendedor|S|LpgCuitType|--|
|cuitCorredor|Cuit del corredor|N|LpgCuitType|--|
|cuitComprador|Cuit del<br>comprador|S|LpgCuitType|--|
|precioRefTn|Precio de<br>referencia del<br>contrato|S|LpgPrecioRefTnType|--|
|codGradoEnt|Codigo del grado<br>entregado|S|LpgGradoCodigoType|--|
|valGradoEnt|Valor del grado<br>entregado|S|LpgGradoValorType|--|
|precioFleteTn|Precio del flete<br>por TN|S|LpgPrecioFleteTnType|--|
|codPuerto|Codigo depuerto|S|LpgCodPuertoType|--|
|descPuertoLocalidad|Localidad de<br>entrega según<br>contrato cuando<br>se selección<br>puerto 14 – Otros|N|LpgDesPuertoLocalidadType|--|
|codLocalidad|Localidad donde<br>se emite el<br>documento|S|LpgCodLocProcedenciaType|--|
|codProv|Provincia donde<br>se emite el<br>documento|S|LpgCodProvProcedenciaType|--|



**LpgAjustePorImporteType.** Contiene información referente a los datos de ajuste por importe. 

275 


![](images/WSLiquiGranos__manual-wslpg.pdf-0276-00.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|certificados|Pesos por<br>certificado.|N|LpgArrCertPesoAjusteType|--|
|datosAdicionales|Datos<br>adicionales|N|LpgDatosAdicionalesType|--|
|opcionales|Parámetros<br>opcionales con<br>el fin de ser<br>utilizado en<br>otras versiones.|N|LpgOpcionalType|--|
|conceptoImporteIva0|Concepto del<br>importe a<br>ajustar con<br>alicuota de IVA<br>0%|N|LpgConceptoImporteType|--|
|importeAjustarIva0|Importe a<br>ajustar con<br>alicuota de IVA<br>0%|N|LpgImporte11_2Type|--|
|conceptoImporteIva1<br>05|Concepto del<br>importe a<br>ajustar con<br>alicuota de IVA<br>10,5%|N|LpgConceptoImporteType|--|
|importeAjustarIva105|Importe a<br>ajustar con<br>alicuota de IVA<br>10,5%|N|LpgImporte11_2Type|--|
|conceptoImporteIva2<br>1|Concepto del<br>importe a<br>ajustar con<br>alicuota de IVA<br>21%|N|LpgConceptoImporteType|--|
|importeAjustarIva21|Importe a<br>ajustar con<br>alicuota de IVA<br>21%|N|LpgImporte11_2Type|--|



276 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|deducciones|Detalle de las<br>Deducciones<br>ingresadas|N|LpgArrDeduccionType|--|
|retenciones|Detalle de las<br>Retenciones<br>ingresadas|N|LpgArrRetencionType|--|



**LpgAjusteUnificadoRespType.** Contiene información referente a los datos del ajuste de unificado recibido 


![](images/WSLiquiGranos__manual-wslpg.pdf-0277-02.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|ptoEmision|Punto de emisión de<br>la solicitud.|S|LpgPtoEmision|4|
|nroOrden|Nº de orden<br>correspondiente al<br>envío de la<br>liquidación.|S|long|18|
|nroContrato|Nro de contrato<br>ajustado|N|LpgNumeroContratoType|15|
|coeAjustado|Código de Operación<br>Electrónico Ajustado.<br>Corresponde al<br>código de la<br>operación a la cual se<br>le realiza el ajuste.|N|long|12|
|codTipoOperacion|Código del Tipo de<br>Operación|S|LpgCodTipoOperacionType|2|
|ajusteCredito|Detalle del ajuste de<br>credito enviado|S|LpgAjusteCreditoRespType|--|
|ajusteDebito|Detalle del ajuste de<br>debito enviado|S|LpgAjusteDebitoRespType|--|
|totalesUnificados|Detalle de los totales<br>unificados del ajuste|S|LpgTotalesUnificadosType|--|
|coe|Código de Operación<br>Electrónico.|N|long|12|



277 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|estado|Estado de la<br>liquidación. Valores<br>posibles:<br>AC: Activa<br>AN: Anulada|N|string|2|



**LpgAjusteCreditoRespType.** Contiene información referente a los datos del ajuste de credito recibido. 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|nroOpComercial|Numero de operador<br>comercial|N|LpgNroOpComercialType|4|
|fechaLiquidacion|Fecha de liquidación|N|date|--|
|precioOperacion|Precio de la<br>operación|N|LpgImporte_17_3_Type|17.3|
|subTotal|Subtotal del ajuste|N|LpgImporte_17_2_Type|17.2|
|importeIva|Importe IVA|N|LpgImporte_17_2_Type|17.2|
|operacionConIva|Total de la operación<br>con IVA|N|LpgImporte_17_2_Type|17.2|
|totalPesoNeto|Cantidad de kilos<br>ajustados|N|LpgTotalPesoNetoType|8|
|importes|Detalle de importes<br>ajustados<br>discriminados por<br>alicuota|N|LpgArrImportesType|--|
|deducciones|Detalle de<br>deducciones<br>informadas|N|LpgArrDeduccionesRespTyp<br>e|--|
|totalDeducciones|Importe total<br>deducciones|N|LpgImporte_17_2_Type|17.2|
|retenciones|Detalle de<br>retenciones<br>informadas|N|LpgArrRetencionesRespTyp<br>e|--|
|totalRetenciones|Importe total<br>retenciones|N|LpgImporte_17_2_Type|17.2|
|totalRetencionesAfip|Importe total<br>retenciones afip|N|LpgImporte_17_2_Type|17.2|
|totalOtrasRetencion<br>es|Importe total otras<br>retenciones|N|LpgImporte_17_2_Type|17.2|
|totalNetoAPagar|Importe neto apagar|N|LpgImporte_17_2_Type|17.2|
|totalIvaRg4310_18|Importe IVA<br>RG4310/2018|N|LpgImporte_17_2_Type|17.2|
|totalPagoSegunCon<br>dicion|Importe de Pago<br>según condiciones|N|LpgImporte_17_2_Type|17.2|



###### **LpgAjusteDebitoRespType.** Contiene información referente a los datos del ajuste de credito recibido. 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|nroOpComercial|Numero de operador<br>comercial|N|LpgNroOpComercialType|4|
|fechaLiquidacion|Fecha de liquidación|N|date|--|
|precioOperacion|Precio de la<br>operación|N|LpgImporte_17_3_Type|17.3|
|subTotal|Subtotal del ajuste|N|LpgImporte_17_2_Type|17.2|



278 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|importeIva|Importe IVA|N|LpgImporte_17_2_Type|17.2|
|operacionConIva|Total de la operación<br>con IVA|N|LpgImporte_17_2_Type|17.2|
|totalPesoNeto|Cantidad de kilos<br>ajustados|N|LpgTotalPesoNetoType|8|
|importes|Detalle de importes<br>ajustados<br>discriminados por<br>alicuota|N|LpgArrImportesType|--|
|deducciones|Detalle de<br>deducciones<br>informadas|N|LpgArrDeduccionesRespTyp<br>e|--|
|totalDeducciones|Importe total<br>deducciones|N|LpgImporte_17_2_Type|17.2|
|retenciones|Detalle de<br>retenciones<br>informadas|N|LpgArrRetencionesRespTyp<br>e|--|
|totalRetenciones|Importe total<br>retenciones|N|LpgImporte_17_2_Type|17.2|
|totalRetencionesAfip|Importe total<br>retenciones afip|N|LpgImporte_17_2_Type|17.2|
|totalOtrasRetencion<br>es|Importe total otras<br>retenciones|N|LpgImporte_17_2_Type|17.2|
|totalNetoAPagar|Importe neto apagar|N|LpgImporte_17_2_Type|17.2|
|totalIvaRg4310_18|Importe IVA<br>RG4310/2018|N|LpgImporte_17_2_Type|17.2|
|totalPagoSegunCon<br>dicion|Importe de Pago<br>según condiciones|N|LpgImporte_17_2_Type|17.2|



**LpgArrImportesType.** Contiene información referente a los importes subtotales y sus correspondientes importes de IVA ajustados. 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|importe|Importe ajustado|S|LpgImporte_17_2_Type|17.2|
|cocepto|Concepto del importe<br>ajustado|S|LpgConceptoImporteType|11.2|
|alicuota|Alícuota|S|LpgAlicuotaType|3.4|
||Importe de IVA||||
|ivaCalculado|calculado según la<br>alicuota inforamda|S|LpgImporte_17_2_Type|17.2|



**LpgTotalesUnificadosType.** Contiene información referente a los totales resultantes del ajuste. 

279 


![](images/WSLiquiGranos__manual-wslpg.pdf-0280-00.png)


|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|subTotalDebCred|Subtotal. Es el<br>Subtotal del Ajuste<br>de Débito menos el<br>Subtotal del Ajuste<br>de Crédito|S|LpgImporte_11_2LibreType|11.2|
|totalBaseDeduccion<br>es|Total Deducciones.<br>Es la Sumatoria de<br>las bases de cálculo<br>de las deducciones<br>de débito menos la<br>sumatoria de las<br>bases de cálculo<br>deducciones Crédito|S|LpgImporte_11_2LibreType|11.2|
|subTotalGeneral|Subtotal General del<br>ajuste.  Es el<br>subtotal menos el<br>total de las<br>deducciones sin<br>IVA.|S|LpgImporte_11_2LibreType|11.2|
|ivaDeducciones|IVA de las<br>Deducciones. Es la<br>Sumatoria del IVA<br>de las deducciones<br>del ajuste de Debito<br>menos Sumatoria<br>del IVA de las<br>deducciones del<br>ajuste de Crédito|S|LpgImporte_11_2LibreType|11.2|



280 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|iva105|Importe total IVA<br>10.5 %.  Es la<br>Sumatoria de los<br>importes de IVA al<br>10.5% del ajuste de<br>débito menos<br>sumatoria de los<br>importes de IVA al<br>10.5% del ajuste de<br>crédito, solamente<br>cuando la alícuota<br>es al 10.5 %|S|LpgImporte_11_2LibreType|11.2|
|iva21|Importe total IVA<br>21 %.  Es la<br>Sumatoria de los<br>importes de IVA al<br>21% del ajuste de<br>débito menos<br>sumatoria de los<br>importes de IVA al<br>21% del ajuste de<br>crédito, solamente<br>cuando la alícuota<br>es al 21%.|S|LpgImporte_11_2LibreType|11.2|
|retencionesGananci<br>as|Impote total<br>retenciones de<br>Ganancias.  Es el<br>importe de las<br>retenciones de<br>Ganancias del<br>ajuste de  débito<br>menos el importe<br>de las retenciones<br>de Ganancias del<br>ajuste de crédito.|S|LpgImporte_11_2LibreType|11.2|
|retencionesIVA|Impote total<br>retenciones de IVA.<br>Es el Importe de las<br>retenciones de IVA<br>del ajuste de débito<br>menos el importe<br>de las retenciones<br>de IVA del ajuste de<br>crédito.|S|LpgImporte_11_2LibreType|11.2|



281 

|**Campo **|**Descripción**|**Oblig**|**Tipo **|**Long**|
|---|---|---|---|---|
|importeOtrasRetenc<br>iones|Importe total<br>retenciones que no<br>sean del tipo IVA ni<br>Ganancias.  Es el<br>importe de las<br>retenciones (que no<br>sean de IVA ni de<br>Ganancias) del<br>ajuste de  débito<br>menos el importe<br>de las retenciones<br>(que no sean de IVA<br>ni de Ganancias) del<br>ajuste de crédito.|S|LpgImporte_11_2LibreType|11.2|
|importeNeto|Importe neto total<br>del ajuste.  es el<br>Subtotal General<br>más IVA 10.5%<br>más IVA 21%<br>menos IVA de las<br>Deducciones menos<br>Retención de<br>Ganancias menos<br>Retención de IVA<br>menos Otras<br>Retenciones.|S|LpgImporte_11_2LibreType|11.2|
|ivaRG4310_18|Importe total iva<br>RG4310/2018. Es el<br>importe de IVA<br>10.5% más el<br>importe de IVA 21%<br>menos el importe<br>de Retención de<br>IVA. Si el tipo de<br>operación es<br>consignación,  es<br>igual al importe de<br>IVA menos el<br>importe de IVA de<br>las deducciones<br>(solo para aquellas<br>deducciones que<br>tengan la misma<br>alícuota que la<br>operación principal)<br>menos el importe<br>de la Retención IVA.|S|LpgImporte_11_2LibreType|11.2|
|pagoSCondicion|Importe total, pago<br>según condicion del<br>ajuste.  Es el pago<br>según condiciones<br>del ajuste de débito<br>menos el pago<br>según condiciones<br>del ajuste de crédito|S|LpgImporte_11_2LibreType|11.2|



282 

###### **LsgLiqBaseType:** Contiene información referente para la autorización de una liquidación secundaria. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0283-01.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|ptoEmision|Punto de emisión.|S|LpgPtomision|4|
|nroOrden|Número de orden.|S|long|18|
|numeroContrato|Número de contrato.|N|LpgNumeroContratoTy<br>pe|15|
|cuitComprador|CUIT del comprador.|S|LpgCuitType|11|
|nroIngBrutoComprad|Número de Ingresos|S|LpgIbType|15|



283 

|or|Brutos del<br>comprador.||||
|---|---|---|---|---|
|codPuerto|Código de puerto.|S|LpgCodPuertoType|4|
|desPuertoLocalidad|Descripción puerto<br>localidad.|N|LpgDesPuertoLocalidad<br>Type|240|
|codGrano|Código de grano.|S|LpgCodigoGranoType|1|
|cantidadTn|Cantidad en<br>toneladas.|S|Numero_8_3_Type|8.3|
|cuitVendedor|CUIT del vendedor.|S|LpgCuitType|11|
|nroActVendedor|Número de actividad<br>vendedor.|S|LpgActividadType|5|
|nroIngBrutoVendedor|<sup>Número de Ingresos</sup><br>Brutos del vendedor.|S|LpgIbType|15|
|actuaCorredor|Actúa corredor.|N|LpgSiNoType|1|
|liquidaCorredor|Líquida corredor.|S|LpgSiNoType|1|
|cuitCorredor|CUIT del corredor.|N|LpgCuitType|11|
|nroIngBrutoCorredor|Número de Ingresos<br>Brutos del corredor.|N|LpgIbType|15|
|fechaPrecioOperacion|Fecha precio<br>operación|S|date|--|
|precioRefTn|Precio referencia<br>tonelada.|S|LpgPrecioRefTnType|5.3|
|precioOperacion|Precio de operación.|S|Numero_9_3_Type|9.3|
|alicIvaOperacion|Alicuota IVA<br>operación.|N|LpgAlicuotaType|3.4|
|campaniaPPal|Campaña principal.|S|LpgCampaniaType|4|
|codLocalidad|Código de localidad.|S|LpgCodLocProcedencia<br>Type|6|
|codProvincia|Código de provincia.|S|LpgCodProvProcedenci<br>aType|2|
|deduccion|Deducciones.|N|LsgDeduccionType|--|
|percepcion|Percepciones.|N|LsgPercepcionType|--|
|opcionales|Opcionales.|N|LpgArrOpcionalType|--|
|datosAdicionales|Datos adicionales.|N|LpgDatosAdicionalesTy<br>pe|400|



**LsgAutorizacionRespType:** Contiene información referente a la autorización de una liquidación secundaria. 

284 


![](images/WSLiquiGranos__manual-wslpg.pdf-0285-00.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|ptoEmision|Punto de emisión.|S|LpgPtoEmision|4|
|nroOrden|Número de orden.|S|long|18|
|fechaLiquidacion|Fecha de liquidación.|N|date|--|
|subTotal|Subtotal.|N|LpgImporte_17_2_Typ<br>e|17.2|
|importeIva|Importe IVA.|N|LpgImporte_17_2_Typ<br>e|17.2|
|operacionConIva|Importe operación<br>con IVA.|N|LpgImporte_17_2_Typ<br>e|17.2|
|coe|COE.|N|long|12|
|totalDeducciones|Total deducciones.|N|LpgImporte_17_2_Typ<br>e|17.2|
|totalPercepciones|Total percepciones|N|LpgImporte_17_2_Typ<br>e|17.2|



285 

###### **<mark>LsgBaseType:</mark>** <mark>Contiene información referente a la liquidación secundaria.</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0286-01.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|ptoEmision|Punto de emisión.|S|LpgPtoEmision|4|
|nroOrden|Número de orden.|S|long|18|
|cuitComprador|CUIT del comprador.|S|LpgCuitType|11|
|nroIngBrutoComprador|<sup>Número de Ingresos</sup><br>Brutos del|S|LpgIbType|15|



286 

||comprador.||||
|---|---|---|---|---|
|cuitVendedor|CUIT del vendedor.|S|LpgCuitType|11|
|nroActVendedor|Número de actividad<br>del vendedor.|S|LpgActividadType|5|
|nroIngBrutoVendedor|Número de Ingresos<br>Brutos del vendedor.|S|LpgIbType|15|
|actuaCorredor|Actúa corredor.|N|LpgSiNoType|1|
|liquidaCorredor|Liquida corredor.|S|LpgSiNoType|1|
|cuitCorredor|CUIT del corredor.|N|LpgCuitType|11|
|nroIngBrutoCorredor|Número de Ingresos<br>Brutos del corredor.|N|LpgIbType|15|
|codigoGrano|Código de grano.|S|LpgCodigoGranoType|3|
|pesoNetoEnTn|Peso neto en<br>Toneladas.|S|Numero_8_3_Type|4|
|campania|Campaña|S|LpgCampaniaType|4|
|fechaPrecioOperacion|Fecha precio<br>operación.|S|date|--|
|codPuerto|Código de puerto.|S|LpgCodPuertoType|4|
|descripcionPuertoLocal<br>idad|Descripción puerto<br>localidad.|N|LpgDesPuertoLocalid<br>adType|6|
|otraLocalidad|Otra localidad.|N|string|--|
|precioReferenciaTn|Precio de referencia<br>tonelada.|S|LpgPrecioRefTnType|5.3|
|precioOperacionTn|Precio operación<br>tonelada.|S|LpgPrecioRefTnType|5.3|
|alicuotaIvaOperacion|Alicuota IVA<br>operación.|S|LpgAlicuotaType|3.4|
|deduccion|Detalle de<br>deducciones.|N|LsgDeduccionType|--|
|percepcion|Detalle de<br>percepciones.|N|LsgPercepcionType|--|
|codProvinciaOperacion|Código de provincia<br>de operación.|S|LpgCodProvProceden<br>ciaType|2|
|codLocalidadOperacion|Código de localidad<br>de operación.|S|LpgCodLocProcedenc<br>iaType|6|
|localidadEmision|Localidad de emisión.|S|string|--|
|nroContrato|Número de contrato.|N|LpgNumeroContratoT<br>ype|15|
|facturaPapel|Datos de factura<br>papel.|N|LsgFacturaPapelBase<br>Type|--|
|estado|N||string|2|
|datosAdicionales|Datos adicionales.|N|LpgDatosAdicionales<br>Type|400|



287 

**<mark>LsgLiquidacionesType:</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0288-01.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|liquidacion|Liquidación.|N|LsgBaseType|--|



288 

|autorizacion|Autorización.|N|LsgResp2Type|--|
|---|---|---|---|---|
|ajuste|Ajuste.|N|LsgAjusteBaseRespT<br>ype|--|



###### **<mark>LsgAjusteBaseRespType:</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0289-02.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|tipoAjuste|Tipo de ajuste.|N|LpgTipoAjusteType||
|req|Datos de ajuste.|S|LsgAjusteBaseReqTy<br>pe|--|
|coeAjustado|COE ajustado.|N|long|12|
|totalesUnificados|Totales unificados.|N|LsgTotalesUnificados<br>Type||
|estado|Estado.|N|string|2|



###### **<mark>LsgAjusteBaseReqType</mark>** <mark>:</mark> 

289 


![](images/WSLiquiGranos__manual-wslpg.pdf-0290-00.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|conceptoIva0|Concepto IVA 0.|N|LpgConceptoImporteType|11.2|
|importeAjustar0|Importe a ajustar 0.|N|LpgImporte11_2Type|11.2|
|conceptoIva10|Concepto IVA 10.|N|LpgConceptoImporteType|11.2|
|importeAjustar10|Importe a ajustar<br>10.|N|LpgImporte11_2Type|11.2|
|conceptoIva21|Concepto IVA 21.|N|LpgConceptoImporteType|11.2|
|importeAjustar21|Importe a ajustar<br>21.|N|LpgImporte11_2Type|11.2|
|percepcion|Percepciones|N|LsgPercepcionType|–|
|datosAdicionales|Datos adicionales.|N|LpgDatosAdicionalesType|400|



###### **<mark>LsgResp2Type:</mark>** <mark>Autorización.</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0290-03.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|ptoEmision|Punto de emisión.|S|LpgPtoEmision|4|
|nroOrden|Número de orden.|S|long|18|
|fechaLiquidacion|Fecha de liquidación.|N|date|--|
|precioOperacion|Precio de operación.|N|LpgImporte_17_3_Type|17.3|
|subtotal|Subtotal.|N|LpgImporte_17_3_Type|17.3|



290 

|importeIva|Importe IVA.|N|LpgImporte_17_3_Type|17.3|
|---|---|---|---|---|
|operacionConIva|Importe de operacón<br>con IVA.|N|LpgImporte_17_3_Type|17.3|
|coe|COE.|N|long|12|
|coeAjustado|COE ajustado.|N|long|12|
|datosAdicionales|Datos adicionales.|N|LpgDatosAdicionalesType|400|



###### **<mark>LsgDeduccionType</mark>** <mark>: Información para percepciones en liquidación secundaria.</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0291-02.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|detalleAclaratoria|Número de Código<br>de Trazabilidad de<br>Grano.|S|String_50_Type|8.0|
|baseCalculo|Número de carta de<br>porte|S|Numero_8_2_Type|9|
|alicuota|Alicuota.|S|LpgAlicuotaType|3.4|



###### **<mark>LsgPercepcionType</mark>** <mark>: Información para percepciones en liquidación secundaria.</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0291-05.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|detalleAclaratoria|Número de Código<br>de Trazabilidad de<br>Grano.|S|String_50_Type|8.0|
|baseCalculo|Número de carta de<br>porte|S|Numero_8_2_Type|9|
|alicuota|Alicuota.|S|LpgAlicuotaType|3.4|



291 

###### **<mark>CgCTGType:</mark>** <mark>Información sobre el código de trazabilidad de granos.</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0292-01.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|nroCTG|Número de Código<br>de Trazabilidad de<br>Grano.|S|Numero_12_0_Type|12.0|
|nroCartaDePorte|Número de carta de<br>porte|S|Numero_13_0_Type|13.0|
|pesoNetoConfirmadoDe<br>finitivo|Peso neto (kg)<br>confirmado<br>definitivo|S|NumeroZ_8_2_Type|8.2|
|porcentajeSecadoHum<br>edad|Porcentaje de<br>secado de<br>humedad.|S|LpgPorcentajeType|3.2|
|importeSecado|Importe de secado.|S|NumeroZ_8_2_Type|8.2|
|pesoNetoMermaSecado|Peso neto merma<br>secado.|S|NumeroZ_8_2_Type|8.2|
|tarifaSecado|Tarifa de secado.|S|NumeroZ_8_2_Type|8.2|
|importeZarandeo|Importe de<br>zarandeo.|S|NumeroZ_8_2_Type|8.2|
|pesoNetoMermaZarand<br>eo|Peso neto (kg)<br>merma zarandeo.|S|NumeroZ_8_2_Type|8|
|tarifaZarandeo|Tarifa de zarandeo.|S|NumeroZ_8_2_Type|8.2|



###### **<mark>CgDetalleMuestraAnalisisType:</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0292-04.png)


292 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|descripcionRubro|Descripción del<br>rubro.|S|String_400_Type|400|
|tipoRubro|Tipo de rubro.|S|CgTipoRubroType|3.2|
|porcentaje|Porcentaje<br>(bonificacion o<br>rebaja según tipo<br>de rubro)|S|LpgPorcentajeType|3.2|
|valor|Valor del<br>coeficiente<br>(bonificacion o<br>rebaja según tipo<br>de rubro)|S|NumeroZ_3_2_Type|3.2|



###### **<mark>CgCertificadoDepositoType:</mark>** <mark>Información sobre el certificado de depósito.</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0293-02.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|coeCertificadoDeposito|CEE del<br>certificado de<br>depósito.|S|long|12|
|pesoNeto|Peso neto.|S|LpgPesoNetoType|8|



###### **<mark>CgCartaDePorteType</mark>** <mark>:</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0293-05.png)


|**Campo**<br>campania|**Descripción**<br>Campaña|**Obligatorio**<br>S|**Tipo**<br>long|**Longitud**<br>12|
|---|---|---|---|---|



293 

|nroPlanta|Número de planta.|S|Numero_6_0_Type|6|
|---|---|---|---|---|
|nroCtg|Número de CTG.|S|Numero_12_0_Type|12|
|tipoCtg|Tipo de CTG.|S|CgTipoCTGType|2|
|nroCartaPorte|Número de carta<br>porte.|S|string|--|
|kilosConfirmados|Kilos confirmados.|S|LpgPesoNetoType|8|
|fechaConfirmacionCtg|Fecha confirmación<br>CTG.|S|date|--|
|codGrano|Código de grano.|S|LpgCodigoGranoType|3|
|cuitRemitenteComercial|CUIT remitente<br>comercial.|N|LpgCuitType|11|
|cuitLiquida|CUIT liquida.|S|LpgCuitType|11|
|cuitCertifica|CUIT certifica.|S|LpgCuitType|11|



###### **<mark>CgCertificadoType</mark>** <mark>:</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0294-02.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|coe|Número de COE.|S|long||
|tipoCertificado|Tipo de certificado<br>(Retiro/Transferencia)|<br>S|CgTipoCertificadoTyp<br>e|1|
|campania|Campaña|S|long|12|
|cuitDepositante|CUIT depositante.|S|LpgCuitType|11|
|cuitDepositario|CUIT depositario.|S|LpgCuitType|11|
|nroPlanta|Número de planta.|S|Numero_6_0_Type|6|
|kilosDisponibles|Kilos confirmados.|S|LpgPesoNetoType|8|
|codGrano|Código de grano.|S|LpgCodigoGranoType|3|



294 

###### **<mark>CgAutorizacionType</mark>** <mark>:</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0295-01.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|ptoEmision|Punto de emisión.|S|LpgPtoEmision|4|
|nroOrden|Número de orden.|S|long|18|
|coe|Código de operación<br>electrónico.|S|long|12|
|estado|Estado.|S|LpgEstadoCertificadoTyp<br>e|2|
|fechaCertific<br>acion|Fecha de certificación.|S|date|--|
|pesosResum<br>en|Resumen de pesos de la<br>certificación (si tipo<br>certificación P)|N|CgPesosResumenType|8|
|serviciosResu<br>men|Resumen de servicios de<br>la certificación (si tipo<br>certificación P)|N|CgServiciosResumenTyp<br>e||
|planta|Detalles de planta.|N|CgPlantaType||



295 

###### **<mark>CgCabeceraAutorizarType</mark>** <mark>:</mark> 

Posee  datos  en  común  para  todos  los  tipos  de  certificación  electrónica  de  granos  (ver <u>CgTipoCertificadoType).</u> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0296-02.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|tipoCertificado|Tipo de certificación.|S|CgTipoCertificadoTyp<br>e|1|
|ptoEmision|Punto de emisión de<br>la solicitud.|S|LpgPtoEmision|4|
|nroOrden|Número de orden.|S|long|18|
|nroIngBrutoDepositario|Número de Ingresos<br>Brutos del<br>depositario.|S|LpgIbType|15|
|titularGrano|Titular del grano.|S|CgTipoTitularGranoT<br>ype|1|
|cuitDepositante|CUIT del depositante.|N(Obligatorio<br>si<br>titularGranoes<br>T)|LpgCuitType|11|
|nroIngBrutoDepositante|Número de Ingresos<br>Brutos del<br>depositante.|N(Obligatorio<br>si<br>titularGranoes<br>T)|LpgIbType|15|
|codGrano|Código de grano.|S|LpgCodigoGranoType|3|
|campania|Campaña.|S|LpgCampaniaType|4|
|cuitCorredor|CUIT corredor.|N|LpgCuit0Type|1/11|
|datosAdicionales|Datos adicionales|N|LpgDatosAdicionales<br>Type|400|



296 

###### **<mark>CgAutorizarPrimariaType</mark>** <mark>:</mark> 

Posee datos particulares si es un certificado de tipo P (Primaria). 


![](images/WSLiquiGranos__manual-wslpg.pdf-0297-02.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|nroActDepositario|Número de actividad<br>del depositario.|S|LpgActividadType|--|
|ctg|Código de<br>Trazabilidad de<br>Granos|N|CgCTGType|--|
|descripcionTipoGrano|<sup>Descripción del tipo</sup><br>de grano.|S|String_20_Type|20|
|montoAlmacenaje|Monto almacenaje.|S|NumeroZ_8_2_Type|8.2|
|montoAcarreo|Monto acarreo.|S|NumeroZ_8_2_Type|8.2|
|montoGastosGenerales|<sup>Monto gastos</sup><br>generales|S|NumeroZ_8_2_Type|8.2|
|montoZarandeo|Monto zarandeo.|S|NumeroZ_8_2_Type|8.2|
|porcentajeSecadoDe|Porcenta secado de.|S|LpgPorcentajeType|3.2|
|porcentajeSecadoA|Porcentaje secado a.|S|LpgPorcentajeType|3.2|
|montoSecado|Monto secado.|S|NumeroZ_8_2_Type|8.2|
|montoPorCadaPuntoEx<br>ceso|Monto por cada<br>punto de exceso.|S|NumeroZ_8_2_Type|8.2|
|montoOtros|Monto otros.|S|NumeroZ_8_2_Type|8.2|
|calidad|Datos de calidad.|N|CgCalidadType||



297 

|pesoNetoMermaVolatil|<sup>Peso neto en kg de</sup><br>merma volatil.|S|NumeroZ_8_2_Type|8.2|
|---|---|---|---|---|
|serviciosFormaDePago|Forma de pago|N (obligatorio<br>si titularGrano<br>es T)|String_20_Type|20|
|serviciosOtros|Monto servicios<br>otros.|N (obligatorio<br>si titularGrano<br>es T)|NumeroZ_8_2_Type|8.2|
|serviciosConceptosNoG<br>ravados|Monto servicios<br>conceptos no<br>gravados.|N (obligatorio<br>si titularGrano<br>es T)|NumeroZ_8_2_Type|8.2|
|serviciosPercepcionesI<br>VA|Monto servicios<br>percepciones IVA.|N (obligatorio<br>si titularGrano<br>es T)|NumeroZ_8_2_Type|8.2|
|serviciosOtrasPercepci<br>ones|Monto servicios otras<br>percepciones.|N (obligatorio<br>si titularGrano<br>es T)|NumeroZ_8_2_Type|8.2|



###### **NOTA** : 

- Los siguientes campos son datos informativos de las condiciones de certificación cada 100Kgs y no están incluidos en el cálculo: 

   - montoAlmacenaje 

   - montoAcarreo 

   - montoGastosGenerales 

   - montoZarandeo 

   - montoSecado 

   - montoPorCadaPuntoExceso 

   - montoOtros 

- Excepto Secado y Zarandeo que se pueden informar por cada CTG, el resto de los servicios   se pueden    informar    sumarizados    en    el    campo    “serviciosOtros”. El cálculo es: 

      - _Total_ =(∑ _importes Secado_ )+(∑ _importes Zarandeo_ )+ _serviciosOtros_ 

###### **<mark>CgAutorizarRetiroTransferenciaType</mark>** <mark>:</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0298-13.png)


Posee datos particulares si es un certificado de tipo R (retiro) o T (transferencia). 

|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|certificadoDeposito|Certificado de<br>depósito.|S|CgCertificadoDeposit<br>oType|--|



298 

|nroActiDepositario|Número de actividad<br>del depositario.|S|LpgActividadType|5|
|---|---|---|---|---|
|cuitReceptor|Cuit del receptor de<br>granos.|N (sólo si<br>modoCertific<br>acion es T)|LpgCuitType|11|
|nroCartaPorteAUtilizar|Número de la carta<br>de porte a utilizar.|N|Numero_9_0_Type|9|
|descripcionCausaJudicia<br>l|Descripción de la<br>causa judicial. Sólo<br>se informa para<br>transferencia.|N|String_400_Type|400|
|nroCTG|Número de CTG a<br>Utilizar|N|Numero_12_0_Type|12|



###### **<mark>CgAutorizarPreexistenteType</mark>** <mark>:</mark> 

Posee datos particulares si es un certificado de tipo E (preexistente). 


![](images/WSLiquiGranos__manual-wslpg.pdf-0299-03.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|nroPlanta|Número de planta. Es<br>válida cualquier<br>planta autorizada<br>(propia o de tercero).|S|Numero_6_0_Type|6|
|tipoCertificadoDeposito<br>Preexistente|Tipo de certificado de<br>depósito<br>preexistente.|S|Numero_1_0_Type|1|
|nroCertificadoDepositoP<br>reexistente|Número de<br>certificado de<br>depósito<br>preexistente.|S|Numero_12_0_Type|12|
|ceeCertificadoDepositoP<br>reexistente|CEE de certificado de<br>depósito<br>preexistente.|S|Numero_14_0_Type|14|
|fechaEmisionCertificado<br>DepositoPreexistente|Fecha de emisión del<br>certificado de<br>depósito<br>preexistente.|S|date|--|
|pesoNeto|Peso neto.|S|LpgPesoNetoType|8|



299 

**<mark>CgPesosResumenType</mark>** <mark>:</mark> 

300 

###### Información de pesos (kg) de uncertificado de tipo P. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0301-01.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|pesoBrutoCertificado|Peso bruto.|S|NumeroZ_8_2_Type|8.2|
|pesoMermaVolatil|Peso merma<br>volátil.Peso merma<br>volátil.|S|NumeroZ_8_2_Type|8.2|
|pesoMermaSecado|Peso merma secado.|S|NumeroZ_8_2_Type|8.2|
|pesoMermaZarandeoPe<br>so merma volátil.|Peso merma<br>zarandeo.|S|NumeroZ_8_2_Type|8.2|
|pesoNetoCertificado|Peso neto total del<br>certificado.|S|NumeroZ_8_2_Type|8.2|



**<mark>CgServiciosResumenType</mark>** <mark>:</mark> Información de servicios de uncertificado de tipo P. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0301-04.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|servicioSecado|Servicio secado.|S|NumeroZ_8_2_Type|8.2|
|servicioZarandeo|Servicio zarandeo.|S|NumeroZ_8_2_Type|8.2|
|servicioOtros|Servicio otros.|S|NumeroZ_8_2_Type|8.2|
|servicioGastosGenerale<br>s|Servicio gastos<br>generales<br>(servicioSecado+servi<br>cioZarandeo+servicio<br>Otros).|<br>S|NumeroZ_8_2_Type|8.2|
|importeIVA|Importe IVA|S|NumeroZ_8_2_Type|8.2|



301 

servicioTotal Servicio total. S <u>NumeroZ_8_2_Type</u> 8.2 

###### **<mark>CgPlantaType:</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0302-02.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|nroPlanta|Número de planta.|N|Numero_6_0_Type|6.0|
|cuitTitularPlanta|CUIT del titular de<br>planta.|N|LpgCuitType|11|
|razonSocialTitularPlanta|Razón social del<br>titular de planta.|N|string|--|



###### **<mark>LsgAjusteCredDebRespType</mark>** <mark>:</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0302-05.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|nroOpComercial|Número de operación<br>comercial.|N|LpgNroOpComercialT<br>ype||
|fechaLiquidacion|Fecha liquidación|N|date|--|
|precioOperacion|Precio de operación.|N|LpgImporte_17_3_Ty<br>pe|17.3|
|subTotal|Subtotal.|N|LpgImporte_17_2_Ty<br>pe|17.2|
|importeIVA|Importe IVA.|N|LpgImporte_17_2_Ty<br>pe|17.2|
|totalPesoNeto|Total peso neto.|N|LpgTotalPesoNetoTyp|8|



302 

||||e||
|---|---|---|---|---|
|importe|Importes.|N|#LpgImportesNetoAj<br>ustadoType|--|
|percepcion|percepciones|N|LsgPercepcionType|--|
|totalPercepcion|Total percepciones.|N|LpgImporte_17_2_Ty<br>pe|17.2|
|totalNetoAPagar|Total neto a pagar.|N|LpgImporte_17_2_Ty<br>pe|17.2|
|totalPagoSegunCondicion|Total pago según<br>condición.|N|LpgImporte_17_2_Ty<br>pe|17.2|



###### **<mark>LsgTotalesUnificadosType</mark>** <mark>:</mark> 


![](images/WSLiquiGranos__manual-wslpg.pdf-0303-02.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|subtotalCredDeb|Subtotal crédito o<br>débito.|N|LpgImporte11_2Libr<br>eType|11.2|
|subtotalGeneral|Subtotal general.|N|LpgImporte11_2Libr<br>eType|11.2|
|iva105|IVA 10,5.|N|LpgImporte11_2Libr<br>eType|11.2|
|iva21|IVA 21.|N|LpgImporte11_2Libr<br>eType|11.2|
|totalBasePercepciones|Total base<br>percepciones.|N|LpgImporte11_2Libr<br>eType|11.2|
|importeNeto|Importe neto.|N|LpgImporte11_2Libr<br>eType|11.2|
|pagoSegunCondicion|Pago según condición.|N|LpgImporte11_2Libr<br>eType|11.2|



###### **<mark>CgPlantaType:</mark>** 

Información asociada a una planta. 

303 


![](images/WSLiquiGranos__manual-wslpg.pdf-0304-00.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|nroPlanta|Número de planta.|N|Numero_6_0_Type|6.0|
|cuitTitularPlanta|CUIT del titular de la<br>planta.|N|LpgCuitType|11|
|razonSocialTitularPlanta|Razón social del<br>titular de la planta.|N|string|--|



###### **<mark>CgCalidadType:</mark>** Información de calidad de certificado. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0304-03.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|analisisMuestra|Análisis muestra.|S|Numero_10_0_Type|6.0|
|nroBoletin|Número de boletín.|S|Numero_10_0_Type|11|
|codGrado|Código de grado.|N (obligatorio<br>si no se<br>informa<br>valorFactor)|LpgGradoCodigoType|2|
|valorGrado|Valor grado.|N (obligatorio<br>si<br>gradoEntrega<br>do es<br>FG,F1,F2 o<br>F3)|LsgGradoValorType|1.2|
|valorContProteico|Valor contenido<br>proteico.|S|NumeroZ_3_2_Type|3.2|



304 

|valorFactor|Valor factor.|N (obligatorio<br>si no se<br>informa<br>codGrado)|LpgFactorEntType|3.8|
|---|---|---|---|---|
|detalleMuestraAnalisis|Razón social del<br>titular de la planta.|S|CgDetalleMuestraAna<br>lisisType|--|



###### **<mark>LpgLiquidacionAnticipoBaseType:</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0305-02.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|ptoEmision|Punto de emisión.|S|LpgPtoEmision|4|
|nroOrden|Número de orden.|S|long|18|
|cuitComprador|CUIT comprador.|S|LpgCuitType|11|
|nroActComprador|Número de actividad<br>del comprador.|S|LpgActividadType|5|
|nroIngBrutoComprador|IIBB del comprador.|S|LpgIbType|15|
|codTipoOperacion|Código tipo de<br>operación.|S|CgDetalleMuestraAna<br>lisisType|1|
|nroContrato|Número de contrato|S|LpgNumeroContratoT<br>ype|15|



305 

|codPuerto|Código puerto.|S|LpgCodPuertoType|4|
|---|---|---|---|---|
|descPuertoLocalidad|Descripción puerto<br>localidad.|N|LpgDesPuertoLocalid<br>adType|240|
|codGrano|Código grano.|S|LpgCodigoGranoType|3|
|pesoNetoSinCertificado|Peso neto sin<br>certificado.|S|LpgPesoNetoType|8|
|cuitVendedor|CUIT vendedor.|S|LpgCuitType|11|
|nroIngBrutoVendedor|IIBB vendedor.|S|LpgIbType|15|
|actuaCorredor|Actúa corredor.|N|LpgSiNoType|1|
|liquidaCorredor|Liquida corredor.|S|LpgSiNoType|1|
|cuitCorredor|CUIT corredor.|N|LpgCuitType|11|
|comisionCorredor|Comision corredor.|N|LpgPorcType|2.2|
|nroIngBrutoCorredor|IIBB corredor.|N|LpgIbType|15|
|fechaPrecioOperacion|Fecha precio<br>operación.|S|date|--|
|precioRefTn|Precio referencia<br>tonelada.|S|LpgPrecioRefTnType|5.3|
|alicIvaOperacion|Alicuota IVA<br>operación.|N|LpgAlicuotaType|2.4|
|campaniaPPal|Campaña principal.|S|LpgCampaniaType|4|
|codLocProcedencia|Código localidad<br>emisión.|S|LpgCodLocProcedenc<br>iaType||
|codProvProcedencia|Código provincia de<br>procedencia|S|LpgCodProvProceden<br>ciaType||
|datosAdicionales|Datos adicionales.|N|LpgDatosAdicionales<br>Type|400|
|opcionales|Opcionales|N|LpgOpcionalType|--|



306 


![](images/WSLiquiGranos__manual-wslpg.pdf-0307-00.png)


<!-- Start of picture text -->
LpgAutorizarAnticipoType:<br><!-- End of picture text -->


![](images/WSLiquiGranos__manual-wslpg.pdf-0307-01.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|liquidacion|Datos de liquidación.|S|LpgLiquidacionAntici<br>poBaseType|--|
|retenciones|Retenciones.|N|LpgArrRetencionType|--|
|deducciones|Deducciones|N|LpgArrDeduccionTyp<br>e|–|



###### **<mark>LsgFacturaPapelBaseType:</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0307-04.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|nroCAI|Número de CAI.|S|Numero_14_0_Type|--|
|nroFacturaPapel|Número de factura<br>papel.|S|Numero_12_0_Type|--|
|fechaFactura|Fecha de la factura.|S|date|--|



307 

|tipoComprobante|Tipo de comprobante|S<br>LsgTipoComprobante<br>FacturaType|--|
|---|---|---|---|



###### **<mark>LpgArrCertPesoAjusteType:</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0308-02.png)



![](images/WSLiquiGranos__manual-wslpg.pdf-0308-03.png)


<!-- Start of picture text -->
Campo  Descripción  Obligatorio  Tipo  Longitud<br>Información de peso<br>LpgCertPesoAjusteTy<br>certificado  a ajustar por  N  --<br>pe<br>certificado<br><!-- End of picture text -->

###### **<mark>LpgCertPesoAjusteType:</mark>** 


![](images/WSLiquiGranos__manual-wslpg.pdf-0308-05.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|coe|N° de COE de<br>certificado a ajustar.|S|Numero_14_0_Type|--|
|pesoAjustado|Peso neto en kg a<br>aajustar.|S|LpgPesoNetoType|--|



**CgAutorizarPreexistenteFusionType:** Datos del certificado de depósito para autorización de certificados preexistentes correspondientes a la CUIT previa de una fusión. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0308-08.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|



308 

|nroPlanta|N° de planta|S|Numero_6_0_Type|6|
|---|---|---|---|---|
|nroCertificadoDepositoP<br>reexistente|N° certificado del<br>depósito<br>preexistente<br>correspondiente a la<br>CUIT anterior de la<br>fusión.|S|Numero_12_0_Type|12|
|fechaEmisionDepositoPr<br>eexistente|Fecha|S|date|--|
|pesoNeto|Peso Neto.|S|NumeroZ_8_3_Type|--|



**LpgFusionType:** Datos del correspondientes a la CUIT actual de una fusión. Este dato es obligatorio para el ajuste unificado de liquidaciones primarias pertenecientes a la CUIT previa de una fusión. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0309-02.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|nroIngBrutos|N° de Ingresos<br>Brutos del<br>comprador o<br>vendedor según rol<br>de la nueva CUIT<br>para el ajuste<br>unificado de una<br>liquidación primaria<br>perteneciente a una<br>fusión.|S|LpgIbType|--|
|nroActividad|N° de actividad del<br>comprador o<br>vendedor según rol<br>de la nueva CUIT<br>para el ajuste<br>unificado de una<br>liquidación primaria<br>perteneciente a una<br>fusión.|S|LpgActividadType|--|



**LsgFusionType:** Información correspondientes a la CUIT actual de una fusión. Este dato es obligatorio para el ajuste de liquidaciones secundarias pertenecientes a la CUIT previa de una fusión. 

309 


![](images/WSLiquiGranos__manual-wslpg.pdf-0310-00.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|nroIngBrutos|N° de Ingresos<br>Brutos del vendedor<br>según rol de la<br>nueva CUIT para el<br>ajuste de una<br>liquidación<br>secundaria<br>perteneciente a una<br>fusión.|S|LpgIbType|--|
|nroActividad|N° de actividad del<br>vendedor según rol<br>de la nueva CUIT<br>para el ajuste de una<br>liquidación<br>secundaria<br>perteneciente a una<br>fusión.|S|LpgActividadType|--|



**LpgAnulacionBaseType:** Información requerida para la anulación de una liquidación por contra documento. 


![](images/WSLiquiGranos__manual-wslpg.pdf-0310-03.png)


|**Campo**|**Descripción**|**Obligatorio**|**Tipo**|**Longitud**|
|---|---|---|---|---|
|puntoEmision|Punto de emisión.|S|LpgPtoEmision|--|
|nroOrden|Número de orden de<br>la liquidación a<br>generar.|S|lon|--|
|coeAnular|Número de COE de<br>la liquidación a<br>anular|S|long|--|



310 

### **4  Anexo** 

#### **4.1 Histórico de Modificaciones** 

|**Versión**|**Fecha**|**Descripción**|
|---|---|---|
|V1|14/02/2013|Versión inicial del documento|
|V1.1|08/03/2013|Agregados:<br>-<br>elemento <ptoEmision>,<br><pesoNetoSinCertificado>,<br><codProvProcedencia> a nivel general de<br>la liquidación<br>-<br>tipo de dato LpgPtoEmision<br>-<br>se especificó el método de redondeo<br>utilizado (Round Half Even) punto 4.2<br>-<br>validaciones con código: 1112, 1206,<br>1500, 1503, 1525, 1643, 1644, 1713<br>-<br>elemento <certificados> a <ajuste><br>Modificaciones:<br>-<br>punto 1.8 Operatoria. Se incorpora al<br>número de orden el punto de emisión de<br>una solicitud de liquidación.<br>-<br>Punto 1.8.5 Casos de uso<br>-<br>Validación con código de error 1415,<br>1508, 1520, 1523, 1638, 1641, 1706,<br>1810<br>-<br>A los objetos: LpgLiquidacionBaseType,<br>LpgLiquidacionRespType,<br>LpgLiqConsXNroOrdenReqType y<br>LpgAjusteBaseType, se incorporó el<br>elemento ptoEmision<br>-<br>Elementos: LpgIbType, LpgPorcType y<br>LpgComisionGastosAdmType,<br>LpgCodProvProcedenciaType,<br>alicIvaOperacion, certificados<br>-<br>Los métodos:<br>liquidacionXNroOrdenConsultar ( la<br>consulta es por nroOrden y ptoEmision),<br>liquidacionUltimoNroOrdenConsultar (la<br>consulta es por punto de emisión),<br>liquidacionAutorizar (se incorporó punto<br>de emsión), liquidacionAjustar  (se<br>incorporó punto de emisión)<br>Eliminaciones:<br>-<br>las validaciones con código de error: 1602,<br>1619, 1620, 1638, 1640, 1801|
|V1.2|27/03/2013|Agregados:<br>-<br>Validación  con código: 800, 1502, 1521,<br>1524, 1526, 1527, 1528, 1645, 1711,<br>1714, 1819, 1858<br>-<br>Ejemplo Nro. 9.  Liquidación sin certificado<br>F1116 A o RT.<br>Eliminaciones:<br>-<br>Validación con código: 1100<br>Modificaciones:|



311 

|**Versión**|**Fecha**|**Descripción**|
|---|---|---|
|||-<br>Tipo de dato LpgPrecioKgDiarioType,<br>LpgDatosAdicionalesType,<br>LpgDetalleDeduccionType,<br>LpgCampaniaType<br>-<br>Método liquidacionAjustar<br>-<br>Validación con código: 1000, 1304, 1512,<br>1519|
|V1.3|09/04/2013|Agregados:<br>-<br>Elementos:<br>codLocalidadProcedenciaSinCertificado,<br>codProvProcedenciaSinCertificado<br>-<br>Validaciones: 1529, 1646<br>Eliminaciones:<br>-<br>Validación con código: 1703<br>Modificaciones:<br>-<br>Validación con código: 1858, 1854<br>-<br>Ejemplo Número 9 en liquidacionAutorizar|
|V1.4|25/07/2013|Agregados:<br>- Ajustar una Liquidación Primaria de Granos -<br>COE.<br>-<br>Ajustar un Contrato.<br>-<br>Ajustar un F1116 B ó C (ajuste papel)<br>-<br>Validación con código: 1504, 1859<br>-<br><numeroContrato> a nivel general de la<br>liquidación<br>-<br>Se incorporó el tag<br>PesoNetoTotalCertificado en los esquemas<br>y en la definición del tipo de datos<br>LpgCertType<br>-<br>Se incorporo nro de contrato en la<br>definición de LpgLiquidacionBaseType<br>Eliminaciones:<br>-<br>Validación con código: 1714<br>Modificaciones:<br>-<br>Validación con código: 1858, 1519, 1643<br>-<br>Elementos:<br>LpgNroOpComercialType|
|V1.5|02/10/2013|Agregados:<br>-<br><numeroContrato> en la respuesta del<br>método liquidacionAutorizar<br>-<br><codLocalidad> y <codProv> en<br><ajusteBase><br>-<br>Métodos: asociarLiquidacionAContrato,<br>ajusteXCoeConsultar,<br>ajustePorContratoConsultar,<br>ajusteXNroOrdenConsultar,<br>liquidacionPorContratoConsultar<br>-<br>Tipo de dato: LpgDiferenciaPesoNetoType<br>-<br>Ejemplos: Número 11 en<br>liquidaciónAutorizar, Número 2 en<br>liquidacionAjustarUnificado, Número 2 en<br>liquidacionAjustarContrato<br>-<br>Validaciones: 1517, 1647, 1648, 1861,<br>2100,2103,2104,2105,2106,2108,|



312 

|**Versión**|**Fecha**||**Descripción**|
|---|---|---|---|
|||Modifi<br>-<br>-<br>-<br>-<br>Elimin<br>-<br>-<br>-|2110, 2111, 2112, 2113, 2114<br>caciones:<br>Se modificó el tipo de dato del elemento<br>diferenciaPesoNeto<br>Tipo de dato: LpgImporte_11_2Type,<br>LpgTotalesUnifcadosType,<br>LpgNumeroContratoType,<br>LpgAjusteUnifBaseType,<br>LpgAjusteContratoBaseType,<br>LpgAjusteConsReturnType,<br>LpgPrecioRefTnType, LpgAlicuotaType<br>Elementos: coeRelacionados y<br>ajusteUnificado<br>Validación: 1519, 1713<br>aciones:<br>Validaciones: 1645, 2101<br>Metodo: liquidacionAjustarUnificadoPapel<br>Tipo de dato: LpgTipoFormularioType,<br>LpgAjustePapelUnifBaseType|
|V1.6|10/11/2014|Agreg<br> <br> <br> <br> <br>|ados:<br>Validaciones: 1860, 1862, 1853, 1634,<br>1419, 1207, 2115<br>Métodos (Liquidación Secundaria):<br>◦ lsgAutorizar<br>◦ lsgConsultarXCoe<br>◦ lsgConsultarXNroOrden<br>◦ lsgConsultarUltimoNroOrden<br>◦ lsgAnular<br>◦ lsgAjustar<br>◦ lsgAsociarAContrato<br>◦ lsgConsultarXContrato<br> Métodos (Certificado de depósito):<br>◦ cgAutorizarDeposito<br>◦ cgAutorizarPreexistente<br>◦ cgModosRetiroTransferencia<br>◦ cgAutorizarRetiroTransferencia<br>◦ cgTiposTitularGrano<br>◦ cgBuscarCtg<br>◦ cgBuscarCertConSaldoDisponible<br>◦ cgConsultarUltimoNroOrden<br> Simple Types:<br>◦ String_{N}_Type<br>◦ Numero_{E}_{D}_Type<br>◦ CgModoRetiroTransferenciaType<br>◦ CgTipoTitularGrano<br>◦ CgTipoRubroType<br>◦ CgTipoCTGType<br> Complex Types<br>◦ LsgAjusteBaseType<br>◦ LsgResp2Type<br>◦ LsgBaseType<br>◦ LsgAutorizacionRespType<br>◦ LsgLiqBaseType<br>◦ CgCertificadoDepositoType<br>◦<br> CgDetalleMuestraAnalisisType|



313 

|**Versión**|**Fecha**|**Descripción**|
|---|---|---|
|||~~◦ ~~CgCTGType<br>◦ CgTiposTitularGranoDescripcionType<br>◦ CgModosRetiroTransferenciaDesccripcio<br>nType<br>◦ CgTipoCertificadoType<br>◦ CgCartaDePorteType<br>◦ CgCertificadoType<br>Modificaciones:<br>-<br>Se modifico la validación 1713|
|1.7||Modificaciones:<br>•<br>Métodos:|
|||◦ Se unificaron los tres métodos para<br>autorizar y dar de alta un certificado<br>(cgAutorizarDeposito,<br>cgAutorizarRetiroTransferencia y<br>cgAutorizarPreexistente) en un sólo<br>método denominado cgAutorizar.<br>•<br>Simple Types:|
|||◦ LpgTipoCertificadoDepType: Se amplio<br>la longitud máxima a 3 (tres)<br>caracteres, agregándose la opcion<br>“332”.<br>Eliminaciones:<br>|
|||•<br>Métodos:<br>|
|||◦ lsgAjustar|
|||<br>◦ cgAutorizarDeposito<br>◦ cgAutorizarRetiroTransferencia<br>◦ cgAutorizarPreexistente<br>◦ cgModosDepositos<br>◦ cgModosRetiroTransferencia<br>◦ cgTiposTitularGrano|
|||•<br>SimpleTypes:<br>◦ CgModoDepositoType<br>◦ CgModoRetiroTransferenciaType<br>◦ CgTipoTitularGranoType.<br>•<br>Complex Types:<br>◦ CgTiposTitularGranoDescripcionType<br>◦ CgModosRetiroTransferenciaDescripcio<br>nType<br>◦ CgModosDepositoDescripcionType<br>Agregados:<br>•<br>Métodos:|
|||◦cgAutorizar|
|||<br>◦ cgBuscarCtg<br>◦ cgBuscarCertConSaldoDisponible<br>◦ cgConsultarUltimoNroOrden<br>◦ cgSoliticarAnulacion<br>◦ cgConfirmarAnulacion<br>◦ cgConsultarXCoe<br>◦ cgConsultarXNroOrden<br>◦ cgModificarCuitCorredor<br>•<br>Simple Types:<br>◦ CgTipoCertificadoType|
|||•<br>Complex Types:|
|||◦CgCabeceraAutorizarType|
|||<br>◦<br> CgAutorizarPlantaDepositoType|



314 

|**Versión**|**Fecha**|**Descripción**|
|---|---|---|
|||~~◦ ~~CgAutorizarRetiroTransferenciaType<br>◦<br> CgAutorizarPreexistenteType|
|1.8|18/02/2015|Modificaciones:<br>•<br>Métodos de Certificación de Granos<br>Agregados:<br>•<br>Métodos:<br>◦ Liquidación Secundaria.<br>•<br>SimpleTypes:<br>◦ LpgPorcentajeType<br>◦ LsgGradoValorType<br>•<br>ComplexTypes:<br>◦ LsgDeduccionType<br>◦ LsgPercepcionType<br>◦ CgAutorizacionType<br>◦ CgPesosResumenType<br>◦ CgServiciosResumenType<br>◦ LsgAjusteCredDebType<br>◦ LsgTotalesUnificadosType<br>◦ CgPlantaType<br>◦ LsgAjusteBaseRespType<br>◦<br> LsgAjusteBaseReqType|
|1.9|24/02/2015|Modificaciones:<br>•<br>Correciones de validaciones en Liquidación<br>Secundaria y Certificación de Granos.<br>•<br>Correcciones de esquemas<br>request/response desactualizados.<br>Agregados:<br>•<br>Ejemplos Liquidación Secundaria y<br>Certificación de Granos.<br>Eliminaciones:<br>•<br>cgModificarCuitCorredor|
|1.10|12/03/2015|Agregados:<br>•<br>Métodos:<br>◦ cgInformarCalidad<br>•<br>SimpleTypes:<br>◦ CgCalidadType<br>Modificaciones:<br>•<br>Response en lsgConsultarXCoe y<br>lsgConsultarXNroOrden (tipo<br>LsgAjusteBaseRespType).<br>•<br>Request cgAutorizar, campo <primaria>,<br>se agruparon los valores de calidad en el<br>tipo CgCalidadType.|
|1.11|10/04/2015|Agregados:<br>•<br>Métodos.<br>◦ LpgAutorizarAnticipo<br>•<br>ComplexTypes:<br>◦ LpgAutorizarAnticipoType<br>◦ LpgLiquidacionAnticipoBaseType<br>•<br>Validaciones:<br>◦ 3017, 3018 en el método<br>cgInformarCalidad.<br>Modificaciones:<br>•<br>Los siguientes métodos de consulta<br>aceptan como parte de request una<br>etiqueta opcional <pdf>para solicitar en|



315 

|**Versión**|**Fecha**|**Descripción**|
|---|---|---|
|||el response la información de la<br>liquidación, ajuste o certificado en formato<br>pdf (ver ejemplo de uso):<br>◦ liquidacionXCoeConsultar.<br>◦ ajusteXCoeConsultar<br>◦ lsgConsultarXCoe<br>◦ cgConsultarXCoe<br>•<br>ComplexTypes:<br>◦ LpgLiqConsXCoeReqType<br>◦ CgConsultarReturnType<br>◦ LsgConsultarReturnType<br>◦ LpgLiqConsReturnType<br>◦ LpgAjusteXCoeConsReqType<br>◦ LpgAjusteConsReturnType<br>◦<br> CgCalidadType|
|1.12|29/05/2015|Agregados:<br>•<br>Métodos:<br>◦ lpgCancelarAnticipo<br>•<br>SimpleTypes:<br>◦ LpgCuit0Type<br>•<br>Validaciones:<br>◦ 1719<br>◦ 1720<br>◦ 1916<br>•<br>Sección Datos de Prueba.<br>•<br>Notas sobre proceso de anulación en el<br>método cgSolicitarAnulacion.<br>•<br>Notas sobre montos, servicios y cálculos<br>en el_complex type_cgAutorizarPrimaria.<br>Modificaciones:<br>•<br>SimpleTypes:<br>◦ LpgIbType: Se cambió la longitud<br>máxima de 11 a 15 dígitos.<br>•<br>ComplexTypes:<br>◦ LsgAutorizacionRespType: Corrección<br>ortográfica del campo<br><todalPercepciones> a<br><totalPercepciones><br>◦ CgServiciosResumenType: los campos<br>serviciosOtros y<br>serviciosGastosGenerales cambiaron su<br>longitud a 9 dígitos y 3 decimales.<br>◦ Se rediseñaron algunos tipos<br>pertenecientes a métodos de LSG:<br>▪ LsgAjustarXCoeReqType,<br>LsgAjustarXContratoReqType y<br>LsgAjusteBaseRespType.<br>▪ Los tipos afectan el request de<br>lsgAjustarXCoe,<br>lsgAjustarXContrato y el response<br>de los métodos de consulta<br>(lsgConsultaXCoe,<br>lsgConsultaXNroOrden).|
|1.13|23/06/2015|Modificaciones:<br>•<br>Métodos:<br>◦<br> cgAutorizar: en el caso de un|



316 

|**Versión**|**Fecha**|**Descripción**|
|---|---|---|
|||certificado preexistente es válido el<br>ingreso de cualquier planta autorizada,<br>ya seapropia o de un tercero.|
|1.14|30/06/2015<br>|Modificaciones:<br>•<br>Métodos:<br>◦ lsgAutorizar: se agregó un nuevo<br>complex type en el request.<br>•<br>ComplexTypes:<br>◦ CgCabeceraAutorizarType:<br>cuitCorredor cambio al tipo<br>LpgCuit0Type. Este cambio afecta al<br>request del método cgAutorizar.<br>◦ LsgBaseType: se agregó el campo<br>facturaPapel.<br>Agregados:<br>•<br>ComplexTypes:<br>◦ LsgFacturaPapelBaseType: afecta el<br>request de lsgAutorizar y el response<br>de los métodos de consulta<br>(lsgConsultarXCoe/XNroOrden).<br>|
|1.15|06/07/2015<br>|Agregados:<br>•<br>SimpleTypes:<br>◦ LsgTipoComprobanteFacturaType.<br>•<br>Validaciones:<br>◦ 2129, 2133.<br>Modificaciones:<br>•<br>ComplexTypes:<br>◦<br> LsgFacturaPapelBaseType.<br>|
|1.16|02/02/2016|Agregados:<br>•<br>Envío de percepciones en el método<br>liquidacionAutorizar.<br>•<br>Envío de deducciones en el método<br>lpgAutorizarAnticipo.<br>•<br>Errores:<br>◦ 501: Error general de aplicación.<br>◦<br> 1021:Error al generar el archivo pdf.<br>•<br>Validaciones:<br>◦ 1723, 1724, 1725, 1726, 1427, 1423.<br>•<br>Campos opcionales en<br>CgAutorizarPrimariaType.<br>Modificaciones:<br>•<br>Métodos:<br>◦ Agragado de deducciones en el request<br>del método lpgAutorizarAnticipo.<br>◦ Agregado de percepciones en el<br>request y repsonse del método<br>liquidacionAutorizar.<br>•<br>SimpleTypes:<br>◦<br>LsgTipoComprobanteFacturaType: se<br>agregaron nuevos tipos.|
|1.17|16/06/2017|Agregados:<br>•<br>Validaciones:<br>◦ 2117.<br>•<br>ComplexTypes:<br>◦<br> LpgArrCertPesoAjusteType<br>◦<br> LgpCertPesoAjusteType|



317 

|**Versión**|**Fecha**|**Descripción**|
|---|---|---|
|||Modificaciones:|
|||<br>•<br>ComplexTypes:<br>◦<br> LpgAjusteCreditoType<br>◦<br> LpgAjusteDebitoType<br>◦<br>Valores permitidos en el simple type<br>LpgTipoCertificadoDepType.|
|1.18|12/10/2017|Agregados:<br>•<br>Sección 2.1 Sitio y Canal de Consulta.<br>•<br>Validaciones:<br>◦ 1950<br>◦ 1951<br>◦ 3116<br>Modificaciones:<br>•<br>Complex Types:<br>◦<br>LpgAjustePorImporteType (método<br>liquidacionAjustarContrato).|
|1.19|07/03/2018|Agregados:<br>•<br>Validaciones:<br>◦ 2118, 1429, 1430, 1728, 1729, 1918,<br>1919, 1920, 1921, 1922, 1923, 1924,<br>1925, 1926, 1927, 1928, 1929, 1930,<br>1931, 1932, 1933, 1934, 3404.<br>•<br>Compex types:<br>◦<br> CgAutorizarPreexistenteFusionType.<br>◦<br> LpgFusionType.<br>◦<br> LsgFusionType.<br>Modificaciones:<br>•<br>Validaciones:<br>◦ 3107.<br>Eliminaciones:<br>•<br>Complex Types:<br>◦<br> LpgAjustePorImporteType(método<br>liquidacionAjustarContrato). Se eliminó<br>el campo <certificados>.<br>◦<br>CgConsultarReturnType: se añadió el<br>campo <kilosDisponible>|
|1.20|04/12/2018|Eliminaciones:<br>•<br>Validaciones:<br>◦ 1728, 1729.<br>Agregados:<br>•<br>Validaciones:<br>◦ 1850, 4000, 4001, 4002, 4003, 4004,<br>4005, 4006, 4007, 4008, 4100, 4102,<br>4103, 4200, 4201.<br>Modificaciones:<br>•<br>Se reemplazan los campos de referencia a<br>la RG 2300/2017por RG 4310/2018.|
|1.21|19/09/2019|Eliminación:<br>•<br>Métodos:<br>◦ **liquidacionAnular**: El método no se<br>eliminó de la definición del wsdl pero<br>queda discontinuado en favor del<br>nuevo método<br>**lpgAnularContraDocumento**.<br>Agregados:<br>•<br>Métodos:|



318 

|**Versión**|**Fecha**|**Descripción**|
|---|---|---|
|||~~◦ ~~**lpgAnularContraDocumento**: El<br>nuevo procedimiento anula la<br>liquidación original generando una<br>nueva liquidación como contra<br>documento. La anulación se<br>corresponde a un ajuste unificado con<br>la misma información que la<br>liquidación anulada.<br>Modificaciones:<br>•<br>Métodos:<br>◦ **liquidacionAjustarUnificado**: Se<br>permiten múltiples ajustes monetarios<br>sobre una misma liquidación.<br>•<br>Validaciones:<br>◦<br> 4300,4301.|
|1.22|12/03/2021|Eliminación:<br>•<br>Métodos:<br>◦ lsgAnular: El método no se eliminó de<br>la definición del wsdl pero queda<br>discontinuado en favor del nuevo<br>método lsgAnularContraDocumento.<br>Agregados:<br>•<br>Métodos:<br>◦ lsgAnularContraDocumento: El nuevo<br>procedimiento anula la liquidación<br>original generando una nueva<br>liquidación como contra documento. La<br>anulación se corresponde a un ajuste<br>unificado con la misma información<br>que la liquidación anulada.<br>Modificaciones:<br>•<br>Métodos:<br>◦ liquidacionAjustarUnificado: Se<br>permiten múltiples ajustes monetarios<br>sobre una misma liquidación.<br>•<br>Symple Types:<br>◦<br>Se modificó la longitud del tipo<br>LpgBaseCalculoType.<br>|
|1.23|30/09/2021|Modificaciones:<br>•<br>Se modificó la longitud de los<br>atributos nroCartaDePorte y nroCtg.<br>•<br>Se agregó el valor posible “CPE” al tipo de<br>dato simple CgTipoCTGType.|
|1.24|30/01/2026|Modificaciones:<br>•<br>Se incorporó campo opcional nroCTG<br>en el elemento<br>cgAutorizarRetiroTransferenciaType.|
|1.25|25/09/2026|Modificaciones:<br>●<br>Actualización límite superior de<br>LpgPrecioFleteTnType.|



319 

#### **4.2 Aclaraciones y Definiciones** 

- **(1)** No se especifica la longitud del atributo token y del atributo sign porque es variable y depende de la respuesta del WSAA. 

- (2) Formato para el tipo de dato _date_ es: AAAA-MM-DD, sin uso horario. 

- (3) Para las columnas con título Oblig. ó Obligatorio, el valor de la celda N significa que el atributo no es obligatorio y S que el atributo es obligatorio. 

- (4) Las campañas inician el 1 de Septiembre de cada año y finalizan el 30 de Agosto del año siguiente. Por ejemplo: Campaña 2012/2013, inicia el 01/09/2012 y finaliza el 31/08/2013. 

- (5) El método de redondeo utilizado es Round Half Even. 

320 

#### **4.3 Abreviaturas** 

- (1) WSDL: Web Services Description Language. 

- (2) WS: Web Services. 

- (3) WSAA: WebService de Autenticación y Autorización. 

- (4) COE: Código de Operación Electrónico. 

- (5) RFOG: Registro Fiscal de Operadores de Granos 

- (6) RUCA: Registro Único de la Cadena Agroalimentaria 

321 

