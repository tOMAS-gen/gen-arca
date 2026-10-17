---
source_pdf: documentos__ManualDesa-wgestiendaslibres.pdf
pages: 71
---

> **Fuente original:** [documentos__ManualDesa-wgestiendaslibres.pdf](../../assets/pdf/documentos__ManualDesa-wgestiendaslibres.pdf) — si algo se ve mal en esta transcripción (tablas, código, diagramas), consultar el PDF.


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-00.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-01.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-02.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-03.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-04.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-05.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-06.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-07.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-08.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-09.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-10.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-11.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-12.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-13.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-14.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-15.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-16.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-17.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-18.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-19.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-20.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-21.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-22.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-23.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-24.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-25.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-26.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-27.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-28.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-29.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-30.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-31.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-32.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-33.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0001-34.png)


**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0002-01.png)


|**Fecha**|**Versión**|**Historial de modificaciones**<br>**Descripción**|**Autor / Área**|
|---|---|---|---|
|24/05/2022|0.1|Versión inicial|jrojas|
|19/12/2022|0.2|Múl"ples ítems en métodos VentaMercaderia,<br>DestruirMercaderia, DevolverMercadieria y<br>RegistrarNotaDebitoCredito|jrojas|
|07/03/2023|0.3|Nuevo mensaje de error método SalidaPar"cular|jrojas|
|10/03/2023|0.4|Nuevo mensaje de error método SalidaPar"cular|jrojas|
|15/06/2023|0.5|Se repone MercaderiaIngresada y MercaderiaRETL que se habían<br>perdido en versiones previas del documento|jrojas|
|01/09/2023|0.6|Tipo de agente TILI en vez de TLIB|jrojas|
|09/11/2023|0.7|Nuevo control de "po de lugar opera"vo habilitado para cada<br>método.<br>Se permite la venta con stock nega"vo|jrojas|
|27/11/2023|0.8|Nuevos parámetros de entrada aduana, lugar opera"vo, NCM y<br>origen en el método DesarmarPack.<br>Cambios en el método CambiarCodigoProducto, donde ahora se<br>permite accionar sobre packs y sus items y el uso de códigos de<br>producto ya u"lizados.|jrojas|
|05/12/2023|0.9|Modificación de controles en método CambiarCodigoProducto y<br>nuevos mensajes de error.|jrojas|
|25/07/2024|1.0|Tratamiento de jus"ficaciones DIFE por ventas de ar;culos con<br>stock en nega"vo.|jrojas|
|08/09/2025|1.1|Modificaciones a CambiarCodigoProducto para permi"r cambio de<br>NCM.<br>Cambio de formato del documento.|jrojas|
|05/03/2026|1.2|Aclaración para manejo de stock nega"vo en TrasladarMercaderia<br>Se eliminan códigos de error 42302 (stock disponible) y 42303<br>(producto inexistente) para TrasladarMercaderia<br>Se agregan atributos opcionales aduanaDes"no y<br>lugarOpera"voDes"no para RegistrarNotaDebitoCredito<br>Se agrega código de error 21345 (Si se informa $1 debe informarse<br>$2) para aduanaDes"no y lugarOpera"voDes"no en<br>RegistrarNotaDebitoCredito<br>Se agrega codigo QU como “Otros paises” para la venta<br>Se modifica ConsultarDIFE, GetMovimiento y<br>RegistrarJus"ficacionDIFE para incorporar DIFE por traslado|eibarrola|



Página 2 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0003-01.png)


## **Contenido** 

|Introducción...................................................................................................................................................4|
|---|
|Obje"vo y Alcance....................................................................................................................................4|
|Prerrequisitos...........................................................................................................................................4|
|Terminologia y Acrónimos.......................................................................................................................4|
|Especificaciones del Servicio....................................................................................................................5|
|Auten"cación / Autorización....................................................................................................................7|
|Errores / Descripción, Auten"cación Del Usuario....................................................................................7|
|Tablas de Referencia................................................................................................................................8|
|Manejo de las transacciones....................................................................................................................8|
|Metodos.......................................................................................................................................................10|
|IngresarMercaderia................................................................................................................................10|
|TrasladarMercaderias.............................................................................................................................13|
|VentaMercaderia....................................................................................................................................17|
|DestruirMercaderia................................................................................................................................21|
|DevolverMercaderia...............................................................................................................................24|
|RegistrarNotaDebitoCredito..................................................................................................................28|
|ArmarPack..............................................................................................................................................32|
|DesarmarPack.........................................................................................................................................37|
|CambiarCodigoProducto........................................................................................................................40|
|RegistrarJus"ficacionDIFE......................................................................................................................43|
|ConsultarStock........................................................................................................................................47|
|ConsultarMovimientos...........................................................................................................................50|
|GetMovimiento......................................................................................................................................53|
|ConsultarPack.........................................................................................................................................57|
|ConsultarDIFE.........................................................................................................................................60|
|SalidaPar"cular.......................................................................................................................................65|
|Dummy...................................................................................................................................................69|



Página 3 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0004-01.png)


# **<u><mark>I</mark></u> NTRODUCCIÓN** 

## **OBJETIVO Y ALCANCE** 

Presentar los lineamientos para el consumo del WS “wges"endaslibres” por parte de los permisionarios de los depósitos para informar las siguientes acciones: 

1. Ingreso de mercadería de origen extranjero o nacional al depósito. 

2. Traslado de mercadería entre depósitos. 

3. Venta de mercadería en una Tienda Libre. 

4. Registro de notas de crédito y débito. 

5. Armado de Packs de mercadería. 

6. Desarmado de Packs de mercadería. 

7. Destrucción de mercadería. 

8. Devolución de mercadería al proveedor. 

9. Cambiar eventualmente el código de una mercadería registrada en el stock. 

10. Registrar las jus"ficaciones por ventas de ar;culos con stock en nega"vo. 

11. Consulta del stock de los depósitos de Tiendas Libres registrado en el SIM. 

12. Consultar los movimientos de mercadería en depósitos de Tiendas Libres registrados en el SIM. 

13. Consultar la información registrada en el SIM para una transacción en par"cular relacionada con el movimiento de mercaderías en depósitos de Tiendas Libres 

14. Consulta de la conformación de Packs de mercadería 

15. Consulta de las DIFE generadas por venta/traslado de ar;culos con stock en nega"vo. 

16. Generar la salida “de oficio” sin aviso de carga y control de salida de la per"cular PIxx. 

## **PRERREQUISITOS** 

Para poder invocar al WS, ARCA cuenta con otro WS de auten"cación donde previamente deberá ges"onar el "cket de Conexión con el cual será validado el ingreso al WS de negocio. 

La información de cómo ges"onar el "cket y los cer"ficados correspondientes se encuentran en los siguientes link: 

- Consideraciones Generales: hLp://www.afip.gob.ar/ws/#wes 

- WSAA - WebService de Auten"cación y Autorización: hLp://www.afip.gob.ar/ws/#WSAA 

Por cualquier consulta referida al proceso de Auten"cación y Autorización de WS en el ambiente de homologación dirigir mail a la siguiente dirección de correo: <u>webservices@arca.gob.ar</u> 

## **TERMINOLOGIA Y ACRÓNIMOS** 

- Se en"ende como “Depósito Mayor” al depósito principal al que arriba la mercadería que luego es distribuida a las Tiendas Libres para su venta. 

- NCM: Nomenclador Común del Mercosur. El formato esperado para el campo es 9999.99.99 

Página 4 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0005-01.png)


## **ESPECIFICACIONES DEL SERVICIO** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0005-03.png)


<!-- Start of picture text -->
Nombre wges"endaslibres.asmx<br>NameSpace ar.gov.afip.dia.serviciosWeb.wges"endaslibres<br>URL Tes�ng hLps://wsaduhomoext.afip.gob.ar/diav2/wges"endaslibres/wges"endaslibres.asmx<br>URL Producción hLps://webservicesadu.afp.gob.ar/diav2/wi ges"endaslibres/wges"endaslibres.asmx<br>IngresarMercaderia Parámetro Tipo<br>ArgWSAuten"cacionEmpresa WSAuten"cacionEmpresa<br>Entrada<br>argIngresarMercaderiaParams IngresarMercaderiaParams<br>Salida IngresarMercaderiaRta<br>Registración del ingreso de mercaderías de origen extranjero o nacional al Depósito<br>Mayor<br>TrasladarMercaderia Parámetro Tipo<br>ArgWSAuten"cacionEmpresa WSAuten"cacionEmpresa<br>Entrada<br>argTrasladarMercaderiaParams TrasladarMercaderiaParams<br>Salida TrasladarMercaderiaRta<br>Registración del traslado de mercaderías entre depósitos de Tiendas Libres, restando<br>por un lado el stock disponible y sumando en el depósito de des"no del traslado.<br>VentaMercaderia Parámetro Tipo<br>ArgWSAuten"cacionEmpresa WSAuten"cacionEmpresa<br>Entrada<br>argVentaMercaderiaParams VentaMercaderiaParams<br>Salida VentaMercaderiaRta<br>Registración de una venta realizada en una Tienda Libre, con lo que se reduce el stock<br>de la mercadería vendida del depósito de dicha "enda<br>RegistrarNotaDebitoCredito Parámetro Tipo<br>ArgWSAuten"cacionEmpresa WSAuten"cacionEmpresa<br>Entrada<br>argRegistrarNotaDebitoCreditoParams RegistrarNotaDebitoCreditoParams<br>Salida RegistrarNotaDebitoCreditoRta<br>Registración de notas de débito y notas de crédito derivadas de una venta previa.<br>ArmarPack Parámetro Tipo<br>ArgWSAuten"cacionEmpresa WSAuten"cacionEmpresa<br>Entrada<br>argArmarPackParams ArmarPackParams<br>Salida ArmarPackRta<br>Registración del armado de paquetes de mercaderías<br>DesarmarPack Parámetro Tipo<br>ArgWSAuten"cacionEmpresa WSAuten"cacionEmpresa<br>Entrada<br>argDesarmarPackParams DesarmarPackParams<br>Salida DesarmarPackRta<br>Registración del desarmado de paquetes de mercaderías<br>DestruirMercaderia Parámetro Tipo<br>ArgWSAuten"cacionEmpresa WSAuten"cacionEmpresa<br>Entrada<br>argDestruirMercaderiaParams DestruirMercaderiaParams<br>Salida DestruirMercaderiaRta<br>Registración de la destrucción de mercadería afectada a la venta en Tiendas Libres<br>efectuada en Depósito Mayor o equivalente<br>DevolverMercaderia Parámetro Tipo<br>ArgWSAuten"cacionEmpresa WSAuten"cacionEmpresa<br>Entrada<br>argDevolverMercaderiaParams DevolverMercaderiaParams<br>Salida DevolverMercaderiaRta<br>Registración de la devolución de mercadería al proveedor<br>CambiarCodigoProducto Parámetro Tipo<br>ArgWSAuten"cacionEmpresa WSAuten"cacionEmpresa<br>Entrada<br>argCambiarCodigoProductoParams CambiarCodigoProductoParams<br>Salida CambiarCodigoProductoRta<br><!-- End of picture text -->

Página 5 de 71 

**wges�endaslibres** 

Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0006-02.png)



![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0006-03.png)


<!-- Start of picture text -->
Registración del cambio de código de un producto o corrección de NCM.<br>RegistrarJus"ficacionDIFE Parámetro Tipo<br>ArgWSAuten"cacionEmpresa WSAuten"cacionEmpresa<br>Entrada<br>argRegistrarJus"ficacionDIFEParams RegistrarJus"ficacionDIFEParams<br>Salida RegistrarJus"ficacionDIFERta<br>Registración de jus"ficación por venta/traslado de ar;culos con stock en nega"vo.<br>ConsultarStock Parámetro Tipo<br>ArgWSAuten"cacionEmpresa WSAuten"cacionEmpresa<br>Entrada<br>argConsultarStockParams ConsultarStockParams<br>Salida ConsultarStockRta<br>Consulta del stock registrado en el SIM para un depósito de Tiendas Libres.<br>ConsultarMovimientos Parámetro Tipo<br>ArgWSAuten"cacionEmpresa WSAuten"cacionEmpresa<br>Entrada<br>argConsultarMovimientosParams ConsultarMovimientosParams<br>Salida ConsultarMovimientosRta<br>Consulta del los movimientos de mercadería efectuados en un depósito para un rango<br>de fechas.<br>GetMovimiento Parámetro Tipo<br>ArgWSAuten"cacionEmpresa WSAuten"cacionEmpresa<br>Entrada<br>argGetMovimientoParams GetMovimientoParams<br>Salida GetMovimientoRta<br>Consulta del detalle de un movimiento de mercadería (transacción) en par"cular.<br>ConsultarPack Parámetro Tipo<br>ArgWSAuten"cacionEmpresa WSAuten"cacionEmpresa<br>Entrada<br>argConsultarPackParams ConsultarPackParams<br>Salida ConsultarPackRta<br>Consulta del contenido de cada paquete de mercaderías registrado<br>ConsultarDIFE Parámetro Tipo<br>ArgWSAuten"cacionEmpresa WSAuten"cacionEmpresa<br>Entrada<br>argConsultarDIFEParams ConsultarDIFEParams<br>Salida ConsultarDIFERta<br>Consulta de las DIFE generadas por ventas/traslados de productos con stock en<br>nega"vo.<br>SalidaPar"cular Parámetro Tipo<br>ArgWSAuten"cacionEmpresa WSAuten"cacionEmpresa<br>Entrada<br>argSalidaPar"cularParams SalidaPar"cularParams<br>Salida SalidaPar"cularRta<br>Generación de la salida de la par"cular con control de salida incluido sin aviso de<br>carga.<br>Dummy Salida Estructura ResultadoEjecucionDummy<br>Devuelve variables que determinan el correcto funcionamiento del web service<br>(conec"vidad con la base de datos, respuesta desde el servidor y correcto<br>funcionamiento del servidor de "ckets).<br><!-- End of picture text -->

Página 6 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0007-01.png)


## **AUTENTICACIÓN / AUTORIZACIÓN** 

A excepción del método dummy, cada método del web service "ene dos parámetros, uno para la auten"cación y autorización y otro con la información propia de cada método en par"cular. 

Con respecto al primero, sus caracterís"cas son siempre las mismas y se detallan a con"nuación: 

||**WsAuten�cacionOrganismo**|||
|---|---|---|---|
|**Informaciónpara la aute**|**n�cacióny autorización.**|||
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|Token|Token retornadopor el WSAA|-|S|
|Sign|Firma retornadapor el WSAA|-|S|
|CuitEmpresaConectada|CUIT de la Empresa de Conexión|N(11)|S|
|TipoAgente|Código del "po de agente(valor esperado: TILI)|C(4)|S|
|Rol|Rol(valor esperado: TILI)|C(4)|S|



## **ERRORES / DESCRIPCIÓN, AUTENTICACIÓN DEL USUARIO** 

A esta lista de errores se agregan los propios de negocio de cada método en par"cular. 

|**CÓDIGO**|**DESCRIPCIÓN**|
|---|---|
|6003|_Validación de conexión no coincide con opciones seleccionadas_<br>Validación de usuario registrado.|
|6005|_CUIT,CUIL y/o �po de agente invalido para el servicio_<br>Validación de CUIT/CUIL/Tipo de Agente con respecto al servicio.|
|6006|_Rol invalido para el �po de agente y el servicio solicitado_<br>El rol informado no estápermi"dopara el servicio.|
|6007|_Aduana invalida para el CUIT y el �po de agente informados._<br>Controla que el usuario tenga domicilio registrado para la aduana informada. Solo aplica para los<br>serviciosque controlan aduana.|
|6008|_Lugar Opera�vo invalido para el CUIT y la Aduana informados._<br>Controla que el lugar opera"vo informado se corresponda con el CUIT del usuario. Solo aplica para<br>los serviciosque controlan lugar opera"vo.|
|6009|_Aduana invalida para el domicilio registrado del CUIT/Tipo de Agente._<br>Controla que el usuario tenga domicilio registrado para la aduana informada. Solo aplica para los<br>serviciosque controlan aduana.|
|6012|_Tipo de Agente invalido para el servicio solicitado_<br>El dato en lapropiedad TipoAgente no es el esperadopara operar con el webservice.|
|7000|Mensajes varios de error relacionados con la conexión del usuario.<br>Ciertos errores asociados con la validación del objeto de auten"cación del usuario se agrupan bajo<br>este número. Para tener conocimiento del mo"vo del inconveniente se debe evaluar el texto del<br>mensaje.|
|7001|_No se encontro la empresa conectada en la lista de empresas del token_<br>En el token no se verificaque se haya delegado el serviciopor la empresa conectada.|
|7004|_Error Interno._<br>Error inesperado; en estos casos se requiere informar a mesa de ayuda el código de excepción que<br>se retorna como información adicional.<br>Por errores de este "po en entornoproduc"vo remi"r mail amadia@afip.gob.ar|
|7005|_Token vencido._<br>Validación de la vigencia del token|
|7006|_Firma no informada_<br>Control depresencia de la firma|
|7007|_Token no informado_<br>Control depresencia del token|
|7008|_Token Inválido._|



Página 7 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0008-01.png)


||El token recibido no pudo ser iden"ficado.<br>Elproceso de auten"cación de firma no fue superado|
|---|---|
|7013|_El Servicio no se corresponde con el informado en el Token._<br>No existe coincidencia entre el servicio invocadoyel informado en el token|
|7015|_Cuit con el que desea operar no informado_<br>Control depresencia del campo del CUIT|
|7016|_Tipo Agente con el que desea operar no informado_<br>Control depresencia del campo del TIPOAGENTE|
|7017|_Rol con el que desea operar no informado_<br>Control depresencia del campo del ROL|
|7025|_Web Method no autorizado o inexistente_<br>Método no vigente.|



## **TABLAS DE REFERENCIA** 

Aquellos datos que corresponden a códigos incluidos en tablas de referencia deben ser consultados u"lizando el webservice **wGesTabRef** que con"ene la información actualizada de los códigos disponibles para cada tabla citada en par"cular. 

## **MANEJO DE LAS TRANSACCIONES** 

En los métodos de actualización del webservice se incluye un campo específico para el número de transacción. Esta propiedad se observa en los siguientes métodos: 

- IngresarMercaderia 

- TrasladarMercaderia 

- VentaMercaderia 

- RegistrarNotaDebitoCredito 

- ArmarPack 

- DesarmarPack 

- DestruirMercaderia 

- DevolverMercaderia 

- CambiarCodigoProducto 

- RegistrarJus"ficacionDIFE 

- SalidaPar"cular 

Dicho campo con"ene un dato único que es aportado y manejado por el usuario y que se u"liza para iden"ficar esa transacción específica. 

Cuando el usuario invoca alguno de esos métodos u"lizando un número de transacción informado previamente, ese mensaje no es tratado nuevamente por el webservice. En estos casos retorna la respuesta que originalmente se había producido al u"lizarse por primera vez ese número de transacción en ese método, aún cuando los demás parámetros informados sean dis"ntos en cada ocasión. 

De este modo, el usuario debe tener especial cuidado en llevar el registro de los números de transacción informados para evitar recibir mensajes de respuesta que no se corresponden con la acción que se desea realizar. 

Este número de transacción es especialmente ú"l en los casos de "meout donde el webservice termina sa"sfactoriamente su operación pero no llega a responder a "empo al cliente. Reiterando la 

Página 8 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0009-01.png)


llamada al método con el mismo número de transacción el webservice no volverá a tratar ese mensaje (puesto que ya había sido tratado) y retornará la respuesta generada originalmente. 

Por ello, **en el caso de no recibir respuesta por �meout el usuario debe esperar un �empo prudencial para pemi�r el proceso del mensaje remi�do y luego volver a enviar el mensaje exactamente igual con el mismo número de transacción remi�do originalmente** . 

Si se llegara a remi"r dos veces el mismo mensaje pero con dis"nto número de transacción se corre el riesgo de generar inconsistencias en la información recibida. 

Página 9 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0010-01.png)


# **<u><mark>M</mark></u> ETODOS** 

## **INGRESARMERCADERIA** 

### **Descripción** 

Método u"lizado para informar el ingreso de mercadería de origen extranjero o nacional al Depósito Mayor de Tiendas Libres o similar. 

Permite aportar mayor información respecto al ingreso de mercadería extranjera que se haga a par"r de una declaración par"cular PIxx o de mercadería de origen nacional que se ingresa al depósito amparada por una Solicitud de Ingreso. 

La ejecución de este método no suma de por sí la mercadería al stock. La adición efec"va de mercadería al stock del depósito se producirá: 

- Con la autorización del personal aduanero para mercadería de origen nacional 

- Con la ejecución de la salida/control de salida de la mercadería (método SalidaPar"cular) para la mercadería de origen extranjero. 

A par"r de esas acciones se iniciará el circuito de control de stock. 

Con respecto al dato del número de transacción que "ene carácter de obligatorio ver mayor información en el apartado Manejo de las transacciones. 

Siempre se retorna código y descripción completa del error. 

El dato del iden"ficador del movimiento que se retorna es un número único que iden"fica el registro del ingreso de la mercadería. 

El dato del id que retorna el método como respuesta será el mismo iden"ficador de la declaración detallada para la mercadería cuando es de origen extranjero y un iden"ficador propio SIMN correspondiente a una solicitud de ingreso para mercadería de origen nacional. 

<mark>public IngresarMercaderiaRta IngresarMercaderia( WSAutenticacionEmpresa argWSAutenticacionEmpresa, IngresarMercaderiaParams argIngresarMercaderiaParams)</mark> 

### **Estructura del método** 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <IngresarMercaderia xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <argWSAutenticacionEmpresa> <Token>string</Token> <Sign>string</Sign> <CuitEmpresaConectada>string</CuitEmpresaConectada> <TipoAgente>string</TipoAgente> <Rol>string</Rol> </argWSAutenticacionEmpresa> <argIngresarMercaderiaParams> <aduana>string</aduana> <lugarOperativo>string</lugarOperativo> <idComprobante>string</idComprobante> <origen>string</origen> <comprobanteAsociado>string</comprobanteAsociado> <transaccion>string</transaccion> <listaMercaderiaIngresada></mark> _<mark>(Array de MercaderiaIngresada)</mark>_ <mark><MercaderiaIngresada></mark> 

Página 10 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0011-01.png)


<mark><NCM>string</NCM> <codProducto>string</codProducto> <descProducto>string</descProducto> <cantidad>decimal</cantidad> <valorUnitarioDol>decimal</valorUnitarioDol> </MercaderiaIngresada> </listaMercaderiaIngresada> </argIngresarMercaderiaParams> </IngresarMercaderia> </soap:Body> </soap:Envelope></mark> 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <IngresarMercaderiaResponse xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <IngresarMercaderiaResult> <id>string</id> <idMovimiento>string</idMovimiento> <ListaErrores></mark> _<mark>(Array de DetalleError)</mark>_ <mark><DetalleError> <Codigo>integer</Codigo> <Descripcion>string</Descripcion> <DescripcionAdicional>string</DescripcionAdicional> </DetalleError> </ListaErrores> <Server>string</Server> <TimeStamp>datetime</TimeStamp> </IngresarMercaderiaResult> </IngresarMercaderiaResponse> </soap:Body> </soap:Envelope></mark> 

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argWSAuten"cacionEmpresa|Información para la conexión.|WSAuten"cacionEmpresa|
||Para mas detalles verAuten"cación /||
||Autorización||
|argIngresarMercaderiaParams|Parámetros específicos del método.|IngresarMercaderiaParams|



||**_IngresarMercaderiaParams_**|||
|---|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|aduana|Código de aduana del depósito.<br>Debe ser una aduana vigente.<br>Los códigos sepueden ver en la tabla de referencia BUR_VIG|C(3)|S|
|lugarOpera"vo|Código de lugar opera"vo (depósito).<br>Debe corresponder a la aduana informada y al CUIT del<br>permisionario.<br>Para esta operación se autorizan los lugares opera"vos “12”.<br>Los códigos sepueden ver en la tabla de referencia LOT|C(5)|S|
|idComprobante|Iden"ficador de la declaración par"cular con la que ingresó a<br>depósito la mercadería extranjera.<br>Obligatorio para mercadería de origen extranjero y prohibido para<br>mercadería de origen nacional|C(16)|-|
|listaMercaderiaIngr<br>esada|Array con el detalle de la mercadería ingreasada a depósito.|Array de<br>Mercaderia|S|



Página 11 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0012-01.png)


|||Ingresada|
|---|---|---|
|transaccion|Numero único que iden"fica la transacción.<br>En cada invocación al método debe remi"rse un número único<br>para esa transacción en par"cular. Este número es manejado por el<br>cliente.|C(30)<br>S|
||Ver mayor información en el apartadoManejo de las<br>transacciones<br>.||



||**_MercaderiaIngresada_**|||
|---|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|NCM|Clasificación arancelaria de la mercadería<br>Ejemplo: 0803.10.00|C(16)|S|
|codProducto|Código deproducto GS1 o similar|C(14)|S|
|descProducto|Descripción del producto.<br>Texto libre.|C(500)|N|
|can"dad|Can"dad de mercadería ingresada al depósito.|N(18,2)|S|
|valorUnitarioDol|Valor unitario de la mercadería en U$S.|N(21,5)|S|



### **Respuesta del método** 

||**_IngresarMercaderiaRta_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|Id|Iden"ficador del comprobante del ingreso de la mercadería.<br>Será el mismo informado en el parámetro de ingreso idComprobante para<br>mercadería de origen extranjero y un código generado SIMN para<br>mercadería de origen nacional|C(16)|
|idMovimiento|Iden"ficador único del movimiento.<br>Este dato será nulo si el código de error es dis"nto de cero|C(10)|
|ListaErrores|Array de errores código/descripción.<br>Si la ejecución del método es correcta se retorna error 0(cero)|Array de<br>DetalleError|
|Server|Iden"ficador del servidorque ejecutó el método|C(16)|
|TimeStamp|Fecha/Hora de ejecución|TimeStamp|



||**_DetalleError_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|Codigo|Código numérico del error.|N(5)|
|Descripcion|Descripción del detalle del error|C(255)|
|DescripcionAdicional|Mayor detalle del error|C(255)|



### **Códigos de error y su descripción** 

A esta lista de errores se suman los propios de la auten"cación / autorización que se informan en la lista <u>de errores de auten"cación.</u> 

|**CÓDIGO**|**DESCRIPCIÓN**|
|---|---|
|0|_Ejecucion exitosa_|
|10566|_Campo xxxxx longitud invalida._|
||Cuando el tamaño de algún campo supera el tamaño máximo esperado.|
|10689|_Estado de la declaracion detallada no valido._|
||Para mercadería de origen extranjero la declaración informada debe estar en estado CANC<br>(cancelado)|
|20001|_Declaracion detallada inexistente_|



Página 12 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0013-01.png)


||Controlque aplicapara mercadería de origen extranjero.|
|---|---|
|21480|_Importador xxxxx no asociado a la declaracion xxxxx_<br>Para mercadería de origen extranjero se valida que el importador de la declaración que ampara el<br>ingreso corresponda al CUIT delpermisionario(CUIT de conexión)|
|21523|_Declaracion xxxxx no habilitada para Tiendas Libres_<br>Si la declaración informada como iden"ficador de comprobante para mercadería extranjera no<br>cumple con los requisitospara ingresar al circuito de control de stock de Tiendas Libres|
|21542|_Lugar opera�vo no habilitado para la operación_<br>El "po de lugar opera"vo no se permite para la operación de ingreso de mercaderías.<br>Al momento de escribir este documento,el único habilitadopara esta operación es “12”|
|30163|_Codigo de aduana xxx inexistente o no vigente_<br>Si el código de 3 dígitos informado en la propiedad Aduana no corresponde a una aduana vigente<br>al día de la fecha|
|31351|_El campo xxxxx no debe ser inferior a xxxxx._<br>Cuando el dato informado es menor al esperado. Aplica a campos numéricos o fechas.|
|31352|_El campo xxxxx no debe ser superior a xxxxx._<br>Cuando el dato informado es mayor al esperado. Aplica a campos numéricos o fechas.|
|41973|_La transaccion xxxxx ya se encuentra en proceso - acceso denegado._<br>Cuando se invoca el método con una transacción solicitada previamente y todavía no ha<br>finalizadopor loque se encuentra enproceso actualmente.|
|42034|_Falta el dato obligatorio xxxxx_<br>Si falta algún atributo/Parámetro obligatorio|
|42300|_Codigo de origen de mercaderia inexistente_<br>El código de origen informado no se encuentra en la tabla de referencia ORIGMERC_DESC|
|42307|_Lugar opera�vo xxxxx invalido_<br>Cuando el código de lugar opera"vo informado no existe o no se encuentra vigente, o no<br>corresponde a la aduana o CUIT del permisionario (CUIT de conexión). Ver que en el mensaje se<br>muestra <código de lugar opera"vo>/<código de aduana>/< CUITpermisionario>|
|42309|_Id de comprobante xxxx ya registrado_<br>Cuando el datoya fue informadopreviamente.|
|42310|_Clasificacion Arancelaria xxxxx de la mercaderia invalida_<br>El código de posición arancelaria NCM es inexistente o no se encuentra vigente al dí de la fecha.<br>Se recuerdaque el formato del dato esperado es el siguiente: 9999.99.99|



## **TRASLADARMERCADERIAS** 

### **Descripción** 

Método con el que se genera el Remito de Tiendas Libres RETL, que permite el traslado de mercaderías entre depósitos de "endas libres pertenecientes al mismo permisionario. Incluye los Vales de Transferencia VATR. 

Se debe invocar a este método para solicitar cualquier traslado mercaderías entre depósitos. Por ejemplo, si se requiere trasladar mercadería desde el depósito de una "enda al Depósito Mayor para proceder a su posterior destrucción o devolución al proveedor se deberá hacer invocando este método. 

En el caso de no haber stock suficiente declarado en el depósito de origen para realizar el traslado de uno o más productos se permi"rá la operación dejando asentado registro por la anomalía. Ante esas situaciones se registra el traslado y se retorna código de error cero acompañado del texto “Existe la posibilidad de que se registre diferencia por stock en nega"vo” como DescripcionAdicional. Mismo comportamiento se producirá cuando se informe el traslado de mercadería que no se encuentre registrada en el stock. 

Página 13 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0014-01.png)


Para los RETL, al aceptarse el traslado y confirmarse la salida de la mercadería por el servicio aduanero se actualizará el stock del depósito de origen restando la can"dad total trasladada, en el caso que exista y haya stock, caso contrario, se registrará una DIFE. Luego, al confirmarse el arribo de la mercadería por el servicio aduanero se actualizará el stock en el depósito de des"no sumando la can"dad efec"vamente arribada. 

Para los VATR la aceptación de la salida y el arribo la hace el servicio aduanero en una única acción con lo que se actualiza el stock de ambos depósitos (si no hay stock para restar, se registrará una DIFE). 

Los registros DIFE generados por stock nega"vo se podrán iden"ficar por el "po de comprobante: RTL (para traslados del "po RETL) y VTR (para traslados del "po VATR). 

El servicio aduanero podrá rechazar un traslado RETL aún no salido, en ese caso el traslado no suma can"dades en el stock del depósito de des"no y tampoco resta en origen. 

Si el RETL ya se encuentra salido pero aún no esta arribado, el servicio aduanero todavía "ene la posibilidad de anular el traslado. En ese caso, se reponen las can"dades en el stock del depósito de origen y no se suma en el des"no. Si existe alguna DIFE asociada a este traslado también se va a anular. 

Los VATR no se pueden anular. 

Con respecto al dato del número de transacción que "ene carácter de obligatorio ver mayor información en el apartado Manejo de las transacciones. 

Siempre se retorna código y descripción completa del error. 

El dato del iden"ficador del movimiento que se retorna es un número único que iden"fica el registro del traslado, tanto en el depósito de origen como en el de des"no. 

<mark>public TrasladarMercaderiaRta TrasladarMercaderia( WSAutenticacionEmpresa argWSAutenticacionEmpresa, TrasladarMercaderiaParams argTrasladarMercaderiaParams)</mark> 

### **Estructura del método** 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <TrasladarMercaderia xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <argWSAutenticacionEmpresa> <Token>string</Token> <Sign>string</Sign> <CuitEmpresaConectada>string</CuitEmpresaConectada> <TipoAgente>string</TipoAgente> <Rol>string</Rol> </argWSAutenticacionEmpresa> <argTrasladarMercaderiaParams> <aduanaOrigen>string</aduanaOrigen> <lugarOperativoOrigen>string</lugarOperativoOrigen> <aduanaDestino>string</aduanaDestino> <lugarOperativoDestino>string</lugarOperativoDestino> <valorTotalMercaderia>decimal</valorTotalMercaderia> <nroPoliza>string</nroPoliza> <nroCarro>string</nroCarro> <tipoTraslado>string</tipoTraslado></mark> 

Página 14 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0015-01.png)


<mark><transaccion>string</transaccion> <listaMercaderiaRETL></mark> _<mark>(Array de MercaderiaRETL)</mark>_ <mark><MercaderiaRETL> <NCM>string</NCM> <codProducto>string</codProducto> <descProducto>string</descProducto> <origen>string</origen> <cantidad>decimal</cantidad> <listaComprobantesRETL></mark> _<mark>(Array de comprobanteRETL)</mark>_ <mark><comprobanteRETL> <idComprobante>string</idComprobante> </comprobanteRETL> </listaComprobantesRETL> </MercaderiaRETL> </listaMercaderiaRETL> </argTrasladarMercaderiaParams> </TrasladarMercaderia> </soap:Body> </soap:Envelope> <?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <TrasladarMercaderiaResponse xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <TrasladarMercaderiasResult> <idRETL>string</idRETL> <idMovimiento>string</idMovimiento> <ListaErrores></mark> _<mark>(Array de DetalleError)</mark>_ <mark><DetalleError> <Codigo>integer</Codigo> <Descripcion>string</Descripcion> <DescripcionAdicional>string</DescripcionAdicional> </DetalleError> </ListaErrores> <Server>string</Server> <TimeStamp>datetime</TimeStamp> </TrasladarMercaderiaResult> </TrasladarMercaderiaResponse> </soap:Body> </soap:Envelope></mark> 

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|ArgWSAuten"cacionEmpresa|Información para la conexión.<br>Para mas detalles verAuten"cación /<br>Autorización|WSAuten"cacionEmpresa|
|argTrasladarMercaderiaParams|Parámetros específicos del método.|TrasladarMercaderiaParams|



||**_TrasladarMercaderiaParams_**<br>|||
|---|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|aduanaOrigen|Código de aduana del depósito de origen del traslado.<br>Debe ser una aduana vigente.<br>Para VATR debe coincidir con aduanaDes"no.<br>Los códigos sepueden ver en la tabla de referencia BUR_VIG|C(3)|S|
|lugarOpera"voOrigen|Código del lugar opera"vo (depósito) desde donde comienza el<br>traslado.<br>Debe ser vigenteycorresponder a la aduana informadayal CUIT|C(5)|S|



Página 15 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0016-01.png)


||del permisionario.<br>Se permiten traslados RETL “12” a “36”, “36” a “12” y “12” a<br>“12”.<br>Se permiten traslados VATR “36” a “36”<br>Los códigos sepueden ver en la tabla de referencia LOT|||
|---|---|---|---|
|aduanaDes"no|Código de aduana del depósito de des"no del traslado.<br>Debe ser una aduana vigente.<br>Para VATR debe coincidir con aduanaOrigen<br>Los códigos sepueden ver en la tabla de referencia BUR_VIG|C(3)|S|
|lugarOpera"voDes"no|Código del lugar opera"vo (depósito) donde finaliza el traslado.<br>Debe ser vigente y corresponder a la aduana informada y al CUIT<br>del permisionario.<br>Los códigos sepueden ver en la tabla de referencia LOT|C(5)|S|
|valorTotalMercaderia|Valor total de la mercadería trasladada.|N(18,2)|S|
|nroPoliza|Número de la póliza flotante del Sistema de Pólizas Electrónicas<br>AFIP.|C(20)|N|
|nroCarro|Número de carro o iden"ficación de los bultos.|C(50)|S|
|"poTraslado|Código de "po de traslado<br>Los códigos se pueden ver en la tabla de referencia<br>TIPOTRSL_DESC|C(4)|S|
|transaccion|Numero único que iden"fica la transacción.<br>En cada invocación al método debe remi"rse un número único<br>para esa transacción en par"cular. Este número es manejado por<br>el cliente.<br>Ver mayor información en el apartadoManejo de las<br>transacciones<br>.|C(30)|S|
|listaMercaderiasRETL|Array con el detalle de las mercaderías que se trasladan.<br>Debe informarse al menos un registro|Array de<br>Mercaderi<br>aRETL|S|



||**_MercaderiaRETL_**|||
|---|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|NCM|Clasificación arancelaria de la mercadería.<br>Formato 9999.99.99|C(16)|S|
|codProducto|Código deproducto GS1 o similar|C(14)|S|
|descProducto|Descripción del producto.<br>Texto libre de hasta 500 caracteres.|C(500)|N|
|origen|Código de origen de la mercadería(nacional o extranjera)|C(3)|S|
|can"dad|Can"dad de mercadería ingresada al depósito|N(18,2)|S|
|listaComprobantesR<br>ETL|Array con el detalle de los comprobantes que deberán coincidir con<br>los informados en el método IngresarMercaderia para la<br>mercadería que se traslada.<br>Verque es no es un dato obligatorio.|Array de<br>Comproban<br>teRETL|N|



||**_ComprobanteRETL_**<br>|||
|---|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|idComprobante|Iden"ficador del comprobante.<br>Número de Par"cular (para mercadería extranjera) o Solicitud de<br>Ingreso (para mercadería nacional) con la cual ingresó la<br>mercadería al Depósito Mayor.|C(50)|S|



### **Respuesta del método** 

Página 16 de 71 

**wges�endaslibres** 

Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0017-02.png)


||**_TrasladarMercaderiaRta_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|idRETL|Iden"ficador del Remito de Tiendas Libres de Impuestos.<br>Será RETL o VATR de acuerdo al "po de traslado indicado en los parámetros de<br>entrada.|C(16)|
|idMovimiento|Iden"ficador único del movimiento.<br>Este dato será nulo si el código de error es dis"nto de cero|C(10)|
|ListaErrores|Array de errores código/descripción.<br>Si la ejecución del método es correcta se retorna error 0(cero)|Array de<br>DetalleError|
|Server|Iden"ficador del servidorque ejecutó el método|C(16)|
|TimeStamp|Fecha/Hora de ejecución|TimeStamp|



||**_DetalleError_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|Codigo|Código numérico del error.|N(5)|
|Descripcion|Descripción del detalle del error|C(255)|
|DescripcionAdicional|Mayor detalle del error|C(255)|



### **Códigos de error y su descripción** 

A esta lista de errores se suman los propios de la auten"cación / autorización que se informan en la lista <u>de errores de auten"cación.</u> 

|**CÓDIGO**|**DESCRIPCIÓN**|
|---|---|
|0|_Ejecucion exitosa_|
|10566|_Campo xxxxx longitud invalida._|
||Cuando el tamaño de algún campo supera el tamaño máximo esperado.|
|21481|_Lugar opera�vo de origen debe diferir del de des�no_<br>Para los vales de transferencia VATR deben coincidir las aduanas de origen y des"no, y diferir los<br>respec"vos lugares opera"vos|
|21482|_Tipo de traslado xxxxx invalido o inexistente_<br>El código de "po de traslado debe ser uno de los incluidos en la tabla de referencia<br>TIPOTRSL_DESC|
|21483|_Aduana de origen y des�no deben ser iguales para el �po de traslado_<br>Control correspondiente a los Vales de Transferencia VATR|
|21542|_Lugar opera�vo no habilitado para la operación_<br>El "po de lugar opera"vo no se permite para la operación de ingreso de mercaderías.<br>Al momento de escribir este documento, están habilitados los traslados RETL de “12” a “12”, de<br>“12” a “36” y de “36” a “12”, y VATR de “36” a “36”.|
|30163|_Codigo de aduana xxx inexistente o no vigente_<br>Si el código de 3 dígitos informado en la propiedad Aduana no corresponde a una aduana vigente<br>al día de la fecha, el código informado debe estar en la tabla de referencia BUR_VIG|
|31351|_El campo xxxxx no debe ser inferior a xxxxx._<br>Cuando el dato informado es menor al esperado. Aplica a campos numéricos o fechas.|
|31352|_El campo xxxxx no debe ser superior a xxxxx._<br>Cuando el dato informado es mayor al esperado. Aplica a campos numéricos o fechas.|
|42034|_Falta el dato obligatorio xxxxx_<br>Si falta algún atributo/Parámetro obligatorio|
|41973|_La transaccion xxxxx ya se encuentra en proceso - acceso denegado._|
||Cuando se invoca el método con una transacción solicitada previamente y todavía no ha<br>finalizado por lo que se encuentra en proceso actualmente.|
|42300|_Codigo de origen de mercaderia inexistente_<br>El código de origen informado no se encuentra en la tabla de referencia ORIGMERC_DESC|
|42307|_Lugar opera�vo xxxxx invalido_<br>Cuando el código de lugar opera"vo informado no existe o no se encuentra vigente,o no|



Página 17 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0018-01.png)


corresponde a la aduana o CUIT del permisionario (CUIT de conexión). Ver que en el mensaje se muestra <código de lugar opera"vo> / <código de aduana> / < CUIT permisionario> 42310 _Clasificacion Arancelaria xxxxx de la mercaderia invalida_ El código de posición arancelaria NCM es inexistente o no se encuentra vigente al dí de la fecha. Se recuerda que el formato del dato esperado es el siguiente: 9999.99.99 

## **VENTAMERCADERIA** 

### **Descripción** 

Método para registrar la venta de mercadería en una "enda. La venta de mercadería implica la reducción del stock del depósito de la "enda. 

En el caso de no haber stock suficiente declarado en el depósito para realizar la venta de uno o más productos se permi"rá la operación dejando asentado registro por la anomalía. Ante esas situaciones se registra la venta y se retorna código de error cero acompañado del texto “Se registra diferencia por stock en nega"vo” como DescripcionAdicional. 

Mismo comportamiento se producirá cuando se informe la venta de mercadería que no se encuentre registrada en el stock. 

En el caso que no haya stock suficiente o no este registrada la mercaderia, se registrará una DIFE. 

Con respecto al dato del número de transacción que "ene carácter de obligatorio ver mayor información en el apartado Manejo de las transacciones. 

Siempre se retorna código y descripción completa del error. 

El dato del iden"ficador del movimiento que se retorna es un número único que iden"fica el registro de la venta. 

<mark>public VentaMercaderiaRta VentaMercaderia( WSAutenticacionEmpresa argWSAutenticacionEmpresa, VentaMercaderiaParams argVentaMercaderiaParams)</mark> 

### **Estructura del método** 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <VentaMercaderia xmlns="ar.gov.afip.dia.serviciosweb.wgestiendasslibres"> <argWSAutenticacionEmpresa> <Token>string</Token> <Sign>string</Sign> <CuitEmpresaConectada>string</CuitEmpresaConectada> <TipoAgente>string</TipoAgente> <Rol>string</Rol> </argWSAutenticacionEmpresa> <argVentaMercaderiaParams> <aduana>string</aduana> <lugarOperativo>string</lugarOperativo> <tipoLocal>string</tipoLocal> <docIdentidad>string</docIdentidad> <nacionalidad>string</nacionalidad> <edad>int</edad> <tipoComprobante>string</tipoComprobante> <nroComprobante>string</nroComprobante></mark> 

Página 18 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0019-01.png)


<mark><indContingencia>string</indContingencia> <nroVuelo>string</nroVuelo> <listaMercaderiaVendida></mark> _<mark>(Array de MercaderiaVendida)</mark>_ <mark><NCM>string</NCM> <codProducto>string</codProducto> <descProducto>string</descProducto> <origen>string</origen> <cantidad>decimal</cantidad> <valorUnitarioDol>decimal</valorUnitarioDol> </listaMercaderiaVendida> <transaccion>string</transaccion> </argVentaMercaderiaParams> </VentaMercaderia> </soap:Body> </soap:Envelope></mark> 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <VentaMercaderiaResponse xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <VentaMercaderiaResult> <idMovimiento>string</idMovimiento> <ListaErrores></mark> _<mark>(Array de DetalleError)</mark>_ <mark><DetalleError> <Codigo>integer</Codigo> <Descripcion>string</Descripcion> <DescripcionAdicional>string</DescripcionAdicional> </DetalleError> </ListaErrores> <Server>string</Server> <TimeStamp>datetime</TimeStamp> </VentaMercaderiaResult> </VentaMercaderiaResponse> </soap:Body> </soap:Envelope></mark> 

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argWSAuten"cacionEmpresa|Información para la conexión.|WSAuten"cacionEmpresa|
||Para mas detalles verAuten"cación /||
||Autorización||
|argVentaMercaderiaParams|Parámetros específicos del método.|VentaMercaderiaParams|



##### **_<mark>VentaMercaderiaParams</mark>_** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|---|---|---|---|
|aduana|Código de aduana del depósito.<br>Debe ser una aduana vigente.<br>Los códigos sepueden ver en la tabla de referencia BUR_VIG|C(3)|S|
|lugarOpera"vo|Código de lugar opera"vo del depósito donde se encontraba la<br>mercadería al momento de efectuarse la venta de la misma<br>(depósito de la "enda).<br>Debe ser vigente y corresponder a la aduana informada y al CUIT<br>del permisionario.<br>Para esta operación se autorizan los lugares opera"vos “36”.<br>Los códigos sepueden ver en la tabla de referencia LOT|C(5)|S|
|"ipoLocal|Códigoque iden"fica si es un local de ingreso o salida.|C(3)|S|



Página 19 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0020-01.png)


||Los códigos sepueden ver en la tabla de referencia TLTIPO_DESC|||
|---|---|---|---|
|docIden"dad|Número depasaporte del cliente ó DNI.|C(16)|S|
|nacionalidad|Código de país de la nacionalidad del cliente.<br>Formato ISO 3166 alfa2.<br>Los códigos se pueden ver en la tabla de referencia PAY_ISO (Se<br>puede indicar QU como “Otrospaises”)|C(2)|S|
|edad|Edad del cliente|N(3)|N|
|"poComprobante|Tipo de comprobante (Factura o Ticket)<br>Los códigos se pueden ver en la tabla de referencia<br>TCOMPVTL_DESC|C(3)|S|
|nroComprobante|Número de Factura o Ticket|C(50)|S|
|indCon"ngencia|Indicador de con"ngencia S/N<br>Los códigos sepueden ver en la tabla de referencia TABON_DESC|C(1)|S|
|nroVuelo|Número de vuelo/aerolínea|C(50)|N|
|listaMercaderiaVen<br>dida|Detalle de la mercadería que se vende.<br>Debe informase al menos un ítem|Array de<br>Mercaderia<br>Vendida|S|
|transaccion|Iden"ficador propio de la transacción.<br>Longitud máxima: 30 caracteres.<br>VerManejo de las Transacciones<br> para mayor información|C(30)|S|



||**_MercaderiaVendida_**|||
|---|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|NCM|Clasificación arancelaria de la mercadería a nivel Nomenclatura<br>Común del Mercosur.<br>Formato 9999.99.99|C(16)|S|
|codProducto|Código deproducto GS1 o similar|C(14)|S|
|descProducto|Descripción del producto.<br>Texto libre de hasta 500 caracteres.|C(500)|N|
|origen|Código de origen de la mercadería (nacional o extranjera)<br>Los códigos se pueden ver en la tabla de referencia<br>ORIGMERC_DESC|C(3)|S|
|can"dad|Can"dad de mercadería ingresada al depósito|N(18,2)|S|
|valorUnitarioDol|Valor unitario de la mercadería en U$S|N(21,5)|S|



### **Respuesta del método** 

||**_VentaMercaderiaRta_**<br>||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|idMovimiento|Iden"ficador único del movimiento.<br>Este dato será nulo si el código de error es dis"nto de cero|String(10)|
|ListaErrores|Array de errores código/descripción.<br>Si la ejecución del método es correcta se retorna error 0(cero)|Array de<br>DetalleError|
|Server|Iden"ficador del servidorque ejecutó el método|C(16)|
|TimeStamp|Fecha/Hora de ejecución|TimeStamp|



||**_DetalleError_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|Codigo|Código numérico del error.|N(5)|
|Descripcion|Descripción del detalle del error|C(255)|
|DescripcionAdicional|Mayor detalle del error|C(255)|



Página 20 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0021-01.png)


### **Códigos de error y su descripción** 

A esta lista de errores se suman los propios de la auten"cación / autorización que se informan en la lista <u>de errores de auten"cación.</u> 

|**CÓDIGO**|**DESCRIPCIÓN**|
|---|---|
|0|_Ejecucion exitosa_|
|10021|_Codigo pais no valido_<br>Validación de la nacionalidad del comprador. Se espera código existente en la tabla de referencia<br>PAY_ISO|
|10566|_Campo xxxxx longitud invalida._<br>Cuando el tamaño de algún campo supera el tamaño máximo esperado.|
|21484|_Tipo de comprobante inexistente_<br>El código de "po de comprobante debe estar incluido en la tabla de referencia TCOMPVTL_DESC|
|21485|_Indicador de con�ngencia invalido_<br>Se espera “S” o “N”|
|21526|_Venta ya registrada xxxxx xxxxx_<br>Cuando se intenta registrar una venta informada previamente.<br>Se evalúan  CUIT permisionario, aduana, lugar opera"vo, NCM, código de producto, "po y<br>número de comprobante.|
|21542|_Lugar opera�vo no habilitado para la operación_<br>El "po de lugar opera"vo no se permite para la operación de venta de mercaderías.<br>Al momento de escribir este documento,el único habilitadopara esta operación es “36”|
|30163|_Codigo de aduana xxx inexistente o no vigente_<br>Si el código de 3 dígitos informado en la propiedad Aduana no corresponde a una aduana vigente<br>al día de la fecha. Los códigos habilitados están en la tabla de referencia BUR_VIG.|
|31351|_El campo xxxxx no debe ser inferior a xxxxx._<br>Cuando el dato informado es menor al esperado. Aplica a campos numéricos o fechas.|
|31352|_El campo xxxxx no debe ser superior a xxxxx._<br>Cuando el dato informado es mayor al esperado. Aplica a campos numéricos o fechas.|
|41973|_La transaccion xxxxx ya se encuentra en proceso - acceso denegado._<br>Cuando se invoca el método con una transacción solicitada previamente y todavía no ha<br>finalizadopor loque se encuentra enproceso actualmente.|
|42034|_Falta el dato obligatorio xxxxx_<br>Si falta algún atributo/Parámetro obligatorio|
|42300|_Codigo de origen de mercaderia inexistente_<br>El código de origen informado no se encuentra en la tabla de referencia ORIGMERC_DESC|
|42301|_Tipo Local inexistente_<br>El código de "po de local informado no se encuentra en la tabla de referencia TLTIPO_DESC|
|42302|_No hay stock disponible para afectar._<br>No alcanza la can"dad de productos registrados en stock para cumplimantar la operación<br>solicitada.|
|42307|_Lugar opera�vo xxxxx invalido_<br>Cuando el código de lugar opera"vo informado no existe o no se encuentra vigente, o no<br>corresponde a la aduana o CUIT del permisionario (CUIT de conexión). Ver que en el mensaje se<br>muestra <código de lugar opera"vo>/<código de aduana>/< CUITpermisionario>|
|42310|_Clasificacion Arancelaria xxxxx de la mercaderia invalida_<br>El código de posición arancelaria NCM es inexistente o no se encuentra vigente al dí de la fecha.<br>Se recuerdaque el formato del dato esperado es el siguiente: 9999.99.99|



## **DESTRUIRMERCADERIA** 

Página 21 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0022-01.png)


### **Descripción** 

Método para informar la destrucción de mercadería afectada a la venta en "endas libres. Implicará la rebaja del stock de la misma en el depósito en que se proceda a su destrucción. 

En los casos en que la mercadería deba trasladarse previamente a su destrucción corresponderá informar entonces primero su traslado con el método TrasladarMercaderia. Luego, con el método DestruirMercadería se  deja registrada la destrucción propiamente dicha de la misma. 

No se permite la destrucción de paquetes de mercaderías que hayan sido armados e informados con el método ArmarPack. Si se intenta una acción de este "po se informará que no hay stock disponible para devolver. 

Con respecto al dato del número de transacción que "ene carácter de obligatorio ver mayor información en el apartado Manejo de las transacciones. 

Siempre se retorna código y descripción completa del error. 

El dato del iden"ficador del movimiento que se retorna es un número único que iden"fica el registro de la destrucción de la mercadería. 

<mark>public DestruirMercaderiaRta AnularVenta( WSAutenticacionEmpresa argWSAutenticacionEmpresa, DestruirMercaderiaParams argDestruirMercaderiaParams)</mark> 

### **Estructura del método** 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <DestruirMercaderia xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <argWSAutenticacionEmpresa> <Token>string</Token> <Sign>string</Sign> <CuitEmpresaConectada>string</CuitEmpresaConectada> <TipoAgente>string</TipoAgente> <Rol>string</Rol> </argWSAutenticacionEmpresa> <argDestruirMercaderiaParams> <aduana>string</aduana> <lugarOperativo>string</lugarOperativo> <idComprobante>string</idComprobante> <listaMercaderiaDestruida></mark> _<mark>(Array de MercaderiaDestruida)</mark>_ <mark><NCM>string</NCM> <codProducto>string</codProducto> <descProducto>string</descProducto> <origen>string</origen> <cantidad>decimal</cantidad> <listaMercaderiaDestruida> <transaccion>string</transaccion> </argDestruirMercaderiaParams> </DestruirMercaderia> </soap:Body> </soap:Envelope></mark> 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> 

Página 22 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0023-01.png)


<mark><soap:Body> <DestruirMercaderiaResponse xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <DestruirMercaderiaResult> <idMovimiento>string</idMovimiento> <ListaErrores></mark> _<mark>(Array de DetalleError)</mark>_ <mark><DetalleError> <Codigo>integer</Codigo> <Descripcion>string</Descripcion> <DescripcionAdicional>string</DescripcionAdicional> </DetalleError> </ListaErrores> <Server>string</Server> <TimeStamp>datetime</TimeStamp> </DestruirMercaderiaResult> </DestruirMercaderiaResponse> </soap:Body> </soap:Envelope></mark> 

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argWSAuten"cacionEmpresa|Información para la conexión.|WSAuten"cacionEmpresa|
||Para mas detalles ver Auten"cación /||
||Autorización||
|argDestruirMercaderiaParams|Parámetros específicos del método.|DestruirMercaderiaParams|



||**_DestruirMercaderiaParams_**|||
|---|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|aduana|Código de aduana del depósito.<br>Debe ser una aduana vigente.<br>Los códigos sepueden ver en la tabla de referencia BUR_VIG|C(3)|S|
|lugarOpera"vo|Código de lugar opera"vo del depósito donde se encontraba la<br>mercadería al momento de efectuarse la destrucción de la misma.<br>Debe corresponder a la aduana informada y al CUIT del<br>permisionario.<br>Para esta operación se autorizan los lugares opera"vos “12”.<br>Los códigos sepueden ver en la tabla de referencia LOT|C(5)|S|
|idComprobante|Número de Acta de Destrucción o Acta de Baja|C(50)|S|
|listaMercaderiaDest<br>ruida|Detalle de los ítems de mercadería que se destruye.<br>Debe informarse al menos un ítem.|Array de<br>Mercaderia<br>Destruida|S|
|transaccion|Iden"ficador propio de la transacción.<br>VerManejo de las Transacciones<br> para mayor información|C(30)|S|



||**_MercaderiaDestruida_**|||
|---|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|NCM|Clasificación arancelaria de la mercadería a nivel Nomenclatura<br>Común del Mercosur.<br>Formato 9999.99.99|C(16)|S|
|codProducto|Código deproducto GS1 o similar|C(14)|S|
|descProducto|Descripción del producto.<br>Texto libre de hasta 500 caracteres.|C(500)|N|
|can"dad|Can"dad de mercadería ingresada al depósito.|N(18,2)|S|



### **Respuesta del método** 

Página 23 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0024-01.png)


||**_DestruirMercaderiaRta_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|idMovimiento|Iden"ficador único del movimiento.<br>Este dato será nulo si el código de error es dis"nto de cero|C(10)|
|ListaErrores|Array de errores código/descripción.<br>Si la ejecución del método es correcta se retorna error 0(cero)|Array de<br>DetalleError|
|Server|Iden"ficador del servidorque ejecutó el método|C(16)|
|TimeStamp|Fecha/Hora de ejecución|TimeStamp|



||**_DetalleError_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|Codigo|Código numérico del error.|C(5)|
|Descripcion|Descripción del detalle del error|C(255)|
|DescripcionAdicional|Mayor detalle del error|C(255)|



### **Códigos de error y su descripción** 

A esta lista de errores se suman los propios de la auten"cación / autorización que se informan en la lista <u>de errores de auten"cación.</u> 

|**CÓDIGO**|**DESCRIPCIÓN**|
|---|---|
|0|_Ejecucion exitosa_|
|10566|_Campo xxxxx longitud invalida._<br>Cuando el tamaño de algún campo supera el tamaño máximo esperado.|
|21542|_Lugar opera�vo no habilitado para la operación_<br>El "po de lugar opera"vo no se permite para la operación de destrucción de mercaderías.<br>Al momento de escribir este documento,el único habilitadopara esta operación es “12”|
|30163|_Codigo de aduana xxx inexistente o no vigente_<br>Si el código de 3 dígitos informado en la propiedad Aduana no corresponde a una aduana vigente<br>al día de la fecha,ver la lista de códigos vigentes en la tabla de referencia BUR_VIG|
|31351|_El campo xxxxx no debe ser inferior a xxxxx._<br>Cuando el dato informado es menor al esperado. Aplica a campos numéricos o fechas.|
|31352|_El campo xxxxx no debe ser superior a xxxxx._<br>Cuando el dato informado es mayor al esperado. Aplica a campos numéricos o fechas.|
|41973|_La transaccion xxxxx ya se encuentra en proceso - acceso denegado._<br>Cuando se invoca el método con una transacción solicitada previamente y todavía no ha<br>finalizadopor loque se encuentra enproceso actualmente.|
|42300|_Codigo de origen de mercaderia inexistente_<br>El código de origen informado no se encuentra en la tabla de referencia ORIGMERC_DESC|
|42302|_No hay stock disponible para afectar._<br>Si la can"dad informada para la destrucción supera las can"dades registradas en stock para la<br>mercadería.<br>En caso que el código de producto informado corresponda a un pack siempre retornará este<br>mensajeporque no aplica la destrucción de mercadería agrupada en unpack.|
|42303|_Producto inexistente para la combinacion CUIT-Aduana-Lugar Opera�vo._<br>La relación no se encuentra registrada.|
|42034|_Falta el dato obligatorio xxxxx_<br>Si falta algún atributo/Parámetro obligatorio|
|42305|_Id de comprobante xxxxx inexistente_<br>Iden"ficador de comprobante no registrado|
|42307|_Lugar opera�vo xxxxx invalido_<br>Cuando el código de lugar opera"vo informado no existe o no se encuentra vigente,o no|



Página 24 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0025-01.png)


corresponde a la aduana o CUIT del permisionario (CUIT de conexión). Ver que en el mensaje se muestra <código de lugar opera"vo> / <código de aduana> / < CUIT permisionario> 42310 _Clasificacion Arancelaria xxxxx de la mercaderia invalida_ El código de posición arancelaria NCM es inexistente o no se encuentra vigente al dí de la fecha. Se recuerda que el formato del dato esperado es el siguiente: 9999.99.99 

## **DEVOLVERMERCADERIA** 

### **Descripción** 

Método para informar la devolución al proveedor de mercadería afectada a la venta en "endas libres. Implicará la rebaja del stock de la misma en el depósito en que se proceda a su devolución. Al igual que lo indicado para el método DestruirMercaderia, cuando la mercadería deba trasladarse entre depósitos para proceder a su devolución corresponderá informar entonces primero su traslado con el método TrasladarMercaderia. 

No se permite la devolución de paquetes de mercaderías armados e informados con el método ArmarPack. Si se intenta una acción de este "po se informará que no hay stock disponible para devolver. 

En el parámetro idComprobante es obligatorio y debe informarse allí el iden"ficador del reembarco para mercadería de origen extranjero y el número de trámite SITA MUELA para mercadería de origen nacional. 

El parámetro idActa "ene carácter de opta"vo y se informa el dato correspondiente al acta que ampara la baja por devolución. 

Con respecto al dato del número de transacción que "ene carácter de obligatorio ver mayor información en el apartado Manejo de las transacciones. 

Siempre se retorna código y descripción completa del error. 

El dato del iden"ficador del movimiento que se retorna es un número único que iden"fica el registro de la devolución de la mercadería. 

<mark>public DevolverMercaderiaRta DevolverMercaderia( WSAutenticacionEmpresa argWSAutenticacionEmpresa, DevolverMercaderiaParams argDevolverMercaderiaParams)</mark> 

### **Estructura del método** 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <DevolverMercaderia xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <argWSAutenticacionEmpresa> <Token>string</Token> <Sign>string</Sign> <CuitEmpresaConectada>string</CuitEmpresaConectada> <TipoAgente>string</TipoAgente> <Rol>string</Rol> </argWSAutenticacionEmpresa> <argDevolverMercaderiaParams> <aduana>string</aduana> <lugarOperativo>string</lugarOperativo> <origen>string</origen></mark> 

Página 25 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0026-01.png)


<mark><idComprobante>string</idComprobante> <idActa>string</idActa> <listaMercaderiaDevuelta></mark> _<mark>(Array de MercaderiaDevuelta)</mark>_ <mark><NCM>string</NCM> <codProducto>string</codProducto> <descProducto>string</descProducto> <cantidad>decimal</cantidad> <listaMercaderiaDevuelta> <transaccion>long</transaccion> </argDevolverMercaderiaParams> </DevolverrMercaderia> </soap:Body> </soap:Envelope> <?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <DevolverMercaderiaResponse xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <DevolverMercaderiaResult> <idMovimiento>string</idMovimiento> <ListaErrores></mark> _<mark>(Array de DetalleError)</mark>_ <mark><DetalleError> <Codigo>integer</Codigo> <Descripcion>string</Descripcion> <DescripcionAdicional>string</DescripcionAdicional> </DetalleError> </ListaErrores> <Server>string</Server> <TimeStamp>datetime</TimeStamp> </DevolverMercaderiaResult> </DevolverMercaderiaResponse> </soap:Body> </soap:Envelope></mark> 

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argWSAuten"cacionEmpresa|Información para la conexión.|WSAuten"cacionEmpresa|
||Para mas detalles verAuten"cación /||
||Autorización||
|argDevolverMercaderiaParams|Parámetros específicos del método.|DevolverMercaderiaParams|



||**_DevolverMercaderiaParams_**|||
|---|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|aduana|Código de aduana del depósito.<br>Debe ser una aduana vigente.<br>Los códigos sepueden ver en la tabla de referencia BUR_VIG|C(3)|S|
|lugarOpera"vo|Código de lugar opera"vo del depósito donde se encuentra la<br>mercadería que es devuelta al proveedor.<br>Debe estar vigente y corresponder a la aduana informada y al CUIT<br>del permisionario.<br>Para esta operación se autorizan los lugares opera"vos “12”.<br>Los códigos sepueden ver en la tabla de referencia LOT|C(5)|S|
|origen|Código de origen de la mercadería (nacional o extranjera)<br>Los códigos sepueden ver en la tabla de referencia ORIGMERC_DESC|C(3)|S|
|idComprobante|Iden"ficador del reembarco RE01 para mercadería extranjera.<br>Número de trámite SITA MUELApara mercadería de origen nacional|C(16)|S|



Página 26 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0027-01.png)


|idActa|Número de acta de baja|C(50)|N|
|---|---|---|---|
|listaMercaderiaDev|Detalle de los ítems de mercadería que se devuelven.|Array de|S|
|uelta|Debe informarse al menos un ítem.|Mercade||
|||riaDevue<br>lta||
|transaccion|Iden"ficador propio de la transacción.<br>VerManejo de las Transacciones<br> para mayor información|C(30)|S|



||**_MercaderiaDevuelta_**|||
|---|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|NCM|Clasificación arancelaria de la mercadería a nivel Nomenclatura<br>Común del Mercosur.<br>Formato 9999.99.99|C(16)|S|
|codProducto|Código de producto GS1 o similar|C(14)|S|
|descProducto|Descripción del producto.<br>Texto libre de hasta 500 caracteres.|C(500)|N|
|can"dad|Can"dad de mercadería ingresada al depósito.|N(18,2)|S|



### **Respuesta del método** 

||**_DevolverMercaderiaRta_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|idMovimiento|Iden"ficador único del movimiento.<br>Este dato será nulo si el código de error es dis"nto de cero|C(10)|
|ListaErrores|Array de errores código/descripción.<br>Si la ejecución del método es correcta se retorna error 0(cero)|Array de<br>DetalleError|
|Server|Iden"ficador del servidorque ejecutó el método|C(16)|
|TimeStamp|Fecha/Hora de ejecución|TimeStamp|



||**_DetalleError_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|Codigo|Código numérico del error.|N(5)|
|Descripcion|Descripción del detalle del error|C(255)|
|DescripcionAdicional|Mayor detalle del error|C(255)|



### **Códigos de error y su descripción** 

A esta lista de errores se suman los propios de la auten"cación / autorización que se informan en la lista 

<u>de errores de auten"cación.</u> 

|**CÓDIGO**|**DESCRIPCIÓN**|
|---|---|
|0|_Ejecucion exitosa_|
|10566|_Campo xxxxx longitud invalida._<br>Cuando el tamaño de algún campo supera el tamaño máximo esperado.|
|20001|_Declaracion detallada inexistente_<br>La declaración informada como comprobante (mercadería de origen extranjero) no se encuentra<br>registrada en el SIM|
|21251|_Estado de la declaracion xxxxx invalido: debe estar xxxxx_<br>Para mercadería de origen extranjero el comprobante corresponde a una declaración detallada<br>cuyo estado debe ser CANC(cancelado)|
|21480|_Importador xxxxx no asociado a la declaracion xxxxx_<br>Para mercadería de origen extranjero se validaque la declaración informada como comprobante|



Página 27 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0028-01.png)


||se corresponda con el CUIT delpermisionario(CUIT de la empresa de conexión)|
|---|---|
|21486|_Tramite SITA xxxxx - Tipo de tramite invalido_<br>Para mercadería de origen nacional corresponde informar como comprobante un trámite de SITA<br>MUELA.|
|21487|_Tramite SITA xxxxx inexistente_<br>Para mercadería de origen nacional. El iden"ficador del comprobante no corresponde a un<br>trámite SITA registrado en el SIM.|
|21498|_CUIT xxxxx no asociado al tramite SITA xxxxx_<br>Control que aplica a la devolución de mercadería de origen nacional. El trámite de SITA MUELA<br>debe haber sido presentado por el CUIT de la empresa del Permisionario (CUIT de la empresa de<br>conexión)|
|21506|_Tramite SITA xxxxx no �ene estado APROBADO_<br>El número de trámite SITA informado como comprobante para la mercadería de origen nacional<br>debe estar aprobado.|
|21507|_El nro de Tramite SITA xxxxx ya fue u�lizado_<br>Si el número de trámite SITA informado como comprobante para la mercadería de origen<br>nacionalya fue u"lizado en alguna devoluciónprevia.|
|21542|_Lugar opera�vo no habilitado para la operación_<br>El "po de lugar opera"vo no se permite para la operación de devolución de mercaderías.<br>Al momento de escribir este documento,el único habilitadopara esta operación es “12”|
|30163|_Codigo de aduana xxx inexistente o no vigente_<br>Si el código de 3 dígitos informado en la propiedad Aduana no corresponde a una aduana vigente<br>al día de la fecha,ver los códigos de aduanas vigentes en la tabla de referencia BUR_VIG|
|31351|_El campo xxxxx no debe ser inferior a xxxxx._<br>Cuando el dato informado es menor al esperado. Aplica a campos numéricos o fechas.|
|31352|_El campo xxxxx no debe ser superior a xxxxx._<br>Cuando el dato informado es mayor al esperado. Aplica a campos numéricos o fechas.|
|41973|_La transaccion xxxxx ya se encuentra en proceso - acceso denegado._<br>Cuando se invoca el método con una transacción solicitada previamente y todavía no ha<br>finalizadopor loque se encuentra enproceso actualmente.|
|42034|_Falta el dato obligatorio xxxxx_<br>Si falta algún atributo/Parámetro obligatorio|
|42300|_Codigo de origen de mercaderia inexistente_<br>El código de origen informado no se encuentra en la tabla de referencia ORIGMERC_DESC|
|42302|_No hay stock disponible para afectar._<br>Si la can"dad informada para la devolución supera las can"dades registradas en stock para la<br>mercadería.<br>En caso que el código de producto informado corresponda a un pack siempre retornará este<br>mensajeporque no aplica la devolución de mercadería agrupada en unpack.|
|42303|_Producto inexistente para la combinacion CUIT-Aduana-Lugar Opera�vo._<br>La relación no se encuentra registrada.|
|42307|_Lugar opera�vo xxxxx invalido_<br>Cuando el código de lugar opera"vo informado no existe o no se encuentra vigente, o no<br>corresponde a la aduana o CUIT del permisionario (CUIT de conexión). Ver que en el mensaje se<br>muestra <código de lugar opera"vo>/<código de aduana>/< CUITpermisionario>|
|42310|_Clasificacion Arancelaria xxxxx de la mercaderia invalida_<br>El código de posición arancelaria NCM es inexistente o no se encuentra vigente al dí de la fecha.<br>Se recuerdaque el formato del dato esperado es el siguiente: 9999.99.99|
|99024|_No existe parametro xxxxx_<br>Error interno en tablas paramétricas o de códigos esperados de trámite SITA. En caso de recibir<br>este mensaje contactarse con el área de Sistemas Aduaneros de AFIPpara dar aviso.|



## **REGISTRARNOTADEBITOCREDITO** 

Página 28 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0029-01.png)


### **Descripción** 

Método para informar las notas de crédito y de débito emi"das a par"r de ventas previas que habían sido informadas con el método VentaMercaderia. 

Las notas de débito se registran para no"ficar al comprador del incremento del valor de una factura previa, y no "enen incidencia en el stock de la mercadería. 

Las notas de crédito anulan una factura previa o parte de ella, con la consecuente reposición del producto en el stock (alta de stock). 

La devolución de la mercadería puede hacerse en un punto dis"nto al de origen de la venta, el cual debe ser especificado en los parámetros opcionales de aduanaDes"no y lugarOpera"voDes"no. En caso de que estos 2 parámetros estén vacíos, se toma el punto de origen de la venta como punto de devolución. Solo se pueden hacer registros y devoluciones en locales de venta. 

Con respecto al dato del número de transacción que "ene carácter de obligatorio ver mayor información en el apartado Manejo de las transacciones. 

Siempre se retorna código y descripción completa del error. 

El dato del iden"ficador del movimiento que se retorna es un número único que iden"fica el registro de la nota de crédito o débito. 

<mark>public RegistrarNotaDebitoCreditoRta RegistrarNotaDebitoCredito( WSAutenticacionEmpresa argWSAutenticacionEmpresa, RegistrarNotaDebitoCreditoParams argRegistrarNotaDebitoCreditoParams)</mark> 

### **Estructura del método** 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <RegistrarNotaDebitoCredito xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <argWSAutenticacionEmpresa> <Token>string</Token> <Sign>string</Sign> <CuitEmpresaConectada>string</CuitEmpresaConectada> <TipoAgente>string</TipoAgente> <Rol>string</Rol> </argWSAutenticacionEmpresa> <argRegistrarNotaDebitoCreditoParams> <aduana>string</aduana> <lugarOperativo>string</lugarOperativo> <aduanaDestino>string</aduanaDestino> <lugarOperativoDestino>string</lugarOperativoDestino> <tipoComprobante>string</tipoComprobante> <nroComprobante>string</nroComprobante> <fechaComprobante>datetime</fechaComprobante> <tipoComprobanteAsociado>string</tipoComprobanteAsociado> <nroComprobanteAsociado>string</nroComprobanteAsociado> <tipoLocal>string</tipoLocal> <indContingencia>string</indContigencia> <listaMercaderiaNotaDebitoCredito></mark> _<mark>(Array de MercaderiaNotaDebitoCredito)</mark>_ <mark><NCM>string</NCM> <codProducto>string</codProducto> <descProducto>string</descProducto> <origen>string</origen> <cantidad>decimal</cantidad> <valorUnitarioDol>decimal</valorUnitarioDol> </listaMercaderiaNotaDebitoCredito> <transaccion>string</transaccion> </argRegistrarNotaDebitoCreditoParams> </RegistrarNotaDebitoCredito></mark> 

Página 29 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0030-01.png)


<mark></soap:Body> </soap:Envelope> <?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body></mark> <RegistrarNotaDebitoCreditoResponse xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <mark><RegistrarNotaDebitoCreditoResult> <idMovimiento>string</idMovimiento> <ListaErrores></mark> _<mark>(Array de DetalleError)</mark>_ <mark><DetalleError> <Codigo>integer</Codigo> <Descripcion>string</Descripcion> <DescripcionAdicional>string</DescripcionAdicional> </DetalleError> </ListaErrores> <Server>string</Server> <TimeStamp>datetime</TimeStamp> </RegistrarNotaDebitoCreditoResult> </RegistrarNotaDebitoCreditoResponse> </soap:Body> </soap:Envelope></mark> 

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argWSAuten"cacionEmpresa|Información para la conexión.<br>Para mas detalles verAuten"cación /<br>Autorización|WSAuten"cacionEmpresa|
|argRegistrarNotaDebitoCreditoP<br>arams|Parámetros específicos del método.|RegistrarNotaDebitoCreditoParams|



||**_RegistrarNotaDebitoCreditoParams_**|||
|---|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|aduana|Código de aduana del depósito.<br>Debe ser una aduana vigente.<br>Los códigos sepueden ver en la tabla de referencia BUR_VIG|C(3)|S|
|lugarOpera"vo|Código de lugar opera"vo del depósito donde se encontraba la<br>mercadería al momento de efectuarse la venta de la misma<br>(depósito de la "enda).<br>Debe ser vigente y corresponder a la aduana informada y al CUIT del<br>permisionario.<br>Para esta operación se autorizan los lugares opera"vos “36”.<br>Los códigos sepueden ver en la tabla de referencia LOT|C(5)|S|
|aduanaDes"no|Código de aduana del depósito en donde se hace la devolución.<br>En el caso de ser vacío y si lugarOpera"voDes"no es vacío también,<br>toma el valor del atributo aduana<br>Debe ser una aduana vigente.<br>Los códigos sepueden ver en la tabla de referencia BUR_VIG|C(3)|N|
|lugarOpera"voDes"<br>no|Código de lugar opera"vo del depósito donde se hace la devolución.<br>En el caso de ser vacío y aduanaDes"no es vacío también, toma el<br>valor de atributo lugarOpera"vo.<br>Debe ser vigente y corresponder a la aduana informada y al CUIT del<br>permisionario.<br>Para esta operación se autorizan los lugares opera"vos “36”.|C(5)|N|



Página 30 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0031-01.png)


||Los códigos sepueden ver en la tabla de referencia LOT||
|---|---|---|
|"poComprobante|Tipo de comprobante (Nota de Débito o Crédito)<br>Los códigos se pueden ver en la tabla de referencia<br>TCOMPDCTL_DESC|C(3)<br>S|
|nroComprobante|Número de Nota de Débito o Crédito|C(50)<br>S|
|fechaComprobante|Fecha de emisión de la Nota de Débito o Crédito|DateTime<br>S|
|"poComprobanteAs<br>ociado|Tipo de comprobante asociado por la venta previa (Factura o Ticket)<br>Los códigos sepueden ver en la tabla de referencia TCOMPVTL_DESC|C(3)<br>S|
|nroComprobanteAs<br>ociado|Número de Factura o Ticket asociado a la  nota de débito o crédito|C(50)<br>S|
|"ipoLocal|Código que iden"fica si es un local de ingreso o salida.<br>Los códigos sepueden ver en la tabla de referencia TLTIPO_DESC|C(3)<br>S|
|indCon"ngencia|Indicador de con"ngencia S/N<br>Los códigos sepueden ver en la tabla de referencia TABON_DESC|C(1)<br>S|
|listaMercaderiaNot<br>aDebitoCredito|Array con el detalle de la mercadería afectada a la nota de Débito o<br>Crédito.<br>Debe informase al menos un ítem|Array de<br>Mercader<br>iaNotaDe<br>bitoCredit<br>o<br>S|
|transaccion|Iden"ficador propio de la transacción.<br>VerManejo de las Transacciones<br> para mayor información|C(30)<br>S|



||**_MercaderiaNotaDebitoCredito_**|||
|---|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|NCM|Clasificación arancelaria de la mercadería a nivel Nomenclatura<br>Común del Mercosur.<br>Formato 9999.99.99|C(16)|S|
|codProducto|Código deproducto GS1 o similar|C(14)|S|
|descProducto|Descripción del producto.<br>Texto libre de hasta 500 caracteres.|C(500)|N|
|origen|Código de origen de la mercadería (nacional o extranjera)<br>Los códigos sepueden ver en la tabla de referencia ORIGMERC_DESC|C(3)|S|
|can"dad|Can"dad de mercadería afectada a la Nota de Débito/Crédito.|N(18,2)|S|
|valorUnitarioDol|Valor unitario de la mercadería en U$S|N(21,2)|S|



### **Respuesta del método** 

||**_RegistrarNotaDebitoCreditoRta_**<br>||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|idMovimiento|Iden"ficador único del movimiento.<br>Este dato será nulo si el código de error es dis"nto de cero|C(10)|
|ListaErrores|Array de errores código/descripción.<br>Si la ejecución del método es correcta se retorna error 0(cero)|Array de<br>DetalleError|
|Server|Iden"ficador del servidorque ejecutó el método|C(16)|
|TimeStamp|Fecha/Hora de ejecución|TimeStamp|



||**_DetalleError_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|Codigo|Código numérico del error.|N(5)|
|Descripcion|Descripción del detalle del error|C(255)|
|DescripcionAdicional|Mayor detalle del error|C(255)|



Página 31 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0032-01.png)


### **Códigos de error y su descripción** 

A esta lista de errores se suman los propios de la auten"cación / autorización que se informan en la lista <u>de errores de auten"cación.</u> 

|**CÓDIGO**|**DESCRIPCIÓN**|
|---|---|
|0|_Ejecucion exitosa_|
|10566|_Campo xxxxx longitud invalida._<br>Cuando el tamaño de algún campo supera el tamaño máximo esperado.|
|21345|_Si se informa xxxxx debe informarse xxxxx_<br>Si informa aduanaDes"no debe informarse lugarOpera"voDes"no. Si informa<br>lugarOpera"voDes"no debe informarse aduanaDes"no.|
|21484|_Tipo de comprobante inexistente xxxxx_<br>El código de "po de comprobante de la nota de crédito/débito o de la venta asociada debe estar<br>incluido en la respec"va tabla de referencia TCOMPDCTL_DESCyTCOMPVTL_DESC|
|21485|_Indicador de con�ngencia invalido_<br>Se espera “S” o “N”|
|21488|_Venta previa no registrada xxxxx xxxxx_<br>La información remi"da respecto a la venta previa asociada ("po y número de comprobante) no<br>se encuentra registrada. La venta previa debe haber sido informada oportunamente con el<br>método VentaMercaderia.|
|21489|_Error inesperado: Venta previa duplicada xxxxx xxxxx_<br>Situación inesperada|
|21490|_La can�dad informada no puede ser mayor a xxxxx_<br>La can"dad disponible para afectar en una nota de crédito es la registrada en la venta menos la<br>suma de las notas de creditoprevias asociadas a la misma venta.|
|21524|_Ya se devolvio la totalidad de la venta xxxxx_<br>Cuando se intenta aplicar una nota de crédito a una factura correspondiente a una venta que ya<br>se ha devuelto en su totalidad.<br>En otras palabras, la suma de las can"dades de las notas de crédito anteriores iguala al total de la<br>factura informada como comprobante asociado.|
|21525|_Tipo de comprobante asociado inexistente xxxxx_<br>Si el código de "po de comprobante asociado informado no se encuentra incluido en la tabla de<br>referencia TCOMPVTL_DESC|
|21542|_Lugar opera�vo no habilitado para la operación_<br>El "po de lugar opera"vo no se permite para la operación de registro de notas de crédito/débito.<br>Al momento de escribir este documento, el único habilitado para esta operación es “36” (origen<br>de ventaydes"no)|
|30163|_Codigo de aduana xxx inexistente o no vigente_<br>Si el código de 3 dígitos informado en la propiedad Aduana no corresponde a una aduana vigente<br>al día de la fecha,ver códigos de aduana vigentes en la tabla de referencia BUR_VIG.|
|31351|_El campo xxxxx no debe ser inferior a xxxxx._<br>Cuando el dato informado es menor al esperado. Aplica a campos numéricos o fechas.|
|31352|_El campo xxxxx no debe ser superior a xxxxx._<br>Cuando el dato informado es mayor al esperado. Aplica a campos numéricos o fechas.|
|41973|_La transaccion xxxxx ya se encuentra en proceso - acceso denegado._<br>Cuando se invoca el método con una transacción solicitada previamente y todavía no ha<br>finalizadopor loque se encuentra enproceso actualmente.|
|42034|_Falta el dato obligatorio xxxxx_<br>Si falta algún atributo/Parámetro obligatorio|
|42300|_Codigo de origen de mercaderia inexistente_<br>El código de origen informado no se encuentra en la tabla de referencia ORIGMERC_DESC|
|42301<br>42307|_Tipo Local inexistente_<br>El código de "po de local informado no se encuentra en la tabla de referencia TLTIPO_DESC<br>_Lugar opera�vo xxxxx invalido_|



Página 32 de 71 

**wges�endaslibres** 

Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0033-02.png)


Cuando el código de lugar opera"vo informado no existe o no se encuentra vigente, o no corresponde a la aduana o CUIT del permisionario (CUIT de conexión). Ver que en el mensaje se muestra <código de lugar opera"vo> / <código de aduana> / < CUIT permisionario> 42310 _Clasificacion Arancelaria xxxxx de la mercaderia invalida_ El código de posición arancelaria NCM es inexistente o no se encuentra vigente al dí de la fecha. Se recuerda que el formato del dato esperado es el siguiente: 9999.99.99 

## **ARMARPACK** 

### **Descripción** 

Con este método se registran los armados de “packs” o paquetes que reúnen bajo un único código de producto un conjunto de otra mercadería en stock. 

La creación de packs de productos implica cambios en el stock ya que reducen la can"dad par"cular de cada uno de los productos que conforman cada ítem del pack e incorporan el pack como producto en sí. 

Se valida la existencia de stock suficiente de cada producto ítem del pack requerida para conformar los packs solicitados en el depósito (aduana + lugar opera"vo) donde se realice la acción. 

Los nuevos productos generados a par"r del estos “packs” no aplican a los métodos DestruirMercaderia y DevolverMercaderia. 

Los paquetes registrados con este método que no hayan sido vendidos se pueden posteriormente desarmar y esta acción se informará mediante el método DesarmarPack. 

No se permite armar nuevos packs cuyo código de producto (código del pack) haya sido u"lizado previamente con diferente aduana, lugarOpera"vo, NCM u origen. Por lo tanto, para crear nuevos paquetes iguales a otros ya creados previamente para adicionarlos al stock, se deberá asignar un codProducto diferente a los que ya se hayan registrado. Tampoco se permite la creación de un pack conformado  por otros packs: los ítems individuales de mercadería que conforman cada pack nunca podrán ser packs creados previamente. 

Lo que sí se puede hacer es adicionar mas can"dad de paquetes a un pack definido previamente. En ese caso al invocar el método ArmarPack para agregar estos nuevos paquetes se deberá informar en forma completa idén"co detalle del pack que la primera vez, tanto en la cabecera como en los ítems que lo conforman, con la obvia salvedad del valor unitario y la can"dad de packs que se están armando en esta nueva oportunidad. 

#### Ejemplos: 

|PACK1 (registrado)|PACK2|PACK3|PACK4|PACK1 (adición)|
|---|---|---|---|---|
|**Cabecera**|**Cabecera**|**Cabecera**|**Cabecera**|**Cabecera**|
|*Aduana1|Aduana1|Aduana1|Aduana1|Aduana1|
|*Lugop1|Lugop1|Lugop1|Lugop1|Lugop1|
|*NCM1|NCM1|NCM1|NCM1|NCM1|
|*CodProd1|CodProd1|CodProd1|CodProd4|CodProd1|
|*Origen1|Origen1|Origen1|Origen1|Origen1|
|Can"dad=10|Can"dad=10|Can"dad=10|Can"dad=20|Can"dad=50|
|Valor=100|Valor=100|Valor=100|Valor=500|Valor=120|
|**item1**|**item1**|**item1**|**item1**|**item1**|
|*NCM-I1=NCM1|NCM-I1=NCM1|NCM-I1=NCM1|NCM-I1=NCM1|NCM-I1=NCM1|



Página 33 de 71 

Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 

##### **wges�endaslibres** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0034-02.png)


|*CodProd-I1<br>*Origen-I1=Origen1<br>*Can"dad=3|CodProd-I1<br>Origen-I1=Origen1<br>Can"dad=4|CodProd-I1<br>Origen-I1=Origen1<br>Can"dad=3|CodProd-I1<br>Origen-I1=Origen1<br>Can"dad=4|CodProd-I1<br>Origen-I1=Origen1<br>Can"dad=3|
|---|---|---|---|---|
|**item2**|**item2**||**item2**|**item2**|
|*NCM-I2|NCM-I2||NCM-I2|NCM-I2|
|*CodProd-I2|CodProd-I2||CodProd-I2|CodProd-I2|
|*Origen-I2|Origen-I2||Origen-I2|Origen-I2|
|*Can"dad=5|Can"dad=5||Can"dad=5|Can"dad=5|
||_No se permite_<br>_porque hay una_<br>_diferencia en la_<br>_can�dad de_<br>_unidades del ítem1_<br>_que forma parte del_<br>_pack_|_No se permite_<br>_porque falta uno_<br>_de los items_|_Si se permite_<br>_porque es un_<br>_nuevo código de_<br>_producto._<br>_Se crea un nuevo_<br>_pack de_<br>_mercadería._|_Si se permite ya que_<br>_coinciden todos los_<br>_campos señalados_<br>_con el asterisco._<br>_Se adicionan 50_<br>_nuevas unidades al_<br>_stock del PACK1._|



Los datos de Origen y NCM de la cabecera se indica que deben ser iguales a los del ítem de mayor valor unitario del pack. 

Con respecto al dato del número de transacción que "ene carácter de obligatorio ver mayor información en el apartado Manejo de las transacciones. 

Siempre se retorna código y descripción completa del error. 

El dato del iden"ficador del movimiento que se retorna es un número único que iden"fica el registro del armado del pack. 

<mark>public ArmarPackRta ArmarPack( WSAutenticacionEmpresa argWSAutenticacionEmpresa, ArmarPackParams argArmarPackParams)</mark> 

### **Estructura del método** 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <ArmarPack xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <argWSAutenticacionEmpresa> <Token>string</Token> <Sign>string</Sign> <CuitEmpresaConectada>string</CuitEmpresaConectada> <TipoAgente>string</TipoAgente> <Rol>string</Rol> </argWSAutenticacionEmpresa> <argArmarPackParams> <aduana>string</aduana> <lugarOperativo>string</lugarOperativo> <NCM>string</NCM> <codProducto>string</codProducto> <descProducto>string</descProducto> <origen>string</origen> <cantidad>decimal</cantidad> <valorUnitarioDol>decimal</valorUnitarioDol> <listaItems></mark> _<mark>(Array de ItemPack)</mark>_ <mark><ItemPack> <NCMItem>string</NCMItem></mark> 

Página 34 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0035-01.png)


<mark><codProductoItem>string</codProductoItem> <origenItem>string</origenItem> <cantidadItem>decimal</cantidadItem> </ItemPack> </listaItems> <transaccion>long</transaccion> </argArmarPackParams> </ArmarPack> </soap:Body> </soap:Envelope> <?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <ArmarPackResponse xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <ArmarPackResult> <idMovimiento>string</idMovimiento> <ListaErrores></mark> _<mark>(Array de DetalleError)</mark>_ <mark><DetalleError> <Codigo>integer</Codigo> <Descripcion>string</Descripcion> <DescripcionAdicional>string</DescripcionAdicional> </DetalleError> </ListaErrores> <Server>string</Server> <TimeStamp>datetime</TimeStamp> </ArmarPackResult> </ArmarPackResponse> </soap:Body> </soap:Envelope></mark> 

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argWSAuten"cacionEmpresa|Información para la conexión.|WSAuten"cacionEmpresa|
||Para mas detalles verAuten"cación /||
||Autorización||
|argArmarPackParams|Parámetros específicos del método.|ArmarPackParams|



||**_ArmarPackParams_**|||
|---|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|aduana|Código de aduana del depósito.<br>Debe ser una aduana vigente.<br>Los códigos sepueden ver en la tabla de referencia BUR_VIG|C(3)|S|
|lugarOpera"vo|Código de lugar opera"vo del depósito<br>Debe ser vigente y corresponder a la aduana informada y al CUIT del<br>permisionario.<br>Para esta operación se autorizan los lugares opera"vos “12”.<br>Los códigos sepueden ver en la tabla de referencia LOT|C(5)|S|
|NCM|Clasificación arancelaria de la mercadería de mayor valor del pack a<br>nivel Nomenclatura Común del Mercosur.<br>Formato 9999.99.99|C(16)|S|
|codProducto|Código deproducto asignado alpaquete.|C(14)|S|
|descProducto|Descripción del pack de productos.<br>Texto libre de hasta 500 caracteres.|C(500)|N|
|origen|Código de origen de la mercadería de mayor valor del pack (nacional<br>o extranjera)|C(3)|S|



Página 35 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0036-01.png)


||Los códigos sepueden ver en la tabla de referencia ORIGMERC_DESC||
|---|---|---|
|can"dad|Can"dad depacks deproductosque se arman.|N(18,2)<br>S|
|valorUnitarioDol|Valor unitario delpack expresado en dólares.|N(21,5)<br>S|
|listaItems|Lista de ítems de productos que conforman el pack<br>Debe informarse al menos un ítem delpack.|Array de<br>ItemPack<br>S|
|transaccion|Iden"ficador propio de la transacción.<br>VerManejo de las Transacciones<br> para mayor información|C(30)<br>S|



||**_ItemPack_**|||
|---|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|NCMItem|Clasificación arancelaria de la mercadería individual que forma parte<br>del pack a nivel Nomenclatura Común del Mercosur.<br>Formato 9999.99.99|C(16)|S|
|codProductoItem|Código de producto GS1 o similar de la mercadería individual que<br>formaparte delpack|C(14)|S|
|origenItem|Código de origen de la mercadería individual que forma parte del<br>pack (nacional o extranjera)<br>Los códigos sepueden ver en la tabla de referencia ORIGMERC_DESC|C(3)|S|
|can"dadItem|Can"dad de mercadería del ítem afectada a cadapack.|N(18,2)|S|



### **Respuesta del método** 

||**_ArmarPackRta_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|idMovimiento|Iden"ficador único del movimiento.<br>Este dato será nulo si el código de error es dis"nto de cero|C(10)|
|ListaErrores|Array de errores código/descripción.<br>Si la ejecución del método es correcta se retorna error 0(cero)|Array de<br>DetalleError|
|Server|Iden"ficador del servidorque ejecutó el método|C(16)|
|TimeStamp|Fecha/Hora de ejecución|TimeStamp|



||**_DetalleError_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|Codigo|Código numérico del error.|N(5)|
|Descripcion|Descripción del detalle del error|C(255)|
|DescripcionAdicional|Mayor detalle del error|C(255)|



### **Códigos de error y su descripción** 

A esta lista de errores se suman los propios de la auten"cación / autorización que se informan en la lista <u>de errores de auten"cación.</u> 

|**CÓDIGO**|**DESCRIPCIÓN**|
|---|---|
|0|_Ejecucion exitosa_|
|10566|_Campo xxxxx longitud invalida._<br>Cuando el tamaño de algún campo supera el tamaño máximo esperado.|
|21491|_NCM y Origen del pack deben ser los del item de mayor valor_<br>NCM y código de origen del pack deben estar incluidos en la lista de los ítems individuales que<br>forman parte del mismo. Se instruye que ambos deben ser los que se corresponden con el ítem<br>de mayor valor unitarioque formeparte delpackque se está armando.|
|21492|_Mercaderia xxxxx xxxxx es pack de productos_<br>No se permiten armar packs de otros packs. Todos los ítems del pack deben corresponder a<br>mercaderías individuales.|



Página 36 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0037-01.png)


|21493|_Existe un pack diferente con el mismo código_<br>Cada nuevopack debe tener un código deproducto nuevo nunca u"lizadopreviamente.|
|---|---|
|21542|_Lugar opera�vo no habilitado para la operación_<br>El "po de lugar opera"vo no se permite para la operación de armado de packs de mercaderías.<br>Al momento de escribir este documento,el único habilitadopara esta operación es “12”|
|31535|_No se puede afectar una can�dad superior a xxxxx_<br>Cuando el número total a afectar de una mercadería supera el máximo para el "po de dato<br>Decimal.|
|30163|_Codigo de aduana xxx inexistente o no vigente_<br>Si el código de 3 dígitos informado en la propiedad Aduana no corresponde a una aduana vigente<br>al día de la fecha|
|31351|_El campo xxxxx no debe ser inferior a xxxxx._<br>Cuando el dato informado es menor al esperado. Aplica a campos numéricos o fechas.|
|31352|_El campo xxxxx no debe ser superior a xxxxx._<br>Cuando el dato informado es mayor al esperado. Aplica a campos numéricos o fechas.|
|41973|_La transaccion xxxxx ya se encuentra en proceso - acceso denegado._<br>Cuando se invoca el método con una transacción solicitada previamente y todavía no ha<br>finalizadopor loque se encuentra enproceso actualmente.|
|42034|_Falta el dato obligatorio xxxxx_<br>Si falta algún atributo/Parámetro obligatorio|
|42300|_Codigo de origen de mercaderia inexistente_<br>El código de origen informado no se encuentra en la tabla de referencia ORIGMERC_DESC|
|42302|_No hay stock disponible para afectar._<br>No alcanza la can"dad de productos registrados en stock para cumplimantar la operación<br>solicitada.|
|42303|_Producto inexistente para la combinacion CUIT-Aduana-Lugar Opera�vo._<br>La relación no se encuentra registrada.|
|42307|_Lugar opera�vo xxxxx invalido_<br>Cuando el código de lugar opera"vo informado no existe o no se encuentra vigente, o no<br>corresponde a la aduana o CUIT del permisionario (CUIT de conexión). Ver que en el mensaje se<br>muestra <código de lugar opera"vo>/<código de aduana>/< CUITpermisionario>|
|42310|_Clasificacion Arancelaria xxxxx de la mercaderia invalida_<br>El código de posición arancelaria NCM es inexistente o no se encuentra vigente al dí de la fecha.<br>Se recuerdaque el formato del dato esperado es el siguiente: 9999.99.99|



## **DESARMARPACK** 

### **Descripción** 

Con este método se registran los eventos que corresponden al “desarmado” de packs o paquetes de mercaderías que habían sido registrados previamente con el método ArmarPack. 

Reduciendo el stock del pack que se desarma y a la vez sumando las can"dades en el stock de cada ítem que lo compone en el stock del depósito donde se ejecuta la acción del desarmado de los packs. El pack debe tener stock suficiente de unidades registradas en el depósito donde se desarman; no es condición obligatoria que se desarmen packs en el mismo depósito donde se armaron. 

Si se hubiera procedido a modificar el código de producto del pack con el método CambiarCodigoProducto el que corresponde informar es el nuevo código asignado. Igualmente, si se cambió el código de producto de un ar;culo individual ítem de un pack al momento de proceder al desarmado del pack se asignará el stock al nuevo código del producto. 

Página 37 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0038-01.png)


Con respecto al dato del número de transacción que "ene carácter de obligatorio ver mayor información en el apartado Manejo de las transacciones. 

Siempre se retorna código y descripción completa del error. 

El dato del iden"ficador del movimiento que se retorna es un número único que iden"fica el registro de la acción de desarmar el pack. 

<mark>public DesarmarPackRta DesarmarPack( WSAutenticacionEmpresa argWSAutenticacionEmpresa, DesarmarPackParams argDesarmarPackParams)</mark> 

### **Estructura del método** 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <ArmarPack xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <argWSAutenticacionEmpresa> <Token>string</Token> <Sign>string</Sign> <CuitEmpresaConectada>string</CuitEmpresaConectada> <TipoAgente>string</TipoAgente> <Rol>string</Rol> </argWSAutenticacionEmpresa> <argDesarmarPackParams> <aduana>string</aduana> <lugarOperativo>string</lugarOperativo> <NCM>string</NCM> <codProducto>string</codProducto> <origen>string</origen> <cantidad>decimal</cantidad> <transaccion>long</transaccion> </argDesarmarPackParams> </DesarmarPack> </soap:Body> </soap:Envelope></mark> 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <DesarmarPackResponse xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <DesarmarPackResult> <idMovimiento>string</idMovimiento> <ListaErrores></mark> _<mark>(Array de DetalleError)</mark>_ <mark><DetalleError> <Codigo>integer</Codigo> <Descripcion>string</Descripcion> <DescripcionAdicional>string</DescripcionAdicional> </DetalleError> </ListaErrores> <Server>string</Server> <TimeStamp>datetime</TimeStamp> </DesarmarPackResult> </DesarmarPackResponse> </soap:Body> </soap:Envelope></mark> 

Página 38 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0039-01.png)


### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argWSAuten"cacionEmpresa|Información para la conexión.|WSAuten"cacionEmpresa|
||Para mas detalles verAuten"cación /||
||Autorización||
|argDesarmarPackParams|Parámetros específicos del método.|DesarmarPackParams|



##### **_<mark>DesarmarPackParams</mark>_** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|---|---|---|---|
|aduana|Código de aduana del depósito.<br>Debe ser una aduana vigente.<br>Los códigos sepueden ver en la tabla de referencia BUR_VIG|C(3)|S|
|lugarOpera"vo|Código de lugar opera"vo del depósito donde se encuentra el<br>paquete que se desarma y donde se sumarán las can"dades a los<br>productos individuales que lo conforman.<br>Debe corresponder a la aduana informada y al CUIT del<br>permisionario.<br>Para esta operación se autorizan los lugares opera"vos “12”.<br>Los códigos sepueden ver en la tabla de referencia LOT|C(5)|S|
|NCM|Clasificación arancelaria de la mercadería a nivel Nomenclatura<br>Común del Mercosur asignado al paquete.<br>Formato 9999.99.99|C(16)|N|
|codProducto|Código deproducto asignado alpaquete.|C(14)|S|
|origen|Código de origen de la mercadería (nacional o extranjera) asignado<br>al paquete<br>Los códigos sepueden ver en la tabla de referencia ORIGMERC_DESC|C(3)|N|
|can"dad|Can"dad depacks deproductosque se desarman.|N(18,2)|S|
|transaccion|Iden"ficador propio de la transacción.<br>VerManejo de las Transacciones<br> para mayor información|C(30)|S|



### **Respuesta del método** 

||**_DesarmarPackRta_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|idMovimiento|Iden"ficador único del movimiento.<br>Este dato será nulo si el código de error es dis"nto de cero|C(10)|
|ListaErrores|Array de errores código/descripción.<br>Si la ejecución del método es correcta se retorna error 0(cero)|Array de<br>DetalleError|
|Server|Iden"ficador del servidorque ejecutó el método|C(16)|
|TimeStamp|Fecha/Hora de ejecución|TimeStamp|



||**_DetalleError_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|Codigo|Código numérico del error.|N(5)|
|Descripcion|Descripción del detalle del error|C(255)|
|DescripcionAdicional|Mayor detalle del error|C(255)|



### **Códigos de error y su descripción** 

Página 39 de 71 

**wges�endaslibres** 

Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0040-02.png)


A esta lista de errores se suman los propios de la auten"cación / autorización que se informan en la lista <u>de errores de auten"cación.</u> 

|**CÓDIGO**|**DESCRIPCIÓN**|
|---|---|
|0|_Ejecucion exitosa_|
|10566|_Campo xxxxx longitud invalida._<br>Cuando el tamaño de algún campo supera el tamaño máximo esperado.|
|21494|_Pack xxxxx inexistente_<br>El código depack informado no se encuentra registrado.|
|21503|_Codigo de producto xxxxx registrado como individual_<br>La combinación aduana/lugar opera"vo/NCM/código de producto/origen no está registrado<br>comopaquete sino comoproducto indivuidual.|
|21542|_Lugar opera�vo no habilitado para la operación_<br>El "po de lugar opera"vo no se permite para la operación de desarmado de pack de mercaderías.<br>Al momento de escribir este documento, el único habilitado para esta operación es “12”, el<br>mismo donde seprocedió al armado delpack a desarmar.|
|30163|_Codigo de aduana xxx inexistente o no vigente_<br>Si el código de 3 dígitos informado en la propiedad Aduana no corresponde a una aduana vigente<br>al día de la fecha,ver la lista de códigos de aduana vigentes en la tabla de referencia BUR_VIG.|
|41973|_La transaccion xxxxx ya se encuentra en proceso - acceso denegado._<br>Cuando se invoca el método con una transacción solicitada previamente y todavía no ha<br>finalizadopor loque se encuentra enproceso actualmente.|
|42034|_Falta el dato obligatorio xxxxx_<br>Si falta algún atributo/Parámetro obligatorio|
|42300|_Codigo de origen de mercaderia inexistente_<br>El código de origen informado no se encuentra en la tabla de referencia ORIGMERC_DESC|
|42302|_No hay stock disponible para afectar._<br>No alcanza la can"dad de productos registrados en stock para cumplimentar la operación<br>solicitada.|
|42303|_Producto inexistente para la combinacion CUIT-Aduana-Lugar Opera�vo._<br>La relación no se encuentra registrada.|
|42307|_Lugar opera�vo xxxxx invalido_<br>Cuando el código de lugar opera"vo informado no existe o no se encuentra vigente, o no<br>corresponde a la aduana o CUIT del permisionario (CUIT de conexión). Ver que en el mensaje se<br>muestra <código de lugar opera"vo>/<código de aduana>/< CUITpermisionario>|
|42310|_Clasificacion Arancelaria xxxxx de la mercaderia invalida_<br>El código de posición arancelaria NCM es inexistente o no se encuentra vigente al dí de la fecha.<br>Se recuerdaque el formato del dato esperado es el siguiente: 9999.99.99|



## **CAMBIARCODIGOPRODUCTO** 

### **Descripción** 

Con este método los permisionarios podrán cambiar el código y/o la posición NCM que le hubieran asignado previamente a un producto por uno nuevo. 

No se permite asignar una combinación de NCM/código de producto que ya se encuentre registrado como pack. Tampoco se permite asignarle a un pack de productos el NCM/código de mercadería que está registrado como individual. 

El cambio de código de producto implica poner en cero el stock para el viejo NCM/código de producto, pasando el stock disponible al nuevo NCM y código que se le asigne en este método. 

Página 40 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0041-01.png)


Esto implica que cuando el nuevo NCM y código de producto informado ya se encontrara registrado le sumará a éste las can"dades de stock que tuviera asignada el viejo NCM y código de producto. Y si no estuviera registrado, entonces simplemente moverá las can"dades al nuevo código de producto y NCM. 

Ejemplo: NCM1/COD1 con 20 unidades en stock cambia por NCM2/COD2 Si NCM2/COD2 ya estaba registrado de antes en el stock con 15 unidades, ahora pasará a tener 35. Si NCM2/COD2 es nuevo y no estaba registrado en stock, se registra NCM2/COD2 con 20 unidades. En ambas situaciones, NCM1/COD1 quedará con stock cero. 

Se permite el cambio del código de productos y/o NCM que formen parte de packs de productos. En caso de que el cambio de código alcance a una mercadería registrada como ítem de un pack, si el nuevo asignado se corresponde con el de otro ítem del mismo paquete (CUIT permisionario + NCM + código de producto + origen), se quitará del paquete el ítem del viejo código de producto y se sumará la can"dad de unidades al nuevo código. 

Por ejemplo: Paquete P conformado por dos unidades del Ar;culo A y tres del Ar;culo B, si se cambia el código del producto A por B, quedará entonces Paquete P con cinco unidades del Ar;culo B. 

Con respecto al dato del número de transacción que "ene carácter de obligatorio ver mayor información en el apartado Manejo de las transacciones. 

Siempre se retorna código y descripción completa del error. 

El dato del iden"ficador del movimiento que se retorna es un número único que iden"fica el registro del cambio del código de producto o la NCM. 

<mark>public CambiarCodigoProductoRta CambiarCodigoProducto( WSAutenticacionEmpresa argWSAutenticacionEmpresa, CambiarCodigoProductoParams argCambiarCodigoProductoParams)</mark> 

### **Estructura del método** 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <CambiarCodigoProducto xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <argWSAutenticacionEmpresa> <Token>string</Token> <Sign>string</Sign> <CuitEmpresaConectada>string</CuitEmpresaConectada> <TipoAgente>string</TipoAgente> <Rol>string</Rol> </argWSAutenticacionEmpresa> <argCambiarCodigoProductoParams> <NCMAnterior>string</NCMAnterior> <codProductoAnterior>string</codProductoAnterior> <NCMNueva>string</NCMNueva> <codProductoNuevo>string</codProductoNuevo> <descProducto>string</descProducto> <transaccion>long</transaccion> </argCambiarCodigoProductoParams> </CambiarCodigoProducto> </soap:Body> </soap:Envelope></mark> 

<mark><?xml version="1.0" encoding="utf-8"?></mark> 

Página 41 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0042-01.png)


<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body></mark> <CambiarCodigoProductoResponse xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <mark><CambiarCodigoProductoResult> <idMovimiento>string</idMovimiento> <ListaErrores></mark> _<mark>(Array de DetalleError)</mark>_ <mark><DetalleError> <Codigo>integer</Codigo> <Descripcion>string</Descripcion> <DescripcionAdicional>string</DescripcionAdicional> </DetalleError> </ListaErrores> <Server>string</Server> <TimeStamp>datetime</TimeStamp> </CambiarCodigoProductoResult> </CambiarCodigoProductoResponse> </soap:Body> </soap:Envelope></mark> 

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argWSAuten"cacionEmpresa|Información para la conexión.<br>Para mas detalles verAuten"cación /<br>Autorización|WSAuten"cacionEmpresa|
|argCambiarCodigoProductoPara<br>ms|Parámetros específicos del método.|CambiarCodigoProductoParams|



##### **_<mark>CambiarCodigoProductoParams</mark>_** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|---|---|---|---|
|NCMAnterior|Clasificación arancelaria actual de la mercadería que cambia su<br>código a nivel Nomenclatura Común del Mercosur.<br>Formato 9999.99.99|C(16)|S|
|codProductoAnteri<br>or|Código de producto GS1, CODEAN o similar asignado al producto que<br>ahora se modifica.<br>La combinación NCMAnterior y codProductoAnterior debe<br>encontrarse registrada en el stock.|C(14)|S|
|NCMNueva|Nueva clasificación arancelaria de la mercadería a nivel<br>Nomenclatura Común del Mercosur a asignar.<br>Puede o no diferir con NCMAnterior, si coincide entonces se<br>en"ende que se intenta modificar solamente el código del producto.<br>Formato 9999.99.99|C(16)|S|
|codProductoNuevo|Nuevo código de producto GS1, CODEAN o similar que se le asigna al<br>producto.<br>Puede o no diferir con codProductoAnterior, si coincide entonces se<br>en"ende que se intenta modificar solamente la posición NCM.|C(14)|S|
|descProducto|Descripción asignado al nuevo código de producto.<br>Texto libre de hasta 500 caracteres.|C(500)|N|
|transaccion|Iden"ficador propio de la transacción.<br>VerManejo de las Transacciones<br> para mayor información|C(30)|S|



Página 42 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0043-01.png)


### **Respuesta del método** 

||**_CambiarCodigoProductoRta_**<br>||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|idMovimiento|Iden"ficador único del movimiento.<br>Este dato será nulo si el código de error es dis"nto de cero|C(10)|
|ListaErrores|Array de errores código/descripción.<br>Si la ejecución del método es correcta se retorna error 0(cero)|Array de<br>DetalleError|
|Server|Iden"ficador del servidorque ejecutó el método|C(16)|
|TimeStamp|Fecha/Hora de ejecución|TimeStamp|



||**_DetalleError_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|Codigo|Código numérico del error.|N(5)|
|Descripcion|Descripción del detalle del error|C(255)|
|DescripcionAdicional|Mayor detalle del error|C(255)|



### **Códigos de error y su descripción** 

A esta lista de errores se suman los propios de la auten"cación / autorización que se informan en la lista <u>de errores de auten"cación.</u> 

|**CÓDIGO**|**DESCRIPCIÓN**|
|---|---|
|0|_Ejecucion exitosa_|
|10566|_Campo xxxxx longitud invalida._<br>Cuando el tamaño de algún campo supera el tamaño máximo esperado.|
|21495|_Producto inexistente._<br>Producto sin stock registrado.|
|21496|_Codigo de Producto xxxxx ya registrado_<br>Se asigna un código deproductoya u"lizado.|
|21542|_Lugar opera�vo no habilitado para la operación_<br>Existen registradas en stock mercaderías con "po de lugar opera"vo no permi"do para la<br>operación de cambio de código deproducto.|
|21543|_NCM/Cod.producto anterior es igual a NCM/Cod.producto nuevo_<br>Ambos NCM y códigos de producto informados como anteriores y nuevos son iguales; NCM y/o<br>código deproducto deben diferir de losque sepretende cambiar.|
|21571|_Mercaderia afectada a un traslado no finalizado_<br>No se permite modificar NCM o código de producto de una mercadería que actualmente se<br>encuentra afectada a un traslado RETL o VATR en curso.|
|21572|_Mercaderia con DIFE ac�vo_<br>Si la mercadería a la que se pretende modificar NCM y/o código de producto "ene un DIFE por<br>venta/traslado con stock en nega"voyel mismo no ha sido resuelto|
|41973|_La transaccion xxxxx ya se encuentra en proceso - acceso denegado._<br>Cuando se invoca el método con una transacción solicitada previamente y todavía no ha<br>finalizadopor loque se encuentra enproceso actualmente.|
|42034|_Falta el dato obligatorio xxxxx_<br>Si falta algún atributo/Parámetro obligatorio|
|42303|_Producto inexistente para la combinacion CUIT-Aduana-Lugar Opera�vo._<br>La relación no se encuentra registrada.|
|42310|_Clasificacion Arancelaria xxxxx de la mercaderia invalida_<br>El código de posición arancelaria NCM es inexistente o no se encuentra vigente al día de la fecha.<br>Se recuerdaque el formato del dato esperado es el siguiente: 9999.99.99|
|42323|_No se encuentra stock en Deposito de Tiendas Libres_|



Página 43 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0044-01.png)


Producto no registrado. 

## **REGISTRARJUSTIFICACIONDIFE** 

### **Descripción** 

Para informar las jus"ficaciones por las ventas/traslados de ar;culos con stock en nega"vo generadas en el método VentaMercaderia y TrasladarMercaderia. 

Se en"ende que la venta/traslado de productos con stock en nega"vo se produce a par"r de errores previos en la registración. 

Se establecen dos mo"vos: 

|Mo"vo CANT|Error del cajero al indicar el código de ar;culo o can"dad, por ejemplo.<br>En estos casos se en"ende que los productos indicados para la jus"ficación deberán corresponder<br>al mismo depósito (aduana + lugar opera"vo) que los de la venta/traslado original que provocó la<br>DIFE.|
|---|---|
|Mo"vo LOTI|Se registró con el método TrasladarMercaderia un traslado a un depósito equivocado.<br>Por lo que se en"ende que en esta situación se indicará un cambio en el depósito (aduana y/o<br>lugar opera"vo) pero la información rela"va al producto deberá ser la misma registrada en la DIFE<br>que se jus"fica.|



La mercadería indicada en cada línea de jus"ficación permi"rá el ajuste del stock del producto real que aplicó a la venta/traslado. 

Se debe jus"ficar la DIFE completa y la suma de las can"dades de las líneas de las jus"ficaciones deben coincidir con la can"dad de la DIFE. 

La jus"ficación presentada podrá ser aceptada por el personal aduanero y en ese caso se procederá al ajuste del stock, o rechazada por el mismo, lo que implicará la necesidad de informar una nueva jus"ficación corregida. 

Se define un plazo para presentar la jus"ficación a cada DIFE, que podrá ser ajustado en el caso de requerir una nueva jus"ficación a par"r del rechazo aduanero. 

La información de las DIFE generadas por ventas/traslados con stock en nega"vo junto con sus respec"vas jus"ficaciones presentadas están disponibles en la consulta del método ConsultarDIFE. 

Con respecto al dato del número de transacción que "ene carácter de obligatorio ver mayor información en el apartado Manejo de las transacciones. 

Siempre se retorna código y descripción completa del error. 

El dato del iden"ficador del movimiento que se retorna es un número único que iden"fica el registro de la jus"ficación. 

<mark>public RegistrarJustificacionDIFERta RegistrarJustificacionDIFE( WSAutenticacionEmpresa argWSAutenticacionEmpresa, RegistrarJustificacionDIFEParams argRegistrarJustificacionDIFEParams)</mark> 

### **Estructura del método** 

Página 44 de 71 

##### **wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0045-01.png)


<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <RegistrarJustificacionDIFE xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <argWSAutenticacionEmpresa> <Token>string</Token> <Sign>string</Sign> <CuitEmpresaConectada>string</CuitEmpresaConectada> <TipoAgente>string</TipoAgente> <Rol>string</Rol> </argWSAutenticacionEmpresa> <argRegistrarJustificacionDIFEParams> <idDIFE>string</idDIFE> <listaJustificacion></mark> _<mark>(Array de DetalleJustificacion)</mark>_ <mark><codJustificacion>string</codJustificacion> <textoJustificacion>string</textoJustificacion> <aduanaJustificacion>string</aduanaJustificacion> <lugarOperativoJustificacion>string</lugarOperativoJustificacion> <NCMJustificacion>string</NCMJustificacion> <codProductoJustificacion>string</codProductoJustificacion> <descProductoJustificacion>string</descProductoJustificacion> <origenJustificacion>string</origenJustificacion> <cantidadJustificacion>decimal</cantidadJustificacion> </listaJustificacion> <transaccion>string</transaccion> </argRegistrarJustificacionDIFEParams> </RegistrarJustificacionDIFE> </soap:Body> </soap:Envelope> <?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body></mark> <RegistrarJustificacionDIFEResponse xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <mark><RegistrarJustificacionDIFEResult> <idMovimiento>string</idMovimiento> <ListaErrores></mark> _<mark>(Array de DetalleError)</mark>_ <mark><DetalleError> <Codigo>integer</Codigo> <Descripcion>string</Descripcion> <DescripcionAdicional>string</DescripcionAdicional> </DetalleError> </ListaErrores> <Server>string</Server> <TimeStamp>datetime</TimeStamp> </RegistrarNotaJustificacionDIFEResult> </RegistrarJustificacionDIFEResponse> </soap:Body> </soap:Envelope></mark> 

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argWSAuten"cacionEmpresa|Información para la conexión.<br>Para mas detalles verAuten"cación /<br>Autorización|WSAuten"cacionEmpresa|
|argRegistrarJus"ficacionDIFEPar<br>ams|Parámetros específicos del método.|RegistrarJus"ficacionDIFEParams|



Página 45 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0046-01.png)


||**_RegistrarJusficacionDIFEParams_**<br>|||
|---|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|IdDIFE|Iden"ficador de la DIFEque sejus"fica.|String(16)|S|
|ListaJus"ficacion|Array con el detalle de la mercadería real afectada a la/s<br>venta/tralsado/s que provocaron la emisión de la DIFE.<br>Debe informase al menos un ítem|Array de<br>DetalleJus<br>"ficacion|S|
|transaccion|Iden"ficador propio de la transacción.<br>VerManejo de las Transacciones<br> para mayor información|C(30)|S|



||**_DetalleJusficacion_**|||
|---|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|codJus"ficacion|Código que iden"fica el mo"vo que incidió en la venta/traslado con<br>stock en nega"vo.|C(4)|S|
|textoJus"ficacion|Texto informado en la jus"ficación presentada<br>Texto libre de hasta 500 caracteres.|C(500)|S|
|aduanaJus"ficacion|Código de aduana del ar;culo realmente aplicado a la<br>venta/traslado.<br>Debe ser igual al de la DIFE si el mo"vo de jus"ficación es CANT.<br>Los códigos sepueden ver en la tabla de referencia BUR_VIG|C(3)|S|
|lugarOpera"voJus"fi<br>cacion|Código de lugar opera"vo  del ar;culo realmente aplicado a la<br>venta/traslado.<br>Debe ser igual al de la DIFE si el mo"vo de jus"ficación es CANT<br>Los códigos sepueden ver en la tabla de referencia LOT|C(5)|S|
|NCMJus"ficacion|Clasificación arancelaria de la mercadería a nivel Nomenclatura<br>Común del Mercosur  del ar;culo realmente aplicado a la<br>venta/traslado.<br>Debe ser igual al de la DIFE si el mo"vo de jus"ficación es LOTI.<br>Formato 9999.99.99|C(16)|S|
|codProductoJus"fica<br>cion|Código de producto GS1 o similar del ar;culo realmente aplicado a<br>la venta/traslado.<br>Debe ser igual al de la DIFE si el mo"vo dejus"ficación es LOTI.|C(14)|S|
|descProductoJus"fic<br>acion|Descripción del producto del ar;culo realmente aplicado a la<br>venta/traslado.|C(500)|N|
|origenJus"ficacion|Código de origen de la mercadería (nacional o extranjera) del<br>ar;culo realmente aplicado a la venta/traslado.<br>Debe ser igual al de la DIFE si el mo"vo de jus"ficación es LOTI.<br>Los códigos se pueden ver en la tabla de referencia<br>ORIGMERC_DESC|C(3)|S|
|can"dadJus"ficacion|Can"dad de mercadería a descontar del ar;culo realmente aplicado<br>a la venta/traslado.<br>La suma de las can"dades presentadas para cada DIFE debe<br>coincidir con la can"dad registrada en la DIFEque sejus"fica.|N(18,2)|S|



### **Respuesta del método** 

||**_RegistrarJusficacionDIFERta_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|idMovimiento|Iden"ficador único del movimiento.|C(10)|
||Este dato será nulo si el código de error es dis"nto de cero||
|ListaErrores|Array de errores código/descripción.<br>Si la ejecución del método es correcta se retorna error 0(cero)|Array de<br>DetalleError|
|Server|Iden"ficador del servidorque ejecutó el método|C(16)|



Página 46 de 71 

**wges�endaslibres** 

Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0047-02.png)


TimeStamp Fecha/Hora de ejecución 

TimeStamp 

||**_DetalleError_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|Codigo|Código numérico del error.|N(5)|
|Descripcion|Descripción del detalle del error|C(255)|
|DescripcionAdicional|Mayor detalle del error|C(255)|



### **Códigos de error y su descripción** 

A esta lista de errores se suman los propios de la auten"cación / autorización que se informan en la lista <u>de errores de auten"cación.</u> 

|**CÓDIGO**|**DESCRIPCIÓN**|
|---|---|
|0|_Ejecucion exitosa_|
|3022|_La longitud dexxxxx debe ser dexxxxx caracteres._<br>Cuando el tamaño de algún campo no "ene el tamaño máximo esperado.|
|7019|_Codigo xxxxx inexistente o no vigente._<br>Validación de existencia del código de Jus"ficación en la tabla de referencia CODJDIF_DESC|
|21535|_No se puede afectar una can�dad superior a xxxxx_<br>Excepciónpor overflow de la can"dad. Número exageradamentegrande.|
|21548|_Iden�ficador inexistente o no pertenece a la empresa de conexión_<br>El iden"ficador de la DIFE informado debe estar registrado y pertenecer al permisionario con<br>CUIT conectado al webservice|
|21549|_xxxxx debe ser igual a xxxxx para el codigo xxxxx_<br>Ciertos parámetros deben coincidir con los registrados en la DIFE de acuerdo al código de<br>jus"ficación que se informa; para más detalles remi"rse al apartado con la descripción del<br>método en este mismo documento.|
|21550|_Total de cant jus�ficadas xxxxx difiere de cant registrada en la DIFE xxxxx_<br>Cuando la suma de las can"dades de lasjus"ficaciones no coincide con la registradapara la DIFE.|
|30163|_Codigo de aduana xxx inexistente o no vigente_<br>Si el código de 3 dígitos informado en la propiedad Aduana no corresponde a una aduana vigente<br>al día de la fecha,ver lista de códigos de aduana vigentes en la tabla de referencia BUR_VIG|
|30286|_No hay datos para los criterios ingresados_<br>Cuando no se encuentran registrospara losparámetros solicitados.|
|30349|_Estado invalido_<br>Solo se puede registrar la jus"ficación de las DIFE cuyo código de estado sea REG (registrado),<br>REC(rechazado)o VEN(vencido).|
|41848|_xxxxx debe ser mayor a cero._<br>Control de la can"dad.|
|42300|_Codigo de origen de mercaderia inexistente_<br>El código de origen informado no se encuentra en la tabla de referencia ORIGMERC_DESC|
|42302|_No hay stock disponible para afectar._<br>La can"dad de mercadería presentada en la jus"ficación es superior a la can"dad existente en el<br>stockpara la misma.|
|42303|_Producto inexistente para la combinacion CUIT-Aduana-Lugar Opera�vo._<br>La mercadería informada no se encuentra registrada en el stock.|
|42307|_Lugar opera�vo xxxxx invalido_<br>Cuando el código de lugar opera"vo informado no existe o no se encuentra vigente, o no<br>corresponde a la aduana o CUIT del permisionario (CUIT de conexión). Ver que en el mensaje se<br>muestra <código de lugar opera"vo>/<código de aduana>/< CUITpermisionario>|
|42310|_Clasificacion Arancelaria xxxxx de la mercaderia invalida_<br>El código de posición arancelaria NCM es inexistente o no se encuentra vigente al dí de la fecha.<br>Se recuerdaque el formato del dato esperado es el siguiente: 9999.99.99|



Página 47 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0048-01.png)


## **CONSULTARSTOCK** 

### **Descripción** 

Consulta de las can"dades de mercadería afectada a la venta en Tiendas Libres disponible en un depósito, de acuerdo a lo que se encuentra registrado en el SIM, y que fuera informado por el Permisionario mediante la invocación de los diferentes métodos y la intervención del personal aduanero con la u"lización de los correspondientes aplica"vos. 

Los datos de aduana y código de lugar opera"vo (depósito) son obligatorios, los demás parámetros son opta"vos y toman parte como filtros de la consulta. 

Ver que se incluyen las mercaderías cuyo stock es cero, esto abarca también aquellos productos a los que se les modificó su código con el método CambiarCodigoProducto. 

Solo se podrá consultar la información de depósitos registrados para el CUIT del permisionario (empresa de conexión). 

Siempre se retorna código y descripción completa del error. Cuando no haya información para retornar se devolverá un código de error que así lo indique. El código de error cero (ejecución ok) corresponde a los casos en que se retorna una o mas filas en el array de mercaderías. 

<mark>public ConsultarStockRta ConsultarStockDIFE( WSAutenticacionEmpresa argWSAutenticacionEmpresa, ConsultarStockParams argConsultarStockParams)</mark> 

### **Estructura del método** 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <ConsultarStock xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <argWSAutenticacionEmpresa> <Token>string</Token> <Sign>string</Sign> <CuitEmpresaConectada>string</CuitEmpresaConectada> <TipoAgente>string</TipoAgente> <Rol>string</Rol> </argWSAutenticacionEmpresa> <argConsultarStockParams> <aduana>string</aduana> <lugarOperativo>string</lugarOperativo> <NCM>string</NCM> <codProducto>string</codProducto> <origen>string</origen> </argConsultarStockParams> </ConsultarStock> </soap:Body> </soap:Envelope></mark> 

<mark><?xml version="1.0" encoding="utf-8"?></mark> 

Página 48 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0049-01.png)


<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <ConsultarStockResponse xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <ConsultarStockResult> <ListaStockMercaderia> (Array de StockMercaderia) <StockMercaderia> <NCM>string</NCM> <codProducto>string</codProducto> <origen>string</origen> <cantidad>decimal</cantidad> <esPack>string</esPack> </StockMercaderia> </ListaStockMercaderia> <ListaErrores></mark> _<mark>(Array de DetalleError)</mark>_ <mark><DetalleError> <Codigo>integer</Codigo> <Descripcion>string</Descripcion> <DescripcionAdicional>string</DescripcionAdicional> </DetalleError> </ListaErrores> <Server>string</Server> <TimeStamp>datetime</TimeStamp> </ConsultarStockResult> </ConsultarStockResponse> </soap:Body> </soap:Envelope></mark> 

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argWSAuten"cacionEmpresa|Información para la conexión.|WSAuten"cacionEmpresa|
||Para mas detalles verAuten"cación /||
||Autorización||
|argConsultarStockParams|Parámetros específicos del método.|ConsultarStockParams|



##### **_<mark>ConsultarStockParams</mark>_** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|---|---|---|---|
|aduana|Código de aduana del depósito.<br>Debe ser una aduana vigente.<br>Los códigos sepueden ver en la tabla de referencia BUR_VIG|C(3)|S|
|lugarOpera"vo|Código de lugar opera"vo del depósito.<br>Debe corresponder a la aduana informada y al CUIT del<br>permisionario.<br>Los códigos sepueden ver en la tabla de referencia LOT|C(5)|S|
|NCM|Clasificación arancelaria de la mercadería a nivel Nomenclatura<br>Común del Mercosur.<br>Formato 9999.99.99|C(16)|N|
|codProducto|Código deproducto GS1 o similar|C(14)|N|
|origen|Código de origen de la mercadería (nacional o extranjera)<br>Los códigos sepueden ver en la tabla de referencia ORIGMERC_DESC|C(3)|N|



### **Respuesta del método** 

||**_ConsultarStockRta_**||
|---|---|---|
|**ATRIBUTO**<br>**DESCRIPCIÓN**||**TIPO**|



Página 49 de 71 

**wges�endaslibres** 

Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0050-02.png)


|ListaStockMe<br>rcaderia|Información registrada en el SIM del stock de mercadería en depósito.|Array de<br>StockMercaderia|
|---|---|---|
|ListaErrores|Array de errores código/descripción.|Array de|
||Si la ejecución del método es correcta se retorna error 0(cero)|DetalleError|
|Server|Iden"ficador del servidorque ejecutó el método|C(16)|
|TimeStamp|Fecha/Hora de ejecución|TimeStamp|



||**_StockMercaderia_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|NCM|Clasificación arancelaria de la mercadería a nivel Nomenclatura Común<br>del Mercosur.<br>Formato 9999.99.99|C(16)|
|codProducto|Código deproducto GS1 o similar|C(14)|
|origen|Código de origen de la mercadería<br>Los códigos sepueden ver en la tabla de referencia ORIGMERC_DESC|C(3)|
|can"dad|Can"dad de mercadería ingresada al depósito.|N|
|esPack|Si el producto es un pack de mercaderías o no (S/N)<br>Los códigos sepueden ver en la tabla de referencia TABON_DESC|C(1)|



||**_DetalleError_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|Codigo|Código numérico del error.|N(5)|
|Descripcion|Descripción del detalle del error|C(255)|
|DescripcionAdicional|Mayor detalle del error|C(255)|



### **Códigos de error y su descripción** 

A esta lista de errores se suman los propios de la auten"cación / autorización que se informan en la lista <u>de errores de auten"cación.</u> 

|**CÓDIGO**|**DESCRIPCIÓN**|
|---|---|
|0|_Ejecucion exitosa_|
|10566|_Campo xxxxx longitud invalida._<br>Cuando el tamaño de algún campo supera el tamaño máximo esperado.|
|30163|_Codigo de aduana xxx inexistente o no vigente_<br>Si el código de 3 dígitos informado en la propiedad Aduana no corresponde a una aduana vigente<br>al día de la fecha|
|30286|_No hay datos para los criterios ingresados_<br>En los métodos de consulta. Cuando no se encuentran registrospara losparámetros solicitados.|
|42034|_Falta el dato obligatorio xxxxx_<br>Si falta algún atributo/Parámetro obligatorio|
|42300|_Codigo de origen de mercaderia inexistente_<br>El código de origen informado no se encuentra en la tabla de referencia ORIGMERC_DESC|
|42307|_Lugar opera�vo xxxxx invalido_<br>Cuando el código de lugar opera"vo informado no existe o no se encuentra vigente, o no<br>corresponde a la aduana o CUIT del permisionario (CUIT de conexión). Ver que en el mensaje se<br>muestra <código de lugar opera"vo>/<código de aduana>/< CUITpermisionario>|
|42310|_Clasificacion Arancelaria xxxxx de la mercaderia invalida_<br>El código de posición arancelaria NCM es inexistente o no se encuentra vigente al dí de la fecha.<br>Se recuerdaque el formato del dato esperado es el siguiente: 9999.99.99|



Página 50 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0051-01.png)


## **CONSULTARMOVIMIENTOS** 

### **Descripción** 

Permite obtener un reporte de los movimientos de mercadería afectada a la venta en Tiendas Libres que fueron efectuados en un depósito en un periodo determinado y registrados en el SIM a par"r de la información brindada por el  permisionario. 

Solo se podrá consultar la información de depósitos registrados para el CUIT del permisionario (empresa de conexión). 

El iden"ficador de movimiento es el mismo que se retornó con la ejecución de cada método 

- <u>IngresarMercaderia</u> 

         - , 

- <u>TrasladarMercaderia</u> 

         - , 

- <u>VentaMercaderia</u> 

         - , 

- <u>DestruirMercaderia</u> 

         - , 

- <u>DevolverMercaderia</u> 

         - , 

- <u>RegistrarNotaDebitoCredito</u> 

            - , 

- <u>ArmarPack</u> 

   - , 

- <u>DesarmarPack</u> 

      - , 

- <u>CambiarCodigoProducto,</u> 

- <u>RegistrarJus"ficacionDIFE</u> 

Para obtener mayor detalle de cada movimiento en par"cular se deberá ejecutar el método GetMovimiento. 

Siempre se retorna código y descripción completa del error. Cuando no haya información para retornar se devolverá un código de error que así lo indique. El código de error cero (ejecución ok) corresponde a los casos en que se retorna una o mas filas en el array de movimientos. 

<mark>public ConsultarMovimientosRta ConsultarMovimientos( WSAutenticacionEmpresa argWSAutenticacionEmpresa, ConsultarMovimientosParams argConsultarMovimientosParams)</mark> 

### **Estructura del método** 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <ConsultarMovimientos xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <argWSAutenticacionEmpresa> <Token>string</Token> <Sign>string</Sign> <CuitEmpresaConectada>string</CuitEmpresaConectada> <TipoAgente>string</TipoAgente> <Rol>string</Rol> </argWSAutenticacionEmpresa> <argConsultarMovimientosParams> <aduana>string</aduana> <lugarOperativo>string</lugarOperativo> <fechaDesde>datetime</fechaDesde> <fechaHasta>datetime</fechaHasta> </argConsultarMovimientosParams> </ConsultarMovimientos> </soap:Body> </soap:Envelope></mark> 

Página 51 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0052-01.png)


<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body></mark> <ConsultarMovimientosResponse xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <mark><ConsultarMovimientosResult> <ListaMovimientosMercaderia></mark> _<mark>(Array de MovimientoMercaderia)</mark>_ <mark><MovimientoMercaderia> <codMovimiento>string</codMovimiento> <fechaMovimiento>datetime</fechaMovimiento> <idMovimiento>string</idMovimiento> </MovimientoMercaderia> </ListaMovimientosMercaderia> <ListaErrores></mark> _<mark>(Array de DetalleError)</mark>_ <mark><DetalleError> <Codigo>integer</Codigo> <Descripcion>string</Descripcion> <DescripcionAdicional>string</DescripcionAdicional> </DetalleError> </ListaErrores> <Server>string</Server> <TimeStamp>datetime</TimeStamp> </ConsultarMovimienotosResult> </ConsultarMovimientosResponse> </soap:Body> </soap:Envelope></mark> 

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argWSAuten"cacionEmpresa|Información para la conexión.|WSAuten"cacionEmpresa|
||Para mas detalles verAuten"cación /||
||Autorización||
|argConsultarMovimientosParams|Parámetros específicos del método.|ConsultarMovimientosParams|



||**_ConsultarMovimientosParams_**|||
|---|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|aduana|Código de aduana del depósito.<br>Debe ser una aduana vigente.<br>Los códigos sepueden ver en la tabla de referencia BUR_VIG|C(3)|S|
|lugarOpera"vo|Código de lugar opera"vo del depósito<br>Debe ser vigente y corresponder a la aduana informada y al CUIT del<br>permisionario.<br>Los códigos sepueden ver en la tabla de referencia LOT|C(5)|S|
|fechaDesde|Fecha inicial del rango seleccionado.<br>La fecha informada se incluye entre las consideradas para la<br>consulta.<br>Debe ser menor o igual a fechaHasta.<br>No sepermiten rangos de fecha superiores a los 30 días.|Date|S|
|fechaHasta|Fecha final del rango seleccionado.<br>La fecha informada se incluye entre las consideradas para la<br>consulta.<br>Debe ser mayor o igual a fechaDesde.<br>No sepermiten rangos de fecha superiores a los 30 días.|Date|S|



Página 52 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0053-01.png)


### **Respuesta del método** 

||**_ConsultarMovimientosRta_**<br>||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|ListaMovimientos|Información registrada de los movimientos de mercadería en el|Array de|
|Mercaderia|depósito.|MovimientoMercaderia|
|ListaErrores|Array de errores código/descripción.<br>Si la ejecución del método es correcta se retorna error 0(cero)|Array de DetalleError|
|Server|Iden"ficador del servidorque ejecutó el método|C(16)|
|TimeStamp|Fecha/Hora de ejecución|TimeStamp|



|**ATRIBUTO**|**_MovimientoMercaderia_**<br>**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|codMovimiento|Código que iden"fica el "po de movimiento.<br>Los códigos sepueden ver en la tabla de referencia MMDEACCION_DESC|C(4)|
|fechaMovimiento|Fecha/hora del movimiento|C(14)|
|idMovimiento|Iden"ficador único del movimiento.<br>Es el mismo que se retorna como respuesta en los dis"ntos métodos que<br>provocan movimientos en el stock.|C(10)|



||**_DetalleError_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|Codigo|Código numérico del error.|N(5)|
|Descripcion|Descripción del detalle del error|C(255)|
|DescripcionAdicional|Mayor detalle del error|C(255)|



### **Códigos de error y su descripción** 

A esta lista de errores se suman los propios de la auten"cación / autorización que se informan en la lista <u>de errores de auten"cación.</u> 

|**CÓDIGO**|**DESCRIPCIÓN**|
|---|---|
|0|_Ejecucion exitosa_|
|10566|_Campo xxxxx longitud invalida._<br>Cuando el tamaño de algún campo supera el tamaño máximo esperado.|
|30163|_Codigo de aduana xxx inexistente o no vigente_<br>Si el código de 3 dígitos informado en la propiedad Aduana no corresponde a una aduana vigente<br>al día de la fecha,ver la lista de códigos vigentes en la tabla de referencia BUR_VIG.|
|30286|_No hay datos para los criterios ingresados_<br>En los métodos de consulta. Cuando no se encuentran registrospara losparámetros solicitados.|
|42034|_Falta el dato obligatorio xxxxx_<br>Si falta algún atributo/Parámetro obligatorio|
|42300|_Codigo de origen de mercaderia inexistente_<br>El código de origen informado no se encuentra en la tabla de referencia ORIGMERC_DESC|
|42307|_Lugar opera�vo xxxxx invalido_<br>Cuando el código de lugar opera"vo informado no existe o no se encuentra vigente, o no<br>corresponde a la aduana o CUIT del permisionario (CUIT de conexión). Ver que en el mensaje se<br>muestra <código de lugar opera"vo>/<código de aduana>/< CUITpermisionario>|



## **GETMOVIMIENTO** 

Página 53 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0054-01.png)


### **Descripción** 

Para obtener información de un movimiento de mercadería afectada a la venta en Tiendas Libres efectuado en un depósito a par"r del iden"ficador único que fue asignado a dicho movimiento al momento de su registración en el SIM. 

La información a retornar difiere de acuerdo al "po de movimiento consultado: 

- Los datos de lugar opera"vo de origen y des"no serán nulos en todos los movimientos excepto en el correspondiente al traslado de mercaderías. 

- El dato del valor unitario en dólares será nulo para los movimientos de traslado, destrucción, devolución de mercaderías y cambio de código de producto. 

- Origen y can"dad serán nulos solamente para el cambio de código de producto; en los demás casos siempre vendrán informados. 

- Los datos de NCM anterior y código de producto anterior solo son relevantes para el evento del cambio de código de producto; en los demás casos se informará como datos nulos (cadena vacía). 

- Solo se podrá consultar la información de depósitos registrados para el CUIT del permisionario (empresa de conexión). 

- Para los traslados se presentarán dos registros de movimientos TMDO y TMDD. Ambos movimientos se generan al momento de la ejecución del método TrasladarMercaderia. El estado indica su evolución: 

|REG|RETL o VATR registrado.<br>Es el estado que se asigna con la invocación del método TrasladarMercaderia|
|---|---|
|SAL|Salida del depósito de origen del RETL autorizada por el personal aduanero.<br>En esta instancia se reducen las can"dades del stock del depósito de origen.|
|SNA|Salida no autorizada del RETL del depósito de origen por el personal aduanero.<br>Al no autorizarse el traslado,no se afectan las can"dades registradaspara los depósitos.|
|ARR|RETL arribado a depósito de des"no.<br>En esta instancia se suman las can"dades efec"vamente arribadas al depósito de des"no.|
|NAR|RETL no arribado a depósito de des"no.|
|RAO|RETL anulado en origen.<br>Las anulaciones se pueden dar cuando el estado previo es SAL y solamente aplican a los RETL<br>(no así a los VATR). Al asumir este estado se da por terminado el circuito del traslado, pero no<br>se reintegran las can"dades al depósito de origen ni se suman al de des"no (se dan por<br>perdidas).|
|RAD|RETL anulado en des"no.<br>Mismas consideracionesquepara el evento RAO.|
|VAP|VATR aprobado.<br>Se reducen las can"dades en el depósito de origenyse suman al depósito de des"no.|
|VNA|VATR no aprobado.<br>Al no autorizarse el traslado,no se afectan las can"dades registradaspara los depósitos.|



Las can"dad presentada para el evento TMDD será la can"dad registrada como efec"vamente arribada cuando el estado del movimiento sea ARR, para cualquier otro estado se mostrará el valor 0 (cero). 

Mientras que el dato de la can"dad para el evento TMDO corresponderá siempre a la can"dad informada en el método TrasladarMercaderia como afectada al traslado. 

- Para el código de acción JDIF - Jus"ficación DIFE el iden"ficador del movimiento es el de la venta/traslado que generó la DIFE. Puede haber más de una DIFE por venta/traslado y por lo tanto con el mismo id de movimiento. Por tal mo"vo el evento JDIF se muestra siempre junto con el VTAM o TMDO donde se da la situación de DIFE y jus"ficación presentada. 

Siempre se retorna código y descripción completa del error. 

Página 54 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0055-01.png)


El código cero iden"fica ejecución correcta del método donde se retorne información del movimiento solicitado. 

Cuando no haya información para retornar se devolverá un código de error que así lo indique. 

<mark>public GetMovimientoRta GetMovimiento( WSAutenticacionEmpresa argWSAutenticacionEmpresa, GetMovimientoParams argGetMovimientoParams)</mark> 

### **Estructura del método** 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <GetMovimientoxmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <argWSAutenticacionEmpresa> <Token>string</Token> <Sign>string</Sign> <CuitEmpresaConectada>string</CuitEmpresaConectada> <TipoAgente>string</TipoAgente> <Rol>string</Rol> </argWSAutenticacionEmpresa> <argGetMovimientoParams> <idMovimiento>string</idMovimiento> </argGetMovimientoParams> </GetMovimiento> </soap:Body> </soap:Envelope> <?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <GetMovimientoResponse xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <GetMovimientoResult> <ListaDetalleMov></mark> _<mark>(Array de DetalleMovimiento)</mark>_ <mark><DetalleMovimiento> <codMovimiento>string</codMovimiento> <fechaMovimiento>datetime</fechaMovimiento> <aduanaOrigen>string</aduanaOrigen> <lugarOperativoOrigen>string</lugarOperativoOrigen> <aduanaDestino>string</aduanaDestino> <lugarOperativoDestino>string</lugarOperativoDestino> <idComprobante>string</idComprobante> <estadoMovimiento>string</estadoMovimiento> <listaDetalleMovimientoMercaderia></mark> _<mark>(Array de DetalleMovimientoMercaderia)</mark>_ <mark><DetalleMovimientoMercaderia> <origen>string</origen> <NCM>string</NCM> <codProducto>string</codProducto> <NCMAnterior>string</NCMAnterior> <codProductoAnterior>string</codProductoAnterior> <descProducto>string</descProducto> <cantidad>decimal</cantidad> <valorUnitarioDol>decimal</valorUnitarioDol> <DetalleMovimientoMercaderia> <listaDetalleMovimientoMercaderia> </DetalleMovimiento> </ListaDetalleMov> <ListaErrores></mark> _<mark>(Array de DetalleError)</mark>_ <mark><DetalleError> <Codigo>integer</Codigo></mark> 

Página 55 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0056-01.png)


<mark><Descripcion>string</Descripcion> <DescripcionAdicional>string</DescripcionAdicional> </DetalleError> </ListaErrores> <Server>string</Server> <TimeStamp>datetime</TimeStamp> </GetMovimienotoResult> </GetMovimientoResponse> </soap:Body> </soap:Envelope></mark> 

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argWSAuten"cacionEmpresa|Información para la conexión.|WSAuten"cacionEmpresa|
||Para mas detalles verAuten"cación /||
||Autorización||
|argGetMovimientoParams|Parámetros específicos del método.|GetMovimientoParams|



##### **_<mark>GetMovimientoParams</mark>_** 

|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|---|---|---|---|
|aduana|Código de aduana del depósito.<br>Debe ser una aduana vigente.<br>Los códigos sepueden ver en la tabla de referencia BUR_VIG|C(3)|S|
|lugarOpera"vo|Código de lugar opera"vo del depósito<br>Debe ser vigente y corresponder a la aduana informada y al CUIT del<br>permisionario.<br>Los códigos sepueden ver en la tabla de referencia LOT|C(5)|S|
|idMovimiento|Iden"ficador único del movimiento.<br>Es el mismo que se informó en la respuesta de los métodos<br>IngresarMercaderia, TrasladarMercaderia, VentaMercaderia,<br>DestruirMercaderia, DevolverMercaderia,<br>RegistrarNotaDebitoCredito, ArmarPack, DesarmarPack,<br>CambiarCodigoProductoyConsultarMovimientos|C(10)|S|



### **Respuesta del método** 

||**_GetMovimientoRta_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|listaDetalleMov|Lista con el detalle de los movimientos asociados al número de<br>movimiento solicitado|Array de<br>DetalleMovimiento|
|ListaErrores|Array de errores código/descripción.<br>Si la ejecución del método es correcta se retorna error 0(cero)|Array de DetalleError|
|Server|Iden"ficador del servidorque ejecutó el método|C(16)|
|TimeStamp|Fecha/Hora de ejecución|TimeStamp|



||**_DetalleMovimiento_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|codMovimiento|Código que iden"fica el "po de movimiento.<br>Los códigos se pueden ver en la tabla de referencia<br>MMDEACCION_DESC|C(4)|
|fechaMovimiento|Fecha/hora en elque se registró el movimiento|Date"me|
|aduanaOrigen|Código de aduana del depósito de origen en traslado de mercaderías|C(3)|



Página 56 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0057-01.png)


||entre depósitos.<br>Será nulo para los demás movimientos.<br>Los códigos sepueden ver en la tabla de referencia BUR_VIG||
|---|---|---|
|lugarOpera"voOrig<br>en|Código de lugar opera"vo de origen en traslado de mercaderías entre<br>depósitos.<br>Será nulo para los demás movimientos.<br>Los códigos sepueden ver en la tabla de referencia LOT|C(5)|
|aduanaDes"no|Código de aduana del depósito de des"no en traslado de mercaderías<br>entre depósitos.<br>Será nulo para los demás movimientos.<br>Los códigos sepueden ver en la tabla de referencia BUR VIG|C(3)|
|lugarOpera"voDes<br>"no|Código de lugar opera"vo de des"no en traslado de mercaderías entre<br>depósitos.<br>Será nulo para los demás movimientos.<br>Los códigos sepueden ver en la tabla de referencia LOT|C(5)|
|idComprobante|Iden"ficador del comprobante de acuerdo al "po de movimiento.<br>Dato nulo para armado y desarmado de packs, y para cambio de código<br>deproducto|C(50)|
|estadoMovimiento|Código de estado del movimiento<br>Los códigos sepueden ver en la tabla de referencia ETARETL_DESC|C(3)|
|listaDetalleMovimi<br>entoMercaderia|Lista de mercadería afectada por el movimiento.<br>Depende del "po de movimiento podrá tener más de un ítem o solo<br>uno.|Array de<br>DetalleMovimie<br>ntoMercaderia|



||**_DetalleMovimientoMercaderia_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|origen|Código de origen de la mercadería (nacional o extranjera)<br>Este dato será nulopara el movimiento de cambio de código/NCM|C(1)|
|NCM|Clasificación arancelaria de la mercadería a nivel Nomenclatura Común<br>del Mercosur.<br>Formato 9999.99.99|C(16)|
|codProducto|Código deproducto GS1 o similar|C(14)|
|NCMAnterior|Clasificación arancelaria de la mercadería a nivel Nomenclatura Común<br>del Mercosur que se reemplaza por NCM en el método<br>CambiarCodigoProducto.<br>Para los demás "pos de movimiento este dato será nulo.<br>Formato 9999.99.99||
|codProductoAnteri<br>or|Código de producto GS1 o similar que corresponde al que se reemplaza<br>por codProducto en el método CambiarCodigoProducto<br>Para los demás "pos de movimiento este dato será nulo.|C(14)|
|descProducto|Descripción delproducto.|C(500)|
|can"dad|Can"dad de mercadería afectada al movimiento<br>Este dato será nulopara el movimiento de cambio de código/NCM|N(18,2)|
|valorUnitarioDol|Valor unitario de la mercadería afectada al movimiento en U$S<br>Este dato será nulo para el traslado, destrucción, devolución, cambio<br>de códigoy jus"ficación de DIFE|N(21,5)|



||**_DetalleError_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|Codigo|Código numérico del error.|N(5)|
|Descripcion|Descripción del detalle del error|C(255)|
|DescripcionAdicional|Mayor detalle del error|C(255)|



Página 57 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0058-01.png)


### **Códigos de error y su descripción** 

A esta lista de errores se suman los propios de la auten"cación / autorización que se informan en la lista <u>de errores de auten"cación.</u> 

|**CÓDIGO**|**DESCRIPCIÓN**|
|---|---|
|0|_Ejecucion exitosa_|
|10566|_Campo xxxxx longitud invalida._<br>Cuando el tamaño de algún campo supera el tamaño máximo esperado.|
|21519|_Dato xxxxx debe ser numérico_<br>Se esperaque el dato del iden"ficador del movimiento tenga formato numérico de 10posiciones.|
|30163|_Codigo de aduana xxx inexistente o no vigente_<br>Si el código de 3 dígitos informado en la propiedad Aduana no corresponde a una aduana vigente<br>al día de la fecha|
|30286|_No hay datos para los criterios ingresados_<br>En los métodos de consulta. Cuando no se encuentran registrospara losparámetros solicitados.|
|42034|_Falta el dato obligatorio xxxxx_<br>Si falta algún atributo/Parámetro obligatorio|
|42307|_Lugar opera�vo xxxxx invalido_<br>Cuando el código de lugar opera"vo informado no existe o no se encuentra vigente, o no<br>corresponde a la aduana o CUIT del permisionario (CUIT de conexión). Ver que en el mensaje se<br>muestra <código de lugar opera"vo>/<código de aduana>/< CUITpermisionario>|



## **CONSULTARPACK** 

### **Descripción** 

Método que permite obtener información de la conformación de cada pack que se haya registrado mediante el método ArmarPack a par"r del código de producto que se le haya asignado al paquete. Ver que no se incluye el stock actualizado para dicho pack, para realizar esa acción corresponderá ejecutar el método ConsultarStock. 

Solo se podrá consultar la información de los packs de mercaderías registrados para el CUIT del permisionario (empresa de conexión). 

Siempre se retorna código y descripción completa del error. 

Cuando no haya información para retornar se devolverá un código de error que así lo indique. El código de error cero (ejecución ok) corresponde a los casos en que se retorna información del pack. 

<mark>public ConsultarPackRta ConsultarPack( WSAutenticacionEmpresa argWSAutenticacionEmpresa, ConsultarPackParams argConsultarPackParams)</mark> 

### **Estructura del método** 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <ConsultarPack xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <argWSAutenticacionEmpresa> <Token>string</Token></mark> 

Página 58 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0059-01.png)


<mark><Sign>string</Sign> <CuitEmpresaConectada>string</CuitEmpresaConectada> <TipoAgente>string</TipoAgente> <Rol>string</Rol> </argWSAutenticacionEmpresa> <argConsultarPackParams> <codProductoPack>string</codProductoPack> </argConsultarPackParams> </ConsultarPack> </soap:Body> </soap:Envelope> <?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <ConsultarPackResponse xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <ConsultarPackResult> <aduana>string</aduana> <lugarOperativo>string</lugarOperativo> <NCM>string</NCM> <codProducto>string</codProducto> <origen>string</origen> <ListaItems></mark> _<mark>(Array de ItemPack)</mark>_ <mark><ItemPack> <NCMItem>string</NCMItem> <codProductoItem>string</codProductoItem> <origenItem>string</origenItem> <cantidadItem>decimal</cantidadItem> </ItemPack> </ListaItems> <ListaErrores></mark> _<mark>(Array de DetalleError)</mark>_ <mark><DetalleError> <Codigo>integer</Codigo> <Descripcion>string</Descripcion> <DescripcionAdicional>string</DescripcionAdicional> </DetalleError> </ListaErrores> <Server>string</Server> <TimeStamp>datetime</TimeStamp> </ConsultarPackResult> </ConsultarPackResponse> </soap:Body> </soap:Envelope></mark> 

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argWSAuten"cacionEmpresa|Información para la conexión.<br>Para mas detalles verAuten"cación /<br>Autorización|WSAuten"cacionEmpresa|
|argConsultarPackParams|Parámetros específicos del método.|ConsultarPackParams|



|**ATRIBUTO**|**_ConsultarPackParams_**<br>**DESCRIPCIÓN**|**TIPO**|**OBL**|
|---|---|---|---|
|codProductoPack|Código de producto GS1 o similar asignado al pack de productos.|C(14)|S|



### **Respuesta del método** 

Página 59 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0060-01.png)


||**_ConsultarPackRta_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|aduana|Código de aduana registrado para el pack<br>Los códigos sepueden ver en la tabla de referencia BUR_VIG|C(3)|
|lugarOpera"vo|Código de lugar opera"vo registrado para el pack<br>Los códigos sepueden ver en la tabla de referencia LOT|C(5)|
|NCM|Posición arancelaria nivel NCM registrada para el pack, y que se<br>corresponde con el ítem de mayor valor del pack<br>Formato 9999.99.99|C(16)|
|codProducto|Código deproducto GS1,CODEAN o similar registradopara elpack|C(14)|
|origen|Código de origen del pack (nacional o extranjera), y que se corresponde<br>con el ítem de mayor valor del pack<br>Los códigos sepueden ver en la tabla de referencia ORIGMERC_DESC|C(3)|
|ListaItems|Información registrada de los ítems del pack|Array de<br>ItemPack|
|ListaErrores|Array de errores código/descripción.<br>Si la ejecución del método es correcta se retorna error 0(cero)|Array de<br>DetalleError|
|Server|Iden"ficador del servidorque ejecutó el método|C(16)|
|TimeStamp|Fecha/Hora de ejecución|TimeStamp|



||**_ItemPack_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|NCMItem|Clasificación arancelaria de la mercadería individual que forma parte<br>del pack a nivel Nomenclatura Común del Mercosur.<br>Formato 9999.99.99|C(16)|
|codProductoItem|Código de producto GS1 o similar de la mercadería individual que<br>formaparte delpack|C(14)|
|origenItem|Código de origen de la mercadería individual que forma parte del pack<br>(nacional o extranjera)<br>Los códigos sepueden ver en la tabla de referencia ORIGMERC_DESC|C(3)|
|can"dadItem|Can"dad de mercadería del ítem afectada a cadapack.|N(18,5)|



||**_DetalleError_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|Codigo|Código numérico del error.|N(5)|
|Descripcion|Descripción del detalle del error|C(255)|
|DescripcionAdicional|Mayor detalle del error|C(255)|



### **Códigos de error y su descripción** 

A esta lista de errores se suman los propios de la auten"cación / autorización que se informan en la lista <u>de errores de auten"cación.</u> 

|**CÓDIGO**|**DESCRIPCIÓN**|
|---|---|
|0|_Ejecucion exitosa_|
|10566|_Campo xxxxx longitud invalida._|
||Cuando el tamaño de algún campo supera el tamaño máximo esperado.|
|30286|_No hay datos para los criterios ingresados_|
||En los métodos de consulta. Cuando no se encuentran registrospara losparámetros solicitados.|
|42034|_Falta el dato obligatorio xxxxx_|
||Si falta algún atributo/Parámetro obligatorio|



Página 60 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0061-01.png)


## **CONSULTARDIFE** 

### **Descripción** 

Método que permite obtener información de las DIFE generadas automá"camente a par"r de venta de ar;culos con stock en nega"vo. 

Se recuerda que se genera una DIFE por cada ar;culo vendido con stock en nega"vo, por lo que si se diera el caso de una venta donde más de un producto se vende por sobre el total registrado en la existencia se emi"rán tantas DIFE como ar;culos se hallen en esta situación. Ademas, se incorporan las DIFE generadas por traslado de productos sin stock. 

En la respuesta del método se incluyen también las úl"mas jus"ficaciones presentadas con el método RegistrarJus"ficacionDIFE en el caso de exis"r. 

Estados que puede asumir una DIFE: 

|REG|Registrado|Estado inicial cuando se emite la DIFE|
|---|---|---|
|PRE|Presentado|Estado que asume con la presentación de las jus"ficaciones con el método<br>RegistrarJus"ficacionDIFE|
|ACE|Aceptado|Cuando el personal aduanero acepta las jus"ficaciones presentadas; es en esta<br>instancia donde se actualiza en stock de losproductosjus"ficados|
|REC|Rechazado|Si el personal aduanero rechaza las jus"ficaciones presentadas se requiere la<br>presentación de una nuevajus"ficación corregida.|
|VEN|Vencido|Cuando se ha superado la fecha de vencimiento de la DIFE para la presentación de la<br>jus"ficaciónyno se hapresentado la misma.|
|RGL|Regularizado|Cuando se regulariza una DIFE vencida|
|NOT|No Tratado|Para las DIFE con estado PRE que no fueron tratadas por el personal aduanero pasados<br>15 días corridos desde lapresentación.|



Todos los parámetros son opta"vos pero se deben completar las fechas desde-hasta si no se informa ninguno de los otros parámetros. 

Si se informa fecha desde debe informarse fecha hasta y viceversa. Igualmente deben informarse en conjunto los parámetros de "po y número de comprobante, pueden ser ambos nulos pero si se informa uno debe aportarse el otro. 

Siempre se retorna código y descripción completa del error. 

Cuando no haya información para retornar se devolverá un código de error que así lo indique. El código de error cero (ejecución ok) corresponde a los casos en que se retorna información de la DIFE. 

<mark>public ConsultarDIFERta ConsultarDIFE( WSAutenticacionEmpresa argWSAutenticacionEmpresa, ConsultarDIFEParams argConsultarDIFEParams)</mark> 

### **Estructura del método** 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <ConsultarDIFE xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <argWSAutenticacionEmpresa> <Token>string</Token> <Sign>string</Sign> <CuitEmpresaConectada>string</CuitEmpresaConectada></mark> 

Página 61 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0062-01.png)


<mark><TipoAgente>string</TipoAgente> <Rol>string</Rol> </argWSAutenticacionEmpresa> <argConsultarDIFEParams> <idDIFE>string</idDIFE> <idMovimiento>string</idMovimiento> <tipoComprobanteVta>string</tipoComprobanteVta> <nroComprobanteVta>string</nroComprobanteVta> <codEstado>string</codEstado> <fechaDesde>datetime</fechaDesde> <fechaHasta>datetime</fechaHasta> </argConsultarDIFEParams> </ConsultarDIFE> </soap:Body> </soap:Envelope> <?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <ConsultarDIFEResponse xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <ConsultarDIFWEResult> <ListaDIFE></mark> _<mark>(Array de DIFE)</mark>_ <mark><DIFE> <idDIFE>string</idDIFE> <aduana>string</aduana> <lugarOperativo>string</lugarOperativo> <NCM>string</NCM> <codProducto>string</codProducto> <descProducto>string</descProducto> <origen>string</origen> <cantidad>decimal</cantidad> <tipoComprobanteVta>string</tipoComprobanteVta> <nroComprobanteVta>string</nroComprobanteVta> <fecha>datetime</fecha> <fechaVenc>datetime</fechaVenc> <codEstado>string</codEstado> <motRechazo>string</motRechazo> <idLMAN>string</idLMAN> <fechaCobroLMAN>datetime</fechaCobroLMAN> <montoLMAN>decimal</montoLMAN> <dispEximicionLMAN>string</dispEximicionLMAN> <observacionesRegularizacion>string</observacionesRegularizacion> <idMovimiento>string</idMovimiento> <ListaJustificacion></mark> _<mark>(Array de DetalleJustificacionDIFE)</mark>_ <mark><Justificacion> <codJustificacion>string</codJustificacion> <txtJustificacion>string</txtJustificacion> <fecJustificacion>datetime</fecJustificacion> <aduanaJustificacion>string</aduanaJustificacion> <lugarOperativoJustificacion>string</lugarOperativoJustificacion> <NCMJustificacion>string</NCMJustificacion> <codProductoJustificacion>string</codProductoJustificacion> <descProductoJustificacion>string</descProductoJustificacion> <origenJustificacion>string</origenJustificacion> <cantidadJustificacion>decimal</cantidadJustificacion> </Justificacion> </ListaJustificacion> </DIFE> <ListaErrores></mark> _<mark>(Array de DetalleError)</mark>_ <mark><DetalleError> <Codigo>integer</Codigo> <Descripcion>string</Descripcion> <DescripcionAdicional>string</DescripcionAdicional> </DetalleError> </ListaErrores> <Server>string</Server></mark> 

Página 62 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0063-01.png)


<mark><TimeStamp>datetime</TimeStamp> </ConsultarDIFEResult> </ConsultarDIFEResponse> </soap:Body> </soap:Envelope></mark> 

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argWSAuten"cacionEmpresa|Información para la conexión.|WSAuten"cacionEmpresa|
||Para mas detalles verAuten"cación /||
||Autorización||
|argConsultarDIFEParams|Parámetros específicos del método.|ConsultarDIFEParams|



||**_ConsultarDIFEParams_**|||
|---|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|**OBL**|
|idDIFE|Iden"ficador de la DIFE a jus"ficar.<br>Opta"vo.|C(16)|N|
|IdMovimiento|Iden"ficador del movimiento de la venta/traslado<br>Opta"vo.|C(10)|N|
|"poComprobanteVta|Código de "po de comprobante de venta/traslado.<br>Opta"vo,si se informa debe informarse nroComprobanteVta.|C(3)|N|
|nroComprobanteVta|Número de comprobante de venta/traslado.<br>Opta"vo,si se informa debe informarse "poComprobanteVta|C(50)|N|
|codEstado|Código de estado de  la DIFE.|C(3)|N|
|fechaDesde|Fecha inicial del rango seleccionado.<br>La fecha informada se incluye entre las consideradas para la consulta.<br>Debe ser menor o igual a fechaHasta.<br>Opta"vo*,si se informa debe informarse fechaHasta.|Date|N*|
|fechaHasta|Fecha final del rango seleccionado.<br>La fecha informada se incluye entre las consideradas para la consulta.<br>Debe ser mayor o igual a fechaDesde.<br>Opta"vo*,si se informa debe informarse fechaDesde|Date|N*|



(*) Parámetros obligatorios si no se informa no se informa ninguna de las otras propiedades 

### **Respuesta del método** 

||**_ConsultarDIFERta_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|ListaDIFE|Información registrada de las DIFE generadas por ventas/traslados de<br>ar;culos con stock en nega"vo|Array de DIFE|
|ListaErrores|Array de errores código/descripción.<br>Si la ejecución del método es correcta se retorna error 0(cero)|Array de<br>DetalleError|
|Server|Iden"ficador del servidorque ejecutó el método|C(16)|
|TimeStamp|Fecha/Hora de ejecución|TimeStamp|



|**ATRIBUTO**|**_DIFE_**<br>**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|idDIFE|Iden"ficador de la DIFE|C(16)|
|aduana|Código de aduana de la venta/traslado del ar;culo con stock en<br>nega"vo.<br>Los códigos sepueden ver en la tabla de referencia BUR_VIG|C(3)|



Página 63 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0064-01.png)


|lugarOpera"vo|Código de lugar opera"vo de la venta/traslado del ar;culo con stock en<br>nega"vo<br>Los códigos sepueden ver en la tabla de referencia LOT|C(5)|
|---|---|---|
|NCM|Clasificación arancelaria de la mercadería a nivel Nomenclatura Común<br>del Mercosur del ar;culo vendido/trasladado con stock en nega"vo.<br>Formato 9999.99.99|C(16)|
|codProducto|Código de producto GS1 o similar  del ar;culo vendido/trasladado con<br>stock en nega"vo.|C(14)|
|descProducto|Descripción del producto informada en la venta/traslado con stock en<br>nega"vo|C(500)|
|origen|Código de origen de la mercadería (nacional o extranjera) del ar;culo<br>vendido/trasladado con stock en nega"vo.<br>Los códigos sepueden ver en la tabla de referencia ORIGMERC_DESC|C(3)|
|can"dad|Can"dad de mercadería por debajo del cero en el stock al momento de<br>la venta/traslado|N(18,2)|
|"poComprobanteVta|Tipo de comprobante informado en la venta/traslado del ar;culo con<br>stock en nega"vo<br>Los códigos se pueden ver en la tabla de referencia TCOMPVTL_DESC y<br>TIPOTRSL_GR1_DESC|C(3)|
|nroComprobanteVta|Número de comprobante informado en la venta/traslado del ar;culo<br>con stock en nega"vo|C(50)|
|fecha|Fecha de emisión de la DIFE|Date"me|
|fechaVenc|Fecha de vencimientopara lapresentación de lajus"ficación|Date"me|
|codEstado|Código de estado de la DIFE<br>Los códigos sepueden ver en la tabla de referencia ETADIFE_DESC|C(3)|
|motRechazo|Si el estado es REC (rechazado) en esta propiedad se indica el texto con<br>el mo"vo del rechazo informado por el aduanero al hacer el control de<br>lajus"ficación.|C(500)|
|idLMAN|Iden"ficador de la liquidación manual que aplica al cobro de la sanción<br>en caso de regularización de una DIFE vencida.<br>Solopara las DIFE con estado RGL|c(16)|
|fechaCobroLMAN|Fecha de cobro de la liquidación manual informada en la propiedad<br>idLMAN.<br>Solopara las DIFE con estado RGL donde exista LMAN asociada.|Date"me|
|montoLMAN|Monto de la liquidación manual informada en la propiedad idLMAN.<br>Solopara las DIFE con estado RGL donde exista LMAN asociada.|Decimal|
|dispEximicionPagoLM<br>AN|Número de la disposición que exime el pago de la LMAN en caso de<br>regularización de una DIFE vencida.<br>Solopara las DIFE con estado RGL|C(50)|
|observacionesRegula<br>rizacion|Observaciones ingresadas por el personal aduanero al momento de<br>regularizar una DIFE vencida|C(500)|
|idMovimiento|Iden"ficador del movimiento que corresponde a la venta/traslado con<br>mercadería con stock en nega"voquegeneró la DIFE|C(10)|
|listaJus"ficacion|Información de la úl"ma jus"ficación presentada para la DIFE|Array de<br>DetalleJus"fic<br>acion|



||**_DetallieJusficacion_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|codJus"ficacion|Código que iden"fica el mo"vo que incidió en la venta/traslado con|C(4)|
||stock en nega"vo.||
||Los códigos sepueden ver en la tabla de referencia CODJDIF_DESC||
|textoJus"ficacion|Texto informado en lajus"ficaciónpresentada|C(500)|
|aduanaJus"ficacion|Código de aduana del ar;culo realmente aplicado a la venta/traslado.|C(3)|



Página 64 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0065-01.png)


||Debe ser igual al de la DIFE si el mo"vo de jus"ficación es CANT.<br>Los códigos sepueden ver en la tabla de referencia BUR_VIG||
|---|---|---|
|lugarOpera"voJus"fic<br>acion|Código de lugar opera"vo  del ar;culo realmente aplicado a la<br>venta/traslado.<br>Debe ser igual al de la DIFE si el mo"vo de jus"ficación es CANT<br>Los códigos sepueden ver en la tabla de referencia LOT|C(5)|
|NCMJus"ficacion|Clasificación arancelaria de la mercadería a nivel Nomenclatura Común<br>del Mercosur  del ar;culo realmente aplicado a la venta/traslado.<br>Debe ser igual al de la DIFE si el mo"vo dejus"ficación es LOTI.|C(16)|
|codProductoJus"fica<br>cion|Código de producto GS1 o similar del ar;culo realmente aplicado a la<br>venta/traslado.<br>Debe ser igual al de la DIFE si el mo"vo dejus"ficación es LOTI.|C(14)|
|descProductoJus"fica<br>cion|Descripción del producto del ar;culo realmente aplicado a la<br>venta/traslado|C(500)|
|origenJus"ficacion|Código de origen de la mercadería (nacional o extranjera) del ar;culo<br>realmente aplicado a la venta/traslado.<br>Debe ser igual al de la DIFE si el mo"vo de jus"ficación es LOTI.<br>Los códigos sepueden ver en la tabla de referencia ORIGMERC_DESC|C(3)|
|can"dadJus"ficacion|Can"dad de mercadería a descontar del ar;culo realmente aplicado a<br>la venta/traslado.<br>La suma de las can"dades presentadas para cada DIFE debe coincidir<br>con la can"dad registrada en la DIFEque sejus"fica.|N(18,2)|



||**_DetalleError_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|Codigo|Código numérico del error.|N(5)|
|Descripcion|Descripción del detalle del error|C(255)|
|DescripcionAdicional|Mayor detalle del error|C(255)|



### **Códigos de error y su descripción** 

A esta lista de errores se suman los propios de la auten"cación / autorización que se informan en la lista <u>de errores de auten"cación.</u> 

|**CÓDIGO**|**DESCRIPCIÓN**|
|---|---|
|0|_Ejecucion exitosa_|
|3022|_La longitud dexxxxx debe ser dexxxxx caracteres._<br>Cuando el tamaño de algún campo no "ene el tamaño máximo esperado.|
|7026|_Los parametros en la llamada al web method son obligatorios_<br>Se esperaque se informe al menos unparámetro de entrada|
|10859|_El rango entre fechas supera el maximo de xxxxx dias._<br>Se establece un máximo de 30 días en el rango informado en las propiedades fechaDesde y<br>fechaHasta|
|20337|_La fecha HASTA debe ser mayor o igual a la fecha DESDE._<br>Validación del rango de fechas.|
|20341|_La fecha HASTA debe ser menor o igual a la del dia._<br>El día de hoyes el máximo admi"do en lapropiedad fechaHasta en validación de rango|
|21345|_Si se informa xxxxx debe informarse xxxxx_<br>Validación en "po/número de comprobanteyrango de fechas desde-hasta|
|21519|_Dato xxxxx debe ser numerico_<br>Se verificaque el iden"ficador del movimiento,si se informa,contenga solamente números.|
|21484|_Tipo de comprobante inexistente._<br>El código de "po de comprobante informado no es uno de la lista de la tabla de referencia<br>TCOMPVTL_DESC o TIPOTRSL_GR1_DESC|



Página 65 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0066-01.png)


|21500|_Fecha xxxxx no puede ser mayor a la fecha del dia_<br>El día de hoyes el máximo admi"do en laspropiedades fechaDesdeyfechaHasta|
|---|---|
|30073|_Codigo de estado no existe_<br>El código de estado informado en la propiedad codEstado no es uno de la lista de la tabla de<br>referencia ETADIFE_DESC|
|30286|_No hay datos para los criterios ingresados_<br>En los métodos de consulta. Cuando no se encuentran registrospara losparámetros solicitados.|
|42034|_Falta el dato obligatorio xxxxx_<br>Si falta algún atributo/Parámetro obligatorio|
|70243||_La fecha DESDE debe ser menor o igual a la del dia._<br>El día de hoyes el máximo admi"do en lapropiedad fechaDesde en validación de rango|



## **SALIDAPARTICULAR** 

### **Descripción** 

Método que permite generar la salida de una declaración par"cular detallada de importación de mercadería afectada a su comercialización en Tiendas Libres de Impuestos. Por sus propias caracterís"cas se en"ende que aplica solamente para mercadería de origen extranjero. Incluye la salida propiamente dicha y la operación del control de salida de la misma. 

No se realiza el control del aviso de carga. 

La salida de la mercadería se registra como "Propios Medios" por lo que se requiere de forma obligatoria la iden"ficación del portador de la misma. 

Al ser “de oficio”, la salida se hará siempre sobre el total de la mercadería amparada por la declaración. 

Entre los datos de la respuesta del método se incluye el número que iden"fica la salida de oficio generada. 

Este método podrá ser u"lizado solamente para estas declaraciones par"culares y solamente estará habilitado para ciertos depósitos. 

Toda la operación de salida y su respec"vo control de salida quedan totalmente auditados. 

Es a par"r de la ejecución de este método que la mercadería de origen extranjero, que hubiera sido registrada inicialmente con el método IngresarMercaderia bajo la misma declaración par"cular, se incorpora efec"vamente al stock del depósito. 

Con respecto al dato del número de transacción que "ene carácter de obligatorio ver mayor información en el apartado Manejo de las transacciones. 

Siempre se retorna código y descripción completa del error. 

<mark>public SalidaParticularRta SalidaParticularDIFE( WSAutenticacionEmpresa argWSAutenticacionEmpresa, SalidaParticularParams argSalidaParticularParams)</mark> 

### **Estructura del método** 

<mark><?xml version="1.0" encoding="utf-8"?></mark> 

Página 66 de 71 

##### **wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0067-01.png)


<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <SalidaParticular xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <argWSAutenticacionEmpresa> <Token>string</Token> <Sign>string</Sign> <CuitEmpresaConectada>string</CuitEmpresaConectada> <TipoAgente>string</TipoAgente> <Rol>string</Rol> </argWSAutenticacionEmpresa> <argSalidaParticularParams> <aduana>string</aduana> <lugarOperativo>string</lugarOperativo> <idDeclaracion>string</idDeclaracion> <precintos>string</precintos> <contenedores>string</contenedores> <nombrePortador>string</nombrePortador> <tipoDocPortador>string</tipoDocPortador> <nroDocPortador>string</nroDocPortador> <transaccion>long</transaccion> </argSalidaParticularParams> </SalidaParticular> </soap:Body> </soap:Envelope> <?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <SalidaParticularResponse xmlns="ar.gov.afip.dia.serviciosweb.wgestiendaslibres"> <SalidaParticularResult> <nroSalida>string</nroSalida> <ListaErrores></mark> _<mark>(Array de DetalleError)</mark>_ <mark><DetalleError> <Codigo>integer</Codigo> <Descripcion>string</Descripcion> <DescripcionAdicional>string</DescripcionAdicional> </DetalleError> </ListaErrores> <Server>string</Server> <TimeStamp>datetime</TimeStamp> </SalidaParticularResult> </SalidaParticularResponse> </soap:Body> </soap:Envelope></mark> 

### **Parámetros de entrada** 

|**PARAMETRO**|**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|argWSAuten"cacionEmpresa|Información para la conexión.|WSAuten"cacionEmpresa|
||Para mas detalles verAuten"cación /||
||Autorización||
|argSalidaPar"cularParams|Parámetros específicos del método.|SalidaPar"cularParams|



|**ATRIBUTO**|**_SalidaPar cularParams_**<br>**DESCRIPCIÓN**|**TIPO**|**OBL**|
|---|---|---|---|
|aduana|Código de aduana del depósito.|C(3)|S|
||Debe corresponder a una aduana vigente.|||
||Los códigos sepueden ver en la tabla de referencia BUR_VIG|||



Página 67 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0068-01.png)


|lugarOpera"vo|Código de lugar opera"vo del depósito donde se encontraba la<br>mercadería al momento de efectuarse la destrucción de la misma.<br>Debe ser vigente y corresponder a la aduana informada y al CUIT del<br>permisionario.<br>Los códigos sepueden ver en la tabla de referencia LOT|C(5)|S|
|---|---|---|---|
|idDeclaracion|Iden"ficador de la declaraciónpar"cular|C(16)|S|
|precintos|Iden"ficación de  los precintos de las mercaderías, concatenados<br>hasta un total de 25 caracteres|C(25)|N|
|contenedores|Iden"ficación de los contenedores.<br>Como máximo 2 contenedores concatenados, separados con una<br>barra “/” sin espacios|C(23)|N|
|nombrePortador|Nombreyapellido delportador de la mercadería|C(30)|S|
|"poDocPortador|Código de "po de documento del portador<br>Los códigos sepueden ver en la tabla de referencia DOCCON_DESC|C(3)|S|
|nroDocPortador|Número de documento delportador|C(15)|S|
|transaccion|Numero único que iden"fica la transacción.<br>En cada invocación al método debe remi"rse un número único para<br>esa transacción en par"cular. Este número es manejado por el<br>cliente.<br>Ver mayor información en el apartadoManejo de las transacciones<br>.|C(30)|S|



### **Respuesta del método** 

||**_SalidaPar cularRta_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|nroSalida|Número iden"ficador de la salida de oficio efectuada<br>Este dato será nulo si el código de error es dis"nto de cero|C(11)|
|ListaErrores|Array de errores código/descripción.|Array de|
||Si la ejecución del método es correcta se retorna error 0(cero)|DetalleError|
|Server|Iden"ficador del servidorque ejecutó el método|C(16)|
|TimeStamp|Fecha/Hora de ejecución|TimeStamp|



||**_DetalleError_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|Codigo|Código numérico del error.|N(5)|
|Descripcion|Descripción del detalle del error|C(255)|
|DescripcionAdicional|Mayor detalle del error|C(255)|



### **Códigos de error y su descripción** 

A esta lista de errores se suman los propios de la auten"cación / autorización que se informan en la lista <u>de errores de auten"cación.</u> 

|**CÓDIGO**|**DESCRIPCIÓN**|
|---|---|
|0|_Ejecucion exitosa_|
|10013|_Tipo de declaracion inexistente o no valido para esta transaccion. xxxxx_<br>Tipo de declaración (subregimen) inexistente o no vigente, o no válido para aplicar a la salida /<br>control de salida de oficio|
|10074|_Declaracion no autorizada a egresar_<br>La declaración detallada no cumple con las condicionespara la salida|
|10242|_Iden�ficador Manifiesto madre inexistente_<br>No se encuentra registrado el manifiesto(declaración sumaria)asociado con la declaración|



Página 68 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0069-01.png)


||detallada.<br>|
|---|---|
|10282|_Tipo de documento de iden�dad invalido._<br>Control realizado sobre el "po de documento de iden"dad delportadorque se informa.|
|10360|_Transaccion no autorizada para Exportacion_<br>La operación de salida/control de salida de oficio solo aplicapara declaraciones de importación.|
|10393|_Declaracion no autorizada por falta de documentos_<br>Control sobre lapresencia de los documentos asociados a la declaración.|
|10436|_Estado incorrecto_|
||La declaración se encuentra en un estado que no es el esperado para proceder a la salida /<br>control de salida|
|10566|_Campo xxxxx longitud invalida._<br>Cuando el tamaño de algún campo supera el tamaño máximo esperado.|
|10778|_El Transpor�sta no existe o esta inhabilitado_<br>Control relacionado con el transpor"sta declarado en el manifiesto(declaración sumaria)|
|10802|_El importador �ene EMBARGO pendiente_<br>Control sobre el CUIT del importador, que no puede tener embargos que inhabiliten la operación<br>de salida/control de salida|
|10905|_U�lice la transaccion : Entrega de un DAP (MDAPDSUM1)_<br>No sepermite u"lizar este método del webservicepara salidas de operaciones Directo a Plaza|
|11042|_Lugar opera�vo invalido para la declaracion informada_<br>Control de lugar opera"vo asociado a la declaración detallada|
|12368|_Aduana de Salida Diferente a la de Conexión_<br>El código de aduana de la declaración debe coincidir con el informado en los parámetros de<br>entrada|
|20001|_Declaracion detallada inexistente_<br>La declaración detallada informada no se encuentra registrada en la base de datos del SIM.|
|20146|_El manifiesto correspondiente todavia no fue presentado._<br>El manifiesto (declaración sumaria) asociado no se encuentra en el estado esperado para<br>proceder a hacer la salida.|
|20150|_Des�nacion inexistente_<br>Control de lapresencia de la declaración al momento de verificar las estampillas.|
|20206|_La des�nacion NO TIENE pedido de Estampillas (CPL)_<br>Control de estampillas|
|20545|_Problemas con la tabla DDT - Por Copia Deposito_<br>Control adicional sobre los casospar"culares de copia de depósito|
|20585|_El codigo de des�nacion ingresado es invalido_<br>El "po de declaración no admiteque se hagan salidas sobre la declaración detallada informada.|
|20860|_No puede cancelar - Tiene denuncias pendientes_<br>No se permite ejecutar la salida / control de salida si la declaración "ene denuncias pendientes de<br>resolución.|
|21497|_Mercaderia no registrada como ingresada a deposito_<br>La mercadería no fue informada como ingresada a depósito con el método IngresarMercaderia|
|20025|_Importador/Exportador inexistente o fuera de vigencia_<br>El CUIT del importador/exportador registrado para la declaración debe exis"r y estar vigente a la<br>fecha del día.|
|21511|_Parametro xxx inexistente_<br>Error inesperado,corresponde a una falta deparametrización interna.|
|21541|_Cuit no habilitado para realizar la operación_<br>Cuando el CUIT de empresa de conexión no se encuentra en la lista de CUITs autorizados para<br>ejecutar la operación conjunta de Salida/Control de Salida de oficio.|
|30163|i<br>_Codigo de aduana xxx inexistente o no vigente_<br>Si el código de 3 dígitos informado en la propiedad Aduana no corresponde a una aduana vigente<br>al día de la fecha,ver la lista de códigos vigentes habilitados en la tabla de referencia BUR_VIG|
|30337|_La liquidacion manual debe estar en estado PAGADA_<br>Control relacionado con el estado esperado de las LMAN asociadas a la declaración detalladay/o|



Página 69 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0070-01.png)


||declaración sumaria|
|---|---|
|30915|_CUIT importador/exportador no coincide con CUIT de conexión_<br>El CUIT del importador registrado para la declaración detallada que se informa debe ser el mismo<br>delpermisionario(CUIT de la empresa de conexión)|
|31167|_Operacion prohibida, xxxxx_<br>Aplica al control del estado de la declaraciónque nopuede ser DENU(denunciado)|
|41973|_La transaccion xxxxx ya se encuentra en proceso - acceso denegado._<br>Cuando se invoca el método con una transacción solicitada previamente y todavía no ha<br>finalizadopor loque se encuentra enproceso actualmente.|
|42034|_Falta el dato obligatorio xxxxx_<br>Si falta algún atributo/Parámetro obligatorio|
|42307|_Lugar opera�vo xxxxx invalido_<br>Cuando el código de lugar opera"vo informado no existe o no se encuentra vigente, o no<br>corresponde a la aduana o CUIT del permisionario (CUIT de conexión). Ver que en el mensaje se<br>muestra <código de lugar opera"vo>/<código de aduana>/< CUITpermisionario>|
|42311|_La des�nacion no se corresponde a una relacion correcta con la Aduana_<br>Control interno relacionado con la verificaciónyel aviso de carga|
|42319|_Tipo de des�nacion invalido_<br>El subregimen no formaparte de los habilitadospara su u"lización en "endas libres.|
|42320|_CUIT Invalido._<br>El CUIT de conexión no se encuentra habilitadopara operar con este meétodo.|



## **DUMMY** 

### **Descripción** 

U"lizado para verificación de funcionamiento. 

A través de este método se accede a la verificación del funcionamiento de la infraestructura: 

- Servidor de Aplicación. 

- Servidor de Ticket. 

- Servidor de Base de Datos. 

Devolverá en cada caso un “OK” si es correcto o un “NO” en caso contrario. 

<u><mark>public ResultadoEjecucionDummy Dummy()</mark></u> 

### **Estructura del método** 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> <mark><soap:Body> <Dummy xmlns="Ar.Gob.Afip.Dga.worgafectaciongarantia" /> </soap:Body> </soap:Envelope></mark> 

<mark><?xml version="1.0" encoding="utf-8"?></mark> <soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"> 

Página 70 de 71 

**wges�endaslibres** Control de Stock en Depósitos de Tiendas Libres **MANUAL DEL DESARROLLADOR** 


![](images/documentos__ManualDesa-wgestiendaslibres.pdf-0071-01.png)


<mark><soap:Body> <DummyResponse xmlns="Ar.Gob.Afip.Dga.worgafectaciongarantia "> <DummyResult> <Server>string</Server> <TimeStamp>dateTime</TimeStamp> <Resultado> <AppServer>string</AppServer> <DbServer>string</DbServer> <AuthServer>string</AuthServer> </Resultado> <Errores></mark> _<mark>(Array de ErrorEjecucion)</mark>_ <mark><ErrorEjecucion> <Codigo>string</Codigo> <Descripcion>string</Descripcion> </ErrorEjecucion> </Errores> </DummyResult> </DummyResponse> </soap:Body> </soap:Envelope></mark> 

### **Respuesta del método** 

|**ATRIBUTO**|**_DummyResult_**<br>**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|Server|Iden"ficador del servidorque ejecutó el método|C(100)|
|TimeStamp|Fecha/Hora de ejecución|C(100)|
|Resultado|Información específica del resultado del método.|DummyRta|
|Errores|Array de errores código/descripción.|Array de<br>ErrorEjecucion|



|**ATRIBUTO**|**_DummyRta_**<br>**DESCRIPCIÓN**|**TIPO**|
|---|---|---|
|AppServer|Conexión al servidor de Aplicación<br>Respuesta esperada: “OK” o “NO”|C(2)|
|DbServer|Conexión al servidor de Base de Datos<br>Respuesta esperada: “OK” o “NO”|C(2)|
|AuthServer|Conexión al servidor de Ticket<br>Respuesta esperada: “OK” o “NO”|C(2)|



||**_ErrorEjecucion_**||
|---|---|---|
|**ATRIBUTO**|**DESCRIPCIÓN**|**TIPO**|
|Codigo|Código numérico del error.|C(255)|
|Descripcion|Descripción del detalle del error|C(255)|



Página 71 de 71 

